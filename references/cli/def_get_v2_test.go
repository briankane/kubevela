/*
Copyright 2021 The KubeVela Authors.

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
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// vela def get reads a Definitions 2.0 Definition, its revisions, and the
// Definition one of them holds.
func TestDefGetReadsV2Definitions(t *testing.T) {
	c := initArgs()
	cli, err := c.GetClient()
	require.NoError(t, err)
	ctx := context.Background()
	live := &v2alpha1.Definition{
		TypeMeta:   metav1.TypeMeta{APIVersion: v2alpha1.SchemeGroupVersion.String(), Kind: v2alpha1.DefinitionKind},
		ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "v2-web"},
		Spec: v2alpha1.DefinitionSpec{Role: "#Component", Name: "v2-web", Body: "now",
			Header: &runtime.RawExtension{Raw: []byte(`{"type":"component"}`)}},
	}
	require.NoError(t, cli.Create(ctx, live))
	for n, body := range map[int64]string{1: "then", 2: "now"} {
		held := live.DeepCopy()
		held.Spec.Body = body
		require.NoError(t, cli.Create(ctx, &v1beta1.DefinitionRevision{
			ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: fmt.Sprintf("v2-web-v%d", n), Labels: map[string]string{oam.LabelV2DefinitionName: "v2-web"}},
			Spec:       v1beta1.DefinitionRevisionSpec{Revision: n, RevisionHash: fmt.Sprintf("h%d", n), DefinitionType: common.DefinitionV2Type, Definition: held},
		}))
	}
	get := func(args ...string) (string, error) {
		cmd := NewDefinitionGetCommand(c)
		initCommand(cmd)
		out := &bytes.Buffer{}
		cmd.SetOut(out)
		cmd.SetArgs(append(args, "-n", "vela-system"))
		err := cmd.Execute()
		return out.String(), err
	}

	out, err := get("v2-web")
	require.NoError(t, err)
	require.Contains(t, out, "kind: Definition")
	require.Contains(t, out, "body: now")

	out, err = get("v2-web", "--revisions")
	require.NoError(t, err)
	require.Regexp(t, `v2-web\s+1\s+Definition\s+h1`, out)
	require.Regexp(t, `v2-web\s+2\s+Definition\s+h2`, out)

	out, err = get("v2-web", "--revisions", "--type", "trait")
	require.NoError(t, err)
	require.NotContains(t, out, "Definition", "a component is no trait")
	out, err = get("v2-web", "--revisions", "--type", "component")
	require.NoError(t, err)
	require.Contains(t, out, "h1")

	out, err = get("v2-web", "--revision", "1")
	require.NoError(t, err)
	require.Contains(t, out, "body: then")
}
