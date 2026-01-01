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

package fleet

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/pkg/util/singleton"
	wfcontext "github.com/kubevela/workflow/pkg/context"
	"github.com/kubevela/workflow/pkg/cue/model"
	"github.com/kubevela/workflow/pkg/cue/process"
	"github.com/kubevela/workflow/pkg/mock"
	providertypes "github.com/kubevela/workflow/pkg/providers/types"
	"github.com/kubevela/workflow/pkg/tasks/custom"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// action is a step that a message does not end, as the mock has it.
type action struct{ mock.Action }

func (a *action) Message(message string) { a.Msg = message }

// memory is what a workflow keeps of its steps.
type memory struct {
	wfcontext.Context
	values map[string]string
}

func (m memory) GetMutableValue(path ...string) string { return m.values[strings.Join(path, ".")] }

func (m memory) SetMutableValue(value string, path ...string) {
	m.values[strings.Join(path, ".")] = value
}

// hub is one that a step runs on, again and again.
type hub struct {
	*testing.T
	client.Client
	memory memory
	// step, session, who and def are the running step's.
	step, session, who, def string
	rollout                 oamprovidertypes.ClusterRollout
	// fails has every call to the API server for it fail so.
	fails func(verb string, o runtime.Object) error
	// writes are the writes that were asked for.
	writes []string
}

func newHub(t *testing.T, objs ...client.Object) *hub {
	t.Helper()
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, corev1.AddToScheme(s))
	h := &hub{T: t, memory: memory{values: map[string]string{}}, step: "one", session: "abc", who: "ann", def: "vela-system"}
	h.fails = func(string, runtime.Object) error { return nil }
	wrote := func(verb string, o client.Object) error {
		h.writes = append(h.writes, verb+" "+o.GetName())
		return h.fails(verb, o)
	}
	h.Client = fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).
		WithStatusSubresource(&v1beta1.ClusterPool{}, &v1beta1.SpokeCluster{}, &v1beta1.ClusterRollout{}).
		WithInterceptorFuncs(interceptor.Funcs{
			Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
				if err := h.fails("get", o); err != nil {
					return err
				}
				return c.Get(ctx, key, o, opts...)
			},
			List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
				if err := h.fails("list", l); err != nil {
					return err
				}
				return c.List(ctx, l, opts...)
			},
			Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
				if err := wrote("create", o); err != nil {
					return err
				}
				return c.Create(ctx, o, opts...)
			},
			Patch: func(ctx context.Context, c client.WithWatch, o client.Object, p client.Patch, opts ...client.PatchOption) error {
				if err := wrote("patch", o); err != nil {
					return err
				}
				return c.Patch(ctx, o, p, opts...)
			},
		}).Build()
	singleton.KubeClient.Set(h.Client)
	return h
}

// answer is what a step made of its calls.
type answer struct {
	cue.Value
	phase, says string
	err         error
}

// run looks at a step that is src once.
func (h *hub) run(src string) answer {
	h.Helper()
	p := process.NewContext(process.ContextData{Name: "nightly", Namespace: "infra"})
	p.PushData(model.ContextStepName, h.step)
	p.PushData(model.ContextStepSessionID, h.session)
	act := &action{}
	ctx := providertypes.WithRuntimeParams(context.Background(), providertypes.RuntimeParams{ProcessContext: p, WorkflowContext: h.memory})
	ctx = oamprovidertypes.WithRuntimeParams(ctx, oamprovidertypes.RuntimeParams{Action: act, KubeClient: h.Client, ClusterRollout: h.rollout})
	ctx = renderscope.With(ctx, renderscope.Scope{AppNamespace: "infra", Tier: renderscope.TierOf(h.def),
		Definition: renderscope.DefinitionRef{Kind: "WorkflowStepDefinition", Name: "mine", Namespace: h.def}})
	if h.who != "" {
		ctx = request.WithUser(ctx, &user.DefaultInfo{Name: h.who})
	}
	pkg, err := cuexruntime.NewInternalPackage(ProviderName, GetTemplate(), GetProviders())
	require.NoError(h, err)
	if !strings.Contains(src, "import ") {
		src = "import \"vela/fleet\"\n" + src
	}
	v, err := cuex.NewCompilerWithInternalPackages(pkg).CompileStringWithOptions(ctx, src)
	return answer{Value: v, phase: act.Phase, says: act.Msg, err: custom.ResolveActionBreak(err)}
}

// good runs src, which has to be done, and decodes what the call named do returned.
func (h *hub) good(src string, into any) {
	h.Helper()
	a := h.run(src)
	require.NoError(h, a.err)
	require.NotContains(h, []string{"Fail", "Wait"}, a.phase, a.says)
	require.NoError(h, a.LookupPath(cue.ParsePath("do.$returns")).Decode(into))
}

// ends runs src, and wants the step to end or wait as phase, saying what.
func (h *hub) ends(src, phase, says string) {
	h.Helper()
	a := h.run(src)
	require.NoError(h, a.err)
	require.Equal(h, phase, a.phase, a.says)
	require.Equal(h, says, a.says)
}

func meta(name string, labels map[string]string) metav1.ObjectMeta {
	return metav1.ObjectMeta{Namespace: "infra", Name: name, UID: types.UID(name), Labels: labels}
}

func cluster(name string) *v1beta1.SpokeCluster {
	sc := &v1beta1.SpokeCluster{ObjectMeta: meta(name, map[string]string{"region": "eu", v1beta1.LabelClusterPool: "web", v1beta1.LabelClusterPoolIndex: "0"})}
	sc.Spec.Credential = v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeCredentialProvider, CredentialProvider: &v1beta1.CredentialProviderCredential{Name: "secret"}}
	sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "standard"}
	sc.Status = v1beta1.SpokeClusterStatus{ClusterInfo: &v1beta1.SpokeClusterInfo{APIServerEndpoint: "https://secret.example"}, Connection: v1beta1.ConnectionStateConnected, AssignedBlueprint: &v1beta1.BlueprintReference{Name: "standard", Revision: "standard-v2.0.0"},
		DispatchedRevision: "standard-v1.0.0", Health: &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing, Message: "plane ingress"},
		Planes: []v1beta1.SpokeClusterPlane{{Name: "ingress", Revision: "ingress-v1.0.0", Phase: "Running", Message: "ok", Outputs: map[string]string{"domain": "eu.example"}}, {Name: "bare"}}}
	return sc
}

