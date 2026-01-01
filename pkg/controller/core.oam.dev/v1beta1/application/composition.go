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

package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	workflowerrors "github.com/kubevela/workflow/pkg/errors"
	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/composition"
	common2 "github.com/oam-dev/kubevela/pkg/controller/common"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
	deployprovider "github.com/oam-dev/kubevela/pkg/workflow/providers/multicluster"
)

// The root tracker keeps the entries the engine runs with.
var _ composition.Store = resourcekeeper.CompositionStore(nil)

// compositionRuns is one reconcile's composition engine and what it found,
// so the health check and the apply of one component at one placement share
// a single run.
type compositionRuns struct {
	mu      sync.Mutex
	engine  *composition.Engine
	defs    *compositionDefinitions
	results map[string]*composition.Result
	// drift is composition-settings' drift block, read on first use.
	drift *composition.DriftPolicy
	// next is the soonest any composition wants to run again.
	next time.Duration
}

// unsavedCompositionRecords outlives each reconcile's engine, so a record a
// tracker write lost is kept by the next one.
var unsavedCompositionRecords = composition.NewUnsavedRecords()

// CompositionRunScope is given every composition run's context with the
// definition it runs (composition.Engine's RunScope), for the controller and
// for plans; nil leaves the context as it is.
var CompositionRunScope func(ctx context.Context, def *composition.Definition) context.Context

// compositions returns this reconcile's engine, made on first use. The
// renderer for plain inner parts is set once a render has an Appfile.
func (h *AppHandler) compositions() *compositionRuns {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.compRuns == nil {
		defs := &compositionDefinitions{h: h, cache: map[string]*composition.Definition{}}
		h.compRuns = &compositionRuns{
			defs:    defs,
			results: map[string]*composition.Result{},
			engine: &composition.Engine{
				Compiler:     velacuex.CompositionCompiler.Get(),
				Definitions:  defs,
				Store:        h.resourceKeeper.Compositions(),
				App:          composition.App{Name: h.app.Name, Namespace: h.app.Namespace},
				ReadInterval: common2.CompositionReadInterval,
				Secrets:      compositionSecrets{cli: h.Client},
				Unsaved:      unsavedCompositionRecords,
				RunScope:     h.compositionScope,
				SameType:     h.sameType,
			},
		}
		if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) && !DisableAllApplicationRevision {
			h.compRuns.engine.Retires = h.retires
		}
		if h.partMigrations != nil {
			h.compRuns.engine.Migrations = h.partMigrations
		}
		if h.partRemovals != nil {
			h.compRuns.engine.Removals = h.partRemovals
		}
	}
	return h.compRuns
}

// retires is composition.Engine's Retires: whether was and typ are different
// definitions, which are the hub's wherever the composition runs.
func (h *AppHandler) retires(ctx context.Context, was, typ string) (bool, error) {
	same, err := h.sameType(ctx, was, typ)
	return !same, err
}

// sameType is composition.Engine's SameType.
func (h *AppHandler) sameType(ctx context.Context, a, b string) (bool, error) {
	return operation.SameComponentType(pkgmulticluster.WithCluster(ctx, pkgmulticluster.Local), h.Client, h.app.Namespace, a, b)
}

// isComposition reports whether comp's type is a composition, false while
// EnableCompositions is off: admission refuses compositions then.
func (h *AppHandler) isComposition(ctx context.Context, comp common.ApplicationComponent) (bool, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableCompositions) {
		return false, nil
	}
	def, err := h.compositions().defs.Get(ctx, comp.Type)
	if err != nil {
		if errors.Is(err, errNotHonoured) {
			return true, err
		}
		// Not a definition this lookup reads; the render reports it.
		return false, nil
	}
	return def.Composition, nil
}

// reconcileComposition runs comp's composition at one placement once per
// reconcile, records its status and its parts' in status.services, and
// returns the result.
func (h *AppHandler) reconcileComposition(ctx context.Context, appParser *appfile.Parser, af *appfile.Appfile,
	comp common.ApplicationComponent, cluster, namespace string) (*composition.Result, error) {
	if _, err := compositionTraits(ctx, appParser, h.currentAppRev, comp); err != nil {
		return nil, err
	}
	if namespace == "" {
		namespace = h.app.Namespace
	}
	runs := h.compositions()
	key := comp.Name + "\x00" + composition.Cluster(cluster)
	runs.mu.Lock()
	defer runs.mu.Unlock()
	if r, ok := runs.results[key]; ok {
		return r, nil
	}
	props := map[string]any{}
	if comp.Properties != nil && len(comp.Properties.Raw) > 0 {
		if err := json.Unmarshal(comp.Properties.Raw, &props); err != nil {
			return nil, errors.Wrapf(err, "component %s properties", comp.Name)
		}
	}
	if runs.drift == nil {
		settings, err := compositionDriftSettings(ctx, h.Client)
		if err != nil {
			return nil, err
		}
		runs.drift = &settings
		if err := limitCompositionHosts(ctx, h.Client); err != nil {
			return nil, err
		}
	}
	engine := *runs.engine
	engine.Plain = &plainParts{h: h, appParser: appParser, af: af}
	drift, err := driftPolicyFor(h.app, comp.Name, *runs.drift)
	if err != nil {
		return nil, err
	}
	engine.Drift = drift
	ctx = velaconfig.WithConsumerNamespace(ctx, h.app.Namespace)
	placement := composition.Placement{Cluster: cluster, Namespace: namespace}
	r, err := engine.Reconcile(ctx, comp.Name, comp.Type, props, placement)
	if err != nil {
		return nil, err
	}
	runs.results[key] = r
	if r.Next > 0 && (runs.next == 0 || r.Next < runs.next) {
		runs.next = r.Next
	}
	h.recordCompositionStatus(comp.Name, cluster, namespace, r)
	return r, nil
}

