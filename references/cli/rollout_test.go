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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	expect "github.com/Netflix/go-expect"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// rolloutHub has the blueprint gpu at 1.0.0 and 2.0.0, with the clusters eu and us on 1.0.0, and a strategy.
type rolloutHub struct {
	client.Client
	// fail refuses a call by its verb and what kind it is of.
	fail func(verb string, o any) error
	// read is run before a rollout is read again, as KubeVela would move it on meanwhile.
	read    func(reads int, ro *v1beta1.ClusterRollout)
	reads   int
	created []*v1beta1.ClusterRollout
	dryRuns int
	// role is set once a role is used.
	role bool
	// as is the config of the person, for a hub that lends roles.
	as *rest.Config
	// mayNot is what a review of access says no to.
	mayNot func(*authorizationv1.ResourceAttributes) bool
}

func inPlatform(name string) metav1.ObjectMeta {
	return metav1.ObjectMeta{Namespace: "vela-system", Name: name, UID: types.UID(name), CreationTimestamp: metav1.NewTime(time.Now().Add(-5 * time.Hour))}
}

func aRollout(name string, change func(*v1beta1.ClusterRollout)) *v1beta1.ClusterRollout {
	ro := &v1beta1.ClusterRollout{ObjectMeta: inPlatform(name), Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "gpu", Revision: "gpu-v2.0.0"},
		Invoker: &v1beta1.ClusterRolloutInvoker{User: "niamh"}},
		Status: v1beta1.ClusterRolloutStatus{Phase: v1beta1.RolloutProgressing, TargetRevision: "gpu-v2.0.0", Counts: &v1beta1.ClusterRolloutCounts{Total: 3, Updated: 1},
			Clusters: []v1beta1.ClusterRolloutCluster{{Name: "eu", From: "gpu-v1.0.0", To: "gpu-v2.0.0", Step: "canary", Status: v1beta1.RolloutClusterMoved}, {Name: "us", From: "gpu-v1.0.0", To: "gpu-v2.0.0", Status: v1beta1.RolloutClusterWaiting}}}}
	if change != nil {
		change(ro)
	}
	return ro
}

// waitingAt has steps wait for approval.
func waitingAt(steps ...string) func(*v1beta1.ClusterRollout) {
	return func(ro *v1beta1.ClusterRollout) {
		ro.Status.Phase = v1beta1.RolloutPaused
		ro.Status.Workflow = &workflowv1alpha1.WorkflowRunStatus{Suspend: true}
		for _, s := range steps {
			ro.Status.Steps = append(ro.Status.Steps, oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: s, Type: "suspend"}})
			ro.Status.Workflow.Steps = append(ro.Status.Workflow.Steps, workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: s, Type: "suspend", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}})
		}
	}
}

