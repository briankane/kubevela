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

package clusterrollout

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/yaml"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// world is a hub whose SpokeClusters do as their blueprint's controller would have them.
type world struct {
	*testing.T
	client.Client
	r *Reconciler
	// broken are the clusters that do not get healthy on standard-v2.0.0.
	broken map[string]bool
	// denied are the clusters that neither ann, who may update the others, nor bea, who may operate them, has a right to.
	denied map[string]bool
	// wrote is who wrote each ConfigMap that a step wrote.
	wrote map[string]string
	// made is how many rollouts were created without a UID.
	made int
}

const (
	twoWaves = `
- {name: canary, type: roll-clusters, properties: {matchLabels: {tier: canary}}}
- {name: rest, type: roll-clusters}
- {name: undo, type: undo-rollout, if: status.canary.failed || status.rest.failed}`
	approved = `
- {name: canary, type: roll-clusters, properties: {matchLabels: {tier: canary}}}
- {name: smoke, type: smoke-test}
- {name: approve, type: suspend}
- {name: rest, type: roll-clusters, properties: {batchSize: 1}}
- {name: undo, type: undo-rollout, if: status.canary.failed || status.rest.failed}`
)

// smokeTest is a step that writes to the hub, as whoever the steps run as.
const smokeTest = `
import "vela/kube"

template: {}
apply: kube.#Apply & {$params: value: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: context.stepName, namespace: context.namespace}, data: rollout: context.name}}
parameter: {}
`

// eachTier starts a rollout for each tier at once, and then waits for all of them.
const eachTier = `
import "vela/fleet"

template: {}
start: {for t in parameter.tiers {(t): fleet.#StartRollout & {$params: {blueprint: parameter.blueprint, matchLabels: tier: t}}}}
wait: {for t in parameter.tiers {(t): fleet.#WaitRollout & {$params: name: start[t].$returns.name}}}
parameter: {tiers: [...string], blueprint: *"standard" | string}
`

// eachBlueprint starts a rollout of each blueprint that the running one lists, and waits for none.
const eachBlueprint = `
import "vela/fleet"

template: {}
of: fleet.#CurrentRollout & {$params: {}}
start: {for b in of.$returns.blueprints {(b.name): fleet.#StartRollout & {$params: blueprint: b.name}}}
parameter: {}
`

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, authorizationv1.AddToScheme, v1alpha1.AddToScheme, v1beta1.AddToScheme, v2alpha1.AddToScheme} {
		require.NoError(t, add(s))
	}
	return s
}

// published are the blueprint and the step types that a hub has.
func published(t *testing.T) []client.Object {
	t.Helper()
	objs := []client.Object{&v1beta1.ClusterBlueprint{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "standard"}, Status: v1alpha1.PublishedStatus{LatestRevision: "standard-v2.0.0"}}}
	for name, version := range map[string]string{"standard-v1.0.0": "1.0.0", "standard-v2.0.0": "2.0.0", "edge-v1.0.0": "1.0.0"} {
		objs = append(objs, &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name}, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: version, Hash: "x"}})
	}
	for _, name := range []string{v1beta1.RollClustersStepType, v1beta1.UndoRolloutStepType, "start-cluster-rollout"} {
		raw, err := os.ReadFile("../../../charts/vela-core/definitions/" + name + ".yaml")
		require.NoError(t, err)
		def := struct {
			Spec v1beta1.WorkflowStepDefinitionSpec `json:"spec"`
		}{}
		// The chart templates the namespace.
		require.NoError(t, yaml.Unmarshal(regexp.MustCompile(`(?m)^.*\{\{.*\}\}.*\n`).ReplaceAll(raw, nil), &def))
		objs = append(objs, installed("vela-system", name, def.Spec.Schematic.CUE.Template)...)
	}
	objs = append(objs, installed("vela-system", "each-tier", eachTier)...)
	objs = append(objs, installed("vela-system", "each-blueprint", eachBlueprint)...)
	return append(objs, installed("infra", "smoke-test", smokeTest)...)
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{T: t, broken: map[string]bool{}, denied: map[string]bool{}, wrote: map[string]string{}}
	w.Client = fake.NewClientBuilder().WithScheme(newScheme(t)).WithObjects(published(t)...).WithStatusSubresource(&v1beta1.ClusterRollout{}, &v1beta1.SpokeCluster{}, &v1beta1.SharedInfrastructure{}, &v2alpha1.Operation{}).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			switch o := o.(type) {
			case *authorizationv1.SubjectAccessReview:
				a := o.Spec.ResourceAttributes
				update := o.Spec.User == "ann" && a.Verb == "update" && a.Group == v1beta1.Group && a.Resource == "spokeclusters"
				operate := o.Spec.User == "bea" && a.Verb == "operate" && a.Group == "cluster.core.oam.dev" && a.Resource == "virtualclusters"
				o.Status.Allowed = (update || operate) && a.Namespace == "infra" && !w.denied[a.Name]
				return nil
			default:
				who := "KubeVela"
				if u, ok := auth.NamedUserFrom(ctx); ok {
					who = u.GetName()
				}
				w.wrote[o.GetName()] = who
				if op, ok := o.(*v2alpha1.Operation); ok {
					op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who}
				}
			}
			if ro, ok := o.(*v1beta1.ClusterRollout); ok && ro.UID == "" {
				w.made++
				ro.UID = types.UID(fmt.Sprintf("%s-%d", ro.Name, w.made))
			}
			return c.Create(ctx, o, opts...)
		}}).Build()
	w.populate()
	return w
}

// populate has the hub's clusters join, and the steps' compiler read nothing but what is on it.
func (w *world) populate() {
	w.Helper()
	external, watched, was := cuex.EnableExternalPackageForDefaultCompiler, cuex.EnableExternalPackageWatchForDefaultCompiler, opoperation.DefaultServiceAccount
	cuex.EnableExternalPackageForDefaultCompiler, cuex.EnableExternalPackageWatchForDefaultCompiler, opoperation.DefaultServiceAccount = false, false, ""
	w.Cleanup(func() {
		cuex.EnableExternalPackageForDefaultCompiler, cuex.EnableExternalPackageWatchForDefaultCompiler, opoperation.DefaultServiceAccount = external, watched, was
	})
	singleton.KubeClient.Set(w.Client)
	w.r = &Reconciler{Admission: true}
	for name, tier := range map[string]string{"c1": "canary", "p1": "prod", "p2": "prod"} {
		w.join(name, tier, "standard", "standard-v1.0.0")
	}
	w.join("other", "canary", "edge", "edge-v1.0.0")
	w.obey()
}

func installed(ns, name, cue string) []client.Object {
	def := v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
	def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: cue}}
	rev := &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name + "-v1"}}
	rev.Spec.DefinitionType, rev.Spec.WorkflowStepDefinition = common.WorkflowStepType, def
	live := def.DeepCopy()
	live.Status.LatestRevision = &common.Revision{Name: rev.Name, Revision: 1}
	return []client.Object{live, rev}
}