// compositionTraits parses comp with its traits, refusing a trait that
// patches: a composition renders no workload for it to patch. Nil when comp
// has no traits.
func compositionTraits(ctx context.Context, appParser *appfile.Parser, appRev *v1beta1.ApplicationRevision, comp common.ApplicationComponent) (*appfile.Component, error) {
	if len(comp.Traits) == 0 {
		return nil, nil
	}
	if appParser == nil {
		return nil, fmt.Errorf("component %s: a composition's traits render only during a deploy", comp.Name)
	}
	wl, err := appParser.ParseComponentFromRevisionAndClient(ctx, comp, appRev)
	if err != nil {
		return nil, errors.WithMessage(err, "ParseWorkload")
	}
	for _, t := range wl.Traits {
		if why := patchesWorkload(t); why != "" {
			return nil, fmt.Errorf("component %s is a composition, and trait %s %s; only traits that add objects may be attached to a composition",
				comp.Name, t.Name, why)
		}
	}
	return wl, nil
}

// patchesWorkload says how a trait changes the workload, empty when it only
// adds objects.
func patchesWorkload(t *appfile.Trait) string {
	if t.FullTemplate != nil && t.FullTemplate.TraitDefinition != nil && t.FullTemplate.TraitDefinition.Spec.ManageWorkload {
		return "manages the workload"
	}
	fields := composition.TemplateFields(t.Template)
	switch {
	case fields["patch"]:
		return "patches the workload"
	case fields["patchOutputs"]:
		return "patches the component's outputs"
	}
	return ""
}

// applyCompositionTraits renders comp's traits once its composition has
// settled, with the composition's outputs as context.output, and dispatches
// what they add as a component's trait objects are dispatched.
func (h *AppHandler) applyCompositionTraits(ctx context.Context, appParser *appfile.Parser, af *appfile.Appfile,
	comp common.ApplicationComponent, cluster, namespace string, r *composition.Result) error {
	if len(comp.Traits) == 0 || !r.Settled {
		return nil
	}
	wl, err := compositionTraits(ctx, appParser, h.currentAppRev, comp)
	if err != nil {
		return err
	}
	output := map[string]any{}
	for k, v := range r.Outputs {
		output[k] = v
	}
	output["apiVersion"], output["kind"] = "core.oam.dev/v1beta1", "CompositionOutputs"
	ns := namespace
	if ns == "" {
		ns = h.app.Namespace
	}
	output["metadata"] = map[string]any{"name": comp.Name, "namespace": ns}
	raw, err := json.Marshal(output)
	if err != nil {
		return err
	}
	tmpl := *wl.FullTemplate
	tmpl.TemplateStr = fmt.Sprintf("output: %s\nparameter: {...}\n", raw)
	wl.FullTemplate = &tmpl
	wl.SkipApplyWorkload = true
	manifest, err := af.GenerateComponentManifest(wl, func(ctxData *velaprocess.ContextData) {
		ctxData.AppNamespace, ctxData.Namespace = h.app.Namespace, ns
		ctxData.Ctx = h.withRenderScope(ctx, af)
		ctxData.Cluster = pkgmulticluster.Local
		if cluster != "" {
			ctxData.Cluster = cluster
		}
	})
	if err != nil {
		return errors.WithMessage(err, "render the composition's traits")
	}
	if err := af.SetOAMContract(manifest); err != nil {
		return errors.WithMessage(err, "SetOAMContract")
	}
	_, traits, err := renderComponentsAndTraits(manifest, h.currentAppRev, cluster, namespace)
	if err != nil {
		return err
	}
	if len(traits) == 0 {
		return nil
	}
	return errors.WithMessage(h.Dispatch(ctx, h.Client, cluster, common.WorkflowResourceCreator, traits...), "Dispatch")
}

// recordCompositionStatus puts the composition and each part in
// status.services, the parts named <component>/<inner>, replacing what an
// earlier reconcile recorded for them.
func (h *AppHandler) recordCompositionStatus(name, cluster, namespace string, r *composition.Result) {
	message := r.Message
	if len(r.Errs) > 0 {
		message = strings.Join(r.Errs, "; ")
	}
	svcs := []common.ApplicationComponentStatus{{
		Name: name, Namespace: namespace, Cluster: cluster,
		Healthy: r.Healthy, Message: message, Details: outputDetails(r.Outputs),
	}}
	for _, p := range r.Parts {
		svcs = append(svcs, common.ApplicationComponentStatus{
			Name: p.Path, Namespace: namespace, Cluster: cluster,
			Healthy: p.Healthy, Message: p.Message, Details: outputDetails(p.Outputs), Migration: h.partMigrations.status(p.Migrating),
		})
	}
	h.mu.Lock()
	kept := make([]common.ApplicationComponentStatus, 0, len(h.services))
	for _, svc := range h.services {
		if svc.Cluster == cluster && strings.HasPrefix(svc.Name, name+"/") {
			continue
		}
		kept = append(kept, svc)
	}
	h.services = kept
	h.mu.Unlock()
	h.addServiceStatus(true, svcs...)
}

// outputDetails is a composition's outputs as service details: strings as
// they are, anything else as JSON.
func outputDetails(outputs map[string]any) map[string]string {
	if len(outputs) == 0 {
		return nil
	}
	d := make(map[string]string, len(outputs))
	for k, v := range outputs {
		if s, ok := v.(string); ok {
			d[k] = s
			continue
		}
		b, _ := json.Marshal(v)
		d[k] = string(b)
	}
	return d
}

