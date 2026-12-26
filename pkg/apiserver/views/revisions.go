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
	"sort"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
)

// Revision is one of the namespace's ApplicationRevisions, without code.
func (v *Views) Revision(ctx context.Context, ns, name string) (*views.Revision, error) {
	var r v1beta1.ApplicationRevision
	if err := v.Client.Get(hub(ctx), client.ObjectKey{Namespace: ns, Name: name}, &r); err != nil {
		return nil, err
	}
	return RevisionWithoutCode(&r)
}

// Revisions are the namespace's ApplicationRevisions a selector keeps, without code.
func (v *Views) Revisions(ctx context.Context, ns string, sel labels.Selector) ([]views.Revision, error) {
	var list v1beta1.ApplicationRevisionList
	if err := v.Client.List(hub(ctx), &list, client.InNamespace(ns), client.MatchingLabelsSelector{Selector: sel}); err != nil {
		return nil, err
	}
	out := make([]views.Revision, 0, len(list.Items))
	for i := range list.Items {
		r, err := RevisionWithoutCode(&list.Items[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, nil
}

// RevisionWithoutCode is what was deployed and how it went. It is built field by field: the definitions' code, the
// objects a component referred to and the values its workflow kept stay in the ApplicationRevision.
func RevisionWithoutCode(r *v1beta1.ApplicationRevision) (*views.Revision, error) {
	annotations := map[string]string{}
	for k, a := range r.Annotations {
		if k != corev1.LastAppliedConfigAnnotation {
			annotations[k] = a
		}
	}
	out := &views.Revision{
		TypeMeta: metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "Revision"},
		ObjectMeta: metav1.ObjectMeta{Name: r.Name, Namespace: r.Namespace, UID: r.UID, CreationTimestamp: r.CreationTimestamp,
			Labels: r.Labels, Annotations: annotations},
		Spec:   views.RevisionSpec{Undecoded: r.Spec.UndecodedReason},
		Status: views.RevisionStatus{Succeeded: r.Status.Succeeded},
	}
	var err error
	raw := func(o interface{}) runtime.RawExtension {
		b, merr := json.Marshal(o)
		if merr != nil && err == nil {
			err = merr
		}
		return runtime.RawExtension{Raw: b}
	}
	app := r.Spec.Application.DeepCopy()
	app.ManagedFields = nil
	out.Spec.Application = raw(app)
	for name, p := range r.Spec.Policies {
		if out.Spec.Policies == nil {
			out.Spec.Policies = map[string]runtime.RawExtension{}
		}
		out.Spec.Policies[name] = raw(p)
	}
	if r.Spec.Workflow != nil {
		w := raw(r.Spec.Workflow)
		out.Spec.Workflow = &w
	}
	if r.Status.Workflow != nil {
		w := raw(r.Status.Workflow)
		out.Status.Workflow = &w
	}
	out.Spec.Definitions = append(out.Spec.Definitions, used("component", r.Spec.ComponentDefinitions)...)
	out.Spec.Definitions = append(out.Spec.Definitions, used("trait", r.Spec.TraitDefinitions)...)
	out.Spec.Definitions = append(out.Spec.Definitions, used("policy", r.Spec.PolicyDefinitions)...)
	out.Spec.Definitions = append(out.Spec.Definitions, used("workflowstep", r.Spec.WorkflowStepDefinitions)...)
	out.Spec.Definitions = append(out.Spec.Definitions, used("source", r.Spec.SourceDefinitions)...)
	return out, err
}

func used[T any](kind string, defs map[string]T) []views.UsedDefinition {
	var out []views.UsedDefinition
	for name := range defs {
		out = append(out, views.UsedDefinition{Kind: kind, Name: name})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
