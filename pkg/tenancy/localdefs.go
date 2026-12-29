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

package tenancy

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// LocalDefinition is a definition outside vela-system: a project's, or a Tenant's.
type LocalDefinition struct {
	Kind v1alpha1.LocalDefinitionKind
	Name string
}

// LocalDefinitionRefusal says why a definition written in a project namespace is refused, or "" when it is not:
// its kind must be one the project may author (KEP-2.36, Local definitions), whoever writes it.
func LocalDefinitionRefusal(ctx context.Context, c client.Reader, req admission.Request, kind v1alpha1.LocalDefinitionKind) string {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) || req.Namespace == "" {
		return ""
	}
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return ""
	}
	m, err := Lookup(ctx, c, req.Namespace)
	if err != nil {
		return fmt.Sprintf("cannot read the project of namespace %s: %v", req.Namespace, err)
	}
	if !m.IsProject() {
		return ""
	}
	allowed := LocalDefinitionKinds(m.Chain, m.Project)
	for _, k := range allowed {
		if k == kind {
			return ""
		}
	}
	return fmt.Sprintf("project %s may not author %s definitions; it may author %v, set by its Tenant and Project's localDefinitions",
		ProjectRef(m.Project), kind, allowed)
}

// localDefinitionLists list each kind a project may author, but operation templates, whose types are KEP-2.15's.
var localDefinitionLists = map[v1alpha1.LocalDefinitionKind]func() client.ObjectList{
	"component":    func() client.ObjectList { return &v1beta1.ComponentDefinitionList{} },
	"trait":        func() client.ObjectList { return &v1beta1.TraitDefinitionList{} },
	"policy":       func() client.ObjectList { return &v1beta1.PolicyDefinitionList{} },
	"workflowstep": func() client.ObjectList { return &v1beta1.WorkflowStepDefinitionList{} },
	"source":       func() client.ObjectList { return &v1beta1.SourceDefinitionList{} },
}

// localDefinitionObjects are the Kubernetes kinds.
var localDefinitionObjects = map[v1alpha1.LocalDefinitionKind]string{
	"component": v1beta1.ComponentDefinitionKind, "trait": v1beta1.TraitDefinitionKind, "policy": v1beta1.PolicyDefinitionKind,
	"workflowstep": v1beta1.WorkflowStepDefinitionKind, "source": v1beta1.SourceDefinitionKind, "operation": "OperationTemplate",
}

// LocalDefinitions are the definitions in each namespace but vela-system, by kind and name. A kind the hub does not serve
// has none.
func LocalDefinitions(ctx context.Context, c client.Reader) (map[string][]LocalDefinition, error) {
	out := map[string][]LocalDefinition{}
	for _, kind := range AllLocalDefinitionKinds {
		var list client.ObjectList
		if made := localDefinitionLists[kind]; made != nil {
			list = made()
		} else {
			u := &unstructured.UnstructuredList{}
			u.SetGroupVersionKind(schema.GroupVersionKind{Group: "core.oam.dev", Version: "v2alpha1", Kind: localDefinitionObjects[kind] + "List"})
			list = u
		}
		if err := c.List(ctx, list, client.UnsafeDisableDeepCopy); err != nil {
			if meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err) {
				continue
			}
			return nil, err
		}
		if err := meta.EachListItem(list, func(o runtime.Object) error {
			m, err := meta.Accessor(o)
			if err == nil && m.GetNamespace() != oam.SystemDefinitionNamespace {
				out[m.GetNamespace()] = append(out[m.GetNamespace()], LocalDefinition{Kind: kind, Name: m.GetName()})
			}
			return err
		}); err != nil {
			return nil, err
		}
	}
	for _, defs := range out {
		slices.SortStableFunc(defs, func(a, b LocalDefinition) int {
			return cmp.Or(slices.Index(AllLocalDefinitionKinds, a.Kind)-slices.Index(AllLocalDefinitionKinds, b.Kind), strings.Compare(a.Name, b.Name))
		})
	}
	return out, nil
}

// NotAuthorable says that a definition of a project's own is not used, its kind being one the project may not author.
func NotAuthorable(p *v1alpha1.Project, kind v1alpha1.LocalDefinitionKind, name string) string {
	return fmt.Sprintf("project %s may not author %s definitions, so its own %s is not used", ProjectRef(p), kind, name)
}
