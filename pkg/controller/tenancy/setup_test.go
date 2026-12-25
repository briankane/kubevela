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
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/kubevela/pkg/cue/cuex"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func raw(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

// cmTemplate makes a ConfigMap, healthy at once unless slow, which waits for an annotation.
const cmTemplate = `
output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: parameter.name, data: parameter.data, if parameter.namespace != _|_ {metadata: namespace: parameter.namespace}}
parameter: {namespace?: string, name: *context.name | string, data: *{} | {[string]: string}, slow: *false | bool}`

const cmHealth = `isHealth: parameter.slow == _|_ || context.output.metadata.annotations.ok != _|_`

func cm(name, props string, after ...string) common.ApplicationComponent {
	return common.ApplicationComponent{Name: name, Type: "cm", Properties: raw(props), DependsOn: after}
}

func scope(cs ...common.ApplicationComponent) *v1alpha1.PlaneScope {
	return &v1alpha1.PlaneScope{Components: cs}
}

func plane(name, version, parameter string, scopes v1alpha1.PlaneScopes) *v1alpha1.TenantPlane {
	return &v1alpha1.TenantPlane{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, Annotations: map[string]string{v1alpha1.AnnotationPlaneVersion: version}},
		Spec: v1alpha1.TenantPlaneSpec{Parameter: parameter, Scopes: scopes}}
}

func inBlueprint(name, version string, after ...string) v1alpha1.BlueprintPlane {
	return v1alpha1.BlueprintPlane{Name: name, Ref: v1alpha1.PlaneRef{Name: name, Revision: tenancy.RevisionName(name, version)}, DependsOn: after}
}

func blueprint(name, version string, planes ...v1alpha1.BlueprintPlane) *v1alpha1.TenantBlueprint {
	return &v1alpha1.TenantBlueprint{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, Annotations: map[string]string{v1alpha1.AnnotationBlueprintVersion: version}},
		Spec: v1alpha1.TenantBlueprintSpec{Planes: planes}}
}

func anywhere(clusters ...string) []v1alpha1.DestinationSelector {
	return []v1alpha1.DestinationSelector{{Clusters: clusters, Envs: []string{"*"}}}
}

type setupEnv struct {
	*env
	setup   *Setup
	publish *Publisher
}

func startSetup(t *testing.T) *setupEnv {
	t.Helper()
	cuex.EnableExternalPackageForDefaultCompiler = false
	e := start(t)
	e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}})
	def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "cm"}, Spec: v1beta1.ComponentDefinitionSpec{
		Workload:  common.WorkloadTypeDescriptor{Type: "configmaps"},
		Schematic: &common.Schematic{CUE: &common.CUE{Template: cmTemplate}}, Status: &common.Status{HealthPolicy: cmHealth}}}
	e.create(def)
	e.defRevision(def, 1)
	return &setupEnv{env: e, setup: &Setup{Client: e.admin}, publish: &Publisher{Client: e.admin}}
}

// defRevision writes what the definition controller would.
func (e *env) defRevision(def *v1beta1.ComponentDefinition, n int64) {
	e.t.Helper()
	name := def.Name + "-v" + string(rune('0'+n))
	e.create(&v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: def.Namespace, Name: name, Labels: map[string]string{"componentdefinition.oam.dev/name": def.Name}},
		Spec: v1beta1.DefinitionRevisionSpec{Revision: n, DefinitionType: common.ComponentType, ComponentDefinition: v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: def.Name, Namespace: def.Namespace}, Spec: def.Spec}}})
	def.Status.LatestRevision = &common.Revision{Name: name, Revision: n}
	require.NoError(e.t, e.admin.Status().Update(context.Background(), def))
}

// pass runs the controllers over everything until they have had time to settle.
func (e *setupEnv) pass() {
	e.t.Helper()
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_, err := e.publish.Reconcile(ctx, everything)
		require.NoError(e.t, err)
		e.reconcile()
		var list v1alpha1.TenantList
		require.NoError(e.t, e.admin.List(ctx, &list))
		for _, t := range list.Items {
			_, err := e.setup.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Name: t.Name}})
			require.NoError(e.t, err, t.Name)
		}
	}
}

func (e *setupEnv) cm(ns, name string) *corev1.ConfigMap {
	e.t.Helper()
	var c corev1.ConfigMap
	err := e.admin.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: name}, &c)
	if apierrors.IsNotFound(err) {
		return nil
	}
	require.NoError(e.t, err)
	return &c
}

