/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package clusterpool

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	celengine "github.com/kubevela/pkg/cel"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/definition/celexpr"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/sources"
)

// annotationCredential marks a member's SpokeCluster with what its credential settings came to when it was last given them.
const annotationCredential = "clusterpool.core.oam.dev/credential-values"

// credentialReads are what the credential of pool's template reads of the member's own components, as an Application's
// $(component...) does, or why it can't be read.
func credentialReads(pool *v1beta1.ClusterPool) ([]celengine.Read, error) {
	raw, err := json.Marshal(pool.Spec.Template.Spec.Credential)
	if err != nil {
		return nil, err
	}
	plan, err := celexpr.Vela.PlanJSON(raw)
	if err != nil {
		return nil, err
	}
	all := plan.Reads(propexpr.ComponentIdent)
	for _, read := range all {
		calls, path := propexpr.Placement(read.Reference)
		switch {
		case len(path) < 2 || len(calls) > 0 || path[1] != "output" && path[1] != "outputs":
			return nil, fmt.Errorf("spec.credential reads $(%s): it can read $(component.<name>.output.<field>) and $(component.<name>.outputs.<resource>.<field>)", read)
		case !slices.ContainsFunc(pool.Spec.Template.Components, func(c common.ApplicationComponent) bool { return c.Name == path[0] }):
			return nil, fmt.Errorf("spec.credential reads $(%s): the template has no component %s", read, path[0])
		case path[1] == "output" && len(path) < 3, path[1] == "outputs" && len(path) < 4:
			return nil, fmt.Errorf("spec.credential reads $(%s), a whole object: name a field of it", read)
		}
	}
	return all, nil
}

// waits is why a credential can't be worked out yet.
type waits string

func (w waits) Error() string { return string(w) }

// credentialOf works out the credential of m, which reads its components. values are what it read of them.
func (r *Reconciler) credentialOf(ctx context.Context, pool *v1beta1.ClusterPool, has given, m *member) (out *v1beta1.CredentialSpec, values []string, err error) {
	resolve := func(ctx context.Context, all []celengine.Read) (any, error) {
		is, err := r.outputsOf(ctx, m, all)
		if err != nil {
			return nil, err
		}
		for _, read := range all {
			v, _ := sources.LookupPath(is, read.Path)
			empty := v == nil || v == ""
			if empty && !read.Defaulted {
				return nil, waits(fmt.Sprintf("$(%s) has no value yet", read))
			}
			if !empty {
				values = append(values, fmt.Sprint(v))
			}
		}
		return is, nil
	}
	out = &v1beta1.CredentialSpec{}
	err = evaluateWith(ctx, pool.Spec.Template.Spec.Credential, map[string]celengine.Resolver{
		propexpr.ContextIdent:   celengine.Static(reads(pool, has, m.name, m.index)),
		propexpr.ComponentIdent: celengine.ResolverFunc(resolve),
	}, celengine.TreeOptions{OnEvalError: func(expr string, roots []string, err error) error {
		if !slices.Contains(roots, propexpr.ComponentIdent) {
			return err
		}
		// The error may quote a value.
		return waits(fmt.Sprintf("$(%s) can't be worked out from the values there are", expr))
	}}, out)
	var wait waits
	if err != nil && !errors.As(err, &wait) {
		err = without(values, err)
	}
	return out, values, err
}

// credentialProblem is what is wrong with the credential of the template for a member that is not made yet.
func credentialProblem(pool *v1beta1.ClusterPool, over map[string]any) error {
	return evaluateWith(context.Background(), pool.Spec.Template.Spec.Credential, map[string]celengine.Resolver{
		propexpr.ContextIdent:   celengine.Static(over),
		propexpr.ComponentIdent: celengine.Static(celengine.Unknown),
	}, celengine.TreeOptions{Unknown: func(string, bool) (any, error) { return "", nil }}, &map[string]any{})
}

