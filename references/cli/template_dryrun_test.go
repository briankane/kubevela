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
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile/dryrun"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// madeByDb is a hub with the template db, what it uses, and cache, made from it with size big.
func madeByDb(t *testing.T) (velacommon.Args, client.Client) {
	t.Helper()
	web := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Name: "webservice", Namespace: "vela-system"}, Spec: v1beta1.ComponentDefinitionSpec{
		Workload: common.WorkloadTypeDescriptor{Definition: common.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}},
		Schematic: &common.Schematic{CUE: &common.CUE{Template: `output: {apiVersion: "v1", kind: "ConfigMap", data: size: parameter.size}
parameter: size: string`}}}}
	pinned := &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Name: "webservice-v3", Namespace: "vela-system"},
		Spec: v1beta1.DefinitionRevisionSpec{DefinitionType: common.ComponentType, ComponentDefinition: *web}}
	app := dbApp("1.0.0", `{"size":"big"}`)
	app.Status.LatestRevision = &common.Revision{Name: "cache-v1", Revision: 1}
	ran := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "cache-v1", Namespace: "demo"}}
	ran.Spec.Application = *app.DeepCopy()
	ran.Spec.Application.Spec.Components = []common.ApplicationComponent{{Name: "db", Type: "webservice@v3", Properties: app.Spec.Parameters}}
	ran.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{"webservice": web, "webservice@v3": web}
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(web, pinned, app, ran, smallTemplate("1.0.0", dbOne)).Build()
	args := velacommon.Args{}
	require.NoError(t, args.SetConfig(&rest.Config{}))
	args.SetClient(cli)
	return args, cli
}

func appFile(t *testing.T, app *v1beta1.Application) string {
	t.Helper()
	app.APIVersion, app.Kind = "core.oam.dev/v1beta1", "Application"
	b, err := yaml.Marshal(app)
	require.NoError(t, err)
	file := filepath.Join(t.TempDir(), "app.yaml")
	require.NoError(t, os.WriteFile(file, b, 0600))
	return file
}

func TestLiveDiffShowsWhatATemplateMakes(t *testing.T) {
	args, _ := madeByDb(t)
	diff := func(o LiveDiffCmdOptions) string {
		o.Namespace, o.Context = "demo", -1
		buf, err := LiveDiffApplication(&o, args)
		require.NoError(t, err)
		return buf.String()
	}
	same := diff(LiveDiffCmdOptions{AppName: "cache"})
	require.Contains(t, same, "has no change", same)

	changed := diff(LiveDiffCmdOptions{ApplicationFile: appFile(t, dbApp("1.0.0", `{"size":"small"}`))})
	require.Contains(t, changed, "+   size: small", "in the object as well as the parameters")
	require.Contains(t, changed, "Component (db)")
	require.NotContains(t, changed, "Component (db) has been removed")
}

// Someone who may not read what a revision used is shown what is written on both sides.
func TestLiveDiffWithoutCodeComparesWhatIsWritten(t *testing.T) {
	_, cli := madeByDb(t)
	ran := &v1beta1.ApplicationRevision{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKey{Namespace: "demo", Name: "cache-v1"}, ran))
	buf, err := (&LiveDiffCmdOptions{Context: -1}).applicationDiff(&dryrun.LiveDiffOption{},
		dryrun.LiveDiffObject{Application: dbApp("1.0.0", `{"size":"small"}`)}, dryrun.LiveDiffObject{ApplicationRevision: ran})
	require.NoError(t, err)
	require.Contains(t, buf.String(), "+     size: small")
	require.NotContains(t, buf.String(), "components")
	require.NotEmpty(t, ran.Spec.Application.Spec.Components, "the revision is not changed")
}

func TestDryRunHereRendersWhatATemplateMakes(t *testing.T) {
	_, cli := madeByDb(t)
	app := dbApp("1.0.0", `{"size":"small"}`)
	var buf bytes.Buffer
	require.NoError(t, dryRunHere(context.Background(), dryrun.NewDryRunOption(cli, &rest.Config{}, nil, false), cli, app, &buf))
	require.Contains(t, buf.String(), "size: small")

	app.Spec.Template.Version = "9.0.0"
	require.ErrorContains(t, dryRunHere(context.Background(), dryrun.NewDryRunOption(cli, &rest.Config{}, nil, false), cli, app, &buf), "no template db 9.0.0 is published")
}
