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
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	monitorContext "github.com/kubevela/pkg/monitor/context"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfContext "github.com/kubevela/workflow/pkg/context"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// dispatcher starts the children of the steps of op's workflow ws, as KubeVela, and keeps how they stand in ws.Children.
type dispatcher struct {
	*Reconciler
	ctx    context.Context //nolint:containedctx // it lives as long as one look at ws
	op     *v2alpha1.Operation
	ws     *v2alpha1.OperationWorkflowStatus
	target *resolvedTarget
	// late are the steps whose timeout has passed.
	late map[string]bool
}

// dispatch implements oamprovidertypes.DispatchOperations. It is called each time the step is looked at.
func (d *dispatcher) dispatch(step string, what opoperation.DispatchProperties) oamprovidertypes.Dispatched {
	message, waiting, err := d.advance(step, what)
	out := oamprovidertypes.Dispatched{Message: message, Waiting: waiting, Children: d.of(step)}
	if err != nil {
		out.Message, out.Waiting, out.Failed = err.Error(), opoperation.Passing(err), !opoperation.Passing(err)
	}
	return out
}

func (d *dispatcher) of(step string) []v2alpha1.OperationChild {
	var out []v2alpha1.OperationChild
	for _, c := range d.ws.Children {
		if c.Step == step {
			out = append(out, c)
		}
	}
	return out
}

func (d *dispatcher) advance(step string, what opoperation.DispatchProperties) (message string, waiting bool, err error) {
	if !d.target.inApplication() {
		return "", false, errors.New("an Operation without a target has no components to dispatch to")
	}
	if opoperation.TakenChild(d.op.Status.Template, d.op.Status.ChildTemplates, what.Template) == nil {
		return "", false, fmt.Errorf("no dispatch-operations step of OperationTemplate %s named OperationTemplate %s when the Operation started", d.op.Status.Template.Name, what.Template)
	}
	live, err := d.children(d.ctx, d.op)
	if err != nil {
		return "", false, err
	}
	run, failure := runOf(d.op, d.ws.Cluster), what.Failure(d.op)
	if len(d.of(step)) == 0 {
		chosen, err := d.choose(step, &what, live, run)
		if err != nil {
			return "", false, err
		}
		if len(chosen) == 0 {
			where := what.ClustersIn(d.op, d.ws.Cluster)
			in := "in cluster "
			if len(where) > 1 {
				in = "in clusters "
			}
			missing := fmt.Sprintf("no component of Application %s %s%s %s", d.target.app.Name, in, strings.Join(where, ", "), describe(what.Selector))
			if what.OnMissing == opoperation.OnMissingFail {
				return "", false, errors.New(missing)
			}
			return missing + ": nothing to do", false, nil
		}
		if need := failure.Threshold; need != nil && *need > len(chosen) {
			return "", false, fmt.Errorf("%d must succeed, and there are only %d to start", *need, len(chosen))
		}
		d.ws.Children = append(d.ws.Children, chosen...)
	}
	var held error
	for i := range d.ws.Children {
		c := &d.ws.Children[i]
		if c.Step != step {
			continue
		}
		if d.late[step] {
			if err := d.cutOff(c, live[c.Name], run); err != nil {
				return "", false, err
			}
		} else if !c.Over() {
			if err := d.bringOn(c, &what, live, run); err != nil {
				// It may be the webhook that is away: that is no fault of the child's.
				held = fmt.Errorf("start Operation %s: %w", c.Name, err)
			}
		}
		if failure.FailFast && c.Over() && c.Phase != v2alpha1.OperationPhaseSucceeded {
			return "", false, errors.New(ended(c))
		}
	}
	return d.outcome(step, failure, held)
}

// cutOff ends c, whose step's timeout has passed. One that is over by then keeps how it ended.
func (d *dispatcher) cutOff(c *v2alpha1.OperationChild, child *v2alpha1.Operation, run string) error {
	if c.Over() {
		return nil
	}
	if child == nil && c.Phase == "" || child != nil && !ranFor(child, run) && child.IsTerminal() && child.Status.Request == nil {
		c.Phase, c.Message = v2alpha1.OperationPhaseCancelled, "not started before the step's timeout"
		return nil
	}
	if child == nil || child.Status.Request == nil || child.Status.Request.Action != v2alpha1.OperationActionRestart {
		if see(c, child); c.Over() {
			return nil
		}
	}
	return d.end(d.ctx, d.op, child)
}

