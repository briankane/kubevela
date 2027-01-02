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

// Package clusterrollout records who creates a ClusterRollout and who asks something of one, and refuses whatever would have
// one move clusters for somebody else.
package clusterrollout

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/oam/rolloutchild"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

// Where the API server sends ClusterRollouts and ClusterRolloutStrategies.
const (
	MutatingPath   = "/mutating-core-oam-dev-v1beta1-clusterrollouts"
	ValidatingPath = "/validating-core-oam-dev-v1beta1-clusterrollouts"
	StrategyPath   = "/validating-core-oam-dev-v1beta1-clusterrolloutstrategies"
)

const statusSubresource = "status"

// Register serves MutatingPath, ValidatingPath and StrategyPath.
func Register(mgr manager.Manager) {
	self := &operation.Self{Client: mgr.GetClient()}
	mgr.GetWebhookServer().Register(MutatingPath, &webhook.Admission{Handler: Stamper{Self: self, Reader: mgr.GetAPIReader()}})
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Validator{Self: self, Reader: mgr.GetAPIReader()}})
	mgr.GetWebhookServer().Register(StrategyPath, &webhook.Admission{Handler: StrategyValidator{}})
}

// Stamper records who creates a ClusterRollout in spec.invoker, and who asks something of one in status.request.
type Stamper struct {
	Self *operation.Self
	// Reader reads past the cache.
	Reader client.Reader
}

