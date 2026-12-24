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

package apptrigger

import (
	"context"
	"testing"

	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func deployed(components ...string) (*v1beta1.Application, *v1beta1.ResourceTracker) {
	a := app()
	a.Generation = 2
	for _, c := range components {
		a.Spec.Components = append(a.Spec.Components, common.ApplicationComponent{Name: c, Type: "webservice"})
	}
	rt := &v1beta1.ResourceTracker{
		ObjectMeta: metav1.ObjectMeta{Name: "shop-v2-shop", Labels: map[string]string{
			oam.LabelAppName: a.Name, oam.LabelAppNamespace: a.Namespace, oam.LabelAppUID: string(a.UID)}},
		Spec: v1beta1.ResourceTrackerSpec{Type: v1beta1.ResourceTrackerTypeVersioned, ApplicationGeneration: 2},
	}
	return a, rt
}

func managed(component, apiVersion, kind, name string) v1beta1.ManagedResource {
	return v1beta1.ManagedResource{
		ClusterObjectReference: common.ClusterObjectReference{ObjectReference: corev1.ObjectReference{
			APIVersion: apiVersion, Kind: kind, Name: name, Namespace: "shop"}},
		OAMObjectReference: common.OAMObjectReference{Component: component},
	}
}

func restartClient(t *testing.T, objs ...client.Object) client.WithWatch {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, appsv1.AddToScheme(scheme))
	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(appsv1.SchemeGroupVersion.WithKind("Deployment"), meta.RESTScopeNamespace)
	mapper.Add(corev1.SchemeGroupVersion.WithKind("ConfigMap"), meta.RESTScopeNamespace)
	mapper.Add(v1beta1.SchemeGroupVersion.WithKind("ResourceTracker"), meta.RESTScopeRoot)
	mapper.Add(v1beta1.SchemeGroupVersion.WithKind("Application"), meta.RESTScopeNamespace)
	return fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(mapper).WithObjects(objs...).Build()
}

func TestRestartComponentStampsItsWorkloads(t *testing.T) {
	a, rt := deployed("web", "db")
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{
		managed("web", "apps/v1", "Deployment", "web"),
		managed("web", "v1", "ConfigMap", "web-config"),
		managed("db", "apps/v1", "Deployment", "db"),
	}
	web := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "web"}}
	web.Spec.Template.Annotations = map[string]string{"keep": "me"}
	db := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "db"}}
	cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "web-config"}}
	cli := restartClient(t, a, rt, web, db, cm)

	require.NoError(t, RestartComponent{Client: cli, Component: "web"}.Run(context.Background(), engine.Event{Owner: Owner(a)}))

	got := &appsv1.Deployment{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(web), got))
	require.NotEmpty(t, got.Spec.Template.Annotations[RestartedAtAnnotation])
	require.Equal(t, "me", got.Spec.Template.Annotations["keep"], "the pod template's own annotations stay")
	require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(db), got))
	require.Empty(t, got.Spec.Template.Annotations[RestartedAtAnnotation], "another component's workload is left alone")
}

func TestRestartComponentRefuses(t *testing.T) {
	a, rt := deployed("web", "config")
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{managed("config", "v1", "ConfigMap", "c")}
	cli := restartClient(t, a, rt)
	ev := engine.Event{Owner: Owner(a)}

	require.ErrorContains(t, RestartComponent{Client: cli, Component: "nope"}.Run(context.Background(), ev), `the Application has no component "nope"`)
	require.ErrorContains(t, RestartComponent{Client: cli, Component: "config"}.Run(context.Background(), ev), "runs no Deployment, StatefulSet or DaemonSet")
	require.ErrorContains(t, RestartComponent{Client: cli, Component: "web"}.Run(context.Background(), ev), "runs no Deployment, StatefulSet or DaemonSet")

	again := app()
	again.UID = "uid-2"
	require.ErrorContains(t, RestartComponent{Client: restartClient(t, again), Component: "web"}.Run(context.Background(), ev), "deleted and made again")
}

func TestRestartComponentStampsTheEventsTime(t *testing.T) {
	a, rt := deployed("web")
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{managed("web", "apps/v1", "Deployment", "web")}
	web := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "web"}}
	cli := restartClient(t, a, rt, web)
	ev := engine.Event{Owner: Owner(a), Context: map[string]interface{}{"timestamp": "2026-12-24T09:00:00Z"}}

	require.NoError(t, RestartComponent{Client: cli, Component: "web"}.Run(context.Background(), ev))
	got := &appsv1.Deployment{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(web), got))
	require.Equal(t, "2026-12-24T09:00:00Z", got.Spec.Template.Annotations[RestartedAtAnnotation],
		"a retry of the same event writes the same stamp, so what it already rolled does not roll again")
}

// The workloads are the Application's, so it patches them as the Application
// applies them; reading the Application and its trackers is the controller's.
func TestRestartComponentPatchesAsTheApplication(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.AuthenticateApplication, true)
	withUser := auth.AuthenticationWithUser
	auth.AuthenticationWithUser = true
	t.Cleanup(func() { auth.AuthenticationWithUser = withUser })

	a, rt := deployed("web")
	a.Annotations = map[string]string{oam.AnnotationApplicationUsername: "aoife"}
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{managed("web", "apps/v1", "Deployment", "web")}
	who := map[string]string{}
	cli := interceptor.NewClient(restartClient(t, a, rt, &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "web"}}), interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			u, named := auth.NamedUserFrom(ctx)
			require.False(t, named, "%T read as %v", obj, u)
			return c.Get(ctx, key, obj, opts...)
		},
		Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, p client.Patch, opts ...client.PatchOption) error {
			if u, named := auth.NamedUserFrom(ctx); named {
				who[obj.GetName()] = u.GetName()
			}
			return c.Patch(ctx, obj, p, opts...)
		},
	})
	require.NoError(t, RestartComponent{Client: cli, Component: "web"}.Run(context.Background(), engine.Event{Owner: Owner(a)}))
	require.Equal(t, map[string]string{"web": "aoife"}, who)
}