// untilTimeout leaves the timeout of a dispatch step to d: its children are ended then, and what became of them all
// decides the step, as its onChildFailure says.
func (d *dispatcher) untilTimeout(runners []wfTypes.TaskRunner) []wfTypes.TaskRunner {
	out := slices.Clone(runners)
	for i, r := range runners {
		out[i] = timedRunner{TaskRunner: r, dispatcher: d}
	}
	return out
}

type timedRunner struct {
	wfTypes.TaskRunner
	dispatcher *dispatcher
}

// Run implements wfTypes.TaskRunner.
func (t timedRunner) Run(ctx wfContext.Context, options *wfTypes.TaskRunOptions) (workflowv1alpha1.StepStatus, *wfTypes.Operation, error) {
	own := *options
	own.Engine = timedEngine{Engine: options.Engine, dispatcher: t.dispatcher}
	own.PreCheckHooks = slices.Clone(options.PreCheckHooks)
	for i, check := range options.PreCheckHooks {
		own.PreCheckHooks[i] = func(step oamv1alpha1.WorkflowStep, o *wfTypes.PreCheckOptions) (*wfTypes.PreCheckResult, error) {
			result, err := check(step, o)
			if err != nil || !result.Timeout || step.Type != opoperation.DispatchStepType || !timeIsUp(step, options.StepStatus[step.Name]) {
				return result, err
			}
			t.dispatcher.late[step.Name] = true
			return &wfTypes.PreCheckResult{}, nil
		}
	}
	return t.TaskRunner.Run(ctx, &own)
}

// timeIsUp reports whether step's own timeout has passed, and not only that of the group it is in.
func timeIsUp(step oamv1alpha1.WorkflowStep, status workflowv1alpha1.StepStatus) bool {
	timeout, err := time.ParseDuration(step.Timeout)
	return err == nil && !status.FirstExecuteTime.IsZero() && time.Since(status.FirstExecuteTime.Time) > timeout
}

// timedEngine runs what is inside a group or loop as timedRunners.
type timedEngine struct {
	wfTypes.Engine
	dispatcher *dispatcher
}

// Run implements wfTypes.Engine.
func (e timedEngine) Run(ctx monitorContext.Context, runners []wfTypes.TaskRunner, dag bool) error {
	return e.Engine.Run(ctx, e.dispatcher.untilTimeout(runners), dag)
}

// outcome is what the children of step, once each has been looked at, make of it.
func (d *dispatcher) outcome(step string, failure opoperation.ChildFailure, held error) (message string, waiting bool, err error) {
	children := d.of(step)
	succeeded, open, bad := 0, []string(nil), []string(nil)
	for i := range children {
		switch c := &children[i]; {
		case c.Phase == v2alpha1.OperationPhaseSucceeded:
			succeeded++
		case c.Over():
			bad = append(bad, ended(c))
		case c.Phase == "":
			open = append(open, c.Name+" (not started)")
		default:
			open = append(open, fmt.Sprintf("%s (%s)", c.Name, c.Phase))
		}
	}
	if len(open) > 0 {
		message := fmt.Sprintf("waiting for %d of %d Operations: %s", len(open), len(children), atMost(open, ", "))
		if held != nil {
			message += "; " + held.Error()
		}
		return message, true, nil
	}
	message = fmt.Sprintf("%d of %d Operations succeeded", succeeded, len(children))
	if len(bad) > 0 {
		message += "; " + atMost(bad, "; ")
	}
	if need := failure.Needs(len(children)); succeeded < need {
		return "", false, fmt.Errorf("%s, and %d must", message, need)
	}
	return message, false, nil
}

// atMost joins the first few of list, so that what is said of many children fits in a status.
func atMost(list []string, sep string) string {
	const most = 5
	if len(list) <= most {
		return strings.Join(list, sep)
	}
	return strings.Join(list[:most], sep) + sep + fmt.Sprintf("and %d more", len(list)-most)
}

// ended is how a child that is over ended, by name.
func ended(c *v2alpha1.OperationChild) string {
	how := map[v2alpha1.OperationPhase]string{v2alpha1.OperationPhaseCancelled: "was cancelled", v2alpha1.OperationPhaseSucceeded: "succeeded"}[c.Phase]
	if how == "" {
		how = "failed"
	}
	out := "Operation " + c.Name + " " + how
	if c.Message != "" {
		out += ": " + c.Message
	}
	return out
}

