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
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// UpgradeStepType is the step of an upgrade in which the new version is rolled out.
const UpgradeStepType = "upgrade-target"

// Upgradable is what a template with attach.hook.upgrade is for the upgrade of.
type Upgradable struct {
	// Scope is Addon, Tenant or Cluster.
	Scope v2alpha1.OperationAttachScope
	// Name is the addon's, or that of the blueprint in Namespace.
	Namespace, Name string
}

// AddonUpgrade is the addon called name, for its upgrades.
func AddonUpgrade(name string) Upgradable {
	return Upgradable{Scope: v2alpha1.OperationAttachScopeAddon, Name: name}
}

// TenantUpgrade is a TenantBlueprint, for its upgrades in the Tenants that follow it.
func TenantUpgrade(namespace, blueprint string) Upgradable {
	return Upgradable{Scope: v2alpha1.OperationAttachScopeTenant, Namespace: cmp.Or(namespace, oam.SystemDefinitionNamespace), Name: blueprint}
}

// ClusterUpgrade is a ClusterBlueprint, for its upgrades in the clusters that are on it.
func ClusterUpgrade(namespace, blueprint string) Upgradable {
	return Upgradable{Scope: v2alpha1.OperationAttachScopeCluster, Namespace: cmp.Or(namespace, oam.SystemDefinitionNamespace), Name: blueprint}
}

// String is what it is called, such as "addon kafka" or "blueprint standard".
func (u Upgradable) String() string {
	switch {
	case u.Scope == v2alpha1.OperationAttachScopeAddon:
		return "addon " + u.Name
	case u.Namespace != oam.SystemDefinitionNamespace:
		return "blueprint " + u.Namespace + "/" + u.Name
	}
	return "blueprint " + u.Name
}

// UpgradesWhat is what a template with attach is for the upgrade of, or nothing.
func UpgradesWhat(attach *v2alpha1.OperationAttach) Upgradable {
	up := attach.Upgrade()
	switch {
	case up == nil:
		return Upgradable{}
	case Scope(attach) == v2alpha1.OperationAttachScopeTenant:
		return TenantUpgrade(up.Namespace, up.Blueprint)
	case Scope(attach) == v2alpha1.OperationAttachScopeCluster:
		return ClusterUpgrade(up.Namespace, up.Blueprint)
	}
	return AddonUpgrade(up.Addon)
}

// UpgradableOf is what an Operation with target and up upgrades.
func UpgradableOf(target *v2alpha1.OperationTarget, up *v2alpha1.OperationUpgraded) Upgradable {
	if up.Tenant != nil {
		return TenantUpgrade(up.Tenant.BlueprintNamespace, up.Tenant.Blueprint)
	}
	if up.Cluster != nil {
		return ClusterUpgrade(up.Namespace, up.Cluster.Blueprint)
	}
	return AddonUpgrade(target.Name)
}

