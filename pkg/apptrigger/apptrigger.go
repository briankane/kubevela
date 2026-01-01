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

// Package apptrigger turns an Application's spec.triggers into triggers for
// kube-trigger's engine, under the rules an Application's triggers keep: a
// resource watch stays in the Application's namespace, on the hub, on a kind
// the settings allow, and an action is an ActionDefinition, which runs as the
// Application and stays in its namespace.
package apptrigger

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"

	"github.com/kubevela/kube-trigger/pkg/engine"
	ctrlrec "github.com/kubevela/pkg/controller/reconciler"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/sources"
)

// OwnerKind is the engine owner kind for an Application.
const OwnerKind = "Application"

// The actions KubeVela installs.
const (
	// ActionRestartWorkflow runs the Application's workflow again on its current revision.
	ActionRestartWorkflow = "restart-workflow"
	// ActionUpdateRevision sets app.oam.dev/publishVersion, which makes a new revision.
	ActionUpdateRevision = "update-revision"
	// ActionSuspend suspends a running workflow, or one of its steps.
	ActionSuspend = "suspend"
	// ActionResume resumes a suspended workflow, or one suspended step.
	ActionResume = "resume"
	// ActionTerminate stops a running workflow until the next revision.
	ActionTerminate = "terminate"
	// ActionRestartStep runs one step again, and the steps that follow it.
	ActionRestartStep = "restart-step"
	// ActionRollback goes back to the last revision that succeeded.
	ActionRollback = "rollback"
	// ActionRestartComponent rolls the pods of one component's workloads.
	ActionRestartComponent = "restart-component"
	// ActionPauseReconciliation stops the controller reconciling the
	// Application; its triggers keep firing.
	ActionPauseReconciliation = "pause-reconciliation"
	// ActionResumeReconciliation lets the controller reconcile the Application again.
	ActionResumeReconciliation = "resume-reconciliation"
)

// actionTypes are the ActionDefinitions KubeVela installs, each a
// call of vela/application of the same name.
var actionTypes = []string{ActionRestartWorkflow, ActionUpdateRevision, ActionSuspend, ActionResume,
	ActionTerminate, ActionRestartStep, ActionRollback, ActionPauseReconciliation, ActionResumeReconciliation,
	ActionRestartComponent}

// NewAction makes the action a trigger runs.
type NewAction func(v1beta1.ApplicationTriggerAction) (engine.Action, error)

// DefaultDebounce is a resource trigger's debounce when it sets none, so a
// rollout's burst of updates restarts the workflow once.
const DefaultDebounce = 10 * time.Second

// Settings say what an Application's triggers may watch.
type Settings struct {
	// Kinds a resource-watcher may name, as KindsIn gives them for the
	// Application's namespace.
	Kinds []schema.GroupVersionKind
	// Sources build every source a TriggerDefinition declares; nil refuses
	// them.
	Sources Sources
}

// DefaultSettings allow Secrets, ConfigMaps and Configs, the objects an
// Application most often reads and wants to roll on, and Applications, so one
// can follow another's deploys.
func DefaultSettings() Settings {
	return Settings{Kinds: []schema.GroupVersionKind{
		{Version: "v1", Kind: "Secret"},
		{Version: "v1", Kind: "ConfigMap"},
		configv1alpha1.ConfigGroupVersionKind,
		v1beta1.ApplicationKindVersionKind,
	}}
}

func (s Settings) allows(apiVersion, kind string) bool {
	gv, err := schema.ParseGroupVersion(apiVersion)
	if err != nil {
		return false
	}
	return slices.Contains(s.Kinds, gv.WithKind(kind))
}

func (s Settings) refuseKind() string {
	if len(s.Kinds) == 0 {
		return "no kind may be watched by a trigger in this namespace; Configs of the " + KindsConfigTemplate + " ConfigTemplate set them"
	}
	return "a trigger in this namespace may watch " + s.kindList() + " only; Configs of the " + KindsConfigTemplate + " ConfigTemplate set them"
}

func (s Settings) kindList() string {
	names := make([]string, 0, len(s.Kinds))
	for _, k := range s.Kinds {
		names = append(names, strings.TrimPrefix(k.GroupVersion().String()+"/"+k.Kind, "/"))
	}
	return strings.Join(names, ", ")
}

