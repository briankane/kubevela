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
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/util/jsonpath"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	tenancyctrl "github.com/oam-dev/kubevela/pkg/controller/tenancy"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// publishRetry is how soon a template that names something not there yet is looked at again.
const publishRetry = 20 * time.Second

// everything is the one request there is: a pass covers every template.
var everything = reconcile.Request{NamespacedName: client.ObjectKey{Name: "all"}}

// published are the revisions the hub holds, by <namespace>/<name>.
type published struct {
	planes     map[string]*v1beta1.ClusterPlaneRevision
	blueprints map[string]*v1beta1.ClusterBlueprintRevision
}

func loadPublished(ctx context.Context, c client.Reader, opts ...client.ListOption) (published, error) {
	pub := published{planes: map[string]*v1beta1.ClusterPlaneRevision{}, blueprints: map[string]*v1beta1.ClusterBlueprintRevision{}}
	var planes v1beta1.ClusterPlaneRevisionList
	if err := c.List(ctx, &planes, opts...); err != nil {
		return pub, err
	}
	for i := range planes.Items {
		pub.planes[planes.Items[i].Namespace+"/"+planes.Items[i].Name] = &planes.Items[i]
	}
	var blueprints v1beta1.ClusterBlueprintRevisionList
	if err := c.List(ctx, &blueprints, opts...); err != nil {
		return pub, err
	}
	for i := range blueprints.Items {
		pub.blueprints[blueprints.Items[i].Namespace+"/"+blueprints.Items[i].Name] = &blueprints.Items[i]
	}
	return pub, nil
}

// planeVersions are the hashes of a plane's revisions, by version.
func (p published) planeVersions(namespace, name string) map[string]string {
	out := map[string]string{}
	for _, r := range p.planes {
		if r.Namespace == namespace && r.Name == tenancy.RevisionName(name, r.Spec.Version) {
			out[r.Spec.Version] = r.Spec.Hash
		}
	}
	return out
}

// blueprintVersions are the hashes of a blueprint's revisions, by version.
func (p published) blueprintVersions(namespace, name string) map[string]string {
	out := map[string]string{}
	for _, r := range p.blueprints {
		if r.Namespace == namespace && r.Name == tenancy.RevisionName(name, r.Spec.Version) {
			out[r.Spec.Version] = r.Spec.Hash
		}
	}
	return out
}

// plane finds the revision ref names, or the newest published.
func (p published) plane(namespace string, ref v1beta1.BlueprintReference) (*v1beta1.ClusterPlaneRevision, error) {
	name, err := revisionName("ClusterPlane", ref, p.planeVersions(namespace, ref.Name))
	if err != nil {
		return nil, err
	}
	return p.planes[namespace+"/"+name], nil
}

// blueprint finds the revision ref names, or the newest published.
func (p published) blueprint(namespace string, ref v1beta1.BlueprintReference) (*v1beta1.ClusterBlueprintRevision, error) {
	name, err := revisionName("ClusterBlueprint", ref, p.blueprintVersions(namespace, ref.Name))
	if err != nil {
		return nil, err
	}
	return p.blueprints[namespace+"/"+name], nil
}

func revisionName(kind string, ref v1beta1.BlueprintReference, versions map[string]string) (string, error) {
	all := make([]string, 0, len(versions))
	for v := range versions {
		if name := tenancy.RevisionName(ref.Name, v); name == ref.Revision {
			return name, nil
		}
		all = append(all, v)
	}
	if ref.Revision != "" {
		return "", fmt.Errorf("%s %s has no revision %s", kind, ref.Name, ref.Revision)
	}
	newest := tenancy.Newest(all)
	if newest == "" {
		return "", fmt.Errorf("%s %s has no published revision", kind, ref.Name)
	}
	return tenancy.RevisionName(ref.Name, newest), nil
}

// Publisher writes a revision of each ClusterPlane and ClusterBlueprint published.
type Publisher struct {
	Client client.Client
	// Live reads the hub past the cache, whose kinds are not all as up to date as each other.
	Live client.Reader
}

