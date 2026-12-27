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
	"strings"
)

// bKind is how a builder holds one key of its document, and so the method
// that sets it and how it is published.
type bKind int

const (
	// bArg is a string the builder is constructed with.
	bArg bKind = iota
	// bID is a child builder's identity, the string it is constructed with.
	bID
	// bDoc is one member document, a define result.
	bDoc
	// bDocs are member documents, in the order added.
	bDocs
	// bText is a string, left out while empty.
	bText
	// bFlag is a bool, left out until set.
	bFlag
	// bData are data objects, in the order added.
	bData
	// bDataOne is one data object.
	bDataOne
	// bDataNamed are data objects by name.
	bDataNamed
	// bTextNamed are strings by key.
	bTextNamed
	// bPackages are CueX packages: a name and CUE files by name.
	bPackages
	// bFunctions are CueX packages of functions a server answers: a name and
	// the functions, each a document; they join the bPackages of their key.
	bFunctions
	// bApp is one CUE package, imports and fields, with a second method
	// marking it yaml.
	bApp
	// bAppNamed are CUE packages by name.
	bAppNamed
	// bChildren are child builders, each by its identity, added the first
	// time it is named.
	bChildren
	// bCrates are the crates the builder is constructed with.
	bCrates
)

// bMember is one key of a builder's document.
type bMember struct {
	key    string
	kind   bKind
	method string
	// params are the method's parameter names, or the constructor's for a
	// bArg or bID; a bArg's first is also its field.
	params []string
	// always publishes the key while it is empty.
	always bool
	// optional is a bArg that defaults to "".
	optional bool
	// goField is a bText the Go SDK holds as an exported field rather than
	// setting with a method.
	goField bool
	// label is what a Go error from this member names.
	label string
	doc   string
}

// bType is one builder: a crate, its line, an addon.
type bType struct {
	name, doc string
	// root collects the errors of its children; a child reports to it.
	root    bool
	child   string
	members []bMember
}

// builders are the SDKs' document builders, each key as its document has
// it: BuilderKeys checks them against the Go document types.
var builders = []bType{
	{name: "Crate", root: true, child: "Line", doc: "a crate and its members: its install parameters and its API lines, each holding definitions, packages and resources.", members: []bMember{
		{key: "crate", kind: bArg, params: []string{"name"}, always: true},
		{key: "version", kind: bArg, params: []string{"version"}, always: true},
		{key: "description", kind: bArg, params: []string{"description"}, optional: true},
		{key: "placement", kind: bText, method: "placement", params: []string{"p"}, goField: true, doc: "is where the crate's objects install by default, hub or runtime."},
		{key: "install", kind: bDoc, method: "install", params: []string{"doc"}, label: "install", doc: "sets the install parameters: a component whose params an install sets, as its define result."},
		{key: "parameter", kind: bText, method: "parameter", params: []string{"cue"}, goField: true, doc: "is the crate's parameter schema as _crate.cue writes it, for a crate with no install component; one with one declares its parameters as the component's params."},
		{key: "condition", kind: bText, method: "condition", params: []string{"cue"}, goField: true, doc: "decides whether the crate installs: CUE as _crate.cue writes it, whose enabled field reads parameter, context and read-only vela/kube."},
		{key: "auxiliary", kind: bData, method: "resource", params: []string{"obj"}, label: "resource", doc: "adds a crate-wide object. A resource is data: one built from install parameters belongs in install."},
		{key: "lines", kind: bChildren, method: "line", params: []string{"apiVersion"}, always: true, doc: "is the API line apiVersion, added the first time it is named."},
	}},
	{name: "Line", doc: "one API line of a crate.", members: []bMember{
		{key: "apiVersion", kind: bID, params: []string{"apiVersion"}, always: true},
		{key: "placement", kind: bText, method: "placement", params: []string{"p"}, doc: "is where the line's objects install by default, hub or runtime."},
		{key: "enabled", kind: bFlag, method: "enabled", params: []string{"on"}, doc: "is the author's switch for the line: a line not enabled is left out of every install."},
		{key: "condition", kind: bText, method: "condition", params: []string{"cue"}, doc: "decides whether the line installs: CUE as _version.cue writes it, whose enabled field reads parameter, context and read-only vela/kube. One reading the cluster is read again live; once it stops holding, an installed line stays, deprecated."},
		{key: "packages", kind: bPackages, method: "package", params: []string{"name", "templates"}, doc: "adds a CueX package by its CUE files; members import it as <crate>/<apiVersion>/<name>."},
		{key: "packages", kind: bFunctions, method: "functions", params: []string{"name", "server", "fns"}, doc: "adds a CueX package of the functions server answers, an image the crate installs on the hub; members import it as <crate>/<apiVersion>/<name>."},
		{key: "definitions", kind: bDocs, method: "definition", params: []string{"doc"}, always: true, label: "definition", doc: "adds a component, trait, policy or workflow step, as its define result."},
		{key: "resources", kind: bData, method: "resource", params: []string{"obj"}, label: "resource", doc: "adds an object the line installs before its definitions."},
		{key: "operationTemplates", kind: bData, method: "operationTemplate", params: []string{"obj"}, label: "operation template", doc: "adds an OperationTemplate the line installs after its definitions, as {name, labels, annotations, spec}: it installs as <crate>-<apiVersion>-<name>, and its steps name the line's as <crate>/<apiVersion>/<name>."},
		{key: "applicationTemplates", kind: bData, method: "applicationTemplate", params: []string{"obj"}, label: "application template", doc: "adds an ApplicationTemplate the line installs after its definitions, as {name, labels, annotations, spec}: it installs as <crate>-<apiVersion>-<name>, and its requires name the line's as <crate>/<apiVersion>/<name>."},
		{key: "source", kind: bDataOne, method: "source", params: []string{"obj"}, label: "source", doc: "names a published definition module the line installs as its definitions, after its own: {name, version, registry}."},
	}},
	{name: "Addon", root: true, doc: "an addon: its metadata, its CUE package, and the definitions, objects and files it installs, and any crates, whose install parameters are its args where it has no package of its own. vela crate addon writes it as an addon directory.", members: []bMember{
		{key: "addon", kind: bArg, params: []string{"name"}, always: true},
		{key: "version", kind: bArg, params: []string{"version"}, always: true},
		{key: "description", kind: bArg, params: []string{"description"}, always: true},
		{key: "metadata", kind: bDataOne, method: "metadata", params: []string{"obj"}, label: "metadata", doc: "sets metadata.yaml's keys other than name, version and description, as data."},
		{key: "application", kind: bApp, method: "application", params: []string{"imports", "fields"}, doc: "sets the addon's CUE package, imports and fields: parameter, output, and what they read."},
		{key: "components", kind: bAppNamed, method: "component", params: []string{"name", "imports", "fields"}, doc: "adds a component template the addon renders on its own, resources/<name>.cue."},
		{key: "definitions", kind: bDocs, method: "definition", params: []string{"doc"}, label: "definition", doc: "adds a definition the addon installs, as its define result."},
		{key: "resources", kind: bDataNamed, method: "resource", params: []string{"name", "obj"}, label: "resource", doc: "adds an object, resources/<name>.yaml. A resource is data."},
		{key: "schemas", kind: bTextNamed, method: "schema", params: []string{"file", "text"}, doc: "adds a UI schema by its file name, schemas/<file>."},
		{key: "files", kind: bTextNamed, method: "file", params: []string{"path", "text"}, doc: "adds any other file by its path in the addon, as written."},
		{key: "binaryFiles", kind: bTextNamed, method: "binaryFile", params: []string{"path", "base64"}, doc: "adds a file that is not text, by its path, as base64."},
		{key: "crates", kind: bCrates, params: []string{"crates"}, always: true},
	}},
}

