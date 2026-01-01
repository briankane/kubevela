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
	"time"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	clienttesting "k8s.io/client-go/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// destinations has the hub say where the project in demo may deploy.
func destinations(t *testing.T, of ...[3]string) {
	t.Helper()
	var all []runtime.Object
	for _, d := range of {
		u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "Destination",
			"spec": map[string]interface{}{"cluster": d[0], "env": d[1], "alias": d[2]}}}
		u.SetName(d[0] + "." + d[1])
		u.SetNamespace("demo")
		all = append(all, u)
	}
	dc := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(), map[schema.GroupVersionResource]string{
		viewsGroupVersion.WithResource("destinations"): "DestinationList", viewsGroupVersion.WithResource("templates"): "TemplateList"}, all...)
	// It says nothing of templates, as a hub from before they were a view.
	dc.PrependReactor("list", "templates", func(a clienttesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewNotFound(a.GetResource().GroupResource(), "")
	})
	was := openViews
	openViews = func(utilcommon.Args) (dynamic.Interface, error) { return dc, nil }
	t.Cleanup(func() { openViews = was })
}

func TestInstallTemplateTo(t *testing.T) {
	destinations(t, [3]string{"local", "demo", ""}, [3]string{"prod-eu", "demo", "Europe"}, [3]string{"prod-us", "demo", ""},
		[3]string{"edge.one", "shops", ""}, [3]string{"twice", "a", ""}, [3]string{"twice", "b", ""})
	policy := func(name, properties string) v1beta1.AppPolicy {
		return v1beta1.AppPolicy{Name: name, Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(properties)}}
	}
	for name, c := range map[string]struct {
		to   []string
		want []v1beta1.AppPolicy
	}{
		"nowhere said":           {nil, nil},
		"a cluster":              {[]string{"prod-eu"}, []v1beta1.AppPolicy{policy("placement", `{"clusters":["prod-eu"]}`)}},
		"by its alias":           {[]string{"Europe"}, []v1beta1.AppPolicy{policy("placement", `{"clusters":["prod-eu"]}`)}},
		"as the hub names it":    {[]string{"edge.one.shops"}, []v1beta1.AppPolicy{policy("placement-shops", `{"clusters":["edge.one"],"namespace":"shops"}`)}},
		"only one namespace":     {[]string{"edge.one"}, []v1beta1.AppPolicy{policy("placement-shops", `{"clusters":["edge.one"],"namespace":"shops"}`)}},
		"one the hub leaves out": {[]string{"other/there"}, []v1beta1.AppPolicy{policy("placement-there", `{"clusters":["other"],"namespace":"there"}`)}},
		"several": {[]string{"prod-eu", "prod-us", "twice/b", "prod-eu"}, []v1beta1.AppPolicy{policy("placement", `{"clusters":["prod-eu","prod-us"]}`),
			policy("placement-b", `{"clusters":["twice"],"namespace":"b"}`)}},
	} {
		t.Run(name, func(t *testing.T) {
			hub := installHub()
			args := []string{"install", "redis", "--project", "demo", "--name", "cache", "--set", "owner=a"}
			for _, to := range c.to {
				args = append(args, "--to", to)
			}
			_, _, err := runTemplate(t, as(hub), args...)
			require.NoError(t, err)
			require.Equal(t, c.want, appIn(t, hub, "cache").Spec.Policies)
		})
	}
	_, _, err := runTemplate(t, as(installHub()), "install", "redis", "--project", "demo", "--to", "twice")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
	require.ErrorContains(t, err, "twice.a, twice.b")
}

// templateStanding is an Application whose status is each of the given ones in turn, a read at a time, then the last.
func templateStanding(t *testing.T, of ...common.AppStatus) client.Client {
	t.Helper()
	every := followEvery
	followEvery = time.Millisecond
	t.Cleanup(func() { followEvery = every })
	reads := 0
	return interceptor.NewClient(installHub(madeFrom("1.9.0", "{}")).(client.WithWatch), interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			if err := c.Get(ctx, key, o, opts...); err != nil {
				return err
			}
			if app, ok := o.(*v1beta1.Application); ok {
				app.Generation, app.Status = 2, of[min(reads, len(of)-1)]
				reads++
			}
			return nil
		}})
}

func TestFollowInstall(t *testing.T) {
	at := func(generation int64, phase common.ApplicationPhase, message string, healthy ...bool) common.AppStatus {
		s := common.AppStatus{Phase: phase, ObservedGeneration: generation}
		for _, h := range healthy {
			s.Services = append(s.Services, common.ApplicationComponentStatus{Name: "redis", Cluster: "prod-eu", Healthy: h, Message: "Ready:0/1"})
		}
		if message != "" {
			s.Workflow = &common.WorkflowStatus{Message: message, Steps: []workflowv1alpha1.WorkflowStepStatus{{StepStatus: workflowv1alpha1.StepStatus{
				Name: "deploy", Phase: workflowv1alpha1.WorkflowStepPhaseFailed, Message: message}}}}
		}
		return s
	}
	for name, c := range map[string]struct {
		of   []common.AppStatus
		code int
		err  string
		said []string
	}{
		"goes well": {of: []common.AppStatus{at(1, common.ApplicationRunning, ""), at(2, common.ApplicationRunningWorkflow, "", false), at(2, common.ApplicationRunning, "", true)},
			said: []string{"cache Waiting for the hub", "redis on prod-eu Not healthy: Ready:0/1", "redis on prod-eu Healthy", "cache running"}},
		"fails":          {of: []common.AppStatus{at(2, common.ApplicationWorkflowFailed, "no room")}, code: ui.CodeFailed, err: "no room"},
		"is stopped":     {of: []common.AppStatus{at(2, common.ApplicationWorkflowTerminated, "")}, code: ui.CodeFailed, err: "terminated"},
		"waits for word": {of: []common.AppStatus{at(2, common.ApplicationWorkflowSuspending, "")}, code: ui.CodeSuspended, err: "vela workflow resume cache -n demo"},
		"takes too long": {of: []common.AppStatus{at(2, common.ApplicationUnhealthy, "", false)}, code: ui.CodeFailed, err: "not healthy after 50ms"},
	} {
		t.Run(name, func(t *testing.T) {
			var out, said bytes.Buffer
			u := NewUI(util.IOStreams{In: &bytes.Buffer{}, Out: &out, ErrOut: &said})
			err := (&templateWait{on: true, timeout: 50 * time.Millisecond}).follow(context.Background(), u, templateStanding(t, c.of...), "demo", "cache")
			require.Equal(t, c.code, ui.ExitCode(err), "%v", err)
			if c.err != "" {
				require.ErrorContains(t, err, c.err)
			}
			for _, s := range c.said {
				require.Contains(t, said.String(), s+"\n")
			}
			require.Empty(t, out.String())
		})
	}
	for _, args := range [][]string{{"--timeout", "1m"}, {"--wait", "--dry-run"}, {"--wait", "--timeout", "-1m"}} {
		_, _, err := runTemplate(t, as(installHub()), append([]string{"install", "redis", "-n", "demo"}, args...)...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", args, err)
	}
}