func (e *setupEnv) tenant(name string) *v1alpha1.Tenant {
	e.t.Helper()
	t := &v1alpha1.Tenant{}
	require.NoError(e.t, e.admin.Get(context.Background(), client.ObjectKey{Name: name}, t))
	return t
}

func (e *setupEnv) changeTenant(name string, f func(*v1alpha1.Tenant)) {
	e.t.Helper()
	t := e.tenant(name)
	f(t)
	require.NoError(e.t, e.admin.Update(context.Background(), t))
	e.pass()
}

func (e *setupEnv) follow(names ...string) {
	e.t.Helper()
	cfg := &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: tenancy.ConfigName},
		Spec: configv1alpha1.ConfigSpec{Properties: raw(`{"defaultBlueprint":{"name":"` + names[0] + `"}}`)}}
	e.create(cfg)
}

func (e *setupEnv) annotate(ns, name string) {
	e.t.Helper()
	c := e.cm(ns, name)
	require.NotNil(e.t, c, name)
	if c.Annotations == nil {
		c.Annotations = map[string]string{}
	}
	c.Annotations["ok"] = "yes"
	require.NoError(e.t, e.admin.Update(context.Background(), c))
}

func ready(t *v1alpha1.Tenant) *metav1.Condition {
	return meta.FindStatusCondition(t.Status.Conditions, "BlueprintReady")
}

