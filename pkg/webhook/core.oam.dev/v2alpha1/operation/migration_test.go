/*
Copyright 2023 The KubeVela Authors.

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
	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

func TestOnlyKubeVelaMigrates(t *testing.T) {
	enforced(t)
	app := payments()
	app.UID = "payments"
	mover := scoped("to-postgres", v2alpha1.OperationAttachScopeComponent)
	mover.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "mysql", To: "postgres", Leftovers: v2alpha1.OperationLeftoversKeep}}
	mine := mover.DeepCopy()
	mine.Namespace, mine.Spec.Attach.Hook = "payments-prod", nil
	for name, tc := range map[string]struct {
		who     string
		change  func(*v2alpha1.Operation)
		refused string
	}{
		"as the rollout starts it":        {},
		"by anyone else":                  {who: "alice", refused: "only KubeVela migrates a component"},
		"of no Application":               {change: func(op *v2alpha1.Operation) { op.OwnerReferences = nil }, refused: "Application payments does not own it"},
		"of one there was":                {change: func(op *v2alpha1.Operation) { op.OwnerReferences[0].UID = "older" }, refused: "Application payments does not own it"},
		"against another Application":     {change: func(op *v2alpha1.Operation) { op.Spec.Target.Application = "billing" }, refused: "Application billing does not own it"},
		"against nothing":                 {change: func(op *v2alpha1.Operation) { op.Spec.Target = nil }, refused: "an Application's rollout starts it"},
		"dispatched by another Operation": {change: func(op *v2alpha1.Operation) { op.Labels = map[string]string{v2alpha1.LabelOperationParent: "run"} }, refused: "an Application's rollout starts it"},
		"for another":                     {change: func(op *v2alpha1.Operation) { op.Spec.Invoker.User = "alice" }, refused: "spec.invoker: Forbidden"},
		"from a type it is not for":       {change: func(op *v2alpha1.Operation) { op.Spec.Migration.From = "oracle" }, refused: "OperationTemplate to-postgres does not migrate oracle to postgres"},
		"to a type it is not for":         {change: func(op *v2alpha1.Operation) { op.Spec.Migration.To = "oracle" }, refused: "OperationTemplate to-postgres does not migrate mysql to oracle"},
		"with a template not there":       {change: func(op *v2alpha1.Operation) { op.Spec.Template = "none" }, refused: "no OperationTemplate none in vela-system"},
		"where the component is not":      {change: func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"prod-us"} }, refused: "is not in cluster prod-us"},
	} {
		t.Run(name, func(t *testing.T) {
			op := oamoperation.NewMigration(app, "move", "db", "local", v2alpha1.OperationMove{From: "mysql", To: "postgres", Revision: "payments-v1"}, mover)
			who := vela
			if tc.who != "" {
				who = tc.who
			}
			op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who, Groups: []string{"payments-oncall"}}
			if tc.change != nil {
				tc.change(op)
			}
			// The project has a template of that name too, which is not the one that runs.
			hub := migrationHub(t, app, mover, mine)
			g := &grants{}
			resp := (&Validator{Client: hub, Live: hub, Decider: g, Self: &Self{name: vela}}).Handle(context.Background(), created(who, op))
			require.Empty(t, g.asked, "nobody invokes it")
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, tc.refused)
		})
	}
}

func migrationHub(t *testing.T, objs ...client.Object) client.Client {
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	return fake.NewClientBuilder().WithScheme(s).WithObjects(append(objs, dispatched("local"))...).Build()
}

func TestAHubWithoutRevisionsTakesNoMigrations(t *testing.T) {
	const refused = "this hub keeps no ApplicationRevisions"
	tmpl := scoped("to-postgres", v2alpha1.OperationAttachScopeComponent)
	says := func(tmpl *v2alpha1.OperationTemplate, none bool) string {
		raw, err := json.Marshal(tmpl)
		require.NoError(t, err)
		req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Create, Namespace: tmpl.Namespace, Object: runtime.RawExtension{Raw: raw}}}
		return (&TemplateValidator{Client: migrationHub(t), Decider: everything{}, NoRevisions: none}).Handle(context.Background(), req).Result.Message
	}
	require.NotContains(t, says(tmpl, true), refused)
	tmpl.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "mysql", To: "postgres", Leftovers: v2alpha1.OperationLeftoversKeep}}
	require.NotContains(t, says(tmpl, false), refused)
	require.Contains(t, says(tmpl, true), refused)
}
