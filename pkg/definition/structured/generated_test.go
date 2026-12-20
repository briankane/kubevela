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

package structured_test

import (
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/require"
)

// Each generated definition, built from snippets of the CUE legacy
// definitions are written in, publishes from every SDK as the original
// renders: each snippet alone, as a component and as a trait, then seeded
// mixes of several, some nested deep or reading the parameter whole.
func TestGeneratedPublishAsBefore(t *testing.T) {
	requireCorpusTests(t)
	srcs := map[string]string{}
	for _, s := range append(append([]snippet{}, snippets...), grammar...) {
		for _, kind := range []string{"component", "trait"} {
			if s.only == "" || s.only == kind {
				name := "snippet-" + s.name + "-" + kind
				srcs[name] = assemble(name, kind, []snippet{s}, nil, 0)
			}
		}
	}
	for _, set := range []struct {
		mode  genMode
		seed  int64
		count int
	}{{plainMode, 5, 300}, {plainMode, 6, 300}, {grammarMode, 21, 400}, {grammarMode, 22, 400}, {grammarMode, 23, 400}} {
		r := rand.New(rand.NewSource(set.seed))
		for i := 0; i < set.count; i++ {
			name := fmt.Sprintf("gen-%d-%d", set.seed, i)
			srcs[name] = generate(r, name, set.mode)
		}
	}
	outcomes := corpusOutcomes(t, srcs)
	// A mix of snippets may not be valid CUE, as written; each snippet alone is.
	requireOutcomes(t, outcomes, func(name string) (string, bool) {
		if strings.HasPrefix(name, "gen-") {
			return origInvalid, false
		}
		return "", false
	})
	valid := 0
	for name, o := range outcomes {
		if strings.HasPrefix(name, "gen-") && !strings.HasPrefix(o[""], origInvalid) {
			valid++
		}
	}
	require.Greater(t, valid, 1500, "valid generated definitions")
}

type snippet struct {
	name    string
	only    string // "component", "trait" or ""
	unique  bool   // at most once per definition
	params  string
	helpers string
	body    string // under output.spec or patch.spec
	podspec string // trait: under patch.spec.template.spec
	outputs string
	errs    string // conditional list elements
	patchO  string // trait: patchOutputs members
	imports []string
}

