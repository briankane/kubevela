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

package operation

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v1beta1/application"
	wfstep "github.com/oam-dev/kubevela/pkg/workflow/step"
)

// TemplatePath is where the API server sends OperationTemplates.
const TemplatePath = "/validating-core-oam-dev-v2alpha1-operationtemplates"

// The labels a WorkflowStepDefinition says where it runs with. One with neither runs anywhere.
const (
	labelStepScope            = "scope"
	labelStepScopePrefix      = "scope.oam.dev/"
	labelStepScopeOperation   = labelStepScopePrefix + "operation"
	labelStepScopeApplication = labelStepScopePrefix + "application"
)

// TemplateValidator admits an OperationTemplate only if its parameters and selector can be read, each step runs in
// operations, and its author may use each step: the invoker is asked about the template alone. In a project's
// namespace it is the project that must be allowed the steps, as for an Application. A step with no definition is
// refused: nobody would have been asked about it by the time it had one.
type TemplateValidator struct {
	Client client.Client
}

// Handle implements admission.Handler.
func (v *TemplateValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return admission.Allowed("")
	}
	tmpl := &v2alpha1.OperationTemplate{}
	if err := json.Unmarshal(req.Object.Raw, tmpl); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Update {
		old := &v2alpha1.OperationTemplate{}
		if err := json.Unmarshal(req.OldObject.Raw, old); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
		if equality.Semantic.DeepEqual(old.Spec, tmpl.Spec) {
			return admission.Allowed("")
		}
	}
	tmpl.Namespace = req.Namespace

	spec := field.NewPath("spec")
	var errs field.ErrorList
	if err := oamoperation.CheckParameters(tmpl.Spec.Parameters); err != nil {
		errs = append(errs, field.Invalid(spec.Child("parameters", "cue"), field.OmitValueType{}, err.Error()))
	}
	if s := tmpl.Spec.Attach.Selector; s != nil {
		if _, err := metav1.LabelSelectorAsSelector(s); err != nil {
			errs = append(errs, field.Invalid(spec.Child("attach", "selector"), field.OmitValueType{}, err.Error()))
		}
	}
	if s := tmpl.Spec.Attach.ClusterSelector; s != nil {
		if _, err := metav1.LabelSelectorAsSelector(s); err != nil {
			errs = append(errs, field.Invalid(spec.Child("attach", "clusterSelector"), field.OmitValueType{}, err.Error()))
		}
	}
	runAsErrs, err := v.runAs(ctx, req.UserInfo, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	errs = append(errs, runAsErrs...)
	stepErrs, warnings, err := v.steps(ctx, req.UserInfo, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if errs = append(errs, stepErrs...); len(errs) > 0 {
		return admission.Denied(errs.ToAggregate().Error())
	}
	return admission.Allowed("").WithWarnings(warnings...)
}

// runAs checks that tmpl's steps have someone to run as, and that whoever writes it may use the account it names, since
// the template decides what the account does. The verb is KubeVela's: it gives no access of its own.
func (v *TemplateValidator) runAs(ctx context.Context, author authnv1.UserInfo, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, error) {
	at := field.NewPath("spec", "runAs")
	if _, err := oamoperation.RunsAs(ctx, tmpl.Namespace, tmpl.Namespace, tmpl.Spec.RunAs, &v2alpha1.OperationInvoker{User: author.Username}); err != nil {
		return field.ErrorList{field.Forbidden(at, err.Error())}, nil
	}
	if err := oamoperation.CheckRequires(tmpl.Spec.RunAs); err != nil {
		return field.ErrorList{field.Invalid(at.Child("requires"), field.OmitValueType{}, err.Error())}, nil
	}
	if tmpl.Spec.RunAs == nil || tmpl.Spec.RunAs.ServiceAccountName == "" {
		return nil, nil
	}
	name := tmpl.Spec.RunAs.ServiceAccountName
	ok, err := auth.UserCan(ctx, v.Client, author, authzv1.ResourceAttributes{
		Verb: access.VerbUse, Version: "v1", Resource: "serviceaccounts", Namespace: tmpl.Namespace, Name: name,
	})
	if err != nil {
		return nil, err
	}
	if !ok {
		return field.ErrorList{field.Forbidden(at.Child("serviceAccountName"),
			fmt.Sprintf("%s may not use ServiceAccount %s/%s: no role they hold grants use on it", author.Username, tmpl.Namespace, name))}, nil
	}
	return nil, nil
}

func (v *TemplateValidator) steps(ctx context.Context, author authnv1.UserInfo, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, []string, error) {
	asProject, err := v.checkedAsProject(ctx, tmpl.Namespace)
	if err != nil {
		return nil, nil, err
	}
	var errs field.ErrorList
	var warnings []string
	reader, refuse := v.Client, func(errs field.ErrorList) field.ErrorList { return errs }
	if asProject {
		// Its steps sit at the same path in an Application, so the errors name them as the author wrote them.
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: tmpl.Namespace, Name: tmpl.Name},
			Spec: v1beta1.ApplicationSpec{Workflow: &v1beta1.Workflow{Steps: tmpl.Spec.Workflow.Steps}}}
		a := (&application.ValidatingHandler{Client: v.Client}).ValidateAccess(ctx, app)
		errs, warnings = a.Errs, a.Warnings
		reader, refuse = a.Client(), a.Refuse
	}
	ctx = oamutil.SetNamespaceInCtx(ctx, tmpl.Namespace)
	check := func(typ string, at *field.Path) error {
		resolved, err := appfile.ResolveType(ctx, reader, typ, types.TypeWorkflowStep)
		if err != nil {
			errs = append(errs, field.Invalid(at, typ, err.Error()))
			return nil
		}
		def := &v1beta1.WorkflowStepDefinition{}
		if err := oamutil.GetCapabilityDefinition(ctx, reader, def, resolved.Name, tmpl.Annotations); err != nil {
			if !apierrors.IsNotFound(err) {
				return err
			}
			if !wfstep.IsBuiltinWorkflowStepType(typ) {
				errs = append(errs, field.NotFound(at, typ))
			}
			return nil
		}
		if !runsInOperations(def.Labels) {
			errs = append(errs, field.Forbidden(at, fmt.Sprintf("WorkflowStepDefinition %s runs in Applications only", typ)))
		}
		if asProject {
			return nil
		}
		ok, err := appfile.UserCanGetDefinition(ctx, v.Client, author, "workflowstepdefinitions", resolved.Name, tmpl.Namespace)
		if err != nil {
			return err
		}
		if !ok {
			errs = append(errs, field.Forbidden(at, fmt.Sprintf("%s may not use WorkflowStepDefinition %s: they cannot get it", author.Username, typ)))
		}
		return nil
	}
	steps := field.NewPath("spec", "workflow", "steps")
	for i, s := range tmpl.Spec.Workflow.Steps {
		if err := check(s.Type, steps.Index(i).Child("type")); err != nil {
			return nil, nil, err
		}
		for j, sub := range s.SubSteps {
			if err := check(sub.Type, steps.Index(i).Child("subSteps").Index(j).Child("type")); err != nil {
				return nil, nil, err
			}
		}
	}
	return refuse(errs), warnings, nil
}

// checkedAsProject reports whether the access model decides what a template in namespace may use.
func (v *TemplateValidator) checkedAsProject(ctx context.Context, namespace string) (bool, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || access.AccessMode == access.ModeOff {
		return false, nil
	}
	m, err := tenancy.Lookup(ctx, v.Client, namespace)
	return m.IsProject() || m.Retired, err
}

// runsInOperations reads the scope labels of a WorkflowStepDefinition.
func runsInOperations(labels map[string]string) bool {
	if labels[labelStepScopeOperation] == "true" || strings.EqualFold(labels[labelStepScope], "Operation") {
		return true
	}
	return labels[labelStepScopeApplication] != "true" && !strings.EqualFold(labels[labelStepScope], "Application")
}
