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
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// UpgradeStepType is the step of an addon's upgrade in which the new version is rolled out.
const UpgradeStepType = "upgrade-addon"

// checkUpgrade is what is wrong with tmpl as the hook of an addon's upgrade.
func checkUpgrade(tmpl *v2alpha1.OperationTemplate, up *v2alpha1.OperationUpgrade) field.ErrorList {
	spec := field.NewPath("spec")
	at := spec.Child("attach", "hook", "upgrade")
	var errs field.ErrorList
	if Scope(&tmpl.Spec.Attach) != v2alpha1.OperationAttachScopeAddon {
		errs = append(errs, field.Forbidden(spec.Child("attach", "scope"), "attach.hook.upgrade is for scope Addon"))
	}
	if up.Addon == "" {
		errs = append(errs, field.Required(at.Child("addon"), "say which addon's upgrade it is"))
	}
	for name, constraint := range map[string]string{"from": up.From, "to": up.To} {
		if _, err := versionsOf(constraint); err != nil {
			errs = append(errs, field.Invalid(at.Child(name), constraint, err.Error()))
		}
	}
	if r := tmpl.Spec.RunAs; r == nil || r.ServiceAccountName == "" {
		errs = append(errs, field.Required(spec.Child("runAs", "serviceAccountName"), "an addon's upgrade runs in no project, so it has none to run as"))
	}
	return errs
}

// versionsOf is constraint as something to check versions with. An empty one allows any, and each takes a pre-release for
// what comes before its release.
func versionsOf(constraint string) (*semver.Constraints, error) {
	if constraint == "" {
		constraint = "*"
	}
	c, err := semver.NewConstraint(constraint)
	if err != nil {
		return nil, fmt.Errorf("not a constraint on versions such as \">=1.4.0, <2.0.0\": %w", err)
	}
	c.IncludePrerelease = true
	return c, nil
}

// Upgrades reports whether a template with attach is for the upgrade of addon from one version to another. One to an earlier
// version is no upgrade.
func Upgrades(attach *v2alpha1.OperationAttach, addon, from, to string) (bool, error) {
	up := attach.Upgrade()
	if up == nil || up.Addon != addon || from == to {
		return false, nil
	}
	was, err := semver.NewVersion(from)
	if err != nil {
		return false, fmt.Errorf("addon %s has version %q, which cannot be compared: %w", addon, from, err)
	}
	is, err := semver.NewVersion(to)
	if err != nil {
		return false, fmt.Errorf("addon %s moves to version %q, which cannot be compared: %w", addon, to, err)
	}
	if !was.LessThan(is) {
		return false, nil
	}
	froms, err := versionsOf(up.From)
	if err != nil {
		return false, err
	}
	tos, err := versionsOf(up.To)
	if err != nil {
		return false, err
	}
	return froms.Check(was) && tos.Check(is), nil
}

// upgradeOf is when a template for up runs.
func upgradeOf(up *v2alpha1.OperationUpgrade) string {
	out := "addon " + up.Addon + " is upgraded"
	if up.From != "" {
		out += " from " + up.From
	}
	if up.To != "" {
		out += " to " + up.To
	}
	return out
}

// RunsWhen is when KubeVela runs a template with attach, a hook.
func RunsWhen(attach *v2alpha1.OperationAttach) string {
	if up := attach.Upgrade(); up != nil {
		return upgradeOf(up)
	}
	if attach.Removal() {
		return RemovalOf(attach) + " is removed"
	}
	return ""
}

// UpgradeTemplates are the templates for upgrades of addon, whichever versions they are for.
func UpgradeTemplates(ctx context.Context, cli client.Reader, addon string) ([]*v2alpha1.OperationTemplate, error) {
	list := &v2alpha1.OperationTemplateList{}
	if err := cli.List(ctx, list, client.InNamespace(oam.SystemDefinitionNamespace)); err != nil {
		return nil, fmt.Errorf("list OperationTemplates in %s: %w", oam.SystemDefinitionNamespace, err)
	}
	var out []*v2alpha1.OperationTemplate
	for i := range list.Items {
		if up := list.Items[i].Spec.Attach.Upgrade(); up != nil && up.Addon == addon {
			out = append(out, &list.Items[i])
		}
	}
	return out, nil
}

