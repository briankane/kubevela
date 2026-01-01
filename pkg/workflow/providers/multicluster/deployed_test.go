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

package multicluster

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestDeployedComponentGoesByNamespaceThenCluster(t *testing.T) {
	raw := func(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }
	size := func(s string) string { return `{"components":[{"name":"db","properties":{"size":"` + s + `"}}]}` }
	step := func(name, policies string) wfTypesv1alpha1.WorkflowStep {
		return wfTypesv1alpha1.WorkflowStep{WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: name, Type: "deploy", Properties: raw(`{"policies":[` + policies + `]}`)}}
	}
	af := &appfile.Appfile{Namespace: "shop",
		Policies: []v1beta1.AppPolicy{
			{Name: "blue", Type: "topology", Properties: raw(`{"namespace":"blue"}`)}, {Name: "green", Type: "topology", Properties: raw(`{"namespace":"green"}`)},
			{Name: "s", Type: "override", Properties: raw(size("s"))}, {Name: "l", Type: "override", Properties: raw(size("l"))}},
		WorkflowSteps: []wfTypesv1alpha1.WorkflowStep{step("blue", `"blue","s"`), step("green", `"green","l"`), {WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: "wait", Type: "suspend"}}}}
	db := apicommon.ApplicationComponent{Name: "db", Type: "postgres", Properties: raw(`{"size":"m"}`)}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	at := func(cluster, namespace string) string {
		t.Helper()
		got, err := DeployedComponent(context.Background(), cli, af, nil, db, cluster, namespace)
		require.NoError(t, err)
		return string(got.Properties.Raw)
	}
	require.JSONEq(t, `{"size":"s"}`, at("local", "blue"))
	require.JSONEq(t, `{"size":"l"}`, at("local", "green"))
	require.JSONEq(t, `{"size":"l"}`, at("local", "its-own"), "the last to put it in the cluster")
	require.JSONEq(t, `{"size":"m"}`, at("elsewhere", "blue"))
	require.JSONEq(t, `{"size":"m"}`, string(db.Properties.Raw), "which is left as it was")

	af.WorkflowSteps = append(af.WorkflowSteps, step("typo", `"gren"`))
	_, err := DeployedComponent(context.Background(), cli, af, nil, db, "local", "blue")
	require.EqualError(t, err, "workflow step typo: policy gren not found")
}
