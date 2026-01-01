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

package cmd

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/config"

	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// What the API server warns of reaches the person, whichever way a command gets its client.
func TestWarningsAreSaid(t *testing.T) {
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api":
			_, _ = w.Write([]byte(`{"kind":"APIVersions","versions":["v1"]}`))
		case "/apis":
			_, _ = w.Write([]byte(`{"kind":"APIGroupList","apiVersion":"v1","groups":[]}`))
		case "/api/v1":
			_, _ = w.Write([]byte(`{"kind":"APIResourceList","groupVersion":"v1","resources":[{"name":"configmaps","namespaced":true,"kind":"ConfigMap","verbs":["get"]}]}`))
		default:
			w.Header().Add("Warning", `299 - "shop is old"`)
			_, _ = w.Write([]byte(`{"kind":"ConfigMap","apiVersion":"v1","metadata":{"name":"shop","namespace":"default"}}`))
		}
	}))
	t.Cleanup(hub.Close)
	kubeconfig := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(kubeconfig, []byte(`{apiVersion: v1, kind: Config, current-context: hub, contexts: [{name: hub, context: {cluster: hub, user: hub}}],
clusters: [{name: hub, cluster: {server: "`+hub.URL+`"}}], users: [{name: hub, user: {}}]}`), 0600))
	t.Setenv("KUBECONFIG", kubeconfig)

	args := common.Args{Schema: common.Scheme}
	for name, of := range map[string]func() (client.Client, error){
		"args":    args.GetClient,
		"factory": func() (client.Client, error) { return NewDeferredFactory(config.GetConfig).Client(), nil },
	} {
		t.Run(name, func(t *testing.T) {
			said := &bytes.Buffer{}
			common.WarningHandler = rest.NewWarningWriter(said, rest.WarningWriterOptions{})
			t.Cleanup(func() { common.WarningHandler = nil })
			c, err := of()
			require.NoError(t, err)
			require.NoError(t, c.Get(common.WithoutWarnings(context.Background()), client.ObjectKey{Namespace: "default", Name: "shop"}, &corev1.ConfigMap{}))
			require.Empty(t, said.String())
			require.NoError(t, c.Get(context.Background(), client.ObjectKey{Namespace: "default", Name: "shop"}, &corev1.ConfigMap{}))
			require.Equal(t, "Warning: shop is old\n", said.String())
		})
	}
}
