import { jsonMarked, parseExact, stringify } from "./typed";
// A crate as it is published: its install parameters and its API lines,
// each holding definitions, packages and resources. Every member is a
// document of its own; publish is the crate document vela crate publish reads.

/** Crate is a crate and its members. */
export class Crate {
  private installDoc?: unknown;
  private placementOf?: string;
  private readonly auxiliary: unknown[] = [];
  private readonly lines: Line[] = [];

  constructor(readonly name: string, readonly version: string, readonly description = "") {}

  /** install sets the install parameters: a component whose params an install sets, as its define result. */
  install(doc: string): this {
    this.installDoc = parseExact(doc);
    return this;
  }

  /** placement is where the crate's objects install by default, hub or runtime. */
  placement(p: string): this {
    this.placementOf = p;
    return this;
  }

  /** resource adds a crate-wide object. A resource is data: one built from install parameters belongs in install. */
  resource(obj: object): this {
    this.auxiliary.push(data(obj));
    return this;
  }

  /** line is the API line apiVersion, added the first time it is named. */
  line(apiVersion: string): Line {
    let l = this.lines.find((x) => x.apiVersion === apiVersion);
    if (!l) {
      l = new Line(apiVersion);
      this.lines.push(l);
    }
    return l;
  }

  /** document is the crate document. */
  document(): object {
    const doc: Record<string, unknown> = { crate: this.name, version: this.version, lines: this.lines.map((l) => l.document()) };
    if (this.description) doc.description = this.description;
    if (this.placementOf) doc.placement = this.placementOf;
    if (this.installDoc) doc.install = this.installDoc;
    if (this.auxiliary.length) doc.auxiliary = this.auxiliary;
    return doc;
  }

  /** publish is the crate document as JSON. */
  publish(): string {
    return stringify(this.document());
  }
}

/** Line is one API line of a crate. */
export class Line {
  private when?: unknown;
  private placementOf?: string;
  private enabledOf?: boolean;
  private readonly packages: { name: string; templates: Record<string, string> }[] = [];
  private readonly definitions: unknown[] = [];
  private readonly resources: unknown[] = [];

  constructor(readonly apiVersion: string) {}

  /** definition adds a component, trait, policy or workflow step, as its define result. */
  definition(doc: string): this {
    this.definitions.push(parseExact(doc));
    return this;
  }

  /** package adds a CueX package by its CUE files; members import it as <crate>/<apiVersion>/<name>. */
  package(name: string, templates: Record<string, string>): this {
    this.packages.push({ name, templates });
    return this;
  }

  /** resource adds an object the line installs before its definitions. */
  resource(obj: object): this {
    this.resources.push(data(obj));
    return this;
  }

  /** placement is where the line's objects install by default, hub or runtime. */
  placement(p: string): this {
    this.placementOf = p;
    return this;
  }

  /** enabled is the author's switch for the line: a line not enabled is left out of every install. */
  enabled(on: boolean): this {
    this.enabledOf = on;
    return this;
  }

  /** enabledWhen installs the line while a source's output holds enabled: true, read live; once it stops
   * holding, an installed line stays, deprecated. */
  enabledWhen(doc: string): this {
    this.when = parseExact(doc);
    return this;
  }

  document(): object {
    const doc: Record<string, unknown> = { apiVersion: this.apiVersion, definitions: this.definitions };
    if (this.placementOf) doc.placement = this.placementOf;
    if (this.enabledOf !== undefined) doc.enabled = this.enabledOf;
    if (this.when) doc.when = this.when;
    if (this.packages.length) doc.packages = this.packages;
    if (this.resources.length) doc.resources = this.resources;
    return doc;
  }
}

/** Addon is an addon: its metadata, its CUE package, and the definitions, objects and files it installs, and any crates,
 * whose install parameters are its args where it has no package of its own. vela crate addon writes it as an addon directory. */
export class Addon {
  private metadataOf?: unknown;
  private app?: Record<string, unknown>;
  private readonly components: Record<string, Record<string, unknown>> = {};
  private readonly definitions: unknown[] = [];
  private readonly resources: Record<string, unknown> = {};
  private readonly schemas: Record<string, string> = {};
  private readonly files: Record<string, string> = {};
  private readonly binaries: Record<string, string> = {};

  constructor(readonly name: string, readonly version: string, readonly description: string, readonly crates: Crate[] = []) {}

  /** metadata sets metadata.yaml's keys other than name, version and description, as data. */
  metadata(obj: object): this {
    this.metadataOf = data(obj);
    return this;
  }

  /** application sets the addon's CUE package, imports and fields: parameter, output, and what they read. */
  application(imports: string[], fields: object): this {
    this.app = addonPackage(imports, fields);
    return this;
  }

  /** yamlApplication is application for an addon whose output, concrete, is written as template.yaml. */
  yamlApplication(imports: string[], fields: object): this {
    this.app = { ...addonPackage(imports, fields), yaml: true };
    return this;
  }

  /** component adds a component template the addon renders on its own, resources/<name>.cue. */
  component(name: string, imports: string[], fields: object): this {
    this.components[name] = addonPackage(imports, fields);
    return this;
  }

  /** definition adds a definition the addon installs, as its define result. */
  definition(doc: string): this {
    this.definitions.push(parseExact(doc));
    return this;
  }

  /** resource adds an object, resources/<name>.yaml. A resource is data. */
  resource(name: string, obj: object): this {
    this.resources[name] = data(obj);
    return this;
  }

  /** schema adds a UI schema by its file name, schemas/<file>. */
  schema(file: string, text: string): this {
    this.schemas[file] = text;
    return this;
  }

  /** file adds any other file by its path in the addon, as written. */
  file(path: string, text: string): this {
    this.files[path] = text;
    return this;
  }

  /** binaryFile adds a file that is not text, by its path, as base64. */
  binaryFile(path: string, base64: string): this {
    this.binaries[path] = base64;
    return this;
  }

  /** publish is the addon document as JSON. */
  publish(): string {
    const doc: Record<string, unknown> = { addon: this.name, version: this.version, description: this.description };
    if (this.metadataOf !== undefined) doc.metadata = this.metadataOf;
    if (this.app) doc.application = this.app;
    for (const [key, m] of [["components", this.components], ["definitions", this.definitions], ["resources", this.resources],
      ["schemas", this.schemas], ["files", this.files], ["binaryFiles", this.binaries]] as const) {
      if (Array.isArray(m) ? m.length : Object.keys(m).length) doc[key] = Array.isArray(m) ? m : sorted(m);
    }
    doc.crates = this.crates.map((c) => c.document());
    return stringify(doc);
  }
}

function addonPackage(imports: string[], fields: object): Record<string, unknown> {
  const p: Record<string, unknown> = {};
  if (imports.length) p.imports = imports;
  p.fields = parseExact(jsonMarked(fields));
  return p;
}

function sorted(m: Record<string, unknown>): Record<string, unknown> {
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

function data(obj: object): unknown {
  const v = parseExact(jsonMarked(obj));
  if (!plain(v)) throw new Error("a resource is data; one built from install parameters belongs in install");
  return v;
}
