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
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/kubevela/kube-trigger/pkg/engine"
	workflowv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/registry/component"
	"github.com/oam-dev/kubevela/pkg/sources"
)

func registrySource(typ, props string) v1beta1.ApplicationTrigger {
	return v1beta1.ApplicationTrigger{
		Name:   "new-release",
		Source: v1beta1.ApplicationTriggerSource{Type: typ, Properties: &runtime.RawExtension{Raw: []byte(props)}},
		Action: v1beta1.ApplicationTriggerAction{Type: ActionRestartWorkflow},
	}
}

func TestBuildRegistrySources(t *testing.T) {
	b := Build(app(registrySource(SourceTypeHelmRepository, `{"registry":"charts","chart":"redis","version":"^18","interval":"2m"}`)), DefaultSettings(), noop, nil)
	require.Empty(t, b.Refused)
	p := b.Triggers[0].Source.Poll
	require.Equal(t, SourceTypeHelmRepository, p.Kind)
	require.Equal(t, 2*time.Minute, p.Interval)
	require.Equal(t, "helm-repository|charts|redis|^18||", p.Target.Key())
	require.Zero(t, b.Triggers[0].Debounce, "a poll is not debounced")

	cases := map[string]struct{ typ, props, want string }{
		"no registry":         {SourceTypeHelmRepository, `{"chart":"redis"}`, "needs a registry"},
		"no chart":            {SourceTypeHelmRepository, `{"registry":"charts"}`, "needs a chart"},
		"a bad range":         {SourceTypeHelmRepository, `{"registry":"charts","chart":"redis","version":"eighteen"}`, "not a semver range"},
		"too often":           {SourceTypeHelmRepository, `{"registry":"charts","chart":"redis","interval":"10s"}`, "below the minimum"},
		"an unknown property": {SourceTypeHelmRepository, `{"registry":"charts","chart":"redis","url":"x"}`, "unknown field"},
		"oci tag and range":   {SourceTypeOCI, `{"registry":"ghcr","repository":"api","tag":"latest","version":"^1"}`, "not both"},
		"oci no repository":   {SourceTypeOCI, `{"registry":"ghcr"}`, "needs a repository"},
		"git ref and range":   {SourceTypeGit, `{"registry":"config","ref":"main","version":"^1"}`, "not both"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			b := Build(app(registrySource(c.typ, c.props)), DefaultSettings(), noop, nil)
			require.Contains(t, b.Errors().ToAggregate().Error(), c.want)
		})
	}
}

func pollWith(t *testing.T, reg component.Registry, typ, props string) (engine.PollResult, error) {
	t.Helper()
	s := DefaultSettings()
	s.Pollers = &Pollers{Registries: func(_ context.Context, name string) (component.Registry, error) {
		require.Equal(t, reg.Name, name)
		return reg, nil
	}}
	b := Build(app(registrySource(typ, props)), s, noop, nil)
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
	reg := component.Registry{Name: "charts", Helm: &component.HelmSource{URL: srv.URL}, Namespaces: []string{"shop"}}.AddedTo(component.AddonRegistries)

	res, err := pollWith(t, reg, SourceTypeHelmRepository, `{"registry":"charts","chart":"redis","version":"^1"}`)
	require.NoError(t, err)
	require.Equal(t, "1.2.0", res.State)
	require.Equal(t, map[string]interface{}{"registry": "charts", "chart": "redis", "version": "1.2.0"}, res.Data)
	require.NoError(t, res.Allows(engine.Owner{Namespace: "shop"}))
	require.ErrorContains(t, res.Allows(engine.Owner{Namespace: "billing"}), `does not grant namespace "billing"`)

	res, err = pollWith(t, reg, SourceTypeHelmRepository, `{"registry":"charts","chart":"redis"}`)
	require.NoError(t, err)
	require.Equal(t, "2.0.0", res.State, "no range follows the highest")

	_, err = pollWith(t, reg, SourceTypeHelmRepository, `{"registry":"charts","chart":"redis","version":"^3"}`)
	require.ErrorContains(t, err, "no version within ^3")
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
	_, err = repo.CreateTag("v1.0.0", plumbingHash(first), nil)
	require.NoError(t, err)
	second := commit("two")
	_, err = repo.CreateTag("v1.1.0", plumbingHash(second), nil)
	require.NoError(t, err)
	_, err = repo.CreateTag("v2.0.0-rc.1", plumbingHash(second), nil)
	require.NoError(t, err)
	reg := component.Registry{Name: "config", Git: &component.GitAddonSource{URL: dir}}

	res, err := pollWith(t, reg, SourceTypeGit, `{"registry":"config"}`)
	require.NoError(t, err)
	require.Equal(t, second, res.State, "no ref follows the default branch")
	require.Equal(t, "main", res.Data["ref"])

	res, err = pollWith(t, reg, SourceTypeGit, `{"registry":"config","version":"^1"}`)
	require.NoError(t, err)
	require.Equal(t, "v1.1.0", res.Data["version"])
	require.Equal(t, second, res.Data["commit"])

	_, err = pollWith(t, reg, SourceTypeGit, `{"registry":"config","ref":"release"}`)
	require.ErrorContains(t, err, `no branch "release"`)

	require.ErrorContains(t, res.Allows(engine.Owner{Namespace: "shop"}), "does not grant", "no grant is the system namespace only")
}

