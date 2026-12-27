"""Definitions of any role, built as data: literals, dicts, lists, references
and CUE, with special keys for what a dict cannot say on its own."""
from __future__ import annotations

import json
import re
from typing import Any, Callable, Dict, Generic, Sequence, Tuple, TypeVar

from .core import Action, Attributed, Loop, Marked, P, Ref, Val, _Carried, _cue, _loop_var, _name_loop_vars, _origin, _publish, _When, _with_origin, attribute, marked

NULL: Ref[Any] = Ref("null")
"""CUE's null: a None is left out of a published dict."""


RT = TypeVar("RT")


class Dyn(Ref[Any]):
    """A reference to a value of a type the SDK does not know: any field of
    it reads further, by attribute or, for any name, by item."""

    __slots__ = ()

    def __getattr__(self, name: str) -> Dyn:
        if name.startswith("__"):
            raise AttributeError(name)
        return Dyn(self._child(name))

    def __getitem__(self, name: str) -> Dyn:
        return Dyn(self._child(name))


class Result(Dyn, Generic[RT]):
    """A field holding a call of an action, as Action.result names it: a key,
    and what the call returns."""

    __slots__ = ("_at",)

    def __init__(self, name: str, at: Callable[[str], RT]) -> None:
        super().__init__(name)
        self._at = at

    def returns(self) -> RT:
        """What the call returns."""
        return self._at(self._child("$returns"))


class _Params:
    """Parameters by name: p.image reads params.image.value."""

    def __getattr__(self, name: str) -> Dyn:
        if name.startswith("__"):
            raise AttributeError(name)
        return self[name]

    def __getitem__(self, name: str) -> Dyn:
        return Dyn(Dyn("params")._child(name) + ".value")


def param_refs() -> _Params:
    return _Params()


def context() -> Dyn:
    return Dyn("context")


def cue(src: str) -> Dyn:
    """CUE written as is."""
    return Dyn(src)


def eq(a: Val[Any], b: Val[Any]) -> Ref[bool]:
    return Ref(f"({_cue(a)} == {_cue(b)})")


def ne(a: Val[Any], b: Val[Any]) -> Ref[bool]:
    return Ref(f"({_cue(a)} != {_cue(b)})")


def not_(a: Val[Any]) -> Ref[bool]:
    return Ref(f"!({_cue(a)})")


def and_(a: Val[Any], b: Val[Any]) -> Ref[bool]:
    return Ref(f"({_cue(a)} && {_cue(b)})")


def or_(a: Val[Any], b: Val[Any]) -> Ref[bool]:
    return Ref(f"({_cue(a)} || {_cue(b)})")


def gt(a: Any, b: Any) -> Ref[bool]:
    """Whether a is more than b."""
    return Ref(f"({_cue(a)} > {_cue(b)})")


def ge(a: Any, b: Any) -> Ref[bool]:
    """Whether a is no less than b."""
    return Ref(f"({_cue(a)} >= {_cue(b)})")


def lt(a: Any, b: Any) -> Ref[bool]:
    """Whether a is less than b."""
    return Ref(f"({_cue(a)} < {_cue(b)})")


def le(a: Any, b: Any) -> Ref[bool]:
    """Whether a is no more than b."""
    return Ref(f"({_cue(a)} <= {_cue(b)})")


def matches(s: Any, regexp: Any) -> Ref[bool]:
    """Whether the string s matches the regular expression."""
    return Ref(f"({_cue(s)} =~ {_cue(regexp)})")


def not_matches(s: Any, regexp: Any) -> Ref[bool]:
    """Whether the string s does not match the regular expression."""
    return Ref(f"({_cue(s)} !~ {_cue(regexp)})")


def satisfies(v: Any, t: "SchemaType") -> Ref[bool]:
    """Whether v is a value of the type t; is_ is the same."""
    return Ref(f"(({_cue(v)} & {_cue(t)}) != _|_)")


is_ = satisfies


