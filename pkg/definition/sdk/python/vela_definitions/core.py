"""What every typed Python definition shares.

A definition's logic runs per render, not here: the functions a definition
passes are called once, at publish, with typed references that record what
they read, and what they build is published for the engine to evaluate.
"""
from __future__ import annotations

import dataclasses
import json
import re
from typing import (Any, Callable, Dict, Generic, List, Mapping, Optional,
                    Sequence, Type, TypeVar, Union, cast)

T = TypeVar("T")
U = TypeVar("U")
T_co = TypeVar("T_co", covariant=True)
PT = TypeVar("PT")
RT = TypeVar("RT")
W = TypeVar("W")
R = TypeVar("R")
PC = TypeVar("PC")

_IDENT = re.compile(r"^[A-Za-z_$][A-Za-z0-9_$]*$")


def _selector(path: str, key: str) -> str:
    return f"{path}.{key}" if _IDENT.match(key) else f"{path}[{json.dumps(key)}]"


class Ref(Generic[T_co]):
    """A reference to a value of type T that the engine has at render time.

    Covariant, so a reference to a list of strings is a reference to a
    sequence of string values; the methods taking a T bind it through self."""

    __slots__ = ("_path", "_optional")
    _path: str
    _optional: bool

    def __init__(self, path: Union[str, "Ref[Any]"], optional: bool = False) -> None:
        if isinstance(path, Ref):
            self._path, self._optional = path._path, path._optional
        else:
            self._path, self._optional = path, optional

    def _child(self, name: str) -> str:
        return _selector(self._path, name)

    def cue(self) -> str:
        """The CUE the reference reads."""
        return self._path

    def default(self: Ref[U], d: Val[U]) -> Ref[U]:
        """The value, or d when it is unset."""
        return Ref(f"(*{self._path} | {_cue(d)})")

    def eq(self: Ref[U], other: Val[U]) -> Ref[bool]:
        return Ref(f"({self._path} == {_cue(other)})")

    def ne(self: Ref[U], other: Val[U]) -> Ref[bool]:
        return Ref(f"({self._path} != {_cue(other)})")

    def is_set(self) -> Ref[bool]:
        return Ref(f"({self._path} != _|_)")

    def gt(self: Ref[int], other: Val[int]) -> Ref[bool]:
        return Ref(f"({self._path} > {_cue(other)})")

    def ge(self: Ref[int], other: Val[int]) -> Ref[bool]:
        return Ref(f"({self._path} >= {_cue(other)})")

    def lt(self: Ref[int], other: Val[int]) -> Ref[bool]:
        return Ref(f"({self._path} < {_cue(other)})")

    def le(self: Ref[int], other: Val[int]) -> Ref[bool]:
        return Ref(f"({self._path} <= {_cue(other)})")

    def and_(self: Ref[bool], other: Val[bool]) -> Ref[bool]:
        return Ref(f"({self._path} && {_cue(other)})")

    def or_(self: Ref[bool], other: Val[bool]) -> Ref[bool]:
        return Ref(f"({self._path} || {_cue(other)})")

    def not_(self: Ref[bool]) -> Ref[bool]:
        return Ref(f"!({self._path})")


Val = Union[T, Ref[T]]
"""A value of type T in a definition: a literal, or a reference."""


def cue_of(source: str) -> Ref[Any]:
    """CUE source, unchecked: the escape hatch from typed references."""
    return Ref(source)


def as_any(v: Any) -> Any:
    """v placed where a value of another type goes, unchecked."""
    return v


def fmt(template: str, *args: Val[Any]) -> Ref[str]:
    """Interpolates values into a string at each {}."""
    def esc(s: str) -> str:
        return json.dumps(s, ensure_ascii=False)[1:-1]

    # {} is a value, {{ and }} a brace.
    held = template.replace("{{", "\x01").replace("}}", "\x02")
    parts = [p.replace("\x01", "{").replace("\x02", "}") for p in held.split("{}")]
    out = esc(parts[0])
    for i, part in enumerate(parts[1:]):
        if i < len(args):
            out += "\\(" + _cue(args[i]) + ")"
        out += esc(part)
    return Ref(f'"{out}"')


