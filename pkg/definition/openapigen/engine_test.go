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

package openapigen

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	engine "github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
	"github.com/oam-dev/kubevela/pkg/definition"
)

// teamService composes the two generated leaves: a repository, and a webhook
// on it that reads the repository's outputs, so it waits for it.
const teamService = `import "vela/composition"

"team-service": {
	type: "component"
	attributes: {
		type: "composition"
		workload: type: "autodetects.core.oam.dev"
	}
}

template: {
	parameter: {
		org:      string
		name:     string
		hookURL?: string
	}

	#apply: {
		repo: composition.#Component & {$params: {
			name: "repo"
			type: "github-repository"
			properties: {credentials: "gh", org: parameter.org, "name": parameter.name, description: "The \(parameter.name) service"}
		}}
		hook: {if parameter.hookURL != _|_ {composition.#Component & {$params: {
			name: "hook"
			type: "github-repository-webhook"
			properties: {
				credentials: "gh"
				owner:       repo.outputs.owner
				"repo":      repo.outputs.name
				config: {url: parameter.hookURL, content_type: "json"}
				events: ["push"]
			}
		}}}}
		outputs: {
			repository: repo.outputs.url
			if parameter.hookURL != _|_ {webhook: hook.outputs.id}
		}
		errs: []
	}
}
`

// harness runs the composition engine over definitions written as CUE
// files, against the fakes, with a clock the test moves.
type harness struct {
	t       *testing.T
	now     time.Time
	store   *engine.MemoryStore
	eng     *engine.Engine
	secrets *memorySecrets
}

type cueDefinitions map[string]*engine.Definition

func (d cueDefinitions) Get(_ context.Context, typ string) (*engine.Definition, error) {
	if def, ok := d[typ]; ok {
		return def, nil
	}
	return nil, fmt.Errorf("ComponentDefinition %q not found", typ)
}

// loadDefinition reads a definition file the way vela def apply does.
func loadDefinition(t *testing.T, src string) *engine.Definition {
	t.Helper()
	def := definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, def.FromCUEString(src, nil))
	cd := &v1beta1.ComponentDefinition{}
	require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(def.Object, cd))
	d := &engine.Definition{Name: cd.Name, Namespace: "vela-system", Revision: "1",
		Composition: cd.Spec.Type == v1beta1.ComponentTypeComposition, Template: cd.Spec.Schematic.CUE.Template}
	if cd.Spec.Status != nil {
		d.HealthPolicy, d.CustomStatus = cd.Spec.Status.HealthPolicy, cd.Spec.Status.CustomStatus
	}
	return d
}

func newEngine(t *testing.T, baseURL, path string, defs map[string]string, pkg []byte) *harness {
	h := &harness{t: t, now: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC), store: engine.NewMemoryStore()}
	loaded := cueDefinitions{}
	for name, src := range defs {
		loaded[name] = loadDefinition(t, src)
	}
	h.secrets = &memorySecrets{data: map[string]map[string]string{}}
	h.eng = &engine.Engine{
		Compiler:    newCompilerWith(t, baseURL, path, pkg, composition.Package),
		Definitions: loaded,
		Store:       h.store,
		Secrets:     h.secrets,
		App:         engine.App{Name: "app", Namespace: "team-a"},
		Now:         func() time.Time { return h.now },
	}
	return h
}

var placement = engine.Placement{Cluster: "local", Namespace: "team-a"}

// memorySecrets keeps the Secrets the engine writes, by namespace/name.
type memorySecrets struct {
	data map[string]map[string]string
}

func (s *memorySecrets) Write(_ context.Context, p engine.Placement, _ engine.SecretOwner, name string, data map[string]string) error {
	s.data[p.Namespace+"/"+name] = data
	return nil
}

func (s *memorySecrets) Delete(_ context.Context, p engine.Placement, _ engine.SecretOwner, name string) error {
	delete(s.data, p.Namespace+"/"+name)
	return nil
}

func (h *harness) reconcile(name, typ string, params map[string]any) *engine.Result {
	h.t.Helper()
	r, err := h.eng.Reconcile(context.Background(), name, typ, params, placement)
	require.NoError(h.t, err)
	return r
}