func newRolloutHub(objs ...client.Object) *rolloutHub {
	cluster := func(name string) *v1beta1.SpokeCluster {
		return &v1beta1.SpokeCluster{ObjectMeta: inPlatform(name), Spec: v1beta1.SpokeClusterSpec{BlueprintRef: &v1beta1.BlueprintReference{Name: "gpu"}},
			Status: v1beta1.SpokeClusterStatus{AssignedBlueprint: &v1beta1.BlueprintReference{Name: "gpu", Revision: "gpu-v1.0.0"}, DispatchedRevision: "gpu-v1.0.0"}}
	}
	version := func(blueprint, v string) *v1beta1.ClusterBlueprintRevision {
		r := &v1beta1.ClusterBlueprintRevision{ObjectMeta: inPlatform(blueprint + "-v" + v)}
		r.OwnerReferences = []metav1.OwnerReference{{APIVersion: "core.oam.dev/v1beta1", Kind: "ClusterBlueprint", Name: blueprint, UID: types.UID(blueprint)}}
		r.Spec.Version = v
		return r
	}
	blueprint := func(name string) *v1beta1.ClusterBlueprint {
		return &v1beta1.ClusterBlueprint{ObjectMeta: inPlatform(name)}
	}
	strategy := &v1beta1.ClusterRolloutStrategy{ObjectMeta: inPlatform("canary-first"), Spec: v1beta1.ClusterRolloutStrategySpec{Description: "One, then the rest",
		Workflow: v1beta1.ClusterRolloutWorkflow{Steps: []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "canary", Type: "roll-clusters"}}}}}}
	objs = append(objs, cluster("eu"), cluster("us"), blueprint("gpu"), blueprint("llm"), blueprint("draft"), version("gpu", "1.0.0"), version("gpu", "2.0.0"), version("llm", "1.0.0"), strategy)
	h := &rolloutHub{}
	try := func(verb string, o any) error {
		if h.fail == nil {
			return nil
		}
		return h.fail(verb, o)
	}
	h.Client = interceptor.NewClient(fake.NewClientBuilder().WithScheme(velaargs.Scheme).WithObjects(objs...).WithStatusSubresource(&v1beta1.ClusterRollout{}, &v1beta1.Application{}).Build(), interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			if err := try("list", l); err != nil {
				return err
			}
			return c.List(ctx, l, opts...)
		},
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			if err := try("get", o); err != nil {
				return err
			}
			if err := c.Get(ctx, key, o, opts...); err != nil {
				return err
			}
			if ro, ok := o.(*v1beta1.ClusterRollout); ok && h.read != nil {
				h.reads++
				h.read(h.reads, ro)
			}
			return nil
		},
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			if review, ok := o.(*authorizationv1.SelfSubjectAccessReview); ok {
				review.Status.Allowed = h.mayNot == nil || !h.mayNot(review.Spec.ResourceAttributes)
				return nil
			}
			if err := try("create", o); err != nil {
				return err
			}
			if (&client.CreateOptions{}).ApplyOptions(opts).DryRun != nil {
				h.dryRuns++
				return nil
			}
			if err := c.Create(ctx, o, opts...); err != nil {
				return err
			}
			if ro, ok := o.(*v1beta1.ClusterRollout); ok {
				h.created = append(h.created, ro.DeepCopy())
			}
			return nil
		},
		Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			if err := try("update", o); err != nil {
				return err
			}
			if (&client.UpdateOptions{}).ApplyOptions(opts).DryRun != nil {
				h.dryRuns++
				return nil
			}
			return c.Update(ctx, o, opts...)
		},
		Delete: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.DeleteOption) error {
			if err := try("delete", o); err != nil {
				return err
			}
			return c.Delete(ctx, o, opts...)
		},
		Patch: func(ctx context.Context, c client.WithWatch, o client.Object, p client.Patch, opts ...client.PatchOption) error {
			if err := try("patch", o); err != nil {
				return err
			}
			if (&client.PatchOptions{}).ApplyOptions(opts).DryRun != nil {
				return nil
			}
			return c.Patch(ctx, o, p, opts...)
		},
		SubResourcePatch: func(ctx context.Context, c client.Client, sub string, o client.Object, p client.Patch, opts ...client.SubResourcePatchOption) error {
			if err := try("patch", o); err != nil {
				return err
			}
			if (&client.SubResourcePatchOptions{}).ApplyOptions(opts).DryRun != nil {
				return nil
			}
			return c.SubResource(sub).Patch(ctx, o, p, opts...)
		},
	})
	return h
}

// config is empty unless the test has a hub that lends roles.
func (h *rolloutHub) config() *rest.Config {
	if h.as != nil {
		return h.as
	}
	return &rest.Config{}
}

func (h *rolloutHub) rollout(t *testing.T, name string) *v1beta1.ClusterRollout {
	t.Helper()
	ro := &v1beta1.ClusterRollout{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, ro))
	return ro
}

func setGlobal(t *testing.T, flag *bool, to bool) {
	t.Helper()
	was := *flag
	*flag = to
	t.Cleanup(func() { *flag = was })
}

type newCommand func(c velaargs.Args, order string, streams util.IOStreams) *cobra.Command

func runIn(h *rolloutHub, make newCommand, streams util.IOStreams, args ...string) error {
	c := velaargs.Args{}
	c.SetClient(h)
	if err := c.SetConfig(h.config()); err != nil {
		return err
	}
	cmd := make(c, "", streams)
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetArgs(args)
	return cmd.Execute()
}

// asScript runs a command as a script does, with stdin to read.
func asScript(t *testing.T, h *rolloutHub, make newCommand, stdin string, args ...string) (out, errOut string, err error) {
	t.Helper()
	var o, e bytes.Buffer
	err = runIn(h, make, util.IOStreams{In: strings.NewReader(stdin), Out: &o, ErrOut: &e}, args...)
	return o.String(), e.String(), err
}

// asPerson runs a command in a terminal, typing answers one after another.
func asPerson(t *testing.T, h *rolloutHub, make newCommand, answers []string, args ...string) (out, screen string, err error) {
	t.Helper()
	t.Setenv("CI", "")
	t.Setenv("ACCESSIBLE", "1")
	seen, o := &bytes.Buffer{}, &bytes.Buffer{}
	console, err := expect.NewConsole(expect.WithStdout(seen))
	require.NoError(t, err)
	drained := newDrain(console)
	for _, a := range answers {
		_, err := console.SendLine(a)
		require.NoError(t, err)
	}
	err = runIn(h, make, util.IOStreams{In: console.Tty(), Out: o, ErrOut: console.Tty()}, args...)
	// What is still unread when a terminal closes may be lost, so its end is waited for first.
	_, werr := console.Tty().WriteString(endOfScreen)
	require.NoError(t, werr)
	<-drained
	require.NoError(t, console.Tty().Close())
	_ = console.Close()
	return o.String(), strings.ReplaceAll(seen.String(), endOfScreen, ""), err
}

const endOfScreen = "-- end of the screen --"

