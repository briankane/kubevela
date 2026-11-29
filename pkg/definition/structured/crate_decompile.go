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
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// CrateCode is a crate as a program in every SDK, each file by its path in
// the crate's directory: go/, ts/, py/, kt/ and rs/.
type CrateCode struct {
	Name  string
	Files map[string]string
	// Raw are the parts of its members no SDK says in its own terms, which
	// the code writes as CUE through the SDK's raw escape.
	Raw []string
}

// CrateLayout is where a crate's code sits: Package is its Kotlin package,
// TSRoot the TypeScript SDK's directory from the crate's ts/. Its Go is a
// command, package main.
type CrateLayout struct {
	Package, TSRoot string
}

// crateDoc is a crate document as DecompileCrate reads it.
type crateDoc struct {
	Crate       string            `json:"crate"`
	Version     string            `json:"version"`
	Description string            `json:"description"`
	Placement   string            `json:"placement"`
	Install     json.RawMessage   `json:"install"`
	Auxiliary   []json.RawMessage `json:"auxiliary"`
	Lines       []struct {
		APIVersion string          `json:"apiVersion"`
		Enabled    *bool           `json:"enabled"`
		Placement  string          `json:"placement"`
		When       json.RawMessage `json:"when"`
		Packages   []struct {
			Name      string            `json:"name"`
			Templates map[string]string `json:"templates"`
		} `json:"packages"`
		Definitions []json.RawMessage `json:"definitions"`
		Resources   []json.RawMessage `json:"resources"`
	} `json:"lines"`
}

// crateMember is a member definition's code and the name its code goes by.
type crateMember struct {
	base string
	code *SDKCode
}

// DecompileCrate writes a crate document as a program in every SDK, which
// publishes the crate: one file for the crate and one for each member
// definition, named for its line and its name. A member is a definition
// document, or a definition in CUE as a string.
func DecompileCrate(doc []byte, bindings Bindings, layout CrateLayout) (*CrateCode, error) {
	var d crateDoc
	if err := json.Unmarshal(doc, &d); err != nil {
		return nil, err
	}
	out := &CrateCode{Name: d.Crate, Files: map[string]string{}}
	member := func(raw json.RawMessage, base string) (crateMember, error) {
		code, err := decompileMember(raw, bindings, base)
		if err != nil {
			return crateMember{}, fmt.Errorf("%s: %w", base, err)
		}
		out.Raw = append(out.Raw, code.Raw...)
		return crateMember{base, code}, nil
	}
	c := crateProgram{doc: d, lines: make([]crateLine, len(d.Lines))}
	if len(d.Install) > 0 {
		m, err := member(d.Install, "install")
		if err != nil {
			return nil, err
		}
		c.install = &m
	}
	for i, l := range d.Lines {
		cl := &c.lines[i]
		if len(l.When) > 0 {
			m, err := member(l.When, l.APIVersion+"-enabled")
			if err != nil {
				return nil, err
			}
			cl.when = &m
		}
		for _, raw := range l.Definitions {
			name, err := memberName(raw)
			if err != nil {
				return nil, err
			}
			m, err := member(raw, l.APIVersion+"-"+name)
			if err != nil {
				return nil, err
			}
			cl.defs = append(cl.defs, m)
		}
	}
	for _, m := range c.members() {
		writeMember(out.Files, m, layout)
	}
	var err error
	if out.Files["go/crate.go"], err = c.goCode(); err != nil {
		return nil, err
	}
	out.Files["ts/crate.ts"], err = c.tsCode(layout.TSRoot)
	if err != nil {
		return nil, err
	}
	if out.Files["py/crate.py"], err = c.pyCode(); err != nil {
		return nil, err
	}
	if out.Files["kt/Crate.kt"], err = c.ktCode(layout.Package); err != nil {
		return nil, err
	}
	if out.Files["rs/main.rs"], err = c.rsCode(); err != nil {
		return nil, err
	}
	return out, nil
}

