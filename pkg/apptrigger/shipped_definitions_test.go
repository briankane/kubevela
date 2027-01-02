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

package apptrigger

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	triggerv1alpha1 "github.com/kubevela/kube-trigger/api/core/v1alpha1"
	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

const shippedDir = "../../vela-templates/definitions/actions"

// shippedDefinitions reads the ActionDefinitions KubeVela installs.
func shippedDefinitions(t *testing.T) []*triggerv1alpha1.ActionDefinition {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(shippedDir, "*.yaml"))
	require.NoError(t, err)
	var defs []*triggerv1alpha1.ActionDefinition
	for _, f := range files {
		b, err := os.ReadFile(f)
		require.NoError(t, err)
		d := &triggerv1alpha1.ActionDefinition{}
		require.NoError(t, yaml.Unmarshal(b, d), f)
		defs = append(defs, d)
	}
	return defs
}

func TestEveryInstalledActionHasItsDefinition(t *testing.T) {
	var names []string
	for _, d := range shippedDefinitions(t) {
		require.Equal(t, DefinitionNamespace, d.Namespace, d.Name)
		names = append(names, d.Name)

		source, err := os.ReadFile(filepath.Join(shippedDir, d.Name+".yaml"))
		require.NoError(t, err)
		chart, err := os.ReadFile(filepath.Join("../../charts/vela-core/definitions", "action-"+d.Name+".yaml"))
		require.NoError(t, err, "run vela-templates/gen_definitions.sh")
		require.True(t, strings.HasSuffix(string(chart), string(source)), "%s: run vela-templates/gen_definitions.sh", d.Name)
	}
	slices.Sort(names)
	want := append(slices.Clone(actionTypes), "notify-slack", "notify-webhook", "run-workflowrun")
	slices.Sort(want)
	require.Equal(t, want, names)
}

// runShipped runs the installed action typ with props on stored.
func runShipped(t *testing.T, stored *v1beta1.Application, typ, props string) (*v1beta1.Application, *fakeOperator, error) {
	t.Helper()
	objs := []client.Object{stored}
	for _, d := range shippedDefinitions(t) {
		objs = append(objs, d)
	}
	cli := actionClient(t, interceptor.Funcs{}, objs...)
	op := &fakeOperator{}
	a := v1beta1.ApplicationTriggerAction{Type: typ}
	if props != "" {
		a.Properties = &runtime.RawExtension{Raw: []byte(props)}
	}
	run, err := NewDefinitionAction(cli, &Operations{Reader: cli, Client: cli, Operator: op}, a)
	require.NoError(t, err)
	err = run.Run(context.Background(), engine.Event{Owner: Owner(stored), Trigger: "x",
		Context: map[string]interface{}{"event": "update", "data": map[string]interface{}{"tag": "v7"}}})
	got := &v1beta1.Application{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(stored), got))
	return got, op, err
}

func TestTheInstalledWorkflowActionsCallTheOperator(t *testing.T) {
	for typ, props := range map[string]string{
		ActionSuspend:     "",
		ActionResume:      `{"step":"approve"}`,
		ActionTerminate:   "",
		ActionRestartStep: `{"step":"approve"}`,
		ActionRollback:    "",
	} {
		_, op, err := runShipped(t, app(), typ, props)
		require.NoError(t, err, typ)
		require.Len(t, op.calls, 1, typ)
		want := WorkflowOperation{Type: typ}
		if props != "" {
			want.Step = "approve"
		}
		require.Equal(t, want, op.calls[0].action, typ)
		require.Equal(t, "shop", op.calls[0].app.Name, typ)
	}
}

func TestTheInstalledUpdateRevision(t *testing.T) {
	stored := app()
	stored.Annotations = map[string]string{oam.AnnotationPublishVersion: "41"}
	got, _, err := runShipped(t, stored, ActionUpdateRevision, "")
	require.NoError(t, err)
	require.Equal(t, "42", got.Annotations[oam.AnnotationPublishVersion])

	got, _, err = runShipped(t, stored, ActionUpdateRevision, `{"version":"$(context.data.tag)"}`)
	require.NoError(t, err)
	require.Equal(t, "v7", got.Annotations[oam.AnnotationPublishVersion], "the version read from the event")
}

