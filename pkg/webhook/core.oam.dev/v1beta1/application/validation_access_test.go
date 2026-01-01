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

package application

import (
	"context"
	"strings"
	"testing"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// accessHub builds a fake hub holding what vela-access and the Tenant controller would write for payments-api.
func accessHub(t *testing.T) client.Client {
	t.Helper()
	tenant := v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{
		Grants:           []string{roles.RoleDefinitionsStandard},
		LocalDefinitions: []v1alpha1.LocalDefinitionKind{"policy"},
		AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-*"}},
			{ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"team": "payments"}}, Envs: []string{"payments-*"}}},
		Sets: []v1alpha1.NamedSet{{Name: "payments-eu", Kind: "clusters", Selector: metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}}}}}
	project := v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"},
		Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}, Spec: v1alpha1.ProjectSpec{
			Grants: []string{"vela:definitions:category:database"}, Clusters: []string{"set:payments-eu"}, Envs: []string{"payments-api"},
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-api-dev"}}}}}
	cluster := func(name string, l map[string]string) *corev1.Secret {
		l[clustercommon.LabelKeyClusterCredentialType] = "X509Certificate"
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: multicluster.ClusterGatewaySecretNamespace, Labels: l},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}}
	}
	clusters := []roles.Cluster{{Name: "local"}, {Name: "prod-eu", Labels: map[string]string{"team": "payments", "region": "eu"}},
		{Name: "prod-us", Labels: map[string]string{"team": "payments", "region": "us"}}}
	defs := []roles.Definition{
		{Kind: roles.DefinitionKinds[0], Namespace: "vela-system", Name: "webservice"},
		{Kind: roles.DefinitionKinds[0], Namespace: "vela-system", Name: "aws-rds", Category: "database"},
		{Kind: roles.DefinitionKinds[0], Namespace: "vela-system", Name: "k8s-objects"},
	}
	out := roles.Desired(roles.Inputs{Config: roles.FreshInstall(), SystemNamespace: "vela-system", Definitions: defs, Clusters: clusters,
		Tenants: []v1alpha1.Tenant{tenant}, Projects: []v1alpha1.Project{project}})
	// The API server fills aggregated roles; do it here.
	byName := map[string]rbacv1.ClusterRole{}
	for _, r := range out.Roles {
		byName[r.Name] = r
	}
	for name, r := range byName {
		if r.AggregationRule == nil {
			continue
		}
		for _, sel := range r.AggregationRule.ClusterRoleSelectors {
			s, _ := metav1.LabelSelectorAsSelector(&sel)
			for _, member := range out.Roles {
				if member.AggregationRule == nil && s.Matches(labels.Set(member.Labels)) {
					r.Rules = append(r.Rules, member.Rules...)
				}
			}
		}
		byName[name] = r
	}
	plan := tenancy.Compute(tenancy.State{
		Tenants:  map[string]*v1alpha1.Tenant{"payments": &tenant},
		Projects: map[string]*v1alpha1.Project{"payments-api": &project},
		Clusters: clusters, Bound: map[string][]string{"payments-api": {"payments"}},
		Roles: func(n string) (rbacv1.ClusterRole, bool) { r, ok := byName[n]; return r, ok }})
	if p := plan.Projects["payments-api"].Problems; len(p) > 0 {
		t.Fatalf("fixture outside its ceiling: %v", p)
	}
	project.Status.Destinations = append(plan.Projects["payments-api"].Destinations, "local/live", "prod-us/checkout-live")
	// An environment that adopted the hub namespace live, whose Applications run in checkout-live.
	project.Spec.Environments = []v1alpha1.ProjectEnvironment{{Name: "live", Namespace: "live", AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"live"}}, {Clusters: []string{"prod-us"}, Envs: []string{"checkout-live"}}}}}
	project.Status.Environments = []v1alpha1.EnvironmentStatus{{Name: "live", Namespace: "live", Phase: v1alpha1.NamespaceReady}}
	// An upgraded hub grants everyone everything by default, which must not decide where a project deploys.
	objs := []client.Object{&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "wildcard"}, Rules: []rbacv1.PolicyRule{{Verbs: []string{access.VerbUse},
		APIGroups: []string{"access.oam.dev", "cluster.core.oam.dev"}, Resources: []string{"*"}}}},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "wildcard"}, RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "wildcard"},
			Subjects: []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.GroupKind, Name: "system:authenticated"}}}}
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1beta1.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	platform, own := tenancy.PlatformObjects()
	own.Status = v1alpha1.ProjectStatus{Namespace: "vela-system", Phase: v1alpha1.NamespaceReady}
	objs = append(objs, &tenant, &project, platform, own,
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{tenancy.LabelTenant: "payments"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "old-team", Labels: map[string]string{tenancy.LabelTenant: "payments", tenancy.LabelRetired: "true"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "elsewhere"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-new", Labels: map[string]string{tenancy.LabelTenant: "payments", tenancy.LabelProject: "new"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "legacy"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "taken-on"}, Spec: v1alpha1.ProjectSpec{Namespace: "legacy"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "live"}},
		cluster("prod-eu", map[string]string{"team": "payments", "region": "eu"}), cluster("prod-us", map[string]string{"team": "payments", "region": "us"}),
		&v1beta1.TraitDefinition{ObjectMeta: metav1.ObjectMeta{Name: "my-trait", Namespace: "payments-api"}},
		&v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: "ledger", Namespace: "vela-tenant-payments"}},
		&v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: "raw", Namespace: "vela-tenant-payments", Labels: map[string]string{roles.LabelPrivileged: "true"}}},
		&v1beta1.PolicyDefinition{ObjectMeta: metav1.ObjectMeta{Name: "my-policy", Namespace: "payments-api"}},
	)
	for _, d := range defs {
		objs = append(objs, &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: d.Name, Namespace: d.Namespace}})
	}
	for _, r := range byName {
		r := r
		objs = append(objs, &r)
	}
	for i := range plan.ClusterRoleBindings {
		objs = append(objs, &plan.ClusterRoleBindings[i])
	}
	for i := range plan.RoleBindings {
		objs = append(objs, &plan.RoleBindings[i])
	}
	return fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).Build()
}

