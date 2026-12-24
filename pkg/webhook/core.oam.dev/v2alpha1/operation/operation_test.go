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

package operation

import (
	"context"
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/features"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// grants allows the requests it lists, as "<verb> <resource>/<name> in <namespace>", and records every one asked.
type grants struct {
	allow map[string]bool
	asked []string
	// subject is the last to ask.
	subject access.Subject
}

func (g *grants) Decide(_ context.Context, r access.Request) (access.Decision, error) {
	k := r.Verb + " " + r.Resource + "/" + r.Name + " in " + r.Namespace
	g.asked, g.subject = append(g.asked, r.Subject.User+": "+k), r.Subject
	return access.Decision{Allowed: g.allow[k]}, nil
}

func template(ns, name, impact string) *unstructured.Unstructured {
	u := &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "core.oam.dev/v2alpha1", "kind": "OperationTemplate",
		"metadata": map[string]interface{}{"namespace": ns, "name": name},
		"spec": map[string]interface{}{"attach": map[string]interface{}{"scope": "Component"}, "workflow": map[string]interface{}{"steps": []interface{}{
			map[string]interface{}{"name": "a", "type": "noop", "meta": map[string]interface{}{"impact": "Safe"}},
			map[string]interface{}{"name": "b", "type": "noop", "subSteps": []interface{}{
				map[string]interface{}{"name": "c", "type": "noop", "meta": map[string]interface{}{"impact": impact}}}},
		}}},
	}}
	return u
}

// request is alice creating an Operation with op as its spec, as the mutating webhook leaves it. It runs in the hub unless
// op says where.
func request(op map[string]interface{}) admission.Request {
	op = maps.Clone(op)
	if _, given := op["clusters"]; !given {
		op["clusters"] = []interface{}{"local"}
	}
	op["invoker"] = map[string]interface{}{"user": "alice", "groups": []interface{}{"payments-oncall"}}
	raw, _ := json.Marshal(map[string]interface{}{"apiVersion": "core.oam.dev/v2alpha1", "kind": "Operation",
		"metadata": map[string]interface{}{"namespace": "payments-prod", "name": "run"}, "spec": op})
	return admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
		Operation: admissionv1.Create, Namespace: "payments-prod", Name: "run",
		UserInfo: authnv1.UserInfo{Username: "alice", Groups: []string{"payments-oncall"}},
		Object:   runtime.RawExtension{Raw: raw}}}
}

