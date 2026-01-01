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

package tenancy

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/appfile"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// publishRetry is how soon a plane whose definitions are not there yet is looked at again.
const publishRetry = 20 * time.Second

// Publisher writes a revision of each plane and blueprint published, and marks the revisions in use.
type Publisher struct {
	Client client.Client
}

// errWaiting is something to publish that waits for what it names.
var errWaiting = errors.New("waiting")

// Reconcile implements reconcile.Reconciler: one pass covers them all.
func (r *Publisher) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	pub, err := tenancy.LoadPublished(ctx, r.Client)
	if err != nil {
		return reconcile.Result{}, err
	}
	waiting := false
	var planes v1alpha1.TenantPlaneList
	if err := r.Client.List(ctx, &planes); err != nil {
		return reconcile.Result{}, err
	}
	for i := range planes.Items {
		p := &planes.Items[i]
		var versions []string
		for _, rev := range pub.Planes {
			if rev.Namespace == p.Namespace && rev.Name == tenancy.RevisionName(p.Name, rev.Spec.Version) {
				versions = append(versions, rev.Spec.Version)
			}
		}
		held := func(name string) string {
			if rev := pub.Planes[p.Namespace+"/"+name]; rev != nil {
				return rev.Spec.Hash
			}
			return ""
		}
		version := p.Annotations[v1alpha1.AnnotationPlaneVersion]
		wait, err := r.publish(ctx, p, &p.Status, version, tenancy.SpecHash(p.Spec), versions, held, func(at metav1.ObjectMeta, version, hash string) error {
			if err := exposesItsOwn(p.Spec); err != nil {
				return refusedError{err}
			}
			spec, err := r.pinned(ctx, p)
			if err != nil {
				return err
			}
			rev := &v1alpha1.TenantPlaneRevision{ObjectMeta: at, Spec: v1alpha1.TenantPlaneRevisionSpec{Version: version, Hash: hash, Plane: *spec}}
			if err := r.Client.Create(ctx, rev); err != nil {
				return err
			}
			pub.Planes[rev.Namespace+"/"+rev.Name] = rev
			return nil
		})
		if err != nil {
			return reconcile.Result{}, err
		}
		waiting = waiting || wait
	}
	var blueprints v1alpha1.TenantBlueprintList
	if err := r.Client.List(ctx, &blueprints); err != nil {
		return reconcile.Result{}, err
	}
	for i := range blueprints.Items {
		b := &blueprints.Items[i]
		var versions []string
		for _, rev := range pub.Blueprints {
			if rev.Namespace == b.Namespace && rev.Name == tenancy.RevisionName(b.Name, rev.Spec.Version) {
				versions = append(versions, rev.Spec.Version)
			}
		}
		held := func(name string) string {
			if rev := pub.Blueprints[b.Namespace+"/"+name]; rev != nil {
				return rev.Spec.Hash
			}
			return ""
		}
		version := b.Annotations[v1alpha1.AnnotationBlueprintVersion]
		wait, err := r.publish(ctx, b, &b.Status, version, tenancy.SpecHash(b.Spec), versions, held, func(at metav1.ObjectMeta, version, hash string) error {
			if err := tenancy.BlueprintProblem(b.Spec, b.Namespace); err != nil {
				return refusedError{err}
			}
			for _, p := range b.Spec.Planes {
				home := cmp.Or(p.Ref.Namespace, b.Namespace)
				if rev := pub.Planes[home+"/"+p.Ref.Revision]; rev == nil || rev.Name != tenancy.RevisionName(p.Ref.Name, rev.Spec.Version) {
					return fmt.Errorf("%w: plane %s/%s has no revision %s", errWaiting, home, p.Ref.Name, p.Ref.Revision)
				}
			}
			rev := &v1alpha1.TenantBlueprintRevision{ObjectMeta: at, Spec: v1alpha1.TenantBlueprintRevisionSpec{Version: version, Hash: hash, Blueprint: b.Spec}}
			if by, known := b.Annotations[oam.AnnotationVersionChangedBy]; known {
				metav1.SetMetaDataAnnotation(&rev.ObjectMeta, oam.AnnotationVersionChangedBy, by)
			}
			if err := r.Client.Create(ctx, rev); err != nil {
				return err
			}
			pub.Blueprints[rev.Namespace+"/"+rev.Name] = rev
			return nil
		})
		if err != nil {
			return reconcile.Result{}, err
		}
		waiting = waiting || wait
	}
	if err := r.markInUse(ctx, pub); err != nil {
		return reconcile.Result{}, err
	}
	if waiting {
		return reconcile.Result{RequeueAfter: publishRetry}, nil
	}
	return reconcile.Result{}, nil
}

