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

package tenancy

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	clusterv1 "open-cluster-management.io/api/cluster/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestCheckBlueprint(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	quota := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "quota"}, Spec: v1beta1.ComponentDefinitionSpec{
		Workload: common.WorkloadTypeDescriptor{Type: "resourcequotas"},
		Schematic: &common.Schematic{CUE: &common.CUE{Template: `output: {
	apiVersion: "v1", kind: "ResourceQuota", metadata: name: context.name
	spec: hard: "limits.cpu": parameter.cpu
}
parameter: cpu: string`}}}}
	quota.Spec.Version = "1.0.0"
	e.create(quota)
	e.versioned(quota, "1.0.0", 1)
	base := &v1beta1.ComponentDefinition{}
	require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "cm"}, base))
	base.Spec.Version = "1.0.0"
	require.NoError(t, e.admin.Update(ctx, base))
	e.versioned(base, "1.0.0", 2)
	loose := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "loose"}, Spec: base.Spec}
	loose.Spec.Version = ""
	e.create(loose)
	e.defRevision(loose, 1)
	tenant := func(name string) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{AllowedDestinations: anywhere("local")}}
	}
	project := func(tenant, name string) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-" + tenant, Name: name}}
	}
	size := common.ApplicationComponent{Name: "size", Type: "quota", Properties: raw(`{"cpu":"$(parameter.cpu)"}`)}
	acme := tenant("acme")
	acme.Spec.Values = raw(`{"nosuch":{"a":1}}`)
	e.create(plane("a", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("shared", `{}`), cm("mine", `{}`))}),
		plane("b", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("shared", `{}`))}),
		plane("size", "1.0.0", `cpu: *"20" | string`, v1alpha1.PlaneScopes{Destination: scope(size)}),
		blueprint("good", "1.0.0", inBlueprint("a", "1.0.0")),
		blueprint("bad", "1.0.0", inBlueprint("a", "1.0.0"), inBlueprint("b", "1.0.0"), inBlueprint("size", "1.0.0")),
		acme, tenant("other"), project("acme", "web"), project("acme", "api"), project("other", "web"))
	e.pass()
	e.create(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "acme-web", Name: "mine"}})
	said := func(r *Report) []string {
		var out []string
		for _, f := range r.Findings {
			kind := "warning"
			if f.Problem {
				kind = "problem"
			}
			out = append(out, kind+" "+f.Tenant+" "+f.Plane+" "+strings.Join(f.Places, ",")+": "+f.Message)
		}
		return out
	}

	r, err := CheckBlueprint(ctx, e.admin, CheckOptions{Ref: v1alpha1.BlueprintRef{Name: "bad"}, Tenants: []string{"acme"}})
	require.NoError(t, err)
	require.ElementsMatch(t, []string{
		"problem acme b local/acme-api,local/acme-web: plane a makes the ConfigMap shared too",
		"problem acme a local/acme-web: the ConfigMap mine is there already and is not a plane's, so it is not taken over",
		"warning acme size local/acme-api,local/acme-web: the quota size limits cpu and nothing gives pods a default for it, so one that sets none is refused",
		"warning acme  : values for nosuch, which is not a plane of the blueprint",
	}, said(r))
	require.Equal(t, 2, r.Problems())
	require.Equal(t, 3, r.Places, "two projects and the Tenant's own, a project's own env not counted twice")
	require.Nil(t, e.cm("acme-api", "mine"), "nothing is made")

	r, err = CheckBlueprint(ctx, e.admin, CheckOptions{Ref: v1alpha1.BlueprintRef{Name: "good"}, Tenants: []string{"other"}})
	require.NoError(t, err)
	require.Empty(t, said(r))

	// A cluster that does not answer is asked once.
	asked := 0
	away := interceptor.NewClient(e.watching(), interceptor.Funcs{Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
		if o.GetObjectKind().GroupVersionKind().Kind == "ConfigMap" {
			asked++
			return apierrors.NewServiceUnavailable("apiserver not ready")
		}
		return c.Get(ctx, key, o, opts...)
	}})
	r, err = CheckBlueprint(ctx, away, CheckOptions{Ref: v1alpha1.BlueprintRef{Name: "good"}, Tenants: []string{"acme", "other"}})
	require.NoError(t, err)
	require.Equal(t, 1, asked)
	require.Contains(t, said(r), "warning   : cluster local does not answer, so what is there already was not looked at: apiserver not ready")
	require.Len(t, r.Findings, 2)

	_, err = CheckBlueprint(ctx, e.admin, CheckOptions{Ref: v1alpha1.BlueprintRef{Name: "good"}})
	require.ErrorContains(t, err, "no Tenant follows")
	_, err = CheckBlueprint(ctx, e.admin, CheckOptions{Ref: v1alpha1.BlueprintRef{Name: "good"}, Tenants: []string{"nobody"}})
	require.ErrorContains(t, err, "no Tenant nobody")

	// What it follows already is its own, and is not in its way.
	e.changeTenant("other", func(o *v1alpha1.Tenant) { o.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "good"} })
	require.NotNil(t, e.cm("other-web", "mine"))
	r, err = CheckBlueprint(ctx, e.admin, CheckOptions{Ref: v1alpha1.BlueprintRef{Name: "good"}})
	require.NoError(t, err)
	require.Equal(t, []string{"other"}, r.Tenants, "those that follow it, where none is named")
	require.Empty(t, said(r))

	// Not published yet: a blueprint and a plane from files.
	next := plane("b", "2.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("renamed", `{}`))})
	draft := blueprint("bad", "2.0.0", inBlueprint("b", "2.0.0"), inBlueprint("gone", "1.0.0"))
	r, err = CheckBlueprint(ctx, e.admin, CheckOptions{Blueprint: draft, Planes: []*v1alpha1.TenantPlane{next}, Tenants: []string{"other"}})
	require.NoError(t, err)
	require.Equal(t, []string{"problem other gone local/other-web,vela-tenant-other: plane vela-system/gone has no revision gone-v1.0.0"},
		[]string{strings.Replace(said(r)[0], "local/vela-tenant-other", "vela-tenant-other", 1)})
	// A definition with no version changes under a plane, published or in a file. One with a version is kept by publishing.
	unkept := func(name string) *v1alpha1.TenantPlane {
		a, b := cm(name, `{}`), cm(name+"-too", `{}`)
		a.Type, b.Type = "loose", "loose"
		return plane(name, "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(a, cm(name+"-kept", `{}`)), Destination: scope(b)})
	}
	e.create(unkept("out"))
	e.pass()
	r, err = CheckBlueprint(ctx, e.admin, CheckOptions{Blueprint: blueprint("loose", "1.0.0", inBlueprint("out", "1.0.0"), inBlueprint("file", "1.0.0")),
		Planes: []*v1alpha1.TenantPlane{unkept("file")}, Tenants: []string{"acme", "other"}})
	require.NoError(t, err)
	keeps := " keeps no version of component definition loose, so a change to it reaches Tenants with no new version of the plane"
	require.ElementsMatch(t, []string{"warning   : plane out" + keeps, "warning   : plane file" + keeps, "warning acme  : values for nosuch, which is not a plane of the blueprint"}, said(r))
	require.Zero(t, r.Problems())

	draft.Spec.Planes[0].DependsOn = []string{"nowhere"}
	_, err = CheckBlueprint(ctx, e.admin, CheckOptions{Blueprint: draft, Tenants: []string{"other"}})
	require.ErrorContains(t, err, "nowhere, which is not in the blueprint")
}

func (e *setupEnv) watching() client.WithWatch {
	c, err := client.NewWithWatch(e.cfg, client.Options{Scheme: e.scheme})
	require.NoError(e.t, err)
	return c
}

// Letting go is one write of the tracker however much there is, and a cluster that is no longer known holds nobody up.
func TestSetupLetsGo(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	e.create(plane("many", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(cm("a", `{}`), cm("b", `{}`), cm("c", `{}`))}),
		blueprint("standard", "1.0.0", inBlueprint("many", "1.0.0")),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{AllowedDestinations: anywhere("local"), BlueprintRef: &v1alpha1.BlueprintRef{Name: "standard"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "web"}})
	e.pass()
	rts := &v1beta1.ResourceTrackerList{}
	require.NoError(t, e.admin.List(ctx, rts))
	require.Len(t, rts.Items, 1)
	rt := &rts.Items[0]
	lost := *rt.Spec.ManagedResources[0].DeepCopy()
	lost.Cluster, lost.Name = "sold", "x"
	rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, lost)
	require.NoError(t, e.admin.Update(ctx, rt))

	require.NoError(t, clusterv1.Install(e.scheme))
	joined := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "sold", Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate"}}}
	e.create(joined)
	writes := 0
	c := interceptor.NewClient(e.watching(), interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			if name, _ := pkgmulticluster.ClusterFrom(ctx); name == "sold" {
				return errors.New(`failed to get server groups: an error on the server ("unknown") has prevented the request from succeeding`)
			}
			return c.Get(ctx, key, o, opts...)
		},
		Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			if _, ok := o.(*v1beta1.ResourceTracker); ok {
				writes++
			}
			return c.Update(ctx, o, opts...)
		}})
	e.setup.Client, e.setup.Clusters = c, &Reconciler{Client: c}
	o := e.tenant("acme")
	o.Spec.BlueprintRef = nil
	require.NoError(t, e.admin.Update(ctx, o))
	_, err := e.setup.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Name: "acme"}})
	require.NoError(t, err)
	require.Equal(t, 1, writes)
	require.NoError(t, e.admin.Get(ctx, client.ObjectKeyFromObject(rt), rt))
	require.Len(t, rt.Spec.ManagedResources, 1, "one that does not answer may yet")

	require.NoError(t, e.admin.Delete(ctx, joined))
	_, err = e.setup.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Name: "acme"}})
	require.NoError(t, err)
	require.NoError(t, e.admin.List(ctx, rts))
	require.Empty(t, rts.Items)
	require.Nil(t, e.tenant("acme").Status.Blueprint)
}
