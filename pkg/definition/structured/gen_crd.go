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
	"strconv"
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
		return &genType{kind: "intOrString"}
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

// oneLine is a description on one line, as a generated comment holds it,
// with no */ to end a block comment early.
func oneLine(s string) string {
	return strings.ReplaceAll(strings.Join(strings.Fields(s), " "), "*/", "* /")
}

// GenerateCRDSDK writes the kinds of the CRDs in src, a YAML stream, in lang
// (go, ts, py, kt, rs or cue), each at version or the version it stores: a
// kind's type and those nested in it, typed as the SDK's own Kubernetes
// types are, and a constructor setting its apiVersion and kind. name is the
// package a file of them is named after by default: the first label of the
// group of the kind first by name.
func GenerateCRDSDK(lang string, src []byte, version string, o PackageSDK) (name, code string, err error) {
	kinds, err := readCRDs(src, version)
	if err != nil {
		return "", "", err
	}
	sort.Slice(kinds, func(i, j int) bool { return kinds[i].kind < kinds[j].kind })
	code, err = crdCode(lang, kinds, o)
	return crdPackage(kinds), code, err
}

func crdCode(lang string, kinds []crdKind, o PackageSDK) (string, error) {
	switch lang {
	case "go":
		return crdGo(kinds, o.GoPackage)
	case "ts":
		return crdTS(kinds, o.TSImport)
	case "py":
		return crdPy(kinds)
	case "kt":
		if o.KtPackage == "" {
			return "", fmt.Errorf("the Kotlin package to write the types in is needed")
		}
		return crdKt(kinds, o.KtPackage)
	case "rs":
		return crdRs(kinds)
	case "cue":
		return crdCUE(kinds, o.GoPackage)
	}
	return "", fmt.Errorf("no SDK for %q: go, ts, py, kt, rs or cue", lang)
}

// crdPackage is the package name the kinds of kinds are written in by
// default: their group's first label, letters and digits only.
func crdPackage(kinds []crdKind) string {
	label, _, _ := strings.Cut(kinds[0].group, ".")
	var b strings.Builder
	for _, r := range strings.ToLower(label) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (k crdKind) apiVersion() string { return k.group + "/" + k.version }

func (k crdKind) doc() string {
	return fmt.Sprintf("is the %s kind, %s.", k.kind, k.apiVersion())
}

// crdHeader is the first line of a generated file.
const crdHeader = "Code generated from CustomResourceDefinitions by vela def gen-types; DO NOT EDIT."

// crdMirrors writes each kind and the types nested in it with emit, and
// then the kind's constructor with ctor, given the kind's fields.
func crdMirrors(kinds []crdKind, out *strings.Builder, emit func(name, doc string, fields []mirrorField), ctor func(k crdKind, fields []mirrorField)) {
	mb := &mirrorer{model: map[string]*genType{}, out: out, written: map[string]bool{}, emit: emit, extern: map[string]bool{"ObjectMeta": true}}
	for _, k := range kinds {
		mb.write(k.kind, k.doc(), k.schema)
		ctor(k, mb.fields(k.kind, k.schema))
	}
}

func crdGo(kinds []crdKind, pkg string) (string, error) {
	if pkg == "" {
		pkg = crdPackage(kinds)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// %s\n\npackage %s\n", crdHeader, pkg)
	crdMirrors(kinds, &b, func(name, doc string, fields []mirrorField) { writeMirror(&b, name, doc, fields) },
		func(k crdKind, _ []mirrorField) {
			fmt.Fprintf(&b, "\n// New%s is o, with apiVersion %s and kind %s.\nfunc New%s(o %s) %s {\n\to.%s = V(%q)\n\to.%s = V(%q)\n\treturn o\n}\n",
				k.kind, k.apiVersion(), k.kind, k.kind, k.kind, k.kind,
				exported(goIdent("apiVersion")), k.apiVersion(), exported(goIdent("kind")), k.kind)
		})
	return qualifySDK(b.String())
}

func crdTS(kinds []crdKind, sdk string) (string, error) {
	sdk = strings.TrimSuffix(sdk, "/")
	if sdk == "" {
		return "", fmt.Errorf("where TypeScript imports the SDK from is needed")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// %s\nimport { Expr } from %q;\nimport { ObjectMeta } from %q;\n", crdHeader, sdk+"/types", sdk+"/k8s")
	for _, k := range kinds {
		fmt.Fprintf(&b, "\n/** %s %s */\nexport type %s = %s;\n", k.kind, k.doc(), k.kind, tsExprType(k.schema))
		fn := "new" + k.kind
		fmt.Fprintf(&b, "\n/** %s is o, with apiVersion %s and kind %s. */\nexport function %s(o: Omit<%s, \"apiVersion\" | \"kind\">): %s {\n  return { apiVersion: %q, kind: %q, ...o };\n}\n",
			fn, k.apiVersion(), k.kind, fn, k.kind, k.kind, k.apiVersion(), k.kind)
	}
	return b.String(), nil
}

func crdPy(kinds []crdKind) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, pyHeader, "CustomResourceDefinitions by vela def gen-types")
	crdMirrors(kinds, &b, func(name, doc string, fields []mirrorField) { writeMirrorPy(&b, name, doc, fields) },
		func(k crdKind, _ []mirrorField) {
			fmt.Fprintf(&b, "\n\ndef new_%s(o: %s) -> %s:\n    \"\"\"o, with apiVersion %s and kind %s.\"\"\"\n    return dataclasses.replace(o, %s=%q, %s=%q)\n",
				pySnake(k.kind), k.kind, k.kind, k.apiVersion(), k.kind, pyName("apiVersion"), k.apiVersion(), pyName("kind"), k.kind)
		})
	out := strings.ReplaceAll(b.String(), "from .core import", "from vela_definitions.core import")
	out = strings.Replace(out, "from dataclasses import dataclass\n", "import dataclasses\nfrom dataclasses import dataclass\n", 1)
	return strings.Replace(out, "from vela_definitions.core import", "from vela_definitions.k8s import ObjectMeta, ObjectMetaRef\nfrom vela_definitions.core import", 1), nil
}

func crdKt(kinds []crdKind, pkg string) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// %s\n@file:Suppress(\"ClassName\", \"PropertyName\", \"unused\")\n\npackage %s\n\nimport %s.*\nimport %s.k8s.*\n", crdHeader, pkg, KotlinPackage, KotlinPackage)
	crdMirrors(kinds, &b, func(name, doc string, fields []mirrorField) { writeMirrorKt(&b, name, doc, fields) },
		func(k crdKind, fields []mirrorField) {
			var params, args []string
			for _, f := range fields {
				n := ktName(f.name)
				switch f.name {
				case "apiVersion":
					args = append(args, n+" = v("+ktString(k.apiVersion())+")")
				case "kind":
					args = append(args, n+" = v("+ktString(k.kind)+")")
				default:
					params = append(params, fmt.Sprintf("%s: Val<%s>? = null", n, ktType(f.plain)))
					args = append(args, n+" = "+n)
				}
			}
			fmt.Fprintf(&b, "\n/** new%s is a %s, with apiVersion %s and kind %s. */\nfun new%s(%s): %s = %s(%s)\n",
				k.kind, k.kind, k.apiVersion(), k.kind, k.kind, strings.Join(params, ", "), k.kind, k.kind, strings.Join(args, ", "))
		})
	return b.String(), nil
}