def unifies(a: Any, b: Any) -> Ref[bool]:
    """Whether a and b are values that agree: CUE's (a & b) != _|_."""
    return Ref(f"(({_cue(a)} & {_cue(b)}) != _|_)")


def add(a: Any, b: Any) -> Dyn:
    """a plus b; also two strings or two lists joined."""
    return Dyn(f"({_cue(a)} + {_cue(b)})")


def sub(a: Any, b: Any) -> Dyn:
    """a minus b."""
    return Dyn(f"({_cue(a)} - {_cue(b)})")


def mul(a: Any, b: Any) -> Dyn:
    """a times b."""
    return Dyn(f"({_cue(a)} * {_cue(b)})")


def div(a: Any, b: Any) -> Dyn:
    """a divided by b."""
    return Dyn(f"({_cue(a)} / {_cue(b)})")


def int_div(a: Any, b: Any) -> Dyn:
    """a div b: integer division, rounding towards negative infinity."""
    return Dyn(f"({_cue(a)} div {_cue(b)})")


def int_mod(a: Any, b: Any) -> Dyn:
    """a mod b: the remainder of int_div."""
    return Dyn(f"({_cue(a)} mod {_cue(b)})")


def int_quo(a: Any, b: Any) -> Dyn:
    """a quo b: integer division, rounding towards zero."""
    return Dyn(f"({_cue(a)} quo {_cue(b)})")


def int_rem(a: Any, b: Any) -> Dyn:
    """a rem b: the remainder of int_quo."""
    return Dyn(f"({_cue(a)} rem {_cue(b)})")


def slice_(x: Any, start: Any, end: Any) -> Dyn:
    """The elements of a list from index start up to end."""
    return Dyn(f"{_cue(x)}[{_cue(start)}:{_cue(end)}]")


def slice_from(x: Any, start: Any) -> Dyn:
    """The elements of a list from index start to its end."""
    return Dyn(f"{_cue(x)}[{_cue(start)}:]")


def slice_to(x: Any, end: Any) -> Dyn:
    """The elements of a list from its beginning up to end."""
    return Dyn(f"{_cue(x)}[:{_cue(end)}]")


def bottom() -> Dyn:
    """CUE's error value: a field holding it fails the definition."""
    return Dyn("_|_")


_BYTES_ESCAPES = str.maketrans({"\\": "\\\\", "'": "\\'", "\n": "\\n", "\t": "\\t", "\r": "\\r"})


def bytes_(s: str) -> Dyn:
    """s as bytes, rather than a string."""
    return Dyn("'" + s.translate(_BYTES_ESCAPES) + "'")


def neg(a: Any) -> Dyn:
    """-a."""
    return Dyn(f"-{_cue(a)}")


def len_(x: Any) -> Dyn:
    """The length of a string, list or object."""
    return Dyn(f"len({_cue(x)})")


def fail(message: Any) -> Dyn:
    """A value that fails with message, CUE's error(message)."""
    return Dyn(f"error({_cue(message)})")


def at(x: Any, i: Any) -> Dyn:
    """The element i of a list, or the field i of an object."""
    return Dyn(f"{_cue(x)}[{_cue(i)}]")


def field(v: Any, *path: str) -> Dyn:
    """The field at path of v, a value that is not a reference, such as an
    element: field(at(lbs, 0), "ip")."""
    out = _cue(v)
    for p in path:
        out += "." + p if re.fullmatch(r"[#_$A-Za-z][$_A-Za-z0-9]*", p) else f"[{json.dumps(p, ensure_ascii=False)}]"
    return Dyn(out)


def first_of(*values: Any) -> Dyn:
    """The first of values present: only_if(c, v) is present only when c
    holds."""
    return Dyn(f"{_cue(list(values))}[0]")


def std_call(fn: str, *args: Any) -> Dyn:
    """The standard library function fn called with args."""
    return Dyn(f"{fn}({', '.join(_cue(a) for a in args)})")


