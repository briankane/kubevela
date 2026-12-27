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

package tenancy

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// CheckOptions say which blueprint to check, for which Tenants.
type CheckOptions struct {
	// Ref is a published blueprint, its newest revision where it names none.
	Ref v1alpha1.BlueprintRef
	// Blueprint is one as written, checked in place of Ref, with Planes as if they were published.
	Blueprint *v1alpha1.TenantBlueprint
	Planes    []*v1alpha1.TenantPlane
	// Tenants are who to check it for, as if they followed it. With none it is those that do.
	Tenants []string
}

// Finding is something a check says of a plane, in the places it is so.
type Finding struct {
	Tenant string `json:"tenant,omitempty"`
	Plane  string `json:"plane,omitempty"`
	// Problem is set for what would stop the plane, and not for a warning.
	Problem bool     `json:"problem"`
	Message string   `json:"message"`
	Places  []string `json:"places,omitempty"`
}

// Report is what a check found. Nothing on any cluster is changed by one.
type Report struct {
	Blueprint string    `json:"blueprint"`
	Tenants   []string  `json:"tenants"`
	Planes    int       `json:"planes"`
	Places    int       `json:"places"`
	Findings  []Finding `json:"findings"`
}

// Problems are how many findings would stop a plane.
func (r *Report) Problems() int {
	n := 0
	for _, f := range r.Findings {
		if f.Problem {
			n++
		}
	}
	return n
}

func (r *Report) add(problem bool, tenant, plane, place, message string) {
	i := slices.IndexFunc(r.Findings, func(f Finding) bool {
		return f.Tenant == tenant && f.Plane == plane && f.Message == message && f.Problem == problem
	})
	if i < 0 {
		r.Findings, i = append(r.Findings, Finding{Tenant: tenant, Plane: plane, Problem: problem, Message: message}), len(r.Findings)
	}
	if place != "" && !slices.Contains(r.Findings[i].Places, place) {
		r.Findings[i].Places = append(r.Findings[i].Places, place)
	}
}

// draftVersion is the version of a blueprint in a file that has none.
const draftVersion = "0.0.0-draft"

