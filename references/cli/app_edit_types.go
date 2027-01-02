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
package cli

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/pkg/errors"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wftypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	pkgdef "github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/appliesto"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/appedit"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/filters"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
)

// definitionPart is a kind of definition that a part of an Application is of.
type definitionPart struct {
	// what it is called, which is what its schemas are named after too.
	what, kind string
	cap        types.CapType
	empty      func() client.Object
}

var (
	partComponent = definitionPart{"component", v1beta1.ComponentDefinitionKind, types.TypeComponentDefinition, func() client.Object { return &v1beta1.ComponentDefinition{} }}
	partTrait     = definitionPart{"trait", v1beta1.TraitDefinitionKind, types.TypeTrait, func() client.Object { return &v1beta1.TraitDefinition{} }}
	partStep      = definitionPart{"workflowstep", v1beta1.WorkflowStepDefinitionKind, types.TypeWorkflowStep, func() client.Object { return &v1beta1.WorkflowStepDefinition{} }}
	partPolicy    = definitionPart{"policy", v1beta1.PolicyDefinitionKind, types.TypePolicy, func() client.Object { return &v1beta1.PolicyDefinition{} }}
)

// says is what a person calls it.
func (p definitionPart) says() string { return strings.TrimPrefix(p.what, "workflow") }

// appDefinition is a definition the project may use.
type appDefinition struct {
	unstructured.Unstructured
	// typ is what an Application writes as the type.
	typ string
}

// definitions are those the project may use, its own before the hub's of the same name.
func (r *appEditor) definitions(ctx context.Context) ([]appDefinition, error) {
	if r.defs != nil {
		return r.defs, nil
	}
	seen := map[string]bool{}
	add := func(d unstructured.Unstructured) {
		if key := d.GetKind() + "/" + d.GetName(); !seen[key] {
			seen[key] = true
			typ, ok := pkgdef.CrateReference(&d)
			if !ok {
				typ = d.GetName()
			}
			r.defs = append(r.defs, appDefinition{d, typ})
		}
	}
	told, served, err := projectDefinitions(ctx, r.from, r.ns)
	if err != nil {
		return nil, err
	}
	for _, own := range []bool{true, false} {
		for _, d := range told {
			if own == (d.Object.GetNamespace() != types.DefaultKubeVelaNS) {
				add(d.Object)
			}
		}
	}
	if served {
		return r.defs, nil
	}
	for _, ns := range slices.Compact([]string{r.ns, types.DefaultKubeVelaNS}) {
		for _, of := range []definitionPart{partComponent, partTrait, partPolicy, partStep} {
			list := &unstructured.UnstructuredList{}
			list.SetGroupVersionKind(v1beta1.SchemeGroupVersion.WithKind(of.kind + "List"))
			err := r.hub.List(ctx, list, client.InNamespace(ns))
			if kerrors.IsForbidden(err) && ns != types.DefaultKubeVelaNS {
				continue // the hub's may still be read
			}
			if kerrors.IsForbidden(err) {
				return nil, ui.Exit(ui.CodeNotPermitted, "%w", errNoDefinitions())
			}
			if err != nil {
				return nil, err
			}
			for _, d := range list.Items {
				d.SetKind(of.kind)
				add(d)
			}
		}
	}
	return r.defs, nil
}

// notUsable says why nothing new may be of the definition d, or is "".
func notUsable(d *unstructured.Unstructured) string {
	switch {
	case filters.IsAbstract(*d):
		return "is only for other definitions to extend"
	case oam.LifecycleOf(d.GetLabels(), d.GetAnnotations()).Retired:
		return "is retired"
	case d.GetLabels()[oam.LabelAddonPending] != "":
		return "comes with the addon " + strings.TrimPrefix(d.GetLabels()[oam.LabelAddonPending], "addon-") + ", which is still being enabled"
	}
	return ""
}

// typeOptions are the types that something new may be of. Where a trait is for a component, on is the component's type.
func (r *appEditor) typeOptions(ctx context.Context, of definitionPart, on string) ([]ui.Option, error) {
	defs, err := r.definitions(ctx)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(defs, func(d appDefinition) bool {
		return on != "" && d.GetKind() == partComponent.kind && appedit.SameType(d.typ, on)
	})
	var out []ui.Option
	for _, d := range defs {
		life := oam.LifecycleOf(d.GetLabels(), d.GetAnnotations())
		if d.GetKind() != of.kind || notUsable(&d.Unstructured) != "" || life.Deprecated && !life.Permitted || d.GetAnnotations()[oam.AnnotationAddonPendingReason] != "" {
			continue
		}
		if i >= 0 && !r.appliesTo(d, defs[i], on) {
			continue
		}
		if of.kind == partStep.kind && d.typ == wftypes.WorkflowStepTypeStepGroup {
			continue // which --group makes
		}
		out = append(out, ui.Option{Value: d.typ, Note: d.GetAnnotations()[types.AnnoDefinitionDescription]})
	}
	slices.SortFunc(out, func(a, b ui.Option) int { return strings.Compare(a.Value, b.Value) })
	return out, nil
}

// appliesTo is whether a trait may go on a component of the type on, as far as can be told here. KubeVela has the last word.
func (r *appEditor) appliesTo(trait, component appDefinition, on string) bool {
	workloads, _, _ := unstructured.NestedStringSlice(trait.Object, "spec", "appliesToWorkloads")
	if workload := workloadOf(r.hub, component.Unstructured); strings.Contains(workload, ".") && !appliesto.Allows(workloads, workload) {
		return false
	}
	components, _, _ := unstructured.NestedStringSlice(trait.Object, "spec", "appliesToComponents")
	extends, _, _ := unstructured.NestedString(component.Object, "spec", "extends")
	return extends != "" || appliesto.AllowsComponent(components, on, component.GetName())
}

