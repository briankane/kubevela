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
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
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

// node is what the engine keeps per component path between reconciles.
type node struct {
	typ             string
	generation      string
	settled         bool
	outputs         map[string]any
	children        []child
	observed        map[string]any
	healthy, failed bool
	message         string
}

type result struct {
	settled, healthy, failed bool
	outputs                  map[string]any
	errs                     []string
}

// engine is the least of what vela-core would do for compositions: #apply
// only when the spec changed or it has not settled; #Component answered by
// reconciling the inner component under the outer one's path; #read on
// every reconcile until healthy, then on its interval; health from the
// status rules over what #read kept; removal of children no longer asked
// for, children first and in reverse on delete.
type engine struct {
	t        *testing.T
	compiler *cuex.Compiler
	defs     map[string]string
	now      time.Time
	nodes    map[string]*node
	records  map[string][]map[string]any
	called   map[string][]child
	waiting  map[string]bool
}

func newEngine(t *testing.T, baseURL, path string, defs map[string]string, pkg []byte) *engine {
	e := &engine{t: t, defs: defs, now: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC),
		nodes: map[string]*node{}, records: map[string][]map[string]any{}, called: map[string][]child{}, waiting: map[string]bool{}}
	e.compiler = newCompilerWith(t, baseURL, path, pkg, composition.NewPackage(e))
	return e
}

func (e *engine) Component(ctx context.Context, in *composition.ComponentParams) (*composition.ComponentReturns, error) {
	parent := ctx.Value(pathKey{}).(string)
	c := child{name: in.Params.Name, typ: in.Params.Type, props: in.Params.Properties}
	e.called[parent] = append(e.called[parent], c)
	r := e.reconcile(parent+"/"+c.name, c.typ, c.props)
	return &composition.ComponentReturns{Returns: composition.ComponentResult{
		Settled: r.settled, Healthy: r.healthy, Failed: r.failed, Outputs: r.outputs, Errs: r.errs}}, nil
}

func (e *engine) Wait(ctx context.Context, in *composition.WaitParams) (*composition.WaitReturns, error) {
	if !in.Params.Continue {
		e.waiting[ctx.Value(pathKey{}).(string)] = true
	}
	return &composition.WaitReturns{}, nil
}

// Record keeps nothing at the call: this engine reads record.$params once
// #apply has resolved.
func (e *engine) Record(context.Context, *composition.RecordParams) (*composition.RecordReturns, error) {
	return &composition.RecordReturns{}, nil
}

func (e *engine) run(path, typ, fn string, params map[string]any) cue.Value {
	e.t.Helper()
	ctx := context.WithValue(context.Background(), pathKey{}, path)
	records := e.records[path]
	if records == nil {
		records = []map[string]any{}
	}
	extra := map[string]any{"records": records}
	if n := e.nodes[path]; n != nil && n.observed != nil {
		extra["observed"] = n.observed
	}
	return runDefinition(ctx, e.t, e.compiler, e.defs[typ], fn, path[strings.LastIndex(path, "/")+1:], params, extra)
}