// yamlMethod is a bApp's second method, which marks the package yaml.
const (
	yamlMethod = "yamlApplication"
	yamlDoc    = "is application for an addon whose output, concrete, is written as template.yaml."
)

// BuilderKeys are the document keys each SDK builder publishes, by builder,
// and the keys of the shapes its kinds publish: "package" for a CueX
// package and "application" for a CUE package.
func BuilderKeys() map[string][]string {
	out := map[string][]string{
		"package":     {"name", "templates", "functions", "server"},
		"application": {"imports", "fields", "yaml"},
	}
	for _, t := range builders {
		seen := map[string]bool{}
		for _, m := range t.members {
			if !seen[m.key] {
				seen[m.key] = true
				out[t.name] = append(out[t.name], m.key)
			}
		}
	}
	return out
}

// builderName is a builder method's name in the language named.
func builderName(lang, method string) string {
	switch lang {
	case "go":
		if method == yamlMethod {
			return "YAMLApplication"
		}
		return upperFirst(method)
	case "py", "rs":
		return pySnake(method)
	case "kt":
		if method == "package" {
			return "pkg"
		}
	}
	return method
}

// tableMethod is the method that sets key on the builder named, as the
// table names it: of a key two members share, the first's.
func tableMethod(builder, key string) string {
	for _, t := range builders {
		if t.name != builder {
			continue
		}
		for _, m := range t.members {
			if m.key == key {
				return m.method
			}
		}
	}
	panic(fmt.Sprintf("builder %s has no key %s", builder, key))
}

// tableMethodOf is the method of the member of kind that sets key on the
// builder named, in the language named.
func tableMethodOf(lang, builder, key string, kind bKind) string {
	for _, t := range builders {
		for _, m := range t.members {
			if t.name == builder && m.key == key && m.kind == kind {
				return builderName(lang, m.method)
			}
		}
	}
	panic(fmt.Sprintf("builder %s has no %d member for key %s", builder, kind, key))
}

// builderMethodOf is the method that sets key on the builder named, in the
// language named.
func builderMethodOf(lang, builder, key string) string {
	return builderName(lang, tableMethod(builder, key))
}

func (t bType) membersOf(kinds ...bKind) []bMember {
	var out []bMember
	for _, m := range t.members {
		for _, k := range kinds {
			if m.kind == k {
				out = append(out, m)
			}
		}
	}
	return out
}

// ---- Go

// GenerateGoBuilders writes the Go SDK's document builders.
func GenerateGoBuilders(pkg string) string {
	var b strings.Builder
	b.WriteString("// Code generated by structured.GenerateGoBuilders. DO NOT EDIT.\n\npackage " + pkg + "\n\nimport (\n\t\"encoding/json\"\n\t\"errors\"\n\t\"fmt\"\n)\n")
	parentOf := map[string]string{}
	for _, t := range builders {
		if t.child != "" {
			parentOf[t.child] = t.name
		}
	}
	for _, t := range builders {
		r := strings.ToLower(t.name[:1])
		fmt.Fprintf(&b, "\n// %s is %s\ntype %s struct {\n", t.name, t.doc, t.name)
		for _, m := range t.members {
			switch {
			case m.kind == bArg:
				fmt.Fprintf(&b, "\t%s string\n", upperFirst(m.params[0]))
			case m.goField:
				fmt.Fprintf(&b, "\t// %s %s\n\t%s string\n", upperFirst(m.method), m.doc, upperFirst(m.method))
			case m.kind == bCrates:
				b.WriteString("\tCrates []*Crate\n")
			}
		}
		b.WriteString("\n")
		for _, m := range t.members {
			f := goField(m)
			switch m.kind {
			case bID:
				fmt.Fprintf(&b, "\t%s string\n", m.params[0])
			case bDoc:
				fmt.Fprintf(&b, "\t%s json.RawMessage\n", f)
			case bDocs:
				fmt.Fprintf(&b, "\t%s []json.RawMessage\n", f)
			case bText:
				if !m.goField {
					fmt.Fprintf(&b, "\t%s string\n", f)
				}
			case bFlag:
				fmt.Fprintf(&b, "\t%s *bool\n", f)
			case bData:
				fmt.Fprintf(&b, "\t%s []any\n", f)
			case bDataOne:
				fmt.Fprintf(&b, "\t%s any\n", f)
			case bDataNamed:
				fmt.Fprintf(&b, "\t%s map[string]json.RawMessage\n", f)
			case bTextNamed:
				fmt.Fprintf(&b, "\t%s map[string]string\n", f)
			case bPackages:
				fmt.Fprintf(&b, "\t%s []cratePackage\n", f)
			case bApp, bAppNamed:
				fmt.Fprintf(&b, "\t%s map[string]any\n", f)
			case bChildren:
				fmt.Fprintf(&b, "\t%s []*%s\n", f, t.child)
			}
		}
		if t.root {
			b.WriteString("\terrs []error\n")
		} else {
			fmt.Fprintf(&b, "\tparent *%s\n", parentOf[t.name])
		}
		b.WriteString("}\n")
		// fail records an error against the member it names.
		if t.root {
			fmt.Fprintf(&b, "\nfunc (%s *%s) fail(what string, err error) {\n\t%s.errs = append(%s.errs, fmt.Errorf(\"%%s: %%w\", what, err))\n}\n", r, t.name, r, r)
		} else {
			id := t.membersOf(bID)[0].params[0]
			fmt.Fprintf(&b, "\nfunc (%s *%s) fail(what string, err error) {\n\t%s.parent.fail(%s.%s+\": \"+what, err)\n}\n", r, t.name, r, r, id)
		}
		for _, m := range t.members {
			goMethod(&b, t, m, r)
		}
		goDocument(&b, t, r)
	}
	src, err := format.Source([]byte(b.String()))
	if err != nil {
		panic(fmt.Sprintf("generated Go builders: %v", err))
	}
	return string(src)
}