func TestTheInstalledReconciliationActions(t *testing.T) {
	got, _, err := runShipped(t, app(), ActionPauseReconciliation, "")
	require.NoError(t, err)
	require.NotEmpty(t, got.Labels, "paused")
	paused := got.DeepCopy()
	paused.ResourceVersion = ""
	got, _, err = runShipped(t, paused, ActionResumeReconciliation, "")
	require.NoError(t, err)
	require.Empty(t, got.Labels, "resumed")
}

func TestTheInstalledActionsRefuseWhatTheyDoNotTake(t *testing.T) {
	var objs []client.Object
	for _, d := range shippedDefinitions(t) {
		objs = append(objs, d)
	}
	cli := actionClient(t, interceptor.Funcs{}, objs...)
	check := func(typ, props string) *field.Error {
		a := v1beta1.ApplicationTriggerAction{Type: typ}
		if props != "" {
			a.Properties = &runtime.RawExtension{Raw: []byte(props)}
		}
		return CheckDefinition(context.Background(), cli, a, field.NewPath("action"))
	}
	require.Nil(t, check(ActionSuspend, `{"step":"approve"}`))
	require.Nil(t, check(ActionTerminate, ""))
	require.NotNil(t, check(ActionTerminate, `{"step":"approve"}`), "terminate takes no step")
	require.NotNil(t, check(ActionSuspend, `{"version":"2"}`), "only update-revision takes a version")
	require.NotNil(t, check(ActionRestartStep, ""), "restart-step needs a step")
}

func TestTheInstalledRestartComponentReachesItsWorkloads(t *testing.T) {
	stored := withComponents(app(), "web")
	_, _, err := runShipped(t, stored, ActionRestartComponent, `{"component":"web"}`)
	require.ErrorContains(t, err, `component "web" runs no Deployment, StatefulSet or DaemonSet`)
	_, _, err = runShipped(t, stored, ActionRestartComponent, `{}`)
	require.ErrorContains(t, err, "component")
}

// A run is named for the event's time, so a retried firing applies the same
// WorkflowRun rather than starting another.
func TestTheInstalledRunWorkflowRunStartsARun(t *testing.T) {
	objs := []client.Object{app()}
	for _, d := range shippedDefinitions(t) {
		objs = append(objs, d)
	}
	cli := actionClient(t, interceptor.Funcs{}, objs...)
	run, err := NewDefinitionAction(cli, nil, v1beta1.ApplicationTriggerAction{Type: "run-workflowrun",
		Properties: &runtime.RawExtension{Raw: []byte(`{"workflow":"backup","context":{"tag":"$(context.data.tag)"}}`)}})
	require.NoError(t, err)
	ev := engine.Event{Owner: Owner(app()), Trigger: "x", Context: map[string]interface{}{
		"event": "update", "data": map[string]interface{}{"tag": "v7"}, "timestamp": "2026-12-24T12:16:04Z"}}
	require.NoError(t, run.Run(context.Background(), ev))
	require.NoError(t, run.Run(context.Background(), ev), "a retry")

	runs := &unstructured.UnstructuredList{}
	runs.SetAPIVersion("core.oam.dev/v1alpha1")
	runs.SetKind("WorkflowRunList")
	require.NoError(t, cli.List(context.Background(), runs, client.InNamespace("shop")))
	require.Len(t, runs.Items, 1)
	got := runs.Items[0]
	require.Equal(t, "backup-20261224121604", got.GetName())
	require.Equal(t, map[string]string{"trigger.oam.dev/application": "shop"}, got.GetLabels())
	spec, _, _ := unstructured.NestedMap(got.Object, "spec")
	require.Equal(t, map[string]interface{}{"workflowRef": "backup", "context": map[string]interface{}{"tag": "v7"}}, spec)
}