// checkUpgrade is what is wrong with tmpl as the hook of an upgrade.
func checkUpgrade(tmpl *v2alpha1.OperationTemplate, up *v2alpha1.OperationUpgrade) field.ErrorList {
	spec := field.NewPath("spec")
	at := spec.Child("attach", "hook", "upgrade")
	var errs field.ErrorList
	scope := Scope(&tmpl.Spec.Attach)
	switch scope { //nolint:exhaustive // the rest have no versions
	case v2alpha1.OperationAttachScopeAddon:
		if up.Addon == "" {
			errs = append(errs, field.Required(at.Child("addon"), "say which addon's upgrade it is"))
		}
	case v2alpha1.OperationAttachScopeTenant, v2alpha1.OperationAttachScopeCluster:
		if up.Blueprint == "" {
			errs = append(errs, field.Required(at.Child("blueprint"), "say which blueprint's upgrade it is"))
		}
	default:
		errs = append(errs, field.Forbidden(spec.Child("attach", "scope"), "attach.hook.upgrade is for scope Addon, Tenant or Cluster"))
	}
	if up.Addon != "" && (scope == v2alpha1.OperationAttachScopeTenant || scope == v2alpha1.OperationAttachScopeCluster) {
		errs = append(errs, field.Forbidden(at.Child("addon"), "it is for scope Addon"))
	}
	for name, given := range map[string]string{"blueprint": up.Blueprint, "namespace": up.Namespace} {
		if given != "" && scope == v2alpha1.OperationAttachScopeAddon {
			errs = append(errs, field.Forbidden(at.Child(name), "it is for scope Tenant or Cluster"))
		}
	}
	for name, constraint := range map[string]string{"from": up.From, "to": up.To} {
		if _, err := versionsOf(constraint); err != nil {
			errs = append(errs, field.Invalid(at.Child(name), constraint, err.Error()))
		}
	}
	if r := tmpl.Spec.RunAs; r == nil || r.ServiceAccountName == "" {
		errs = append(errs, field.Required(spec.Child("runAs", "serviceAccountName"), "an upgrade runs in no project, so it has none to run as"))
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

// Upgrades reports whether a template with attach is for the upgrade of what of is, from one version to another. One to an
// earlier version is no upgrade.
func Upgrades(attach *v2alpha1.OperationAttach, of Upgradable, from, to string) (bool, error) {
	up := attach.Upgrade()
	if up == nil || UpgradesWhat(attach) != of || from == to {
		return false, nil
	}
	was, err := semver.NewVersion(from)
	if err != nil {
		return false, fmt.Errorf("%s has version %q, which cannot be compared: %w", of, from, err)
	}
	is, err := semver.NewVersion(to)
	if err != nil {
		return false, fmt.Errorf("%s moves to version %q, which cannot be compared: %w", of, to, err)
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

// upgradeOf is when a template with attach, for an upgrade, runs.
func upgradeOf(attach *v2alpha1.OperationAttach) string {
	up := attach.Upgrade()
	out := UpgradesWhat(attach).String() + " is upgraded"
	switch Scope(attach) { //nolint:exhaustive // an addon is its own
	case v2alpha1.OperationAttachScopeTenant:
		out = "a Tenant's " + out
	case v2alpha1.OperationAttachScopeCluster:
		out = "a cluster's " + out
	}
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
	if attach.Upgrade() != nil {
		return upgradeOf(attach)
	}
	if attach.Removal() {
		return RemovalOf(attach) + " is removed"
	}
	return ""
}

// UpgradeTemplates are the templates for upgrades of what of is, whichever versions they are for.
func UpgradeTemplates(ctx context.Context, cli client.Reader, of Upgradable) ([]*v2alpha1.OperationTemplate, error) {
	list := &v2alpha1.OperationTemplateList{}
	if err := cli.List(ctx, list, client.InNamespace(oam.SystemDefinitionNamespace)); err != nil {
		return nil, fmt.Errorf("list OperationTemplates in %s: %w", oam.SystemDefinitionNamespace, err)
	}
	var out []*v2alpha1.OperationTemplate
	for i := range list.Items {
		if a := &list.Items[i].Spec.Attach; a.Upgrade() != nil && UpgradesWhat(a) == of {
			out = append(out, &list.Items[i])
		}
	}
	return out, nil
}

// FindUpgrade is the template that runs when what of is goes from one version to another, or nil.
func FindUpgrade(ctx context.Context, cli client.Reader, of Upgradable, from, to string) (*v2alpha1.OperationTemplate, error) {
	return findUpgrade(ctx, cli, of, from, to, func(*v2alpha1.OperationAttach) (bool, error) { return true, nil })
}

// FindClusterUpgrade is the template that runs when sc goes from one version of the blueprint that of is to another, or nil.
func FindClusterUpgrade(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, of Upgradable, from, to string) (*v2alpha1.OperationTemplate, error) {
	return findUpgrade(ctx, cli, of, from, to, func(attach *v2alpha1.OperationAttach) (bool, error) { return MatchesCluster(sc, attach) })
}

// findUpgrade looks among the templates that matches is true of.
func findUpgrade(ctx context.Context, cli client.Reader, of Upgradable, from, to string, matches func(*v2alpha1.OperationAttach) (bool, error)) (*v2alpha1.OperationTemplate, error) {
	all, err := UpgradeTemplates(ctx, cli, of)
	if err != nil {
		return nil, err
	}
	var found []*v2alpha1.OperationTemplate
	var names []string
	for _, t := range all {
		ok, err := Upgrades(&t.Spec.Attach, of, from, to)
		if err != nil {
			return nil, fmt.Errorf("OperationTemplate %s: %w", t.Name, err)
		}
		if ok {
			if ok, err = matches(&t.Spec.Attach); err != nil {
				return nil, fmt.Errorf("OperationTemplate %s: %w", t.Name, err)
			}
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
	return nil, fmt.Errorf("more than one OperationTemplate in %s is for the upgrade of %s from %s to %s: %s",
		oam.SystemDefinitionNamespace, of, from, to, strings.Join(names, ", "))
}

// UpgradesAlso is the name of another template that is for some of the upgrades tmpl is for, or "". Two with different
// clusterSelectors may be for no cluster in common, so that is for whoever upgrades one to be told.
func UpgradesAlso(ctx context.Context, cli client.Reader, tmpl *v2alpha1.OperationTemplate) (string, error) {
	up := tmpl.Spec.Attach.Upgrade()
	if up == nil {
		return "", nil
	}
	all, err := UpgradeTemplates(ctx, cli, UpgradesWhat(&tmpl.Spec.Attach))
	if err != nil {
		return "", err
	}
	for _, t := range all {
		if t.Name != tmpl.Name && equality.Semantic.DeepEqual(t.Spec.Attach.ClusterSelector, tmpl.Spec.Attach.ClusterSelector) && upgradesMeet(up, t.Spec.Attach.Upgrade()) {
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
	return &v2alpha1.OperationUpgraded{UID: app.UID, Namespace: app.Namespace, From: last.Labels[oam.LabelAddonVersion], To: to, Revision: last.Name, ChangedBy: VersionChangedBy(app)}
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

// upgradesIn is the namespace of the Operations that upgrade owner, an addon's Application, a Tenant or a SpokeCluster.
func upgradesIn(owner client.Object) string {
	return cmp.Or(owner.GetNamespace(), oam.SystemDefinitionNamespace)
}

// UpgradesOf are the Operations that upgrade owner, an addon's Application, a Tenant or a SpokeCluster, those that are over too.
func UpgradesOf(ctx context.Context, cli client.Reader, owner client.Object) ([]*v2alpha1.Operation, error) {
	ops := &v2alpha1.OperationList{}
	if err := cli.List(ctx, ops, client.InNamespace(upgradesIn(owner))); err != nil {
		return nil, fmt.Errorf("list the Operations of %s: %w", EndedFor(owner), err)
	}
	var out []*v2alpha1.Operation
	for i := range ops.Items {
		if op := &ops.Items[i]; op.Spec.Upgrade != nil && metav1.IsControlledBy(op, owner) {
			out = append(out, op)
		}
	}
	return out, nil
}

// sameUpgrade reports whether a and b are one upgrade. A Tenant or a cluster that went back and moves again is in another.
func sameUpgrade(a, b *v2alpha1.OperationUpgraded) bool {
	if a.UID != b.UID || a.Revision != b.Revision || a.From != b.From || a.To != b.To || (a.Tenant == nil) != (b.Tenant == nil) || (a.Cluster == nil) != (b.Cluster == nil) {
		return false
	}
	if a.Cluster != nil {
		return a.Cluster.Blueprint == b.Cluster.Blueprint && a.Cluster.Since.Equal(b.Cluster.Since)
	}
	return a.Tenant == nil || a.Tenant.Blueprint == b.Tenant.Blueprint && a.Tenant.BlueprintNamespace == b.Tenant.BlueprintNamespace && a.Tenant.Since.Equal(b.Tenant.Since)
}

// CurrentUpgrade is the Operation that takes owner through up, the last one started where there have been several, or nil.
func CurrentUpgrade(ctx context.Context, cli client.Reader, owner client.Object, up *v2alpha1.OperationUpgraded) (*v2alpha1.Operation, error) {
	ops, err := UpgradesOf(ctx, cli, owner)
	if err != nil {
		return nil, err
	}
	var current *v2alpha1.Operation
	for _, op := range ops {
		if !sameUpgrade(op.Spec.Upgrade, up) {
			continue
		}
		// Two of the same second are one that is over and the one after it.
		if current == nil || current.CreationTimestamp.Before(&op.CreationTimestamp) || (current.CreationTimestamp.Equal(&op.CreationTimestamp) && endedBy(current, owner)) {
			current = op
		}
	}
	return current, nil
}

// EndedFor is who asks for an Operation to end that owner, an Application, a Tenant or a SpokeCluster, no longer wants.
func EndedFor(owner client.Object) string { return ownerKind(owner).Kind + " " + owner.GetName() }

func ownerKind(owner client.Object) schema.GroupVersionKind {
	switch owner.(type) {
	case *v1alpha1.Tenant:
		return v1alpha1.SchemeGroupVersion.WithKind("Tenant")
	case *v1beta1.SpokeCluster:
		return v1beta1.SchemeGroupVersion.WithKind("SpokeCluster")
	}
	return v1beta1.ApplicationKindVersionKind
}

// EndOperation asks for op, which owner no longer wants, to end.
func EndOperation(ctx context.Context, cli client.Client, owner client.Object, op *v2alpha1.Operation) error {
	if op.DeletionTimestamp != nil || op.Status.Request != nil && op.Status.Request.Action == v2alpha1.OperationActionTerminate {
		return nil
	}
	was, now := op.DeepCopy(), metav1.Now()
	asks := op.DeepCopy()
	asks.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: EndedFor(owner), Time: &now}
	err := cli.Status().Patch(ctx, asks, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{}))
	if apierrors.IsConflict(err) || apierrors.IsNotFound(err) {
		// The next reconcile sees what it has become.
		return nil
	}
	if err != nil {
		return fmt.Errorf("end Operation %s, which is no longer wanted: %w", op.Name, err)
	}
	op.Status.Request = asks.Status.Request
	return nil
}

// endedBy reports whether owner asked for op to end, and nobody has had it run again since.
func endedBy(op *v2alpha1.Operation, owner client.Object) bool {
	if r := op.Status.Request; r != nil {
		return r.Action == v2alpha1.OperationActionTerminate && r.By == EndedFor(owner)
	}
	for _, a := range slices.Backward(op.Status.Attempts) {
		if a.Refused == "" {
			return a.Action == v2alpha1.OperationActionTerminate && a.By == EndedFor(owner)
		}
	}
	return false
}

// NewUpgrade is the Operation that takes owner, which is target, through up with the OperationTemplate called template. It goes
// with owner. Another upgrade between the same versions has another Operation, once an addon's revision has finished between
// the two or a Tenant or a cluster went back, or where after, the one before it, no longer counts.
func NewUpgrade(template string, owner client.Object, target v2alpha1.OperationTarget, up v2alpha1.OperationUpgraded, after *v2alpha1.Operation) *v2alpha1.Operation {
	of := []string{string(up.UID), up.Revision, up.From, up.To}
	if up.Tenant != nil {
		of = append(of, up.Tenant.BlueprintNamespace, up.Tenant.Blueprint, sinceOf(up.Tenant.Since))
	}
	in := multicluster.Local
	if up.Cluster != nil {
		of, in = append(of, up.Cluster.Blueprint, sinceOf(up.Cluster.Since)), target.Name
	}
	if after != nil {
		of = append(of, after.Name)
	}
	return &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Namespace: upgradesIn(owner), Name: shorten("upgrade-"+target.Name, strings.Join(of, "/")),
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(owner, ownerKind(owner))}},
		Spec: v2alpha1.OperationSpec{
			Template: template,
			Target:   &target,
			Clusters: []string{in},
			Upgrade:  &up,
			// That it Succeeded is why the new version may be rolled out, so it is on record for as long as owner is there.
			Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: ptr.To[int32](0)},
		},
	}
}

func sinceOf(at *metav1.Time) string {
	if at == nil {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}

// UpgradeLetGo reports whether op, an upgrade, no longer holds the new version: it has got to its upgrade-target step, or
// somebody or its timeout went on without it. A restart from before the step takes it back.
func UpgradeLetGo(op *v2alpha1.Operation) bool {
	return op.LetsGo() || slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool {
		return slices.ContainsFunc(stepsOfType(op, &ws, UpgradeStepType), func(s workflowv1alpha1.StepStatus) bool {
			// A step before it that failed has it skipped.
			return s.Phase != "" && s.Phase != workflowv1alpha1.WorkflowStepPhasePending && s.Phase != workflowv1alpha1.WorkflowStepPhaseSkipped
		})
	})
}

// UpgradeContextSchema types what UpgradeContext gives for an upgrade of scope.
func UpgradeContextSchema(scope v2alpha1.OperationAttachScope) string {
	if scope == v2alpha1.OperationAttachScopeTenant {
		return `close({blueprint: string, from: string, to: string, namespace: string, clusters: [...string], ` + projectsSchema + `})`
	}
	if scope == v2alpha1.OperationAttachScopeCluster {
		return `close({blueprint: string, from: string, to: string, namespace: string})`
	}
	return `close({addon: string, from: string, to: string, namespace: string, clusters: [...string]})`
}

// UpgradeContext is what the steps of an upgrade read as context.upgrade. Every field is there, so that no step has to ask.
func UpgradeContext(target *v2alpha1.OperationTarget, up *v2alpha1.OperationUpgraded) map[string]interface{} {
	out := map[string]interface{}{"from": up.From, "to": up.To, "namespace": up.Namespace}
	if up.Cluster != nil {
		out["blueprint"] = up.Cluster.Blueprint
		return out
	}
	out["clusters"] = listOf(up.Clusters)
	if up.Tenant != nil {
		out["blueprint"], out["projects"] = up.Tenant.Blueprint, projectsContext(up.Tenant.Projects)
	} else {
		out["addon"] = target.Name
	}
	return out
}
