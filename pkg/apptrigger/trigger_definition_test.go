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
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	triggerv1alpha1 "github.com/kubevela/kube-trigger/api/core/v1alpha1"
	"github.com/kubevela/kube-trigger/pkg/engine"
	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	cuexregistry "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/registry"
	"github.com/oam-dev/kubevela/pkg/registry"
	"github.com/oam-dev/kubevela/pkg/registry/component"
	"github.com/oam-dev/kubevela/pkg/sources"
)

const shippedTriggerDir = "../../vela-templates/definitions/triggers"

// shippedTriggers reads the TriggerDefinitions KubeVela installs.
func shippedTriggers(t *testing.T) []*triggerv1alpha1.TriggerDefinition {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(shippedTriggerDir, "*.yaml"))
	require.NoError(t, err)
	var defs []*triggerv1alpha1.TriggerDefinition
	for _, f := range files {
		b, err := os.ReadFile(f)
		require.NoError(t, err)
		d := &triggerv1alpha1.TriggerDefinition{}
		require.NoError(t, yaml.Unmarshal(b, d), f)
		defs = append(defs, d)
	}
	return defs
}

func triggerSources(t *testing.T) DefinitionSources {
	t.Helper()
	var objs []client.Object
	for _, d := range shippedTriggers(t) {
		objs = append(objs, d)
	}
	return DefinitionSources{Client: actionClient(t, interceptor.Funcs{}, objs...)}
}

func registrySource(typ, props string) v1beta1.ApplicationTrigger {
	return v1beta1.ApplicationTrigger{
		Name:   "new-release",
		Source: v1beta1.ApplicationTriggerSource{Type: typ, Properties: &runtime.RawExtension{Raw: []byte(props)}},
		Action: v1beta1.ApplicationTriggerAction{Type: ActionRestartWorkflow},
	}
}

func withSources(t *testing.T) Settings {
	s := DefaultSettings()
	s.Sources = triggerSources(t)
	return s
}

func TestEveryShippedTriggerIsInTheChart(t *testing.T) {
	var names []string
	for _, d := range shippedTriggers(t) {
		require.Equal(t, DefinitionNamespace, d.Namespace, d.Name)
		names = append(names, d.Name)
		source, err := os.ReadFile(filepath.Join(shippedTriggerDir, d.Name+".yaml"))
		require.NoError(t, err)
		chart, err := os.ReadFile(filepath.Join("../../charts/vela-core/definitions", "trigger-"+d.Name+".yaml"))
		require.NoError(t, err, "run vela-templates/gen_definitions.sh")
		require.True(t, strings.HasSuffix(string(chart), string(source)), "%s: run vela-templates/gen_definitions.sh", d.Name)
	}
	slices.Sort(names)
	require.Equal(t, []string{"config", "git", "helm-repository", "http", "oci"}, names)
}

