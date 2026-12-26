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

package access

import (
	"context"
	"os"
	"testing"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
)

func rule(verbs, groups, resources, names []string) rbacv1.PolicyRule {
	return rbacv1.PolicyRule{Verbs: verbs, APIGroups: groups, Resources: resources, ResourceNames: names}
}

func s(v ...string) []string { return v }

// The roles and bindings of KEP-2.37's payments example, cut down.
func fixtures() []client.Object {
	cr := func(name string, rules ...rbacv1.PolicyRule) client.Object {
		return &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name}, Rules: rules}
	}
	crb := func(name, role string, subjects ...rbacv1.Subject) client.Object {
		return &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: name},
			RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: role}, Subjects: subjects}
	}
	rb := func(ns, name, kind, role string, subjects ...rbacv1.Subject) client.Object {
		return &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
			RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: kind, Name: role}, Subjects: subjects}
	}
	group := func(n string) rbacv1.Subject { return rbacv1.Subject{Kind: rbacv1.GroupKind, Name: n} }
	sa := func(ns, n string) rbacv1.Subject {
		return rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: ns, Name: n}
	}
	return []client.Object{
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api"}}, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-batch"}},
		cr("vela:definitions:components:vela-system.webservice", rule(s("use"), s("core.oam.dev"), s("componentdefinitions"), s("vela-system.webservice"))),
		cr("vela:definitions:components:vela-system.aws-rds", rule(s("use"), s("core.oam.dev"), s("componentdefinitions"), s("vela-system.aws-rds"))),
		cr("vela:definitions:all", rule(s("use"), s("core.oam.dev"), s("componentdefinitions", "traitdefinitions"), nil)),
		cr("vela:clusters:prod-eu", rule(s("use"), s("cluster.core.oam.dev"), s("virtualclusters"), s("prod-eu"))),
		cr("vela:envs:payments-api", rule(s("use"), s("access.oam.dev"), s("envs"), s("payments-api"))),
		cr("vela-proxy", rule(s("get", "create"), s("cluster.core.oam.dev"), s("clustergateways/proxy"), s("prod-eu"))),
		cr("any-scale", rule(s("update"), s("apps"), s("*/scale"), nil)),
		crb("tenant-payments", "vela:definitions:components:vela-system.webservice", group("vela:tenant:payments")),
		crb("proxy-prod-eu", "vela-proxy", sa("payments-api", "vela-project")),
		crb("dangling", "vela:does-not-exist", group("vela:tenant:payments")),
		crb("scale", "any-scale", group("scalers")),
		rb("payments-api", "rds", "ClusterRole", "vela:definitions:components:vela-system.aws-rds", sa("payments-api", "vela-project")),
		rb("payments-api", "cluster", "ClusterRole", "vela:clusters:prod-eu", sa("payments-api", "vela-project")),
		rb("payments-api", "env", "ClusterRole", "vela:envs:payments-api", rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Name: "vela-project"}),
		rb("payments-batch", "all", "ClusterRole", "vela:definitions:all", sa("payments-batch", "vela-project")),
	}
}

func TestLocalAgreesWithAPIServer(t *testing.T) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("KUBEBUILDER_ASSETS not set")
	}
	env := &envtest.Environment{}
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = env.Stop() }()
	sch := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(sch)
	c, err := client.New(cfg, client.Options{Scheme: sch})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, o := range fixtures() {
		if err := c.Create(ctx, o); err != nil {
			t.Fatal(err)
		}
	}
	api := ProjectSubject("payments-api", []string{"acme", "payments"})
	batch := ProjectSubject("payments-batch", []string{"acme", "payments"})
	other := Subject{User: "mallory", Groups: []string{"system:authenticated"}}
	use := func(sub Subject, group, resource, name, ns string) Request {
		return Request{Subject: sub, Verb: "use", Group: group, Resource: resource, Name: name, Namespace: ns}
	}
	cases := []struct {
		name string
		req  Request
		want bool
	}{
		{"tenant grant, cluster binding", use(api, "core.oam.dev", "componentdefinitions", "vela-system.webservice", "payments-api"), true},
		{"tenant grant reaches the other project", use(batch, "core.oam.dev", "componentdefinitions", "vela-system.webservice", "payments-batch"), true},
		{"project grant in its namespace", use(api, "core.oam.dev", "componentdefinitions", "vela-system.aws-rds", "payments-api"), true},
		{"project grant elsewhere", use(api, "core.oam.dev", "componentdefinitions", "vela-system.aws-rds", "payments-batch"), false},
		{"project grant with no namespace", use(api, "core.oam.dev", "componentdefinitions", "vela-system.aws-rds", ""), false},
		{"wrong name", use(api, "core.oam.dev", "componentdefinitions", "vela-system.k8s-objects", "payments-api"), false},
		{"wildcard rule, any name", use(batch, "core.oam.dev", "traitdefinitions", "vela-system.gateway", "payments-batch"), true},
		{"cluster-scoped resource, namespaced binding", use(api, "cluster.core.oam.dev", "virtualclusters", "prod-eu", "payments-api"), true},
		{"cluster-scoped resource, other namespace", use(api, "cluster.core.oam.dev", "virtualclusters", "prod-eu", "payments-batch"), false},
		{"SA subject with the binding's namespace", use(api, "access.oam.dev", "envs", "payments-api", "payments-api"), true},
		{"subresource", Request{Subject: api, Verb: "create", Group: "cluster.core.oam.dev", Resource: "clustergateways/proxy", Name: "prod-eu"}, true},
		{"subresource, other cluster", Request{Subject: api, Verb: "create", Group: "cluster.core.oam.dev", Resource: "clustergateways/proxy", Name: "prod-us"}, false},
		{"*/scale", Request{Subject: Subject{User: "s", Groups: s("scalers")}, Verb: "update", Group: "apps", Resource: "deployments/scale", Name: "x", Namespace: "a"}, true},
		{"*/scale is not the resource", Request{Subject: Subject{User: "s", Groups: s("scalers")}, Verb: "update", Group: "apps", Resource: "deployments", Name: "x", Namespace: "a"}, false},
		{"stranger", use(other, "core.oam.dev", "componentdefinitions", "vela-system.webservice", "payments-api"), false},
		{"verb mismatch", Request{Subject: api, Verb: "read", Group: "core.oam.dev", Resource: "componentdefinitions", Name: "vela-system.webservice", Namespace: "payments-api"}, false},
	}
	local, review := Local{Reader: c}, Review{Client: c}
	for _, tc := range cases {
		l, err := local.Decide(ctx, tc.req)
		if err != nil {
			t.Fatal(err)
		}
		r, err := review.Decide(ctx, tc.req)
		if err != nil {
			t.Fatal(err)
		}
		if l.Allowed != tc.want || r.Allowed != tc.want {
			t.Errorf("%s: want %v, local %v (%s), API server %v (%s)", tc.name, tc.want, l.Allowed, l, r.Allowed, r.Reason)
		}
	}
}