func newDrain(console *expect.Console) chan struct{} {
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		_, _ = console.ExpectString(endOfScreen)
	}()
	return drained
}

// runRollout runs `vela rollout` as a script does.
func runRollout(t *testing.T, h *rolloutHub, args ...string) (out, errOut string, err error) {
	t.Helper()
	return asScript(t, h, NewRolloutCommand, "", args...)
}

// typeIntoRollout runs `vela rollout` in a terminal.
func typeIntoRollout(t *testing.T, h *rolloutHub, answers []string, args ...string) (out, screen string, err error) {
	t.Helper()
	return asPerson(t, h, NewRolloutCommand, answers, args...)
}

func quickly(t *testing.T) {
	t.Helper()
	was := rolloutPollInterval
	rolloutPollInterval = time.Millisecond
	t.Cleanup(func() { rolloutPollInterval = was })
}

func squeeze(s string) string { return regexp.MustCompile(` {2,}`).ReplaceAllString(s, "|") }

func refusedByRBAC(o any) error {
	return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: "clusterrollouts"}, "", errors.New(`User "aoife" cannot do that`))
}

func refusedByWebhook(why string) error {
	return &apierrors.StatusError{ErrStatus: metav1.Status{Status: metav1.StatusFailure, Code: 403, Reason: metav1.StatusReasonForbidden,
		Message: `admission webhook "validating.core.oam.dev.v1beta1.clusterrollouts" denied the request: ` + why}}
}

func TestRolloutsAreListed(t *testing.T) {
	elsewhere := aRollout("other", waitingAt("ok"))
	elsewhere.Namespace = "edge"
	h := newRolloutHub(aRollout("gpu-1", nil), elsewhere)
	for _, verb := range []string{"list", "ls"} {
		out, _, err := runRollout(t, h, verb)
		require.NoError(t, err)
		require.Equal(t, "NAME|TARGET|STATUS|UPDATED|STRATEGY|AGE|MESSAGE\ngpu-1|gpu 2.0.0|Progressing|1/3|-|5h|-\n", squeeze(out))
	}
	out, _, err := runRollout(t, h, "list", "-A")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "NAMESPACE|NAME|")
	require.Contains(t, squeeze(out), "edge|other|gpu 2.0.0|Paused|")

	out, _, err = runRollout(t, h, "list", "-o", "json")
	require.NoError(t, err)
	var got []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got, 1)

	out, errOut, err := runRollout(t, h, "list", "-n", "empty")
	require.NoError(t, err)
	require.Empty(t, out)
	require.Contains(t, errOut, "no rollouts in empty")

	out, _, err = runRollout(t, h, "list", "-n", "empty", "-o", "json")
	require.NoError(t, err)
	require.Equal(t, "[]\n", out)

	_, _, err = runRollout(t, h, "list", "-A", "-n", "edge")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
}

