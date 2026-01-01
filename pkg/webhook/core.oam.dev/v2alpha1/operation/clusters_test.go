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
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	clusterv1 "open-cluster-management.io/api/cluster/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// create is what becomes of an Operation with spec that alice sends hub: both webhooks, the second on what the first left.
func create(t *testing.T, hub client.Client, d access.Decider, spec map[string]interface{}) (*v2alpha1.Operation, admission.Response) {
	t.Helper()
	if _, given := spec["clusters"]; !given {
		spec["clusters"] = nil
	}
	req := request(spec)
	o := map[string]interface{}{}
	require.NoError(t, json.Unmarshal(req.Object.Raw, &o))
	delete(o["spec"].(map[string]interface{}), "invoker")
	if o["spec"].(map[string]interface{})["clusters"] == nil {
		delete(o["spec"].(map[string]interface{}), "clusters")
	}
	req.Object.Raw, _ = json.Marshal(o)
	resp := Stamper{Client: hub}.Handle(context.Background(), req)
	require.True(t, resp.Allowed, resp.Result)
	for _, p := range resp.Patches {
		switch p.Path {
		case "/spec/invoker":
			o["spec"].(map[string]interface{})["invoker"] = p.Value
		case "/spec/clusters":
			o["spec"].(map[string]interface{})["clusters"] = p.Value
		default:
			require.Fail(t, "patched "+p.Path)
		}
	}
	req.Object.Raw, _ = json.Marshal(o)
	op := &v2alpha1.Operation{}
	require.NoError(t, json.Unmarshal(req.Object.Raw, op))
	return op, (&Validator{Client: hub, Decider: d}).Handle(context.Background(), req)
}

