"""What every typed Python definition shares.

A definition's logic runs per render, not here: the functions a definition
passes are called once, at publish, with typed references that record what
they read, and what they build is published for the engine to evaluate.
"""
from __future__ import annotations

import dataclasses
import json
import os
import re
import sys
from typing import (TYPE_CHECKING, Any, Callable, Dict, Generic, List, Mapping, Optional,
                    Sequence, Type, TypeVar, Union, cast)

if TYPE_CHECKING:
    from .define import Dyn, Result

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


ORIGINS_ENV = "VELA_ORIGINS"
"""Turns origins on: each parameter, read, call and definition carries
"$at", where the author's code made it, so a refusal names the line. Off, a
document is the same from every language."""

_SDK_DIR = os.path.dirname(os.path.abspath(__file__))


def _origin() -> Optional[str]:
    """The first frame outside the SDK, as file:line relative to the working
    directory, when origins are on."""
    if not os.environ.get(ORIGINS_ENV):
        return None
    f = sys._getframe(1)
    while f is not None and os.path.dirname(os.path.abspath(f.f_code.co_filename)) == _SDK_DIR:
        f = f.f_back
    if f is None:
        return None
    file = os.path.abspath(f.f_code.co_filename)
    rel = os.path.relpath(file)
    return f"{file if rel.startswith('..') else rel}:{f.f_lineno}"


def _with_origin(o: Dict[str, Any], at: Optional[str]) -> Dict[str, Any]:
    """o with "$at" set to at, unless there is none."""
    return {**o, "$at": at} if at else o


class Ref(Generic[T_co]):
    """A reference to a value of type T that the engine has at render time.

    Covariant, so a reference to a list of strings is a reference to a
    sequence of string values; the methods taking a T bind it through self."""

    __slots__ = ("_path", "_optional", "_made_at")
    _path: str
    _optional: bool
    # Where the author's code made it, when origins are on.
    _made_at: Optional[str]

    def __init__(self, path: Union[str, "Ref[Any]"], optional: bool = False) -> None:
        if isinstance(path, Ref):
            self._path, self._optional, self._made_at = path._path, path._optional, path._made_at
        else:
            self._path, self._optional, self._made_at = path, optional, _origin()

    def _child(self, name: str) -> str:
        return _selector(self._path, name)

    def get(self, *keys: str) -> "Dyn":
        """Reads the field at keys inside the value, of a type the SDK does
        not know: get("status", "readyReplicas")."""
        from .define import Dyn

        path = self._path
        for k in keys:
            path = _selector(path, k)
        return Dyn(path)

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

    def with_(self, *values: Any) -> Dict[str, Any]:
        """This value holding values too: a schema with values filled in."""
        return {"$and": [self, *values]}

    def is_unset(self) -> Ref[bool]:
        """Whether the value is not set."""
        return Ref(f"({self._path} == _|_)")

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

# IntOrString is a value Kubernetes takes as a number or a string, such as a
# port or a percentage.
IntOrString = Union[int, str]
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


class Loop:
    """A list or an object built from a callback run once for each element
    of a value: list_for, list_for_kv, obj_for or obj_for_kv. A callback
    returning only_if(c, x) adds x only where c holds; let_in and then_for
    carry on the same loop."""

    __slots__ = ("obj", "clauses", "body")

    def __init__(self, obj: bool, clause: str, body: Any) -> None:
        self.obj, self.clauses = obj, [clause]
        while True:
            if isinstance(body, _When):
                self.clauses.append("if " + body.cond)
                body = body.v
            elif isinstance(body, _Carried):
                self.clauses.append(body.clause)
                body = body.body
            else:
                break
        self.body = body


class _Carried:
    """A clause carrying on a loop: a let, or a further for."""

    __slots__ = ("clause", "body")

    def __init__(self, clause: str, body: Any) -> None:
        self.clause, self.body = clause, body


_loop_vars = [0]


def _loop_var(kind: str) -> Any:
    """A variable of a loop, named once the document is whole, as
    _name_loop_vars names it."""
    _loop_vars[0] += 1
    from .define import Dyn
    return Dyn(f"~~{kind}{_loop_vars[0]}~~")