var snippets = []snippet{
	{name: "required", params: `a$: string`, body: `a$: parameter.a$`},
	{name: "optional", params: `b$?: string`, body: `if parameter.b$ != _|_ {b$: parameter.b$}`},
	{name: "default-int", params: `c$: *3 | int`, body: `c$: parameter.c$ + 1`},
	{name: "enum", params: `d$: *"x" | "y" | "z"`, body: `d$: "\(parameter.d$)-v"`},
	{name: "bool", params: `e$: *false | bool`, body: "if parameter.e$ {e$: \"on\"}\nif !parameter.e$ {e$: \"off\"}"},
	{name: "list-for", params: `f$: [...string]`, body: `f$: [for x in parameter.f$ {name: x}]`},
	{name: "map", params: `g$?: [string]: string`, body: `if parameter.g$ != _|_ {g$: {for k, v in parameter.g$ {(k): v}}}`},
	{name: "nested", params: `h$: {x: *1 | int, y?: string}`, body: `h$: {x: parameter.h$.x, if parameter.h$.y != _|_ {y: parameter.h$.y}}`},
	{name: "helper-list", helpers: `#I$: {name: string, port: *80 | int}`, params: `i$?: [...#I$]`, body: `if parameter.i$ != _|_ {i$: [for it in parameter.i$ {"\(it.name)": it.port}]}`},
	{name: "let", params: `l$: *"a" | string`, helpers: `let L$ = "\(parameter.l$)-\(context.name)"`, body: `l$: L$`},
	{name: "hidden", params: `m$: *"abc" | string`, helpers: `_h$: strings.ToUpper(parameter.m$)`, body: `m$: _h$`, imports: []string{"strings"}},
	{name: "list-concat", params: `n$: *[] | [...int]`, body: `n$: list.Concat([parameter.n$, [0]])`, imports: []string{"list"}},
	{name: "strconv", params: `o$: *8080 | int`, body: `o$: strconv.FormatInt(parameter.o$, 10)`, imports: []string{"strconv"}},
	{name: "quoted", params: `"q-$": *"q" | string`, body: `q$: parameter["q-$"]`},
	{name: "name-type", unique: true, params: `type: *"t" | string`, body: `typ$: parameter.type`},
	{name: "name-value", unique: true, params: `value: *"v" | string`, body: `val$: parameter.value`},
	{name: "name-default", unique: true, params: `default: *"d" | string`, body: `def$: parameter.default`},
	{name: "name-params", unique: true, params: `params: *"p" | string`, body: `par$: parameter.params`},
	{name: "constraint", params: `r$: *1 | int & >0 & <10`, body: `r$: parameter.r$`},
	{name: "regex", params: `s$: *"abc" | =~"^[a-z]+$"`, body: `s$: parameter.s$`},
	{name: "context", body: `ctx$: "\(context.appName)/\(context.name)/\(context.namespace)"`},
	{name: "outputs-for", params: `t$?: [...string]`, outputs: `if parameter.t$ != _|_ for n in parameter.t$ {"svc-\(n)-$": {apiVersion: "v1", kind: "Service", metadata: name: n}}`},
	{name: "outputs-if", params: `u$: *false | bool`, outputs: `if parameter.u$ {cm$: {apiVersion: "v1", kind: "ConfigMap", data: k: "v"}}`},
	{name: "errs", params: `w$?: int`, errs: `if parameter.w$ != _|_ if parameter.w$ > 5 {"w$ too big"}`},
	{name: "cond-list", params: `x$: *true | bool`, body: `x$: [1, if parameter.x$ {2}, 3]`},
	{name: "struct-disj", params: `y$: *{mode: "a"} | {mode: "b", n: int}`, body: `y$: parameter.y$.mode`},
	{name: "null-default", params: `z$: *null | string`, body: `if parameter.z$ != null {z$: parameter.z$}`},
	{name: "close", params: `cl$: close({a: *1 | int})`, body: `cl$: parameter.cl$.a`},
	{name: "ctx-output", only: "trait", body: `img$: context.output.spec.template.spec.containers[0].image`},
	{name: "patch-key", only: "trait", unique: true, params: `pk$: *"v" | string`, podspec: "// +patchKey=name\ncontainers: [{name: context.name, env: [{name: \"X$\", value: parameter.pk$}]}]"},
	{name: "usage", params: "// +usage=A thing to set\nus$: *\"u\" | string", body: `us$: parameter.us$`},
	{name: "ignore", params: "// +ignore\nig$?: string", body: `if parameter.ig$ != _|_ {ig$: parameter.ig$}`},
	{name: "index", params: `ix$: *["a", "b"] | [...string]`, body: `ix$: {for i, v in parameter.ix$ {"k\(i)": v}}`},
	{name: "chain", params: `nn$?: {a?: {b?: string}}`, body: `if parameter.nn$ != _|_ if parameter.nn$.a != _|_ if parameter.nn$.a.b != _|_ {nn$: parameter.nn$.a.b}`},
	{name: "whole-read", params: `a2$: *"w" | string`, helpers: `#Mk$: {in: {...}, out: v: in.a2$}`, body: `mk$: (#Mk$ & {in: parameter}).out`},
	{name: "patch-outputs", only: "trait", params: `po$: *"x" | string`, patchO: `for k, v in context.outputs {(k): metadata: annotations: "po$": parameter.po$}`},
	{name: "list-structs", params: `ls$: *[{n: 1}] | [...{n: int}]`, body: `ls$: [for e in parameter.ls$ {e.n * 2}]`},
	{name: "len", params: `ln$: *["a"] | [...string]`, body: `ln$: len(parameter.ln$)`},
}