func TestOperationIsCheckedAsItsInvoker(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1alpha1.AddToScheme(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		template("vela-system", "s3-backup", "Safe"),
		template("vela-system", "restore", "Irreversible"),
		template("vela-system", "wipe", "Irreversible"),
		template("payments-prod", "restore", "Disruptive"),
		payments(), dispatched("local", "prod-eu"),
	).Build()
	backup := map[string]interface{}{"template": "s3-backup", "target": map[string]interface{}{"kind": "Component", "application": "payments", "name": "db"}, "clusters": []interface{}{"prod-eu"}}
	all := map[string]bool{
		"invoke operationtemplates/vela-system.s3-backup in payments-prod": true,
		"operate applications/payments in payments-prod":                   true,
		"operate virtualclusters/prod-eu in payments-prod":                 true,
	}
	for _, tc := range []struct {
		name    string
		spec    map[string]interface{}
		allow   map[string]bool
		mode    access.Mode
		refused []string
		asked   []string
		// noTenants turns the EnableTenants gate off.
		noTenants bool
	}{
		{name: "the three checks, as the person, in the Operation's namespace", spec: backup, allow: all, mode: access.ModeEnforce,
			asked: []string{"alice: invoke operationtemplates/vela-system.s3-backup in payments-prod",
				"alice: operate applications/payments in payments-prod", "alice: operate virtualclusters/prod-eu in payments-prod"}},
		{name: "each check refuses on its own", spec: backup, allow: map[string]bool{}, mode: access.ModeEnforce,
			refused: []string{"may not invoke OperationTemplate vela-system/s3-backup", "may not operate on Application payments"}},
		{name: "a cluster included", spec: backup, allow: map[string]bool{"invoke operationtemplates/vela-system.s3-backup in payments-prod": true, "operate applications/payments in payments-prod": true},
			mode: access.ModeEnforce, refused: []string{"may not operate on cluster prod-eu"}},
		{name: "a template in the Operation's namespace comes first", spec: map[string]interface{}{"template": "restore", "target": map[string]interface{}{"kind": "Component", "application": "payments", "name": "db"}},
			mode: access.ModeEnforce, asked: []string{"alice: invoke operationtemplates/payments-prod.restore in payments-prod",
				"alice: operate applications/payments in payments-prod"}, refused: []string{"payments-prod/restore"}},
		{name: "an irreversible step asks operate-irreversible, sub-steps included", spec: map[string]interface{}{"template": "wipe", "target": map[string]interface{}{"kind": "Component", "application": "payments", "name": "db"}},
			mode: access.ModeEnforce, allow: map[string]bool{"invoke operationtemplates/vela-system.wipe in payments-prod": true, "operate-irreversible applications/payments in payments-prod": true, "operate virtualclusters/local in payments-prod": true},
			asked: []string{"alice: invoke operationtemplates/vela-system.wipe in payments-prod", "alice: operate-irreversible applications/payments in payments-prod", "alice: operate virtualclusters/local in payments-prod"}},
		{name: "a missing template is refused", spec: map[string]interface{}{"template": "nope"}, mode: access.ModeEnforce, refused: []string{"no OperationTemplate nope in payments-prod or vela-system"}},
		{name: "audit warns and admits", spec: backup, allow: map[string]bool{}, mode: access.ModeAudit},
		{name: "off refuses as enforce does", spec: backup, allow: map[string]bool{}, mode: access.ModeOff,
			refused: []string{"may not invoke OperationTemplate vela-system/s3-backup"}},
		{name: "a hub without Tenants asks the same", spec: backup, allow: all, mode: access.ModeOff, noTenants: true,
			asked: []string{"alice: invoke operationtemplates/vela-system.s3-backup in payments-prod",
				"alice: operate applications/payments in payments-prod", "alice: operate virtualclusters/prod-eu in payments-prod"}},
		{name: "a hub without Tenants refuses", spec: backup, allow: map[string]bool{}, mode: access.ModeOff, noTenants: true,
			refused: []string{"may not invoke OperationTemplate vela-system/s3-backup"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			access.AccessMode = tc.mode
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, !tc.noTenants)
			g := &grants{allow: tc.allow}
			resp := (&Validator{Client: c, Decider: g}).Handle(context.Background(), request(tc.spec))
			if len(tc.refused) > 0 {
				require.False(t, resp.Allowed)
				for _, r := range tc.refused {
					require.Contains(t, resp.Result.Message, r)
				}
			} else {
				require.True(t, resp.Allowed, resp.Result)
			}
			if tc.mode == access.ModeAudit {
				require.NotEmpty(t, resp.Warnings)
				require.True(t, strings.HasPrefix(resp.Warnings[0], "--access-mode=enforce would refuse"))
			}
			if tc.asked != nil {
				require.Equal(t, tc.asked, append([]string{}, g.asked...))
			}
		})
	}
}

func TestAnInvokerHasTheHubsDefaultUnlessATenantLimitsIt(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1alpha1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	pay := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(template("vela-system", "s3-backup", "Safe"), pay,
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-prod"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "prod"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-prod", Phase: v1alpha1.NamespaceReady}}).Build()
	groups := func() []string {
		g := &grants{}
		(&Validator{Client: c, Decider: g}).Handle(context.Background(), request(map[string]interface{}{"template": "s3-backup"}))
		return g.subject.Groups
	}
	require.Equal(t, []string{"payments-oncall", access.DefaultGroup}, groups())
	pay.Spec.Ceiling = []string{"vela:definitions:standard"}
	require.NoError(t, c.Update(context.Background(), pay))
	require.Equal(t, []string{"payments-oncall"}, groups())
}