// Owner is app as the engine knows it.
func Owner(app *v1beta1.Application) engine.Owner {
	return OwnerFor(types.NamespacedName{Namespace: app.Namespace, Name: app.Name}, app.UID)
}

// OwnerFor is the engine owner for an Application by key.
func OwnerFor(key types.NamespacedName, uid types.UID) engine.Owner {
	return engine.Owner{Kind: OwnerKind, Namespace: key.Namespace, Name: key.Name, UID: uid}
}

// Built is an Application's triggers as the engine runs them, and, by their
// index in spec.triggers, the ones refused and the ones waiting for their
// properties to resolve.
type Built struct {
	Triggers []engine.Trigger
	Refused  map[int]*field.Error
	Waiting  map[int]string
}

// Errors lists the refusals in spec order.
func (b Built) Errors() field.ErrorList {
	var errs field.ErrorList
	for i := 0; len(errs) < len(b.Refused); i++ {
		if e, ok := b.Refused[i]; ok {
			errs = append(errs, e)
		}
	}
	return errs
}

// Build turns app's triggers into the engine's, refusing each one that breaks
// a rule; the rest are built. A suspended trigger is checked and left out.
// newAction makes the action for an action type. A trigger with a resolution
// is built from its resolved properties, and one still waiting on them is
// checked without its source and left out.
func Build(ctx context.Context, app *v1beta1.Application, s Settings, newAction NewAction, resolved Resolutions) Built {
	b := Built{Refused: map[int]*field.Error{}, Waiting: map[int]string{}}
	seen := map[string]bool{}
	for i, at := range app.Spec.Triggers {
		path := field.NewPath("spec", "triggers").Index(i)
		if seen[at.Name] {
			b.Refused[i] = field.Duplicate(path.Child("name"), at.Name)
			continue
		}
		seen[at.Name] = true
		res, ok := resolved.current(at)
		if ok && res.Waiting != "" {
			if err := checkAction(app, at.Action, path.Child("action")); err != nil {
				b.Refused[i] = err
				continue
			}
			b.Waiting[i] = res.Waiting
			continue
		}
		if ok {
			at.Source.Properties = res.Properties
		}
		t, err := build(ctx, app, at, s, newAction, path)
		if err != nil {
			b.Refused[i] = err
			continue
		}
		if !at.Suspend {
			b.Triggers = append(b.Triggers, t)
		}
	}
	return b
}

