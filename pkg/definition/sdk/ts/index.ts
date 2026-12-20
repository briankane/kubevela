// Definitions 2.0 in TypeScript. The types in types.ts are generated from the
// vela/definition schema; these are the few helpers they need. Logic stays
// CUE: cue() and param() are CUE expressions, published as {"$cue": source}.
import { Cue } from "./types";
import { stringify } from "./typed";
export * from "./types";

/** cue is CUE source, an expression or a type. Its type is what the caller
 * asserts, unchecked: the escape hatch from typed references. Unasserted, it
 * is any, wherever it is placed. */
export const cue = <T = any>(source: string): Cue<NoInfer<T>> => ({ $cue: source });

/** param reads a parameter's value. */
export const param = (name: string): Cue =>
  cue(/^[A-Za-z_$][\w$]*$/.test(name) ? `params.${name}.value` : `params[${JSON.stringify(name)}].value`);

/** isSet is whether e has a value. */
export const isSet = (e: Cue): Cue => cue(`${e.$cue} != _|_`);

/** when is the key of fields present when c holds: { [when(c)]: {...} }. */
export const when = (c: Cue): string => `$if ${c.$cue}`;

/** ctx is the render context. */
export const ctx = {
  name: cue("context.name"),
  namespace: cue("context.namespace"),
  appName: cue("context.appName"),
  output: cue("context.output"),
};

/** publish is the document the engine reads a definition of a kind from. */
export function publish(kind: string, name: string, spec: unknown, opts: { imports?: string[]; helpers?: string } = {}): string {
  return stringify({ kind, name, imports: opts.imports, helpers: opts.helpers, spec });
}
