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

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	pkgaddon "github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/addon/service/api"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// versionedTemplate runs a migration step only when upgrading from 1.x.
const versionedTemplate = `output: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
	spec: {
		components: [{name: "app", type: "webservice", properties: image: "kit:" + context.addon.targetVersion.semver}]
		if context.addon.previousVersion != _|_ {
			if context.addon.previousVersion.major < 2 {
				workflow: steps: [
					{name: "migrate-from-1", type: "apply-object", properties: value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "kit-migrated"}},
					{name: "deploy", type: "deploy", properties: policies: []},
				]
			}
		}
	}
}
`

func versionedPackage(version string) *pkgaddon.InstallPackage {
	return &pkgaddon.InstallPackage{
		Meta:           pkgaddon.Meta{Name: "kit", Version: version},
		AppCueTemplate: pkgaddon.ElementFile{Name: "template.cue", Data: versionedTemplate},
	}
}

func installedKit(version, previous string) *v1beta1.Application {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{
		Name: "addon-kit", Namespace: velatypes.DefaultKubeVelaNS,
		Labels: map[string]string{oam.LabelAddonName: "kit", oam.LabelAddonVersion: version},
	}}
	if previous != "" {
		app.Annotations = map[string]string{oam.AnnotationAddonPreviousVersion: previous}
	}
	return app
}

func previousOf(res *api.AddonResult) string {
	return (&unstructured.Unstructured{Object: res.Application}).GetAnnotations()[oam.AnnotationAddonPreviousVersion]
}

func workflowStepNames(res *api.AddonResult) []string {
	steps, _, _ := unstructured.NestedSlice(res.Application, "spec", "workflow", "steps")
	var names []string
	for _, s := range steps {
		names = append(names, s.(map[string]interface{})["name"].(string))
	}
	return names
}

var versionedRequest = api.AddonRequest{Name: "kit", Version: "2.0.8", SkipVersionValidate: true}

// The addon component reads the addon Application it writes, addon-<name>,
// for the version an upgrade came from.
func TestRenderAddonSeesTheVersionsAcrossAnUpgrade(t *testing.T) {
	ctx := context.Background()

	t.Run("fresh install", func(t *testing.T) {
		res, err := icFixed(icClient(interceptor.Funcs{}), versionedPackage("2.0.8")).RenderAddon(ctx, versionedRequest)
		require.NoError(t, err)
		assert.Empty(t, previousOf(res))
		assert.NotContains(t, workflowStepNames(res), "migrate-from-1")
	})
	t.Run("upgrade from 1.x", func(t *testing.T) {
		res, err := icFixed(icClient(interceptor.Funcs{}, installedKit("1.20.15", "")), versionedPackage("2.0.8")).RenderAddon(ctx, versionedRequest)
		require.NoError(t, err)
		assert.Equal(t, "1.20.15", previousOf(res))
		assert.Contains(t, workflowStepNames(res), "migrate-from-1")
	})
	t.Run("a re-render once the upgrade has landed is the same Application", func(t *testing.T) {
		first, err := icFixed(icClient(interceptor.Funcs{}, installedKit("1.20.15", "")), versionedPackage("2.0.8")).RenderAddon(ctx, versionedRequest)
		require.NoError(t, err)
		again, err := icFixed(icClient(interceptor.Funcs{}, installedKit("2.0.8", "1.20.15")), versionedPackage("2.0.8")).RenderAddon(ctx, versionedRequest)
		require.NoError(t, err)
		assert.Equal(t, first.Application, again.Application)
	})
}

// A cached render is redone when the installed version it read has moved.
func TestRenderAddonCacheFollowsThePreviousVersion(t *testing.T) {
	ctx := context.Background()
	cli := icClient(interceptor.Funcs{}, installedKit("1.20.15", ""))
	r := icFixed(cli, versionedPackage("2.0.8"))

	res, err := r.RenderAddon(ctx, versionedRequest)
	require.NoError(t, err)
	assert.Equal(t, "1.20.15", previousOf(res))

	landed := &v1beta1.Application{}
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: velatypes.DefaultKubeVelaNS, Name: "addon-kit"}, landed))
	landed.Labels[oam.LabelAddonVersion] = "2.0.8"
	landed.Annotations = map[string]string{oam.AnnotationAddonPreviousVersion: "1.20.15"}
	require.NoError(t, cli.Update(ctx, landed))
	res, err = r.RenderAddon(ctx, versionedRequest)
	require.NoError(t, err)
	assert.Equal(t, "1.20.15", previousOf(res), "carried forward once the upgrade lands")

	landed.Labels[oam.LabelAddonVersion] = "3.0.0"
	landed.Annotations = map[string]string{oam.AnnotationAddonPreviousVersion: "2.0.8"}
	require.NoError(t, cli.Update(ctx, landed))
	res, err = r.RenderAddon(ctx, versionedRequest)
	require.NoError(t, err)
	assert.Equal(t, "3.0.0", previousOf(res), "a downgrade back to the cached version renders again")

	require.NoError(t, cli.Delete(ctx, landed))
	res, err = r.RenderAddon(ctx, versionedRequest)
	require.NoError(t, err)
	assert.Empty(t, previousOf(res), "a fresh install after a disable has none")
	assert.NotContains(t, workflowStepNames(res), "migrate-from-1")
}

func TestClusterFactsDigestThePreviousVersion(t *testing.T) {
	ctx := context.Background()
	facts := func(objs ...client.Object) string {
		f, err := (&rendererImpl{cli: icClient(interceptor.Funcs{}, objs...)}).clusterFacts(ctx, versionedRequest, versionedPackage("2.0.8"))
		require.NoError(t, err)
		return f
	}
	fresh := facts()
	assert.NotEmpty(t, fresh, "a fresh install can become an upgrade")
	assert.NotEqual(t, fresh, facts(installedKit("1.20.15", "")))
	assert.Equal(t, facts(installedKit("1.20.15", "")), facts(installedKit("2.0.8", "1.20.15")))

	_, err := (&rendererImpl{cli: icClient(interceptor.Funcs{Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
		return errICBoom
	}})}).clusterFacts(ctx, versionedRequest, versionedPackage("2.0.8"))
	assert.ErrorIs(t, err, errICBoom)
}