func TestSetup(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	e.create(
		plane("quotas", "2.0.0", `{cpu: *"20" | string}`, v1alpha1.PlaneScopes{
			Tenant:      scope(cm("index", `{"name":"$(context.tenant.name)-index"}`)),
			Project:     scope(cm("limits", `{"data":{"tenant":"$(context.tenant.name)"}}`)),
			Destination: scope(cm("quota", `{"data":{"cpu":"$(parameter.cpu)"}}`))}),
		plane("extra", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("audit", `{}`))}),
		blueprint("standard", "1.0.0", inBlueprint("quotas", "2.0.0")),
		blueprint("pci", "1.0.0", inBlueprint("quotas", "2.0.0"), inBlueprint("extra", "1.0.0")),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{AllowedDestinations: anywhere("local"), DeletionPolicy: v1alpha1.DeletionPolicyDelete}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme", AllowedDestinations: anywhere("local"), DeletionPolicy: v1alpha1.DeletionPolicyDelete,
			Admins: []v1alpha1.TenantAdmin{{Subject: group("payments-leads")}}, Values: raw(`{"quotas":{"cpu":"50"}}`)}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "risk"}, Spec: v1alpha1.TenantSpec{Parent: "acme", AllowedDestinations: anywhere("local")}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-api-dev"}}}}},
	)
	e.pass()
	require.Nil(t, e.tenant("payments").Status.Blueprint, "no default yet")
	require.Nil(t, e.cm("payments-api", "limits"))

	e.follow("standard")
	e.pass()

	t.Run("the default sets every Tenant up, with no Application", func(t *testing.T) {
		require.NotNil(t, e.cm("vela-tenant-acme", "acme-index"), "once, for the top-level Tenant")
		require.Nil(t, e.cm("vela-tenant-payments", "payments-index"), "shared with the one above")
		require.Equal(t, "payments", e.cm("payments-api", "limits").Data["tenant"])
		q := e.cm("payments-api-dev", "quota")
		require.NotNil(t, q)
		require.Equal(t, "50", q.Data["cpu"], "the Tenant's own value")
		require.Equal(t, "vela-system.quotas", q.Labels[tenancy.LabelPlane])
		require.Equal(t, "Tenant", q.Labels["owner.oam.dev/kind"])

		var apps v1beta1.ApplicationList
		require.NoError(t, e.admin.List(ctx, &apps))
		require.Empty(t, apps.Items)
		var rts v1beta1.ResourceTrackerList
		require.NoError(t, e.admin.List(ctx, &rts, client.MatchingLabels{"owner.oam.dev/name": "payments"}))
		require.Len(t, rts.Items, 1)

		s := e.tenant("payments").Status.Blueprint
		require.Equal(t, "standard-v1.0.0", s.Revision)
		require.Equal(t, "default", s.From)
		require.Equal(t, metav1.ConditionTrue, ready(e.tenant("payments")).Status, "%+v %+v", ready(e.tenant("payments")), s)
		require.Contains(t, e.project("payments/api").Status.SetUp, "local/payments-api")
		require.Contains(t, e.project("payments/api").Status.SetUp, "local/payments-api-dev")
	})

	t.Run("a pass in step writes nothing", func(t *testing.T) {
		before := e.cm("payments-api-dev", "quota").ResourceVersion
		was := e.tenant("payments").ResourceVersion
		e.pass()
		require.Equal(t, before, e.cm("payments-api-dev", "quota").ResourceVersion)
		require.Equal(t, was, e.tenant("payments").ResourceVersion)
	})

	t.Run("what drifted is put back", func(t *testing.T) {
		c := e.cm("payments-api-dev", "quota")
		c.Data["cpu"] = "999"
		require.NoError(t, e.admin.Update(ctx, c))
		e.setup.done["payments"].kept = c.CreationTimestamp.AddDate(-1, 0, 0)
		e.pass()
		require.Equal(t, "50", e.cm("payments-api-dev", "quota").Data["cpu"])
	})

	t.Run("a published plane names no revision of a definition that has no version", func(t *testing.T) {
		var rev v1alpha1.TenantPlaneRevision
		require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "quotas-v2.0.0"}, &rev))
		require.Equal(t, "cm", rev.Spec.Plane.Scopes.Destination.Components[0].Type)
	})

	t.Run("what a plane makes is not the project's to change", func(t *testing.T) {
		refused(t, "anyone else edits it", "the Platform set this object up", func() error {
			c := e.cm("payments-api-dev", "quota")
			c.Data["cpu"] = "999"
			return e.as("mallory", "system:masters").Update(ctx, c)
		})
	})

	t.Run("only a hub admin chooses a blueprint or its values", func(t *testing.T) {
		refused(t, "payments' admin names one", "a hub admin sets them", func() error {
			p := e.tenant("payments")
			p.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "pci"}
			return e.as("lee", "payments-leads").Update(ctx, p)
		})
		refused(t, "payments' admin raises its quota", "a hub admin sets them", func() error {
			p := e.tenant("payments")
			p.Spec.Values = raw(`{"quotas":{"cpu":"900"}}`)
			return e.as("lee", "payments-leads").Update(ctx, p)
		})
	})

	t.Run("putting a plane in a blueprint needs use on it", func(t *testing.T) {
		e.create(&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "composer"}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"*"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"tenantblueprints"}}}},
			&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "composer"}, RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "composer"}, Subjects: []rbacv1.Subject{group("composers")}})
		refused(t, "a composer without use", "tenantplanes/vela-system.quotas", func() error {
			return e.as("cat", "composers").Create(ctx, blueprint("mine", "1.0.0", inBlueprint("quotas", "2.0.0")))
		})
	})

	t.Run("a blueprint may have many planes", func(t *testing.T) {
		many := func(name string, n int) *v1alpha1.TenantBlueprint {
			b := blueprint(name, "")
			for i := 0; i < n; i++ {
				b.Spec.Planes = append(b.Spec.Planes, inBlueprint(fmt.Sprintf("p%d", i), "1.0.0"))
			}
			return b
		}
		require.NoError(t, e.admin.Create(ctx, many("forty", 40)), "someone who may use every plane")
		names := []string{}
		for i := 0; i < 12; i++ {
			names = append(names, fmt.Sprintf("vela-system.p%d", i))
		}
		e.create(&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "some-planes"}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"tenantplanes"}, ResourceNames: names}}},
			&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "some-planes"}, RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "some-planes"}, Subjects: []rbacv1.Subject{group("composers")}})
		cat := e.as("cat", "composers")
		eventually(t, "twelve they may use", func() error { return cat.Create(ctx, many("twelve", 12)) })
		refused(t, "one they may not", "tenantplanes/vela-system.p12", func() error { return cat.Create(ctx, many("thirteen", 13)) })
		refused(t, "more than can be checked at once", "20 planes at a time", func() error { return cat.Create(ctx, many("thirty", 30)) })
	})

	t.Run("a published version does not change, and one in use stays", func(t *testing.T) {
		refused(t, "changing it under the same version", "does not change", func() error {
			p := &v1alpha1.TenantPlane{}
			require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "quotas"}, p))
			p.Spec.Parameter = `{cpu: *"1" | string}`
			return e.admin.Update(ctx, p)
		})
		refused(t, "deleting a revision in use", "in use", func() error {
			return e.as("mallory", "system:masters").Delete(ctx, &v1alpha1.TenantPlaneRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "quotas-v2.0.0"}})
		})
	})

	t.Run("another blueprint keeps the planes both have, in place", func(t *testing.T) {
		before := e.cm("payments-api-dev", "quota").UID
		e.changeTenant("payments", func(p *v1alpha1.Tenant) { p.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "pci"} })
		require.NotNil(t, e.cm("payments-api", "audit"))
		require.NotNil(t, e.cm("vela-tenant-payments", "payments-index"), "it has its own now")
		require.Equal(t, before, e.cm("payments-api-dev", "quota").UID)
		require.Equal(t, "payments", e.tenant("payments").Status.Blueprint.From)
		e.changeTenant("payments", func(p *v1alpha1.Tenant) { p.Spec.BlueprintRef = nil })
		require.Nil(t, e.cm("payments-api", "audit"), "deletionPolicy Delete")
		require.Equal(t, before, e.cm("payments-api-dev", "quota").UID)
	})

	t.Run("a move hands over what both have and leaves the rest", func(t *testing.T) {
		e.changeTenant("payments", func(p *v1alpha1.Tenant) { p.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "pci"} })
		before := e.cm("payments-api-dev", "quota").UID
		spec := *e.project("payments/api").Spec.DeepCopy()
		spec.Namespace = "payments-api"
		e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "api", Annotations: map[string]string{tenancy.AnnotationMovedFrom: "payments"}}, Spec: spec})
		e.pass()
		e.pass()
		q := e.cm("payments-api-dev", "quota")
		require.Equal(t, before, q.UID)
		require.Equal(t, "20", q.Data["cpu"], "risk's values now")
		require.Equal(t, "risk", q.Labels["owner.oam.dev/name"])
		a := e.cm("payments-api", "audit")
		require.NotNil(t, a, "a move is not a removal")
		require.NotContains(t, a.Labels, tenancy.LabelPlane, "and it is no longer guarded")
		left := e.project("risk/api").Status.LeftByMove
		require.Len(t, left, 1)
		require.Equal(t, "audit", left[0].Name)
	})

	t.Run("a Tenant goes once what its planes made has", func(t *testing.T) {
		require.NoError(t, e.admin.Delete(ctx, e.tenant("payments")))
		e.pass()
		require.True(t, apierrors.IsNotFound(e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, &v1alpha1.Tenant{})))
		var rts v1beta1.ResourceTrackerList
		require.NoError(t, e.admin.List(ctx, &rts, client.MatchingLabels{"owner.oam.dev/name": "payments"}))
		require.Empty(t, rts.Items)
	})
}

