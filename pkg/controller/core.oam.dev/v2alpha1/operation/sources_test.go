/*
 Copyright 2026. The KubeVela Authors.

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
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/kubevela/pkg/util/singleton"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// bucketSource reads the ConfigMap its parameter names. Its entry in the shared cache is stale by the next look, so
// that only a pin holds a value.
const bucketSource = `
import "vela/kube"
parameter: {from: string}
schema: {
	region: string
	keep: int
	// +sensitive
	token: string
}
$internal: {key: "bucket", keyInputs: []}
storage: {storageTTL: "1ms", onStaleFailure: "fail"}
live: kube.#Get & {$params: resource: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: parameter.from, namespace: "team"}}}
output: {region: live.$returns.data.region, keep: 3, token: live.$returns.data.token}
`

func installedSource(name, cue string) []client.Object {
	def := v1beta1.SourceDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
	def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: cue}}
	rev := &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name + "-v1"}}
	rev.Spec.DefinitionType, rev.Spec.SourceDefinition = common.SourceType, def
	live := def.DeepCopy()
	live.Status.LatestRevision = &common.Revision{Name: rev.Name, Revision: 1}
	return []client.Object{live, rev}
}

func where(region, token string) *corev1.ConfigMap {
	return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "where"}, Data: map[string]string{"region": region, "token": token}}
}

// sourcingStore is dumpingStore, whose template reads bucketSource as "dr".
func sourcingStore(t *testing.T, steps ...wfv1alpha1.WorkflowStep) *store {
	t.Helper()
	s := dumpingStore(t, v2alpha1.OperationAttachScopeApplication, steps...)
	for _, o := range append(installedSource("bucket", bucketSource), where("eu-west", "first-token")) {
		require.NoError(t, s.Client.Create(context.Background(), o))
	}
	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, s.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "run"}, tmpl))
	tmpl.Spec.Sources = []v2alpha1.OperationSource{{Name: "dr", Type: "bucket",
		Properties: &runtime.RawExtension{Raw: []byte(`{"from":"$(context.operationParams.to)"}`)}}}
	require.NoError(t, s.Client.Update(context.Background(), tmpl))
	return s
}

func suspending(name string) wfv1alpha1.WorkflowStep {
	return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "suspend"}}
}

func sourceNamed(t *testing.T, op *v2alpha1.Operation, name string) v2alpha1.OperationSourceStatus {
	t.Helper()
	for _, s := range op.Status.Workflows[0].Sources {
		if s.Name == name {
			return s
		}
	}
	require.Failf(t, "not in the status", "source %s: %v", name, op.Status.Workflows[0].Sources)
	return v2alpha1.OperationSourceStatus{}
}

func TestAStepReadsTheTemplatesSources(t *testing.T) {
	s := sourcingStore(t, dumping("plain", map[string]interface{}{"to": "$(context.operationParams.to)"}),
		dumping("copy", map[string]interface{}{"region": "$(source.dr.region)", "days": "$(source.dr.keep * 2)"}))
	op := s.runOn(t, onStore, `{"to":"where"}`)

	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %v", op.Status.Message, stepOn(op, "copy"))
	require.Equal(t, map[string]interface{}{"region": "eu-west", "days": 6.0}, s.dumped(t, "copy"))
	require.Equal(t, map[string]interface{}{"to": "where"}, s.dumped(t, "plain"))
	read := sourceNamed(t, op, "dr")
	require.Equal(t, "Resolved", read.Phase)
	require.Equal(t, []string{"copy"}, read.ReadBySteps, "a step that does not read it is not said to")
	require.NotNil(t, read.ResolvedAt)
	require.Equal(t, []v2alpha1.OperationStepDefinition{{Type: "bucket", Namespace: "vela-system", Revision: "bucket-v1"}}, op.Status.Template.SourceDefinitions)
}

func TestAStepIsSaidToReadOnlyWhatItReads(t *testing.T) {
	twice := dumping("twice", map[string]interface{}{"region": "$(source.dr.region)"})
	twice.If = "$(source.dr.keep == 3)"
	s := sourcingStore(t, dumping("first", map[string]interface{}{"region": "$(source.other.region)"}), twice)
	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, s.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "run"}, tmpl))
	tmpl.Spec.Sources = append(tmpl.Spec.Sources, v2alpha1.OperationSource{Name: "other", Type: "bucket", Properties: tmpl.Spec.Sources[0].Properties})
	require.NoError(t, s.Client.Update(context.Background(), tmpl))
	op := s.runOn(t, onStore, `{"to":"where"}`)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, []string{"first"}, sourceNamed(t, op, "other").ReadBySteps)
	require.Equal(t, []string{"twice"}, sourceNamed(t, op, "dr").ReadBySteps, "once, for its if and its properties")
}

func TestASourceStaysAsItWasReadForTheRun(t *testing.T) {
	s := sourcingStore(t, dumping("before", map[string]interface{}{"region": "$(source.dr.region)", "token": "$(source.dr.token)"}), suspending("wait"),
		dumping("after", map[string]interface{}{"region": "$(source.dr.region)", "token": "$(source.dr.token)"}))
	op := s.runOn(t, onStore, `{"to":"where"}`)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
	first := sourceNamed(t, op, "dr")

	// What it reads changes, and so does its definition.
	require.NoError(t, s.Client.Update(context.Background(), where("us-east", "second-token")))
	def := &v1beta1.SourceDefinition{}
	require.NoError(t, s.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "bucket"}, def))
	def.Spec.Schematic.CUE.Template = strings.ReplaceAll(bucketSource, "live.$returns.data.region", `"elsewhere"`)
	require.NoError(t, s.Client.Update(context.Background(), def))
	time.Sleep(5 * time.Millisecond)

	s.request(t, op, "ann", v2alpha1.OperationActionResume, false)
	s.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %v", op.Status.Message, stepOn(op, "after"))
	require.Equal(t, map[string]interface{}{"region": "eu-west", "token": "first-token"}, s.dumped(t, "after"))
	now := sourceNamed(t, op, "dr")
	require.Equal(t, []string{"before", "after"}, now.ReadBySteps)
	require.Equal(t, first.ResolvedAt, now.ResolvedAt)
	require.Equal(t, first.Message, now.Message)

	// A run of its own reads them anew.
	again := s.start(t, "again")
	again.Spec.Target, again.Spec.Parameters = onStore, &runtime.RawExtension{Raw: []byte(`{"to":"where"}`)}
	require.NoError(t, s.Client.Update(context.Background(), again))
	s.look(t, again, 4)
	require.Equal(t, "us-east", s.dumped(t, "before")["region"])
}

func TestASensitiveFieldOfASourceIsKeptInASecretOfTheOperation(t *testing.T) {
	s := sourcingStore(t, dumping("copy", map[string]interface{}{"token": "$(source.dr.token)"}), suspending("wait"))
	op := s.runOn(t, onStore, `{"to":"where"}`)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
	require.Equal(t, "first-token", s.dumped(t, "copy")["token"])

	said, err := json.Marshal(op.Status)
	require.NoError(t, err)
	require.NotContains(t, string(said), "first-token")
	kept := &corev1.ConfigMap{}
	require.NoError(t, s.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: op.Status.Workflows[0].ContextBackend.Name}, kept))
	held, err := json.Marshal(kept)
	require.NoError(t, err)
	require.Contains(t, string(held), "eu-west", "the rest is pinned in the workflow's context")
	require.NotContains(t, string(held), "first-token")

	secret := &corev1.Secret{}
	require.NoError(t, s.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "workflow-" + instanceName(op, localCluster) + "-sources"}, secret))
	require.Contains(t, string(secret.Data["pins"]), "first-token")
	owner := metav1.GetControllerOf(secret)
	require.NotNil(t, owner)
	require.Equal(t, op.UID, owner.UID, "it goes when the Operation does")
	require.Equal(t, v2alpha1.OperationKind, owner.Kind)
}

func TestAWholeRestartReadsTheSourcesAnew(t *testing.T) {
	s := sourcingStore(t, dumping("copy", map[string]interface{}{"region": "$(source.dr.region)"}), suspending("wait"))
	op := s.runOn(t, onStore, `{"to":"where"}`)
	require.Equal(t, "eu-west", s.dumped(t, "copy")["region"])
	s.request(t, op, "ann", v2alpha1.OperationActionTerminate, false)
	s.look(t, op, 2)
	require.True(t, op.IsTerminal(), op.Status.Phase)
	require.NoError(t, s.Client.Update(context.Background(), where("us-east", "second-token")))
	was := sourceNamed(t, op, "dr").ResolvedAt
	time.Sleep(time.Second) // the engine knows a run by the second it started in

	s.request(t, op, "ann", v2alpha1.OperationActionRestart, false)
	s.look(t, op, 1)
	s.look(t, op, 3)
	require.Equal(t, "us-east", s.dumped(t, "copy")["region"], "%s %v", op.Status.Message, op.Status.Attempts)
	require.True(t, was.Before(sourceNamed(t, op, "dr").ResolvedAt))
}

// readers notes who each ConfigMap is read as.
type readers struct {
	client.Client
	who map[string][]string
}

func (r *readers) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	as := "KubeVela"
	if u, ok := auth.NamedUserFrom(ctx); ok {
		as = u.GetName()
	}
	r.who[key.Name] = append(r.who[key.Name], as)
	return r.Client.Get(ctx, key, obj, opts...)
}

// What a source reads goes to the cache every Application shares, so a template's account must not be what reads it.
func TestASourceIsNotReadAsTheStepsIdentity(t *testing.T) {
	s := sourcingStore(t, dumping("copy", map[string]interface{}{"region": "$(source.dr.region)"}))
	op := s.start(t, "nightly")
	op.Spec.Target, op.Spec.Parameters = onStore, &runtime.RawExtension{Raw: []byte(`{"to":"where"}`)}
	require.NoError(t, s.Client.Update(context.Background(), op))
	noting := &readers{Client: s.Client, who: map[string][]string{}}
	singleton.KubeClient.Set(noting)
	t.Cleanup(func() { singleton.KubeClient.Set(s.Client) })
	s.look(t, op, 4)

	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.NotEmpty(t, noting.who["where"])
	require.NotContains(t, strings.Join(noting.who["where"], " "), op.Status.Resolved.RunAs)
	require.NotEmpty(t, op.Status.Resolved.RunAs)
}

func TestASourceThatCannotBeReadFailsTheStepAndSaysSo(t *testing.T) {
	s := sourcingStore(t, dumping("copy", map[string]interface{}{"region": "$(source.dr.region)"}))
	op := s.runOn(t, onStore, `{"to":"nowhere"}`)
	require.NotEqual(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase)
	read := sourceNamed(t, op, "dr")
	require.Equal(t, "Failed", read.Phase)
	require.Contains(t, read.Message, "nowhere")
	require.Nil(t, read.ResolvedAt)
	require.Equal(t, []string{"copy"}, read.ReadBySteps)
}

func TestASourceReadsAsTheNamespaceItsDefinitionIsIn(t *testing.T) {
	s := sourcingStore(t, dumping("copy", map[string]interface{}{"region": "$(source.away.region)"}))
	for _, o := range installedSource("elsewhere", strings.ReplaceAll(strings.ReplaceAll(bucketSource, `"team"`, `"kube-system"`), `"bucket"`, `"elsewhere"`)) {
		require.NoError(t, s.Client.Create(context.Background(), o))
	}
	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, s.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "run"}, tmpl))
	tmpl.Spec.Sources = append(tmpl.Spec.Sources, v2alpha1.OperationSource{Name: "away", Type: "elsewhere",
		Properties: &runtime.RawExtension{Raw: []byte(`{"from":"where"}`)}})
	require.NoError(t, s.Client.Update(context.Background(), tmpl))
	op := s.runOn(t, onStore, `{"to":"where"}`)
	require.Contains(t, sourceNamed(t, op, "away").Message, "SourceDefinition elsewhere (namespace vela-system)")
}

func TestPinSourceDefinitions(t *testing.T) {
	tmpl := hubTemplate()
	tmpl.Spec.Sources = []v2alpha1.OperationSource{{Name: "a", Type: "bucket"}, {Name: "b", Type: "bucket"}}
	pins, err := opoperation.PinSourceDefinitions(context.Background(), newHub(t, installedSource("bucket", bucketSource)...), tmpl)
	require.NoError(t, err)
	require.Len(t, pins, 1, "one for each distinct type")

	_, err = opoperation.PinSourceDefinitions(context.Background(), newHub(t), tmpl)
	require.ErrorContains(t, err, "source type bucket")

	_, err = (&Reconciler{Client: newHub(t)}).sourceDefinitions(context.Background(), pins)
	require.ErrorContains(t, err, "DefinitionRevision vela-system/bucket-v1, which the Operation started with, is gone")
}

// restarts asks for op to be restarted as ask says, and lets it run.
func (s *store) restarts(t *testing.T, op *v2alpha1.Operation, ask v2alpha1.OperationRequest) {
	t.Helper()
	now := metav1.Now().Rfc3339Copy()
	ask.Action, ask.By, ask.Time, ask.Force = v2alpha1.OperationActionRestart, "ann", &now, true
	op.Status.Request = &ask
	require.NoError(t, s.Client.Status().Update(context.Background(), op))
	s.look(t, op, 5)
}

func TestARestartFromAStepReadsItsSourcesAnewOnlyWhenAsked(t *testing.T) {
	for name, tc := range map[string]struct {
		refresh       bool
		region, token string
	}{
		"as it read them": {region: "eu-west", token: "first-token"},
		"anew":            {refresh: true, region: "us-east", token: "second-token"},
	} {
		t.Run(name, func(t *testing.T) {
			reads := map[string]interface{}{"region": "$(source.dr.region)", "token": "$(source.dr.token)"}
			s := sourcingStore(t, dumping("before", reads), dumping("after", reads))
			// The shared cache answers for an hour. It keeps an entry with a schema only beside its ConfigTemplate.
			def := &v1beta1.DefinitionRevision{}
			require.NoError(t, s.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "bucket-v1"}, def))
			before, rest, _ := strings.Cut(bucketSource, "schema: {")
			_, after, _ := strings.Cut(rest, "}\n")
			def.Spec.SourceDefinition.Spec.Schematic.CUE.Template = strings.NewReplacer(`"1ms"`, `"1h"`, `key: "bucket"`, `key: "`+strings.ReplaceAll(name, " ", "-")+`"`).Replace(before + after)
			require.NoError(t, s.Client.Update(context.Background(), def))
			op := s.runOn(t, onStore, `{"to":"where"}`)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
			require.NoError(t, s.Client.Update(context.Background(), where("us-east", "second-token")))

			s.restarts(t, op, v2alpha1.OperationRequest{Step: "after", RefreshInputs: tc.refresh})
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %v", op.Status.Message, op.Status.Attempts)
			require.Equal(t, map[string]interface{}{"region": tc.region, "token": tc.token}, s.dumped(t, "after"))
			require.Equal(t, "eu-west", s.dumped(t, "before")["region"], "it did not run again")
			require.Equal(t, tc.refresh, op.Status.Attempts[0].RefreshInputs)
			require.Equal(t, tc.refresh, op.Status.Workflows[0].SourcesRefreshedAt != nil, "kept from one look to the next")
		})
	}
}

func TestAStepRestartedAloneIsTheOnlyOneToRun(t *testing.T) {
	group := wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "both", Type: "step-group"}, SubSteps: []wfv1alpha1.WorkflowStepBase{
		dumping("x", map[string]interface{}{"n": 1}).WorkflowStepBase, dumping("y", map[string]interface{}{"n": 1}).WorkflowStepBase}}
	for _, step := range []string{"a", "x"} {
		t.Run(step, func(t *testing.T) {
			s := sourcingStore(t, dumping("a", map[string]interface{}{"n": 1}), group, dumping("c", map[string]interface{}{"n": 1}))
			op := s.runOn(t, onStore, `{"to":"where"}`)
			s.look(t, op, 4)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
			for _, n := range []string{"a", "x", "y", "c"} {
				require.NoError(t, s.Client.Delete(context.Background(), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "dump-" + n}}))
			}
			s.restarts(t, op, v2alpha1.OperationRequest{Step: step, Only: true})
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %v", op.Status.Message, op.Status.Attempts)
			require.True(t, op.Status.Attempts[0].Only)
			for _, n := range []string{"a", "x", "y", "c"} {
				err := s.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "dump-" + n}, &corev1.ConfigMap{})
				require.Equal(t, n == step, err == nil, "%s: %v", n, err)
			}
			require.Len(t, op.Status.Workflows[0].Steps, 3)
		})
	}
}

func TestAPassOfALoopRunsAgain(t *testing.T) {
	names := []string{"each-0", "each-1", "each-2", "each-eu", "each-us", "last"}
	for name, tc := range map[string]struct {
		mode  wfv1alpha1.WorkflowMode
		key   []string
		items string
		ask   v2alpha1.OperationRequest
		again []string
	}{
		"alone":                       {items: `["a","b","c"]`, ask: v2alpha1.OperationRequest{Step: "each-1", Only: true}, again: []string{"each-1"}},
		"with those after it":         {items: `["a","b","c"]`, ask: v2alpha1.OperationRequest{Step: "each-1"}, again: []string{"each-1", "each-2", "last"}},
		"without them where parallel": {mode: "DAG", items: `["a","b","c"]`, ask: v2alpha1.OperationRequest{Step: "each-1"}, again: []string{"each-1", "last"}},
		"by its item's key":           {key: []string{"at"}, items: `[{"at":"eu"},{"at":"us"}]`, ask: v2alpha1.OperationRequest{Step: "each-eu", Only: true}, again: []string{"each-eu"}},
	} {
		t.Run(name, func(t *testing.T) {
			each := dumping("each", map[string]interface{}{"n": 1})
			each.ForEach = &wfv1alpha1.ForEach{Mode: tc.mode, Key: tc.key, Items: &apiextensionsv1.JSON{Raw: []byte(tc.items)}}
			s := dumpingStore(t, v2alpha1.OperationAttachScopeApplication, each, dumping("last", map[string]interface{}{"n": 1}))
			op := s.runOn(t, onStore, `{"to":"where"}`)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
			dump := func(n string) *corev1.ConfigMap {
				return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "dump-" + n}}
			}
			for _, n := range names {
				require.NoError(t, client.IgnoreNotFound(s.Client.Delete(context.Background(), dump(n))))
			}
			s.restarts(t, op, tc.ask)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %v", op.Status.Message, op.Status.Attempts)
			var again []string
			for _, n := range names {
				if s.Client.Get(context.Background(), client.ObjectKeyFromObject(dump(n)), &corev1.ConfigMap{}) == nil {
					again = append(again, n)
				}
			}
			require.Equal(t, tc.again, again)
		})
	}
}
