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
	"testing"

	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

const roleAdmin = "system:serviceaccount:payments-prod:vela-role-admin"

// somebody is a person as the API server sees them, in a role when they have a credential.
type somebody struct{ user, credential string }

func (a somebody) info() authnv1.UserInfo {
	u := authnv1.UserInfo{Username: a.user, Groups: []string{"payments-oncall"}}
	if a.credential != "" {
		u.Extra = map[string]authnv1.ExtraValue{"authentication.kubernetes.io/credential-id": {a.credential}}
	}
	return u
}

func inRole(name, person, credential string) client.Object {
	return &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: name, Annotations: map[string]string{"access.oam.dev/user": person}},
		Spec: accessv1alpha1.AccessSessionSpec{Role: "admin"}, Status: accessv1alpha1.AccessSessionStatus{CredentialID: credential}}
}

// approves is what the webhooks say to by approving an Operation that started, restarted or approved so far as given.
func approves(t *testing.T, by, started somebody, change func(*v2alpha1.Operation), objs ...client.Object) (string, *v2alpha1.Operation) {
	t.Helper()
	ctx := context.Background()
	hub := childHub(t, objs...)
	stamper := Stamper{Client: hub, Live: hub, Self: &Self{name: vela}}
	stamp := func(op *v2alpha1.Operation, old *v2alpha1.Operation, who somebody) {
		req := created(who.user, op)
		req.UserInfo = who.info()
		if old != nil {
			req.Operation, req.SubResource, req.OldObject = admissionv1.Update, "status", created("", old).Object
		}
		resp := stamper.Handle(ctx, req)
		require.True(t, resp.Allowed, "%+v", resp.Result)
		ops, err := json.Marshal(resp.Patches)
		require.NoError(t, err)
		p, err := jsonpatch.DecodePatch(ops)
		require.NoError(t, err)
		out, err := p.Apply(req.Object.Raw)
		require.NoError(t, err)
		*op = v2alpha1.Operation{}
		require.NoError(t, json.Unmarshal(out, op))
	}
	op := above("run")
	op.Spec.Invoker = nil
	stamp(op, nil, started)
	op.Status.Phase = v2alpha1.OperationPhaseSuspended
	op.Status.Approval = &v2alpha1.OperationApprovalStatus{Needed: 2, WaitingFor: []v2alpha1.OperationStepRef{{Cluster: "local", Step: "to-backup"}}}
	if change != nil {
		change(op)
	}
	was := op.DeepCopy()
	op.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionApprove}
	stamp(op, was, by)
	req := created(by.user, op)
	req.UserInfo, req.Operation, req.SubResource, req.OldObject = by.info(), admissionv1.Update, "status", runtime.RawExtension{Raw: created("", was).Object.Raw}
	resp := (&Validator{Client: hub, Live: hub, Decider: everything{}, Self: &Self{name: vela}}).Handle(ctx, req)
	answers, err := (&Validator{Client: hub, Live: hub, Decider: everything{}}).Answers(ctx, by.info(), was, []v2alpha1.OperationRequest{{Action: v2alpha1.OperationActionApprove}})
	require.NoError(t, err)
	require.Equal(t, resp.Allowed, answers[0].Allowed, "asking first gives the same answer")
	if resp.Allowed {
		return "", op
	}
	require.Contains(t, resp.Result.Message, answers[0].Reason)
	return resp.Result.Message, op
}

