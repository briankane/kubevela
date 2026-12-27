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
	"go/format"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Each role has a definition type in every SDK, named for the
// X-Definition it becomes (TraitDefinition), with the role's schema fields
// as its own. Their values are built like a spec's; what is not one of
// them goes in more (lets, conditions, hidden fields, markers) and with
// (values the spec is unified with), and publishing writes the role's kind.

// roleDef is a role: its kind, its definition type's name, and its schema's
// fields, embedded ones first.
type roleDef struct {
	kind, name string
	fields     []genField
}

// roleOrder is the roles in the order the SDKs declare them.
var roleOrder = []string{"Component", "Trait", "Policy", "WorkflowStep", "Source", "Trigger", "TriggerAction"}

// roleReserved are the definition types' own fields, which no role's schema
// may use.
var roleReserved = map[string]bool{"name": true, "imports": true, "helpers": true, "with": true, "more": true}

var roleDefs = sync.OnceValues(func() ([]roleDef, error) {
	model, _, err := genModel()
	if err != nil {
		return nil, err
	}
	var out []roleDef
	for _, role := range roleOrder {
		kind, _, err := roleMarkers("#" + role)
		if err != nil {
			return nil, err
		}
		t, ok := model[role]
		if !ok {
			return nil, fmt.Errorf("the schema has no #%s", role)
		}
		var fields []genField
		seen := map[string]bool{}
		var flatten func(t *genType)
		flatten = func(t *genType) {
			for _, e := range t.embeds {
				flatten(model[e])
			}
			for _, f := range t.fields {
				if !seen[f.name] {
					seen[f.name] = true
					fields = append(fields, f)
				}
			}
		}
		flatten(t)
		for _, f := range fields {
			if roleReserved[f.name] {
				return nil, fmt.Errorf("#%s.%s clashes with a definition type's own field", role, f.name)
			}
		}
		out = append(out, roleDef{kind: kind, name: role + "Definition", fields: fields})
	}
	return out, nil
})

func roleOfDef(kind string) (roleDef, error) {
	roles, err := roleDefs()
	if err != nil {
		return roleDef{}, err
	}
	for _, r := range roles {
		if r.kind == kind {
			return r, nil
		}
	}
	return roleDef{}, fmt.Errorf("no role of kind %q", kind)
}

func (r roleDef) has(name string) bool {
	for _, f := range r.fields {
		if f.name == name {
			return true
		}
	}
	return false
}

// roleSpec is a definition's spec split for its role's definition type.
type roleSpec struct {
	role   roleDef
	with   []gNode
	more   gObj
	fields []gField // the role's own fields, in the schema's order
}

// splitRole splits d's spec: the role's own fields, each a plain field
// once; their markers, and everything else of the spec's object, in more;
// and the values the object is unified with.
func splitRole(d *sdkDef) (roleSpec, error) {
	role, err := roleOfDef(d.kind)
	if err != nil {
		return roleSpec{}, err
	}
	out := roleSpec{role: role}
	obj, ok := d.spec.(gObj)
	if all, isAll := d.spec.(gAll); isAll && len(all.items) > 0 {
		if last, lok := all.items[len(all.items)-1].(gObj); lok {
			obj, ok = last, true
			out.with = all.items[:len(all.items)-1]
		}
	}
	if !ok {
		out.with = []gNode{d.spec}
		return out, nil
	}
	for _, f := range obj.fields {
		if f.kind != fPlain || !role.has(f.key) {
			out.more.fields = append(out.more.fields, f)
			continue
		}
		out.fields = append(out.fields, f)
	}
	// In the order the SDKs publish them, so code decompiled from a
	// publish writes them where the code it came from did.
	at := map[string]int{}
	for i, f := range role.fields {
		at[f.name] = i
	}
	slices.SortStableFunc(out.fields, func(a, b gField) int { return at[a.key] - at[b.key] })
	return out, nil
}

