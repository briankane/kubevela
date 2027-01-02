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

package apptemplate

import (
	"context"
	"errors"
	"strings"
	"testing"

	triggerv1alpha1 "github.com/kubevela/kube-trigger/api/core/v1alpha1"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

const home = "vela-system"

func redis(version string) *v1alpha1.ApplicationTemplate {
	return &v1alpha1.ApplicationTemplate{
		ObjectMeta: metav1.ObjectMeta{Name: "redis", Namespace: home, Annotations: map[string]string{v1alpha1.AnnotationTemplateVersion: version}},
		Spec: v1alpha1.ApplicationTemplateSpec{
			Requires: v1alpha1.TemplateRequires{
				Addons:      []v1alpha1.RequiredAddon{{Name: "redis-operator", Version: ">=2.0"}},
				Definitions: []v1alpha1.RequiredDefinition{{Kind: v1alpha1.DefinitionKindComponent, Name: "redis-cluster", Version: ">=1.2 <2"}},
			},
			Files: map[string]string{"template.cue": `output: components: [{name: "redis", type: "redis-cluster"}]`},
		},
	}
}

func addon(version string) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "addon-redis-operator", Namespace: home, Labels: map[string]string{oam.LabelAddonVersion: version}}}
}

// definition is redis-cluster at a revision whose own version is version.
func definition(version string) []client.Object {
	spec, name := v1beta1.ComponentDefinitionSpec{Version: version}, "redis-cluster-v7"
	if version != "" {
		name = "redis-cluster-v" + version
	}
	def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: "redis-cluster", Namespace: home}, Spec: spec,
		Status: v1beta1.ComponentDefinitionStatus{LatestRevision: &common.Revision{Name: name, Revision: 7}}}
	rev := &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: home}, Spec: v1beta1.DefinitionRevisionSpec{
		DefinitionType: common.ComponentType, ComponentDefinition: v1beta1.ComponentDefinition{ObjectMeta: def.ObjectMeta, Spec: spec}}}
	return []client.Object{def, rev}
}

type hub struct {
	*testing.T
	client.Client
	pub *Publisher
}

func newHub(t *testing.T, objects ...client.Object) hub {
	c := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(objects...).WithStatusSubresource(&v1alpha1.ApplicationTemplate{}).Build()
	return hub{t, c, &Publisher{Client: c, Check: func(context.Context, client.Client, *v1beta1.Application) error { return nil }}}
}

// published reconciles the redis template and returns its status.
func (h hub) published() (metav1.Condition, string, reconcile.Result) {
	h.Helper()
	res, err := h.pub.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Namespace: home, Name: "redis"}})
	require.NoError(h, err)
	got := &v1alpha1.ApplicationTemplate{}
	require.NoError(h, h.Get(context.Background(), client.ObjectKey{Namespace: home, Name: "redis"}, got))
	cond := meta.FindStatusCondition(got.Status.Conditions, "Published")
	require.NotNil(h, cond)
	return *cond, got.Status.LatestRevision, res
}

func (h hub) change(f func(*v1alpha1.ApplicationTemplate)) {
	h.Helper()
	got := &v1alpha1.ApplicationTemplate{}
	require.NoError(h, h.Get(context.Background(), client.ObjectKey{Namespace: home, Name: "redis"}, got))
	f(got)
	require.NoError(h, h.Update(context.Background(), got))
}

func (h hub) revision(name string) *v1alpha1.ApplicationTemplateRevision {
	h.Helper()
	rev := &v1alpha1.ApplicationTemplateRevision{}
	require.NoError(h, h.Get(context.Background(), client.ObjectKey{Namespace: home, Name: name}, rev))
	return rev
}

func TestPublish(t *testing.T) {
	h := newHub(t, append(definition("1.4.0"), redis("1.2.0"), addon("2.1.0"))...)
	var checked *v1beta1.Application
	h.pub.Check = func(_ context.Context, _ client.Client, app *v1beta1.Application) error { checked = app; return nil }
	cond, latest, _ := h.published()
	require.Equal(t, ReasonPublished, cond.Reason, cond.Message)
	require.Equal(t, "redis-v1.2.0", latest)
	require.Equal(t, []v1alpha1.PinnedDefinition{{Kind: "component", Name: "redis-cluster", Type: "redis-cluster@v1.4.0", Version: "1.4.0"}},
		h.revision("redis-v1.2.0").Spec.Definitions)
	require.Equal(t, "redis-cluster@v1.4.0", checked.Spec.Components[0].Type, "checked with what is pinned")

	h.change(func(tpl *v1alpha1.ApplicationTemplate) { tpl.Spec.Files["README.md"] = "changed" })
	cond, latest, _ = h.published()
	require.Equal(t, ReasonChanged, cond.Reason)
	require.Equal(t, "redis-v1.2.0", latest, "what is published stays")
	require.NotContains(t, h.revision("redis-v1.2.0").Spec.Template.Files, "README.md")

	h.change(func(tpl *v1alpha1.ApplicationTemplate) {
		tpl.Annotations[v1alpha1.AnnotationTemplateVersion] = "1.10.0"
	})
	_, latest, _ = h.published()
	require.Equal(t, "redis-v1.10.0", latest)
	h.change(func(tpl *v1alpha1.ApplicationTemplate) { tpl.Annotations[v1alpha1.AnnotationTemplateVersion] = "1.2.1" })
	cond, latest, _ = h.published()
	require.Equal(t, ReasonPublished, cond.Reason)
	require.Equal(t, "redis-v1.10.0", latest, "a fix to an older line is not the newest")
}