def If(cond: Val[Any]) -> str:  # noqa: N802
    """The key of fields present when cond holds."""
    return "$if " + _cue(cond)


def list_for(src: Any, fn: Callable[[Dyn], Any]) -> Loop:
    """The list of what fn gives for each element v of src."""
    v = _loop_var("v")
    return Loop(False, f"for {v._path} in {_cue(src)}", fn(v))


def list_for_kv(src: Any, fn: Callable[[Dyn, Dyn], Any]) -> Loop:
    """The list of what fn gives for each index or key k and element v of
    src."""
    k, v = _loop_var("k"), _loop_var("v")
    return Loop(False, f"for {k._path}, {v._path} in {_cue(src)}", fn(k, v))


def obj_for(src: Any, fn: Callable[[Dyn], Any]) -> Loop:
    """The object of the fields fn gives for each element v of src."""
    v = _loop_var("v")
    return Loop(True, f"for {v._path} in {_cue(src)}", fn(v))


def obj_for_kv(src: Any, fn: Callable[[Dyn, Dyn], Any]) -> Loop:
    """The object of the fields fn gives for each key or index k and element
    v of src."""
    k, v = _loop_var("k"), _loop_var("v")
    return Loop(True, f"for {k._path}, {v._path} in {_cue(src)}", fn(k, v))


def only_if(cond: Any, v: Any) -> Any:
    """v, present only when cond holds: an element of a list or a loop's, or
    a field's value."""
    return _When(_cue(cond), v)


def let_in(x: Any, fn: Callable[[Dyn], Any]) -> Any:
    """What fn gives for x, a value fn reads as often as it likes. From a
    loop's callback, it is worked out once each time round."""
    n = _loop_var("x")
    return _Carried(f"let {n._path} = {_cue(x)}", fn(n))


def then_for(src: Any, fn: Callable[[Dyn], Any]) -> Any:
    """From a loop's callback, loops again within the same loop: what fn
    gives joins the enclosing list or object directly."""
    v = _loop_var("v")
    return _Carried(f"for {v._path} in {_cue(src)}", fn(v))


def then_for_kv(src: Any, fn: Callable[[Dyn, Dyn], Any]) -> Any:
    """then_for with each key or index k as well."""
    k, v = _loop_var("k"), _loop_var("v")
    return _Carried(f"for {k._path}, {v._path} in {_cue(src)}", fn(k, v))


def key(v: Any) -> str:
    """The key of the field named by v, such as a variable's value."""
    return "$key " + _cue(v)


_embeds = [0]


def spread(v: Any) -> Dict[str, Any]:
    """Adds v's fields to the dict it is spread into, **spread(v): the dict
    is v, with its other fields added."""
    return {_embed(): v}


def _embed() -> str:
    """A spread's key, unique so two spreads never clash."""
    _embeds[0] += 1
    return f"$embed {_embeds[0]}"


def Let(name: str) -> str:  # noqa: N802
    """The key of a let the dict's fields read."""
    return "$let " + name


def all_of(*values: Any) -> Dict[str, Any]:
    """The values unified."""
    return {"$and": list(values)}


def raw_param(src: str) -> Ref[Any]:
    """A parameter declared in CUE as is."""
    return Ref(src)


def param_of(t: Any) -> P[Any]:
    """A parameter of the type t: a type, a def_ or an object of types."""
    return P({"type": t})


def decl(params: Dict[str, Any]) -> Dict[str, Any]:
    """Declares parameters: each a P, or a parameter declared whole, such
    as a def_."""
    out: Dict[str, Any] = {}
    for name, p in params.items():
        if isinstance(p, P):
            d = dict(p.decl)
            if "default" not in d and not d.get("optional"):
                d["required"] = True
            out[name] = _with_origin(d, p.at)
        else:
            out[name] = p
    return out