func build(ctx context.Context, app *v1beta1.Application, at v1beta1.ApplicationTrigger, s Settings,
	newAction NewAction, path *field.Path) (engine.Trigger, *field.Error) {
	var src engine.Source
	var shape engine.Shaper
	var err error
	switch {
	case IsBuiltinSource(at.Source.Type):
		src, err = engine.ParseSource(at.Source.Type, at.Source.Properties)
	case s.Sources == nil:
		err = fmt.Errorf("a %s source is a TriggerDefinition, which cannot be read here", at.Source.Type)
	default:
		src, shape, err = s.Sources.Source(ctx, app, at.Source.Type, at.Source.Properties)
	}
	if err != nil {
		return engine.Trigger{}, field.Invalid(path.Child("source"), at.Source.Type, err.Error())
	}
	if r := src.Resource; r != nil {
		props := path.Child("source", "properties")
		if !s.allows(r.APIVersion, r.Kind) {
			return engine.Trigger{}, field.Invalid(props.Child("kind"), r.APIVersion+"/"+r.Kind,
				s.refuseKind())
		}
		// A TriggerDefinition, which only an administrator installs, may
		// watch vela-system; its Shaper then hides the objects it sees.
		ownNamespace := r.Namespace == "" || r.Namespace == app.Namespace
		if !ownNamespace && (IsBuiltinSource(at.Source.Type) || r.Namespace != DefinitionNamespace || shape == nil) {
			return engine.Trigger{}, field.Invalid(props.Child("namespace"), r.Namespace,
				"a trigger watches the Application's own namespace only")
		}
		if len(r.Clusters) > 0 {
			return engine.Trigger{}, field.Forbidden(props.Child("clusters"), "a trigger watches the hub only")
		}
		if ownNamespace {
			r.Namespace = app.Namespace
		}
	}
	if err := checkAction(app, at.Action, path.Child("action")); err != nil {
		return engine.Trigger{}, err
	}
	act, err := newAction(at.Action)
	if err != nil {
		return engine.Trigger{}, field.Invalid(path.Child("action"), at.Action.Type, err.Error())
	}
	t := engine.Trigger{
		Name:        at.Name,
		Source:      src,
		Shape:       shape,
		Filter:      at.Filter,
		Action:      act,
		Concurrency: engine.Concurrency(at.Concurrency),
		Recorded:    recordedStatus(app, at.Name),
	}
	switch {
	case at.Debounce != nil:
		t.Debounce = at.Debounce.Duration
	case src.Resource != nil:
		t.Debounce = DefaultDebounce
	}
	if at.Cooldown != nil {
		t.Cooldown = at.Cooldown.Duration
	}
	if at.Action.Type == ActionRollback {
		switch t.Concurrency {
		case engine.ConcurrencyAllow:
			return engine.Trigger{}, field.Invalid(path.Child("concurrency"), at.Concurrency, "rollback runs one at a time: use Forbid")
		default:
			t.Concurrency = engine.ConcurrencyForbid
		}
		if at.Cooldown == nil {
			t.Cooldown = DefaultRollbackCooldown
		}
	}
	if err := engine.Check(t); err != nil {
		return engine.Trigger{}, field.Invalid(path, at.Name, err.Error())
	}
	return t, nil
}

// IsBuiltinSource is whether typ is a source type the engine has, needing no TriggerDefinition.
func IsBuiltinSource(typ string) bool {
	return typ == engine.SourceTypeResourceWatcher || typ == engine.SourceTypeCron
}

// checkAction refuses what can be known wrong before any event: a type that
// cannot name an ActionDefinition, and for the ones KubeVela installs, what
// the Application must have for them to work.
func checkAction(app *v1beta1.Application, a v1beta1.ApplicationTriggerAction, path *field.Path) *field.Error {
	if err := checkDefinitionAction(a, path); err != nil {
		return err
	}
	props, _ := decodeProperties(a.Properties)
	step, hasStep := props["step"].(string)
	switch a.Type {
	case ActionSuspend, ActionResume, ActionRestartStep:
		if !hasStep && a.Type == ActionRestartStep {
			return field.Required(path.Child("properties", "step"), "restart-step needs a step")
		}
		if hasStep && !sources.HoldsExpression(&runtime.RawExtension{Raw: []byte(strconv.Quote(step))}) &&
			!workflowHasStep(app, step) {
			return field.Invalid(path.Child("properties", "step"), step, fmt.Sprintf("the workflow has no step %q", step))
		}
	case ActionRestartComponent:
		component, _ := props["component"].(string)
		if component != "" && !sources.HoldsExpression(&runtime.RawExtension{Raw: []byte(strconv.Quote(component))}) &&
			!hasComponent(app, component) {
			return field.Invalid(path.Child("properties", "component"), component, fmt.Sprintf("the Application has no component %q", component))
		}
	case ActionRollback:
		if _, ok := app.Annotations[oam.AnnotationPublishVersion]; !ok {
			return field.Invalid(path.Child("type"), a.Type,
				"rollback returns to an earlier publishVersion: set app.oam.dev/publishVersion first")
		}
	case ActionUpdateRevision:
		if _, ok := app.Annotations[oam.AnnotationPublishVersion]; !ok {
			return field.Invalid(path.Child("type"), a.Type,
				"update-revision changes app.oam.dev/publishVersion: set app.oam.dev/publishVersion first")
		}
	}
	return nil
}

