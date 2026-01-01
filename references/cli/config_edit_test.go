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
	"context"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

const mailTemplate = `
metadata: {name: "mail", alias: "Mail", scope: "project", sensitive: false}
template: {
	output: {apiVersion: "v1", kind: "Secret", stringData: host: parameter.host}
	parameter: {
		// +usage=Where it is
		host: string
		port: *25 | int
		password?: string
	}
}`

func inSystem(name string) metav1.ObjectMeta {
	return metav1.ObjectMeta{Namespace: "vela-system", Name: name}
}

// configHub has a template mail, and vault, which is the same and sensitive, with a config of each.
func configHub(t *testing.T, more ...client.Object) velacmd.Factory {
	t.Helper()
	objs := []client.Object{}
	for name, sensitive := range map[string]bool{"mail": false, "vault": true} {
		objs = append(objs, &configv1alpha1.ConfigTemplate{ObjectMeta: inSystem(name), Spec: configv1alpha1.ConfigTemplateSpec{
			Template: strings.Replace(mailTemplate, `"mail"`, `"`+name+`"`, 1), Sensitive: sensitive, Scope: "project"}})
	}
	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(configv1alpha1.ConfigGroupVersionKind, meta.RESTScopeNamespace)
	hub := fake.NewClientBuilder().WithScheme(common.Scheme).WithRESTMapper(mapper).WithObjects(append(objs, append(more,
		&configv1alpha1.Config{ObjectMeta: inSystem("post"), Spec: configv1alpha1.ConfigSpec{Alias: "Post",
			TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: "mail"}, Properties: &runtime.RawExtension{Raw: []byte(`{"host":"a","port":26}`)}}},
		&configv1alpha1.Config{ObjectMeta: inSystem("safe"), Spec: configv1alpha1.ConfigSpec{
			TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: "vault"}, PropertiesFrom: &configv1alpha1.PropertiesReference{SecretRef: configv1alpha1.SecretKeySelector{Name: "safe-properties"}}}},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "safe-properties", Annotations: map[string]string{types.AnnotationConfigPropertiesOf: "safe"}},
			Data: map[string][]byte{"properties": []byte(`{"host":"hush-host","password":"hunter2"}`)}},
	)...)...).Build()
	return velacmd.NewDelegateFactory(func() (client.Client, error) { return hub, nil }, func() (*rest.Config, error) { return &rest.Config{}, nil })
}

// configCommands makes the group from f, for the helpers that run a command with common.Args.
func configCommands(f velacmd.Factory) newCommand {
	return func(_ common.Args, order string, streams cmdutil.IOStreams) *cobra.Command {
		return ConfigCommandGroup(f, order, streams)
	}
}

func storedConfig(t *testing.T, f velacmd.Factory, name string) *configv1alpha1.Config {
	t.Helper()
	out := &configv1alpha1.Config{}
	require.NoError(t, f.Client().Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, out))
	return out
}

func storedProperties(t *testing.T, f velacmd.Factory, secret string) string {
	t.Helper()
	out := &corev1.Secret{}
	require.NoError(t, f.Client().Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: secret}, out))
	return string(out.Data["properties"])
}

func TestAConfigIsChangedInAScript(t *testing.T) {
	f := configHub(t)
	script := func(args ...string) (string, string, error) {
		return asScript(t, nilHub(), configCommands(f), "", append([]string{"edit"}, args...)...)
	}
	for _, c := range []struct{ args, says string }{
		{"", "say which config"}, {"post", "say what to change"}, {"post --set host=b", "--yes"},
	} {
		_, _, err := script(strings.Fields(c.args)...)
		require.ErrorContains(t, err, c.says)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), c.args)
	}
	require.JSONEq(t, `{"host":"a","port":26}`, string(storedConfig(t, f, "post").Spec.Properties.Raw))

	agreeing(t)
	_, _, err := script("post", "--set", "port=many")
	require.ErrorContains(t, err, "port must be a number")
	out, said, err := script("post", "--set", "host=07")
	require.NoError(t, err)
	require.Equal(t, "Config post is changed.\n", out)
	require.Contains(t, squeeze(said), "properties.host")
	require.JSONEq(t, `{"host":"07","port":26}`, string(storedConfig(t, f, "post").Spec.Properties.Raw))
	require.Equal(t, "Post", storedConfig(t, f, "post").Spec.Alias)

	_, said, err = script("post", "--set", "host=07")
	require.NoError(t, err)
	require.Contains(t, said, "Nothing to change")
	_, _, err = script("post", "--alias", "", "--description", "Ours")
	require.NoError(t, err)
	require.Empty(t, storedConfig(t, f, "post").Spec.Alias)
	require.Equal(t, "Ours", storedConfig(t, f, "post").Spec.Description)
	_, _, err = script("nothing", "--alias", "x")
	require.ErrorContains(t, err, "there is no config nothing in vela-system")
}