def _name_loop_vars(doc: str) -> str:
    """Names each loop variable in doc by its kind and the order it first
    appears in: v1, v2, k1."""
    names: Dict[str, str] = {}
    count: Dict[str, int] = {}

    def name(m: re.Match[str]) -> str:
        if m.group(0) not in names:
            count[m.group(1)] = count.get(m.group(1), 0) + 1
            names[m.group(0)] = m.group(1) + str(count[m.group(1)])
        return names[m.group(0)]
    return re.sub(r"~~([kvx])([0-9]+)~~", name, doc)


def _list_element(x: Any) -> Any:
    """x as a list's element: a loop or a conditional value is a
    comprehension, anything else itself."""
    if isinstance(x, Loop) and not x.obj:
        return {"$list " + " ".join(x.clauses): x.body}
    if isinstance(x, _When):
        inner = _list_element(x.v)
        if inner is not x.v:
            (k, body), = inner.items()
            return {f"$list if {x.cond} {k[len('$list '):]}": body}
        return {f"$list if {x.cond}": x.v}
    if isinstance(x, _Carried):
        return _list_element(Loop(False, x.clause, x.body))
    return x


def when(cond: Val[bool], v: T) -> T:
    """v, present only when cond holds."""
    return cast(T, _When(_cue(cond), v))


def _cue(v: Any) -> str:
    if isinstance(v, Ref):
        return v._path
    if isinstance(v, (list, tuple)):
        # A list holding a loop or a conditional element is a document.
        loops = any(isinstance(x, (Loop, _When)) for x in v)
        out = "\x00" if loops else "[" + ", ".join(_cue(x) for x in v) + "]"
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
        return _with_origin({"$cue": v._path}, v._made_at)
    if isinstance(v, Action):
        # An action as a value, unified with what sets its params where call cannot build them.
        return {"$cue": v.action}
    if hasattr(v, "_document"):
        return _publish(v._document())
    if isinstance(v, Loop):
        if v.obj:
            return {"$" + " ".join(v.clauses): _publish(v.body)}
        return [_publish(_list_element(v))]
    if isinstance(v, _Carried):
        return _publish(Loop(False, v.clause, v.body))
    if isinstance(v, _When):
        return _publish(v.v)
    if isinstance(v, TypeOf):
        return {"$cue": v.cue}
    if dataclasses.is_dataclass(v) and not isinstance(v, type):
        return _publish_fields({f.name.rstrip("_"): getattr(v, f.name) for f in dataclasses.fields(v)})
    if isinstance(v, Mapping):
        return _publish_fields(dict(v))
    if isinstance(v, (list, tuple)):
        return [_publish(_list_element(x)) for x in v]
    return v


class Attributed:
    """A field's value with a CUE attribute on the field, as attribute and the
    helpers generated from attributes.cue build it."""

    __slots__ = ("text", "value")

    def __init__(self, text: str, value: Any) -> None:
        self.text, self.value = text, value


def attribute(text: str, v: Any) -> Attributed:
    """v with the attribute text, as CUE writes it after the @:
    attribute("go(Name)", v) is a field `v @go(Name)`."""
    return Attributed("@" + text, v)


def _attr_text(name: str, *args: str) -> str:
    """The attribute name with args, those that are empty left out."""
    return name + "(" + ", ".join(a for a in args if a != "") + ")"


def _attr_string(s: str) -> str:
    """s as an attribute's arg: as is where it is one word, quoted otherwise."""
    import json
    import re
    return s if s == "" or re.fullmatch(r"[A-Za-z0-9_.:/-]+", s) else json.dumps(s)


def _attr_key(key: str, s: str) -> str:
    """key=s as an attribute's arg, or nothing where s is empty."""
    return "" if s == "" else key + "=" + _attr_string(s)