func describe(s opoperation.ComponentSelector) string {
	var out []string
	if s.ComponentType != "" {
		out = append(out, "is of type "+s.ComponentType)
	}
	if len(s.MatchLabels) > 0 {
		out = append(out, "has labels "+labels.FormatLabels(s.MatchLabels))
	}
	return strings.Join(out, " and ")
}

// names are what the child of step for component in cluster is called, and called instead when that name is taken. Two
// workflows of one Operation may each act on the same cluster, when the step names it.
func (d *dispatcher) names(step, component, cluster string) (name, otherwise string) {
	if cluster != d.ws.Cluster && d.op.Spec.Removal == nil {
		cluster += "-from-" + d.ws.Cluster
	}
	return opoperation.ChildNames(d.op.Name, step, component, cluster)
}

// choose are the children step is to have, none started: one for each component selected in each cluster it is for, and
// those this same run of the step started before KubeVela stopped, without having it on record.
func (d *dispatcher) choose(step string, what *opoperation.DispatchProperties, live map[string]*v2alpha1.Operation, run string) ([]v2alpha1.OperationChild, error) {
	if !d.target.inApplication() {
		return nil, fmt.Errorf("Application %s is gone, and has no components to dispatch to", d.op.Spec.Target.Name)
	}
	taken := map[string]bool{}
	for _, ws := range d.op.Status.Workflows {
		for _, c := range ws.Children {
			taken[c.Name] = true
		}
	}
	var out []v2alpha1.OperationChild
	for _, cluster := range what.ClustersIn(d.op, d.ws.Cluster) {
		components, err := d.chosenIn(cluster, step, what, live, run)
		if err != nil {
			return nil, err
		}
		for _, component := range components {
			name, otherwise := d.names(step, component, cluster)
			if taken[name] {
				name = otherwise
			}
			taken[name] = true
			out = append(out, v2alpha1.OperationChild{Name: name, Step: step, Template: what.Template, Component: component, Cluster: cluster})
		}
	}
	return out, nil
}

// chosenIn are the components choose has a child for in cluster.
func (d *dispatcher) chosenIn(cluster, step string, what *opoperation.DispatchProperties, live map[string]*v2alpha1.Operation, run string) ([]string, error) {
	if cluster != d.ws.Cluster {
		if _, err := multicluster.GetVirtualCluster(d.ctx, d.Client, cluster); err != nil {
			return nil, fmt.Errorf("cluster %s: %w", cluster, err)
		}
	}
	var out []string
	for _, component := range d.target.app.Spec.Components {
		if want := what.Selector.ComponentType; want != "" && !opoperation.SameType(want, component.Type) {
			continue
		}
		placements, err := opoperation.Placements(d.ctx, d.Client, d.target.app,
			&v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: d.target.app.Name, Name: component.Name})
		if err != nil {
			return nil, err
		}
		at := slices.IndexFunc(placements, func(p opoperation.Placement) bool { return p.Cluster == cluster })
		if at < 0 {
			continue
		}
		if len(what.Selector.MatchLabels) > 0 {
			has, err := d.labelsOf(component.Name, &placements[at])
			if err != nil {
				return nil, err
			}
			if !labels.SelectorFromSet(what.Selector.MatchLabels).Matches(labels.Set(has)) {
				continue
			}
		}
		out = append(out, component.Name)
	}
	var started []string
	for _, child := range live {
		if component := child.Spec.Target.Name; child.Annotations[v2alpha1.AnnotationOperationStep] == step && ranFor(child, run) && slices.Contains(child.Spec.Clusters, cluster) &&
			!slices.Contains(out, component) {
			if name, otherwise := d.names(step, component, cluster); child.Name == name || child.Name == otherwise {
				started = append(started, component)
			}
		}
	}
	slices.Sort(started)
	return append(out, started...), nil
}