// decompileMember is a member's code in every SDK, its functions named for
// base: a definition document as it is, and CUE as idiom writes it.
func decompileMember(raw json.RawMessage, bindings Bindings, base string) (*SDKCode, error) {
	var src string
	exact := false
	if json.Unmarshal(raw, &src) != nil {
		var err error
		if src, err = FromJSON(raw); err != nil {
			return nil, err
		}
		exact = true
	} else if _, ok, err := parse(src); err != nil {
		return nil, err
	} else if !ok {
		if src, err = FromLegacy(src); err != nil {
			return nil, err
		}
	}
	d, err := readSDKDef(src, bindings, exact)
	if err != nil {
		return nil, err
	}
	out, err := emitSDK(d, base)
	if err != nil {
		return nil, err
	}
	out.Raw = d.cue
	return out, nil
}

// memberName is the name a member document or CUE definition declares.
func memberName(raw json.RawMessage) (string, error) {
	var src string
	if json.Unmarshal(raw, &src) != nil {
		var head struct{ Name string }
		if err := json.Unmarshal(raw, &head); err != nil {
			return "", err
		}
		return head.Name, nil
	}
	if m := cueDefName.FindStringSubmatch(src); m != nil {
		return m[1], nil
	}
	return "", fmt.Errorf("a member names no definition")
}

// cueDefName is the label of a definition's top-level field.
var cueDefName = regexp.MustCompile(`(?m)^"?([a-z0-9][a-z0-9.-]*)"?\s*:\s*(definition\.#|\{)`)

// writeMember adds a member's file in each language, which defines it rather
// than printing it.
func writeMember(files map[string]string, m crateMember, layout CrateLayout) {
	c := m.code
	head := "// " + c.Name + ", decompiled by structured.DecompileCrate.\n"
	files["go/"+m.base+".go"] = strings.Replace(strings.Replace(c.Go,
		"// Code generated by structured.GenerateSDK from the CUE port. DO NOT EDIT.", "// Code generated by structured.DecompileCrate. DO NOT EDIT.", 1),
		"\npackage ported\n", "\npackage main\n", 1)
	ts := strings.Replace(afterFirstLine(c.TS), `"../../ts/`, `"`+layout.TSRoot+`/`, -1)
	ts = strings.Replace(ts, "console.log(", "export const "+tsName(m.base)+" = ", 1)
	files["ts/"+m.base+".ts"] = head + trimLast(ts, "}));\n", "});\n")
	py := strings.Replace(afterFirstLine(c.Python), "print(", rsSnake(m.base)+" = ", 1)
	files["py/"+rsSnake(m.base)+".py"] = `"""` + c.Name + `, decompiled by structured.DecompileCrate."""` + "\n" + trimLast(py, "))\n", ")\n")
	files["kt/"+goName(m.base)+".kt"] = head + strings.Replace(afterFirstLine(c.Kotlin), "package ported\n", "package "+layout.Package+"\n", 1)
	files["rs/"+rsSnake(m.base)+".rs"] = head + afterFirstLine(c.Rust)
}

func afterFirstLine(s string) string {
	_, rest, _ := strings.Cut(s, "\n")
	return rest
}

// trimLast is s with its last old replaced by new.
func trimLast(s, old, new string) string {
	i := strings.LastIndex(s, old)
	if i < 0 {
		return s
	}
	return s[:i] + new + s[i+len(old):]
}

func tsName(base string) string { return strings.Trim(ktFunc(base), "`") }

// crateProgram is a crate document and its members' code.
type crateProgram struct {
	doc     crateDoc
	install *crateMember
	lines   []crateLine
}

type crateLine struct {
	when *crateMember
	defs []crateMember
}

func (c crateProgram) members() []crateMember {
	var ms []crateMember
	if c.install != nil {
		ms = append(ms, *c.install)
	}
	for _, l := range c.lines {
		if l.when != nil {
			ms = append(ms, *l.when)
		}
		ms = append(ms, l.defs...)
	}
	return ms
}

// crateLang is how one language writes the crate's own calls and data.
type crateLang struct {
	call  func(fn string, args ...string) string // a member call, or a builder method on the chain
	str   func(string) string
	data  func(v *jsonVal, ind string) string
	pkg   func(files map[string]string, ind string) string
	fn    func(m crateMember) string // the call that publishes a member
	tbool func(bool) string
}