func (h *harness) delete(name string) *engine.DeleteResult {
	h.t.Helper()
	r, err := h.eng.Delete(context.Background(), name, placement.Cluster)
	require.NoError(h.t, err)
	return r
}

func (h *harness) entry(path string) *v1beta1.CompositionEntry {
	return h.store.Get(path, placement.Cluster)
}

func (h *harness) observed(path string) map[string]any {
	var m map[string]any
	require.NoError(h.t, json.Unmarshal(h.entry(path).Observed.Raw, &m))
	return m
}

func (h *harness) recordID(path string) map[string]any {
	e := h.entry(path)
	require.NotNil(h.t, e, path)
	require.Len(h.t, e.Records, 1, path)
	var m map[string]any
	require.NoError(h.t, json.Unmarshal(e.Records[0].ID.Raw, &m))
	return m
}

func TestCompositionOfGeneratedComponents(t *testing.T) {
	gh := newFakeGitHub()
	srv := httptest.NewServer(gh)
	defer srv.Close()
	out, pkg := generateGitHub(t, srv.URL)
	h := newEngine(t, srv.URL, "github/repos", map[string]string{
		"team-service":              teamService,
		"github-repository":         string(out["github-repository"]),
		"github-repository-webhook": string(out["github-repository-webhook"]),
	}, pkg)
	params := map[string]any{"org": "acme", "name": "web", "hookURL": "https://ci.example.com/hook"}

	// The webhook needs the repository's outputs, so the repository goes
	// first; each is read once it is made, for its health.
	r := h.reconcile("team", "team-service", params)
	require.Empty(t, r.Errs)
	require.True(t, r.Healthy)
	require.Equal(t, []string{
		"GET /repos/acme/web", "POST /orgs/acme/repos", "GET /repos/acme/web",
		"POST /repos/acme/web/hooks", "GET /repos/acme/web/hooks/102",
	}, gh.takeCalls())
	require.Equal(t, map[string]any{"repository": "https://github.com/acme/web", "webhook": float64(102)}, r.Outputs)
	require.Equal(t, map[string]any{"owner": "acme", "repo": "web"}, h.recordID("team/repo"))
	require.Equal(t, map[string]any{"owner": "acme", "repo": "web", "hook_id": float64(102)}, h.recordID("team/hook"))
	require.Empty(t, h.entry("team").Records, "the composition records nothing of its own")
	require.Equal(t, []string{"team/repo", "team/hook"}, []string{r.Parts[0].Path, r.Parts[1].Path})

	// Settled and healthy: nothing is called until a read is due.
	h.reconcile("team", "team-service", params)
	require.Empty(t, gh.takeCalls())

	// Due: each leaf reads itself. The webhook's live config carries
	// insecure_ssl, which no one asked for, so it is not drift.
	h.now = h.now.Add(5 * time.Minute)
	h.reconcile("team", "team-service", params)
	require.Equal(t, []string{"GET /repos/acme/web", "GET /repos/acme/web/hooks/102"}, gh.takeCalls())
	require.Equal(t, []any{}, h.observed("team/hook")["drift"])

	// No longer asked for: the webhook is removed, the repository kept and
	// not called, since its spec is unchanged and its read is not due.
	delete(params, "hookURL")
	r = h.reconcile("team", "team-service", params)
	require.Empty(t, r.Errs)
	require.Equal(t, []string{"DELETE /repos/acme/web/hooks/102"}, gh.takeCalls())
	require.Nil(t, h.entry("team/hook"))

	// Deleting the composition removes its parts in the reverse of the order
	// they were made: the webhook before the repository it lives on.
	params["hookURL"] = "https://ci.example.com/hook"
	h.reconcile("team", "team-service", params)
	gh.takeCalls()
	require.Empty(t, h.delete("team").Held)
	require.Equal(t, []string{"DELETE /repos/acme/web/hooks/103", "DELETE /repos/acme/web"}, gh.takeCalls())
	require.Empty(t, gh.repos)
	require.Empty(t, gh.hooks)
	require.Empty(t, h.store.List())
}