// labelsOf are the labels of the main object of component where p says it is.
func (d *dispatcher) labelsOf(component string, p *opoperation.Placement) (map[string]string, error) {
	namespace, err := p.Namespace()
	if err != nil {
		return nil, fmt.Errorf("component %s: %w", component, err)
	}
	if namespace == d.target.app.Namespace {
		namespace = ""
	}
	i := slices.IndexFunc(d.target.appFile.Components, func(c common.ApplicationComponent) bool { return c.Name == component })
	if i < 0 {
		return nil, nil
	}
	_, _, output, _, err := d.target.handler.CheckComponentHealth(d.target.appParser, d.target.appFile)(d.ctx, d.target.appFile.Components[i], nil, p.Recorded, namespace)
	if err != nil {
		return nil, fmt.Errorf("read component %s: %w", component, err)
	}
	if output == nil {
		return nil, nil
	}
	return output.GetLabels(), nil
}

// bringOn does the next thing for c, which is not over: starts it, starts it again, or sees how it stands. An error is to
// be tried again.
func (d *dispatcher) bringOn(c *v2alpha1.OperationChild, what *opoperation.DispatchProperties, live map[string]*v2alpha1.Operation, run string) error {
	want, err := opoperation.NewChild(d.op, what, *c, run)
	if err != nil {
		c.Phase, c.Message = v2alpha1.OperationPhaseFailed, err.Error()
		return nil //nolint:nilerr // another try would end the same, so it is the child's end
	}
	child := live[c.Name]
	if child != nil && !startedAs(child, want) {
		child = nil
	}
	switch {
	case child == nil && c.Phase != "":
		see(c, nil)
		return nil
	case child == nil:
		if child, err = d.create(c, want); err != nil || child == nil {
			return err
		}
	}
	switch {
	case ranFor(child, run):
		if why := refusedRun(child, run); why != "" {
			c.Phase, c.Message = v2alpha1.OperationPhaseFailed, "not run again: "+why
			return nil
		}
		see(c, child)
		return nil
	case child.DeletionTimestamp != nil || !child.IsTerminal():
		// Of an earlier run, which ends first.
		return nil
	case !sameWork(child, want):
		return client.IgnoreNotFound(d.Delete(d.ctx, child, client.Preconditions{UID: &child.UID}))
	}
	c.Phase, c.Message = v2alpha1.OperationPhasePending, "to be run again"
	if r := child.Status.Request; r != nil && r.StepSession == run {
		return nil
	}
	who := d.op.CurrentInvoker()
	return d.ask(d.ctx, child, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Force: true, By: askedBy(d.op, d.ws.Cluster),
		Person: who.Person, Invoker: who, StepSession: run})
}

// sameWork reports whether child does what want would, whoever either is for.
func sameWork(child, want *v2alpha1.Operation) bool {
	spec := child.Spec.DeepCopy()
	spec.Invoker = want.Spec.Invoker
	return equality.Semantic.DeepEqual(*spec, want.Spec)
}