// grammar are the CUE features neither the corpus nor snippets cover much.
var grammar = []snippet{
	{name: "label-alias", params: `la$?: [Name=string]: {name: *Name | string, port: *80 | int}`, body: `if parameter.la$ != _|_ {la$: {for k, v in parameter.la$ {(k): "\(v.name):\(v.port)"}}}`},
	{name: "field-alias", body: "fa$: {\n\tS=src: \"s\"\n\tcopy: S\n}"},
	{name: "value-alias", body: `va$: V={x: 1, y: V.x + 1}`},
	{name: "nested-for", params: `nf$: *[{name: "a", ports: [1, 2]}] | [...{name: string, ports: [...int]}]`, body: "nf$: [for a in parameter.nf$ for p in a.ports {\"\\(a.name)-\\(p)\"}]\nnfo$: {for a in parameter.nf$ {(a.name): {for i, p in a.ports {\"p\\(i)\": p}}}}"},
	{name: "let-in-for", params: `lf$: *[1, 2] | [...int]`, body: `lf$: [for x in parameter.lf$ let y = x * 10 if y > 5 {y}]`},
	{name: "int-ops", params: `io$: *7 | int`, body: `io$: {d: parameter.io$ div 2, m: parameter.io$ mod 3, q: parameter.io$ quo 2, r: parameter.io$ rem 2}`},
	{name: "and-or", params: `ao$: *2 | int`, body: `ao$: parameter.ao$ & and([>0, <10]) & or([1, 2, 3])`},
	{name: "numbers", body: `nu$: {a: 1Ki, b: 0x1f, c: 1_000, d: 1e3, e: 0o17, f: 0b101, g: 1.5M, h: -0.25}`},
	{name: "multiline", params: `ml$: *"x" | string`, body: "ml$: \"\"\"\n\tline one \\(parameter.ml$)\n\t  indented \"quoted\"\n\t\"\"\""},
	{name: "raw-string", params: `rs$: *"x" | string`, body: `rs$: #"back\slash "q" \#(parameter.rs$) \(not)"#`},
	{name: "escapes", params: `es$: *"x" | string`, body: `es$: "tab\tquote\" uni\u00e9 \(parameter.es$) slash\\ dollar$"`},
	{name: "required-bang", params: `rq$!: string`, body: `rq$: parameter.rq$`},
	{name: "closed-disj", params: `cd$: *{kind: "a"} | close({kind: "b", extra: int})`, body: `cd$: parameter.cd$.kind`},
	{name: "recursive", helpers: `#Tree$: {name: string, children?: [...#Tree$]}`, params: `tr$?: #Tree$`, body: `if parameter.tr$ != _|_ {tr$: parameter.tr$.name}`},
	{name: "regex-pattern", params: `rp$?: {[=~"^x-"]: string}`, body: `if parameter.rp$ != _|_ {rp$: {for k, v in parameter.rp$ {(k): v}}}`},
	{name: "dynamic-keys", body: "\"key-\\(context.name)-$\": 1\n(context.name + \"-dyn$\"): 2"},
	{name: "other-attr", body: `at$: "v" @go(At)`},
	{name: "embed", helpers: `#Base$: {x: 1}`, body: `em$: {#Base$, y: 2}`},
	{name: "for-if-kv", params: `fk$: *{a: "1", b: ""} | {[string]: string}`, body: `fk$: {for k, v in parameter.fk$ if v != "" {(k): v}}`},
	{name: "list-typed", params: `lt$: *[{a: 1, b: "x"}, {a: 2}] | [...{a: int, b?: string}]`, body: `lt$: [for x in parameter.lt$ if x.b != _|_ {x.a}]`},
	{name: "comments", params: "// before\ncm$: *\"c\" | string // trailing", body: "// a comment\ncm$: parameter.cm$ // after"},
	{name: "bytes", body: `by$: 'abc'`},
	{name: "deep-param", params: `dp$: {a: {b: {c: {d: {e: {v: *1 | int}}}}}}`, body: `dp$: parameter.dp$.a.b.c.d.e.v`},
	{name: "list-default-struct", params: `ld$: *[{k: "a", v: 1}] | [...close({k: string, v: int})]`, body: `ld$: {for e in parameter.ld$ {(e.k): e.v}}`},
	{name: "string-ops", params: `so$: *"Hello World" | string`, body: `so$: {up: strings.ToUpper(parameter.so$), parts: strings.Split(parameter.so$, " "), has: strings.Contains(parameter.so$, "W")}`, imports: []string{"strings"}},
	{name: "guards-chain", params: `gc$: *3 | int`, body: "if parameter.gc$ > 2 && parameter.gc$ < 10 || parameter.gc$ == 0 {gc$: \"mid\"}\nif !(parameter.gc$ > 2) {gc$: \"low\"}"},
	{name: "ternary-index", params: `ti$: *true | bool`, body: `ti$: [if parameter.ti$ {"yes"}, "no"][0]`},
}

