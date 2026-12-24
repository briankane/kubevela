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

package planes

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

const quotaTemplate = `
output: {
	apiVersion: "v1"
	kind:       "ConfigMap"
	metadata: name: parameter.name
	data: {cpu: parameter.cpu, tenant: context.tenant.name, project: context.project.name, cluster: context.cluster, where: context.namespace}
}
parameter: {name: *context.name | string, cpu: string}`

const noteTemplate = `
outputs: note: {
	apiVersion: "v1"
	kind:       "Secret"
	metadata: name: context.name + "-note"
	stringData: text: parameter.text
}
parameter: text: string`

func definitions() []client.Object {
	cue := func(t string) *common.Schematic { return &common.Schematic{CUE: &common.CUE{Template: t}} }
	return []client.Object{
		&v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "quota"}, Spec: v1beta1.ComponentDefinitionSpec{
			Workload:  common.WorkloadTypeDescriptor{Definition: common.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}},
			Schematic: cue(quotaTemplate),
			Status:    &common.Status{HealthPolicy: `isHealth: context.output.data.ready == "yes"`, CustomStatus: `message: "waiting for " + context.output.metadata.name`}}},
		&v1beta1.TraitDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "note"}, Spec: v1beta1.TraitDefinitionSpec{Schematic: cue(noteTemplate)}},
	}
}

func props(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

// A plane's components render with no Application anywhere, for the place they are for.
func TestRender(t *testing.T) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	ctx := context.Background()
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(definitions()...).Build()
	place := Place{Cluster: "local", Namespace: "payments-api-dev", Info: tenancyctx.Info{
		Tenant: tenancyctx.Tenant{Name: "payments"}, Project: tenancyctx.Project{Name: "api"}}}
	got, err := Render(ctx, cli, "vela-system", "quotas", place, []common.ApplicationComponent{{
		Name: "quota", Type: "quota", Properties: props(`{"cpu":"50"}`),
		Traits: []common.ApplicationTrait{{Type: "note", Properties: props(`{"text":"hello"}`)}}}})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "quota", got[0].Name)
	require.Len(t, got[0].Objects, 2)

	cm, note := got[0].Objects[0], got[0].Objects[1]
	require.Equal(t, map[string]any{"cpu": "50", "tenant": "payments", "project": "api", "cluster": "local", "where": "payments-api-dev"}, cm.Object["data"])
	for _, o := range got[0].Objects {
		require.Equal(t, "payments-api-dev", o.GetNamespace())
		require.Equal(t, "local", oam.GetCluster(o))
		require.Empty(t, o.GetLabels()[oam.LabelAppName], "no Application is claimed for %s", o.GetName())
		require.Empty(t, o.GetLabels()[oam.LabelAppNamespace])
		require.NotContains(t, o.GetLabels(), oam.WorkloadTypeLabel, "nor the definition named, which those who may read it may not know of")
		require.NotContains(t, o.GetLabels(), oam.TraitTypeLabel)
	}
	require.Equal(t, "quota-note", note.GetName())

	var apps v1beta1.ApplicationList
	require.NoError(t, cli.List(ctx, &apps))
	require.Empty(t, apps.Items)

	t.Run("health is the definition's", func(t *testing.T) {
		require.NoError(t, cli.Create(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api-dev", Name: "quota"}, Data: map[string]string{"ready": "no"}}))
		require.NoError(t, cli.Create(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api-dev", Name: "quota-note"}}))
		healthy, msg, err := got[0].Health(ctx, cli)
		require.NoError(t, err)
		require.False(t, healthy)
		require.Equal(t, "waiting for quota", msg)
		require.NoError(t, cli.Update(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api-dev", Name: "quota"}, Data: map[string]string{"ready": "yes"}}))
		healthy, _, err = got[0].Health(ctx, cli)
		require.NoError(t, err)
		require.True(t, healthy)
	})
}

func TestRenderSaysWhatIsWrong(t *testing.T) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(definitions()...).Build()
	place := Place{Cluster: "local", Namespace: "x"}
	_, err := Render(context.Background(), cli, "vela-system", "quotas", place, []common.ApplicationComponent{{Name: "q", Type: "nope"}})
	require.ErrorContains(t, err, "nope")
	_, err = Render(context.Background(), cli, "vela-system", "quotas", place, []common.ApplicationComponent{{Name: "q", Type: "quota"}})
	require.ErrorContains(t, err, "cpu")
}