// chain is a line's builder calls, one to a line.
func (c crateProgram) chain(l crateLang, i int, ind string) ([]string, error) {
	dl := c.doc.Lines[i]
	var calls []string
	if dl.Placement != "" {
		calls = append(calls, l.call("placement", l.str(dl.Placement)))
	}
	if dl.Enabled != nil {
		calls = append(calls, l.call("enabled", l.tbool(*dl.Enabled)))
	}
	if w := c.lines[i].when; w != nil {
		calls = append(calls, l.call("enabledWhen", l.fn(*w)))
	}
	for _, p := range dl.Packages {
		calls = append(calls, l.call("package", l.str(p.Name), l.pkg(p.Templates, ind)))
	}
	for _, m := range c.lines[i].defs {
		calls = append(calls, l.call("definition", l.fn(m)))
	}
	for _, r := range dl.Resources {
		v, err := decodeOrdered(r)
		if err != nil {
			return nil, err
		}
		calls = append(calls, l.call("resource", l.data(v, ind)))
	}
	return calls, nil
}

// auxiliary are the crate-wide resources, each as the language writes data.
func (c crateProgram) auxiliary(l crateLang, ind string) ([]string, error) {
	var out []string
	for _, r := range c.doc.Auxiliary {
		v, err := decodeOrdered(r)
		if err != nil {
			return nil, err
		}
		out = append(out, l.data(v, ind))
	}
	return out, nil
}

func sortedFiles(files map[string]string) []string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// ---- Go

func (c crateProgram) goCode() (string, error) {
	l := crateLang{
		call: func(fn string, args ...string) string {
			return strings.ToUpper(fn[:1]) + fn[1:] + "(" + strings.Join(args, ", ") + ")"
		},
		str:   strconv.Quote,
		tbool: strconv.FormatBool,
		fn:    func(m crateMember) string { return m.code.GoFunc + "()" },
		data:  goData,
		pkg: func(files map[string]string, ind string) string {
			var b strings.Builder
			b.WriteString("map[string]string{\n")
			for _, n := range sortedFiles(files) {
				b.WriteString(ind + "\t" + strconv.Quote(n) + ": " + strconv.Quote(files[n]) + ",\n")
			}
			return b.String() + ind + "}"
		},
	}
	var b strings.Builder
	b.WriteString("// Code generated by structured.DecompileCrate. DO NOT EDIT.\n\n")
	b.WriteString("// Command " + c.doc.Crate + " is the " + c.doc.Crate + " crate written with the Go SDK. It prints\n// the crate document.\npackage main\n\n")
	b.WriteString("import (\n\t\"fmt\"\n\t\"os\"\n\n\t\"" + sdkImport + "\"\n)\n\n")
	b.WriteString("func main() {\n\tdoc, err := crate().Publish()\n\tif err != nil {\n\t\tfmt.Fprintln(os.Stderr, err)\n\t\tos.Exit(1)\n\t}\n\tfmt.Print(string(doc))\n}\n\n")
	b.WriteString("// crate is the " + c.doc.Crate + " crate.\nfunc crate() *sdk.Crate {\n")
	fields := []string{"Name: " + strconv.Quote(c.doc.Crate), "Version: " + strconv.Quote(c.doc.Version)}
	if c.doc.Description != "" {
		fields = append(fields, "Description: "+strconv.Quote(c.doc.Description))
	}
	if c.doc.Placement != "" {
		fields = append(fields, "Placement: "+strconv.Quote(c.doc.Placement))
	}
	b.WriteString("\tc := &sdk.Crate{" + strings.Join(fields, ", ") + "}\n")
	if c.install != nil {
		b.WriteString("\tc.Install(" + l.fn(*c.install) + ")\n")
	}
	aux, err := c.auxiliary(l, "\t")
	if err != nil {
		return "", err
	}
	for _, a := range aux {
		b.WriteString("\tc.Resource(" + a + ")\n")
	}
	for i, dl := range c.doc.Lines {
		calls, err := c.chain(l, i, "\t\t")
		if err != nil {
			return "", err
		}
		b.WriteString("\tc.Line(" + strconv.Quote(dl.APIVersion) + ")")
		for _, call := range calls {
			b.WriteString(".\n\t\t" + call)
		}
		b.WriteString("\n")
	}
	b.WriteString("\treturn c\n}\n")
	return b.String(), nil
}