// Reconcile implements reconcile.Reconciler.
func (r *Publisher) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	// Read before the planes, so that a blueprint is never newer than the planes it is given.
	var blueprints v1beta1.ClusterBlueprintList
	if err := r.Client.List(ctx, &blueprints); err != nil {
		return reconcile.Result{}, err
	}
	pub, err := loadPublished(ctx, r.Client)
	if err != nil {
		return reconcile.Result{}, err
	}
	waiting := false
	// By plane, what of it can't be published as it is.
	unpublished := map[client.ObjectKey]string{}
	var planes v1beta1.ClusterPlaneList
	if err := r.Client.List(ctx, &planes); err != nil {
		return reconcile.Result{}, err
	}
	for i := range planes.Items {
		p := &planes.Items[i]
		wait, err := tenancyctrl.Publish(ctx, r.Client, tenancyctrl.Publication{Object: p, Status: &p.Status,
			Version: p.Annotations[v1alpha1.AnnotationPlaneVersion], Hash: tenancy.SpecHash(p.Spec), Published: pub.planeVersions(p.Namespace, p.Name),
			Create: func(at metav1.ObjectMeta, version, hash string) error {
				if err := planeProblem(p.Spec); err != nil {
					return tenancyctrl.Refused(err)
				}
				if err := pub.stageProblem(p); err != nil {
					return tenancyctrl.Refused(err)
				}
				tenantPlanes, rest, err := carried(p.Spec.Components)
				if err == nil {
					err = carriedProblem(p.Namespace, tenantPlanes)
				}
				if err == nil {
					err = outputsProblem(p.Spec.Outputs, rest)
				}
				if err == nil {
					err = sourcesProblem(p.Spec)
				}
				if err == nil {
					err = triggersProblem(p.Spec)
				}
				if err == nil {
					err = readsShared(p.Spec)
				}
				if err != nil {
					return tenancyctrl.Refused(err)
				}
				for _, tp := range tenantPlanes {
					if err := r.carry(ctx, p.Namespace, p.Name, tp); err != nil {
						return err
					}
				}
				spec := *p.Spec.DeepCopy()
				if spec.Components, err = tenancyctrl.Pinned(ctx, r.Client, p.Namespace, spec.Components); err != nil {
					return err
				}
				if err := pinOverrides(ctx, r.Client, p.Namespace, spec.Policies); err != nil {
					return err
				}
				if err := pinSources(ctx, r.Client, p.Namespace, spec.Sources); err != nil {
					return tenancyctrl.WaitsFor("%s", err.Error())
				}
				rev := &v1beta1.ClusterPlaneRevision{ObjectMeta: at, Spec: v1beta1.ClusterPlaneRevisionSpec{Version: version, Hash: hash, Plane: spec}}
				if err := r.Client.Create(ctx, rev); err != nil {
					return err
				}
				pub.planes[rev.Namespace+"/"+rev.Name] = rev
				return nil
			}})
		if err != nil {
			return reconcile.Result{}, err
		}
		waiting = waiting || wait
		if !wait && !meta.IsStatusConditionTrue(p.Status.Conditions, "Published") {
			unpublished[client.ObjectKeyFromObject(p)] = asWritten(p)
		}
	}
	for i := range blueprints.Items {
		b := &blueprints.Items[i]
		wait, err := tenancyctrl.Publish(ctx, r.Client, tenancyctrl.Publication{Object: b, Status: &b.Status,
			Version: b.Annotations[v1alpha1.AnnotationBlueprintVersion], Hash: tenancy.SpecHash(b.Spec), Published: pub.blueprintVersions(b.Namespace, b.Name),
			Create: func(at metav1.ObjectMeta, version, hash string) error {
				err := blueprintProblem(b.Spec)
				if err == nil {
					err = propertiesProblem(b.Spec)
				}
				if err == nil {
					err = requiresProblem(b.Name, b.Spec.Requires)
				}
				if err == nil {
					err = pub.cycleProblem(b.Namespace, b.Name, b.Spec.Requires)
				}
				if err != nil {
					return tenancyctrl.Refused(err)
				}
				spec := *b.Spec.DeepCopy()
				for i := range spec.Planes {
					if spec.Planes[i].Ref.Revision == "" {
						if err := r.planeIsPublished(ctx, client.ObjectKey{Namespace: b.Namespace, Name: spec.Planes[i].Ref.Name}, pub, unpublished); err != nil {
							return err
						}
					}
					rev, err := pub.plane(b.Namespace, spec.Planes[i].Ref)
					if err != nil {
						return tenancyctrl.WaitsFor("%s", err.Error())
					}
					spec.Planes[i].Ref.Revision = rev.Name
				}
				if err := pub.stagesProblem(b.Namespace, spec); err != nil {
					return tenancyctrl.Refused(err)
				}
				if _, err := pub.reads(b.Namespace, spec); err != nil {
					return tenancyctrl.Refused(err)
				}
				rev := &v1beta1.ClusterBlueprintRevision{ObjectMeta: at, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: version, Hash: hash, Blueprint: spec}}
				err = r.Client.Create(ctx, rev)
				if err == nil || apierrors.IsAlreadyExists(err) {
					// The next blueprint may require this one.
					pub.blueprints[rev.Namespace+"/"+rev.Name] = rev
				}
				return err
			}})
		if err != nil {
			return reconcile.Result{}, err
		}
		waiting = waiting || wait
	}
	if waiting {
		return reconcile.Result{RequeueAfter: publishRetry}, nil
	}
	return reconcile.Result{}, nil
}

