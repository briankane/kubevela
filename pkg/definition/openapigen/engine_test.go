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
	"net/http/httptest"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
)

// teamService composes the two generated leaves: a repository, and a webhook
// on it that reads the repository's outputs, so it waits for it.
const teamService = `import "vela/composition"

"team-service": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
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

type child struct {
	name, typ string
	props     map[string]any
}

type pathKey struct{}

// engine is the least of what vela-core would do for compositions: run
// #apply, answer #Component by running the inner component under the outer
// one's path, keep each path's records, remove children no longer asked for,
// and run #delete children first.
type engine struct {
	t        *testing.T
	compiler *cuex.Compiler
	defs     map[string]string
	records  map[string][]map[string]any
	children map[string][]child
	called   map[string][]child
}

func newEngine(t *testing.T, baseURL string, defs map[string]string, pkg []byte) *engine {
	e := &engine{t: t, defs: defs, records: map[string][]map[string]any{}, children: map[string][]child{}, called: map[string][]child{}}
	e.compiler = newCompilerWith(t, baseURL, "github/repos", pkg, composition.NewPackage(e.component))
	return e
}

func (e *engine) component(ctx context.Context, in *composition.ComponentParams) (*composition.ComponentReturns, error) {
	parent := ctx.Value(pathKey{}).(string)
	c := child{name: in.Params.Name, typ: in.Params.Type, props: in.Params.Properties}
	e.called[parent] = append(e.called[parent], c)
	outputs, errs := e.apply(parent+"/"+c.name, c.typ, c.props)
	return &composition.ComponentReturns{Returns: composition.ComponentResult{Settled: len(errs) == 0, Outputs: outputs, Errs: errs}}, nil
}

func (e *engine) apply(path, typ string, params map[string]any) (map[string]any, []string) {
	e.t.Helper()
	e.called[path] = nil
	ctx := context.WithValue(context.Background(), pathKey{}, path)
	run := runDefinition(ctx, e.t, e.compiler, e.defs[typ], "#apply", path[strings.LastIndex(path, "/")+1:], params, e.records[path])
	if rec := run.LookupPath(cue.ParsePath("record.$params")); rec.Exists() {
		var r map[string]any
		require.NoError(e.t, rec.Decode(&r))
		e.records[path] = []map[string]any{r}
	}
	kept := map[string]bool{}
	for _, c := range e.called[path] {
		kept[c.name] = true
	}
	old := e.children[path]
	for i := len(old) - 1; i >= 0; i-- {
		if !kept[old[i].name] {
			e.delete(path+"/"+old[i].name, old[i].typ, old[i].props)
		}
	}
	e.children[path] = e.called[path]
	var outputs map[string]any
	var errs []string
	if o := run.LookupPath(cue.ParsePath("outputs")); o.Exists() {
		require.NoError(e.t, o.Decode(&outputs))
	}
	require.NoError(e.t, run.LookupPath(cue.ParsePath("errs")).Decode(&errs))
	return outputs, errs
}

func (e *engine) delete(path, typ string, params map[string]any) {
	e.t.Helper()
	kids := e.children[path]
	for i := len(kids) - 1; i >= 0; i-- {
		e.delete(path+"/"+kids[i].name, kids[i].typ, kids[i].props)
	}
	if strings.Contains(e.defs[typ], "#delete:") {
		run := runDefinition(context.Background(), e.t, e.compiler, e.defs[typ], "#delete", path[strings.LastIndex(path, "/")+1:], params, e.records[path])
		var errs []string
		require.NoError(e.t, run.LookupPath(cue.ParsePath("errs")).Decode(&errs))
		require.Empty(e.t, errs)
	}
	delete(e.records, path)
	delete(e.children, path)
}

func TestCompositionOfGeneratedComponents(t *testing.T) {
	gh := newFakeGitHub()
	srv := httptest.NewServer(gh)
	defer srv.Close()
	out, pkg := generateGitHub(t)
	e := newEngine(t, srv.URL, map[string]string{
		"team-service":              teamService,
		"github-repository":         string(out["github-repository"]),
		"github-repository-webhook": string(out["github-repository-webhook"]),
	}, pkg)
	params := map[string]any{"org": "acme", "name": "web", "hookURL": "https://ci.example.com/hook"}

	// The webhook needs the repository's outputs, so the repository goes
	// first. The webhook's identity is the server's, so it is created
	// without a lookup.
	outputs, errs := e.apply("team", "team-service", params)
	require.Empty(t, errs)
	require.Equal(t, []string{"GET /repos/acme/web", "POST /orgs/acme/repos", "POST /repos/acme/web/hooks"}, gh.takeCalls())
	require.Equal(t, map[string]any{"repository": "https://github.com/acme/web", "webhook": int64(102)}, outputs)
	require.Equal(t, map[string]any{"owner": "acme", "repo": "web"}, e.records["team/repo"][0]["id"])
	require.Equal(t, map[string]any{"owner": "acme", "repo": "web", "hook_id": int64(102)}, e.records["team/hook"][0]["id"])
	require.Empty(t, e.records["team"], "the composition records nothing of its own")

	// Steady state: each leaf reads itself through its record. The webhook's
	// live config carries insecure_ssl, which no one asked for, so it is not
	// drift.
	_, errs = e.apply("team", "team-service", params)
	require.Empty(t, errs)
	require.Equal(t, []string{"GET /repos/acme/web", "GET /repos/acme/web/hooks/102"}, gh.takeCalls())

	// No longer asked for: the webhook is removed, the repository kept.
	delete(params, "hookURL")
	_, errs = e.apply("team", "team-service", params)
	require.Empty(t, errs)
	require.Equal(t, []string{"GET /repos/acme/web", "DELETE /repos/acme/web/hooks/102"}, gh.takeCalls())
	require.NotContains(t, e.records, "team/hook")

	// Deleting the composition removes its parts in the reverse of the order
	// they were made: the webhook before the repository it lives on.
	params["hookURL"] = "https://ci.example.com/hook"
	_, errs = e.apply("team", "team-service", params)
	require.Empty(t, errs)
	gh.takeCalls()
	e.delete("team", "team-service", params)
	require.Equal(t, []string{"DELETE /repos/acme/web/hooks/103", "DELETE /repos/acme/web"}, gh.takeCalls())
	require.Empty(t, gh.repos)
	require.Empty(t, gh.hooks)
	require.Empty(t, e.records)
}