func (w *world) join(name, tier, blueprint, revision string) {
	w.Helper()
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name, UID: types.UID(name + revision), Labels: map[string]string{"tier": tier}}}
	sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: blueprint}
	sc.Spec.Credential = v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeCredentialProvider, CredentialProvider: &v1beta1.CredentialProviderCredential{Name: "x"}}
	require.NoError(w, w.Create(context.Background(), sc))
	sc.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: blueprint, Revision: revision}
	sc.Status.Connection = v1beta1.ConnectionStateConnected
	require.NoError(w, w.Status().Update(context.Background(), sc))
}

func (w *world) get(name string) *v1beta1.SpokeCluster {
	w.Helper()
	sc := &v1beta1.SpokeCluster{}
	require.NoError(w, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: name}, sc))
	return sc
}

func (w *world) change(name string, how func(sc *v1beta1.SpokeCluster)) {
	w.Helper()
	sc := w.get(name)
	how(sc)
	status := sc.Status.DeepCopy()
	require.NoError(w, w.Update(context.Background(), sc))
	sc.Status = *status
	require.NoError(w, w.Status().Update(context.Background(), sc))
}

// obey has every connected cluster sent what it is assigned.
func (w *world) obey() {
	w.Helper()
	var list v1beta1.SpokeClusterList
	require.NoError(w, w.List(context.Background(), &list))
	for i := range list.Items {
		if list.Items[i].Status.Connection != v1beta1.ConnectionStateConnected {
			continue
		}
		w.change(list.Items[i].Name, func(sc *v1beta1.SpokeCluster) {
			sc.Status.DispatchedRevision, sc.Status.Health = sc.Assigned(), &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
			if w.broken[sc.Name] && sc.Status.DispatchedRevision == "standard-v2.0.0" {
				sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing, Message: "plane network: component edge"}
			}
		})
	}
}

// late has the time of whatever was moved run out.
func (w *world) late() {
	w.Helper()
	for _, name := range []string{"c1", "p1", "p2"} {
		w.change(name, func(sc *v1beta1.SpokeCluster) {
			if r := sc.Status.Rollout; r != nil && r.MovedAt != nil {
				r.MovedAt = &metav1.Time{Time: r.MovedAt.Add(-time.Hour)}
			}
		})
	}
}

// begin creates a rollout of standard by ann. steps are YAML, or "" for the default.
func (w *world) begin(name, steps string, change ...func(ro *v1beta1.ClusterRollout)) *v1beta1.ClusterRollout {
	w.Helper()
	ro := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name, UID: types.UID(name)},
		Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "standard"}, Invoker: &v1beta1.ClusterRolloutInvoker{User: "ann"}}}
	if steps != "" {
		ro.Spec.Workflow = &v1beta1.ClusterRolloutWorkflow{}
		require.NoError(w, yaml.UnmarshalStrict([]byte(steps), &ro.Spec.Workflow.Steps))
	}
	for _, c := range change {
		c(ro)
	}
	require.NoError(w, w.Create(context.Background(), ro))
	return ro
}

// look reconciles ro, and reads it again.
func (w *world) look(ro *v1beta1.ClusterRollout, times int) {
	w.Helper()
	w.r.Client, w.r.APIReader, w.r.StepClient = w.Client, w.Client, w.Client
	for range times {
		_, err := w.r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(ro)})
		require.NoError(w, err)
	}
	w.reread(ro)
}

func (w *world) reread(ro *v1beta1.ClusterRollout) {
	w.Helper()
	fresh := &v1beta1.ClusterRollout{}
	require.NoError(w, w.Get(context.Background(), client.ObjectKeyFromObject(ro), fresh))
	*ro = *fresh
}

// pass has ro looked at, and the clusters obey, times over.
func (w *world) pass(ro *v1beta1.ClusterRollout, times int) {
	w.Helper()
	for range times {
		w.look(ro, 1)
		w.obey()
	}
}

// until passes until ro is over.
func (w *world) until(ro *v1beta1.ClusterRollout) {
	w.Helper()
	for i := 0; i < 20 && !ro.Over(); i++ {
		w.pass(ro, 1)
	}
	require.True(w, ro.Over(), "%s: %s", ro.Status.Phase, ro.Status.Message)
}

func (w *world) ask(ro *v1beta1.ClusterRollout, action v1beta1.ClusterRolloutAction, step string) {
	w.Helper()
	ro.Status.Request = &v1beta1.ClusterRolloutRequest{Action: action, Step: step, By: "bob"}
	require.NoError(w, w.Status().Update(context.Background(), ro))
}

// on is the revision each cluster is to be on.
func (w *world) on() string {
	w.Helper()
	var out []string
	for _, name := range []string{"c1", "p1", "p2"} {
		out = append(out, strings.TrimSuffix(strings.TrimPrefix(w.get(name).Assigned(), "standard-v"), ".0.0"))
	}
	return strings.Join(out, " ")
}

// says is what a step of ro says.
func says(ro *v1beta1.ClusterRollout, name string) string {
	for _, s := range ro.Status.Workflow.Steps {
		if s.Name == name {
			return s.Message
		}
	}
	return ""
}

// stand is how ro's record has its clusters.
func stand(ro *v1beta1.ClusterRollout) string {
	var out []string
	for _, c := range ro.Status.Clusters {
		s := c.Name + "=" + string(c.Status)
		if c.PutBack {
			s += "/back"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

func TestARolloutGoesAStepAtATime(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 3)
	require.Equal(t, "2 1 1", w.on(), "the second step waits for the first's clusters to be healthy")
	require.Equal(t, v1beta1.RolloutProgressing, ro.Status.Phase)
	require.Contains(t, ro.Status.Message, "step canary: 0 on standard-v2.0.0; c1: waiting to receive standard-v2.0.0")
	require.Equal(t, "standard-v2.0.0", ro.Status.TargetRevision)
	require.Equal(t, "c1=Moving p1=Waiting p2=Waiting", stand(ro))
	require.Equal(t, metav1.ConditionUnknown, meta.FindStatusCondition(ro.Status.Conditions, v1beta1.ConditionRolloutSucceeded).Status)
	in := w.get("p1").Status.Rollout
	require.Equal(t, v1beta1.SpokeClusterRollout{Name: "r", UID: "r", From: "standard-v1.0.0", To: "standard-v2.0.0"}, *in)
	w.obey()
	w.pass(ro, 1)
	require.Equal(t, "2 2 2", w.on())
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "3 clusters updated to standard-v2.0.0", ro.Status.Message)
	require.Equal(t, "c1=Moved p1=Moved p2=Moved", stand(ro))
	require.Equal(t, v1beta1.ClusterRolloutCounts{Total: 3, Updated: 3}, *ro.Status.Counts)
	require.True(t, meta.IsStatusConditionTrue(ro.Status.Conditions, v1beta1.ConditionRolloutSucceeded))
	require.NotNil(t, ro.Status.CompletionTime)
	c := ro.Status.Clusters[0]
	require.Equal(t, []string{"canary", "standard-v1.0.0", "standard-v2.0.0"}, []string{c.Step, c.From, c.To})
	require.NotNil(t, c.MovedAt)
	require.Equal(t, "canary", w.get("c1").Status.Rollout.Step)
	require.Equal(t, v1beta1.BlueprintReference{Name: "standard"}, *w.get("c1").Spec.BlueprintRef, "what it is written to follow is nobody's to change")
	require.Equal(t, "edge-v1.0.0", w.get("other").Assigned(), "another blueprint is left alone")
	require.Nil(t, w.get("other").Status.Rollout)

	again := w.begin("again", twoWaves)
	w.look(again, 1)
	require.Equal(t, v1beta1.RolloutSucceeded, again.Status.Phase)
	require.Equal(t, "0 clusters to update to standard-v2.0.0; 3 already up to date", again.Status.Message)
	require.Nil(t, again.Status.Workflow, "no step runs for no cluster")
}

func TestWithoutAStrategy(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", "")
	w.look(ro, 1)
	require.Equal(t, "2 2 2", w.on(), "every cluster at once")
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)

	w.broken["p2"] = true
	back := w.begin("back", "", func(ro *v1beta1.ClusterRollout) { ro.Spec.TargetBlueprint.Revision = "standard-v1.0.0" })
	w.until(back)
	require.Equal(t, "1 1 1", w.on(), "a rollout goes to an earlier revision too")
	bad := w.begin("bad", "")
	w.pass(bad, 2)
	w.late()
	w.until(bad)
	require.Equal(t, v1beta1.RolloutRolledBack, bad.Status.Phase)
	require.Equal(t, "1 1 1", w.on())
	require.Contains(t, bad.Status.Message, "step roll failed: p2: timed out after 10m0s: not healthy: plane network: component edge")
	require.Contains(t, bad.Status.Message, "3 clusters rolled back")
}

