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
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	common2 "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// `vela def vet -n` gives a save's own answer, and keeps nothing.
func TestVetAsksWhetherADefinitionCouldBeSaved(t *testing.T) {
	name := "vetted"
	file := createLocalTraitAt(name, t.TempDir(), t)
	var refusal error
	var c common2.Args
	c.SetClient(fake.NewClientBuilder().WithScheme(common2.Scheme).WithStatusSubresource(&v1beta1.TraitDefinition{}).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, cli client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			if refusal != nil {
				return refusal
			}
			return cli.Create(ctx, o, opts...)
		},
		Update: func(ctx context.Context, cli client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			if refusal != nil {
				return refusal
			}
			return cli.Update(ctx, o, opts...)
		},
	}).Build())
	cli, err := c.GetClient()
	require.NoError(t, err)
	vet := func(args ...string) (string, error) {
		cmd := NewDefinitionValidateCommand(c)
		initCommand(cmd)
		out := &bytes.Buffer{}
		cmd.SetOut(out)
		cmd.SetArgs(append([]string{file}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	key := client.ObjectKey{Namespace: "shop-web", Name: name}

	refusal = errors.New("project shop/web may not use vela/http.#Do")
	_, err = vet()
	require.NoError(t, err, "without a namespace the cluster is not asked")
	_, err = vet("-n", "shop-web")
	require.ErrorContains(t, err, "TraitDefinition vetted could not be saved in namespace shop-web: project shop/web may not use vela/http.#Do")

	refusal = nil
	said, err := vet("-n", "shop-web")
	require.NoError(t, err)
	require.Contains(t, said, "TraitDefinition vetted could be saved in namespace shop-web.")
	require.Error(t, cli.Get(context.Background(), key, &v1beta1.TraitDefinition{}), "nothing is saved")

	apply := NewDefinitionApplyCommand(c, util.IOStreams{In: os.Stdin, Out: io.Discard, ErrOut: io.Discard})
	initCommand(apply)
	apply.SetArgs([]string{file, "-n", "shop-web"})
	require.NoError(t, apply.Execute())
	_, err = vet("-n", "shop-web")
	require.NoError(t, err)

	stored := &v1beta1.TraitDefinition{}
	require.NoError(t, cli.Get(context.Background(), key, stored))
	stored.Status.SetConditions(condition.Condition{Type: "AccessGranted", Status: "False", Reason: "NotGranted", Message: "project shop/web may not use vela/http.#Do"})
	require.NoError(t, cli.Status().Update(context.Background(), stored))
	_, err = vet("-n", "shop-web")
	require.ErrorContains(t, err, "may not use vela/http.#Do", "one saved before its access went says so")

	refusal = errors.New("refused")
	b, err := os.ReadFile(filepath.Clean(file))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file, bytes.ReplaceAll(b, []byte("replicas: *1"), []byte("replicas: *2")), 0o600))
	_, err = vet("-n", "shop-web")
	require.ErrorContains(t, err, "could not be saved in namespace shop-web: refused")
}
