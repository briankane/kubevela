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

package clusterplane

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

const vela = "system:serviceaccount:vela-system:kubevela"

// may is who may invoke templates, or use ServiceAccounts, in infra.
type may map[string]bool

func (m may) Decide(_ context.Context, r access.Request) (access.Decision, error) {
	return access.Decision{Allowed: m[r.Subject.User+" "+r.Verb+" "+r.Resource+" "+r.Name] && r.Namespace == "infra"}, nil
}

func hub(t *testing.T, m may) client.Client {
	t.Helper()
	s := runtime.NewScheme()
	require.NoError(t, v2alpha1.AddToScheme(s))
	require.NoError(t, authzv1.AddToScheme(s))
	require.NoError(t, authnv1.AddToScheme(s))
	tmpl := func(ns, name string, scope v2alpha1.OperationAttachScope) client.Object {
		return &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: scope}}}
	}
	return interceptor.NewClient(fake.NewClientBuilder().WithScheme(s).WithObjects(tmpl("vela-system", "backup", v2alpha1.OperationAttachScopeNone), tmpl("infra", "of-app", v2alpha1.OperationAttachScopeApplication), tmpl("infra", "of-cluster", v2alpha1.OperationAttachScopeCluster)).Build(),
		interceptor.Funcs{Create: func(_ context.Context, _ client.WithWatch, o client.Object, _ ...client.CreateOption) error {
			switch r := o.(type) {
			case *authzv1.SubjectAccessReview:
				a := r.Spec.ResourceAttributes
				r.Status.Allowed = a.Namespace == "infra" && m[r.Spec.User+" "+a.Verb+" "+a.Resource+" "+a.Name]
			case *authnv1.SelfSubjectReview:
				r.Status.UserInfo.Username = vela
			}
			return nil
		}})
}

func plane(version, template string) *v1beta1.ClusterPlane {
	p := &v1beta1.ClusterPlane{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "db", Annotations: map[string]string{v1alpha1.AnnotationPlaneVersion: version}}}
	if template != "" {
		p.Spec.Triggers = []v1beta1.ClusterPlaneTrigger{{Name: "nightly", Operation: v1beta1.ClusterPlaneTriggerOperation{Template: template, ServiceAccountName: "ops"}}}
	}
	return p
}

func TestWhatIsRefusedOfATriggerIsToldApart(t *testing.T) {
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Create, Namespace: "infra", UserInfo: authnv1.UserInfo{Username: "bob"}}}
	req.Kind.Kind = "ClusterPlane"
	var err error
	req.Object.Raw, err = json.Marshal(plane("1.0.0", "gone"))
	require.NoError(t, err)
	cli := hub(t, may{})
	resp := (&Validator{Client: cli, Decider: may{}, Self: &operation.Self{Client: cli}}).Handle(context.Background(), req)
	require.False(t, resp.Allowed)
	require.Equal(t, []metav1.StatusCause{
		{Type: metav1.CauseTypeForbidden, Field: "spec.triggers[0].operation.serviceAccountName", Message: "Forbidden: bob may not use ServiceAccount infra/ops: no role they hold grants use on it"},
		{Type: metav1.CauseTypeFieldValueNotFound, Field: "spec.triggers[0].operation.template", Message: `Not found: "gone"`},
	}, resp.Result.Details.Causes)
}

