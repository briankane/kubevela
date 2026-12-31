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

// Package planerequest records who asks something of a plane that is on a cluster, and refuses a status of a SpokeCluster or a
// SharedInfrastructure that KubeVela did not write.
package planerequest

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

// Where the API server sends the statuses.
const (
	MutatingPath   = "/mutating-core-oam-dev-v1beta1-planerequests"
	ValidatingPath = "/validating-core-oam-dev-v1beta1-planerequests"
)

// Register serves MutatingPath and ValidatingPath.
func Register(mgr manager.Manager) {
	self := &operation.Self{Client: mgr.GetClient()}
	mgr.GetWebhookServer().Register(MutatingPath, &webhook.Admission{Handler: Stamper{Self: self, Reader: mgr.GetAPIReader()}})
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Validator{Self: self, Reader: mgr.GetAPIReader()}})
}

// Stamper records who asks something of a plane in status.planeRequest.
type Stamper struct {
	Self *operation.Self
	// Reader reads past the cache.
	Reader client.Reader
}

// Handle implements admission.Handler.
func (h Stamper) Handle(ctx context.Context, req admission.Request) admission.Response {
	sc, old, err := versions(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	asked := sc.Status.PlaneRequest
	if asked == nil || equality.Semantic.DeepEqual(asked, old.Status.PlaneRequest) {
		return admission.Allowed("")
	}
	if self, err := h.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if self {
		return admission.Allowed("")
	}
	if asked.By != "" && asked.By != req.UserInfo.Username {
		return admission.Denied(fmt.Sprintf("status.planeRequest.by: Forbidden: set by KubeVela from the request (%s); leave it out", req.UserInfo.Username))
	}
	person, err := people.Behind(ctx, h.Reader, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if asked.Person != "" && asked.Person != person {
		return admission.Denied("status.planeRequest.person: Forbidden: set by KubeVela, to who is behind a role; leave it out")
	}
	stamped := asked.DeepCopy()
	stamped.By, stamped.Person, stamped.Time = req.UserInfo.Username, person, &metav1.Time{Time: time.Now()}
	return patched(req, stamped)
}

// Validator refuses a status that KubeVela did not write, but for a request that can be done.
type Validator struct {
	Self *operation.Self
	// Reader reads past the cache.
	Reader client.Reader
}

// Handle implements admission.Handler.
func (h Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	sc, old, err := versions(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if self, err := h.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if self {
		return admission.Allowed("")
	}
	person, err := people.Behind(ctx, h.Reader, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if why := refused(sc, old, req.UserInfo.Username, person); why != "" {
		return admission.Denied(why)
	}
	return admission.Allowed("")
}

// refused is why user, which is not KubeVela and has person behind it where it is a role, may not write sc's status, or "".
func refused(sc, old *v1beta1.SpokeCluster, user, person string) string {
	was, is := old.Status.DeepCopy(), sc.Status.DeepCopy()
	was.PlaneRequest, is.PlaneRequest = nil, nil
	now, pending := sc.Status.PlaneRequest, old.Status.PlaneRequest
	switch {
	case !equality.Semantic.DeepEqual(was, is):
		return "status: Forbidden: written by KubeVela; use status.planeRequest to act on a plane"
	case equality.Semantic.DeepEqual(now, pending):
		return ""
	case now == nil:
		return "status.planeRequest: Forbidden: KubeVela clears it once done"
	case now.By != user || now.Person != person || now.Time == nil:
		return "status.planeRequest: Forbidden: KubeVela's mutating webhook did not record who asked"
	case pending != nil && !replaces(old, now, pending):
		return fmt.Sprintf("status.planeRequest: Forbidden: %s asked for %s and KubeVela has not done it yet", cmp.Or(pending.Person, pending.By), pending.Action)
	}
	if err := clusterplane.CheckRequest(old, now); err != nil {
		return "status.planeRequest: Forbidden: " + err.Error()
	}
	return ""
}

// replaces reports whether now may take the place of pending: ending a plane need not wait for what else was asked of it.
func replaces(sc *v1beta1.SpokeCluster, now, pending *v1beta1.ClusterPlaneRequest) bool {
	return now.Action == v1beta1.ClusterPlaneTerminate && pending.Action != v1beta1.ClusterPlaneTerminate &&
		clusterplane.PlaneAsked(sc, now) == clusterplane.PlaneAsked(sc, pending)
}

// versions are what req has, a SharedInfrastructure as the cluster it is run as.
func versions(req admission.Request) (sc, old *v1beta1.SpokeCluster, err error) {
	if sc, err = read(req.Resource.Resource, req.Object.Raw); err != nil {
		return nil, nil, err
	}
	old, err = read(req.Resource.Resource, req.OldObject.Raw)
	return sc, old, err
}

func read(resource string, raw []byte) (*v1beta1.SpokeCluster, error) {
	if resource == "sharedinfrastructures" {
		si := &v1beta1.SharedInfrastructure{}
		if err := json.Unmarshal(raw, si); err != nil {
			return nil, err
		}
		return clusterrequires.Shared(si), nil
	}
	sc := &v1beta1.SpokeCluster{}
	return sc, json.Unmarshal(raw, sc)
}

// patched answers req with asked as its request, leaving the rest of the object as it was sent.
func patched(req admission.Request, asked *v1beta1.ClusterPlaneRequest) admission.Response {
	obj := map[string]interface{}{}
	if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	set, err := runtime.DefaultUnstructuredConverter.ToUnstructured(asked)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if err := unstructured.SetNestedField(obj, set, "status", "planeRequest"); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, raw)
}
