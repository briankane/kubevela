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
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// addonDoc is an addon document as DecompileAddon reads it.
type addonDoc struct {
	Addon       string                     `json:"addon"`
	Version     string                     `json:"version"`
	Description string                     `json:"description"`
	Metadata    json.RawMessage            `json:"metadata"`
	Application *addonPkg                  `json:"application"`
	Components  map[string]*addonPkg       `json:"components"`
	Definitions []json.RawMessage          `json:"definitions"`
	Resources   map[string]json.RawMessage `json:"resources"`
	Schemas     map[string]string          `json:"schemas"`
	Files       map[string]string          `json:"files"`
	BinaryFiles map[string][]byte          `json:"binaryFiles"`
	Crates      []json.RawMessage          `json:"crates"`
}

type addonPkg struct {
	Imports []string        `json:"imports"`
	Fields  json.RawMessage `json:"fields"`
	YAML    bool            `json:"yaml"`
}

// addonArg is one argument of an addon builder call.
type addonArg struct {
	str    *string
	strs   []string
	data   *jsonVal
	member *crateMember
	isStrs bool
}

// addonCall is one call on the addon builder, by its Go name.
type addonCall struct {
	method string
	args   []addonArg
}

// DecompileAddon writes an addon document as a program in every SDK, which
// publishes the addon: one file for the addon and one for each definition it
// installs, named <name>-definition. Its CUE package and component templates
// are written as data in the document's encoding.
func DecompileAddon(doc []byte, bindings Bindings, layout CrateLayout) (*CrateCode, error) {
	var d addonDoc
	if err := json.Unmarshal(doc, &d); err != nil {
		return nil, err
	}
	out := &CrateCode{Name: d.Addon, Files: map[string]string{}}
	var crates []crateProgram
	for i, raw := range d.Crates {
		var cd crateDoc
		if err := json.Unmarshal(raw, &cd); err != nil {
			return nil, fmt.Errorf("crate %d: %w", i, err)
		}
		c, r, err := newCrateProgram(cd, bindings, cd.Crate)
		if err != nil {
			return nil, fmt.Errorf("crate %s: %w", cd.Crate, err)
		}
		out.Raw = append(out.Raw, r...)
		for _, m := range c.members() {
			writeMember(out.Files, m, layout)
		}
		if err := writeLocal(out.Files, c.local, layout); err != nil {
			return nil, fmt.Errorf("crate %s: %w", cd.Crate, err)
		}
		crates = append(crates, c)
	}
	var calls []addonCall
	str := func(s string) addonArg { return addonArg{str: &s} }
	data := func(raw []byte) (addonArg, error) {
		v, err := decodeOrdered(raw)
		return addonArg{data: v}, err
	}
	pkg := func(method string, name *string, p *addonPkg) error {
		fields, err := data(p.Fields)
		if err != nil {
			return err
		}
		if p.YAML {
			method = yamlMethod
		}
		var args []addonArg
		if name != nil {
			args = append(args, str(*name))
		}
		imports := append([]string{}, p.Imports...)
		args = append(args, addonArg{strs: imports, isStrs: true}, fields)
		calls = append(calls, addonCall{method, args})
		return nil
	}
	if len(d.Metadata) > 0 {
		m, err := data(d.Metadata)
		if err != nil {
			return nil, err
		}
		calls = append(calls, addonCall{tableMethod("Addon", "metadata"), []addonArg{m}})
	}
	if d.Application != nil {
		if err := pkg(tableMethod("Addon", "application"), nil, d.Application); err != nil {
			return nil, fmt.Errorf("application: %w", err)
		}
	}
	for _, n := range sortedKeysOf(d.Components) {
		name := n
		if err := pkg(tableMethod("Addon", "components"), &name, d.Components[n]); err != nil {
			return nil, fmt.Errorf("component %s: %w", n, err)
		}
	}
	var members []crateMember
	for _, raw := range d.Definitions {
		name, err := memberName(raw)
		if err != nil {
			return nil, err
		}
		base := name + "-definition"
		code, err := decompileMember(raw, bindings, base)
		if err != nil {
			return nil, fmt.Errorf("definition %s: %w", name, err)
		}
		out.Raw = append(out.Raw, code.Raw...)
		m := crateMember{base, code}
		members = append(members, m)
		calls = append(calls, addonCall{tableMethod("Addon", "definitions"), []addonArg{{member: &m}}})
	}
	for _, n := range sortedKeysOf(d.Resources) {
		v, err := data(d.Resources[n])
		if err != nil {
			return nil, err
		}
		calls = append(calls, addonCall{tableMethod("Addon", "resources"), []addonArg{str(n), v}})
	}
	for _, n := range sortedKeysOf(d.Schemas) {
		calls = append(calls, addonCall{tableMethod("Addon", "schemas"), []addonArg{str(n), str(d.Schemas[n])}})
	}
	for _, n := range sortedKeysOf(d.Files) {
		calls = append(calls, addonCall{tableMethod("Addon", "files"), []addonArg{str(n), str(d.Files[n])}})
	}
	for _, n := range sortedKeysOf(d.BinaryFiles) {
		b64, _ := json.Marshal(d.BinaryFiles[n])
		text, _ := strconv.Unquote(string(b64))
		calls = append(calls, addonCall{tableMethod("Addon", "binaryFiles"), []addonArg{str(n), str(text)}})
	}
	for _, m := range members {
		writeMember(out.Files, m, layout)
	}
	p := addonProgram{doc: d, calls: calls, members: members, crates: crates}
	var err error
	for _, f := range []struct {
		path string
		code func() (string, error)
	}{
		{"go/addon.go", p.goCode},
		{"ts/addon.ts", func() (string, error) { return p.tsCode(layout.TSRoot) }},
		{"py/addon.py", p.pyCode},
		{"kt/Addon.kt", func() (string, error) { return p.ktCode(layout.Package) }},
		{"rs/main.rs", p.rsCode},
	} {
		if out.Files[f.path], err = f.code(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func sortedKeysOf[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

type addonProgram struct {
	doc     addonDoc
	calls   []addonCall
	members []crateMember
	crates  []crateProgram
}

// crateFuncs are a function per crate building it, in the language named,
// with their names; fn writes one function from its name and the block.
func (p addonProgram) crateFuncs(lang, ind string, name func(string) string, fn func(name, block string) string) (string, []string, error) {
	var b strings.Builder
	var names []string
	for _, c := range p.crates {
		block, err := c.block(lang, ind)
		if err != nil {
			return "", nil, err
		}
		n := name(c.doc.Crate)
		names = append(names, n)
		b.WriteString(fn(n, block))
	}
	return b.String(), names, nil
}

// crateImports are the crates' members' imports in the language named.
func (p addonProgram) crateImports(lang string) string {
	var b strings.Builder
	for _, c := range p.crates {
		b.WriteString(c.imports(lang))
	}
	return b.String()
}

// addonLang is how one language writes an addon builder call's arguments.
type addonLang struct {
	lang   string // go, ts, py, kt or rs: builderName names its methods
	str    func(string) string
	strs   func([]string) string
	data   func(v *jsonVal, ind string) string
	member func(m crateMember) string
}

func (p addonProgram) callText(l addonLang, c addonCall, ind string) string {
	args := make([]string, 0, len(c.args))
	for _, a := range c.args {
		switch {
		case a.member != nil:
			args = append(args, l.member(*a.member))
		case a.isStrs:
			args = append(args, l.strs(a.strs))
		case a.data != nil:
			args = append(args, l.data(a.data, ind))
		default:
			args = append(args, l.str(*a.str))
		}
	}
	return builderName(l.lang, c.method) + "(" + strings.Join(args, ", ") + ")"
}

// ---- Go

func (p addonProgram) goCode() (string, error) {
	l := addonLang{
		lang: "go",
		str:  goString,
		strs: func(xs []string) string {
			if len(xs) == 0 {
				return "nil"
			}
			q := make([]string, len(xs))
			for i, x := range xs {
				q[i] = strconv.Quote(x)
			}
			return "[]string{" + strings.Join(q, ", ") + "}"
		},
		data:   goData,
		member: func(m crateMember) string { return m.code.GoFunc + "()" },
	}
	var b strings.Builder
	b.WriteString("// Code generated by structured.DecompileAddon. DO NOT EDIT.\n\n")
	b.WriteString("// Command " + p.doc.Addon + " is the " + p.doc.Addon + " addon written with the Go SDK. It prints\n// the addon document.\npackage main\n\n")
	b.WriteString("import (\n\t\"fmt\"\n\t\"os\"\n\n\t\"" + sdkImport + "\"\n)\n\n")
	b.WriteString("func main() {\n\tdoc, err := addon().Publish()\n\tif err != nil {\n\t\tfmt.Fprintln(os.Stderr, err)\n\t\tos.Exit(1)\n\t}\n\tfmt.Print(string(doc))\n}\n\n")
	b.WriteString("// addon is the " + p.doc.Addon + " addon.\nfunc addon() *sdk.Addon {\n")
	funcs, names, err := p.crateFuncs("go", "\t", func(n string) string { return "crate" + goName(n) }, func(n, block string) string {
		return "\n// " + n + " is the addon's crate it names.\nfunc " + n + "() *sdk.Crate {\n" + block + "\treturn c\n}\n"
	})
	if err != nil {
		return "", err
	}
	crates := ""
	if len(names) > 0 {
		crates = ", Crates: []*sdk.Crate{" + strings.Join(names, "(), ") + "()}"
	}
	b.WriteString("\ta := &sdk.Addon{Name: " + strconv.Quote(p.doc.Addon) + ", Version: " + strconv.Quote(p.doc.Version) + ", Description: " + strconv.Quote(p.doc.Description) + crates + "}\n")
	for _, c := range p.calls {
		b.WriteString("\ta." + p.callText(l, c, "\t") + "\n")
	}
	b.WriteString("\treturn a\n}\n" + funcs)
	return b.String(), nil
}

// goString is s as a Go literal: raw where that reads better and can say it.
func goString(s string) string {
	if strings.Contains(s, "\n") && !strings.ContainsAny(s, "`\r") {
		return "`" + s + "`"
	}
	return strconv.Quote(s)
}

// ---- TypeScript

func (p addonProgram) tsCode(root string) (string, error) {
	l := addonLang{
		lang:   "ts",
		str:    jsString,
		strs:   jsStrings,
		data:   tsData,
		member: func(m crateMember) string { return tsName(m.base) },
	}
	var b strings.Builder
	b.WriteString("// The " + p.doc.Addon + " addon, decompiled by structured.DecompileAddon. It prints the addon document.\n")
	funcs, names, err := p.crateFuncs("ts", "\t", func(n string) string { return "crate" + goName(n) }, func(n, block string) string {
		return "\n/** " + n + " is the addon's crate it names. */\nfunction " + n + "(): Crate {\n" + block + "\treturn c;\n}\n"
	})
	if err != nil {
		return "", err
	}
	imported := "Addon"
	crates := ""
	if len(names) > 0 {
		imported = "Addon, Crate"
		crates = ", [" + strings.Join(names, "(), ") + "()]"
	}
	b.WriteString("import { " + imported + " } from " + jsString(root+"/crate") + ";\n")
	for _, m := range p.members {
		b.WriteString("import { " + tsName(m.base) + " } from " + jsString("./"+m.base) + ";\n")
	}
	b.WriteString(p.crateImports("ts"))
	b.WriteString(funcs)
	b.WriteString("\nconst a = new Addon(" + jsString(p.doc.Addon) + ", " + jsString(p.doc.Version) + ", " + jsString(p.doc.Description) + crates + ");\n")
	for _, c := range p.calls {
		b.WriteString("a." + p.callText(l, c, "") + ";\n")
	}
	b.WriteString("\nconsole.log(a.publish());\n")
	return b.String(), nil
}

func jsStrings(xs []string) string {
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = jsString(x)
	}
	return "[" + strings.Join(q, ", ") + "]"
}

// ---- Python

func (p addonProgram) pyCode() (string, error) {
	l := addonLang{
		lang:   "py",
		str:    jsString,
		strs:   jsStrings,
		data:   pyData,
		member: func(m crateMember) string { return rsSnake(m.base) },
	}
	var b strings.Builder
	b.WriteString(`"""The ` + p.doc.Addon + ` addon, decompiled by structured.DecompileAddon. It prints the addon document."""` + "\n")
	funcs, names, err := p.crateFuncs("py", "    ", func(n string) string { return "crate_" + rsSnake(n) }, func(n, block string) string {
		return "\n\ndef " + n + "():\n    \"\"\"The addon's crate it names.\"\"\"\n" + block + "    return c\n"
	})
	if err != nil {
		return "", err
	}
	imported := "Addon"
	crates := ""
	if len(names) > 0 {
		imported = "Addon, Crate"
		crates = ", [" + strings.Join(names, "(), ") + "()]"
	}
	b.WriteString("from vela_definitions.crate import " + imported + "\n")
	for _, m := range p.members {
		b.WriteString("from " + rsSnake(m.base) + " import " + rsSnake(m.base) + "\n")
	}
	b.WriteString(p.crateImports("py"))
	if funcs != "" {
		b.WriteString(funcs + "\n")
	}
	b.WriteString("\na = Addon(" + jsString(p.doc.Addon) + ", " + jsString(p.doc.Version) + ", " + jsString(p.doc.Description) + crates + ")\n")
	for _, c := range p.calls {
		b.WriteString("a." + p.callText(l, c, "") + "\n")
	}
	b.WriteString("\nprint(a.publish())\n")
	return b.String(), nil
}

// ---- Kotlin

func (p addonProgram) ktCode(pkg string) (string, error) {
	l := addonLang{
		lang: "kt",
		str:  ktString,
		strs: func(xs []string) string {
			if len(xs) == 0 {
				return "listOf()"
			}
			q := make([]string, len(xs))
			for i, x := range xs {
				q[i] = ktString(x)
			}
			return "listOf(" + strings.Join(q, ", ") + ")"
		},
		data:   ktData,
		member: func(m crateMember) string { return m.code.KtFunc + "()" },
	}
	var b strings.Builder
	b.WriteString("// The " + p.doc.Addon + " addon, decompiled by structured.DecompileAddon. It prints the addon document.\n")
	funcs, names, err := p.crateFuncs("kt", "\t", func(n string) string { return "crate" + goName(n) }, func(n, block string) string {
		return "\n/** " + n + " is the addon's crate it names. */\nprivate fun " + n + "(): Crate {\n" + block + "\treturn c\n}\n"
	})
	if err != nil {
		return "", err
	}
	crates := ""
	b.WriteString("package " + pkg + "\n\nimport " + KotlinPackage + ".Addon\n")
	if len(names) > 0 {
		b.WriteString("import " + KotlinPackage + ".Crate\n")
		crates = ", listOf(" + strings.Join(names, "(), ") + "())"
	}
	b.WriteString("\nfun main() {\n")
	b.WriteString("\tval a = Addon(" + ktString(p.doc.Addon) + ", " + ktString(p.doc.Version) + ", " + ktString(p.doc.Description) + crates + ")\n")
	for i := range p.calls {
		b.WriteString("\tpart" + strconv.Itoa(i) + "(a)\n")
	}
	b.WriteString("\tprintln(a.publish())\n}\n")
	// Each call is a function of its own, since the JVM caps one method's
	// bytecode, which an addon's data in one would pass.
	for i, c := range p.calls {
		b.WriteString("\nprivate fun part" + strconv.Itoa(i) + "(a: Addon) {\n\ta." + p.callText(l, c, "\t") + "\n}\n")
	}
	b.WriteString(funcs)
	return b.String(), nil
}

// ---- Rust

func (p addonProgram) rsCode() (string, error) {
	l := addonLang{
		lang: "rs",
		str:  rsString,
		strs: func(xs []string) string {
			q := make([]string, len(xs))
			for i, x := range xs {
				q[i] = rsString(x)
			}
			return "&[" + strings.Join(q, ", ") + "]"
		},
		data:   rsData,
		member: func(m crateMember) string { return rsSnake(m.base) + "::" + m.code.RsFunc + "()" },
	}
	var b strings.Builder
	b.WriteString("// The " + p.doc.Addon + " addon, decompiled by structured.DecompileAddon. It prints the addon document.\n")
	b.WriteString("#![allow(clippy::all)]\n#![recursion_limit = \"1024\"]\n\n")
	for _, m := range p.members {
		b.WriteString("#[path = " + strconv.Quote(rsSnake(m.base)+".rs") + "]\nmod " + rsSnake(m.base) + ";\n")
	}
	b.WriteString(p.crateImports("rs"))
	funcs, names, err := p.crateFuncs("rs", "\t", func(n string) string { return "crate_" + rsSnake(n) }, func(n, block string) string {
		return "\n/// " + n + " is the addon's crate it names.\nfn " + n + "() -> Crate {\n" + block + "\tc\n}\n"
	})
	if err != nil {
		return "", err
	}
	b.WriteString("\nuse " + RustCrate + "::*;\n\nfn main() {\n")
	refs := make([]string, len(names))
	for i, n := range names {
		b.WriteString("\tlet " + n + " = " + n + "();\n")
		refs[i] = "&" + n
	}
	b.WriteString("\tlet mut a = Addon::new(" + rsString(p.doc.Addon) + ", " + rsString(p.doc.Version) + ", " + rsString(p.doc.Description) + ", vec![" + strings.Join(refs, ", ") + "]);\n")
	for _, c := range p.calls {
		b.WriteString("\ta." + p.callText(l, c, "\t") + ";\n")
	}
	b.WriteString("\tprintln!(\"{}\", a.publish());\n}\n" + funcs)
	return b.String(), nil
}
