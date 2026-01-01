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

package application

import (
	"context"
	"fmt"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// hiddenDefinition is a definition an Application's project is not told of.
type hiddenDefinition struct{ kind, namespace, name string }

// noDefinition is a name no definition has, being no valid object name.
const noDefinition = "No_Such_Definition"

// hidingReader reads as if hidden, and their revisions, were not there, so whatever is said of a missing definition
// is what is said of them.
type hidingReader struct {
	client.Client
	hidden map[hiddenDefinition]bool
}

func hiding(c client.Client, hidden map[hiddenDefinition]bool) client.Client {
	if c == nil {
		return nil
	}
	return &hidingReader{Client: c, hidden: hidden}
}

func (r *hidingReader) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	kind := r.kindOf(obj)
	hides := r.hidden[hiddenDefinition{kind, key.Namespace, key.Name}]
	if !hides && kind == v1beta1.DefinitionRevisionKind {
		// Read apart, so a hidden one's content never reaches the caller.
		read := obj.DeepCopyObject().(client.Object)
		hides = r.Client.Get(ctx, key, read, opts...) == nil && r.hidesRevision(read)
	}
	if !hides {
		return r.Client.Get(ctx, key, obj, opts...)
	}
	// Each client words NotFound its own way: take its answer for a name nothing has.
	err := r.Client.Get(ctx, client.ObjectKey{Namespace: key.Namespace, Name: noDefinition}, obj, opts...)
	var status *apierrors.StatusError
	if s, ok := err.(*apierrors.StatusError); ok { //nolint:errorlint // a client's own error, not one wrapped here
		status = s
	}
	if status == nil || !apierrors.IsNotFound(err) || status.ErrStatus.Details == nil {
		if err == nil {
			err = fmt.Errorf("reading %s", noDefinition)
		}
		return err
	}
	d := status.ErrStatus.Details
	return apierrors.NewNotFound(v1beta1.SchemeGroupVersion.WithResource(d.Kind).GroupResource(), key.Name)
}

func (r *hidingReader) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if err := r.Client.List(ctx, list, opts...); err != nil {
		return err
	}
	items, err := meta.ExtractList(list)
	if err != nil {
		return err
	}
	told := make([]runtime.Object, 0, len(items))
	for _, it := range items {
		if o, ok := it.(client.Object); ok {
			kind := r.kindOf(o)
			if r.hidden[hiddenDefinition{kind, o.GetNamespace(), o.GetName()}] || (kind == v1beta1.DefinitionRevisionKind && r.hidesRevision(o)) {
				continue
			}
		}
		told = append(told, it)
	}
	if len(told) == len(items) {
		return nil
	}
	return meta.SetList(list, told)
}

func (r *hidingReader) kindOf(obj runtime.Object) string {
	gvk, err := apiutil.GVKForObject(obj, r.Scheme())
	if err != nil || gvk.Group != v1beta1.Group {
		return ""
	}
	return gvk.Kind
}

// hidesRevision reports whether rev is of a hidden definition: <definition>-<version>, of its type.
func (r *hidingReader) hidesRevision(rev client.Object) bool {
	typ := ""
	switch o := rev.(type) {
	case *v1beta1.DefinitionRevision:
		typ = string(o.Spec.DefinitionType)
	case *unstructured.Unstructured:
		typ, _, _ = unstructured.NestedString(o.Object, "spec", "definitionType")
	}
	for h := range r.hidden {
		if h.namespace == rev.GetNamespace() && h.kind == typ+"Definition" && strings.HasPrefix(rev.GetName(), h.name+"-") {
			return true
		}
	}
	return false
}
