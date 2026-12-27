// Typed definitions. A definition's logic runs per render, not here: the
// functions a definition passes are called once, at publish, with typed
// references that record what they read, and what they build is published
// as CUE for the engine to evaluate.
import { ComponentContext, Cue, Dyn, Expr, Params, Parameter, Unified, WorkflowstepTemplateContext } from "./types";

const REF = Symbol("ref");
const OPTIONAL = Symbol("optional");
const WHEN = Symbol("when");
const PROVIDER = Symbol("provider");
const ORIGIN = Symbol("origin");

/** ORIGINS_ENV turns origins on: each parameter, read, call and definition
 * carries "$at", where the author's code made it, so a refusal names the
 * line. Off, a document is the same from every language. Lines are the
 * TypeScript source's under node --enable-source-maps. */
export const ORIGINS_ENV = "VELA_ORIGINS";

/** origin is the first frame outside the SDK, as file:line relative to the
 * working directory, when origins are on. */
function origin(): string | undefined {
  const proc = (globalThis as any).process;
  if (!proc?.env?.[ORIGINS_ENV]) return undefined;
  const frames = (new Error().stack ?? "").split("\n").slice(1)
    .map((l) => /\(?([^\s()]+):(\d+):\d+\)?$/.exec(l.trim()))
    .filter((m): m is RegExpExecArray => m !== null);
  const dir = (f: string) => f.slice(0, f.lastIndexOf("/"));
  const sdk = frames.length ? dir(frames[0][1]) : "";
  const at = frames.find((m) => dir(m[1]) !== sdk);
  if (!at) return undefined;
  let file = at[1].replace(/^file:\/\//, "");
  const cwd: string = proc.cwd() + "/";
  if (file.startsWith(cwd)) file = file.slice(cwd.length);
  return `${file}:${at[2]}`;
}

/** withOrigin is o with "$at" set to at, unless there is none. */
function withOrigin<O extends object>(o: O, at: string | undefined): O {
  return at ? { ...o, $at: at } : o;
}

type Inner<T> = T extends Cue<infer U> ? U : T;
// A read of an Expr is of its typed members: the untyped ones it accepts add nothing to read.
type Typed<T> = Exclude<T, Unified | Cue<Dyn>>;
type Unwrap<T> = [Typed<T>] extends [never] ? Inner<T> : Inner<Typed<T>>;

/** Ops are what every reference offers. */
interface Ops<T> {
  /** default is the value, or d when it is unset. */
  default(d: Expr<NonNullable<T>>): Ref<NonNullable<T>>;
  eq(other: Expr<T>): Ref<boolean>;
  ne(other: Expr<T>): Ref<boolean>;
  /** isSet is whether the value is set. */
  isSet(): Ref<boolean>;
  /** isUnset is whether the value is not set. */
  isUnset(): Ref<boolean>;
  /** with is this value holding values too: a schema with values filled in. */
  with(...values: unknown[]): Unified;
  /** map builds a value from this one, present only when this one is set. */
  map<U>(fn: (v: Ref<NonNullable<T>>) => U): U;
  /** get reads the field at keys inside the value, of a type the SDK does not know: get("status", "readyReplicas"). */
  get(...keys: string[]): Ref<Dyn>;
}

interface NumberOps {
  gt(other: Expr<number>): Ref<boolean>;
  ge(other: Expr<number>): Ref<boolean>;
  lt(other: Expr<number>): Ref<boolean>;
  le(other: Expr<number>): Ref<boolean>;
}

interface BoolOps {
  and(other: Expr<boolean>): Ref<boolean>;
  or(other: Expr<boolean>): Ref<boolean>;
  not(): Ref<boolean>;
}

type Fields<T> = T extends Array<unknown>
  ? unknown
  : T extends object
    ? { readonly [K in keyof T]-?: Ref<Unwrap<NonNullable<T[K]>>> }
    : unknown;

/** Ref is a typed reference to a value the engine has at render time. */
export type Ref<T> = Cue<T> &
  Ops<T> &
  (NonNullable<T> extends number ? NumberOps : unknown) &
  (NonNullable<T> extends boolean ? BoolOps : unknown) &
  Fields<NonNullable<T>>;

/** stringify is JSON.stringify, with a BigInt written as its digits: an integer past 2^53 is published exactly. */
export function stringify(v: unknown): string {
  return jsonMarked(v).replace(/"\\u0001bigint:(-?\d+)"/g, "$1");
}

/** jsonMarked is v as JSON, with a BigInt as a string naming it, which stringify writes as its digits. */
export function jsonMarked(v: unknown): string {
  return JSON.stringify(v, (_k, x) => (typeof x === "bigint" ? "\u0001bigint:" + x.toString() : x));
}

/** parseExact is JSON.parse, with an integer past 2^53 read as the string jsonMarked writes for a BigInt. */
export function parseExact(text: string): unknown {
  let out = "", inStr = false;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (inStr) {
      out += c;
      if (c === "\\") out += text[++i];
      else if (c === '"') inStr = false;
      continue;
    }
    if (c === '"') { inStr = true; out += c; continue; }
    const m = /^-?\d+(?![.eE\d])/.exec(text.slice(i, i + 40));
    if (m && (c === "-" || (c >= "0" && c <= "9"))) {
      const n = m[0];
      out += Number.isSafeInteger(Number(n)) ? n : `"\\u0001bigint:${n}"`;
      i += n.length - 1;
      continue;
    }
    out += c;
  }
  return JSON.parse(out);
}