def define(kind: str, name: str, spec: Any, imports: Sequence[str] = (), helpers: Any = "") -> str:
    """The document of a definition of any role: helpers are the types and
    values the spec uses that are not part of it, such as #definitions, built
    like the spec or written as CUE."""
    return _name_loop_vars(json.dumps(_with_origin({"kind": kind, "name": name, "imports": list(imports), "helpers": helpers if isinstance(helpers, str) else _publish(helpers), "spec": _publish(spec)}, _origin())))


def publish_role(kind: str, name: str, imports: Sequence[str], helpers: Any, with_: Sequence[Any], more: Any,
                 fields: Sequence[Tuple[str, Any]]) -> str:
    """The document of a definition of kind: its spec is the fields set and
    then more, unified with with_."""
    spec: Dict[str, Any] = {k: v for k, v in fields if v is not None}
    spec.update(more or {})
    return define(kind, name, all_of(*with_, spec) if with_ else spec, imports, helpers)


def call(action: Action[Any, Any], params: Any) -> Dict[str, Any]:
    """A package function called with params: list its package in imports."""
    return _with_origin({"$and": [{"$cue": action.action}, {"$params": _publish(params)}]}, _origin())


class SchemaType:
    """A type where a schema names one, such as a helper's field or a
    parameter's type. A type is built from the types here, schemas the
    definition declares (def_) and objects of types."""

    __slots__ = ("_doc",)

    def with_(self, *values: Any) -> Dict[str, Any]:
        """The type holding values too."""
        return {"$and": [self, *values]}

    def __init__(self, doc: Any) -> None:
        self._doc = doc

    def keys(self, k: Any) -> "SchemaType":
        """The type, a map_type or map_type_of, with its field names of type k."""
        d = self._doc if isinstance(self._doc, dict) else {}
        if len(d) == 1:
            (key, val), = d.items()
            if key == "$mapOf":
                return SchemaType({"$keys": [k, val]})
            if key.startswith("$keys") and isinstance(val, list) and len(val) == 2:
                return SchemaType({key: [k, val[1]]})
        raise TypeError("keys is for a map_type or map_type_of")

    def _document(self) -> Any:
        return self._doc

    def default(self, d: Any) -> SchemaType:
        """The type, taking d when nothing else is given."""
        return SchemaType({"$default": [d, self]})

    def matches(self, regexp: str) -> SchemaType:
        """A string matching the regular expression."""
        return self._constrain("=~", regexp)

    def not_matches(self, regexp: str) -> SchemaType:
        """A string not matching the regular expression."""
        return self._constrain("!~", regexp)

    def min(self, n: float) -> SchemaType:
        """A number no less than n."""
        return self._constrain(">=", n)

    def max(self, n: float) -> SchemaType:
        """A number no more than n."""
        return self._constrain("<=", n)

    def above(self, n: float) -> SchemaType:
        """A number more than n."""
        return self._constrain(">", n)

    def below(self, n: float) -> SchemaType:
        """A number less than n."""
        return self._constrain("<", n)

    def not_equal(self, v: Any) -> SchemaType:
        """Any value of the type but v."""
        return self._constrain("!=", v)

    def _constrain(self, op: str, v: Any) -> SchemaType:
        return SchemaType({"$and": [self, {"$cue": op + _cue(v)}]})


def package_schema(pkg: str, d: str) -> SchemaType:
    """The definition of the package at pkg that is not an action, written as
    CUE refers to it (k8s.#Service): a type, or a value unified with
    others."""
    return SchemaType({"$cue": d})


