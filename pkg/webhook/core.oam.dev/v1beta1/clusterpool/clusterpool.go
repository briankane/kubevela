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

// Package clusterpool has whoever deletes clusters through a ClusterPool be somebody who may delete them.
package clusterpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	authzv1 "k8s.io/api/authorization/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
)

// ValidatingPath is where the API server sends ClusterPools.
const ValidatingPath = "/validating-core-oam-dev-v1beta1-clusterpools"

// Register serves ValidatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Validator{Client: mgr.GetClient(), Reader: mgr.GetAPIReader()}})
}

// Validator refuses a change to a ClusterPool that can delete clusters, now or later, and its deletion while it has any, to
// whoever may not delete SpokeClusters in its namespace. It refuses to delete one whose clusters have data that may not go,
// whoever asks. The scale subresource sends a Scale, which has its replicas where a
// ClusterPool does. What else is there is read through Reader, past the cache.
type Validator struct {
	Client client.Client
	Reader client.Reader
}

// Handle implements admission.Handler.
func (h Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Update && req.Operation != admissionv1.Delete {
		return admission.Allowed("")
	}
	was, next := &v1beta1.ClusterPool{}, &v1beta1.ClusterPool{}
	if err := json.Unmarshal(req.OldObject.Raw, was); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Update {
		if err := json.Unmarshal(req.Object.Raw, next); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
		if equality.Semantic.DeepEqual(was.Spec, next.Spec) {
			return admission.Allowed("")
		}
	}
	f, err := fleet.Load(ctx, h.Reader, was.Namespace)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	does := "deleting this pool deletes its clusters"
	deletes := len(f.Members(was)) > 0
	if req.Operation == admissionv1.Update {
		does, deletes = "this change can delete clusters of the pool", f.EffectOf(was, &next.Spec).Deletes
	}
	if !deletes {
		return admission.Allowed("")
	}
	may, err := auth.UserCan(ctx, h.Client, req.UserInfo, authzv1.ResourceAttributes{Verb: "delete", Group: v1beta1.Group, Resource: "spokeclusters", Namespace: was.Namespace})
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if !may {
		return admission.Denied(fmt.Sprintf("%s, and %s may not delete spokeclusters in %s", does, req.UserInfo.Username, was.Namespace))
	}
	if req.Operation == admissionv1.Delete {
		if data := f.DataOf(ctx, h.Client, was); len(data) > 0 {
			return admission.Denied(fmt.Sprintf("deleting pool %s would lose data: %s. Set spec.deleteData to override", was.Name, clusterdata.Says(data)))
		}
	}
	return admission.Allowed("")
}