func goData(v *jsonVal, ind string) string {
	switch v.kind {
	case 'o':
		if len(v.keys) == 0 {
			return "sdk.Obj{}"
		}
		var b strings.Builder
		b.WriteString("sdk.Obj{\n")
		for i, k := range v.keys {
			b.WriteString(ind + "\t{" + strconv.Quote(k) + ", " + goData(v.vals[i], ind+"\t") + "},\n")
		}
		return b.String() + ind + "}"
	case 'a':
		if len(v.vals) == 0 {
			return "sdk.Arr{}"
		}
		var b strings.Builder
		b.WriteString("sdk.Arr{\n")
		for _, e := range v.vals {
			b.WriteString(ind + "\t" + goData(e, ind+"\t") + ",\n")
		}
		return b.String() + ind + "}"
	case 's':
		return strconv.Quote(v.text)
	case 'z':
		return "nil"
	}
	return v.text
}

// ---- TypeScript

var tsIdentRE = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

func (c crateProgram) tsCode(root string) (string, error) {
	l := crateLang{
		call:  func(fn string, args ...string) string { return fn + "(" + strings.Join(args, ", ") + ")" },
		str:   jsString,
		tbool: strconv.FormatBool,
		fn:    func(m crateMember) string { return tsName(m.base) },
		data:  tsData,
		pkg: func(files map[string]string, ind string) string {
			var b strings.Builder
			b.WriteString("{\n")
			for _, n := range sortedFiles(files) {
				b.WriteString(ind + "\t" + jsString(n) + ": " + jsString(files[n]) + ",\n")
			}
			return b.String() + ind + "}"
		},
	}
	var b strings.Builder
	b.WriteString("// The " + c.doc.Crate + " crate, decompiled by structured.DecompileCrate. It prints the crate document.\n")
	b.WriteString("import { Crate } from " + jsString(root+"/crate") + ";\n")
	for _, m := range c.members() {
		b.WriteString("import { " + tsName(m.base) + " } from " + jsString("./"+m.base) + ";\n")
	}
	args := []string{jsString(c.doc.Crate), jsString(c.doc.Version)}
	if c.doc.Description != "" {
		args = append(args, jsString(c.doc.Description))
	}
	b.WriteString("\nconst c = new Crate(" + strings.Join(args, ", ") + ");\n")
	if c.doc.Placement != "" {
		b.WriteString("c.placement(" + jsString(c.doc.Placement) + ");\n")
	}
	if c.install != nil {
		b.WriteString("c.install(" + l.fn(*c.install) + ");\n")
	}
	aux, err := c.auxiliary(l, "")
	if err != nil {
		return "", err
	}
	for _, a := range aux {
		b.WriteString("c.resource(" + a + ");\n")
	}
	for i, dl := range c.doc.Lines {
		calls, err := c.chain(l, i, "\t")
		if err != nil {
			return "", err
		}
		b.WriteString("c.line(" + jsString(dl.APIVersion) + ")")
		for _, call := range calls {
			b.WriteString("\n\t." + call)
		}
		b.WriteString(";\n")
	}
	b.WriteString("\nconsole.log(c.publish());\n")
	return b.String(), nil
}

func tsData(v *jsonVal, ind string) string {
	switch v.kind {
	case 'o':
		if len(v.keys) == 0 {
			return "{}"
		}
		var b strings.Builder
		b.WriteString("{\n")
		for i, k := range v.keys {
			key := k
			if !tsIdentRE.MatchString(k) {
				key = jsString(k)
			}
			b.WriteString(ind + "\t" + key + ": " + tsData(v.vals[i], ind+"\t") + ",\n")
		}
		return b.String() + ind + "}"
	case 'a':
		return listData(v, ind, "[", "]", tsData)
	case 's':
		return jsString(v.text)
	case 'z':
		return "null"
	case 'n':
		return jsNumber(v.text)
	}
	return v.text
}

