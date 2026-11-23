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

// An action that takes and returns a resource as an untyped value, such as
// kube.#Apply, gets an Of: the action taking and returning a W, read through
// a reader of W's fields, so a definition's resource is typed going in and
// coming back.

// resourceAction is whether an action taking pt and returning rt takes and
// returns a resource as its value.
func resourceAction(pt, rt *genType) bool {
	return untypedResource(returnsField(pt, "value")) && untypedResource(returnsField(rt, "value"))
}

func untypedResource(f *genField) bool {
	if f == nil {
		return false
	}
	t := f.typ
	for t != nil && t.kind == "expr" {
		t = t.elem
	}
	switch {
	case t == nil:
		return false
	case t.kind == "map":
		return t.elem == nil || t.elem.kind == "any"
	}
	return t.kind == "struct" && t.open && len(t.fields) == 0
}

// writeOfGo writes Go's NameOf, with NameParamsOf and NameReturnsOf.
func writeOfGo(b *strings.Builder, name, path, action string, pf, rf []mirrorField) {
	fmt.Fprintf(b, "\n// %sParamsOf is %sParams with its value a W.\ntype %sParamsOf[W any] struct {\n\tValOf[%sParamsOf[W]] `json:\"-\"`\n", name, name, name, name)
	for _, f := range pf {
		val := f.val
		if f.name == "value" {
			val = "Val[W]"
		}
		if f.doc != "" {
			fmt.Fprintf(b, "\t// %s\n", f.doc)
		}
		fmt.Fprintf(b, "\t%s %s `json:\"%s,omitzero\"`\n", exported(goIdent(f.name)), val, f.name)
	}
	b.WriteString("}\n")
	fmt.Fprintf(b, "\n// %sReturnsOf reads what %sOf returns, its value through WR.\ntype %sReturnsOf[W, WR any] struct {\n\tRef[%sReturns]\n\tat func(Ref[W]) WR\n}\n", name, name, name, name)
	for _, f := range rf {
		m := exported(goIdent(f.name))
		if refMethods[m] {
			m += "_"
		}
		switch {
		case f.name == "value":
			fmt.Fprintf(b, "\nfunc (r %sReturnsOf[W, WR]) %s() WR { return r.at(Child[W](r.Ref, %q)) }\n", name, m, f.name)
		case f.mirror != "":
			fmt.Fprintf(b, "\nfunc (r %sReturnsOf[W, WR]) %s() %sRef { return %sAt(Child[%s](r.Ref, %q)) }\n", name, m, f.mirror, f.mirror, f.mirror, f.name)
		default:
			fmt.Fprintf(b, "\nfunc (r %sReturnsOf[W, WR]) %s() Ref[%s] { return Child[%s](r.Ref, %q) }\n", name, m, f.plain, f.plain, f.name)
		}
	}
	fmt.Fprintf(b, "\n// %sOf is %s taking and returning a W, read through at: %sOf(DeploymentAt).\n"+
		"func %sOf[W, WR any](at func(Ref[W]) WR) Action[%sParamsOf[W], %sReturns, %sReturnsOf[W, WR]] {\n"+
		"\treturn NewAction[%sParamsOf[W]](%q, %q, func(r Ref[%sReturns]) %sReturnsOf[W, WR] { return %sReturnsOf[W, WR]{r, at} })\n}\n",
		name, name, name, name, name, name, name, name, path, action, name, name, name)
}