func TestReadingClusters(t *testing.T) {
	other := cluster("us-1")
	other.Labels = map[string]string{"region": "us"}
	pinned := cluster("eu-0")
	pinned.Labels, pinned.Spec.BlueprintRef.Revision = map[string]string{"region": "eu"}, "standard-v1.0.0"
	elsewhere := cluster("eu-9")
	elsewhere.Namespace = "theirs"
	h := newHub(t, elsewhere, cluster("eu-1"), other, pinned, &v1beta1.SpokeCluster{ObjectMeta: meta("us-2", nil)})
	var got FoundCluster
	h.good(`do: fleet.#GetCluster & {$params: name: "eu-1"}`, &got)
	want := Cluster{Name: "eu-1", Namespace: "infra", Labels: map[string]string{"region": "eu", v1beta1.LabelClusterPool: "web", v1beta1.LabelClusterPoolIndex: "0"},
		Connection: "Connected", Blueprint: ClusterBlueprint{Name: "standard"}, AssignedRevision: "standard-v2.0.0", DispatchedRevision: "standard-v1.0.0",
		Health: ClusterHealth{Status: "Progressing", Message: "plane ingress"}, Pool: "web", Index: ptr.To(int32(0)),
		Planes: []ClusterPlane{{Name: "ingress", Revision: "ingress-v1.0.0", Phase: "Running", Message: "ok", Outputs: map[string]string{"domain": "eu.example"}}, {Name: "bare", Outputs: map[string]string{}}}}
	require.Equal(t, FoundCluster{Found: true, Cluster: want}, got)
	raw, err := h.run(`do: fleet.#GetCluster & {$params: name: "eu-1"}`).MarshalJSON()
	require.NoError(t, err)
	require.NotContains(t, string(raw), "secret", "how it is reached is nobody's to read here")

	got = FoundCluster{}
	h.good(`do: fleet.#GetCluster & {$params: name: "nope"}`, &got)
	require.Equal(t, FoundCluster{Cluster: Cluster{Name: "nope", Namespace: "infra", Labels: map[string]string{}, Planes: []ClusterPlane{}}}, got)

	for params, want := range map[string]string{
		`{}`:                       "eu-0 eu-1 us-1 us-2",
		`labels: region: "eu"`:     "eu-0 eu-1",
		`{namespace: "infra"}`:     "eu-0 eu-1 us-1 us-2",
		`labels: region: "nobody"`: "",
	} {
		var all Clusters
		h.good(`do: fleet.#ListClusters & {$params: `+params+`}`, &all)
		names := []string{}
		for _, c := range all.Clusters {
			names = append(names, c.Name)
			if c.Name == "eu-1" {
				require.Equal(t, want0(c), want0(clusterOf(cluster("eu-1"))))
			}
			if c.Name == "eu-0" {
				require.Equal(t, "standard-v1.0.0", c.Blueprint.Revision)
				require.Nil(t, c.Index)
			}
		}
		require.Equal(t, want, strings.Join(names, " "), params)
	}
}

// want0 is c as text, since an index is a pointer.
func want0(c Cluster) string {
	i := *c.Index
	c.Index = nil
	return fmt.Sprint(c, i)
}

func TestWhetherAClusterHasData(t *testing.T) {
	claim := func(ns, name string, phase corev1.PersistentVolumeClaimPhase) *corev1.PersistentVolumeClaim {
		return &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Status: corev1.PersistentVolumeClaimStatus{Phase: phase}}
	}
	h := newHub(t, cluster("eu-1"), claim("shop", "pg-1", corev1.ClaimBound), claim("blog", "draft", corev1.ClaimPending))
	for params, want := range map[string]ClusterData{
		`name: "eu-1"`:                         {Found: true, Data: true, Claims: []Named{{Name: "pg-1", Namespace: "shop"}}, Message: "shop/pg-1"},
		`{name: "eu-1", namespaces: ["shop"]}`: {Found: true, Data: true, Claims: []Named{{Name: "pg-1", Namespace: "shop"}}, Message: "shop/pg-1"},
		`{name: "eu-1", namespaces: ["blog"]}`: {Found: true, Claims: []Named{}},
		`name: "eu-2"`:                         {Data: true, Claims: []Named{}, Message: "there is no cluster eu-2 in namespace infra"},
	} {
		var got ClusterData
		h.good(`do: fleet.#ClusterData & {$params: `+params+`}`, &got)
		require.Equal(t, want, got, params)
	}
	h.fails = func(verb string, o runtime.Object) error {
		if _, is := o.(*corev1.PersistentVolumeClaimList); is {
			return errors.New("no answer")
		}
		return nil
	}
	var got ClusterData
	h.good(`do: fleet.#ClusterData & {$params: name: "eu-1"}`, &got)
	require.Equal(t, ClusterData{Found: true, Data: true, Claims: []Named{}, Message: "can't tell: no answer"}, got)

	quiet := cluster("eu-1")
	quiet.Status.UnansweredSince = ptr.To(metav1.NewTime(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)))
	require.Equal(t, "2026-01-02T03:04:05Z", clusterOf(quiet).UnansweredSince)
}

func TestReadingABlueprint(t *testing.T) {
	bp := &v1beta1.ClusterBlueprint{ObjectMeta: meta("standard", nil), Status: v1alpha1.PublishedStatus{LatestRevision: "standard-v10.0.0"}}
	objs := []client.Object{bp}
	for name, version := range map[string]string{"standard-v2.0.0": "2.0.0", "standard-v10.0.0": "10.0.0", "standard-v9.1.0": "9.1.0", "standard-v9.1.0-rc.1": "9.1.0-rc.1", "standard-edge-v3.0.0": "3.0.0"} {
		objs = append(objs, &v1beta1.ClusterBlueprintRevision{ObjectMeta: meta(name, nil), Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: version}})
	}
	h := newHub(t, objs...)
	var got Blueprint
	h.good(`do: fleet.#GetBlueprint & {$params: name: "standard"}`, &got)
	require.Equal(t, Blueprint{Found: true, Name: "standard", Namespace: "infra", LatestRevision: "standard-v10.0.0", Revisions: []BlueprintRevision{
		{"standard-v10.0.0", "10.0.0"}, {"standard-v9.1.0", "9.1.0"}, {"standard-v9.1.0-rc.1", "9.1.0-rc.1"}, {"standard-v2.0.0", "2.0.0"}}}, got)
	got = Blueprint{}
	h.good(`do: fleet.#GetBlueprint & {$params: name: "nope"}`, &got)
	require.Equal(t, Blueprint{Name: "nope", Namespace: "infra", Revisions: []BlueprintRevision{}}, got)
}

