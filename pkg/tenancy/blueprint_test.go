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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func props(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

func tenantFollowing(name string, ref *v1alpha1.BlueprintRef, values string) *v1alpha1.Tenant {
	t := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{BlueprintRef: ref}}
	if values != "" {
		t.Spec.Values = props(values)
	}
	return t
}

func TestFollow(t *testing.T) {
	named := func(n string) *v1alpha1.BlueprintRef { return &v1alpha1.BlueprintRef{Name: n} }
	def := named("standard")
	acme, bare := tenantFollowing("acme", nil, `{"quotas":{"cpu":"30"}}`), tenantFollowing("payments", nil, `{"quotas":{"cpu":"50"}}`)
	own := tenantFollowing("payments", named("pci"), `{"quotas":{"cpu":"50"}}`)

	require.Nil(t, Follow([]*v1alpha1.Tenant{acme}, nil), "no default, none named")
	require.Nil(t, Follow([]*v1alpha1.Tenant{tenantFollowing("vela-system", nil, "")}, def), "the Platform never takes the default")

	f := Follow([]*v1alpha1.Tenant{acme, bare}, def)
	require.Equal(t, "standard", f.Ref.Name)
	require.Equal(t, "vela-system", f.Ref.Namespace)
	require.Equal(t, FromDefault, f.From)
	require.Equal(t, "acme", f.Top, "a child shares what is set up once for the one above")
	require.Len(t, f.Values, 2, "values travel down the chain")

	f = Follow([]*v1alpha1.Tenant{acme, own}, def)
	require.Equal(t, "pci", f.Ref.Name, "the nearest replaces, rather than adds")
	require.Equal(t, "payments", f.From)
	require.Equal(t, "payments", f.Top)
	require.Len(t, f.Values, 1, "values start again where a blueprint is named")
}

func quotas() *v1alpha1.TenantPlaneRevision {
	return &v1alpha1.TenantPlaneRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "quotas-v2.0.0"}, Spec: v1alpha1.TenantPlaneRevisionSpec{Version: "2.0.0",
		Plane: v1alpha1.TenantPlaneSpec{Parameter: `cpu: *"20" | string, tags: *["a"] | [...string], more?: {x?: int, y?: int}`, Scopes: v1alpha1.PlaneScopes{
			Tenant:      &v1alpha1.PlaneScope{Components: []common.ApplicationComponent{{Name: "index", Type: "cm", Properties: props(`{"folder":"$(context.tenant.name)"}`)}}},
			Destination: &v1alpha1.PlaneScope{Components: []common.ApplicationComponent{{Name: "quota", Type: "cm", Properties: props(`{"cpu":"$(parameter.cpu)","path":"$(context.tenant.path)","at":"$(context.project.name) on $(context.destination.cluster)"}`)}}},
		}}}}
}

func blueprintRevision(version string, planes ...v1alpha1.BlueprintPlane) *v1alpha1.TenantBlueprintRevision {
	return &v1alpha1.TenantBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: RevisionName("standard", version)},
		Spec: v1alpha1.TenantBlueprintRevisionSpec{Version: version, Blueprint: v1alpha1.TenantBlueprintSpec{Planes: planes}}}
}

func published(planes []*v1alpha1.TenantPlaneRevision, blueprints ...*v1alpha1.TenantBlueprintRevision) Published {
	p := Published{Planes: map[string]*v1alpha1.TenantPlaneRevision{}, Blueprints: map[string]*v1alpha1.TenantBlueprintRevision{}}
	for _, r := range planes {
		p.Planes[r.Namespace+"/"+r.Name] = r
	}
	for _, r := range blueprints {
		p.Blueprints[r.Namespace+"/"+r.Name] = r
	}
	return p
}

