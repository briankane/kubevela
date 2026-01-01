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

package apptemplate

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func definition(namespace string) client.Object {
	return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: "redis-cluster", Namespace: namespace}}
}

func revision(version string, spec v1alpha1.ApplicationTemplateSpec) *v1alpha1.ApplicationTemplateRevision {
	return &v1alpha1.ApplicationTemplateRevision{
		ObjectMeta: metav1.ObjectMeta{Name: "redis-v" + version, Namespace: oam.SystemDefinitionNamespace, Labels: map[string]string{oam.LabelTemplateName: "redis"}},
		Spec: v1alpha1.ApplicationTemplateRevisionSpec{Version: version, Template: spec, Definitions: []v1alpha1.PinnedDefinition{
			{Kind: v1alpha1.DefinitionKindComponent, Name: "redis-cluster", Type: "redis-cluster@v7"}}}}
}

func on(t *testing.T, objs ...client.Object) client.Client {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTemplates, true)
	return fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(objs...).Build()
}

func install(version, parameters string, policies ...v1beta1.AppPolicy) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "cache", Namespace: "payments-api"}, Spec: v1beta1.ApplicationSpec{
		Template: &v1beta1.ApplicationTemplateRef{Name: "redis", Version: version}, Parameters: &runtime.RawExtension{Raw: []byte(parameters)}, Policies: policies}}
}

func TestExpand(t *testing.T) {
	ctx := context.Background()
	hub := on(t, definition("vela-system"), revision("1.0.0", redis()))
	app := install("1.0.0", `{"memory":"2Gi"}`, v1beta1.AppPolicy{Name: "where", Type: v1alpha1.TopologyPolicyType})
	written := app.DeepCopy()
	require.NoError(t, Expand(ctx, hub, app))
	require.Equal(t, "redis-cluster@v7", app.Spec.Components[0].Type)
	require.JSONEq(t, `{"memory":"2Gi","owner":"/cache"}`, string(app.Spec.Components[0].Properties.Raw))
	require.Equal(t, written.Spec, app.Spec.AsWritten(), "what is written is still told apart")

	once := app.DeepCopy()
	require.NoError(t, Expand(ctx, hub, app))
	require.Equal(t, once.Spec, app.Spec, "expanding again changes nothing")

	plain := &v1beta1.Application{Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "a", Type: "web"}}}}
	want := plain.DeepCopy()
	require.NoError(t, Expand(ctx, hub, plain))
	require.Equal(t, want, plain)
}

func TestExpandKeepsTheTriggersAddedToAnInstall(t *testing.T) {
	ctx := context.Background()
	rev := revision("1.0.0", nightly())
	rev.Spec.Definitions = append(rev.Spec.Definitions, v1alpha1.PinnedDefinition{Kind: v1alpha1.DefinitionKindAction, Name: "restart-workflow", Type: "restart-workflow"})
	hub := on(t, definition("vela-system"), rev)
	app := install("1.0.0", `{}`)
	app.Spec.Triggers = []v1beta1.ApplicationTrigger{{Name: "ours", Suspend: true}}
	written := app.DeepCopy()
	require.NoError(t, Expand(ctx, hub, app))
	require.Len(t, app.Spec.Triggers, 2)
	require.Equal(t, "nightly", app.Spec.Triggers[0].Name, "the template's come first")
	require.True(t, app.Spec.Triggers[0].FromTemplate)
	require.Equal(t, written.Spec.Triggers[0], app.Spec.Triggers[1])
	require.Equal(t, written.Spec, app.Spec.AsWritten(), "a rollback writes back only what was added")

	once := app.DeepCopy()
	require.NoError(t, Expand(ctx, hub, app))
	require.Equal(t, once.Spec, app.Spec)

	clash := install("1.0.0", `{}`)
	clash.Spec.Triggers = []v1beta1.ApplicationTrigger{{Name: "nightly"}}
	require.ErrorContains(t, Expand(ctx, hub, clash), "trigger nightly has the name of one in the template")
	clash = install("1.0.0", `{"refresh":false}`)
	clash.Spec.Triggers = []v1beta1.ApplicationTrigger{{Name: "nightly"}}
	require.NoError(t, Expand(ctx, hub, clash), "the name is free where the template makes no such trigger")
}

