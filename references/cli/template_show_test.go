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
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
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
	ctx, hub := context.Background(), func() client.Client { return c }

	var out bytes.Buffer
	streams := util.IOStreams{Out: &out, ErrOut: io.Discard}
	require.NoError(t, listHubTemplates(ctx, c, nil, streams))
	require.Regexp(t, `redis\s+1\.10\.0\s+2\.0\.0-rc\.1, 1\.9\.0\s+database\s+newest`, out.String())
	require.Contains(t, out.String(), "mysql 1.0.0 is not published: needs addon mysql")

	only := func(name string) mayInstall {
		return func(_ context.Context, template string) (bool, error) { return template == name, nil }
	}
	out.Reset()
	require.NoError(t, listHubTemplates(ctx, c, only("redis"), streams))
	require.Contains(t, out.String(), "1.10.0")
	require.NotContains(t, out.String(), "mysql", "nor why one it may not install is not published")
	out.Reset()
	require.NoError(t, listHubTemplates(ctx, c, only("other"), streams))
	require.Equal(t, "The project may install no template on this hub\n", out.String())

	s, err := findTemplate(ctx, hub, "redis", "")
	require.NoError(t, err)
	require.Equal(t, "1.10.0", s.version)
	params, err := templateParameters(ctx, s.spec.Files)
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
		_, err := findTemplate(ctx, hub, ref, "")
		require.ErrorContains(t, err, want)
	}
	_, err = findTemplate(ctx, hub, "redis", "3.0.0")
	require.ErrorContains(t, err, "2.0.0-rc.1, 1.10.0, 1.9.0")
}