func TestNobodyApprovesAnOperationOfTheirOwn(t *testing.T) {
	enforced(t)
	ann, bob := somebody{user: "oidc:ann"}, somebody{user: "bob"}
	annAsAdmin, bobAsAdmin := somebody{roleAdmin, "JTI=ann"}, somebody{roleAdmin, "JTI=bob"}
	links := &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "identity-links"},
		Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(`{"people":[{"names":["oidc:ann","ann"]}]}`)}}}
	removes := func(by *v2alpha1.OperationActor) func(*v2alpha1.Operation) {
		return func(op *v2alpha1.Operation) {
			op.Spec.Removal = &v2alpha1.OperationRemoved{UID: "u", Namespace: "prod", RemovedBy: by}
		}
	}
	moves := func(by *v2alpha1.OperationActor) func(*v2alpha1.Operation) {
		return func(op *v2alpha1.Operation) {
			op.Spec.Upgrade = &v2alpha1.OperationUpgraded{UID: "u", Namespace: "prod", From: "1.0.0", To: "2.0.0", ChangedBy: by}
		}
	}
	approved := func(by string) func(*v2alpha1.Operation) {
		return func(op *v2alpha1.Operation) {
			op.Status.Approval.Approvals = []v2alpha1.OperationApprovalGiven{{By: by, Time: metav1.Now()}}
		}
	}
	for name, c := range map[string]struct {
		started, by somebody
		change      func(*v2alpha1.Operation)
		refused     string
	}{
		"somebody else":                          {ann, bob, nil, ""},
		"themselves":                             {ann, ann, nil, "was created by oidc:ann"},
		"themselves, in a role":                  {ann, annAsAdmin, nil, "was created by oidc:ann"},
		"themselves, having started it in one":   {annAsAdmin, ann, nil, "was created by oidc:ann"},
		"their other name":                       {ann, somebody{user: "ann"}, nil, "was created by ann"},
		"somebody else, in the same role":        {annAsAdmin, bobAsAdmin, nil, ""},
		"a role nobody can be named for":         {ann, somebody{roleAdmin, "JTI=gone"}, nil, "nobody can be named"},
		"one started by nobody who can be named": {somebody{roleAdmin, "JTI=gone"}, bob, nil, "nobody can be named"},
		"one they restarted, in a role":          {bob, annAsAdmin, func(op *v2alpha1.Operation) { op.Status.Approval.RestartedBy = "oidc:ann" }, "was restarted by oidc:ann"},
		"one they changed the type for": {bob, annAsAdmin, func(op *v2alpha1.Operation) {
			op.Spec.Migration = &v2alpha1.OperationMove{From: "a", To: "b", Revision: "r", ChangedBy: "ann"}
		}, "type was changed by oidc:ann"},
		"one that removes what they deleted, in a role": {bob, annAsAdmin, removes(&v2alpha1.OperationActor{User: "ann"}), "removes what was removed by oidc:ann, so somebody else must approve it"},
		"one that removes what they deleted in a role":  {bob, ann, removes(&v2alpha1.OperationActor{User: roleAdmin, Person: "ann"}), "so somebody else must approve it"},
		"one that removes what somebody else deleted":   {somebody{user: "cat"}, bobAsAdmin, removes(&v2alpha1.OperationActor{User: roleAdmin, Person: "ann"}), ""},
		"one that removes what nobody did":              {ann, bob, removes(&v2alpha1.OperationActor{}), ""},
		"one that removes what KubeVela did":            {ann, bob, removes(&v2alpha1.OperationActor{User: vela}), ""},
		"one with nobody on record for the delete":      {ann, bob, removes(nil), "nobody is on record for deleting"},
		"one where they cannot be named":                {ann, bob, removes(&v2alpha1.OperationActor{User: roleAdmin}), "nobody can be named for that"},
		"one where they are named since": {ann, bob, func(op *v2alpha1.Operation) {
			removes(nil)(op)
			op.Status.RemovedBy = &v2alpha1.OperationActor{User: "bob"}
		}, "removes what was removed by bob"},
		"one for a version they moved to":           {bob, annAsAdmin, moves(&v2alpha1.OperationActor{User: "ann"}), "is for the move to version 2.0.0 by oidc:ann, so somebody else must approve it"},
		"one for a version they moved to in a role": {bob, ann, moves(&v2alpha1.OperationActor{User: roleAdmin, Person: "ann"}), "so somebody else must approve it"},
		"one for a version somebody else moved to":  {somebody{user: "cat"}, bobAsAdmin, moves(&v2alpha1.OperationActor{User: "ann"}), ""},
		"one for a version nobody moved to":         {ann, bob, moves(nil), ""},
		"one for a version moved to by who knows":   {ann, bob, moves(&v2alpha1.OperationActor{User: roleAdmin}), "until somebody who can be named moves it again"},
		"a second time, by another name":            {bob, ann, approved("ann"), "has approved operation run already"},
		"a second time, in a role":                  {somebody{user: "cat"}, bobAsAdmin, approved("bob"), "has approved operation run already"},
	} {
		t.Run(name, func(t *testing.T) {
			got, _ := approves(t, c.by, c.started, c.change, links, inRole("a", "oidc:ann", "JTI=ann"), inRole("b", "bob", "JTI=bob"))
			if c.refused == "" {
				require.Empty(t, got)
				return
			}
			require.Contains(t, got, c.refused)
		})
	}
}