// scheduled is a template whose one trigger runs action on schedule.
func scheduled(schedule, action string) *v1alpha1.ApplicationTemplate {
	t := redis("1.2.0")
	t.Spec.Requires = v1alpha1.TemplateRequires{Definitions: append(t.Spec.Requires.Definitions,
		v1alpha1.RequiredDefinition{Kind: v1alpha1.DefinitionKindAction, Name: action})}
	t.Spec.Files["triggers.cue"] = `output: triggers: [{name: "t", source: {type: "cronjob", properties: schedule: "` + schedule + `"}, action: {type: "` + action + `", properties: {step: "a"}}}]`
	return t
}

func action(name, template string) *triggerv1alpha1.ActionDefinition {
	return &triggerv1alpha1.ActionDefinition{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: home},
		Spec: triggerv1alpha1.ActionDefinitionSpec{Templates: map[string]string{"main.cue": template}}}
}

func TestPublishChecksTriggers(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTriggers, true)
	// The template's components are for the other tests: this checks its triggers alone.
	triggers := func(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
		return checkTriggers(ctx, cli, app)
	}
	for name, c := range map[string]struct {
		schedule, action, installed, takes string
		reason, want                       string
	}{
		"fits":                           {"0 2 * * *", "notify", "notify", `parameter: step: string`, ReasonPublished, ""},
		"needs a publishVersion":         {"0 2 * * *", "update-revision", "update-revision", `parameter: step: string`, ReasonPublished, ""},
		"known only where it is":         {"$(source.when.at)", "notify", "notify", `parameter: step: string`, ReasonPublished, ""},
		"a schedule that is none":        {"whenever", "notify", "notify", `parameter: step: string`, ReasonDoesNotFit, "schedule: expected exactly 5 fields"},
		"properties the action refuses":  {"0 2 * * *", "notify", "notify", `parameter: step: int`, ReasonDoesNotFit, "spec.triggers[0].action.properties"},
		"an action that is not here yet": {"0 2 * * *", "notify", "other", ``, ReasonRequires, "no ActionDefinition notify"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHub(t, append(definition("1.4.0"), scheduled(c.schedule, c.action), action(c.installed, c.takes))...)
			h.pub.Check = triggers
			cond, _, _ := h.published()
			require.Equal(t, c.reason, cond.Reason, cond.Message)
			require.Contains(t, cond.Message, c.want)
		})
	}
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTriggers, false)
	cond, _, _ := newHub(t, append(definition("1.4.0"), scheduled("0 2 * * *", "notify"), action("notify", ""))...).published()
	require.Equal(t, ReasonRequires, cond.Reason)
	require.Contains(t, cond.Message, "triggers are off on this hub")
}

// Everything that is missing is said at once, and the template is published when it arrives.
func TestPublishWaitsForWhatItRequires(t *testing.T) {
	h := newHub(t, redis("1.2.0"))
	cond, latest, res := h.published()
	require.Equal(t, ReasonRequires, cond.Reason)
	require.Contains(t, cond.Message, "addon redis-operator >=2.0, which is not enabled")
	require.Contains(t, cond.Message, "component redis-cluster >=1.2 <2, which is not on this hub")
	require.Empty(t, latest)
	require.Equal(t, retry, res.RequeueAfter)

	for _, o := range append(definition("1.4.0"), addon("2.1.0")) {
		require.NoError(t, h.Create(context.Background(), o))
	}
	cond, _, _ = h.published()
	require.Equal(t, ReasonPublished, cond.Reason, cond.Message)
}

func TestPublishRefusesVersionsOutOfRange(t *testing.T) {
	for name, c := range map[string]struct{ addon, definition, want string }{
		"an older addon":               {"1.9.0", "1.4.0", "and 1.9.0 is enabled"},
		"a newer definition":           {"2.1.0", "2.0.0", "and 2.0.0 is here"},
		"a definition with no version": {"2.1.0", "", "has no version"},
	} {
		t.Run(name, func(t *testing.T) {
			cond, _, _ := newHub(t, append(definition(c.definition), redis("1.2.0"), addon(c.addon))...).published()
			require.Equal(t, ReasonRequires, cond.Reason)
			require.Contains(t, cond.Message, c.want)
		})
	}
}

func TestPublishRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*v1alpha1.ApplicationTemplate)
		reason string
	}{
		"a draft":           {func(tpl *v1alpha1.ApplicationTemplate) { tpl.Annotations = nil }, ReasonDraft},
		"half a version":    {func(tpl *v1alpha1.ApplicationTemplate) { tpl.Annotations[v1alpha1.AnnotationTemplateVersion] = "1.2" }, ReasonBadVersion},
		"a revision's name": {func(tpl *v1alpha1.ApplicationTemplate) { tpl.Spec.Requires.Definitions[0].Name = "redis-cluster@v7" }, ReasonInvalid},
		"broken CUE":        {func(tpl *v1alpha1.ApplicationTemplate) { tpl.Spec.Files["template.cue"] = "output: {" }, ReasonInvalid},
		"a password": {func(tpl *v1alpha1.ApplicationTemplate) {
			tpl.Spec.Files["parameter.cue"] = "parameter: {\n// +ui:type=Password\nlogin: string\n}"
		}, ReasonInvalid},
		"over the size a folder may be": {func(tpl *v1alpha1.ApplicationTemplate) { tpl.Spec.Files["README.md"] = strings.Repeat("a", 1<<20) }, ReasonInvalid},
		"an icon that is no URL":        {func(tpl *v1alpha1.ApplicationTemplate) { tpl.Spec.Icon = "javascript:alert(1)" }, ReasonInvalid},
		"a password, and nothing it requires": {func(tpl *v1alpha1.ApplicationTemplate) {
			tpl.Spec.Requires.Addons[0].Version = ">=9"
			tpl.Spec.Files["parameter.cue"] = "parameter: {\n// +ui:type=Password\nlogin: string\n}"
		}, ReasonInvalid},
	} {
		t.Run(name, func(t *testing.T) {
			tpl := redis("1.2.0")
			c.change(tpl)
			cond, latest, _ := newHub(t, append(definition("1.4.0"), tpl, addon("2.1.0"))...).published()
			require.Equal(t, c.reason, cond.Reason, cond.Message)
			require.Empty(t, latest)
		})
	}
	h := newHub(t, append(definition("1.4.0"), redis("1.2.0"), addon("2.1.0"))...)
	h.pub.Check = func(context.Context, client.Client, *v1beta1.Application) error {
		return errors.New("memory: conflicting values")
	}
	cond, _, res := h.published()
	require.Equal(t, ReasonDoesNotFit, cond.Reason, "in range, and still not a fit")
	require.Equal(t, retry, res.RequeueAfter, "the definition may be put right")
	require.Contains(t, cond.Message, "conflicting values")
}

func TestTheLatestIsARelease(t *testing.T) {
	h := newHub(t, append(definition("1.4.0"), redis("1.0.0-beta.1"), addon("2.1.0"))...)
	_, latest, _ := h.published()
	require.Equal(t, "redis-v1.0.0-beta.1", latest, "where there is no release")
	for _, c := range []struct{ version, latest string }{{"1.0.0", "redis-v1.0.0"}, {"1.1.0-beta.1", "redis-v1.0.0"}, {"1.1.0", "redis-v1.1.0"}} {
		h.change(func(tpl *v1alpha1.ApplicationTemplate) {
			tpl.Annotations[v1alpha1.AnnotationTemplateVersion] = c.version
		})
		_, latest, _ = h.published()
		require.Equal(t, c.latest, latest, c.version)
	}
}

// a-v1.0.0 at 2.0.0 and a at 1.0.0-v2.0.0 would have the same revision name.
func TestPublishLeavesAnothersRevision(t *testing.T) {
	tpl := redis("1.0.0-v2.0.0")
	other := &v1alpha1.ApplicationTemplateRevision{ObjectMeta: metav1.ObjectMeta{Name: "redis-v1.0.0-v2.0.0", Namespace: home, Labels: map[string]string{oam.LabelTemplateName: "redis-v1.0.0"}}}
	cond, latest, _ := newHub(t, append(definition("1.4.0"), tpl, addon("2.1.0"), other)...).published()
	require.Equal(t, ReasonChanged, cond.Reason)
	require.Empty(t, latest)
}

func TestPublishWithNothingToRender(t *testing.T) {
	tpl := redis("1.2.0")
	tpl.Spec.Files["parameter.cue"] = "parameter: owner: string"
	cond, _, _ := newHub(t, append(definition("1.4.0"), tpl, addon("2.1.0"))...).published()
	require.Equal(t, ReasonPublished, cond.Reason, cond.Message)
	require.Contains(t, cond.Message, "must be set")
}

// A definition with no version of its own is pinned by the number of its revision.
func TestPublishPinsByNumberWithoutAVersion(t *testing.T) {
	tpl := redis("1.2.0")
	tpl.Spec.Requires.Definitions[0].Version = ""
	h := newHub(t, append(definition(""), tpl, addon("2.1.0"))...)
	cond, _, _ := h.published()
	require.Equal(t, ReasonPublished, cond.Reason, cond.Message)
	require.Equal(t, "redis-cluster@v7", h.revision("redis-v1.2.0").Spec.Definitions[0].Type)
}