func TestALimitedInvokerIsNotToldOfATemplate(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1alpha1.AddToScheme(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	pay := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Ceiling: []string{"vela:definitions:standard"}}}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(pay, payments(),
		template("vela-system", "wipe", "Irreversible"), template("payments-prod", "restore", "Safe"),
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-prod"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "prod"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-prod", Phase: v1alpha1.NamespaceReady}}).Build()
	ask := func(tmpl string) admission.Response {
		return (&Validator{Client: c, Decider: &grants{}}).Handle(context.Background(), request(map[string]interface{}{"template": tmpl,
			"target": map[string]interface{}{"kind": "Component", "application": "payments", "name": "db"}, "clusters": []interface{}{"prod-eu"}}))
	}
	for _, mode := range []access.Mode{access.ModeEnforce, access.ModeOff} {
		t.Run("the hub's template reads as missing under "+string(mode), func(t *testing.T) {
			access.AccessMode = mode
			hidden, missing := ask("wipe"), ask("nothing")
			require.False(t, hidden.Allowed)
			require.Equal(t, strings.ReplaceAll(missing.Result.Message, "nothing", "wipe"), hidden.Result.Message)
			require.Equal(t, missing.Warnings, hidden.Warnings)
		})
	}
	access.AccessMode = access.ModeEnforce
	t.Run("one who asks something of an Operation is told they may not", func(t *testing.T) {
		held := v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended,
			Template: &v2alpha1.OperationTemplateSnapshot{Namespace: "vela-system", Name: "s3-backup"}}
		for _, action := range []v2alpha1.OperationAction{v2alpha1.OperationActionApprove, v2alpha1.OperationActionResume} {
			is, now := *held.DeepCopy(), metav1.Now().Rfc3339Copy()
			is.Request = &v2alpha1.OperationRequest{Action: action, By: "ann", Time: &now}
			resp := (&Validator{Client: c, Live: c, Decider: &grants{}, Self: &Self{name: vela}}).Handle(context.Background(), statusWrite("ann", held, is))
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, "ann may not "+string(action)+" Operation run")
			require.NotContains(t, resp.Result.Message, "OperationTemplate")
		}
	})
	t.Run("the project's own is no secret in it", func(t *testing.T) {
		require.Contains(t, ask("restore").Result.Message, "may not invoke OperationTemplate payments-prod/restore")
	})
	t.Run("without a ceiling they are told", func(t *testing.T) {
		pay.Spec.Ceiling = nil
		require.NoError(t, c.Update(context.Background(), pay))
		require.Contains(t, ask("wipe").Result.Message, "may not invoke OperationTemplate vela-system/wipe")
	})
}

// Nobody runs a migration, whatever they may invoke, and somebody who may not is told no more of it than of any other.
func TestAMigrationIsNotInvoked(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	up := template("vela-system", "up", "Safe")
	require.NoError(t, unstructured.SetNestedStringMap(up.Object, map[string]string{"from": "aws/v1/bucket", "to": "gcp/v1/bucket", "leftovers": "Keep"},
		"spec", "attach", "hook", "migrate"))
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(up, payments(), dispatched("prod-eu")).Build()
	ask := func(d access.Decider) string {
		resp := (&Validator{Client: c, Decider: d}).Handle(context.Background(), request(map[string]interface{}{"template": "up",
			"target": map[string]interface{}{"kind": "Component", "application": "payments", "name": "db"}, "clusters": []interface{}{"prod-eu"}}))
		require.False(t, resp.Allowed)
		return resp.Result.Message
	}
	require.Contains(t, ask(everything{}), "OperationTemplate up is a hook: KubeVela runs it when a component changes")
	refused := ask(&grants{})
	require.Contains(t, refused, "may not invoke")
	require.NotContains(t, refused, "migration")
}

// payments is the Application the Operations here run against.
func payments() *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: "payments", Labels: map[string]string{"tier": "gold"}},
		Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "db", Type: "postgres"}, {Name: "web", Type: "webservice"}}}}
}