class _When:
    __slots__ = ("cond", "v")

    def __init__(self, cond: str, v: Any) -> None:
        self.cond, self.v = cond, v


def when(cond: Val[bool], v: T) -> T:
    """v, present only when cond holds."""
    return cast(T, _When(_cue(cond), v))


def _cue(v: Any) -> str:
    if isinstance(v, Ref):
        return v._path
    if isinstance(v, (list, tuple)):
        out = "[" + ", ".join(_cue(x) for x in v) + "]"
        # A list holding a document, such as a comprehension, is one.
        if "\x00" not in out:
            return out
    doc = _publish(v)
    if isinstance(doc, (dict, list)):
        # A document in an expression, which FromJSON writes as CUE.
        return "\x00" + json.dumps(doc, ensure_ascii=False) + "\x00"
    return json.dumps(doc, ensure_ascii=False)


def _condition(v: Any) -> Optional[str]:
    if isinstance(v, Ref) and v._optional:
        return f"{v._path} != _|_"
    if isinstance(v, _When):
        return v.cond
    return None


def _publish(v: Any) -> Any:
    """v as JSON values: references as {"$cue": ...}, and a field present only
    conditionally under a "$if <condition>" key."""
    if isinstance(v, Ref):
        return {"$cue": v._path}
    if isinstance(v, Action):
        # An action as a value, unified with what sets its params where call cannot build them.
        return {"$cue": v.action}
    if hasattr(v, "_document"):
        return _publish(v._document())
    if isinstance(v, _When):
        return _publish(v.v)
    if isinstance(v, TypeOf):
        return {"$cue": v.cue}
    if dataclasses.is_dataclass(v) and not isinstance(v, type):
        return _publish_fields({f.name.rstrip("_"): getattr(v, f.name) for f in dataclasses.fields(v)})
    if isinstance(v, Mapping):
        return _publish_fields(dict(v))
    if isinstance(v, (list, tuple)):
        return [_publish(x) for x in v]
    return v


def _publish_fields(fields: Dict[str, Any]) -> Dict[str, Any]:
    out: Dict[str, Any] = {}
    for key, x in fields.items():
        name = key._path if isinstance(key, Ref) else key
        if x is None:
            continue
        cond = _condition(x)
        if cond:
            group = out.setdefault("$if " + cond, {})
            group[name] = _publish(x)
        else:
            out[name] = _publish(x)
    return out


class TypeOf(Generic[T]):
    """A built-in type: its CUE, for a parameter of Python type T."""

    def __init__(self, cue: str) -> None:
        self.cue = cue


class P(Generic[T]):
    """A parameter of type T as declared; named by the class it is in."""

    def __init__(self, decl: Dict[str, Any], name: str = "") -> None:
        self.decl, self.name = decl, name

    def _with(self, **kw: Any) -> P[T]:
        return P({**self.decl, **kw}, self.name)

    def describe(self, description: str) -> P[T]:
        return self._with(description=description)

    def min(self: P[int], n: int) -> P[int]:
        return self._with(type={"$cue": f"{self.decl['type']['$cue']} & >={n}"})

    def max(self: P[int], n: int) -> P[int]:
        return self._with(type={"$cue": f"{self.decl['type']['$cue']} & <={n}"})

    def default(self, v: Val[T]) -> P[T]:
        """Present with v unless a user sets it."""
        return self._with(default=v)

    def short(self, short: str) -> P[T]:
        return self._with(short=short)

    def hidden(self) -> P[T]:
        return self._with(hidden=True)

    def immutable(self) -> P[T]:
        return self._with(immutable=True)

    def final(self) -> P[T]:
        return self._with(final=True)

    def removed(self, why: str) -> P[T]:
        """Not published, and setting it fails with why."""
        return self._with(removed=why)

    def optional(self) -> P[T]:
        """Absent until a user sets it."""
        return self._with(optional=True)

    @property
    def ref(self) -> Ref[T]:
        """Reads the parameter's value."""
        absent = self.decl.get("optional") or ("default" not in self.decl and not self.decl.get("required"))
        return Ref(_selector("params", self.name) + ".value", bool(absent))