func TestPublishedRevisions(t *testing.T) {
	other := blueprintRevision("9.0.0")
	other.Name = "standard-v2-v9.0.0" // blueprint standard-v2, not standard
	p := published(nil, blueprintRevision("1.9.0"), blueprintRevision("1.10.0"), other)
	ref := v1alpha1.BlueprintRef{Name: "standard", Namespace: "vela-system"}
	got, err := p.Blueprint(ref)
	require.NoError(t, err)
	require.Equal(t, "standard-v1.10.0", got.Name, "the newest by semver")
	ref.Revision = "standard-v1.9.0"
	got, err = p.Blueprint(ref)
	require.NoError(t, err)
	require.Equal(t, "1.9.0", got.Spec.Version)
	ref.Revision = "standard-v2-v9.0.0"
	_, err = p.Blueprint(ref)
	require.ErrorContains(t, err, "no revision", "another blueprint's revision")
	_, err = p.Blueprint(v1alpha1.BlueprintRef{Name: "none", Namespace: "vela-system"})
	require.ErrorContains(t, err, "no published revision")
}

func TestPlaneValues(t *testing.T) {
	ref := v1alpha1.PlaneRef{Name: "quotas", Revision: "quotas-v2.0.0"}
	rev := blueprintRevision("1.0.0", v1alpha1.BlueprintPlane{Name: "quotas", Ref: ref, Values: props(`{"cpu":"30","more":{"x":1,"y":1}}`)})
	p := published([]*v1alpha1.TenantPlaneRevision{quotas()}, rev)
	params := func(values ...string) (map[string]any, error) {
		f := &Following{}
		for _, v := range values {
			f.Values = append(f.Values, props(v))
		}
		pl := p.For(rev, f)[0]
		require.Equal(t, "vela-system.quotas", pl.ID)
		return pl.Params, pl.Err
	}
	got, err := params()
	require.NoError(t, err)
	require.Equal(t, map[string]any{"cpu": "30", "tags": []any{"a"}, "more": map[string]any{"x": 1.0, "y": 1.0}}, got)
	got, err = params(`{"quotas":{"cpu":"40","tags":["b","c"]}}`, `{"quotas":{"cpu":"50","more":{"y":2}},"gone":{"z":1}}`)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"cpu": "50", "tags": []any{"b", "c"}, "more": map[string]any{"x": 1.0, "y": 2.0}}, got,
		"the nearest Tenant wins, objects merge, lists replace")
	_, err = params(`{"quotas":{"cpu":7}}`)
	require.ErrorContains(t, err, "cpu: ", "which value")
	require.ErrorContains(t, err, "mismatched types int and string", "and why")
	_, err = params(`{"quotas":{"cpuu":"7"}}`)
	require.ErrorContains(t, err, "cpuu", "a value the plane does not have")

	got, err = planeParameter("// +usage=CPU\ncpu: *\"20\" | string // for each destination", nil)
	require.NoError(t, err, "a comment on the last line ends there")
	require.Equal(t, map[string]any{"cpu": "20"}, got)

	missing := blueprintRevision("1.0.0", v1alpha1.BlueprintPlane{Name: "quotas", Ref: v1alpha1.PlaneRef{Name: "quotas", Revision: "quotas-v9.0.0"}})
	require.ErrorContains(t, p.For(missing, &Following{})[0].Err, "no revision quotas-v9.0.0")
}

func TestPlanePlaces(t *testing.T) {
	acme, payments := tenantFollowing("acme", nil, ""), tenantFollowing("payments", nil, "")
	project := func(tenant, name string, phase v1alpha1.NamespacePhase, at ...string) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-" + tenant, Name: name}, Status: v1alpha1.ProjectStatus{Phase: phase, Destinations: at}}
	}
	projects := []*v1alpha1.Project{project("payments", "api", v1alpha1.NamespaceReady, "eu/payments-api-prod"),
		project("payments", "new", v1alpha1.NamespacePending), project("acme", "shared", v1alpha1.NamespaceReady)}
	chain := []*v1alpha1.Tenant{acme, payments}
	f := Follow(chain, &v1alpha1.BlueprintRef{Name: "standard"})
	list := func(ps []PlanePlace) (out []string) {
		for _, p := range ps {
			out = append(out, string(p.Scope)+" "+p.String())
		}
		return out
	}
	places := PlanePlaces(chain, f, projects, "vela-tenant-payments")
	require.Equal(t, []string{"project local/payments-api", "destination local/payments-api", "destination eu/payments-api-prod"}, list(places))
	require.Equal(t, []string{"tenant local/vela-tenant-acme", "project local/acme-shared", "destination local/acme-shared"},
		list(PlanePlaces(chain[:1], Follow(chain[:1], &v1alpha1.BlueprintRef{Name: "standard"}), projects, "vela-tenant-acme")))

	pl := Plane{Name: "quotas", Revision: quotas(), Params: map[string]any{"cpu": "50"}}
	got, err := pl.Components(places[2])
	require.NoError(t, err)
	var p map[string]any
	require.NoError(t, json.Unmarshal(got[0].Properties.Raw, &p))
	require.Equal(t, map[string]any{"cpu": "50", "path": []any{"acme", "payments"}, "at": "api on eu"}, p)
	got, err = pl.Components(places[0])
	require.NoError(t, err)
	require.Empty(t, got, "a scope the plane does not use")
}

