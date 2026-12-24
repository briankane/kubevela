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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/oam"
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

// CheckMigration is what is wrong with tmpl as a migration, or with a migrate-component step in one that is not.
func CheckMigration(tmpl *v2alpha1.OperationTemplate) field.ErrorList {
	spec := field.NewPath("spec")
	at, steps := spec.Child("attach", "hook", "migrate"), spec.Child("workflow", "steps")
	var migrates []*field.Path
	for i, s := range tmpl.Spec.Workflow.Steps {
		if s.Type == MigrateStepType {
			migrates = append(migrates, steps.Index(i))
		}
		for j, sub := range s.SubSteps {
			if sub.Type == MigrateStepType {
				migrates = append(migrates, steps.Index(i).Child("subSteps").Index(j))
			}
		}
	}
	m := tmpl.Spec.Attach.Migration()
	if m == nil {
		var errs field.ErrorList
		for _, p := range migrates {
			errs = append(errs, field.Forbidden(p.Child("type"), MigrateStepType+" is for a template with attach.hook.migrate"))
		}
		return errs
	}
	var errs field.ErrorList
	if tmpl.Namespace != oam.SystemDefinitionNamespace {
		errs = append(errs, field.Forbidden(at, "a migration is the platform's: it is found in "+oam.SystemDefinitionNamespace+" only"))
	}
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
	if tmpl.Spec.Attach.Hook.OnTimeout == v2alpha1.OperationOnTimeoutContinue && tmpl.Spec.Approval != nil {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "onTimeout"), "whoever waits long enough would go on without the approval the template asks for"))
	}
	if Scope(&tmpl.Spec.Attach) != v2alpha1.OperationAttachScopeComponent {
		errs = append(errs, field.Forbidden(at, "it is for scope Component"))
	}
	if len(tmpl.Spec.Attach.AllowedComponentTypes) > 0 {
		errs = append(errs, field.Forbidden(spec.Child("attach", "allowedComponentTypes"), "attach.hook.migrate names the definition itself"))
	}
	if tmpl.Spec.Attach.ClusterSelector != nil {
		errs = append(errs, field.Forbidden(spec.Child("attach", "clusterSelector"), "a migration runs in every cluster the component is in"))
	}
	if r := tmpl.Spec.RunAs; r != nil && r.Mode == v2alpha1.OperationRunAsInvoker {
		errs = append(errs, field.Forbidden(spec.Child("runAs", "mode"), "nobody invokes a migration"))
	}
	if _, err := ResolveParameters(tmpl.Spec.Parameters, nil); err != nil {
		errs = append(errs, field.Forbidden(spec.Child("parameters"), "nobody gives a migration its parameters, so each needs a default: "+err.Error()))
	}
	switch len(migrates) {
	case 0:
		errs = append(errs, field.Required(steps, "a migration needs a "+MigrateStepType+" step, or the component would never move"))
	case 1:
	default:
		errs = append(errs, field.Forbidden(migrates[1], "a component moves once: there is a "+MigrateStepType+" step already"))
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
	return typeChanges(app)[component]
}

func typeChanges(app *v1beta1.Application) map[string]string {
	by := map[string]string{}
	if err := json.Unmarshal([]byte(app.Annotations[oam.AnnotationComponentTypeChangedBy]), &by); err != nil {
		return nil
	}
	return by
}

// RecordTypeChanges has app, which who updates from was, say who last changed the type of each component: who, for those
// whose type differs or that were not there, and whoever was already on record for the others. Whatever app says of it
// itself counts for nothing. It reports whether it changed app.
func RecordTypeChanges(was, app *v1beta1.Application, who string) bool {
	types := map[string]string{}
	for _, c := range was.Spec.Components {
		types[c.Name], _, _ = strings.Cut(c.Type, "@")
	}
	on, by := typeChanges(was), map[string]string{}
	for _, c := range app.Spec.Components {
		if typ, there := types[c.Name]; !there || !SameType(typ, c.Type) {
			by[c.Name] = who
		} else if on[c.Name] != "" {
			by[c.Name] = on[c.Name]
		}
	}
	is, has := app.Annotations[oam.AnnotationComponentTypeChangedBy]
	if len(by) == 0 {
		delete(app.Annotations, oam.AnnotationComponentTypeChangedBy)
		return has
	}
	record, err := json.Marshal(by)
	if err != nil || has && is == string(record) {
		return false
	}
	metav1.SetMetaDataAnnotation(&app.ObjectMeta, oam.AnnotationComponentTypeChangedBy, string(record))
	return true
}

// NewMigration is the Operation, called name, that migrates app's component in cluster through move with tmpl.
func NewMigration(app *v1beta1.Application, name, component, cluster string, move v2alpha1.OperationMove, tmpl *v2alpha1.OperationTemplate) *v2alpha1.Operation {
	move.ChangedBy = TypeChangedBy(app, component)
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: app.Namespace, Name: name,
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(app, v1beta1.ApplicationKindVersionKind)}},
		Spec: v2alpha1.OperationSpec{
			Template:  tmpl.Name,
			Target:    &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: app.Name, Name: component},
			Clusters:  []string{cluster},
			Migration: &move,
			// It is on record for as long as the Application is: that it Succeeded is why it does not run again.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

// stepsThatMigrate are the migrate-component steps of ws that have begun.
func stepsThatMigrate(ws *v2alpha1.OperationWorkflowStatus) []workflowv1alpha1.StepStatus {
	var out []workflowv1alpha1.StepStatus
	for i := range ws.Steps {
		for _, s := range append([]workflowv1alpha1.StepStatus{ws.Steps[i].StepStatus}, ws.Steps[i].SubStepsStatus...) {
			if s.Type == MigrateStepType {
				out = append(out, s)
			}
		}
	}
	return out
}

// Migrating is the ID of the run of op's migrate-component step that waits for the component to be applied, or "".
func Migrating(op *v2alpha1.Operation) string {
	if op.IsTerminal() {
		return ""
	}
	for i := range op.Status.Workflows {
		for _, s := range stepsThatMigrate(&op.Status.Workflows[i]) {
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
		return slices.ContainsFunc(stepsThatMigrate(&ws), func(s workflowv1alpha1.StepStatus) bool {
			return s.Phase == workflowv1alpha1.WorkflowStepPhaseSucceeded
		})
	})
}

// MigrationOf reports whether op is a migration that app's rollout started.
func MigrationOf(op *v2alpha1.Operation, app *v1beta1.Application) bool {
	return op.Spec.Migration != nil && op.Spec.Target != nil && op.Spec.Target.ApplicationName() == app.Name && metav1.IsControlledBy(op, app)
}

// Abandoned is why op no longer migrates a component of app: the revision app rolls out does not give it the type op
// migrates it to. It is "" for one that is still wanted, and for an Operation that migrates nothing.
func Abandoned(ctx context.Context, cli client.Reader, op *v2alpha1.Operation, app *v1beta1.Application) (string, error) {
	if op.Spec.Migration == nil || app.Status.LatestRevision == nil {
		return "", nil
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: app.Status.LatestRevision.Name}, rev); err != nil {
		return "", fmt.Errorf("get the ApplicationRevision that is rolled out: %w", err)
	}
	if err := rev.Spec.DecodeError(); err != nil {
		return "", fmt.Errorf("read ApplicationRevision %s: %w", rev.Name, err)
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