func accessApp(ns string, components []string, traits []string, policies ...v1beta1.AppPolicy) *v1beta1.Application {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: ns}}
	for _, c := range components {
		comp := common.ApplicationComponent{Name: c, Type: c}
		for _, tr := range traits {
			comp.Traits = append(comp.Traits, common.ApplicationTrait{Type: tr})
		}
		app.Spec.Components = append(app.Spec.Components, comp)
	}
	app.Spec.Policies = policies
	return app
}

func topology(name, namespace string, clusters ...string) v1beta1.AppPolicy {
	props := `{"clusters":["` + strings.Join(clusters, `","`) + `"],"namespace":"` + namespace + `"}`
	return v1beta1.AppPolicy{Name: name, Type: v1alpha1.TopologyPolicyType, Properties: &runtime.RawExtension{Raw: []byte(props)}}
}

func modes(t *testing.T, am access.Mode, pm tenancy.ProjectMode) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	oldA, oldP := access.AccessMode, tenancy.Mode
	access.AccessMode, tenancy.Mode = am, pm
	t.Cleanup(func() { access.AccessMode, tenancy.Mode = oldA, oldP })
}

func refusals(errs interface{ Error() string }) string { return errs.Error() }

func TestValidateAccess(t *testing.T) {
	h := &ValidatingHandler{Client: accessHub(t)}
	ctx := context.Background()
	cases := []struct {
		name    string
		am      access.Mode
		pm      tenancy.ProjectMode
		app     *v1beta1.Application
		refused []string
		warned  []string
	}{
		{name: "a project not set up yet", am: access.ModeAudit, pm: tenancy.ProjectModeEnforceWhereDefined,
			app:     accessApp("payments-new", []string{"webservice"}, nil),
			refused: []string{"namespace payments-new is a project's that does not hold it"}},
		{name: "one whose access alone is held", am: access.ModeEnforce, pm: tenancy.ProjectModeOff,
			app:     accessApp("payments-new", []string{"webservice"}, nil),
			refused: []string{"namespace payments-new is a project's that does not hold it"}},
		{name: "one adopting its namespace", am: access.ModeEnforce, pm: tenancy.ProjectModeEnforceWhereDefined,
			app:     accessApp("legacy", []string{"webservice"}, nil),
			refused: []string{"project payments/taken-on is adopting namespace legacy"}},
		{name: "on a hub that holds projects to nothing", am: access.ModeOff, pm: tenancy.ProjectModeOff,
			app: accessApp("payments-new", []string{"webservice"}, nil)},
		{name: "a tenant grant and a project grant", am: access.ModeEnforce, pm: tenancy.ProjectModeEnforceWhereDefined,
			app: accessApp("payments-api", []string{"webservice", "aws-rds"}, nil)},
		{name: "a privileged definition nobody granted", am: access.ModeEnforce,
			app:     accessApp("payments-api", []string{"k8s-objects"}, nil),
			refused: []string{"project payments/api may not use ComponentDefinition vela-system/k8s-objects"}},
		{name: "audit warns instead", am: access.ModeAudit,
			app:    accessApp("payments-api", []string{"k8s-objects"}, nil),
			warned: []string{"--access-mode=enforce would refuse", "vela-system/k8s-objects"}},
		{name: "a definition of the Tenant's", am: access.ModeEnforce,
			app: accessApp("payments-api", []string{"ledger"}, nil)},
		{name: "a privileged one of the Tenant's needs a grant", am: access.ModeEnforce,
			app:     accessApp("payments-api", []string{"raw"}, nil),
			refused: []string{"may not use ComponentDefinition vela-tenant-payments/raw"}},
		{name: "a local kind the tenant allows", am: access.ModeEnforce,
			app: accessApp("payments-api", []string{"webservice"}, nil, v1beta1.AppPolicy{Name: "mine", Type: "my-policy"})},
		{name: "a local kind the tenant does not allow", am: access.ModeEnforce,
			app:     accessApp("payments-api", []string{"webservice"}, []string{"my-trait"}),
			refused: []string{"may not author trait definitions"}},
		{name: "a cluster in the set and the env", pm: tenancy.ProjectModeEnforceWhereDefined,
			app: accessApp("payments-api", []string{"webservice"}, nil, topology("eu", "payments-api", "prod-eu"))},
		{name: "the env on a cluster outside the set", pm: tenancy.ProjectModeEnforceWhereDefined,
			app:     accessApp("payments-api", []string{"webservice"}, nil, topology("us", "payments-api", "prod-us")),
			refused: []string{"namespace payments-api on cluster prod-us", "allowed: local/payments-api, local/payments-api-dev, prod-eu/payments-api, local/live, prod-us/checkout-live"}},
		{name: "the pin", pm: tenancy.ProjectModeEnforceWhereDefined,
			app: accessApp("payments-api", []string{"webservice"}, nil, topology("dev", "payments-api-dev", "local"))},
		{name: "the pinned env on another cluster", pm: tenancy.ProjectModeEnforceWhereDefined,
			app:     accessApp("payments-api", []string{"webservice"}, nil, topology("dev-eu", "payments-api-dev", "prod-eu")),
			refused: []string{"namespace payments-api-dev on cluster prod-eu"}},
		{name: "a topology that does not resolve is refused, not skipped", pm: tenancy.ProjectModeEnforceWhereDefined,
			app:     accessApp("payments-api", []string{"webservice"}, nil, topology("ghost", "payments-api", "nowhere")),
			refused: []string{"cannot check topology ghost"}},
		{name: "in an environment's own hub namespace, with the project's grants", am: access.ModeEnforce, pm: tenancy.ProjectModeEnforceWhereDefined,
			app: accessApp("live", []string{"aws-rds"}, nil, topology("live", "checkout-live", "prod-us"))},
		{name: "which reaches that environment alone", pm: tenancy.ProjectModeEnforceWhereDefined,
			app:     accessApp("live", []string{"webservice"}, nil, topology("eu", "payments-api", "prod-eu")),
			refused: []string{"may not deploy to (allowed: local/live, prod-us/checkout-live)"}},
		{name: "and not what the project was never granted", am: access.ModeEnforce,
			app:     accessApp("live", []string{"k8s-objects"}, nil),
			refused: []string{"may not use ComponentDefinition vela-system/k8s-objects"}},
		{name: "the Platform, on any cluster", pm: tenancy.ProjectModeEnforceWhereDefined,
			app: accessApp("vela-system", []string{"webservice"}, nil, topology("all", "monitoring", "prod-us"))},
		{name: "a retired namespace", pm: tenancy.ProjectModeOff,
			app:     accessApp("old-team", []string{"webservice"}, nil),
			refused: []string{"namespace old-team is retired"}},
		{name: "outside a project, where defined", am: access.ModeEnforce, pm: tenancy.ProjectModeEnforceWhereDefined,
			app: accessApp("elsewhere", []string{"k8s-objects"}, nil)},
		{name: "outside a project, required", pm: tenancy.ProjectModeRequired,
			app:     accessApp("elsewhere", []string{"webservice"}, nil),
			refused: []string{"belongs to no tenant"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			am, pm := c.am, c.pm
			if am == "" {
				am = access.ModeOff
			}
			if pm == "" {
				pm = tenancy.ProjectModeOff
			}
			modes(t, am, pm)
			a := h.ValidateAccess(ctx, c.app)
			errs, warnings := a.Errs, a.Warnings
			if len(c.refused) == 0 && len(errs) > 0 {
				t.Fatalf("refused: %v", errs.ToAggregate())
			}
			for _, want := range c.refused {
				if len(errs) == 0 || !strings.Contains(refusals(errs.ToAggregate()), want) {
					t.Errorf("want a refusal containing %q, got %v", want, errs.ToAggregate())
				}
			}
			for _, want := range c.warned {
				if !strings.Contains(strings.Join(warnings, "\n"), want) {
					t.Errorf("want a warning containing %q, got %v", want, warnings)
				}
			}
		})
	}
}

