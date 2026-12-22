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

// Package operation checks a KEP-2.15 Operation as the person invoking it (KEP-2.37, Operations). It reads
// Operations and OperationTemplates as unstructured objects, since their types live on KEP-2.15's branch.
package operation

import (
	"context"
	"fmt"
	"net/http"
	"reflect"

	admissionv1 "k8s.io/api/admission/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Path is where the API server sends Operations.
const Path = "/validating-core-oam-dev-v2alpha1-operations"

// RegisterValidatingHandler serves Path, deciding by SubjectAccessReview so every authorizer the hub runs answers.
func RegisterValidatingHandler(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(Path, &webhook.Admission{Handler: &Validator{
		Client: mgr.GetClient(), Decider: access.Logged(access.Review{Client: mgr.GetClient()})}})
}

// Validator admits an Operation only if its invoker may invoke the template, operate on the Application it
// acts on (operate-irreversible when a step is Irreversible) and operate on each cluster it names, all asked in
// the Operation's namespace. Under --access-mode=audit the refusals are warnings.
type Validator struct {
	Client  client.Reader
	Decider access.Decider
}

// Handle implements admission.Handler.
func (v *Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || access.AccessMode == access.ModeOff {
		return admission.Allowed("")
	}
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return admission.Allowed("")
	}
	op := &unstructured.Unstructured{}
	if err := op.UnmarshalJSON(req.Object.Raw); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Update {
		old := &unstructured.Unstructured{}
		if err := old.UnmarshalJSON(req.OldObject.Raw); err == nil && equalSpec(old, op) {
			return admission.Allowed("")
		}
	}
	refusals, err := v.refusals(ctx, req, op)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if len(refusals) == 0 {
		return admission.Allowed("")
	}
	if access.AccessMode == access.ModeAudit {
		resp := admission.Allowed("")
		for _, r := range refusals {
			resp.Warnings = append(resp.Warnings, "--access-mode=enforce would refuse "+r.Error())
		}
		return resp
	}
	return admission.Denied(refusals.ToAggregate().Error())
}

func (v *Validator) refusals(ctx context.Context, req admission.Request, op *unstructured.Unstructured) (field.ErrorList, error) {
	ns := req.Namespace
	who, err := tenancy.WithHubDefault(ctx, v.Client, ns, access.Subject{User: req.UserInfo.Username, Groups: req.UserInfo.Groups})
	if err != nil {
		return nil, err
	}
	spec := field.NewPath("spec")
	var errs field.ErrorList
	name, _, _ := unstructured.NestedString(op.Object, "spec", "template")
	tmpl, err := v.template(ctx, ns, name)
	if err != nil {
		return nil, err
	}
	if tmpl == nil {
		return field.ErrorList{field.NotFound(spec.Child("template"), fmt.Sprintf("no OperationTemplate %s in %s or %s", name, ns, oam.SystemDefinitionNamespace))}, nil
	}
	ask := func(verb, resource, name string) (bool, error) {
		d, err := v.Decider.Decide(ctx, access.Request{Subject: who, Verb: verb, Group: groupOf(resource), Resource: resource, Name: name, Namespace: ns})
		return d.Allowed, err
	}
	qualified := access.QualifiedName(tmpl.GetNamespace(), tmpl.GetName())
	ok, err := ask(access.VerbInvoke, "operationtemplates", qualified)
	if err != nil {
		return nil, err
	}
	if !ok {
		errs = append(errs, field.Forbidden(spec.Child("template"), fmt.Sprintf("%s may not invoke OperationTemplate %s/%s: no role they hold grants invoke on operationtemplates %s in %s",
			who.User, tmpl.GetNamespace(), tmpl.GetName(), qualified, ns)))
	}
	if app, _, _ := unstructured.NestedString(op.Object, "spec", "source", "app"); app != "" {
		verb := access.VerbOperate
		if velaaccess.TemplateImpact(tmpl.Object) == v1alpha1.OperationImpact("irreversible") {
			verb = access.VerbOperateIrreversible
		}
		ok, err := ask(verb, "applications", app)
		if err != nil {
			return nil, err
		}
		if !ok {
			errs = append(errs, field.Forbidden(spec.Child("source", "app"), fmt.Sprintf("%s may not %s on Application %s in %s", who.User, verb, app, ns)))
		}
	}
	clusters, _, _ := unstructured.NestedStringSlice(op.Object, "spec", "clusters")
	for i, c := range clusters {
		ok, err := ask(access.VerbOperate, "virtualclusters", c)
		if err != nil {
			return nil, err
		}
		if !ok {
			errs = append(errs, field.Forbidden(spec.Child("clusters").Index(i), fmt.Sprintf("%s may not operate on cluster %s for %s", who.User, c, ns)))
		}
	}
	return errs, nil
}

// template resolves name as KEP-2.15 does: the Operation's namespace first, then vela-system.
func (v *Validator) template(ctx context.Context, ns, name string) (*unstructured.Unstructured, error) {
	for _, in := range []string{ns, oam.SystemDefinitionNamespace} {
		t := &unstructured.Unstructured{}
		t.SetGroupVersionKind(velaaccess.OperationTemplateGVK)
		err := v.Client.Get(ctx, client.ObjectKey{Namespace: in, Name: name}, t)
		if err == nil {
			return t, nil
		}
		if !apierrors.IsNotFound(err) {
			return nil, err
		}
	}
	return nil, nil
}

func groupOf(resource string) string {
	if resource == "virtualclusters" {
		return "cluster.core.oam.dev"
	}
	return "core.oam.dev"
}

func equalSpec(a, b *unstructured.Unstructured) bool {
	x, _, _ := unstructured.NestedFieldNoCopy(a.Object, "spec")
	y, _, _ := unstructured.NestedFieldNoCopy(b.Object, "spec")
	return reflect.DeepEqual(x, y)
}