func goField(m bMember) string {
	return m.key
}

func goMethod(b *strings.Builder, t bType, m bMember, r string) {
	if m.method == "" || m.goField {
		return
	}
	name := builderName("go", m.method)
	f := goField(m)
	head := func(n, doc, params string) {
		fmt.Fprintf(b, "\n// %s %s\nfunc (%s *%s) %s(%s) *%s {\n", n, doc, r, t.name, n, params, t.name)
	}
	switch m.kind {
	case bDoc, bDocs:
		head(name, m.doc, "doc []byte, err error")
		fmt.Fprintf(b, "\tif err != nil {\n\t\t%s.fail(%q, err)\n\t\treturn %s\n\t}\n", r, m.label, r)
		if m.kind == bDoc {
			fmt.Fprintf(b, "\t%s.%s = doc\n", r, f)
		} else {
			fmt.Fprintf(b, "\t%s.%s = append(%s.%s, doc)\n", r, f, r, f)
		}
	case bText:
		head(name, m.doc, m.params[0]+" string")
		fmt.Fprintf(b, "\t%s.%s = %s\n", r, f, m.params[0])
	case bFlag:
		head(name, m.doc, m.params[0]+" bool")
		fmt.Fprintf(b, "\t%s.%s = &%s\n", r, f, m.params[0])
	case bData, bDataOne:
		head(name, m.doc, "obj any")
		fmt.Fprintf(b, "\tv, err := resource(obj)\n\tif err != nil {\n\t\t%s.fail(%q, err)\n\t\treturn %s\n\t}\n", r, m.label, r)
		if m.kind == bData {
			fmt.Fprintf(b, "\t%s.%s = append(%s.%s, v)\n", r, f, r, f)
		} else {
			fmt.Fprintf(b, "\t%s.%s = v\n", r, f)
		}
	case bDataNamed:
		head(name, m.doc, m.params[0]+" string, obj any")
		fmt.Fprintf(b, "\tv, err := resource(obj)\n\tif err != nil {\n\t\t%s.fail(%q+\" \"+%s, err)\n\t\treturn %s\n\t}\n", r, m.label, m.params[0], r)
		fmt.Fprintf(b, "\tif %s.%s == nil {\n\t\t%s.%s = map[string]json.RawMessage{}\n\t}\n\t%s.%s[%s] = v.(json.RawMessage)\n", r, f, r, f, r, f, m.params[0])
	case bTextNamed:
		head(name, m.doc, m.params[0]+", "+m.params[1]+" string")
		fmt.Fprintf(b, "\tif %s.%s == nil {\n\t\t%s.%s = map[string]string{}\n\t}\n\t%s.%s[%s] = %s\n", r, f, r, f, r, f, m.params[0], m.params[1])
	case bPackages:
		head(name, m.doc, "name string, templates map[string]string")
		fmt.Fprintf(b, "\t%s.%s = append(%s.%s, cratePackage{Name: name, Templates: templates})\n", r, f, r, f)
	case bFunctions:
		head(name, m.doc, "name string, server Server, fns ...Function")
		fmt.Fprintf(b, "\t%s.%s = append(%s.%s, cratePackage{Name: name, Functions: fns, Server: &server})\n", r, f, r, f)
	case bApp:
		head(name, m.doc, "imports []string, fields any")
		fmt.Fprintf(b, "\t%s.%s = addonPackage(imports, fields)\n\treturn %s\n}\n", r, f, r)
		yaml := builderName("go", yamlMethod)
		head(yaml, yamlDoc, "imports []string, fields any")
		fmt.Fprintf(b, "\t%s.%s = addonPackage(imports, fields)\n\t%s.%s[\"yaml\"] = true\n", r, f, r, f)
	case bAppNamed:
		head(name, m.doc, "name string, imports []string, fields any")
		fmt.Fprintf(b, "\tif %s.%s == nil {\n\t\t%s.%s = map[string]any{}\n\t}\n\t%s.%s[name] = addonPackage(imports, fields)\n", r, f, r, f, r, f)
	case bChildren:
		id := m.params[0]
		fmt.Fprintf(b, "\n// %s %s\nfunc (%s *%s) %s(%s string) *%s {\n", name, m.doc, r, t.name, name, id, t.child)
		fmt.Fprintf(b, "\tfor _, x := range %s.%s {\n\t\tif x.%s == %s {\n\t\t\treturn x\n\t\t}\n\t}\n", r, f, id, id)
		fmt.Fprintf(b, "\tx := &%s{%s: %s, parent: %s}\n\t%s.%s = append(%s.%s, x)\n\treturn x\n}\n", t.child, id, id, r, r, f, r, f)
		return
	}
	fmt.Fprintf(b, "\treturn %s\n}\n", r)
}

