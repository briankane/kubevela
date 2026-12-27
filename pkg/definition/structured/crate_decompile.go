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
	"maps"
	"math"
	"regexp"
	"slices"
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
	Parameter   string            `json:"parameter"`
	Condition   string            `json:"condition"`
	Auxiliary   []json.RawMessage `json:"auxiliary"`
	Lines       []struct {
		APIVersion string `json:"apiVersion"`
		Enabled    *bool  `json:"enabled"`
		Placement  string `json:"placement"`
		Condition  string `json:"condition"`
		Packages   []struct {
			Name      string            `json:"name"`
			Templates map[string]string `json:"templates"`
			Functions []json.RawMessage `json:"functions"`
			Server    json.RawMessage   `json:"server"`
		} `json:"packages"`
		Definitions          []json.RawMessage `json:"definitions"`
		Resources            []json.RawMessage `json:"resources"`
		OperationTemplates   []json.RawMessage `json:"operationTemplates"`
		ApplicationTemplates []json.RawMessage `json:"applicationTemplates"`
		Source               json.RawMessage   `json:"source"`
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
	c, raw, err := newCrateProgram(d, bindings, "")
	if err != nil {
		return nil, err
	}
	out.Raw = raw
	for _, m := range c.members() {
		writeMember(out.Files, m, layout)
	}
	if err := writeLocal(out.Files, c.local, layout); err != nil {
		return nil, err
	}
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

// newCrateProgram is a crate document with its members' code, each member
// named for prefix, its line and its name: an addon prefixes its crates'
// members with the crate's name so two crates' members never share one. raw
// are the parts written through the SDKs' raw escape.
func newCrateProgram(d crateDoc, bindings Bindings, prefix string) (crateProgram, []string, error) {
	var raw []string
	if prefix != "" {
		prefix += "-"
	}
	own, err := crateLocalPackages(d)
	if err != nil {
		return crateProgram{}, nil, err
	}
	if bindings, err = bindings.WithLocal(own); err != nil {
		return crateProgram{}, nil, err
	}
	local := map[string]string{}
	member := func(doc json.RawMessage, base string) (crateMember, error) {
		base = prefix + base
		code, err := decompileMember(doc, bindings, base)
		if err != nil {
			return crateMember{}, fmt.Errorf("%s: %w", base, err)
		}
		raw = append(raw, code.Raw...)
		for _, path := range code.Local {
			local[path] = own[path]
		}
		return crateMember{base, code}, nil
	}
	c := crateProgram{doc: d, lines: make([]crateLine, len(d.Lines)), local: local}
	if len(d.Install) > 0 {
		m, err := member(d.Install, "install")
		if err != nil {
			return c, nil, err
		}
		c.install = &m
	}
	for i, l := range d.Lines {
		cl := &c.lines[i]
		for _, doc := range l.Definitions {
			name, err := memberName(doc)
			if err != nil {
				return c, nil, err
			}
			m, err := member(doc, l.APIVersion+"-"+name)
			if err != nil {
				return c, nil, err
			}
			cl.defs = append(cl.defs, m)
		}
	}
	return c, raw, nil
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
	// local are the crate's own packages its members call, their CUE by
	// import path.
	local map[string]string
}

type crateLine struct {
	defs []crateMember
}

func (c crateProgram) members() []crateMember {
	var ms []crateMember
	if c.install != nil {
		ms = append(ms, *c.install)
	}
	for _, l := range c.lines {
		ms = append(ms, l.defs...)
	}
	return ms
}

// crateLang is how one language writes the crate's own calls and data.
type crateLang struct {
	lang  string // go, ts, py, kt or rs: builderMethodOf names its methods
	str   func(string) string
	data  func(v *jsonVal, ind string) string
	pkg   func(files map[string]string, ind string) string
	fn    func(m crateMember) string // the call that publishes a member
	tbool func(bool) string
}

// function is a function document as the argument a package of functions
// takes: an sdk.Function in Go, the document as JSON in the other SDKs.
func (l crateLang) function(raw json.RawMessage, ind string) (string, error) {
	if l.lang != "go" {
		var compact bytes.Buffer
		if err := json.Compact(&compact, raw); err != nil {
			return "", err
		}
		s := l.str(compact.String())
		if l.lang == "rs" {
			s += ".to_string()"
		}
		return s, nil
	}
	var fn Function
	if err := json.Unmarshal(raw, &fn); err != nil {
		return "", err
	}
	fields := []string{"Name: " + strconv.Quote(fn.Name)}
	if fn.Description != "" {
		fields = append(fields, "Description: "+strconv.Quote(fn.Description))
	}
	for _, f := range []struct {
		name string
		raw  json.RawMessage
	}{{"Params", fn.Params}, {"Returns", fn.Returns}} {
		if len(f.raw) == 0 {
			continue
		}
		v, err := decodeOrdered(f.raw)
		if err != nil {
			return "", err
		}
		fields = append(fields, f.name+": "+goData(v, ind+"\t"))
	}
	return "sdk.Function{" + strings.Join(fields, ", ") + "}", nil
}

// server is a package's server as the argument a package of functions
// takes: an sdk.Server in Go, the server as JSON in the other SDKs.
func (l crateLang) server(raw json.RawMessage) (string, error) {
	if l.lang != "go" {
		var compact bytes.Buffer
		if err := json.Compact(&compact, raw); err != nil {
			return "", err
		}
		return l.str(compact.String()), nil
	}
	var s struct {
		Image    string `json:"image"`
		Port     int32  `json:"port"`
		Replicas int32  `json:"replicas"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", err
	}
	fields := []string{"Image: " + strconv.Quote(s.Image)}
	if s.Port != 0 {
		fields = append(fields, fmt.Sprintf("Port: %d", s.Port))
	}
	if s.Replicas != 0 {
		fields = append(fields, fmt.Sprintf("Replicas: %d", s.Replicas))
	}
	return "sdk.Server{" + strings.Join(fields, ", ") + "}", nil
}

// set is the call of the method that sets key on the builder named.
func (l crateLang) set(builder, key string, args ...string) string {
	return builderMethodOf(l.lang, builder, key) + "(" + strings.Join(args, ", ") + ")"
}

// chain is a line's builder calls, one to a line.
func (c crateProgram) chain(l crateLang, i int, ind string) ([]string, error) {
	dl := c.doc.Lines[i]
	var calls []string
	if dl.Placement != "" {
		calls = append(calls, l.set("Line", "placement", l.str(dl.Placement)))
	}
	if dl.Enabled != nil {
		calls = append(calls, l.set("Line", "enabled", l.tbool(*dl.Enabled)))
	}
	if dl.Condition != "" {
		calls = append(calls, l.set("Line", "condition", l.str(dl.Condition)))
	}
	for _, p := range dl.Packages {
		if len(p.Functions) == 0 {
			calls = append(calls, l.set("Line", "packages", l.str(p.Name), l.pkg(p.Templates, ind)))
			continue
		}
		server, err := l.server(p.Server)
		if err != nil {
			return nil, err
		}
		args := []string{l.str(p.Name), server}
		for _, fn := range p.Functions {
			a, err := l.function(fn, ind)
			if err != nil {
				return nil, err
			}
			args = append(args, a)
		}
		if l.lang == "rs" {
			args = []string{args[0], args[1], "&[" + strings.Join(args[2:], ", ") + "]"}
		}
		calls = append(calls, tableMethodOf(l.lang, "Line", "packages", bFunctions)+"("+strings.Join(args, ", ")+")")
	}
	for _, m := range c.lines[i].defs {
		calls = append(calls, l.set("Line", "definitions", l.fn(m)))
	}
	for _, data := range []struct {
		key   string
		items []json.RawMessage
	}{{"resources", dl.Resources}, {"operationTemplates", dl.OperationTemplates}, {"applicationTemplates", dl.ApplicationTemplates}} {
		for _, r := range data.items {
			v, err := decodeOrdered(r)
			if err != nil {
				return nil, err
			}
			calls = append(calls, l.set("Line", data.key, l.data(v, ind)))
		}
	}
	if len(dl.Source) > 0 && string(dl.Source) != "null" {
		v, err := decodeOrdered(dl.Source)
		if err != nil {
			return nil, err
		}
		calls = append(calls, l.set("Line", "source", l.data(v, ind)))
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

// crateLangOf is how the language named writes a crate's own calls and data:
// go, ts, py, kt or rs.
func crateLangOf(name string) crateLang {
	switch name {
	case "go":
		return crateLang{
			lang:  "go",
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
	case "ts":
		return crateLang{
			lang:  "ts",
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
	case "py":
		return crateLang{
			lang: "py",
			str:  jsString,
			tbool: func(on bool) string {
				if on {
					return "True"
				}
				return "False"
			},
			fn:   func(m crateMember) string { return rsSnake(m.base) },
			data: pyData,
			pkg: func(files map[string]string, ind string) string {
				var b strings.Builder
				b.WriteString("{\n")
				for _, n := range sortedFiles(files) {
					b.WriteString(ind + "    " + jsString(n) + ": " + jsString(files[n]) + ",\n")
				}
				return b.String() + ind + "}"
			},
		}
	case "kt":
		return crateLang{
			lang:  "kt",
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
	default:
		return crateLang{
			lang:  "rs",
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
	}
}

// block is the statements that build the crate in c, in the language named,
// each indented by ind.
func (c crateProgram) block(lang, ind string) (string, error) {
	l := crateLangOf(lang)
	end, step := "", "\t"
	switch lang {
	case "ts", "rs":
		end = ";"
	case "py":
		step = "    "
	}
	var b strings.Builder
	args := []string{l.str(c.doc.Crate), l.str(c.doc.Version)}
	if c.doc.Description != "" || lang == "rs" {
		args = append(args, l.str(c.doc.Description))
	}
	switch lang {
	case "go":
		fields := []string{"Name: " + strconv.Quote(c.doc.Crate), "Version: " + strconv.Quote(c.doc.Version)}
		if c.doc.Description != "" {
			fields = append(fields, "Description: "+strconv.Quote(c.doc.Description))
		}
		if c.doc.Placement != "" {
			fields = append(fields, "Placement: "+strconv.Quote(c.doc.Placement))
		}
		if c.doc.Parameter != "" {
			fields = append(fields, "Parameter: "+strconv.Quote(c.doc.Parameter))
		}
		if c.doc.Condition != "" {
			fields = append(fields, "Condition: "+strconv.Quote(c.doc.Condition))
		}
		b.WriteString(ind + "c := &sdk.Crate{" + strings.Join(fields, ", ") + "}\n")
	case "ts":
		b.WriteString(ind + "const c = new Crate(" + strings.Join(args, ", ") + ");\n")
	case "py":
		b.WriteString(ind + "c = Crate(" + strings.Join(args, ", ") + ")\n")
	case "kt":
		b.WriteString(ind + "val c = Crate(" + strings.Join(args, ", ") + ")\n")
	default:
		b.WriteString(ind + "let mut c = Crate::new(" + strings.Join(args, ", ") + ");\n")
	}
	if c.doc.Placement != "" && lang != "go" {
		b.WriteString(ind + "c." + l.set("Crate", "placement", l.str(c.doc.Placement)) + end + "\n")
	}
	if c.doc.Parameter != "" && lang != "go" {
		b.WriteString(ind + "c." + l.set("Crate", "parameter", l.str(c.doc.Parameter)) + end + "\n")
	}
	if c.doc.Condition != "" && lang != "go" {
		b.WriteString(ind + "c." + l.set("Crate", "condition", l.str(c.doc.Condition)) + end + "\n")
	}
	if c.install != nil {
		b.WriteString(ind + "c." + l.set("Crate", "install", l.fn(*c.install)) + end + "\n")
	}
	aux, err := c.auxiliary(l, ind)
	if err != nil {
		return "", err
	}
	for _, a := range aux {
		b.WriteString(ind + "c." + l.set("Crate", "auxiliary", a) + end + "\n")
	}
	for i, dl := range c.doc.Lines {
		calls, err := c.chain(l, i, ind+step)
		if err != nil {
			return "", err
		}
		open, sep, close := "c."+l.set("Crate", "lines", l.str(dl.APIVersion)), "\n"+ind+step+".", end+"\n"
		switch lang {
		case "go":
			sep = ".\n" + ind + step
		case "py":
			open, close = "("+open, ")\n"
		}
		b.WriteString(ind + open)
		for _, call := range calls {
			b.WriteString(sep + call)
		}
		b.WriteString(close)
	}
	return b.String(), nil
}

// imports are the lines that bring the crate's members into a program in
// the language named; Go and Kotlin members share the program's package.
func (c crateProgram) imports(lang string) string {
	var b strings.Builder
	for _, m := range c.members() {
		switch lang {
		case "ts":
			b.WriteString("import { " + tsName(m.base) + " } from " + jsString("./"+m.base) + ";\n")
		case "py":
			b.WriteString("from " + rsSnake(m.base) + " import " + rsSnake(m.base) + "\n")
		case "rs":
			b.WriteString("#[path = " + strconv.Quote(rsSnake(m.base)+".rs") + "]\nmod " + rsSnake(m.base) + ";\n")
		}
	}
	if lang == "rs" {
		for _, path := range slices.Sorted(maps.Keys(c.local)) {
			b.WriteString("#[path = " + strconv.Quote(localModule(path)+".rs") + "]\nmod " + localModule(path) + ";\n")
		}
	}
	return b.String()
}

// ---- Go

func (c crateProgram) goCode() (string, error) {
	block, err := c.block("go", "\t")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// Code generated by structured.DecompileCrate. DO NOT EDIT.\n\n")
	b.WriteString("// Command " + c.doc.Crate + " is the " + c.doc.Crate + " crate written with the Go SDK. It prints\n// the crate document.\npackage main\n\n")
	b.WriteString("import (\n\t\"fmt\"\n\t\"os\"\n\n\t\"" + sdkImport + "\"\n)\n\n")
	b.WriteString("func main() {\n\tdoc, err := crate().Publish()\n\tif err != nil {\n\t\tfmt.Fprintln(os.Stderr, err)\n\t\tos.Exit(1)\n\t}\n\tfmt.Print(string(doc))\n}\n\n")
	b.WriteString("// crate is the " + c.doc.Crate + " crate.\nfunc crate() *sdk.Crate {\n" + block + "\treturn c\n}\n")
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
	block, err := c.block("ts", "")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// The " + c.doc.Crate + " crate, decompiled by structured.DecompileCrate. It prints the crate document.\n")
	b.WriteString("import { Crate } from " + jsString(root+"/crate") + ";\n")
	b.WriteString(c.imports("ts"))
	b.WriteString("\n" + block + "\nconsole.log(c.publish());\n")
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
	block, err := c.block("py", "")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(`"""The ` + c.doc.Crate + ` crate, decompiled by structured.DecompileCrate. It prints the crate document."""` + "\n")
	b.WriteString("from vela_definitions.crate import Crate\n\n")
	b.WriteString(c.imports("py"))
	b.WriteString("\n" + block + "\nprint(c.publish())\n")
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
	block, err := c.block("kt", "\t")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// The " + c.doc.Crate + " crate, decompiled by structured.DecompileCrate. It prints the crate document.\n")
	b.WriteString("package " + pkg + "\n\nimport " + KotlinPackage + ".Crate\n\n")
	b.WriteString("fun main() {\n" + block + "\tprintln(c.publish())\n}\n")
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
	block, err := c.block("rs", "\t")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// The " + c.doc.Crate + " crate, decompiled by structured.DecompileCrate. It prints the crate document.\n")
	b.WriteString("#![allow(clippy::all)]\n\n")
	b.WriteString(c.imports("rs"))
	b.WriteString("\nuse " + RustCrate + "::*;\n\nfn main() {\n" + block + "\tprintln!(\"{}\", c.publish());\n}\n")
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
