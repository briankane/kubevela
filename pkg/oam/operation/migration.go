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

// Package operation holds logic shared between the Operation controller
// (pkg/controller/core.oam.dev/v2alpha1/operation) and the `vela operation`
// CLI (references/cli/operation.go), so the two don't each carry their own
// copy of the same matching rule.
package operation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

// MigrateStepType is the step of a migration that applies the component as its new type renders it.
const MigrateStepType = "migrate-component"

const writtenOut = "it is a component type without a version: gcp-storage/v1/bucket for a crate's, or a name such as webservice"

// isType reports whether typ is a component type written out, with no version.
func isType(typ string) bool {
	if typ == "" || strings.ContainsAny(typ, `@*?[]\`) {
		return false
	}
	_, _, _, ok := naming.ParseReference(typ)
	return ok || !strings.Contains(typ, "/")
}

// checkFrom is what is wrong with from as a type, or as one with a pattern for its line.
func checkFrom(from string) error {
	if isType(from) {
		return nil
	}
	parts := strings.Split(from, "/")
	if len(parts) != 3 || !strings.ContainsAny(parts[1], "*?[") || strings.Contains(parts[1], `\`) || !isType(parts[0]) || !isType(parts[2]) {
		return errors.New(writtenOut + "; only the line may be a pattern, as in aws-storage/v[1-2]/bucket")
	}
	if len(linesOf(parts[1])) == 0 {
		return fmt.Errorf("%s matches no line, which is written as v1, v1beta1 or v1alpha1", parts[1])
	}
	return nil
}

// linesOf are the lines pattern matches, of those a crate is at all likely to have.
func linesOf(pattern string) []string {
	var out []string
	add := func(line string) {
		if ok, err := path.Match(pattern, line); ok && err == nil {
			out = append(out, line)
		}
	}
	for major := 1; major <= 20; major++ {
		line := fmt.Sprintf("v%d", major)
		add(line)
		for n := 1; n <= 10; n++ {
			add(fmt.Sprintf("%salpha%d", line, n))
			add(fmt.Sprintf("%sbeta%d", line, n))
		}
	}
	return out
}

// comesFrom reports whether a component of type typ is one that from names, and whether from writes it out.
func comesFrom(from, typ string) (matches, exact bool) {
	if SameType(from, typ) {
		return true, true
	}
	if isType(from) {
		return false, false
	}
	name, _, _ := strings.Cut(typ, "@")
	ok, err := path.Match(from, name)
	return ok && err == nil, false
}

// checkMigration is what is wrong with tmpl, whose hook is a migration, as one.
func checkMigration(tmpl *v2alpha1.OperationTemplate) field.ErrorList {
	attach := field.NewPath("spec", "attach")
	at, m := attach.Child("hook", "migrate"), tmpl.Spec.Attach.Migration()
	var errs field.ErrorList
	if err := checkFrom(m.From); err != nil {
		errs = append(errs, field.Invalid(at.Child("from"), m.From, err.Error()))
	}
	if !isType(m.To) {
		errs = append(errs, field.Invalid(at.Child("to"), m.To, writtenOut))
	}
	if m.From == m.To {
		errs = append(errs, field.Invalid(at.Child("to"), m.To, "it is the type the component has already"))
	}
	switch m.Leftovers {
	case v2alpha1.OperationLeftoversDelete, v2alpha1.OperationLeftoversKeep:
	default:
		errs = append(errs, field.NotSupported(at.Child("leftovers"), m.Leftovers, []v2alpha1.OperationLeftovers{v2alpha1.OperationLeftoversDelete, v2alpha1.OperationLeftoversKeep}))
	}
	if Scope(&tmpl.Spec.Attach) != v2alpha1.OperationAttachScopeComponent {
		errs = append(errs, field.Forbidden(at, "it is for scope Component"))
	}
	if len(tmpl.Spec.Attach.AllowedComponentTypes) > 0 {
		errs = append(errs, field.Forbidden(attach.Child("allowedComponentTypes"), "attach.hook.migrate names the definition itself"))
	}
	return errs
}

// FindMigration is the template that takes a component from type from to type to, or nil. One that writes from out goes
// before one with a pattern.
func FindMigration(ctx context.Context, cli client.Reader, from, to string) (*v2alpha1.OperationTemplate, error) {
	all, err := Migrations(ctx, cli)
	if err != nil {
		return nil, err
	}
	return PickMigration(all, from, to)
}

// PickMigration is FindMigration among all, which are migrations.
func PickMigration(all []*v2alpha1.OperationTemplate, from, to string) (*v2alpha1.OperationTemplate, error) {
	var exact, matching []*v2alpha1.OperationTemplate
	for _, t := range all {
		m := t.Spec.Attach.Migration()
		if !SameType(m.To, to) {
			continue
		}
		switch ok, written := comesFrom(m.From, from); {
		case written:
			exact = append(exact, t)
		case ok:
			matching = append(matching, t)
		}
	}
	found := exact
	if len(found) == 0 {
		found = matching
	}
	if len(found) > 1 {
		names := make([]string, 0, len(found))
		for _, t := range found {
			names = append(names, t.Name)
		}
		return nil, fmt.Errorf("more than one OperationTemplate in %s migrates %s to %s: %s", oam.SystemDefinitionNamespace, from, to, strings.Join(names, ", "))
	}
	if len(found) == 0 {
		return nil, nil
	}
	return found[0], nil
}

// MigratesAlso is the name of another template that tmpl could not be told from for some change, or "". One that writes
// from out can be told from one with a pattern.
func MigratesAlso(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	m := tmpl.Spec.Attach.Migration()
	if m == nil {
		return "", nil
	}
	all, err := Migrations(ctx, cli)
	if err != nil {
		return "", err
	}
	for _, t := range all {
		other := t.Spec.Attach.Migration()
		if t.Name != tmpl.Name && other.To == m.To && overlap(m.From, other.From) {
			return t.Name, nil
		}
	}
	return "", nil
}

// overlap reports whether two templates' from are the same type, or patterns with a line in common.
func overlap(a, b string) bool {
	if a == b {
		return true
	}
	if isType(a) || isType(b) {
		return false
	}
	x, y := strings.Split(a, "/"), strings.Split(b, "/")
	if len(x) != 3 || len(y) != 3 || x[0] != y[0] || x[2] != y[2] {
		return false
	}
	theirs := linesOf(y[1])
	return slices.ContainsFunc(linesOf(x[1]), func(line string) bool { return slices.Contains(theirs, line) })
}

// Migrations are the templates in vela-system that migrate a component.
func Migrations(ctx context.Context, cli client.Reader) ([]*v2alpha1.OperationTemplate, error) {
	list := &v2alpha1.OperationTemplateList{}
	if err := cli.List(ctx, list, client.InNamespace(oam.SystemDefinitionNamespace)); err != nil {
		return nil, fmt.Errorf("list OperationTemplates in %s: %w", oam.SystemDefinitionNamespace, err)
	}
	var out []*v2alpha1.OperationTemplate
	for i := range list.Items {
		if list.Items[i].Spec.Attach.Migration() != nil {
			out = append(out, &list.Items[i])
		}
	}
	return out, nil
}

// Migrates reports whether tmpl is for move.
func Migrates(tmpl *v2alpha1.OperationTemplate, move *v2alpha1.OperationMove) bool {
	m := tmpl.Spec.Attach.Migration()
	if m == nil || !SameType(m.To, move.To) {
		return false
	}
	ok, _ := comesFrom(m.From, move.From)
	return ok
}

// MigrationName is the name of the Operation that migrates app's component through move in cluster. Another rollout of
// the same revision, which finished at another time, gives another name.
func MigrationName(app *v1beta1.Application, component, cluster string, move *v2alpha1.OperationMove, finished metav1.Time) string {
	at := ""
	if !finished.IsZero() {
		at = finished.UTC().Format(time.RFC3339)
	}
	return shorten(notInAName.ReplaceAllString(strings.ToLower(app.Name+"-"+component), "-"),
		strings.Join([]string{string(app.UID), component, cluster, move.Revision, at, move.To}, "/"))
}

// TypeChangedBy is who last changed the type of component in app, or "" where nobody is on record.
func TypeChangedBy(app *v1beta1.Application, component string) string {
	return changes(app, oam.AnnotationComponentTypeChangedBy)[component]
}

// ChangedBy is who last changed component in app in any way, or "" where nobody is on record.
func ChangedBy(app *v1beta1.Application, component string) string {
	return changes(app, oam.AnnotationComponentChangedBy)[component]
}

func changes(app *v1beta1.Application, annotation string) map[string]string {
	by := map[string]string{}
	if err := json.Unmarshal([]byte(app.Annotations[annotation]), &by); err != nil {
		return nil
	}
	return by
}

// RecordTypeChanges has app, which who updates from was, say who last changed the type of each component: who, for those
// whose type differs or that were not there, and whoever was already on record for the others. Whatever app says of it
// itself counts for nothing. It reports whether it changed app.
func RecordTypeChanges(was, app *v1beta1.Application, who string) bool {
	return recordChanges(was, app, who, oam.AnnotationComponentTypeChangedBy, func(a, b common.ApplicationComponent) bool {
		typ, _, _ := strings.Cut(a.Type, "@")
		return SameType(typ, b.Type)
	})
}

// RecordChanges is RecordTypeChanges for any change of a component.
func RecordChanges(was, app *v1beta1.Application, who string) bool {
	return recordChanges(was, app, who, oam.AnnotationComponentChangedBy, SameComponent)
}

// SameComponent reports whether a and b say the same of a component, however its properties are written.
func SameComponent(a, b common.ApplicationComponent) bool {
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	var of, is any
	return errX == nil && errY == nil && json.Unmarshal(x, &of) == nil && json.Unmarshal(y, &is) == nil && equality.Semantic.DeepEqual(of, is)
}

func recordChanges(was, app *v1beta1.Application, who, annotation string, same func(a, b common.ApplicationComponent) bool) bool {
	had := map[string]common.ApplicationComponent{}
	for _, c := range was.Spec.Components {
		had[c.Name] = c
	}
	on, by := changes(was, annotation), map[string]string{}
	for _, c := range app.Spec.Components {
		if old, there := had[c.Name]; !there || !same(old, c) {
			by[c.Name] = who
		} else if on[c.Name] != "" {
			by[c.Name] = on[c.Name]
		}
	}
	is, has := app.Annotations[annotation]
	if len(by) == 0 {
		delete(app.Annotations, annotation)
		return has
	}
	record, err := json.Marshal(by)
	if err != nil || has && is == string(record) {
		return false
	}
	metav1.SetMetaDataAnnotation(&app.ObjectMeta, annotation, string(record))
	return true
}

// NewMigration is the Operation, called name, that migrates app's component, or the part of it that move names, in cluster
// through move with tmpl.
func NewMigration(app *v1beta1.Application, name, component, cluster string, move v2alpha1.OperationMove, tmpl *v2alpha1.OperationTemplate) *v2alpha1.Operation {
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: app.Namespace, Name: name,
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(app, v1beta1.ApplicationKindVersionKind)}},
		Spec: v2alpha1.OperationSpec{
			Template:  TemplateReference(tmpl),
			Target:    &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: app.Name, Name: component},
			Clusters:  []string{cluster},
			Migration: &move,
			// It is on record for as long as the Application is: that it Succeeded is why it does not run again.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

// stepsOfType are the steps of op in ws of type typ that have begun. One that waits for approval has not, though the engine has
// it as running.
func stepsOfType(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, typ string) []workflowv1alpha1.StepStatus {
	var out []workflowv1alpha1.StepStatus
	for i := range ws.Steps {
		if awaitsApproval(op, ws.Cluster, ws.Steps[i].Name) {
			continue
		}
		for _, s := range append([]workflowv1alpha1.StepStatus{ws.Steps[i].StepStatus}, ws.Steps[i].SubStepsStatus...) {
			if s.Type == typ {
				out = append(out, s)
			}
		}
	}
	return out
}

// awaitsApproval reports whether step waits in cluster for somebody to approve it.
func awaitsApproval(op *v2alpha1.Operation, cluster, step string) bool {
	return op.Status.Approval != nil && slices.Contains(op.Status.Approval.WaitingFor, v2alpha1.OperationStepRef{Cluster: cluster, Step: step})
}

// Migrating is the ID of the run of op's migrate-component step that waits for the component to be applied, or "".
func Migrating(op *v2alpha1.Operation) string {
	return waitingStep(op, MigrateStepType)
}

// waitingStep is the ID of the run of op's step of type typ that waits for KubeVela, or "".
func waitingStep(op *v2alpha1.Operation, typ string) string {
	if op.IsTerminal() {
		return ""
	}
	for i := range op.Status.Workflows {
		for _, s := range stepsOfType(op, &op.Status.Workflows[i], typ) {
			if s.Phase == workflowv1alpha1.WorkflowStepPhaseRunning {
				return s.ID
			}
		}
	}
	return ""
}

// Migrated reports whether op's workflow is past its migrate-component step, so that the component is of its new type. A
// restart from before the step takes it back.
func Migrated(op *v2alpha1.Operation) bool {
	return slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool {
		return slices.ContainsFunc(stepsOfType(op, &ws, MigrateStepType), func(s workflowv1alpha1.StepStatus) bool {
			return s.Phase == workflowv1alpha1.WorkflowStepPhaseSucceeded
		})
	})
}

// MigrationOf reports whether op is a migration that app's rollout started.
func MigrationOf(op *v2alpha1.Operation, app *v1beta1.Application) bool {
	return op.Spec.Migration != nil && op.Spec.Target != nil && op.Spec.Target.ApplicationName() == app.Name && metav1.IsControlledBy(op, app)
}

// Migrant is what op, a migration, migrates: a component, or the path of a part of one.
func Migrant(op *v2alpha1.Operation) string {
	if part := op.Spec.Migration.Part; part != "" {
		return part
	}
	return op.Spec.Target.Name
}

// PartOf is the entry of the part that op removes, or that it migrates, as the type it has now or, where was is set, as the one it
// is migrated from. It is nil where there is none, or where op is not what the part waits for.
func PartOf(ctx context.Context, cli client.Client, app *v1beta1.Application, op *v2alpha1.Operation, was bool) (*v1beta1.CompositionEntry, error) {
	trackers, err := appkeeper.NewAppResourceTracker(app).LoadTrackers(ctx, cli)
	if err != nil {
		return nil, fmt.Errorf("find what Application %s has recorded of its parts: %w", app.Name, err)
	}
	if trackers.Root == nil || len(op.Spec.Clusters) != 1 {
		return nil, nil
	}
	if PartLeaving(op) != "" {
		i := slices.IndexFunc(trackers.Root.Spec.Compositions, func(e v1beta1.CompositionEntry) bool {
			return e.Path == PartLeaving(op) && e.Leaving != nil && e.Leaving.Operation == op.Name
		})
		if i < 0 {
			return nil, nil
		}
		return &trackers.Root.Spec.Compositions[i], nil
	}
	find := func(retired string) *v1beta1.CompositionEntry {
		key := &v1beta1.CompositionEntry{Path: op.Spec.Migration.Part, Cluster: op.Spec.Clusters[0], Retired: retired}
		for i := range trackers.Root.Spec.Compositions {
			if e := &trackers.Root.Spec.Compositions[i]; resourcetracker.SameEntry(e, key) {
				return e
			}
		}
		return nil
	}
	now := find("")
	if now == nil || now.Migrating == nil || now.Migrating.Operation != op.Name {
		return nil, nil
	}
	if was && !SameType(now.Type, op.Spec.Migration.From) {
		return find(op.Spec.Migration.From), nil
	}
	return now, nil
}

// Abandoned is why op is no longer wanted: the revision app rolls out does not give the component the type op migrates it to, or
// has the component that op removes where it was. It is "" for one that is still wanted, and for one that is for neither.
func Abandoned(ctx context.Context, cli client.Client, op *v2alpha1.Operation, app *v1beta1.Application) (string, error) {
	if op.Spec.Migration == nil && !IsLeaving(op) || app.Status.LatestRevision == nil || IsLeaving(op) && app.DeletionTimestamp != nil {
		return "", nil
	}
	if m := op.Spec.Migration; m != nil && m.Part != "" {
		if e, err := PartOf(ctx, cli, app, op, false); err != nil || e != nil {
			return "", err
		}
		return fmt.Sprintf("%s is no longer to be migrated to %s", m.Part, m.To), nil
	}
	if part := PartLeaving(op); part != "" {
		if e, err := PartOf(ctx, cli, app, op, false); err != nil || e != nil || RemovalLetGo(op) || ReachedRemoval(op) {
			return "", err
		}
		return part + " is no longer to be removed", nil
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: app.Status.LatestRevision.Name}, rev); err != nil {
		return "", fmt.Errorf("get the ApplicationRevision that is rolled out: %w", err)
	}
	if err := rev.Spec.DecodeError(); err != nil {
		return "", fmt.Errorf("read ApplicationRevision %s: %w", rev.Name, err)
	}
	if IsLeaving(op) {
		return stays(ctx, cli, op, app, rev)
	}
	name, to, is := op.Spec.Target.Name, op.Spec.Migration.To, "has no such component"
	for _, c := range rev.Spec.Application.Spec.Components {
		if c.Name == name && SameType(to, c.Type) {
			return "", nil
		}
		if c.Name == name {
			is = "has it as " + c.Type
		}
	}
	return fmt.Sprintf("%s is no longer to be migrated to %s: Application %s %s", name, to, app.Name, is), nil
}
