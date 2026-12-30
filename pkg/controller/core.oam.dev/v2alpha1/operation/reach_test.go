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

package operation

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// roster decides that a user may operate on the clusters it lists for them, and notes what it was asked.
type roster struct {
	may   map[string][]string
	asked []access.Request
	down  error
}

func (r *roster) Decide(_ context.Context, req access.Request) (access.Decision, error) {
	r.asked = append(r.asked, req)
	if r.down != nil {
		return access.Decision{}, r.down
	}
	for _, c := range r.may[req.Subject.User] {
		if c == req.Name {
			return access.Decision{Allowed: true}, nil
		}
	}
	return access.Decision{}, nil
}

// reaches is what a step of op's gets for a request to cluster: "" when it is sent, or what it is refused with.
func reaches(t *testing.T, ctx context.Context, method, cluster string) (string, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(auth.ContextAsStepUser(ctx), method,
		"https://hub/apis/cluster.core.oam.dev/v1alpha1/clustergateways/"+cluster+"/proxy/api/v1/namespaces/team/configmaps", nil)
	require.NoError(t, err)
	wasSent := false
	resp, err := auth.NewImpersonatingRoundTripper(sent(func(*http.Request) { wasSent = true })).RoundTrip(req)
	if err != nil || resp == nil {
		require.Equal(t, err == nil, wasSent)
		return "", err
	}
	defer resp.Body.Close()
	require.False(t, wasSent)
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(raw), nil
}

func runBy(user string, clusters ...string) *v2alpha1.Operation {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "run-1", UID: "run-1"},
		Spec: v2alpha1.OperationSpec{Template: "run", Clusters: clusters, Invoker: &v2alpha1.OperationInvoker{User: user, Groups: []string{"crew"}}}}
	op.Status.Template = &v2alpha1.OperationTemplateSnapshot{Namespace: oam.SystemDefinitionNamespace}
	return op
}

func (h *hub) steps(t *testing.T, op *v2alpha1.Operation, decider access.Decider) context.Context {
	t.Helper()
	h.prepare(t)
	ctx, err := (&Reconciler{Client: h, APIReader: h, Decider: decider}).stepContext(context.Background(), op, nil, nil)
	require.NoError(t, err)
	return ctx
}

func TestAStepReachesTheClustersItsInvokerMayOperateOn(t *testing.T) {
	who := &roster{may: map[string][]string{"ann": {"east", "west"}}}
	ctx := newHub(t).steps(t, runBy("ann", localCluster, "east"), who)
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete} {
		for _, cluster := range []string{"east", "west"} {
			why, err := reaches(t, ctx, method, cluster)
			require.NoError(t, err)
			require.Empty(t, why, cluster)
		}
		why, err := reaches(t, ctx, method, "north")
		require.NoError(t, err)
		require.Contains(t, why, "ann may not operate on cluster north for team")
	}
	ask := func(cluster string) access.Request {
		return access.Request{Subject: access.Subject{User: "ann", Groups: []string{"crew"}}, Verb: access.VerbOperate,
			Group: "cluster.core.oam.dev", Resource: "virtualclusters", Name: cluster, Namespace: "team"}
	}
	require.Equal(t, []access.Request{ask("east"), ask("west"), ask("north")}, who.asked, "each once for as long as the steps go on")
}

func TestAnInvokerIsAskedAboutAgainOnceTheyLoseARole(t *testing.T) {
	for whose, op := range map[string]*v2alpha1.Operation{"another": runBy("ann", localCluster), "one it runs in": runBy("ann", "west")} {
		h, who := newHub(t), &roster{may: map[string][]string{"ann": {"west"}}}
		why, err := reaches(t, h.steps(t, op, who), http.MethodGet, "west")
		require.NoError(t, err)
		require.Empty(t, why, whose)
		who.may = nil
		why, err = reaches(t, h.steps(t, op, who), http.MethodGet, "west")
		require.NoError(t, err)
		require.Contains(t, why, "ann may not operate on cluster west for team", whose)
	}
}

