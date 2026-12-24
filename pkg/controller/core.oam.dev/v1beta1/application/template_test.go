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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// A status write answers with the stored spec, which has no components.
func TestAStatusWriteKeepsWhatTheTemplateMade(t *testing.T) {
	ctx := context.Background()
	stored := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "cache", Namespace: "default"},
		Spec: v1beta1.ApplicationSpec{Template: &v1beta1.ApplicationTemplateRef{Name: "redis", Version: "1.0.0"}}}
	cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(stored).WithStatusSubresource(stored).Build()
	for name, m := range map[string]method{"patch": patch, "update": update} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{}
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(stored), app))
			app.Spec.Components = []common.ApplicationComponent{{Name: "redis", Type: "redis-cluster@v7"}}
			require.NoError(t, (&Reconciler{Client: cli}).writeStatusByMethod(ctx, m, app, common.ApplicationRunning))
			require.Len(t, app.Spec.Components, 1)
			got := &v1beta1.Application{}
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(stored), got))
			require.Equal(t, common.ApplicationRunning, got.Status.Phase)
			require.Empty(t, got.Spec.Components, "and none of it is stored")
		})
	}
}

// A merge patch leaves what the new status no longer has.
func TestAStatusWriteClearsWhatTheTemplateStatusLoses(t *testing.T) {
	for name, next := range map[string]*common.AppTemplateStatus{
		"upgraded to the newest": {Name: "redis", Version: "1.1.0", Revision: "redis-v1.1.0"},
		"made from none":         nil,
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			stored := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "cache", Namespace: "default"}, Status: common.AppStatus{
				Template: &common.AppTemplateStatus{Name: "redis", Version: "1.0.0", Revision: "redis-v1.0.0", Available: "1.1.0"}}}
			cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(stored).WithStatusSubresource(stored).Build()
			app := &v1beta1.Application{}
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(stored), app))
			ctx = withOriginalApp(ctx, app.DeepCopy())
			app.Status.Template = next
			require.NoError(t, (&Reconciler{Client: cli}).writeStatusByMethod(ctx, patch, app, common.ApplicationRunning))
			got := &v1beta1.Application{}
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(stored), got))
			require.Equal(t, next, got.Status.Template)
		})
	}
}

func TestATemplateInstallIsHeldFromOlderControllers(t *testing.T) {
	ctx := context.Background()
	ref := &v1beta1.ApplicationTemplateRef{Name: "redis", Version: "1.0.0"}
	for name, c := range map[string]struct {
		template    *v1beta1.ApplicationTemplateRef
		given, want string
	}{
		"marked":                      {ref, "", oam.ControllerRequirementTemplates},
		"marked already":              {ref, oam.ControllerRequirementTemplates, oam.ControllerRequirementTemplates},
		"held to a version by hand":   {ref, "v1.13.0", "v1.13.0"},
		"no longer from a template":   {nil, oam.ControllerRequirementTemplates, ""},
		"never was, held by hand":     {nil, "v1.13.0", "v1.13.0"},
		"never was, with nothing set": {nil, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			stored := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "cache", Namespace: "default"}, Spec: v1beta1.ApplicationSpec{Template: c.template}}
			oam.SetControllerRequirement(stored, c.given)
			cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(stored).Build()
			app, got := &v1beta1.Application{}, &v1beta1.Application{}
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(stored), app))
			app.Status.Phase = common.ApplicationRendering
			require.NoError(t, (&Reconciler{Client: cli}).holdFromOlderControllers(ctx, app))
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(stored), got))
			require.Equal(t, c.want, oam.GetControllerRequirement(got))
			require.Equal(t, c.want, oam.GetControllerRequirement(app))
			require.Equal(t, got.ResourceVersion, app.ResourceVersion)
			require.Equal(t, common.ApplicationRendering, app.Status.Phase, "what the reconcile holds in memory stays")
		})
	}
}

func TestTheTemplateMarkIsNoRequirementHere(t *testing.T) {
	app := &v1beta1.Application{}
	oam.SetControllerRequirement(app, oam.ControllerRequirementTemplates)
	require.True(t, (&Reconciler{options: options{controllerVersion: "v1.13.0"}}).matchControllerRequirement(app))
	require.False(t, (&Reconciler{options: options{controllerVersion: "v1.13.0", ignoreAppNoCtrlReq: true}}).matchControllerRequirement(app),
		"a controller that leaves Applications with no requirement leaves these too")
}