// compositionHealth is the health check's answer for a composition: its
// outputs are the component's output, so a downstream component reads them
// as output.<name>.
func compositionHealth(comp common.ApplicationComponent, cluster, namespace string, r *composition.Result) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured) {
	status := &common.ApplicationComponentStatus{Name: comp.Name, Namespace: namespace, Cluster: cluster,
		Healthy: r.Healthy, Message: r.Message, Details: outputDetails(r.Outputs)}
	if len(r.Errs) > 0 {
		status.Message = strings.Join(r.Errs, "; ")
	}
	output := &unstructured.Unstructured{Object: map[string]any{}}
	for k, v := range r.Outputs {
		output.Object[k] = v
	}
	return r.Healthy && r.Settled, status, output
}

// recordedComposition is compositionHealth from what the tracker says of
// comp in cluster, without running it: only its Application's reconcile
// does that. All nil when it is not there yet.
func (h *AppHandler) recordedComposition(comp common.ApplicationComponent, cluster, namespace string) (bool, *common.ApplicationComponentStatus, *unstructured.Unstructured, []*unstructured.Unstructured, error) {
	entry := h.resourceKeeper.Compositions().Get(comp.Name, cluster)
	if entry == nil {
		return false, nil, nil, nil, nil
	}
	r := &composition.Result{Settled: entry.Settled, Healthy: entry.Healthy, Failed: entry.Failed, Message: entry.Message}
	if entry.Outputs != nil && len(entry.Outputs.Raw) > 0 {
		if err := json.Unmarshal(entry.Outputs.Raw, &r.Outputs); err != nil {
			return false, nil, nil, nil, errors.Wrapf(err, "component %s recorded outputs", comp.Name)
		}
	}
	h.statusDetails.Store(comp.Name, r.Outputs)
	healthy, status, output := compositionHealth(comp, cluster, namespace, r)
	return healthy, status, output, nil, nil
}

// compositionApplyResult is the deploy step's answer for a composition: a
// part still settling is a wait, an error from #apply fails the step.
func compositionApplyResult(r *composition.Result) (bool, string, error) {
	if len(r.Errs) > 0 {
		return false, "", errors.New(strings.Join(r.Errs, "; "))
	}
	if !r.Settled {
		msg := r.Message
		if msg == "" {
			msg = "settling"
		}
		return false, msg, nil
	}
	return r.Healthy, "", nil
}

// recordOrphaned sets CompositionOrphaned when parts leave what they made
// behind, because a delete timed out with onTimeout: orphan (reason
// DeleteTimedOut), their drift policy keeps it (OrphanedByPolicy) or their
// cluster is no longer there (ClusterGone); the
// condition stays until another orphaning replaces it.
func recordOrphaned(app *v1beta1.Application, res *composition.DeleteResult) {
	if res == nil || len(res.Orphaned) == 0 {
		return
	}
	reason := condition.ConditionReason("OrphanedByPolicy")
	for _, o := range res.Orphaned {
		switch {
		case o.ClusterGone:
			reason = "ClusterGone"
		case !o.ByPolicy && reason != "ClusterGone":
			reason = "DeleteTimedOut"
		}
	}
	app.Status.SetConditions(condition.Condition{
		Type: ConditionCompositionOrphaned, Status: corev1.ConditionTrue, Reason: reason,
		LastTransitionTime: metav1.Now(), Message: orphanedMessage(res.Orphaned),
	})
}

// ConditionCompositionOrphaned is set when what a composition made was left
// behind: its delete timed out and its definition asked to, its drift policy
// keeps what it made, or the cluster it was for is no longer there.
const ConditionCompositionOrphaned condition.ConditionType = "CompositionOrphaned"

// ConditionCompositionConflict is True while placements of a composition
// want one object outside the cluster changed differently: the one that
// recorded it first keeps it, the others are held.
const ConditionCompositionConflict condition.ConditionType = "CompositionConflict"

// recordConflicts sets CompositionConflict from this reconcile's runs: True
// naming each conflict, False once a condition set earlier no longer holds.
// Nothing is set when no composition ran.
func recordConflicts(app *v1beta1.Application, runs *compositionRuns) {
	if runs == nil || len(runs.results) == 0 {
		return
	}
	var msgs []string
	for _, r := range runs.results {
		for _, c := range r.Conflicts {
			msgs = append(msgs, c.Message())
		}
	}
	if len(msgs) == 0 {
		if prev := app.Status.GetCondition(ConditionCompositionConflict); prev.Status == corev1.ConditionTrue {
			app.Status.SetConditions(condition.Condition{Type: ConditionCompositionConflict, Status: corev1.ConditionFalse,
				Reason: "PlacementsAgree", LastTransitionTime: metav1.Now()})
		}
		return
	}
	sort.Strings(msgs)
	app.Status.SetConditions(condition.Condition{Type: ConditionCompositionConflict, Status: corev1.ConditionTrue,
		Reason: "PlacementsDisagree", LastTransitionTime: metav1.Now(), Message: strings.Join(msgs, "; ")})
}

// ConditionCompositionDrift is True while a composition's drift is reported
// and not corrected, because another writer kept changing it back.
const ConditionCompositionDrift condition.ConditionType = "CompositionDrift"

// recordDrift sets CompositionDrift from this reconcile's runs: True naming
// each part held, False once a condition set earlier no longer holds.
// Nothing is set when no composition ran.
func recordDrift(app *v1beta1.Application, runs *compositionRuns) {
	if runs == nil || len(runs.results) == 0 {
		return
	}
	var msgs []string
	for _, r := range runs.results {
		for _, d := range r.DriftHolds {
			msgs = append(msgs, d.Message())
		}
	}
	if len(msgs) == 0 {
		if prev := app.Status.GetCondition(ConditionCompositionDrift); prev.Status == corev1.ConditionTrue {
			app.Status.SetConditions(condition.Condition{Type: ConditionCompositionDrift, Status: corev1.ConditionFalse,
				Reason: "Correcting", LastTransitionTime: metav1.Now()})
		}
		return
	}
	sort.Strings(msgs)
	app.Status.SetConditions(condition.Condition{Type: ConditionCompositionDrift, Status: corev1.ConditionTrue,
		Reason: "CorrectionsExceeded", LastTransitionTime: metav1.Now(), Message: strings.Join(msgs, "; ")})
}

