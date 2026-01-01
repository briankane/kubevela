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

// Package clusterplane holds whoever writes a ClusterPlane with triggers to what they may start themselves, and refuses a
// workflow with a step that would always be skipped.
package clusterplane

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	authzv1 "k8s.io/api/authorization/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/stepif"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

// ValidatingPath is where the API server sends ClusterPlanes and ClusterPlaneRevisions.
const ValidatingPath = "/validating-core-oam-dev-v1beta1-clusterplanes"

const revisionKind = "ClusterPlaneRevision"

// Register serves ValidatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: New(mgr.GetClient())})
}

// New is a Validator that reads with cli.
func New(cli client.Client) *Validator {
	return &Validator{Client: cli, Self: &operation.Self{Client: cli}, Decider: access.Logged(access.Review{Client: cli})}
}

// Validator refuses triggers from somebody who may not use the ServiceAccount each names or invoke its template, since those
// decide what is done and as whom. It refuses a workflow with a step whose if would always have it skipped. Each is checked
// where it or the version the plane is published at changes, and in a revision that KubeVela did not write as it is made.
type Validator struct {
	Client  client.Client
	Decider access.Decider
	Self    *operation.Self
}

// Handle implements admission.Handler.
func (v *Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return admission.Allowed("")
	}
	at, changed, err := v.changed(ctx, req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if err := stepif.CheckFilled(at.Child("workflow"), changed.Workflow).ToAggregate(); err != nil {
		return admission.Denied(err.Error())
	}
	return v.Triggers(ctx, req, at.Child("triggers"), changed.Triggers)
}

// Triggers refuses those of triggers, which are at path, that whoever made req may not have.
func (v *Validator) Triggers(ctx context.Context, req admission.Request, path *field.Path, triggers []v1beta1.ClusterPlaneTrigger) admission.Response {
	runs := make([]Run, len(triggers))
	for i, t := range triggers {
		runs[i] = Run{At: path.Index(i).Child("operation"), Template: t.Operation.Template, ServiceAccountName: t.Operation.ServiceAccountName}
	}
	return v.Runs(ctx, req, runs)
}

// Run is a template that KubeVela is to run as a ServiceAccount, and where that is said.
type Run struct {
	At                           *field.Path
	Template, ServiceAccountName string
}

// Runs refuses those of runs that whoever made req may not have.
func (v *Validator) Runs(ctx context.Context, req admission.Request, runs []Run) admission.Response {
	var errs field.ErrorList
	var warnings []string
	for _, run := range runs {
		ok, err := auth.UserCan(ctx, v.Client, req.UserInfo, authzv1.ResourceAttributes{
			Verb: access.VerbUse, Version: "v1", Resource: "serviceaccounts", Namespace: req.Namespace, Name: run.ServiceAccountName})
		if err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		if !ok {
			errs = append(errs, field.Forbidden(run.At.Child("serviceAccountName"),
				fmt.Sprintf("%s may not use ServiceAccount %s/%s: no role they hold grants use on it", req.UserInfo.Username, req.Namespace, run.ServiceAccountName)))
		}
		refused, err := v.template(ctx, req, run.At.Child("template"), run.Template)
		if err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		if refused != nil && refused.Type == field.ErrorTypeForbidden && access.AccessMode == access.ModeAudit {
			warnings = append(warnings, "--access-mode=enforce would refuse "+refused.Error())
		} else if refused != nil {
			errs = append(errs, refused)
		}
	}
	if len(errs) > 0 {
		resp := admission.Denied(errs.ToAggregate().Error()).WithWarnings(warnings...)
		resp.Result.Details = &metav1.StatusDetails{}
		for _, e := range errs {
			resp.Result.Details.Causes = append(resp.Result.Details.Causes, metav1.StatusCause{Type: metav1.CauseType(e.Type), Field: e.Field, Message: e.ErrorBody()})
		}
		return resp
	}
	return admission.Allowed("").WithWarnings(warnings...)
}

// changed has the triggers and the workflow that req has to be checked for, and where the plane they are of is.
func (v *Validator) changed(ctx context.Context, req admission.Request) (at *field.Path, of v1beta1.ClusterPlaneSpec, err error) {
	at = field.NewPath("spec")
	if req.Kind.Kind == revisionKind {
		rev := &v1beta1.ClusterPlaneRevision{}
		if err := json.Unmarshal(req.Object.Raw, rev); err != nil || req.Operation != admissionv1.Create || len(rev.Spec.Plane.Triggers) == 0 && rev.Spec.Plane.Workflow == nil {
			return at, of, err
		}
		if self, err := v.Self.Is(ctx, req.UserInfo); err != nil || self {
			return at, of, err
		}
		return at.Child("plane"), rev.Spec.Plane, nil
	}
	next, was := &v1beta1.ClusterPlane{}, &v1beta1.ClusterPlane{}
	if err := json.Unmarshal(req.Object.Raw, next); err != nil {
		return at, of, err
	}
	of = next.Spec
	if req.Operation == admissionv1.Update {
		if err := json.Unmarshal(req.OldObject.Raw, was); err != nil {
			return at, of, err
		}
		if version := v1alpha1.AnnotationPlaneVersion; was.Annotations[version] != next.Annotations[version] {
			return at, of, nil
		}
		if equality.Semantic.DeepEqual(was.Spec.Triggers, of.Triggers) {
			of.Triggers = nil
		}
		if equality.Semantic.DeepEqual(was.Spec.Workflow, of.Workflow) {
			of.Workflow = nil
		}
	}
	return at, of, nil
}

// template is why whoever made req may not have name run for a cluster, or why nobody can.
func (v *Validator) template(ctx context.Context, req admission.Request, at *field.Path, name string) (*field.Error, error) {
	tmpl, err := oamoperation.FindTemplate(ctx, v.Client, req.Namespace, name)
	if apierrors.IsNotFound(err) {
		return field.NotFound(at, name), nil
	}
	if err != nil {
		return nil, err
	}
	who := access.Subject{User: req.UserInfo.Username, Groups: req.UserInfo.Groups}
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		if who, err = tenancy.WithHubDefault(ctx, v.Client, req.Namespace, who); err != nil {
			return nil, err
		}
	}
	d, err := v.Decider.Decide(ctx, access.Request{Subject: who, Verb: access.VerbInvoke, Group: v2alpha1.SchemeGroupVersion.Group, Resource: "operationtemplates",
		Name: access.QualifiedName(tmpl.Namespace, tmpl.Name), Namespace: req.Namespace})
	if err != nil {
		return nil, err
	}
	if !d.Allowed {
		return field.Forbidden(at, fmt.Sprintf("%s may not invoke OperationTemplate %s/%s", req.UserInfo.Username, tmpl.Namespace, tmpl.Name)), nil
	}
	if scope := oamoperation.Scope(&tmpl.Spec.Attach); tmpl.Spec.Attach.Hook != nil || scope != v2alpha1.OperationAttachScopeNone && scope != v2alpha1.OperationAttachScopeCluster {
		return field.Invalid(at, name, "what is run for a cluster needs a template of attach.scope Cluster or None, and no hook"), nil
	}
	return nil, nil
}
