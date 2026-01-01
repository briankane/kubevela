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
	"errors"
	"fmt"

	admissionv1 "k8s.io/api/admission/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	apiequality "k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const applicationTemplates = "applicationtemplates"

var templatePath = field.NewPath("spec", "template")

// templateShape refuses what an Application may not say beside a template.
func templateShape(app *v1beta1.Application) field.ErrorList {
	var errs field.ErrorList
	spec := field.NewPath("spec")
	for i, t := range app.Spec.Triggers {
		if t.FromTemplate {
			errs = append(errs, field.Forbidden(spec.Child("triggers").Index(i).Child("fromTemplate"), "is KubeVela's to set"))
		}
	}
	if app.Spec.Template == nil {
		if app.Spec.Parameters != nil {
			errs = append(errs, field.Forbidden(spec.Child("parameters"), "are for an Application made from a template"))
		}
		return errs
	}
	const theirs = "are the template's, in an Application made from one: put others in another Application"
	if len(app.Spec.Components) > 0 {
		errs = append(errs, field.Forbidden(spec.Child("components"), theirs))
	}
	if len(app.Spec.Sources) > 0 {
		errs = append(errs, field.Forbidden(spec.Child("sources"), theirs))
	}
	if app.Spec.Workflow != nil {
		errs = append(errs, field.Forbidden(spec.Child("workflow"), "is the template's, in an Application made from one"))
	}
	for i, p := range app.Spec.Policies {
		if p.Type != v1alpha1.TopologyPolicyType {
			errs = append(errs, field.Forbidden(spec.Child("policies").Index(i).Child("type"),
				"an Application made from a template says where it goes, with topology policies: the others are the template's"))
		}
	}
	return errs
}

// expandTemplate replaces app, and the stored oldApp of an update, with copies as their template makes them, for the rest
// of validation to judge. Whoever asks and the project must be let use the template before anything is said of it. done is
// set for an update that leaves the spec alone while the template cannot be rendered: a finalizer or a label still changes.
func (h *ValidatingHandler) expandTemplate(ctx context.Context, app, oldApp *v1beta1.Application, req admission.Request) (newer, older *v1beta1.Application, done bool, errs field.ErrorList) {
	newer, older = app, oldApp
	if errs := templateShape(app); len(errs) > 0 {
		return newer, older, false, errs
	}
	unchanged := oldApp != nil && apiequality.Semantic.DeepEqual(app.Spec, oldApp.Spec)
	if app.Spec.Template != nil {
		if !unchanged {
			if errs := h.refuseTemplate(ctx, app, req); len(errs) > 0 {
				return newer, older, false, errs
			}
		}
		newer = app.DeepCopy()
		if err := apptemplate.Expand(ctx, h.Client, newer); err != nil {
			if unchanged {
				klog.InfoS("not validated: its spec is as it was, and its template cannot be rendered", "app", klog.KObj(app), "err", err)
				return app, oldApp, true, nil
			}
			path := templatePath
			if errors.Is(err, apptemplate.ErrParameters) {
				path = field.NewPath("spec", "parameters")
			}
			return newer, older, false, field.ErrorList{field.Invalid(path, app.Spec.Template.Name, err.Error())}
		}
	}
	if oldApp != nil && oldApp.Spec.Template != nil {
		expanded := oldApp.DeepCopy()
		if err := apptemplate.Expand(ctx, h.Client, expanded); err == nil {
			older = expanded
		}
	}
	return newer, older, false, nil
}

// atWritten is errs and warnings on an expanded app, pointing at what its author wrote.
func atWritten(app *v1beta1.Application, errs field.ErrorList, warnings []string) (field.ErrorList, []string) {
	if app.Spec.Template == nil {
		return errs, warnings
	}
	outErrs := make(field.ErrorList, 0, len(errs))
	for _, e := range errs {
		moved := *e
		moved.Field = app.Spec.WrittenPath(e.Field)
		outErrs = append(outErrs, &moved)
	}
	outWarnings := make([]string, 0, len(warnings))
	for _, w := range warnings {
		outWarnings = append(outWarnings, app.Spec.WrittenPath(w))
	}
	return outErrs, outWarnings
}

// ExpandTemplate is app as its template makes it, checked as on a write, for a render that no write comes with.
func (h *ValidatingHandler) ExpandTemplate(ctx context.Context, app *v1beta1.Application) (*v1beta1.Application, field.ErrorList) {
	expanded, _, _, errs := h.expandTemplate(ctx, app, nil, admission.Request{})
	return expanded, errs
}

// refuseTemplate refuses a template that whoever asks, or the project, may not use, before it is looked for, so a refusal
// says nothing of whether it is there. A project under a ceiling is told only that it is not.
func (h *ValidatingHandler) refuseTemplate(ctx context.Context, app *v1beta1.Application, req admission.Request) field.ErrorList {
	ref := app.Spec.Template
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.ValidateDefinitionPermissions) &&
		(req.Operation == admissionv1.Create || req.Operation == admissionv1.Update) {
		ok, err := auth.UserCan(ctx, h.Client, req.UserInfo, authorizationv1.ResourceAttributes{Verb: "get", Group: v1alpha1.Group,
			Version: v1alpha1.Version, Resource: applicationTemplates, Namespace: oam.SystemDefinitionNamespace, Name: ref.Name})
		if err != nil {
			return field.ErrorList{field.InternalError(templatePath, err)}
		}
		if !ok {
			return field.ErrorList{field.Forbidden(templatePath, fmt.Sprintf("user %q cannot get template %s", req.UserInfo.Username, ref.Name))}
		}
	}
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || access.AccessMode != access.ModeEnforce {
		return nil // under audit, ValidateAccess warns of it
	}
	m, err := tenancy.Lookup(ctx, h.Client, app.Namespace)
	if err != nil {
		return field.ErrorList{field.InternalError(templatePath, err)}
	}
	if !m.IsProject() {
		return nil
	}
	refused := h.templateRefusals(ctx, app, m, access.Checker{Decider: access.Logged(access.Local{Reader: h.Client})})
	if len(refused) == 0 {
		return nil
	}
	if r := refused[0]; r.failed || !tenancy.Limited(m.Chain) {
		return field.ErrorList{r.err}
	}
	klog.InfoS("template refused, answered as not published", "app", klog.KObj(app), "reason", refused[0].err.Detail)
	return field.ErrorList{field.Invalid(templatePath, ref.Name, apptemplate.NotPublished{Name: ref.Name, Version: ref.Version}.Error())}
}

// templateRefusals is what access makes of an Application made from a template: its project needs the use of the template,
// and not of the definitions in it, which are used as the template's home.
func (h *ValidatingHandler) templateRefusals(ctx context.Context, app *v1beta1.Application, m tenancy.Membership, checker access.Checker) []accessRefusal {
	name := app.Spec.Template.Name
	msg, err := checker.Use(ctx, m.Subject(), tenancy.ProjectNamespace(m.Project), v1alpha1.Group, applicationTemplates,
		access.QualifiedName(oam.SystemDefinitionNamespace, name))
	if err != nil {
		return []accessRefusal{{err: field.InternalError(templatePath, err), failed: true}}
	}
	if msg == "" {
		return nil
	}
	return []accessRefusal{{err: field.Forbidden(templatePath, fmt.Sprintf("project %s may not use template %s: %s", tenancy.ProjectRef(m.Project), name, msg)),
		kind: "template", uses: name}}
}