func TestBlueprintProblem(t *testing.T) {
	plane := func(name, ref string, after ...string) v1alpha1.BlueprintPlane {
		return v1alpha1.BlueprintPlane{Name: name, Ref: v1alpha1.PlaneRef{Name: ref, Revision: ref + "-v1.0.0"}, DependsOn: after}
	}
	problem := func(ps ...v1alpha1.BlueprintPlane) error {
		return BlueprintProblem(v1alpha1.TenantBlueprintSpec{Planes: ps}, "vela-system")
	}
	require.NoError(t, problem())
	require.NoError(t, problem(plane("a", "a", "b", "c"), plane("b", "b", "c"), plane("c", "c")))
	require.ErrorContains(t, problem(plane("a", "a", "b"), plane("b", "b", "a")), "a > b > a")
	require.ErrorContains(t, problem(plane("a", "a", "x")), "x, which is not in the blueprint")
	require.ErrorContains(t, problem(plane("a", "q"), plane("b", "q")), "the same plane")
}

func TestABlueprintIsChosenOnlyWhereItsPlanesTakeTheValues(t *testing.T) {
	rev := blueprintRevision("1.0.0", v1alpha1.BlueprintPlane{Name: "quotas", Ref: v1alpha1.PlaneRef{Name: "quotas", Revision: "quotas-v2.0.0"}})
	p := published([]*v1alpha1.TenantPlaneRevision{quotas()}, rev)
	standard := &v1alpha1.BlueprintRef{Name: "standard"}
	acme, was := tenantFollowing("acme", nil, ""), tenantFollowing("payments", &v1alpha1.BlueprintRef{Name: "old"}, `{"gone":{"a":1}}`)
	level := []*v1alpha1.Tenant{acme, was}
	cpu := map[string]map[string]any{"quotas": {"cpu": "50"}}

	got, err := p.Choose(level, nil, standard, cpu)
	require.NoError(t, err)
	require.Equal(t, standard, got.Spec.BlueprintRef)
	require.JSONEq(t, `{"quotas":{"cpu":"50"}}`, string(got.Spec.Values.Raw))
	require.Equal(t, "old", was.Spec.BlueprintRef.Name, "what was given is left as it was")
	got, err = p.Choose(level, standard, nil, cpu)
	require.NoError(t, err, "values of its own over the hub's default")
	require.Nil(t, got.Spec.BlueprintRef)
	got, err = p.Choose(level, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, got.Spec.Values)

	for want, c := range map[string]struct {
		ref    *v1alpha1.BlueprintRef
		values map[string]map[string]any
	}{
		"no published revision":            {&v1alpha1.BlueprintRef{Name: "none"}, nil},
		"has no plane mesh":                {standard, map[string]map[string]any{"mesh": {"on": true}}},
		"plane quotas: ":                   {standard, map[string]map[string]any{"quotas": {"cpu": 5}}},
		"follows no blueprint, so there i": {nil, cpu},
	} {
		_, err := p.Choose(level, nil, c.ref, c.values)
		require.ErrorContains(t, err, want)
	}
}
