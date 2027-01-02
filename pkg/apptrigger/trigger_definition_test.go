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

	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	triggerv1alpha1 "github.com/kubevela/kube-trigger/api/core/v1alpha1"
	"github.com/kubevela/kube-trigger/pkg/engine"
	rwtypes "github.com/kubevela/kube-trigger/pkg/source/builtin/k8sresourcewatcher/types"
	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/clusterhealth"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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

func TestATriggerTakesAWholeNumber(t *testing.T) {
	def := &triggerv1alpha1.TriggerDefinition{
		ObjectMeta: metav1.ObjectMeta{Namespace: DefinitionNamespace, Name: "counted"},
		Spec: triggerv1alpha1.TriggerDefinitionSpec{Templates: map[string]string{"main.cue": `
parameter: n: int
watch: {apiVersion: "v1", kind: "ConfigMap"}
`}},
	}
	d := DefinitionSources{Client: actionClient(t, interceptor.Funcs{}, def)}
	_, _, err := d.Source(context.Background(), app(), "counted", &runtime.RawExtension{Raw: []byte(`{"n":3}`)})
	require.NoError(t, err)
}

func TestEveryShippedTriggerIsInTheChart(t *testing.T) {
	var names []string
	for _, d := range shippedTriggers(t) {
		require.Equal(t, DefinitionNamespace, d.Namespace, d.Name)
		require.False(t, IsBuiltinSource(d.Name), "%s is a built-in source, so its TriggerDefinition is never read", d.Name)
		names = append(names, d.Name)
		source, err := os.ReadFile(filepath.Join(shippedTriggerDir, d.Name+".yaml"))
		require.NoError(t, err)
		chart, err := os.ReadFile(filepath.Join("../../charts/vela-core/definitions", "trigger-"+d.Name+".yaml"))
		require.NoError(t, err, "run vela-templates/gen_definitions.sh")
		require.True(t, strings.HasSuffix(string(chart), string(source)), "%s: run vela-templates/gen_definitions.sh", d.Name)
	}
	slices.Sort(names)
	require.Equal(t, []string{"addon", "app-event", "certificate", "cluster-event", "cluster-health", "component-event", "config", "configmap", "crate", "definition-update", "git", "helm-repository", "http", "job", "metric", "oci", "pod-restarts", "secret", "workflowrun-event"}, names)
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
func registered(t *testing.T, reg component.Registry, crates ...string) {
	t.Helper()
	registry.RegisterAs[cuexregistry.Lister](RegistryLister{
		Registries: func(_ context.Context, name string) (component.Registry, error) {
			if name != reg.Name {
				return component.Registry{}, fmt.Errorf("no registry %s", name)
			}
			return reg, nil
		},
		Crates: func(_ context.Context, registry, crate string) ([]string, error) {
			require.Equal(t, reg.Name, registry)
			require.Equal(t, "postgres", crate)
			return crates, nil
		},
	})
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

	// A path fires only on changes under it.
	write := func(name, body string) {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
		_, err := wt.Add(name)
		require.NoError(t, err)
	}
	write("deploy/prod/app.yaml", "a: 1")
	prod := commit("prod")
	write("docs/readme.md", "x")
	commit("docs")
	res, err = pollIn(t, "shop", "git", `{"registry":"config","path":"deploy/prod"}`)
	require.NoError(t, err)
	require.Equal(t, prod, res.Data["commit"], "the newest commit that changed the path, not the tip")
	require.Equal(t, "deploy/prod", res.Data["path"])
	before := res.State
	write("docs/readme.md", "y")
	commit("more docs")
	res, err = pollIn(t, "shop", "git", `{"registry":"config","path":"deploy/prod/"}`)
	require.NoError(t, err)
	require.Equal(t, prod, res.Data["commit"])
	write("deploy/prod/app.yaml", "a: 2")
	changed := commit("prod again")
	res, err = pollIn(t, "shop", "git", `{"registry":"config","path":"deploy/prod"}`)
	require.NoError(t, err)
	require.Equal(t, changed, res.Data["commit"])
	require.NotEqual(t, before, res.State)

	_, err = pollIn(t, "shop", "git", `{"registry":"config","path":"nope"}`)
	require.ErrorContains(t, err, "has no path nope")
	b := Build(context.Background(), app(registrySource("git", `{"registry":"config","path":"deploy","version":"^1"}`)), withSources(t), noop, nil)
	require.Contains(t, b.Errors().ToAggregate().Error(), "a path is followed on a branch")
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
	require.Contains(t, ev.Skipped, "changes none of spec", "and is not evaluated")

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
	a.Status.Triggers = []common.ApplicationTriggerStatus{{Name: "chart", Observed: found(`{"version":"1.1.0"}`)}}
	require.Equal(t, map[string]interface{}{
		"chart": map[string]interface{}{"version": "1.1.0"},
		"repo":  nil,
	}, Scope(a))
}

func TestStatusShowsWhatAPollFound(t *testing.T) {
	a := app(registrySource("helm-repository", `{"registry":"charts","chart":"redis"}`))
	st := Status(a, []engine.TriggerStatus{{Name: "new-release", Observed: map[string]interface{}{"version": "1.2.0"}}}, Built{})
	require.Equal(t, map[string]interface{}{"version": "1.2.0"}, ObservedOf(st[0]))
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

// shape runs trigger typ with props over one update of old to new, for the
// Application shop.
func shape(t *testing.T, typ, props string, old, new map[string]interface{}) engine.Evaluation {
	t.Helper()
	b := Build(context.Background(), app(registrySource(typ, props)), withSources(t), noop, nil)
	require.Empty(t, b.Refused)
	ev, err := engine.Evaluate(context.Background(), b.Triggers[0], engine.Input{Resource: &engine.ResourceInput{Type: "update", Old: old, New: new}})
	require.NoError(t, err)
	return ev
}

func obj(apiVersion, kind, name string, fields map[string]interface{}) map[string]interface{} {
	o := map[string]interface{}{"apiVersion": apiVersion, "kind": kind,
		"metadata": map[string]interface{}{"name": name, "namespace": "shop"}}
	for k, v := range fields {
		o[k] = v
	}
	return o
}

func application(name, phase, revision string, services ...map[string]interface{}) map[string]interface{} {
	status := map[string]interface{}{"status": phase, "latestRevision": map[string]interface{}{"name": revision}}
	if len(services) > 0 {
		list := make([]interface{}, len(services))
		for i, s := range services {
			list[i] = s
		}
		status["services"] = list
	}
	return obj("core.oam.dev/v1beta1", "Application", name, map[string]interface{}{"status": status})
}

func service(name string, healthy bool, message string) map[string]interface{} {
	s := map[string]interface{}{"name": name, "healthy": healthy}
	if message != "" {
		s["message"] = message
	}
	return s
}

func TestAppEvents(t *testing.T) {
	fires := func(props string, old, new map[string]interface{}) engine.Evaluation {
		return shape(t, "app-event", props, old, new)
	}
	all := `{"name":"api","events":["deployed","unhealthy","healthy","workflow-failed","workflow-suspended","workflow-terminated"]}`
	ev := fires(all, application("api", "runningWorkflow", "api-v2"), application("api", "running", "api-v2"))
	require.True(t, ev.Fires)
	require.Equal(t, map[string]interface{}{"name": "api", "event": "deployed", "revision": "api-v2", "phase": "running"}, ev.Output)
	require.Equal(t, "deployed", fires(all, application("api", "running", "api-v2"), application("api", "running", "api-v3")).Output["event"], "a new revision")
	require.False(t, fires(all, application("api", "running", "api-v2"), application("api", "running", "api-v2")).Fires, "nothing moved")
	moved := application("api", "running", "api-v2")
	moved["status"].(map[string]interface{})["workflow"] = map[string]interface{}{"message": "still running"}
	require.Contains(t, fires(all, application("api", "running", "api-v2"), moved).Skipped, "changes none of status.status",
		"a write that moves no phase or revision is not evaluated")

	ev = fires(all, application("api", "running", "api-v2", service("web", true, "")), application("api", "unhealthy", "api-v2", service("web", false, "")))
	require.Equal(t, "unhealthy", ev.Output["event"])
	require.Equal(t, "unhealthy: web", ev.Output["message"])
	ev = fires(all, application("api", "unhealthy", "api-v2"), application("api", "running", "api-v2"))
	require.Equal(t, "healthy", ev.Output["event"], "a recovery is not a deploy")
	require.False(t, fires(`{"name":"api","events":["deployed"]}`, application("api", "unhealthy", "api-v2"), application("api", "running", "api-v2")).Fires)
	require.False(t, fires(`{"name":"api","events":["unhealthy"]}`, application("api", "unhealthy", "api-v2"), application("api", "unhealthy", "api-v2")).Fires, "still unhealthy fires once")

	failed := application("api", "workflowFailed", "api-v2")
	failed["status"].(map[string]interface{})["workflow"] = map[string]interface{}{"message": "step migrate failed",
		"steps": []interface{}{map[string]interface{}{"name": "deploy", "phase": "succeeded"}, map[string]interface{}{"name": "migrate", "phase": "failed", "message": "exit 1"}}}
	ev = fires(all, application("api", "runningWorkflow", "api-v2"), failed)
	require.Equal(t, "workflow-failed", ev.Output["event"])
	require.Equal(t, "step migrate failed", ev.Output["message"])
	ev = fires(`{"name":"api","events":["workflow-failed"],"step":"migrate"}`, application("api", "runningWorkflow", "api-v2"), failed)
	require.Equal(t, map[string]interface{}{"name": "api", "event": "workflow-failed", "revision": "api-v2", "phase": "workflowFailed", "step": "migrate", "message": "exit 1"}, ev.Output)
	require.False(t, fires(`{"name":"api","events":["workflow-failed"],"step":"deploy"}`, application("api", "runningWorkflow", "api-v2"), failed).Fires, "another step failed")
	require.Equal(t, "workflow-suspended", fires(all, application("api", "runningWorkflow", "api-v2"), application("api", "workflowSuspending", "api-v2")).Output["event"])
	require.Equal(t, "workflow-terminated", fires(all, application("api", "runningWorkflow", "api-v2"), application("api", "workflowTerminated", "api-v2")).Output["event"])

	// Unset, the name is the Application's own.
	b := Build(context.Background(), app(registrySource("app-event", `{"events":["workflow-failed"]}`)), withSources(t), noop, nil)
	require.Empty(t, b.Refused)
	require.Equal(t, "shop", b.Triggers[0].Source.Resource.Name)
	b = Build(context.Background(), app(registrySource("app-event", `{"events":["deplyed"]}`)), withSources(t), noop, nil)
	require.NotEmpty(t, b.Refused, "not an event")
	b = Build(context.Background(), app(registrySource("app-event", `{"events":[]}`)), withSources(t), noop, nil)
	require.NotEmpty(t, b.Refused, "at least one")

	b = Build(context.Background(), app(registrySource("app-event", `{"name":"api","events":["deleted"]}`)), withSources(t), noop, nil)
	require.Empty(t, b.Refused)
	ev, err := engine.Evaluate(context.Background(), b.Triggers[0], engine.Input{Resource: &engine.ResourceInput{Type: "delete", Old: application("api", "running", "api-v2")}})
	require.NoError(t, err)
	require.True(t, ev.Fires)
	require.Equal(t, "deleted", ev.Output["event"])
}

func TestComponentEvents(t *testing.T) {
	fires := func(props string, old, new map[string]interface{}) engine.Evaluation {
		return shape(t, "component-event", props, old, new)
	}
	both := `{"name":"api","events":["unhealthy","healthy"]}`
	ok := application("api", "running", "api-v2", service("web", true, ""), service("db", true, ""))
	sick := application("api", "unhealthy", "api-v2", service("web", false, "0/2 ready"), service("db", true, ""))
	ev := fires(both, ok, sick)
	require.True(t, ev.Fires)
	require.Equal(t, map[string]interface{}{"name": "api", "revision": "api-v2", "components": []interface{}{
		map[string]interface{}{"component": "web", "cluster": "local", "event": "unhealthy", "message": "0/2 ready"}}}, ev.Output)
	require.Equal(t, "healthy", fires(both, sick, ok).Output["components"].([]interface{})[0].(map[string]interface{})["event"])
	require.False(t, fires(`{"name":"api","events":["healthy"]}`, ok, sick).Fires, "only the events asked for")
	require.False(t, fires(`{"name":"api","component":"db","events":["unhealthy"]}`, ok, sick).Fires, "another component")
	require.True(t, fires(`{"name":"api","component":"web","events":["unhealthy"]}`, ok, sick).Fires)
	require.False(t, fires(both, sick, sick).Fires, "still unhealthy")
	first := application("api", "running", "api-v2", service("web", true, ""))
	require.False(t, fires(both, first, application("api", "running", "api-v2", service("web", true, ""), service("cache", false, ""))).Fires,
		"a new component has not turned")

	east := func(healthy bool) map[string]interface{} {
		s := service("web", healthy, "")
		s["cluster"] = "east"
		return s
	}
	ev = fires(both, application("api", "running", "api-v2", service("web", true, ""), east(true)), application("api", "running", "api-v2", service("web", true, ""), east(false)))
	require.Equal(t, "east", ev.Output["components"].([]interface{})[0].(map[string]interface{})["cluster"], "each cluster's copy is its own")
}

func TestTheSecretTriggerRecordsADigestOfItsData(t *testing.T) {
	secret := func(v string, labels map[string]interface{}) map[string]interface{} {
		o := obj("v1", "Secret", "db", map[string]interface{}{"data": map[string]interface{}{"password": "sha256:" + v}})
		if labels != nil {
			o["metadata"].(map[string]interface{})["labels"] = labels
		}
		return o
	}
	ev := shape(t, "secret", `{"name":"db"}`, secret("aaa", nil), secret("bbb", nil))
	require.True(t, ev.Fires)
	require.Len(t, ev.Output["digest"], 64)
	require.NotContains(t, fmt.Sprint(ev.Output), "bbb")
	again := shape(t, "secret", `{"name":"db"}`, secret("aaa", nil), secret("bbb", nil))
	require.Equal(t, ev.Output, again.Output, "one data, one digest")

	require.False(t, shape(t, "secret", `{"name":"db"}`, secret("aaa", nil), secret("aaa", map[string]interface{}{"x": "y"})).Fires, "a label is not data")
}

func TestTheConfigMapTriggerRecordsADigestOfItsData(t *testing.T) {
	cm := func(v string, labels map[string]interface{}) map[string]interface{} {
		o := obj("v1", "ConfigMap", "app", map[string]interface{}{"data": map[string]interface{}{"level": v}})
		if labels != nil {
			o["metadata"].(map[string]interface{})["labels"] = labels
		}
		return o
	}
	ev := shape(t, "configmap", `{"name":"app"}`, cm("info", nil), cm("debug", nil))
	require.True(t, ev.Fires)
	require.Len(t, ev.Output["digest"], 64)
	other := shape(t, "configmap", `{"name":"app"}`, cm("info", nil), cm("warn", nil))
	require.NotEqual(t, ev.Output["digest"], other.Output["digest"], "the digest follows the data")

	require.False(t, shape(t, "configmap", `{"name":"app"}`, cm("info", nil), cm("info", map[string]interface{}{"x": "y"})).Fires, "a label is not data")
}

func TestTheCertificateTriggerFiresOnReissue(t *testing.T) {
	cert := func(ready string, revision int64) map[string]interface{} {
		return obj("cert-manager.io/v1", "Certificate", "web", map[string]interface{}{"status": map[string]interface{}{
			"revision": revision, "notAfter": "2027-03-01T00:00:00Z",
			"conditions": []interface{}{map[string]interface{}{"type": "Ready", "status": ready}}}})
	}
	s := withSources(t)
	s.Kinds = append(s.Kinds, schema.GroupVersionKind{Group: "cert-manager.io", Version: "v1", Kind: "Certificate"})
	b := Build(context.Background(), app(registrySource("certificate", `{"name":"web"}`)), s, noop, nil)
	require.Empty(t, b.Refused)
	ev, err := engine.Evaluate(context.Background(), b.Triggers[0], engine.Input{Resource: &engine.ResourceInput{Type: "update", Old: cert("True", 1), New: cert("True", 2)}})
	require.NoError(t, err)
	require.True(t, ev.Fires)
	require.Equal(t, map[string]interface{}{"name": "web", "revision": "2", "notAfter": "2027-03-01T00:00:00Z"}, ev.Output)
	ev, err = engine.Evaluate(context.Background(), b.Triggers[0], engine.Input{Resource: &engine.ResourceInput{Type: "update", Old: cert("True", 1), New: cert("False", 2)}})
	require.NoError(t, err)
	require.False(t, ev.Fires, "issued but not ready")

	b = Build(context.Background(), app(registrySource("certificate", `{"name":"web"}`)), withSources(t), noop, nil)
	require.Contains(t, b.Errors().ToAggregate().Error(), "may watch", "Certificates are not watchable by default")
}

func TestTheJobTriggerFiresWhenAJobFinishes(t *testing.T) {
	job := func(conds ...string) map[string]interface{} {
		var cs []interface{}
		for _, c := range conds {
			cs = append(cs, map[string]interface{}{"type": c, "status": "True"})
		}
		status := map[string]interface{}{"active": int64(1)}
		if len(cs) > 0 {
			status = map[string]interface{}{"conditions": cs, "completionTime": "2026-12-23T10:00:00Z"}
		}
		return obj("batch/v1", "Job", "migrate", map[string]interface{}{"status": status})
	}
	s := withSources(t)
	s.Kinds = append(s.Kinds, schema.GroupVersionKind{Group: "batch", Version: "v1", Kind: "Job"})
	b := Build(context.Background(), app(registrySource("job", `{"name":"migrate"}`)), s, noop, nil)
	require.Empty(t, b.Refused)
	eval := func(old, new map[string]interface{}) engine.Evaluation {
		ev, err := engine.Evaluate(context.Background(), b.Triggers[0], engine.Input{Resource: &engine.ResourceInput{Type: "update", Old: old, New: new}})
		require.NoError(t, err)
		return ev
	}
	ev := eval(job(), job("SuccessCriteriaMet", "Complete"))
	require.True(t, ev.Fires)
	require.Equal(t, map[string]interface{}{"name": "migrate", "result": "Succeeded", "completedAt": "2026-12-23T10:00:00Z"}, ev.Output)
	require.Equal(t, "Failed", eval(job(), job("FailureTarget", "Failed")).Output["result"])
	require.False(t, eval(job(), job()).Fires, "still running")
}

// It fires once for each container whose restarts reach the count.
func TestThePodRestartsTriggerFiresAtItsCount(t *testing.T) {
	pod := func(restarts int64, reason string) map[string]interface{} {
		st := map[string]interface{}{"name": "main", "restartCount": restarts}
		if reason != "" {
			st["state"] = map[string]interface{}{"waiting": map[string]interface{}{"reason": reason}}
		}
		p := obj("v1", "Pod", "web-1", map[string]interface{}{"status": map[string]interface{}{"containerStatuses": []interface{}{st}}})
		p["metadata"].(map[string]interface{})["labels"] = map[string]interface{}{"app.oam.dev/name": "shop", "app.oam.dev/component": "web"}
		return p
	}
	s := withSources(t)
	s.Kinds = append(s.Kinds, schema.GroupVersionKind{Version: "v1", Kind: "Pod"})
	b := Build(context.Background(), app(registrySource("pod-restarts", `{"component":"web","restarts":3}`)), s, noop, nil)
	require.Empty(t, b.Refused)
	require.Equal(t, map[string]string{"app.oam.dev/name": "shop", "app.oam.dev/component": "web"}, b.Triggers[0].Source.Resource.MatchingLabels)
	eval := func(old, new map[string]interface{}) engine.Evaluation {
		ev, err := engine.Evaluate(context.Background(), b.Triggers[0], engine.Input{Resource: &engine.ResourceInput{Type: "update", Old: old, New: new}})
		require.NoError(t, err)
		return ev
	}
	ev := eval(pod(2, ""), pod(3, "CrashLoopBackOff"))
	require.True(t, ev.Fires, "%s %v", ev.Skipped, ev.Output)
	require.Equal(t, map[string]interface{}{"pod": "web-1", "container": "main", "restarts": int64(3), "reason": "CrashLoopBackOff"}, ev.Output)
	require.False(t, eval(pod(1, ""), pod(2, "")).Fires, "under the count")
	require.False(t, eval(pod(3, ""), pod(4, "")).Fires, "past it already")

	every := Build(context.Background(), app(registrySource("pod-restarts", `{}`)), s, noop, nil)
	require.Contains(t, every.Errors().ToAggregate().Error(), "pod-restarts needs a component or matchingLabels")
}

func TestTheDefinitionUpdateTriggerFiresForTheDefinitionsItNames(t *testing.T) {
	rev := func(typ, field, name string, n int64) map[string]interface{} {
		r := obj("core.oam.dev/v1beta1", "DefinitionRevision", fmt.Sprintf("%s-v%d", name, n), map[string]interface{}{"spec": map[string]interface{}{
			"revision": n, "definitionType": typ, field: map[string]interface{}{"metadata": map[string]interface{}{"name": name}}}})
		r["metadata"].(map[string]interface{})["namespace"] = DefinitionNamespace
		return r
	}
	s := withSources(t)
	s.Kinds = append(s.Kinds, schema.GroupVersionKind{Group: "core.oam.dev", Version: "v1beta1", Kind: "DefinitionRevision"})
	b := Build(context.Background(), app(registrySource("definition-update", `{"definitions":["webservice","scaler"]}`)), s, noop, nil)
	require.Empty(t, b.Refused)
	require.Equal(t, DefinitionNamespace, b.Triggers[0].Source.Resource.Namespace)
	eval := func(r map[string]interface{}) engine.Evaluation {
		ev, err := engine.Evaluate(context.Background(), b.Triggers[0], engine.Input{Resource: &engine.ResourceInput{Type: "create", New: r}})
		require.NoError(t, err)
		return ev
	}
	ev := eval(rev("Trait", "traitDefinition", "scaler", 4))
	require.True(t, ev.Fires, ev.Skipped)
	require.Equal(t, map[string]interface{}{"name": "scaler", "type": "Trait", "revision": int64(4)}, ev.Output)
	require.Nil(t, ev.Context["data"], "the revision itself is hidden")
	require.True(t, eval(rev("Component", "componentDefinition", "webservice", 2)).Fires)
	require.False(t, eval(rev("Component", "componentDefinition", "worker", 2)).Fires, "not named")

	none := Build(context.Background(), app(registrySource("definition-update", `{"definitions":[]}`)), s, noop, nil)
	require.NotEmpty(t, none.Refused, "names no definition")
}

func TestTheWorkflowRunTriggerFiresOnTheEventsItNames(t *testing.T) {
	run := func(phase, message string) map[string]interface{} {
		status := map[string]interface{}{"status": phase}
		if message != "" {
			status["message"] = message
		}
		return obj("core.oam.dev/v1alpha1", "WorkflowRun", "nightly", map[string]interface{}{"status": status})
	}
	s := withSources(t)
	s.Kinds = append(s.Kinds, schema.GroupVersionKind{Group: "core.oam.dev", Version: "v1alpha1", Kind: "WorkflowRun"})
	b := Build(context.Background(), app(registrySource("workflowrun-event", `{"name":"nightly","events":["failed","succeeded"]}`)), s, noop, nil)
	require.Empty(t, b.Refused)
	eval := func(old, new map[string]interface{}) engine.Evaluation {
		ev, err := engine.Evaluate(context.Background(), b.Triggers[0], engine.Input{Resource: &engine.ResourceInput{Type: "update", Old: old, New: new}})
		require.NoError(t, err)
		return ev
	}
	ev := eval(run("executing", ""), run("failed", "step deploy failed"))
	require.True(t, ev.Fires)
	require.Equal(t, map[string]interface{}{"name": "nightly", "event": "failed", "message": "step deploy failed"}, ev.Output)
	require.Equal(t, "succeeded", eval(run("executing", ""), run("succeeded", "")).Output["event"])
	require.False(t, eval(run("executing", ""), run("suspending", "")).Fires, "suspended is not asked for")
	require.False(t, eval(run("failed", "a"), run("failed", "b")).Fires, "still failed")

	refused := Build(context.Background(), app(registrySource("workflowrun-event", `{"events":["done"]}`)), s, noop, nil)
	require.NotEmpty(t, refused.Refused, "an event it does not have")
}

func TestTheClusterEventTriggerSeesOnlyItsOutput(t *testing.T) {
	cluster := func(name string, labels map[string]interface{}) map[string]interface{} {
		l := map[string]interface{}{"cluster.core.oam.dev/cluster-credential-type": "X509Certificate"}
		for k, v := range labels {
			l[k] = v
		}
		o := obj("v1", "Secret", name, map[string]interface{}{"data": map[string]interface{}{"token": "sha256:abc"}})
		o["metadata"].(map[string]interface{})["namespace"] = "vela-system"
		o["metadata"].(map[string]interface{})["labels"] = l
		return o
	}
	b := Build(context.Background(), app(registrySource("cluster-event", `{"matchingLabels":{"region":"eu"},"events":["joined","left","labels-changed"]}`)), withSources(t), noop, nil)
	require.Empty(t, b.Refused)
	require.Equal(t, "vela-system", b.Triggers[0].Source.Resource.Namespace, "the definition's namespace is kept")
	eval := func(typ string, old, new map[string]interface{}) engine.Evaluation {
		ev, err := engine.Evaluate(context.Background(), b.Triggers[0], engine.Input{Resource: &engine.ResourceInput{Type: rwtypes.EventType(typ), Old: old, New: new}})
		require.NoError(t, err)
		return ev
	}
	eu := map[string]interface{}{"region": "eu"}
	us := map[string]interface{}{"region": "us"}

	ev := eval("create", nil, cluster("east", eu))
	require.True(t, ev.Fires)
	require.Equal(t, map[string]interface{}{"name": "east", "event": "joined", "labels": eu, "selected": true}, ev.Output)
	require.NotContains(t, ev.Context, "data", "the Secret is hidden")
	require.NotContains(t, fmt.Sprint(ev.Context), "sha256:abc")

	require.False(t, eval("create", nil, cluster("west", us)).Fires, "not selected")
	moved := eval("update", cluster("east", eu), cluster("east", us))
	require.True(t, moved.Fires, "leaving the selector fires")
	require.Equal(t, false, moved.Output["selected"])
	require.Equal(t, "left", eval("delete", cluster("east", eu), nil).Output["event"])
	plain := obj("v1", "Secret", "db", nil)
	plain["metadata"].(map[string]interface{})["namespace"] = "vela-system"
	require.False(t, eval("create", nil, plain).Fires, "a Secret that is not a cluster")
}

func TestOnlyADefinitionWatchesVelaSystem(t *testing.T) {
	b := Build(context.Background(), app(watch("x", `{"apiVersion":"v1","kind":"Secret","namespace":"vela-system"}`)), withSources(t), noop, nil)
	require.Contains(t, b.Errors().ToAggregate().Error(), "own namespace only")
}

func TestTheClusterHealthTriggerWaitsOutItsGracePeriod(t *testing.T) {
	now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	clusters := map[string]multicluster.ClusterHealth{}
	probing := true
	oldRead, oldNow := clusterhealth.Read, clusterhealth.Now
	clusterhealth.Read = func() (map[string]multicluster.ClusterHealth, bool) { return clusters, probing }
	clusterhealth.Now = func() time.Time { return now }
	t.Cleanup(func() { clusterhealth.Read, clusterhealth.Now = oldRead, oldNow })
	set := func(name string, healthy bool, ago time.Duration, labels map[string]string) {
		clusters[name] = multicluster.ClusterHealth{Name: name, Healthy: healthy, Since: now.Add(-ago), Labels: labels}
	}
	unhealthy := func(props string) interface{} {
		res, err := pollIn(t, "shop", "cluster-health", props)
		require.NoError(t, err)
		return res.Data["unhealthy"]
	}
	eu := map[string]string{"region": "eu"}
	set("east", true, time.Hour, eu)
	set("west", true, time.Hour, nil)
	require.Equal(t, []interface{}{}, unhealthy(`{}`))

	set("east", false, time.Minute, eu)
	require.Equal(t, []interface{}{}, unhealthy(`{}`), "a minute is inside the default two")
	set("east", false, 3*time.Minute, eu)
	set("west", false, 3*time.Minute, nil)
	require.Equal(t, []interface{}{"east", "west"}, unhealthy(`{}`))
	require.Equal(t, []interface{}{"east"}, unhealthy(`{"matchingLabels":{"region":"eu"}}`))
	require.Equal(t, []interface{}{"west"}, unhealthy(`{"clusters":["west"]}`))
	require.Equal(t, []interface{}{}, unhealthy(`{"for":"5m"}`))
	set("east", true, 0, eu)
	require.Equal(t, []interface{}{"west"}, unhealthy(`{}`), "a recovery changes the output too")

	probing = false
	_, err := pollIn(t, "shop", "cluster-health", `{}`)
	require.ErrorContains(t, err, "--enable-cluster-metrics")
}

func TestPollACrateAndAnAddon(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `apiVersion: v1
entries:
  fluxcd:
    - {name: fluxcd, version: 2.4.0, urls: [fluxcd-2.4.0.tgz]}
    - {name: fluxcd, version: 2.3.1, urls: [fluxcd-2.3.1.tgz]}
    - {name: fluxcd, version: 3.0.0, urls: [fluxcd-3.0.0.tgz]}
`)
	}))
	defer srv.Close()
	reg := component.Registry{Name: "addons", Helm: &component.HelmSource{URL: srv.URL}, Namespaces: []string{"shop"}}.AddedTo(component.AddonRegistries)
	registered(t, reg, "1.2.0", "1.10.0", "2.0.0-rc.1")

	res, err := pollIn(t, "shop", "addon", `{"registry":"addons","addon":"fluxcd","version":"^2"}`)
	require.NoError(t, err)
	require.Equal(t, map[string]interface{}{"registry": "addons", "addon": "fluxcd", "version": "2.4.0"}, res.Data)

	res, err = pollIn(t, "shop", "crate", `{"registry":"addons","crate":"postgres"}`)
	require.NoError(t, err)
	require.Equal(t, map[string]interface{}{"registry": "addons", "crate": "postgres", "version": "1.10.0"}, res.Data, "the highest release")

	_, err = pollIn(t, "billing", "crate", `{"registry":"addons","crate":"postgres"}`)
	require.ErrorContains(t, err, `does not grant namespace "billing"`)

	registered(t, component.Registry{Name: "addons", Git: &component.GitAddonSource{URL: "https://example.com/x"}, Namespaces: []string{"shop"}})
	_, err = pollIn(t, "shop", "addon", `{"registry":"addons","addon":"fluxcd"}`)
	require.ErrorContains(t, err, "keeps one version of each addon")
}