func TestNotBeingAbleToAskIsNoRefusal(t *testing.T) {
	who := &roster{may: map[string][]string{"ann": {"west"}}, down: errors.New("away")}
	ctx := newHub(t).steps(t, runBy("ann", localCluster), who)
	_, err := reaches(t, ctx, http.MethodGet, "west")
	require.ErrorIs(t, err, who.down)
	who.down = nil
	why, err := reaches(t, ctx, http.MethodGet, "west")
	require.NoError(t, err)
	require.Empty(t, why, "it asks again")
}

func TestAuditOnlyTellsOfAClusterAStepMayNotReach(t *testing.T) {
	was := access.AccessMode
	t.Cleanup(func() { access.AccessMode = was })
	for mode, refused := range map[access.Mode]bool{access.ModeOff: true, access.ModeEnforce: true, access.ModeAudit: false} {
		access.AccessMode = mode
		why, err := reaches(t, newHub(t).steps(t, runBy("ann", localCluster), &roster{}), http.MethodPost, "west")
		require.NoError(t, err)
		require.Equal(t, refused, why != "", "%s: %s", mode, why)
	}
}

// shopIn is the Application shop, with its component db in clusters.
func shopIn(t *testing.T, clusters ...string) []client.Object {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop"},
		Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "db", Type: "db"}, {Name: "web", Type: "web"}}}}
	tracked := appkeeper.NewAppResourceTracker(app)
	rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeRoot)
	require.NoError(t, err)
	rt.SetLabels(tracked.TrackerLabels())
	for i, c := range clusters {
		// Each cluster holds another component: a change to one is held to the clusters of them all.
		mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: app.Spec.Components[i%2].Name}}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", "team", "db", c
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
	}
	return []client.Object{app, rt}
}

// TestAChangesOwnStepsReachOnlyWhereItIs has KubeVela, which starts those, be allowed everything: that is not what counts.
func TestAChangesOwnStepsReachOnlyWhereItIs(t *testing.T) {
	kubevela := "system:serviceaccount:vela-system:kubevela-vela-core"
	for name, c := range map[string]struct {
		change func(*v2alpha1.OperationSpec)
		reach  []string
		not    []string
	}{
		"a migration": {change: func(s *v2alpha1.OperationSpec) {
			s.Migration = &v2alpha1.OperationMove{}
			s.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "db"}
		}, reach: []string{"east", "west"}, not: []string{"north"}},
		"an addon's upgrade": {change: func(s *v2alpha1.OperationSpec) {
			s.Upgrade = &v2alpha1.OperationUpgraded{Clusters: []string{localCluster, "west"}}
		}, reach: []string{"west"}, not: []string{"east", "north"}},
		"an addon's removal": {change: func(s *v2alpha1.OperationSpec) {
			s.Removal = &v2alpha1.OperationRemoved{Addon: &v2alpha1.OperationRemovedAddon{Clusters: []string{"west"}}}
		}, reach: []string{"west"}, not: []string{"east", "north"}},
		"a Tenant's removal": {change: func(s *v2alpha1.OperationSpec) {
			in := func(clusters ...string) map[string]v2alpha1.OperationRemovedEnvironment {
				return map[string]v2alpha1.OperationRemovedEnvironment{"prod": {Clusters: clusters}}
			}
			s.Removal = &v2alpha1.OperationRemoved{Projects: []v2alpha1.OperationRemovedProject{{Environments: in("east")}, {Environments: in("west")}}}
		}, reach: []string{"east", "west"}, not: []string{"north"}},
		"the removal of what is nowhere": {change: func(s *v2alpha1.OperationSpec) {
			s.Removal = &v2alpha1.OperationRemoved{}
		}, not: []string{"east"}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHub(t, shopIn(t, "east", "west")...)
			who := &roster{may: map[string][]string{kubevela: {"east", "west", "north"}}}
			op := runBy(kubevela, localCluster)
			c.change(&op.Spec)
			why, err := reaches(t, h.steps(t, func() *v2alpha1.Operation {
				own := op.DeepCopy()
				own.Spec.Clusters = []string{"south"}
				return own
			}(), who), http.MethodPost, "south")
			require.NoError(t, err)
			require.Empty(t, why, "KubeVela chose where it runs")
			child := runBy(kubevela, localCluster)
			child.Name, child.UID = "run-1-child", "child"
			child.OwnerReferences = []metav1.OwnerReference{*metav1.NewControllerRef(op, v2alpha1.SchemeGroupVersion.WithKind(v2alpha1.OperationKind))}
			require.NoError(t, h.Client.Create(context.Background(), op.DeepCopy()))
			for whose, of := range map[string]*v2alpha1.Operation{"its own": op, "one it dispatches": child} {
				ctx := h.steps(t, of, who)
				for _, cluster := range c.reach {
					why, err := reaches(t, ctx, http.MethodPost, cluster)
					require.NoError(t, err)
					require.Empty(t, why, "%s, in %s", whose, cluster)
				}
				if whose != "its own" {
					// A child runs where the template says, which is not KubeVela's choice.
					of = of.DeepCopy()
					of.Spec.Clusters = c.not
					ctx = h.steps(t, of, who)
				}
				for _, cluster := range c.not {
					why, err := reaches(t, ctx, http.MethodPost, cluster)
					require.NoError(t, err)
					require.Contains(t, why, "nobody started it, so it may not reach cluster "+cluster, whose)
				}
			}
			require.Empty(t, who.asked)
		})
	}
}