// limitedHub is accessHub whose Tenant payments has a ceiling.
func limitedHub(t *testing.T) client.Client {
	t.Helper()
	c := accessHub(t)
	tenant := &v1alpha1.Tenant{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKey{Name: "payments"}, tenant))
	tenant.Spec.Ceiling = []string{roles.RoleDefinitionsStandard}
	require.NoError(t, c.Update(context.Background(), tenant))
	return c
}

func TestALimitedProjectIsAnsweredAsIfTheDefinitionWereNotThere(t *testing.T) {
	modes(t, access.ModeEnforce, tenancy.ProjectModeEnforceWhereDefined)
	ctx := context.Background()
	h := &ValidatingHandler{Client: limitedHub(t)}
	stored := accessApp("payments-api", []string{"webservice"}, nil)
	for name, app := range map[string]func(string) *v1beta1.Application{
		"alone": func(typ string) *v1beta1.Application { return accessApp("payments-api", []string{typ}, nil) },
		"beside one it may": func(typ string) *v1beta1.Application {
			return accessApp("payments-api", []string{"aws-rds", typ}, nil)
		},
		"pinned to version": func(typ string) *v1beta1.Application { return accessApp("payments-api", []string{typ + "@v1"}, nil) },
		"somewhere it can't": func(typ string) *v1beta1.Application {
			return accessApp("payments-api", []string{typ}, nil, topology("us", "payments-api", "prod-us"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			hidden, _ := h.ValidateCreate(ctx, app("k8s-objects"), admission.Request{})
			missing, _ := h.ValidateCreate(ctx, app("no-objects"), admission.Request{})
			require.NotEmpty(t, hidden)
			require.Equal(t, strings.ReplaceAll(missing.ToAggregate().Error(), "no-objects", "k8s-objects"), hidden.ToAggregate().Error())
			require.Contains(t, hidden.ToAggregate().Error(), "project payments/api has no component type of this name that it may use: Tenant payments's admins say what its projects may use")

			hidden, _ = h.ValidateUpdate(ctx, app("k8s-objects"), stored, admission.Request{})
			missing, _ = h.ValidateUpdate(ctx, app("no-objects"), stored, admission.Request{})
			require.NotEmpty(t, hidden)
			require.Equal(t, strings.ReplaceAll(missing.ToAggregate().Error(), "no-objects", "k8s-objects"), hidden.ToAggregate().Error())
		})
	}
}

func TestALimitedProjectIsToldOfEachTypeItHasNot(t *testing.T) {
	modes(t, access.ModeEnforce, tenancy.ProjectModeOff)
	app := accessApp("payments-api", []string{"aws-rds", "k8s-objects", "made-up"}, nil)
	app.Spec.Components[0].Traits = []common.ApplicationTrait{{Type: "made-up"}}
	app.Spec.Workflow = &v1beta1.Workflow{Steps: []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "wait", Type: "suspend"}}}}
	var got []string
	for _, e := range (&ValidatingHandler{Client: limitedHub(t)}).ValidateAccess(context.Background(), app).Errs {
		got = append(got, e.Field+" "+e.BadValue.(string))
	}
	require.ElementsMatch(t, []string{"spec.components[1].type k8s-objects", "spec.components[2].type made-up", "spec.components[0].traits[0].type made-up"}, got, "and not of a built-in step")
}