// create creates want for c, under its other name where the first is taken, and returns what is there of it. It returns
// nothing when c is refused, which is c's end.
func (d *dispatcher) create(c *v2alpha1.OperationChild, want *v2alpha1.Operation) (*v2alpha1.Operation, error) {
	_, otherwise := d.names(c.Step, c.Component, c.Cluster)
	for {
		child := want.DeepCopy()
		err := d.Create(d.ctx, child)
		if kerrors.IsAlreadyExists(err) {
			there := &v2alpha1.Operation{}
			if err := d.APIReader.Get(d.ctx, client.ObjectKeyFromObject(want), there); err != nil {
				return nil, err
			}
			if startedAs(there, want) {
				return there, nil
			}
			if want.Name != otherwise {
				want.Name, c.Name = otherwise, otherwise
				continue
			}
			c.Phase, c.Message = v2alpha1.OperationPhaseFailed, "not started: there is another Operation of that name"
			return nil, nil
		}
		if kerrors.IsForbidden(err) || kerrors.IsInvalid(err) || kerrors.IsBadRequest(err) {
			c.Phase, c.Message = v2alpha1.OperationPhaseFailed, "not started: "+err.Error()
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return child, nil
	}
}

// startedAs reports whether child is want, or what an earlier run of the step made of it.
func startedAs(child, want *v2alpha1.Operation) bool {
	a, b := opoperation.ParentOf(child), opoperation.ParentOf(want)
	return a != nil && a.UID == b.UID && child.Annotations[v2alpha1.AnnotationOperationStep] == want.Annotations[v2alpha1.AnnotationOperationStep] &&
		equality.Semantic.DeepEqual(child.Spec.Target, want.Spec.Target) && slices.Equal(child.Spec.Clusters, want.Spec.Clusters)
}

// see records in c how child, which is nil when it is gone, stands.
func see(c *v2alpha1.OperationChild, child *v2alpha1.Operation) {
	if child == nil {
		c.Phase, c.Message = v2alpha1.OperationPhaseCancelled, "deleted before it was over"
		return
	}
	if c.Phase, c.Message = child.Status.Phase, child.Status.Message; c.Phase == "" {
		c.Phase = v2alpha1.OperationPhasePending
	}
}

// children are the Operations op started that are there, by name.
func (r *Reconciler) children(ctx context.Context, op *v2alpha1.Operation) (map[string]*v2alpha1.Operation, error) {
	list := &v2alpha1.OperationList{}
	if err := r.APIReader.List(ctx, list, client.InNamespace(op.Namespace), client.MatchingLabels{v2alpha1.LabelOperationParent: opoperation.ParentLabel(op.Name)}); err != nil {
		return nil, fmt.Errorf("list the Operations it started: %w", err)
	}
	out := map[string]*v2alpha1.Operation{}
	for i := range list.Items {
		if ref := opoperation.ParentOf(&list.Items[i]); ref != nil && ref.UID == op.UID {
			out[list.Items[i].Name] = &list.Items[i]
		}
	}
	return out, nil
}

// ask writes a request to child, as read.
func (r *Reconciler) ask(ctx context.Context, child *v2alpha1.Operation, request v2alpha1.OperationRequest) error {
	now := metav1.Now()
	request.Time = &now
	raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{"uid": child.UID, "resourceVersion": child.ResourceVersion},
		"status": map[string]interface{}{"request": request}})
	if err != nil {
		return err
	}
	return r.Status().Patch(ctx, child.DeepCopy(), client.RawPatch(types.MergePatchType, raw))
}

const firstRun = "0"

// runOf tells the runs of op in cluster apart: it is the number, in all op was ever asked, of the restart that began this
// one. It is on record before any step runs. Once so much was asked since that the restart is off the record, it is "".
func runOf(op *v2alpha1.Operation, cluster string) string {
	if i := lastRestart(op, cluster); i >= 0 {
		return strconv.FormatInt(op.Status.DroppedAttempts+int64(i)+1, 10)
	}
	if op.Status.DroppedAttempts > 0 {
		return ""
	}
	return firstRun
}

func lastRestart(op *v2alpha1.Operation, cluster string) int {
	for i := len(op.Status.Attempts) - 1; i >= 0; i-- {
		if a := &op.Status.Attempts[i]; a.Action == v2alpha1.OperationActionRestart && a.Refused == "" && (a.Cluster == "" || a.Cluster == cluster) {
			return i
		}
	}
	return -1
}

// askedBy is who op runs for in cluster.
func askedBy(op *v2alpha1.Operation, cluster string) string {
	if i := lastRestart(op, cluster); i >= 0 {
		return op.Status.Attempts[i].By
	}
	return op.Spec.Invoker.User
}

// ranFor reports whether child was started, or started again, in its parent's run. With no telling which run that is, it
// was: nothing runs twice for want of a record.
func ranFor(child *v2alpha1.Operation, run string) bool {
	return run == "" || child.Annotations[v2alpha1.AnnotationOperationStepSession] == run ||
		slices.ContainsFunc(child.Status.Attempts, func(a v2alpha1.OperationAttempt) bool {
			return a.Action == v2alpha1.OperationActionRestart && a.StepSession == run
		})
}

// refusedRun is why child did not start again for its parent's run, or "".
func refusedRun(child *v2alpha1.Operation, run string) string {
	for i := range child.Status.Attempts {
		if a := &child.Status.Attempts[i]; run != "" && a.Action == v2alpha1.OperationActionRestart && a.StepSession == run && a.Refused != "" {
			return a.Refused
		}
	}
	return ""
}