// calledFor is each function with parameters that it takes.
var calledFor = map[string]string{
	"#GetCluster": `name: "eu-1"`, "#ListClusters": `{}`, "#ClusterData": `name: "eu-1"`, "#GetBlueprint": `name: "standard"`,
	"#CurrentRollout": `{}`, "#SelectClusters": `{}`, "#MoveClusters": `clusters: ["eu-1"]`, "#WaitClusters": `timeout: "1m"`, "#RollClusters": `timeout: "1m"`, "#UndoRollout": `timeout: "1m"`,
	"#StartRollout": `blueprint: "standard"`, "#GetRollout": `name: "r"`, "#WaitRollout": `name: "r"`, "#RunRollout": `blueprint: "standard"`,
	"#GetPool": `name: "web"`, "#ListPools": `{}`, "#ScalePool": `{name: "web", replicas: 5}`, "#WaitPool": `name: "web"`, "#ScalePoolAndWait": `{name: "web", replicas: 5}`,
	"#ReplaceMember": `{name: "web", index: 0}`, "#ReplaceMemberAndWait": `{name: "web", index: 0}`,
}

// inRollout are those that work in a step of a ClusterRollout only.
var inRollout = map[string]bool{"#CurrentRollout": true, "#SelectClusters": true, "#MoveClusters": true, "#WaitClusters": true, "#RollClusters": true, "#UndoRollout": true}

// writing are those that change the hub as whoever the step acts as.
var writing = map[string]bool{"#StartRollout": true, "#RunRollout": true, "#ScalePool": true, "#ScalePoolAndWait": true, "#ReplaceMember": true, "#ReplaceMemberAndWait": true}

func TestEveryFunction(t *testing.T) {
	declared := regexp.MustCompile(`(?m)^(#\w+): \{\n\t#provider: "fleet"\n\t#do: +"([\w-]+)"`).FindAllStringSubmatch(GetTemplate(), -1)
	require.Len(t, declared, len(GetProviders()))
	require.Len(t, calledFor, len(declared))
	forbidden := kerrors.NewForbidden(schema.GroupResource{Resource: "things"}, "x", nil)
	for _, d := range declared {
		name, do := d[1], d[2]
		t.Run(name, func(t *testing.T) {
			require.Contains(t, GetProviders(), do)
			require.FileExists(t, filepath.Join("examples", do+".cue"))
			require.Contains(t, calledFor, name)
			call := fmt.Sprintf("do: fleet.%s & {$params: %s}", name, calledFor[name])

			h := newHub(t, poolWith(2)...)
			h.def = "team"
			require.ErrorContains(t, h.run(call).err, "may not call vela/fleet."+name+": only definitions installed in vela-system may")
			h.def = "vela-system"
			if inRollout[name] {
				require.ErrorContains(t, h.run(call).err, "vela/fleet."+name+" works in a step of a ClusterRollout only")
				return
			}
			h.fails = func(string, runtime.Object) error { return forbidden }
			require.ErrorContains(t, h.run(call).err, "vela/fleet."+name+": ", "what cannot be read is not what is not there")
			h.fails = func(string, runtime.Object) error { return nil }

			if !strings.HasPrefix(name, "#Replace") && !strings.HasPrefix(name, "#Scale") {
				require.ErrorContains(t, h.run(strings.Replace(call+"\n", "$params: ", `$params: {namespace: "theirs"} & {`, 1)+"}").err, "theirs", "another namespace is read as any other step may")
			}
			h.who = ""
			_ = h.run(call)
			require.Empty(t, h.writes, "a write is somebody's")
			if !writing[name] {
				return
			}
			require.ErrorContains(t, h.run(call).err, "vela/fleet."+name+" works only where the workflow's steps act as somebody")
			h.who = "ann"
			require.NoError(t, h.run(call).err)
			require.Len(t, h.writes, 1)
			require.NoError(t, h.run(call).err)
			require.Len(t, h.writes, 1, "a step that looks again does not do it again")
			h.fails = func(verb string, _ runtime.Object) error {
				if verb == "patch" || verb == "create" {
					return forbidden
				}
				return nil
			}
			h.session, h.memory.values = "def", map[string]string{}
			again := strings.NewReplacer("5", "4", "index: 0", "index: 1").Replace(call)
			require.ErrorContains(t, h.run(again).err, "vela/fleet."+name+": ")
			require.ErrorContains(t, h.run(again).err, "forbidden")
		})
	}
}

func TestLongLists(t *testing.T) {
	var objs []client.Object
	for i := range maxListed + 1 {
		objs = append(objs, &v1beta1.SpokeCluster{ObjectMeta: meta(fmt.Sprintf("c-%d", i), map[string]string{"n": fmt.Sprint(min(i, 1))})},
			&v1beta1.ClusterPool{ObjectMeta: meta(fmt.Sprintf("p-%d", i), map[string]string{"n": fmt.Sprint(min(i, 1))})})
	}
	h := newHub(t, objs...)
	for name, key := range map[string]string{"#ListClusters": "clusters", "#ListPools": "pools"} {
		require.ErrorContains(t, h.run(`do: fleet.`+name+` & {$params: {}}`).err, "there are 501, and at most 500 are listed")
		a := h.run(`do: fleet.` + name + ` & {$params: labels: n: "1"}`)
		require.NoError(t, a.err)
		n, err := a.LookupPath(cue.ParsePath("do.$returns." + key)).Len().Int64()
		require.NoError(t, err)
		require.EqualValues(t, 500, n)
	}
}

// Should a definition of somebody else's ever get to call these, it writes where that definition may.
func TestADefinitionWritesWhereItMay(t *testing.T) {
	c := &caller{Client: newHub(t).Client, do: "vela/fleet.#StartRollout"}
	for ns, refused := range map[string]bool{"infra": false, "theirs": true} {
		ctx := renderscope.With(request.WithUser(context.Background(), &user.DefaultInfo{Name: "ann"}), renderscope.Scope{AppNamespace: "infra", Tier: renderscope.TierTenant,
			Definition: renderscope.DefinitionRef{Kind: "WorkflowStepDefinition", Name: "mine", Namespace: "infra"}})
		require.Equal(t, refused, c.may(ctx, kindRollout, ns, "r") != nil, ns)
	}
}