func TestAStrategyIsTakenAsItIsAtTheStart(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", "", func(ro *v1beta1.ClusterRollout) {
		ro.Spec.StrategyRef = &v1beta1.ClusterRolloutStrategyReference{Name: "careful"}
	})
	w.look(ro, 2)
	require.Equal(t, v1beta1.RolloutPending, ro.Status.Phase)
	require.Equal(t, "waiting for ClusterRolloutStrategy careful in infra", ro.Status.Message)
	require.Equal(t, "1 1 1", w.on())
	strategy := &v1beta1.ClusterRolloutStrategy{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "careful"}}
	require.NoError(t, yaml.UnmarshalStrict([]byte(approved), &strategy.Spec.Workflow.Steps))
	require.NoError(t, w.Create(context.Background(), strategy))
	w.pass(ro, 3)
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "waiting for approval: approve", ro.Status.Message)
	require.Equal(t, "2 1 1", w.on())

	strategy.Spec.Workflow.Steps = strategy.Spec.Workflow.Steps[:1]
	require.NoError(t, w.Update(context.Background(), strategy))
	bp := &v1beta1.ClusterBlueprint{}
	require.NoError(t, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "standard"}, bp))
	bp.Status.LatestRevision = "standard-v3.0.0"
	require.NoError(t, w.Update(context.Background(), bp))
	w.pass(ro, 2)
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase, "it waits for as long as it takes")
	w.ask(ro, v1beta1.RolloutResume, "approve")
	w.look(ro, 1)
	require.Nil(t, ro.Status.Request)
	require.Equal(t, "bob", ro.Status.Requests[0].By)
	require.Equal(t, "2 2 1", w.on(), "one at a time")
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on(), "to what was the newest when it started")
}

func TestAStepIsResumedByName(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", approved)
	w.pass(ro, 4)
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase)
	w.ask(ro, v1beta1.RolloutResume, "rest")
	w.pass(ro, 2)
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase, "another step's name does not do")
	w.ask(ro, v1beta1.RolloutResume, "")
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase)
}

// Whoever writes a strategy would otherwise act as KubeVela, or as whoever they get to roll it out.
func TestStepsRunAsAServiceAccount(t *testing.T) {
	for account, given := range map[string]string{"default": "", "vela-operations": "vela-operations"} {
		w := newWorld(t)
		opoperation.DefaultServiceAccount = given
		ro := w.begin("r", approved)
		w.pass(ro, 4)
		require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase, ro.Status.Message)
		require.Equal(t, "system:serviceaccount:infra:"+account, w.wrote["smoke"])
		cm := &corev1.ConfigMap{}
		require.NoError(t, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "smoke"}, cm))
		require.Equal(t, "r", cm.Data["rollout"])
	}
}

func TestBatches(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", `[{name: all, type: roll-clusters, properties: {batchSize: 2}}]`)
	w.look(ro, 3)
	require.Equal(t, "2 2 1", w.on())
	require.Contains(t, says(ro, "all"), "1 not updated yet")
	w.obey()
	w.change("p1", func(sc *v1beta1.SpokeCluster) { sc.Status.Health.Status = v1beta1.SpokeProgressing })
	w.look(ro, 1)
	require.Equal(t, "2 2 2", w.on(), "the next goes as soon as one is healthy")
	require.Equal(t, "c1=Moved p1=Moving p2=Moving", stand(ro))
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase)
}

// A cluster that fails keeps those not updated yet from being moved.
func TestABatchThatFailsIsTheLast(t *testing.T) {
	w := newWorld(t)
	w.broken["c1"] = true
	ro := w.begin("r", `[{name: all, type: roll-clusters, properties: {batchSize: 1}}]`)
	w.pass(ro, 2)
	w.late()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, "it has no step to undo it")
	require.Contains(t, ro.Status.Message, "c1: timed out after 10m0s: not healthy")
	require.Contains(t, ro.Status.Message, "2 not updated yet")
	require.Equal(t, "2 1 1", w.on())
	require.Equal(t, "c1=Failed p1=Waiting p2=Waiting", stand(ro))
	require.Equal(t, v1beta1.ClusterRolloutCounts{Total: 3, Failed: 1}, *ro.Status.Counts)
	require.True(t, meta.IsStatusConditionFalse(ro.Status.Conditions, v1beta1.ConditionRolloutSucceeded))
}

func TestAStepThatFailsIsUndone(t *testing.T) {
	w := newWorld(t)
	w.broken["p1"] = true
	ro := w.begin("r", twoWaves)
	w.pass(ro, 4)
	require.Equal(t, "2 2 2", w.on())
	require.Equal(t, v1beta1.RolloutProgressing, ro.Status.Phase, ro.Status.Message)
	w.late()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Contains(t, ro.Status.Message, "p1: timed out after 10m0s: not healthy: plane network: component edge")
	require.Equal(t, "1 1 1", w.on())
	require.Contains(t, says(ro, "undo"), "3 rolled back")
	require.True(t, w.get("c1").Status.Rollout.PutBack)
	require.Equal(t, "c1=Moved/back p1=Moved/back p2=Moved/back", stand(ro))
	require.Equal(t, v1beta1.ClusterRolloutCounts{Total: 3, PutBack: 3}, *ro.Status.Counts)
}

