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
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

func revisionCommands(c common.Args, order string, streams cmdutil.IOStreams) *cobra.Command {
	cmd := RevisionCommandGroup(c, order)
	cmd.SetIn(streams.In)
	cmd.SetOut(streams.Out)
	cmd.SetErr(streams.ErrOut)
	return cmd
}

func TestWhatDiffersBetweenRevisions(t *testing.T) {
	h := editHub(t, nil)
	add := func(name, version, code, spec string) {
		rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: name, Labels: map[string]string{oam.LabelAppName: "shop"}, Annotations: map[string]string{}}}
		if version != "" {
			oam.SetPublishVersion(rev, version)
		}
		require.NoError(t, yaml.Unmarshal([]byte(spec), &rev.Spec.Application.Spec))
		rev.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{"webservice": {ObjectMeta: metav1.ObjectMeta{Name: "webservice", ResourceVersion: name},
			Spec: v1beta1.ComponentDefinitionSpec{Schematic: &apicommon.Schematic{CUE: &apicommon.CUE{Template: code}}}}}
		require.NoError(t, h.Client.Create(context.Background(), rev))
	}
	add("shop-v9", "", "one", `components: [{name: api, type: webservice, properties: {image: "api:0", token: hunter1, env: [{name: DB_PASSWORD, value: old-pw}, {name: LOG, value: info}]}}]`)
	add("shop-v10", "1.2.0", "one", `components: [{name: api, type: webservice, properties: {image: "api:1", token: hunter2, env: [{name: DB_PASSWORD, value: new-pw}, {name: LOG, value: debug}]}}]`)
	add("shop-v11", "", "two", `components: [{name: api, type: webservice, properties: {image: "api:1"}}, {name: web, type: webservice}]`)
	diff := func(args ...string) (string, string, error) {
		return asScript(t, h.rolloutHub, revisionCommands, "", append([]string{"diff", "-n", "prod"}, args...)...)
	}

	out, said, err := diff("shop")
	require.NoError(t, err)
	require.Contains(t, said, "From shop-v10 (1.2.0) to shop-v11")
	require.Regexp(t, `components\s+web\s+added`, out)
	require.Regexp(t, `definitions\s+component webservice\s+changed`, out)

	out, _, err = diff("shop", "v9", "1.2.0")
	require.NoError(t, err)
	require.Contains(t, out, "properties.image")
	require.NotContains(t, out, "api:0")
	require.NotContains(t, out, "definitions", "only its metadata differs")

	for _, format := range []string{"table", "json", "yaml"} {
		out, said, err = diff("shop", "9", "shop-v10", "--values", "-o", format)
		require.NoError(t, err)
		require.Contains(t, out, "api:0")
		require.Contains(t, out, "properties.token", "that it changed is said")
		require.Contains(t, out, "(hidden)")
		for _, secret := range []string{"hunter", "old-pw", "new-pw", "#"} {
			require.NotContains(t, out+said, secret)
		}
		require.Contains(t, out, "debug")
	}

	out, said, err = diff("shop", "v11")
	require.NoError(t, err)
	require.Contains(t, said, "to the application as it is now")
	require.Regexp(t, `components\s+db\s+added`, out)
	out, said, err = diff("shop", "v9", "v9")
	require.NoError(t, err)
	require.Empty(t, out)
	require.Contains(t, said, "Nothing differs")
	out, _, err = diff("shop", "v9", "v9", "-o", "json")
	require.NoError(t, err)
	require.JSONEq(t, "[]", out)

	// One that goes back to what it was runs that revision again.
	app := &v1beta1.Application{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "prod", Name: "shop"}, app))
	app.Status.LatestRevision = &apicommon.Revision{Name: "shop-v9", Revision: 9}
	require.NoError(t, h.Client.Status().Update(context.Background(), app))
	out, said, err = diff("shop")
	require.NoError(t, err)
	require.Contains(t, said, "From shop-v11 to shop-v9")
	require.Contains(t, said, "shop runs shop-v9 again, an earlier revision")
	require.Regexp(t, `components\s+web\s+removed`, out)

	_, _, err = diff()
	require.Equal(t, ui.ExitCode(err), ui.CodeUsage)
	_, _, err = diff("shop", "v3")
	require.ErrorContains(t, err, "no revision v3")
	_, _, err = diff("nothing")
	require.ErrorContains(t, err, "has no revisions")
	require.NoError(t, h.Client.Delete(context.Background(), app))
	_, _, err = diff("shop", "v9")
	require.ErrorContains(t, err, "give two of its revisions")
}