func TestSetupOrderAndProblems(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	e.create(
		plane("base", "1.0.0", "", v1alpha1.PlaneScopes{Tenant: scope(cm("first", `{"slow":true}`)), Destination: scope(cm("isolation", `{"slow":true}`))}),
		plane("next", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("limits", `{}`)), Destination: scope(cm("quota", `{}`), cm("after", `{}`, "quota"))}),
		plane("clash", "1.0.0", "", v1alpha1.PlaneScopes{Destination: scope(cm("mine", `{"name":"quota"}`))}),
		plane("late", "1.0.0", `{size: int}`, v1alpha1.PlaneScopes{Destination: scope(cm("late", `{"slow":true}`))}),
		blueprint("ordered", "1.0.0", inBlueprint("next", "1.0.0", "base"), inBlueprint("base", "1.0.0")),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{AllowedDestinations: anywhere("local")}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "team"}, Spec: v1alpha1.TenantSpec{Parent: "acme", AllowedDestinations: anywhere("local")}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-team", Name: "web"}},
	)
	e.follow("ordered")
	e.pass()

	require.Nil(t, e.cm("team-web", "quota"), "base is not healthy there")
	require.Nil(t, e.cm("team-web", "limits"), "nor for the Tenant above")
	require.Empty(t, e.project("team/web").Status.SetUp)
	require.Equal(t, metav1.ConditionFalse, ready(e.tenant("team")).Status)

	e.annotate("vela-tenant-acme", "first")
	e.pass()
	require.NotNil(t, e.cm("team-web", "limits"), "the Tenant above says its own is healthy")
	require.Nil(t, e.cm("team-web", "quota"), "still waiting at the destination")
	e.annotate("team-web", "isolation")
	e.pass()
	require.NotNil(t, e.cm("team-web", "after"))
	require.Equal(t, []string{"local/team-web"}, e.project("team/web").Status.SetUp)

	// A plane added later, with a value nobody gave, and one that makes what another does.
	bp := &v1alpha1.TenantBlueprint{}
	require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "ordered"}, bp))
	bp.Annotations[v1alpha1.AnnotationBlueprintVersion] = "1.1.0"
	bp.Spec.Planes = append(bp.Spec.Planes, inBlueprint("clash", "1.0.0"), inBlueprint("late", "1.0.0"))
	require.NoError(t, e.admin.Update(ctx, bp))
	e.pass()
	require.Equal(t, []string{"local/team-web"}, e.project("team/web").Status.SetUp, "a place that was ready stays ready")
	s := e.tenant("team").Status.Blueprint
	require.Equal(t, "ordered-v1.1.0", s.Revision, "the newest is followed")
	messages := map[string]string{}
	for _, p := range s.Planes {
		if len(p.Unhealthy) > 0 {
			messages[p.Name] = p.Unhealthy[0].Message
		}
	}
	require.Contains(t, messages["clash"], "plane next makes the ConfigMap quota too")
	require.Contains(t, messages["late"], "size")
	require.Equal(t, "vela-system.next", e.cm("team-web", "quota").Labels[tenancy.LabelPlane])

	// What is already there and nobody's is not taken over.
	e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-team", Name: "two"}})
	e.reconcile()
	e.create(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team-two", Name: "limits"}})
	e.pass()
	require.NotContains(t, e.cm("team-two", "limits").Labels, tenancy.LabelPlane)

	// Retain lets go, taking the marks off.
	e.changeTenant("acme", func(a *v1alpha1.Tenant) { a.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "none"} })
	require.Equal(t, reasonRevisionMissing, ready(e.tenant("team")).Reason)
	require.Contains(t, e.cm("team-web", "quota").Labels, tenancy.LabelPlane, "what it set up stays while the blueprint is missing")
	e.create(blueprint("none", "1.0.0"))
	e.pass()
	q := e.cm("team-web", "quota")
	require.NotNil(t, q)
	require.NotContains(t, q.Labels, tenancy.LabelPlane)
	require.NotContains(t, q.Labels, "owner.oam.dev/name")
	require.Equal(t, metav1.ConditionTrue, ready(e.tenant("team")).Status)
}