/** cueOf is a value's CUE: a reference's expression, a list of values', a literal's JSON, or any other value as
 * its document between NULs, which FromJSON writes as CUE. */
function cueOf(v: unknown): string {
  if (Array.isArray(v)) {
    // A list holding a document, such as a comprehension, is one.
    const loops = v.some((x) => x instanceof Loop || x instanceof Conditional);
    const out = loops ? "\u0000" : `[${v.map(cueOf).join(", ")}]`;
    if (!out.includes("\u0000")) return out;
    return "\u0000" + stringify(publishable(v)) + "\u0000";
  }
  const src = v !== null && typeof v === "object" ? (v as Cue).$cue : undefined;
  if (typeof src === "string") return src;
  if (v !== null && typeof v === "object") return "\u0000" + stringify(publishable(v)) + "\u0000";
  return stringify(v);
}

function selector(path: string, key: string): string {
  return /^[A-Za-z_$][\w$]*$/.test(key) ? `${path}.${key}` : `${path}[${JSON.stringify(key)}]`;
}

function ref<T>(path: string, optional = false, at = origin()): Ref<T> {
  const ops: Record<string, unknown> = {
    default: (d: unknown) => ref(`(*${path} | ${cueOf(d)})`),
    eq: (o: unknown) => ref(`(${path} == ${cueOf(o)})`),
    ne: (o: unknown) => ref(`(${path} != ${cueOf(o)})`),
    gt: (o: unknown) => ref(`(${path} > ${cueOf(o)})`),
    ge: (o: unknown) => ref(`(${path} >= ${cueOf(o)})`),
    lt: (o: unknown) => ref(`(${path} < ${cueOf(o)})`),
    le: (o: unknown) => ref(`(${path} <= ${cueOf(o)})`),
    and: (o: unknown) => ref(`(${path} && ${cueOf(o)})`),
    or: (o: unknown) => ref(`(${path} || ${cueOf(o)})`),
    not: () => ref(`!(${path})`),
    isSet: () => ref(`(${path} != _|_)`),
    isUnset: () => ref(`(${path} == _|_)`),
    with: (...vs: unknown[]) => all(ref(path, optional, at), ...vs),
    get: (...keys: string[]) => ref(keys.reduce(selector, path)),
    map: (fn: (v: unknown) => object) => {
      const built = fn(ref(path));
      Object.defineProperty(built, WHEN, { value: `${path} != _|_` });
      return built;
    },
  };
  return new Proxy({}, {
    get(_, key) {
      if (key === "$cue") return path;
      if (key === REF) return true;
      if (key === OPTIONAL) return optional;
      if (key === ORIGIN) return at;
      if (key === "toJSON") return () => withOrigin({ $cue: path }, at);
      if (key === Symbol.toPrimitive) return () => path;
      if (typeof key === "symbol") return undefined;
      if (key in ops) return ops[key];
      return ref(selector(path, key));
    },
  }) as Ref<T>;
}

/** fmt interpolates references into a string: fmt`Ready: ${n}`. */
export function fmt(parts: TemplateStringsArray, ...values: Array<Expr<unknown>>): Ref<string> {
  const esc = (s: string) => JSON.stringify(s).slice(1, -1);
  let out = esc(parts[0]);
  values.forEach((v, i) => {
    out += `\\(${cueOf(v)})` + esc(parts[i + 1]);
  });
  return ref(`"${out}"`);
}

/** P is a parameter as declared: its CUE type and TypeScript type T. */
export class P<T, Optional extends boolean> {
  /** at is where the author's code declared it, when origins are on. */
  readonly at = origin();
  constructor(readonly decl: Parameter, private readonly _t?: T, private readonly _o?: Optional) {}
  short(short: string): this { return this.with({ short }); }
  hidden(): this { return this.with({ hidden: true }); }
  immutable(): this { return this.with({ immutable: true }); }
  final(): this { return this.with({ final: true }); }
  /** ui adds form hints, each as written after +ui:. */
  ui(...hints: string[]): this { return this.with({ ui: [...(this.decl.ui ?? []), ...hints] }); }
  /** removed: not published, and setting it fails with why. */
  removed(why: string): this { return this.with({ removed: why }); }
  private with(d: Partial<Parameter>): this {
    return new P({ ...this.decl, ...d }) as this;
  }
  private bound(op: string, n: number | bigint): this {
    return this.with({ type: { $cue: `${this.decl.type.$cue} & ${op}${n}` } });
  }
  min(n: number | bigint): this { return this.bound(">=", n); }
  max(n: number | bigint): this { return this.bound("<=", n); }
  describe(description: string): this { return this.with({ description }); }
  /** default makes the parameter present with v unless a user sets it. */
  default(v: T | Cue<unknown>): P<T, Optional> { return this.with({ default: v as Expr<unknown> }) as P<T, Optional>; }
  /** optional leaves it absent until a user sets it. */
  optional(): P<T, true> { return new P<T, true>({ ...this.decl, optional: true }); }
}

