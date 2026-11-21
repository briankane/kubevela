// Typed definitions. A definition's logic runs per render, not here: the
// functions a definition passes are called once, at publish, with typed
// references that record what they read, and what they build is published
// as CUE for the engine to evaluate.
import { ComponentContext, Cue, Expr, Params, Parameter } from "./types";

const REF = Symbol("ref");
const OPTIONAL = Symbol("optional");
const WHEN = Symbol("when");

type Unwrap<T> = T extends Cue<infer U> ? U : T;

/** Ops are what every reference offers. */
interface Ops<T> {
  /** default is the value, or d when it is unset. */
  default(d: Expr<NonNullable<T>>): Ref<NonNullable<T>>;
  eq(other: Expr<T>): Ref<boolean>;
  ne(other: Expr<T>): Ref<boolean>;
  /** isSet is whether the value is set. */
  isSet(): Ref<boolean>;
  /** map builds a value from this one, present only when this one is set. */
  map<U>(fn: (v: Ref<NonNullable<T>>) => U): U;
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

function cueOf(v: unknown): string {
  const src = v !== null && typeof v === "object" ? (v as Cue).$cue : undefined;
  return typeof src === "string" ? src : JSON.stringify(v);
}

function selector(path: string, key: string): string {
  return /^[A-Za-z_$][\w$]*$/.test(key) ? `${path}.${key}` : `${path}[${JSON.stringify(key)}]`;
}

function ref<T>(path: string, optional = false): Ref<T> {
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
      if (key === "toJSON") return () => ({ $cue: path });
      if (typeof key === "symbol") return undefined;
      if (key in ops) return ops[key];
      return ref(selector(path, key));
    },
  }) as Ref<T>;
}

/** fmt interpolates references into a string: fmt`Ready: ${n}`. */
export function fmt(parts: TemplateStringsArray, ...values: Array<Expr<unknown>>): Ref<string> {
  const esc = (s: string) => s.replace(/\\/g, "\\\\").replace(/"/g, '\\"');
  let out = esc(parts[0]);
  values.forEach((v, i) => {
    out += `\\(${cueOf(v)})` + esc(parts[i + 1]);
  });
  return ref(`"${out}"`);
}

/** P is a parameter as declared: its CUE type and TypeScript type T. */
export class P<T, Optional extends boolean> {
  constructor(readonly decl: Parameter, private readonly _t?: T, private readonly _o?: Optional) {}
  private with(d: Partial<Parameter>): this {
    return new P({ ...this.decl, ...d }) as this;
  }
  private bound(op: string, n: number): this {
    return this.with({ type: { $cue: `${this.decl.type.$cue} & ${op}${n}` } });
  }
  min(n: number): this { return this.bound(">=", n); }
  max(n: number): this { return this.bound("<=", n); }
  describe(description: string): this { return this.with({ description }); }
  short(short: string): this { return this.with({ short }); }
  /** default makes the parameter present with v unless a user sets it. */
  default(v: T): P<T, Optional> { return this.with({ default: v as Expr<unknown> }) as P<T, Optional>; }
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
    new P<V, false>({ type: { $cue: values.map((v) => JSON.stringify(v)).join(" | ") } }),
  /** of is a parameter of a type KubeVela supplies, such as HTTPGetType. */
  of: <T>(type: Cue<T>) => new P<T, false>({ type: { $cue: type.$cue } }),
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
    decl[name] = d;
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
  return JSON.stringify({ kind: "component", name: def.name, spec: publishable(spec) });
}

/** publishable is v as JSON: references as {"$cue": ...}, and a field whose
 * value is absent unless something is set as a conditional "$if" field. */
function publishable(v: unknown): unknown {
  if (v === null || typeof v !== "object") return v;
  const r = v as Record<string | symbol, unknown>;
  if (r[REF]) return { $cue: (v as Cue).$cue };
  if (Array.isArray(v)) return v.map(publishable);
  const out: Record<string, unknown> = {};
  for (const [k, x] of Object.entries(v)) {
    const xr = x as Record<string | symbol, unknown> | null;
    let when: string | undefined;
    if (xr && typeof xr === "object") {
      when = xr[REF] ? (xr[OPTIONAL] ? `${(x as Cue).$cue} != _|_` : undefined) : (xr[WHEN] as string | undefined);
    }
    if (when) {
      const key = `$if ${when}`;
      out[key] = { ...((out[key] as object) ?? {}), [k]: publishable(x) };
    } else {
      out[k] = publishable(x);
    }
  }
  return out;
}