func TestOutsideAWorkflow(t *testing.T) {
	for want, do := range map[string]func(p oamprovidertypes.RuntimeParams) error{
		"vela/fleet.#GetPool: namespace is required outside a workflow": func(p oamprovidertypes.RuntimeParams) error {
			_, err := GetPool(context.Background(), &oamprovidertypes.Params[Named]{Params: Named{Name: "web"}, RuntimeParams: p})
			return err
		},
		"vela/fleet.#GetPool: name is required": func(p oamprovidertypes.RuntimeParams) error {
			_, err := GetPool(context.Background(), &oamprovidertypes.Params[Named]{Params: Named{Namespace: "infra"}, RuntimeParams: p})
			return err
		},
		"vela/fleet.#StartRollout: name is required outside a workflow": func(p oamprovidertypes.RuntimeParams) error {
			_, err := StartRollout(context.Background(), &oamprovidertypes.Params[StartVars]{Params: StartVars{Namespace: "infra", Blueprint: "standard"}, RuntimeParams: p})
			return err
		},
	} {
		require.EqualError(t, do(oamprovidertypes.RuntimeParams{KubeClient: newHub(t).Client}), want)
	}
}

// Every example compiles, and does something with a hub that has what it names.
func TestExamples(t *testing.T) {
	files, err := filepath.Glob("examples/*.cue")
	require.NoError(t, err)
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			src, err := os.ReadFile(file)
			require.NoError(t, err)
			ro := rollout("standard-v2")
			ro.Spec.TargetBlueprint.Revision = ""
			h := newHub(t, append(poolWith(2), cluster("eu-1"), ro, &v1beta1.ClusterBlueprint{ObjectMeta: meta("standard", nil)})...)
			inside := []string{"current-rollout", "select-clusters", "move-clusters", "wait-clusters", "roll-clusters", "undo-rollout", "start-listed-rollouts"}
			if slices.Contains(inside, strings.TrimSuffix(filepath.Base(file), ".cue")) {
				h.rollout = &asked{got: oamprovidertypes.RolloutClusters{Clusters: ro.Status.Clusters}}
			}
			a := h.run(string(src))
			require.NoError(t, a.err)
			require.NotEqual(t, "Fail", a.phase, a.says)
			if a.phase != "Wait" {
				require.NoError(t, a.Validate(cue.Concrete(true)))
			}
		})
	}
}

// asked is a running rollout that answers got, or err.
type asked struct {
	what   string
	step   string
	pick   oamprovidertypes.RolloutPick
	names  []string
	batch  int
	good   oamprovidertypes.RolloutGood
	got    oamprovidertypes.RolloutClusters
	err    error
	within *v1beta1.ClusterRollout
	start  oamprovidertypes.RolloutStart
}

func (a *asked) Started(name string) (*v1beta1.ClusterRollout, error) {
	if a.within == nil || a.within.Name != name {
		return nil, a.err
	}
	return a.within, a.err
}

func (a *asked) Current() *v1beta1.ClusterRollout {
	if a.within == nil {
		return &v1beta1.ClusterRollout{}
	}
	return a.within
}

func (a *asked) Select(step string, pick oamprovidertypes.RolloutPick) (oamprovidertypes.RolloutClusters, error) {
	a.what, a.step, a.pick = "select", step, pick
	return a.got, a.err
}

func (a *asked) Move(step string, names []string, timeout time.Duration) (oamprovidertypes.RolloutClusters, error) {
	a.what, a.step, a.names, a.good.Timeout = "move", step, names, timeout
	return a.got, a.err
}

func (a *asked) Wait(names []string, good oamprovidertypes.RolloutGood) (oamprovidertypes.RolloutClusters, error) {
	a.what, a.names, a.good = "wait", names, good
	return a.got, a.err
}

func (a *asked) Roll(step string, pick oamprovidertypes.RolloutPick, batch int, good oamprovidertypes.RolloutGood) (oamprovidertypes.RolloutClusters, error) {
	a.what, a.step, a.pick, a.batch, a.good = "roll", step, pick, batch, good
	return a.got, a.err
}

func (a *asked) Undo(step string, names []string, timeout time.Duration) (oamprovidertypes.RolloutClusters, error) {
	a.what, a.step, a.names, a.good.Timeout = "undo", step, names, timeout
	return a.got, a.err
}

func (a *asked) Start(step string, what oamprovidertypes.RolloutStart) (*v1beta1.ClusterRollout, oamprovidertypes.Outcome, error) {
	a.what, a.step, a.start = "start", step, what
	if a.got.Failed || a.within == nil {
		return nil, a.got.Outcome, a.err
	}
	return a.within, a.got.Outcome, a.err
}

// A rollout starts others itself: the step only says what.
func TestStartingARolloutInAnother(t *testing.T) {
	h := newHub(t)
	child := rollout("r-data-1")
	child.Status.Phase = v1beta1.RolloutSucceeded
	a := &asked{within: child}
	h.rollout = a
	var got FoundRollout
	h.good(`do: fleet.#RunRollout & {$params: {blueprint: "data", revision: "data-v1.0.0", strategy: "careful", matchLabels: region: "eu", breakRequirements: true}}`, &got)
	require.Equal(t, "r-data-1", got.Name)
	require.Equal(t, []any{"start", "one"}, []any{a.what, a.step})
	require.Equal(t, oamprovidertypes.RolloutStart{Blueprint: "data", Revision: "data-v1.0.0", Strategy: "careful", MatchLabels: map[string]string{"region": "eu"}, BreakRequirements: true}, a.start)
	require.Empty(t, h.rollouts(), "the step creates none")
	h.good(`do: fleet.#RunRollout & {$params: {blueprint: "data", name: "mine"}}`, &got)
	require.Equal(t, "mine", a.start.Name)
	h.good(`do: fleet.#WaitRollout & {$params: name: "r-data-1"}`, &got)
	require.True(t, got.Found && got.Over, "no Role is needed to read it")
	h.good(`do: fleet.#GetRollout & {$params: name: "r-data-1"}`, &got)
	require.Equal(t, "Succeeded", got.Phase)
	h.ends(`do: fleet.#WaitRollout & {$params: name: "other"}`, "Fail", "there is no ClusterRollout other in infra")
	h.ends(`do: fleet.#StartRollout & {$params: {blueprint: "data", namespace: "infra-2"}}`, "Fail", "a ClusterRollout starts others in its own namespace")
	child.Status.Phase = v1beta1.RolloutProgressing
	h.ends(`do: fleet.#RunRollout & {$params: blueprint: "data"}`, "Wait", "ClusterRollout r-data-1 is Progressing: step canary")
	a.got.Outcome = oamprovidertypes.Outcome{Failed: true, Message: "no"}
	h.ends(`do: fleet.#RunRollout & {$params: blueprint: "data"}`, "Fail", "no")
}