// writeOfPy writes Python's Name.of, with NameParamsOf and NameReturnsOf, and
// Name's own class carrying of.
func writeOfPy(b *strings.Builder, name string, pf, rf []mirrorField) {
	fmt.Fprintf(b, "\n\n@dataclass\nclass %sParamsOf(Generic[_W]):\n    \"\"\"%sParams with its value a W.\"\"\"\n\n", name, name)
	for _, f := range pf {
		t := pyFieldType(f.plain)
		if f.name == "value" {
			t = "Val[_W]"
		}
		fmt.Fprintf(b, "    %s: Optional[%s] = None\n", pyName(f.name), t)
	}
	fmt.Fprintf(b, "\n\nclass %sReturnsOf(Ref[\"%sReturns\"], Generic[_WR]):\n    \"\"\"Reads what %s.of returns, its value through WR.\"\"\"\n\n    __slots__ = (\"_at\",)\n\n"+
		"    def __init__(self, path: str, at: Callable[[str], _WR]) -> None:\n        super().__init__(path)\n        self._at = at\n", name, name, name)
	for _, f := range rf {
		prop := pyName(f.name)
		if pyRefMethods[prop] {
			prop += "_"
		}
		switch {
		case f.name == "value":
			fmt.Fprintf(b, "\n    @property\n    def %s(self) -> _WR:\n        return self._at(self._child(%q))\n", prop, f.name)
		case f.mirror != "":
			fmt.Fprintf(b, "\n    @property\n    def %s(self) -> %sRef:\n        return %sRef(self._child(%q))\n", prop, f.mirror, f.mirror, f.name)
		default:
			fmt.Fprintf(b, "\n    @property\n    def %s(self) -> Ref[%s]:\n        return Ref(self._child(%q))\n", prop, pyType(f.plain), f.name)
		}
	}
	fmt.Fprintf(b, "\n\nclass %sAction(Action[%sParams, %sReturnsRef]):\n    \"\"\"%s, which of types the resource it takes and returns.\"\"\"\n\n"+
		"    def of(self, at: Callable[[str], _WR]) -> Action[%sParamsOf[Any], %sReturnsOf[_WR]]:\n"+
		"        \"\"\"%s taking and returning a resource, read through at: of(DeploymentRef).\"\"\"\n"+
		"        return Action(self.pkg, self.action, lambda path: %sReturnsOf(path, at))\n",
		name, name, name, name, name, name, name, name)
}

// writeOfKt writes Kotlin's Name.of, with NameParamsOf and NameReturnsOf.
func writeOfKt(b *strings.Builder, name string, pf, rf []mirrorField) {
	fmt.Fprintf(b, "\n/** %sParamsOf is %sParams with its value a W. */\nclass %sParamsOf<W>(\n", name, name, name)
	for _, f := range pf {
		t := "Val<" + ktType(f.plain) + ">?"
		if f.name == "value" {
			t = "Val<W>?"
		}
		fmt.Fprintf(b, "    val %s: %s = null,\n", ktName(f.name), t)
	}
	fmt.Fprintf(b, ") : Val<%sParamsOf<W>>, Published {\n    override fun publish(): Any? = fields(", name)
	for i, f := range pf {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "%q to %s", f.name, ktName(f.name))
	}
	b.WriteString(")\n}\n")
	fmt.Fprintf(b, "\n/** %sReturnsOf reads what %s.of returns, its value through at. */\nclass %sReturnsOf<W, WR>(val ref: Ref<%sReturns>, private val at: (Ref<W>) -> WR) {\n", name, name, name, name)
	for _, f := range rf {
		prop := ktName(f.name)
		if prop == "ref" {
			prop = "ref_"
		}
		switch {
		case f.name == "value":
			fmt.Fprintf(b, "    val %s: WR get() = at(ref.child(%q))\n", prop, f.name)
		case f.mirror != "":
			fmt.Fprintf(b, "    val %s: %sRef get() = %sRef(ref.child(%q))\n", prop, f.mirror, f.mirror, f.name)
		default:
			fmt.Fprintf(b, "    val %s: Ref<%s> get() = ref.child(%q)\n", prop, ktType(f.plain), f.name)
		}
	}
	b.WriteString("}\n")
	fmt.Fprintf(b, "\n/** of is %s taking and returning a W, read through at: of(::DeploymentRef). */\n@JvmName(%q)\n"+
		"fun <W, WR> Action<%sParams, %sReturns, %sReturnsRef>.of(at: (Ref<W>) -> WR): Action<%sParamsOf<W>, %sReturns, %sReturnsOf<W, WR>> =\n"+
		"    Action(pkg, action) { %sReturnsOf(it, at) }\n", name, lowerFirst(name)+"Of", name, name, name, name, name, name, name)
}