// The steps after one that fails move nothing.
func TestAFailedCanaryStopsThere(t *testing.T) {
	w := newWorld(t)
	w.broken["c1"] = true
	ro := w.begin("r", twoWaves)
	w.pass(ro, 3)
	w.late()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "1 1 1", w.on())
	require.Nil(t, w.get("p1").Status.Rollout.MovedAt)
	require.Equal(t, "c1=Moved/back p1=Waiting p2=Waiting", stand(ro))
	require.Contains(t, says(ro, "undo"), "1 rolled back")
}

// One that cannot be put back as it was leaves the rollout Failed, not RolledBack.
func TestAnUndoThatFails(t *testing.T) {
	w := newWorld(t)
	w.broken["c1"] = true
	ro := w.begin("r", twoWaves)
	w.pass(ro, 2)
	w.late()
	w.look(ro, 2)
	require.Equal(t, "1 1 1", w.on())
	w.change("c1", func(sc *v1beta1.SpokeCluster) {
		sc.Status.DispatchedRevision, sc.Status.Health = "standard-v1.0.0", &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing}
	})
	w.late()
	w.look(ro, 2)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "c1=Failed/back p1=Waiting p2=Waiting", stand(ro))
}

// The cluster's own controller writes its status as soon as its revision changes, so the write after that one is often refused.
func TestARefusedWriteIsMadeAgain(t *testing.T) {
	w := newWorld(t)
	w.broken["c1"] = true
	refuse := map[bool]bool{false: true, true: true}
	w.Client = interceptor.NewClient(w.Client.(client.WithWatch), interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, sub string, o client.Object, p client.Patch, opts ...client.SubResourcePatchOption) error {
		if sc, ok := o.(*v1beta1.SpokeCluster); ok && sc.Status.Rollout != nil && sc.Status.Rollout.MovedAt != nil && refuse[sc.Status.Rollout.PutBack] {
			refuse[sc.Status.Rollout.PutBack] = false
			return kerrors.NewConflict(schema.GroupResource{Resource: "spokeclusters"}, o.GetName(), nil)
		}
		return c.SubResource(sub).Patch(ctx, o, p, opts...)
	}})
	ro := w.begin("r", twoWaves)
	w.pass(ro, 4)
	w.late()
	w.until(ro)
	require.Equal(t, map[bool]bool{false: false, true: false}, refuse)
	require.Equal(t, "1 1 1", w.on())
	require.Contains(t, says(ro, "undo"), "1 rolled back")
}

// KubeVela stopped before it could say what a step had moved, which is then on the cluster alone.
func TestAMoveThatWasNotRecorded(t *testing.T) {
	w := newWorld(t)
	steps := `[{name: some, type: roll-clusters, properties: {maxClusters: 1, matchLabels: {tier: prod}}}, {name: rest, type: roll-clusters}, {name: undo, type: undo-rollout, if: status.some.failed || status.rest.failed}]`
	ro := w.begin("r", steps)
	w.look(ro, 1)
	require.Equal(t, "1 2 1", w.on())
	before := ro.DeepCopy()
	before.Status.Workflow.Steps = nil
	for i := range before.Status.Clusters {
		c := &before.Status.Clusters[i]
		c.Step, c.MovedAt, c.Status = "", nil, v1beta1.RolloutClusterWaiting
	}
	require.NoError(t, w.Status().Update(context.Background(), before))
	w.change("p1", func(sc *v1beta1.SpokeCluster) { sc.Labels["tier"] = "gone" })
	w.look(ro, 1)
	require.Equal(t, "1 2 1", w.on(), "it does not pick another in its place")
	require.Equal(t, "some", ro.Status.Clusters[1].Step)
	require.NotNil(t, ro.Status.Clusters[1].MovedAt)
}

// KubeVela was away while the time ran out, so what it last saw says nothing of how the cluster is.
func TestTimeRunsOutOnlyOnceLookedAt(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 3)
	pulled := func(ago time.Duration) {
		w.change("c1", func(sc *v1beta1.SpokeCluster) {
			sc.Status.Rollout.MovedAt = &metav1.Time{Time: time.Now().Add(-11 * time.Minute)}
			sc.Status.DispatchedRevision = "standard-v2.0.0"
			sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing, LastPulledAt: &metav1.Time{Time: time.Now().Add(-ago)}}
		})
	}
	pulled(5 * time.Minute)
	w.look(ro, 2)
	require.Equal(t, "2 1 1", w.on())
	require.Contains(t, says(ro, "canary"), "c1: not checked since the timeout")
	pulled(0)
	w.look(ro, 1)
	require.Contains(t, says(ro, "canary"), "c1: timed out after 10m0s: not healthy")
}

func TestAClusterThatLeavesIsPassedOver(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 3)
	require.NoError(t, w.Delete(context.Background(), w.get("p1")))
	// It joined again, which is another cluster to the rollout.
	require.NoError(t, w.Delete(context.Background(), w.get("p2")))
	w.join("p2", "prod", "standard", "standard-v1.0.0")
	w.change("p2", func(sc *v1beta1.SpokeCluster) { sc.UID = "another" })
	w.obey()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "1 cluster updated to standard-v2.0.0; not updated: p1, p2", ro.Status.Message)
	require.Equal(t, "standard-v1.0.0", w.get("p2").Assigned())
}

func TestAMovedClusterThatLeavesIsPassedOver(t *testing.T) {
	w := newWorld(t)
	w.broken["p1"] = true
	ro := w.begin("r", twoWaves)
	w.pass(ro, 4)
	require.NoError(t, w.Delete(context.Background(), w.get("p2")))
	w.change("p1", func(sc *v1beta1.SpokeCluster) {
		sc.Status.Rollout.MovedAt = &metav1.Time{Time: time.Now().Add(-time.Hour)}
	})
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "c1=Moved/back p1=Moved/back p2=PassedOver", stand(ro))
}

// A controller from before status.rollout drops it when it writes the rest, which is not the cluster having left.
func TestAClusterThatLosesItsPlaceFails(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 3)
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.Rollout = nil })
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, "c1 is not rolled back: %s", ro.Status.Message)
	require.Contains(t, ro.Status.Message, "c1: status.rollout was removed")
	require.Contains(t, says(ro, "undo"), "c1: status.rollout was removed, so it was not rolled back")
	require.Equal(t, "2 1 1", w.on(), "the clusters of the steps after it are not moved")
}

func TestAClusterThatLosesItsConnectionFails(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.Connection = v1beta1.ConnectionStateDisconnected })
	w.look(ro, 3)
	require.Contains(t, says(ro, "canary"), "c1: not connected")
	w.late()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "1 1 1", w.on())
	require.Contains(t, says(ro, "undo"), "not connected, or detached: c1")
	require.Equal(t, "not connected, will update when it reconnects", ro.Status.Clusters[0].Message)
}

