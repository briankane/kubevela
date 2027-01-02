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

package providers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/workflow/pkg/cue/process"
	wfprovidertypes "github.com/kubevela/workflow/pkg/providers/types"

	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
)

func TestAnHTTPStepReadsItsSecretsInTheApplicationsNamespace(t *testing.T) {
	served := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.Header.Get("Authorization")) }))
	t.Cleanup(served.Close)
	token := func(ns string) client.Object {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "api-token", Namespace: ns}, Data: map[string][]byte{"token": []byte("of " + ns)}}
	}
	cli := fake.NewClientBuilder().WithObjects(token("shop"), token("shop-dev")).Build()
	for name, tc := range map[string]struct {
		context velaprocess.ContextData
		want    string
	}{
		"a target placed in another namespace": {context: velaprocess.ContextData{Namespace: "shop-dev", AppNamespace: "shop"}, want: "of shop"},
		"an Application's own workflow":        {context: velaprocess.ContextData{Namespace: "shop"}, want: "of shop"},
	} {
		t.Run(name, func(t *testing.T) {
			pCtx := velaprocess.NewContext(tc.context)
			placed := pCtx.GetData("namespace")
			require.Equal(t, tc.want, asked(t, cli, pCtx, served.URL))
			require.Equal(t, placed, pCtx.GetData("namespace"), "the step still reads where its target is")
		})
	}
	t.Run("the legacy op package's request", func(t *testing.T) {
		ca := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "ca", Namespace: "shop-dev"}}
		ctx := wfprovidertypes.WithKubeClient(wfprovidertypes.WithRuntimeParams(context.Background(), wfprovidertypes.RuntimeParams{
			ProcessContext: velaprocess.NewContext(velaprocess.ContextData{Namespace: "shop-dev", AppNamespace: "shop"}),
		}), fake.NewClientBuilder().WithObjects(ca).Build())
		_, err := doOf(t, "op").Call(ctx, cuecontext.New().CompileString(`{method: "GET", url: "`+served.URL+`", tls_config: secret: "ca"}`))
		require.ErrorContains(t, err, `secrets "ca" not found`)
	})
	t.Run("a WorkflowRun, which has no Application", func(t *testing.T) {
		require.Equal(t, "of shop-dev", asked(t, cli, process.NewContext(process.ContextData{Namespace: "shop-dev"}), served.URL))
	})
}

// asked is what the server at url saw of the Secret that a step with pCtx sent it.
func asked(t *testing.T, cli client.Client, pCtx process.Context, url string) string {
	t.Helper()
	ctx := wfprovidertypes.WithKubeClient(wfprovidertypes.WithRuntimeParams(context.Background(), wfprovidertypes.RuntimeParams{ProcessContext: pCtx}), cli)
	got, err := doOf(t, "http").Call(ctx, cuecontext.New().CompileString(`$params: {method: "GET", url: "`+url+`", request: headersFromSecret: [{header: "Authorization", secret: "api-token", key: "token"}]}`))
	require.NoError(t, err)
	body, err := got.LookupPath(cue.ParsePath("$returns.body")).String()
	require.NoError(t, err)
	return body
}

// doOf is the HTTP request of the package called name.
func doOf(t *testing.T, name string) cuexruntime.ProviderFn {
	t.Helper()
	for _, p := range WorkflowPackages() {
		if p.GetName() == name {
			do := p.GetProviderFn(httpDo)
			require.NotNil(t, do)
			return do
		}
	}
	t.Fatalf("no package %s", name)
	return nil
}