// roleLiteral writes s as a definition type's literal: name, imports,
// helpers, with, more, and then the role's fields, which publish ahead of
// more. field writes one named
// field, list a list of nodes, and note a comment line.
func roleLiteral(l lang, d *sdkDef, s roleSpec, ind string, field func(name, val string) string, fieldName func(string) string, list func([]string) string, strs func([]string) string) string {
	var b strings.Builder
	b.WriteString(ind + field("name", l.str(d.name)) + "\n")
	if len(d.imports) > 0 {
		q := make([]string, len(d.imports))
		for i, s := range d.imports {
			q[i] = l.str(s)
		}
		b.WriteString(ind + field("imports", strs(q)) + "\n")
	}
	if d.helpers != nil {
		b.WriteString(ind + field("helpers", l.helpers(d.helpers, ind)) + "\n")
	}
	if len(s.with) > 0 {
		w := make([]string, len(s.with))
		for i, n := range s.with {
			w[i] = l.node(n, ind)
		}
		b.WriteString(ind + field("with", list(w)) + "\n")
	}
	if len(s.more.fields) > 0 {
		b.WriteString(ind + field("more", l.node(s.more, ind)) + "\n")
	}
	for _, f := range s.fields {
		for _, line := range f.note {
			b.WriteString(strings.TrimRight(ind+l.comment+" "+line, " \t") + "\n")
		}
		// Markers, such as a patch's strategy, are the value's: a role's
		// field keeps its place in the schema's order, which CUE v0.14 needs
		// of errors read from patch (a comprehension over a field declared
		// after it can evaluate as empty).
		v := l.node(f.val, ind)
		if len(f.doc) > 0 {
			v = l.marked(v, f.doc)
		}
		b.WriteString(ind + field(fieldName(f.key), v) + "\n")
	}
	return b.String()
}

// roleDoc is a field's doc comment as one line per entry, or none.
func roleDoc(f genField) []string {
	if f.doc == "" {
		return nil
	}
	return strings.Split(f.doc, "\n")
}

func roleHeader(r roleDef) string {
	return r.name + " is a " + r.kind + " definition: its schema's fields, built like a spec."
}

// GenerateGoRoles writes the Go SDK's definition types, in package pkg.
func GenerateGoRoles(pkg string) (string, error) {
	roles, err := roleDefs()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// Code generated by structured.GenerateGoRoles. DO NOT EDIT.\n\npackage " + pkg + "\n")
	for _, r := range roles {
		fmt.Fprintf(&b, "\n// %s\ntype %s struct {\n", roleHeader(r), r.name)
		b.WriteString("\tName    string\n\tImports []string\n\t// Helpers are the types and values the spec uses that are not part of it.\n\tHelpers any\n")
		b.WriteString("\t// With are the values the spec is unified with.\n\tWith []any\n\t// More are the spec's other fields: lets, conditions, hidden fields and markers.\n\tMore Obj\n\n")
		for _, f := range r.fields {
			for _, line := range roleDoc(f) {
				b.WriteString("\t// " + line + "\n")
			}
			fmt.Fprintf(&b, "\t%s any\n", exported(goIdent(f.name)))
		}
		b.WriteString("}\n")
		fmt.Fprintf(&b, "\n// Publish is the document of d.\nfunc (d %s) Publish() ([]byte, error) {\n", r.name)
		fmt.Fprintf(&b, "\treturn publishRole(%q, d.Name, d.Imports, d.Helpers, d.With, d.More, Obj{\n", r.kind)
		for _, f := range r.fields {
			fmt.Fprintf(&b, "\t\t{%q, d.%s},\n", f.name, exported(goIdent(f.name)))
		}
		b.WriteString("\t})\n}\n")
	}
	src, err := format.Source([]byte(b.String()))
	return string(src), err
}

// GenerateTSRoles writes the TypeScript SDK's definition types.
func GenerateTSRoles() (string, error) {
	roles, err := roleDefs()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// Code generated by structured.GenerateTSRoles. DO NOT EDIT.\nimport { publishRole, RoleDefinition } from \"./typed\";\n")
	for _, r := range roles {
		fmt.Fprintf(&b, "\n/** %s */\nexport interface %s extends RoleDefinition {\n", roleHeader(r), r.name)
		for _, f := range r.fields {
			if d := roleDoc(f); d != nil {
				b.WriteString("  /** " + strings.Join(d, " ") + " */\n")
			}
			fmt.Fprintf(&b, "  %s?: unknown;\n", tsKey(f.name))
		}
		b.WriteString("}\n")
		names := make([]string, len(r.fields))
		for i, f := range r.fields {
			names[i] = strconv.Quote(f.name)
		}
		fmt.Fprintf(&b, "\n/** define%s publishes a %s definition. */\nexport function define%s(d: %s): string {\n  return publishRole(%q, d, [%s]);\n}\n",
			strings.TrimSuffix(r.name, "Definition"), r.kind, strings.TrimSuffix(r.name, "Definition"), r.name, r.kind, strings.Join(names, ", "))
	}
	return b.String(), nil
}