type wholeShape struct {
	name, helpers, parameter, body string
}

var wholes = []wholeShape{
	{name: "map", parameter: `[string]: string`, body: `labels: {for k, v in parameter {(k): v}}`},
	{name: "open", parameter: `{...}`, body: `extra: parameter`},
	{name: "default-disj", helpers: `#P: {a: *"x" | string}`, parameter: `*#P | close({items: [...#P]})`, body: "if parameter.items == _|_ {single: parameter.a}\nif parameter.items != _|_ {many: [for i in parameter.items {i.a}]}"},
	{name: "disj", helpers: "#A: {kind: \"a\", x: string}\n#B: {kind: \"b\", y: int}", parameter: `#A | #B`, body: `k: parameter.kind`},
	{name: "list", parameter: `[...string]`, body: `l: parameter`},
	{name: "scalar", parameter: `*"s" | string`, body: `s: parameter`},
}

// genMode is which snippets a generated definition draws on.
type genMode int

const (
	// plainMode draws on the snippets.
	plainMode genMode = iota
	// grammarMode draws on the grammar too, and nests some bodies deep.
	grammarMode
)

// depthOf is how many levels grammar mode nests a definition's body in.
func depthOf(r *rand.Rand, mode genMode) int {
	if mode != grammarMode || r.Intn(3) != 0 {
		return 0
	}
	// Each level doubles the CUE upgrade's time, which takes seconds past
	// about 20.
	return 2 + r.Intn(13)
}

func indent(s, in string) string {
	if s == "" {
		return ""
	}
	return in + strings.ReplaceAll(s, "\n", "\n"+in) + "\n"
}

// generate is a legacy definition named name, of a kind and snippets drawn
// from r.
func generate(r *rand.Rand, name string, mode genMode) string {
	kind := "component"
	if r.Intn(2) == 0 {
		kind = "trait"
	}
	pool := snippets
	if mode == grammarMode {
		pool = append(append([]snippet{}, snippets...), grammar...)
	}
	var picked []snippet
	var whole *wholeShape
	if r.Intn(5) == 0 {
		w := wholes[r.Intn(len(wholes))]
		whole = &w
		if r.Intn(2) == 0 {
			picked = append(picked, snippets[20]) // context, which reads no parameter
		}
	} else {
		used := map[string]bool{}
		for k := 2 + r.Intn(5); len(picked) < k; {
			s := pool[r.Intn(len(pool))]
			if (s.only != "" && s.only != kind) || (s.unique && used[s.name]) {
				continue
			}
			used[s.name] = true
			picked = append(picked, s)
		}
	}
	return assemble(name, kind, picked, whole, depthOf(r, mode))
}

