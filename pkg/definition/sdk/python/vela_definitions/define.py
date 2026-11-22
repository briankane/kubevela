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
