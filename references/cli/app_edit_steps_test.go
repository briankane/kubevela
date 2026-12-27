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

package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/appedit"
)

// stepsHub is editHub with a few types of step.
func stepsHub(t *testing.T, change func(*v1beta1.Application)) *placesHub {
	t.Helper()
	h := editHub(t, change)
	for _, name := range []string{"deploy", "suspend", "notification", "step-group"} {
		require.NoError(t, h.Client.Create(context.Background(), &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}))
	}
	require.NoError(t, h.Client.Create(context.Background(), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "workflowstep-schema-notification"},
		Data: map[string]string{types.DefaultUISchema: `[{"jsonKey":"to","label":"To","uiType":"Input","validate":{"required":true}}]`,
			types.OpenapiV3JSONSchema: `{"type":"object","required":["to"],"properties":{"to":{"type":"string"}}}`}}))
	return h
}

func unmanaged(a *v1beta1.Application) { a.Spec.Workflow = nil }

func TestStepsAreChangedByAScript(t *testing.T) {
	h := stepsHub(t, nil)
	const line = "step add shop tell --type notification --set to=ops --if status.deploy.failed --timeout 5m"
	_, _, err := h.edit(t, NewWorkflowCommand, line)
	exits(t, ui.CodeUsage, err, "this needs --yes: Add step tell to shop?")
	require.Len(t, h.shop(t).Spec.Workflow.Steps, 1)

	agreeing(t)
	do := func(line string) string {
		t.Helper()
		out, errOut, err := h.edit(t, NewWorkflowCommand, line)
		require.NoError(t, err, errOut)
		return out + errOut
	}
	require.Contains(t, do(line), "Step tell is added to shop.\n")
	tell := h.shop(t).Spec.Workflow.Steps[1]
	require.Equal(t, "notification", tell.Type)
	require.Equal(t, "status.deploy.failed", tell.If)
	require.Equal(t, "5m", tell.Timeout)
	require.JSONEq(t, `{"to":"ops"}`, propertiesOf(t, tell.Properties))

	do("step add shop approve --type suspend --before tell")
	require.Equal(t, []string{"deploy", "approve", "tell"}, appedit.StepNames(&h.shop(t).Spec))
	do("step move shop approve --first")
	require.Equal(t, []string{"approve", "deploy", "tell"}, appedit.StepNames(&h.shop(t).Spec))

	require.Contains(t, do("step edit shop tell --if= --timeout= --depends-on deploy"), "Step tell of shop is changed.")
	tell = h.shop(t).Spec.Workflow.Steps[2]
	require.Empty(t, tell.If+tell.Timeout)
	require.Equal(t, []string{"deploy"}, tell.DependsOn)
	require.JSONEq(t, `{"to":"ops"}`, propertiesOf(t, tell.Properties), "the parameters stay as they are")
	do("step edit shop tell --set to=dev --depends-on=")
	require.JSONEq(t, `{"to":"dev"}`, propertiesOf(t, h.shop(t).Spec.Workflow.Steps[2].Properties))

	require.Contains(t, do("step delete shop deploy"), "No deploy step is left")
	do("step delete shop approve")
	require.Contains(t, do("step delete shop tell"), "KubeVela deploys shop by itself then.")
	require.Nil(t, h.shop(t).Spec.Workflow)
}