func goDocument(b *strings.Builder, t bType, r string) {
	if t.root {
		fmt.Fprintf(b, "\n// Document is the %s document, or the errors its members' defines returned.\nfunc (%s %s) Document() (Obj, error) {\n", strings.ToLower(t.name), r, t.name)
		fmt.Fprintf(b, "\tif err := errors.Join(%s.errs...); err != nil {\n\t\treturn nil, err\n\t}\n", r)
	} else {
		fmt.Fprintf(b, "\nfunc (%s *%s) document() Obj {\n", r, t.name)
	}
	b.WriteString("\tdoc := Obj{}\n")
	for _, m := range t.members {
		f, k := r+"."+goField(m), m.key
		add := func(cond, val string) {
			if cond == "" || m.always {
				fmt.Fprintf(b, "\tdoc = append(doc, KV{%q, %s})\n", k, val)
				return
			}
			fmt.Fprintf(b, "\tif %s {\n\t\tdoc = append(doc, KV{%q, %s})\n\t}\n", cond, k, val)
		}
		switch m.kind {
		case bArg:
			f = r + "." + upperFirst(m.params[0])
			add(f+` != ""`, f)
		case bID:
			add("", r+"."+m.params[0])
		case bText:
			if m.goField {
				f = r + "." + upperFirst(m.method)
			}
			add(f+` != ""`, f)
		case bFlag:
			add(f+" != nil", "*"+f)
		case bDoc, bDataOne:
			add(f+" != nil", f)
		case bDocs, bData, bPackages:
			if m.always {
				fmt.Fprintf(b, "\tif %s == nil {\n\t\t%s = %s{}\n\t}\n", f, f, map[bKind]string{bDocs: "[]json.RawMessage", bData: "[]any", bPackages: "[]cratePackage"}[m.kind])
			}
			add("len("+f+") > 0", f)
		case bApp:
			add(f+" != nil", "addonObj("+f+")")
		case bDataNamed, bTextNamed, bAppNamed:
			add("len("+f+") > 0", "sortedObj("+f+")")
		case bChildren:
			fmt.Fprintf(b, "\t%s := make([]any, 0, len(%s))\n\tfor _, x := range %s {\n\t\t%s = append(%s, x.document())\n\t}\n", m.key, f, f, m.key, m.key)
			add("", m.key)
		case bCrates:
			fmt.Fprintf(b, "\tcrates := make([]any, 0, len(%s.Crates))\n\tfor _, c := range %s.Crates {\n\t\tcd, err := c.Document()\n\t\tif err != nil {\n\t\t\treturn nil, fmt.Errorf(\"crate %%s: %%w\", c.Name, err)\n\t\t}\n\t\tcrates = append(crates, cd)\n\t}\n", r, r)
			add("", "crates")
		}
	}
	if t.root {
		b.WriteString("\treturn doc, nil\n}\n")
		fmt.Fprintf(b, "\n// Publish is the %s document as JSON.\nfunc (%s %s) Publish() ([]byte, error) {\n\tdoc, err := %s.Document()\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\treturn json.Marshal(doc)\n}\n", strings.ToLower(t.name), r, t.name, r)
	} else {
		b.WriteString("\treturn doc\n}\n")
	}
}

// ---- TypeScript

// GenerateTSBuilders writes the TypeScript SDK's document builders.
func GenerateTSBuilders() string {
	var b strings.Builder
	b.WriteString("// Code generated by structured.GenerateTSBuilders. DO NOT EDIT.\nimport { parseExact, stringify } from \"./typed\";\nimport { addonPackage, data, sorted } from \"./crate_data\";\n")
	for _, t := range builders {
		fmt.Fprintf(&b, "\n/** %s is %s */\nexport class %s {\n", t.name, t.doc, t.name)
		var ctor []string
		for _, m := range t.members {
			f := m.key + "Of"
			switch m.kind {
			case bArg, bID:
				p := "readonly " + m.params[0] + ": string"
				if m.optional {
					p = "readonly " + m.params[0] + " = \"\""
				}
				ctor = append(ctor, p)
			case bCrates:
				ctor = append(ctor, "readonly crates: Crate[] = []")
			case bDoc, bDataOne:
				fmt.Fprintf(&b, "  private %s?: unknown;\n", f)
			case bText:
				fmt.Fprintf(&b, "  private %s?: string;\n", f)
			case bFlag:
				fmt.Fprintf(&b, "  private %s?: boolean;\n", f)
			case bDocs, bData:
				fmt.Fprintf(&b, "  private readonly %s: unknown[] = [];\n", f)
			case bDataNamed:
				fmt.Fprintf(&b, "  private readonly %s: Record<string, unknown> = {};\n", f)
			case bTextNamed:
				fmt.Fprintf(&b, "  private readonly %s: Record<string, string> = {};\n", f)
			case bPackages:
				fmt.Fprintf(&b, "  private readonly %s: { name: string; templates?: Record<string, string>; functions?: unknown[]; server?: unknown }[] = [];\n", f)
			case bApp:
				fmt.Fprintf(&b, "  private %s?: Record<string, unknown>;\n", f)
			case bAppNamed:
				fmt.Fprintf(&b, "  private readonly %s: Record<string, Record<string, unknown>> = {};\n", f)
			case bChildren:
				fmt.Fprintf(&b, "  private readonly %s: %s[] = [];\n", f, t.child)
			}
		}
		fmt.Fprintf(&b, "\n  constructor(%s) {}\n", strings.Join(ctor, ", "))
		for _, m := range t.members {
			tsMethod(&b, t, m)
		}
		b.WriteString("\n  /** document is the document as data. */\n  document(): object {\n    const doc: Record<string, unknown> = {};\n")
		for _, m := range t.members {
			f, k := "this."+m.key+"Of", m.key
			add := func(cond, val string) {
				if cond == "" || m.always {
					fmt.Fprintf(&b, "    doc.%s = %s;\n", k, val)
					return
				}
				fmt.Fprintf(&b, "    if (%s) doc.%s = %s;\n", cond, k, val)
			}
			switch m.kind {
			case bArg, bID:
				f = "this." + m.params[0]
				add(f, f)
			case bText, bDoc, bDataOne, bApp, bFlag:
				add(f+" !== undefined", f)
			case bDocs, bData, bPackages:
				add(f+".length", f)
			case bDataNamed, bTextNamed, bAppNamed:
				add("Object.keys("+f+").length", "sorted("+f+")")
			case bChildren:
				add("", f+".map((x) => x.document())")
			case bCrates:
				add("", "this.crates.map((c) => c.document())")
			}
		}
		b.WriteString("    return doc;\n  }\n")
		if t.root {
			fmt.Fprintf(&b, "\n  /** publish is the %s document as JSON. */\n  publish(): string {\n    return stringify(this.document());\n  }\n", strings.ToLower(t.name))
		}
		b.WriteString("}\n")
	}
	return b.String()
}