// listData is a list, one element to a line.
func listData(v *jsonVal, ind, open, close string, elem func(*jsonVal, string) string) string {
	if len(v.vals) == 0 {
		return open + close
	}
	var b strings.Builder
	b.WriteString(open + "\n")
	for _, e := range v.vals {
		b.WriteString(ind + "\t" + elem(e, ind+"\t") + ",\n")
	}
	return b.String() + ind + close
}

// ---- Python

func (c crateProgram) pyCode() (string, error) {
	pyBool := func(on bool) string {
		if on {
			return "True"
		}
		return "False"
	}
	l := crateLang{
		call: func(fn string, args ...string) string {
			return pySnake(fn) + "(" + strings.Join(args, ", ") + ")"
		},
		str:   jsString,
		tbool: pyBool,
		fn:    func(m crateMember) string { return rsSnake(m.base) },
		data:  pyData,
		pkg: func(files map[string]string, ind string) string {
			var b strings.Builder
			b.WriteString("{\n")
			for _, n := range sortedFiles(files) {
				b.WriteString(ind + "    " + jsString(n) + ": " + jsString(files[n]) + ",\n")
			}
			return b.String() + ind + "}"
		},
	}
	var b strings.Builder
	b.WriteString(`"""The ` + c.doc.Crate + ` crate, decompiled by structured.DecompileCrate. It prints the crate document."""` + "\n")
	b.WriteString("from vela_definitions.crate import Crate\n\n")
	for _, m := range c.members() {
		b.WriteString("from " + rsSnake(m.base) + " import " + rsSnake(m.base) + "\n")
	}
	args := []string{jsString(c.doc.Crate), jsString(c.doc.Version)}
	if c.doc.Description != "" {
		args = append(args, jsString(c.doc.Description))
	}
	b.WriteString("\nc = Crate(" + strings.Join(args, ", ") + ")\n")
	if c.doc.Placement != "" {
		b.WriteString("c.placement(" + jsString(c.doc.Placement) + ")\n")
	}
	if c.install != nil {
		b.WriteString("c.install(" + l.fn(*c.install) + ")\n")
	}
	aux, err := c.auxiliary(l, "")
	if err != nil {
		return "", err
	}
	for _, a := range aux {
		b.WriteString("c.resource(" + a + ")\n")
	}
	for i, dl := range c.doc.Lines {
		calls, err := c.chain(l, i, "    ")
		if err != nil {
			return "", err
		}
		b.WriteString("(c.line(" + jsString(dl.APIVersion) + ")")
		for _, call := range calls {
			b.WriteString("\n    ." + call)
		}
		b.WriteString(")\n")
	}
	b.WriteString("\nprint(c.publish())\n")
	return b.String(), nil
}

func pyData(v *jsonVal, ind string) string {
	switch v.kind {
	case 'o':
		if len(v.keys) == 0 {
			return "{}"
		}
		var b strings.Builder
		b.WriteString("{\n")
		for i, k := range v.keys {
			b.WriteString(ind + "    " + jsString(k) + ": " + pyData(v.vals[i], ind+"    ") + ",\n")
		}
		return b.String() + ind + "}"
	case 'a':
		if len(v.vals) == 0 {
			return "[]"
		}
		var b strings.Builder
		b.WriteString("[\n")
		for _, e := range v.vals {
			b.WriteString(ind + "    " + pyData(e, ind+"    ") + ",\n")
		}
		return b.String() + ind + "]"
	case 's':
		return jsString(v.text)
	case 'z':
		return "None"
	case 'b':
		if v.text == "true" {
			return "True"
		}
		return "False"
	}
	return v.text
}

// ---- Kotlin