// promConfigs reads Config prom in vela-system as url, recording who for.
type promConfigs struct {
	url  string
	user *string
}

func (p promConfigs) ReadConfig(ctx context.Context, namespace, name string) (*velaconfig.ReadResult, error) {
	if p.user != nil {
		if u, ok := velaconfig.ConsumerUserFrom(ctx); ok {
			*p.user = u.GetName()
		}
	}
	if namespace != velaconfig.DefaultNamespace || name != "prom" {
		return nil, fmt.Errorf("no config %s/%s", namespace, name)
	}
	return &velaconfig.ReadResult{Properties: map[string]interface{}{"url": p.url}}, nil
}

func TestPollAMetric(t *testing.T) {
	value := "0.01"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/v1/query", r.URL.Path)
		require.Equal(t, "rate(errors[5m])", r.URL.Query().Get("query"))
		if value == "" {
			fmt.Fprint(w, `{"status":"success","data":{"resultType":"vector","result":[]}}`)
			return
		}
		fmt.Fprintf(w, `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1700000000,%q]}]}}`, value)
	}))
	defer srv.Close()
	registry.RegisterAs[velaconfig.Reader](promConfigs{url: srv.URL})

	props := `{"config":"prom","query":"rate(errors[5m])","above":0.05}`
	res, err := pollIn(t, "shop", "metric", props)
	require.NoError(t, err)
	require.Equal(t, map[string]interface{}{"query": "rate(errors[5m])", "state": "ok"}, res.Data)
	value = "0.2"
	res, err = pollIn(t, "shop", "metric", props)
	require.NoError(t, err)
	require.Equal(t, "firing", res.Data["state"])
	value = ""
	res, err = pollIn(t, "shop", "metric", props)
	require.NoError(t, err)
	require.Equal(t, "none", res.Data["state"], "no samples")
	value = "0.2"
	res, err = pollIn(t, "shop", "metric", `{"config":"prom","query":"rate(errors[5m])","below":0.5}`)
	require.NoError(t, err)
	require.Equal(t, "firing", res.Data["state"])

	_, err = pollIn(t, "shop", "metric", `{"config":"other","query":"rate(errors[5m])","above":1}`)
	require.ErrorContains(t, err, "no config vela-system/other")

	for want, p := range map[string]string{
		"needs a threshold": `{"config":"prom","query":"x"}`,
		"not both":          `{"config":"prom","query":"x","above":1,"below":0}`,
	} {
		b := Build(context.Background(), app(registrySource("metric", p)), withSources(t), noop, nil)
		require.Contains(t, b.Errors().ToAggregate().Error(), want)
	}
}

