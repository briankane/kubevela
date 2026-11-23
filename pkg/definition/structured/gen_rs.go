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
	"fmt"
	"strings"
	"unicode"
)

// The Rust mirrors are the Go mirrors' model printed as Rust: a struct whose
// fields are each a Val, built with ..Default::default() for those left
// out, and an XRef wrapper reading its fields as typed references.

// RustCrate is the Rust SDK's crate, as code that uses it names it.
const RustCrate = "vela_definitions"

var rsKeywords = map[string]bool{"as": true, "async": true, "await": true, "break": true, "const": true, "continue": true,
	"dyn": true, "else": true, "enum": true, "extern": true, "false": true, "fn": true, "for": true, "if": true, "impl": true,
	"in": true, "let": true, "loop": true, "match": true, "mod": true, "move": true, "mut": true, "pub": true, "ref": true,
	"return": true, "static": true, "struct": true, "trait": true, "true": true, "type": true, "unsafe": true, "use": true,
	"where": true, "while": true, "abstract": true, "become": true, "box": true, "do": true, "final": true, "macro": true,
	"override": true, "priv": true, "typeof": true, "unsized": true, "virtual": true, "yield": true, "try": true, "gen": true}

// rsSnake is a name in snake_case; an acronym stays one word: HTTPGet is
// http_get.
func rsSnake(name string) string {
	rs := []rune(goIdent(name))
	var b strings.Builder
	for i, r := range rs {
		if unicode.IsUpper(r) && i > 0 && rs[i-1] != '_' {
			prevLower := !unicode.IsUpper(rs[i-1])
			nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			if prevLower || nextLower {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// RsIdent makes n a Rust identifier, for code that names a generated module.
func RsIdent(n string) string { return rsIdent(n) }

// rsIdent makes n an identifier: a keyword is raw, and the few that cannot
// be take a trailing underscore.
func rsIdent(n string) string {
	switch {
	case n == "self" || n == "super" || n == "crate" || n == "Self" || n == "_":
		return n + "_"
	case rsKeywords[n]:
		return "r#" + n
	case n != "" && unicode.IsDigit(rune(n[0])):
		return "_" + n
	}
	return n
}

// rsName is a JSON name as a Rust field.
func rsName(name string) string { return rsIdent(rsSnake(name)) }

// rsConst is a binding's constant: KubeDelete is KUBE_DELETE.
func rsConst(name string) string { return strings.ToUpper(rsSnake(name)) }

// rsType is a Go mirror's plain type as Rust.
func rsType(plain string) string {
	switch {
	case plain == "string":
		return "String"
	case plain == "int":
		return "i64"
	case plain == "float64":
		return "f64"
	case plain == "bool":
		return "bool"
	case plain == "any":
		return "Value"
	case strings.HasPrefix(plain, "map[string]"):
		return "std::collections::BTreeMap<String, Val<" + rsType(strings.TrimPrefix(plain, "map[string]")) + ">>"
	case strings.HasPrefix(plain, "[]"):
		return "Vec<Val<" + rsType(strings.TrimPrefix(plain, "[]")) + ">>"
	}
	return plain
}

func rsDoc(s string) string { return strings.ReplaceAll(s, "\n", " ") }

func writeMirrorRs(b *strings.Builder, name, doc string, fields []mirrorField) {
	if doc == "" {
		doc = "is generated."
	}
	fmt.Fprintf(b, "\n/// %s %s\n#[derive(Default)]\npub struct %s {\n", name, rsDoc(doc), name)
	for _, f := range fields {
		if f.doc != "" {
			fmt.Fprintf(b, "    /// %s\n", rsDoc(f.doc))
		}
		fmt.Fprintf(b, "    pub %s: Val<%s>,\n", rsName(f.name), rsType(f.plain))
	}
	b.WriteString("}\n\n")
	fmt.Fprintf(b, "impl IntoValue for %s {\n    fn into_value(self) -> Value {\n        fields(vec![", name)
	for i, f := range fields {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "(%q, self.%s.into_value())", f.name, rsName(f.name))
	}
	b.WriteString("])\n    }\n}\n\n")
	fmt.Fprintf(b, "impl From<%s> for Val<%s> {\n    fn from(x: %s) -> Self {\n        as_val(x)\n    }\n}\n", name, name, name)
	fmt.Fprintf(b, "\n/// %sRef reads a %s through its fields.\npub struct %sRef(pub Ref<%s>);\n", name, name, name, name)
	fmt.Fprintf(b, "\nimpl From<Ref<%s>> for %sRef {\n    fn from(r: Ref<%s>) -> Self {\n        %sRef(r)\n    }\n}\n", name, name, name, name)
	if len(fields) == 0 {
		return
	}
	fmt.Fprintf(b, "\nimpl %sRef {\n", name)
	for _, f := range fields {
		if f.mirror != "" {
			fmt.Fprintf(b, "    pub fn %s(&self) -> %sRef {\n        %sRef(self.0.child(%q))\n    }\n", rsName(f.name), f.mirror, f.mirror, f.name)
		} else {
			fmt.Fprintf(b, "    pub fn %s(&self) -> Ref<%s> {\n        self.0.child(%q)\n    }\n", rsName(f.name), rsType(f.plain), f.name)
		}
	}
	b.WriteString("}\n")
}

const rsHeader = "//! Code generated from %s; DO NOT EDIT.\n#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]\n\nuse %s::{IntoValue, IntOrString, Ref, Val, Value, Action, PackageSchema, as_val, fields};\n"

// GenerateRsSchema writes the schema's built-in types, the status, and the
// context registry's types as a Rust module of the SDK.
func GenerateRsSchema() (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, rsHeader, "the vela/definition schema and the context registry", "crate")
	b.WriteString("use crate::TypeOf;\n")
	builtins, err := schemaMirrors(&b, func(name, doc string, fields []mirrorField) { writeMirrorRs(&b, name, doc, fields) })
	if err != nil {
		return "", err
	}
	for _, n := range builtins {
		fmt.Fprintf(&b, "\n/// The built-in type %s, for a parameter.\npub const %s_TYPE: TypeOf<%s> = TypeOf::new(%q);\n", n, rsConst(n), n, PackageName+".#"+n)
	}
	return b.String(), nil
}

// GenerateRsKube writes the Kubernetes API types reachable from roots as a
// Rust module of the SDK.
func GenerateRsKube(roots ...any) (string, error) {
	types, order, err := kubeMirrors(roots...)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, rsHeader, "the Kubernetes API types", "crate")
	for _, n := range order {
		writeMirrorRs(&b, n, "is the Kubernetes API type, every field taking a Val.", types[n])
	}
	return b.String(), nil
}

// GenerateRsProviders writes provider packages' actions as a Rust module:
// each action's $params and $returns as mirrors, and the action a
// definition calls. sdk is the path the module reaches the SDK by: crate
// inside it, vela_definitions outside.
func GenerateRsProviders(sdk string, pkgs map[string]string) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, rsHeader, "the provider packages", sdk)
	mb := &mirrorer{model: map[string]*genType{}, out: &b, written: map[string]bool{}, emit: func(name, doc string, fields []mirrorField) {
		writeMirrorRs(&b, name, doc, fields)
	}}
	err := providerActions(pkgs, func(path, name, action string, pt, rt *genType) {
		mb.write(name+"Params", "is what "+name+" takes.", pt)
		mb.write(name+"Returns", "is what "+name+" returns.", rt)
		fmt.Fprintf(&b, "\n/// The action %s of %s.\npub const %s: Action<%sParams, %sReturns, %sReturnsRef> = Action::new(%q, %q, %sReturnsRef);\n", action, path, rsConst(name), name, name, name, path, action, name)
		if resourceAction(pt, rt) {
			writeOfRs(&b, name, mb.fields(name+"Params", pt), mb.fields(name+"Returns", rt))
		}
	})
	if err != nil {
		return "", err
	}
	err = packageSchemas(pkgs, func(path, name, def string) {
		fmt.Fprintf(&b, "\n/// The definition %s of %s.\npub const %s: PackageSchema = PackageSchema::new(%q, %q);\n", def, path, rsConst(name), path, def)
	})
	return b.String(), err
}
