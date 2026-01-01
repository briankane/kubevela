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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	clienttesting "k8s.io/client-go/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
)

// placesHub has the clusters gpus-a in eu and gpus-b in us, which are the pool gpus with one that is not connected and one
// that is leaving, and the shared infrastructure vpc-eu. An Operation succeeds as soon as it is made.
type placesHub struct {
	*rolloutHub
	made []*v2alpha1.Operation
	// refuse has the hub refuse an Operation that is not made in a role.
	refuse bool
	// refuseRole has it refuse one made in a role too.
	refuseRole bool
}

func newPlacesHub(t *testing.T) *placesHub {
	t.Helper()
	was := openViews
	t.Cleanup(func() { openViews = was })
	openViews = func(velaargs.Args) (dynamic.Interface, error) { return nil, errViewsNotServed }
	h := &placesHub{rolloutHub: poolHub(func(p *v1beta1.ClusterPool) {
		p.Status.Members = append(p.Status.Members, v1beta1.ClusterPoolMember{Name: "gpus-new"}, v1beta1.ClusterPoolMember{Name: "gpus-old", Phase: v1beta1.PoolMemberLeaving})
	})}
	ctx := context.Background()
	add := func(o client.Object) { require.NoError(t, h.Client.Create(ctx, o)) }
	for name, region := range map[string]string{"gpus-a": "eu", "gpus-b": "us", "gpus-old": "eu"} {
		add(&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "region": region}}})
	}
	add(&v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "vpc-ops"}})
	in := func(name, cue string, attach v2alpha1.OperationAttach) {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Spec: v2alpha1.OperationTemplateSpec{Description: name + " it", Attach: attach}}
		if cue != "" {
			tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: cue}
		}
		add(tmpl)
	}
	none := v2alpha1.OperationAttachScopeNone
	in("diagnose", "", v2alpha1.OperationAttach{Scope: none, ClusterSelector: &metav1.LabelSelector{}})
	in("eu-only", "parameter: {reason: string, days: *3 | int}", v2alpha1.OperationAttach{Scope: none, ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}})
	in("ap-only", "", v2alpha1.OperationAttach{Scope: none, ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"region": "ap"}}})
	in("on-hub", "", v2alpha1.OperationAttach{Scope: none})
	in("backup", "", v2alpha1.OperationAttach{})
	in("rotate", "", v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}})
	in("export", "", v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}})
	h.Client = interceptor.NewClient(h.Client.(client.WithWatch), interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			op, ok := o.(*v2alpha1.Operation)
			if !ok {
				return c.Create(ctx, o, opts...)
			}
			if h.refuse && !h.role || h.refuseRole {
				return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: "operations"}, op.Name, nil)
			}
			if err := c.Create(ctx, op, opts...); err != nil {
				return err
			}
			if (&client.CreateOptions{}).ApplyOptions(opts).DryRun == nil {
				h.made = append(h.made, op.DeepCopy())
			}
			return nil
		},
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			err := c.Get(ctx, key, o, opts...)
			if op, ok := o.(*v2alpha1.Operation); ok {
				op.Status.Phase = v2alpha1.OperationPhaseSucceeded
			}
			return err
		},
	})
	return h
}

func (h *placesHub) op(t *testing.T, args ...string) (out, errOut string, err error) {
	t.Helper()
	return asScript(t, h.rolloutHub, NewOperationCommand, "", args...)
}

func TestAnOperationRunsOnClusters(t *testing.T) {
	for name, tc := range map[string]struct {
		args     string
		clusters []string
		labels   map[string]string
		says     []string
	}{
		"a cluster":                         {"diagnose --cluster-target gpus-a", []string{"gpus-a"}, nil, nil},
		"a pool, without what is not there": {"diagnose --pool gpus", []string{"gpus-a", "gpus-b"}, map[string]string{"cluster.oam.dev/pool": "gpus"}, []string{"gpus-new", "not connected yet", "gpus-old", "being deleted"}},
		"those of it that a template is for": {"eu-only --pool gpus --set reason=x", []string{"gpus-a"}, map[string]string{"cluster.oam.dev/pool": "gpus"},
			[]string{"gpus-b", "not one the operation is for"}},
		"those of it that are named":        {"diagnose --pool gpus --clusters gpus-b", []string{"gpus-b"}, map[string]string{"cluster.oam.dev/pool": "gpus"}, nil},
		"those of it that a label matches":  {"diagnose --pool gpus --clusters region=us", []string{"gpus-b"}, map[string]string{"cluster.oam.dev/pool": "gpus"}, nil},
		"shared infrastructure, on the hub": {"on-hub --shared vpc-ops", []string{"local"}, map[string]string{"cluster.oam.dev/infrastructure": "vpc-ops"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			h := newPlacesHub(t)
			out, errOut, err := h.op(t, append([]string{"run"}, strings.Fields(tc.args)...)...)
			require.NoError(t, err, errOut)
			require.Len(t, h.made, 1)
			op := h.made[0]
			require.Equal(t, "vela-system", op.Namespace)
			require.Nil(t, op.Spec.Target)
			require.Equal(t, tc.clusters, op.Spec.Clusters)
			require.Equal(t, tc.labels, op.Labels)
			for _, s := range tc.says {
				require.Contains(t, out, s)
			}
		})
	}
}

