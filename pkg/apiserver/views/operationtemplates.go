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
package views

import (
	"context"
	"encoding/json"
	"errors"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	genericrequest "k8s.io/apiserver/pkg/endpoints/request"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// OperationTemplates are the templates whoever makes the request may invoke in ns. Unlike the other views it answers for
// the person rather than the project, and under every --access-mode, as an Operation's admission does.
func (v *Views) OperationTemplates(ctx context.Context, ns string) ([]views.OperationTemplate, error) {
	user, ok := genericrequest.UserFrom(ctx)
	if !ok {
		return nil, errors.New("the request says nothing of who makes it")
	}
	s, err := v.scope(ctx, ns)
	if err != nil || s.nothing {
		return nil, err
	}
	who, err := tenancy.WithHubDefault(hub(ctx), v.Client, ns, access.Subject{User: user.GetName(), Groups: user.GetGroups()})
	if err != nil {
		return nil, err
	}
	decider := v.Decider
	if l, ok := v.Decider.(access.Local); ok {
		if decider, err = l.Holding(hub(ctx), who, ns); err != nil {
			return nil, err
		}
	}
	found, err := oamoperation.Offered(hub(ctx), v.Client, ns, func(t *v2alpha1.OperationTemplate) (bool, error) {
		d, err := decider.Decide(hub(ctx), access.Request{Subject: who, Verb: access.VerbInvoke, Group: v2alpha1.Group, Resource: "operationtemplates",
			Name: access.QualifiedName(t.Namespace, t.Name), Namespace: ns})
		return d.Allowed, err
	})
	if err != nil {
		return nil, err
	}
	out := make([]views.OperationTemplate, 0, len(found))
	for i := range found {
		t, err := OperationTemplate(&found[i], ns)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, nil
}

// OperationTemplate is what someone in ns is told of t.
func OperationTemplate(t *v2alpha1.OperationTemplate, ns string) (*views.OperationTemplate, error) {
	attach, err := json.Marshal(t.Spec.Attach)
	if err != nil {
		return nil, err
	}
	raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(t)
	if err != nil {
		return nil, err
	}
	out := &views.OperationTemplate{
		TypeMeta:   metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "OperationTemplate"},
		ObjectMeta: metav1.ObjectMeta{Name: access.QualifiedName(t.Namespace, t.Name), Namespace: ns, CreationTimestamp: t.CreationTimestamp},
		Spec: views.OperationTemplateSpec{Home: t.Namespace, Name: t.Name, Description: t.Spec.Description,
			Attach: &runtime.RawExtension{Raw: attach}, Impact: string(velaaccess.TemplateImpact(raw))},
	}
	// Admission refuses a schema that can't be read, so one that is there anyway is told of without its parameters.
	params, _ := oamoperation.DescribeParameters(t.Spec.Parameters)
	for _, p := range params {
		out.Spec.Parameters = append(out.Spec.Parameters, views.OperationParameter(p))
	}
	return out, nil
}