func crdRs(kinds []crdKind) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "//! %s\n#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]\n\nuse %s::*;\nuse %s::k8s::{ObjectMeta, ObjectMetaRef};\n", crdHeader, RustCrate, RustCrate)
	crdMirrors(kinds, &b, func(name, doc string, fields []mirrorField) { writeMirrorRs(&b, name, doc, fields) },
		func(k crdKind, _ []mirrorField) {
			fmt.Fprintf(&b, "\n/// new_%s is o, with apiVersion %s and kind %s.\npub fn new_%s(o: %s) -> %s {\n    %s { %s: %s.into(), %s: %s.into(), ..o }\n}\n",
				pySnake(k.kind), k.apiVersion(), k.kind, pySnake(k.kind), k.kind, k.kind, k.kind,
				rsName("apiVersion"), rsString(k.apiVersion()), rsName("kind"), rsString(k.kind))
		})
	return b.String(), nil
}

// crdCUE writes the kinds as a CUE package, for definitions written in CUE.
func crdCUE(kinds []crdKind, pkg string) (string, error) {
	if pkg == "" {
		pkg = crdPackage(kinds)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// %s\n\npackage %s\n\nimport \"vela/k8s\"\n", crdHeader, pkg)
	for _, k := range kinds {
		t := *k.schema
		t.fields = append([]genField(nil), t.fields...)
		for i := range t.fields {
			switch t.fields[i].name {
			case "apiVersion":
				t.fields[i].typ = &genType{kind: "enum", enums: []string{k.apiVersion()}}
			case "kind":
				t.fields[i].typ = &genType{kind: "enum", enums: []string{k.kind}}
			}
		}
		fmt.Fprintf(&b, "\n// #%s %s\n#%s: %s\n", k.kind, k.doc(), k.kind, cueTypeOf(&t, ""))
	}
	return b.String(), nil
}

// cueTypeOf is t as CUE, indented by ind.
func cueTypeOf(t *genType, ind string) string {
	switch t.kind {
	case "struct":
		if len(t.fields) == 0 {
			return "{...}"
		}
		var b strings.Builder
		b.WriteString("{\n")
		for _, f := range t.fields {
			if f.doc != "" {
				fmt.Fprintf(&b, "%s\t// %s\n", ind, f.doc)
			}
			opt := ""
			if f.optional {
				opt = "?"
			}
			fmt.Fprintf(&b, "%s\t%s%s: %s\n", ind, cueLabel(f.name), opt, cueTypeOf(f.typ, ind+"\t"))
		}
		if t.open {
			fmt.Fprintf(&b, "%s\t...\n", ind)
		}
		return b.String() + ind + "}"
	case "list":
		return "[..." + cueTypeOf(t.elem, ind) + "]"
	case "map":
		return "{[string]: " + cueTypeOf(t.elem, ind) + "}"
	case "enum":
		q := make([]string, len(t.enums))
		for i, e := range t.enums {
			q[i] = strconv.Quote(e)
		}
		return strings.Join(q, " | ")
	case "ref":
		return "k8s.#" + t.ref
	case "string", "bool", "int", "number":
		return t.kind
	case "intOrString":
		return "int | string"
	}
	return "_"
}

// cueLabel is name as a CUE label, quoted where it is not an identifier.
func cueLabel(name string) string {
	if identRE.MatchString(name) && !strings.HasPrefix(name, "#") && !strings.HasPrefix(name, "_") {
		return name
	}
	return strconv.Quote(name)
}