// assemble is a legacy definition of kind named name, of the snippets
// picked, its parameter whole where whole is given, and its body nested
// depth levels deep.
func assemble(name, kind string, picked []snippet, whole *wholeShape, depth int) string {
	imports := map[string]bool{}
	var params, helpers, body, podspec, outputs, errs, patchO strings.Builder
	for i, s := range picked {
		sub := func(x string) string { return strings.ReplaceAll(x, "$", strconv.Itoa(i)) }
		params.WriteString(indent(sub(s.params), "\t\t"))
		helpers.WriteString(indent(sub(s.helpers), "\t"))
		body.WriteString(indent(sub(s.body), "\t\t\t"))
		podspec.WriteString(indent(sub(s.podspec), "\t\t\t"))
		outputs.WriteString(indent(sub(s.outputs), "\t\t"))
		if s.errs != "" {
			errs.WriteString("\t\t" + sub(s.errs) + ",\n")
		}
		patchO.WriteString(indent(sub(s.patchO), "\t\t"))
		for _, imp := range s.imports {
			imports[imp] = true
		}
	}
	var b strings.Builder
	if len(imports) > 0 {
		var is []string
		for imp := range imports {
			is = append(is, strconv.Quote(imp))
		}
		sort.Strings(is)
		b.WriteString("import (\n\t" + strings.Join(is, "\n\t") + "\n)\n\n")
	}
	if kind == "component" {
		fmt.Fprintf(&b, "%q: {\n\ttype: \"component\"\n\tdescription: \"generated\"\n\tattributes: workload: definition: {apiVersion: \"apps/v1\", kind: \"Deployment\"}\n}\n", name)
	} else {
		fmt.Fprintf(&b, "%q: {\n\ttype: \"trait\"\n\tdescription: \"generated\"\n\tattributes: {appliesToWorkloads: [\"deployments.apps\"], podDisruptive: false}\n}\n", name)
	}
	b.WriteString("template: {\n")
	b.WriteString(helpers.String())
	if whole != nil {
		b.WriteString(indent(whole.helpers, "\t"))
		body.WriteString(indent(whole.body, "\t\t\t"))
	}
	if depth > 0 {
		wrapped := body.String()
		for j := depth; j > 0; j-- {
			wrapped = fmt.Sprintf("lv%d: {\n%s}\n", j, wrapped)
		}
		body.Reset()
		body.WriteString(wrapped)
	}
	if kind == "component" {
		b.WriteString("\toutput: {\n\t\tapiVersion: \"apps/v1\"\n\t\tkind: \"Deployment\"\n\t\tmetadata: name: context.name\n\t\tspec: {\n" + body.String() + "\t\t}\n\t}\n")
	} else {
		b.WriteString("\tpatch: spec: {\n" + body.String())
		if podspec.Len() > 0 {
			b.WriteString("\t\ttemplate: spec: {\n" + podspec.String() + "\t\t}\n")
		}
		b.WriteString("\t}\n")
		if patchO.Len() > 0 {
			b.WriteString("\tpatchOutputs: {\n" + patchO.String() + "\t}\n")
		}
	}
	if outputs.Len() > 0 {
		b.WriteString("\toutputs: {\n" + outputs.String() + "\t}\n")
	}
	if errs.Len() > 0 {
		b.WriteString("\terrs: [\n" + errs.String() + "\t]\n")
	}
	if whole != nil {
		b.WriteString("\tparameter: " + whole.parameter + "\n")
	} else {
		b.WriteString("\tparameter: {\n" + params.String() + "\t}\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// attributeSnippets are a field per attribute of attributes.cue, with sample args.
func attributeSnippets() []snippet {
	bs, err := os.ReadFile("attributes.cue")
	if err != nil {
		panic(err)
	}
	var entries map[string]struct {
		Args []struct{ Name, Type, Key string } `json:"args"`
	}
	if err := cuecontext.New().CompileBytes(bs).LookupPath(cue.ParsePath("attributes")).Decode(&entries); err != nil {
		panic(err)
	}
	var out []snippet
	for name, e := range entries {
		var args []string
		for i, a := range e.Args {
			v := map[string]string{"int": strconv.Itoa(i + 1), "string": `"two words"`, "raw": "a,b=c"}[a.Type]
			if a.Key != "" {
				v = a.Key + "=" + v
			}
			args = append(args, v)
		}
		out = append(out, snippet{name: "attr-" + name, body: fmt.Sprintf("at%s$: \"v\" @%s(%s)", name, name, strings.Join(args, ", "))})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

func init() { grammar = append(grammar, attributeSnippets()...) }