func (e *engine) reconcile(path, typ string, params map[string]any) result {
	e.t.Helper()
	n := e.nodes[path]
	if n == nil {
		n = &node{typ: typ}
		e.nodes[path] = n
	}
	gen, err := json.Marshal(params)
	require.NoError(e.t, err)
	def := e.definition(typ)
	if n.generation != string(gen) || !n.settled {
		e.called[path], e.waiting[path] = nil, false
		run := e.run(path, typ, "#apply", params)
		if rec := run.LookupPath(cue.ParsePath("record.$params")); rec.Exists() {
			var r map[string]any
			require.NoError(e.t, rec.Decode(&r))
			e.records[path] = []map[string]any{r}
		}
		kept := map[string]bool{}
		for _, c := range e.called[path] {
			kept[c.name] = true
		}
		for i := len(n.children) - 1; i >= 0; i-- {
			if !kept[n.children[i].name] {
				e.delete(path+"/"+n.children[i].name, n.children[i].typ, n.children[i].props)
			}
		}
		n.children = e.called[path]
		var errs []string
		require.NoError(e.t, run.LookupPath(cue.ParsePath("errs")).Decode(&errs))
		if errs == nil {
			errs = []string{}
		}
		if len(errs) > 0 {
			return result{errs: errs}
		}
		n.outputs = nil
		if o := run.LookupPath(cue.ParsePath("outputs")); o.Exists() {
			require.NoError(e.t, o.Decode(&n.outputs))
		}
		n.generation, n.settled = string(gen), !e.waiting[path]
	} else {
		for _, c := range n.children {
			e.reconcile(path+"/"+c.name, c.typ, c.props)
		}
	}

	if def.interval > 0 {
		e.observe(path, typ, params, n, def)
	} else {
		n.healthy, n.failed = n.settled, false
		for _, c := range n.children {
			k := e.nodes[path+"/"+c.name]
			n.healthy = n.healthy && k.healthy
			n.failed = n.failed || k.failed
		}
	}
	return result{settled: n.settled, healthy: n.healthy, failed: n.failed, outputs: n.outputs, errs: []string{}}
}

// observe runs #read when it is due and judges health from what it kept.
func (e *engine) observe(path, typ string, params map[string]any, n *node, def definitionInfo) {
	e.t.Helper()
	due := n.observed == nil || !n.healthy
	if !due {
		at, err := time.Parse(time.RFC3339, n.observed["observedAt"].(string))
		require.NoError(e.t, err)
		due = e.now.Sub(at) >= def.interval
	}
	if due {
		run := e.run(path, typ, "#read", params)
		obs := map[string]any{"observedAt": e.now.Format(time.RFC3339)}
		for _, f := range []string{"exists", "drift", "keep"} {
			var v any
			require.NoError(e.t, run.LookupPath(cue.ParsePath(f)).Decode(&v))
			obs[f] = v
		}
		n.observed = obs
		var outputs map[string]any
		require.NoError(e.t, run.LookupPath(cue.ParsePath("outputs")).Decode(&outputs))
		if len(outputs) > 0 {
			n.outputs = outputs
		}
	}
	ctxJSON, err := json.Marshal(map[string]any{"observed": n.observed})
	require.NoError(e.t, err)
	health := cuecontext.New().CompileString("context: " + string(ctxJSON) + "\n" + def.healthPolicy)
	require.NoError(e.t, health.LookupPath(cue.ParsePath("isHealth")).Decode(&n.healthy))
	require.NoError(e.t, health.LookupPath(cue.ParsePath("failed")).Decode(&n.failed))
	status := cuecontext.New().CompileString("context: " + string(ctxJSON) + "\n" + def.customStatus)
	require.NoError(e.t, status.LookupPath(cue.ParsePath("message")).Decode(&n.message))
}

type definitionInfo struct {
	interval                   time.Duration
	healthPolicy, customStatus string
	hasDelete                  bool
}

// definition reads what the engine needs from a definition without running
// anything in it.
func (e *engine) definition(typ string) definitionInfo {
	e.t.Helper()
	src := strings.Replace(e.defs[typ], "\ntemplate: {\n", "\ntemplate: {\ncontext: _\nparameter: _\n", 1)
	v, err := e.compiler.CompileStringWithOptions(context.Background(), src, cuex.DisableResolveProviderFunctions{})
	require.NoError(e.t, err)
	info := definitionInfo{hasDelete: v.LookupPath(cue.MakePath(cue.Str("template"), cue.Def("delete"))).Exists()}
	read := v.LookupPath(cue.MakePath(cue.Str("template"), cue.Def("read")))
	if !read.Exists() {
		return info
	}
	var interval string
	require.NoError(e.t, read.LookupPath(cue.ParsePath("interval")).Decode(&interval))
	info.interval, err = time.ParseDuration(interval)
	require.NoError(e.t, err)
	status := v.LookupPath(cue.MakePath(cue.Str(typ), cue.Str("attributes"), cue.Str("status")))
	require.NoError(e.t, status.LookupPath(cue.ParsePath("healthPolicy")).Decode(&info.healthPolicy))
	require.NoError(e.t, status.LookupPath(cue.ParsePath("customStatus")).Decode(&info.customStatus))
	return info
}

