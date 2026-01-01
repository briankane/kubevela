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
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// Rollout is what is shown of a ClusterRollout. It leaves out what the steps are given, which can be a password, and the groups
// of whoever started it.
type Rollout struct {
	Metadata Meta          `json:"metadata"`
	Spec     RolloutSpec   `json:"spec"`
	Status   RolloutStatus `json:"status"`
	// Children are those that it started, with their steps and clusters. A list leaves them out.
	Children []*Rollout `json:"childRollouts,omitempty"`
	// May is what the caller may do to it now, where that was asked for.
	May []Act `json:"may,omitempty"`
}

// RolloutSpec is what is shown of a ClusterRollout's spec.
type RolloutSpec struct {
	TargetBlueprint  *v1beta1.ClusterRolloutTarget            `json:"targetBlueprint,omitempty"`
	TargetBlueprints []v1beta1.ClusterRolloutTarget           `json:"targetBlueprints,omitempty"`
	StrategyRef      *v1beta1.ClusterRolloutStrategyReference `json:"strategyRef,omitempty"`
	// Workflow is set where the steps are the rollout's own. A list leaves the steps out of it.
	Workflow          *RolloutWorkflow `json:"workflow,omitempty"`
	Paused            bool             `json:"paused,omitempty"`
	BreakRequirements bool             `json:"breakRequirements,omitempty"`
	Invoker           *Invoker         `json:"invoker,omitempty"`
}

// Invoker is who started a rollout.
type Invoker struct {
	User string `json:"user"`
	// Person is who was in the role that User is.
	Person string `json:"person,omitempty"`
}

// RolloutWorkflow is the steps of a rollout.
type RolloutWorkflow struct {
	Steps []Step `json:"steps"`
}

// RolloutStatus is what is shown of a ClusterRollout's status. A list leaves out the steps and the clusters.
type RolloutStatus struct {
	Phase            v1beta1.ClusterRolloutPhase     `json:"phase,omitempty"`
	Message          string                          `json:"message,omitempty"`
	WaitsFor         []string                        `json:"waitsFor,omitempty"`
	TargetRevision   string                          `json:"targetRevision,omitempty"`
	TargetBlueprints []v1beta1.ClusterRolloutTarget  `json:"targetBlueprints,omitempty"`
	Steps            []Step                          `json:"steps,omitempty"`
	Workflow         *Progress                       `json:"workflow,omitempty"`
	Counts           *v1beta1.ClusterRolloutCounts   `json:"counts,omitempty"`
	Clusters         []v1beta1.ClusterRolloutCluster `json:"clusters,omitempty"`
	Children         []v1beta1.ClusterRolloutChild   `json:"children,omitempty"`
	Parent           *v1beta1.ClusterRolloutParent   `json:"parent,omitempty"`
	// Request is what somebody asked of it that KubeVela has not done yet.
	Request        *v1beta1.ClusterRolloutRequest  `json:"request,omitempty"`
	Requests       []v1beta1.ClusterRolloutRequest `json:"requests,omitempty"`
	StartTime      *metav1.Time                    `json:"startTime,omitempty"`
	CompletionTime *metav1.Time                    `json:"completionTime,omitempty"`
}

// Progress is how far the steps of a rollout are.
type Progress struct {
	Suspend bool                                  `json:"suspend,omitempty"`
	Steps   []workflowv1alpha1.WorkflowStepStatus `json:"steps,omitempty"`
}

// StepBase is a step without what it is given: its properties, its condition and the items of a loop can each hold a password.
type StepBase struct {
	Name      string                            `json:"name"`
	Type      string                            `json:"type"`
	Alias     string                            `json:"alias,omitempty"`
	Meta      *wfTypesv1alpha1.WorkflowStepMeta `json:"meta,omitempty"`
	DependsOn []string                          `json:"dependsOn,omitempty"`
}

// Step is a step, or a group of them.
type Step struct {
	StepBase

	Mode     string     `json:"mode,omitempty"`
	SubSteps []StepBase `json:"subSteps,omitempty"`
	// ForEach is set for a step that repeats.
	ForEach *Loop `json:"forEach,omitempty"`
}

// Loop is whether a step repeats for one item after another or for all at once.
type Loop struct {
	Mode string `json:"mode,omitempty"`
}

// Act is something a person does to a rollout.
type Act string