func TestARolloutIsShown(t *testing.T) {
	h := newRolloutHub(aRollout("gpu-1", waitingAt("approve-eu")))
	out, _, err := runRollout(t, h, "show", "gpu-1")
	require.NoError(t, err)
	for _, says := range []string{"gpu 2.0.0", "Paused", "niamh", "1 of 3 updated", "approve-eu", "CLUSTER|STEP|FROM|TO|STATUS", "eu|canary|1.0.0|2.0.0|Moved", "vela rollout approve gpu-1"} {
		require.Contains(t, squeeze(out), says)
	}

	out, _, err = runRollout(t, h, "show", "gpu-1", "-o", "json")
	require.NoError(t, err)
	var got struct {
		May []string `json:"may"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Equal(t, []string{"pause", "approve", "terminate"}, got.May, "what may be done is said as the commands say it")

	_, _, err = runRollout(t, h, "show", "none")
	require.EqualError(t, err, "there is no rollout none in namespace vela-system")
	require.Equal(t, ui.CodeFailed, ui.ExitCode(err))
}

func TestAScriptMustNameWhatATerminalAsksFor(t *testing.T) {
	h := newRolloutHub(aRollout("gpu-1", waitingAt("ok")))
	for _, args := range [][]string{{"show"}, {"preview"}, {"start"}, {"watch"}, {"approve"}, {"pause"}, {"resume"}, {"terminate"}, {"strategy", "show"}} {
		_, _, err := runRollout(t, h, args...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", args, err)
		require.ErrorContains(t, err, "is required", "%v", args)
	}
	for _, args := range [][]string{{"show", "a", "b"}, {"list", "a"}, {"show", "gpu-1", "-o", "xml"}, {"start", "gpu", "--timeout", "1m"}, {"start", "gpu@1.0.0", "--to", "2.0.0"}, {"start", "gpu", "llm", "--to", "2.0.0"}, {"start", "gpu", "llm"}, {"start", "gpu", "gpu"}, {"nonsense"}} {
		_, _, err := runRollout(t, h, args...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", args, err)
	}
	require.Empty(t, h.created)

	out, screen, err := typeIntoRollout(t, h, []string{"1"}, "show")
	require.NoError(t, err)
	require.Contains(t, out, "gpu-1")
	require.Contains(t, screen, "Rollout: gpu-1")
}

func TestWhatARolloutWouldDoIsPreviewed(t *testing.T) {
	h := newRolloutHub()
	for _, args := range [][]string{{"preview", "gpu"}, {"preview", "gpu", "--to", "2.0.0"}, {"preview", "gpu@v2.0.0"}, {"preview", "gpu", "--to", "gpu-v2.0.0"}} {
		out, _, err := runRollout(t, h, args...)
		require.NoError(t, err, "%v", args)
		require.Contains(t, squeeze(out), "eu|1|1.0.0|2.0.0|updated", "%v", args)
	}
	out, _, err := runRollout(t, h, "preview", "gpu", "-o", "yaml")
	require.NoError(t, err)
	require.Contains(t, out, "revision: gpu-v2.0.0")
	require.Empty(t, h.created)
	require.Zero(t, h.dryRuns)

	_, _, err = runRollout(t, h, "preview", "gpu", "--to", "9.0.0")
	require.EqualError(t, err, "blueprint gpu has no version 9.0.0: it has 2.0.0, 1.0.0")
	_, _, err = runRollout(t, h, "preview", "draft")
	require.EqualError(t, err, "there is no published version of a blueprint draft in namespace vela-system")
}

func TestARolloutIsStarted(t *testing.T) {
	h := newRolloutHub()
	_, errOut, err := runRollout(t, h, "start", "gpu")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
	require.ErrorContains(t, err, "--yes")
	require.Contains(t, squeeze(errOut), "eu|1|1.0.0|2.0.0|updated", "what it would do is shown first")
	require.Contains(t, errOut, "2 clusters would be updated.")
	require.Empty(t, h.created)

	setGlobal(t, &assumeYes, true)
	out, _, err := runRollout(t, h, "start", "gpu", "--strategy", "canary-first")
	require.NoError(t, err)
	require.Len(t, h.created, 1)
	require.Equal(t, "gpu-v2.0.0", h.created[0].Spec.TargetBlueprint.Revision, "the version that was previewed is the one it goes to")
	require.Equal(t, "canary-first", h.created[0].Spec.StrategyRef.Name)
	require.False(t, h.created[0].Spec.BreakRequirements)
	require.Equal(t, "Rollout "+h.created[0].Name+" started.\n", out)

	out, _, err = runRollout(t, h, "start", "gpu@1.0.0", "llm", "--strategy", "canary-first", "--break-requirements", "-o", "json")
	require.NoError(t, err)
	require.Nil(t, h.created[1].Spec.TargetBlueprint)
	require.Equal(t, []v1beta1.ClusterRolloutTarget{{Name: "gpu", Revision: "gpu-v1.0.0"}, {Name: "llm", Revision: "llm-v1.0.0"}}, h.created[1].Spec.TargetBlueprints)
	require.True(t, h.created[1].Spec.BreakRequirements)
	require.True(t, json.Valid([]byte(out)), out)
}

func TestARolloutSaysWhichItWouldWaitFor(t *testing.T) {
	h := newRolloutHub(aRollout("gpu-1", waitingAt("approve-eu")), aRollout("gpu-2", func(ro *v1beta1.ClusterRollout) {
		ro.Status = v1beta1.ClusterRolloutStatus{Phase: v1beta1.RolloutPending, WaitsFor: []string{"gpu-1"}}
	}))
	eu := &v1beta1.SpokeCluster{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "eu"}, eu))
	eu.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "gpu-1", UID: "gpu-1"}
	require.NoError(t, h.Client.Update(context.Background(), eu))

	out, errOut, err := runRollout(t, h, "preview", "gpu")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "Would wait for these rollouts to finish\nROLLOUT|STATUS|HAS CLUSTERS\ngpu-1|Paused|eu\ngpu-2|Pending|-\n")
	require.Contains(t, errOut, "Nothing changes until those rollouts finish. To end one: vela rollout terminate gpu-1")
	out, _, err = runRollout(t, h, "preview", "gpu", "-o", "json")
	require.NoError(t, err)
	var got struct {
		WaitsFor []struct{ Name, Phase string } `json:"waitsFor"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Len(t, got.WaitsFor, 2)
	out, _, err = runRollout(t, h, "preview", "llm")
	require.NoError(t, err)
	require.NotContains(t, out, "wait")

	setGlobal(t, &assumeYes, true)
	out, errOut, err = runRollout(t, h, "start", "gpu")
	require.NoError(t, err)
	require.Contains(t, errOut, "Would wait for these rollouts to finish")
	require.Equal(t, "Rollout "+h.created[0].Name+" created. It waits for gpu-1, gpu-2 to finish.\n", out)
}

func TestARolloutIsStartedFromATerminal(t *testing.T) {
	h := newRolloutHub()
	// The blueprint, its version, the strategy, and yes.
	out, screen, err := typeIntoRollout(t, h, []string{"1", "2", "2", "y"}, "start")
	require.NoError(t, err, screen)
	require.Len(t, h.created, 1)
	require.Equal(t, "gpu-v1.0.0", h.created[0].Spec.TargetBlueprint.Revision)
	require.Equal(t, "canary-first", h.created[0].Spec.StrategyRef.Name)
	require.Contains(t, out, "started.")
	require.NotContains(t, screen, "draft", "nothing of it is published")
	require.Contains(t, screen, "vela rollout start gpu --to 1.0.0 --strategy canary-first --yes")

	_, _, err = typeIntoRollout(t, h, []string{"n"}, "start", "gpu")
	require.ErrorIs(t, err, ui.ErrCancelled)
	require.Len(t, h.created, 1)
}

func TestARefusedRolloutIsNotAskedAbout(t *testing.T) {
	h := newRolloutHub()
	setGlobal(t, &assumeYes, true)
	h.fail = func(verb string, _ any) error {
		if verb == "create" {
			return refusedByWebhook("spec.targetBlueprint: Forbidden: updating to gpu-v2.0.0 breaks what requires the current version: web. Set spec.breakRequirements to override")
		}
		return nil
	}
	_, _, err := runRollout(t, h, "start", "gpu")
	require.EqualError(t, err, "updating to gpu-v2.0.0 breaks what requires the current version: web. To go ahead all the same, add --break-requirements")
	require.Equal(t, ui.CodeFailed, ui.ExitCode(err), "--yes does not agree to it")

	h.fail = func(verb string, o any) error {
		if verb == "create" {
			return refusedByRBAC(o)
		}
		return nil
	}
	_, _, err = runRollout(t, h, "start", "gpu")
	require.Equal(t, ui.CodeNotPermitted, ui.ExitCode(err))
	require.ErrorContains(t, err, "cannot do that")

	h.fail = func(string, any) error {
		return &meta.NoKindMatchError{GroupKind: schema.GroupKind{Kind: "ClusterRollout"}}
	}
	_, _, err = runRollout(t, h, "list")
	require.ErrorContains(t, err, "not installed on this hub")
}

func TestAStepIsApproved(t *testing.T) {
	h := newRolloutHub(aRollout("one", waitingAt("ok")), aRollout("two", waitingAt("eu", "us")), aRollout("busy", nil),
		aRollout("done", func(r *v1beta1.ClusterRollout) { r.Status.Phase = v1beta1.RolloutSucceeded }),
		aRollout("held", func(r *v1beta1.ClusterRollout) { r.Spec.Paused = true }),
		aRollout("parent", func(r *v1beta1.ClusterRollout) {
			r.Status.Children = []v1beta1.ClusterRolloutChild{{Name: "one", UID: "one", Step: "s"}}
		}))
	out, _, err := runRollout(t, h, "approve", "one")
	require.NoError(t, err)
	require.Equal(t, "Step ok of rollout one approved.\n", out)
	require.Equal(t, &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutResume, Step: "ok"}, h.rollout(t, "one").Status.Request)

	_, _, err = runRollout(t, h, "approve", "two")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
	require.ErrorContains(t, err, "eu, us")
	_, _, err = runRollout(t, h, "approve", "two", "--step", "us")
	require.NoError(t, err)
	require.Equal(t, "us", h.rollout(t, "two").Status.Request.Step)

	for name, says := range map[string]string{
		"busy":   "no step of rollout busy waits for approval",
		"done":   "rollout done is over: Succeeded",
		"held":   "vela rollout resume held",
		"parent": "vela rollout approve one",
	} {
		_, _, err = runRollout(t, h, "approve", name)
		require.ErrorContains(t, err, says)
		require.Nil(t, h.rollout(t, name).Status.Request)
	}
	_, _, err = runRollout(t, h, "approve", "two", "--step", "asia")
	require.ErrorContains(t, err, "step asia of rollout two does not wait for approval: eu, us do")
}

