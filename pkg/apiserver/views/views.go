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

// Package views answers, for a namespace's project, what it may use (KEP-2.38): definitions, package functions
// and destinations, asked through KEP-2.37's checker. Outside a project, or with --access-mode=off, it answers by the
// rules before tenants: everything in vela-system and the namespace.
package views

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	defv2alpha1 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"k8s.io/apimachinery/pkg/api/meta"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/definition/nsrestrict"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	addonutil "github.com/oam-dev/kubevela/pkg/utils/addon"
)

// LabelKind selects a Definition by its kind.
const LabelKind = "vela.oam.dev/kind"

// Views reads as the API server and answers for the namespace's project.
type Views struct {
	Client  client.Reader
	Decider access.Decider
	// Packages lists the packages there are, built-in and Package objects.
	Packages func(ctx context.Context) ([]roles.Package, error)
}

type scope struct {
	ns        string
	m         tenancy.Membership
	checked   bool
	authorize map[string]bool // local definition kinds, by DefinitionKind.Label without "definition"
	// nothing is a project's namespace the project does not hold: not yet, or no longer.
	nothing bool
	decider access.Decider
	// labels are the namespace's, for a definition restricted by selector.
	labels map[string]string
}

func (v *Views) scope(ctx context.Context, ns string) (scope, error) {
	m, err := tenancy.LookupOnHub(ctx, v.Client, ns)
	if err != nil {
		return scope{}, err
	}
	s := scope{ns: ns, m: m, decider: v.Decider, checked: m.IsProject() && access.AccessMode != access.ModeOff}
	var n corev1.Namespace
	switch err := v.Client.Get(hub(ctx), client.ObjectKey{Name: ns}, &n); {
	case err == nil:
		s.labels = n.Labels
	case !m.IsProject() && access.AccessMode != access.ModeOff, !apierrors.IsNotFound(err):
		return scope{}, err
	}
	// What a Tenant lets its projects author is checked where use is: under --access-mode.
	s.nothing = !m.IsProject() && access.AccessMode != access.ModeOff && (m.Retired || n.Labels[tenancy.LabelProject] != "")
	if l, ok := v.Decider.(access.Local); ok && s.checked {
		if s.decider, err = l.Holding(hub(ctx), m.Subject(), tenancy.ProjectNamespace(m.Project)); err != nil {
			return scope{}, err
		}
	}
	if s.checked {
		s.authorize = map[string]bool{}
		for _, k := range tenancy.LocalDefinitionKinds(m.Chain, m.Project) {
			s.authorize[string(k)] = true
		}
	}
	return s, nil
}

func (v *Views) may(ctx context.Context, s scope, group, resource, name string) (bool, string, error) {
	if !s.checked {
		return true, "", nil
	}
	d, err := s.decider.Decide(hub(ctx), access.Request{Subject: s.m.Subject(), Verb: access.VerbUse, Group: group, Resource: resource, Name: name,
		Namespace: tenancy.ProjectNamespace(s.m.Project)})
	if err != nil || !d.Allowed {
		return false, "", err
	}
	if d.Binding != "" {
		return true, d.Binding + " binds " + d.Role, nil
	}
	return true, d.Reason, nil
}

func hub(ctx context.Context) context.Context {
	return multicluster.ContextWithClusterName(ctx, multicluster.ClusterLocalName)
}

var definitionLists = []func() client.ObjectList{
	func() client.ObjectList { return &v1beta1.ComponentDefinitionList{} },
	func() client.ObjectList { return &v1beta1.TraitDefinitionList{} },
	func() client.ObjectList { return &v1beta1.PolicyDefinitionList{} },
	func() client.ObjectList { return &v1beta1.WorkflowStepDefinitionList{} },
	func() client.ObjectList { return &v1beta1.SourceDefinitionList{} },
}