// FindUpgrade is the template that runs when addon goes from one version to another, or nil.
func FindUpgrade(ctx context.Context, cli client.Reader, addon, from, to string) (*v2alpha1.OperationTemplate, error) {
	all, err := UpgradeTemplates(ctx, cli, addon)
	if err != nil {
		return nil, err
	}
	var found []*v2alpha1.OperationTemplate
	var names []string
	for _, t := range all {
		ok, err := Upgrades(&t.Spec.Attach, addon, from, to)
		if err != nil {
			return nil, fmt.Errorf("OperationTemplate %s: %w", t.Name, err)
		}
		if ok {
			found, names = append(found, t), append(names, t.Name)
		}
	}
	switch len(found) {
	case 0:
		return nil, nil
	case 1:
		return found[0], nil
	}
	return nil, fmt.Errorf("more than one OperationTemplate in %s is for the upgrade of addon %s from %s to %s: %s",
		oam.SystemDefinitionNamespace, addon, from, to, strings.Join(names, ", "))
}

// UpgradesAlso is the name of another template that is for some of the upgrades tmpl is for, or "".
func UpgradesAlso(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	up := tmpl.Spec.Attach.Upgrade()
	if up == nil {
		return "", nil
	}
	all, err := UpgradeTemplates(ctx, cli, up.Addon)
	if err != nil {
		return "", err
	}
	for _, t := range all {
		if t.Name != tmpl.Name && upgradesMeet(up, t.Spec.Attach.Upgrade()) {
			return t.Name, nil
		}
	}
	return "", nil
}

var versionInConstraint = regexp.MustCompile(`\d+(\.\d+)?(\.\d+)?(-[0-9A-Za-z.-]+)?`)

// upgradesMeet reports whether some upgrade is one of both a and b. A constraint starts and ends only at the versions it
// names and at the minor and major versions after them, so trying those, and what is just either side of each, is enough.
func upgradesMeet(a, b *v2alpha1.OperationUpgrade) bool {
	tried := []string{"0.0.0-0", "0.0.0", "999999.0.0", "999999.0.1"}
	for _, constraint := range []string{a.From, a.To, b.From, b.To} {
		for _, literal := range versionInConstraint.FindAllString(constraint, -1) {
			v, err := semver.NewVersion(literal)
			if err != nil {
				continue
			}
			for _, edge := range []semver.Version{*v, v.IncMinor(), v.IncMajor()} {
				core := fmt.Sprintf("%d.%d.%d", edge.Major(), edge.Minor(), edge.Patch())
				next := edge.IncPatch()
				tried = append(tried, edge.String(), core+"-0", core+"-zz", core, next.String())
			}
		}
	}
	both := func(x, y string) []*semver.Version {
		p, err := versionsOf(x)
		q, err2 := versionsOf(y)
		if err != nil || err2 != nil {
			return nil
		}
		var out []*semver.Version
		for _, t := range tried {
			if v, err := semver.NewVersion(t); err == nil && p.Check(v) && q.Check(v) {
				out = append(out, v)
			}
		}
		return out
	}
	tos := both(a.To, b.To)
	return slices.ContainsFunc(both(a.From, b.From), func(from *semver.Version) bool {
		return slices.ContainsFunc(tos, from.LessThan)
	})
}

// LastFinished is the revision whose rollout finished last, or nil.
func LastFinished(revisions []v1beta1.ApplicationRevision) *v1beta1.ApplicationRevision {
	var last *v1beta1.ApplicationRevision
	for i := range revisions {
		rev := &revisions[i]
		if !rev.Status.Succeeded || rev.Status.Workflow == nil {
			continue
		}
		if last == nil || last.Status.Workflow.EndTime.Before(&rev.Status.Workflow.EndTime) {
			last = rev
		}
	}
	return last
}

// FindMove is how app, an addon, moves from the version whose rollout finished last to version to, or nil if it does not:
// it is there already, or was never installed.
func FindMove(ctx context.Context, cli client.Client, app *v1beta1.Application, to string) (*v2alpha1.OperationUpgraded, error) {
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return nil, fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	last := LastFinished(revisions)
	if last == nil || last.Labels[oam.LabelAddonVersion] == to {
		return nil, nil
	}
	return MoveFrom(app, last, to), nil
}

// MoveFrom is how app, an addon, moves from the version of last, the revision whose rollout finished last, to version to.
func MoveFrom(app *v1beta1.Application, last *v1beta1.ApplicationRevision, to string) *v2alpha1.OperationUpgraded {
	return &v2alpha1.OperationUpgraded{UID: app.UID, Namespace: app.Namespace, From: last.Labels[oam.LabelAddonVersion], To: to, Revision: last.Name}
}

// RolledOut reports whether the rollout of app, an addon, that finished last was of version.
func RolledOut(ctx context.Context, cli client.Client, app *v1beta1.Application, version string) (bool, error) {
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return false, fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	last := LastFinished(revisions)
	return last != nil && last.Labels[oam.LabelAddonVersion] == version, nil
}