// Each package here widens what every TriggerDefinition can do.
func TestTriggerPackagesAreDeliberate(t *testing.T) {
	var got []string
	for _, p := range TriggerPackages() {
		got = append(got, p.GetPath())
	}
	require.ElementsMatch(t, []string{"vela/kube", "vela/registry", "vela/velaconfig", "vela/http", "vela/semver",
		"vela/prometheus", "vela/cluster", "vela/base64", "vela/cue", "vela/util"}, got)
}

// Under authentication a template reads Configs as the Application's user, and
// a poll is shared only by triggers running as one user.
func TestATemplateReadsAsTheApplicationsUser(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.AuthenticateApplication, true)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"status":"success","data":{"resultType":"scalar","result":[1,"1"]}}`)
	}))
	defer srv.Close()
	var seen string
	registry.RegisterAs[velaconfig.Reader](promConfigs{url: srv.URL, user: &seen})

	b := Build(context.Background(), app(registrySource("metric", `{"config":"prom","query":"up","above":0}`)), withSources(t), noop, nil)
	require.Empty(t, b.Refused)
	_, err := b.Triggers[0].Source.Poll.Target.Poll(context.Background())
	require.NoError(t, err)
	require.Equal(t, auth.AuthenticationDefaultUser, seen, "an Application with no signed identity runs as the default user")
	require.True(t, strings.HasSuffix(b.Triggers[0].Source.Poll.Target.Key(), "|"+auth.AuthenticationDefaultUser+"/"), "the user is in the poll's key")
}

// Past the commits read, a path's commit is empty and its tree still moves
// only with the path.
func TestAPathUnchangedWithinTheCommitsRead(t *testing.T) {
	dir := t.TempDir()
	repo, err := git.PlainInitWithOptions(dir, &git.PlainInitOptions{InitOptions: git.InitOptions{DefaultBranch: "refs/heads/main"}})
	require.NoError(t, err)
	wt, err := repo.Worktree()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "deploy"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "deploy", "a.yaml"), []byte("a"), 0o600))
	_, err = wt.Add("deploy/a.yaml")
	require.NoError(t, err)
	for i := 0; i <= pathDepth; i++ {
		_, err := wt.Commit(fmt.Sprint(i), &git.CommitOptions{AllowEmptyCommits: true, Author: &object.Signature{Name: "t", Email: "t@example.com", When: time.Now()}})
		require.NoError(t, err)
	}
	registered(t, component.Registry{Name: "config", Git: &component.GitAddonSource{URL: dir}, Namespaces: []string{"shop"}})
	res, err := pollIn(t, "shop", "git", `{"registry":"config","path":"deploy"}`)
	require.NoError(t, err)
	require.Equal(t, "", res.Data["commit"])
	require.NotEmpty(t, res.Data["tree"])
}

func found(raw string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(raw)} }

// What a trigger found keeps its shape in status and in the triggers scope, so
// a read can index into a list such as component-event's components.
func TestObservedKeepsItsShape(t *testing.T) {
	a := app(registrySource("component-event", `{"name":"api","events":["unhealthy"]}`))
	out := map[string]interface{}{"name": "api", "components": []interface{}{
		map[string]interface{}{"component": "web", "cluster": "local", "event": "unhealthy"}}, "count": float64(2)}
	st := Status(a, []engine.TriggerStatus{{Name: "new-release", Observed: out}}, Built{})
	require.Equal(t, out, ObservedOf(st[0]))
	a.Status.Triggers = st
	require.Equal(t, out, Scope(a)["new-release"])
	require.Equal(t, out, recordedStatus(a, "new-release").Observed, "and a restart starts from it")
}

// The http source compares the whole body, or one top-level field of a JSON body, so a change elsewhere in the
// response does not fire. A trigger setting field is admitted: before the first call there is no body to read.
func TestPollAURL(t *testing.T) {
	body := `{"version":"1.0.0","served":1}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
	defer srv.Close()

	for _, props := range []string{`{"url":"` + srv.URL + `"}`, `{"url":"` + srv.URL + `","field":"version"}`} {
		b := Build(context.Background(), app(registrySource("http", props)), withSources(t), noop, nil)
		require.Empty(t, b.Errors(), props)
	}

	props := `{"url":"` + srv.URL + `","field":"version"}`
	first, err := pollIn(t, "shop", "http", props)
	require.NoError(t, err)
	require.Equal(t, "200", first.Data["statusCode"])
	body = `{"version":"1.0.0","served":2}`
	same, err := pollIn(t, "shop", "http", props)
	require.NoError(t, err)
	require.Equal(t, first.Data["digest"], same.Data["digest"], "another field changed")
	body = `{"version":"1.1.0","served":2}`
	moved, err := pollIn(t, "shop", "http", props)
	require.NoError(t, err)
	require.NotEqual(t, first.Data["digest"], moved.Data["digest"], "the field changed")

	whole, err := pollIn(t, "shop", "http", `{"url":"`+srv.URL+`"}`)
	require.NoError(t, err)
	body = `{"version":"1.1.0","served":3}`
	again, err := pollIn(t, "shop", "http", `{"url":"`+srv.URL+`"}`)
	require.NoError(t, err)
	require.NotEqual(t, whole.Data["digest"], again.Data["digest"], "without field, any change counts")
}