func TestSetupInANamedNamespace(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	dashboards := func(version, folder string) *v1alpha1.TenantPlane {
		at := `"namespace":"monitoring","slow":true`
		return plane("dashboards", version, `{folder: string}`, v1alpha1.PlaneScopes{
			Tenant:      scope(cm("folder", `{"name":"$(context.tenant.name)-folder","data":{"in":"`+folder+`"},`+at+`}`), cm("index", `{}`)),
			Project:     scope(cm("limits", `{`+at+`}`)),
			Destination: scope(cm("quota", `{`+at+`}`))})
	}
	in := inBlueprint("dashboards", "1.0.0")
	in.Values = raw(`{"folder":"x"}`)
	e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "monitoring"}},
		dashboards("1.0.0", "$(parameter.folder)"), blueprint("standard", "1.0.0", in),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{AllowedDestinations: anywhere("local"), DeletionPolicy: v1alpha1.DeletionPolicyDelete}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "web"}},
	)
	e.follow("standard")
	e.pass()

	require.NotNil(t, e.cm("monitoring", "acme-folder"), "what is set up once may go where the plane says")
	require.Nil(t, e.cm("vela-tenant-acme", "acme-folder"))
	require.NotNil(t, e.cm("vela-tenant-acme", "index"), "and with nothing said, to the Tenant's namespace")
	require.Nil(t, e.cm("monitoring", "limits"), "a project's stays with the project")
	require.Nil(t, e.cm("monitoring", "quota"))
	require.NotNil(t, e.cm("acme-web", "limits"))
	require.NotNil(t, e.cm("acme-web", "quota"))

	unhealthy := func() []v1alpha1.UnhealthyPlace {
		for _, p := range e.tenant("acme").Status.Blueprint.Planes {
			if p.Scope == v1alpha1.PlaneScopeTenant {
				return p.Unhealthy
			}
		}
		return nil
	}
	require.NotEmpty(t, unhealthy())
	e.annotate("monitoring", "acme-folder")
	e.pass()
	require.Empty(t, unhealthy(), "health is read where it is")

	// A value that no longer fits leaves it where it is.
	e.changeTenant("acme", func(a *v1alpha1.Tenant) { a.Spec.Values = raw(`{"dashboards":{"folder":7}}`) })
	require.Equal(t, reasonValuesInvalid, ready(e.tenant("acme")).Reason)
	require.NotNil(t, e.cm("monitoring", "acme-folder"))
	require.NotNil(t, e.cm("acme-web", "quota"))

	require.NoError(t, e.admin.Delete(ctx, e.project("acme/web")))
	require.NoError(t, e.admin.Delete(ctx, e.tenant("acme")))
	e.pass()
	require.Nil(t, e.cm("monitoring", "acme-folder"), "and it goes with the Tenant")
}

