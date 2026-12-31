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

// Package access holds vela-access, the controller that writes KEP-2.37's generated roles.
package access

import (
	"context"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/apptemplate/registry"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// AnnotationCategory is the category a definition declares.
const AnnotationCategory = "custom.definition.oam.dev/category"

// everything is the one key the generator reconciles: any change recomputes every role.
var everything = reconcile.Request{NamespacedName: types.NamespacedName{Name: "vela-access"}}

// Generator writes the roles roles.Desired computes and removes the managed ones it no longer wants.
type Generator struct {
	Client          client.Client
	SystemNamespace string
	// WithPackages lists cue.oam.dev Packages; off where their CRD is absent.
	WithPackages bool
	// WithTemplates lists KEP-2.9 ApplicationTemplates and their revisions; off where either CRD is absent.
	WithTemplates bool
	// WithOperations lists KEP-2.15 OperationTemplates; off where their CRD is absent.
	WithOperations bool
	// Config is shared with the Tenant controller; one is made from Client when nil.
	Config *ConfigSource
}

// Reconcile implements reconcile.Reconciler.
func (g *Generator) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	in, err := g.inputs(ctx)
	if err != nil {
		return reconcile.Result{}, err
	}
	out := roles.Desired(in)
	for _, p := range out.Problems {
		klog.InfoS("vela-access", "problem", p)
	}
	return reconcile.Result{}, g.apply(ctx, out)
}

func (g *Generator) inputs(ctx context.Context) (roles.Inputs, error) {
	in := roles.Inputs{SystemNamespace: g.SystemNamespace, Config: g.config(ctx)}
	lists := []struct {
		kind roles.DefinitionKind
		list client.ObjectList
	}{
		{roles.DefinitionKinds[0], &v1beta1.ComponentDefinitionList{}},
		{roles.DefinitionKinds[1], &v1beta1.TraitDefinitionList{}},
		{roles.DefinitionKinds[2], &v1beta1.PolicyDefinitionList{}},
		{roles.DefinitionKinds[3], &v1beta1.WorkflowStepDefinitionList{}},
		{roles.DefinitionKinds[4], &v1beta1.SourceDefinitionList{}},
	}
	for _, l := range lists {
		if err := g.Client.List(ctx, l.list); err != nil {
			return in, err
		}
		items, err := metaItems(l.list)
		if err != nil {
			return in, err
		}
		for _, o := range items {
			in.Definitions = append(in.Definitions, roles.Definition{Kind: l.kind, Namespace: o.GetNamespace(), Name: o.GetName(),
				Deprecated: oam.LifecycleOf(o.GetLabels(), o.GetAnnotations()).Deprecated, Type: writtenAs(o.GetLabels()),
				Module: o.GetLabels()[velatypes.LabelDefinitionCrate], Category: o.GetAnnotations()[AnnotationCategory]})
		}
	}
	in.Clusters = append(in.Clusters, roles.Cluster{Name: multicluster.ClusterLocalName})
	var secrets corev1.SecretList
	if err := g.Client.List(ctx, &secrets, client.InNamespace(multicluster.ClusterGatewaySecretNamespace), client.HasLabels{clustercommon.LabelKeyClusterCredentialType}); err != nil {
		return in, err
	}
	for _, s := range secrets.Items {
		in.Clusters = append(in.Clusters, roles.Cluster{Name: s.Name, Labels: s.Labels})
	}
	var projects v1alpha1.ProjectList
	if err := g.Client.List(ctx, &projects); err != nil {
		return in, err
	}
	in.Projects = projects.Items
	var tenants v1alpha1.TenantList
	if err := g.Client.List(ctx, &tenants); err != nil {
		return in, err
	}
	in.Tenants = tenants.Items
	var planes v1alpha1.TenantPlaneList
	if err := g.Client.List(ctx, &planes); err != nil {
		return in, err
	}
	for _, b := range planes.Items {
		in.Planes = append(in.Planes, access.QualifiedName(b.Namespace, b.Name))
	}
	in.Packages = calls.Builtins()
	if g.WithPackages {
		var pkgs cuev1alpha1.PackageList
		if err := g.Client.List(ctx, &pkgs); err != nil {
			return in, err
		}
		for i := range pkgs.Items {
			if p, ok := calls.FromPackage(&pkgs.Items[i]); ok {
				p.Catalog = pkgs.Items[i].Namespace == g.SystemNamespace
				in.Packages = append(in.Packages, p)
			}
		}
	}
	if g.WithTemplates {
		templates, err := g.applicationTemplates(ctx)
		if err != nil {
			return in, err
		}
		in.ApplicationTemplates = templates
	}
	if g.WithOperations {
		ops, err := operationTemplates(ctx, g.Client)
		if err != nil {
			return in, err
		}
		in.OperationTemplates = ops
	}
	return in, nil
}

// writtenAs is a crate's definition as Applications write it, or "".
func writtenAs(labels map[string]string) string {
	crate, line, name := labels[naming.LabelCrateKey], labels[naming.LabelAPIVersionKey], labels[naming.LabelNameKey]
	if crate == "" || line == "" || name == "" {
		return ""
	}
	return crate + "/" + line + "/" + name
}

