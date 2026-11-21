// Code generated from the vela/definition schema; DO NOT EDIT.

/** Cue is CUE source, an expression or a type. */
export interface Cue { $cue: string }

/** Expr is a literal or a CUE expression of its type. */
export type Expr<T> = T | Cue;

export interface Base {
  description: string;
  alias?: string;
  labels?: Record<string, string>;
  annotations?: Record<string, string>;
  params: Params;
  /** attributes is passed through to the definition's spec as written. */
  attributes?: Record<string, unknown>;
}

export interface Common extends Base {
  extends?: string;
  abstract?: boolean;
  outputs?: Outputs;
  status?: Status;
}

export interface Component extends Common {
  podDisruptive?: boolean;
  workload: Workload;
}

export interface Output {
  /** when, if given, decides whether the output is rendered. */
  when?: Expr<boolean>;
  resource: Resource;
}

export type Outputs = Record<string, Output>;

export interface Parameter {
  /** type is the CUE type of the value, with any constraints: int & >0. */
  type: Cue;
  description?: string;
  /** required means a user must set it; a parameter with a default never is. */
  required?: boolean;
  /** optional keeps a parameter with a default absent until a user sets it. */
  optional?: boolean;
  default?: Expr<unknown>;
  short?: string;
  /** hidden keeps the parameter out of generated docs and forms. */
  hidden?: boolean;
  /** immutable refuses a change once an Application has set it. */
  immutable?: boolean;
  /** final refuses any definition extending this one adding to it. */
  final?: boolean;
}

export type Params = Record<string, Parameter>;

export interface Policy extends Base {
  manageHealthCheck?: boolean;
  /** scope Application makes the policy transform the Application through output. */
  scope?: "Application";
  global?: boolean;
  priority?: number;
  /** enabled, if given, decides whether an Application-scoped policy applies. */
  enabled?: Expr<boolean>;
  output?: Record<string, unknown>;
  /** ctx is the shape of what output.ctx sets, read as context.custom. */
  ctx?: Record<string, unknown>;
  status?: Status;
}

export type Program = Record<string, unknown>;

export interface Resource {
  apiVersion: string;
  kind: string;
  [field: string]: unknown;
}

export interface Source extends Base {
  /** schema is the shape of the source's output. */
  schema: Record<string, unknown>;
  storage?: Storage;
  /** run computes output, which must match schema. */
  run?: Program;
}

export interface Status {
  healthy?: Expr<boolean>;
  message?: Expr<string>;
  details?: Expr<Record<string, unknown>>;
}

export interface Storage {
  storageTTL?: string;
  onStaleFailure?: string;
}

export interface Trait extends Common {
  podDisruptive?: boolean;
  stage?: "PreDispatch" | "DefaultDispatch" | "PostDispatch";
  appliesTo?: Array<string>;
  conflictsWith?: Array<string>;
  workloadRefPath?: string;
  patch?: Record<string, unknown>;
  patchOutputs?: Record<string, Record<string, unknown>>;
  errors?: Expr<Array<string>>;
}

export interface WorkflowStep extends Base {
  /** category and scope are shown as the category annotation and scope label. */
  category?: string;
  scope?: string;
  run?: Program;
}

export interface Workload {
  /** definition defaults to the resource's apiVersion and kind when they are literals. */
  definition?: { apiVersion: string; kind: string };
  type?: string;
  resource: Resource;
}