// Where the running rollout is not for the blueprint nothing is started, and that is no failure.
func TestNothingToStart(t *testing.T) {
	h := newHub(t)
	of := &v1beta1.ClusterRollout{ObjectMeta: meta("all", nil), Status: v1beta1.ClusterRolloutStatus{TargetBlueprints: []v1beta1.ClusterRolloutTarget{{Name: "data", Revision: "data-v1.0.0"}}}}
	h.rollout = &skips{ClusterRollout: &asked{}, of: of}
	var started Named
	h.good(`do: fleet.#StartRollout & {$params: blueprint: "edge"}`, &started)
	require.Equal(t, Named{Namespace: "infra"}, started)
	for _, call := range []string{`#RunRollout & {$params: blueprint: "edge"}`, `#WaitRollout & {$params: name: ""}`, `#GetRollout & {$params: name: ""}`} {
		var got FoundRollout
		h.good("do: fleet."+call, &got)
		require.False(t, got.Found || got.Over, call)
		require.Equal(t, []string{}, got.Names)
	}
	var is Rollout
	h.good(`do: fleet.#CurrentRollout & {$params: {}}`, &is)
	require.Equal(t, []Target{{Name: "data", Revision: "data-v1.0.0"}}, is.Blueprints)

	of.Status.TargetBlueprints = nil
	require.ErrorContains(t, h.run(`do: fleet.#WaitRollout & {$params: name: ""}`).err, "name is required")
}

// skips is of, which starts nothing.
type skips struct {
	oamprovidertypes.ClusterRollout
	of *v1beta1.ClusterRollout
}

func (s *skips) Current() *v1beta1.ClusterRollout { return s.of }

func TestInsideARollout(t *testing.T) {
	canary := oamprovidertypes.RolloutPick{MatchLabels: map[string]string{"tier": "canary"}, MaxClusters: 3}
	for call, want := range map[string]asked{
		`#SelectClusters & {$params: {matchLabels: tier: "canary", maxClusters: 3}}`:                                              {what: "select", step: "one", pick: canary},
		`#SelectClusters & {$params: {}}`:                                                                                         {what: "select", step: "one"},
		`#MoveClusters & {$params: clusters: ["a", "b"]}`:                                                                         {what: "move", step: "one", names: []string{"a", "b"}, good: oamprovidertypes.RolloutGood{Timeout: 10 * time.Minute}},
		`#MoveClusters & {$params: {clusters: ["a"], timeout: "3m"}}`:                                                             {what: "move", step: "one", names: []string{"a"}, good: oamprovidertypes.RolloutGood{Timeout: 3 * time.Minute}},
		`#WaitClusters & {$params: {timeout: "5m", healthyFor: "1m"}}`:                                                            {what: "wait", good: oamprovidertypes.RolloutGood{Timeout: 5 * time.Minute, HealthyFor: time.Minute}},
		`#WaitClusters & {$params: {timeout: "5m", clusters: []}}`:                                                                {what: "wait", names: []string{}, good: oamprovidertypes.RolloutGood{Timeout: 5 * time.Minute}},
		`#UndoRollout & {$params: timeout: "7m"}`:                                                                                 {what: "undo", step: "one", good: oamprovidertypes.RolloutGood{Timeout: 7 * time.Minute}},
		`#UndoRollout & {$params: {timeout: "7m", clusters: ["a"]}}`:                                                              {what: "undo", step: "one", names: []string{"a"}, good: oamprovidertypes.RolloutGood{Timeout: 7 * time.Minute}},
		`#RollClusters & {$params: {matchLabels: tier: "canary", maxClusters: 3, batchSize: 2, timeout: "5m", healthyFor: "0s"}}`: {what: "roll", step: "one", pick: canary, batch: 2, good: oamprovidertypes.RolloutGood{Timeout: 5 * time.Minute}},
	} {
		h := newHub(t)
		got := &asked{}
		h.rollout = got
		var out RolloutClusters
		h.good("do: fleet."+call, &out)
		require.Equal(t, want, *got, call)
		require.Equal(t, RolloutClusters{Names: []string{}, Clusters: []RolloutCluster{}}, out)
	}
}

func rollout(name string) *v1beta1.ClusterRollout {
	at, since := metav1.NewTime(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)), metav1.NewTime(time.Date(2026, 1, 2, 3, 5, 5, 0, time.FixedZone("", 3600)))
	ro := &v1beta1.ClusterRollout{ObjectMeta: meta(name, nil), Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "standard", Revision: "standard-v2.0.0"},
		Invoker: &v1beta1.ClusterRolloutInvoker{User: "ann"}}}
	ro.Status = v1beta1.ClusterRolloutStatus{Phase: v1beta1.RolloutProgressing, Message: "step canary", TargetRevision: "standard-v2.0.0", Clusters: []v1beta1.ClusterRolloutCluster{
		{Name: "eu-1", UID: "u", Step: "canary", From: "standard-v1.0.0", To: "standard-v2.0.0", MovedAt: &at, HealthySince: &since, PutBack: true, Status: v1beta1.RolloutClusterMoving, Message: "soon"},
		{Name: "eu-2", To: "standard-v2.0.0", Status: v1beta1.RolloutClusterWaiting}}}
	return ro
}

var stood = Rollout{Name: "r", Namespace: "infra", Blueprint: "standard", Revision: "standard-v2.0.0", Blueprints: []Target{}, Phase: "Progressing", Message: "step canary", RolloutClusters: RolloutClusters{
	Names: []string{"eu-1", "eu-2"}, Clusters: []RolloutCluster{
		{Name: "eu-1", Step: "canary", From: "standard-v1.0.0", To: "standard-v2.0.0", MovedAt: "2026-01-02T03:04:05Z", HealthySince: "2026-01-02T02:05:05Z", PutBack: true, Status: "Moving", Message: "soon"},
		{Name: "eu-2", To: "standard-v2.0.0", Status: "Waiting"}}}}