func TestWhereAnOperationRuns(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	account := oamoperation.DefaultServiceAccount
	t.Cleanup(func() { oamoperation.DefaultServiceAccount = account })
	oamoperation.DefaultServiceAccount = "vela-operations"
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, clusterv1.Install(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	tmpl := func(name string, scope v2alpha1.OperationAttachScope, region string) *v2alpha1.OperationTemplate {
		out := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
		out.Spec.Attach.Scope = scope
		if region != "" {
			out.Spec.Attach.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"region": region}}
		}
		return out
	}
	// db is in the hub, once left blank, and in both regions; twice is in two namespaces of one cluster.
	rt := dispatched("prod-us", "prod-eu", "")
	rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, managed("twice", "one", "prod-eu"), managed("twice", "two", "prod-eu"))
	app := payments()
	app.Spec.Components = append(app.Spec.Components, app.Spec.Components[0], app.Spec.Components[0])
	app.Spec.Components[2].Name, app.Spec.Components[3].Name = "twice", "nowhere"
	once := func(name string) *v2alpha1.OperationTemplate {
		out := tmpl(name, v2alpha1.OperationAttachScopeApplication, "")
		out.Spec.Attach.RunOnce = true
		return out
	}
	quiet := payments()
	quiet.Name = "quiet"
	hub := fake.NewClientBuilder().WithScheme(s).WithObjects(app, rt, cluster("prod-eu", "eu"), cluster("prod-us", "us"), cluster("spare", "eu"),
		tmpl("backup", v2alpha1.OperationAttachScopeComponent, ""), tmpl("backup-eu", v2alpha1.OperationAttachScopeComponent, "eu"),
		tmpl("backup-ap", v2alpha1.OperationAttachScopeComponent, "ap"), tmpl("failover", v2alpha1.OperationAttachScopeApplication, ""),
		once("restart"), quiet, tmpl("report", v2alpha1.OperationAttachScopeNone, ""), tmpl("report-eu", v2alpha1.OperationAttachScopeNone, "eu")).Build()
	for _, name := range []string{"prod-eu", "prod-us", "new"} {
		require.NoError(t, hub.Create(context.Background(), &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: name}}))
	}
	for name, region := range map[string]string{"rotate": "", "rotate-eu": "eu"} {
		require.NoError(t, hub.Create(context.Background(), tmpl(name, v2alpha1.OperationAttachScopeCluster, region)))
	}
	itself := func(name string) map[string]interface{} {
		return map[string]interface{}{"kind": "Cluster", "name": name}
	}
	whole := func(app string) map[string]interface{} {
		return map[string]interface{}{"kind": "Application", "name": app}
	}
	component := func(name string) map[string]interface{} {
		return map[string]interface{}{"kind": "Component", "application": "payments", "name": name}
	}
	for name, tc := range map[string]struct {
		template string
		target   map[string]interface{}
		clusters []interface{}
		runs     []string
		warned   string
		refused  string
	}{
		"everywhere its target is":                    {template: "backup", target: component("db"), runs: []string{"local", "prod-eu", "prod-us"}},
		"everywhere its Application is":               {template: "failover", target: map[string]interface{}{"kind": "Application", "name": "payments"}, runs: []string{"local", "prod-eu", "prod-us"}},
		"in the hub without a target":                 {template: "report", runs: []string{"local"}},
		"where it says, in the order it says":         {template: "backup", target: component("db"), clusters: []interface{}{"prod-us", "local"}, runs: []string{"prod-us", "local"}},
		"anywhere known without a target":             {template: "report", clusters: []interface{}{"spare"}, runs: []string{"spare"}},
		"where the template allows":                   {template: "backup-eu", target: component("db"), runs: []string{"prod-eu"}, warned: "does not run in local, prod-us, where Component db also is: the template's clusterSelector is region=eu"},
		"one that was named warns of no other":        {template: "backup", target: component("db"), clusters: []interface{}{"prod-eu"}, runs: []string{"prod-eu"}},
		"not where the template does not allow":       {template: "backup-eu", target: component("db"), clusters: []interface{}{"prod-eu", "prod-us"}, refused: "spec.clusters[1]: Forbidden: OperationTemplate backup-eu does not run in cluster prod-us: its clusterSelector is region=eu"},
		"nor anywhere when it allows none":            {template: "backup-ap", target: component("db"), refused: "the clusterSelector of OperationTemplate backup-ap, region=ap, matches no cluster Component db is in"},
		"nor in the hub, which has no labels":         {template: "report-eu", refused: "region=eu, matches no cluster"},
		"not where its target is not":                 {template: "backup", target: component("db"), clusters: []interface{}{"spare"}, refused: "spec.clusters[0]: Forbidden: Component db is not in cluster spare, only in local, prod-eu, prod-us"},
		"not in a cluster nobody joined":              {template: "report", clusters: []interface{}{"local", "gone"}, refused: `spec.clusters[1]: Not found: "gone"`},
		"not on a target dispatched nowhere":          {template: "backup", target: component("nowhere"), refused: "Component nowhere is not dispatched to any cluster yet"},
		"once, for all the clusters its target is in": {template: "restart", target: whole("payments"), runs: []string{"local"}},
		"once, for one dispatched nowhere":            {template: "restart", target: whole("quiet"), runs: []string{"local"}},
		"once, where it says the hub":                 {template: "restart", target: whole("payments"), clusters: []interface{}{"local"}, runs: []string{"local"}},
		"nor once, on one that is not there":          {template: "restart", target: whole("gone"), refused: "no Application gone in payments-prod"},
		"not elsewhere when it runs once":             {template: "restart", target: whole("payments"), clusters: []interface{}{"prod-eu"}, refused: "spec.clusters: Forbidden: OperationTemplate restart runs once, in the hub, for the whole Application: leave clusters out"},
		"in the cluster it is against":                {template: "rotate", target: itself("prod-eu"), runs: []string{"prod-eu"}},
		"in that one, where it says so":               {template: "rotate", target: itself("prod-eu"), clusters: []interface{}{"prod-eu"}, runs: []string{"prod-eu"}},
		"in that one, which its template selects":     {template: "rotate-eu", target: itself("prod-eu"), runs: []string{"prod-eu"}},
		"not in one its template does not select":     {template: "rotate-eu", target: itself("prod-us"), refused: "OperationTemplate rotate-eu does not run in cluster prod-us: its clusterSelector is region=eu"},
		"nor in any but the one it is against":        {template: "rotate", target: itself("prod-eu"), clusters: []interface{}{"prod-eu", "prod-us"}, refused: "it runs in cluster prod-eu, its target, and in no other: leave clusters out"},
		"not against one with no SpokeCluster here":   {template: "rotate", target: itself("spare"), refused: "no SpokeCluster spare in payments-prod"},
		"not against one that has not joined":         {template: "rotate", target: itself("new"), refused: `Not found: "new"`},
		"not against a cluster with another's":        {template: "report", target: itself("prod-eu"), refused: "spec.target"},
		"nor with a cluster's against nothing":        {template: "rotate", refused: "spec.target"},
		"not on a component in two namespaces there":  {template: "backup", target: component("twice"), refused: "it is in more than one namespace of cluster prod-eu (one, two)"},
	} {
		t.Run(name, func(t *testing.T) {
			spec := map[string]interface{}{"template": tc.template}
			if tc.target != nil {
				spec["target"] = tc.target
			}
			if tc.clusters != nil {
				spec["clusters"] = tc.clusters
			}
			op, resp := create(t, hub, everything{}, spec)
			if tc.refused != "" {
				require.False(t, resp.Allowed)
				require.Contains(t, resp.Result.Message, tc.refused)
				return
			}
			require.True(t, resp.Allowed, resp.Result)
			require.Equal(t, tc.runs, op.Spec.Clusters)
			if tc.warned == "" {
				require.Empty(t, resp.Warnings)
			} else {
				require.Len(t, resp.Warnings, 1)
				require.Contains(t, resp.Warnings[0], tc.warned)
			}
		})
	}

	backup := func(may ...string) admission.Response {
		allow := map[string]bool{"invoke operationtemplates/vela-system.backup in payments-prod": true}
		for _, m := range may {
			allow["operate "+m+" in payments-prod"] = true
		}
		_, resp := create(t, hub, &grants{allow: allow}, map[string]interface{}{"template": "backup", "target": component("db")})
		return resp
	}
	t.Run("each cluster it fills in is asked about", func(t *testing.T) {
		resp := backup("applications/payments", "virtualclusters/local", "virtualclusters/prod-eu")
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "may not operate on cluster prod-us")
		require.NotContains(t, resp.Result.Message, "prod-eu")
		require.True(t, backup("applications/payments", "virtualclusters/local", "virtualclusters/prod-eu", "virtualclusters/prod-us").Allowed)
	})
	t.Run("so is each its Application is in, when it runs once", func(t *testing.T) {
		restart := func(may ...string) admission.Response {
			allow := map[string]bool{"invoke operationtemplates/vela-system.restart in payments-prod": true}
			for _, m := range may {
				allow["operate "+m+" in payments-prod"] = true
			}
			_, resp := create(t, hub, &grants{allow: allow}, map[string]interface{}{"template": "restart", "target": whole("payments")})
			return resp
		}
		resp := restart("applications/payments", "virtualclusters/local", "virtualclusters/prod-eu")
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "may not operate on cluster prod-us, which Application payments is in")
		require.NotContains(t, resp.Result.Message, "prod-eu")
		require.True(t, restart("applications/payments", "virtualclusters/local", "virtualclusters/prod-eu", "virtualclusters/prod-us").Allowed)
		require.NotContains(t, restart("virtualclusters/local").Result.Message, "prod-", "one who may not act on it is not told where it is")
	})
	t.Run("a cluster it is against is asked about by itself", func(t *testing.T) {
		rotate := func(may ...string) admission.Response {
			allow := map[string]bool{}
			for _, m := range may {
				allow[m+" in payments-prod"] = true
			}
			_, resp := create(t, hub, &grants{allow: allow}, map[string]interface{}{"template": "rotate", "target": itself("prod-eu")})
			return resp
		}
		invoke, operate := "invoke operationtemplates/vela-system.rotate", "operate virtualclusters/prod-eu"
		resp := rotate(invoke)
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "may not operate on cluster prod-eu")
		require.False(t, rotate(operate).Allowed)
		require.True(t, rotate(invoke, operate).Allowed)
	})
	t.Run("one who may not act on the target is not told where it is", func(t *testing.T) {
		resp := backup("virtualclusters/local")
		require.Contains(t, resp.Result.Message, "may not operate on Application payments")
		require.NotContains(t, resp.Result.Message, "prod-")
	})
	t.Run("an Operation the mutating webhook never saw", func(t *testing.T) {
		resp := (&Validator{Client: hub, Decider: everything{}}).Handle(context.Background(), request(map[string]interface{}{
			"template": "backup", "target": component("db"), "clusters": []interface{}{}}))
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "did not record where it runs")
	})
}