/** t declares parameter types. */
export const t = {
  string: () => new P<string, false>({ type: { $cue: "string" } }),
  int: () => new P<number, false>({ type: { $cue: "int" } }),
  number: () => new P<number, false>({ type: { $cue: "number" } }),
  bool: () => new P<boolean, false>({ type: { $cue: "bool" } }),
  enum: <V extends string>(...values: V[]) =>
    new P<V, false>({ type: { $cue: values.map((v) => stringify(v)).join(" | ") } }),
  /** of is a parameter of a type KubeVela supplies, such as HTTPGetType. */
  of: <T>(type: Cue<T>) => new P<T, false>({ type: { $cue: type.$cue } }),
  /** cue is a parameter of a CUE type the SDK has no TypeScript type for. */
  cue: <T = any>(src: string) => new P<T, false>({ type: { $cue: src } }),
  /** list is a list of the element's type. */
  list: <T>(elem: P<T, boolean>) => new P<T[], false>({ type: { $cue: `[...${elem.decl.type.$cue}]` } }),
};

type ParamRefs<D> = { readonly [K in keyof D]: D[K] extends P<infer T, boolean> ? Ref<T> : never };

/** params declares a definition's parameters and the references that read them. */
export function params<D extends Record<string, P<any, boolean>>>(decls: D): { decl: Params; refs: ParamRefs<D> } {
  const decl: Params = {};
  const refs: Record<string, unknown> = {};
  for (const [name, p] of Object.entries(decls)) {
    const d = { ...p.decl };
    if (d.default === undefined && !d.optional) {
      d.required = true;
    }
    decl[name] = withOrigin(d, p.at);
    const absent = d.optional === true || (d.default === undefined && !d.required);
    refs[name] = ref(selector("params", name) + ".value", absent);
  }
  return { decl, refs: refs as ParamRefs<D> };
}

/** ComponentDef is a component written against a workload of type W. */
export interface ComponentDef<D, W> {
  name: string;
  description: string;
  params: { decl: Params; refs: ParamRefs<D> };
  workload: (p: ParamRefs<D>, ctx: Ref<ComponentContext>) => W;
  status?: (out: Ref<W>, ctx: Ref<ComponentContext>) => { healthy?: Expr<boolean>; message?: Expr<string> };
}

/** component publishes a component as the document the engine reads. */
export function component<D, W extends object>(def: ComponentDef<D, W>): string {
  const ctx = ref<ComponentContext>("context");
  const spec: Record<string, unknown> = {
    description: def.description,
    params: def.params.decl,
    workload: { resource: def.workload(def.params.refs, ctx) },
  };
  if (def.status) {
    spec.status = def.status(ref<W>("context.output"), ctx);
  }
  return nameLoopVars(stringify({ kind: "component", name: def.name, spec: publishable(spec) }));
}

/** publishable is v as JSON: references as {"$cue": ...}, and a field whose
 * value is absent unless something is set as a conditional "$if" field. */
function publishable(v: unknown): unknown {
  if (v === null || typeof v !== "object") return v;
  const r = v as Record<string | symbol, unknown>;
  if (r[REF]) return withOrigin({ $cue: (v as Cue).$cue }, r[ORIGIN] as string | undefined);
  // An action as a value, unified with what sets its params where call cannot build them.
  if (r[PROVIDER]) return { $cue: r.action };
  if (v instanceof SchemaType) return publishable(v.toJSON());
  if (v instanceof Loop) return v.obj ? { ["$" + v.clauses.join(" ")]: publishable(v.body) } : [publishable(listElement(v))];
  if (v instanceof Carried) return publishable(newLoop(false, v.clause, v.body));
  if (v instanceof Conditional) throw new Error("onlyIf is an element of a list or a field's value");
  if (Array.isArray(v)) return v.map((x) => publishable(listElement(x)));
  const out: Record<string, unknown> = {};
  for (const [k, entry] of Object.entries(v)) {
    let x = entry;
    for (;;) {
      if (x instanceof Marked) {
        out["$doc " + k] = x.lines.join("\n");
        x = x.value;
      } else if (x instanceof Attributed) {
        out["$attr " + k] = out["$attr " + k] ? `${out["$attr " + k]} ${x.text}` : x.text;
        x = x.value;
      } else {
        break;
      }
    }
    const xr = x as Record<string | symbol, unknown> | null;
    let when: string | undefined;
    if (xr && typeof xr === "object") {
      when = xr[REF] ? (xr[OPTIONAL] ? `${(x as Cue).$cue} != _|_` : undefined) : (xr[WHEN] as string | undefined);
    }
    if (x instanceof Conditional) {
      const key = `$if ${x.cond}`;
      out[key] = { ...((out[key] as object) ?? {}), [k]: publishable(x.value) };
    } else if (when) {
      const key = `$if ${when}`;
      out[key] = { ...((out[key] as object) ?? {}), [k]: publishable(x) };
    } else if (VALUE_LISTS.has(k) && Array.isArray(x)) {
      out[k] = x.map(publishable);
    } else {
      out[k] = publishable(x);
    }
  }
  return out;
}

/** VALUE_LISTS are the keys whose list holds an operator's operands: values, not a list's elements. */
const VALUE_LISTS = new Set(["$and", "$oneOf", "$default"]);

/** Provider is an action of a provider package: what it takes, and returns. */
export interface Provider<Params, Returns> {
  readonly pkg: string;
  readonly action: string;
  /** of types the resource the action takes and returns as W. */
  of<W>(): Provider<Omit<Params, "value"> & { value: Expr<W> }, Omit<Returns, "value"> & { value?: W }>;
  /** result is the field name holding a call of the action: the field's key, and what the call returns. */
  result(name: string): Result<Returns>;
  /** hidden is result for a hidden field, one the definition's output leaves out. */
  hidden(name: string): Result<Returns>;
  /** callWith is the action called with params given as an object, where they hold what Params cannot, such as a
   * field present only when a condition holds. */
  callWith(params: object): object;
  /** with is the action holding vs too, for an action that takes its params as its own fields. */
  with(...vs: unknown[]): object;
  readonly __params?: Params;
  readonly __returns?: Returns;
}