func tsMethod(b *strings.Builder, t bType, m bMember) {
	if m.method == "" {
		return
	}
	name, f := m.method, "this."+m.key+"Of"
	head := func(n, doc, params string) {
		fmt.Fprintf(b, "\n  /** %s %s */\n  %s(%s): this {\n", n, doc, n, params)
	}
	switch m.kind {
	case bDoc:
		head(name, m.doc, "doc: string")
		fmt.Fprintf(b, "    %s = parseExact(doc);\n", f)
	case bDocs:
		head(name, m.doc, "doc: string")
		fmt.Fprintf(b, "    %s.push(parseExact(doc));\n", f)
	case bText:
		head(name, m.doc, m.params[0]+": string")
		fmt.Fprintf(b, "    %s = %s;\n", f, m.params[0])
	case bFlag:
		head(name, m.doc, m.params[0]+": boolean")
		fmt.Fprintf(b, "    %s = %s;\n", f, m.params[0])
	case bData:
		head(name, m.doc, "obj: object")
		fmt.Fprintf(b, "    %s.push(data(obj));\n", f)
	case bDataOne:
		head(name, m.doc, "obj: object")
		fmt.Fprintf(b, "    %s = data(obj);\n", f)
	case bDataNamed:
		head(name, m.doc, m.params[0]+": string, obj: object")
		fmt.Fprintf(b, "    %s[%s] = data(obj);\n", f, m.params[0])
	case bTextNamed:
		head(name, m.doc, m.params[0]+": string, "+m.params[1]+": string")
		fmt.Fprintf(b, "    %s[%s] = %s;\n", f, m.params[0], m.params[1])
	case bPackages:
		head(name, m.doc, "name: string, templates: Record<string, string>")
		fmt.Fprintf(b, "    %s.push({ name, templates });\n", f)
	case bFunctions:
		head(name, m.doc, "name: string, server: string, ...fns: string[]")
		fmt.Fprintf(b, "    %s.push({ name, functions: fns.map((fn) => parseExact(fn)), server: parseExact(server) });\n", f)
	case bApp:
		head(name, m.doc, "imports: string[], fields: object")
		fmt.Fprintf(b, "    %s = addonPackage(imports, fields);\n    return this;\n  }\n", f)
		head(yamlMethod, yamlDoc, "imports: string[], fields: object")
		fmt.Fprintf(b, "    %s = { ...addonPackage(imports, fields), yaml: true };\n", f)
	case bAppNamed:
		head(name, m.doc, "name: string, imports: string[], fields: object")
		fmt.Fprintf(b, "    %s[name] = addonPackage(imports, fields);\n", f)
	case bChildren:
		id := m.params[0]
		fmt.Fprintf(b, "\n  /** %s %s */\n  %s(%s: string): %s {\n", name, m.doc, name, id, t.child)
		fmt.Fprintf(b, "    let x = %s.find((l) => l.%s === %s);\n    if (!x) {\n      x = new %s(%s);\n      %s.push(x);\n    }\n    return x;\n  }\n", f, id, id, t.child, id, f)
		return
	}
	b.WriteString("    return this;\n  }\n")
}

// ---- Python

// GeneratePyBuilders writes the Python SDK's document builders.
func GeneratePyBuilders() string {
	var b strings.Builder
	b.WriteString("\"\"\"Code generated by structured.GeneratePyBuilders. DO NOT EDIT.\n\nThe documents a crate and an addon publish, built member by member.\"\"\"\nfrom __future__ import annotations\n\nimport json\nfrom typing import Any, Dict, List, Optional\n\nfrom vela_definitions.crate_data import data, package\n")
	// A child is declared before the builder that names it.
	order := []bType{}
	for _, t := range builders {
		if !t.root {
			order = append(order, t)
		}
	}
	for _, t := range builders {
		if t.root {
			order = append(order, t)
		}
	}
	for _, t := range order {
		fmt.Fprintf(&b, "\n\nclass %s:\n    \"\"\"%s is %s\"\"\"\n", t.name, t.name, t.doc)
		var ctor, sets []string
		for _, m := range t.members {
			f := "self._" + pySnake(m.key)
			switch m.kind {
			case bArg, bID:
				p := pySnake(m.params[0]) + ": str"
				if m.optional {
					p += " = \"\""
				}
				ctor = append(ctor, p)
				sets = append(sets, "self."+pySnake(m.params[0])+" = "+pySnake(m.params[0]))
			case bCrates:
				ctor = append(ctor, "crates: Optional[List[Crate]] = None")
				sets = append(sets, "self.crates = crates or []")
			case bDoc, bDataOne, bApp:
				sets = append(sets, f+": Optional[Any] = None")
			case bText:
				sets = append(sets, f+" = \"\"")
			case bFlag:
				sets = append(sets, f+": Optional[bool] = None")
			case bDocs, bData, bPackages, bChildren:
				sets = append(sets, f+": List[Any] = []")
			case bDataNamed, bTextNamed, bAppNamed:
				sets = append(sets, f+": Dict[str, Any] = {}")
			}
		}
		fmt.Fprintf(&b, "\n    def __init__(self, %s) -> None:\n", strings.Join(ctor, ", "))
		for _, s := range sets {
			b.WriteString("        " + s + "\n")
		}
		for _, m := range t.members {
			pyMethod(&b, t, m)
		}
		b.WriteString("\n    def document(self) -> Dict[str, Any]:\n        \"\"\"The document as data.\"\"\"\n        doc: Dict[str, Any] = {}\n")
		for _, m := range t.members {
			f, k := "self._"+pySnake(m.key), m.key
			add := func(cond, val string) {
				if cond == "" || m.always {
					fmt.Fprintf(&b, "        doc[%q] = %s\n", k, val)
					return
				}
				fmt.Fprintf(&b, "        if %s:\n            doc[%q] = %s\n", cond, k, val)
			}
			switch m.kind {
			case bArg, bID:
				f = "self." + pySnake(m.params[0])
				add(f, f)
			case bText, bDocs, bData, bPackages:
				add(f, f)
			case bDoc, bDataOne, bApp, bFlag:
				add(f+" is not None", f)
			case bDataNamed, bTextNamed, bAppNamed:
				add(f, "{k: "+f+"[k] for k in sorted("+f+")}")
			case bChildren:
				add("", "[x.document() for x in "+f+"]")
			case bCrates:
				add("", "[c.document() for c in self.crates]")
			}
		}
		b.WriteString("        return doc\n")
		if t.root {
			fmt.Fprintf(&b, "\n    def publish(self) -> str:\n        \"\"\"The %s document as JSON.\"\"\"\n        return json.dumps(self.document())\n", strings.ToLower(t.name))
		}
	}
	return b.String()
}

