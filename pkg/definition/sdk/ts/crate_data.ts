// What the generated crate and addon builders share: data objects and CUE
// packages as their documents hold them.
import { jsonMarked, parseExact } from "./typed";

/** addonPackage is a CUE package: its imports and its fields as data. */
export function addonPackage(imports: string[], fields: object): Record<string, unknown> {
  const p: Record<string, unknown> = {};
  if (imports.length) p.imports = imports;
  p.fields = parseExact(jsonMarked(fields));
  return p;
}

/** sorted is m with its keys in order. */
export function sorted(m: Record<string, unknown>): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const k of Object.keys(m).sort()) out[k] = m[k];
  return out;
}

/** plain is whether v is data alone: no key starting with "$", which a document reads as an SDK term. A string is data whatever it holds. */
function plain(v: unknown): boolean {
  if (Array.isArray(v)) return v.every(plain);
  if (v !== null && typeof v === "object") return Object.entries(v).every(([k, e]) => !k.startsWith("$") && plain(e));
  return true;
}

/** data is obj as data, refused where it holds an expression: one built from install parameters belongs in install. */
export function data(obj: object): unknown {
  const v = parseExact(jsonMarked(obj));
  if (!plain(v)) throw new Error("a resource is data; one built from install parameters belongs in install");
  return v;
}