string_type = SchemaType({"$cue": "string"})
int_type = SchemaType({"$cue": "int"})
bool_type = SchemaType({"$cue": "bool"})
number_type = SchemaType({"$cue": "number"})
any_type = SchemaType({"$cue": "_"})
"""Any value."""
object_type = SchemaType({"$cue": "{...}"})
# int8_type to rune_type are CUE's numbers of a size or kind: int64, uint8,
# float32 and the rest.
int8_type = SchemaType({"$cue": "int8"})
int16_type = SchemaType({"$cue": "int16"})
int32_type = SchemaType({"$cue": "int32"})
int64_type = SchemaType({"$cue": "int64"})
int128_type = SchemaType({"$cue": "int128"})
uint_type = SchemaType({"$cue": "uint"})
uint8_type = SchemaType({"$cue": "uint8"})
uint16_type = SchemaType({"$cue": "uint16"})
uint32_type = SchemaType({"$cue": "uint32"})
uint64_type = SchemaType({"$cue": "uint64"})
uint128_type = SchemaType({"$cue": "uint128"})
float_type = SchemaType({"$cue": "float"})
float32_type = SchemaType({"$cue": "float32"})
float64_type = SchemaType({"$cue": "float64"})
rune_type = SchemaType({"$cue": "rune"})
"""Any object."""


def list_type(elem: Any) -> SchemaType:
    """A list of elem: a type, a def_ or an object of types."""
    return SchemaType({"$listOf": elem})


def map_type(elem: Any) -> SchemaType:
    """An object of elem by name."""
    return SchemaType({"$mapOf": elem})


def map_type_of(fn: Callable[[Dyn], Any]) -> SchemaType:
    """An object of what fn gives for each field, from the field's name: the
    value may read its own key."""
    k = _loop_var("k")
    return SchemaType({f"$keys {k._path}": [string_type, fn(k)]})


def one_of(*types: Any) -> SchemaType:
    """Any of types: types, def_s or values."""
    return SchemaType({"$oneOf": list(types)})


def closed(o: Any) -> SchemaType:
    """The object type o with no fields but its own."""
    return SchemaType({"$closed": o})


rest: Dict[str, Any] = {"$rest": True}
"""A list's last element: any more elements after the others."""


def open_(o: Any) -> SchemaType:
    """The object o allowing any other field."""
    return SchemaType({"$open": o})


def enum_type(*values: str) -> SchemaType:
    """One of values."""
    return SchemaType({"$cue": " | ".join(json.dumps(v) for v in values)})


# The definition package's schemas: a role, a parameter, a role's parameters
# and a status.
component_schema = Dyn("definition.#Component")
trait_schema = Dyn("definition.#Trait")
policy_schema = Dyn("definition.#Policy")
workflow_step_schema = Dyn("definition.#WorkflowStep")
source_schema = Dyn("definition.#Source")
parameter_schema = Dyn("definition.#Parameter")
params_schema = Dyn("definition.#Params")
status_schema = Dyn("definition.#Status")


def or_else(v: Any, d: Any) -> Dyn:
    """v when it is set, otherwise d."""
    src = _cue(v)
    return Dyn(f"[if {src} != _|_ {{{src}}}, {_cue(d)}][0]")


def local(name: str) -> Dyn:
    """Reads the let or for variable, or the field, name."""
    return Dyn(name)


def def_(name: str) -> Dyn:
    """The definition name: a schema a definition declares for its own use,
    no part of what it renders. A key as well as a value."""
    return Dyn("#" + name)


def hidden(name: str) -> Dyn:
    """The hidden field name: a value a definition keeps for its own use, no
    part of what it renders. A key as well as a value."""
    return Dyn("_" + name)


def kube_object(api_version: str, kind: str, o: Dict[str, Any]) -> Dict[str, Any]:
    """o with apiVersion and kind first."""
    return {"apiVersion": api_version, "kind": kind, **o}


# The label keys KubeVela sets on what it applies.
LABEL_APP_NAME = "app.oam.dev/name"
LABEL_APP_COMPONENT = "app.oam.dev/component"
LABEL_APP_COMPONENT_REVISION = "app.oam.dev/revision"
LABEL_APP_NAMESPACE = "app.oam.dev/namespace"


def optional(name: str) -> str:
    """The field name, marked optional."""
    return name + "?"


def required(name: str) -> str:
    """The field name, marked required."""
    return name + "!"