func TestADispatchedOperationIsItsInvokers(t *testing.T) {
	h, who := newHub(t), &roster{may: map[string][]string{"ann": {"east", "west"}}}
	op, child := runBy("ann", localCluster), runBy("ann", "east")
	child.Name = "run-1-child"
	child.OwnerReferences = []metav1.OwnerReference{*metav1.NewControllerRef(op, v2alpha1.SchemeGroupVersion.WithKind(v2alpha1.OperationKind))}
	_, err := reaches(t, h.steps(t, child, who), http.MethodPost, "west")
	require.ErrorContains(t, err, "the Operation that dispatched it is not there", "nobody can tell whose it is")
	require.NoError(t, h.Client.Create(context.Background(), op.DeepCopy()))
	for cluster, want := range map[string]string{"east": "", "west": "", "north": "ann may not operate on cluster north for team"} {
		why, err := reaches(t, h.steps(t, child, who), http.MethodPost, cluster)
		require.NoError(t, err)
		if want == "" {
			require.Empty(t, why, cluster)
		} else {
			require.Contains(t, why, want)
		}
	}
}

func TestAnOperationOfNoTargetReadsWhereItRuns(t *testing.T) {
	ctx := newHub(t).steps(t, runBy("ann", localCluster, "east"), &roster{})
	reads := func(cluster, namespace string) error {
		return renderscope.CheckRead(ctx, renderscope.Target{Cluster: cluster, Namespace: namespace, Name: "a", Namespaced: true, GroupKind: schema.GroupKind{Kind: "ConfigMap"}})
	}
	require.NoError(t, reads(localCluster, "team"))
	require.NoError(t, reads("east", "team"))
	require.ErrorContains(t, reads("east", "others"), "may not read")
	require.ErrorContains(t, reads("west", "team"), "may not read")
}

func to(kind, namespace, name string) oamprovidertypes.AccessTo {
	return oamprovidertypes.AccessTo{Kind: kind, Namespace: namespace, Name: name}
}