func TestASensitiveConfigsValuesAreNotShown(t *testing.T) {
	f := configHub(t)
	agreeing(t)
	hidden := func(all ...string) {
		t.Helper()
		for _, s := range all {
			require.NotContains(t, s, "hunter2")
			require.NotContains(t, s, "hush-host")
		}
	}
	out, said, err := asScript(t, nilHub(), configCommands(f), "", "edit", "safe", "--set", "port=99", "--alias", "Safe")
	require.NoError(t, err)
	hidden(out, said)
	require.JSONEq(t, `{"host":"hush-host","password":"hunter2","port":99}`, storedProperties(t, f, "safe-properties"))
	require.Nil(t, storedConfig(t, f, "safe").Spec.Properties)
	require.Equal(t, "Safe", storedConfig(t, f, "safe").Spec.Alias)

	// The alias alone leaves the Secret be.
	_, _, err = asScript(t, nilHub(), configCommands(f), "", "edit", "safe", "--alias", "Safer")
	require.NoError(t, err)
	require.JSONEq(t, `{"host":"hush-host","password":"hunter2","port":99}`, storedProperties(t, f, "safe-properties"))

	// Host is opened and left empty, which keeps it; then it is changed.
	out, said, err = asPerson(t, nilHub(), configCommands(f), []string{"2", "", "2", "new-host", "1"}, "edit", "safe")
	require.NoError(t, err, said)
	hidden(out, said)
	require.Contains(t, said, "leave empty to keep it")
	require.JSONEq(t, `{"host":"new-host","password":"hunter2","port":99}`, storedProperties(t, f, "safe-properties"))
	require.NotContains(t, said, "--set host=new-host", "the line to do it again does not hold it either")
}

func TestWhatIsNotOursToChange(t *testing.T) {
	theirs := &configv1alpha1.Config{ObjectMeta: inSystem("theirs"), Spec: configv1alpha1.ConfigSpec{
		PropertiesFrom: &configv1alpha1.PropertiesReference{SecretRef: configv1alpha1.SecretKeySelector{Name: "vaulted"}}}}
	old := &corev1.Secret{ObjectMeta: inSystem("old")}
	old.Labels = map[string]string{types.LabelConfigCatalog: types.VelaCoreConfig}
	f := configHub(t, theirs, old)
	agreeing(t)
	_, _, err := asScript(t, nilHub(), configCommands(f), "", "edit", "theirs", "--set", "a=b")
	require.ErrorContains(t, err, "are in the Secret vaulted")
	_, _, err = asScript(t, nilHub(), configCommands(f), "", "edit", "theirs", "--alias", "Theirs")
	require.NoError(t, err)
	_, _, err = asScript(t, nilHub(), configCommands(f), "", "edit", "old", "--alias", "x")
	require.ErrorContains(t, err, "vela config migrate old -n vela-system")
}