// Definitions are the definitions the project in ns may use: hub ones it holds use on, and its own of the kinds
// its Tenant lets it author.
func (v *Views) Definitions(ctx context.Context, ns string) ([]views.Definition, error) {
	s, err := v.scope(ctx, ns)
	if err != nil || s.nothing {
		return nil, err
	}
	homes := []string{oam.SystemDefinitionNamespace}
	if ns != oam.SystemDefinitionNamespace {
		homes = append(homes, ns)
	}
	v2, err := v.v2Definitions(ctx, homes)
	if err != nil {
		return nil, err
	}
	var out []views.Definition
	for i, kind := range roles.DefinitionKinds {
		short := strings.TrimSuffix(kind.Label, "definition")
		for _, home := range homes {
			list := definitionLists[i]()
			if err := v.Client.List(hub(ctx), list, client.InNamespace(home), client.UnsafeDisableDeepCopy); err != nil {
				return nil, err
			}
			items, err := metaItems(list)
			if err != nil {
				return nil, err
			}
			for _, d := range v2[home] {
				if d.Spec.Role == roles.V2Role(kind.Resource) {
					items = append(items, d)
				}
			}
			for _, o := range items {
				if !nsrestrict.Allows(nsrestrict.Of(o), ns, s.labels) {
					continue
				}
				granted := ""
				if home == ns && home != oam.SystemDefinitionNamespace {
					if s.authorize != nil && !s.authorize[short] {
						continue
					}
					granted = "the project's own"
				} else {
					ok, why, err := v.may(ctx, s, "core.oam.dev", kind.Resource, access.QualifiedName(home, o.GetName()))
					if err != nil {
						return nil, err
					}
					if !ok {
						continue
					}
					granted = why
				}
				d, err := definition(o, short, home, ns, granted)
				if err != nil {
					return nil, err
				}
				if v2d, ok := o.(*defv2alpha1.Definition); ok && d.Spec.Description == "" {
					d.Spec.Description = v2Description(v2d)
				}
				out = append(out, d)
			}
		}
	}
	nameApart(out)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Spec.Kind != out[j].Spec.Kind {
			return kindRank(out[i].Spec.Kind) < kindRank(out[j].Spec.Kind)
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// v2Definitions are the Definitions 2.0 Definitions in each home; none where
// their CRD is absent.
func (v *Views) v2Definitions(ctx context.Context, homes []string) (map[string][]*defv2alpha1.Definition, error) {
	out := map[string][]*defv2alpha1.Definition{}
	for _, home := range homes {
		list := &defv2alpha1.DefinitionList{}
		if err := v.Client.List(hub(ctx), list, client.InNamespace(home), client.UnsafeDisableDeepCopy); err != nil {
			if meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err) {
				return out, nil
			}
			return nil, err
		}
		for i := range list.Items {
			out[home] = append(out[home], &list.Items[i])
		}
	}
	return out, nil
}

// v2Description is a Definition's description, as its header has it.
func v2Description(d *defv2alpha1.Definition) string {
	if d.Spec.Header == nil {
		return ""
	}
	var h struct {
		Description string `json:"description"`
	}
	_ = json.Unmarshal(d.Spec.Header.Raw, &h)
	return h.Description
}

// shownAnnotations are the annotations a view carries. Any other could hold the definition whole, as kubectl's
// last-applied-configuration does.
var shownAnnotations = []string{
	velatypes.AnnoDefinitionDescription, velatypes.AnnoDefinitionAlias, velatypes.AnnoDefinitionIcon, velatypes.AnnoDefinitionExampleURL,
	velatypes.AnnoDefinitionCrateFullName, velatypes.AnnoDefinitionCrateVersion, velatypes.AnnoDefinitionReplaces,
	oam.AnnotationDefinitionDeprecatedBy, oam.AnnotationAddonPendingReason, velaaccess.AnnotationCategory,
}

// definition is what ns is told of a definition: what it is, never its code.
func definition(o client.Object, kind, home, ns, granted string) (views.Definition, error) {
	raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(o)
	if err != nil {
		return views.Definition{}, err
	}
	str := func(path ...string) string {
		s, _, _ := unstructured.NestedString(raw, append([]string{"spec"}, path...)...)
		return s
	}
	labels := map[string]string{}
	for k, l := range o.GetLabels() {
		labels[k] = l
	}
	labels[LabelKind] = kind
	annotations := map[string]string{}
	for _, k := range shownAnnotations {
		if a, ok := o.GetAnnotations()[k]; ok {
			annotations[k] = a
		}
	}
	d := views.Definition{
		TypeMeta: metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "Definition"},
		ObjectMeta: metav1.ObjectMeta{Name: access.QualifiedName(home, o.GetName()), Namespace: ns,
			CreationTimestamp: o.GetCreationTimestamp(), Labels: labels, Annotations: annotations},
		Spec: views.DefinitionSpec{Kind: kind, Home: home, Name: o.GetName(), Module: o.GetLabels()[velatypes.LabelDefinitionCrate],
			APIVersion: str("apiVersion"), Version: str("version"),
			Category: o.GetAnnotations()[velaaccess.AnnotationCategory], Description: o.GetAnnotations()[velatypes.AnnoDefinitionDescription], Granted: granted},
	}
	d.Spec.Abstract, _, _ = unstructured.NestedBool(raw, "spec", "abstract")
	d.Spec.AppliesTo, _, _ = unstructured.NestedStringSlice(raw, "spec", "appliesToWorkloads")
	if w := (views.Workload{Type: str("workload", "type"), APIVersion: str("workload", "definition", "apiVersion"), Kind: str("workload", "definition", "kind")}); w != (views.Workload{}) {
		d.Spec.Workload = &w
	}
	for _, owner := range o.GetOwnerReferences() {
		if addon, ok := strings.CutPrefix(owner.Name, addonutil.AddonAppPrefix); ok {
			d.Spec.Addon = addon
			break
		}
	}
	return d, nil
}

