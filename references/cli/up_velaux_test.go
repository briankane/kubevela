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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	common2 "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/util"
	"github.com/oam-dev/kubevela/pkg/utils/velaux"
)

// upOpts are the flags a case sets; file set means the test's manifest.
type upOpts struct {
	file, revision, publishVersion string
	debug                          bool
}

func TestUpRefusesAnApplicationVelaUXOwns(t *testing.T) {
	const manifest = `
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata:
  name: shop-prod
  namespace: retail
spec:
  components:
  - name: api
    type: webservice
    properties:
      image: changed-by-cli
`
	t.Setenv(velaux.URLEnv, "https://velaux.example.com/")
	run := func(t *testing.T, owned map[string]string, opts upOpts, args ...string) (client.Client, error) {
		cliArgs := initArgs()
		kc, err := cliArgs.GetClient()
		require.NoError(t, err)
		app := &v1beta1.Application{
			ObjectMeta: metav1.ObjectMeta{Name: "shop-prod", Namespace: "retail", Labels: owned,
				Annotations: map[string]string{oam.AnnotationAppName: "shop"}},
			Spec: v1beta1.ApplicationSpec{Components: []common2.ApplicationComponent{{Name: "api", Type: "webservice"}}},
		}
		require.NoError(t, kc.Create(context.TODO(), app))
		file, err := os.CreateTemp(t.TempDir(), "app-*.yaml")
		require.NoError(t, err)
		_, err = file.WriteString(manifest)
		require.NoError(t, err)
		require.NoError(t, file.Close())

		var buf bytes.Buffer
		f := velacmd.NewDelegateFactory(cliArgs.GetClient, cliArgs.GetConfig)
		cmd := NewUpCommand(f, "", cliArgs, util.IOStreams{In: os.Stdin, Out: &buf, ErrOut: &buf})
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		require.NoError(t, cmd.Flags().Set(FlagNamespace, "retail"))
		o := &UpCommandOptions{}
		o.Complete(f, cmd, args)
		o.File, o.RevisionName, o.PublishVersion, o.Debug = opts.file, opts.revision, opts.publishVersion, opts.debug
		if o.File != "" {
			o.File = file.Name()
		}
		if err := o.Validate(); err != nil {
			return kc, err
		}
		// Run, not Execute: the command exits the process on an error.
		return kc, o.Run(f, cmd)
	}
	fromVelaUX := map[string]string{types.LabelSourceOfTruth: types.FromUX}

	t.Run("a file over a VelaUX application", func(t *testing.T) {
		kc, err := run(t, fromVelaUX, upOpts{file: "manifest"})
		var owned *velaux.OwnedError
		require.ErrorAs(t, err, &owned)
		require.Equal(t, "https://velaux.example.com/applications/shop/config", owned.Page)
		got := &v1beta1.Application{}
		require.NoError(t, kc.Get(context.TODO(), client.ObjectKey{Namespace: "retail", Name: "shop-prod"}, got))
		require.Nil(t, got.Spec.Components[0].Properties)
	})
	t.Run("a VelaUX application from before the label", func(t *testing.T) {
		_, err := run(t, nil, upOpts{file: "manifest"})
		require.ErrorAs(t, err, new(*velaux.OwnedError))
	})
	t.Run("a revision rollback", func(t *testing.T) {
		_, err := run(t, fromVelaUX, upOpts{revision: "shop-prod-v1", publishVersion: "v2"}, "shop-prod")
		var owned *velaux.OwnedError
		require.ErrorAs(t, err, &owned)
		require.Equal(t, "https://velaux.example.com/applications/shop/revisions", owned.Page)
	})
	t.Run("a debug policy", func(t *testing.T) {
		_, err := run(t, fromVelaUX, upOpts{debug: true, publishVersion: "v2"}, "shop-prod")
		require.ErrorAs(t, err, new(*velaux.OwnedError))
	})
	t.Run("republishing is allowed", func(t *testing.T) {
		kc, err := run(t, fromVelaUX, upOpts{publishVersion: "v2"}, "shop-prod")
		require.NoError(t, err)
		got := &v1beta1.Application{}
		require.NoError(t, kc.Get(context.TODO(), client.ObjectKey{Namespace: "retail", Name: "shop-prod"}, got))
		require.Equal(t, "v2", oam.GetPublishVersion(got))
	})
	t.Run("an application the CLI made", func(t *testing.T) {
		_, err := run(t, map[string]string{types.LabelSourceOfTruth: types.FromCR}, upOpts{file: "manifest"})
		require.NoError(t, err)
	})
}