// rolloutBegun reports whether app, an addon as it was last enabled, has a revision of version already.
func rolloutBegun(ctx context.Context, cli client.Client, app *v1beta1.Application, version string) (bool, error) {
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return false, fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	published := oam.GetPublishVersion(app)
	return published != "" && slices.ContainsFunc(revisions, func(rev v1beta1.ApplicationRevision) bool {
		return rev.Labels[oam.LabelAddonVersion] == version && oam.GetPublishVersion(&rev) == published
	}), nil
}

// CurrentUpgrade is the Operation that takes app through up, the last one started where there have been several, or nil.
func CurrentUpgrade(ctx context.Context, cli client.Reader, app *v1beta1.Application, up *v2alpha1.OperationUpgraded) (*v2alpha1.Operation, error) {
	ops := &v2alpha1.OperationList{}
	if err := cli.List(ctx, ops, client.InNamespace(app.Namespace)); err != nil {
		return nil, fmt.Errorf("list the Operations of Application %s: %w", app.Name, err)
	}
	var current *v2alpha1.Operation
	for i := range ops.Items {
		op := &ops.Items[i]
		of := op.Spec.Upgrade
		if of == nil || !metav1.IsControlledBy(op, app) || of.UID != up.UID || of.Revision != up.Revision || of.From != up.From || of.To != up.To {
			continue
		}
		// Two of the same second are one that is over and the one after it.
		if current == nil || current.CreationTimestamp.Before(&op.CreationTimestamp) || (current.CreationTimestamp.Equal(&op.CreationTimestamp) && endedBy(current, app)) {
			current = op
		}
	}
	return current, nil
}

// EndedFor is who asks for an Operation to end that app no longer wants.
func EndedFor(app *v1beta1.Application) string { return "Application " + app.Name }

// endedBy reports whether app asked for op to end, and nobody has had it run again since.
func endedBy(op *v2alpha1.Operation, app *v1beta1.Application) bool {
	if r := op.Status.Request; r != nil {
		return r.Action == v2alpha1.OperationActionTerminate && r.By == EndedFor(app)
	}
	for _, a := range slices.Backward(op.Status.Attempts) {
		if a.Refused == "" {
			return a.Action == v2alpha1.OperationActionTerminate && a.By == EndedFor(app)
		}
	}
	return false
}

// NewUpgrade is the Operation that takes app, the addon target, through up with the OperationTemplate called template. It goes
// with app. Another upgrade between the same versions has another Operation, once a revision has finished between the two, or
// where after, the one before it, no longer counts.
func NewUpgrade(template string, app *v1beta1.Application, target v2alpha1.OperationTarget, up v2alpha1.OperationUpgraded, after *v2alpha1.Operation) *v2alpha1.Operation {
	of := []string{string(up.UID), up.Revision, up.From, up.To}
	if after != nil {
		of = append(of, after.Name)
	}
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: app.Namespace, Name: shorten("upgrade-"+target.Name, strings.Join(of, "/")),
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(app, v1beta1.ApplicationKindVersionKind)}},
		Spec: v2alpha1.OperationSpec{
			Template: template,
			Target:   &target,
			Clusters: []string{multicluster.Local},
			Upgrade:  &up,
			// That it Succeeded is why the new version may be rolled out, so it is on record for as long as the addon is.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

// UpgradeLetGo reports whether op, an upgrade, no longer holds the new version: it has got to its upgrade-addon step, or
// somebody or its timeout went on without it. A restart from before the step takes it back.
func UpgradeLetGo(op *v2alpha1.Operation) bool {
	return op.LetsGo() || slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool {
		return slices.ContainsFunc(stepsOfType(&ws, UpgradeStepType), func(s workflowv1alpha1.StepStatus) bool {
			// A step before it that failed has it skipped.
			return s.Phase != "" && s.Phase != workflowv1alpha1.WorkflowStepPhasePending && s.Phase != workflowv1alpha1.WorkflowStepPhaseSkipped
		})
	})
}

// UpgradeContextSchema types what UpgradeContext gives.
const UpgradeContextSchema = `close({addon: string, from: string, to: string, namespace: string, clusters: [...string]})`

// UpgradeContext is what the steps of an upgrade read as context.upgrade. Every field is there, so that no step has to ask.
func UpgradeContext(target *v2alpha1.OperationTarget, up *v2alpha1.OperationUpgraded) map[string]interface{} {
	clusters := make([]interface{}, 0, len(up.Clusters))
	for _, c := range up.Clusters {
		clusters = append(clusters, c)
	}
	return map[string]interface{}{"addon": target.Name, "from": up.From, "to": up.To, "namespace": up.Namespace, "clusters": clusters}
}
