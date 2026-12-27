/*
 Copyright 2026. The KubeVela Authors.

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
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// uninstall takes every step and source definition from h, with their revisions, as removing what ships them does.
func (h *hub) uninstall(t *testing.T) {
	t.Helper()
	for _, list := range []client.ObjectList{&v1beta1.WorkflowStepDefinitionList{}, &v1beta1.SourceDefinitionList{}, &v1beta1.DefinitionRevisionList{}} {
		require.NoError(t, h.Client.List(context.Background(), list))
		switch l := list.(type) {
		case *v1beta1.WorkflowStepDefinitionList:
			require.NotEmpty(t, l.Items)
			for i := range l.Items {
				require.NoError(t, h.Client.Delete(context.Background(), &l.Items[i]))
			}
		case *v1beta1.SourceDefinitionList:
			for i := range l.Items {
				require.NoError(t, h.Client.Delete(context.Background(), &l.Items[i]))
			}
		case *v1beta1.DefinitionRevisionList:
			require.NotEmpty(t, l.Items)
			for i := range l.Items {
				require.NoError(t, h.Client.Delete(context.Background(), &l.Items[i]))
			}
		}
	}
}

func TestAnOperationEndsOnTheDefinitionsItStartedWith(t *testing.T) {
	s := sourcingStore(t, suspending("wait"), dumping("after", map[string]interface{}{"region": "$(source.dr.region)"}), dispatchStep("backups", saveDatabases))
	op := s.runOn(t, onStore, `{"to":"where"}`)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)

	s.uninstall(t)
	s.request(t, op, "ann", v2alpha1.OperationActionResume, false)
	s.round(t, op, 6)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %+v", op.Status.Message, op.Status.Workflows)
	require.Equal(t, map[string]interface{}{"region": "eu-west"}, s.dumped(t, "after"))
	children := s.children(t)
	require.Len(t, children, 2)
	for _, name := range children {
		child := s.child(t, name)
		require.Equal(t, v2alpha1.OperationPhaseSucceeded, child.Status.Phase, child.Status.Message)
		kept, err := opoperation.ReadDefinitions(child.Status.Definitions)
		require.NoError(t, err)
		require.Len(t, kept, 1, "a child keeps what its own steps use")
	}

	s.request(t, op, "ann", v2alpha1.OperationActionRestart, true)
	s.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, "a restart runs from them too: %s", op.Status.Message)
}

func TestAnOperationWhoseDefinitionsCannotBeRead(t *testing.T) {
	op := &v2alpha1.Operation{}
	op.Status.Template = &v2alpha1.OperationTemplateSnapshot{Spec: hubTemplate("a").Spec, StepDefinitions: []v2alpha1.OperationStepDefinition{{Type: "a", Namespace: "vela-system", Revision: "a-v1"}}}
	_, err := stepDefinitions(op, nil)
	require.EqualError(t, err, "step type a: status.definitions does not hold DefinitionRevision vela-system/a-v1, which the Operation started with")
	op.Status.Template.SourceDefinitions = op.Status.Template.StepDefinitions
	_, err = sourceDefinitions(op.Status.Template.SourceDefinitions, nil)
	require.EqualError(t, err, "source type a: status.definitions does not hold DefinitionRevision vela-system/a-v1, which the Operation started with")
}