// dispatched records both of payments' components in clusters.
func dispatched(clusters ...string) *v1beta1.ResourceTracker {
	tracked := appkeeper.NewAppResourceTracker(payments())
	rt, _ := tracked.NewTracker(v1beta1.ResourceTrackerTypeRoot)
	rt.SetLabels(tracked.TrackerLabels())
	for _, c := range clusters {
		for _, component := range payments().Spec.Components {
			rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, managed(component.Name, "payments-prod", c))
		}
	}
	return rt
}

func managed(component, ns, cluster string) v1beta1.ManagedResource {
	mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: component}}
	mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "apps/v1", "Deployment", ns, component, cluster
	return mr
}

// cluster is one joined to the hub.
func cluster(name, region string) *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, Labels: map[string]string{
		clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "region": region}}}
}

// everything allows whatever is asked.
type everything struct{}

func (everything) Decide(context.Context, access.Request) (access.Decision, error) {
	return access.Decision{Allowed: true}, nil
}

func TestAnOperationMustFitItsTemplate(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	tmpl := func(name string, attach v2alpha1.OperationAttach, cue string) *v2alpha1.OperationTemplate {
		out := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Spec: v2alpha1.OperationTemplateSpec{Attach: attach}}
		if cue != "" {
			out.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: cue}
		}
		return out
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(payments(), dispatched("local"),
		tmpl("backup", v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, AllowedComponentTypes: []string{"postgres"}}, "parameter: {days: *30 | int}"),
		tmpl("failover", v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "gold"}}, RequiredComponentTypes: []string{"postgres"}}, ""),
		tmpl("silver", v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "silver"}}}, ""),
		tmpl("report", v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone}, ""),
	).Build()
	db := map[string]interface{}{"kind": "Component", "application": "payments", "name": "db"}
	app := map[string]interface{}{"kind": "Application", "name": "payments"}
	for name, tc := range map[string]struct {
		spec    map[string]interface{}
		refused string
	}{
		"a component of an allowed type":       {spec: map[string]interface{}{"template": "backup", "target": db}},
		"parameters that fit":                  {spec: map[string]interface{}{"template": "backup", "target": db, "parameters": map[string]interface{}{"days": 7}}},
		"an Application that matches":          {spec: map[string]interface{}{"template": "failover", "target": app}},
		"no target under scope None":           {spec: map[string]interface{}{"template": "report"}},
		"a component of another type":          {spec: map[string]interface{}{"template": "backup", "target": map[string]interface{}{"kind": "Component", "application": "payments", "name": "web"}}, refused: `spec.target: Forbidden: operation template does not allow component type "webservice"`},
		"a component that is not there":        {spec: map[string]interface{}{"template": "backup", "target": map[string]interface{}{"kind": "Component", "application": "payments", "name": "cache"}}, refused: `component "cache" not found in application "payments"`},
		"an Application that is not there":     {spec: map[string]interface{}{"template": "failover", "target": map[string]interface{}{"kind": "Application", "name": "billing"}}, refused: "no Application billing in payments-prod"},
		"an Application that does not match":   {spec: map[string]interface{}{"template": "silver", "target": app}, refused: "does not match operation template's selector"},
		"a target of another kind":             {spec: map[string]interface{}{"template": "backup", "target": app}, refused: "cannot be invoked against a target of kind"},
		"a target left out":                    {spec: map[string]interface{}{"template": "backup"}, refused: "spec.target is required"},
		"a target under scope None":            {spec: map[string]interface{}{"template": "report", "target": app}, refused: "must be omitted"},
		"a parameter of the wrong type":        {spec: map[string]interface{}{"template": "backup", "target": db, "parameters": map[string]interface{}{"days": "seven"}}, refused: "spec.parameters: Invalid value: days: "},
		"a parameter nobody declared":          {spec: map[string]interface{}{"template": "backup", "target": db, "parameters": map[string]interface{}{"dayz": 7}}, refused: "spec.parameters: Invalid value: dayz: field not allowed"},
		"parameters for a template with none":  {spec: map[string]interface{}{"template": "report", "parameters": map[string]interface{}{"days": 7}}, refused: "the template takes no parameters"},
		"every fault is reported in one reply": {spec: map[string]interface{}{"template": "backup", "parameters": map[string]interface{}{"dayz": 7}}, refused: "spec.target is required"},
	} {
		t.Run(name, func(t *testing.T) {
			resp := (&Validator{Client: c, Decider: everything{}}).Handle(context.Background(), request(tc.spec))
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, tc.refused)
		})
	}

	t.Run("someone who may not run it is told only that", func(t *testing.T) {
		resp := (&Validator{Client: c, Decider: &grants{}}).Handle(context.Background(), request(map[string]interface{}{"template": "failover", "target": map[string]interface{}{"kind": "Application", "name": "billing"}}))
		require.False(t, resp.Allowed)
		require.NotContains(t, resp.Result.Message, "no Application billing")
	})
	t.Run("audit lets a refused person through, but not a bad Operation", func(t *testing.T) {
		featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
		prev := access.AccessMode
		t.Cleanup(func() { access.AccessMode = prev })
		access.AccessMode = access.ModeAudit
		resp := (&Validator{Client: c, Decider: &grants{}}).Handle(context.Background(), request(map[string]interface{}{"template": "backup"}))
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "spec.target is required")
	})
}