// planeIsPublished waits for the version of a plane that is still to be published, or that the cache does not have yet: the
// blueprint would keep the version before it for good. One that can't be published as it is holds nothing up.
func (r *Publisher) planeIsPublished(ctx context.Context, key client.ObjectKey, pub published, unpublished map[client.ObjectKey]string) error {
	p := &v1beta1.ClusterPlane{}
	if err := r.Live.Get(ctx, key, p); err != nil {
		return client.IgnoreNotFound(err)
	}
	version := strings.TrimPrefix(p.Annotations[v1alpha1.AnnotationPlaneVersion], "v")
	if pub.planes[key.Namespace+"/"+tenancy.RevisionName(key.Name, version)] != nil || unpublished[key] == asWritten(p) {
		return nil
	}
	if version == "" {
		return tenancyctrl.WaitsFor("ClusterPlane %s has just changed", key.Name)
	}
	return tenancyctrl.WaitsFor("version %s of ClusterPlane %s is not published yet", version, key.Name)
}

// asWritten tells a plane from itself with another version or spec.
func asWritten(p *v1beta1.ClusterPlane) string {
	return p.Annotations[v1alpha1.AnnotationPlaneVersion] + "/" + tenancy.SpecHash(p.Spec)
}

// pinOverrides puts each component and trait type that an override policy names at the version its definition has now,
// looked up from namespace. An override merges into a component or a trait only where both name the same type.
func pinOverrides(ctx context.Context, cli client.Client, namespace string, policies []v1beta1.AppPolicy) error {
	ctx = oamutil.SetNamespaceInCtx(ctx, namespace)
	pin := func(of any, kind types.CapType) (err error) {
		m, _ := of.(map[string]any)
		if typ, _ := m["type"].(string); typ != "" {
			m["type"], err = tenancyctrl.PinnedType(ctx, cli, typ, kind)
		}
		return err
	}
	for i := range policies {
		if policies[i].Type != v1alpha1.OverridePolicyType || policies[i].Properties == nil {
			continue
		}
		var props map[string]any
		if err := json.Unmarshal(policies[i].Properties.Raw, &props); err != nil {
			return tenancyctrl.Refused(fmt.Errorf("policy %s: %w", policies[i].Name, err))
		}
		components, _ := props["components"].([]any)
		for _, c := range components {
			if err := pin(c, types.TypeComponentDefinition); err != nil {
				return err
			}
			m, _ := c.(map[string]any)
			traits, _ := m["traits"].([]any)
			for _, t := range traits {
				if err := pin(t, types.TypeTrait); err != nil {
					return err
				}
			}
		}
		raw, err := json.Marshal(props)
		if err != nil {
			return err
		}
		policies[i].Properties = &runtime.RawExtension{Raw: raw}
	}
	return nil
}

// planeProblem says what is wrong with a plane as written: components that depend on one that is not there or on each
// other, or an output that cannot be read.
func planeProblem(spec v1beta1.ClusterPlaneSpec) error {
	depends := map[string][]string{}
	for _, c := range spec.Components {
		if _, twice := depends[c.Name]; twice {
			return fmt.Errorf("component %s is declared twice", c.Name)
		}
		depends[c.Name] = c.DependsOn
	}
	if err := orderProblem("component", depends); err != nil {
		return err
	}
	if err := clusterplane.InPlaceProblem(spec); err != nil {
		return err
	}
	if err := clusterplane.PlacementProblem(spec); err != nil {
		return err
	}
	return outputsProblem(spec.Outputs, spec.Components)
}

