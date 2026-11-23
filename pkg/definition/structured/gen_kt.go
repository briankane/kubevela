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
)

// The Kotlin mirrors are the Go mirrors' model printed as Kotlin: a class
// whose constructor takes each field as a Val by name, and an XRef class
// reading its fields as typed references.

// KotlinPackage is the Kotlin SDK's package.
const KotlinPackage = "io.kubevela.definitions"

var ktKeywords = map[string]bool{"as": true, "break": true, "class": true, "continue": true, "do": true, "else": true,
	"false": true, "for": true, "fun": true, "if": true, "in": true, "interface": true, "is": true, "null": true,
	"object": true, "package": true, "return": true, "super": true, "this": true, "throw": true, "true": true,
	"try": true, "typealias": true, "typeof": true, "val": true, "var": true, "when": true, "while": true}

// ktName is a JSON name as a Kotlin identifier; a keyword is quoted in backticks.
func ktName(name string) string {
	n := goIdent(name)
	if ktKeywords[n] {
		return "`" + n + "`"
	}
	return n
}

// ktType is a Go mirror's plain type as Kotlin.
func ktType(plain string) string {
	switch {
	case plain == "string":
		return "String"
	case plain == "int":
		return "Long"
	case plain == "float64":
		return "Double"
	case plain == "bool":
		return "Boolean"
	case plain == "any":
		return "Any?"
	case strings.HasPrefix(plain, "map[string]"):
		return "Map<String, Val<" + ktType(strings.TrimPrefix(plain, "map[string]")) + ">>"
	case strings.HasPrefix(plain, "[]"):
		return "List<Val<" + ktType(strings.TrimPrefix(plain, "[]")) + ">>"
	}
	return plain
}

// ktDoc is text safe inside a KDoc comment, where Kotlin nests block comments.
func ktDoc(s string) string {
	return strings.NewReplacer("*/", "*&#47;", "/*", "&#47;*").Replace(s)
}

func writeMirrorKt(b *strings.Builder, name, doc string, fields []mirrorField) {
	if doc == "" {
		doc = "is generated."
	}
	fmt.Fprintf(b, "\n/** %s %s */\nclass %s", name, ktDoc(doc), name)
	if len(fields) > 0 {
		b.WriteString("(\n")
		for _, f := range fields {
			if f.doc != "" {
				fmt.Fprintf(b, "    /** %s */\n", ktDoc(f.doc))
			}
			fmt.Fprintf(b, "    val %s: Val<%s>? = null,\n", ktName(f.name), ktType(f.plain))
		}
		b.WriteString(")")
	}
	fmt.Fprintf(b, " : Val<%s>, Published {\n    override fun publish(): Any? = fields(", name)
	for i, f := range fields {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "%q to %s", f.name, ktName(f.name))
	}
	b.WriteString(")\n}\n")
	fmt.Fprintf(b, "\n/** %sRef reads a %s through its fields. */\nclass %sRef(val ref: Ref<%s>)", name, name, name, name)
	if len(fields) == 0 {
		b.WriteString("\n")
		return
	}
	b.WriteString(" {\n")
	for _, f := range fields {
		prop := ktName(f.name)
		if prop == "ref" {
			prop = "ref_"
		}
		if f.mirror != "" {
			fmt.Fprintf(b, "    val %s: %sRef get() = %sRef(ref.child(%q))\n", prop, f.mirror, f.mirror, f.name)
		} else {
			fmt.Fprintf(b, "    val %s: Ref<%s> get() = ref.child(%q)\n", prop, ktType(f.plain), f.name)
		}
	}
	b.WriteString("}\n")
}

// GenerateKtSchema writes the schema's built-in types, the status, and the
// context registry's types as Kotlin mirrors in the package pkg.
func GenerateKtSchema(pkg string) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated from the vela/definition schema and the context registry; DO NOT EDIT.\n@file:Suppress(\"ClassName\", \"PropertyName\", \"unused\")\n\npackage %s\n\nimport %s.*\n", pkg, KotlinPackage)
	builtins, err := schemaMirrors(&b, func(name, doc string, fields []mirrorField) { writeMirrorKt(&b, name, doc, fields) })
	if err != nil {
		return "", err
	}
	for _, n := range builtins {
		fmt.Fprintf(&b, "\n/** The built-in type %s, for a parameter. */\nval %sType: TypeOf<%s> = TypeOf(%q)\n", n, n, n, PackageName+".#"+n)
	}
	return b.String(), nil
}

// GenerateKtKube writes the Kubernetes API types reachable from roots as
// Kotlin mirrors in the package pkg.
func GenerateKtKube(pkg string, roots ...any) (string, error) {
	types, order, err := kubeMirrors(roots...)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated from the Kubernetes API types; DO NOT EDIT.\n@file:Suppress(\"ClassName\", \"PropertyName\", \"unused\")\n\npackage %s\n\nimport %s.*\n", pkg, KotlinPackage)
	for _, n := range order {
		writeMirrorKt(&b, n, "is the Kubernetes API type, every field taking a Val.", types[n])
	}
	return b.String(), nil
}

// GenerateKtProviders writes provider packages' actions as Kotlin in the
// package pkg: each action's $params and $returns as mirrors, and the action
// a definition calls.
func GenerateKtProviders(pkg string, pkgs map[string]string) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated from the provider packages; DO NOT EDIT.\n@file:Suppress(\"ClassName\", \"PropertyName\", \"unused\")\n\npackage %s\n", pkg)
	if pkg != KotlinPackage {
		b.WriteString("\nimport " + KotlinPackage + ".*\n")
	}
	mb := &mirrorer{model: map[string]*genType{}, out: &b, written: map[string]bool{}, emit: func(name, doc string, fields []mirrorField) {
		writeMirrorKt(&b, name, doc, fields)
	}}
	err := providerActions(pkgs, func(path, name, action string, pt, rt *genType) {
		mb.write(name+"Params", "is what "+name+" takes.", pt)
		mb.write(name+"Returns", "is what "+name+" returns.", rt)
		fmt.Fprintf(&b, "\n/** The action %s of %s. */\nval %s: Action<%sParams, %sReturns, %sReturnsRef> = Action(%q, %q, ::%sReturnsRef)\n", action, path, name, name, name, name, path, action, name)
		if resourceAction(pt, rt) {
			writeOfKt(&b, name, mb.fields(name+"Params", pt), mb.fields(name+"Returns", rt))
		}
	})
	if err != nil {
		return "", err
	}
	err = packageSchemas(pkgs, func(path, name, def string) {
		fmt.Fprintf(&b, "\n/** The definition %s of %s. */\nval %s: SchemaType = packageSchema(%q, %q)\n", def, path, name, path, def)
	})
	return b.String(), err
}