def string() -> P[str]:
    return P({"type": {"$cue": "string"}})


def integer() -> P[int]:
    return P({"type": {"$cue": "int"}})


def number() -> P[float]:
    return P({"type": {"$cue": "number"}})


def cue_type(src: str) -> P[Any]:
    """A parameter of a CUE type the SDK has no Python type for."""
    return P({"type": {"$cue": src}})


def boolean() -> P[bool]:
    return P({"type": {"$cue": "bool"}})


def enum(*values: str) -> P[str]:
    return P({"type": {"$cue": " | ".join(json.dumps(v) for v in values)}})


def list_of(elem: P[T]) -> P[List[T]]:
    return P({"type": {"$cue": f"[...{elem.decl['type']['$cue']}]"}})


def of(t: TypeOf[T]) -> P[T]:
    """A parameter of a type KubeVela supplies, such as HTTPGetType."""
    return P({"type": {"$cue": t.cue}})


def bind(params: type) -> Dict[str, Any]:
    """Names each parameter of a class by its attribute, in declared order."""
    out: Dict[str, Any] = {}
    for name, p in vars(params).items():
        if isinstance(p, P):
            p.name = name
            if "default" not in p.decl and not p.decl.get("optional"):
                p.decl["required"] = True
            out[name] = dict(p.decl)
    return out


def _document(kind: str, name: str, spec: Dict[str, Any], imports: Sequence[str] = ()) -> str:
    return json.dumps({"kind": kind, "name": name, "imports": list(imports), "spec": spec})


def component(
    name: str,
    description: str,
    params: Type[PC],
    workload: Callable[[Type[PC], Any], W],
    at: Callable[[str], R],
    status: Optional[Callable[[R, Any], Any]] = None,
    context: Callable[[str], Any] = Ref,
) -> str:
    """The document of a component whose workload is a W, read by status
    through R (DeploymentRef for a Deployment)."""
    decl = bind(params)
    ctx = context("context")
    spec: Dict[str, Any] = {
        "description": description,
        "params": _publish(decl),
        "workload": {"resource": _publish(workload(params, ctx))},
    }
    if status is not None:
        spec["status"] = _publish(status(at("context.output"), ctx))
    return _document("component", name, spec)


class Action(Generic[PT, RT]):
    """An action of a provider package: what it takes, and the reference its
    result is read through."""

    def __init__(self, pkg: str, action: str, returns: Callable[[str], RT]) -> None:
        self.pkg, self.action, self.returns = pkg, action, returns


class Run:
    """A step's program: the tasks it runs, by name."""

    def __init__(self) -> None:
        self.tasks: Dict[str, Any] = {}
        self.imports: Dict[str, bool] = {}

    def task(self, name: str, action: Action[PT, RT], params: PT) -> RT:
        """Runs action as the task name, and is its result."""
        self.imports[action.pkg] = True
        self.tasks[name] = {"$and": [{"$cue": action.action}, {"$params": _publish(params)}]}
        return action.returns(name + ".$returns")


def step(
    name: str,
    description: str,
    params: Type[PC],
    run: Callable[[Type[PC], Any, Run], None],
    category: str = "",
    scope: str = "",
    context: Callable[[str], Any] = Ref,
) -> str:
    """The document of a workflow step."""
    decl = bind(params)
    r = Run()
    run(params, context("context"), r)
    spec: Dict[str, Any] = {"description": description, "params": _publish(decl), "run": r.tasks}
    if category:
        spec["category"] = category
    if scope:
        spec["scope"] = scope
    return _document("workflow-step", name, spec, sorted(r.imports))