// driftPolicyFor is how comp's compositions treat drift.
var driftPolicyFor = composition.PolicyFor

// stampCompositionRevision records that this revision's deploy ran comp at
// cluster, so pruning can tell a placement the topology still names.
func (h *AppHandler) stampCompositionRevision(ctx context.Context, comp, cluster string) error {
	if h.currentAppRev == nil {
		return nil
	}
	store := h.resourceKeeper.Compositions()
	entry := store.Get(comp, cluster)
	if entry == nil || entry.AppRevision == h.currentAppRev.Name {
		return nil
	}
	entry.AppRevision = h.currentAppRev.Name
	return store.Save(ctx, entry)
}

// keepsComposition reports whether the Application still asks for e.
func (h *AppHandler) keepsComposition(e v1beta1.CompositionEntry) bool {
	current := ""
	if h.currentAppRev != nil {
		current = h.currentAppRev.Name
	}
	return operation.KeepsComposition(h.app, e, current)
}

// askForCompositions finds which of the compositions that are about to be
// deleted wait for an Operation first, as the garbage collection does for what
// the trackers record: nothing of a composition may go before its #delete.
func (r *Reconciler) askForCompositions(ctx context.Context, h *AppHandler) error {
	if !slices.ContainsFunc(h.resourceKeeper.Compositions().List(), func(e v1beta1.CompositionEntry) bool {
		return !resourcetracker.IsPart(e) && !h.keepsComposition(e)
	}) {
		return nil
	}
	options := r.gcOptions(ctx, h)
	if h.leavings == nil {
		return nil
	}
	_, _, err := h.resourceKeeper.GarbageCollect(ctx, append(options, resourcekeeper.OnlyAskGCOption{})...)
	return err
}

// pruneCompositions deletes the compositions this Application no longer
// asks for, all of them once it is being deleted, but for those that wait for
// an Operation, which askForCompositions has found. It runs once the current
// revision's workflow has finished, so a placement that revision's deploy did
// not run is one the topology no longer names, and is deleted too, as is what
// a component was before it was migrated to another composition. A delete
// that holds is named on its service; an orphaned part is reported.
func (h *AppHandler) pruneCompositions(ctx context.Context, all bool) (*composition.DeleteResult, error) {
	store := h.resourceKeeper.Compositions()
	if len(store.List()) == 0 && len(store.Retired()) == 0 {
		return &composition.DeleteResult{}, h.noPartsLeave()
	}
	wanted := map[string]bool{}
	for _, c := range h.app.Spec.Components {
		wanted[c.Name] = true
	}
	gone := map[string]bool{}
	keep := func(e v1beta1.CompositionEntry) bool {
		if !all && h.keepsComposition(e) {
			return true
		}
		gone[e.Path+"\x00"+e.Cluster] = true
		return h.leavings.hasComposition(e)
	}
	runs := h.compositions()
	engine := *runs.engine
	engine.Plain = &plainParts{h: h}
	if err := h.letGoOfComposed(ctx, &engine, keep); err != nil {
		return nil, err
	}
	ctx = velaconfig.WithConsumerNamespace(ctx, h.app.Namespace)
	res, err := engine.Prune(ctx, keep)
	if err != nil {
		return nil, err
	}
	was, err := engine.PruneRetired(ctx, h.leavings.hasComposition)
	if err != nil {
		return nil, err
	}
	dropped, err := engine.PruneDropped(ctx)
	if err != nil {
		return nil, err
	}
	res.Held, res.Orphaned = slices.Concat(res.Held, was.Held, dropped.Held), slices.Concat(res.Orphaned, was.Orphaned, dropped.Orphaned)
	if h.partRemovals != nil {
		if err := h.partRemovals.endStale(); err != nil {
			return nil, err
		}
		if err := h.sayPartsLeaving(); err != nil {
			return nil, err
		}
	}
	if err := h.pruneCompositionDefinitions(ctx); err != nil {
		return nil, err
	}
	for _, held := range res.Held {
		root := held.Path
		if i := strings.Index(root, "/"); i >= 0 {
			root = root[:i]
		}
		if !held.Waits {
			h.addServiceStatus(true, common.ApplicationComponentStatus{Name: root, Cluster: held.Cluster, Namespace: h.app.Namespace,
				Healthy: false, Message: held.Message()})
		}
		if runs.next == 0 || composition.DefaultRecheck < runs.next {
			runs.next = composition.DefaultRecheck
		}
	}
	if !all {
		h.mu.Lock()
		kept := make([]common.ApplicationComponentStatus, 0, len(h.services))
		for _, svc := range h.services {
			root := svc.Name
			if i := strings.Index(root, "/"); i >= 0 {
				root = root[:i]
			}
			if (wanted[root] && !gone[root+"\x00"+svc.Cluster]) || heldRoot(res.Held, root) {
				kept = append(kept, svc)
			}
		}
		h.services = kept
		h.mu.Unlock()
	}
	return res, nil
}

// letGoOfComposed lets go of the compositions that keep does not hold for, and
// that a migration leaves as they are.
func (h *AppHandler) letGoOfComposed(ctx context.Context, engine *composition.Engine, keep func(v1beta1.CompositionEntry) bool) error {
	var leftOver func(v1beta1.CompositionEntry) bool
	store := h.resourceKeeper.Compositions()
	for _, e := range append(store.List(), store.Retired()...) {
		if resourcetracker.IsPart(e) && !engine.Replaced(e) || (e.Retired == "" && keep(e)) || (e.Retired != "" && h.leavings.hasComposition(e)) {
			continue
		}
		if leftOver == nil {
			var err error
			if leftOver, err = h.keepsComposed(ctx); err != nil {
				return err
			}
		}
		if leftOver(e) {
			of := engine
			if e.Retired != "" {
				of = engine.OfRetired(e.Retired)
			}
			if err := of.LetGo(ctx, e.Path, e.Cluster, (&plainParts{h: h}).letGo); err != nil {
				return err
			}
		}
	}
	return nil
}