func pyMethod(b *strings.Builder, t bType, m bMember) {
	if m.method == "" {
		return
	}
	name, f := builderName("py", m.method), "self._"+pySnake(m.key)
	head := func(n, doc, params string) {
		fmt.Fprintf(b, "\n    def %s(self, %s) -> \"%s\":\n        \"\"\"%s %s\"\"\"\n", n, params, t.name, n, doc)
	}
	switch m.kind {
	case bDoc:
		head(name, m.doc, "doc: str")
		fmt.Fprintf(b, "        %s = json.loads(doc)\n", f)
	case bDocs:
		head(name, m.doc, "doc: str")
		fmt.Fprintf(b, "        %s.append(json.loads(doc))\n", f)
	case bText:
		head(name, m.doc, m.params[0]+": str")
		fmt.Fprintf(b, "        %s = %s\n", f, m.params[0])
	case bFlag:
		head(name, m.doc, m.params[0]+": bool")
		fmt.Fprintf(b, "        %s = %s\n", f, m.params[0])
	case bData:
		head(name, m.doc, "obj: Any")
		fmt.Fprintf(b, "        %s.append(data(obj))\n", f)
	case bDataOne:
		head(name, m.doc, "obj: Any")
		fmt.Fprintf(b, "        %s = data(obj)\n", f)
	case bDataNamed:
		head(name, m.doc, m.params[0]+": str, obj: Any")
		fmt.Fprintf(b, "        %s[%s] = data(obj)\n", f, m.params[0])
	case bTextNamed:
		head(name, m.doc, m.params[0]+": str, "+m.params[1]+": str")
		fmt.Fprintf(b, "        %s[%s] = %s\n", f, m.params[0], m.params[1])
	case bPackages:
		head(name, m.doc, "name: str, templates: Dict[str, str]")
		fmt.Fprintf(b, "        %s.append({\"name\": name, \"templates\": templates})\n", f)
	case bFunctions:
		head(name, m.doc, "name: str, server: str, *fns: str")
		fmt.Fprintf(b, "        %s.append({\"name\": name, \"functions\": [json.loads(fn) for fn in fns], \"server\": json.loads(server)})\n", f)
	case bApp:
		head(name, m.doc, "imports: List[str], fields: Any")
		fmt.Fprintf(b, "        %s = package(imports, fields)\n        return self\n", f)
		head(builderName("py", yamlMethod), yamlDoc, "imports: List[str], fields: Any")
		fmt.Fprintf(b, "        %s = dict(package(imports, fields), yaml=True)\n", f)
	case bAppNamed:
		head(name, m.doc, "name: str, imports: List[str], fields: Any")
		fmt.Fprintf(b, "        %s[name] = package(imports, fields)\n", f)
	case bChildren:
		id := pySnake(m.params[0])
		fmt.Fprintf(b, "\n    def %s(self, %s: str) -> %s:\n        \"\"\"%s %s\"\"\"\n", name, id, t.child, name, strings.ReplaceAll(m.doc, m.params[0], id))
		fmt.Fprintf(b, "        for x in %s:\n            if x.%s == %s:\n                return x\n        x = %s(%s)\n        %s.append(x)\n        return x\n", f, id, id, t.child, id, f)
		return
	}
	b.WriteString("        return self\n")
}

// ---- Kotlin

