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

package structured

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
)

// crdKind is a kind a CRD serves, at one version, with its schema as the
// generator's model.
type crdKind struct {
	group, version, kind string
	schema               *genType
}

// readCRDs reads each CustomResourceDefinition in src, a YAML stream, at
// version, or at the version it stores where version is empty.
func readCRDs(src []byte, version string) ([]crdKind, error) {
	var out []crdKind
	dec := utilyaml.NewYAMLOrJSONDecoder(bytes.NewReader(src), 4096)
	for {
		var crd apiextv1.CustomResourceDefinition
		if err := dec.Decode(&crd); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		if crd.Kind != "CustomResourceDefinition" {
			continue
		}
		k, err := crdKindOf(&crd, version)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no CustomResourceDefinition found")
	}
	return out, nil
}

func crdKindOf(crd *apiextv1.CustomResourceDefinition, version string) (crdKind, error) {
	var names []string
	for _, v := range crd.Spec.Versions {
		names = append(names, v.Name)
		if v.Name == version || version == "" && v.Storage {
			var s *apiextv1.JSONSchemaProps
			if v.Schema != nil {
				s = v.Schema.OpenAPIV3Schema
			}
			return crdKind{group: crd.Spec.Group, version: v.Name, kind: crd.Spec.Names.Kind, schema: crdRoot(s)}, nil
		}
	}
	return crdKind{}, fmt.Errorf("%s has no version %q: %s", crd.Name, version, strings.Join(names, ", "))
}

// crdRoot is a kind's schema: apiVersion and kind always set, and metadata
// the SDK's own ObjectMeta, which a CRD declares only as an object.
func crdRoot(s *apiextv1.JSONSchemaProps) *genType {
	t := &genType{kind: "struct"}
	if s != nil {
		t = openAPIType(*s)
	}
	fields := []genField{
		{name: "apiVersion", typ: &genType{kind: "string"}},
		{name: "kind", typ: &genType{kind: "string"}},
		{name: "metadata", typ: &genType{kind: "ref", ref: "ObjectMeta"}, optional: true, nilable: true},
	}
	for _, f := range t.fields {
		switch f.name {
		case "apiVersion", "kind", "metadata":
		default:
			fields = append(fields, f)
		}
	}
	t.fields = fields
	return t
}

// openAPIType is s as the generator's model. A CRD's schema is structural,
// with every type inline, so nothing is referred to by name.
func openAPIType(s apiextv1.JSONSchemaProps) *genType {
	switch {
	case s.XIntOrString:
		return &genType{kind: "int"}
	case len(s.Properties) > 0:
		t := &genType{kind: "struct", open: s.XPreserveUnknownFields != nil && *s.XPreserveUnknownFields}
		required := map[string]bool{}
		for _, r := range s.Required {
			required[r] = true
		}
		names := make([]string, 0, len(s.Properties))
		for n := range s.Properties {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			p := s.Properties[n]
			optional := !required[n]
			t.fields = append(t.fields, genField{
				name: n, doc: oneLine(p.Description), typ: openAPIType(p),
				optional: optional, nilable: optional && p.Default == nil,
			})
		}
		return t
	case s.Type == "object" && s.AdditionalProperties != nil && s.AdditionalProperties.Schema != nil:
		return &genType{kind: "map", elem: openAPIType(*s.AdditionalProperties.Schema)}
	case s.Type == "object" || s.XEmbeddedResource || s.XPreserveUnknownFields != nil && *s.XPreserveUnknownFields:
		return &genType{kind: "struct", open: true}
	case s.Type == "array":
		if s.Items != nil && s.Items.Schema != nil {
			return &genType{kind: "list", elem: openAPIType(*s.Items.Schema)}
		}
		return &genType{kind: "list", elem: &genType{kind: "any"}}
	case s.Type == "string" && len(s.Enum) > 0:
		t := &genType{kind: "enum"}
		for _, e := range s.Enum {
			var v string
			if json.Unmarshal(e.Raw, &v) == nil {
				t.enums = append(t.enums, v)
			}
		}
		return t
	case s.Type == "string":
		return &genType{kind: "string"}
	case s.Type == "integer":
		return &genType{kind: "int"}
	case s.Type == "number":
		return &genType{kind: "number"}
	case s.Type == "boolean":
		return &genType{kind: "bool"}
	}
	return &genType{kind: "any"}
}

// oneLine is a description on one line, as a generated comment holds it.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