func TestAnOperationOfAClusterHasItForItsTarget(t *testing.T) {
	h := newPlacesHub(t)
	_, errOut, err := h.op(t, "run", "rotate", "--cluster-target", "gpus-a")
	require.NoError(t, err, errOut)
	require.Len(t, h.made, 1)
	op := h.made[0]
	require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "gpus-a"}, op.Spec.Target)
	require.Equal(t, []string{"gpus-a"}, op.Spec.Clusters)
	for _, n := range operationNeeds(op, "vela-system", "irreversible") {
		require.NotEqual(t, "applications", n.Resource)
	}
}

func TestWhatDoesNotGoWithAPlaceIsRefused(t *testing.T) {
	h := newPlacesHub(t)
	for args, want := range map[string]struct {
		code int
		says string
	}{
		"diagnose --pool gpus --shared vpc-ops":              {ui.CodeUsage, "--pool and --shared can't be used together"},
		"diagnose --pool gpus --app x":                       {ui.CodeUsage, "--app and --pool can't be used together"},
		"diagnose --pool=":                                   {ui.CodeUsage, "--pool must not be empty"},
		"diagnose --cluster-target gpus-a --clusters gpus-b": {ui.CodeUsage, "leave it out with --cluster-target"},
		"backup --pool gpus":                                 {ui.CodeUsage, "backup runs against a component of an Application, not on pool"},
		"on-hub --cluster-target gpus-a":                     {ui.CodeUsage, "on-hub does not say which clusters it is for"},
		"rotate --pool gpus":                                 {ui.CodeUsage, "rotate runs against one cluster: name it with --cluster-target"},
		"rotate --shared vpc-ops":                            {ui.CodeUsage, "rotate runs against one cluster: name it with --cluster-target"},
		"rotate":                                             {ui.CodeFailed, "rotate runs against one cluster: name it with --cluster-target"},
		"export --cluster-target gpus-a":                     {ui.CodeFailed, "export is not run by hand: KubeVela runs it when a cluster is deleted or its blueprint upgraded"},
		"diagnose --pool nope":                               {ui.CodeFailed, "there is no pool nope in namespace vela-system"},
		"diagnose --cluster-target nope":                     {ui.CodeFailed, "there is no cluster nope in namespace vela-system"},
		"diagnose --shared nope":                             {ui.CodeFailed, "there is no shared infrastructure nope in namespace vela-system"},
		"diagnose --pool gpus --clusters eu":                 {ui.CodeFailed, "pool gpus has no cluster eu"},
		"diagnose --pool gpus --clusters region=ap":          {ui.CodeFailed, "no cluster of pool gpus matches --clusters region=ap"},
		"ap-only --pool gpus":                                {ui.CodeFailed, "there is no cluster of pool gpus to run it on"},
		"--pool gpus":                                        {ui.CodeUsage, "vela op run <template>"},
		"eu-only --pool gpus --set reason=x --param days=2":  {ui.CodeUsage, "not with both"},
	} {
		t.Run(args, func(t *testing.T) {
			_, _, err := h.op(t, append([]string{"run"}, strings.Fields(args)...)...)
			exits(t, want.code, err, want.says)
		})
	}
	require.Empty(t, h.made)
}

func TestWhatMayBeRunOnAPlaceIsListed(t *testing.T) {
	h := newPlacesHub(t)
	for args, want := range map[string][]string{
		"--cluster-target gpus-a": {"diagnose", "eu-only", "rotate"},
		"--cluster-target gpus-b": {"diagnose"},
		"--pool gpus":             {"diagnose", "eu-only"},
		"--shared vpc-ops":        {"diagnose", "on-hub"},
	} {
		out, _, err := h.op(t, append([]string{"list"}, strings.Fields(args)...)...)
		require.NoError(t, err)
		var names []string
		for _, l := range strings.Split(strings.TrimSpace(out), "\n")[1:] {
			names = append(names, strings.Fields(l)[0])
		}
		require.Equal(t, want, names, args)
	}
}

func TestRenderSaysWhatARunOnAPoolIs(t *testing.T) {
	h := newPlacesHub(t)
	out, _, err := h.op(t, "render", "diagnose", "--pool", "gpus")
	require.NoError(t, err)
	require.Contains(t, out, "cluster.oam.dev/pool: gpus")
	require.Contains(t, out, "- gpus-b")
	require.Empty(t, h.made)
}