func TestOneRolloutAtATime(t *testing.T) {
	w := newWorld(t)
	first := w.begin("first", `[{name: prod, type: roll-clusters}]`, func(ro *v1beta1.ClusterRollout) {
		ro.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "prod"}}
	})
	w.look(first, 1)
	require.Equal(t, "1 2 2", w.on(), "only what clusterSelector picks")
	second := w.begin("second", twoWaves)
	w.look(second, 2)
	require.Equal(t, v1beta1.RolloutPending, second.Status.Phase)
	require.Equal(t, "waiting for other rollouts to finish: p1 is in first; p2 is in first", second.Status.Message)
	require.Nil(t, w.get("c1").Status.Rollout, "every cluster, or none")
	require.Nil(t, second.Status.StartTime)

	w.obey()
	w.until(first)
	require.Equal(t, v1beta1.RolloutSucceeded, first.Status.Phase)
	w.until(second)
	require.Equal(t, "1 cluster updated to standard-v2.0.0", second.Status.Message, "it goes on once the first is over")

	third := w.begin("third", "", func(ro *v1beta1.ClusterRollout) { ro.Spec.TargetBlueprint.Revision = "standard-v1.0.0" })
	w.look(third, 1)
	require.Equal(t, "third", w.get("p1").Status.Rollout.Name)
	require.NoError(t, w.Delete(context.Background(), third))
	// Another by its name does not have what it had.
	w.begin("third", twoWaves, func(ro *v1beta1.ClusterRollout) { ro.UID = "another" })
	w.obey()
	fourth := w.begin("fourth", twoWaves)
	w.until(fourth)
	require.Equal(t, v1beta1.RolloutSucceeded, fourth.Status.Phase, fourth.Status.Message)
	require.Equal(t, "2 2 2", w.on())
}

// made has ro be created that many minutes after the first.
func made(minutes int) func(ro *v1beta1.ClusterRollout) {
	return func(ro *v1beta1.ClusterRollout) {
		ro.CreationTimestamp = metav1.NewTime(time.Date(2026, 1, 1, 0, minutes, 0, 0, time.UTC))
	}
}

func onlyTier(tier string) func(ro *v1beta1.ClusterRollout) {
	return func(ro *v1beta1.ClusterRollout) {
		ro.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"tier": tier}}
	}
}

const allAtOnce = `[{name: prod, type: roll-clusters}]`

func TestTheOldestThatWaitsGoesFirst(t *testing.T) {
	w := newWorld(t)
	running := w.begin("running", allAtOnce, made(0), onlyTier("prod"))
	w.look(running, 1)
	// Its name comes last, so nothing but its age puts it first.
	older := w.begin("z-older", allAtOnce, made(1))
	w.look(older, 1)
	require.Equal(t, []string{"running"}, older.Status.WaitsFor)
	newer := w.begin("newer", allAtOnce, made(2), onlyTier("prod"))
	w.look(newer, 1)
	require.Equal(t, []string{"running", "z-older"}, newer.Status.WaitsFor)
	free := w.begin("free", allAtOnce, made(3), onlyTier("canary"))
	w.look(free, 1)
	require.Equal(t, "waiting for other rollouts to finish: z-older is ahead in the queue", free.Status.Message, "no cluster of its own is taken yet")

	w.obey()
	w.until(running)
	w.look(newer, 2)
	require.Equal(t, v1beta1.RolloutPending, newer.Status.Phase, "whichever is looked at first")
	require.Equal(t, []string{"z-older"}, newer.Status.WaitsFor)
	w.look(older, 1)
	require.NotNil(t, older.Status.StartTime)
	require.Empty(t, older.Status.WaitsFor)
	w.obey()
	w.until(older)
	w.until(newer)
	require.Equal(t, v1beta1.RolloutSucceeded, newer.Status.Phase, newer.Status.Message)
	w.until(free)
}

// One that something else keeps from starting is no reason for another to wait.
func TestOneThatCannotStartHoldsUpNoOther(t *testing.T) {
	for name, stop := range map[string]func(w *world, ro *v1beta1.ClusterRollout){
		"paused": func(w *world, ro *v1beta1.ClusterRollout) {
			ro.Spec.Paused = true
			require.NoError(w, w.Update(context.Background(), ro))
		},
		"without its version": func(w *world, ro *v1beta1.ClusterRollout) {
			ro.Spec.TargetBlueprint.Revision = "standard-v9.0.0"
			require.NoError(w, w.Update(context.Background(), ro))
		},
		"deleted": func(w *world, ro *v1beta1.ClusterRollout) { require.NoError(w, w.Delete(context.Background(), ro)) },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			running := w.begin("running", allAtOnce, made(0), onlyTier("prod"))
			w.look(running, 1)
			older, newer := w.begin("older", allAtOnce, made(1)), w.begin("newer", allAtOnce, made(2), onlyTier("prod"))
			w.look(older, 1)
			w.look(newer, 1)
			require.Equal(t, []string{"running", "older"}, newer.Status.WaitsFor)
			stop(w, older)
			if name != "deleted" {
				w.look(older, 1)
				require.Empty(t, older.Status.WaitsFor)
			}
			w.obey()
			w.until(running)
			w.until(newer)
			require.Equal(t, v1beta1.RolloutSucceeded, newer.Status.Phase, newer.Status.Message)
		})
	}
}

// Of two that start at once, one gives back what it took.
func TestAClusterTakenMeanwhile(t *testing.T) {
	w := newWorld(t)
	left := 2
	w.Client = interceptor.NewClient(w.Client.(client.WithWatch), interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, sub string, o client.Object, p client.Patch, opts ...client.SubResourcePatchOption) error {
		if _, ok := o.(*v1beta1.SpokeCluster); ok && left > 0 {
			if left--; left == 0 {
				return kerrors.NewConflict(schema.GroupResource{Resource: "spokeclusters"}, o.GetName(), nil)
			}
		}
		return c.SubResource(sub).Patch(ctx, o, p, opts...)
	}})
	ro := w.begin("r", twoWaves)
	w.look(ro, 1)
	require.Equal(t, v1beta1.RolloutPending, ro.Status.Phase)
	require.Equal(t, "p1 changed while the rollout was starting", ro.Status.Message)
	require.Nil(t, w.get("c1").Status.Rollout)
	require.Empty(t, ro.Status.Clusters)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase)
}