// Status merges what the engine knows with what Build refused or left
// waiting, in spec order.
func Status(app *v1beta1.Application, engineStatus []engine.TriggerStatus, b Built) []common.ApplicationTriggerStatus {
	if len(app.Spec.Triggers) == 0 {
		return nil
	}
	byName := map[string]engine.TriggerStatus{}
	for _, st := range engineStatus {
		byName[st.Name] = st
	}
	out := make([]common.ApplicationTriggerStatus, 0, len(app.Spec.Triggers))
	for i, at := range app.Spec.Triggers {
		st := common.ApplicationTriggerStatus{Name: at.Name, Suspended: at.Suspend}
		if e, ok := b.Refused[i]; ok {
			st.Message = app.Spec.WrittenPath(e.Error())
		} else if w, ok := b.Waiting[i]; ok {
			st.Message = w
			// What it found before its properties changed is kept until it polls
			// again, so readers do not lose a value they had.
			st.Observed = priorObserved(app, at.Name)
		} else if es, ok := byName[at.Name]; ok {
			st.LastFired = metaTime(es.LastFired)
			st.LastResult = string(es.LastResult)
			st.NextFire = metaTime(es.NextFire)
			st.Message = es.LastError
			if es.Waiting != "" {
				st.Message = es.Waiting
			}
			st.Observed = observed(es.Observed)
			st.History = history(es.History)
		}
		out = append(out, st)
	}
	return out
}

func history(h []engine.Firing) []common.ApplicationTriggerFiring {
	if len(h) == 0 {
		return nil
	}
	out := make([]common.ApplicationTriggerFiring, 0, len(h))
	for _, f := range h {
		out = append(out, common.ApplicationTriggerFiring{Time: *metaTime(&f.Time), Result: string(f.Result), Message: f.Error})
	}
	return out
}

// recordedStatus is what app's status recorded of a trigger, for the engine
// to start from after a restart. Status keeps one message, so it is the last
// error only after a failure or a drop.
func recordedStatus(app *v1beta1.Application, name string) *engine.TriggerStatus {
	for _, st := range app.Status.Triggers {
		if st.Name != name {
			continue
		}
		r := &engine.TriggerStatus{Name: name, LastResult: engine.Result(st.LastResult)}
		if st.LastFired != nil {
			t := st.LastFired.Time
			r.LastFired = &t
		}
		if r.LastResult == engine.ResultFailed || r.LastResult == engine.ResultDropped {
			r.LastError = st.Message
		}
		r.Observed = ObservedOf(st)
		for _, f := range st.History {
			r.History = append(r.History, engine.Firing{Time: f.Time.Time, Result: engine.Result(f.Result), Error: f.Message})
		}
		return r
	}
	return nil
}

func priorObserved(app *v1beta1.Application, name string) *runtime.RawExtension {
	for _, st := range app.Status.Triggers {
		if st.Name == name {
			return st.Observed
		}
	}
	return nil
}

func metaTime(t *time.Time) *metav1.Time {
	if t == nil {
		return nil
	}
	m := metav1.NewTime(t.Truncate(time.Second))
	return &m
}

// RestartWorkflow schedules a restart of the owning Application's workflow,
// the way the app.oam.dev/restart-workflow annotation does, by setting
// status.workflowRestartScheduledAt to now. It leaves metadata alone, so a
// GitOps tool sees no drift and a restart annotation the user set stays; a
// recurring one keeps its own schedule.
type RestartWorkflow struct {
	Client client.Client
}

// Run writes the schedule, refused if the Application was deleted and made again.
func (a RestartWorkflow) Run(ctx context.Context, ev engine.Event) error {
	patch, err := json.Marshal(map[string]interface{}{
		"metadata": map[string]interface{}{"uid": ev.Owner.UID},
		"status":   map[string]interface{}{"workflowRestartScheduledAt": metav1.Now().Rfc3339Copy()},
	})
	if err != nil {
		return err
	}
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: ev.Owner.Namespace, Name: ev.Owner.Name}}
	return a.Client.Status().Patch(ctx, app, client.RawPatch(types.MergePatchType, patch))
}

// Reconciliation pauses the Application's reconciliation, or resumes it,
// with the label the controller and vela's pause commands share.
type Reconciliation struct {
	Client client.Client
	Pause  bool
}

// Run sets or clears the label, refused if the Application was deleted and
// made again.
func (a Reconciliation) Run(ctx context.Context, ev engine.Event) error {
	_, err := SetPaused(ctx, a.Client, types.NamespacedName{Namespace: ev.Owner.Namespace, Name: ev.Owner.Name}, ev.Owner.UID, a.Pause)
	return err
}

