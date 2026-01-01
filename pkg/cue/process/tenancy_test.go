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

package process

import (
	"context"
	"testing"

	"cuelang.org/go/cue/cuecontext"

	"github.com/kubevela/workflow/pkg/cue/model/value"

	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
)

func contextJSON(t *testing.T, ctx context.Context, path string) string {
	t.Helper()
	c, err := NewContext(ContextData{Namespace: "payments-api", AppName: "api", Ctx: ctx}).BaseContextFile()
	if err != nil {
		t.Fatal(err)
	}
	v := cuecontext.New().CompileString(c).LookupPath(value.FieldPath("context", path))
	js, err := v.MarshalJSON()
	if err != nil {
		t.Fatalf("context.%s: %v", path, err)
	}
	return string(js)
}

func TestTenantAndProjectInContext(t *testing.T) {
	ctx := tenancyctx.With(context.Background(), tenancyctx.Info{
		Tenant: tenancyctx.Tenant{Name: "payments", Path: []string{"acme", "payments"}, Attributes: map[string]string{"costCentre": "4410"}},
		Project: tenancyctx.Project{Name: "payments-api", Attributes: map[string]string{"logIndex": "payments-api"},
			Environments: map[string]tenancyctx.Environment{"prod": {Namespace: "payments-api-prod", Clusters: []string{"eu"}}}},
	})
	if got := contextJSON(t, ctx, ContextTenant); got != `{"attributes":{"costCentre":"4410"},"name":"payments","path":["acme","payments"]}` {
		t.Errorf("context.tenant %s", got)
	}
	if got := contextJSON(t, ctx, ContextProject); got != `{"attributes":{"logIndex":"payments-api"},"environments":{"prod":{"clusters":["eu"],"namespace":"payments-api-prod"}},"name":"payments-api"}` {
		t.Errorf("context.project %s", got)
	}
}

func TestTenantAndProjectAlwaysSet(t *testing.T) {
	if got := contextJSON(t, context.Background(), ContextTenant); got != `{"attributes":{},"name":"","path":[]}` {
		t.Errorf("context.tenant outside a project %s", got)
	}
	if got := contextJSON(t, context.Background(), ContextProject); got != `{"attributes":{},"environments":{},"name":""}` {
		t.Errorf("context.project outside a project %s", got)
	}
}
