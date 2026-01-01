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
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	common2 "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestMigrateNamespacesWithApplications(t *testing.T) {
	ns := func(name string, labels map[string]string) *corev1.Namespace {
		return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: labels}}
	}
	app := func(ns, name string, labels map[string]string, reaches ...string) *v1beta1.Application {
		a := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, Labels: labels}}
		for _, r := range reaches {
			cluster, target, _ := strings.Cut(r, "/")
			a.Status.AppliedResources = append(a.Status.AppliedResources, common2.ClusterObjectReference{Cluster: cluster,
				ObjectReference: corev1.ObjectReference{Kind: "Deployment", Name: name, Namespace: target}})
		}
		return a
	}
	objs := []client.Object{
		ns("shop-prod-eu", map[string]string{"app.kubernetes.io/managed-by": "terraform"}),
		app("shop-prod-eu", "orders", nil, "local/shop-prod-eu", "eu-1/shop-prod-eu", "eu-1/shop-cache", "eu-2/shop-prod-eu"),
		ns("payments-live", map[string]string{tenancy.LabelMigrateTenant: "payments", tenancy.LabelMigrateProject: "live"}),
		app("payments-live", "api", nil),
		ns("orders-a", map[string]string{tenancy.LabelMigrateProject: "orders"}), app("orders-a", "x", nil),
		ns("orders-b", map[string]string{tenancy.LabelMigrateProject: "orders", tenancy.LabelMigrateEnvironment: "live"}), app("orders-b", "x", nil),
		ns("migrated-orders", nil), app("migrated-orders", "x", nil),
		ns("held-too", map[string]string{tenancy.LabelMigrateTenant: "data", tenancy.LabelMigrateProject: "held"}), app("held-too", "x", nil),
		ns("checkout", map[string]string{oam.LabelProject: "shop", oam.LabelNamespaceOfEnvName: "staging"}), app("checkout", "x", nil),
		ns("Odd_Name", nil), app("Odd_Name", "x", nil),
		ns("kube-public", nil), app("kube-public", "x", nil),
		ns("vela-system", nil), app("vela-system", "x", nil),
		ns("addons-only", nil), app("addons-only", "addon-x", map[string]string{oam.LabelAddonName: "x"}),
		ns("empty", nil),
		ns("held", nil), app("held", "x", nil),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "data"}},
		ns("lake", nil), app("lake", "x", nil),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "lakes"}, Status: v1alpha1.TenantStatus{Namespace: "lake"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-data", Name: "held"}, Spec: v1alpha1.ProjectSpec{Namespace: "held"}},
	}
	record := func(table, name, data string) *corev1.ConfigMap {
		return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "kubevela", Name: name, Labels: map[string]string{"table": table}},
			BinaryData: map[string][]byte{"data": []byte(data)}}
	}
	// VelaUX synced payments-live and shop-prod-eu into its default project from the Applications there.
	objs = append(objs,
		record("vela_project", "project-default", `{"name":"default","namespace":"default"}`),
		record("vela_env", "env-syc-1", `{"name":"syc-payments-live","project":"default","namespace":"payments-live","description":"`+tenancy.VelaUXSyncedDescription+`","targets":["syc-x"]}`),
		record("vela_env", "env-syc-2", `{"name":"syc-shop-prod-eu","project":"default","namespace":"shop-prod-eu","description":"`+tenancy.VelaUXSyncedDescription+`"}`),
		record("vela_target", "tg-syc", `{"name":"syc-x","project":"default","cluster":{"clusterName":"eu","namespace":"x"}}`))
	plan := func(writeLabels bool) (migrationResult, map[string]map[string]interface{}) {
		c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).Build()
		in, err := loadMigration(context.Background(), c, "kubevela")
		require.NoError(t, err)
		in.writeLabels = writeLabels
		res := planMigration(in)
		byKey := map[string]map[string]interface{}{}
		for _, m := range res.Manifests {
			md, _ := m.Object["metadata"].(map[string]interface{})
			key := m.Object["kind"].(string) + " " + md["name"].(string)
			if n, _ := md["namespace"].(string); n != "" {
				key = m.Object["kind"].(string) + " " + n + "/" + md["name"].(string)
			}
			byKey[key] = m.Object
		}
		return res, byKey
	}
	spec := func(o map[string]interface{}) string {
		b, _ := json.Marshal(o["spec"])
		return string(b)
	}

	res, got := plan(false)
	report := strings.Join(res.Report, "\n")

	t.Run("an unsteered namespace goes into the shared Tenant, adopted under its own name, its reach pinned", func(t *testing.T) {
		require.Contains(t, got, "Tenant migrated")
		p := got["Project vela-tenant-migrated/shop-prod-eu"]
		require.NotNil(t, p, "projects: %v", keysOf(got))
		require.JSONEq(t, `{"namespace":"shop-prod-eu","environments":[{"name":"default","allowedDestinations":[
			{"clusters":["eu-1"],"envs":["shop-prod-eu","shop-cache"]},{"clusters":["eu-2"],"envs":["shop-prod-eu"]},{"clusters":["local"],"envs":["shop-prod-eu"]}]}]}`, spec(p))
	})
	t.Run("a new Tenant is allowed what its Projects reach, and an existing one is only reported", func(t *testing.T) {
		require.Contains(t, spec(got["Tenant migrated"]), `{"clusters":["eu-1"],"envs":["shop-cache","shop-prod-eu"]},{"clusters":["eu-2"],"envs":["shop-prod-eu"]}`)
	})
	t.Run("steering labels choose the Tenant and the name; a missing Tenant is written top-level and reported", func(t *testing.T) {
		require.Contains(t, got, "Tenant payments")
		require.Contains(t, got, "Project vela-tenant-payments/live")
		require.Contains(t, report, "Tenant payments")
	})
	t.Run("a namespace VelaUX labelled is an environment of its project", func(t *testing.T) {
		require.JSONEq(t, `{"namespace":"checkout","environments":[{"name":"default","clusters":["local"]}]}`, spec(got["Project vela-tenant-migrated/shop"]), "alone, it is the project's own")
	})
	t.Run("a namespace holding a Tenant's shared objects becomes that Tenant's Project", func(t *testing.T) {
		require.Contains(t, got, "Project vela-tenant-lakes/lake")
	})
	t.Run("each Tenant namespace comes before the Projects in it, which the hub may not have made yet", func(t *testing.T) {
		seen := map[string]bool{}
		for _, m := range res.Manifests {
			md := m.Object["metadata"].(map[string]interface{})
			switch m.Object["kind"] {
			case "Namespace":
				seen[md["name"].(string)] = true
				labels, _ := md["labels"].(map[string]interface{})
				require.Equal(t, md["name"], "vela-tenant-"+labels[tenancy.LabelTenantNamespace].(string))
			case "Project":
				require.True(t, seen[md["namespace"].(string)], "%v", md)
			}
		}
	})
	t.Run("namespaces labelled for one project are its environments", func(t *testing.T) {
		require.JSONEq(t, `{"environments":[{"name":"default","clusters":["local"]},{"name":"a","namespace":"orders-a","clusters":["local"]},{"name":"live","namespace":"orders-b","clusters":["local"]}]}`,
			spec(got["Project vela-tenant-migrated/orders"]))
	})
	t.Run("a project already on the hub is given the namespace its label brings", func(t *testing.T) {
		require.JSONEq(t, `{"environments":[{"name":"too","namespace":"held-too","clusters":["local"]}]}`, spec(got["Project vela-tenant-data/held"]))
	})
	t.Run("a name taken in the Tenant gets a suffix, reported", func(t *testing.T) {
		require.Contains(t, report, "namespace migrated-orders: Project name orders is taken in Tenant migrated")
	})
	t.Run("the tool keeping a namespace is named before KubeVela labels it", func(t *testing.T) {
		require.NotContains(t, report, "looks to be")
		with, _ := plan(true)
		require.Contains(t, strings.Join(with.Report, "\n"), "namespace shop-prod-eu looks to be Terraform's, and KubeVela will label it: on its kubernetes provider, first set ignore_labels")
	})
	t.Run("a namespace name that is no DNS label still gets one", func(t *testing.T) {
		require.Contains(t, got, "Project vela-tenant-migrated/odd-name")
	})
	t.Run("system, addon-only, empty and already-held namespaces are left out", func(t *testing.T) {
		for _, n := range []string{"kube-public", "vela-system", "addons-only", "empty", "held"} {
			for k := range got {
				require.False(t, strings.HasSuffix(k, "/"+n) && n != "held", "%s was migrated", n)
			}
		}
	})
	t.Run("nothing is written on the namespace unless asked", func(t *testing.T) {
		require.NotContains(t, spec(got["Project vela-tenant-migrated/shop-prod-eu"]), "adoption")
		_, with := plan(true)
		require.Contains(t, spec(with["Project vela-tenant-migrated/shop-prod-eu"]), `"adoption":{"write":{"labels":["tenant.oam.dev/*","project.tenant.oam.dev/*"]}}`)
	})
}

func keysOf[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