// applicationTemplates are the templates, each in the category of its newest release, or of its newest prerelease where
// it has no release. An edit that is not published moves nobody's grant, and a template with no version has no category.
func (g *Generator) applicationTemplates(ctx context.Context) ([]roles.ApplicationTemplate, error) {
	templates, revs := &v1alpha1.ApplicationTemplateList{}, &v1alpha1.ApplicationTemplateRevisionList{}
	if err := g.Client.List(ctx, templates); err != nil {
		return nil, err
	}
	if err := g.Client.List(ctx, revs, client.UnsafeDisableDeepCopy); err != nil {
		return nil, err
	}
	categories := map[types.NamespacedName]map[string]string{}
	for i := range revs.Items {
		rev := &revs.Items[i]
		of := types.NamespacedName{Namespace: rev.Namespace, Name: rev.Labels[oam.LabelTemplateName]}
		if categories[of] == nil {
			categories[of] = map[string]string{}
		}
		categories[of][rev.Spec.Version] = rev.Spec.Template.Category
	}
	out := make([]roles.ApplicationTemplate, 0, len(templates.Items))
	for i := range templates.Items {
		t := client.ObjectKeyFromObject(&templates.Items[i])
		newest, _ := registry.Newest(registry.NewestFirst(slices.Collect(maps.Keys(categories[t]))))
		out = append(out, roles.ApplicationTemplate{Namespace: t.Namespace, Name: t.Name, Category: categories[t][newest]})
	}
	return out, nil
}

// OperationTemplateGVK is KEP-2.15's template, read unstructured until its types are on master.
var OperationTemplateGVK = schema.GroupVersionKind{Group: "core.oam.dev", Version: "v2alpha1", Kind: "OperationTemplate"}

func operationTemplates(ctx context.Context, c client.Client) ([]roles.OperationTemplate, error) {
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(OperationTemplateGVK.GroupVersion().WithKind("OperationTemplateList"))
	if err := c.List(ctx, list); err != nil {
		return nil, err
	}
	var out []roles.OperationTemplate
	for _, o := range list.Items {
		out = append(out, roles.OperationTemplate{Namespace: o.GetNamespace(), Name: o.GetName(),
			Module: o.GetLabels()[velatypes.LabelDefinitionCrate], Category: o.GetAnnotations()[AnnotationCategory],
			Impact: TemplateImpact(o.Object)})
	}
	return out, nil
}

// TemplateImpact is the highest impact its steps' authors declare (meta.impact), sub-steps included; a template
// that declares none is safe.
func TemplateImpact(obj map[string]interface{}) v1alpha1.OperationImpact {
	best := roles.Impacts[0]
	var walk func(steps []interface{})
	walk = func(steps []interface{}) {
		for _, st := range steps {
			m, ok := st.(map[string]interface{})
			if !ok {
				continue
			}
			if v, ok, _ := unstructured.NestedString(m, "meta", "impact"); ok {
				i := v1alpha1.OperationImpact(strings.ToLower(v))
				if roles.ImpactRank(i) > roles.ImpactRank(best) {
					best = i
				}
			}
			if sub, ok, _ := unstructured.NestedSlice(m, "subSteps"); ok {
				walk(sub)
			}
		}
	}
	if steps, ok, _ := unstructured.NestedSlice(obj, "spec", "workflow", "steps"); ok {
		walk(steps)
	}
	if roles.ImpactRank(best) >= len(roles.Impacts) {
		// An impact nobody recognises is treated as the worst.
		return roles.Impacts[len(roles.Impacts)-1]
	}
	return best
}

// ConfigSource reads the access-roles Config: absent is parity, and a bad one keeps the last good.
type ConfigSource struct {
	Client          client.Reader
	SystemNamespace string
	mu              sync.Mutex
	lastGood        *roles.Config
}

// Get returns the Config to act on now.
func (cs *ConfigSource) Get(ctx context.Context) roles.Config {
	var c configv1alpha1.Config
	err := cs.Client.Get(ctx, client.ObjectKey{Namespace: cs.SystemNamespace, Name: roles.ConfigName}, &c)
	if apierrors.IsNotFound(err) {
		return roles.Parity()
	}
	if err != nil {
		klog.ErrorS(err, "vela-access: reading the access-roles Config; keeping the last good one")
		return cs.lastGoodOr()
	}
	var raw []byte
	if c.Spec.Properties != nil {
		raw = c.Spec.Properties.Raw
	}
	parsed, err := roles.ParseConfig(raw)
	if err != nil {
		klog.ErrorS(err, "vela-access: the access-roles Config is invalid; keeping the last good one")
		return cs.lastGoodOr()
	}
	cs.mu.Lock()
	cs.lastGood = &parsed
	cs.mu.Unlock()
	return parsed
}

func (cs *ConfigSource) lastGoodOr() roles.Config {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if cs.lastGood != nil {
		return *cs.lastGood
	}
	return roles.Parity()
}