const (
	// ActPause keeps it from doing more.
	ActPause Act = "pause"
	// ActUnpause lets one that was paused go on.
	ActUnpause Act = "unpause"
	// ActResume lets a step that waits for somebody go on, which is how it is approved.
	ActResume Act = "resume"
	// ActTerminate ends it, and leaves each cluster on the version it is on.
	ActTerminate Act = "terminate"
)

// ErrUnknownAct is an Act that is none of those above.
var ErrUnknownAct = errors.New("a rollout can be paused, unpaused, resumed or terminated")

// Over reports whether the rollout has ended.
func (r *Rollout) Over() bool {
	return (&v1beta1.ClusterRollout{Status: v1beta1.ClusterRolloutStatus{Phase: r.Status.Phase}}).Over()
}

// Waiting are the steps that wait for somebody, by name.
func (r *Rollout) Waiting() []string {
	if r.Status.Workflow == nil {
		return nil
	}
	return waiting(r.Status.Workflow.Steps)
}

func waiting(steps []workflowv1alpha1.WorkflowStepStatus) []string {
	var out []string
	add := func(s workflowv1alpha1.StepStatus) {
		if s.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
			out = append(out, s.Name)
		}
	}
	for _, s := range steps {
		before := len(out)
		for _, sub := range s.SubStepsStatus {
			add(sub)
		}
		// A group that waits does so for the steps in it.
		if len(out) == before {
			add(s.StepStatus)
		}
	}
	return out
}

// ListRollouts is the rollouts of a namespace, or of every one where it is "", the newest first.
func ListRollouts(ctx context.Context, cli client.Reader, namespace string) ([]*Rollout, error) {
	var rollouts v1beta1.ClusterRolloutList
	if err := cli.List(ctx, &rollouts, client.InNamespace(namespace)); err != nil {
		return nil, err
	}
	out := make([]*Rollout, 0, len(rollouts.Items))
	for i := range rollouts.Items {
		r := show(&rollouts.Items[i])
		r.Status.Steps, r.Status.Workflow, r.Status.Clusters = nil, nil, nil
		if r.Spec.Workflow != nil {
			r.Spec.Workflow.Steps = []Step{}
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b *Rollout) int {
		return cmp.Or(b.Metadata.CreationTimestamp.Compare(a.Metadata.CreationTimestamp.Time), byName(a.Metadata, b.Metadata))
	})
	return out, nil
}

// GetRollout is one rollout with those that its steps started. With may, it has what the caller may do to it, which takes a
// dry run of each.
func GetRollout(ctx context.Context, cli client.Client, namespace, name string, may bool) (*Rollout, error) {
	ro := &v1beta1.ClusterRollout{}
	if err := get(ctx, cli, KindRollout, namespace, name, ro); err != nil {
		return nil, err
	}
	out := show(ro)
	if may {
		out.May = mayDo(ctx, cli, ro)
	}
	if len(ro.Status.Children) == 0 {
		return out, nil
	}
	var near v1beta1.ClusterRolloutList
	if err := cli.List(ctx, &near, client.InNamespace(namespace)); err != nil {
		return nil, err
	}
	by := byKey(near.Items)
	for _, c := range ro.Status.Children {
		// Another may have taken the name of one that was deleted.
		if child := by[types.NamespacedName{Namespace: namespace, Name: c.Name}]; child != nil && c.UID != "" && child.UID == c.UID {
			out.Children = append(out.Children, show(child))
		}
	}
	return out, nil
}

func show(ro *v1beta1.ClusterRollout) *Rollout {
	spec, st := ro.Spec, ro.Status
	out := &Rollout{Metadata: MetaOf(ro),
		Spec: RolloutSpec{TargetBlueprint: spec.TargetBlueprint, TargetBlueprints: spec.TargetBlueprints, StrategyRef: spec.StrategyRef,
			Paused: spec.Paused, BreakRequirements: spec.BreakRequirements},
		Status: RolloutStatus{Phase: st.Phase, Message: st.Message, WaitsFor: st.WaitsFor, TargetRevision: st.TargetRevision, TargetBlueprints: st.TargetBlueprints,
			Steps: showSteps(st.Steps), Counts: st.Counts, Clusters: st.Clusters, Children: st.Children, Parent: st.Parent, Request: st.Request, Requests: st.Requests,
			StartTime: st.StartTime, CompletionTime: st.CompletionTime},
	}
	if spec.Workflow != nil {
		out.Spec.Workflow = &RolloutWorkflow{Steps: showSteps(spec.Workflow.Steps)}
	}
	if spec.Invoker != nil {
		out.Spec.Invoker = &Invoker{User: spec.Invoker.User, Person: spec.Invoker.Person}
	}
	if st.Workflow != nil {
		out.Status.Workflow = &Progress{Suspend: st.Workflow.Suspend, Steps: st.Workflow.Steps}
	}
	return out
}