func TestARolloutIsPausedAndResumed(t *testing.T) {
	h := newRolloutHub(aRollout("busy", nil), aRollout("ask", waitingAt("ok")), aRollout("undone", func(r *v1beta1.ClusterRollout) { r.Status.Phase = v1beta1.RolloutRollingBack }))
	out, _, err := runRollout(t, h, "pause", "busy")
	require.NoError(t, err)
	require.Equal(t, "Rollout busy paused.\n", out)
	require.True(t, h.rollout(t, "busy").Spec.Paused)
	out, _, err = runRollout(t, h, "resume", "busy")
	require.NoError(t, err)
	require.Equal(t, "Rollout busy resumed.\n", out)
	require.False(t, h.rollout(t, "busy").Spec.Paused)
	require.Nil(t, h.rollout(t, "busy").Status.Request, "resuming a rollout approves nothing")

	_, _, err = runRollout(t, h, "resume", "ask")
	require.ErrorContains(t, err, "rollout ask is not paused: step ok waits for approval, see `vela rollout approve ask`")
	_, _, err = runRollout(t, h, "resume", "busy")
	require.EqualError(t, err, "rollout busy is not paused")
	_, _, err = runRollout(t, h, "pause", "undone")
	require.ErrorContains(t, err, "is being undone")
}

