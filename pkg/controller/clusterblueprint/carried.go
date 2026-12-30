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

package clusterblueprint

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	tenancyctrl "github.com/oam-dev/kubevela/pkg/controller/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// LabelCarriedBy is on a TenantPlane that a ClusterPlane carries, and names the ClusterPlane.
const LabelCarriedBy = "cluster.oam.dev/carried-by"

// objectsType is the component type whose objects are read for TenantPlanes.
const objectsType = "k8s-objects"

const tenantPlaneKind = "TenantPlane"

// carried splits a plane's components into the TenantPlanes among their objects, which are for the hub, and the rest, which
// is for clusters. A TenantPlane is taken as it is written: the expressions in it are its own.
func carried(components []common.ApplicationComponent) ([]*v1alpha1.TenantPlane, []common.ApplicationComponent, error) {
	var out []*v1alpha1.TenantPlane
	rest, gone := make([]common.ApplicationComponent, 0, len(components)), map[string]bool{}
	for _, c := range components {
		if name, _, _ := strings.Cut(c.Type, "@"); name != objectsType || c.Properties == nil {
			rest = append(rest, c)
			continue
		}
		var props map[string]json.RawMessage
		var objects []json.RawMessage
		if json.Unmarshal(c.Properties.Raw, &props) != nil || json.Unmarshal(props["objects"], &objects) != nil {
			// The definition says what is wrong with it.
			rest = append(rest, c)
			continue
		}
		var others []json.RawMessage
		for _, raw := range objects {
			var is metav1.TypeMeta
			if json.Unmarshal(raw, &is) != nil || !isTenantPlane(is.GroupVersionKind()) {
				others = append(others, raw)
				continue
			}
			tp := &v1alpha1.TenantPlane{}
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			if err := dec.Decode(tp); err != nil {
				return nil, nil, fmt.Errorf("component %s: the TenantPlane: %w", c.Name, err)
			}
			out = append(out, tp)
		}
		switch {
		case len(others) == len(objects):
		case len(others) == 0:
			gone[c.Name] = true
			continue
		default:
			c = *c.DeepCopy()
			var err error
			if props["objects"], err = json.Marshal(others); err != nil {
				return nil, nil, err
			}
			if c.Properties.Raw, err = json.Marshal(props); err != nil {
				return nil, nil, err
			}
		}
		rest = append(rest, c)
	}
	for i := range rest {
		if slices.ContainsFunc(rest[i].DependsOn, func(d string) bool { return gone[d] }) {
			rest[i].DependsOn = slices.DeleteFunc(slices.Clone(rest[i].DependsOn), func(d string) bool { return gone[d] })
		}
	}
	return out, rest, nil
}

func isTenantPlane(gvk schema.GroupVersionKind) bool {
	return gvk.Group == v1alpha1.Group && gvk.Kind == tenantPlaneKind
}

// carriedProblem says what is wrong with the TenantPlanes a plane in namespace carries.
func carriedProblem(namespace string, all []*v1alpha1.TenantPlane) error {
	seen := map[string]bool{}
	for _, tp := range all {
		switch {
		case tp.Name == "":
			return fmt.Errorf("a TenantPlane has no name")
		case seen[tp.Name]:
			return fmt.Errorf("TenantPlane %s is declared twice", tp.Name)
		case cmp.Or(tp.Namespace, namespace) != namespace:
			return fmt.Errorf("TenantPlane %s is for namespace %s, and one that a ClusterPlane carries goes beside it, in %s", tp.Name, tp.Namespace, namespace)
		}
		if _, err := semver.StrictNewVersion(carriedVersion(tp)); err != nil {
			return fmt.Errorf("TenantPlane %s needs the annotation %s, with a semantic version such as 1.2.0", tp.Name, v1alpha1.AnnotationPlaneVersion)
		}
		seen[tp.Name] = true
	}
	return nil
}

func carriedVersion(tp *v1alpha1.TenantPlane) string {
	return strings.TrimPrefix(tp.Annotations[v1alpha1.AnnotationPlaneVersion], "v")
}

// carry puts a TenantPlane that the ClusterPlane by carries on the hub, and waits until its version is published there. It
// stays when the ClusterPlane no longer carries it: blueprints may name it.
func (r *Publisher) carry(ctx context.Context, namespace, by string, tp *v1alpha1.TenantPlane) error {
	version := carriedVersion(tp)
	live := &v1alpha1.TenantPlane{}
	err := r.Client.Get(ctx, client.ObjectKey{Namespace: namespace, Name: tp.Name}, live)
	if client.IgnoreNotFound(err) != nil {
		return err
	}
	there := err == nil
	if there && live.Labels[LabelCarriedBy] != by {
		return tenancyctrl.Refused(fmt.Errorf("there is a TenantPlane %s that this ClusterPlane does not carry: delete it, or label it %s=%s to hand it over", tp.Name, LabelCarriedBy, by))
	}
	want := live.DeepCopy()
	want.Namespace, want.Name, want.Spec = namespace, tp.Name, *tp.Spec.DeepCopy()
	want.Labels, want.Annotations = with(want.Labels, tp.Labels), with(want.Annotations, tp.Annotations)
	want.Labels[LabelCarriedBy] = by
	write := func(o *v1alpha1.TenantPlane, dry ...string) error {
		if there {
			return r.Client.Update(ctx, o, &client.UpdateOptions{DryRun: dry})
		}
		return r.Client.Create(ctx, o, &client.CreateOptions{DryRun: dry})
	}
	// A published version is known by the spec as the API server keeps it, with its defaults.
	kept := want.DeepCopy()
	if err := write(kept, "All"); err != nil {
		return carryError(tp.Name, err)
	}
	rev := &v1alpha1.TenantPlaneRevision{}
	err = r.Client.Get(ctx, client.ObjectKey{Namespace: namespace, Name: tenancy.RevisionName(tp.Name, version)}, rev)
	switch {
	case client.IgnoreNotFound(err) != nil:
		return err
	case err == nil && rev.Spec.Hash != tenancy.SpecHash(kept.Spec):
		return tenancyctrl.Refused(fmt.Errorf("TenantPlane %s %s is published with another spec: a change needs a new version", tp.Name, version))
	case err == nil && there:
		return nil
	}
	if !there || !equality.Semantic.DeepEqual(live, kept) {
		if err := write(want); err != nil {
			return carryError(tp.Name, err)
		}
	}
	return tenancyctrl.WaitsFor("TenantPlane %s %s is not published yet", tp.Name, version)
}

// carryError tells what the API server will not take from what may work the next time.
func carryError(name string, err error) error {
	switch {
	case apierrors.IsInvalid(err), apierrors.IsForbidden(err), apierrors.IsBadRequest(err):
		return tenancyctrl.Refused(fmt.Errorf("TenantPlane %s: %w", name, err))
	case apierrors.IsAlreadyExists(err), apierrors.IsConflict(err):
		return tenancyctrl.WaitsFor("TenantPlane %s changed meanwhile", name)
	}
	return err
}

// with is base with over laid on it.
func with(base, over map[string]string) map[string]string {
	out := make(map[string]string, len(base)+len(over)+1)
	for _, m := range []map[string]string{base, over} {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}