func TestBuildDefinitionSources(t *testing.T) {
	ctx := context.Background()
	b := Build(ctx, app(registrySource("helm-repository", `{"registry":"charts","chart":"redis","version":"^18","interval":"2m"}`)), withSources(t), noop, nil)
	require.Empty(t, b.Refused)
	p := b.Triggers[0].Source.Poll
	require.Equal(t, "helm-repository", p.Kind)
	require.Equal(t, 2*time.Minute, p.Interval)
	require.Equal(t, `helm-repository|shop|{"chart":"redis","interval":"2m","registry":"charts","version":"^18"}`, p.Target.Key())
	require.Zero(t, b.Triggers[0].Debounce, "a poll is not debounced")
	require.Nil(t, b.Triggers[0].Shape, "a poll's output is what is compared")

	b = Build(ctx, app(registrySource("config", `{"name":"db"}`)), withSources(t), noop, nil)
	require.Empty(t, b.Refused)
	r := b.Triggers[0].Source.Resource
	require.Equal(t, "Config", r.Kind)
	require.Equal(t, "db", r.Name)
	require.Equal(t, "shop", r.Namespace, "held to the Application's namespace")
	require.NotNil(t, b.Triggers[0].Shape)
	require.Equal(t, DefaultDebounce, b.Triggers[0].Debounce)

	cases := map[string]struct{ typ, props, want string }{
		"no chart":            {"helm-repository", `{"registry":"charts"}`, "chart"},
		"too often":           {"helm-repository", `{"registry":"charts","chart":"redis","interval":"10s"}`, "below the minimum"},
		"an unknown property": {"helm-repository", `{"registry":"charts","chart":"redis","url":"x"}`, "url"},
		"oci tag and range":   {"oci", `{"registry":"ghcr","repository":"api","tag":"latest","version":"^1"}`, "not both"},
		"oci no repository":   {"oci", `{"registry":"ghcr"}`, "repository"},
		"git ref and range":   {"git", `{"registry":"config","ref":"main","version":"^1"}`, "not both"},
		"no such definition":  {"ftp", `{}`, "no TriggerDefinition ftp in vela-system"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			b := Build(ctx, app(registrySource(c.typ, c.props)), withSources(t), noop, nil)
			require.Contains(t, b.Errors().ToAggregate().Error(), c.want)
		})
	}
	b = Build(ctx, app(registrySource("oci", `{"registry":"ghcr","repository":"api"}`)), DefaultSettings(), noop, nil)
	require.Contains(t, b.Errors().ToAggregate().Error(), "is a TriggerDefinition, which cannot be read here")
}

// registered lists reg for the duration of a test.
func registered(t *testing.T, reg component.Registry) {
	t.Helper()
	registry.RegisterAs[cuexregistry.Lister](RegistryLister{Registries: func(_ context.Context, name string) (component.Registry, error) {
		if name != reg.Name {
			return component.Registry{}, fmt.Errorf("no registry %s", name)
		}
		return reg, nil
	}})
}

func pollIn(t *testing.T, namespace, typ, props string) (engine.PollResult, error) {
	t.Helper()
	a := app(registrySource(typ, props))
	a.Namespace = namespace
	b := Build(context.Background(), a, withSources(t), noop, nil)
	require.Empty(t, b.Refused)
	return b.Triggers[0].Source.Poll.Target.Poll(context.Background())
}

func TestPollAHelmRepositoryForTheHighestVersionInRange(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/index.yaml", r.URL.Path)
		fmt.Fprint(w, `apiVersion: v1
entries:
  redis:
    - {name: redis, version: 2.0.0, urls: [redis-2.0.0.tgz]}
    - {name: redis, version: 1.2.0, urls: [redis-1.2.0.tgz]}
    - {name: redis, version: 1.0.0, urls: [redis-1.0.0.tgz]}
`)
	}))
	defer srv.Close()
	registered(t, component.Registry{Name: "charts", Helm: &component.HelmSource{URL: srv.URL}, Namespaces: []string{"shop"}}.AddedTo(component.AddonRegistries))

	res, err := pollIn(t, "shop", "helm-repository", `{"registry":"charts","chart":"redis","version":"^1"}`)
	require.NoError(t, err)
	require.Equal(t, map[string]interface{}{"registry": "charts", "chart": "redis", "version": "1.2.0"}, res.Data)
	require.Equal(t, `{"chart":"redis","registry":"charts","version":"1.2.0"}`, res.State)

	res, err = pollIn(t, "shop", "helm-repository", `{"registry":"charts","chart":"redis"}`)
	require.NoError(t, err)
	require.Equal(t, "2.0.0", res.Data["version"], "no range follows the highest")

	_, err = pollIn(t, "shop", "helm-repository", `{"registry":"charts","chart":"redis","version":"^3"}`)
	require.ErrorContains(t, err, "no version within ^3")

	_, err = pollIn(t, "billing", "helm-repository", `{"registry":"charts","chart":"redis"}`)
	require.ErrorContains(t, err, `does not grant namespace "billing"`, "a registry is read as the Application's namespace sees it")
}