// A definition that sets spec.version names its revisions by it, and "@v2" is then any 2.x release rather than revision 2.
func TestPlanePinsAVersionedDefinition(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	release := func(def *v1beta1.ComponentDefinition, version, says string, n int64) {
		def.Spec.Version = version
		def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: strings.Replace(cmTemplate, "data: parameter.data", `data: says: "`+says+`"`, 1)}}
		if n == 1 {
			e.create(def)
		} else {
			require.NoError(t, e.admin.Update(ctx, def))
		}
		e.versioned(def, version, n)
	}
	def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "note"}, Spec: v1beta1.ComponentDefinitionSpec{
		Workload: common.WorkloadTypeDescriptor{Type: "configmaps"}}}
	release(def, "1.4.0", "old", 1)
	note := common.ApplicationComponent{Name: "note", Type: "note", Properties: raw(`{}`)}
	e.create(plane("notes", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(note)}), blueprint("standard", "1.0.0", inBlueprint("notes", "1.0.0")),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{AllowedDestinations: anywhere("local"), BlueprintRef: &v1alpha1.BlueprintRef{Name: "standard"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "web"}})
	e.pass()
	c := ready(e.tenant("acme"))
	require.Equal(t, metav1.ConditionTrue, c.Status, c.Message)

	release(def, "1.5.0", "new", 2)
	e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "later"}})
	e.setup.done = nil
	e.pass()
	require.Equal(t, "old", e.cm("acme-later", "note").Data["says"], "the plane was published with 1.4.0")
}

// What a plane made may be left behind, but never the right to read it.
func TestSetupTakesAccessBack(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	p := plane("quotas", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("open", `{}`))})
	p.Spec.Expose = map[string]v1alpha1.PlaneExposure{"open": v1alpha1.PlaneDetail}
	member := v1alpha1.Member{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "vic"}, Role: v1alpha1.ProjectRoleViewer}
	tenant := func(name string) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{AllowedDestinations: anywhere("local")}}
	}
	e.create(p, blueprint("standard", "1.0.0", inBlueprint("quotas", "1.0.0")), blueprint("none", "1.0.0"), tenant("acme"), tenant("other"),
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "web"}, Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{member}}})
	e.follow("standard")
	e.pass()
	access := func() (out []string) {
		var roles rbacv1.RoleList
		require.NoError(t, e.admin.List(ctx, &roles, client.InNamespace("acme-web")))
		var binds rbacv1.RoleBindingList
		require.NoError(t, e.admin.List(ctx, &binds, client.InNamespace("acme-web")))
		for _, r := range roles.Items {
			if strings.HasPrefix(r.Name, "vela:plane:") {
				out = append(out, "Role "+r.Labels["owner.oam.dev/name"])
			}
		}
		for _, b := range binds.Items {
			if strings.HasPrefix(b.Name, "vela:plane:") {
				out = append(out, "RoleBinding "+b.Labels["owner.oam.dev/name"])
			}
		}
		return out
	}
	require.Equal(t, []string{"Role acme", "RoleBinding acme"}, access())

	spec := *e.project("acme/web").Spec.DeepCopy()
	spec.Namespace = "acme-web"
	e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-other", Name: "web", Annotations: map[string]string{tenancy.AnnotationMovedFrom: "acme"}}, Spec: spec})
	e.pass()
	e.pass()
	require.Equal(t, []string{"Role other", "RoleBinding other"}, access(), "the project's new Tenant gives it anew")

	e.changeTenant("other", func(o *v1alpha1.Tenant) { o.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "none"} })
	require.NotNil(t, e.cm("acme-web", "open"), "deletionPolicy Retain")
	require.Empty(t, access())
}

// What a Tenant's planes left behind is theirs to carry on with, and nobody else's.
func TestSetupComesBack(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	tenant := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{AllowedDestinations: anywhere("local")}}
	e.create(plane("quotas", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("made", `{}`)), Tenant: scope(cm("once", `{}`))}),
		blueprint("standard", "1.0.0", inBlueprint("quotas", "1.0.0")), blueprint("none", "1.0.0"),
		tenant, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "web"}})
	e.follow("standard")
	e.pass()
	healthy := func() {
		t.Helper()
		c := ready(e.tenant("acme"))
		require.Equal(t, metav1.ConditionTrue, c.Status, c.Message)
	}
	healthy()
	e.changeTenant("acme", func(o *v1alpha1.Tenant) { o.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "none"} })
	left := e.cm("acme-web", "made")
	require.NotNil(t, left, "deletionPolicy Retain")
	require.Empty(t, left.Labels[tenancy.LabelPlane], "it is the project's to change or remove")
	r, err := CheckBlueprint(ctx, e.admin, CheckOptions{Ref: v1alpha1.BlueprintRef{Name: "standard"}, Tenants: []string{"acme"}})
	require.NoError(t, err)
	require.Zero(t, r.Problems())

	e.changeTenant("acme", func(o *v1alpha1.Tenant) { o.Spec.BlueprintRef = nil })
	healthy()
	require.NotEmpty(t, e.cm("acme-web", "made").Labels[tenancy.LabelPlane])
	require.Equal(t, left.UID, e.cm("acme-web", "made").UID)

	// One that says another Tenant left it is not taken.
	e.create(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "acme-web", Name: "other", Annotations: map[string]string{tenancy.AnnotationLeftBy: "globex"}}},
		plane("more", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("other", `{}`))}), blueprint("standard2", "1.0.0", inBlueprint("more", "1.0.0")))
	e.changeTenant("acme", func(o *v1alpha1.Tenant) { o.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "standard2"} })
	require.Equal(t, metav1.ConditionFalse, ready(e.tenant("acme")).Status)
}