// GeneratePyRoles writes the Python SDK's definition functions, whose
// keyword arguments are the role's fields.
func GeneratePyRoles() (string, error) {
	roles, err := roleDefs()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("\"\"\"Code generated by structured.GeneratePyRoles. DO NOT EDIT.\n\nA definition of each role, by the role's own fields.\"\"\"\n")
	b.WriteString("from typing import Any, Optional, Sequence\n\nfrom vela_definitions.define import publish_role\n")
	for _, r := range roles {
		fn := "define_" + pySnake(strings.TrimSuffix(r.name, "Definition"))
		fmt.Fprintf(&b, "\n\ndef %s(\n    name: str,\n    *,\n    imports: Sequence[str] = (),\n    helpers: Any = \"\",\n    with_: Sequence[Any] = (),\n    more: Optional[Any] = None,\n", fn)
		for _, f := range r.fields {
			fmt.Fprintf(&b, "    %s: Any = None,\n", pyName(f.name))
		}
		fmt.Fprintf(&b, ") -> str:\n    \"\"\"A %s definition: with are the values its spec is unified with, and more\n    the spec's lets, conditions, hidden fields and markers.\"\"\"\n", r.kind)
		fmt.Fprintf(&b, "    return publish_role(%q, name, imports, helpers, with_, more, [\n", r.kind)
		for _, f := range r.fields {
			fmt.Fprintf(&b, "        (%q, %s),\n", f.name, pyName(f.name))
		}
		b.WriteString("    ])\n")
	}
	return b.String(), nil
}

// pySnake is a type name as a Python function's: WorkflowStep is workflow_step.
func pySnake(name string) string {
	var b strings.Builder
	for i, r := range name {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// GenerateKtRoles writes the Kotlin SDK's definition functions, whose named
// arguments are the role's fields.
func GenerateKtRoles(pkg string) (string, error) {
	roles, err := roleDefs()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// Code generated by structured.GenerateKtRoles. DO NOT EDIT.\n@file:JvmName(\"Roles\")\n\npackage " + pkg + "\n")
	for _, r := range roles {
		fn := "define" + strings.TrimSuffix(r.name, "Definition")
		fmt.Fprintf(&b, "\n/**\n * %s publishes a %s definition: with are the values its spec is unified\n * with, and more the spec's lets, conditions, hidden fields and markers.\n */\n", fn, r.kind)
		fmt.Fprintf(&b, "fun %s(\n    name: String,\n    imports: List<String> = listOf(),\n    helpers: Any? = \"\",\n    with: List<Any?> = listOf(),\n    more: Obj = obj(),\n", fn)
		for _, f := range r.fields {
			fmt.Fprintf(&b, "    %s: Any? = Absent,\n", ktName(f.name))
		}
		fmt.Fprintf(&b, "): String = publishRole(%s, name, imports, helpers, with, more, listOf(\n", ktString(r.kind))
		for _, f := range r.fields {
			fmt.Fprintf(&b, "    %s to %s,\n", ktString(f.name), ktName(f.name))
		}
		b.WriteString("))\n")
	}
	return b.String(), nil
}

// GenerateRsRoles writes the Rust SDK's definition structs.
func GenerateRsRoles() (string, error) {
	roles, err := roleDefs()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// Code generated by structured.GenerateRsRoles. DO NOT EDIT.\n#![allow(clippy::all)]\n\nuse crate::{publish_role, Field, Value};\n")
	for _, r := range roles {
		fmt.Fprintf(&b, "\n/// %s\n#[derive(Default)]\npub struct %s<'a> {\n", roleHeader(r), r.name)
		b.WriteString("    pub name: &'a str,\n    pub imports: Vec<&'a str>,\n    /// The types and values the spec uses that are not part of it.\n    pub helpers: Option<Value>,\n")
		b.WriteString("    /// The values the spec is unified with.\n    pub with: Vec<Value>,\n    /// The spec's other fields: lets, conditions, hidden fields and markers.\n    pub more: Value,\n")
		for _, f := range r.fields {
			for _, line := range roleDoc(f) {
				b.WriteString("    /// " + line + "\n")
			}
			fmt.Fprintf(&b, "    pub %s: Field,\n", rsName(f.name))
		}
		fmt.Fprintf(&b, "}\n\nimpl %s<'_> {\n    /// publish is the document the engine reads.\n    #[track_caller]\n    pub fn publish(self) -> String {\n", r.name)
		fmt.Fprintf(&b, "        publish_role(%q, self.name, self.imports, self.helpers, self.with, self.more, vec![\n", r.kind)
		for _, f := range r.fields {
			fmt.Fprintf(&b, "            (%q, self.%s),\n", f.name, rsName(f.name))
		}
		b.WriteString("        ])\n    }\n}\n")
	}
	return b.String(), nil
}