func (e *engine) delete(path, typ string, params map[string]any) {
	e.t.Helper()
	if n := e.nodes[path]; n != nil {
		for i := len(n.children) - 1; i >= 0; i-- {
			e.delete(path+"/"+n.children[i].name, n.children[i].typ, n.children[i].props)
		}
	}
	if e.definition(typ).hasDelete {
		run := e.run(path, typ, "#delete", params)
		var errs []string
		require.NoError(e.t, run.LookupPath(cue.ParsePath("errs")).Decode(&errs))
		require.Empty(e.t, errs)
	}
	delete(e.records, path)
	delete(e.nodes, path)
}

func TestCompositionOfGeneratedComponents(t *testing.T) {
	gh := newFakeGitHub()
	srv := httptest.NewServer(gh)
	defer srv.Close()
	out, pkg := generateGitHub(t)
	e := newEngine(t, srv.URL, "github/repos", map[string]string{
		"team-service":              teamService,
		"github-repository":         string(out["github-repository"]),
		"github-repository-webhook": string(out["github-repository-webhook"]),
	}, pkg)
	params := map[string]any{"org": "acme", "name": "web", "hookURL": "https://ci.example.com/hook"}

	// The webhook needs the repository's outputs, so the repository goes
	// first; each is read once it is made, for its health.
	r := e.reconcile("team", "team-service", params)
	require.Empty(t, r.errs)
	require.True(t, r.healthy)
	require.Equal(t, []string{
		"GET /repos/acme/web", "POST /orgs/acme/repos", "GET /repos/acme/web",
		"POST /repos/acme/web/hooks", "GET /repos/acme/web/hooks/102",
	}, gh.takeCalls())
	require.Equal(t, map[string]any{"repository": "https://github.com/acme/web", "webhook": int64(102)}, r.outputs)
	require.Equal(t, map[string]any{"owner": "acme", "repo": "web"}, e.records["team/repo"][0]["id"])
	require.Equal(t, map[string]any{"owner": "acme", "repo": "web", "hook_id": int64(102)}, e.records["team/hook"][0]["id"])
	require.Empty(t, e.records["team"], "the composition records nothing of its own")

	// Settled and healthy: nothing is called until a read is due.
	e.reconcile("team", "team-service", params)
	require.Empty(t, gh.takeCalls())

	// Due: each leaf reads itself. The webhook's live config carries
	// insecure_ssl, which no one asked for, so it is not drift.
	e.now = e.now.Add(5 * time.Minute)
	e.reconcile("team", "team-service", params)
	require.Equal(t, []string{"GET /repos/acme/web", "GET /repos/acme/web/hooks/102"}, gh.takeCalls())
	require.Equal(t, []any{}, e.nodes["team/hook"].observed["drift"])

	// No longer asked for: the webhook is removed, the repository kept and
	// not called, since its spec is unchanged and its read is not due.
	delete(params, "hookURL")
	r = e.reconcile("team", "team-service", params)
	require.Empty(t, r.errs)
	require.Equal(t, []string{"DELETE /repos/acme/web/hooks/102"}, gh.takeCalls())
	require.NotContains(t, e.records, "team/hook")

	// Deleting the composition removes its parts in the reverse of the order
	// they were made: the webhook before the repository it lives on.
	params["hookURL"] = "https://ci.example.com/hook"
	e.reconcile("team", "team-service", params)
	gh.takeCalls()
	e.delete("team", "team-service", params)
	require.Equal(t, []string{"DELETE /repos/acme/web/hooks/103", "DELETE /repos/acme/web"}, gh.takeCalls())
	require.Empty(t, gh.repos)
	require.Empty(t, gh.hooks)
	require.Empty(t, e.records)
}
