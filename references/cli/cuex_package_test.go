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
	"errors"
	"encoding/json"
	"strings"
	"testing"

	cuexv1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/describe"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

const testNamingCUE = `package naming

// DNSLabel makes a name safe as a DNS label.
#DNSLabel: {
	#do:       "dns-label"
	#provider: "naming"
	$params: {
		name: string
		max?: int
	}
	$returns: {label: string}
}

#Rule: {pattern: string}
`

func testPackage(ns, name, path string) *cuexv1alpha1.Package {
	return &cuexv1alpha1.Package{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
		Spec: cuexv1alpha1.PackageSpec{
			Path:      path,
			Provider:  &cuexv1alpha1.Provider{Protocol: cuexv1alpha1.ProtocolHTTP, Endpoint: "https://naming", Header: map[string]string{"Authorization": "x"}},
			Templates: map[string]string{"naming.cue": testNamingCUE},
		},
	}
}

func runPackageCommand(t *testing.T, objs []client.Object, args ...string) (string, error) {
	t.Helper()
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).Build()
	cmd := NewCueXPackageCommand(velacmd.NewTestFactory(&rest.Config{}, c), false)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestPackageList(t *testing.T) {
	objs := []client.Object{testPackage("team-a", "naming", "acme.com/naming"), testPackage("team-b", "naming", "acme.com/naming")}
	out, err := runPackageCommand(t, objs, "list")
	require.NoError(t, err)
	assert.Contains(t, out, "team-a/naming")
	assert.Contains(t, out, "http https://naming")
	assert.Contains(t, out, "vela/kube")
	assert.NotContains(t, out, "Authorization: x")

	out, err = runPackageCommand(t, objs, "ls", "-n", "team-b", "--builtin=false", "-o", "json")
	require.NoError(t, err)
	var got []describe.Summary
	require.NoError(t, json.Unmarshal([]byte(out), &got), out)
	require.Len(t, got, 1)
	assert.Equal(t, "team-b", got[0].Namespace)
	assert.Equal(t, 1, got[0].Functions)
	assert.Equal(t, []string{"Authorization"}, got[0].Provider.Headers, "header names, never their values")

	_, err = runPackageCommand(t, objs, "list", "-n", "team-a", "-A")
	assert.Equal(t, ui.CodeUsage, ui.ExitCode(err))
	_, err = runPackageCommand(t, objs, "list", "-o", "xml")
	assert.Equal(t, ui.CodeUsage, ui.ExitCode(err))
}

func TestPackageShow(t *testing.T) {
	objs := []client.Object{testPackage("team-a", "naming", "acme.com/naming"), testPackage("vela-system", "other", "ext/other")}

	out, err := runPackageCommand(t, objs, "show", "acme.com/naming")
	require.NoError(t, err)
	assert.Contains(t, out, "acme.com/naming  (team-a/naming)")
	assert.Contains(t, out, "#DNSLabel  name: string, max?: int -> label: string")
	assert.Contains(t, out, "DNSLabel makes a name safe as a DNS label.")
	assert.Contains(t, out, "naming.#DNSLabel & {")
	assert.Contains(t, out, "#Rule  pattern: string")
	assert.Contains(t, out, "naming.cue (")
	assert.NotContains(t, out, "#provider:", "files only with --files")

	out, err = runPackageCommand(t, objs, "show", "vela-system/other", "--files")
	require.NoError(t, err)
	assert.Contains(t, out, "ext/other  (vela-system/other)", "found by namespace and name")
	assert.Contains(t, out, `#provider: "naming"`)

	out, err = runPackageCommand(t, objs, "show", "acme.com/naming", "-o", "json")
	require.NoError(t, err)
	var d describe.Detail
	require.NoError(t, json.Unmarshal([]byte(out), &d))
	assert.Equal(t, "naming", d.PackageName)
	assert.Empty(t, d.FileList, "files only with --files")

	_, err = runPackageCommand(t, objs, "show")
	assert.ErrorContains(t, err, "a package is required", "nobody to ask in a test")
	assert.Equal(t, ui.CodeUsage, ui.ExitCode(err))
	_, err = runPackageCommand(t, objs, "show", "nope/nope")
	assert.ErrorContains(t, err, "no package")
	assert.Equal(t, ui.CodeFailed, ui.ExitCode(err))
	_, err = runPackageCommand(t, objs, "show", "acme.com/naming", "-o", "cue")
	assert.Equal(t, ui.CodeUsage, ui.ExitCode(err))
}

// A path more than one package has is refused, naming each; --compiler picks a built-in's variant.
func TestPackageShowAmbiguous(t *testing.T) {
	objs := []client.Object{testPackage("team-a", "naming", "acme.com/naming"), testPackage("team-b", "naming", "acme.com/naming")}
	_, err := runPackageCommand(t, objs, "show", "acme.com/naming")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "vela cuex package show team-a/naming")
	assert.Contains(t, err.Error(), "vela cuex package show team-b/naming")
	assert.Equal(t, ui.CodeUsage, ui.ExitCode(err))

	_, err = runPackageCommand(t, nil, "show", "vela/kube")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "vela/kube --compiler workflow")

	out, err := runPackageCommand(t, nil, "show", "vela/kube", "--compiler", "workflow")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(out, "vela/kube  (built in)"), out)
	assert.Contains(t, out, "Runs on  workflow steps")

	_, err = runPackageCommand(t, nil, "show", "vela/kube", "--compiler", "steps")
	assert.ErrorContains(t, err, "unknown compiler")
}

// A built-in package shows with no cluster to read; a Package resource does not.
func TestPackageShowOffline(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithInterceptorFuncs(interceptor.Funcs{
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return errors.New("connection refused")
		},
	}).Build()
	cmd := NewCueXPackageCommand(velacmd.NewTestFactory(&rest.Config{}, c), false)
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"show", "vela/helm"})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "vela/helm  (built in)")
	assert.Contains(t, errOut.String(), "Showing the built-in package only")

	cmd.SetArgs([]string{"show", "acme.com/naming"})
	assert.ErrorContains(t, cmd.Execute(), "connection refused")
}

// With somebody to ask, show with no package picks one and says how to show it again.
func TestPackageShowPicks(t *testing.T) {
	packageUI = func(cmd *cobra.Command) *ui.UI {
		return ui.Answering(util.IOStreams{In: cmd.InOrStdin(), Out: cmd.OutOrStdout(), ErrOut: cmd.ErrOrStderr()})
	}
	defer func() { packageUI = commandUI }()
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(testPackage("team-a", "naming", "acme.com/naming")).Build()
	cmd := NewCueXPackageCommand(velacmd.NewTestFactory(&rest.Config{}, c), false)
	var out, errOut bytes.Buffer
	cmd.SetIn(strings.NewReader("1\n"))
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"show"})
	require.NoError(t, cmd.Execute(), errOut.String())
	assert.Contains(t, out.String(), "acme.com/naming  (team-a/naming)")
	assert.Contains(t, errOut.String(), "vela cuex package show team-a/naming")
}
