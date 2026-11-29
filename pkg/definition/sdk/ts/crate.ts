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
    this.installDoc = JSON.parse(doc);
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
    return JSON.stringify(this.document());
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
    this.definitions.push(JSON.parse(doc));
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
    this.when = JSON.parse(doc);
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

/** Addon is an addon that installs crates: its args are the values of their install parameters. */
export class Addon {
  constructor(readonly name: string, readonly version: string, readonly description: string, readonly crates: Crate[]) {}

  /** publish is the addon document as JSON. */
  publish(): string {
    return JSON.stringify({ addon: this.name, version: this.version, description: this.description, crates: this.crates.map((c) => c.document()) });
  }
}

function data(obj: object): unknown {
  const s = JSON.stringify(obj);
  if (/"\$[a-z]/.test(s)) throw new Error("a resource is data; one built from install parameters belongs in install");
  return JSON.parse(s);
}
