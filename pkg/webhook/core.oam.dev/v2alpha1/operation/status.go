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
	"sync"
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	workflowoperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
)

// statusSubresource is the part of an Operation its controller writes.
const statusSubresource = "status"

// Self is who KubeVela is to the API server.
type Self struct {
	Client client.Client

	mu   sync.Mutex
	name string
}

// Is reports whether who is KubeVela.
func (s *Self) Is(ctx context.Context, who authnv1.UserInfo) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.name == "" {
		me := &authnv1.SelfSubjectReview{}
		if err := s.Client.Create(ctx, me); err != nil {
			return false, fmt.Errorf("find who KubeVela is: %w", err)
		}
		if s.name = me.Status.UserInfo.Username; s.name == "" {
			return false, fmt.Errorf("find who KubeVela is: the API server gave no name")
		}
	}
	return who.Username == s.name, nil
}

// stampRequest records who made a new status.request, and when.
func stampRequest(req admission.Request) admission.Response {
	op, old, err := versions(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	asked := op.Status.Request
	if asked == nil || equality.Semantic.DeepEqual(asked, old.Status.Request) {
		return admission.Allowed("")
	}
	if asked.By != "" && asked.By != req.UserInfo.Username {
		return admission.Denied(fmt.Sprintf("status.request.by: Forbidden: KubeVela writes it from the request, which is %s's; leave it out", req.UserInfo.Username))
	}
	stamped := map[string]interface{}{"action": string(asked.Action), "by": req.UserInfo.Username, "time": time.Now().UTC().Format(time.RFC3339)}
	if asked.Cluster != "" {
		stamped["cluster"] = asked.Cluster
	}
	if asked.Step != "" {
		stamped["step"] = asked.Step
	}
	if asked.Force {
		stamped["force"] = true
	}
	return patched(req, edit{stamped, []string{"status", "request"}})
}

func versions(req admission.Request) (op, old *v2alpha1.Operation, err error) {
	op, old = &v2alpha1.Operation{}, &v2alpha1.Operation{}
	if err = json.Unmarshal(req.Object.Raw, op); err == nil {
		err = json.Unmarshal(req.OldObject.Raw, old)
	}
	return op, old, err
}

// status admits a write to op's status: anything from KubeVela, and from anyone else only a request that op's state
// allows, made by someone who may run the Operation themselves, or for an approval by someone who may approve it.
func (v *Validator) status(ctx context.Context, req admission.Request, op, old *v2alpha1.Operation) admission.Response {
	self, err := v.Self.Is(ctx, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if self {
		return admission.Allowed("")
	}
	asked, pending := op.Status.Request, old.Status.Request
	was, is := old.Status.DeepCopy(), op.Status.DeepCopy()
	was.Request, is.Request = nil, nil
	at := field.NewPath("status", "request")
	switch {
	case !equality.Semantic.DeepEqual(was, is):
		return admission.Denied("status: Forbidden: KubeVela writes it; to act on the Operation set status.request")
	case equality.Semantic.DeepEqual(asked, pending):
		return admission.Allowed("")
	case asked == nil:
		return admission.Denied(field.Forbidden(at, "KubeVela clears it once done").Error())
	case pending != nil && (pending.Action == v2alpha1.OperationActionTerminate || asked.Action != v2alpha1.OperationActionTerminate):
		return admission.Denied(field.Forbidden(at, fmt.Sprintf("%s asked to %s and KubeVela has not done it yet", pending.By, pending.Action)).Error())
	case asked.By != req.UserInfo.Username || asked.Time == nil:
		return admission.Denied(field.Forbidden(at, "KubeVela's mutating webhook did not record who asked").Error())
	}
	tmpl, err := v.templateOf(ctx, req.Namespace, op)
	if apierrors.IsNotFound(err) {
		return admission.Denied(noTemplate(req.Namespace, op).Error())
	}
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	check, asks := v.refusals, op
	if asked.Action == v2alpha1.OperationActionApprove {
		check = v.approverRefusals
	}
	if asked.Cluster != "" {
		// Whoever may operate on one cluster may restart it alone.
		asks = op.DeepCopy()
		asks.Spec.Clusters = []string{asked.Cluster}
	}
	refusals, err := check(ctx, req, asks, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	refusals, warnings := underMode(refusals)
	// Someone who may not run it learns nothing of how it stands.
	if len(refusals) == 0 {
		repeatable, err := oamoperation.Repeatable(ctx, v.Client, op.Status.Template)
		if err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		if err := workflowoperation.Check(op, asked, repeatable); err != nil {
			refusals = field.ErrorList{field.Forbidden(at, err.Error())}
		}
	}
	if len(refusals) > 0 {
		return admission.Denied(refusals.ToAggregate().Error()).WithWarnings(warnings...)
	}
	return admission.Allowed("").WithWarnings(warnings...)
}

// templateOf is the template op runs: as it was when op started, or as it is until then.
func (v *Validator) templateOf(ctx context.Context, ns string, op *v2alpha1.Operation) (*v2alpha1.OperationTemplate, error) {
	taken := op.Status.Template
	if taken == nil {
		return oamoperation.FindTemplate(ctx, v.Client, ns, op.Spec.Template)
	}
	tmpl := &v2alpha1.OperationTemplate{Spec: taken.Spec}
	tmpl.Namespace, tmpl.Name = taken.Namespace, taken.Name
	return tmpl, nil
}