func TestOnlyTheWebhookSaysWhoIsBehindARole(t *testing.T) {
	enforced(t)
	hub := childHub(t, inRole("a", "ann", "JTI=ann"))
	op := above("run")
	op.Spec.Invoker = &v2alpha1.OperationInvoker{User: roleAdmin, Groups: []string{"payments-oncall"}, Person: "bob"}
	req := created(roleAdmin, op)
	req.UserInfo = somebody{roleAdmin, "JTI=ann"}.info()
	resp := Stamper{Client: hub, Live: hub, Self: &Self{name: vela}}.Handle(context.Background(), req)
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "spec.invoker: Forbidden")

	is := op.DeepCopy()
	is.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionApprove, Person: "bob"}
	req = created(roleAdmin, is)
	req.UserInfo = somebody{roleAdmin, "JTI=ann"}.info()
	req.Operation, req.SubResource, req.OldObject = admissionv1.Update, "status", created("", op).Object
	resp = Stamper{Client: hub, Live: hub, Self: &Self{name: vela}}.Handle(context.Background(), req)
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "status.request.person: Forbidden")
}

func TestTheCredentialOfARoleIsRecorded(t *testing.T) {
	enforced(t)
	hub := childHub(t, inRole("a", "ann", "JTI=ann"))
	stamper := Stamper{Client: hub, Live: hub, Self: &Self{name: vela}}
	invoker := func(who somebody, written *v2alpha1.OperationInvoker) (*v2alpha1.OperationInvoker, string) {
		op := above("run")
		op.Spec.Invoker = written
		req := created(who.user, op)
		req.UserInfo = who.info()
		resp := stamper.Handle(context.Background(), req)
		if !resp.Allowed {
			return nil, resp.Result.Message
		}
		ops, err := json.Marshal(resp.Patches)
		require.NoError(t, err)
		p, err := jsonpatch.DecodePatch(ops)
		require.NoError(t, err)
		out, err := p.Apply(req.Object.Raw)
		require.NoError(t, err)
		got := &v2alpha1.Operation{}
		require.NoError(t, json.Unmarshal(out, got))
		return got.Spec.Invoker, ""
	}
	inSession := somebody{roleAdmin, "JTI=ann"}
	stamped, _ := invoker(inSession, nil)
	require.Equal(t, &v2alpha1.OperationInvoker{User: roleAdmin, Groups: []string{"payments-oncall"}, Person: "ann", Credential: "JTI=ann"}, stamped)
	again, refused := invoker(inSession, stamped)
	require.Empty(t, refused, "the webhook may be called again on what it wrote")
	require.Equal(t, stamped, again)

	other := stamped.DeepCopy()
	other.Credential = "JTI=bob"
	_, refused = invoker(inSession, other)
	require.Contains(t, refused, "spec.invoker: Forbidden")

	own, _ := invoker(somebody{"ann", "JTI=hers"}, nil)
	require.Empty(t, own.Credential, "a person's own request belongs to no session")
}