// CheckBlueprint renders a blueprint for each Tenant as its setup would and says what would go wrong. It reads as whoever
// c is, and what they may not read is a warning.
func CheckBlueprint(ctx context.Context, c client.Client, o CheckOptions) (*Report, error) {
	s := &Setup{Client: c}
	st, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	pub, err := tenancy.LoadPublished(ctx, c)
	if err != nil {
		return nil, err
	}
	for _, p := range o.Planes {
		version := p.Annotations[v1alpha1.AnnotationPlaneVersion]
		if version == "" {
			return nil, fmt.Errorf("plane %s has no %s annotation, which is what a blueprint names it by", p.Name, v1alpha1.AnnotationPlaneVersion)
		}
		p = p.DeepCopy()
		p.Namespace = cmp.Or(p.Namespace, oam.SystemDefinitionNamespace)
		// One that cannot be published yet is rendered as written, which says why.
		if spec, err := (&Publisher{Client: c}).pinned(ctx, p); err == nil {
			p.Spec = *spec
		}
		rev := &v1alpha1.TenantPlaneRevision{Spec: v1alpha1.TenantPlaneRevisionSpec{Version: version, Plane: p.Spec}}
		rev.Namespace, rev.Name = p.Namespace, tenancy.RevisionName(p.Name, version)
		pub.Planes[rev.Namespace+"/"+rev.Name] = rev
	}
	if b := o.Blueprint; b != nil {
		if err := tenancy.BlueprintProblem(b.Spec, cmp.Or(b.Namespace, oam.SystemDefinitionNamespace)); err != nil {
			return nil, err
		}
		version := cmp.Or(b.Annotations[v1alpha1.AnnotationBlueprintVersion], draftVersion)
		rev := &v1alpha1.TenantBlueprintRevision{Spec: v1alpha1.TenantBlueprintRevisionSpec{Version: version, Blueprint: b.Spec}}
		rev.Namespace, rev.Name = cmp.Or(b.Namespace, oam.SystemDefinitionNamespace), tenancy.RevisionName(b.Name, version)
		pub.Blueprints[rev.Namespace+"/"+rev.Name] = rev
		o.Ref = v1alpha1.BlueprintRef{Name: b.Name, Namespace: rev.Namespace, Revision: rev.Name}
	}
	o.Ref.Namespace = cmp.Or(o.Ref.Namespace, oam.SystemDefinitionNamespace)
	rev, err := pub.Blueprint(o.Ref)
	if err != nil {
		return nil, err
	}
	def, err := tenancy.DefaultBlueprint(ctx, c)
	if err != nil {
		return nil, err
	}
	follows := func(f *tenancy.Following) bool {
		return f != nil && f.Ref.Name == o.Ref.Name && f.Ref.Namespace == o.Ref.Namespace
	}
	names := o.Tenants
	if len(names) == 0 {
		for _, name := range slices.Sorted(maps.Keys(st.tenants)) {
			if follows(tenancy.Follow(roles.Chain(name, st.tenants), def)) {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			return nil, fmt.Errorf("no Tenant follows blueprint %s/%s: name one to check it for", o.Ref.Namespace, o.Ref.Name)
		}
	}
	out := &Report{Blueprint: rev.Namespace + "/" + rev.Name, Tenants: names, Planes: len(rev.Spec.Blueprint.Planes), Findings: []Finding{}}
	for _, p := range rev.Spec.Blueprint.Planes {
		checkKept(out, p.Name, pub.Planes[cmp.Or(p.Ref.Namespace, rev.Namespace)+"/"+p.Ref.Revision])
	}
	away := map[string]bool{}
	for _, name := range names {
		t := st.tenants[name]
		if t == nil {
			return nil, fmt.Errorf("there is no Tenant %s", name)
		}
		chain := slices.Clone(roles.Chain(name, st.tenants))
		f := tenancy.Follow(chain, def)
		if !follows(f) {
			t = t.DeepCopy()
			t.Spec.BlueprintRef = &o.Ref
			chain[len(chain)-1] = t
			f = tenancy.Follow(chain, def)
		}
		shared := cmp.Or(t.Status.Namespace, tenancy.TenantNamespace(name))
		places := tenancy.PlanePlaces(chain, f, st.projects, shared)
		distinct := map[string]bool{}
		for _, at := range places {
			distinct[at.String()] = true
		}
		out.Places += len(distinct)
		for _, p := range strayValues(rev, f) {
			out.add(false, name, "", "", "values for "+p+", which is not a plane of the blueprint")
		}
		units := s.render(ctx, pub.For(rev, f), places, &applied{}, nil)
		conflicts(units)
		for _, u := range units {
			if u.reason != "" {
				out.add(true, name, u.plane.Name, u.place.String(), u.message)
				continue
			}
			if u.warning != "" {
				out.add(false, name, u.plane.Name, u.place.String(), u.warning)
			}
			s.checkTaken(ctx, out, u, away)
		}
		checkQuotas(out, name, units)
	}
	for i := range out.Findings {
		slices.Sort(out.Findings[i].Places)
	}
	slices.SortStableFunc(out.Findings, func(a, b Finding) int {
		if a.Problem != b.Problem {
			return map[bool]int{true: -1, false: 1}[a.Problem]
		}
		return cmp.Or(strings.Compare(a.Tenant, b.Tenant), strings.Compare(a.Plane, b.Plane))
	})
	return out, nil
}

// checkKept says which definitions a plane takes the latest of, since a change to one then reaches Tenants by itself.
func checkKept(out *Report, plane string, rev *v1alpha1.TenantPlaneRevision) {
	if rev == nil {
		return
	}
	_ = eachType(&rev.Spec.Plane, func(typ *string, kind velatypes.CapType) error {
		if !kept(*typ) {
			of := map[velatypes.CapType]string{velatypes.TypeComponentDefinition: "component", velatypes.TypeTrait: "trait"}[kind]
			out.add(false, "", "", "", fmt.Sprintf("plane %s keeps no version of %s definition %s, so a change to it reaches Tenants with no new version of the plane", plane, of, *typ))
		}
		return nil
	})
}

// strayValues are the names a Tenant sets values for that the blueprint has no plane of.
func strayValues(rev *v1alpha1.TenantBlueprintRevision, f *tenancy.Following) []string {
	stray := map[string]bool{}
	for _, v := range f.Values {
		var by map[string]any
		if json.Unmarshal(v.Raw, &by) != nil {
			continue
		}
		for name := range by {
			if !slices.ContainsFunc(rev.Spec.Blueprint.Planes, func(p v1alpha1.BlueprintPlane) bool { return p.Name == name }) {
				stray[name] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(stray))
}

// lookFor bounds each look at a cluster.
const lookFor = 10 * time.Second

// checkTaken says which of a unit's objects are there and are not a plane's to change. away are the clusters that did not
// answer, which are not asked again.
func (r *Setup) checkTaken(ctx context.Context, out *Report, u *unit, away map[string]bool) {
	tenant := u.place.Info.Tenant.Name
	look := func(o *unstructured.Unstructured) (*unstructured.Unstructured, error) {
		ctx, cancel := context.WithTimeout(multicluster.ContextWithClusterName(ctx, u.place.Cluster), lookFor)
		defer cancel()
		live := &unstructured.Unstructured{}
		live.SetGroupVersionKind(o.GroupVersionKind())
		return live, r.Client.Get(ctx, client.ObjectKeyFromObject(o), live)
	}
	for _, c := range u.components {
		for _, o := range c.Objects {
			if away[u.place.Cluster] {
				return
			}
			live, err := look(o)
			switch {
			case apierrors.IsNotFound(err):
			case apierrors.IsForbidden(err) || meta.IsNoMatchError(err):
				out.add(false, tenant, u.plane.Name, u.place.String(), fmt.Sprintf("could not look for the %s %s: %s", o.GetKind(), o.GetName(), err.Error()))
			case err != nil:
				away[u.place.Cluster] = true
				out.add(false, "", "", "", fmt.Sprintf("cluster %s does not answer, so what is there already was not looked at: %s", u.place.Cluster, err.Error()))
			case live.GetLabels()[tenancy.LabelPlane] == "" && !leftBehind(u)(live):
				out.add(true, tenant, u.plane.Name, u.place.String(), fmt.Sprintf("the %s %s is there already and is not a plane's, so it is not taken over", o.GetKind(), o.GetName()))
			}
		}
	}
}

// checkQuotas says where a quota counts cpu or memory limits and no plane gives pods a default for them, since the API
// server then refuses every pod that sets none.
func checkQuotas(out *Report, tenant string, units []*unit) {
	type quota struct {
		u         *unit
		name      string
		resources []corev1.ResourceName
	}
	quotas, defaults := map[string][]quota{}, map[string]map[corev1.ResourceName]bool{}
	for _, u := range units {
		for _, c := range u.components {
			for _, o := range c.Objects {
				at := u.place.Cluster + "/" + o.GetNamespace()
				switch {
				case o.GetKind() == "ResourceQuota" && o.GetAPIVersion() == "v1":
					q := &corev1.ResourceQuota{}
					if runtime.DefaultUnstructuredConverter.FromUnstructured(o.Object, q) != nil {
						continue
					}
					found := quota{u: u, name: o.GetName()}
					for _, r := range []corev1.ResourceName{corev1.ResourceCPU, corev1.ResourceMemory} {
						if _, ok := q.Spec.Hard["limits."+r]; ok {
							found.resources = append(found.resources, r)
						}
					}
					quotas[at] = append(quotas[at], found)
				case o.GetKind() == "LimitRange" && o.GetAPIVersion() == "v1":
					l := &corev1.LimitRange{}
					if runtime.DefaultUnstructuredConverter.FromUnstructured(o.Object, l) != nil {
						continue
					}
					for _, item := range l.Spec.Limits {
						if item.Type != corev1.LimitTypeContainer {
							continue
						}
						if defaults[at] == nil {
							defaults[at] = map[corev1.ResourceName]bool{}
						}
						for r := range item.Default {
							defaults[at][r] = true
						}
						// The API server defaults a limit to the largest allowed.
						for r := range item.Max {
							defaults[at][r] = true
						}
					}
				}
			}
		}
	}
	for at, found := range quotas {
		for _, q := range found {
			var missing []string
			for _, r := range q.resources {
				if !defaults[at][r] {
					missing = append(missing, string(r))
				}
			}
			if len(missing) > 0 {
				it := "it"
				if len(missing) > 1 {
					it = "them"
				}
				out.add(false, tenant, q.u.plane.Name, q.u.place.String(),
					fmt.Sprintf("the quota %s limits %s and nothing gives pods a default for %s, so one that sets none is refused", q.name, strings.Join(missing, " and "), it))
			}
		}
	}
}