// endChildren ends those of op's children whose step is over: a child does not outlive its step. It reports whether any
// is still ending, and records how they stand in op's status, which it leaves to the caller to write.
func (r *Reconciler) endChildren(ctx context.Context, op *v2alpha1.Operation) (busy bool, err error) {
	if op.Status.Template == nil || len(op.Status.ChildTemplates) == 0 {
		return false, nil
	}
	over := op.IsTerminal()
	var live map[string]*v2alpha1.Operation
	listed := map[string]bool{}
	for i := range op.Status.Workflows {
		ws := &op.Status.Workflows[i]
		run := runOf(op, ws.Cluster)
		for j := range ws.Children {
			c := &ws.Children[j]
			listed[c.Name] = true
			if c.Over() || !over && !opoperation.WorkflowOver(ws) && !stepOver(ws, c.Step) {
				continue
			}
			if live == nil {
				if live, err = r.children(ctx, op); err != nil {
					return false, err
				}
			}
			child := live[c.Name]
			switch {
			case child == nil && c.Phase == "":
				c.Phase, c.Message = v2alpha1.OperationPhaseCancelled, "not started, since its step was over"
				continue
			case child != nil && !ranFor(child, run) && child.IsTerminal() && child.Status.Request == nil:
				c.Phase, c.Message = v2alpha1.OperationPhaseCancelled, "not run again, since its step was over"
				continue
			}
			if child == nil || child.Status.Request == nil || child.Status.Request.Action != v2alpha1.OperationActionRestart {
				if see(c, child); c.Over() {
					continue
				}
			}
			busy = true
			if err := r.end(ctx, op, child); err != nil {
				return true, err
			}
		}
	}
	if !over {
		return busy, nil
	}
	// One that KubeVela started and stopped before it had it on record.
	if live == nil {
		if live, err = r.children(ctx, op); err != nil {
			return false, err
		}
	}
	for name, child := range live {
		if !listed[name] && !child.IsTerminal() {
			busy = true
			if err := r.end(ctx, op, child); err != nil {
				return true, err
			}
		}
	}
	return busy, nil
}

// end has child terminate, for op.
func (r *Reconciler) end(ctx context.Context, op, child *v2alpha1.Operation) error {
	if child.DeletionTimestamp != nil || child.Status.Request != nil && child.Status.Request.Action == v2alpha1.OperationActionTerminate {
		return nil
	}
	err := r.ask(ctx, child, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: "Operation " + op.Name})
	if kerrors.IsConflict(err) || kerrors.IsNotFound(err) {
		return nil
	}
	return err
}

func stepOver(ws *v2alpha1.OperationWorkflowStatus, step string) bool {
	for _, s := range ws.Steps {
		if s.Name == step {
			return wfTypes.IsStepFinish(s.Phase, s.Reason)
		}
		for _, sub := range s.SubStepsStatus {
			if sub.Name == step {
				return wfTypes.IsStepFinish(sub.Phase, sub.Reason) || wfTypes.IsStepFinish(s.Phase, s.Reason)
			}
		}
	}
	return false
}

// childRequeue is how soon an Operation that is over looks again at children that are not.
const childRequeue = 2 * time.Second

// awaited reports whether op's parent has yet to put on record how op ended.
func (r *Reconciler) awaited(ctx context.Context, op *v2alpha1.Operation) (bool, error) {
	parent, err := r.parentOf(ctx, op)
	if err != nil || parent == nil {
		return false, err
	}
	for _, ws := range parent.Status.Workflows {
		for i := range ws.Children {
			if c := &ws.Children[i]; c.Name == op.Name {
				return !c.Over(), nil
			}
		}
	}
	return !parent.IsTerminal(), nil
}

// parentOf reads the Operation that started op. It is nil when there is none, or none any more.
func (r *Reconciler) parentOf(ctx context.Context, op *v2alpha1.Operation) (*v2alpha1.Operation, error) {
	ref, parent := opoperation.ParentOf(op), &v2alpha1.Operation{}
	if ref == nil {
		return nil, nil
	}
	if err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: ref.Name}, parent); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if parent.UID != ref.UID {
		return nil, nil
	}
	return parent, nil
}

// dropChildren deletes the children of op, which is being deleted, and reports whether any is still there. Each ends its
// own run and releases its own target.
func (r *Reconciler) dropChildren(ctx context.Context, op *v2alpha1.Operation) (left bool, err error) {
	live, err := r.children(ctx, op)
	if err != nil {
		return false, err
	}
	for _, child := range live {
		if child.DeletionTimestamp == nil {
			if err := r.Delete(ctx, child, client.Preconditions{UID: &child.UID}); client.IgnoreNotFound(err) != nil {
				return true, err
			}
		}
	}
	return len(live) > 0, nil
}
