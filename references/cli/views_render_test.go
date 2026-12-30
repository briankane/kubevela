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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/dynamic/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	"github.com/oam-dev/kubevela/pkg/registry"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

func TestDryRunShowsWhatTheHubPlannedForCompositions(t *testing.T) {
	dc := fake.NewSimpleDynamicClient(runtime.NewScheme())
	dc.PrependReactor("create", "renders", func(a k8stesting.Action) (bool, runtime.Object, error) {
		u := a.(k8stesting.CreateAction).GetObject().(*unstructured.Unstructured).DeepCopy()
		u.Object["status"] = map[string]interface{}{"compositions": []interface{}{
			map[string]interface{}{"component": "front", "cluster": "local", "waiting": []interface{}{"front/web: waiting on front/name"}, "changes": []interface{}{
				map[string]interface{}{"path": "front/name", "cluster": "local", "type": "domain", "action": "create",
					"calls": []interface{}{map[string]interface{}{"method": "POST", "url": "http://domains/v1/domains"}}}}},
			map[string]interface{}{"component": "same", "cluster": "local"}}}
		return true, u, nil
	})
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop"}}
	var buff bytes.Buffer
	require.NoError(t, renderOnHub(context.Background(), dc, "payments-api", app, &buff, false))
	for _, want := range []string{"# Application(shop) -- Composition(front)", "+ shop.front.name (domain)", "POST http://domains/v1/domains",
		"? shop.front.web: waiting on front/name", "# Application(shop) -- Composition(same)", "No changes.", "# Compositions: 1 to create, 0 to update"} {
		require.Contains(t, buff.String(), want)
	}

	buff.Reset()
	require.NoError(t, renderOnHub(context.Background(), dc, "payments-api", app, &buff, true))
	require.Contains(t, buff.String(), `"resource_changes"`)
	require.Contains(t, buff.String(), `"address": "shop.front.name"`)
	require.NotContains(t, buff.String(), "# ")
}

// A policy check reads the JSON, or the exit code alone, and neither may pass what could not be worked out.
func TestChangesJSONFailsWhereAPartCouldNotBePreviewed(t *testing.T) {
	render := func(waiting string, errs ...interface{}) (string, error) {
		dc := fake.NewSimpleDynamicClient(runtime.NewScheme())
		dc.PrependReactor("create", "renders", func(a k8stesting.Action) (bool, runtime.Object, error) {
			u := a.(k8stesting.CreateAction).GetObject().(*unstructured.Unstructured).DeepCopy()
			u.Object["status"] = map[string]interface{}{"compositions": []interface{}{
				map[string]interface{}{"component": "db", "cluster": "local", "waiting": []interface{}{waiting}, "errors": errs}}}
			return true, u, nil
		})
		var buff bytes.Buffer
		err := renderOnHub(context.Background(), dc, "payments-api", &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop"}}, &buff, true)
		return buff.String(), err
	}
	out, err := render(`db: config "nope" not found`, `db: config "nope" not found`)
	require.ErrorIs(t, err, application.ErrPreviewIncomplete)
	require.ErrorContains(t, err, `db: config "nope" not found`)
	require.Contains(t, out, `"complete": false`, "what is known is written all the same")

	out, err = render("db: waiting for a name")
	require.NoError(t, err, "a first deploy has parts waiting on others")
	require.Contains(t, out, `"complete": false`)

	flags := NewDryRunCommand(common.Args{}, "", cmdutil.IOStreams{}).Flags()
	require.NotNil(t, flags.Lookup("changes-json"))
	require.Nil(t, flags.Lookup("plan-json"))
}

func TestALocalPreviewReadsConfigs(t *testing.T) {
	before := registry.Snapshot()
	t.Cleanup(func() { registry.Restore(before) })
	registry.Restore(registry.RegistrySnapshot{})
	planCompositions(context.Background(), nil, false)
	_, ok := registry.Get[velaconfig.Reader]()
	require.True(t, ok)
}