func TestStepsThatCanNotBeChangedSo(t *testing.T) {
	agreeing(t)
	for line, want := range map[string]struct {
		code int
		says string
	}{
		"edit shop":                                                     {ui.CodeUsage, "workflow step add, edit, move or delete"},
		"step add shop":                                                 {ui.CodeUsage, "say which step: workflow step add <app> <step>"},
		"step add shop tell":                                            {ui.CodeUsage, "--type"},
		"step add shop deploy --type suspend":                           {ui.CodeUsage, "there is a step deploy already"},
		"step add shop tell --type notificaton":                         {ui.CodeUsage, "there is no step type notificaton"},
		"step add shop tell --type notification":                        {ui.CodeUsage, "missing to"},
		"step add shop all --type step-group":                           {ui.CodeUsage, "add that with --group all"},
		"step add shop wait --type suspend --timeout soon":              {ui.CodeUsage, "--timeout soon is not a time"},
		"step add shop wait --type suspend --first --after deploy":      {ui.CodeUsage, "--first and --after can't go together"},
		"step add shop wait --type suspend --after nope":                {ui.CodeUsage, "there is no step nope to go next to: it has deploy"},
		"step add shop wait --type suspend --depends-on nope":           {ui.CodeUsage, "can't depend on nope"},
		"step add shop wait --type suspend --first --depends-on deploy": {ui.CodeUsage, "which would come after it"},
		"step edit shop deploy":                                         {ui.CodeUsage, "nothing to change"},
		"step edit shop nope --set a=b":                                 {ui.CodeFailed, "there is no step nope: it has deploy"},
		"step move shop deploy":                                         {ui.CodeUsage, "say where it goes"},
	} {
		h := stepsHub(t, nil)
		_, _, err := h.edit(t, NewWorkflowCommand, line)
		require.Error(t, err, line)
		require.Contains(t, err.Error(), want.says, line)
		require.Equal(t, want.code, ui.ExitCode(err), line)
		require.Len(t, h.shop(t).Spec.Workflow.Steps, 1, line)
	}

	h := stepsHub(t, func(a *v1beta1.Application) { a.Spec.Workflow = &v1beta1.Workflow{Ref: "shared"} })
	_, _, err := h.edit(t, NewWorkflowCommand, "step add shop wait --type suspend")
	exits(t, ui.CodeFailed, err, "its steps are those of the workflow shared")
	h = stepsHub(t, unmanaged)
	_, _, err = h.edit(t, NewWorkflowCommand, "step delete shop deploy")
	exits(t, ui.CodeFailed, err, "application shop has no steps of its own")
}

func TestTheFirstStepKeepsWhatKubeVelaDoesByItself(t *testing.T) {
	agreeing(t)
	h := stepsHub(t, unmanaged)
	_, errOut, err := h.edit(t, NewWorkflowCommand, "step add shop tell --type notification --set to=ops")
	require.NoError(t, err, errOut)
	require.Contains(t, errOut, "what it does now is written as a step first")
	w := h.shop(t).Spec.Workflow
	require.Equal(t, []string{"deploy-eu", "tell"}, appedit.StepNames(&h.shop(t).Spec))
	require.JSONEq(t, `{"policies":["eu"]}`, propertiesOf(t, w.Steps[0].Properties))
}

func TestAStepIsAddedAndMovedByAPerson(t *testing.T) {
	h := stepsHub(t, nil)
	// Add a Step, its name, its type (deploy, notification, suspend; a group is not offered), To, then yes.
	_, screen, err := asPerson(t, h.rolloutHub, NewWorkflowCommand, []string{"1", "tell", "2", "ops", "y"}, "edit", "shop", "-n", "prod")
	require.NoError(t, err, screen)
	require.NotContains(t, screen, "step-group")
	require.Contains(t, screen[strings.LastIndex(screen, "workflow step add shop tell"):], "--type notification --set to=ops --yes")
	require.Equal(t, []string{"deploy", "tell"}, appedit.StepNames(&h.shop(t).Spec))

	// Move a Step, tell, First, then yes.
	_, screen, err = asPerson(t, h.rolloutHub, NewWorkflowCommand, []string{"3", "2", "1", "y"}, "edit", "shop", "-n", "prod")
	require.NoError(t, err, screen)
	require.Contains(t, screen[strings.LastIndex(screen, "workflow step move shop tell"):], "--first")
	require.Equal(t, []string{"tell", "deploy"}, appedit.StepNames(&h.shop(t).Spec))
}

func TestAComponentThatNoStepDeploysIsSaid(t *testing.T) {
	agreeing(t)
	h := stepsHub(t, func(a *v1beta1.Application) { a.Spec.Workflow.Steps[0].Type = "notification" })
	_, errOut, err := h.edit(t, NewComponentsCommand, "add shop web --type worker")
	require.NoError(t, err)
	require.Contains(t, errOut, "No step of the workflow deploys web yet")
	_, errOut, err = stepsHub(t, nil).edit(t, NewComponentsCommand, "add shop web --type worker")
	require.NoError(t, err)
	require.NotContains(t, errOut, "deploys web yet")
}
