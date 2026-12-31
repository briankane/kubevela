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
package views_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/kubevela/pkg/util/compression"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func revision(name string, how compression.Type) *v1beta1.ApplicationRevision {
	code := &apicommon.Schematic{CUE: &apicommon.CUE{Template: "SECRETSAUCE"}}
	r := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: name,
		Labels:      map[string]string{"app.oam.dev/name": name[:3], "app.oam.dev/app-revision-hash": "abc"},
		Annotations: map[string]string{"app.oam.dev/publishVersion": "v7", "kubectl.kubernetes.io/last-applied-configuration": "SECRETSAUCE"}}}
	r.Spec.Application = v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: name[:3]},
		Spec: v1beta1.ApplicationSpec{Components: []apicommon.ApplicationComponent{{Name: "web", Type: "webservice"}}}}
	r.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{"webservice": {Spec: v1beta1.ComponentDefinitionSpec{Schematic: code}}}
	r.Spec.WorkloadDefinitions = map[string]v1beta1.WorkloadDefinition{"w": {Spec: v1beta1.WorkloadDefinitionSpec{Schematic: code}}}
	r.Spec.TraitDefinitions = map[string]*v1beta1.TraitDefinition{"scaler": {Spec: v1beta1.TraitDefinitionSpec{Schematic: code}}, "gateway": {}}
	r.Spec.PolicyDefinitions = map[string]v1beta1.PolicyDefinition{"p": {Spec: v1beta1.PolicyDefinitionSpec{Schematic: code}}}
	r.Spec.WorkflowStepDefinitions = map[string]*v1beta1.WorkflowStepDefinition{"deploy": {Spec: v1beta1.WorkflowStepDefinitionSpec{Schematic: code}}}
	r.Spec.SourceDefinitions = map[string]*v1beta1.SourceDefinition{"s": {Spec: v1beta1.SourceDefinitionSpec{Schematic: code}}}
	r.Spec.Policies = map[string]v1alpha1.Policy{"where": {ObjectMeta: metav1.ObjectMeta{Name: "where"}, Type: "topology"}}
	r.Spec.ReferredObjects = []apicommon.ReferredObject{{RawExtension: runtime.RawExtension{Raw: []byte(`{"kind":"Secret","data":"SECRETSAUCE"}`)}}}
	r.Spec.Compression.SetType(how)
	r.Status = v1beta1.ApplicationRevisionStatus{Succeeded: true, Workflow: &apicommon.WorkflowStatus{Finished: true},
		WorkflowContext: map[string]string{"vars": "SECRETSAUCE"}}
	return r
}

func TestARevisionSaysWhatWasDeployedAndNeverTheCode(t *testing.T) {
	for _, how := range []compression.Type{compression.Uncompressed, compression.Gzip, compression.Zstd} {
		c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(revision("shop-v1", how), revision("web-v1", how)).Build()
		v := &views.Views{Client: c}
		r, err := v.Revision(context.Background(), "payments-api", "shop-v1")
		require.NoError(t, err)
		b, err := json.Marshal(r)
		require.NoError(t, err)
		require.NotContains(t, string(b), "SECRETSAUCE", string(how))
		require.Equal(t, "v7", r.Annotations["app.oam.dev/publishVersion"])
		require.Equal(t, "abc", r.Labels["app.oam.dev/app-revision-hash"])
		require.True(t, r.Status.Succeeded)
		require.Contains(t, string(r.Status.Workflow.Raw), `"finished":true`)
		require.Contains(t, string(r.Spec.Application.Raw), `"type":"webservice"`)
		require.Contains(t, string(r.Spec.Policies["where"].Raw), "topology")
		require.Equal(t, []api.UsedDefinition{{Kind: "component", Name: "webservice"}, {Kind: "trait", Name: "gateway"}, {Kind: "trait", Name: "scaler"},
			{Kind: "policy", Name: "p"}, {Kind: "workflowstep", Name: "deploy"}, {Kind: "source", Name: "s"}}, r.Spec.Definitions)

		sel, err := labels.Parse("app.oam.dev/name=web")
		require.NoError(t, err)
		all, err := v.Revisions(context.Background(), "payments-api", sel)
		require.NoError(t, err)
		require.Equal(t, []string{"web-v1"}, names(all, func(r api.Revision) string { return r.Name }))
	}
	v := &views.Views{Client: fake.NewClientBuilder().WithScheme(common.Scheme).Build()}
	_, err := v.Revision(context.Background(), "payments-api", "shop-v1")
	require.True(t, apierrors.IsNotFound(err))
}

// An undecodable revision read as an empty Application would be rolled back to.
func TestARevisionThatCannotBeDecodedSaysSo(t *testing.T) {
	broken := revision("shop-v1", compression.Uncompressed)
	broken.Spec.UndecodedReason = "corrupt"
	broken.Spec.ApplicationRevisionCompressibleFields = v1beta1.ApplicationRevisionCompressibleFields{}
	r, err := views.RevisionWithoutCode(broken)
	require.NoError(t, err)
	require.Equal(t, "corrupt", r.Spec.Undecoded)
}
