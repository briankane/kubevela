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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	commonutil "github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

func TestStatusShowsCompositionParts(t *testing.T) {
	app := &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "team-a"},
		Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{
			{Name: "front", Type: "storefront"},
		}},
		Status: common.AppStatus{Services: []common.ApplicationComponentStatus{
			{Name: "front", Healthy: false},
			{Name: "front/web", Healthy: true},
			{Name: "front/db", Healthy: false, Message: "creating"},
			{Name: "front/dns", Healthy: false, Message: "403 from api.example.com"},
		}},
	}
	root := &v1beta1.ResourceTracker{
		ObjectMeta: metav1.ObjectMeta{Name: "shop-team-a", Labels: map[string]string{
			oam.LabelAppName: "shop", oam.LabelAppNamespace: "team-a"}},
		Spec: v1beta1.ResourceTrackerSpec{Type: v1beta1.ResourceTrackerTypeRoot, Compositions: []v1beta1.CompositionEntry{
			{Path: "front", Type: "storefront"},
			{Path: "front/web", Type: "webservice", Settled: true, Healthy: true},
			{Path: "front/db", Type: "dbaas-database", Message: "creating",
				Records: []v1beta1.CompositionRecord{{Kind: "database", ID: &runtime.RawExtension{Raw: []byte(`{"id":"db-1"}`)}}}},
			{Path: "front/dns", Type: "dns-record", Failed: true, Message: "403 from api.example.com"},
		}},
	}
	cli := fake.NewClientBuilder().WithScheme(commonutil.Scheme).WithObjects(app, root).Build()

	out := &bytes.Buffer{}
	require.NoError(t, loopCheckStatus(cli, cmdutil.IOStreams{Out: out, ErrOut: out}, "shop", "team-a"))
	got := out.String()
	require.Contains(t, got, "  - Name: front  \n    Cluster: local\n    Type: storefront\n")
	require.Contains(t, got, "  - Name: front/web  \n    Cluster: local\n    Type: webservice\n    Health: "+emojiSucceed+"\n")
	require.Contains(t, got, "  - Name: front/db  \n    Cluster: local\n    Type: dbaas-database\n    Health: "+emojiExecuting+"progressing\n      Message: creating\n    Outside the cluster: database db-1\n")
	require.Contains(t, got, "    Type: dns-record\n    Health: "+emojiFail+"failed\n")
	require.NotContains(t, got, "unknown")
}

func TestStatusWithoutRootTracker(t *testing.T) {
	app := &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "team-a"},
		Spec:       v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "web", Type: "webservice"}}},
		Status:     common.AppStatus{Services: []common.ApplicationComponentStatus{{Name: "web", Healthy: false}}},
	}
	cli := fake.NewClientBuilder().WithScheme(commonutil.Scheme).WithObjects(app).Build()
	out := &bytes.Buffer{}
	require.NoError(t, loopCheckStatus(cli, cmdutil.IOStreams{Out: out, ErrOut: out}, "shop", "team-a"))
	require.Contains(t, out.String(), "    Type: webservice\n    Health: "+emojiFail+"\n", "a component's health reads as it always has")
}

func TestFilterTakesAPartPath(t *testing.T) {
	params := map[string]string{}
	setFilterParams(Filter{Component: "front/web"}, params)
	require.Equal(t, "front-web", params["name"], "a part's path reaches the pods of the component it is dispatched as")

	params = map[string]string{}
	setFilterParams(Filter{Component: "front-web"}, params)
	require.Equal(t, "front-web", params["name"])
}