// leaveComposition deletes component from cluster, which it left, if it is a
// composition there and waits for no Operation. It says whether it is gone.
func (h *AppHandler) leaveComposition(ctx context.Context, component, cluster string) (bool, error) {
	store := h.resourceKeeper.Compositions()
	entry := store.Get(component, cluster)
	if entry == nil {
		return true, nil
	}
	if h.frees == nil || !h.frees(resourcetracker.CompositionResource(*entry)) {
		return false, nil
	}
	engine := *h.compositions().engine
	engine.Plain = &plainParts{h: h}
	res, err := engine.Delete(velaconfig.WithConsumerNamespace(ctx, h.app.Namespace), component, cluster)
	if err != nil {
		return false, err
	}
	recordOrphaned(h.app, res)
	if failed := failedDeletes(res.Held); len(failed) > 0 {
		return false, errors.New(failed[0].Message())
	}
	if len(res.Held) > 0 {
		return false, h.sayPartsLeaving()
	}
	return store.Get(component, cluster) == nil, nil
}

// partHeld reports which resources are of a part of a composition that is not
// to be kept from drifting: it or its component is being migrated, it was
// moved, is to go, or is of a type the component or the part had. One at the hub is, once that is so of every
// placement asking for it.
func (h *AppHandler) partHeld() func(v1beta1.ManagedResource) bool {
	store := h.resourceKeeper.Compositions()
	entries := store.List()
	done := h.app.Status.Workflow != nil && h.app.Status.Workflow.Finished
	type placement struct{ component, cluster string }
	kept, hubs := map[placement]bool{}, map[string][]v1beta1.CompositionAsk{}
	for _, e := range entries {
		if resourcetracker.IsPart(e) {
			if len(e.Asks) > 0 {
				hubs[e.Path] = e.Asks
			}
			continue
		}
		as := resourcetracker.CompositionResource(e)
		if !h.movedAway(as) && !h.migrations.has(as) && (!done || h.keepsComposition(e)) {
			kept[placement{e.Path, normaliseCluster(e.Cluster)}] = true
		}
	}
	held := map[string]bool{}
	for _, e := range entries {
		if !resourcetracker.IsPart(e) || len(e.Objects) == 0 {
			continue
		}
		stays := kept[placement{rootOf(e.Path), normaliseCluster(e.Cluster)}]
		if hub := resourcetracker.HubPart(entries, &e); hub != "" {
			stays = slices.ContainsFunc(hubs[hub], func(a v1beta1.CompositionAsk) bool {
				return kept[placement{rootOf(e.Path), normaliseCluster(a.Cluster)}]
			})
		}
		if stays && !inMove(entries, e) && !inLeaving(entries, e) {
			continue
		}
		for _, o := range e.Objects {
			held[(&v1beta1.ManagedResource{ClusterObjectReference: o}).ResourceKey()] = true
		}
	}
	current := map[string]bool{}
	for _, e := range entries {
		for _, o := range e.Objects {
			current[(&v1beta1.ManagedResource{ClusterObjectReference: o}).ResourceKey()] = true
		}
	}
	for _, e := range store.Retired() {
		for _, o := range e.Objects {
			if key := (&v1beta1.ManagedResource{ClusterObjectReference: o}).ResourceKey(); !current[key] {
				held[key] = true
			}
		}
	}
	return func(mr v1beta1.ManagedResource) bool { return held[mr.ResourceKey()] }
}

// abandonComposition drops what component has as a composition in cluster,
// which is no longer there, and reports what it made elsewhere. What ran at
// the hub for that cluster alone is deleted. It says whether it is gone.
func (h *AppHandler) abandonComposition(ctx context.Context, component, cluster string) (bool, error) {
	if h.resourceKeeper.Compositions().Get(component, cluster) == nil {
		return true, nil
	}
	engine := *h.compositions().engine
	engine.Plain = &plainParts{h: h}
	res, err := engine.Abandon(velaconfig.WithConsumerNamespace(ctx, h.app.Namespace), component, cluster)
	if err != nil {
		return false, err
	}
	recordOrphaned(h.app, res)
	if failed := failedDeletes(res.Held); len(failed) > 0 {
		return false, errors.New(failed[0].Message())
	}
	if len(res.Held) > 0 {
		return false, h.sayPartsLeaving()
	}
	return true, nil
}

// failedDeletes are those of held that do not only wait for an Operation.
func failedDeletes(held []composition.Held) []composition.Held {
	return slices.DeleteFunc(slices.Clone(held), func(h composition.Held) bool { return h.Waits })
}

// firstHeld is the one of held to report: one whose delete fails, before one that waits.
func firstHeld(held []composition.Held) composition.Held {
	if failed := failedDeletes(held); len(failed) > 0 {
		return failed[0]
	}
	return held[0]
}

func heldRoot(held []composition.Held, root string) bool {
	for _, h := range held {
		if h.Path == root || strings.HasPrefix(h.Path, root+"/") {
			return true
		}
	}
	return false
}

// orphanedMessage names what timed-out deletes left behind, for the
// CompositionOrphaned condition.
func orphanedMessage(orphaned []composition.Orphaned) string {
	msgs := make([]string, 0, len(orphaned))
	for _, o := range orphaned {
		msgs = append(msgs, o.Message())
	}
	sort.Strings(msgs)
	return strings.Join(msgs, "; ")
}

var errNotHonoured = errors.New("composition definitions are honoured only from vela-system")

// CompositionSettingsName names the Config, in vela-system,
// whose allowedNamespaces lists the further namespaces composition
// definitions are honoured from, and the ConfigTemplate it is made from.
const CompositionSettingsName = "composition-settings"