func TestWhatARolloutAnswers(t *testing.T) {
	h := newHub(t)
	a := &asked{within: rollout("r"), got: oamprovidertypes.RolloutClusters{Clusters: rollout("r").Status.Clusters, Outcome: oamprovidertypes.Outcome{Message: "2 selected"}}}
	h.rollout = a
	var current Rollout
	h.good(`do: fleet.#CurrentRollout & {$params: {}}`, &current)
	require.Equal(t, stood, current)
	pick := `do: fleet.#SelectClusters & {$params: {}}`
	var got RolloutClusters
	h.good(pick, &got)
	require.Equal(t, stood.RolloutClusters, got)
	require.Equal(t, "2 selected", h.run(pick).says)

	then := pick + "\nthen: fleet.#MoveClusters & {$params: clusters: do.$returns.names}"
	a.got.Waiting, a.got.Message = true, "not yet"
	h.ends(then, "Wait", "not yet")
	require.Equal(t, "select", a.what, "nothing after it runs")
	a.got.Waiting, a.got.Failed, a.got.Message = false, true, "no"
	h.ends(then, "Fail", "no")
	require.Equal(t, "select", a.what)
	a.err = errors.New("the API server is away")
	require.ErrorContains(t, h.run(pick).err, "the API server is away")
	h.step, a.err = "", nil
	require.ErrorContains(t, h.run(pick).err, "vela/fleet.#SelectClusters: the step has no name")
}

func TestWhatAStepMayNotAskFor(t *testing.T) {
	for call, want := range map[string]string{
		`#RollClusters & {$params: timeout: "soon"}`:                    `timeout "soon" is not a duration such as 10m`,
		`#RollClusters & {$params: timeout: "0s"}`:                      `timeout "0s" is not a duration such as 10m`,
		`#WaitClusters & {$params: {timeout: "1m", healthyFor: "-1m"}}`: `healthyFor "-1m" is not a duration such as 10m`,
		`#WaitClusters & {$params: timeout: "soon"}`:                    `timeout "soon" is not a duration such as 10m`,
		`#UndoRollout & {$params: timeout: "0s"}`:                       `timeout "0s" is not a duration such as 10m`,
	} {
		h := newHub(t)
		a := &asked{}
		h.rollout = a
		h.ends("do: fleet."+call, "Fail", want)
		require.Empty(t, a.what)
	}
	for _, call := range []string{`#SelectClusters & {$params: maxClusters: 0}`, `#RollClusters & {$params: {timeout: "1m", batchSize: 0}}`} {
		h := newHub(t)
		h.rollout = &asked{}
		require.Error(t, h.run("do: fleet."+call).err)
	}
}

func (h *hub) rollouts() []v1beta1.ClusterRollout {
	h.Helper()
	var l v1beta1.ClusterRolloutList
	require.NoError(h, h.List(context.Background(), &l))
	return l.Items
}

func TestStartingARollout(t *testing.T) {
	h := newHub(t)
	plain := `do: fleet.#StartRollout & {$params: blueprint: "standard"}`
	var got Named
	h.good(plain, &got)
	require.Equal(t, Named{Name: "nightly-abc", Namespace: "infra"}, got)
	require.Equal(t, v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "standard"}}, h.rollouts()[0].Spec)
	require.Equal(t, "ClusterRollout nightly-abc started", h.run(plain).says)

	// The webhook writes who created it, and somebody may pause it.
	ro := h.rollouts()[0]
	ro.Spec.Invoker, ro.Spec.Paused = &v1beta1.ClusterRolloutInvoker{User: "ann"}, true
	require.NoError(t, h.Update(context.Background(), &ro))
	h.good(plain, &got)
	require.Len(t, h.rollouts(), 1)
	h.ends(`do: fleet.#StartRollout & {$params: blueprint: "edge"}`, "Fail", "ClusterRollout nightly-abc already exists with different settings: use another name")

	h.good(`do: fleet.#StartRollout & {$params: {name: "mine", blueprint: "edge", revision: "edge-v1.0.0", strategy: "careful", matchLabels: region: "eu"}}`, &got)
	require.Equal(t, Named{Name: "mine", Namespace: "infra"}, got)
	require.Equal(t, v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "edge", Revision: "edge-v1.0.0"},
		StrategyRef: &v1beta1.ClusterRolloutStrategyReference{Name: "careful"}, ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}}, h.rollouts()[0].Spec)

	require.NoError(t, h.Delete(context.Background(), &ro))
	h.ends(plain, "Fail", "ClusterRollout nightly-abc was deleted")
	require.Len(t, h.rollouts(), 1, "one that somebody deleted is not made again")
	h.session = "def"
	h.good(plain, &got)
	require.Equal(t, "nightly-def", got.Name, "the step started again makes another")
	h.ends(`do: fleet.#StartRollout & {$params: blueprint: ""}`, "Fail", "blueprint is required")

	h.session = "ghi"
	h.fails = func(verb string, _ runtime.Object) error {
		if verb == "create" {
			return kerrors.NewAlreadyExists(schema.GroupResource{}, "x")
		}
		return nil
	}
	h.ends(plain, "Wait", "ClusterRollout nightly-ghi was just created")
}