func TestSetupExposes(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	secret := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "secret"}, Spec: v1beta1.ComponentDefinitionSpec{
		Workload:  common.WorkloadTypeDescriptor{Type: "secrets"},
		Schematic: &common.Schematic{CUE: &common.CUE{Template: `output: {apiVersion: "v1", kind: "Secret", metadata: name: context.name}, parameter: {}`}}}}
	e.create(secret)
	e.defRevision(secret, 1)
	p := plane("quotas", "1.0.0", "", v1alpha1.PlaneScopes{
		Tenant:  scope(cm("shared", `{"namespace":"monitoring"}`)),
		Project: scope(cm("open", `{}`), cm("named", `{}`), cm("private", `{}`), common.ApplicationComponent{Name: "token", Type: "secret"}),
	})
	p.Spec.Expose = map[string]v1alpha1.PlaneExposure{"open": v1alpha1.PlaneDetail, "shared": v1alpha1.PlaneDetail, "private": v1alpha1.PlaneHidden, "token": v1alpha1.PlaneDetail}
	quiet := plane("quiet", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("silent", `{}`))})
	quiet.Spec.Expose = map[string]v1alpha1.PlaneExposure{"silent": v1alpha1.PlaneHidden}
	wrong := plane("wrong", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("a", `{}`))})
	wrong.Spec.Expose = map[string]v1alpha1.PlaneExposure{"b": v1alpha1.PlaneDetail}
	user := func(n string) rbacv1.Subject {
		return rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: n}
	}
	e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "monitoring"}}, p, quiet, wrong,
		blueprint("standard", "1.0.0", inBlueprint("quotas", "1.0.0"), inBlueprint("quiet", "1.0.0")),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{DeletionPolicy: v1alpha1.DeletionPolicyDelete, AllowedDestinations: anywhere("local")}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "web"}, Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: user("vic"), Role: v1alpha1.ProjectRoleViewer}}}},
	)
	e.follow("standard")
	e.pass()

	get := func(who, ns, name string) error {
		return e.as(who).Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, &corev1.ConfigMap{})
	}
	// The project's own viewers read ConfigMaps in it anyway, so what is given is looked at itself.
	var roles rbacv1.RoleList
	require.NoError(t, e.admin.List(ctx, &roles, client.HasLabels{tenancy.LabelPlane}))
	given := map[string][]string{}
	for _, r := range roles.Items {
		for _, rule := range r.Rules {
			require.Equal(t, []string{"get"}, rule.Verbs)
			for _, n := range rule.ResourceNames {
				given[r.Namespace] = append(given[r.Namespace], rule.Resources[0]+"/"+n)
			}
		}
	}
	require.Equal(t, map[string][]string{"acme-web": {"configmaps/open"}, "monitoring": {"configmaps/shared"}}, given, "never the Secret, nor what is only named")
	eventually(t, "a member reads what is shown in a namespace they have nothing else in", func() error { return get("vic", "monitoring", "shared") })
	require.True(t, apierrors.IsForbidden(get("mallory", "monitoring", "shared")))

	exposed := func(name string) string { return e.cm("acme-web", name).Annotations[tenancy.AnnotationExpose] }
	require.Equal(t, []string{"Detail", "Name", "Hidden"}, []string{exposed("open"), exposed("named"), exposed("private")})
	planes := map[string]v1alpha1.PlaneStatus{}
	for _, s := range e.tenant("acme").Status.Blueprint.Planes {
		planes[s.Name+"/"+string(s.Scope)] = s
	}
	require.Contains(t, planes["quotas/project"].Warning, "Secret token")
	require.False(t, planes["quotas/project"].Hidden)
	require.True(t, planes["quiet/project"].Hidden)
	require.Equal(t, metav1.ConditionTrue, ready(e.tenant("acme")).Status)

	var w v1alpha1.TenantPlane
	require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "wrong"}, &w))
	require.Contains(t, findCondition(w.Status.Conditions, "Published").Message, "b, which is not one of its components")

	// Someone who joins is let in, and one who leaves is not.
	proj := e.project("acme/web")
	proj.Spec.Members = []v1alpha1.Member{{Subject: user("sue"), Role: v1alpha1.ProjectRoleDeveloper}}
	require.NoError(t, e.admin.Update(ctx, proj))
	e.pass()
	eventually(t, "sue reads it", func() error { return get("sue", "monitoring", "shared") })
	eventually(t, "vic no longer does", func() error {
		if err := get("vic", "monitoring", "shared"); !apierrors.IsForbidden(err) {
			return errString("still reads it")
		}
		return nil
	})

	e.changeTenant("acme", func(a *v1alpha1.Tenant) { a.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "gone"} })
	require.NoError(t, e.admin.Delete(ctx, proj))
	require.NoError(t, e.admin.Delete(ctx, e.tenant("acme")))
	e.pass()
	require.NoError(t, e.admin.List(ctx, &roles, client.HasLabels{tenancy.LabelPlane}))
	require.Empty(t, roles.Items, "what it gave goes with it")
}