// GenerateKtBuilders writes the Kotlin SDK's document builders.
func GenerateKtBuilders(pkg string) string {
	var b strings.Builder
	b.WriteString("// Code generated by structured.GenerateKtBuilders. DO NOT EDIT.\n@file:JvmName(\"Crates\")\n\npackage " + pkg + "\n")
	for _, t := range builders {
		var ctor []string
		var fields []string
		for _, m := range t.members {
			f := m.key + "Of"
			switch m.kind {
			case bArg, bID:
				p := "val " + m.params[0] + ": String"
				if m.optional {
					p += " = \"\""
				}
				ctor = append(ctor, p)
			case bCrates:
				ctor = append(ctor, "val crates: List<Crate> = listOf()")
			case bDoc, bDataOne, bApp, bText:
				fields = append(fields, "private var "+f+": String? = null")
			case bFlag:
				fields = append(fields, "private var "+f+": Boolean? = null")
			case bDocs, bData, bPackages:
				fields = append(fields, "private val "+f+" = mutableListOf<String>()")
			case bDataNamed, bTextNamed, bAppNamed:
				fields = append(fields, "private val "+f+" = sortedMapOf<String, String>()")
			case bChildren:
				fields = append(fields, "private val "+f+" = mutableListOf<"+t.child+">()")
			}
		}
		fmt.Fprintf(&b, "\n/** %s is %s */\nclass %s(%s) {\n", t.name, t.doc, t.name, strings.Join(ctor, ", "))
		for _, f := range fields {
			b.WriteString("    " + f + "\n")
		}
		for _, m := range t.members {
			ktMethod(&b, t, m)
		}
		vis := "internal "
		if t.root {
			vis = ""
			fmt.Fprintf(&b, "\n    /** publish is the %s document as JSON. */\n", strings.ToLower(t.name))
		} else {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "    %sfun publish(): String = crateJsonObj(\n", vis)
		for _, m := range t.members {
			if m.kind == bFunctions {
				continue
			}
			f := m.key + "Of"
			var v string
			switch m.kind {
			case bArg, bID:
				v = "quote(" + m.params[0] + ")"
				if !m.always {
					v = m.params[0] + ".takeIf { it.isNotEmpty() }?.let(::quote)"
				}
			case bText:
				v = f + "?.let(::quote)"
			case bFlag:
				v = f + "?.toString()"
			case bDoc, bDataOne, bApp:
				v = f
			case bDocs, bData, bPackages:
				v = "crateJsonList(" + f + ")"
				if !m.always {
					v = f + ".takeIf { it.isNotEmpty() }?.let(::crateJsonList)"
				}
			case bDataNamed, bTextNamed, bAppNamed:
				v = "crateJsonMap(" + f + ")"
			case bChildren:
				v = "crateJsonList(" + f + ".map { it.publish() })"
			case bCrates:
				v = "crateJsonList(crates.map { it.publish() })"
			}
			fmt.Fprintf(&b, "        %q to %s,\n", m.key, v)
		}
		b.WriteString("    )\n}\n")
	}
	return b.String()
}

func ktMethod(b *strings.Builder, t bType, m bMember) {
	if m.method == "" {
		return
	}
	name, f := builderName("kt", m.method), m.key+"Of"
	line := func(n, doc, params, body string) {
		fmt.Fprintf(b, "\n    /** %s %s */\n    fun %s(%s): %s = apply { %s }\n", n, doc, n, params, t.name, body)
	}
	switch m.kind {
	case bDoc:
		line(name, m.doc, "doc: String", f+" = doc")
	case bDocs:
		line(name, m.doc, "doc: String", f+" += doc")
	case bText:
		line(name, m.doc, m.params[0]+": String", f+" = "+m.params[0])
	case bFlag:
		line(name, m.doc, m.params[0]+": Boolean", f+" = "+m.params[0])
	case bData:
		line(name, m.doc, "obj: Map<String, Any?>", f+" += crateData(obj)")
	case bDataOne:
		line(name, m.doc, "obj: Map<String, Any?>", f+" = crateData(obj)")
	case bDataNamed:
		line(name, m.doc, m.params[0]+": String, obj: Map<String, Any?>", f+"["+m.params[0]+"] = crateData(obj)")
	case bTextNamed:
		line(name, m.doc, m.params[0]+": String, "+m.params[1]+": String", f+"["+m.params[0]+"] = quote("+m.params[1]+")")
	case bPackages:
		line(name, m.doc, "name: String, templates: Map<String, String>", f+" += crateJsonObj(\"name\" to quote(name), \"templates\" to toJson(templates))")
	case bFunctions:
		line(name, m.doc, "name: String, server: String, vararg fns: String", f+" += crateJsonObj(\"name\" to quote(name), \"functions\" to crateJsonList(fns.toList()), \"server\" to server)")
	case bApp:
		line(name, m.doc, "imports: List<String>, fields: Map<String, Any?>", f+" = addonPackage(imports, fields, false)")
		line(yamlMethod, yamlDoc, "imports: List<String>, fields: Map<String, Any?>", f+" = addonPackage(imports, fields, true)")
	case bAppNamed:
		line(name, m.doc, "name: String, imports: List<String>, fields: Map<String, Any?>", f+"[name] = addonPackage(imports, fields, false)")
	case bChildren:
		id := m.params[0]
		fmt.Fprintf(b, "\n    /** %s %s */\n    fun %s(%s: String): %s = %s.find { it.%s == %s } ?: %s(%s).also { %s += it }\n", name, m.doc, name, id, t.child, f, id, id, t.child, id, f)
	}
}

// ---- Rust