// SetPaused sets or clears an Application's pause label, and says whether it
// changed anything. A uid, when given, must still be the Application's.
func SetPaused(ctx context.Context, c client.Client, key types.NamespacedName, uid types.UID, pause bool) (bool, error) {
	changed := false
	err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		app := &v1beta1.Application{}
		if err := c.Get(ctx, key, app); err != nil {
			return err
		}
		if uid != "" && app.UID != uid {
			return fmt.Errorf("the Application was deleted and made again since the trigger was synced")
		}
		if ctrlrec.IsPaused(app) == pause {
			return nil
		}
		patch := client.MergeFromWithOptions(app.DeepCopy(), client.MergeFromWithOptimisticLock{})
		if pause {
			if app.Labels == nil {
				app.Labels = map[string]string{}
			}
			app.Labels[ctrlrec.LabelPause] = ctrlrec.ValueTrue
		} else {
			delete(app.Labels, ctrlrec.LabelPause)
		}
		if err := c.Patch(ctx, app, patch); err != nil {
			return err
		}
		changed = true
		return nil
	})
	return changed, err
}

// SetSuspended sets spec.triggers[].suspend on an Application's trigger, and
// says whether it changed anything.
func SetSuspended(ctx context.Context, c client.Client, key types.NamespacedName, trigger string, suspend bool) (bool, error) {
	changed := false
	err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		app := &v1beta1.Application{}
		if err := c.Get(ctx, key, app); err != nil {
			return err
		}
		i := slices.IndexFunc(app.Spec.Triggers, func(t v1beta1.ApplicationTrigger) bool { return t.Name == trigger })
		if i < 0 && app.Spec.Template != nil && recordedStatus(app, trigger) != nil {
			return fmt.Errorf("trigger %q of application %s is made by its template, %s: only a parameter of the template can change it", trigger, key, app.Spec.Template.Name)
		}
		if i < 0 {
			return fmt.Errorf("application %s has no trigger %q", key, trigger)
		}
		if app.Spec.Triggers[i].Suspend == suspend {
			return nil
		}
		patch := client.MergeFromWithOptions(app.DeepCopy(), client.MergeFromWithOptimisticLock{})
		app.Spec.Triggers[i].Suspend = suspend
		if err := c.Patch(ctx, app, patch); err != nil {
			return err
		}
		changed = true
		return nil
	})
	return changed, err
}

// observed is a TriggerDefinition's last output, as status shows it. Output
// is decoded from CUE, so it always encodes.
func observed(data map[string]interface{}) *runtime.RawExtension {
	if len(data) == 0 {
		return nil
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil
	}
	return &runtime.RawExtension{Raw: raw}
}

// ObservedOf is what st records its trigger found, nil when nothing.
func ObservedOf(st common.ApplicationTriggerStatus) map[string]interface{} {
	if st.Observed == nil || len(st.Observed.Raw) == 0 {
		return nil
	}
	out := map[string]interface{}{}
	if err := json.Unmarshal(st.Observed.Raw, &out); err != nil || len(out) == 0 {
		return nil
	}
	return out
}

// Scope is the `triggers` scope of app's renders: each trigger by name -> what
// its source last found, as status.triggers[].observed records it, nil before
// its first poll. Never nil, so a read of a trigger app does not have is told
// apart from a render the controller did not hand a scope.
func Scope(app *v1beta1.Application) map[string]interface{} {
	found := map[string]map[string]interface{}{}
	for _, st := range app.Status.Triggers {
		found[st.Name] = ObservedOf(st)
	}
	scope := make(map[string]interface{}, len(app.Spec.Triggers))
	for _, at := range app.Spec.Triggers {
		obs := found[at.Name]
		if len(obs) == 0 {
			scope[at.Name] = nil
			continue
		}
		scope[at.Name] = obs
	}
	return scope
}

func hasComponent(app *v1beta1.Application, name string) bool {
	for _, c := range app.Spec.Components {
		if c.Name == name {
			return true
		}
	}
	return false
}
