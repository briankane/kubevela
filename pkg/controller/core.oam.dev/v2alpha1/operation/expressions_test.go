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
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

const dumpStep = `
import (
	"encoding/json"
	"vela/kube"
)
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "dump-\(context.stepName)", namespace: context.namespace}
	data: all: json.Marshal(parameter)
}}
parameter: {...}
`

func dumping(name string, properties map[string]interface{}) wfv1alpha1.WorkflowStep {
	raw, err := json.Marshal(properties)
	if err != nil {
		panic(err)
	}
	return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "dump", Properties: &runtime.RawExtension{Raw: raw}}}
}

// dumped is what a step's properties were by the time it ran.
func (h *hub) dumped(t *testing.T, step string) map[string]interface{} {
	t.Helper()
	cm := &corev1.ConfigMap{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "dump-" + step}, cm))
	out := map[string]interface{}{}
	require.NoError(t, json.Unmarshal([]byte(cm.Data["all"]), &out))
	return out
}

func dumpingStore(t *testing.T, scope v2alpha1.OperationAttachScope, steps ...wfv1alpha1.WorkflowStep) *store {
	t.Helper()
	s := newStore(t, func(run, _ *v2alpha1.OperationTemplate) {
		run.Spec.Attach.Scope = scope
		run.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: `parameter: {to: string, days: *7 | int, places?: [...string], note?: string}`}
	}, steps...)
	for _, o := range installed("vela-system", "dump", dumpStep) {
		require.NoError(t, s.Client.Create(context.Background(), o))
	}
	return s
}

func (s *store) runOn(t *testing.T, target *v2alpha1.OperationTarget, params string) *v2alpha1.Operation {
	t.Helper()
	op := s.start(t, "nightly")
	op.Spec.Target, op.Spec.Parameters = target, &runtime.RawExtension{Raw: []byte(params)}
	require.NoError(t, s.Client.Update(context.Background(), op))
	s.look(t, op, 4)
	return op
}

var (
	onOrders = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Name: "orders", Application: "store"}
	onStore  = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "store"}
)

func TestAStepReadsEveryFieldItsContextOffers(t *testing.T) {
	for scope, target := range map[v2alpha1.OperationAttachScope]*v2alpha1.OperationTarget{
		v2alpha1.OperationAttachScopeComponent: onOrders, v2alpha1.OperationAttachScopeApplication: onStore, v2alpha1.OperationAttachScopeNone: nil,
	} {
		t.Run(string(scope), func(t *testing.T) {
			offers := opoperation.StepContext(&v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: scope}})
			reads := map[string]interface{}{}
			for _, f := range offers.ReadableFields() {
				reads[f] = "$(context." + f + ")"
			}
			require.NotEmpty(t, reads)
			s := dumpingStore(t, scope, dumping("all", reads))
			op := s.runOn(t, target, `{"to":"eu"}`)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %v", op.Status.Message, stepOn(op, "all"))
			got := s.dumped(t, "all")
			for f := range reads {
				require.Contains(t, got, f)
			}
			require.Equal(t, "nightly", got["operationName"])
			require.Equal(t, string(scope), got["operationScope"])
			require.Equal(t, "local", got["cluster"])
			require.Equal(t, "team", got["namespace"])
			require.Equal(t, map[string]interface{}{"to": "eu", "days": 7.0}, got["operationParams"])
			if target != nil {
				require.Equal(t, "store", got["appName"])
			}
			if target == onOrders {
				require.Equal(t, "orders", got["componentName"])
				require.Equal(t, "ConfigMap", got["output"].(map[string]interface{})["kind"])
			}
		})
	}
}

func TestExpressionsInAStepAreWorkedOutAsItStarts(t *testing.T) {
	skipped := dumping("skipped", map[string]interface{}{"a": "b"})
	skipped.If = "$(context.operationParams.to == 'us')"
	each := dumping("each", map[string]interface{}{"place": "$(each.item)"})
	each.ForEach = &wfv1alpha1.ForEach{Items: &apiextensionsv1.JSON{Raw: []byte(`"$(context.operationParams.places)"`)}}
	s := dumpingStore(t, v2alpha1.OperationAttachScopeApplication, skipped, each,
		dumping("copy", map[string]interface{}{"bucket": "dr-$(context.operationParams.to)", "days": "$(context.operationParams.days + 1)", "env": "$$(POD)"}))
	op := s.runOn(t, onStore, `{"to":"eu","places":["a","b"]}`)

	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, map[string]interface{}{"bucket": "dr-eu", "days": 8.0, "env": "$(POD)"}, s.dumped(t, "copy"))
	require.Contains(t, stepOn(op, "skipped"), "skipped")
	require.Equal(t, map[string]interface{}{"place": "b"}, s.dumped(t, "each-1"))
}

func TestADispatchStepIsGivenWhatItsExpressionsComeTo(t *testing.T) {
	s := dumpingStore(t, v2alpha1.OperationAttachScopeApplication, dispatchStep("save",
		`{"selector":{"componentType":"$(context.operationParams.note)"},"template":"save","cluster":"$(context.operationParams.to)","parameters":{"days":"$(context.operationParams.days)"}}`))
	op := s.runOn(t, onStore, `{"to":"local","note":"db"}`)
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
	child := s.child(t, orders)
	require.NotNil(t, child)
	require.Equal(t, []string{"local"}, child.Spec.Clusters)
	require.JSONEq(t, `{"days":7}`, string(child.Spec.Parameters.Raw))
	require.Nil(t, s.child(t, "nightly-save-media-local"))
}