/** provider is an action, as generated from its package. */
/** packageSchema is the definition of the package at pkg that is not an action, written as CUE refers to it
 * (k8s.#Service): a type, or a value unified with others. */
export function packageSchema(pkg: string, def: string): SchemaType { return new SchemaType({ $cue: def }); }

/** Result is a field holding a call of an action, as Provider.result names it: a key, and what the call returns. */
export type Result<Returns> = Name & { returns(): Ref<Returns> };

function result<Returns>(name: string): Result<Returns> {
  const r = ref<Dyn>(name);
  return new Proxy(r as object, {
    get(t, key) {
      if (key === "returns") return () => ref<Returns>(selector(name, "$returns"));
      return Reflect.get(t, key);
    },
  }) as Result<Returns>;
}

export function provider<Params, Returns>(pkg: string, action: string): Provider<Params, Returns> {
  const p = {
    pkg, action, of: () => p, [PROVIDER]: true,
    result: (name: string) => result<Returns>(name),
    hidden: (name: string) => result<Returns>("_" + name),
    callWith: (params: object): object => all(p, { $params: params }),
    with: (...vs: unknown[]): object => all(p, ...vs),
  };
  return p as unknown as Provider<Params, Returns>;
}

/** Task runs an action as the step's task name, and is its result. */
export type Task = <Params, Returns>(
  name: string,
  action: Provider<Params, Returns>,
  params: Params,
) => Ref<Returns>;

/** StepDef is a workflow step: its tasks run in the order they read each other. */
export interface StepDef<D> {
  name: string;
  description: string;
  category?: string;
  scope?: string;
  /** idempotent says the step is safe to run again, which an Operation reads. */
  idempotent?: boolean;
  params: { decl: Params; refs: ParamRefs<D> };
  run: (p: ParamRefs<D>, ctx: Ref<WorkflowstepTemplateContext>, task: Task) => void;
}

/** step publishes a workflow step as the document the engine reads. */
export function step<D>(def: StepDef<D>): string {
  const run: Record<string, unknown> = {};
  const imports = new Set<string>();
  const task: Task = (name, action, params) => {
    imports.add(action.pkg);
    run[name] = { $and: [{ $cue: action.action }, { $params: params }] };
    return ref(selector(name, "$returns"));
  };
  def.run(def.params.refs, ref<WorkflowstepTemplateContext>("context"), task);
  const spec = { description: def.description, category: def.category, scope: def.scope, idempotent: def.idempotent || undefined, params: def.params.decl, run };
  return nameLoopVars(stringify({ kind: "workflow-step", name: def.name, imports: [...imports].sort(), spec: publishable(spec) }));
}

export type { Dyn };

/** paramRefs reads parameters by name: p.image is params.image.value. */
export function paramRefs(): { readonly [name: string]: Ref<Dyn> } {
  return new Proxy({}, {
    get: (_, k) => (typeof k === "string" ? ref(selector("params", k) + ".value") : undefined),
  }) as { readonly [name: string]: Ref<Dyn> };
}

/** context reads the context. */
export function context(): Ref<Dyn> { return ref<Dyn>("context"); }

/** cue is CUE written as is. */
export function cue<T = Dyn>(src: string): Ref<T> { return ref<T>(src); }

/** cast is v placed where a value of type T goes, unchecked: an object built with conditional fields, which T's type can't hold. */
export function cast<T>(v: unknown): Expr<T> { return v as Expr<T>; }

/** eq, ne, not, and and or build conditions of any values. */
export function eq(a: unknown, b: unknown): Ref<boolean> { return ref(`(${cueOf(a)} == ${cueOf(b)})`); }
export function ne(a: unknown, b: unknown): Ref<boolean> { return ref(`(${cueOf(a)} != ${cueOf(b)})`); }
export function not(a: unknown): Ref<boolean> { return ref(`!(${cueOf(a)})`); }
export function and(a: unknown, b: unknown): Ref<boolean> { return ref(`(${cueOf(a)} && ${cueOf(b)})`); }
export function or(a: unknown, b: unknown): Ref<boolean> { return ref(`(${cueOf(a)} || ${cueOf(b)})`); }

/** gt, ge, lt and le compare numbers. */
export function gt(a: unknown, b: unknown): Ref<boolean> { return ref(`(${cueOf(a)} > ${cueOf(b)})`); }
export function ge(a: unknown, b: unknown): Ref<boolean> { return ref(`(${cueOf(a)} >= ${cueOf(b)})`); }
export function lt(a: unknown, b: unknown): Ref<boolean> { return ref(`(${cueOf(a)} < ${cueOf(b)})`); }
export function le(a: unknown, b: unknown): Ref<boolean> { return ref(`(${cueOf(a)} <= ${cueOf(b)})`); }