// GenerateRsBuilders writes the Rust SDK's document builders.
func GenerateRsBuilders() string {
	var b strings.Builder
	b.WriteString("// Code generated by structured.GenerateRsBuilders. DO NOT EDIT.\n\n//! The documents a crate and an addon publish, built member by member. The\n//! module is `crates` since `crate` is a keyword.\n\nuse std::collections::BTreeMap;\n\nuse crate::crate_data::{addon_package, data, json_list, json_map, json_obj};\nuse crate::{quote, to_json, Value};\n")
	for _, t := range builders {
		life, ty := "", t.name
		if len(t.membersOf(bCrates)) > 0 {
			life, ty = "<'a>", t.name+"<'a>"
		}
		fmt.Fprintf(&b, "\n/// %s is %s\npub struct %s {\n", t.name, t.doc, ty)
		var ctor, init []string
		for _, m := range t.members {
			f := rsSnake(m.key)
			switch m.kind {
			case bArg, bID:
				p := rsSnake(m.params[0])
				fmt.Fprintf(&b, "    pub %s: String,\n", p)
				ctor = append(ctor, p+": &str")
				init = append(init, p+": "+p+".into()")
			case bCrates:
				b.WriteString("    pub crates: Vec<&'a Crate>,\n")
				ctor = append(ctor, "crates: Vec<&'a Crate>")
				init = append(init, "crates")
			case bDoc, bDataOne, bApp, bText:
				fmt.Fprintf(&b, "    %s: Option<String>,\n", f)
				init = append(init, f+": None")
			case bFlag:
				fmt.Fprintf(&b, "    %s: Option<bool>,\n", f)
				init = append(init, f+": None")
			case bDocs, bData, bPackages:
				fmt.Fprintf(&b, "    %s: Vec<String>,\n", f)
				init = append(init, f+": vec![]")
			case bDataNamed, bTextNamed, bAppNamed:
				fmt.Fprintf(&b, "    %s: BTreeMap<String, String>,\n", f)
				init = append(init, f+": BTreeMap::new()")
			case bChildren:
				fmt.Fprintf(&b, "    %s: Vec<%s>,\n", f, t.child)
				init = append(init, f+": vec![]")
			}
		}
		b.WriteString("}\n")
		vis := "pub "
		if !t.root {
			vis = ""
		}
		fmt.Fprintf(&b, "\nimpl%s %s {\n    %sfn new(%s) -> Self {\n        %s { %s }\n    }\n", life, ty, vis, strings.Join(ctor, ", "), t.name, strings.Join(init, ", "))
		for _, m := range t.members {
			rsMethod(&b, t, m)
		}
		if t.root {
			fmt.Fprintf(&b, "\n    /// publish is the %s document as JSON.\n    pub fn publish(&self) -> String {\n", strings.ToLower(t.name))
		} else {
			b.WriteString("\n    fn publish(&self) -> String {\n")
		}
		b.WriteString("        json_obj(vec![\n")
		for _, m := range t.members {
			if m.kind == bFunctions {
				continue
			}
			f := "self." + rsSnake(m.key)
			var v string
			switch m.kind {
			case bArg, bID:
				f = "self." + rsSnake(m.params[0])
				v = "Some(quote(&" + f + "))"
				if !m.always {
					v = "(!" + f + ".is_empty()).then(|| quote(&" + f + "))"
				}
			case bText:
				v = f + ".as_deref().map(quote)"
			case bFlag:
				v = f + ".map(|on| on.to_string())"
			case bDoc, bDataOne, bApp:
				v = f + ".clone()"
			case bDocs, bData, bPackages:
				v = "Some(json_list(&" + f + "))"
				if !m.always {
					v = "(!" + f + ".is_empty()).then(|| json_list(&" + f + "))"
				}
			case bDataNamed, bTextNamed, bAppNamed:
				v = "json_map(&" + f + ")"
			case bChildren:
				v = "Some(json_list(&" + f + ".iter().map(" + t.child + "::publish).collect::<Vec<_>>()))"
			case bCrates:
				v = "Some(json_list(&self.crates.iter().map(|c| c.publish()).collect::<Vec<_>>()))"
			}
			fmt.Fprintf(&b, "            (%q, %s),\n", m.key, v)
		}
		b.WriteString("        ])\n    }\n}\n")
	}
	return b.String()
}

func rsMethod(b *strings.Builder, t bType, m bMember) {
	if m.method == "" {
		return
	}
	name, f := builderName("rs", m.method), "self."+rsSnake(m.key)
	head := func(n, doc, params string) {
		fmt.Fprintf(b, "\n    /// %s %s\n    pub fn %s(&mut self, %s) -> &mut Self {\n", n, doc, n, params)
	}
	switch m.kind {
	case bDoc:
		head(name, m.doc, "doc: String")
		fmt.Fprintf(b, "        %s = Some(doc);\n", f)
	case bDocs:
		head(name, m.doc, "doc: String")
		fmt.Fprintf(b, "        %s.push(doc);\n", f)
	case bText:
		head(name, m.doc, m.params[0]+": &str")
		fmt.Fprintf(b, "        %s = Some(%s.into());\n", f, m.params[0])
	case bFlag:
		head(name, m.doc, m.params[0]+": bool")
		fmt.Fprintf(b, "        %s = Some(%s);\n", f, m.params[0])
	case bData:
		head(name, m.doc, "obj: Value")
		fmt.Fprintf(b, "        %s.push(data(obj));\n", f)
	case bDataOne:
		head(name, m.doc, "obj: Value")
		fmt.Fprintf(b, "        %s = Some(data(obj));\n", f)
	case bDataNamed:
		head(name, m.doc, m.params[0]+": &str, obj: Value")
		fmt.Fprintf(b, "        %s.insert(%s.into(), data(obj));\n", f, m.params[0])
	case bTextNamed:
		head(name, m.doc, m.params[0]+": &str, "+m.params[1]+": &str")
		fmt.Fprintf(b, "        %s.insert(%s.into(), quote(%s));\n", f, m.params[0], m.params[1])
	case bPackages:
		head(name, m.doc, "name: &str, templates: &[(&str, &str)]")
		b.WriteString("        let files = Value::Obj(templates.iter().map(|(f, s)| (f.to_string(), Value::Str(s.to_string()))).collect());\n")
		fmt.Fprintf(b, "        %s.push(json_obj(vec![(\"name\", Some(quote(name))), (\"templates\", Some(to_json(&files)))]));\n", f)
	case bFunctions:
		head(name, m.doc, "name: &str, server: &str, fns: &[String]")
		fmt.Fprintf(b, "        %s.push(json_obj(vec![(\"name\", Some(quote(name))), (\"functions\", Some(json_list(fns))), (\"server\", Some(server.to_string()))]));\n", f)
	case bApp:
		head(name, m.doc, "imports: &[&str], fields: Value")
		fmt.Fprintf(b, "        %s = Some(addon_package(imports, fields, false));\n        self\n    }\n", f)
		head(builderName("rs", yamlMethod), yamlDoc, "imports: &[&str], fields: Value")
		fmt.Fprintf(b, "        %s = Some(addon_package(imports, fields, true));\n", f)
	case bAppNamed:
		head(name, m.doc, "name: &str, imports: &[&str], fields: Value")
		fmt.Fprintf(b, "        %s.insert(name.into(), addon_package(imports, fields, false));\n", f)
	case bChildren:
		id := rsSnake(m.params[0])
		fmt.Fprintf(b, "\n    /// %s %s\n    pub fn %s(&mut self, %s: &str) -> &mut %s {\n", name, strings.ReplaceAll(m.doc, m.params[0], id), name, id, t.child)
		fmt.Fprintf(b, "        let i = match %s.iter().position(|x| x.%s == %s) {\n            Some(i) => i,\n            None => {\n                %s.push(%s::new(%s));\n                %s.len() - 1\n            }\n        };\n        &mut %s[i]\n    }\n", f, id, id, f, t.child, id, f, f)
		return
	}
	b.WriteString("        self\n    }\n")
}