// compositionNamespaceAllowed is whether composition definitions in ns are
// honoured: vela-system always, any other namespace only when the
// composition-settings Config lists it.
func compositionNamespaceAllowed(ctx context.Context, cli client.Client, ns string) (bool, error) {
	if ns == oam.SystemDefinitionNamespace {
		return true, nil
	}
	props, err := compositionSettings(ctx, cli)
	if err != nil {
		return false, err
	}
	for _, allowed := range props.AllowedNamespaces {
		if allowed == ns {
			return true, nil
		}
	}
	return false, nil
}

// compositionSettingsProps is the composition-settings Config's properties.
type compositionSettingsProps struct {
	AllowedNamespaces []string `json:"allowedNamespaces"`
	Drift             struct {
		MaxCorrections int    `json:"maxCorrections"`
		Window         string `json:"window"`
	} `json:"drift"`
	RateLimits []struct {
		Host      string  `json:"host"`
		PerSecond float64 `json:"perSecond"`
		Burst     int     `json:"burst"`
	} `json:"rateLimits"`
}

// hostLimits are the rateLimits, by host.
func (p *compositionSettingsProps) hostLimits() (map[string]guardedhttp.HostLimit, error) {
	limits := map[string]guardedhttp.HostLimit{}
	for _, l := range p.RateLimits {
		host := strings.ToLower(l.Host)
		if _, twice := limits[host]; twice {
			return nil, fmt.Errorf("rateLimits names %s twice", host)
		}
		limits[host] = guardedhttp.HostLimit{PerSecond: l.PerSecond, Burst: max(l.Burst, 1)}
	}
	return limits, nil
}

// limitCompositionHosts holds compositions' calls to the rateLimits the
// composition-settings Config sets.
func limitCompositionHosts(ctx context.Context, cli client.Client) error {
	props, err := compositionSettings(ctx, cli)
	if err != nil {
		return err
	}
	limits, err := props.hostLimits()
	if err != nil {
		return fmt.Errorf("the Config %s/%s: %w", oam.SystemDefinitionNamespace, CompositionSettingsName, err)
	}
	guardedhttp.SetHostLimits(limits)
	return nil
}

// compositionSettings reads the composition-settings Config in vela-system,
// empty when there is none.
func compositionSettings(ctx context.Context, cli client.Client) (*compositionSettingsProps, error) {
	props := &compositionSettingsProps{}
	cfg := &configv1alpha1.Config{}
	// The Config is kept at the hub, whichever cluster the run is for.
	err := cli.Get(pkgmulticluster.WithCluster(ctx, pkgmulticluster.Local), client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: CompositionSettingsName}, cfg)
	if kerrors.IsNotFound(err) || meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err) {
		return props, nil
	}
	if err != nil {
		return nil, err
	}
	if cfg.Spec.Properties == nil {
		return props, nil
	}
	if err := json.Unmarshal(cfg.Spec.Properties.Raw, props); err != nil {
		return nil, fmt.Errorf("reading the Config %s/%s: %w", oam.SystemDefinitionNamespace, CompositionSettingsName, err)
	}
	return props, nil
}

// compositionDriftSettings is the composition-settings Config's drift
// block, the defaults every drift policy starts from; zero leaves the
// engine's.
func compositionDriftSettings(ctx context.Context, cli client.Client) (composition.DriftPolicy, error) {
	props, err := compositionSettings(ctx, cli)
	if err != nil {
		return composition.DriftPolicy{}, err
	}
	limit, window, err := composition.DriftLimits(props.Drift.MaxCorrections, props.Drift.Window)
	if err != nil {
		return composition.DriftPolicy{}, fmt.Errorf("the Config %s/%s: drift.%w", oam.SystemDefinitionNamespace, CompositionSettingsName, err)
	}
	return composition.DriftPolicy{MaxCorrections: limit, Window: window}, nil
}

// compositionDefinitions finds the ComponentDefinitions compositions name,
// as an Application's components are found: its own namespace first, then
// vela-system. A composition is honoured only from vela-system, or a
// namespace the composition-settings Config allows.
type compositionDefinitions struct {
	h     *AppHandler
	mu    sync.Mutex
	cache map[string]*composition.Definition
}

// Get is the definition typ names, refused where the composition ctx runs may not make a part from it.
func (d *compositionDefinitions) Get(ctx context.Context, typ string) (*composition.Definition, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	def, err := d.find(ctx, typ)
	if err != nil {
		return nil, err
	}
	return def, mayMake(ctx, d.h.Client, def)
}

func (d *compositionDefinitions) find(ctx context.Context, typ string) (*composition.Definition, error) {
	if def, ok := d.cache[typ]; ok {
		return def, nil
	}
	ctx = oamutil.SetNamespaceInCtx(ctx, d.h.app.Namespace)
	def, err := d.resolve(ctx, typ)
	if err != nil {
		return nil, err
	}
	if def.Composition {
		ok, err := compositionNamespaceAllowed(ctx, d.h.Client, def.Namespace)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("ComponentDefinition %s/%s: %w, or a namespace the Config %s/%s lists in allowedNamespaces",
				def.Namespace, def.Name, errNotHonoured, oam.SystemDefinitionNamespace, CompositionSettingsName)
		}
	}
	d.cache[typ] = def
	return def, nil
}