// refusedError is something that cannot be published as it is written.
type refusedError struct{ error }

// publish makes o's revision where its version has none, and says in status what is published. It reports whether o waits for
// something it names.
func (r *Publisher) publish(ctx context.Context, o client.Object, status *v1alpha1.PublishedStatus, version, hash string, versions []string,
	held func(name string) string, create func(at metav1.ObjectMeta, version, hash string) error) (bool, error) {
	cond := metav1.Condition{Type: "Published", Status: metav1.ConditionTrue, Reason: "Published", ObservedGeneration: o.GetGeneration(), Message: "version " + version}
	wait := false
	fail := func(reason, message string) {
		cond.Status, cond.Reason, cond.Message = metav1.ConditionFalse, reason, message
	}
	version = strings.TrimPrefix(version, "v")
	switch name := tenancy.RevisionName(o.GetName(), version); {
	case version == "":
		fail("Draft", "a draft: nothing follows it until a publishVersion annotation makes a revision of it")
	case !semantic(version):
		fail("InvalidVersion", version+" is not a semantic version, such as 1.2.0")
	case held(name) == hash:
	case held(name) != "":
		fail("VersionChanged", fmt.Sprintf("version %s is published with another spec: a change needs a new version", version))
	default:
		err := create(metav1.ObjectMeta{Namespace: o.GetNamespace(), Name: name}, version, hash)
		var refused refusedError
		switch {
		case err == nil:
			versions = append(versions, version)
		case errors.Is(err, errWaiting):
			wait = true
			fail("Waiting", err.Error())
		case errors.As(err, &refused):
			fail("Invalid", err.Error())
		case !apierrors.IsAlreadyExists(err):
			return false, err
		default:
			// The revision is newer than what was read here, so its spec is compared on the next pass.
			versions = append(versions, version)
			wait = true
		}
	}
	next := status.DeepCopy()
	next.LatestRevision = ""
	if newest := tenancy.Newest(versions); newest != "" {
		next.LatestRevision = tenancy.RevisionName(o.GetName(), newest)
	}
	meta.SetStatusCondition(&next.Conditions, cond)
	if equality.Semantic.DeepEqual(status, next) {
		return wait, nil
	}
	*status = *next
	return wait, client.IgnoreNotFound(r.Client.Status().Update(ctx, o))
}