/** matches and notMatches are whether a string matches a regular expression, or does not. */
export function matches(s: unknown, re: unknown): Ref<boolean> { return ref(`(${cueOf(s)} =~ ${cueOf(re)})`); }
export function notMatches(s: unknown, re: unknown): Ref<boolean> { return ref(`(${cueOf(s)} !~ ${cueOf(re)})`); }
/** satisfies is whether v is a value of the type t; is is the same. */
export function satisfies(v: unknown, t: SchemaType): Ref<boolean> { return ref(`((${cueOf(v)} & ${cueOf(t)}) != _|_)`); }
export const is = satisfies;
/** float is n as a float, which CUE tells from an int: float(2) is 2.0. */
export function float(n: number): Ref<number> { return ref(Number.isInteger(n) ? n.toFixed(1) : String(n)); }
/** unifies is whether a and b are values that agree: CUE's (a & b) != _|_. */
export function unifies(a: unknown, b: unknown): Ref<boolean> { return ref(`((${cueOf(a)} & ${cueOf(b)}) != _|_)`); }

/** add, sub, mul and div are arithmetic; add also joins two strings or two lists. */
export function add(a: unknown, b: unknown): Ref<Dyn> { return ref(`(${cueOf(a)} + ${cueOf(b)})`); }
export function sub(a: unknown, b: unknown): Ref<Dyn> { return ref(`(${cueOf(a)} - ${cueOf(b)})`); }
export function mul(a: unknown, b: unknown): Ref<Dyn> { return ref(`(${cueOf(a)} * ${cueOf(b)})`); }
export function div(a: unknown, b: unknown): Ref<Dyn> { return ref(`(${cueOf(a)} / ${cueOf(b)})`); }

/** intDiv, intMod, intQuo and intRem are integer division: div and mod round towards negative infinity, quo and rem towards zero. */
export function intDiv(a: unknown, b: unknown): Ref<Dyn> { return ref(`(${cueOf(a)} div ${cueOf(b)})`); }
export function intMod(a: unknown, b: unknown): Ref<Dyn> { return ref(`(${cueOf(a)} mod ${cueOf(b)})`); }
export function intQuo(a: unknown, b: unknown): Ref<Dyn> { return ref(`(${cueOf(a)} quo ${cueOf(b)})`); }
export function intRem(a: unknown, b: unknown): Ref<Dyn> { return ref(`(${cueOf(a)} rem ${cueOf(b)})`); }

/** slice is the elements of a list from index from up to to; sliceFrom runs to its end, and sliceTo starts at its beginning. */
export function slice(x: unknown, from: unknown, to: unknown): Ref<Dyn> { return ref(`${cueOf(x)}[${cueOf(from)}:${cueOf(to)}]`); }
export function sliceFrom(x: unknown, from: unknown): Ref<Dyn> { return ref(`${cueOf(x)}[${cueOf(from)}:]`); }
export function sliceTo(x: unknown, to: unknown): Ref<Dyn> { return ref(`${cueOf(x)}[:${cueOf(to)}]`); }

/** bottom is CUE's error value: a field holding it fails the definition. */
export function bottom(): Ref<Dyn> { return ref("_|_"); }

const bytesEscapes: Record<string, string> = { "\\": "\\\\", "'": "\\'", "\n": "\\n", "\t": "\\t", "\r": "\\r" };