func TestWhatCannotStart(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(w *world, ro *v1beta1.ClusterRollout)
		phase  v1beta1.ClusterRolloutPhase
		want   string
	}{
		"may not update one of them": {func(w *world, _ *v1beta1.ClusterRollout) { w.denied["p2"] = true }, v1beta1.RolloutFailed, "ann may neither update nor operate p2"},
		"somebody else":              {func(_ *world, ro *v1beta1.ClusterRollout) { ro.Spec.Invoker.User = "bob" }, v1beta1.RolloutFailed, "bob may neither update nor operate c1, p1, p2"},
		"nobody on record":           {func(_ *world, ro *v1beta1.ClusterRollout) { ro.Spec.Invoker = nil }, v1beta1.RolloutFailed, "spec.invoker is empty"},
		"a group and no user":        {func(_ *world, ro *v1beta1.ClusterRollout) { ro.Spec.Invoker.User = "" }, v1beta1.RolloutFailed, "spec.invoker is empty"},
		"two sub-steps by one name": {func(_ *world, ro *v1beta1.ClusterRollout) {
			ro.Spec.Workflow.Steps[1].SubSteps = []wfv1alpha1.WorkflowStepBase{{Name: "canary", Type: v1beta1.RollClustersStepType}}
		}, v1beta1.RolloutFailed, "two steps are called canary"},
		"nobody to vouch for it": {func(w *world, _ *v1beta1.ClusterRollout) { w.r.Admission = false }, v1beta1.RolloutFailed, "admission webhooks, which are disabled"},
		"a project's": {func(w *world, _ *v1beta1.ClusterRollout) {
			w.r.InProject = func(_ context.Context, ns string) bool { return ns == "infra" }
		}, v1beta1.RolloutFailed, "namespace infra belongs to a project"},
		"another blueprint's revision": {func(_ *world, ro *v1beta1.ClusterRollout) { ro.Spec.TargetBlueprint.Revision = "edge-v1.0.0" }, v1beta1.RolloutPending,
			"waiting for revision edge-v1.0.0 of ClusterBlueprint standard"},
		"no such revision": {func(_ *world, ro *v1beta1.ClusterRollout) { ro.Spec.TargetBlueprint.Revision = "standard-v9.0.0" }, v1beta1.RolloutPending,
			"waiting for revision standard-v9.0.0"},
		"no such blueprint": {func(_ *world, ro *v1beta1.ClusterRollout) { ro.Spec.TargetBlueprint.Name = "none" }, v1beta1.RolloutPending,
			"waiting for a published revision of ClusterBlueprint none"},
		"two steps by one name": {func(_ *world, ro *v1beta1.ClusterRollout) { ro.Spec.Workflow.Steps[1].Name = "canary" }, v1beta1.RolloutFailed, "two steps are called canary"},
		"a step with no name":   {func(_ *world, ro *v1beta1.ClusterRollout) { ro.Spec.Workflow.Steps[1].Name = "" }, v1beta1.RolloutFailed, "a roll-clusters step has no name"},
		"no such step type":     {func(_ *world, ro *v1beta1.ClusterRollout) { ro.Spec.Workflow.Steps[1].Type = "nothing" }, v1beta1.RolloutPending, "waiting for step type nothing"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			ro := w.begin("r", twoWaves, func(ro *v1beta1.ClusterRollout) { tc.change(w, ro) })
			w.look(ro, 2)
			require.Equal(t, tc.phase, ro.Status.Phase, ro.Status.Message)
			require.Contains(t, ro.Status.Message, tc.want)
			require.Equal(t, "1 1 1", w.on())
			require.Nil(t, w.get("c1").Status.Rollout)
		})
	}
}

// Whoever may operate a cluster need not be let change it to move it to another version.
func TestAnOperatorMovesClusters(t *testing.T) {
	bea := func(ro *v1beta1.ClusterRollout) { ro.Spec.Invoker.User = "bea" }
	w := newWorld(t)
	ro := w.begin("r", twoWaves, bea)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on())

	w = newWorld(t)
	w.denied["p2"] = true
	ro = w.begin("r", twoWaves, bea)
	w.look(ro, 2)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Equal(t, "bea may neither update nor operate p2", ro.Status.Message)
	require.Equal(t, "1 1 1", w.on())
}

// What ann may do is asked again as each cluster is moved.
func TestAccessLostMeanwhile(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.pass(ro, 1)
	w.denied["p1"] = true
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Contains(t, ro.Status.Message, "p1: ann may neither update nor operate this cluster")
	require.Equal(t, "1 1 1", w.on())
	require.Nil(t, w.get("p2").Status.Rollout.MovedAt)
}

func TestAtMostSoMany(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", `[{name: one, type: roll-clusters, properties: {matchLabels: {tier: prod}, maxClusters: 1}}]`)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase)
	require.Equal(t, "1 2 1", w.on())
	require.Equal(t, "1 cluster updated to standard-v2.0.0; not updated: c1, p2", ro.Status.Message)
}

// What somebody sets by hand meanwhile is theirs: the rollout fails, and leaves that cluster as they had it.
func TestAChangeByHandIsLeft(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 3)
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.AssignedBlueprint.Revision = "standard-v3.0.0" })
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Equal(t, "3 1 1", w.on())
	require.Contains(t, says(ro, "undo"), "c1: its blueprint was changed during the rollout, so it was not rolled back")
}

func TestAPinnedClusterIsPassedOver(t *testing.T) {
	w := newWorld(t)
	w.change("p1", func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = "standard-v1.0.0" })
	ro := w.begin("r", twoWaves)
	w.r.Client, w.r.APIReader, w.r.StepClient = w.Client, w.Client, w.Client
	_, _, err := w.r.start(context.Background(), ro)
	require.NoError(t, err)
	require.Equal(t, "2 clusters to update to standard-v2.0.0; 1 skipped (pinned to a version)", ro.Status.Message)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 1 2", w.on())
	require.Nil(t, w.get("p1").Status.Rollout)
	require.Len(t, ro.Status.Clusters, 2)
}

// A cluster pinned meanwhile is no longer the rollout's to move, whichever of its two revisions it is pinned to.
func TestAClusterPinnedMeanwhileIsLeft(t *testing.T) {
	for _, to := range []string{"standard-v1.0.0", "standard-v2.0.0"} {
		t.Run(to, func(t *testing.T) {
			w := newWorld(t)
			ro := w.begin("r", twoWaves)
			w.look(ro, 3)
			w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = to })
			w.until(ro)
			require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, ro.Status.Message)
			require.Contains(t, ro.Status.Message, "c1: its blueprint was changed during the rollout")
			require.Contains(t, says(ro, "undo"), "c1: its blueprint was changed during the rollout, so it was not rolled back")
			require.Equal(t, to, w.get("c1").Assigned())
			require.Equal(t, "standard-v1.0.0", w.get("p1").Assigned())
		})
	}
}

// One that has not been moved yet is passed over instead.
func TestAClusterPinnedBeforeItsTurn(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 3)
	w.change("p1", func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = "standard-v1.0.0" })
	w.obey()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 1 2", w.on())
	require.Equal(t, "2 clusters updated to standard-v2.0.0; skipped: p1", ro.Status.Message)
}

func TestPaused(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves, func(ro *v1beta1.ClusterRollout) { ro.Spec.Paused = true })
	pause := func(is bool) {
		ro.Spec.Paused = is
		require.NoError(t, w.Update(context.Background(), ro))
	}
	w.pass(ro, 2)
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase)
	require.Nil(t, w.get("c1").Status.Rollout, "it has not started")
	pause(false)
	w.look(ro, 1)
	require.Equal(t, "2 1 1", w.on())
	pause(true)
	w.obey()
	w.pass(ro, 3)
	require.Equal(t, "2 1 1", w.on())
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase)
	pause(false)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase)
}