func TestTheInvokerIsWhoeverAsked(t *testing.T) {
	raw := func(spec map[string]interface{}) admission.Request {
		req := request(spec)
		o := map[string]interface{}{}
		require.NoError(t, json.Unmarshal(req.Object.Raw, &o))
		if inv, given := spec["invoker"]; given {
			o["spec"].(map[string]interface{})["invoker"] = inv
		} else {
			delete(o["spec"].(map[string]interface{}), "invoker")
		}
		req.Object.Raw, _ = json.Marshal(o)
		return req
	}
	stamped := map[string]interface{}{"user": "alice", "groups": []interface{}{"payments-oncall"}}
	s := runtime.NewScheme()
	require.NoError(t, v2alpha1.AddToScheme(s))
	hub := fake.NewClientBuilder().WithScheme(s).Build()

	resp := Stamper{Client: hub}.Handle(context.Background(), raw(map[string]interface{}{"template": "report"}))
	require.True(t, resp.Allowed)
	require.Len(t, resp.Patches, 1)
	require.Equal(t, "/spec/invoker", resp.Patches[0].Path)
	require.Equal(t, stamped, resp.Patches[0].Value)

	resp = Stamper{Client: hub}.Handle(context.Background(), raw(map[string]interface{}{"template": "report", "invoker": stamped}))
	require.True(t, resp.Allowed, "called again on what it stamped")
	require.Empty(t, resp.Patches)

	for _, forged := range []map[string]interface{}{{"user": "bob"}, {"user": "alice", "groups": []interface{}{"system:masters"}}, {"user": "alice"}, {}} {
		resp = Stamper{Client: hub}.Handle(context.Background(), raw(map[string]interface{}{"template": "report", "invoker": forged}))
		require.False(t, resp.Allowed, forged)
		require.Contains(t, resp.Result.Message, "spec.invoker")
	}

	v := &Validator{Client: fake.NewClientBuilder().Build(), Decider: everything{}}
	resp = v.Handle(context.Background(), raw(map[string]interface{}{"template": "report"}))
	require.False(t, resp.Allowed, "an Operation the mutating webhook never saw")
	require.Contains(t, resp.Result.Message, "spec.invoker")
}

func TestAnAdmittedOperationKeepsItsSpec(t *testing.T) {
	v := &Validator{Client: fake.NewClientBuilder().Build(), Decider: &grants{}}
	req := request(map[string]interface{}{"template": "report"})
	req.Operation, req.OldObject = admissionv1.Update, req.Object
	req.UserInfo = authnv1.UserInfo{Username: "the-controller"}
	require.True(t, v.Handle(context.Background(), req).Allowed)
	req.Object = request(map[string]interface{}{"template": "wipe"}).Object
	resp := v.Handle(context.Background(), req)
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "spec is immutable")
}