// nameApart ends the names of definitions of different kinds that share one with their kind.
func nameApart(defs []views.Definition) {
	n := map[string]int{}
	for _, d := range defs {
		n[d.Name]++
	}
	for i := range defs {
		if n[defs[i].Name] > 1 {
			defs[i].Name += "." + defs[i].Spec.Kind
		}
	}
}

func kindRank(k string) int {
	for i, dk := range roles.DefinitionKinds {
		if strings.TrimSuffix(dk.Label, "definition") == k {
			return i
		}
	}
	return len(roles.DefinitionKinds)
}

// Schema is the parameter schema of a definition in home, as OpenAPI v3 JSON, or nil when none is stored.
func (v *Views) Schema(ctx context.Context, kind, home, name string) *runtime.RawExtension {
	var cm corev1.ConfigMap
	if err := v.Client.Get(hub(ctx), client.ObjectKey{Namespace: home, Name: kind + "-" + velatypes.CapabilityConfigMapNamePrefix + name}, &cm); err != nil {
		return nil
	}
	if s := cm.Data[velatypes.OpenapiV3JSONSchema]; s != "" {
		return &runtime.RawExtension{Raw: []byte(s)}
	}
	return nil
}

// PackageViews are the packages the project in ns may call functions of, each with only those functions. Pure
// computation needs no grant.
func (v *Views) PackageViews(ctx context.Context, ns string) ([]views.Package, error) {
	s, err := v.scope(ctx, ns)
	if err != nil || s.nothing {
		return nil, err
	}
	pkgs, err := v.Packages(ctx)
	if err != nil {
		return nil, err
	}
	var out []views.Package
	for _, p := range pkgs {
		var fns []views.Function
		for _, fn := range p.Functions {
			if fn.Effect != "none" {
				ok, _, err := v.may(ctx, s, roles.GroupCue, calls.ResourceFunctions, p.Path+"."+fn.Name)
				if err != nil {
					return nil, err
				}
				if !ok {
					continue
				}
			}
			fns = append(fns, views.Function{Name: fn.Name, Effect: fn.Effect, Groups: fn.Groups})
		}
		if len(fns) == 0 {
			continue
		}
		out = append(out, views.Package{TypeMeta: metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "Package"},
			ObjectMeta: metav1.ObjectMeta{Name: roles.PackageRoleSegment(p.Path), Namespace: ns},
			Spec:       views.PackageSpec{Path: p.Path, Functions: fns}})
	}
	return out, nil
}

// Destinations are where the project in ns may deploy: its own namespace on the hub, and the destinations its grants
// resolve to. A namespace that is no project's has only itself.
func (v *Views) Destinations(ctx context.Context, ns string) ([]views.Destination, error) {
	pairs := []string{multicluster.ClusterLocalName + "/" + ns}
	if m, err := tenancy.Lookup(hub(ctx), v.Client, ns); err == nil && m.Project != nil {
		pairs = append(pairs, m.Reach(ns)...)
	}
	clusters := v.clusters(ctx)
	seen := map[string]bool{}
	var out []views.Destination
	for _, t := range pairs {
		if seen[t] {
			continue
		}
		seen[t] = true
		cluster, env, _ := strings.Cut(t, "/")
		out = append(out, views.Destination{TypeMeta: metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "Destination"},
			ObjectMeta: metav1.ObjectMeta{Name: cluster + "." + env, Namespace: ns},
			Spec:       views.DestinationSpec{Cluster: cluster, Env: env, Alias: clusters[cluster].alias, Labels: clusters[cluster].labels}})
	}
	return out, nil
}

type clusterInfo struct {
	alias  string
	labels map[string]string
}

// clusters are the joined clusters' aliases, and those of their labels that the platform shows to projects.
func (v *Views) clusters(ctx context.Context) map[string]clusterInfo {
	out := map[string]clusterInfo{}
	var secrets corev1.SecretList
	if err := v.Client.List(hub(ctx), &secrets, client.InNamespace(multicluster.ClusterGatewaySecretNamespace)); err != nil {
		return out
	}
	shown := (&velaaccess.ConfigSource{Client: v.Client, SystemNamespace: oam.SystemDefinitionNamespace}).Get(hub(ctx)).VisibleClusterLabels
	for _, s := range secrets.Items {
		c := clusterInfo{alias: s.Annotations["cluster.core.oam.dev/cluster-alias"]}
		for _, k := range shown {
			if l, ok := s.Labels[k]; ok {
				if c.labels == nil {
					c.labels = map[string]string{}
				}
				c.labels[k] = l
			}
		}
		out[s.Name] = c
	}
	return out
}

func metaItems(list client.ObjectList) ([]client.Object, error) {
	var out []client.Object
	switch l := list.(type) {
	case *v1beta1.ComponentDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *v1beta1.TraitDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *v1beta1.PolicyDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *v1beta1.WorkflowStepDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	case *v1beta1.SourceDefinitionList:
		for i := range l.Items {
			out = append(out, &l.Items[i])
		}
	}
	return out, nil
}
