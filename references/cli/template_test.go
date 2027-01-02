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
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func templateFolder(t *testing.T, metadata, cue string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"metadata.yaml": metadata, "template.cue": cue} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0600))
	}
	return dir
}

const webTemplate = `output: components: [{name: "web", type: "webservice"}]`

func TestLintTemplate(t *testing.T) {
	var warn bytes.Buffer
	const listed = "\nrequires: {definitions: [{kind: component, name: webservice}]}"
	tpl, err := lintTemplate(templateFolder(t, "name: web\nversion: 1.0.0"+listed, webTemplate), &warn)
	require.NoError(t, err)
	require.Equal(t, "vela-system", tpl.Namespace)
	require.Contains(t, warn.String(), "any version of component webservice")
	require.Contains(t, warn.String(), "README.md")

	for name, c := range map[string]struct{ metadata, want string }{
		"a definition not listed":  {"name: web\nversion: 1.0.0", "requires.definitions does not list"},
		"no version":               {"name: web" + listed, "not a semantic version"},
		"a bad name":               {"name: My Web\nversion: 1.0.0" + listed, "name"},
		"a bad range":              {"name: web\nversion: 1.0.0\nrequires: {vela: newest}", "not a range"},
		"a filter, not built yet":  {"name: web\nversion: 1.0.0\ntenants: {matchAttributes: {tier: [x]}}" + listed, "tenants"},
		"instances, not built yet": {"name: web\nversion: 1.0.0\ninstances: OnePerTenant" + listed, "instances"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := lintTemplate(templateFolder(t, c.metadata, webTemplate), &warn)
			require.ErrorContains(t, err, c.want)
		})
	}
}

func TestLintTemplateRefusesAPassword(t *testing.T) {
	const metadata = "name: web\nversion: 1.0.0\nrequires: {definitions: [{kind: component, name: webservice}]}"
	lint := func(parameter string) error {
		_, err := lintTemplate(templateFolder(t, metadata, "parameter: {\n"+parameter+"\n}\n"+webTemplate), &bytes.Buffer{})
		return err
	}
	for name, c := range map[string]struct{ parameter, path string }{
		"its own": {"// +ui:type=Password\ntoken: string", "token"},
		"nested":  {"db: {\n// +ui:type=Password\nlogin: string\n}", "db.login"},
		"in list": {"users: [...{\n// +ui:type=Password\nlogin: string\n}]", "users.login"},
	} {
		t.Run(name, func(t *testing.T) {
			err := lint(c.parameter)
			require.ErrorContains(t, err, "parameter "+c.path+" takes a password")
			require.ErrorContains(t, err, "+ui:optionsFrom=configs:")
		})
	}
	require.NoError(t, lint("// +ui:optionsFrom=configs:db-login\nlogin: string"))
}

func TestPublishTemplateSaysWhyNot(t *testing.T) {
	tpl := &v1alpha1.ApplicationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "vela-system",
		Annotations: map[string]string{v1alpha1.AnnotationTemplateVersion: "1.0.0"}}, Spec: v1alpha1.ApplicationTemplateSpec{Files: map[string]string{"template.cue": webTemplate}}}
	refused := tpl.DeepCopy()
	meta.SetStatusCondition(&refused.Status.Conditions, metav1.Condition{Type: "Published", Status: metav1.ConditionFalse, Reason: "RequirementsNotMet", Message: "needs addon redis"})
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(refused).WithStatusSubresource(refused).Build()
	started := time.Now()
	_, err := publishTemplate(context.Background(), c, tpl, time.Minute)
	require.ErrorContains(t, err, "needs addon redis")
	require.Less(t, time.Since(started), 10*time.Second, "an answer is not waited out")

	_, err = publishTemplate(context.Background(), fake.NewClientBuilder().WithScheme(common.Scheme).Build(), tpl, time.Second)
	require.ErrorContains(t, err, "feature gate")

	rev := &v1alpha1.ApplicationTemplateRevision{ObjectMeta: metav1.ObjectMeta{Name: "web-v1.0.0", Namespace: "vela-system"},
		Spec: v1alpha1.ApplicationTemplateRevisionSpec{Version: "1.0.0", Hash: tenancy.SpecHash(tpl.Spec)}}
	c = fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(client.Object(rev)).Build()
	_, err = publishTemplate(context.Background(), c, tpl, time.Second)
	require.NoError(t, err, "published already")
	changed := tpl.DeepCopy()
	changed.Spec.Title = "Web"
	_, err = publishTemplate(context.Background(), c, changed, time.Second)
	require.ErrorContains(t, err, "needs a new version")
}
