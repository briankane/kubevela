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

package tenancy

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// follows is the revision that t, which follows rev as f says, is to be set up with now: the one it is on while an Operation
// holds its upgrade, which hold then says, and that of an upgrade that has gone ahead until that is over.
func (r *Setup) follows(ctx context.Context, st *hubState, t *v1alpha1.Tenant, f *tenancy.Following, def *v1alpha1.BlueprintRef, pub *tenancy.Published, rev *v1alpha1.TenantBlueprintRevision) (now string, hold operation.Hold, err error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || t.Name == tenancy.PlatformTenant() {
		return rev.Name, hold, nil
	}
	ops, err := operation.UpgradesOf(ctx, r.Client, t)
	if err != nil {
		return "", hold, err
	}
	is, on := t.Status.Blueprint, ofBlueprint(t, f.Ref)
	for _, op := range ops {
		if op.IsTerminal() {
			continue
		}
		up := op.Spec.Upgrade
		same := on && up.Tenant != nil && up.Tenant.Blueprint == is.Name && up.Tenant.BlueprintNamespace == is.Namespace
		if same && operation.UpgradeLetGo(op) && isLater(up.To, rev.Spec.Version) {
			if to := tenancy.RevisionName(is.Name, up.To); pub.Blueprints[is.Namespace+"/"+to] != nil {
				return to, hold, nil
			}
		}
		if same && up.To == rev.Spec.Version {
			continue
		}
		if err := operation.EndOperation(ctx, r.Client, t, op); err != nil {
			return "", hold, err
		}
	}
	if !on || is.Revision == rev.Name {
		return rev.Name, hold, restart(ctx, r.Client, t, nil, tenancy.AnnotationRestartUpgrade)
	}
	up := describeUpgrade(st, t, rev)
	up.ChangedBy = movedBy(st.tenants[f.From], f, rev)
	if t.Annotations[tenancy.AnnotationRestartUpgrade] != "" {
		op, err := operation.CurrentUpgrade(ctx, r.Client, t, &up)
		if err != nil {
			return "", hold, err
		}
		if err := restart(ctx, r.Client, t, op, tenancy.AnnotationRestartUpgrade); err != nil {
			return "", hold, err
		}
	}
	if t.DeletionTimestamp != nil {
		return is.Revision, hold, nil
	}
	first, err := r.above(ctx, st, t, def, pub, rev)
	if err != nil {
		return "", hold, err
	}
	held := meta.IsStatusConditionTrue(t.Status.Conditions, operation.ConditionUpgradeHeld)
	hold, err = operation.HoldUpgrade(ctx, r.Client, t, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: t.Name}, up, held, first)
	if err != nil {
		return "", hold, fmt.Errorf("find what the upgrade of Tenant %s waits for: %w", t.Name, err)
	}
	if hold.Held {
		return is.Revision, hold, nil
	}
	return rev.Name, hold, nil
}

// movedBy is who had the Tenants that follow f go to rev: whoever had from, the Tenant that names the blueprint, go to that version,
// or else whoever published it. It is nil where nobody is on record.
func movedBy(from *v1alpha1.Tenant, f *tenancy.Following, rev *v1alpha1.TenantBlueprintRevision) *v2alpha1.OperationActor {
	var moved *v2alpha1.OperationActor
	if from != nil {
		moved = operation.VersionChangedBy(from)
	}
	if f.Ref.Revision != "" || moved != nil && moved.Time != nil && rev.CreationTimestamp.Before(moved.Time) {
		return moved
	}
	return operation.VersionChangedBy(rev)
}

// ofBlueprint reports whether t was set up with a revision of the blueprint that ref names.
func ofBlueprint(t *v1alpha1.Tenant, ref v1alpha1.BlueprintRef) bool {
	is := t.Status.Blueprint
	return is != nil && is.Revision != "" && is.Name == ref.Name && is.Namespace == ref.Namespace
}

// versionOf is the version that revision, of the blueprint called name, was published at. The revision may be gone.
func versionOf(name, revision string) string { return strings.TrimPrefix(revision, name+"-v") }

// isLater reports whether version b is later than a.
func isLater(a, b string) bool {
	x, err := semver.NewVersion(a)
	y, err2 := semver.NewVersion(b)
	return err == nil && err2 == nil && x.LessThan(y)
}

