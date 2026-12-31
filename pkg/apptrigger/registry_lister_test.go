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

package apptrigger

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/registry/component"
)

// An OCI tag listing is held back once the registry says to wait, as every other call to it is: the next poll is
// answered locally, without a request.
func TestAnOCITagListingWaitsWhenTheRegistrySaysTo(t *testing.T) {
	component.ResetRateLimitGate()
	t.Cleanup(component.ResetRateLimitGate)
	var tagLists atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/api/tags/list" {
			tagLists.Add(1)
		}
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	reg := component.Registry{Name: "ghcr", Helm: &component.HelmSource{URL: srv.URL}, Namespaces: []string{"shop"}}
	l := RegistryLister{Registries: func(context.Context, string) (component.Registry, error) { return reg, nil }}

	_, err := l.Tags(context.Background(), "shop", "ghcr", "api")
	var limited *component.RateLimitedError
	require.ErrorAs(t, err, &limited)
	asked := tagLists.Load()
	_, err = l.Tags(context.Background(), "shop", "ghcr", "api")
	require.ErrorAs(t, err, &limited)
	require.Equal(t, asked, tagLists.Load(), "a registry that said to wait is not asked again")
}