func (c crateProgram) ktCode(pkg string) (string, error) {
	l := crateLang{
		call: func(fn string, args ...string) string {
			if fn == "package" {
				fn = "pkg"
			}
			return fn + "(" + strings.Join(args, ", ") + ")"
		},
		str:   ktString,
		tbool: strconv.FormatBool,
		fn:    func(m crateMember) string { return m.code.KtFunc + "()" },
		data:  ktData,
		pkg: func(files map[string]string, ind string) string {
			var b strings.Builder
			b.WriteString("mapOf(\n")
			for _, n := range sortedFiles(files) {
				b.WriteString(ind + "\t" + ktString(n) + " to " + ktString(files[n]) + ",\n")
			}
			return b.String() + ind + ")"
		},
	}
	var b strings.Builder
	b.WriteString("// The " + c.doc.Crate + " crate, decompiled by structured.DecompileCrate. It prints the crate document.\n")
	b.WriteString("package " + pkg + "\n\nimport " + KotlinPackage + ".Crate\n\n")
	b.WriteString("fun main() {\n")
	args := []string{ktString(c.doc.Crate), ktString(c.doc.Version)}
	if c.doc.Description != "" {
		args = append(args, ktString(c.doc.Description))
	}
	b.WriteString("\tval c = Crate(" + strings.Join(args, ", ") + ")\n")
	if c.doc.Placement != "" {
		b.WriteString("\tc.placement(" + ktString(c.doc.Placement) + ")\n")
	}
	if c.install != nil {
		b.WriteString("\tc.install(" + l.fn(*c.install) + ")\n")
	}
	aux, err := c.auxiliary(l, "\t")
	if err != nil {
		return "", err
	}
	for _, a := range aux {
		b.WriteString("\tc.resource(" + a + ")\n")
	}
	for i, dl := range c.doc.Lines {
		calls, err := c.chain(l, i, "\t\t")
		if err != nil {
			return "", err
		}
		b.WriteString("\tc.line(" + ktString(dl.APIVersion) + ")")
		for _, call := range calls {
			b.WriteString("\n\t\t." + call)
		}
		b.WriteString("\n")
	}
	b.WriteString("\tprintln(c.publish())\n}\n")
	return b.String(), nil
}

func ktData(v *jsonVal, ind string) string {
	switch v.kind {
	case 'o':
		if len(v.keys) == 0 {
			return "mapOf<String, Any?>()"
		}
		var b strings.Builder
		b.WriteString("mapOf(\n")
		for i, k := range v.keys {
			b.WriteString(ind + "\t" + ktString(k) + " to " + ktData(v.vals[i], ind+"\t") + ",\n")
		}
		return b.String() + ind + ")"
	case 'a':
		if len(v.vals) == 0 {
			return "listOf<Any?>()"
		}
		return listData(v, ind, "listOf(", ")", ktData)
	case 's':
		return ktString(v.text)
	case 'z':
		return "null"
	case 'n':
		return ktNumber(v.text)
	}
	return v.text
}

// ---- Rust

func (c crateProgram) rsCode() (string, error) {
	l := crateLang{
		call:  func(fn string, args ...string) string { return rsSnake(fn) + "(" + strings.Join(args, ", ") + ")" },
		str:   rsString,
		tbool: strconv.FormatBool,
		fn:    func(m crateMember) string { return rsSnake(m.base) + "::" + m.code.RsFunc + "()" },
		data:  rsData,
		pkg: func(files map[string]string, ind string) string {
			var b strings.Builder
			b.WriteString("&[\n")
			for _, n := range sortedFiles(files) {
				b.WriteString(ind + "\t(" + rsString(n) + ", " + rsString(files[n]) + "),\n")
			}
			return b.String() + ind + "]"
		},
	}
	var b strings.Builder
	b.WriteString("// The " + c.doc.Crate + " crate, decompiled by structured.DecompileCrate. It prints the crate document.\n")
	b.WriteString("#![allow(clippy::all)]\n\n")
	for _, m := range c.members() {
		b.WriteString("#[path = " + strconv.Quote(rsSnake(m.base)+".rs") + "]\nmod " + rsSnake(m.base) + ";\n")
	}
	b.WriteString("\nuse " + RustCrate + "::*;\n\nfn main() {\n")
	b.WriteString("\tlet mut c = Crate::new(" + rsString(c.doc.Crate) + ", " + rsString(c.doc.Version) + ", " + rsString(c.doc.Description) + ");\n")
	if c.doc.Placement != "" {
		b.WriteString("\tc.placement(" + rsString(c.doc.Placement) + ");\n")
	}
	if c.install != nil {
		b.WriteString("\tc.install(" + l.fn(*c.install) + ");\n")
	}
	aux, err := c.auxiliary(l, "\t")
	if err != nil {
		return "", err
	}
	for _, a := range aux {
		b.WriteString("\tc.resource(" + a + ");\n")
	}
	for i, dl := range c.doc.Lines {
		calls, err := c.chain(l, i, "\t\t")
		if err != nil {
			return "", err
		}
		b.WriteString("\tc.line(" + rsString(dl.APIVersion) + ")")
		for _, call := range calls {
			b.WriteString("\n\t\t." + call)
		}
		b.WriteString(";\n")
	}
	b.WriteString("\tprintln!(\"{}\", c.publish());\n}\n")
	return b.String(), nil
}

