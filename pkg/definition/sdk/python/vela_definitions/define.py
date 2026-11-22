"""Definitions of any role, built as data: literals, dicts, lists, references
and CUE, with special keys for what a dict cannot say on its own."""
from __future__ import annotations

import json
from typing import Any, Dict, Sequence, Tuple

from .core import Action, P, Ref, Val, _cue, _publish

NULL: Ref[Any] = Ref("null")
"""CUE's null: a None is left out of a published dict."""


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


def If(cond: Val[Any]) -> str:  # noqa: N802
    """The key of fields present when cond holds."""
    return "$if " + _cue(cond)


def For(names: str, src: Val[Any]) -> str:  # noqa: N802
    """The key of fields for each value of src: For("k, v", src)."""
    return f"$for {names} in {_cue(src)}"


def Clause(text: str) -> str:  # noqa: N802
    """The key of fields under clauses written as CUE: "for v in x if v.on"."""
    return "$" + text


def Let(name: str) -> str:  # noqa: N802
    """The key of a let the dict's fields read."""
    return "$let " + name


def Doc(field: str) -> str:  # noqa: N802
    """The key of a field's doc comment, such as +patchKey=name."""
    return "$doc " + field


def each(key: str, value: Any) -> Dict[str, Any]:
    """The element of a list for each value a clause key gives."""
    return {"$list " + key[1:]: value}


def all_of(*values: Any) -> Dict[str, Any]:
    """The values unified."""
    return {"$and": list(values)}


def raw_param(src: str) -> Ref[Any]:
    """A parameter declared in CUE as is."""
    return Ref(src)


def decl(params: Dict[str, Any]) -> Dict[str, Any]:
    """Declares parameters: each a P, or a raw_param."""
    out: Dict[str, Any] = {}
    for name, p in params.items():
        if isinstance(p, P):
            d = dict(p.decl)
            if "default" not in d and not d.get("optional"):
                d["required"] = True
            out[name] = d
        else:
            out[name] = p
    return out


def define(kind: str, name: str, spec: Any, imports: Sequence[str] = (), helpers: Any = "") -> str:
    """The document of a definition of any role: helpers are the types and
    values the spec uses that are not part of it, such as #definitions, built
    like the spec or written as CUE."""
    return json.dumps({"kind": kind, "name": name, "imports": list(imports), "helpers": helpers if isinstance(helpers, str) else _publish(helpers), "spec": _publish(spec)})


def publish_role(kind: str, name: str, imports: Sequence[str], helpers: Any, with_: Sequence[Any], more: Any,
                 fields: Sequence[Tuple[str, Any]]) -> str:
    """The document of a definition of kind: its spec is the fields set and
    then more, unified with with_."""
    spec: Dict[str, Any] = {k: v for k, v in fields if v is not None}
    spec.update(more or {})
    return define(kind, name, all_of(*with_, spec) if with_ else spec, imports, helpers)


def call(action: Action[Any, Any], params: Any) -> Dict[str, Any]:
    """A package function called with params: list its package in imports."""
    return {"$and": [{"$cue": action.action}, {"$params": _publish(params)}]}


class SchemaType(Ref[Any]):
    """A CUE type where a schema names one, such as a helper's field."""

    __slots__ = ()

    def default(self, d: Any) -> SchemaType:
        """The type, taking d when nothing else is given."""
        return SchemaType(f"*{_cue(d)} | {self._path}")


string_type = SchemaType("string")
int_type = SchemaType("int")
bool_type = SchemaType("bool")
number_type = SchemaType("number")


def list_type(elem: SchemaType) -> SchemaType:
    """A list of elem."""
    return SchemaType(f"[...{elem._path}]")


def enum_type(*values: str) -> SchemaType:
    """One of values."""
    return SchemaType(" | ".join(json.dumps(v) for v in values))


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


def usage(text: str) -> str:
    """A field's usage marker, the value of its Doc key."""
    return "+usage=" + text


def patch_key(key: str) -> str:
    """A field's patch key marker."""
    return "+patchKey=" + key


def patch_strategy(s: str) -> str:
    """A field's patch strategy marker."""
    return "+patchStrategy=" + s


def sensitive() -> str:
    """A field's sensitive marker."""
    return "+sensitive"


def markers(*ms: str) -> str:
    """Several markers for one field."""
    return "\n".join(ms)
