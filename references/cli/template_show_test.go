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
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	corecommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func publishedTemplate(name, version, description string) client.Object {
	return &v1alpha1.ApplicationTemplateRevision{
		ObjectMeta: metav1.ObjectMeta{Name: name + "-v" + version, Namespace: "vela-system", Labels: map[string]string{oam.LabelTemplateName: name}},
		Spec: v1alpha1.ApplicationTemplateRevisionSpec{Version: version,
			Definitions: []v1alpha1.PinnedDefinition{{Kind: "component", Name: "webservice", Type: "webservice@v3"}},
			Template: v1alpha1.ApplicationTemplateSpec{Description: description, Category: "database",
				Requires: v1alpha1.TemplateRequires{Definitions: []v1alpha1.RequiredDefinition{{Kind: "component", Name: "webservice"}}}, Files: map[string]string{
					"template.cue": "import \"strings\"\n" + `output: components: [{name: strings.ToLower(context.install.name), type: "webservice", properties: size: parameter.size}]`,
					"parameter.cue": `import "strings"
parameter: {
	// +usage=How big it is
	size: *"small" | "large"
	// +usage=Who owns it
	owner: strings.MinRunes(1)
	backup: {
		// +usage=Days to keep one
		days: *7 | int
	}
	users?: [...{name: string}]
}`}}}}
}

func TestHubTemplates(t *testing.T) {
	refused := &v1alpha1.ApplicationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "mysql", Namespace: "vela-system",
		Annotations: map[string]string{v1alpha1.AnnotationTemplateVersion: "1.0.0"}}}
	meta.SetStatusCondition(&refused.Status.Conditions, metav1.Condition{Type: "Published", Status: metav1.ConditionFalse, Reason: "RequirementsNotMet", Message: "needs addon mysql"})
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(refused, publishedTemplate("redis", "1.9.0", "older"),
		publishedTemplate("redis", "1.10.0", "newest"), publishedTemplate("redis", "2.0.0-rc.1", "next")).Build()
	ctx, hub := context.Background(), as(c)

	var out bytes.Buffer
	var said bytes.Buffer
	streams := util.IOStreams{Out: &out, ErrOut: &said}
	list := func(may mayInstall) {
		out.Reset()
		said.Reset()
		require.NoError(t, listHubTemplates(ctx, c, may, templateFilter{}, NewUI(streams), ui.FormatTable))
	}
	list(nil)
	require.Regexp(t, `redis\s+1\.10\.0\s+2\.0\.0-rc\.1, 1\.9\.0\s+database\s+newest`, out.String())
	require.Contains(t, said.String(), "mysql 1.0.0 is not published: needs addon mysql")

	only := func(name string) mayInstall {
		return func(_ context.Context, template string) (bool, error) { return template == name, nil }
	}
	list(only("redis"))
	require.Contains(t, out.String(), "1.10.0")
	require.NotContains(t, said.String(), "mysql", "nor why one it may not install is not published")
	list(only("other"))
	require.Empty(t, out.String())
	require.Equal(t, "The project may install no template on this hub\n", said.String())

	s, err := findTemplate(ctx, hub, "", "redis", "")
	require.NoError(t, err)
	require.Equal(t, "1.10.0", s.version)
	params, err := s.listParameters(ctx)
	require.NoError(t, err)
	require.Equal(t, []templateParameter{
		{"backup", "object", "", ""},
		{"backup.days", "integer", "7", "Days to keep one"},
		{"owner", "string", "(required)", "Who owns it"},
		{"size", "small | large", "small", "How big it is"},
		{"users", "list of object", "", ""},
		{"users[].name", "string", "(required)", ""},
	}, params)
	out.Reset()
	s.print(ctx, streams)
	require.Contains(t, out.String(), "component webservice@v3")

	for ref, want := range map[string]string{"mysql": "needs addon mysql", "nginx": "vela template list"} {
		_, err := findTemplate(ctx, hub, "", ref, "")
		require.ErrorContains(t, err, want)
	}
	_, err = findTemplate(ctx, hub, "", "redis", "3.0.0")
	require.ErrorContains(t, err, "2.0.0-rc.1, 1.10.0, 1.9.0")
}

func TestTemplateShowSaysWhatHasChanged(t *testing.T) {
	rev := publishedTemplate("cache", "1.0.0", "A cache").(*v1alpha1.ApplicationTemplateRevision)
	rev.Spec.Definitions = append(rev.Spec.Definitions, v1alpha1.PinnedDefinition{Kind: "component", Name: "demo/v1alpha1/server", Type: "demo/v1alpha1/server", RevisionHash: "aaa"})
	hub := func(hash string) client.Client {
		def := v1beta1.ComponentDefinition{
			ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "demo-v1alpha1-server",
				Labels:      map[string]string{"definition.oam.dev/crate": "demo", "definition.oam.dev/crate-api-version": "v1alpha1", "definition.oam.dev/name": "server"},
				Annotations: map[string]string{"definition.oam.dev/crate-full-name": "demo-v1alpha1-server"}},
			Spec:   v1beta1.ComponentDefinitionSpec{Crate: "demo", APIVersion: "v1alpha1"},
			Status: v1beta1.ComponentDefinitionStatus{LatestRevision: &corecommon.Revision{Name: "demo-v1alpha1-server-v2", RevisionHash: hash}}}
		return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(rev.DeepCopy(), &def, &v1beta1.DefinitionRevision{
			ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "demo-v1alpha1-server-v2"}, Spec: v1beta1.DefinitionRevisionSpec{ComponentDefinition: def}}).Build()
	}
	out, _, err := runTemplate(t, as(hub("aaa")), "show", "cache")
	require.NoError(t, err)
	require.NotContains(t, out, "Changed on this hub")

	out, _, err = runTemplate(t, as(hub("bbb")), "show", "cache")
	require.NoError(t, err)
	require.Contains(t, out, "Changed on this hub since 1.0.0 was published:\n  component demo/v1alpha1/server\n")

	out, _, err = runTemplate(t, as(hub("bbb")), "show", "cache", "-o", "json")
	require.NoError(t, err)
	var got templateData
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Equal(t, []apptemplate.ChangedDefinition{{Kind: "component", Name: "demo/v1alpha1/server"}}, got.Changed)
}