func TestPollAGitRepository(t *testing.T) {
	dir := t.TempDir()
	repo, err := git.PlainInitWithOptions(dir, &git.PlainInitOptions{InitOptions: git.InitOptions{DefaultBranch: "refs/heads/main"}})
	require.NoError(t, err)
	wt, err := repo.Worktree()
	require.NoError(t, err)
	commit := func(msg string) string {
		h, err := wt.Commit(msg, &git.CommitOptions{AllowEmptyCommits: true, Author: &object.Signature{Name: "t", Email: "t@example.com", When: time.Now()}})
		require.NoError(t, err)
		return h.String()
	}
	first := commit("one")
	_, err = repo.CreateTag("v1.0.0", plumbing.NewHash(first), nil)
	require.NoError(t, err)
	second := commit("two")
	_, err = repo.CreateTag("v1.1.0", plumbing.NewHash(second), nil)
	require.NoError(t, err)
	_, err = repo.CreateTag("v2.0.0-rc.1", plumbing.NewHash(second), nil)
	require.NoError(t, err)
	registered(t, component.Registry{Name: "config", Git: &component.GitAddonSource{URL: dir}, Namespaces: []string{"shop"}})

	res, err := pollIn(t, "shop", "git", `{"registry":"config"}`)
	require.NoError(t, err)
	require.Equal(t, map[string]interface{}{"registry": "config", "ref": "main", "commit": second}, res.Data, "no ref follows the default branch")

	res, err = pollIn(t, "shop", "git", `{"registry":"config","version":"^1"}`)
	require.NoError(t, err)
	require.Equal(t, "v1.1.0", res.Data["version"])
	require.Equal(t, second, res.Data["commit"])

	_, err = pollIn(t, "shop", "git", `{"registry":"config","ref":"release"}`)
	require.ErrorContains(t, err, `no branch \"release\"`)
}

func TestGitRemoteReadsAnAddonRegistryURL(t *testing.T) {
	url, branch, auth, err := gitRemote(component.Registry{Name: "catalog",
		Git: &component.GitAddonSource{URL: "https://github.com/kubevela/catalog/tree/master/addons", Token: "tok"}})
	require.NoError(t, err)
	require.Equal(t, "https://github.com/kubevela/catalog.git", url)
	require.Equal(t, "master", branch)
	require.Equal(t, "tok", auth.Password)
}

// The config trigger fires on a change to a Config's spec, not its status,
// and records its generation, never its properties.
func TestTheConfigTriggerShapesItsEvents(t *testing.T) {
	ctx := context.Background()
	b := Build(ctx, app(registrySource("config", `{"name":"db"}`)), withSources(t), noop, nil)
	require.Empty(t, b.Refused)
	tr := b.Triggers[0]
	config := map[string]interface{}{
		"apiVersion": "config.oam.dev/v1alpha1", "kind": "Config",
		"metadata": map[string]interface{}{"name": "db", "namespace": "shop", "generation": int64(3)},
		"spec":     map[string]interface{}{"properties": map[string]interface{}{"password": "hunter2"}},
	}
	withStatus := func(m map[string]interface{}, s string) map[string]interface{} {
		out := map[string]interface{}{}
		for k, v := range m {
			out[k] = v
		}
		out["status"] = map[string]interface{}{"phase": s}
		return out
	}
	ev, err := engine.Evaluate(ctx, tr, engine.Input{Resource: &engine.ResourceInput{Type: "update", Old: withStatus(config, "a"), New: withStatus(config, "b")}})
	require.NoError(t, err)
	require.False(t, ev.Fires, "a status write")
	require.Equal(t, map[string]interface{}{"name": "db", "generation": "3"}, ev.Output)

	changed := withStatus(config, "a")
	changed["spec"] = map[string]interface{}{"properties": map[string]interface{}{"password": "hunter3"}}
	ev, err = engine.Evaluate(ctx, tr, engine.Input{Resource: &engine.ResourceInput{Type: "update", Old: withStatus(config, "a"), New: changed}})
	require.NoError(t, err)
	require.True(t, ev.Fires)
	require.NotContains(t, fmt.Sprint(ev.Output), "hunter")
}

