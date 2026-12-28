// Code generated from the vela/definition schema; DO NOT EDIT.

/** Cue is CUE source of type T: an expression, or a type when T is the type it describes. */
export interface Cue<T = unknown> { readonly $cue: string; readonly __type?: T }

/** Dyn is a value of a type the SDK does not know: any field reads further. */
export interface Dyn { readonly [k: string]: Dyn }

/** Unified is values unified, of a type the SDK does not know. */
export interface Unified { readonly $and: unknown[] }

/** Comprehension is a for loop, which a list may be. */
export interface Comprehension { readonly obj: boolean; readonly clauses: string[]; readonly body: unknown }

/** Expr is a literal T, a CUE expression of type T, a value of a type the SDK does not know, or a loop where T is a list. */
export type Expr<T> = T | Cue<T> | Cue<Dyn> | Unified | (T extends readonly unknown[] ? Comprehension : never);

export interface ActionTemplateContext extends Event {
  /** The Application the action acts on */
  appName: string;
  /** The Application's namespace */
  namespace: string;
}

export interface AppIdentity {
  /** The Application's name */
  appName: string;
  /** The namespace being rendered for: the Application's, or the one a topology policy places the component in */
  namespace: string;
  /** The Application's own namespace, wherever the component is placed */
  appNamespace: string;
  /** Name of the current ApplicationRevision; empty before the first exists */
  appRevision: string;
  /** Revision ordinal; 0 before the first revision exists */
  appRevisionNum: number;
  /** Labels on the Application, read by key */
  appLabels: Record<string, string>;
  /** Annotations on the Application, read by key */
  appAnnotations: Record<string, string>;
}

export interface Base {
  description: string;
  alias?: string;
  /** replaces names the definitions this one takes over from: an Application naming one resolves to this one. */
  replaces?: Array<string>;
  labels?: Record<string, string>;
  annotations?: Record<string, string>;
  params: Params;
  /** parameter is the definition's parameter as one type, set in place of params where it is not named fields: a choice of shapes, a map of any names, or open. */
  parameter?: WholeParameter;
  /** attributes is passed through to the definition's spec as written. */
  attributes?: Record<string, unknown>;
}

export interface ClusterIdentity {
  /** The cluster being rendered for */
  cluster: string;
}

export interface Common extends Base {
  extends?: string;
  abstract?: boolean;
  outputs?: Outputs;
  status?: Status;
}

export interface Component extends Common {
  podDisruptive?: boolean;
  /** requirements are what a cluster has to have for the definition to be used there: planes of its blueprint, by name. */
  requirements?: Requirements;
  /** type is composition for a component that drives an outside system through #apply, #read and #delete, rather than outputting resources. */
  type?: "composition";
  /** #apply makes the outside system match the parameters, as a vela/composition #Resource. Each of the three is a definition, so it makes its calls only when the composition engine runs it. */
  "#apply"?: Record<string, unknown>;
  /** #read observes the outside system without changing it, as a vela/composition #Observe. */
  "#read"?: Record<string, unknown>;
  /** #delete removes what #apply made, once the component goes. */
  "#delete"?: Record<string, unknown>;
  workload: Workload;
  /** errors are why the component refuses what a user set, in its own words. Last, so it publishes after what it reads. */
  errors?: Expr<Array<string>>;
  /** legacyErrors are refusals a --legacy-* flag may let through, by the flag's name less its prefix: service-account-role-verbs. */
  legacyErrors?: Expr<Record<string, Array<string>>>;
}

export interface ComponentContext extends AppIdentity, TenancyIdentity, DeliveryIdentity, ClusterIdentity, ComponentIdentity, PublishedContext {
  /** The component being rendered */
  name: string;
}

export interface ComponentIdentity {
  /** The component being rendered */
  componentName: string;
  /** The component's definition type */
  componentType: string;
  /** Name of the component revision */
  revision: string;
  /** Replica key, set by the replication policy */
  replicaKey: string;
}

