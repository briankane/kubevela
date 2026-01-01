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
// Package deletion has an Application, a Tenant, a Project or a SpokeCluster say who deleted it.
package deletion

import (
	"context"
	"encoding/json"

	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/deletedby"
)

// ValidatingPath is where the API server sends each delete, before it does it.
const ValidatingPath = "/validating-core-oam-dev-v1beta1-deletions"

// Register serves ValidatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Recorder{Client: mgr.GetClient(), Live: mgr.GetAPIReader()}})
}

// Recorder writes who asks for an object to be deleted on it, as KubeVela. It refuses nothing: where it cannot write, the
// object is deleted without a name, and nobody may approve its removal until it is deleted again.
//
// The write changes the object's resourceVersion, so a delete of one exact version fails the first time, and succeeds once the
// object is read again.
type Recorder struct {
	Client client.Client
	// Live reads sessions, past the cache.
	Live client.Reader
}

// Handle implements admission.Handler.
func (h Recorder) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Delete || req.SubResource != "" || req.DryRun != nil && *req.DryRun || !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return admission.Allowed("")
	}
	if err := h.record(ctx, req); client.IgnoreNotFound(err) != nil {
		klog.ErrorS(err, "Cannot record who deletes it, so nobody may approve its removal until it is deleted again",
			"kind", req.Kind.Kind, "object", klog.KRef(req.Namespace, req.Name), "user", req.UserInfo.Username)
	}
	return admission.Allowed("")
}

func (h Recorder) record(ctx context.Context, req admission.Request) error {
	obj := &metav1.PartialObjectMetadata{}
	if err := json.Unmarshal(req.OldObject.Raw, obj); err != nil {
		return err
	}
	obj.SetGroupVersionKind(schema.GroupVersionKind(req.Kind))
	person, err := people.Behind(ctx, h.Live, req.UserInfo)
	if err != nil {
		// The role is on record with nobody behind it, which has nobody approve the removal.
		klog.ErrorS(err, "Cannot find who is behind a role", "user", req.UserInfo.Username)
	}
	who := deletedby.Record{User: req.UserInfo.Username, Person: person, At: metav1.Now()}
	if deletedby.Keeps(obj, who) {
		return nil
	}
	patch, err := deletedby.Patch(obj, who)
	if err != nil {
		return err
	}
	return h.Client.Patch(ctx, obj, patch)
}