// readsShared refuses a plane that reads what a cluster shares, since not every cluster shares the same.
func readsShared(spec v1beta1.ClusterPlaneSpec) error {
	read, err := clusterrequires.SharedReads(spec)
	if err != nil {
		return err
	}
	if names := slices.Sorted(maps.Keys(read)); len(names) > 0 {
		return fmt.Errorf("a plane can't read $(context.shared.%s): give it a parameter, for the blueprint or the cluster to set", names[0])
	}
	return nil
}

// outputsProblem says which output cannot be read from components.
func outputsProblem(outputs []v1beta1.ClusterPlaneOutput, components []common.ApplicationComponent) error {
	for _, o := range outputs {
		if !slices.ContainsFunc(components, func(c common.ApplicationComponent) bool { return c.Name == o.ValueFrom.Component }) {
			return fmt.Errorf("output %s is read from %s, which is not one of its components on a cluster", o.Name, o.ValueFrom.Component)
		}
		if err := jsonpath.New(o.Name).Parse(pathTemplate(o.ValueFrom.FieldPath)); err != nil {
			return fmt.Errorf("output %s: %w", o.Name, err)
		}
	}
	return nil
}

// blueprintProblem says what is wrong with a blueprint's planes: one there twice, or an order that cannot be followed.
func blueprintProblem(spec v1beta1.ClusterBlueprintSpec) error {
	depends, refs := map[string][]string{}, map[string]string{}
	for _, p := range spec.Planes {
		depends[p.Name] = p.DependsOn
		if other, ok := refs[p.Ref.Name]; ok {
			return fmt.Errorf("planes %s and %s are the same plane, %s", other, p.Name, p.Ref.Name)
		}
		refs[p.Ref.Name] = p.Name
	}
	return orderProblem("plane", depends)
}

// orderProblem says which name depends on one that is not there, or on itself through others.
func orderProblem(what string, depends map[string][]string) error {
	done := map[string]bool{}
	var visit func(name string, path []string) error
	visit = func(name string, path []string) error {
		if slices.Contains(path, name) {
			return fmt.Errorf("%s %s depends on itself, through %v", what, name, path[slices.Index(path, name):])
		}
		if done[name] {
			return nil
		}
		for _, d := range depends[name] {
			if _, ok := depends[d]; !ok {
				return fmt.Errorf("%s %s depends on %s, which is not there", what, name, d)
			}
			if err := visit(d, append(slices.Clone(path), name)); err != nil {
				return err
			}
		}
		done[name] = true
		return nil
	}
	for name := range depends {
		if err := visit(name, nil); err != nil {
			return err
		}
	}
	return nil
}

// inOrder are the planes with each after those it depends on. A published blueprint has no cycle.
func inOrder(all []v1beta1.ClusterBlueprintPlane) []v1beta1.ClusterBlueprintPlane {
	out, done := make([]v1beta1.ClusterBlueprintPlane, 0, len(all)), map[string]bool{}
	var visit func(p v1beta1.ClusterBlueprintPlane)
	visit = func(p v1beta1.ClusterBlueprintPlane) {
		if done[p.Name] {
			return
		}
		done[p.Name] = true
		for _, o := range all {
			if slices.Contains(p.DependsOn, o.Name) {
				visit(o)
			}
		}
		out = append(out, p)
	}
	for _, p := range all {
		visit(p)
	}
	return out
}

// SetupWithManager watches the templates and their revisions.
func (r *Publisher) SetupWithManager(mgr ctrl.Manager) error {
	all := velaaccess.OnePass(everything)
	return ctrl.NewControllerManagedBy(mgr).Named("clusterblueprint-publish").
		Watches(&v1beta1.ClusterPlane{}, all).
		Watches(&v1beta1.ClusterBlueprint{}, all).
		Watches(&v1beta1.ClusterPlaneRevision{}, all).
		Watches(&v1beta1.ClusterBlueprintRevision{}, all).
		Watches(&v1alpha1.TenantPlaneRevision{}, all).
		Complete(r)
}