// resolve picks typ's definition as an Application component's is picked. An
// Application that auto-updates follows the definition as it is now. Any
// other keeps what its revision took: the ApplicationRevision's own copy for a
// type its components name, and for an inner part's type the copy the
// revision's first run read, so every placement of one revision runs the
// same definition. Each copy is kept on the root tracker, so #delete runs the
// one that made a part. With no tracker (a plan) it is the definition as it
// is now.
func (d *compositionDefinitions) resolve(ctx context.Context, typ string) (*composition.Definition, error) {
	store := d.keptStore()
	rev := d.h.currentAppRev
	if store == nil || rev == nil {
		return d.live(ctx, typ)
	}
	if oamutil.IsAutoUpdate(d.h.app.Annotations) {
		def, err := d.live(ctx, typ)
		if err != nil {
			return nil, err
		}
		return def, keepDefinition(ctx, store, def, "", "")
	}
	tmpl, err := appfile.LoadTemplateFromRevision(typ, types.TypeComponentDefinition, rev, d.h.Client.RESTMapper())
	if err == nil {
		def := compositionDefinitionOf(typ, tmpl)
		return def, keepDefinition(ctx, store, def, "", "")
	}
	if !appfile.IsNotFoundInAppRevision(err) {
		return nil, err
	}
	for _, c := range store.Definitions() {
		if c.AppRevision == rev.Name && slices.Contains(c.Types, typ) {
			return definitionFromCopy(c), nil
		}
	}
	def, err := d.live(ctx, typ)
	if err != nil {
		return nil, err
	}
	return def, keepDefinition(ctx, store, def, rev.Name, typ)
}

// live reads typ's definition as it is now.
func (d *compositionDefinitions) live(ctx context.Context, typ string) (*composition.Definition, error) {
	tmpl, err := appfile.LoadTemplate(ctx, d.h.Client, typ, types.TypeComponentDefinition, d.h.app.Annotations)
	if err != nil {
		return nil, err
	}
	return compositionDefinitionOf(typ, tmpl), nil
}

// Kept returns the copy of definition at revision the root tracker keeps.
func (d *compositionDefinitions) Kept(definition, revision string) *composition.Definition {
	store := d.keptStore()
	if store == nil {
		return nil
	}
	for _, c := range store.Definitions() {
		if c.Definition == definition && c.Revision == revision {
			return definitionFromCopy(c)
		}
	}
	return nil
}

func (d *compositionDefinitions) keptStore() resourcekeeper.CompositionDefinitionStore {
	if d.h.resourceKeeper == nil {
		return nil
	}
	store, _ := d.h.resourceKeeper.Compositions().(resourcekeeper.CompositionDefinitionStore)
	return store
}

var _ composition.KeptDefinitions = (*compositionDefinitions)(nil)