// outputsOf is what the components of m that all reads have on the hub, by component, as output and outputs.
func (r *Reconciler) outputsOf(ctx context.Context, m *member, all []celengine.Read) (map[string]any, error) {
	var list v1beta1.ResourceTrackerList
	if err := r.List(ctx, &list, client.MatchingLabels{oam.LabelAppName: m.app.Name, oam.LabelAppNamespace: m.app.Namespace}); err != nil {
		return nil, err
	}
	trackers := slices.DeleteFunc(list.Items, func(rt v1beta1.ResourceTracker) bool {
		uid := rt.Labels[oam.LabelAppUID]
		return uid != "" && uid != string(m.app.UID)
	})
	slices.SortFunc(trackers, func(a, b v1beta1.ResourceTracker) int {
		return cmp.Compare(b.Spec.ApplicationGeneration, a.Spec.ApplicationGeneration)
	})
	out := map[string]any{}
	for _, read := range all {
		component, as := read.Path[0], ""
		if read.Path[1] == "outputs" {
			as = read.Path[2]
		}
		if !slices.ContainsFunc(m.app.Status.Services, func(s common.ApplicationComponentStatus) bool {
			return s.Name == component && s.Healthy && onHub(s.Cluster)
		}) {
			return nil, waits("component " + component + " is not healthy")
		}
		of, _ := out[component].(map[string]any)
		if of == nil {
			of = map[string]any{"outputs": map[string]any{}}
			out[component] = of
		}
		in, key := of, "output"
		if as != "" {
			in, key = of["outputs"].(map[string]any), as
		}
		if in[key] != nil {
			continue
		}
		mr, err := r.madeAs(ctx, trackers, component, as)
		if err != nil {
			return nil, err
		}
		if mr == nil {
			return nil, waits(fmt.Sprintf("$(%s) has no value yet: component %s has not made it", read, component))
		}
		if isSecret(mr) {
			return nil, waits(fmt.Sprintf("$(%s) is in a Secret, and credential settings are stored in the clear: have the credential provider read it", read))
		}
		// Past the cache, which would otherwise watch every object of this kind.
		live := mr.ToUnstructured()
		if err := r.APIReader.Get(ctx, client.ObjectKeyFromObject(live), live); client.IgnoreNotFound(err) != nil {
			return nil, err
		} else if err != nil {
			return nil, waits(fmt.Sprintf("$(%s) has no value yet: %s is not there", read, mr.DisplayName()))
		}
		in[key] = live.Object
	}
	return out, nil
}

// madeAs is the object that a component has on the hub as its output, or as the one of its outputs called as.
func (r *Reconciler) madeAs(ctx context.Context, trackers []v1beta1.ResourceTracker, component, as string) (*v1beta1.ManagedResource, error) {
	for i := range trackers {
		for j := range trackers[i].Spec.ManagedResources {
			mr := &trackers[i].Spec.ManagedResources[j]
			if mr.Component != component || mr.Deleted || !onHub(mr.Cluster) {
				continue
			}
			called, err := r.labelsOn(ctx, mr)
			if err != nil {
				return nil, err
			}
			if called != nil && called[oam.TraitResource] == as {
				return mr, nil
			}
		}
	}
	return nil, nil
}

// labelsOn are the labels of what mr records, or nil if that is gone. Nothing else of it is read.
func (r *Reconciler) labelsOn(ctx context.Context, mr *v1beta1.ManagedResource) (map[string]string, error) {
	if recorded, err := mr.ToUnstructuredWithData(); err == nil {
		return withLabels(recorded), nil
	}
	is := &metav1.PartialObjectMetadata{}
	is.SetGroupVersionKind(mr.GroupVersionKind())
	if err := r.APIReader.Get(ctx, mr.NamespacedName(), is); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if is.Labels == nil {
		return map[string]string{}, nil
	}
	return is.Labels, nil
}

func withLabels(o *unstructured.Unstructured) map[string]string {
	if l := o.GetLabels(); l != nil {
		return l
	}
	return map[string]string{}
}

func isSecret(mr *v1beta1.ManagedResource) bool {
	gvk := mr.GroupVersionKind()
	return gvk.Group == "" && gvk.Kind == "Secret"
}

func onHub(cluster string) bool { return cluster == "" || cluster == multicluster.ClusterLocalName }

// markOf tells credential settings from others.
func markOf(c *v1beta1.CredentialSpec) (string, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8]), nil
}

// refresh gives m, which has joined, the credential settings its components come to now, and says why it keeps the last.
func (r *Reconciler) refresh(ctx context.Context, pool *v1beta1.ClusterPool, has given, m *member) string {
	// What an older template made does not answer what this one reads.
	if m.outdated || pool.DeletionTimestamp != nil {
		return ""
	}
	if all, err := credentialReads(pool); err != nil || len(all) == 0 {
		return ""
	}
	keeps := func(err error) string { return "keeping its last credential settings: " + err.Error() }
	is, values, err := r.credentialOf(ctx, pool, has, m)
	if err != nil {
		return keeps(err)
	}
	mark, err := markOf(is)
	if err != nil {
		return keeps(err)
	}
	if m.spoke.Annotations[annotationCredential] == mark {
		return ""
	}
	was := m.spoke.DeepCopy()
	next := m.spoke.DeepCopy()
	next.Spec.Credential = *is
	metav1.SetMetaDataAnnotation(&next.ObjectMeta, annotationCredential, mark)
	if err := r.Patch(ctx, next, client.MergeFrom(was)); err != nil {
		return keeps(without(values, err))
	}
	m.spoke = next
	return ""
}

// without is err with none of values in it, as a refusal may quote them.
func without(values []string, err error) error {
	says := err.Error()
	for _, v := range values {
		if strings.Contains(says, v) {
			return errors.New("the settings worked out from its components were refused")
		}
	}
	return err
}
