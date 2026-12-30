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
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
)

var stepProject = tenancyctx.Project{Name: "web", Environments: map[string]tenancyctx.Environment{
	"prod": {Namespace: "shop-web-prod", Clusters: []string{"eu", "us"}}, "dev": {Namespace: "shop-web-dev", Clusters: []string{"local"}}}}

func TestApplyComponentTakesAnEnvironment(t *testing.T) {
	app := &v1beta1.Application{Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "site", Type: "webservice"}}}}
	for props, want := range map[string]string{
		`{"component":"site","environment":"dev"}`:                 `"cluster":"local","namespace":"shop-web-dev"`,
		`{"component":"site","environment":"prod","cluster":"us"}`: `"cluster":"us","namespace":"shop-web-prod"`,
		`{"component":"site","environment":"prod"}`:                "environment prod is on several clusters: set cluster",
		`{"component":"site","environment":"dev","cluster":"eu"}`:  "environment dev is not on cluster eu",
		`{"component":"site","environment":"qa"}`:                  "the project has no environment qa",
		`{"component":"site","environment":"dev","namespace":"x"}`: "not both",
		`{"component":"site","namespace":"plain","cluster":"eu"}`:  `"cluster":"eu","namespace":"plain"`,
	} {
		step := &wfTypesv1alpha1.WorkflowStep{WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Properties: &runtime.RawExtension{Raw: []byte(props)}}}
		if err := convertStepProperties(step, app, stepProject); err != nil {
			require.ErrorContains(t, err, want, props)
			continue
		}
		require.Contains(t, string(step.Properties.Raw), want, props)
	}
}

func TestTheEnvironmentsStepsNameAreTheApplicationsOwn(t *testing.T) {
	ctx := renderscope.WithAppNamespace(tenancyctx.With(context.Background(), tenancyctx.Info{Project: stepProject}), "shop-web")
	step := func(props string) wfTypesv1alpha1.WorkflowStepBase {
		return wfTypesv1alpha1.WorkflowStepBase{Properties: &runtime.RawExtension{Raw: []byte(props)}}
	}
	ctx = withStepEnvironments(ctx, &appfile.Appfile{WorkflowSteps: []wfTypesv1alpha1.WorkflowStep{
		{WorkflowStepBase: step(`{"environment":"prod"}`)}, {SubSteps: []wfTypesv1alpha1.WorkflowStepBase{step(`{"environment":"other"}`)}}}})
	read := func(cluster, ns string) error {
		return renderscope.CheckRead(ctx, renderscope.Target{Cluster: cluster, Namespace: ns, Name: "x", GroupKind: schema.GroupKind{Kind: "ConfigMap"}, Namespaced: true})
	}
	require.NoError(t, read("eu", "shop-web-prod"))
	require.Error(t, read("eu", "payments-prod"), "another project's")
	require.Error(t, read("local", "shop-web-prod"), "prod is not on the hub")
	require.Error(t, read("lab", "shop-web-dev"), "no step names dev")
}