func TestARolloutIsTerminated(t *testing.T) {
	h := newRolloutHub(aRollout("busy", nil))
	_, _, err := runRollout(t, h, "terminate", "busy")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
	require.Nil(t, h.rollout(t, "busy").Status.Request)
	_, screen, err := typeIntoRollout(t, h, []string{"n"}, "terminate", "busy")
	require.ErrorIs(t, err, ui.ErrCancelled)
	require.Contains(t, screen, "stay on the version they are on")

	setGlobal(t, &assumeYes, true)
	quickly(t)
	h.read = func(reads int, ro *v1beta1.ClusterRollout) {
		if ro.Status.Request != nil && reads > 5 {
			ro.Status.Phase, ro.Status.Request = v1beta1.RolloutFailed, nil
		}
	}
	_, _, err = runRollout(t, h, "terminate", "busy", "--wait")
	require.NoError(t, err, "one that was to end has done what was asked")
}

func TestARolloutIsWaitedFor(t *testing.T) {
	quickly(t)
	setGlobal(t, &assumeYes, true)
	ends := func(phase v1beta1.ClusterRolloutPhase) func(int, *v1beta1.ClusterRollout) {
		return func(reads int, ro *v1beta1.ClusterRollout) {
			ro.Status.Phase = v1beta1.RolloutProgressing
			if reads > 3 {
				ro.Status.Phase, ro.Status.Message = phase, "all told"
			}
		}
	}
	h := newRolloutHub()
	h.read = ends(v1beta1.RolloutSucceeded)
	out, errOut, err := runRollout(t, h, "start", "gpu", "--wait")
	require.NoError(t, err)
	require.Contains(t, out, "succeeded")
	require.Contains(t, errOut, "Progressing")

	for _, phase := range []v1beta1.ClusterRolloutPhase{v1beta1.RolloutFailed, v1beta1.RolloutRolledBack} {
		h.reads, h.read = 0, ends(phase)
		_, _, err = runRollout(t, h, "start", "gpu", "--wait")
		require.Equal(t, ui.CodeFailed, ui.ExitCode(err))
		require.ErrorContains(t, err, "all told")
	}

	h.reads, h.read = 0, func(_ int, ro *v1beta1.ClusterRollout) { ro.Status.Phase = v1beta1.RolloutProgressing }
	_, _, err = runRollout(t, h, "start", "gpu", "--wait", "--timeout", "20ms")
	require.Equal(t, ui.CodeFailed, ui.ExitCode(err))
	require.ErrorContains(t, err, "not over after 20ms, and goes on")
}

func TestWaitingStopsAtWhatWaitsForSomebody(t *testing.T) {
	quickly(t)
	h := newRolloutHub(aRollout("one", waitingAt("ok")), aRollout("held", func(r *v1beta1.ClusterRollout) { r.Spec.Paused, r.Status.Phase = true, v1beta1.RolloutPaused }),
		aRollout("parent", func(r *v1beta1.ClusterRollout) {
			r.Status.Children = []v1beta1.ClusterRolloutChild{{Name: "one", UID: "one", Step: "s"}}
		}))
	setGlobal(t, &assumeYes, true)
	h.read = func(_ int, ro *v1beta1.ClusterRollout) {
		if strings.HasPrefix(ro.Name, "gpu-") {
			waitingAt("ok")(ro)
		}
	}
	_, _, err := runRollout(t, h, "start", "gpu", "--wait")
	require.Equal(t, ui.CodeSuspended, ui.ExitCode(err))
	require.ErrorContains(t, err, "vela rollout approve "+h.created[0].Name)

	// What was approved is not waited for again before KubeVela takes it up.
	h.reads, h.read = 0, func(reads int, ro *v1beta1.ClusterRollout) {
		if ro.Name == "one" && reads > 6 {
			ro.Status = v1beta1.ClusterRolloutStatus{Phase: v1beta1.RolloutSucceeded}
		}
	}
	_, _, err = runRollout(t, h, "approve", "one", "--wait")
	require.NoError(t, err)
	require.Greater(t, h.reads, 6)

	// To watch is to see it to its end, whoever it waits for.
	h.reads, h.read = 0, func(reads int, ro *v1beta1.ClusterRollout) {
		if reads > 4 {
			ro.Status.Phase = v1beta1.RolloutSucceeded
		}
	}
	_, errOut, err := runRollout(t, h, "watch", "held")
	require.NoError(t, err)
	require.Contains(t, errOut, "Paused")
}