// A version is only kept once its revision is recorded, since until then the pin would name nothing.
func TestPinnedType(t *testing.T) {
	e := startSetup(t)
	ctx := oamutil.SetNamespaceInCtx(context.Background(), "vela-system")
	pin := func(typ string) (string, error) {
		return PinnedType(ctx, e.admin, typ, velatypes.TypeComponentDefinition)
	}
	got, err := pin("cm")
	require.NoError(t, err)
	require.Equal(t, "cm", got, "no version: the latest")

	def := &v1beta1.ComponentDefinition{}
	require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "cm"}, def))
	def.Spec.Version = "v1.2"
	require.NoError(t, e.admin.Update(ctx, def))
	_, err = pin("cm")
	require.ErrorIs(t, err, errWaiting)
	require.ErrorContains(t, err, "definition cm has no revision for its version 1.2.0 yet")

	e.versioned(def, "1.2.0", 2)
	got, err = pin("cm")
	require.NoError(t, err)
	require.Equal(t, "cm@v1.2.0", got)

	// Going back to a version with a revision makes none, so the status goes on naming the newer one.
	def.Spec.Version = "1.3.0"
	require.NoError(t, e.admin.Update(ctx, def))
	e.versioned(def, "1.3.0", 3)
	def.Spec.Version = "1.2.0"
	require.NoError(t, e.admin.Update(ctx, def))
	got, err = pin("cm")
	require.NoError(t, err)
	require.Equal(t, "cm@v1.2.0", got)

	got, err = pin("cm@v1")
	require.NoError(t, err)
	require.Equal(t, "cm@v1", got, "one written with a version stays as written")
	_, err = pin("nosuch")
	require.ErrorIs(t, err, errWaiting)
}

// versioned writes what the definition controller would of a definition that sets spec.version.
func (e *env) versioned(def *v1beta1.ComponentDefinition, version string, n int64) {
	e.t.Helper()
	name := def.Name + "-v" + version
	e.create(&v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: def.Namespace, Name: name, Labels: map[string]string{"componentdefinition.oam.dev/name": def.Name}},
		Spec: v1beta1.DefinitionRevisionSpec{Revision: n, DefinitionType: common.ComponentType, ComponentDefinition: v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: def.Name, Namespace: def.Namespace}, Spec: def.Spec}}})
	def.Status.LatestRevision = &common.Revision{Name: name, Revision: n}
	require.NoError(e.t, e.admin.Status().Update(context.Background(), def))
}

// A revision that turns up between the read and the create is the latest one, and is read again.
func TestPublishRevisionExists(t *testing.T) {
	e := startSetup(t)
	p := plane("late", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("a", `{}`))})
	e.create(p)
	wait, err := e.publish.publish(context.Background(), p, &p.Status, "1.0.0", "h", nil, func(string) string { return "" },
		func(at metav1.ObjectMeta, _, _ string) error {
			return apierrors.NewAlreadyExists(schema.GroupResource{Resource: "tenantplanerevisions"}, at.Name)
		})
	require.NoError(t, err)
	require.True(t, wait)
	require.Equal(t, "late-v1.0.0", p.Status.LatestRevision)
}