func (g *Generator) config(ctx context.Context) roles.Config {
	if g.Config == nil {
		g.Config = &ConfigSource{Client: g.Client, SystemNamespace: g.SystemNamespace}
	}
	return g.Config.Get(ctx)
}

func (g *Generator) apply(ctx context.Context, out roles.Output) error {
	want := map[string]rbacv1.ClusterRole{}
	for _, r := range out.Roles {
		want[r.Name] = r
	}
	var have rbacv1.ClusterRoleList
	if err := g.Client.List(ctx, &have, client.MatchingLabels{roles.LabelManaged: "true"}); err != nil {
		return err
	}
	for i := range have.Items {
		cur := &have.Items[i]
		w, ok := want[cur.Name]
		if !ok {
			if err := g.Client.Delete(ctx, cur); client.IgnoreNotFound(err) != nil {
				return err
			}
			continue
		}
		delete(want, cur.Name)
		if roleEqual(cur, &w) {
			continue
		}
		cur.Labels, cur.Annotations, cur.AggregationRule = w.Labels, w.Annotations, w.AggregationRule
		if w.AggregationRule == nil {
			cur.Rules = w.Rules
		}
		if err := g.Client.Update(ctx, cur); err != nil {
			return err
		}
	}
	for _, w := range want {
		w := w
		if err := g.Client.Create(ctx, &w); err != nil && !apierrors.IsAlreadyExists(err) {
			return err
		}
	}
	wantB := map[string]rbacv1.ClusterRoleBinding{}
	for _, b := range out.Bindings {
		wantB[b.Name] = b
	}
	var haveB rbacv1.ClusterRoleBindingList
	if err := g.Client.List(ctx, &haveB, client.MatchingLabels{roles.LabelManaged: "true"}); err != nil {
		return err
	}
	for i := range haveB.Items {
		cur := &haveB.Items[i]
		w, ok := wantB[cur.Name]
		delete(wantB, cur.Name)
		if ok && reflect.DeepEqual(cur.RoleRef, w.RoleRef) && reflect.DeepEqual(cur.Subjects, w.Subjects) {
			continue
		}
		// A binding's roleRef cannot change, so a changed one is replaced.
		if err := g.Client.Delete(ctx, cur); client.IgnoreNotFound(err) != nil {
			return err
		}
		if ok {
			wantB[w.Name] = w
		}
	}
	for _, w := range wantB {
		w := w
		if err := g.Client.Create(ctx, &w); err != nil && !apierrors.IsAlreadyExists(err) {
			return err
		}
	}
	return nil
}

// roleEqual compares what vela-access owns; an aggregated role's rules are the aggregation controller's.
func roleEqual(cur, want *rbacv1.ClusterRole) bool {
	if !reflect.DeepEqual(cur.Labels, want.Labels) || !reflect.DeepEqual(cur.AggregationRule, want.AggregationRule) {
		return false
	}
	if len(want.Annotations) > 0 && !reflect.DeepEqual(cur.Annotations, want.Annotations) {
		return false
	}
	return want.AggregationRule != nil || reflect.DeepEqual(cur.Rules, want.Rules)
}

// SetupWithManager watches everything roles are computed from.
func (g *Generator) SetupWithManager(mgr ctrl.Manager) error {
	all := OnePass(everything)
	b := ctrl.NewControllerManagedBy(mgr).Named("vela-access").
		Watches(&rbacv1.ClusterRole{}, all, builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool {
			return o.GetLabels()[roles.LabelManaged] == "true"
		}))).
		Watches(&v1beta1.ComponentDefinition{}, all).
		Watches(&v1beta1.TraitDefinition{}, all).
		Watches(&v1beta1.PolicyDefinition{}, all).
		Watches(&v1beta1.WorkflowStepDefinition{}, all).
		Watches(&v1beta1.SourceDefinition{}, all).
		Watches(&v1alpha1.Project{}, all).
		Watches(&v1alpha1.Tenant{}, all).
		Watches(&v1alpha1.TenantPlane{}, all).
		Watches(&configv1alpha1.Config{}, all, builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool {
			return o.GetNamespace() == g.SystemNamespace && o.GetName() == roles.ConfigName
		}))).
		Watches(&corev1.Secret{}, all, builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool {
			_, ok := o.GetLabels()[clustercommon.LabelKeyClusterCredentialType]
			return ok && o.GetNamespace() == multicluster.ClusterGatewaySecretNamespace
		})))
	if g.WithPackages {
		b = b.Watches(&cuev1alpha1.Package{}, all)
	}
	if g.WithTemplates {
		b = b.Watches(&v1alpha1.ApplicationTemplate{}, all).Watches(&v1alpha1.ApplicationTemplateRevision{}, all)
	}
	if g.WithOperations {
		tmpl := &unstructured.Unstructured{}
		tmpl.SetGroupVersionKind(OperationTemplateGVK)
		b = b.Watches(tmpl, all)
	}
	return b.Complete(reconcile.Func(func(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
		return g.Reconcile(ctx, everything)
	}))
}