func TestARolloutHeldByOneItStarted(t *testing.T) {
	quickly(t)
	h := newRolloutHub(aRollout("one", waitingAt("ok")), aRollout("parent", func(r *v1beta1.ClusterRollout) {
		r.Spec.Paused = true
		r.Status.Children = []v1beta1.ClusterRolloutChild{{Name: "one", UID: "one", Step: "s"}}
	}))
	_, _, err := runRollout(t, h, "resume", "parent", "--wait")
	require.Equal(t, ui.CodeSuspended, ui.ExitCode(err))
	require.ErrorContains(t, err, "vela rollout approve one")
}

func TestARolloutThatIsOverIsLeftAlone(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	h := newRolloutHub(aRollout("done", func(r *v1beta1.ClusterRollout) { r.Status.Phase, r.Spec.Paused = v1beta1.RolloutSucceeded, true }), aRollout("busy", nil))
	for _, verb := range []string{"pause", "resume", "terminate", "approve"} {
		_, _, err := runRollout(t, h, verb, "done")
		require.EqualError(t, err, "rollout done is over: Succeeded", verb)
	}
	require.True(t, h.rollout(t, "done").Spec.Paused)
	_, screen, err := typeIntoRollout(t, h, []string{"1"}, "terminate")
	require.NoError(t, err)
	require.NotContains(t, screen, "done", "only what may be terminated is offered")
	_, _, err = typeIntoRollout(t, h, nil, "resume")
	require.EqualError(t, err, "there is no rollout to resume in vela-system")
}

func TestAWrongCommandNeedsNoHub(t *testing.T) {
	t.Setenv("KUBECONFIG", "/dev/null")
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	for _, args := range [][]string{{"show"}, {"preview"}, {"start"}, {"start", "gpu", "llm"}, {"start", "gpu", "--timeout", "1m"}, {"start", "gpu@", "--yes"}, {"watch"}, {"watch", "a", "--timeout", "-1s"}, {"approve"}, {"approve", "a", "--step", ""}, {"terminate"}, {"strategy", "show"}} {
		cmd := NewRolloutCommand(velaargs.Args{}, "", util.IOStreams{Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}})
		cmd.PersistentFlags().Bool("yes", false, "")
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs(args)
		err := cmd.Execute()
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", args, err)
	}
}

func TestToLeaveDoesNotStopTheRollout(t *testing.T) {
	quickly(t)
	h := newRolloutHub(aRollout("busy", nil))
	h.read = func(n int, _ *v1beta1.ClusterRollout) {
		if n == 3 {
			self, err := os.FindProcess(os.Getpid())
			require.NoError(t, err)
			require.NoError(t, self.Signal(os.Interrupt))
		}
	}
	_, _, err := runRollout(t, h, "watch", "busy")
	require.EqualError(t, err, "stopped following rollout busy, which goes on: `vela rollout watch busy`")
	require.Nil(t, h.rollout(t, "busy").Status.Request)
}

func TestALostReadDoesNotEndTheWait(t *testing.T) {
	quickly(t)
	h := newRolloutHub(aRollout("busy", nil))
	reads := 0
	h.fail = func(verb string, o any) error {
		if _, ok := o.(*v1beta1.ClusterRollout); ok && verb == "get" {
			if reads++; reads%4 != 1 && reads < 12 {
				return apierrors.NewServiceUnavailable("back soon")
			}
		}
		return nil
	}
	h.read = func(n int, ro *v1beta1.ClusterRollout) {
		if n > 3 {
			ro.Status.Phase = v1beta1.RolloutSucceeded
		}
	}
	_, _, err := runRollout(t, h, "watch", "busy")
	require.NoError(t, err)

	h.fail = func(verb string, o any) error {
		if _, ok := o.(*v1beta1.ClusterRollout); ok {
			return apierrors.NewServiceUnavailable("gone for good")
		}
		return nil
	}
	_, _, err = runRollout(t, h, "watch", "busy")
	require.ErrorContains(t, err, "gone for good")
}

func TestRolloutStrategiesAreShown(t *testing.T) {
	h := newRolloutHub(aRollout("gpu-1", func(r *v1beta1.ClusterRollout) {
		r.Spec.StrategyRef = &v1beta1.ClusterRolloutStrategyReference{Name: "canary-first"}
		r.Status.StartTime = &metav1.Time{Time: time.Now()}
	}))
	out, _, err := runRollout(t, h, "strategy", "list")
	require.NoError(t, err)
	require.Equal(t, "NAME|DESCRIPTION|STEPS|ROLLOUTS|LAST USED\ncanary-first|One, then the rest|1|1|5h\n", squeeze(out))
	out, _, err = runRollout(t, h, "strategy", "show", "canary-first")
	require.NoError(t, err)
	require.Contains(t, squeeze(out), "canary|roll-clusters")
	require.Contains(t, out, "gpu-1")
	_, _, err = runRollout(t, h, "strategy", "show", "none")
	require.EqualError(t, err, "there is no rollout strategy none in namespace vela-system")
}

