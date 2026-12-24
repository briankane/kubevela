/*
Copyright 2026. The KubeVela Authors.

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
package operation

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// Offered are the OperationTemplates someone may invoke in namespace, by name. A name the namespace has a template of its
// own for is only ever that one, as FindTemplate reads it, whether or not may allows it. Migrations are left out, since
// only KubeVela runs them.
func Offered(ctx context.Context, c client.Reader, namespace string, may func(*v2alpha1.OperationTemplate) (bool, error)) ([]v2alpha1.OperationTemplate, error) {
	homes := []string{namespace}
	if namespace != oam.SystemDefinitionNamespace {
		homes = append(homes, oam.SystemDefinitionNamespace)
	}
	var out []v2alpha1.OperationTemplate
	seen := map[string]bool{}
	for _, home := range homes {
		list := &v2alpha1.OperationTemplateList{}
		if err := c.List(ctx, list, client.InNamespace(home)); err != nil {
			return nil, err
		}
		for i := range list.Items {
			t := &list.Items[i]
			if seen[t.Name] {
				continue
			}
			seen[t.Name] = true
			if t.Spec.Attach.Migration() != nil {
				continue
			}
			ok, err := may(t)
			if err != nil {
				return nil, err
			}
			if ok {
				out = append(out, *t)
			}
		}
	}
	slices.SortFunc(out, func(a, b v2alpha1.OperationTemplate) int { return cmp.Compare(a.Name, b.Name) })
	return out, nil
}

// Parameter is what there is to know of one of a template's parameters before giving it a value.
type Parameter struct {
	Name string
	// Type is CUE's name for its kind, such as string, int or struct.
	Type        string
	Description string
	// Required is whether an Operation without it is refused.
	Required bool
}

// DescribeParameters are the parameters declared, in the order they are written.
func DescribeParameters(declared *v2alpha1.OperationTemplateParameters) ([]Parameter, error) {
	if declared == nil {
		return nil, nil
	}
	schema, err := parameterSchema(declared)
	if err != nil {
		return nil, err
	}
	fields, err := schema.Fields(cue.Optional(true))
	if err != nil {
		return nil, err
	}
	var out []Parameter
	for fields.Next() {
		v := fields.Value()
		out = append(out, Parameter{
			Name: strings.TrimRight(fields.Selector().Unquoted(), "?!"), Type: v.IncompleteKind().String(), Description: usage(v),
			Required: !fields.IsOptional() && v.Validate(cue.Concrete(true)) != nil,
		})
	}
	return out, nil
}

func usage(v cue.Value) string {
	for _, doc := range v.Doc() {
		for _, line := range strings.Split(doc.Text(), "\n") {
			if said, ok := strings.CutPrefix(strings.TrimSpace(line), "+usage="); ok {
				return said
			}
		}
	}
	return ""
}