// above is what t waits for before its own upgrade to rev: the Tenant above it, where that is going to rev too and is held on
// its way there, or is not over it.
func (r *Setup) above(ctx context.Context, st *hubState, t *v1alpha1.Tenant, def *v1alpha1.BlueprintRef, pub *tenancy.Published, rev *v1alpha1.TenantBlueprintRevision) (string, error) {
	p := st.tenants[t.Spec.Parent]
	if p == nil || p.Name == tenancy.PlatformTenant() || p.DeletionTimestamp != nil {
		return "", nil
	}
	f := tenancy.Follow(roles.Chain(p.Name, st.tenants), def)
	if f == nil || !ofBlueprint(p, f.Ref) {
		return "", nil
	}
	if to, err := pub.Blueprint(f.Ref); err != nil || to.Namespace != rev.Namespace || to.Name != rev.Name {
		return "", nil //nolint:nilerr // it is going nowhere, and says why
	}
	waits := "waits for Tenant " + p.Name + " to be upgraded first"
	ops, err := operation.UpgradesOf(ctx, r.Client, p)
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(ops, func(op *v2alpha1.Operation) bool { return !op.IsTerminal() && op.Spec.Upgrade.To == rev.Spec.Version }) {
		return waits, nil
	}
	if meta.IsStatusConditionTrue(p.Status.Conditions, operation.ConditionUpgradeHeld) {
		return waits, nil
	}
	tmpl, err := operation.FindUpgrade(ctx, r.Client, operation.TenantUpgrade(f.Ref.Namespace, f.Ref.Name), versionOf(f.Ref.Name, p.Status.Blueprint.Revision), rev.Spec.Version)
	if err != nil || tmpl != nil {
		// Whatever is wrong with the templates holds the one above too, and is said there.
		return waits, nil //nolint:nilerr // see above
	}
	return "", nil
}

func describeUpgrade(st *hubState, t *v1alpha1.Tenant, rev *v1alpha1.TenantBlueprintRevision) v2alpha1.OperationUpgraded {
	is, info := t.Status.Blueprint, tenancy.ChainInfo(roles.Chain(t.Name, st.tenants), nil)
	of := &v2alpha1.OperationUpgradedTenant{Blueprint: is.Name, BlueprintNamespace: is.Namespace, Since: is.Since, Path: info.Tenant.Path, Attributes: info.Tenant.Attributes}
	clusters := map[string]bool{}
	for _, p := range st.projects {
		if tenancy.ProjectTenant(p) != t.Name || p.DeletionTimestamp != nil {
			continue
		}
		in := describeProject(p)
		for _, e := range in.Environments {
			for _, c := range e.Clusters {
				clusters[c] = true
			}
		}
		of.Projects = append(of.Projects, in)
	}
	return v2alpha1.OperationUpgraded{UID: t.UID, Namespace: tenantShared(t), From: versionOf(is.Name, is.Revision), To: rev.Spec.Version, Revision: is.Revision,
		Clusters: slices.Sorted(maps.Keys(clusters)), Tenant: of}
}

// endUpgrades asks for the Operations to end that upgrade t, which is being deleted, and is what they are until they have.
func (r *Reconciler) endUpgrades(ctx context.Context, t *v1alpha1.Tenant) ([]string, error) {
	ops, err := operation.UpgradesOf(ctx, r.Client, t)
	if err != nil {
		return nil, err
	}
	var left []string
	for _, op := range ops {
		if op.IsTerminal() {
			continue
		}
		if err := operation.EndOperation(ctx, r.Client, t, op); err != nil {
			return nil, err
		}
		left = append(left, "Operation "+op.Namespace+"/"+op.Name)
	}
	return left, nil
}

// upgradesTenant is the name of the Tenant that o, an Operation, upgrades, or "".
func upgradesTenant(o client.Object) string {
	op, ok := o.(*v2alpha1.Operation)
	if !ok || op.Namespace != oam.SystemDefinitionNamespace || op.Spec.Upgrade == nil || op.Spec.Upgrade.Tenant == nil {
		return ""
	}
	return op.Spec.Target.Name
}

// sinceWhen is when t came to be on the revision that status says it is on now.
func sinceWhen(t *v1alpha1.Tenant, status *v1alpha1.BlueprintStatus) *metav1.Time {
	if is := t.Status.Blueprint; is != nil && is.Name == status.Name && is.Namespace == status.Namespace && is.Revision == status.Revision {
		return is.Since
	}
	now := metav1.Now().Rfc3339Copy()
	return &now
}
