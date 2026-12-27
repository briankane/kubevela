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
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// revisionReader reads ApplicationRevisions through the hub's revisions view when the person may not read them
// themselves, since each holds the code of the definitions its Application used. What it returns then has none.
type revisionReader struct {
	client.Client
	args common.Args
	// withoutCode is whether anything it returned came from the view.
	withoutCode bool
	views       dynamic.Interface
}

func (r *revisionReader) revisions(ns string) (dynamic.ResourceInterface, error) {
	if r.views == nil {
		dc, err := openViews(r.args)
		if err != nil {
			return nil, err
		}
		r.views = dc
	}
	return r.views.Resource(viewsGroupVersion.WithResource("revisions")).Namespace(ns), nil
}

func newRevisionReader(c common.Args, cli client.Client) *revisionReader {
	return &revisionReader{Client: cli, args: c}
}

// Get implements client.Client.
func (r *revisionReader) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	err := r.Client.Get(ctx, key, obj, opts...)
	rev, ok := obj.(*v1beta1.ApplicationRevision)
	if !ok || !apierrors.IsForbidden(err) {
		return err
	}
	view, verr := r.revisions(key.Namespace)
	if verr != nil {
		return viewOr(err, verr)
	}
	u, verr := view.Get(ctx, key.Name, metav1.GetOptions{})
	if verr != nil {
		return verr
	}
	r.withoutCode = true
	return readRevision(u, rev)
}

// List implements client.Client.
func (r *revisionReader) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	err := r.Client.List(ctx, list, opts...)
	revs, ok := list.(*v1beta1.ApplicationRevisionList)
	if !ok || !apierrors.IsForbidden(err) {
		return err
	}
	o := (&client.ListOptions{}).ApplyOptions(opts)
	view, verr := r.revisions(o.Namespace)
	if verr != nil {
		return viewOr(err, verr)
	}
	found, verr := view.List(ctx, *o.AsListOptions())
	if verr != nil {
		return verr
	}
	r.withoutCode = true
	revs.Items = make([]v1beta1.ApplicationRevision, len(found.Items))
	for i := range found.Items {
		if err := readRevision(&found.Items[i], &revs.Items[i]); err != nil {
			return err
		}
	}
	return nil
}

// viewOr is why neither read worked: a hub with no views leaves the person's own refusal.
func viewOr(refused, view error) error {
	if errors.Is(view, errViewsNotServed) {
		return refused
	}
	return view
}

func readRevision(u *unstructured.Unstructured, rev *v1beta1.ApplicationRevision) error {
	b, err := json.Marshal(map[string]interface{}{"metadata": u.Object["metadata"], "spec": u.Object["spec"], "status": u.Object["status"]})
	if err != nil {
		return err
	}
	*rev = v1beta1.ApplicationRevision{}
	if err := json.Unmarshal(b, rev); err != nil {
		return fmt.Errorf("reading revision %s: %w", u.GetName(), err)
	}
	rev.SetGroupVersionKind(v1beta1.ApplicationRevisionGroupVersionKind)
	rev.Spec.UndecodedReason, _, _ = unstructured.NestedString(u.Object, "spec", "undecoded")
	return nil
}
