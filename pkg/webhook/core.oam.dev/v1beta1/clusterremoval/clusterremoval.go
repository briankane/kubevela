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

// Package clusterremoval has a SpokeCluster that waits for an Operation before it goes be let go only by who may skip that.
package clusterremoval

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// ValidatingPath is where the API server sends an update that takes SpokeClusterRemovalFinalizer off a SpokeCluster. vela-core
// serves it, not vela-cluster-core, which may read neither Operations nor what anybody may do.
const ValidatingPath = "/validating-core-oam-dev-v1beta1-clusterremovals"

// Register serves ValidatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Validator{Client: mgr.GetClient(), Reader: mgr.GetAPIReader(), Decider: access.Logged(access.Review{Client: mgr.GetClient()})}})
}

// Validator refuses to take SpokeClusterRemovalFinalizer off a SpokeCluster that waits for an Operation, which lets it go at once,
// to whoever may not skip that Operation. vela-core itself takes it off once nothing holds the cluster, or no template is for it
// any more. What holds it is read through Reader, past the cache.
type Validator struct {
	Client  client.Client
	Reader  client.Reader
	Decider access.Decider
}

// Handle implements admission.Handler.
func (h Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Update || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return admission.Allowed("")
	}
	was, next := &v1beta1.SpokeCluster{}, &v1beta1.SpokeCluster{}
	if err := json.Unmarshal(req.OldObject.Raw, was); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if err := json.Unmarshal(req.Object.Raw, next); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	held := meta.FindStatusCondition(was.Status.Conditions, tenancy.ConditionRemovalHeld)
	if !controllerutil.ContainsFinalizer(was, v1beta1.SpokeClusterRemovalFinalizer) || controllerutil.ContainsFinalizer(next, v1beta1.SpokeClusterRemovalFinalizer) ||
		held == nil || held.Status != "True" {
		return admission.Allowed("")
	}
	holders, err := operation.ClusterHoldersOf(ctx, h.Reader, was)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, fmt.Errorf("find what the removal of cluster %s waits for: %w", was.Name, err))
	}
	t, err := operation.MayNotSkip(ctx, h.Client, h.Decider, was.Namespace, access.Subject{User: req.UserInfo.Username, Groups: req.UserInfo.Groups}, holders)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if t == nil {
		return admission.Allowed("")
	}
	why := fmt.Sprintf("cluster %s/%s is held: %s. Taking its finalizer %s off would let it go at once, and no role %s holds grants skip on OperationTemplate %s/%s",
		was.Namespace, was.Name, held.Message, v1beta1.SpokeClusterRemovalFinalizer, req.UserInfo.Username, t.Namespace, t.Name)
	if access.AccessMode == access.ModeAudit {
		return admission.Allowed("").WithWarnings("--access-mode=enforce would refuse this: " + why)
	}
	return admission.Denied(why)
}