/** bytes is s as bytes, rather than a string. */
export function bytes(s: string): Ref<Dyn> { return ref("'" + s.replace(/[\\'\n\t\r]/g, (c) => bytesEscapes[c]) + "'"); }

/** neg is -a. */
export function neg(a: unknown): Ref<Dyn> { return ref(`-${cueOf(a)}`); }

/** len is the length of a string, list or object. */
export function len(x: unknown): Ref<Dyn> { return ref(`len(${cueOf(x)})`); }

/** fail is a value that fails with message, CUE's error(message). */
export function fail(message: unknown): Ref<Dyn> { return ref(`error(${cueOf(message)})`); }

/** at is the element i of a list, or the field i of an object. */
export function at(x: unknown, i: unknown): Ref<Dyn> { return ref(`${cueOf(x)}[${cueOf(i)}]`); }

/** field is the field at path of v, a value that is not a reference, such as an element: field(at(lbs, 0), "ip"). */
export function field(v: unknown, ...path: string[]): Ref<Dyn> {
  return ref(path.reduce((out, p) => out + (/^[#_$A-Za-z][$_A-Za-z0-9]*$/.test(p) ? "." + p : `[${JSON.stringify(p)}]`), cueOf(v)));
}

/** firstOf is the first of values present: onlyIf(c, v) is present only when c holds. */
export function firstOf(...values: unknown[]): Ref<Dyn> { return ref(`${cueOf(values)}[0]`); }

/** stdCall is the standard library function fn called with args. */
export function stdCall(fn: string, ...args: unknown[]): Ref<Dyn> { return ref(`${fn}(${args.map(cueOf).join(", ")})`); }

/** If is the key of fields present when cond holds. */
export function If(cond: unknown): string { return "$if " + cueOf(cond); }

/**
 * Loop is a list or an object built from a callback run once for each element of a value: listFor, listForKV, objFor
 * or objForKV. A callback returning onlyIf(c, x) adds x only where c holds; letIn and thenFor carry on the same loop.
 */
export class Loop {
  constructor(readonly obj: boolean, readonly clauses: string[], readonly body: unknown) {}
}

/** Conditional is a value present only when a condition holds, as onlyIf builds it. */
export class Conditional {
  constructor(readonly cond: string, readonly value: unknown) {}
}

/** Carried is a clause carrying on a loop: a let, or a further for. */
class Carried {
  constructor(readonly clause: string, readonly body: unknown) {}
}

let loopVars = 0;

/** loopVar is a variable of a loop, named once the document is whole, as nameLoopVars names it. */
function loopVar(kind: string): Ref<Dyn> { return cue(`~~${kind}${++loopVars}~~`); }

/** nameLoopVars names each loop variable in doc by its kind and the order it first appears in: v1, v2, k1. */
function nameLoopVars(doc: string): string {
  const names = new Map<string, string>();
  const count: Record<string, number> = {};
  return doc.replace(/~~([kvx])([0-9]+)~~/g, (m, kind: string) => {
    let n = names.get(m);
    if (n === undefined) {
      count[kind] = (count[kind] ?? 0) + 1;
      n = kind + count[kind];
      names.set(m, n);
    }
    return n;
  });
}

function newLoop(obj: boolean, clause: string, body: unknown): Loop {
  const clauses = [clause];
  for (;;) {
    if (body instanceof Conditional) {
      clauses.push("if " + body.cond);
      body = body.value;
    } else if (body instanceof Carried) {
      clauses.push(body.clause);
      body = body.body;
    } else {
      return new Loop(obj, clauses, body);
    }
  }
}

/** listFor is the list of what fn gives for each element v of src. */
export function listFor(src: unknown, fn: (v: Ref<Dyn>) => unknown): Loop {
  const v = loopVar("v");
  return newLoop(false, `for ${cueOf(v)} in ${cueOf(src)}`, fn(v));
}

/** listForKV is the list of what fn gives for each index or key k and element v of src. */
export function listForKV(src: unknown, fn: (k: Ref<Dyn>, v: Ref<Dyn>) => unknown): Loop {
  const k = loopVar("k"), v = loopVar("v");
  return newLoop(false, `for ${cueOf(k)}, ${cueOf(v)} in ${cueOf(src)}`, fn(k, v));
}

/** objFor is the object of the fields fn gives for each element v of src. */
export function objFor(src: unknown, fn: (v: Ref<Dyn>) => unknown): Loop {
  const v = loopVar("v");
  return newLoop(true, `for ${cueOf(v)} in ${cueOf(src)}`, fn(v));
}

/** objForKV is the object of the fields fn gives for each key or index k and element v of src. */
export function objForKV(src: unknown, fn: (k: Ref<Dyn>, v: Ref<Dyn>) => unknown): Loop {
  const k = loopVar("k"), v = loopVar("v");
  return newLoop(true, `for ${cueOf(k)}, ${cueOf(v)} in ${cueOf(src)}`, fn(k, v));
}

/** onlyIf is v, present only when cond holds: an element of a list or a loop's, or a field's value. */
export function onlyIf(cond: unknown, v: unknown): Conditional { return new Conditional(cueOf(cond), v); }

/** letIn is what fn gives for x, a value fn reads as often as it likes. From a loop's callback, it is worked out once each time round. */
export function letIn(x: unknown, fn: (x: Ref<Dyn>) => unknown): unknown {
  const n = loopVar("x");
  return new Carried(`let ${cueOf(n)} = ${cueOf(x)}`, fn(n));
}

/** thenFor, returned from a loop's callback, loops again within the same loop: what fn gives joins the enclosing list or object directly. */
export function thenFor(src: unknown, fn: (v: Ref<Dyn>) => unknown): unknown {
  const v = loopVar("v");
  return new Carried(`for ${cueOf(v)} in ${cueOf(src)}`, fn(v));
}

/** thenForKV is thenFor with each key or index k as well. */
export function thenForKV(src: unknown, fn: (k: Ref<Dyn>, v: Ref<Dyn>) => unknown): unknown {
  const k = loopVar("k"), v = loopVar("v");
  return new Carried(`for ${cueOf(k)}, ${cueOf(v)} in ${cueOf(src)}`, fn(k, v));
}

/** listElement is x as a list's element: a loop or a conditional value is a comprehension, anything else itself. */
function listElement(x: unknown): unknown {
  if (x instanceof Loop && !x.obj) return { ["$list " + x.clauses.join(" ")]: x.body };
  if (x instanceof Conditional) {
    const inner = listElement(x.value);
    if (inner !== x.value) {
      const [k, body] = Object.entries(inner as object)[0];
      return { [`$list if ${x.cond} ${k.slice("$list ".length)}`]: body };
    }
    return { [`$list if ${x.cond}`]: x.value };
  }
  return x;
}

/** key is the key of the field named by v, such as a variable's value. */
export function key(v: unknown): string { return "$key " + cueOf(v); }

let embeds = 0;

/** spread adds v's fields to the object it is spread into, `...spread(v)`: the object is v, with its other fields added. */
export function spread(v: unknown): Record<string, unknown> { return { ["$embed " + ++embeds]: v }; }
/** Let is the key of a let the object's fields read. */
export function Let(name: string): string { return "$let " + name; }
/** all is the values unified. */
export function all(...values: unknown[]): Unified { return { $and: values }; }
/** call is a package function called with params: list its package in imports. */
export function call<Params, Returns>(action: Provider<Params, Returns>, params: Params): object {
  return withOrigin({ $and: [{ $cue: action.action }, { $params: params }] }, origin());
}

/** rawParam is a parameter declared in CUE as is. */
export function rawParam(src: string): Cue<Parameter> { return { $cue: src } as Cue<Parameter>; }

/** paramOf declares a parameter of the type t: a type, a def or an object of types. */
export function paramOf(t: unknown): P<unknown, false> { return new P<unknown, false>({ type: t as Cue }); }

/** decl declares parameters: each a P, or a parameter declared whole, such as a def. */
export function decl(d: Record<string, unknown>): Params {
  const out: Params = {};
  for (const [name, p] of Object.entries(d)) {
    if (!(p instanceof P)) {
      out[name] = p as unknown as Parameter;
      continue;
    }
    const x = { ...p.decl };
    if (x.default === undefined && !x.optional) {
      x.required = true;
    }
    out[name] = withOrigin(x, p.at);
  }
  return out;
}

/** RoleDefinition is what every role's definition type has besides the role's own fields. */
export interface RoleDefinition {
  name: string;
  imports?: string[];
  /** helpers are the types and values the spec uses that are not part of it, built like the spec or written as CUE. */
  helpers?: string | object;
  /** with are the values the spec is unified with. */
  with?: unknown[];
  /** more are the spec's other fields: lets, conditions, hidden fields and markers. */
  more?: object;
}

/** publishRole publishes d as a definition of kind, its spec the role's fields set and then more. */
export function publishRole(kind: string, d: RoleDefinition, fields: string[]): string {
  const spec: Record<string, unknown> = {};
  const own = d as unknown as Record<string, unknown>;
  for (const f of fields) {
    if (own[f] !== undefined) spec[f] = own[f];
  }
  Object.assign(spec, d.more ?? {});
  return define({ kind, name: d.name, imports: d.imports, helpers: d.helpers, spec: d.with?.length ? all(...d.with, spec) : spec });
}

/** DefineDoc is a definition of any role, built as data. */
export interface DefineDoc {
  kind: string;
  name: string;
  imports?: string[];
  /** helpers are the types and values the spec uses that are not part of it, such as #definitions, built like the spec or written as CUE. */
  helpers?: string | object;
  spec: object;
}

/** define publishes a definition of any role as the document the engine reads. */
export function define(d: DefineDoc): string {
  return nameLoopVars(stringify(withOrigin({ kind: d.kind, name: d.name, imports: d.imports ?? [], helpers: typeof d.helpers === "object" ? publishable(d.helpers) : d.helpers ?? "", spec: publishable(d.spec) }, origin())));
}

/**
 * SchemaType is a type where a schema names one, such as a helper's field or a parameter's type. A type is
 * built from the types here, schemas the definition declares (def) and objects of types.
 */
export class SchemaType {
  constructor(private readonly doc: unknown) {}
  /** default is the type, taking v when nothing else is given. */
  default(v: unknown): SchemaType { return new SchemaType({ $default: [v, this] }); }
  /** with is the type holding values too. */
  with(...values: unknown[]): Unified { return all(this, ...values); }
  /** keys is the type, a mapType or mapTypeOf, with its field names of type k. */
  keys(k: unknown): SchemaType {
    const d = (this.doc ?? {}) as Record<string, unknown>;
    const [key, ...more] = Object.keys(d);
    if (more.length === 0 && key === "$mapOf") return new SchemaType({ $keys: [k, d.$mapOf] });
    if (more.length === 0 && key?.startsWith("$keys")) return new SchemaType({ [key]: [k, (d[key] as unknown[])[1]] });
    throw new Error("keys is for a mapType or mapTypeOf");
  }
  /** matches and notMatches constrain a string to match a regular expression, or not to. */
  matches(re: string): SchemaType { return this.constrain("=~", re); }
  notMatches(re: string): SchemaType { return this.constrain("!~", re); }
  /** min and max bound a number inclusively, above and below exclusively. */
  min(n: number | bigint): SchemaType { return this.constrain(">=", n); }
  max(n: number | bigint): SchemaType { return this.constrain("<=", n); }
  above(n: number | bigint): SchemaType { return this.constrain(">", n); }
  below(n: number | bigint): SchemaType { return this.constrain("<", n); }
  /** notEqual excludes the value v. */
  notEqual(v: unknown): SchemaType { return this.constrain("!=", v); }
  private constrain(op: string, v: unknown): SchemaType { return new SchemaType({ $and: [this, { $cue: op + cueOf(v) }] }); }
  toJSON(): unknown { return this.doc; }
}

/** stringType, intType, boolType and numberType are the scalar types; anyType is any value and objectType any object. */
export const stringType = new SchemaType({ $cue: "string" });
export const intType = new SchemaType({ $cue: "int" });
export const boolType = new SchemaType({ $cue: "bool" });
export const numberType = new SchemaType({ $cue: "number" });
export const anyType = new SchemaType({ $cue: "_" });
export const objectType = new SchemaType({ $cue: "{...}" });
/** int8Type to runeType are CUE's numbers of a size or kind: int64, uint8, float32 and the rest. */
export const int8Type = new SchemaType({ $cue: "int8" });
export const int16Type = new SchemaType({ $cue: "int16" });
export const int32Type = new SchemaType({ $cue: "int32" });
export const int64Type = new SchemaType({ $cue: "int64" });
export const int128Type = new SchemaType({ $cue: "int128" });
export const uintType = new SchemaType({ $cue: "uint" });
export const uint8Type = new SchemaType({ $cue: "uint8" });
export const uint16Type = new SchemaType({ $cue: "uint16" });
export const uint32Type = new SchemaType({ $cue: "uint32" });
export const uint64Type = new SchemaType({ $cue: "uint64" });
export const uint128Type = new SchemaType({ $cue: "uint128" });
export const floatType = new SchemaType({ $cue: "float" });
export const float32Type = new SchemaType({ $cue: "float32" });
export const float64Type = new SchemaType({ $cue: "float64" });
export const runeType = new SchemaType({ $cue: "rune" });

/** listType is a list of elem: a type, a def or an object of types. */
export function listType(elem: unknown): SchemaType { return new SchemaType({ $listOf: elem }); }

/** mapType is an object of elem by name. */
export function mapType(elem: unknown): SchemaType { return new SchemaType({ $mapOf: elem }); }
/** mapTypeOf is an object of what fn gives for each field, from the field's name: the value may read its own key. */
export function mapTypeOf(fn: (key: Ref<Dyn>) => unknown): SchemaType {
  const k = loopVar("k");
  return new SchemaType({ [`$keys ${cueOf(k)}`]: [stringType, fn(k)] });
}

/** oneOf is any of types: types, defs or values. */
export function oneOf(...types: unknown[]): SchemaType { return new SchemaType({ $oneOf: types }); }

/** closed is the object type o with no fields but its own. */
export function closed(o: unknown): SchemaType { return new SchemaType({ $closed: o }); }

/** rest, a list's last element, allows any more elements after the others. */
export const rest = { $rest: true };

/** open is the object o allowing any other field. */
export function open(o: unknown): SchemaType { return new SchemaType({ $open: o }); }

/** enumType is one of values. */
export function enumType(...values: string[]): SchemaType {
  return new SchemaType({ $cue: values.map((v) => stringify(v)).join(" | ") });
}

/** The definition package's schemas: a role, a parameter, a role's parameters and a status. */
export const componentSchema = cue("definition.#Component");
export const traitSchema = cue("definition.#Trait");
export const policySchema = cue("definition.#Policy");
export const workflowStepSchema = cue("definition.#WorkflowStep");
export const sourceSchema = cue("definition.#Source");
export const parameterSchema = cue("definition.#Parameter");
export const paramsSchema = cue("definition.#Params");
export const statusSchema = cue("definition.#Status");

/** orElse is v when it is set, otherwise d. */
export function orElse(v: unknown, d: unknown): Ref<Dyn> {
  const src = cueOf(v);
  return cue(`[if ${src} != _|_ {${src}}, ${cueOf(d)}][0]`);
}

/** local reads the let or for variable, or the field, name. */
export function local(name: string): Ref<Dyn> { return cue(name); }

/** A Name is a definition or hidden field: a key as well as a value. */
export type Name = string & Ref<Dyn>;

/** def is the definition name: a schema a definition declares for its own use, no part of what it renders. */
export function def(name: string): Name { return cue("#" + name) as Name; }

/** hidden is the hidden field name: a value a definition keeps for its own use, no part of what it renders. */
export function hidden(name: string): Name { return cue("_" + name) as Name; }

/** KubeObject is a Kubernetes object of fields T. */
export type KubeObject<T> = { apiVersion: string; kind: string } & T;

/** kubeObject is o with apiVersion and kind first. */
export function kubeObject<T extends object>(apiVersion: string, kind: string, o: T): KubeObject<T> {
  return { apiVersion, kind, ...o };
}

/** The label keys KubeVela sets on what it applies. */
export const labelAppName = "app.oam.dev/name";
export const labelAppComponent = "app.oam.dev/component";
export const labelAppComponentRevision = "app.oam.dev/revision";
export const labelAppNamespace = "app.oam.dev/namespace";

/** optional and required mark the field name optional or required. */
export function optional(name: string): string { return name + "?"; }
export function required(name: string): string { return name + "!"; }

/** Marked is a field's value with the field's markers and comments, as marked builds it. */
export class Marked {
  constructor(readonly value: unknown, readonly lines: readonly string[] = []) {}
  private line(l: string): Marked { return new Marked(this.value, [...this.lines, l]); }
  /** usage, patchKey, patchStrategy and sensitive add the field's markers. */
  usage(text: string): Marked { return this.line("+usage=" + text); }
  patchKey(key: string): Marked { return this.line("+patchKey=" + key); }
  patchStrategy(s: string): Marked { return this.line("+patchStrategy=" + s); }
  sensitive(): Marked { return this.line("+sensitive"); }
  /** comment adds text to the field's doc comment. */
  comment(text: string): Marked { return this.line(text); }
}

/** marked is v as a field's value, with the field's markers added by Marked's methods: marked(env).patchKey("name"). */
export function marked(v: unknown): Marked { return new Marked(v); }

/** Attributed is a field's value with a CUE attribute on the field, as attribute and the helpers generated from attributes.cue build it. */
export class Attributed {
  constructor(readonly text: string, readonly value: unknown) {}
}

/** attribute is v with the attribute text, as CUE writes it after the @: attribute("go(Name)", v) is a field `v @go(Name)`. */
export function attribute(text: string, v: unknown): Attributed { return new Attributed("@" + text, v); }

/** attrText is the attribute name with args, those that are empty left out; for the generated helpers. */
export function attrText(name: string, ...args: string[]): string { return `${name}(${args.filter((a) => a !== "").join(", ")})`; }

/** attrString is s as an attribute's arg: as is where it is one word, quoted otherwise. */
export function attrString(s: string): string { return s === "" || /^[A-Za-z0-9_.:/-]+$/.test(s) ? s : JSON.stringify(s); }

/** attrKey is key=s as an attribute's arg, or nothing where s is empty. */
export function attrKey(key: string, s: string): string { return s === "" ? "" : `${key}=${attrString(s)}`; }