// exposesItsOwn checks that a plane says how much is shown of its own components only, so a misspelt one is not taken as
// hidden.
func exposesItsOwn(spec v1alpha1.TenantPlaneSpec) error {
	own := map[string]bool{}
	for _, scope := range []*v1alpha1.PlaneScope{spec.Scopes.Tenant, spec.Scopes.Project, spec.Scopes.Destination} {
		if scope != nil {
			for _, c := range scope.Components {
				own[c.Name] = true
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(spec.Expose)) {
		if !own[name] {
			return fmt.Errorf("expose names %s, which is not one of its components", name)
		}
	}
	return nil
}

func semantic(version string) bool { _, err := semver.StrictNewVersion(version); return err == nil }

// pinned is the plane with each component and trait type at the version its definition has now, where it has one.
func (r *Publisher) pinned(ctx context.Context, p *v1alpha1.TenantPlane) (*v1alpha1.TenantPlaneSpec, error) {
	ctx = oamutil.SetNamespaceInCtx(ctx, p.Namespace)
	spec := p.Spec.DeepCopy()
	return spec, eachType(spec, func(typ *string, kind velatypes.CapType) (err error) {
		*typ, err = PinnedType(ctx, r.Client, *typ, kind)
		return err
	})
}

// eachType calls f with each component and trait type of a plane, until one fails.
func eachType(spec *v1alpha1.TenantPlaneSpec, f func(typ *string, kind velatypes.CapType) error) error {
	for _, scope := range []*v1alpha1.PlaneScope{spec.Scopes.Tenant, spec.Scopes.Project, spec.Scopes.Destination} {
		if scope == nil {
			continue
		}
		for i := range scope.Components {
			c := &scope.Components[i]
			if err := f(&c.Type, velatypes.TypeComponentDefinition); err != nil {
				return err
			}
			for j := range c.Traits {
				if err := f(&c.Traits[j].Type, velatypes.TypeTrait); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// kept is whether typ names a version, or as a crate's type does, an API line. Any other is the latest.
func kept(typ string) bool { return strings.ContainsAny(typ, "@/") }

// PinnedType is typ at the version its definition has now, looked up from the namespace in ctx. A crate's type names its
// API line, and a definition with no version is always the latest: both stay as written, as does a type with a version.
func PinnedType(ctx context.Context, cli client.Client, typ string, kind velatypes.CapType) (string, error) {
	tmpl, err := appfile.LoadTemplate(ctx, cli, typ, kind, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %s: %s", errWaiting, typ, err.Error())
	}
	var def client.Object
	version := ""
	switch {
	case tmpl.ComponentDefinition != nil:
		def, version = tmpl.ComponentDefinition, tmpl.ComponentDefinition.Spec.Version
	case tmpl.TraitDefinition != nil:
		def, version = tmpl.TraitDefinition, tmpl.TraitDefinition.Spec.Version
	}
	at, err := AtVersion(typ, version)
	if err != nil || at == typ {
		return at, err
	}
	// Not the definition's latestRevision, which stays at the newer one when a definition goes back to an older version.
	name := def.GetName() + strings.Replace(at[strings.LastIndex(at, "@"):], "@", "-", 1)
	err = cli.Get(ctx, client.ObjectKey{Namespace: def.GetNamespace(), Name: name}, &v1beta1.DefinitionRevision{})
	if apierrors.IsNotFound(err) {
		return "", fmt.Errorf("%w: definition %s has no revision for its version %s yet", errWaiting, typ, strings.TrimPrefix(name, def.GetName()+"-v"))
	}
	if err != nil {
		return "", err
	}
	return at, nil
}

// AtVersion is typ at version, which its definition sets, where typ names neither a version nor an API line. A pin to it needs
// the definition's revision for that version to exist.
func AtVersion(typ, version string) (string, error) {
	if version == "" || kept(typ) {
		return typ, nil
	}
	v, err := semver.NewVersion(version)
	if err != nil {
		return "", fmt.Errorf("%w: definition %s has version %q, which is not one", errWaiting, typ, version)
	}
	return typ + "@v" + v.String(), nil
}

// markInUse labels the revisions that blueprints, Tenants or the default name, which admission then keeps.
func (r *Publisher) markInUse(ctx context.Context, pub tenancy.Published) error {
	def, err := tenancy.DefaultBlueprint(ctx, r.Client)
	if err != nil {
		return err
	}
	var list v1alpha1.TenantList
	if err := r.Client.List(ctx, &list); err != nil {
		return err
	}
	tenants := map[string]*v1alpha1.Tenant{}
	for i := range list.Items {
		tenants[list.Items[i].Name] = &list.Items[i]
	}
	used := map[string]bool{}
	for name := range tenants {
		f := tenancy.Follow(roles.Chain(name, tenants), def)
		if f == nil {
			continue
		}
		if rev, err := pub.Blueprint(f.Ref); err == nil {
			used[rev.Namespace+"/"+rev.Name] = true
		}
	}
	mark := func(o client.Object, want bool) error {
		if (o.GetLabels()[tenancy.LabelInUse] == "true") == want {
			return nil
		}
		patch := client.MergeFrom(o.DeepCopyObject().(client.Object))
		labels := o.GetLabels()
		if labels == nil {
			labels = map[string]string{}
		}
		delete(labels, tenancy.LabelInUse)
		if want {
			labels[tenancy.LabelInUse] = "true"
		}
		o.SetLabels(labels)
		return client.IgnoreNotFound(r.Client.Patch(ctx, o, patch))
	}
	planes := map[string]bool{}
	for key, rev := range pub.Blueprints {
		// Every blueprint revision there is may be followed, so its planes stay as long as it does.
		for _, p := range rev.Spec.Blueprint.Planes {
			planes[cmp.Or(p.Ref.Namespace, rev.Namespace)+"/"+p.Ref.Revision] = true
		}
		if err := mark(rev, used[key]); err != nil {
			return err
		}
	}
	for key, rev := range pub.Planes {
		if err := mark(rev, planes[key]); err != nil {
			return err
		}
	}
	return nil
}

// SetupWithManager watches what is published and what follows it.
func (r *Publisher) SetupWithManager(mgr ctrl.Manager) error {
	all := velaaccess.OnePass(everything)
	return ctrl.NewControllerManagedBy(mgr).Named("tenancy-publish").
		Watches(&v1alpha1.TenantPlane{}, all).
		Watches(&v1alpha1.TenantBlueprint{}, all).
		Watches(&v1alpha1.TenantPlaneRevision{}, all).
		Watches(&v1alpha1.TenantBlueprintRevision{}, all).
		Watches(&v1alpha1.Tenant{}, all, whenSpecChanges).
		Watches(&configv1alpha1.Config{}, all, theTenancyConfig).
		Complete(reconcile.Func(func(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
			return r.Reconcile(ctx, everything)
		}))
}