func TestRolloutIsACommandOfVela(t *testing.T) {
	cmd, _, err := NewCommand().Find([]string{"rollout", "strategy", "ls"})
	require.NoError(t, err)
	require.Equal(t, "list", cmd.Name())
}

func TestAPreviewSaysWhatIsLost(t *testing.T) {
	r := &fleetRun{UI: NewUI(util.IOStreams{Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}}), ns: "vela-system"}
	var out bytes.Buffer
	require.NoError(t, r.showPreview(&out, &fleet.Preview{Targets: []v1beta1.ClusterRolloutTarget{{Name: "gpu", Revision: "gpu-v2.0.0"}, {Name: "llm", Revision: "llm-v1.0.0"}},
		Changes: []fleet.Change{{Name: "eu", Kind: fleet.PoolKind, Blueprint: "gpu", Clusters: 2, From: "1.0.0", What: fleet.Replaces, Why: "the region changes", DeletesData: true},
			{Name: "us", Blueprint: "llm", Clusters: 1, What: fleet.Waits, Why: "net is not ready"}},
		Breaks: []fleet.Break{{Cluster: "web", Blueprint: "site", Requires: "gpu", Version: ">=1.0.0 <2.0.0"}}, Losses: []fleet.Loss{{Namespace: "shop", Name: "cart", Planes: []string{"serve"}, Clusters: []string{"eu-1"}}},
		LossesUnknown: true}))
	for _, says := range []string{"Rollout of gpu 2.0.0, llm 1.0.0", "gpu|pool eu|2|1.0.0|2.0.0|replaced|the region changes", "web|site|gpu >=1.0.0 <2.0.0", "cart|shop|serve|eu-1",
		"2 clusters would be replaced by new ones. Data on them will be lost. 1 cluster would be held until what it needs is there."} {
		require.Contains(t, squeeze(out.String()), says)
	}
	require.Contains(t, r.ErrOut.(*bytes.Buffer).String(), "are not shown")
	require.Empty(t, r.Out.(*bytes.Buffer).String())
}

func TestAPreviewSaysWhichClustersStayForTheirData(t *testing.T) {
	r := &fleetRun{UI: NewUI(util.IOStreams{Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}}), ns: "vela-system"}
	shown := func(does fleet.Preview) string {
		var out bytes.Buffer
		require.NoError(t, r.showPreview(&out, &does))
		return squeeze(out.String())
	}
	eu, us := fleet.Change{Name: "eu", Kind: fleet.PoolKind, Clusters: 2, What: fleet.Replaces}, fleet.Change{Name: "us", Kind: fleet.PoolKind, Clusters: 1, What: fleet.Replaces, DeletesData: true}
	data := []fleet.ClusterData{{Cluster: "eu-1", Claims: []string{"shop/pg-1", "shop/pg-2"}}, {Cluster: "eu-2", Unknown: "no answer"}}

	kept := shown(fleet.Preview{Changes: []fleet.Change{eu}, Data: data})
	for _, says := range []string{"eu-1|shop/pg-1, shop/pg-2", "eu-2|can't tell: no answer", "Those with data on them stay until it is moved or deleted."} {
		require.Contains(t, kept, says)
	}
	require.NotContains(t, kept, "lost")
	require.Contains(t, shown(fleet.Preview{Changes: []fleet.Change{eu, us}, Data: data}), "Data on those whose pool deletes it will be lost.")
	require.NotContains(t, strings.ToLower(shown(fleet.Preview{Changes: []fleet.Change{eu}})), "data", "there is none")
}

func TestManyClustersFitTheScreen(t *testing.T) {
	ro := &fleet.Rollout{}
	for i := range 40 {
		ro.Status.Clusters = append(ro.Status.Clusters, v1beta1.ClusterRolloutCluster{Name: fmt.Sprint(i), Status: v1beta1.RolloutClusterWaiting})
	}
	ro.Status.Clusters[38].Status, ro.Status.Clusters[39].Status = v1beta1.RolloutClusterMoving, v1beta1.RolloutClusterFailed
	require.Len(t, (&fleetRun{UI: NewUI(util.IOStreams{})}).progress(ro), 41, "a script has them all")

	t.Setenv("CI", "")
	console, err := expect.NewConsole()
	require.NoError(t, err)
	t.Cleanup(func() { _ = console.Close() })
	lines := (&fleetRun{UI: NewUI(util.IOStreams{In: console.Tty(), ErrOut: console.Tty()})}).progress(ro)
	require.Len(t, lines, 17)
	require.Equal(t, []string{"cluster 39", "cluster 38", "cluster 0"}, []string{lines[1].Name, lines[2].Name, lines[3].Name})
	require.Equal(t, "and 25 more clusters", lines[16].State)
}