func TestARunOnClustersNamesTheRoleItNeeds(t *testing.T) {
	h := newPlacesHub(t)
	h.refuse = true
	s := lends(t, h.rolloutHub, "", clusterAdmin)
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool { return !h.role && a.Verb == "operate" }
	_, _, err := h.op(t, "run", "diagnose", "--cluster-target", "gpus-a", "--params", "password=hunter2")
	exits(t, ui.CodeNotPermitted, err, "you may not operate virtualclusters gpus-a in vela-system. This would work:\n")
	require.True(t, strings.HasPrefix(err.Error(), "you may not"), err)
	require.Contains(t, err.Error(), "operation run diagnose --cluster-target gpus-a --params password=... --as-role vela-system/cluster-admin --reason ...")
	require.NotContains(t, err.Error(), "hunter2")
	require.Empty(t, s.sessions)
	require.Empty(t, h.made)

	_, errOut, err := h.op(t, "run", "diagnose", "--cluster-target", "gpus-a", "--as-role", "vela-system/cluster-admin", "--reason", "INC-1")
	require.NoError(t, err, errOut)
	require.Equal(t, 1, strings.Count(errOut, "Using cluster-admin in vela-system until "), errOut)
	require.Len(t, h.made, 1)
}

// Whoever may not ask what may be run is lent a role before anything else.
func TestARunLooksForTemplatesInTheRole(t *testing.T) {
	h := newPlacesHub(t)
	lends(t, h.rolloutHub, "", clusterAdmin)
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool { return !h.role && a.Resource == "operationtemplates" }
	views := operationViews(t)
	views.(*dynamicfake.FakeDynamicClient).PrependReactor("list", "*", func(clienttesting.Action) (bool, runtime.Object, error) {
		if h.role {
			return true, nil, apierrors.NewNotFound(schema.GroupResource{}, "")
		}
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "vela.oam.dev", Resource: "operationtemplates"}, "", nil)
	})
	openViews = func(velaargs.Args) (dynamic.Interface, error) { return views, nil }
	_, _, err := h.op(t, "run", "diagnose", "--pool", "gpus")
	exits(t, ui.CodeNotPermitted, err, "you may not list operationtemplates in vela-system. This would work:\n")
	_, errOut, err := h.op(t, "run", "diagnose", "--pool", "gpus", "--as-role", "vela-system/cluster-admin", "--reason", "INC-1")
	require.NoError(t, err, errOut)
	require.Len(t, h.made, 1)
}

// A role taken to find the template may still not be enough for the run.
func TestARoleThatMayNotRunItSaysWhatIsMissing(t *testing.T) {
	h := newPlacesHub(t)
	lends(t, h.rolloutHub, "", clusterAdmin)
	h.refuseRole = true
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool { return a.Verb == "operate" }
	run := []string{"run", "diagnose", "--pool", "gpus", "--as-role", "vela-system/cluster-admin", "--reason", "INC-1"}
	_, _, err := h.op(t, run...)
	exits(t, ui.CodeNotPermitted, err, "vela-system/cluster-admin does not let you operate virtualclusters")

	views := operationViews(t)
	views.(*dynamicfake.FakeDynamicClient).PrependReactor("list", "*", func(clienttesting.Action) (bool, runtime.Object, error) {
		if h.role {
			return true, nil, apierrors.NewNotFound(schema.GroupResource{}, "")
		}
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "vela.oam.dev", Resource: "operationtemplates"}, "", nil)
	})
	h.role = false
	openViews = func(velaargs.Args) (dynamic.Interface, error) { return views, nil }
	_, _, err = h.op(t, run...)
	exits(t, ui.CodeNotPermitted, err, "vela-system/cluster-admin does not let you operate virtualclusters gpus-b")
	require.Empty(t, h.made)
}

// Where no role would help, what the hub said is what is told.
func TestARefusedRunThatNoRoleHelpsSaysWhy(t *testing.T) {
	h := newPlacesHub(t)
	h.refuse = true
	lends(t, h.rolloutHub, "")
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool { return a.Verb == "invoke" }
	_, _, err := h.op(t, "run", "diagnose", "--cluster-target", "gpus-a")
	exits(t, ui.CodeNotPermitted, err, `operations.core.oam.dev "diagnose-gpus-a-`)
}

func TestAPersonPicksAnOperationAndFillsItIn(t *testing.T) {
	h := newPlacesHub(t)
	_, screen, err := asPerson(t, h.rolloutHub, NewOperationCommand, []string{"2", "checking", "7"}, "run", "--pool", "gpus")
	require.NoError(t, err, screen)
	require.Len(t, h.made, 1)
	require.Equal(t, "eu-only", h.made[0].Spec.Template)
	require.JSONEq(t, `{"reason":"checking","days":7}`, string(h.made[0].Spec.Parameters.Raw))
	require.Contains(t, strings.Join(strings.Fields(screen), " "), "run eu-only --pool gpus --set days=7 --set reason=checking")
}