func TestWatchingARollout(t *testing.T) {
	h := newHub(t, rollout("r"))
	var got FoundRollout
	h.good(`do: fleet.#GetRollout & {$params: name: "r"}`, &got)
	require.Equal(t, FoundRollout{Found: true, Rollout: stood}, got)
	got = FoundRollout{}
	h.good(`do: fleet.#GetRollout & {$params: name: "nope"}`, &got)
	require.Equal(t, FoundRollout{Rollout: Rollout{Name: "nope", Namespace: "infra", Blueprints: []Target{}, RolloutClusters: RolloutClusters{Names: []string{}, Clusters: []RolloutCluster{}}}}, got)
	h.ends(`do: fleet.#WaitRollout & {$params: name: "nope"}`, "Fail", "there is no ClusterRollout nope in infra")

	wait := `do: fleet.#WaitRollout & {$params: name: "r"}`
	run := `do: fleet.#RunRollout & {$params: {name: "r", blueprint: "standard", revision: "standard-v2.0.0"}}`
	for _, src := range []string{wait, run} {
		for phase, ends := range map[v1beta1.ClusterRolloutPhase]string{"": "Wait", v1beta1.RolloutPending: "Wait", v1beta1.RolloutProgressing: "Wait", v1beta1.RolloutPaused: "Wait",
			v1beta1.RolloutFailed: "Fail", v1beta1.RolloutRolledBack: "Fail", v1beta1.RolloutSucceeded: ""} {
			ro := h.rollouts()[0]
			ro.Status.Phase = phase
			require.NoError(t, h.Status().Update(context.Background(), &ro))
			says := "ClusterRollout r is " + string(phase) + ": step canary"
			if phase == "" {
				says = "ClusterRollout r is Pending: step canary"
			}
			if ends != "" {
				h.ends(src, ends, says)
				continue
			}
			got = FoundRollout{}
			h.good(src, &got)
			want := FoundRollout{Found: true, Over: true, Rollout: stood}
			want.Phase = "Succeeded"
			require.Equal(t, want, got)
			require.Equal(t, says, h.run(src).says)
		}
	}
	h.ends(`do: fleet.#RunRollout & {$params: blueprint: "standard"}`, "Wait", "ClusterRollout nightly-abc is Pending")
	require.Len(t, h.rollouts(), 2)
	h.ends(`do: fleet.#RunRollout & {$params: {name: "r", blueprint: "edge"}}`, "Fail", "ClusterRollout r already exists with different settings: use another name")
}

// poolWith is a pool of n members, of which every one is ready, and what somebody else labelled as one.
func poolWith(n int32) []client.Object {
	pool := &v1beta1.ClusterPool{ObjectMeta: meta("web", map[string]string{"team": "a"}), Spec: v1beta1.ClusterPoolSpec{Replicas: &n}}
	pool.Status = v1beta1.ClusterPoolStatus{DesiredReplicas: n, Replicas: n, ReadyReplicas: n}
	label := map[string]string{v1beta1.LabelClusterPool: "web", v1beta1.LabelClusterPoolIndex: "7"}
	var objs []client.Object
	for i := range n {
		name := []string{"web-x7k2p", "web-b"}[i]
		m := meta(name, map[string]string{v1beta1.LabelClusterPool: "web", v1beta1.LabelClusterPoolIndex: fmt.Sprint(i)})
		m.OwnerReferences = []metav1.OwnerReference{*metav1.NewControllerRef(pool, v1beta1.SchemeGroupVersion.WithKind("ClusterPool"))}
		objs = append(objs, &v1beta1.SpokeCluster{ObjectMeta: m})
		pool.Status.Members = append(pool.Status.Members, v1beta1.ClusterPoolMember{Name: name, Index: ptr.To(i), Phase: v1beta1.PoolMemberReady, Message: "ok"})
	}
	return append(objs, pool, &v1beta1.SpokeCluster{ObjectMeta: meta("theirs", label)})
}

func (h *hub) pool(change func(p *v1beta1.ClusterPool)) *v1beta1.ClusterPool {
	h.Helper()
	p := &v1beta1.ClusterPool{}
	require.NoError(h, h.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "web"}, p))
	if change != nil {
		change(p)
		status := p.Status.DeepCopy()
		require.NoError(h, h.Update(context.Background(), p))
		p.Status = *status
		require.NoError(h, h.Status().Update(context.Background(), p))
	}
	return p
}

func TestReadingPools(t *testing.T) {
	h := newHub(t, append(poolWith(2), &v1beta1.ClusterPool{ObjectMeta: meta("auto", nil), Spec: v1beta1.ClusterPoolSpec{Autoscaling: &v1beta1.ClusterPoolAutoscaling{}},
		Status: v1beta1.ClusterPoolStatus{DesiredReplicas: 4, Replicas: 3, ReadyReplicas: 2, Message: "making 1"}})...)
	web := Pool{Name: "web", Namespace: "infra", Replicas: 2, Current: 2, Ready: 2, Settled: true, Members: []PoolMember{
		{Name: "web-x7k2p", Index: ptr.To(int32(0)), Phase: "Ready", Message: "ok"}, {Name: "web-b", Index: ptr.To(int32(1)), Phase: "Ready", Message: "ok"}}}
	var got FoundPool
	h.good(`do: fleet.#GetPool & {$params: name: "web"}`, &got)
	require.Equal(t, FoundPool{Found: true, Pool: web}, got)
	got = FoundPool{}
	h.good(`do: fleet.#GetPool & {$params: name: "nope"}`, &got)
	require.False(t, got.Found)
	require.Equal(t, "nope", got.Name)
	var all Pools
	h.good(`do: fleet.#ListPools & {$params: {}}`, &all)
	require.Equal(t, Pools{Pools: []Pool{{Name: "auto", Namespace: "infra", Autoscaling: true, Replicas: 4, Current: 3, Ready: 2, Message: "making 1", Members: []PoolMember{}}, web}}, all)
	all = Pools{}
	h.good(`do: fleet.#ListPools & {$params: labels: team: "a"}`, &all)
	require.Len(t, all.Pools, 1)
}

func TestWaitingForAPool(t *testing.T) {
	h := newHub(t, poolWith(2)...)
	wait := `do: fleet.#WaitPool & {$params: name: "web"}`
	var got FoundPool
	h.good(wait, &got)
	require.True(t, got.Settled)
	h.ends(`do: fleet.#WaitPool & {$params: name: "nope"}`, "Fail", "there is no ClusterPool nope in infra")
	for name, change := range map[string]func(p *v1beta1.ClusterPool){
		"one is not ready":          func(p *v1beta1.ClusterPool) { p.Status.ReadyReplicas = 1 },
		"one is too many":           func(p *v1beta1.ClusterPool) { p.Status.Replicas = 3 },
		"its status is from before": func(p *v1beta1.ClusterPool) { p.Status.ObservedGeneration = -1 },
		"its size was just changed": func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(3)) },
	} {
		h := newHub(t, poolWith(2)...)
		h.pool(change)
		require.Equal(t, "Wait", h.run(wait).phase, name)
	}
	h.pool(func(p *v1beta1.ClusterPool) { p.Status.ReadyReplicas, p.Status.Message = 1, "web-b is not healthy" })
	h.ends(wait, "Wait", "ClusterPool web has 1 of 2 members ready: web-b is not healthy")
}