// showSteps is steps without what each is given.
func showSteps(steps []wfTypesv1alpha1.WorkflowStep) []Step {
	base := func(b wfTypesv1alpha1.WorkflowStepBase) StepBase {
		out := StepBase{Name: b.Name, Type: b.Type, Meta: b.Meta, DependsOn: b.DependsOn}
		if b.Meta != nil {
			out.Alias = b.Meta.Alias
		}
		return out
	}
	out := make([]Step, 0, len(steps))
	for _, step := range steps {
		shown := Step{StepBase: base(step.WorkflowStepBase), Mode: string(step.Mode)}
		for _, sub := range step.SubSteps {
			shown.SubSteps = append(shown.SubSteps, base(sub))
		}
		if step.ForEach != nil {
			shown.ForEach = &Loop{Mode: string(step.ForEach.Mode)}
		}
		out = append(out, shown)
	}
	return out
}

// mayDo is what the caller may do to ro: what fits how it stands, less what the hub refuses them when it is tried and not kept.
func mayDo(ctx context.Context, cli client.Client, ro *v1beta1.ClusterRollout) []Act {
	if ro.Over() {
		return nil
	}
	hub := func(what Act) bool { return act(ctx, cli, ro, what, "", client.DryRunAll) == nil }
	var may []Act
	pause := ActPause
	if ro.Spec.Paused {
		pause = ActUnpause
	}
	// One that is being undone does not heed a pause.
	if ro.Status.Phase != v1beta1.RolloutRollingBack && hub(pause) {
		may = append(may, pause)
	}
	if ro.Status.Workflow != nil && len(waiting(ro.Status.Workflow.Steps)) > 0 && hub(ActResume) {
		may = append(may, ActResume)
	}
	if hub(ActTerminate) {
		may = append(may, ActTerminate)
	}
	return may
}

// ActOnRollout does what to a rollout. step is the one to resume, or every one that waits where it is "". KubeVela may not have
// done it yet.
func ActOnRollout(ctx context.Context, cli client.Client, namespace, name string, what Act, step string) error {
	ro := &v1beta1.ClusterRollout{}
	if err := get(ctx, cli, KindRollout, namespace, name, ro); err != nil {
		return err
	}
	return act(ctx, cli, ro, what, step)
}

// act has the hub do what to ro. A pause is in the spec, and the rest are asked for in the status, where KubeVela writes who
// asked and when.
func act(ctx context.Context, cli client.Client, ro *v1beta1.ClusterRollout, what Act, step string, opts ...client.PatchOption) error {
	// The answer is written into what is patched.
	ro = ro.DeepCopy()
	if what == ActPause || what == ActUnpause {
		var patch struct {
			Spec struct {
				Paused bool `json:"paused"`
			} `json:"spec"`
		}
		patch.Spec.Paused = what == ActPause
		raw, err := json.Marshal(patch)
		if err != nil {
			return err
		}
		return cli.Patch(ctx, ro, client.RawPatch(types.MergePatchType, raw), opts...)
	}
	// Null takes out what is left of a request that KubeVela has not done yet.
	type request struct {
		Action v1beta1.ClusterRolloutAction `json:"action"`
		Step   *string                      `json:"step"`
		By     *string                      `json:"by"`
		Time   *string                      `json:"time"`
	}
	var patch struct {
		Status struct {
			Request request `json:"request"`
		} `json:"status"`
	}
	switch what { //nolint:exhaustive // a pause is above
	case ActResume:
		patch.Status.Request.Action = v1beta1.RolloutResume
		if step != "" {
			patch.Status.Request.Step = &step
		}
	case ActTerminate:
		patch.Status.Request.Action = v1beta1.RolloutTerminate
	default:
		return ErrUnknownAct
	}
	raw, err := json.Marshal(patch)
	if err != nil {
		return err
	}
	var sub []client.SubResourcePatchOption
	for _, o := range opts {
		sub = append(sub, &client.SubResourcePatchOptions{PatchOptions: *(&client.PatchOptions{}).ApplyOptions([]client.PatchOption{o})})
	}
	return cli.Status().Patch(ctx, ro, client.RawPatch(types.MergePatchType, raw), sub...)
}

