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
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/rest"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

const domainTemplate = `
import "vela/http"
parameter: {url: string, name: string}
#apply: {
	got: http.#Do & {$params: {method: "GET", url: "\(parameter.url)/domains/\(parameter.name)"}}
	made: http.#Do & {$params: {method: "POST", url: "\(parameter.url)/domains", request: body: "HUNTER2"}}
	errs: []
}`

// A composition makes calls, not objects, so a render says what it would do, sending reads only.
func TestARenderPlansItsCompositions(t *testing.T) {
	external := cuex.EnableExternalPackageForDefaultCompiler
	cuex.EnableExternalPackageForDefaultCompiler = false
	t.Cleanup(func() { cuex.EnableExternalPackageForDefaultCompiler = external })
	var mu sync.Mutex
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		sent = append(sent, r.Method+" "+r.URL.Path)
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(srv.Close)
	composite := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "domain"},
		Spec: v1beta1.ComponentDefinitionSpec{Type: v1beta1.ComponentTypeComposition, Schematic: &apicommon.Schematic{CUE: &apicommon.CUE{Template: domainTemplate}}}}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(composite,
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{tenancy.LabelTenant: "payments"}}},
	).Build()
	spec, err := json.Marshal(v1beta1.ApplicationSpec{Components: []apicommon.ApplicationComponent{{Name: "front", Type: "domain",
		Properties: &runtime.RawExtension{Raw: []byte(`{"url":"` + srv.URL + `","name":"bookshop"}`)}}}})
	require.NoError(t, err)
	in := &api.Render{ObjectMeta: metav1.ObjectMeta{Name: "shop"}, Spec: runtime.RawExtension{Raw: spec}}
	rr := &views.Renderer{Client: c, Config: &rest.Config{}}

	_, err = rr.Render(context.Background(), "payments-api", in)
	require.ErrorContains(t, err, "compositions need the EnableCompositions feature gate", "a hub that does not run them says so")
	require.Empty(t, sent)

	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableCompositions, true)
	out, err := rr.Render(context.Background(), "payments-api", in)
	require.NoError(t, err)
	require.Equal(t, []string{"GET /domains/bookshop"}, sent, "a render sends no change")
	require.Len(t, out.Status.Compositions, 1)
	p := out.Status.Compositions[0]
	require.Equal(t, "front", p.Component)
	require.Equal(t, []api.PlannedChange{{Path: "front", Cluster: "local", Type: "domain", Action: "create",
		Calls: []api.PlannedCall{{Method: "POST", URL: srv.URL + "/domains"}}}}, p.Changes)
	b, err := json.Marshal(out.Status)
	require.NoError(t, err)
	require.NotContains(t, string(b), "HUNTER2", "what a call would send is not in it")
}