func TestExpandRefuses(t *testing.T) {
	ctx := context.Background()
	foreign := revision("3.0.0", redis())
	foreign.Labels = nil
	policied := redis()
	policied.Files["template.cue"] += "\noutput: policies: [{name: \"where\", type: \"apply-once\"}]"
	hub := on(t, definition("vela-system"), revision("1.0.0", redis()), revision("2.0.0", policied), foreign)

	err := Expand(ctx, hub, install("9.0.0", `{}`))
	require.Equal(t, NotPublished{"redis", "9.0.0"}, err)
	require.Equal(t, NotPublished{"redis", "3.0.0"}, Expand(ctx, hub, install("3.0.0", `{}`)), "a revision of no template by the name")
	require.ErrorIs(t, Expand(ctx, hub, install("1.0.0", `{"memory":"3Gi"}`)), ErrParameters)
	require.ErrorContains(t, Expand(ctx, hub, install("2.0.0", `{}`, v1beta1.AppPolicy{Name: "where", Type: v1alpha1.TopologyPolicyType})), "where")

	require.NoError(t, hub.Create(ctx, definition("payments-api")))
	require.ErrorContains(t, Expand(ctx, hub, install("1.0.0", `{}`)), "of its own, which hides the one the template uses")

	gone := on(t, revision("1.0.0", redis()))
	require.ErrorContains(t, Expand(ctx, gone, install("1.0.0", `{}`)), "no longer on this hub")

	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTemplates, false)
	app := install("1.0.0", `{}`)
	require.ErrorIs(t, Expand(ctx, hub, app), ErrOff)
	require.Empty(t, app.Spec.Components)
}

func TestRunning(t *testing.T) {
	ctx := context.Background()
	ran := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "cache-v1", Namespace: "payments-api"}}
	ran.Spec.Application.Spec.Components = []common.ApplicationComponent{{Name: "was", Type: "web"}}
	hub := on(t, definition("vela-system"), revision("1.0.0", redis()), ran)
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTemplates, false)

	app := install("1.0.0", `{"memory":"2Gi"}`)
	require.NoError(t, Running(ctx, hub, app), "a client goes by no feature gate")
	require.Equal(t, "redis-cluster@v7", app.Spec.Components[0].Type, "not deployed yet, so what it will be")

	app = install("1.0.0", `{"memory":"2Gi"}`)
	app.Status.LatestRevision = &common.Revision{Name: "cache-v1"}
	require.NoError(t, Running(ctx, hub, app))
	require.Equal(t, "was", app.Spec.Components[0].Name)
	app = install("1.0.0", `{}`)
	app.Status.LatestRevision = &common.Revision{Name: "gone"}
	require.Error(t, Running(ctx, hub, app))
	require.Empty(t, app.Spec.Components)
}

func TestStatus(t *testing.T) {
	ctx := context.Background()
	hub := on(t, &v1alpha1.ApplicationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "redis", Namespace: "vela-system"},
		Status: v1alpha1.PublishedStatus{LatestRevision: "redis-v1.10.0"}})
	st, err := Status(ctx, hub, install("1.9.0", `{}`))
	require.NoError(t, err)
	require.Equal(t, &common.AppTemplateStatus{Name: "redis", Version: "1.9.0", Revision: "redis-v1.9.0", Available: "1.10.0"}, st)
	for _, v := range []string{"1.10.0", "2.0.0"} {
		st, err = Status(ctx, hub, install(v, `{}`))
		require.NoError(t, err)
		require.Empty(t, st.Available, v)
	}
	st, err = Status(ctx, hub, &v1beta1.Application{})
	require.NoError(t, err)
	require.Nil(t, st)
}
