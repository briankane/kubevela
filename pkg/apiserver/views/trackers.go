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
package views

import (
	"context"
	"encoding/json"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/selection"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

// Trackers are the ResourceTrackers of the Applications in ns a selector keeps, without the objects they applied.
func (v *Views) Trackers(ctx context.Context, ns string, sel labels.Selector) ([]views.ApplicationResourceTracker, error) {
	in, err := labels.NewRequirement(oam.LabelAppNamespace, selection.Equals, []string{ns})
	if err != nil {
		return nil, err
	}
	var list v1beta1.ResourceTrackerList
	if err := v.Client.List(hub(ctx), &list, client.MatchingLabelsSelector{Selector: sel.Add(*in)}); err != nil {
		return nil, err
	}
	out := make([]views.ApplicationResourceTracker, 0, len(list.Items))
	for i := range list.Items {
		t, err := trackerWithoutObjects(&list.Items[i], ns)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, nil
}

// Tracker is one of them. A ResourceTracker is cluster-scoped, and its name ends in its Application's namespace.
func (v *Views) Tracker(ctx context.Context, ns, name string) (*views.ApplicationResourceTracker, error) {
	var rt v1beta1.ResourceTracker
	if err := v.Client.Get(hub(ctx), client.ObjectKey{Name: name + "-" + ns}, &rt); err != nil {
		return nil, err
	}
	if rt.Labels[oam.LabelAppNamespace] != ns {
		return nil, apierrors.NewNotFound(views.SchemeGroupVersion.WithResource("applicationresourcetrackers").GroupResource(), name)
	}
	return trackerWithoutObjects(&rt, ns)
}

// trackerWithoutObjects is built field by field: the objects a tracker records are whole, a Secret's data included.
func trackerWithoutObjects(rt *v1beta1.ResourceTracker, ns string) (*views.ApplicationResourceTracker, error) {
	// Taken as is, a tracker that cannot be decoded would look like one that applied nothing.
	if err := resourcetracker.CheckDecoded(rt); err != nil {
		return nil, err
	}
	annotations := map[string]string{}
	for k, a := range rt.Annotations {
		if k != corev1.LastAppliedConfigAnnotation {
			annotations[k] = a
		}
	}
	out := &views.ApplicationResourceTracker{
		TypeMeta: metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "ApplicationResourceTracker"},
		ObjectMeta: metav1.ObjectMeta{Name: strings.TrimSuffix(rt.Name, "-"+ns), Namespace: ns, UID: rt.UID, CreationTimestamp: rt.CreationTimestamp,
			Labels: rt.Labels, Annotations: annotations},
		Spec: views.ApplicationResourceTrackerSpec{Type: string(rt.Spec.Type), ApplicationGeneration: rt.Spec.ApplicationGeneration},
	}
	for _, mr := range rt.Spec.ManagedResources {
		out.Spec.ManagedResources = append(out.Spec.ManagedResources, views.TrackedResource{
			Cluster: mr.Cluster, APIVersion: mr.APIVersion, Kind: mr.Kind, Namespace: mr.Namespace, Name: mr.Name, Creator: mr.Creator,
			Component: mr.Component, Trait: mr.Trait, Deleted: mr.Deleted, SkipGC: mr.SkipGC})
	}
	for i := range rt.Spec.Compositions {
		out.Spec.Compositions = append(out.Spec.Compositions, partWithoutValues(&rt.Spec.Compositions[i]))
	}
	return out, nil
}

// partWithoutValues is built field by field too: a part's inputs, outputs, records and what it kept of its last read
// can each hold a credential.
func partWithoutValues(e *v1beta1.CompositionEntry) views.TrackedPart {
	p := views.TrackedPart{Path: e.Path, Cluster: e.Cluster, Namespace: e.Namespace, Type: e.Type, Settled: e.Settled, Healthy: e.Healthy,
		Failed: e.Failed, Message: e.Message, Orphan: e.Orphan}
	for _, r := range e.Records {
		p.Records = append(p.Records, views.TrackedRecord{Kind: r.Kind, ID: r.ID, At: r.At})
	}
	if e.Observed != nil {
		var o views.TrackedObservation
		// One that does not decode is a part not read yet, as composition.PartsOf has it.
		if json.Unmarshal(e.Observed.Raw, &o) == nil {
			p.Observed = &o
		}
	}
	for _, c := range e.Children {
		p.Children = append(p.Children, views.TrackedChild{Name: c.Name, Type: c.Type})
	}
	for _, o := range e.Objects {
		p.Objects = append(p.Objects, views.TrackedObject{Cluster: o.Cluster, APIVersion: o.APIVersion, Kind: o.Kind, Namespace: o.Namespace, Name: o.Name})
	}
	if h := e.DriftHold; h != nil {
		p.DriftHold = &views.TrackedDriftHold{Fields: h.Fields, Since: h.Since}
	}
	return p
}