export interface DeliveryIdentity {
  /** Version of the target cluster. A struct, so never a cache-key segment */
  clusterVersion: { major: string; minor: number; gitVersion: string; platform: string };
  /** The publish version, when set */
  publishVersion: string;
  /** The workflow being executed, when set */
  workflowName: string;
}

export interface Event {
  /** The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind */
  sourceType?: string;
  /** What happened: the watch's type and cluster, a poll's changed key, or the cron's firing */
  event?: unknown;
  /** The object or value the event is about */
  data?: unknown;
  /** When the event happened, RFC 3339 */
  timestamp?: string;
  /** For a watch, the fields that changed since the object was last seen */
  changed?: Record<string, unknown>;
  /** For a watch, the object as it was before */
  old?: unknown;
  /** For a poll, the value it read the time before */
  previous?: unknown;
}

export interface HTTPGet {
  /** Path to request */
  path: string;
  /** Port to request on */
  port: number;
  /** Host to connect to; the pod IP when unset */
  host?: string;
  /** Scheme to connect with */
  scheme?: "HTTP" | "HTTPS";
}

export interface OperationIdentity {
  /** The Operation's name */
  operationName: string;
  /** What the Operation acts on: Component, Application or None */
  operationScope: string;
  /** The Operation's parameters, with their defaults filled in. Typed at admission by the template's own schema */
  operationParams: Record<string, unknown>;
  /** When the Operation started, in RFC 3339 */
  startTime: string;
  /** The namespace the Operation is in */
  namespace: string;
}

export interface OperationTarget {
  /** The component acted on */
  componentName: string;
  /** The component's definition type */
  componentType: string;
  /** The component's properties */
  componentParams: Record<string, unknown>;
  /** The component's health in this cluster */
  status: { healthy: boolean; message: string; details: Record<string, unknown> };
  /** The component's main object as it is now */
  output: unknown;
  /** The component's other objects as they are now, by the name its template or trait gives them */
  outputs: Record<string, unknown>;
  /** Replica key, set by the replication policy */
  replicaKey: string;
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
  /** ui are the parameter's form hints, each as written after +ui: (advanced, requiresAddon=fluxcd), for the forms VelaUX draws. */
  ui?: Array<string>;
  /** removed is why the parameter is no longer accepted: it is not published, and setting it fails with this message. */
  removed?: string;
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
  /** outputs are the resources a policy reading context.artifacts renders beside output. */
  outputs?: Outputs;
  /** ctx is the shape of what output.ctx sets, read as context.custom. */
  ctx?: Record<string, unknown>;
  status?: Status;
}

export interface PolicyIdentity {
  /** The policy's name, from its spec.policies[] entry */
  policyName: string;
  /** The policy's type */
  policyType: string;
}

export interface PolicyRevisionIdentity {
  policyRevisionName: string;
  policyRevisionHash: string;
  policyRevision: number;
}

export interface PolicyTemplateContext extends AppIdentity, TenancyIdentity, DeliveryIdentity, ClusterIdentity, PublishedContext, PolicyIdentity, PolicyRevisionIdentity {
  /** The policy being rendered */
  name: string;
  /** Each component's rendered resources, by component name: ready, workload, and traits by type and resource */
  artifacts: Record<string, Record<string, unknown>>;
  /** The Application's components, as its spec writes them; for an Application-scoped policy */
  appComponents: Array<Record<string, unknown>>;
  /** The Application's workflow, as its spec writes it; for an Application-scoped policy */
  appWorkflow: unknown;
  /** The Application's policies, as its spec writes them; for an Application-scoped policy */
  appPolicies: Array<Record<string, unknown>>;
}

export type Program = Record<string, unknown>;

export interface PublishedContext {
  /** Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default */
  custom: unknown;
}

export interface Requirements {
  /** planes are planes of the cluster's blueprint, by the name each has there. */
  planes?: Array<string>;
}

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

export interface SourceTemplateContext extends AppIdentity, ClusterIdentity {
  /** The source's name in the Application */
  name: string;
}

