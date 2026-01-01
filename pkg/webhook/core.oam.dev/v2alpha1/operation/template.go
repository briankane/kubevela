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
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/cue/nesting"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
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
	labelStepScopeRollout     = labelStepScopePrefix + "cluster-rollout"
)

// TemplateValidator admits an OperationTemplate only if its parameters and selector can be read, each step runs in
// operations, and its author may use each step: the invoker is asked about the template alone. In a project's
// namespace it is the project that must be allowed the steps, as for an Application. A step with no definition is
// refused: nobody would have been asked about it by the time it had one.
//
// Its author must also hold the invoke verb on every template it dispatches, since whoever may invoke it needs no grant on
// those: otherwise wrapping a template would hand it out.
type TemplateValidator struct {
	Client  client.Client
	Decider access.Decider
	// NoRevisions is whether the hub keeps no ApplicationRevisions.
	NoRevisions bool
}

// Handle implements admission.Handler.
func (v *TemplateValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return admission.Allowed("")
	}
	// CUE's parser recurses once per level of nesting, and overflowing the stack takes the process down.
	if err := nesting.CheckJSONStrings(req.Object.Raw, nesting.MaxDepth); err != nil {
		return admission.Denied(err.Error())
	}
	if msg := tenancy.LocalDefinitionRefusal(ctx, v.Client, req, oamoperation.DefinitionKind); msg != "" {
		return admission.Denied(msg)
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
	if attach := &tmpl.Spec.Attach; attach.RunOnce {
		if oamoperation.Scope(attach) != v2alpha1.OperationAttachScopeApplication {
			errs = append(errs, field.Forbidden(spec.Child("attach", "runOnce"), "it is for scope Application"))
		}
		if attach.ClusterSelector != nil {
			errs = append(errs, field.Forbidden(spec.Child("attach", "clusterSelector"), "a template with runOnce runs in the hub"))
		}
	}
	if scope := oamoperation.Scope(&tmpl.Spec.Attach); tmpl.Spec.SuspendTargetReconciliation && scope != v2alpha1.OperationAttachScopeComponent && scope != v2alpha1.OperationAttachScopeApplication {
		errs = append(errs, field.Forbidden(spec.Child("suspendTargetReconciliation"), "it is for scope Component or Application"))
	}
	errs = append(errs, oamoperation.CheckHook(tmpl)...)
	if tmpl.Spec.Attach.Migration() != nil && v.NoRevisions {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "migrate"), "this hub keeps no ApplicationRevisions (--optimize-disable-application-revision), which say what type a component had"))
	}
	if other, err := oamoperation.MigratesAlso(ctx, v.Client, tmpl); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if other != "" {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "migrate"), fmt.Sprintf("OperationTemplate %s migrates the same type to the same one", other)))
	}
	if other, err := oamoperation.RemovesAlso(ctx, v.Client, tmpl); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if other != "" {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "remove"), fmt.Sprintf("OperationTemplate %s runs when %s is removed", other, oamoperation.RemovalOf(&tmpl.Spec.Attach))))
	}
	anyAlso, err := oamoperation.RemovesAnyAlso(ctx, v.Client, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if up := tmpl.Spec.Attach.Upgrade(); up != nil && up.Addon != "" && v.NoRevisions {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "upgrade"), "this hub keeps no ApplicationRevisions (--optimize-disable-application-revision), which say what version an addon had"))
	}
	if other, err := oamoperation.UpgradesAlso(ctx, v.Client, tmpl); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if other != "" {
		errs = append(errs, field.Forbidden(spec.Child("attach", "hook", "upgrade"), fmt.Sprintf("OperationTemplate %s is for some of the same upgrades of %s", other, oamoperation.UpgradesWhat(&tmpl.Spec.Attach))))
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
	dispatchErrs, told, err := v.dispatches(ctx, req.UserInfo, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	warnings = append(warnings, told...)
	if anyAlso != "" {
		every := "Application"
		if oamoperation.Scope(&tmpl.Spec.Attach) == v2alpha1.OperationAttachScopeCluster {
			every = "cluster"
		}
		warnings = append(warnings, fmt.Sprintf("OperationTemplate %s is for the removal of every %s too, so each one that is deleted is held until one of the two is gone or says which it is for", anyAlso, every))
	}
	if errs = append(append(errs, stepErrs...), dispatchErrs...); len(errs) > 0 {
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

// dispatches checks tmpl's dispatch steps, and that author may invoke each template they name.
func (v *TemplateValidator) dispatches(ctx context.Context, author authnv1.UserInfo, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, []string, error) {
	refuse := func(err error) (field.ErrorList, []string, error) {
		if wrong := (*oamoperation.DispatchError)(nil); errors.As(err, &wrong) {
			return field.ErrorList{field.Forbidden(stepPath(wrong.Dispatch), wrong.Error())}, nil, nil
		}
		return nil, nil, err
	}
	if err := oamoperation.CheckDispatches(&tmpl.Spec); err != nil {
		return refuse(err)
	}
	dispatches, err := oamoperation.Dispatches(&tmpl.Spec)
	if err != nil || len(dispatches) == 0 {
		return refuse(err)
	}
	for _, d := range dispatches {
		if naming.DefinitionNameOf(d.Template) == tmpl.Name {
			return refuse(&oamoperation.DispatchError{Dispatch: d, Why: "dispatches this same template, which would never end"})
		}
	}
	reached, err := oamoperation.Reach(ctx, v.Client, tmpl)
	if err != nil {
		return refuse(err)
	}
	if slices.ContainsFunc(reached, func(t *v2alpha1.OperationTemplate) bool { return t.Namespace == tmpl.Namespace && t.Name == tmpl.Name }) {
		return field.ErrorList{field.Forbidden(field.NewPath("spec", "workflow", "steps"), "a template that it dispatches dispatches this one again, which would never end")}, nil, nil
	}
	ask, err := oamoperation.AskerFor(ctx, v.Client, v.Decider, tmpl.Namespace, access.Subject{User: author.Username, Groups: author.Groups})
	if err != nil {
		return nil, nil, err
	}
	var errs field.ErrorList
	var warnings []string
	for _, d := range dispatches {
		child, err := oamoperation.FindTemplate(ctx, v.Client, tmpl.Namespace, d.Template)
		if err != nil {
			return nil, nil, err
		}
		qualified := access.QualifiedName(child.Namespace, child.Name)
		ok, err := ask(access.VerbInvoke, "operationtemplates", qualified)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			why := fmt.Sprintf("dispatches OperationTemplate %s/%s, and %s may not invoke it: no role they hold grants invoke on operationtemplates %s in %s",
				child.Namespace, child.Name, author.Username, qualified, tmpl.Namespace)
			if hide, err := untold(ctx, v.Client, tmpl.Namespace, child); err != nil {
				return nil, nil, err
			} else if hide {
				klog.InfoS("OperationTemplate refused, answered as not found", "operationTemplate", klog.KObj(tmpl), "reason", why)
				why = fmt.Sprintf("dispatches OperationTemplate %s, and there is none in %s or %s", d.Template, tmpl.Namespace, oam.SystemDefinitionNamespace)
			}
			errs = append(errs, field.Forbidden(stepPath(d), "step "+d.Step+" "+why))
			continue
		}
		below, err := oamoperation.Reach(ctx, v.Client, child)
		if err != nil {
			return refuse(err)
		}
		for _, t := range append([]*v2alpha1.OperationTemplate{child}, below...) {
			if worst, err := irreversible(t); err != nil {
				return nil, nil, err
			} else if worst && !saysIrreversible(tmpl, d) {
				warnings = append(warnings, fmt.Sprintf("step %s dispatches OperationTemplate %s, which has an Irreversible step: whoever invokes this one needs operate-irreversible for it, so say so with meta.impact on the step",
					d.Step, d.Template))
				break
			}
		}
	}
	errs, told := underMode(errs)
	return errs, append(warnings, told...), nil
}

func stepPath(d oamoperation.Dispatch) *field.Path {
	at := field.NewPath("spec", "workflow", "steps").Index(d.Index)
	if d.Sub >= 0 {
		at = at.Child("subSteps").Index(d.Sub)
	}
	return at.Child("properties")
}

func saysIrreversible(tmpl *v2alpha1.OperationTemplate, d oamoperation.Dispatch) bool {
	step := tmpl.Spec.Workflow.Steps[d.Index]
	meta := step.Meta
	if d.Sub >= 0 && step.SubSteps[d.Sub].Meta != nil {
		meta = step.SubSteps[d.Sub].Meta
	}
	return meta != nil && meta.Impact == oamv1alpha1.StepImpactIrreversible
}

func (v *TemplateValidator) steps(ctx context.Context, author authnv1.UserInfo, tmpl *v2alpha1.OperationTemplate) (field.ErrorList, []string, error) {
	asProject, err := v.checkedAsProject(ctx, tmpl.Namespace)
	if err != nil {
		return nil, nil, err
	}
	var errs field.ErrorList
	var warnings []string
	reader := v.Client
	// Its steps sit at the same path in an Application, so the errors name them as the author wrote them.
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: tmpl.Namespace, Name: tmpl.Name, Annotations: tmpl.Annotations},
		Spec: v1beta1.ApplicationSpec{Workflow: &v1beta1.Workflow{Mode: tmpl.Spec.Workflow.Mode, Steps: tmpl.Spec.Workflow.Steps}}}
	for _, s := range tmpl.Spec.Sources {
		app.Spec.Sources = append(app.Spec.Sources, v1beta1.ApplicationSource{Name: s.Name, Type: s.Type, Properties: s.Properties})
	}
	if asProject {
		a := (&application.ValidatingHandler{Client: v.Client}).ValidateAccess(ctx, app)
		if len(a.Errs) > 0 {
			return a.Errs, a.Warnings, nil
		}
		reader, warnings = a.Client(), a.Warnings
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
			errs = append(errs, field.Forbidden(at, fmt.Sprintf("WorkflowStepDefinition %s does not run in Operations", typ)))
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
	sourceErrs, err := v.sources(ctx, reader, author, tmpl, asProject)
	if err != nil {
		return nil, nil, err
	}
	errs = append(errs, sourceErrs...)
	errs = append(errs, (&application.ValidatingHandler{Client: reader}).ValidateOperationSteps(ctx, app, oamoperation.StepContext(&tmpl.Spec))...)
	errs = append(errs, oamoperation.CheckConditions(&tmpl.Spec)...)
	if approval := tmpl.Spec.Approval; approval != nil {
		errs = append(errs, checkBefore(approval.Before, tmpl.Spec.Workflow.Steps)...)
		errs = append(errs, (&application.ValidatingHandler{Client: reader}).ValidateApprovalRules(ctx, approval.Rules, oamoperation.StepContext(&tmpl.Spec))...)
	}
	return errs, warnings, nil
}

// checkBefore checks that before, where an approval holds the run, is a step the run can be held at.
func checkBefore(before string, steps []oamv1alpha1.WorkflowStep) field.ErrorList {
	if before == "" {
		return nil
	}
	at := field.NewPath("spec", "approval", "before")
	for _, s := range steps {
		if before == s.Name {
			return nil
		}
		if slices.ContainsFunc(s.SubSteps, func(sub oamv1alpha1.WorkflowStepBase) bool { return sub.Name == before }) {
			return field.ErrorList{field.Invalid(at, before, fmt.Sprintf("it is inside step %s, which waits as a whole: name that", s.Name))}
		}
	}
	return field.ErrorList{field.NotFound(at, before)}
}

// sources checks that each source of tmpl has a SourceDefinition, which its author may use.
func (v *TemplateValidator) sources(ctx context.Context, reader client.Client, author authnv1.UserInfo, tmpl *v2alpha1.OperationTemplate, asProject bool) (field.ErrorList, error) {
	var errs field.ErrorList
	for i, s := range tmpl.Spec.Sources {
		at := field.NewPath("spec", "sources").Index(i).Child("type")
		resolved, err := appfile.ResolveType(ctx, reader, s.Type, types.TypeSource)
		if err != nil {
			errs = append(errs, field.Invalid(at, s.Type, err.Error()))
			continue
		}
		if err := oamutil.GetCapabilityDefinition(ctx, reader, &v1beta1.SourceDefinition{}, resolved.Name, tmpl.Annotations); err != nil {
			if !apierrors.IsNotFound(err) {
				return nil, err
			}
			errs = append(errs, field.NotFound(at, s.Type))
			continue
		}
		if asProject {
			continue
		}
		ok, err := appfile.UserCanGetDefinition(ctx, v.Client, author, "sourcedefinitions", resolved.Name, tmpl.Namespace)
		if err != nil {
			return nil, err
		}
		if !ok {
			errs = append(errs, field.Forbidden(at, fmt.Sprintf("%s may not use SourceDefinition %s: they cannot get it", author.Username, s.Type)))
		}
	}
	return errs, nil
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
	return labels[labelStepScopeApplication] != "true" && labels[labelStepScopeRollout] != "true" && !strings.EqualFold(labels[labelStepScope], "Application")
}