func TestAConfigIsMadeWithItsForm(t *testing.T) {
	f := configHub(t)
	_, _, err := asScript(t, nilHub(), configCommands(f), "", "create")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
	_, _, err = asScript(t, nilHub(), configCommands(f), "", "create", "new", "-t", "mail", "--set", "host=a", "port=1")
	require.ErrorContains(t, err, "not both")
	_, _, err = asScript(t, nilHub(), configCommands(f), "", "create", "new", "-t", "mail", "--set", "port=1")
	require.ErrorContains(t, err, "missing host")
	_, _, err = asScript(t, nilHub(), configCommands(f), "", "create", "post", "-t", "mail", "--set", "host=a")
	require.ErrorContains(t, err, "vela config edit post")
	_, _, err = asScript(t, nilHub(), configCommands(f), "", "create", "new", "-t", "mail", "--set", "host=1.10")
	require.NoError(t, err)
	require.JSONEq(t, `{"host":"1.10"}`, string(storedConfig(t, f, "new").Spec.Properties.Raw))
	// Without the form it is still written over.
	_, _, err = asScript(t, nilHub(), configCommands(f), "", "create", "new", "-t", "mail", "host=b")
	require.NoError(t, err)
	require.JSONEq(t, `{"host":"b"}`, string(storedConfig(t, f, "new").Spec.Properties.Raw))

	// The template vault, a name, then host, password and port.
	_, said, err := asPerson(t, nilHub(), configCommands(f), []string{"2", "typed", "h", "", "s3cret", "y"}, "create")
	require.NoError(t, err, said)
	require.Contains(t, said, "--template vela-system/vault")
	require.Contains(t, said, "Create config typed in vela-system?")
	require.Contains(t, storedProperties(t, f, "typed-properties"), "s3cret")
	require.NotContains(t, strings.Join(strings.Split(said, "Create config")[1:], ""), "s3cret")
}

func TestAMemberChangesAConfigWhoseValuesTheyMayNotRead(t *testing.T) {
	f, hub := templatesAsMember(t)
	agreeing(t)
	require.NoError(t, hub.Create(context.Background(), &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "hush"}, Spec: configv1alpha1.ConfigSpec{
		TemplateRef:    &configv1alpha1.ConfigTemplateReference{Name: "db", Namespace: "vela-tenant-payments"},
		PropertiesFrom: &configv1alpha1.PropertiesReference{SecretRef: configv1alpha1.SecretKeySelector{Name: "hush-properties"}}}}))
	_, said, err := asScript(t, nilHub(), configCommands(f), "", "edit", "hush", "-n", "payments-api", "--set", "host=y")
	require.NoError(t, err)
	require.Contains(t, said, "Give every property")
	dc, err := openViews(common.Args{})
	require.NoError(t, err)
	sent, err := dc.Resource(viewsGroupVersion.WithResource("configs")).Namespace("payments-api").Get(context.Background(), "hush", metav1.GetOptions{})
	require.NoError(t, err)
	host, _, _ := unstructured.NestedString(sent.Object, "spec", "properties", "host")
	require.Equal(t, "y", host)
}

func TestWhatAFormOffers(t *testing.T) {
	env := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "prod-ns", Labels: map[string]string{oam.LabelControlPlaneNamespaceUsage: oam.VelaNamespaceUsageEnv, oam.LabelNamespaceOfEnvName: "prod"}}}
	own := &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "ours"}, Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: "mail"}}}
	f := configHub(t, env, own)
	choices := formChoices(common.Args{}, f.Client(), "shop")
	for from, want := range map[string][]ui.Option{
		"configs:mail":                    {{Value: "ours"}},
		"configs:mail;scope=project":      {{Value: "ours"}},
		"configs:mail,vault;scope=shared": {{Value: "post", Note: "Post"}, {Value: "safe"}},
		"envs":                            {{Value: "prod", Note: "prod-ns"}},
		"clusters":                        {{Value: "local"}},
		"chart:https://a.b/c":             nil,
		"":                                nil,
	} {
		got, err := choices(context.Background(), &uischema.UIParameter{UIType: "Input", Style: &uischema.Style{OptionsFrom: from}})
		require.NoError(t, err, from)
		require.Equal(t, want, got, from)
	}
}

func nilHub() *rolloutHub { return &rolloutHub{as: &rest.Config{}} }