// An annotated tag's ref names the tag object; the commit a git trigger records is the one the tag points at.
func TestAGitTriggerRecordsTheCommitAnAnnotatedTagNames(t *testing.T) {
	dir := t.TempDir()
	repo, err := git.PlainInitWithOptions(dir, &git.PlainInitOptions{InitOptions: git.InitOptions{DefaultBranch: "refs/heads/main"}})
	require.NoError(t, err)
	wt, err := repo.Worktree()
	require.NoError(t, err)
	sig := &object.Signature{Name: "t", Email: "t@example.com", When: time.Now()}
	h, err := wt.Commit("one", &git.CommitOptions{AllowEmptyCommits: true, Author: sig})
	require.NoError(t, err)
	tag, err := repo.CreateTag("v1.0.0", h, &git.CreateTagOptions{Tagger: sig, Message: "release 1.0.0"})
	require.NoError(t, err)
	require.NotEqual(t, h, tag.Hash(), "the ref names a tag object")
	registered(t, component.Registry{Name: "config", Git: &component.GitAddonSource{URL: dir}, Namespaces: []string{"shop"}})

	res, err := pollIn(t, "shop", "git", `{"registry":"config","version":"^1"}`)
	require.NoError(t, err)
	require.Equal(t, "v1.0.0", res.Data["tag"])
	require.Equal(t, h.String(), res.Data["commit"])
}

// cluster-health looks every minute unless told otherwise, as its usage says, so its grace period means something.
func TestClusterHealthLooksEveryMinuteByDefault(t *testing.T) {
	b := Build(context.Background(), app(registrySource("cluster-health", `{}`)), withSources(t), noop, nil)
	require.Empty(t, b.Errors())
	require.Equal(t, time.Minute, b.Triggers[0].Source.Poll.Interval)
	b = Build(context.Background(), app(registrySource("cluster-health", `{"interval":"3m"}`)), withSources(t), noop, nil)
	require.Empty(t, b.Errors())
	require.Equal(t, 3*time.Minute, b.Triggers[0].Source.Poll.Interval)
}
