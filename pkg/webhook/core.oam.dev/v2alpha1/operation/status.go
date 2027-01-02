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
	"strings"
	"sync"
	"time"

	authnv1 "k8s.io/api/authentication/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/people"
	velacache "github.com/oam-dev/kubevela/pkg/cache"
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
func (h Stamper) stampRequest(ctx context.Context, req admission.Request) admission.Response {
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
	person, err := people.Behind(ctx, h.Live, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if asked.Person != "" && asked.Person != person {
		return admission.Denied("status.request.person: Forbidden: KubeVela writes who is behind a role; leave it out")
	}
	if asked.Invoker != nil && !equality.Semantic.DeepEqual(asked.Invoker, restarts(asked, req.UserInfo, person)) {
		return admission.Denied("status.request.invoker: Forbidden: KubeVela writes who a restarted run goes on for; leave it out")
	}
	stamped := map[string]interface{}{"action": string(asked.Action), "by": req.UserInfo.Username, "time": time.Now().UTC().Format(time.RFC3339)}
	if person != "" {
		stamped["person"] = person
	}
	if asked.Action == v2alpha1.OperationActionRestart {
		stamped["invoker"] = invokerOf(req, person)
	}
	if asked.Cluster != "" {
		stamped["cluster"] = asked.Cluster
	}
	if asked.Step != "" {
		stamped["step"] = asked.Step
	}
	if asked.Force {
		stamped["force"] = true
	}
	if asked.FailedOnly {
		stamped["failedOnly"] = true
	}
	if asked.Only {
		stamped["only"] = true
	}
	if asked.RefreshInputs {
		stamped["refreshInputs"] = true
	}
	return patched(req, edit{stamped, []string{"status", "request"}})
}

// restarts is who a run goes on for once who, with person behind them, restarts it, or nil if asked is no restart.
func restarts(asked *v2alpha1.OperationRequest, who authnv1.UserInfo, person string) *v2alpha1.OperationInvoker {
	if asked.Action != v2alpha1.OperationActionRestart {
		return nil
	}
	return &v2alpha1.OperationInvoker{User: who.Username, Groups: who.Groups, Person: person, Credential: credentialOf(who)}
}

func versions(req admission.Request) (op, old *v2alpha1.Operation, err error) {
	op, old = &v2alpha1.Operation{}, &v2alpha1.Operation{}
	if err = json.Unmarshal(req.Object.Raw, op); err == nil {
		err = json.Unmarshal(req.OldObject.Raw, old)
	}
	return op, old, err
}

// status admits a write to op's status: anything from KubeVela, and from anyone else only a request that op's state
// allows, made by someone who may run the Operation themselves, or for an approval or a skip by someone who may give one.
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
	at := requestPath
	switch {
	case !equality.Semantic.DeepEqual(was, is):
		return admission.Denied("status: Forbidden: KubeVela writes it; to act on the Operation set status.request")
	case equality.Semantic.DeepEqual(asked, pending):
		return admission.Allowed("")
	case asked == nil:
		return admission.Denied(field.Forbidden(at, "KubeVela clears it once done").Error())
	case waits(asked, pending):
		return admission.Denied(field.Forbidden(at, notDone(pending)).Error())
	case asked.By != req.UserInfo.Username || asked.Time == nil:
		return admission.Denied(field.Forbidden(at, "KubeVela's mutating webhook did not record who asked").Error())
	}
	person, err := people.Behind(ctx, v.Live, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if asked.Person != person {
		return admission.Denied(field.Forbidden(at, "KubeVela's mutating webhook did not record who is behind the role").Error())
	}
	if !equality.Semantic.DeepEqual(asked.Invoker, restarts(asked, req.UserInfo, person)) {
		return admission.Denied(field.Forbidden(at, "KubeVela's mutating webhook did not record who the restarted run goes on for").Error())
	}
	if asked.StepSession != "" {
		return admission.Denied(field.Forbidden(at.Child("stepSession"), "KubeVela writes it, when an Operation restarts one it dispatched").Error())
	}
	answer, err := v.decide(ctx, req, op)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if len(answer.refusals) > 0 {
		return denied(answer.refusals, answer.causes).WithWarnings(answer.warnings...)
	}
	return admission.Allowed("").WithWarnings(answer.warnings...)
}

// requestPath is where a request of an Operation is written.
var requestPath = field.NewPath("status", "request")

// waits is whether asked has to wait for pending, which KubeVela has yet to do. Only a terminate goes ahead of another request.
func waits(asked, pending *v2alpha1.OperationRequest) bool {
	return pending != nil && (pending.Action == v2alpha1.OperationActionTerminate || asked.Action != v2alpha1.OperationActionTerminate)
}

func notDone(pending *v2alpha1.OperationRequest) string {
	return fmt.Sprintf("%s asked to %s and KubeVela has not done it yet", pending.By, pending.Action)
}

// decision is what KubeVela says to a request: allowed where there are no refusals.
type decision struct {
	refusals field.ErrorList
	causes   []metav1.StatusCause
	warnings []string
}

// decide is what KubeVela says to op.Status.Request, which says who asked, and is made by whoever made req.
func (v *Validator) decide(ctx context.Context, req admission.Request, op *v2alpha1.Operation) (*decision, error) {
	asked, at := op.Status.Request, requestPath
	tmpl, reached, err := v.templatesOf(ctx, req.Namespace, op)
	if apierrors.IsNotFound(err) {
		return &decision{refusals: field.ErrorList{noTemplate(req.Namespace, op)}}, nil
	}
	if err != nil {
		return nil, err
	}
	asks := op
	if asked.Cluster != "" {
		// Whoever may operate on one cluster may restart it alone.
		asks = op.DeepCopy()
		asks.Spec.Clusters = []string{asked.Cluster}
	}
	var refusals field.ErrorList
	switch asked.Action { //nolint:exhaustive // the rest are for whoever may run it
	case v2alpha1.OperationActionApprove:
		refusals, err = v.answererRefusals(ctx, req, access.VerbApprove, asks, tmpl)
	case v2alpha1.OperationActionSkip:
		refusals, err = v.answererRefusals(ctx, req, access.VerbSkip, asks, tmpl)
	default:
		refusals, err = v.refusals(ctx, req, asks, tmpl, reached)
	}
	if err != nil {
		return nil, err
	}
	for i, r := range refusals {
		if r.Type == field.ErrorTypeNotFound {
			// The Operation is there to be seen, so only what its template is called is kept from them.
			refusals[i] = field.Forbidden(at, fmt.Sprintf("%s may not %s Operation %s: no role they hold lets them", asked.By, asked.Action, op.Name))
		}
	}
	refusals, warnings := underMode(refusals)
	var causes []metav1.StatusCause
	// Someone who may not run it learns nothing of how it stands.
	if len(refusals) == 0 {
		steps, err := oamoperation.Assess(op.Status.Template, op.Status.ChildTemplates)
		if err != nil {
			return nil, err
		}
		if err := workflowoperation.Check(op, asked, steps); err != nil {
			refusals, causes = field.ErrorList{field.Forbidden(at, err.Error())}, oamoperation.Causes(err)
		} else {
			why := ""
			switch asked.Action { //nolint:exhaustive // the rest depend on op alone
			case v2alpha1.OperationActionApprove:
				links, lerr := people.LoadLinks(ctx, v.Live)
				if lerr != nil {
					return nil, lerr
				}
				if cerr := workflowoperation.CheckApprover(op, asked, links); cerr != nil {
					why = cerr.Error()
				} else {
					why, err = v.ledToBy(ctx, req.Namespace, op, asked, links)
				}
			case v2alpha1.OperationActionRestart:
				if why, err = v.abandoned(ctx, req.Namespace, op); err == nil && why == "" {
					why, err = v.restarterLacks(ctx, req.Namespace, op, asked, tmpl)
				}
			}
			if err != nil {
				return nil, err
			}
			if why != "" {
				refusals = field.ErrorList{field.Forbidden(at, why)}
			}
		}
	}
	return &decision{refusals: refusals, causes: causes, warnings: warnings}, nil
}

// restarterLacks is what whoever restarts op may not do of what tmpl requires, where its steps run as them, or "".
func (v *Validator) restarterLacks(ctx context.Context, ns string, op *v2alpha1.Operation, asked *v2alpha1.OperationRequest, tmpl *v2alpha1.OperationTemplate) (string, error) {
	if !oamoperation.AsInvoker(tmpl.Spec.RunAs) || oamoperation.OfAChange(op) {
		return "", nil
	}
	who, err := oamoperation.RunsAs(ctx, ns, tmpl.Namespace, tmpl.Spec.RunAs, asked.Invoker)
	if err != nil {
		return err.Error(), nil //nolint:nilerr // it is why the run could not go on
	}
	lacks, err := oamoperation.Lacks(ctx, v.Client, ns, who, tmpl.Spec.RunAs)
	if err != nil || len(lacks) == 0 {
		return "", err
	}
	return fmt.Sprintf("operation %s would go on as %s, which may not in %s: %s", op.Name, who.GetName(), ns, strings.Join(lacks, ", ")), nil
}

// abandoned is why op, which migrates a component or removes it from a cluster, has nothing left to do, or "".
func (v *Validator) abandoned(ctx context.Context, ns string, op *v2alpha1.Operation) (string, error) {
	if op.Spec.Migration == nil && !oamoperation.IsLeaving(op) {
		return "", nil
	}
	app := &v1beta1.Application{}
	if err := v.Live.Get(ctx, client.ObjectKey{Namespace: ns, Name: op.Spec.Target.ApplicationName()}, app); err != nil {
		return "", client.IgnoreNotFound(err)
	}
	why, err := oamoperation.Abandoned(ctx, velacache.PastCache(v.Client, v.Live), op, app)
	return why, client.IgnoreNotFound(err)
}

// ledToBy is why who may not approve op, which a migration, a removal or an upgrade above it dispatched, or "". The invoker of those is
// KubeVela, so that alone does not name whoever they are for.
func (v *Validator) ledToBy(ctx context.Context, ns string, op *v2alpha1.Operation, asked *v2alpha1.OperationRequest, links people.Links) (string, error) {
	who := people.Recorded(asked.By, asked.Person)
	for at := op; oamoperation.IsChild(at); {
		parent, err := v.parentOf(ctx, ns, at)
		if apierrors.IsNotFound(err) {
			return "the Operation that dispatched " + at.Name + " is gone", nil
		}
		if err != nil {
			return "", err
		}
		if m := parent.Spec.Migration; m != nil && links.Person(m.ChangedBy) == links.Person(who) {
			why := "the component because " + who + " changed its type"
			if m.Part != "" {
				why = m.Part + " because " + who + " changed the component it is in"
			}
			return fmt.Sprintf("operation %s is part of %s, which migrates %s, so somebody else must approve it", op.Name, parent.Name, why), nil
		}
		if why := workflowoperation.TheirChange(parent, who, links); why != "" {
			return fmt.Sprintf("operation %s is part of %s, which %s", op.Name, parent.Name, why), nil
		}
		at = parent
	}
	return "", nil
}

// templatesOf is the template op runs, and those it may dispatch: as they were when op started, or as they are until then.
func (v *Validator) templatesOf(ctx context.Context, ns string, op *v2alpha1.Operation) (*v2alpha1.OperationTemplate, []*v2alpha1.OperationTemplate, error) {
	taken, below := op.Status.Template, op.Status.ChildTemplates
	if taken == nil && oamoperation.IsChild(op) {
		parent, err := v.parentOf(ctx, ns, op)
		if err != nil {
			return nil, nil, err
		}
		if taken = oamoperation.TakenChild(parent.Status.Template, parent.Status.ChildTemplates, op.Spec.Template); taken == nil {
			return nil, nil, apierrors.NewNotFound(v2alpha1.Resource("operationtemplates"), op.Spec.Template)
		}
		below = parent.Status.ChildTemplates
	}
	if taken == nil {
		tmpl, err := oamoperation.TemplateOf(ctx, v.Client, ns, op)
		if err != nil {
			return nil, nil, err
		}
		reached, err := oamoperation.Reach(ctx, v.Client, tmpl)
		if errors.As(err, new(*oamoperation.DispatchError)) {
			// It cannot start, which is no reason to refuse to end it.
			err = nil
		}
		return tmpl, reached, err
	}
	reached := make([]*v2alpha1.OperationTemplate, len(below))
	for i := range below {
		reached[i] = oamoperation.AsTemplate(&below[i])
	}
	return oamoperation.AsTemplate(taken), reached, nil
}
