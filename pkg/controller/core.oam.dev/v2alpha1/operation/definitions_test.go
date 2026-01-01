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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/oam"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// uninstall takes every definition from h, with its revisions, as removing what ships them does.
func (h *hub) uninstall(t *testing.T) {
	t.Helper()
	for _, obj := range []client.Object{&v1beta1.ComponentDefinition{}, &v1beta1.WorkflowStepDefinition{}, &v1beta1.SourceDefinition{}, &v1beta1.DefinitionRevision{}} {
		require.NoError(t, h.Client.DeleteAllOf(context.Background(), obj, client.InNamespace("vela-system")))
	}
}

// deployed gives the Application store the revision that its controller makes as it deploys it.
func (s *store) deployed(t *testing.T) *v1beta1.ApplicationRevision {
	t.Helper()
	ctx, app := context.Background(), &v1beta1.Application{}
	require.NoError(t, s.Client.Get(ctx, client.ObjectKey{Namespace: "team", Name: "store"}, app))
	app.UID, app.Status.LatestRevision = "store-uid", &common.Revision{Name: "store-v1", Revision: 1}
	require.NoError(t, s.Client.Update(ctx, app))
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "store-v1", Labels: map[string]string{oam.LabelAppName: "store"},
		OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(app, v1beta1.ApplicationKindVersionKind)}}}
	rev.Spec.Application = *app.DeepCopy()
	rev.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{}
	defs := &v1beta1.ComponentDefinitionList{}
	require.NoError(t, s.Client.List(ctx, defs))
	for i := range defs.Items {
		rev.Spec.ComponentDefinitions[defs.Items[i].Name] = &defs.Items[i]
	}
	require.NoError(t, s.Client.Create(ctx, rev))
	return rev
}

func TestAnOperationEndsOnTheDefinitionsItStartedWith(t *testing.T) {
	s := sourcingStore(t, suspending("wait"), dumping("after", map[string]interface{}{"region": "$(source.dr.region)"}), dispatchStep("backups", saveDatabases))
	s.deployed(t)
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

func TestATargetIsNotReadFromARevisionThatIsNotItsOwn(t *testing.T) {
	for name, change := range map[string]func(*v1beta1.ApplicationRevision){
		"another Application's":      func(rev *v1beta1.ApplicationRevision) { rev.OwnerReferences[0].UID = "another" },
		"one that somebody made":     func(rev *v1beta1.ApplicationRevision) { rev.OwnerReferences = nil },
		"one labelled for another's": func(rev *v1beta1.ApplicationRevision) { rev.Labels[oam.LabelAppName] = "shop" },
	} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t, nil, suspending("wait"))
			rev := s.deployed(t)
			change(rev)
			rev.Spec.Application.Spec.Components[0].Name = "planted"
			require.NoError(t, s.Client.Update(context.Background(), rev))
			app := &v1beta1.Application{}
			require.NoError(t, s.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "store"}, app))
			af, err := appfile.NewApplicationParser(s.Client).GenerateAppFileAsDeployed(context.Background(), app)
			require.NoError(t, err)
			require.Equal(t, "orders", af.Components[0].Name, "it is read as it is instead")
		})
	}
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

func TestAChildIsNotStartedWithoutADefinitionItsParentNeverKept(t *testing.T) {
	taken := v2alpha1.OperationTemplateSnapshot{Name: "a", StepDefinitions: []v2alpha1.OperationStepDefinition{{Type: "a", Namespace: "vela-system", Revision: "a-v1"}}}
	_, err := opoperation.PassDefinitions(nil, taken)
	require.EqualError(t, err, "step type a: the Operation above did not keep DefinitionRevision vela-system/a-v1 when it started")
}