// StartRequest is a rollout to start: of one blueprint, whose clusters it moves, or of several that its steps start rollouts
// of. It goes by a strategy, by steps of its own or, with neither, moves every cluster at once.
type StartRequest struct {
	Namespace         string
	TargetBlueprint   *v1beta1.ClusterRolloutTarget
	TargetBlueprints  []v1beta1.ClusterRolloutTarget
	Strategy          string
	Steps             []wfTypesv1alpha1.WorkflowStep
	BreakRequirements bool
}

// BreaksError is a rollout that KubeVela refuses since clusters or Applications would lose what they require. With
// BreakRequirements it would start.
type BreaksError struct {
	// Says is who would lose what.
	Says string

	err error
}

// Error implements error.
func (e *BreaksError) Error() string { return e.err.Error() }

// Unwrap gives what the API server answered.
func (e *BreaksError) Unwrap() error { return e.err }

// refusal is what comes before the words of a webhook, and the field they are of.
var refusal = regexp.MustCompile(`(?s)^admission webhook ".*?" denied the request: (?:[\w.\[\]]+: Forbidden: )?`)

// Refusal is what a webhook said in refusing something, and whether err is one.
func Refusal(err error) (string, bool) {
	whole := err.Error()
	if !refusal.MatchString(whole) {
		return "", false
	}
	var says []string
	for _, c := range causesOf(err) {
		if c.Type == metav1.CauseTypeForbidden {
			says = append(says, strings.TrimPrefix(c.Message, "Forbidden: "))
		} else {
			says = append(says, c.Field+": "+c.Message)
		}
	}
	if len(says) > 0 {
		return strings.Join(says, "; "), true
	}
	return refusal.ReplaceAllString(whole, ""), true
}

// NotPermitted is whether a webhook refused something for who asked, which it says in its causes.
func NotPermitted(err error) bool {
	return slices.ContainsFunc(causesOf(err), func(c metav1.StatusCause) bool { return c.Type == metav1.CauseTypeForbidden })
}

func causesOf(err error) []metav1.StatusCause {
	var status apierrors.APIStatus
	if !errors.As(err, &status) || status.Status().Details == nil {
		return nil
	}
	return status.Status().Details.Causes
}

// StartRollout creates a rollout, and gives back its name. With client.DryRunAll it only finds out whether the hub would.
// It is a BreaksError where only BreakRequirements is missing.
func StartRollout(ctx context.Context, cli client.Client, request StartRequest, opts ...client.CreateOption) (types.NamespacedName, error) {
	none := types.NamespacedName{}
	targets := request.TargetBlueprints
	if request.TargetBlueprint != nil {
		targets = append([]v1beta1.ClusterRolloutTarget{*request.TargetBlueprint}, targets...)
	}
	// KubeVela would take a rollout of what is not there, and wait for it.
	for _, t := range targets {
		if err := CanFollow(ctx, cli, request.Namespace, v1beta1.BlueprintReference(t)); err != nil {
			return none, err
		}
	}
	ro := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: request.Namespace, GenerateName: rolloutName(request)},
		Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: request.TargetBlueprint, TargetBlueprints: request.TargetBlueprints, BreakRequirements: request.BreakRequirements}}
	if request.Strategy != "" {
		if err := get(ctx, cli, KindStrategy, request.Namespace, request.Strategy, &v1beta1.ClusterRolloutStrategy{}); err != nil {
			return none, err
		}
		ro.Spec.StrategyRef = &v1beta1.ClusterRolloutStrategyReference{Name: request.Strategy}
	}
	if len(request.Steps) > 0 {
		ro.Spec.Workflow = &v1beta1.ClusterRolloutWorkflow{Steps: request.Steps}
	}
	if err := cli.Create(ctx, ro, opts...); err != nil {
		if says, refused := Refusal(err); refused {
			if says, ok := clusterrequires.Overridable(says); ok {
				return none, &BreaksError{Says: says, err: err}
			}
		}
		return none, err
	}
	return client.ObjectKeyFromObject(ro), nil
}

// rolloutName is what the name of a rollout begins with: the version it moves clusters to or, for one of several blueprints,
// its strategy.
func rolloutName(request StartRequest) string {
	name := cmp.Or(request.Strategy, "rollout")
	if t := request.TargetBlueprint; t != nil {
		name = cmp.Or(t.Revision, t.Name)
	}
	name = strings.ReplaceAll(name, ".", "-")
	return strings.TrimRight(name[:min(len(name), 50)], "-") + "-"
}