func TestAStepIsToldWhatItsInvokerMayDo(t *testing.T) {
	const cluster, app, tmpl = oamprovidertypes.AccessToCluster, oamprovidertypes.AccessToApplication, oamprovidertypes.AccessToOperationTemplate
	who := &roster{may: map[string][]string{"ann": {"west", "shop", "vela-system.backup"}}}
	ctx := newHub(t).steps(t, runBy("ann", localCluster), who)
	may := oamprovidertypes.RuntimeParamsFrom(ctx).Access
	for what, want := range map[oamprovidertypes.AccessTo]string{
		to(cluster, "", "west"):            "",
		to(cluster, "", "north"):           "ann may not operate on cluster north for team",
		to(app, "", "shop"):                "",
		to(app, "", "billing"):             "ann may not operate on Application billing in team",
		to(tmpl, "vela-system", "backup"):  "",
		to(tmpl, "vela-system", "restore"): "ann may not run OperationTemplate vela-system/restore for team",
		to(tmpl, "team", "backup"):         "ann may not run OperationTemplate team/backup for team",
	} {
		got, err := may(what)
		require.NoError(t, err)
		require.Equal(t, want, got, what)
	}
	asked := len(who.asked)
	require.Contains(t, who.asked, access.Request{Subject: access.Subject{User: "ann", Groups: []string{"crew"}}, Verb: access.VerbInvoke,
		Group: "core.oam.dev", Resource: "operationtemplates", Name: "vela-system.backup", Namespace: "team"})
	require.Contains(t, who.asked, access.Request{Subject: access.Subject{User: "ann", Groups: []string{"crew"}}, Verb: access.VerbOperate,
		Group: "core.oam.dev", Resource: "applications", Name: "shop", Namespace: "team"})
	why, err := reaches(t, ctx, http.MethodPost, "north")
	require.NoError(t, err)
	require.Contains(t, why, "ann may not operate on cluster north for team")
	require.Len(t, who.asked, asked, "the client goes by the same answer")
}

func TestAStepOfAChangeIsToldWhereItMayGo(t *testing.T) {
	const cluster, app, tmpl = oamprovidertypes.AccessToCluster, oamprovidertypes.AccessToApplication, oamprovidertypes.AccessToOperationTemplate
	kubevela := "system:serviceaccount:vela-system:kubevela-vela-core"
	who := &roster{may: map[string][]string{kubevela: {"north", "billing", "vela-system.restore"}}}
	op := runBy(kubevela, localCluster)
	op.Spec.Migration = &v2alpha1.OperationMove{}
	op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "db"}
	op.Status.ChildTemplates = []v2alpha1.OperationTemplateSnapshot{{Namespace: "vela-system", Name: "backup"}}
	may := oamprovidertypes.RuntimeParamsFrom(newHub(t, shopIn(t, "east", "west")...).steps(t, op, who)).Access
	for what, allowed := range map[oamprovidertypes.AccessTo]bool{
		to(cluster, "", localCluster): true, to(cluster, "", "west"): true, to(cluster, "", "north"): false,
		to(app, "", "shop"): true, to(app, "", "billing"): false,
		to(tmpl, "vela-system", "backup"): true, to(tmpl, "team", "backup"): false, to(tmpl, "vela-system", "restore"): false,
	} {
		why, err := may(what)
		require.NoError(t, err)
		require.Equal(t, allowed, why == "", "%v: %s", what, why)
		if !allowed {
			require.Contains(t, why, "nobody started it")
		}
	}
	require.Empty(t, who.asked)
}

func TestAuditAnswersYes(t *testing.T) {
	was := access.AccessMode
	t.Cleanup(func() { access.AccessMode = was })
	access.AccessMode = access.ModeAudit
	why, err := oamprovidertypes.RuntimeParamsFrom(newHub(t).steps(t, runBy("ann", localCluster), &roster{})).Access(to(oamprovidertypes.AccessToApplication, "", "shop"))
	require.NoError(t, err)
	require.Empty(t, why)
}

func TestWhoeverRestartedItIsAskedAbout(t *testing.T) {
	op := runBy("ann", localCluster)
	op.Status.Restarted = &v2alpha1.OperationRestarted{OperationInvoker: v2alpha1.OperationInvoker{User: "bob"}}
	ctx := newHub(t).steps(t, op, &roster{may: map[string][]string{"ann": {"west"}, "bob": {"east"}}})
	why, err := reaches(t, ctx, http.MethodGet, "east")
	require.NoError(t, err)
	require.Empty(t, why)
	why, err = reaches(t, ctx, http.MethodGet, "west")
	require.NoError(t, err)
	require.Contains(t, why, "bob may not operate on cluster west for team")
}