class Marked:
    """A field's value with the field's markers and comments, as marked
    builds it."""

    __slots__ = ("value", "lines")

    def __init__(self, value: Any, lines: Sequence[str] = ()) -> None:
        self.value, self.lines = value, list(lines)

    def _line(self, line: str) -> Marked:
        return Marked(self.value, [*self.lines, line])

    def usage(self, text: str) -> Marked:
        """Adds the field's usage marker."""
        return self._line("+usage=" + text)

    def patch_key(self, key: str) -> Marked:
        """Adds the field's patch key marker."""
        return self._line("+patchKey=" + key)

    def patch_strategy(self, s: str) -> Marked:
        """Adds the field's patch strategy marker."""
        return self._line("+patchStrategy=" + s)

    def sensitive(self) -> Marked:
        """Adds the field's sensitive marker."""
        return self._line("+sensitive")

    def comment(self, text: str) -> Marked:
        """Adds text to the field's doc comment."""
        return self._line(text)


def marked(v: Any) -> Marked:
    """v as a field's value, with the field's markers added by Marked's
    methods: marked(env).patch_key("name")."""
    return Marked(v)


def _publish_fields(fields: Dict[str, Any]) -> Dict[str, Any]:
    out: Dict[str, Any] = {}
    for key, x in fields.items():
        name = key._path if isinstance(key, Ref) else key
        if x is None:
            continue
        attrs = []
        while isinstance(x, (Marked, Attributed)):
            if isinstance(x, Marked):
                out["$doc " + name] = "\n".join(x.lines)
            else:
                attrs.append(x.text)
            x = x.value
        if attrs:
            out["$attr " + name] = " ".join(attrs)
        cond = _condition(x)
        if cond:
            group = out.setdefault("$if " + cond, {})
            group[name] = _publish(x)
        elif name in _VALUE_LISTS and isinstance(x, (list, tuple)):
            out[name] = [_publish(v) for v in x]
        else:
            out[name] = _publish(x)
    return out


# The keys whose list holds an operator's operands: values, not a list's elements.
_VALUE_LISTS = {"$and", "$oneOf", "$default"}


class TypeOf(Generic[T]):
    """A built-in type: its CUE, for a parameter of Python type T."""

    def __init__(self, cue: str) -> None:
        self.cue = cue


class P(Generic[T]):
    """A parameter of type T as declared; named by the class it is in."""

    def __init__(self, decl: Dict[str, Any], name: str = "", at: Optional[str] = None) -> None:
        self.decl, self.name = decl, name
        # Where the author's code declared it, when origins are on.
        self.at = at if at is not None else _origin()

    def _with(self, **kw: Any) -> P[T]:
        return P({**self.decl, **kw}, self.name, self.at)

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

    def ui(self, *hints: str) -> P[T]:
        """Adds form hints, each as written after +ui:."""
        return self._with(ui=[*self.decl.get("ui", []), *hints])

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
    return _name_loop_vars(json.dumps({"kind": kind, "name": name, "imports": list(imports), "spec": spec}))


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

    def result(self, name: str) -> "Result[RT]":
        """The field name holding a call of the action: the field's key, and
        what the call returns, read through returns()."""
        from .define import Result

        return Result(name, self.returns)

    def hidden(self, name: str) -> "Result[RT]":
        """result for a hidden field, one the definition's output leaves out."""
        return self.result("_" + name)

    def call_with(self, params: Any) -> Dict[str, Any]:
        """The action called with params given as an object, where they hold
        what its params type cannot, such as a field present only when a
        condition holds."""
        return {"$and": [self, {"$params": params}]}

    def with_(self, *values: Any) -> Dict[str, Any]:
        """The action holding values too, for an action that takes its params
        as its own fields."""
        return {"$and": [self, *values]}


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
    idempotent: bool = False,
) -> str:
    """The document of a workflow step; idempotent says it is safe to run again, which an Operation reads."""
    decl = bind(params)
    r = Run()
    run(params, context("context"), r)
    spec: Dict[str, Any] = {"description": description, "params": _publish(decl), "run": r.tasks}
    if category:
        spec["category"] = category
    if scope:
        spec["scope"] = scope
    if idempotent:
        spec["idempotent"] = True
    return _document("workflow-step", name, spec, sorted(r.imports))