func TestTerminated(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", approved)
	w.pass(ro, 4)
	w.ask(ro, v1beta1.RolloutTerminate, "")
	w.look(ro, 2)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Equal(t, "bob terminated the rollout. Clusters keep their current version", ro.Status.Message)
	require.Equal(t, "2 1 1", w.on())
	require.True(t, ro.Status.Workflow.Terminated)
	require.False(t, slices.Contains(suspended(ro.Status.Workflow), "approve"))
	next := w.begin("next", "")
	w.until(next)
	require.Equal(t, v1beta1.RolloutSucceeded, next.Status.Phase, "its clusters are free")

	unstarted := w.begin("unstarted", "", func(ro *v1beta1.ClusterRollout) { ro.Spec.Paused = true })
	w.look(unstarted, 1)
	w.ask(unstarted, v1beta1.RolloutTerminate, "")
	w.look(unstarted, 1)
	require.Equal(t, v1beta1.RolloutFailed, unstarted.Status.Phase)
	w.ask(unstarted, v1beta1.RolloutResume, "")
	w.look(unstarted, 1)
	require.Nil(t, unstarted.Status.Request)
	require.Len(t, unstarted.Status.Requests, 1, "nothing is done to one that is over")
}

// A request made while the steps ran is not lost to the status written after them.
func TestARequestMadeMeanwhile(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 1)
	read, mine := ro.DeepCopy(), ro.DeepCopy()
	w.ask(ro, v1beta1.RolloutTerminate, "")
	mine.Status.Message = "something new"
	require.NoError(t, w.r.record(context.Background(), read, mine))
	w.reread(ro)
	require.Equal(t, "something new", ro.Status.Message)
	require.NotNil(t, ro.Status.Request)
}

func TestWhatAsksForALook(t *testing.T) {
	is := func(change func(ro *v1beta1.ClusterRollout)) bool {
		was, now := &v1beta1.ClusterRollout{}, &v1beta1.ClusterRollout{}
		change(now)
		return asksSomething(event.UpdateEvent{ObjectOld: was, ObjectNew: now})
	}
	require.False(t, is(func(ro *v1beta1.ClusterRollout) { ro.Status.Message = "x" }))
	require.True(t, is(func(ro *v1beta1.ClusterRollout) { ro.Generation = 2 }))
	require.True(t, is(func(ro *v1beta1.ClusterRollout) { ro.DeletionTimestamp = &metav1.Time{Time: time.Now()} }))
	require.True(t, is(func(ro *v1beta1.ClusterRollout) {
		ro.Status.Request = &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutResume}
	}))
}

func TestGroupsPickApart(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableClusterInfrastructure, true)
	w := newWorld(t)
	ro := w.begin("r", `[{name: both, type: step-group, subSteps: [{name: prod, type: roll-clusters, properties: {matchLabels: {tier: prod}}}, {name: all, type: roll-clusters}]}]`)
	w.look(ro, 1)
	require.Equal(t, "2 2 2", w.on())
	w.obey()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, []string{"all", "prod", "prod"}, []string{ro.Status.Clusters[0].Step, ro.Status.Clusters[1].Step, ro.Status.Clusters[2].Step})
}

// between has do run after a read of the kind of what, and before whatever is done with it.
func (w *world) between(what client.ObjectList, do func(c client.Client)) {
	once := false
	w.Client = interceptor.NewClient(w.Client.(client.WithWatch), interceptor.Funcs{List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
		err := c.List(ctx, list, opts...)
		if reflect.TypeOf(list) == reflect.TypeOf(what) && !once {
			once = true
			do(c)
		}
		return err
	}})
}

// A cluster that something else writes meanwhile is read again before it is taken, or moved.
func TestAClusterWrittenMeanwhile(t *testing.T) {
	take := func(t *testing.T) func(c client.Client) {
		return func(c client.Client) {
			sc := &v1beta1.SpokeCluster{}
			require.NoError(t, c.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "c1"}, sc))
			sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "other", UID: "other", From: "standard-v1.0.0", To: "standard-v2.0.0"}
			require.NoError(t, c.Status().Update(context.Background(), sc))
		}
	}
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.between(&v1beta1.SpokeClusterList{}, take(t))
	w.look(ro, 1)
	require.Equal(t, v1beta1.RolloutPending, ro.Status.Phase)
	require.Equal(t, "other", w.get("c1").Status.Rollout.Name)

	w = newWorld(t)
	w.r.Client, w.r.APIReader = w.Client, w.Client
	ro = w.begin("r", twoWaves)
	_, _, err := w.r.start(context.Background(), ro)
	require.NoError(t, err)
	w.between(&v1beta1.SpokeClusterList{}, take(t))
	w.r.Client, w.r.APIReader = w.Client, w.Client
	got, err := (&fleet{Reconciler: w.r, ctx: context.Background(), ro: ro}).Roll("canary", oamprovidertypes.RolloutPick{MatchLabels: map[string]string{"tier": "canary"}}, 0, oamprovidertypes.RolloutGood{Timeout: time.Minute})
	require.NoError(t, err)
	require.True(t, got.Waiting)
	require.Equal(t, "standard-v1.0.0", w.get("c1").Assigned())
}

func TestAClusterThatAnotherTakesFails(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 3)
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.Rollout.UID = "another by the same name" })
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Contains(t, ro.Status.Message, "c1: another rollout took it")
}

func TestWhatIsBeingDeleted(t *testing.T) {
	w := newWorld(t)
	keep := func(o client.Object) {
		o.SetFinalizers([]string{"test/keep"})
		require.NoError(t, w.Update(context.Background(), o))
		require.NoError(t, w.Delete(context.Background(), o))
	}
	first := w.begin("first", twoWaves)
	w.look(first, 1)
	require.Equal(t, "first", w.get("p1").Status.Rollout.Name)
	keep(first)
	w.obey()
	w.look(first, 2)
	require.Equal(t, "2 1 1", w.on(), "it goes no further")
	keep(w.get("p2"))
	next := w.begin("next", "")
	w.until(next)
	require.Equal(t, v1beta1.RolloutSucceeded, next.Status.Phase, next.Status.Message)
	require.Equal(t, "2 2 1", w.on(), "the first let go of them, and p2 is on its way out")
	require.Len(t, next.Status.Clusters, 1)
}

// Before blueprints were assigned, what a cluster was on is what it was sent.
func TestWhatAClusterWasOn(t *testing.T) {
	w := newWorld(t)
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.AssignedBlueprint = nil })
	w.change("p1", func(sc *v1beta1.SpokeCluster) {
		sc.Status.AssignedBlueprint, sc.Status.DispatchedRevision, sc.Status.Health = nil, "", nil
	})
	w.broken["p1"] = true
	ro := w.begin("r", "")
	w.pass(ro, 2)
	w.late()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, ro.Status.Message)
	require.Contains(t, says(ro, "undo"), "p1: it had no earlier version to roll back to")
	require.Equal(t, "1 2 1", w.on())
	require.Equal(t, "standard-v1.0.0", ro.Status.Clusters[0].From)
}