export interface Status {
  healthy?: Expr<boolean>;
  message?: Expr<string>;
  details?: Expr<Record<string, unknown>>;
  /** kstatus, when enabled, also judges the outputs with kstatus, the readiness rules kubectl and Flux use. */
  kstatus?: Expr<{ enabled: boolean; strict?: boolean; exclude?: Array<{ output?: string; group?: string; kind?: string; name?: string }> }>;
}

export interface StepIdentity {
  /** The step being rendered */
  stepName: string;
  /** The step's definition type */
  stepType: string;
}

export interface StepRun {
  /** The step being run */
  stepName: string;
  /** The step's ID in the workflow status */
  stepSessionID: string;
}

export interface Storage {
  storageTTL?: string;
  onStaleFailure?: string;
}

export interface TenancyIdentity {
  /** The Tenant the Application's project belongs to */
  tenant: { name: string; path: Array<string>; attributes: Record<string, string> };
  /** The project the Application is in */
  project: { name: string; attributes: Record<string, string>; environments: Record<string, { namespace: string; clusters: Array<string> }> };
}

export interface Trait extends Common {
  podDisruptive?: boolean;
  /** requirements are what a cluster has to have for the definition to be used there: planes of its blueprint, by name. */
  requirements?: Requirements;
  stage?: "PreDispatch" | "DefaultDispatch" | "PostDispatch";
  appliesTo?: Array<string>;
  appliesToComponents?: Array<string>;
  conflictsWith?: Array<string>;
  workloadRefPath?: string;
  patch?: Record<string, unknown>;
  patchOutputs?: Record<string, Record<string, unknown>>;
  /** errors are why the trait refuses what a user set, in its own words. Last, so it publishes after patch, which it reads. */
  errors?: Expr<Array<string>>;
  /** legacyErrors are refusals a --legacy-* flag may let through, by the flag's name less its prefix: service-account-role-verbs. */
  legacyErrors?: Expr<Record<string, Array<string>>>;
}

export interface TraitContext extends ComponentContext, TraitIdentity {
}

export interface TraitIdentity {
  /** The trait's definition type */
  traitType: string;
}

export interface Trigger extends Base {
  /** watch is the objects the trigger watches; one of watch, poll and schedule says what it reads. */
  watch?: Record<string, unknown>;
  /** poll reads output on an interval, firing when it changes. */
  poll?: Record<string, unknown>;
  /** schedule fires on a cron schedule. */
  schedule?: Record<string, unknown>;
  /** schema is the shape of output, which an action's properties read. */
  schema?: Record<string, unknown>;
  /** fire is whether an event fires the trigger; it always does when unset. */
  fire?: Expr<boolean>;
  /** output is what the trigger hands its actions, as context.data. */
  output?: unknown;
}

export interface TriggerAction extends Base {
  /** run is the action's program: the calls it makes when a trigger fires. */
  run?: Program;
}

export interface TriggerTemplateContext extends Event {
  /** The Application whose trigger this is */
  appName: string;
  /** The Application's namespace */
  namespace: string;
}

export interface WholeParameter {
  /** type is the CUE type of the value: *#A | #B, [string]: string, {...}. */
  type: Cue;
  description?: string;
}

export interface WorkflowStep extends Base {
  /** category groups the step in a catalogue. */
  category?: string;
  /** scope is where the step may be used, such as Application. */
  scope?: string;
  /** idempotent says the step is safe to run again: doing it twice leaves what doing it once does. An Operation runs a step that is not again only when somebody forces it. */
  idempotent?: boolean;
  run?: Program;
}

export interface WorkflowstepTemplateContext extends AppIdentity, TenancyIdentity, DeliveryIdentity, PublishedContext, StepRun {
  /** The Application; read stepName for the step */
  name: string;
  /** The pass of a forEach running the step: the item and its index. Set only inside a forEach */
  each?: { item: unknown; index: number; key?: string };
}

export interface Workload {
  /** definition defaults to the resource's apiVersion and kind when they are literals. */
  definition?: { apiVersion: string; kind: string };
  type?: string;
  resource: Resource;
}

/** HTTPGetType is the built-in type HTTPGet, for a parameter. */
export const HTTPGetType: Cue<HTTPGet> = { $cue: "definition.#HTTPGet" };
