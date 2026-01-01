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
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

func componentRemovalOf(name, typ string) *v2alpha1.OperationTemplate {
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, AllowedComponentTypes: []string{typ},
		Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	return tmpl
}

func TestStatusSaysWhatIsLeaving(t *testing.T) {
	out := &bytes.Buffer{}
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop"}}
	printLeaving(cmdutil.IOStreams{Out: out}, app)
	require.Empty(t, out.String())
	app.Status.Leaving = []common.LeavingComponent{
		{Component: "db", Type: "postgres", Cluster: "eu-west", Namespace: "team", Operation: "remove-shop-db-1", State: common.LeavingFailed, Message: "Operation team/remove-shop-db-1 did not succeed"},
		{Component: "cache", Type: "redis", Cluster: "local", State: common.LeavingRefused, Message: "two templates are for it"}}
	printLeaving(cmdutil.IOStreams{Out: out}, app)
	require.Equal(t, `Leaving:

  - Name: db
    Type: postgres
    Still In: eu-west/team
    State: Failed
    Message: Operation team/remove-shop-db-1 did not succeed
    To see how it goes: vela operation status remove-shop-db-1 -n team
    To run it again: vela operation restart remove-shop-db-1 -n team
    To go on without it: vela operation skip remove-shop-db-1 -n team
  - Name: cache
    Type: redis
    Still In: local
    State: Refused
    Message: two templates are for it

`, out.String())
}

func TestDryRunSaysWhatLeavesACluster(t *testing.T) {
	live := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop", Generation: 1}}
	live.Spec.Components = []common.ApplicationComponent{{Name: "db", Type: "postgres"}, {Name: "web", Type: "webservice"}}
	tracked := appkeeper.NewAppResourceTracker(live)
	rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeVersioned)
	require.NoError(t, err)
	rt.SetLabels(tracked.TrackerLabels())
	for _, c := range live.Spec.Components {
		mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: c.Name}}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name = "v1", "ConfigMap", "team", c.Name
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
	}
	next := live.DeepCopy()
	next.Spec.Components = next.Spec.Components[1:]
	notice := func(app *v1beta1.Application, there ...client.Object) string {
		buff := &bytes.Buffer{}
		writeLeaversNotice(context.Background(), removalClient(there...), "team", app, buff)
		return buff.String()
	}
	require.Equal(t, "# component db (postgres) leaves cluster local once OperationTemplate last-backup has run\n", notice(next, live, rt, componentRemovalOf("last-backup", "postgres")))
	require.Equal(t, "# component db (postgres) leaves cluster local\n", notice(next, live, rt))
	require.Contains(t, notice(next, live, rt, componentRemovalOf("last-backup", "postgres"), componentRemovalOf("goodbye", "postgres")), "and waits there: ")
	require.Empty(t, notice(live, live, rt))
	require.Empty(t, notice(next, rt), "a new Application")
}