// compositionDefinitionOf is what the engine runs of typ's template. Its
// Revision is a hash of that, so the same definition read live or from a
// revision's copy is the same revision.
func compositionDefinitionOf(typ string, tmpl *appfile.Template) *composition.Definition {
	def := &composition.Definition{Name: typ, Template: tmpl.TemplateStr, HealthPolicy: tmpl.Health, CustomStatus: tmpl.CustomStatus}
	if cd := tmpl.ComponentDefinition; cd != nil {
		def.Name, def.Namespace = cd.Name, cd.Namespace
		def.Composition = cd.Spec.Type == v1beta1.ComponentTypeComposition
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%t\x00%s\x00%s\x00%s", def.Composition, def.Template, def.HealthPolicy, def.CustomStatus)))
	def.Revision = hex.EncodeToString(sum[:16])
	return def
}

func definitionFromCopy(c v1beta1.CompositionDefinition) *composition.Definition {
	ns, name, _ := strings.Cut(c.Definition, "/")
	return &composition.Definition{Name: name, Namespace: ns, Revision: c.Revision, Composition: c.Composition,
		Template: c.Template, HealthPolicy: c.HealthPolicy, CustomStatus: c.CustomStatus}
}

// keepDefinition keeps def on the root tracker, and when appRev is set,
// records that appRev took it for typ.
func keepDefinition(ctx context.Context, store resourcekeeper.CompositionDefinitionStore, def *composition.Definition, appRev, typ string) error {
	key := def.Namespace + "/" + def.Name
	c := v1beta1.CompositionDefinition{Definition: key, Revision: def.Revision, Composition: def.Composition,
		Template: def.Template, HealthPolicy: def.HealthPolicy, CustomStatus: def.CustomStatus}
	for _, have := range store.Definitions() {
		if have.Definition == key && have.Revision == def.Revision {
			c = have
		}
	}
	if appRev != "" {
		if c.AppRevision != appRev {
			c.AppRevision, c.Types = appRev, nil
		}
		if !slices.Contains(c.Types, typ) {
			c.Types = append(c.Types, typ)
		}
	}
	return store.SaveDefinition(ctx, &c)
}

// pruneCompositionDefinitions drops the copies no entry was made by and the
// current revision did not take.
func (h *AppHandler) pruneCompositionDefinitions(ctx context.Context) error {
	store, ok := h.resourceKeeper.Compositions().(resourcekeeper.CompositionDefinitionStore)
	if !ok {
		return nil
	}
	used := map[string]bool{}
	entries := h.resourceKeeper.Compositions()
	for _, e := range append(entries.List(), entries.Retired()...) {
		used[e.Definition+"@"+e.DefinitionRevision] = true
	}
	current := ""
	if h.currentAppRev != nil {
		current = h.currentAppRev.Name
	}
	return store.PruneDefinitions(ctx, func(c v1beta1.CompositionDefinition) bool {
		return used[c.Definition+"@"+c.Revision] || (current != "" && c.AppRevision == current)
	})
}

// plainParts renders a composition's plain inner parts as the deploy step
// renders a component, and dispatches them into the root tracker so no
// revision's garbage collection drops them while the composition stays
// settled.
type plainParts struct {
	h         *AppHandler
	appParser *appfile.Parser
	af        *appfile.Appfile
}

// partComponent is the part as an Application component: its name is its
// path with "/" as "-", so what it renders has a valid name.
func partComponent(c composition.PlainComponent) (common.ApplicationComponent, error) {
	raw, err := json.Marshal(c.Properties)
	if err != nil {
		return common.ApplicationComponent{}, err
	}
	return common.ApplicationComponent{Name: operation.ComponentName(c.Path), Type: c.Type,
		Properties: &runtime.RawExtension{Raw: raw}}, nil
}

func (p *plainParts) render(ctx context.Context, c composition.PlainComponent) (*appfile.Component, []*unstructured.Unstructured, context.Context, error) {
	if p.appParser == nil || p.af == nil {
		return nil, nil, nil, errors.New("plain parts render only during a deploy")
	}
	comp, err := partComponent(c)
	if err != nil {
		return nil, nil, nil, err
	}
	ctx = multicluster.ContextWithClusterName(p.h.withRenderScope(ctx, p.af), c.Placement.Cluster)
	ctx = contextWithComponentNamespace(ctx, c.Placement.Namespace)
	wl, manifest, err := p.h.prepareWorkloadAndManifests(ctx, p.appParser, comp, nil, p.af)
	if err != nil {
		return nil, nil, nil, err
	}
	// The health check reads through wl's own context, which carries the part's cluster only from here.
	p.h.renderAsRequester(ctx, wl)
	workload, traits, err := renderComponentsAndTraits(manifest, p.h.currentAppRev, c.Placement.Cluster, c.Placement.Namespace)
	if err != nil {
		return nil, nil, nil, err
	}
	checkSkipApplyWorkload(wl)
	objs := traits
	if !wl.SkipApplyWorkload {
		objs = append([]*unstructured.Unstructured{workload}, traits...)
	}
	return wl, multicluster.ResourcesWithClusterName(c.Placement.Cluster, objs...), ctx, nil
}

// health judges the part as a component is judged, then names its service
// <component>/<inner> rather than by the rendered name.
func (p *plainParts) health(ctx context.Context, wl *appfile.Component, c composition.PlainComponent) (*composition.PlainResult, error) {
	status, output, outputs, healthy, err := p.h.collectHealthStatus(ctx, wl, c.Placement.Namespace, false)
	p.h.mu.Lock()
	kept := make([]common.ApplicationComponentStatus, 0, len(p.h.services))
	for _, svc := range p.h.services {
		if svc.Name == wl.Name && svc.Cluster == c.Placement.Cluster {
			continue
		}
		kept = append(kept, svc)
	}
	p.h.services = kept
	p.h.mu.Unlock()
	if err != nil {
		return nil, err
	}
	res := &composition.PlainResult{Healthy: healthy, Message: status.Message}
	if err := partOutputs(c, output, outputs, res); err != nil {
		return nil, err
	}
	return res, nil
}

// partOutputs looks the outputs c names up in its live objects, as the deploy
// step does for an Application component's outputs. One not there yet leaves
// the part waiting.
func partOutputs(c composition.PlainComponent, output *unstructured.Unstructured, outputs []*unstructured.Unstructured, res *composition.PlainResult) error {
	if len(c.Outputs) == 0 {
		return nil
	}
	cc := cuecontext.New()
	view, err := deployprovider.OutputView(output, outputs, func(s string) cue.Value { return cc.CompileString(s) })
	if err != nil {
		return err
	}
	res.Outputs = map[string]any{}
	for _, o := range c.Outputs {
		v, err := deployprovider.LookupOutput(view, o.ValueFrom)
		var notFound workflowerrors.LookUpNotFoundErr
		if errors.As(err, &notFound) {
			res.Waiting = fmt.Sprintf("output %s is not there yet", o.Name)
			continue
		}
		if err != nil {
			return err
		}
		var value any
		if err := v.Decode(&value); err != nil {
			return errors.Wrapf(err, "output %s", o.Name)
		}
		res.Outputs[o.Name] = value
	}
	return nil
}

func (p *plainParts) Apply(ctx context.Context, c composition.PlainComponent) (*composition.PlainResult, error) {
	wl, objs, rctx, err := p.render(ctx, c)
	if err != nil {
		return nil, err
	}
	if err := p.h.resourceKeeper.Dispatch(rctx, objs, nil, resourcekeeper.UseRootOption{}); err != nil {
		return nil, p.h.keepRecordRefusal(err)
	}
	res, err := p.health(rctx, wl, c)
	if err != nil {
		return nil, err
	}
	for _, o := range objs {
		res.Objects = append(res.Objects, common.ClusterObjectReference{Cluster: c.Placement.Cluster,
			ObjectReference: corev1.ObjectReference{APIVersion: o.GetAPIVersion(), Kind: o.GetKind(), Namespace: o.GetNamespace(), Name: o.GetName()}})
	}
	return res, nil
}

func (p *plainParts) Check(ctx context.Context, c composition.PlainComponent, _ []common.ClusterObjectReference) (*composition.PlainResult, error) {
	wl, _, rctx, err := p.render(ctx, c)
	if err != nil {
		return nil, err
	}
	return p.health(rctx, wl, c)
}

func (p *plainParts) Delete(ctx context.Context, objects []common.ClusterObjectReference) error {
	return p.remove(ctx, objects)
}

// letGo leaves what plain parts dispatched where it is, as nobody's.
func (p *plainParts) letGo(ctx context.Context, objects []common.ClusterObjectReference) error {
	return p.remove(ctx, objects, resourcekeeper.SkipGCOption{})
}

func (p *plainParts) remove(ctx context.Context, objects []common.ClusterObjectReference, options ...resourcekeeper.DeleteOption) error {
	manifests := make([]*unstructured.Unstructured, 0, len(objects))
	for _, o := range objects {
		u := &unstructured.Unstructured{}
		u.SetAPIVersion(o.APIVersion)
		u.SetKind(o.Kind)
		u.SetNamespace(o.Namespace)
		u.SetName(o.Name)
		oam.SetCluster(u, o.Cluster)
		manifests = append(manifests, u)
	}
	return p.h.resourceKeeper.Delete(ctx, manifests, append(options, resourcekeeper.UseRootOption{})...)
}