func TestWhoeverStepsRunAsMustHoldWhatTheTemplateRequires(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	s := runtime.NewScheme()
	require.NoError(t, authzv1.AddToScheme(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	tmpl := template("vela-system", "failover", "Safe")
	require.NoError(t, unstructured.SetNestedMap(tmpl.Object, map[string]interface{}{"serviceAccountName": "db-admin", "requires": []interface{}{
		map[string]interface{}{"apiGroups": []interface{}{""}, "resources": []interface{}{"secrets"}, "resourceNames": []interface{}{"db-creds"}, "verbs": []interface{}{"get"}},
		map[string]interface{}{"apiGroups": []interface{}{"batch"}, "resources": []interface{}{"jobs", "jobs/status"}, "verbs": []interface{}{"get", "create"}},
	}}, "spec", "runAs"))
	held, asked := map[string]bool{}, []authzv1.SubjectAccessReviewSpec{}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(tmpl, payments(), dispatched("local")).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(_ context.Context, _ client.WithWatch, obj client.Object, _ ...client.CreateOption) error {
			r := obj.(*authzv1.SubjectAccessReview)
			a := r.Spec.ResourceAttributes
			asked = append(asked, r.Spec)
			r.Status.Allowed = held[a.Verb+" "+a.Group+"/"+a.Resource+"/"+a.Subresource+"/"+a.Name+" in "+a.Namespace]
			return nil
		}}).Build()
	may := map[string]bool{"invoke operationtemplates/vela-system.failover in payments-prod": true, "operate applications/payments in payments-prod": true, "operate virtualclusters/local in payments-prod": true}
	run := func(may map[string]bool) admission.Response {
		return (&Validator{Client: c, Decider: &grants{allow: may}}).Handle(context.Background(), request(map[string]interface{}{
			"template": "failover", "target": map[string]interface{}{"kind": "Component", "application": "payments", "name": "db"}}))
	}
	all := []string{"get /secrets//db-creds in payments-prod", "get batch/jobs// in payments-prod", "create batch/jobs// in payments-prod",
		"get batch/jobs/status/ in payments-prod", "create batch/jobs/status/ in payments-prod"}
	for _, mode := range []access.Mode{access.ModeOff, access.ModeAudit, access.ModeEnforce} {
		access.AccessMode, held, asked = mode, map[string]bool{all[1]: true}, nil
		resp := run(may)
		require.False(t, resp.Allowed, "%s", mode)
		require.Contains(t, resp.Result.Message, "OperationTemplate vela-system/failover runs as system:serviceaccount:vela-system:db-admin, which may not in payments-prod: "+
			"get secrets db-creds, create jobs.batch, get jobs.batch/status, create jobs.batch/status")
		require.Equal(t, []metav1.StatusCause{
			{Type: oamoperation.CauseLacksAccess, Field: "spec.template", Message: "get secrets db-creds"},
			{Type: oamoperation.CauseLacksAccess, Field: "spec.template", Message: "create jobs.batch"},
			{Type: oamoperation.CauseLacksAccess, Field: "spec.template", Message: "get jobs.batch/status"},
			{Type: oamoperation.CauseLacksAccess, Field: "spec.template", Message: "create jobs.batch/status"},
		}, resp.Result.Details.Causes)
		require.Equal(t, []string{"system:serviceaccounts", "system:serviceaccounts:vela-system", "system:authenticated"}, asked[0].Groups)
		for _, a := range all {
			held[a] = true
		}
		require.True(t, run(may).Allowed, "%s", mode)
	}
	held = nil
	refused := run(nil).Result
	require.NotContains(t, refused.Message, "db-admin", "one who may not invoke it is not told what it runs as")
	require.Nil(t, refused.Details)
}