// What an earlier step picked, or moved before KubeVela could say so, is not another's to pick.
func TestWhatAnotherStepHas(t *testing.T) {
	w := newWorld(t)
	w.broken["c1"] = true
	ro := w.begin("r", `[{name: all, type: roll-clusters, properties: {batchSize: 1}}, {name: more, type: roll-clusters, if: always}]`)
	w.pass(ro, 2)
	w.late()
	w.until(ro)
	require.Equal(t, "2 1 1", w.on())
	require.Contains(t, says(ro, "more"), "0 on standard-v2.0.0")

	w = newWorld(t)
	ro = w.begin("r", twoWaves)
	w.look(ro, 1)
	ro.Status.Clusters[0].Step, ro.Status.Clusters[0].MovedAt = "", nil
	f := &fleet{Reconciler: w.r, ctx: context.Background(), ro: ro}
	live, err := f.live()
	require.NoError(t, err)
	var names []string
	for _, c := range f.picked("rest", oamprovidertypes.RolloutPick{}, live) {
		names = append(names, c.Name)
	}
	require.Equal(t, []string{"p1", "p2"}, names)
	// Nor is it left behind by an undo.
	got, err := f.Undo("undo", nil, time.Minute)
	require.NoError(t, err)
	require.Equal(t, outcome{Message: "1 rolled back"}, got.Outcome, "it had not been sent the new one")
	require.Equal(t, "1 1 1", w.on())
	require.True(t, ro.Status.Clusters[0].PutBack)
}

func TestAClusterThatRejoinsBeforeItsTurn(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", `[{name: all, type: roll-clusters, properties: {batchSize: 1}}]`)
	w.look(ro, 1)
	require.NoError(t, w.Delete(context.Background(), w.get("p1")))
	w.join("p1", "prod", "standard", "standard-v1.0.0")
	w.change("p1", func(sc *v1beta1.SpokeCluster) { sc.UID = "another" })
	w.obey()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "c1=Moved p1=PassedOver p2=Moved", stand(ro))
}

// One that KubeVela never gets to look at is not waited for for ever.
func TestAClusterThatIsNeverLookedAt(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	w.look(ro, 1)
	w.change("c1", func(sc *v1beta1.SpokeCluster) {
		at := time.Now().Add(-10*time.Minute - unseen - time.Second)
		sc.Status.Rollout.MovedAt = &metav1.Time{Time: at}
		sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing, LastPulledAt: &metav1.Time{Time: at}}
	})
	w.look(ro, 1)
	require.Contains(t, says(ro, "canary"), "c1: timed out after 10m0s: waiting to receive")
}

// Of the clusters moved, some are back and some are not.
func TestSomePutBack(t *testing.T) {
	w := newWorld(t)
	w.broken["p1"] = true
	ro := w.begin("failed", twoWaves)
	w.pass(ro, 4)
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.Rollout = nil })
	w.late()
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 1 1", w.on())

	w = newWorld(t)
	ro = w.begin("tried", `[{name: canary, type: roll-clusters, properties: {matchLabels: {tier: canary}}}, {name: undo, type: undo-rollout}, {name: rest, type: roll-clusters}]`)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, "not every cluster is on it")
	require.Equal(t, "2 clusters updated to standard-v2.0.0; rolled back: c1", ro.Status.Message)
}

// Somebody ends the rollout as an earlier request of theirs is answered.
func TestARequestMadeAsAnotherIsAnswered(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", approved)
	w.pass(ro, 4)
	w.ask(ro, v1beta1.RolloutResume, "")
	plain := w.Client
	once := false
	w.Client = interceptor.NewClient(w.Client.(client.WithWatch), interceptor.Funcs{Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
		err := c.Get(ctx, key, o, opts...)
		if got, ok := o.(*v1beta1.ClusterRollout); ok && !once {
			once = true
			now := got.DeepCopy()
			now.Status.Request = &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutTerminate, By: "bob"}
			require.NoError(t, c.Status().Update(ctx, now))
		}
		return err
	}})
	w.look(ro, 1)
	w.Client = plain
	w.look(ro, 1)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase)
	require.Equal(t, "2 1 1", w.on())
}

func TestAnErrorThatPasses(t *testing.T) {
	for name, tc := range map[string]struct {
		err   error
		phase v1beta1.ClusterRolloutPhase
	}{
		"passes":        {kerrors.NewServiceUnavailable("the API server is away"), ""},
		"does not pass": {kerrors.NewForbidden(schema.GroupResource{Resource: "clusterblueprints"}, "standard", nil), v1beta1.RolloutFailed},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			ro := w.begin("r", twoWaves)
			failing := interceptor.NewClient(w.Client.(client.WithWatch), interceptor.Funcs{Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
				if _, ok := o.(*v1beta1.ClusterBlueprint); ok {
					return tc.err
				}
				return c.Get(ctx, key, o, opts...)
			}})
			w.r.Client, w.r.APIReader, w.r.StepClient = failing, failing, failing
			_, err := w.r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(ro)})
			require.Equal(t, tc.phase == "", err != nil)
			w.reread(ro)
			require.Equal(t, tc.phase, ro.Status.Phase)
		})
	}
}

// What the steps did is on record even as KubeVela stops.
func TestTheRecordOutlivesTheReconcile(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", twoWaves)
	ctx, stop := context.WithCancel(context.Background())
	stop()
	w.r.Client = interceptor.NewClient(w.Client.(client.WithWatch), interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, sub string, o client.Object, p client.Patch, opts ...client.SubResourcePatchOption) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return c.SubResource(sub).Patch(ctx, o, p, opts...)
	}})
	is := ro.DeepCopy()
	is.Status.Message = "moved"
	require.NoError(t, w.r.record(ctx, ro, is))
	w.reread(ro)
	require.Equal(t, "moved", ro.Status.Message)
}

func TestTheEngineKnowsARolloutByItsUID(t *testing.T) {
	first, again := &v1beta1.ClusterRollout{}, &v1beta1.ClusterRollout{}
	first.Name, first.UID, again.Name, again.UID = "r", "a", "r", "b"
	require.NotEqual(t, instanceName(first), instanceName(again))
	first.Name = strings.Repeat("r", 253)
	require.LessOrEqual(t, len(instanceName(first)), 211)
}

// What cannot be put back is said once the others are.
func TestAnUndoGoesOnWithTheOthers(t *testing.T) {
	w := newWorld(t)
	ro := w.begin("r", "")
	w.look(ro, 1)
	w.obey()
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.Rollout = nil })
	f := &fleet{Reconciler: w.r, ctx: context.Background(), ro: ro}
	got, err := f.Undo("undo", nil, time.Minute)
	require.NoError(t, err)
	require.True(t, got.Waiting, got.Message)
	w.obey()
	got, err = f.Undo("undo", nil, time.Minute)
	require.NoError(t, err)
	require.True(t, got.Failed)
	require.Equal(t, "c1: status.rollout was removed, so it was not rolled back; 2 rolled back", got.Message)
}

func TestWhatFailsAStep(t *testing.T) {
	away := kerrors.NewServiceUnavailable("away")
	for _, err := range []error{away, context.Canceled} {
		_, got := settle(answered{}, err)
		require.Equal(t, err, got, "it is tried again")
	}
	got, err := settle(answered{}, kerrors.NewForbidden(schema.GroupResource{Resource: "spokeclusters"}, "c1", nil))
	require.NoError(t, err)
	require.True(t, got.Failed)
}