func TestScalingAPool(t *testing.T) {
	h := newHub(t, poolWith(2)...)
	var got FoundPool
	h.good(`do: fleet.#ScalePool & {$params: {name: "web", replicas: 2}}`, &got)
	require.Empty(t, h.writes, "it has that size")
	h.good(`do: fleet.#ScalePool & {$params: {name: "web", replicas: 0}}`, &got)
	require.EqualValues(t, 0, *h.pool(nil).Spec.Replicas)
	require.EqualValues(t, 0, got.Replicas)
	h.ends(`do: fleet.#ScalePool & {$params: {name: "nope", replicas: 2}}`, "Fail", "there is no ClusterPool nope in infra")
	both := `do: fleet.#ScalePoolAndWait & {$params: {name: "web", replicas: 1}}`
	h.ends(both, "Wait", "ClusterPool web has 2 of 1 members ready")
	h.pool(func(p *v1beta1.ClusterPool) { p.Status.Replicas, p.Status.ReadyReplicas = 1, 1 })
	h.good(both, &got)
	require.True(t, got.Settled)

	h.pool(func(p *v1beta1.ClusterPool) {
		p.Spec.Replicas, p.Spec.Autoscaling = nil, &v1beta1.ClusterPoolAutoscaling{}
	})
	h.writes = nil
	for _, name := range []string{"#ScalePool", "#ScalePoolAndWait"} {
		h.ends(`do: fleet.`+name+` & {$params: {name: "web", replicas: 1}}`, "Fail", "ClusterPool web is autoscaled: change spec.autoscaling instead")
	}
	require.Empty(t, h.writes)
}

func TestAPoolChangedMeanwhileIsNotScaled(t *testing.T) {
	h := newHub(t, poolWith(2)...)
	h.fails = func(verb string, _ runtime.Object) error {
		if verb == "patch" {
			h.fails = func(string, runtime.Object) error { return nil }
			h.pool(func(p *v1beta1.ClusterPool) {
				p.Spec.Replicas, p.Spec.Autoscaling = nil, &v1beta1.ClusterPoolAutoscaling{}
			})
		}
		return nil
	}
	require.ErrorContains(t, h.run(`do: fleet.#ScalePool & {$params: {name: "web", replicas: 1}}`).err, "vela/fleet.#ScalePool: ")
	require.Nil(t, h.pool(nil).Spec.Replicas)
}

func (h *hub) leaving() string {
	h.Helper()
	var out []string
	var spokes v1beta1.SpokeClusterList
	require.NoError(h, h.List(context.Background(), &spokes))
	for _, s := range spokes.Items {
		if s.Annotations[v1beta1.AnnotationPoolMemberLeaving] != "" {
			out = append(out, s.Name)
		}
	}
	return strings.Join(out, " ")
}

func (h *hub) gone(name string) {
	h.Helper()
	require.NoError(h, h.Delete(context.Background(), &v1beta1.SpokeCluster{ObjectMeta: meta(name, nil)}))
}

func TestReplacingAMember(t *testing.T) {
	h := newHub(t, poolWith(2)...)
	first := `do: fleet.#ReplaceMember & {$params: {name: "web", index: 0}}`
	var got Replaced
	h.good(first, &got)
	require.Equal(t, []any{"web-x7k2p", false, true, "web"}, []any{got.Member, got.Gone, got.Found, got.Name})
	require.Equal(t, "web-x7k2p", h.leaving())
	require.Equal(t, "web-x7k2p is leaving", h.run(first).says)

	// The one that takes its place is given its number.
	h.gone("web-x7k2p")
	for _, o := range poolWith(1)[:1] {
		o.SetName("web-new")
		o.SetUID("web-new")
		require.NoError(t, h.Create(context.Background(), o))
	}
	h.writes = nil
	got = Replaced{}
	h.good(first, &got)
	require.Equal(t, []any{"web-x7k2p", true}, []any{got.Member, got.Gone})
	require.Empty(t, h.writes, "it does not go too")
	h.good(`do: fleet.#ReplaceMember & {$params: {name: "web", member: "web-b"}}`, &got)
	require.Equal(t, "web-b", h.leaving(), "what else the step asks is another member")

	h.session = "def"
	h.good(first, &got)
	require.Equal(t, "web-b web-new", h.leaving(), "the step started again replaces another")
}

func TestNoSuchMember(t *testing.T) {
	h := newHub(t, poolWith(2)...)
	for params, want := range map[string]string{
		`{name: "nope", index: 0}`:                 "there is no ClusterPool nope in infra",
		`{name: "web"}`:                            "give member or index, and not both",
		`{name: "web", index: 0, member: "web-b"}`: "give member or index, and not both",
		`{name: "web", index: 2}`:                  "ClusterPool web has no member 2",
		`{name: "web", index: 7}`:                  "ClusterPool web has no member 7",
		`{name: "web", member: "theirs"}`:          "ClusterPool web has no member theirs",
	} {
		h.ends(`do: fleet.#ReplaceMember & {$params: `+params+`}`, "Fail", want)
		h.ends(`do: fleet.#ReplaceMemberAndWait & {$params: `+params+`}`, "Fail", want)
	}
	require.Empty(t, h.writes)
}

func TestReplacingAMemberAndWaiting(t *testing.T) {
	h := newHub(t, poolWith(2)...)
	src := `do: fleet.#ReplaceMemberAndWait & {$params: {name: "web", member: "web-b"}}`
	h.ends(src, "Wait", "web-b is leaving; ClusterPool web has 2 of 2 members ready")
	was := h.pool(nil).Status.Members
	h.pool(func(p *v1beta1.ClusterPool) { p.Status.Members = was[:1] })
	h.ends(src, "Wait", "web-b is leaving; ClusterPool web has 2 of 2 members ready")
	h.pool(func(p *v1beta1.ClusterPool) { p.Status.Members = was })
	h.gone("web-b")
	h.ends(src, "Wait", "web-b is gone; ClusterPool web has 2 of 2 members ready")
	h.pool(func(p *v1beta1.ClusterPool) {
		p.Status.Members, p.Status.Replicas, p.Status.ReadyReplicas = p.Status.Members[:1], 1, 1
	})
	h.ends(src, "Wait", "web-b is gone; ClusterPool web has 1 of 2 members ready")
	h.pool(func(p *v1beta1.ClusterPool) { p.Status.Replicas, p.Status.ReadyReplicas = 2, 2 })
	var got Replaced
	h.good(src, &got)
	require.Equal(t, []any{"web-b", true, true}, []any{got.Member, got.Gone, got.Settled})
}