func TestGitRemoteReadsAnAddonRegistryURL(t *testing.T) {
	url, branch, auth, err := gitRemote(component.Registry{Name: "catalog",
		Git: &component.GitAddonSource{URL: "https://github.com/kubevela/catalog/tree/master/addons", Token: "tok"}})
	require.NoError(t, err)
	require.Equal(t, "https://github.com/kubevela/catalog.git", url)
	require.Equal(t, "master", branch)
	require.Equal(t, "tok", auth.Password)
}

func TestStatusShowsWhatAPollFound(t *testing.T) {
	a := app(registrySource(SourceTypeHelmRepository, `{"registry":"charts","chart":"redis"}`))
	st := Status(a, []engine.TriggerStatus{{Name: "new-release", Observed: map[string]interface{}{"version": "1.2.0"}}}, Built{})
	require.Equal(t, map[string]string{"version": "1.2.0"}, st[0].Observed)
}

func plumbingHash(s string) plumbing.Hash { return plumbing.NewHash(s) }

func TestScopeNamesEveryTriggerAndWhatItFound(t *testing.T) {
	a := &v1beta1.Application{}
	a.Spec.Triggers = []v1beta1.ApplicationTrigger{{Name: "chart"}, {Name: "repo"}}
	a.Status.Triggers = []common.ApplicationTriggerStatus{{Name: "chart", Observed: map[string]string{"version": "1.1.0"}}}
	require.Equal(t, map[string]interface{}{
		"chart": map[string]interface{}{"version": "1.1.0"},
		"repo":  nil,
	}, Scope(a))
}

func TestValidateReads(t *testing.T) {
	comp := func(props string) common.ApplicationComponent {
		return common.ApplicationComponent{Name: "api", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(props)}}
	}
	a := &v1beta1.Application{}
	a.Spec.Triggers = []v1beta1.ApplicationTrigger{
		{Name: "chart", Source: v1beta1.ApplicationTriggerSource{Type: SourceTypeHelmRepository}},
		{Name: "new-image", Source: v1beta1.ApplicationTriggerSource{Type: SourceTypeOCI}},
		{Name: "rotate", Source: v1beta1.ApplicationTriggerSource{Type: "resource"}},
	}
	for name, tc := range map[string]struct{ props, want string }{
		"a chart version":        {`{"v":"$(triggers.chart.version)"}`, ""},
		"a hyphenated name":      {`{"v":"api:$(triggers[\"new-image\"].tag)"}`, ""},
		"no such trigger":        {`{"v":"$(triggers.charts.version)"}`, `no trigger named "charts"`},
		"a field it never sets":  {`{"v":"$(triggers.chart.commit)"}`, "records chart, version"},
		"a source with no value": {`{"v":"$(triggers.rotate.version)"}`, "records nothing to read"},
		"the trigger itself":     {`{"v":"$(string(triggers.chart))"}`, "read a field of one trigger"},
	} {
		t.Run(name, func(t *testing.T) {
			a.Spec.Components = []common.ApplicationComponent{comp(tc.props)}
			errs := ValidateReads(a, sources.RootReads)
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
	for _, e := range ValidateReads(a, sources.RootReads) {
		at = append(at, e.Field)
	}
	require.Equal(t, []string{"spec.components[0]", "spec.sources[0]", "spec.policies[0]", "spec.workflow.steps[0]"}, at)
}
