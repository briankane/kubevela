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
package application

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func heldPlanClient(t *testing.T, annotation string, held ...HeldPlan) client.Client {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1beta1.AddToScheme(scheme))
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "team-a"}}
	if annotation != "" {
		app.Annotations = map[string]string{"plan.composition.oam.dev/orders": annotation}
	}
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: PlanSecretName("shop"), Namespace: "team-a"}, Data: map[string][]byte{}}
	for _, h := range held {
		b, err := json.Marshal(h)
		require.NoError(t, err)
		secret.Data[h.Component+"."+h.Cluster+".json"] = b
	}
	return fake.NewClientBuilder().WithScheme(scheme).WithObjects(app, secret).Build()
}

func pin(t *testing.T, cli client.Client) string {
	app := &v1beta1.Application{}
	require.NoError(t, cli.Get(context.Background(), types.NamespacedName{Name: "shop", Namespace: "team-a"}, app))
	return app.Annotations["plan.composition.oam.dev/orders"]
}

func TestApproveHeldPlan(t *testing.T) {
	key := types.NamespacedName{Name: "shop", Namespace: "team-a"}
	ctx := context.Background()

	t.Run("pins the held plan, keeping other clusters' pins", func(t *testing.T) {
		cli := heldPlanClient(t, "east=aaa,local=old", HeldPlan{Component: "orders", Cluster: "local", Approved: "old", Planned: "new"})
		held, err := ApproveHeldPlan(ctx, cli, key, "orders", "", "")
		require.NoError(t, err)
		require.Equal(t, "new", held.Planned)
		require.Equal(t, "east=aaa,local=new", pin(t, cli))
	})
	t.Run("refuses a plan that changed since it was read", func(t *testing.T) {
		cli := heldPlanClient(t, "local=old", HeldPlan{Component: "orders", Cluster: "local", Planned: "new"})
		_, err := ApproveHeldPlan(ctx, cli, key, "orders", "local", "older")
		require.ErrorIs(t, err, ErrPlanChanged)
		require.ErrorContains(t, err, "the plan held for orders at local is now new, not older")
		require.Equal(t, "local=old", pin(t, cli))
	})
	t.Run("asks for the cluster when several are held", func(t *testing.T) {
		cli := heldPlanClient(t, "", HeldPlan{Component: "orders", Cluster: "local", Planned: "a"}, HeldPlan{Component: "orders", Cluster: "east", Planned: "b"})
		_, err := ApproveHeldPlan(ctx, cli, key, "orders", "", "")
		require.ErrorContains(t, err, "orders is held at east, local: name one with --cluster")
	})
	t.Run("says when nothing is held", func(t *testing.T) {
		cli := heldPlanClient(t, "")
		_, err := ApproveHeldPlan(ctx, cli, key, "orders", "", "")
		require.ErrorIs(t, err, ErrPlanNotHeld)
		require.ErrorContains(t, err, "no plan is held for orders")
	})
}