func rsData(v *jsonVal, ind string) string {
	switch v.kind {
	case 'o':
		if len(v.keys) == 0 {
			return "obj! {}"
		}
		var b strings.Builder
		b.WriteString("obj! {\n")
		for i, k := range v.keys {
			b.WriteString(ind + "\t" + rsString(k) + " => " + rsData(v.vals[i], ind+"\t") + ",\n")
		}
		return b.String() + ind + "}"
	case 'a':
		return listData(v, ind, "arr![", "]", rsData)
	case 's':
		return rsString(v.text)
	case 'z':
		return "Value::Null"
	case 'n':
		if n, err := strconv.ParseInt(v.text, 10, 64); err == nil {
			if n > 1<<31-1 || n < -1<<31 {
				return v.text + "i64"
			}
			return v.text
		}
		if !strings.ContainsAny(v.text, ".eE") {
			return v.text
		}
		return v.text + "_f64"
	}
	return v.text
}

// ---- data

// jsonVal is a JSON value with its object keys in the order written.
type jsonVal struct {
	// kind is o(bject), a(rray), s(tring), n(umber), b(ool) or z (null).
	kind byte
	keys []string
	vals []*jsonVal
	text string
}

func decodeOrdered(raw []byte) (*jsonVal, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("data after the value")
	}
	return v, nil
}

func decodeValue(dec *json.Decoder) (*jsonVal, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		v := &jsonVal{kind: 'a'}
		if t == '{' {
			v.kind = 'o'
		}
		for dec.More() {
			if v.kind == 'o' {
				k, err := dec.Token()
				if err != nil {
					return nil, err
				}
				v.keys = append(v.keys, k.(string))
			}
			e, err := decodeValue(dec)
			if err != nil {
				return nil, err
			}
			v.vals = append(v.vals, e)
		}
		_, err := dec.Token()
		return v, err
	case string:
		return &jsonVal{kind: 's', text: t}, nil
	case json.Number:
		return &jsonVal{kind: 'n', text: numberText(t.String())}, nil
	case bool:
		return &jsonVal{kind: 'b', text: strconv.FormatBool(t)}, nil
	}
	return &jsonVal{kind: 'z'}, nil
}

// numberText is a JSON number written one way whichever language published
// it: an integer as its digits, any other number in its shortest form, an
// exponent lower case and free of a plus sign and leading zeros (1e-7, not
// 1e-07, 1.0e-7 or 0.0000001).
func numberText(n string) string {
	if !strings.ContainsAny(n, ".eE") {
		return n
	}
	f, err := strconv.ParseFloat(n, 64)
	if err != nil {
		return n
	}
	// Plain decimals between 1e-6 and 1e21, as encoding/json writes them.
	if a := math.Abs(f); a == 0 || (a >= 1e-6 && a < 1e21) {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	out := strconv.FormatFloat(f, 'e', -1, 64)
	i := strings.IndexByte(out, 'e')
	if i < 0 {
		return out
	}
	exp, sign := out[i+1:], ""
	if exp[0] == '-' {
		sign = "-"
	}
	return out[:i] + "e" + sign + strings.TrimLeft(exp[1:], "0")
}