// Handle implements admission.Handler.
func (h Stamper) Handle(ctx context.Context, req admission.Request) admission.Response {
	ro, old, err := versions(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Create && req.SubResource == "" {
		if ro.Spec.Invoker != nil {
			// The validating webhook refuses anybody but the requester.
			return admission.Allowed("")
		}
		person, err := people.Behind(ctx, h.Reader, req.UserInfo)
		if err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		return patched(req, &v1beta1.ClusterRolloutInvoker{User: req.UserInfo.Username, Groups: req.UserInfo.Groups, Person: person}, "spec", "invoker")
	}
	asked := ro.Status.Request
	if req.Operation != admissionv1.Update || req.SubResource != statusSubresource || asked == nil || equality.Semantic.DeepEqual(asked, old.Status.Request) {
		return admission.Allowed("")
	}
	if self, err := h.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if self {
		return admission.Allowed("")
	}
	if asked.By != "" && asked.By != req.UserInfo.Username {
		return admission.Denied(fmt.Sprintf("status.request.by: Forbidden: set by KubeVela from the request (%s); leave it out", req.UserInfo.Username))
	}
	person, err := people.Behind(ctx, h.Reader, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if asked.Person != "" && asked.Person != person {
		return admission.Denied("status.request.person: Forbidden: set by KubeVela, to who is behind a role; leave it out")
	}
	return patched(req, &v1beta1.ClusterRolloutRequest{Action: asked.Action, Step: asked.Step, By: req.UserInfo.Username, Person: person, Time: &metav1.Time{Time: time.Now()}}, "status", "request")
}

// Validator refuses a ClusterRollout in somebody else's name, one with a step whose if would always have it skipped, one that
// would break what clusters require of each other, a change to one but for spec.paused, and a status that KubeVela did not write.
type Validator struct {
	Self *operation.Self
	// Reader reads past the cache.
	Reader client.Reader
}

// Handle implements admission.Handler.
func (h Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	ro, old, err := versions(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	why := ""
	switch {
	case req.Operation == admissionv1.Create && req.SubResource == "":
		if ro.Namespace == "" {
			ro.Namespace = req.Namespace
		}
		if why, err = h.created(ctx, ro, req.UserInfo); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
	case req.Operation == admissionv1.Update && req.SubResource == "":
		why = changed(ro, old)
	case req.Operation == admissionv1.Update && req.SubResource == statusSubresource:
		self, err := h.Self.Is(ctx, req.UserInfo)
		if err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		if !self {
			person, err := people.Behind(ctx, h.Reader, req.UserInfo)
			if err != nil {
				return admission.Errored(http.StatusInternalServerError, err)
			}
			why = asked(ro, old, req.UserInfo.Username, person)
		}
	}
	if why != "" {
		return admission.Denied(why)
	}
	return admission.Allowed("")
}

func (h Validator) created(ctx context.Context, ro *v1beta1.ClusterRollout, who authnv1.UserInfo) (string, error) {
	child, why, err := h.child(ctx, ro, who)
	if err != nil || why != "" {
		return why, err
	}
	person, err := people.Behind(ctx, h.Reader, who)
	if err != nil {
		return "", err
	}
	if by := ro.Spec.Invoker; !child && (by == nil || by.User != who.Username || by.Person != person || !slices.Equal(by.Groups, who.Groups)) {
		return fmt.Sprintf("spec.invoker: Forbidden: set by KubeVela from the request (%s); leave it out", who.Username), nil
	}
	if _, err := metav1.LabelSelectorAsSelector(ro.Spec.ClusterSelector); err != nil {
		return "spec.clusterSelector: Invalid value: " + err.Error(), nil //nolint:nilerr // it is the requester's to fix
	}
	if why, err := h.skips(ctx, ro); err != nil || why != "" {
		return why, err
	}
	if child {
		// Its steps say why it cannot start, for the rollout that started it to go by.
		return "", nil
	}
	return h.breaks(ctx, ro)
}

const ownerForbidden = "metadata.ownerReferences: Forbidden: only KubeVela can set a ClusterRollout as owner"

// child reports whether ro is one that KubeVela starts for another ClusterRollout, on behalf of whoever created that one. It
// says why where ro only claims to be.
func (h Validator) child(ctx context.Context, ro *v1beta1.ClusterRollout, who authnv1.UserInfo) (is bool, why string, err error) {
	by := rolloutchild.ParentOf(ro)
	if by == nil {
		return false, "", nil
	}
	if self, err := h.Self.Is(ctx, who); err != nil || !self {
		return false, ownerForbidden, err
	}
	parent := &v1beta1.ClusterRollout{}
	if err := h.Reader.Get(ctx, client.ObjectKey{Namespace: ro.Namespace, Name: by.Name}, parent); client.IgnoreNotFound(err) != nil {
		return false, "", err
	}
	if parent.UID != by.UID || parent.Spec.TargetBlueprint != nil || parent.Status.Parent != nil || parent.Spec.Invoker == nil || !equality.Semantic.DeepEqual(parent.Spec.Invoker, ro.Spec.Invoker) {
		return false, "spec.invoker: Forbidden: must be the creator of ClusterRollout " + by.Name + ", which starts this rollout", nil
	}
	return true, "", nil
}

// breaks says which clusters ro would move out of the range of versions that others require them in. The controller looks
// again as ro starts, and before it moves each.
func (h Validator) breaks(ctx context.Context, ro *v1beta1.ClusterRollout) (string, error) {
	target := ro.Spec.TargetBlueprint
	if target == nil || ro.Spec.BreakRequirements {
		return "", nil
	}
	revision := target.Revision
	if revision == "" {
		bp := &v1beta1.ClusterBlueprint{}
		if err := h.Reader.Get(ctx, client.ObjectKey{Namespace: ro.Namespace, Name: target.Name}, bp); err != nil {
			return "", client.IgnoreNotFound(err)
		}
		if revision = bp.Status.LatestRevision; revision == "" {
			return "", nil
		}
	}
	selector := labels.Everything()
	if ro.Spec.ClusterSelector != nil {
		var err error
		if selector, err = metav1.LabelSelectorAsSelector(ro.Spec.ClusterSelector); err != nil {
			return "", err
		}
	}
	fleet, err := clusterrequires.Load(ctx, h.Reader, ro.Namespace)
	if err != nil {
		return "", err
	}
	var broken []string
	for i := range fleet.Clusters {
		sc := &fleet.Clusters[i]
		ref := sc.Spec.BlueprintRef
		if sc.DeletionTimestamp != nil || ref == nil || ref.Name != target.Name || ref.Revision != "" || sc.Assigned() == revision || !selector.Matches(labels.Set(sc.Labels)) {
			continue
		}
		who, err := planeneeds.TakenAway(ctx, h.Reader, sc, revision)
		if err != nil {
			return "", err
		}
		if by := clusterrequires.Says(fleet.Broken(sc, target.Name, revision)); by != "" {
			who = append([]string{by}, who...)
		}
		if len(who) > 0 {
			broken = append(broken, sc.Name+", as "+strings.Join(who, ", "))
		}
	}
	if len(broken) == 0 {
		return "", nil
	}
	return "spec.targetBlueprint: Forbidden: " + clusterrequires.RolloutBreaks(revision, broken), nil
}

func changed(ro, old *v1beta1.ClusterRollout) string {
	if is := rolloutchild.ParentOf(ro); is != nil {
		if was := rolloutchild.ParentOf(old); was == nil || was.UID != is.UID || was.Name != is.Name {
			return ownerForbidden
		}
	}
	was, is := old.Spec.DeepCopy(), ro.Spec.DeepCopy()
	was.Paused, is.Paused = false, false
	if !equality.Semantic.DeepEqual(was, is) {
		return "spec: Forbidden: only paused may change; create another ClusterRollout"
	}
	return ""
}

// asked checks what user, which is not KubeVela and has person behind it where it is a role, wrote to ro's status.
func asked(ro, old *v1beta1.ClusterRollout, user, person string) string {
	was, is := old.Status.DeepCopy(), ro.Status.DeepCopy()
	was.Request, is.Request = nil, nil
	now, pending := ro.Status.Request, old.Status.Request
	switch {
	case !equality.Semantic.DeepEqual(was, is):
		return "status: Forbidden: written by KubeVela; use status.request to act on the rollout"
	case equality.Semantic.DeepEqual(now, pending):
		return ""
	case now == nil:
		return "status.request: Forbidden: KubeVela clears it once done"
	case now.By != user || now.Person != person || now.Time == nil:
		return "status.request: Forbidden: KubeVela's mutating webhook did not record who asked"
	case old.Over():
		return "status.request: Forbidden: the rollout is over"
	case pending != nil && (pending.Action == v1beta1.RolloutTerminate || now.Action != v1beta1.RolloutTerminate):
		return fmt.Sprintf("status.request: Forbidden: %s asked for %s and KubeVela has not done it yet", cmp.Or(pending.Person, pending.By), pending.Action)
	case now.Action == v1beta1.RolloutResume && !waits(old.Status.Workflow, now.Step):
		if now.Step == "" {
			return "status.request: Forbidden: no step waits to be resumed"
		}
		return "status.request.step: Forbidden: step " + now.Step + " does not wait to be resumed"
	}
	return ""
}

// waits reports whether step is suspended, or any where it is "".
func waits(ws *workflowv1alpha1.WorkflowRunStatus, step string) bool {
	if ws == nil {
		return false
	}
	is := func(s workflowv1alpha1.StepStatus) bool {
		return s.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending && (step == "" || s.Name == step)
	}
	return slices.ContainsFunc(ws.Steps, func(s workflowv1alpha1.WorkflowStepStatus) bool {
		return is(s.StepStatus) || slices.ContainsFunc(s.SubStepsStatus, is)
	})
}

func versions(req admission.Request) (ro, old *v1beta1.ClusterRollout, err error) {
	ro, old = &v1beta1.ClusterRollout{}, &v1beta1.ClusterRollout{}
	if err = json.Unmarshal(req.Object.Raw, ro); err == nil && len(req.OldObject.Raw) > 0 {
		err = json.Unmarshal(req.OldObject.Raw, old)
	}
	return ro, old, err
}

// patched answers req with value set at path, leaving the rest of the object as it was sent.
func patched(req admission.Request, value any, path ...string) admission.Response {
	obj := map[string]interface{}{}
	if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	set, err := runtime.DefaultUnstructuredConverter.ToUnstructured(value)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if err := unstructured.SetNestedField(obj, set, path...); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, raw)
}