func TestAHiddenDefinitionIsRefusedThoughNothingElseIsWrong(t *testing.T) {
	modes(t, access.ModeEnforce, tenancy.ProjectModeOff)
	errs := (&ValidatingHandler{Client: limitedHub(t)}).ValidateAccess(context.Background(), accessApp("payments-api", []string{"k8s-objects"}, nil)).Errs
	require.Len(t, errs, 1)
	require.Equal(t, "spec.components[0].type", errs[0].Field)
	require.NotContains(t, errs[0].Error(), "may not")
}

func TestARefusalSaysWhyAClusterIsLeftOut(t *testing.T) {
	why := "cluster own runs its own Tenants, so projects are deployed to it from there and not from this hub"
	p := &v1alpha1.Project{Status: v1alpha1.ProjectStatus{Environments: []v1alpha1.EnvironmentStatus{{Name: "default", Namespace: "acorn-production", Message: "cluster owner is another; " + why}}}}
	if got := whyNot(p, "acorn-production", "own"); got != ": "+why {
		t.Fatal(got)
	}
	for _, at := range [][2]string{{"acorn-production", "dev"}, {"kube-system", "own"}} {
		if got := whyNot(p, at[0], at[1]); got != "" {
			t.Fatal(got)
		}
	}
}

func TestAProjectBeingRemovedTakesNoNewApplication(t *testing.T) {
	modes(t, access.ModeOff, tenancy.ProjectModeOff)
	hub := accessHub(t)
	h := &ValidatingHandler{Client: hub}
	create := func() string {
		errs, _ := h.ValidateCreate(context.Background(), accessApp("payments-api", []string{"webservice"}, nil), admission.Request{})
		if len(errs) == 0 {
			return ""
		}
		return errs.ToAggregate().Error()
	}
	require.NotContains(t, create(), "is being removed")
	p := &v1alpha1.Project{}
	require.NoError(t, hub.Get(context.Background(), client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, p))
	p.Finalizers = []string{tenancy.Finalizer}
	require.NoError(t, hub.Update(context.Background(), p))
	require.NoError(t, hub.Delete(context.Background(), p))
	require.Contains(t, create(), "project payments/api is being removed")
}