func TestScopeNamesEveryTriggerAndWhatItFound(t *testing.T) {
	a := &v1beta1.Application{}
	a.Spec.Triggers = []v1beta1.ApplicationTrigger{{Name: "chart"}, {Name: "repo"}}
	a.Status.Triggers = []common.ApplicationTriggerStatus{{Name: "chart", Observed: map[string]string{"version": "1.1.0"}}}
	require.Equal(t, map[string]interface{}{
		"chart": map[string]interface{}{"version": "1.1.0"},
		"repo":  nil,
	}, Scope(a))
}

func TestStatusShowsWhatAPollFound(t *testing.T) {
	a := app(registrySource("helm-repository", `{"registry":"charts","chart":"redis"}`))
	st := Status(a, []engine.TriggerStatus{{Name: "new-release", Observed: map[string]interface{}{"version": "1.2.0"}}}, Built{})
	require.Equal(t, map[string]string{"version": "1.2.0"}, st[0].Observed)
}

func TestValidateReads(t *testing.T) {
	comp := func(props string) common.ApplicationComponent {
		return common.ApplicationComponent{Name: "api", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(props)}}
	}
	a := &v1beta1.Application{}
	a.Spec.Triggers = []v1beta1.ApplicationTrigger{
		{Name: "chart", Source: v1beta1.ApplicationTriggerSource{Type: "helm-repository"}},
		{Name: "new-image", Source: v1beta1.ApplicationTriggerSource{Type: "oci"}},
		{Name: "rotate", Source: v1beta1.ApplicationTriggerSource{Type: engine.SourceTypeResourceWatcher}},
		{Name: "missing", Source: v1beta1.ApplicationTriggerSource{Type: "ftp"}},
	}
	for name, tc := range map[string]struct{ props, want string }{
		"a chart version":                 {`{"v":"$(triggers.chart.version)"}`, ""},
		"a hyphenated name":               {`{"v":"api:$(triggers[\"new-image\"].tag)"}`, ""},
		"an optional field of its schema": {`{"v":"$(triggers[\"new-image\"].version)"}`, ""},
		"no such trigger":                 {`{"v":"$(triggers.charts.version)"}`, `no trigger named "charts"`},
		"a field it never sets":           {`{"v":"$(triggers.chart.commit)"}`, "records chart, registry, version"},
		"a source with no value":          {`{"v":"$(triggers.rotate.version)"}`, "records nothing to read"},
		"a source with no definition":     {`{"v":"$(triggers.missing.version)"}`, "no TriggerDefinition ftp"},
		"the trigger itself":              {`{"v":"$(string(triggers.chart))"}`, "read a field of one trigger"},
	} {
		t.Run(name, func(t *testing.T) {
			a.Spec.Components = []common.ApplicationComponent{comp(tc.props)}
			errs := ValidateReads(context.Background(), a, sources.RootReads, triggerSources(t))
			if tc.want == "" {
				require.Empty(t, errs)
				return
			}
			require.Len(t, errs, 1)
			require.Contains(t, errs[0].Error(), tc.want)
		})
	}
}

func TestValidateReadsCoversEverySurface(t *testing.T) {
	bad := &runtime.RawExtension{Raw: []byte(`{"v":"$(triggers.nope.version)"}`)}
	a := &v1beta1.Application{}
	a.Spec.Components = []common.ApplicationComponent{{Name: "api", Traits: []common.ApplicationTrait{{Type: "x", Properties: bad}}}}
	a.Spec.Sources = []v1beta1.ApplicationSource{{Name: "s", Properties: bad}}
	a.Spec.Policies = []v1beta1.AppPolicy{{Name: "p", Type: "topology", Properties: bad}}
	a.Spec.Workflow = &v1beta1.Workflow{Steps: []workflowv1alpha1.WorkflowStep{{
		WorkflowStepBase: workflowv1alpha1.WorkflowStepBase{Name: "s1", Type: "notification"},
		SubSteps:         []workflowv1alpha1.WorkflowStepBase{{Name: "sub", Type: "notification", Properties: bad}},
	}}}
	var at []string
	for _, e := range ValidateReads(context.Background(), a, sources.RootReads, nil) {
		at = append(at, e.Field)
	}
	require.Equal(t, []string{"spec.components[0]", "spec.sources[0]", "spec.policies[0]", "spec.workflow.steps[0]"}, at)
}