// writeOfRs writes Rust's of, a trait of the action's, with NameParamsOf and
// NameReturnsOf. An action's reader is a function pointer, so WR is built
// from the reference through From rather than captured.
func writeOfRs(b *strings.Builder, name string, pf, rf []mirrorField) {
	fmt.Fprintf(b, "\n/// %sParamsOf is %sParams with its value a W.\npub struct %sParamsOf<W> {\n", name, name, name)
	for _, f := range pf {
		t := "Val<" + rsType(f.plain) + ">"
		if f.name == "value" {
			t = "Val<W>"
		}
		fmt.Fprintf(b, "    pub %s: %s,\n", rsName(f.name), t)
	}
	fmt.Fprintf(b, "}\n\nimpl<W> Default for %sParamsOf<W> {\n    fn default() -> Self {\n        %sParamsOf {", name, name)
	for i, f := range pf {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(b, " %s: Default::default()", rsName(f.name))
	}
	fmt.Fprintf(b, " }\n    }\n}\n\nimpl<W> IntoValue for %sParamsOf<W> {\n    fn into_value(self) -> Value {\n        fields(vec![", name)
	for i, f := range pf {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "(%q, self.%s.into_value())", f.name, rsName(f.name))
	}
	b.WriteString("])\n    }\n}\n")
	fmt.Fprintf(b, "\n/// %sReturnsOf reads what %s's of returns, its value as a WR.\npub struct %sReturnsOf<W, WR>(pub Ref<%sReturns>, std::marker::PhantomData<fn(Ref<W>) -> WR>);\n\nimpl<W, WR: From<Ref<W>>> %sReturnsOf<W, WR> {\n", name, name, name, name, name)
	for _, f := range rf {
		switch {
		case f.name == "value":
			fmt.Fprintf(b, "    pub fn %s(&self) -> WR {\n        WR::from(self.0.child(%q))\n    }\n", rsName(f.name), f.name)
		case f.mirror != "":
			fmt.Fprintf(b, "    pub fn %s(&self) -> %sRef {\n        %sRef(self.0.child(%q))\n    }\n", rsName(f.name), f.mirror, f.mirror, f.name)
		default:
			fmt.Fprintf(b, "    pub fn %s(&self) -> Ref<%s> {\n        self.0.child(%q)\n    }\n", rsName(f.name), rsType(f.plain), f.name)
		}
	}
	b.WriteString("}\n")
	fmt.Fprintf(b, "\n/// %sOf gives %s's of: the action taking and returning a W, read as a WR.\npub trait %sOf {\n"+
		"    fn of<W, WR: From<Ref<W>>>(&self, at: fn(Ref<W>) -> WR) -> Action<%sParamsOf<W>, %sReturns, %sReturnsOf<W, WR>>;\n}\n\n"+
		"impl %sOf for Action<%sParams, %sReturns, %sReturnsRef> {\n"+
		"    fn of<W, WR: From<Ref<W>>>(&self, _at: fn(Ref<W>) -> WR) -> Action<%sParamsOf<W>, %sReturns, %sReturnsOf<W, WR>> {\n"+
		"        Action::new(self.pkg, self.action, |r| %sReturnsOf(r, std::marker::PhantomData))\n    }\n}\n",
		name, name, name, name, name, name, name, name, name, name, name, name, name, name)
}

// callOf is the Kubernetes kind c's resource is, where c calls an action
// taking and returning a resource as its value and builds one of a kind the
// SDKs read typed: its call then goes through the action's Of.
func callOf(c gCall) string {
	if c.bare || c.t == nil || c.t.returns == nil || !resourceAction(c.t, c.t.returns) {
		return ""
	}
	for _, f := range c.params.fields {
		if f.kind == fPlain && f.key == "value" {
			if k, ok := f.val.(gKube); ok && typedKind(k.kind.kind) {
				return k.kind.kind
			}
		}
	}
	return ""
}

// readKind is a read of path inside out, a reader of the Kubernetes kind:
// typed as far as the kind's API types go, by key past them.
func (l lang) readKind(out, kind string, path []string) string {
	types, err := kubeModel()
	if err != nil {
		return l.tail(out, path, true)
	}
	t := kind
	for i, p := range path {
		var mf *mirrorField
		for j := range types[t] {
			if types[t][j].name == p {
				mf = &types[t][j]
			}
		}
		if mf == nil {
			return l.tail(out, path[i:], true)
		}
		out = l.field(out, p)
		if mf.mirror == "" {
			if i+1 < len(path) {
				return l.tail(out, path[i+1:], false)
			}
			return out
		}
		t = mf.mirror
	}
	if l.unwrap != nil {
		return l.unwrap(out)
	}
	return out
}

// boundOf is the kind c's resource is, for a bare call from its result or a
// call building it, recorded as read through.
func (l lang) boundOf(c gCall) string {
	of := c.of
	if !c.bare {
		of = callOf(c)
	}
	if of != "" && l.typed != nil {
		l.typed[of] = true
	}
	return of
}
