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

package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// What admission warns of reaches whoever ran the command, whichever client the command writes with.
func TestAdmissionWarningsAreShown(t *testing.T) {
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost:
			w.Header().Set("Content-Type", r.Header.Get("Content-Type"))
			w.Header().Set("Warning", `299 - "audit: may not use it"`)
			w.WriteHeader(http.StatusCreated)
			_, _ = io.Copy(w, r.Body)
		case r.URL.Path == "/api/v1":
			_ = json.NewEncoder(w).Encode(metav1.APIResourceList{TypeMeta: metav1.TypeMeta{Kind: "APIResourceList", APIVersion: "v1"}, GroupVersion: "v1",
				APIResources: []metav1.APIResource{{Name: "configmaps", Kind: "ConfigMap", Namespaced: true, Verbs: metav1.Verbs{"create"}}}})
		case r.URL.Path == "/api":
			_ = json.NewEncoder(w).Encode(metav1.APIVersions{TypeMeta: metav1.TypeMeta{Kind: "APIVersions"}, Versions: []string{"v1"}})
		default:
			_ = json.NewEncoder(w).Encode(metav1.APIGroupList{TypeMeta: metav1.TypeMeta{Kind: "APIGroupList", APIVersion: "v1"}})
		}
	}))
	defer hub.Close()
	path := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(`{"apiVersion":"v1","kind":"Config","current-context":"x","contexts":[{"name":"x","context":{"cluster":"x","user":"x"}}],"clusters":[{"name":"x","cluster":{"server":"HUB"}}],"users":[{"name":"x","user":{}}]}`, "HUB", hub.URL)), 0o600))
	t.Setenv("KUBECONFIG", path)
	cfg := &rest.Config{Host: hub.URL}

	for name, made := range map[string]func() (client.Client, error){
		"a factory's":     func() (client.Client, error) { return velacmd.NewDefaultFactory(cfg).Client(), nil },
		"the arguments'":  func() (client.Client, error) { return (&common.Args{Schema: common.Scheme}).GetClient() },
		"an assumed role": func() (client.Client, error) { return roleClient(velacmd.NewDefaultFactory(cfg).Config()) },
	} {
		t.Run(name, func(t *testing.T) {
			out, was := &bytes.Buffer{}, common.WarningHandler
			common.WarningHandler = rest.NewWarningWriter(out, rest.WarningWriterOptions{})
			defer func() { common.WarningHandler = was }()
			c, err := made()
			require.NoError(t, err)
			require.NoError(t, c.Create(t.Context(), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "a", Name: "b"}}))
			require.Equal(t, "Warning: audit: may not use it\n", out.String())
		})
	}
}