func TestWhoMayPublishATrigger(t *testing.T) {
	m := may{"ann use serviceaccounts ops": true, "ann invoke operationtemplates vela-system.backup": true, "ann invoke operationtemplates infra.of-app": true, "ann invoke operationtemplates infra.of-cluster": true,
		"bob invoke operationtemplates vela-system.backup": true, "cat use serviceaccounts ops": true}
	revision := func(p *v1beta1.ClusterPlane) client.Object {
		return &v1beta1.ClusterPlaneRevision{ObjectMeta: p.ObjectMeta, Spec: v1beta1.ClusterPlaneRevisionSpec{Version: "1.0.0", Plane: p.Spec}}
	}
	edited := plane("1.0.0", "backup")
	edited.Spec.Description = "The database"
	tells := func(version, cond string) *v1beta1.ClusterPlane {
		p := plane(version, "")
		p.Spec.Workflow = &v1beta1.Workflow{Steps: []wfv1alpha1.WorkflowStep{
			{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "check", Type: "apply-component"}},
			{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "tell", Type: "notification", If: cond}}}}
		return p
	}
	stored := tells("1.0.0", "failure()")
	stored.Spec.Description = "The database"
	for name, c := range map[string]struct {
		who       string
		was, next client.Object
		refused   string
	}{
		"who holds both":                    {who: "ann", next: plane("1.0.0", "backup")},
		"who may not use the account":       {who: "bob", next: plane("1.0.0", "backup"), refused: "bob may not use ServiceAccount infra/ops"},
		"who may not invoke the template":   {who: "cat", next: plane("1.0.0", "backup"), refused: "cat may not invoke OperationTemplate vela-system/backup"},
		"a trigger added":                   {who: "bob", was: plane("1.0.0", ""), next: plane("1.0.0", "backup"), refused: "may not use"},
		"another version of the same":       {who: "bob", was: plane("1.0.0", "backup"), next: plane("1.1.0", "backup"), refused: "may not use"},
		"something else, not published":     {who: "bob", was: plane("1.0.0", "backup"), next: edited},
		"no trigger":                        {who: "bob", next: plane("1.0.0", "")},
		"a trigger taken out":               {who: "bob", was: plane("1.0.0", "backup"), next: plane("1.1.0", "")},
		"a template that is not there":      {who: "ann", next: plane("1.0.0", "gone"), refused: "Not found"},
		"a template for Applications":       {who: "ann", next: plane("1.0.0", "of-app"), refused: "attach.scope Cluster or None"},
		"a template for clusters":           {who: "ann", next: plane("1.0.0", "of-cluster")},
		"a revision written past the plane": {who: "bob", next: revision(plane("1.0.0", "backup")), refused: "may not use"},
		"a step that may run":               {who: "bob", next: tells("1.0.0", `status.check.failed && "$(context.cluster.labels.tier)" == "gold"`)},
		"a step always skipped":             {who: "bob", next: tells("1.0.0", "failure()"), refused: "spec.workflow.steps[1].if: Invalid value"},
		"one made always skipped":           {who: "bob", was: tells("1.0.0", "always"), next: tells("1.0.0", "failure()"), refused: "write status.check.failed"},
		"one stored so, not published":      {who: "bob", was: tells("1.0.0", "failure()"), next: stored},
		"one stored so, published again":    {who: "bob", was: tells("1.0.0", "failure()"), next: tells("1.1.0", "failure()"), refused: "spec.workflow.steps[1].if"},
		"one in a revision":                 {who: "bob", next: revision(tells("1.0.0", "failure()")), refused: "spec.plane.workflow.steps[1].if"},
		"one in a revision KubeVela writes": {who: vela, next: revision(tells("1.0.0", "failure()"))},
		"a revision KubeVela writes":        {who: vela, next: revision(plane("1.0.0", "backup"))},
	} {
		t.Run(name, func(t *testing.T) {
			cli := hub(t, m)
			req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Create, Namespace: "infra", UserInfo: authnv1.UserInfo{Username: c.who}}}
			req.Kind.Kind = "ClusterPlane"
			if _, ok := c.next.(*v1beta1.ClusterPlaneRevision); ok {
				req.Kind.Kind = "ClusterPlaneRevision"
			}
			var err error
			req.Object.Raw, err = json.Marshal(c.next)
			require.NoError(t, err)
			if c.was != nil {
				req.Operation = admissionv1.Update
				req.OldObject.Raw, err = json.Marshal(c.was)
				require.NoError(t, err)
			}
			resp := (&Validator{Client: cli, Decider: m, Self: &operation.Self{Client: cli}}).Handle(context.Background(), req)
			require.Equal(t, c.refused == "", resp.Allowed, "%+v", resp.Result)
			if c.refused != "" {
				require.Contains(t, resp.Result.Message, c.refused)
			}
		})
	}
}