// pickType is typ, or the type picked of those there are, which is then given as --type.
func (r *appEditor) pickType(ctx context.Context, of definitionPart, typ string) (string, error) {
	if typ == "" {
		options, err := r.typeOptions(ctx, of, "")
		if err != nil {
			return "", err
		}
		if typ, err = r.Pick(ctx, "type", "", options); err != nil {
			return "", err
		}
		if err := r.cmd.Flags().Set("type", typ); err != nil {
			return "", err
		}
		r.picked = true
	}
	return typ, nil
}

// formOf is the form of the definition that typ names, at the version it is pinned to. It has no fields for a definition whose
// parameters nothing describes.
func (r *appEditor) formOf(ctx context.Context, of definitionPart, typ string) (uischema.UISchema, error) {
	defCtx := oamutil.SetNamespaceInCtx(ctx, r.ns)
	def := of.empty()
	name, err := appfile.ResolveCrateType(defCtx, r.hub, typ, of.cap)
	if err == nil {
		err = oamutil.GetCapabilityDefinition(defCtx, r.hub, def, name, r.app.Annotations)
	}
	if kerrors.IsForbidden(err) {
		return r.toldForm(ctx, of, typ)
	}
	if kerrors.IsNotFound(err) || meta.IsNoMatchError(err) {
		return nil, r.noType(ctx, of, typ)
	}
	if err != nil {
		return nil, err
	}
	at := form.Definition{Type: of.what, Name: def.GetName(), Namespace: def.GetNamespace()}
	if at.Name == "" {
		at.Name, _, _ = strings.Cut(name, "@")
	}
	pinned, err := oamutil.PinnedDefinitionRevision(defCtx, r.hub, of.empty(), name, r.app.Annotations)
	if err != nil {
		return nil, err
	}
	if pinned != nil {
		at.Version = strings.TrimPrefix(pinned.Name, at.Name+"-")
	}
	resolved, err := form.Resolve(ctx, r.hub, at)
	switch {
	case kerrors.IsForbidden(err):
		return r.toldForm(ctx, of, typ)
	case errors.Is(err, form.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	}
	return resolved.UISchema, nil
}

// toldForm is formOf for somebody who may not read the definition, as the hub tells the project of it.
func (r *appEditor) toldForm(ctx context.Context, of definitionPart, typ string) (uischema.UISchema, error) {
	defs, served, err := projectDefinitions(ctx, r.from, r.ns)
	if err != nil {
		return nil, err
	}
	if !served {
		return nil, ui.Exit(ui.CodeNotPermitted, "%w", errNoDefinitions())
	}
	base, version, _ := strings.Cut(typ, "@")
	i := -1
	for _, d := range named(defs, base) {
		if d.Object.GetKind() == of.kind {
			i = slices.IndexFunc(defs, func(all projectDefinition) bool { return all.view == d.view })
			break
		}
	}
	if i < 0 {
		return nil, r.noType(ctx, of, typ)
	}
	if version != "" {
		r.Notef("You may not read the versions of %s, so this goes by its newest.", base)
	}
	view, err := getView(ctx, r.from, r.ns, defs[i].view)
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(view.Object["spec"])
	var told struct {
		Schema json.RawMessage `json:"schema"`
		Form   struct {
			Parameters uischema.UISchema `json:"parameters"`
		} `json:"form"`
	}
	if err := json.Unmarshal(raw, &told); err != nil {
		return nil, errors.Wrapf(err, "the parameters of %s can't be read", typ)
	}
	if len(told.Form.Parameters) > 0 || len(told.Schema) == 0 {
		return told.Form.Parameters, nil
	}
	api := &openapi3.Schema{}
	if err := api.UnmarshalJSON(told.Schema); err != nil {
		return nil, errors.Wrapf(err, "the parameters of %s can't be read", typ)
	}
	return form.FromOpenAPI(api), nil
}

// noType says that there is no type of that name, and which are close to it.
func (r *appEditor) noType(ctx context.Context, of definitionPart, typ string) error {
	says := "there is no " + of.says() + " type " + typ + " that " + r.ns + " may use"
	base, _, _ := strings.Cut(typ, "@")
	if options, err := r.typeOptions(ctx, of, ""); err == nil {
		var close []string
		for _, o := range options {
			if strings.HasSuffix(o.Value, "/"+base) || strings.HasPrefix(o.Value, base) || strings.HasPrefix(base, o.Value) {
				close = append(close, o.Value)
			}
		}
		if len(close) > 0 {
			return ui.Usagef("%s: did you mean %s?", says, strings.Join(close, " or "))
		}
	}
	return ui.Usagef("%s", says)
}

// checkUsable refuses a type that nothing new may be of, before its parameters are asked for.
func (r *appEditor) checkUsable(ctx context.Context, of definitionPart, typ string) error {
	defs, err := r.definitions(ctx)
	if err != nil {
		return nil //nolint:nilerr // KubeVela refuses it when it is saved
	}
	for _, d := range defs {
		if d.GetKind() != of.kind || !appedit.SameType(d.typ, typ) {
			continue
		}
		if why := notUsable(&d.Unstructured); why != "" {
			return errors.Errorf("the %s type %s %s", of.says(), typ, why)
		}
		return nil
	}
	return nil
}
