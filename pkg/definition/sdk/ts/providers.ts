// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { packageSchema, provider } from "./typed";

export namespace addon {
  export const Render = provider<{ addon: Expr<string>; version?: Expr<string>; registry?: Expr<string>; properties: Expr<Record<string, Expr<unknown>>>; skipVersionValidate?: Expr<boolean>; namespace?: Expr<string>; placement?: Expr<{ clusters?: Expr<Array<Expr<string>>>; clusterLabelSelector?: Expr<Record<string, Expr<string>>>; allowEmpty?: Expr<boolean> }>; acknowledge?: Expr<Array<Expr<string>>> }, { resolvedVersion: Expr<string>; registry: Expr<string>; application: Expr<Record<string, Expr<unknown>>>; [field: string]: unknown }>("vela/addon", "addon.#Render");
}

export namespace application {
  export type Step = { name: Expr<string>; type: Expr<string>; phase: Expr<string>; reason: Expr<string>; message: Expr<string>; [field: string]: unknown };
  export type Summary = { name: Expr<string>; namespace: Expr<string>; labels: Expr<Record<string, Expr<string>>>; phase: Expr<string>; healthy: Expr<boolean>; stale: Expr<boolean>; revision: Expr<string>; publishVersion: Expr<string>; createdAt: Expr<string>; [field: string]: unknown };
  /** #Get reads one Application: its phase, health, components and workflow. An Application that does not exist is found: false, not an error. */
  export const Get = provider<{ name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean>; components: Expr<Array<Expr<{ name: Expr<string>; type: Expr<string> }>>>; services: Expr<Array<Expr<{ name: Expr<string>; cluster: Expr<string>; namespace: Expr<string>; healthy: Expr<boolean>; message: Expr<string>; traits: Expr<Array<Expr<{ type: Expr<string>; healthy: Expr<boolean>; pending: Expr<boolean>; message: Expr<string> }>>> }>>>; workflow?: Expr<{ mode: Expr<string>; phase: Expr<string>; suspended: Expr<boolean>; terminated: Expr<boolean>; finished: Expr<boolean>; message: Expr<string>; steps: Expr<Array<Expr<{ subSteps: Expr<Array<Expr<Step>>> }>>> }> }>("vela/application", "application.#Get");
  /** #List reads the Applications of one namespace, sorted by name. */
  export const List = provider<{ namespace?: Expr<string>; labels?: Expr<Record<string, Expr<string>>> }, { applications: Expr<Array<Expr<Summary>>> }>("vela/application", "application.#List");
  /** #Revisions reads an Application's revisions, oldest first. An Application that does not exist, or has none, returns an empty list. */
  export const Revisions = provider<{ name: Expr<string>; namespace?: Expr<string> }, { revisions: Expr<Array<Expr<{ name: Expr<string>; revision: Expr<number>; publishVersion: Expr<string>; succeeded: Expr<boolean>; createdAt: Expr<string> }>>> }>("vela/application", "application.#Revisions");
  /** The definition application.#Summary of vela/application. */
  export const Summary = packageSchema("vela/application", "application.#Summary");
  /** The definition application.#Step of vela/application. */
  export const Step = packageSchema("vela/application", "application.#Step");
}

export namespace builtin {
  export const DoVar = provider<{ method?: Expr<"Get" | "Put">; path: Expr<string>; value?: Expr<unknown> }, { value: Expr<unknown> }>("vela/builtin", "builtin.#DoVar");
  export const ConditionalWait = provider<{ continue?: Expr<boolean>; message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#ConditionalWait");
  export const Suspend = provider<{ duration?: Expr<string>; message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Suspend");
  export const Break = provider<{ message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Break");
  export const Fail = provider<{ message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Fail");
  export const Message = provider<{ message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Message");
  /** The definition builtin.#Steps of vela/builtin. */
  export const Steps = packageSchema("vela/builtin", "builtin.#Steps");
}

export namespace cluster {
  export type Cluster = { name: Expr<string>; alias: Expr<string>; labels: Expr<Record<string, Expr<string>>>; accepted: Expr<boolean>; [field: string]: unknown };
  /** #Get reads one cluster KubeVela deploys to. A cluster that is not joined is found: false, not an error. Only definitions installed in vela-system may call it. */
  export const Get = provider<{ name: Expr<string> }, { found: Expr<boolean> }>("vela/cluster", "cluster.#Get");
  /** #List reads the clusters KubeVela deploys to: "local" first, then the joined ones by name. Only definitions installed in vela-system may call it. */
  export const List = provider<{ labels?: Expr<Record<string, Expr<string>>> }, { clusters: Expr<Array<Expr<Cluster>>> }>("vela/cluster", "cluster.#List");
  /** The definition cluster.#Cluster of vela/cluster. */
  export const Cluster = packageSchema("vela/cluster", "cluster.#Cluster");
}

export namespace composition {
  export type SecretData = { name: Expr<string>; data: Expr<Record<string, Expr<string>>> };
  /** #Diff names the fields of desired whose value live does not hold. Only what desired sets is compared, recursing into objects, so fields the server fills in never count as drift. Values compare by meaning: numbers whatever their spelling, strings holding JSON by what they encode, and lists in order unless sets names them. Paths the drift policy ignores are never compared. */
  export const Diff = provider<{ desired: Expr<Record<string, Expr<unknown>>>; live: Expr<unknown>; sets?: Expr<Array<Expr<string>>> }, { fields: Expr<Array<Expr<string>>> }>("vela/composition", "composition.#Diff");
  /** #Record keeps an object the composition manages outside the cluster, so a later apply, read or delete finds it through context.records. The engine writes it the moment the call is made. */
  export const Record = provider<{ kind: Expr<string>; id: Expr<Record<string, Expr<unknown>>>; fields: Expr<Record<string, Expr<unknown>>>; at?: Expr<string>; desired?: Expr<Record<string, Expr<unknown>>>; secret?: Expr<SecretData>; replaces?: Expr<{ kind: Expr<string>; id: Expr<Record<string, Expr<unknown>>> }> }, Record<string, Expr<unknown>>>("vela/composition", "composition.#Record");
  /** #Forget drops a record, as when an operation it named ended without making anything: nothing is deleted. */
  export const Forget = provider<{ kind: Expr<string>; id: Expr<Record<string, Expr<unknown>>> }, Record<string, Expr<unknown>>>("vela/composition", "composition.#Forget");
  /** #WriteSecret writes values the composition must keep but never record, such as a password an API returns once, to a Secret in the placement's namespace and cluster. The Secret is written straight to the cluster, never through the ResourceTracker, and deleted with the part. Every value written is sensitive from then on: a record, output or dispatched object holding one is refused. */
  export const WriteSecret = provider<SecretData, Record<string, Expr<unknown>>>("vela/composition", "composition.#WriteSecret");
  /** #Claim asks whether this placement may change the object of kind read at at into desired. Another placement of the same part that recorded the same object first, wanting something else, keeps it: ok is false, and this placement is held with a conflict rather than changing it back and forth. */
  export const Claim = provider<{ kind: Expr<string>; at: Expr<string>; desired: Expr<Record<string, Expr<unknown>>> }, { ok: Expr<boolean> }>("vela/composition", "composition.#Claim");
  /** #Component runs another component as part of this one: a component that renders objects is rendered and dispatched; a composition has its #apply run, its records kept under this component's. A component this one stops asking for is removed, its #delete run, in the reverse of the order they were made. outputs is there once the component has settled; healthy once its status rules say so; failed when they say it will not recover. */
  export const Component = provider<{ name: Expr<string>; type: Expr<string>; properties: Expr<Record<string, Expr<unknown>>>; outputs?: Expr<Array<Expr<{ name: Expr<string>; valueFrom: Expr<string> }>>> }, { settled?: Expr<boolean>; healthy?: Expr<boolean>; failed?: Expr<boolean>; outputs?: Expr<Record<string, Expr<unknown>>>; errs?: Expr<Array<Expr<string>>> }>("vela/composition", "composition.#Component");
  /** #Wait holds the composition unsettled until continue is true, as the workflow's #ConditionalWait holds a step: #apply is run again next reconcile, and what it has already done is not done twice. */
  export const Wait = provider<{ continue: Expr<boolean>; message?: Expr<string> }, Record<string, Expr<unknown>>>("vela/composition", "composition.#Wait");
  /** The definition composition.#SecretData of vela/composition. */
  export const SecretData = packageSchema("vela/composition", "composition.#SecretData");
  /** The definition composition.#Resource of vela/composition. */
  export const Resource = packageSchema("vela/composition", "composition.#Resource");
  /** The definition composition.#Observe of vela/composition. */
  export const Observe = packageSchema("vela/composition", "composition.#Observe");
  /** The definition composition.#Remove of vela/composition. */
  export const Remove = packageSchema("vela/composition", "composition.#Remove");
}

export namespace config {
  export type ObjectRef = { apiVersion: Expr<string>; kind: Expr<string>; name: Expr<string>; namespace?: Expr<string> };
  export type Summary = { name: Expr<string>; namespace: Expr<string>; alias: Expr<string>; description: Expr<string>; phase: Expr<string>; template: Expr<{ name: Expr<string>; namespace?: Expr<string> }>; properties: Expr<Record<string, Expr<unknown>>> };
  export type TemplateSummary = { name: Expr<string>; namespace: Expr<string>; alias: Expr<string>; description: Expr<string>; scope: Expr<string>; sensitive: Expr<boolean>; phase: Expr<string> };
  /** #Get reads one Config: its phase, its properties, and references to the objects its ConfigTemplate rendered. A Config that does not exist is found: false, not an error. A sensitive one is refused. */
  export const Get = provider<{ name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean>; message: Expr<string>; output?: Expr<ObjectRef>; outputs: Expr<Record<string, Expr<ObjectRef>>> }>("vela/config", "config.#Get");
  /** #List reads the Configs of one namespace, sorted by name. */
  export const List = provider<{ namespace?: Expr<string>; template?: Expr<string> }, { configs: Expr<Array<Expr<{ sensitive: Expr<boolean> }>>> }>("vela/config", "config.#List");
  /** #Template reads one ConfigTemplate and the schema of the properties it takes. One that does not exist is found: false, not an error. */
  export const Template = provider<{ name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean>; message: Expr<string>; schema?: Expr<Record<string, Expr<unknown>>> }>("vela/config", "config.#Template");
  /** #Templates reads the ConfigTemplates of one namespace, sorted by name: all of them in the Application's own namespace, or in one whose templates its user may list, and otherwise those in vela-system any namespace may use. */
  export const Templates = provider<{ namespace?: Expr<string> }, { templates: Expr<Array<Expr<TemplateSummary>>> }>("vela/config", "config.#Templates");
  export const CreateConfig = provider<{ name: Expr<string>; namespace: Expr<string>; template?: Expr<string>; config: Expr<Record<string, Expr<unknown>>> }, Record<string, never>>("vela/config", "config.#CreateConfig");
  export const DeleteConfig = provider<{ name: Expr<string>; namespace: Expr<string> }, Record<string, never>>("vela/config", "config.#DeleteConfig");
  /** #ReadConfig reads a config's properties, and fails when it does not exist. #Get also says whether the config exists and has been rendered. */
  export const ReadConfig = provider<{ name: Expr<string>; namespace: Expr<string> }, { config: Expr<Record<string, Expr<unknown>>> }>("vela/config", "config.#ReadConfig");
  /** #ListConfig reads the configs of one template in a namespace. #List can read those of every template, and gives the phase of each. */
  export const ListConfig = provider<{ template: Expr<string>; namespace: Expr<string> }, { configs: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }>("vela/config", "config.#ListConfig");
  /** The definition config.#Summary of vela/config. */
  export const Summary = packageSchema("vela/config", "config.#Summary");
  /** The definition config.#TemplateSummary of vela/config. */
  export const TemplateSummary = packageSchema("vela/config", "config.#TemplateSummary");
  /** The definition config.#ObjectRef of vela/config. */
  export const ObjectRef = packageSchema("vela/config", "config.#ObjectRef");
}

export namespace crate {
  export const Render = provider<{ crate: Expr<string>; registry?: Expr<string>; namespace?: Expr<string>; version?: Expr<string>; runtimeClusters?: Expr<{ clusters?: Expr<Array<Expr<string>>>; clusterLabelSelector?: Expr<Record<string, Expr<string>>>; allowEmpty?: Expr<boolean> }>; placement?: Expr<{ clusters?: Expr<Array<Expr<string>>>; clusterLabelSelector?: Expr<Record<string, Expr<string>>>; allowEmpty?: Expr<boolean> }>; parameters?: Expr<Record<string, Expr<unknown>>>; onlyLines?: Expr<Array<Expr<string>>>; skipLines?: Expr<Array<Expr<string>>>; lines?: Expr<Record<string, Expr<boolean>>>; deprecatedLines?: Expr<Record<string, Expr<string>>>; auxiliary?: Expr<boolean> }, { application: Expr<Record<string, Expr<unknown>>>; bootstrap: Expr<Array<Expr<Record<string, Expr<unknown>>>>>; [field: string]: unknown }>("vela/crate", "crate.#Render");
}

export namespace definition {
  /** The definition definition.#Parameter of vela/definition. */
  export const Parameter = packageSchema("vela/definition", "definition.#Parameter");
  /** The definition definition.#HTTPGet of vela/definition. */
  export const HTTPGet = packageSchema("vela/definition", "definition.#HTTPGet");
  /** The definition definition.#WholeParameter of vela/definition. */
  export const WholeParameter = packageSchema("vela/definition", "definition.#WholeParameter");
  /** The definition definition.#Params of vela/definition. */
  export const Params = packageSchema("vela/definition", "definition.#Params");
  /** The definition definition.#Resource of vela/definition. */
  export const Resource = packageSchema("vela/definition", "definition.#Resource");
  /** The definition definition.#Output of vela/definition. */
  export const Output = packageSchema("vela/definition", "definition.#Output");
  /** The definition definition.#Outputs of vela/definition. */
  export const Outputs = packageSchema("vela/definition", "definition.#Outputs");
  /** The definition definition.#Workload of vela/definition. */
  export const Workload = packageSchema("vela/definition", "definition.#Workload");
  /** The definition definition.#Requirements of vela/definition. */
  export const Requirements = packageSchema("vela/definition", "definition.#Requirements");
  /** The definition definition.#Status of vela/definition. */
  export const Status = packageSchema("vela/definition", "definition.#Status");
  /** The definition definition.#Program of vela/definition. */
  export const Program = packageSchema("vela/definition", "definition.#Program");
  /** The definition definition.#Context of vela/definition. */
  export const Context = packageSchema("vela/definition", "definition.#Context");
  /** The definition definition.#Base of vela/definition. */
  export const Base = packageSchema("vela/definition", "definition.#Base");
  /** The definition definition.#Common of vela/definition. */
  export const Common = packageSchema("vela/definition", "definition.#Common");
  /** The definition definition.#Component of vela/definition. */
  export const Component = packageSchema("vela/definition", "definition.#Component");
  /** The definition definition.#Trait of vela/definition. */
  export const Trait = packageSchema("vela/definition", "definition.#Trait");
  /** The definition definition.#Policy of vela/definition. */
  export const Policy = packageSchema("vela/definition", "definition.#Policy");
  /** The definition definition.#WorkflowStep of vela/definition. */
  export const WorkflowStep = packageSchema("vela/definition", "definition.#WorkflowStep");
  /** The definition definition.#Storage of vela/definition. */
  export const Storage = packageSchema("vela/definition", "definition.#Storage");
  /** The definition definition.#Trigger of vela/definition. */
  export const Trigger = packageSchema("vela/definition", "definition.#Trigger");
  /** The definition definition.#TriggerAction of vela/definition. */
  export const TriggerAction = packageSchema("vela/definition", "definition.#TriggerAction");
  /** The definition definition.#Source of vela/definition. */
  export const Source = packageSchema("vela/definition", "definition.#Source");
}

export namespace email {
  export const SendEmail = provider<{ from: Expr<{ address: Expr<string>; alias?: Expr<string>; password: Expr<string>; host: Expr<string>; port: Expr<number> }>; to: Expr<Array<Expr<string>>>; content: Expr<{ subject: Expr<string>; body: Expr<string> }> }, Record<string, never>>("vela/email", "email.#SendEmail");
}

export namespace fleet {
  export type Cluster = { name: Expr<string>; namespace: Expr<string>; labels: Expr<Record<string, Expr<string>>>; connection: Expr<string>; blueprint: Expr<{ name: Expr<string>; revision: Expr<string> }>; assignedRevision: Expr<string>; dispatchedRevision: Expr<string>; health: Expr<{ status: Expr<string>; message: Expr<string> }>; planes: Expr<Array<Expr<{ name: Expr<string>; revision: Expr<string>; phase: Expr<string>; message: Expr<string>; outputs: Expr<Record<string, Expr<string>>> }>>>; pool: Expr<string>; index?: Expr<number> };
  export type Pool = { name: Expr<string>; namespace: Expr<string>; autoscaling: Expr<boolean>; replicas: Expr<number>; current: Expr<number>; ready: Expr<number>; settled: Expr<boolean>; message: Expr<string>; members: Expr<Array<Expr<{ name: Expr<string>; index?: Expr<number>; phase: Expr<string>; message: Expr<string> }>>>; [field: string]: unknown };
  export type Rollout = { name: Expr<string>; namespace: Expr<string>; blueprint: Expr<string>; revision: Expr<string>; blueprints: Expr<Array<Expr<{ name: Expr<string>; revision: Expr<string> }>>>; phase: Expr<string>; message: Expr<string>; [field: string]: unknown };
  export type RolloutClusters = { names: Expr<Array<Expr<string>>>; clusters: Expr<Array<Expr<{ name: Expr<string>; step: Expr<string>; from: Expr<string>; to: Expr<string>; movedAt: Expr<string>; healthySince: Expr<string>; putBack: Expr<boolean>; status: Expr<string>; message: Expr<string> }>>>; [field: string]: unknown };
  /** Reads a SpokeCluster: how it is connected, what it is to run and what it runs, and how healthy that is. Not how it is reached. */
  export const GetCluster = provider<{ name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean> }>("vela/fleet", "fleet.#GetCluster");
  /** Reads the SpokeClusters of a namespace, by name. It fails rather than leave any out: there may be 500. */
  export const ListClusters = provider<{ namespace?: Expr<string>; labels?: Expr<Record<string, Expr<string>>> }, { clusters: Expr<Array<Expr<Cluster>>> }>("vela/fleet", "fleet.#ListClusters");
  /** Reads a ClusterBlueprint and what was published of it. */
  export const GetBlueprint = provider<{ name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean>; name: Expr<string>; namespace: Expr<string>; latestRevision: Expr<string>; revisions: Expr<Array<Expr<{ name: Expr<string>; version: Expr<string> }>>> }>("vela/fleet", "fleet.#GetBlueprint");
  /** The ClusterRollout that the step is of. In a step of a ClusterRollout only. */
  export const CurrentRollout = provider<Record<string, Expr<unknown>>, Rollout>("vela/fleet", "fleet.#CurrentRollout");
  /** Takes clusters of the running ClusterRollout for the step, and moves none of them. A cluster is in the first step that takes it. Asked again, a step gets those it has already. In a step of a ClusterRollout only. */
  export const SelectClusters = provider<{ matchLabels?: Expr<Record<string, Expr<string>>>; maxClusters?: Expr<number> }, RolloutClusters>("vela/fleet", "fleet.#SelectClusters");
  /** Moves clusters of the running ClusterRollout to its revision, and does not wait for them to be healthy. One whose blueprint requires another cluster that is not ready is moved once it is. It fails when one is not of the rollout. In a step of a ClusterRollout only. */
  export const MoveClusters = provider<{ clusters: Expr<Array<Expr<string>>>; timeout?: Expr<string> }, RolloutClusters>("vela/fleet", "fleet.#MoveClusters");
  /** Has the step wait until each cluster that the running ClusterRollout moved is healthy. It fails when one is not in time. In a step of a ClusterRollout only. */
  export const WaitClusters = provider<{ clusters?: Expr<Array<Expr<string>>>; timeout: Expr<string>; healthyFor?: Expr<string> }, RolloutClusters>("vela/fleet", "fleet.#WaitClusters");
  /** Selects clusters of the running ClusterRollout, moves them to its revision and has the step wait until each is healthy, a few at a time if asked. It fails when one is not in time. #SelectClusters, #MoveClusters and #WaitClusters in one. In a step of a ClusterRollout only. */
  export const RollClusters = provider<{ matchLabels?: Expr<Record<string, Expr<string>>>; maxClusters?: Expr<number>; batchSize?: Expr<number>; timeout: Expr<string>; healthyFor?: Expr<string> }, RolloutClusters>("vela/fleet", "fleet.#RollClusters");
  /** Puts back clusters that the running ClusterRollout moved, and has the step wait until each that is connected is healthy again. Where it starts others, it undoes those, the last started first, and its clusters cannot be named. In a step of a ClusterRollout only. */
  export const UndoRollout = provider<{ clusters?: Expr<Array<Expr<string>>>; timeout: Expr<string> }, RolloutClusters>("vela/fleet", "fleet.#UndoRollout");
  /** Creates a ClusterRollout, once for as long as the step runs, and does not wait for it. It moves the clusters that whoever the step runs for may update. In a step of a ClusterRollout with no targetBlueprint, that one starts it as its own. Where it has targetBlueprints and this is of none of them, nothing is started, and name is returned empty. */
  export const StartRollout = provider<{ name?: Expr<string>; namespace?: Expr<string>; blueprint: Expr<string>; revision?: Expr<string>; strategy?: Expr<string>; matchLabels?: Expr<Record<string, Expr<string>>>; breakRequirements?: Expr<boolean> }, { name: Expr<string>; namespace: Expr<string> }>("vela/fleet", "fleet.#StartRollout");
  /** Reads a ClusterRollout and how its clusters stand. */
  export const GetRollout = provider<{ name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean>; over: Expr<boolean> }>("vela/fleet", "fleet.#GetRollout");
  /** Has the step wait until a ClusterRollout has ended. It fails where the rollout failed or was rolled back, or there is none. The empty name that #StartRollout returns where it starts nothing is nothing to wait for. */
  export const WaitRollout = provider<{ name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean>; over: Expr<boolean> }>("vela/fleet", "fleet.#WaitRollout");
  /** Creates a ClusterRollout and has the step wait until it has ended. It fails where the rollout failed or was rolled back. #StartRollout and #WaitRollout in one. In a step of a ClusterRollout with no targetBlueprint, that one starts it as its own. Where it has targetBlueprints and this is of none of them, nothing is started, and found is false. */
  export const RunRollout = provider<{ name?: Expr<string>; namespace?: Expr<string>; blueprint: Expr<string>; revision?: Expr<string>; strategy?: Expr<string>; matchLabels?: Expr<Record<string, Expr<string>>>; breakRequirements?: Expr<boolean> }, { found: Expr<boolean>; over: Expr<boolean> }>("vela/fleet", "fleet.#RunRollout");
  /** Reads a ClusterPool and its members. */
  export const GetPool = provider<{ name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean> }>("vela/fleet", "fleet.#GetPool");
  /** Reads the ClusterPools of a namespace, by name. It fails rather than leave any out: there may be 500. */
  export const ListPools = provider<{ namespace?: Expr<string>; labels?: Expr<Record<string, Expr<string>>> }, { pools: Expr<Array<Expr<Pool>>> }>("vela/fleet", "fleet.#ListPools");
  /** Changes how many members a ClusterPool has, and does not wait for them. It fails where the pool is sized by its load. */
  export const ScalePool = provider<{ name: Expr<string>; namespace?: Expr<string>; replicas: Expr<number> }, { found: Expr<boolean> }>("vela/fleet", "fleet.#ScalePool");
  /** Has the step wait until every member that a ClusterPool should have is there and ready. It fails where there is no such pool. */
  export const WaitPool = provider<{ name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean> }>("vela/fleet", "fleet.#WaitPool");
  /** Changes how many members a ClusterPool has, and has the step wait until they are there and ready. #ScalePool and #WaitPool in one. */
  export const ScalePoolAndWait = provider<{ name: Expr<string>; namespace?: Expr<string>; replicas: Expr<number> }, { found: Expr<boolean> }>("vela/fleet", "fleet.#ScalePoolAndWait");
  /** Has one member of a ClusterPool go, once Applications have left it, and another take its place. It does not wait for that. A step replaces one member for what it asks, however often it runs again. */
  export const ReplaceMember = provider<{ name: Expr<string>; namespace?: Expr<string>; member?: Expr<string>; index?: Expr<number> }, { found: Expr<boolean>; member: Expr<string>; gone: Expr<boolean> }>("vela/fleet", "fleet.#ReplaceMember");
  /** Has one member of a ClusterPool go and another take its place, and has the step wait until the member is gone and every member that the pool should have is ready. #ReplaceMember and #WaitPool in one. */
  export const ReplaceMemberAndWait = provider<{ name: Expr<string>; namespace?: Expr<string>; member?: Expr<string>; index?: Expr<number> }, { found: Expr<boolean>; member: Expr<string>; gone: Expr<boolean> }>("vela/fleet", "fleet.#ReplaceMemberAndWait");
  /** The definition fleet.#Cluster of vela/fleet. */
  export const Cluster = packageSchema("vela/fleet", "fleet.#Cluster");
  /** The definition fleet.#RolloutClusters of vela/fleet. */
  export const RolloutClusters = packageSchema("vela/fleet", "fleet.#RolloutClusters");
  /** The definition fleet.#Rollout of vela/fleet. */
  export const Rollout = packageSchema("vela/fleet", "fleet.#Rollout");
  /** The definition fleet.#Pool of vela/fleet. */
  export const Pool = packageSchema("vela/fleet", "fleet.#Pool");
}

export namespace helm {
  export const Render = provider<{ chart: Expr<{ source: Expr<string>; repoURL?: Expr<string>; version?: Expr<string>; auth?: Expr<{ secretRef?: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }> }>; release?: Expr<{ name?: Expr<string>; namespace?: Expr<string> }>; values?: Expr<Record<string, Expr<unknown>>>; valuesFrom?: Expr<Array<Expr<{ kind: Expr<"Secret" | "ConfigMap">; name: Expr<string>; namespace?: Expr<string>; key?: Expr<string>; optional?: Expr<boolean> }>>>; context?: Expr<{ appName: Expr<string>; appNamespace: Expr<string>; name: Expr<string>; namespace: Expr<string>; cluster?: Expr<string> }>; options?: Expr<{ includeCRDs?: Expr<boolean>; skipTests?: Expr<boolean>; skipHooks?: Expr<boolean>; createNamespace?: Expr<boolean>; timeout?: Expr<string>; maxHistory?: Expr<number>; atomic?: Expr<boolean>; wait?: Expr<boolean>; force?: Expr<boolean>; recreatePods?: Expr<boolean>; cleanupOnFail?: Expr<boolean>; cache?: Expr<{ key?: Expr<string>; ttl?: Expr<string>; immutableTTL?: Expr<string>; mutableTTL?: Expr<string> }>; postRender?: Expr<{ cue?: Expr<{ template: Expr<string> }>; kustomize?: Expr<{ patches?: Expr<Array<Expr<unknown>>>; patchesJson6902?: Expr<Array<Expr<unknown>>>; patchesStrategicMerge?: Expr<Array<Expr<unknown>>>; images?: Expr<Array<Expr<unknown>>>; replicas?: Expr<Array<Expr<unknown>>> }> }> }> }, { resources: Expr<Array<Expr<{ apiVersion?: Expr<string>; kind?: Expr<string>; metadata?: Expr<Record<string, Expr<unknown>>>; [field: string]: unknown }>>>; notes?: Expr<string> }>("vela/helm", "helm.#Render");
}

export namespace http {
  export const HTTPDo = provider<{ method?: Expr<"GET" | "POST" | "PUT" | "DELETE">; url: Expr<string>; request?: Expr<{ timeout?: Expr<string>; body?: Expr<string>; header?: Expr<Record<string, Expr<string>>>; trailer?: Expr<Record<string, Expr<string>>>; ratelimiter?: Expr<{ limit: Expr<number>; period: Expr<string> }>; headersFromSecret?: Expr<Array<Expr<{ header: Expr<string>; secret: Expr<string>; key: Expr<string> }>>>; [field: string]: unknown }>; tls_config?: Expr<{ secret: Expr<string>; namespace?: Expr<string> }> }, { body: Expr<string>; header?: Expr<Record<string, Expr<Array<Expr<string>>>>>; trailer?: Expr<Record<string, Expr<Array<Expr<string>>>>>; statusCode: Expr<number>; [field: string]: unknown }>("vela/http", "http.#HTTPDo");
  /** The definition http.#HTTPGet of vela/http. */
  export const HTTPGet = packageSchema("vela/http", "http.#HTTPGet");
  /** The definition http.#HTTPPost of vela/http. */
  export const HTTPPost = packageSchema("vela/http", "http.#HTTPPost");
  /** The definition http.#HTTPPut of vela/http. */
  export const HTTPPut = packageSchema("vela/http", "http.#HTTPPut");
  /** The definition http.#HTTPDelete of vela/http. */
  export const HTTPDelete = packageSchema("vela/http", "http.#HTTPDelete");
}

export namespace k8s {
  /** The definition k8s.#AWSElasticBlockStoreVolumeSource of vela/k8s. */
  export const AWSElasticBlockStoreVolumeSource = packageSchema("vela/k8s", "k8s.#AWSElasticBlockStoreVolumeSource");
  /** The definition k8s.#Affinity of vela/k8s. */
  export const Affinity = packageSchema("vela/k8s", "k8s.#Affinity");
  /** The definition k8s.#AppArmorProfile of vela/k8s. */
  export const AppArmorProfile = packageSchema("vela/k8s", "k8s.#AppArmorProfile");
  /** The definition k8s.#AzureDiskVolumeSource of vela/k8s. */
  export const AzureDiskVolumeSource = packageSchema("vela/k8s", "k8s.#AzureDiskVolumeSource");
  /** The definition k8s.#AzureFileVolumeSource of vela/k8s. */
  export const AzureFileVolumeSource = packageSchema("vela/k8s", "k8s.#AzureFileVolumeSource");
  /** The definition k8s.#CSIVolumeSource of vela/k8s. */
  export const CSIVolumeSource = packageSchema("vela/k8s", "k8s.#CSIVolumeSource");
  /** The definition k8s.#Capabilities of vela/k8s. */
  export const Capabilities = packageSchema("vela/k8s", "k8s.#Capabilities");
  /** The definition k8s.#CephFSVolumeSource of vela/k8s. */
  export const CephFSVolumeSource = packageSchema("vela/k8s", "k8s.#CephFSVolumeSource");
  /** The definition k8s.#CinderVolumeSource of vela/k8s. */
  export const CinderVolumeSource = packageSchema("vela/k8s", "k8s.#CinderVolumeSource");
  /** The definition k8s.#ClientIPConfig of vela/k8s. */
  export const ClientIPConfig = packageSchema("vela/k8s", "k8s.#ClientIPConfig");
  /** The definition k8s.#ClusterTrustBundleProjection of vela/k8s. */
  export const ClusterTrustBundleProjection = packageSchema("vela/k8s", "k8s.#ClusterTrustBundleProjection");
  /** The definition k8s.#Condition of vela/k8s. */
  export const Condition = packageSchema("vela/k8s", "k8s.#Condition");
  /** The definition k8s.#ConfigMap of vela/k8s. */
  export const ConfigMap = packageSchema("vela/k8s", "k8s.#ConfigMap");
  /** The definition k8s.#ConfigMapEnvSource of vela/k8s. */
  export const ConfigMapEnvSource = packageSchema("vela/k8s", "k8s.#ConfigMapEnvSource");
  /** The definition k8s.#ConfigMapKeySelector of vela/k8s. */
  export const ConfigMapKeySelector = packageSchema("vela/k8s", "k8s.#ConfigMapKeySelector");
  /** The definition k8s.#ConfigMapProjection of vela/k8s. */
  export const ConfigMapProjection = packageSchema("vela/k8s", "k8s.#ConfigMapProjection");
  /** The definition k8s.#ConfigMapVolumeSource of vela/k8s. */
  export const ConfigMapVolumeSource = packageSchema("vela/k8s", "k8s.#ConfigMapVolumeSource");
  /** The definition k8s.#Container of vela/k8s. */
  export const Container = packageSchema("vela/k8s", "k8s.#Container");
  /** The definition k8s.#ContainerExtendedResourceRequest of vela/k8s. */
  export const ContainerExtendedResourceRequest = packageSchema("vela/k8s", "k8s.#ContainerExtendedResourceRequest");
  /** The definition k8s.#ContainerPort of vela/k8s. */
  export const ContainerPort = packageSchema("vela/k8s", "k8s.#ContainerPort");
  /** The definition k8s.#ContainerResizePolicy of vela/k8s. */
  export const ContainerResizePolicy = packageSchema("vela/k8s", "k8s.#ContainerResizePolicy");
  /** The definition k8s.#ContainerResourceMetricSource of vela/k8s. */
  export const ContainerResourceMetricSource = packageSchema("vela/k8s", "k8s.#ContainerResourceMetricSource");
  /** The definition k8s.#ContainerResourceMetricStatus of vela/k8s. */
  export const ContainerResourceMetricStatus = packageSchema("vela/k8s", "k8s.#ContainerResourceMetricStatus");
  /** The definition k8s.#ContainerRestartRule of vela/k8s. */
  export const ContainerRestartRule = packageSchema("vela/k8s", "k8s.#ContainerRestartRule");
  /** The definition k8s.#ContainerRestartRuleOnExitCodes of vela/k8s. */
  export const ContainerRestartRuleOnExitCodes = packageSchema("vela/k8s", "k8s.#ContainerRestartRuleOnExitCodes");
  /** The definition k8s.#ContainerState of vela/k8s. */
  export const ContainerState = packageSchema("vela/k8s", "k8s.#ContainerState");
  /** The definition k8s.#ContainerStateRunning of vela/k8s. */
  export const ContainerStateRunning = packageSchema("vela/k8s", "k8s.#ContainerStateRunning");
  /** The definition k8s.#ContainerStateTerminated of vela/k8s. */
  export const ContainerStateTerminated = packageSchema("vela/k8s", "k8s.#ContainerStateTerminated");
  /** The definition k8s.#ContainerStateWaiting of vela/k8s. */
  export const ContainerStateWaiting = packageSchema("vela/k8s", "k8s.#ContainerStateWaiting");
  /** The definition k8s.#ContainerStatus of vela/k8s. */
  export const ContainerStatus = packageSchema("vela/k8s", "k8s.#ContainerStatus");
  /** The definition k8s.#ContainerUser of vela/k8s. */
  export const ContainerUser = packageSchema("vela/k8s", "k8s.#ContainerUser");
  /** The definition k8s.#CronJob of vela/k8s. */
  export const CronJob = packageSchema("vela/k8s", "k8s.#CronJob");
  /** The definition k8s.#CronJobSpec of vela/k8s. */
  export const CronJobSpec = packageSchema("vela/k8s", "k8s.#CronJobSpec");
  /** The definition k8s.#CronJobStatus of vela/k8s. */
  export const CronJobStatus = packageSchema("vela/k8s", "k8s.#CronJobStatus");
  /** The definition k8s.#CrossVersionObjectReference of vela/k8s. */
  export const CrossVersionObjectReference = packageSchema("vela/k8s", "k8s.#CrossVersionObjectReference");
  /** The definition k8s.#DaemonSet of vela/k8s. */
  export const DaemonSet = packageSchema("vela/k8s", "k8s.#DaemonSet");
  /** The definition k8s.#DaemonSetCondition of vela/k8s. */
  export const DaemonSetCondition = packageSchema("vela/k8s", "k8s.#DaemonSetCondition");
  /** The definition k8s.#DaemonSetSpec of vela/k8s. */
  export const DaemonSetSpec = packageSchema("vela/k8s", "k8s.#DaemonSetSpec");
  /** The definition k8s.#DaemonSetStatus of vela/k8s. */
  export const DaemonSetStatus = packageSchema("vela/k8s", "k8s.#DaemonSetStatus");
  /** The definition k8s.#DaemonSetUpdateStrategy of vela/k8s. */
  export const DaemonSetUpdateStrategy = packageSchema("vela/k8s", "k8s.#DaemonSetUpdateStrategy");
  /** The definition k8s.#Deployment of vela/k8s. */
  export const Deployment = packageSchema("vela/k8s", "k8s.#Deployment");
  /** The definition k8s.#DeploymentCondition of vela/k8s. */
  export const DeploymentCondition = packageSchema("vela/k8s", "k8s.#DeploymentCondition");
  /** The definition k8s.#DeploymentSpec of vela/k8s. */
  export const DeploymentSpec = packageSchema("vela/k8s", "k8s.#DeploymentSpec");
  /** The definition k8s.#DeploymentStatus of vela/k8s. */
  export const DeploymentStatus = packageSchema("vela/k8s", "k8s.#DeploymentStatus");
  /** The definition k8s.#DeploymentStrategy of vela/k8s. */
  export const DeploymentStrategy = packageSchema("vela/k8s", "k8s.#DeploymentStrategy");
  /** The definition k8s.#DownwardAPIProjection of vela/k8s. */
  export const DownwardAPIProjection = packageSchema("vela/k8s", "k8s.#DownwardAPIProjection");
  /** The definition k8s.#DownwardAPIVolumeFile of vela/k8s. */
  export const DownwardAPIVolumeFile = packageSchema("vela/k8s", "k8s.#DownwardAPIVolumeFile");
  /** The definition k8s.#DownwardAPIVolumeSource of vela/k8s. */
  export const DownwardAPIVolumeSource = packageSchema("vela/k8s", "k8s.#DownwardAPIVolumeSource");
  /** The definition k8s.#EmptyDirVolumeSource of vela/k8s. */
  export const EmptyDirVolumeSource = packageSchema("vela/k8s", "k8s.#EmptyDirVolumeSource");
  /** The definition k8s.#EnvFromSource of vela/k8s. */
  export const EnvFromSource = packageSchema("vela/k8s", "k8s.#EnvFromSource");
  /** The definition k8s.#EnvVar of vela/k8s. */
  export const EnvVar = packageSchema("vela/k8s", "k8s.#EnvVar");
  /** The definition k8s.#EnvVarSource of vela/k8s. */
  export const EnvVarSource = packageSchema("vela/k8s", "k8s.#EnvVarSource");
  /** The definition k8s.#EphemeralContainer of vela/k8s. */
  export const EphemeralContainer = packageSchema("vela/k8s", "k8s.#EphemeralContainer");
  /** The definition k8s.#EphemeralContainerCommon of vela/k8s. */
  export const EphemeralContainerCommon = packageSchema("vela/k8s", "k8s.#EphemeralContainerCommon");
  /** The definition k8s.#EphemeralVolumeSource of vela/k8s. */
  export const EphemeralVolumeSource = packageSchema("vela/k8s", "k8s.#EphemeralVolumeSource");
  /** The definition k8s.#EvictionResponder of vela/k8s. */
  export const EvictionResponder = packageSchema("vela/k8s", "k8s.#EvictionResponder");
  /** The definition k8s.#ExecAction of vela/k8s. */
  export const ExecAction = packageSchema("vela/k8s", "k8s.#ExecAction");
  /** The definition k8s.#ExternalMetricSource of vela/k8s. */
  export const ExternalMetricSource = packageSchema("vela/k8s", "k8s.#ExternalMetricSource");
  /** The definition k8s.#ExternalMetricStatus of vela/k8s. */
  export const ExternalMetricStatus = packageSchema("vela/k8s", "k8s.#ExternalMetricStatus");
  /** The definition k8s.#FCVolumeSource of vela/k8s. */
  export const FCVolumeSource = packageSchema("vela/k8s", "k8s.#FCVolumeSource");
  /** The definition k8s.#FieldsV1 of vela/k8s. */
  export const FieldsV1 = packageSchema("vela/k8s", "k8s.#FieldsV1");
  /** The definition k8s.#FileKeySelector of vela/k8s. */
  export const FileKeySelector = packageSchema("vela/k8s", "k8s.#FileKeySelector");
  /** The definition k8s.#FlexVolumeSource of vela/k8s. */
  export const FlexVolumeSource = packageSchema("vela/k8s", "k8s.#FlexVolumeSource");
  /** The definition k8s.#FlockerVolumeSource of vela/k8s. */
  export const FlockerVolumeSource = packageSchema("vela/k8s", "k8s.#FlockerVolumeSource");
  /** The definition k8s.#GCEPersistentDiskVolumeSource of vela/k8s. */
  export const GCEPersistentDiskVolumeSource = packageSchema("vela/k8s", "k8s.#GCEPersistentDiskVolumeSource");
  /** The definition k8s.#GRPCAction of vela/k8s. */
  export const GRPCAction = packageSchema("vela/k8s", "k8s.#GRPCAction");
  /** The definition k8s.#GitRepoVolumeSource of vela/k8s. */
  export const GitRepoVolumeSource = packageSchema("vela/k8s", "k8s.#GitRepoVolumeSource");
  /** The definition k8s.#GlusterfsVolumeSource of vela/k8s. */
  export const GlusterfsVolumeSource = packageSchema("vela/k8s", "k8s.#GlusterfsVolumeSource");
  /** The definition k8s.#HPAScalingPolicy of vela/k8s. */
  export const HPAScalingPolicy = packageSchema("vela/k8s", "k8s.#HPAScalingPolicy");
  /** The definition k8s.#HPAScalingRules of vela/k8s. */
  export const HPAScalingRules = packageSchema("vela/k8s", "k8s.#HPAScalingRules");
  /** The definition k8s.#HTTPGetAction of vela/k8s. */
  export const HTTPGetAction = packageSchema("vela/k8s", "k8s.#HTTPGetAction");
  /** The definition k8s.#HTTPHeader of vela/k8s. */
  export const HTTPHeader = packageSchema("vela/k8s", "k8s.#HTTPHeader");
  /** The definition k8s.#HTTPIngressPath of vela/k8s. */
  export const HTTPIngressPath = packageSchema("vela/k8s", "k8s.#HTTPIngressPath");
  /** The definition k8s.#HTTPIngressRuleValue of vela/k8s. */
  export const HTTPIngressRuleValue = packageSchema("vela/k8s", "k8s.#HTTPIngressRuleValue");
  /** The definition k8s.#HorizontalPodAutoscaler of vela/k8s. */
  export const HorizontalPodAutoscaler = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscaler");
  /** The definition k8s.#HorizontalPodAutoscalerBehavior of vela/k8s. */
  export const HorizontalPodAutoscalerBehavior = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerBehavior");
  /** The definition k8s.#HorizontalPodAutoscalerCondition of vela/k8s. */
  export const HorizontalPodAutoscalerCondition = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerCondition");
  /** The definition k8s.#HorizontalPodAutoscalerSpec of vela/k8s. */
  export const HorizontalPodAutoscalerSpec = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerSpec");
  /** The definition k8s.#HorizontalPodAutoscalerStatus of vela/k8s. */
  export const HorizontalPodAutoscalerStatus = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerStatus");
  /** The definition k8s.#HostAlias of vela/k8s. */
  export const HostAlias = packageSchema("vela/k8s", "k8s.#HostAlias");
  /** The definition k8s.#HostIP of vela/k8s. */
  export const HostIP = packageSchema("vela/k8s", "k8s.#HostIP");
  /** The definition k8s.#HostPathVolumeSource of vela/k8s. */
  export const HostPathVolumeSource = packageSchema("vela/k8s", "k8s.#HostPathVolumeSource");
  /** The definition k8s.#ISCSIVolumeSource of vela/k8s. */
  export const ISCSIVolumeSource = packageSchema("vela/k8s", "k8s.#ISCSIVolumeSource");
  /** The definition k8s.#ImageVolumeSource of vela/k8s. */
  export const ImageVolumeSource = packageSchema("vela/k8s", "k8s.#ImageVolumeSource");
  /** The definition k8s.#ImageVolumeStatus of vela/k8s. */
  export const ImageVolumeStatus = packageSchema("vela/k8s", "k8s.#ImageVolumeStatus");
  /** The definition k8s.#Ingress of vela/k8s. */
  export const Ingress = packageSchema("vela/k8s", "k8s.#Ingress");
  /** The definition k8s.#IngressBackend of vela/k8s. */
  export const IngressBackend = packageSchema("vela/k8s", "k8s.#IngressBackend");
  /** The definition k8s.#IngressLoadBalancerIngress of vela/k8s. */
  export const IngressLoadBalancerIngress = packageSchema("vela/k8s", "k8s.#IngressLoadBalancerIngress");
  /** The definition k8s.#IngressLoadBalancerStatus of vela/k8s. */
  export const IngressLoadBalancerStatus = packageSchema("vela/k8s", "k8s.#IngressLoadBalancerStatus");
  /** The definition k8s.#IngressPortStatus of vela/k8s. */
  export const IngressPortStatus = packageSchema("vela/k8s", "k8s.#IngressPortStatus");
  /** The definition k8s.#IngressRule of vela/k8s. */
  export const IngressRule = packageSchema("vela/k8s", "k8s.#IngressRule");
  /** The definition k8s.#IngressRuleValue of vela/k8s. */
  export const IngressRuleValue = packageSchema("vela/k8s", "k8s.#IngressRuleValue");
  /** The definition k8s.#IngressServiceBackend of vela/k8s. */
  export const IngressServiceBackend = packageSchema("vela/k8s", "k8s.#IngressServiceBackend");
  /** The definition k8s.#IngressSpec of vela/k8s. */
  export const IngressSpec = packageSchema("vela/k8s", "k8s.#IngressSpec");
  /** The definition k8s.#IngressStatus of vela/k8s. */
  export const IngressStatus = packageSchema("vela/k8s", "k8s.#IngressStatus");
  /** The definition k8s.#IngressTLS of vela/k8s. */
  export const IngressTLS = packageSchema("vela/k8s", "k8s.#IngressTLS");
  /** The definition k8s.#Job of vela/k8s. */
  export const Job = packageSchema("vela/k8s", "k8s.#Job");
  /** The definition k8s.#JobCondition of vela/k8s. */
  export const JobCondition = packageSchema("vela/k8s", "k8s.#JobCondition");
  /** The definition k8s.#JobSchedulingConfiguration of vela/k8s. */
  export const JobSchedulingConfiguration = packageSchema("vela/k8s", "k8s.#JobSchedulingConfiguration");
  /** The definition k8s.#JobSpec of vela/k8s. */
  export const JobSpec = packageSchema("vela/k8s", "k8s.#JobSpec");
  /** The definition k8s.#JobStatus of vela/k8s. */
  export const JobStatus = packageSchema("vela/k8s", "k8s.#JobStatus");
  /** The definition k8s.#JobTemplateSpec of vela/k8s. */
  export const JobTemplateSpec = packageSchema("vela/k8s", "k8s.#JobTemplateSpec");
  /** The definition k8s.#KeyToPath of vela/k8s. */
  export const KeyToPath = packageSchema("vela/k8s", "k8s.#KeyToPath");
  /** The definition k8s.#LabelSelector of vela/k8s. */
  export const LabelSelector = packageSchema("vela/k8s", "k8s.#LabelSelector");
  /** The definition k8s.#LabelSelectorRequirement of vela/k8s. */
  export const LabelSelectorRequirement = packageSchema("vela/k8s", "k8s.#LabelSelectorRequirement");
  /** The definition k8s.#Lifecycle of vela/k8s. */
  export const Lifecycle = packageSchema("vela/k8s", "k8s.#Lifecycle");
  /** The definition k8s.#LifecycleHandler of vela/k8s. */
  export const LifecycleHandler = packageSchema("vela/k8s", "k8s.#LifecycleHandler");
  /** The definition k8s.#LinuxContainerUser of vela/k8s. */
  export const LinuxContainerUser = packageSchema("vela/k8s", "k8s.#LinuxContainerUser");
  /** The definition k8s.#LoadBalancerIngress of vela/k8s. */
  export const LoadBalancerIngress = packageSchema("vela/k8s", "k8s.#LoadBalancerIngress");
  /** The definition k8s.#LoadBalancerStatus of vela/k8s. */
  export const LoadBalancerStatus = packageSchema("vela/k8s", "k8s.#LoadBalancerStatus");
  /** The definition k8s.#LocalObjectReference of vela/k8s. */
  export const LocalObjectReference = packageSchema("vela/k8s", "k8s.#LocalObjectReference");
  /** The definition k8s.#ManagedFieldsEntry of vela/k8s. */
  export const ManagedFieldsEntry = packageSchema("vela/k8s", "k8s.#ManagedFieldsEntry");
  /** The definition k8s.#MetricIdentifier of vela/k8s. */
  export const MetricIdentifier = packageSchema("vela/k8s", "k8s.#MetricIdentifier");
  /** The definition k8s.#MetricSpec of vela/k8s. */
  export const MetricSpec = packageSchema("vela/k8s", "k8s.#MetricSpec");
  /** The definition k8s.#MetricStatus of vela/k8s. */
  export const MetricStatus = packageSchema("vela/k8s", "k8s.#MetricStatus");
  /** The definition k8s.#MetricTarget of vela/k8s. */
  export const MetricTarget = packageSchema("vela/k8s", "k8s.#MetricTarget");
  /** The definition k8s.#MetricValueStatus of vela/k8s. */
  export const MetricValueStatus = packageSchema("vela/k8s", "k8s.#MetricValueStatus");
  /** The definition k8s.#ModifyVolumeStatus of vela/k8s. */
  export const ModifyVolumeStatus = packageSchema("vela/k8s", "k8s.#ModifyVolumeStatus");
  /** The definition k8s.#NFSVolumeSource of vela/k8s. */
  export const NFSVolumeSource = packageSchema("vela/k8s", "k8s.#NFSVolumeSource");
  /** The definition k8s.#NodeAffinity of vela/k8s. */
  export const NodeAffinity = packageSchema("vela/k8s", "k8s.#NodeAffinity");
  /** The definition k8s.#NodeAllocatableMappedResources of vela/k8s. */
  export const NodeAllocatableMappedResources = packageSchema("vela/k8s", "k8s.#NodeAllocatableMappedResources");
  /** The definition k8s.#NodeAllocatableOverheadResources of vela/k8s. */
  export const NodeAllocatableOverheadResources = packageSchema("vela/k8s", "k8s.#NodeAllocatableOverheadResources");
  /** The definition k8s.#NodeAllocatableResourceClaimStatus of vela/k8s. */
  export const NodeAllocatableResourceClaimStatus = packageSchema("vela/k8s", "k8s.#NodeAllocatableResourceClaimStatus");
  /** The definition k8s.#NodeSelector of vela/k8s. */
  export const NodeSelector = packageSchema("vela/k8s", "k8s.#NodeSelector");
  /** The definition k8s.#NodeSelectorRequirement of vela/k8s. */
  export const NodeSelectorRequirement = packageSchema("vela/k8s", "k8s.#NodeSelectorRequirement");
  /** The definition k8s.#NodeSelectorTerm of vela/k8s. */
  export const NodeSelectorTerm = packageSchema("vela/k8s", "k8s.#NodeSelectorTerm");
  /** The definition k8s.#ObjectFieldSelector of vela/k8s. */
  export const ObjectFieldSelector = packageSchema("vela/k8s", "k8s.#ObjectFieldSelector");
  /** The definition k8s.#ObjectMeta of vela/k8s. */
  export const ObjectMeta = packageSchema("vela/k8s", "k8s.#ObjectMeta");
  /** The definition k8s.#ObjectMetricSource of vela/k8s. */
  export const ObjectMetricSource = packageSchema("vela/k8s", "k8s.#ObjectMetricSource");
  /** The definition k8s.#ObjectMetricStatus of vela/k8s. */
  export const ObjectMetricStatus = packageSchema("vela/k8s", "k8s.#ObjectMetricStatus");
  /** The definition k8s.#ObjectReference of vela/k8s. */
  export const ObjectReference = packageSchema("vela/k8s", "k8s.#ObjectReference");
  /** The definition k8s.#OwnerReference of vela/k8s. */
  export const OwnerReference = packageSchema("vela/k8s", "k8s.#OwnerReference");
  /** The definition k8s.#PersistentVolumeClaim of vela/k8s. */
  export const PersistentVolumeClaim = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaim");
  /** The definition k8s.#PersistentVolumeClaimCondition of vela/k8s. */
  export const PersistentVolumeClaimCondition = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimCondition");
  /** The definition k8s.#PersistentVolumeClaimSpec of vela/k8s. */
  export const PersistentVolumeClaimSpec = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimSpec");
  /** The definition k8s.#PersistentVolumeClaimStatus of vela/k8s. */
  export const PersistentVolumeClaimStatus = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimStatus");
  /** The definition k8s.#PersistentVolumeClaimTemplate of vela/k8s. */
  export const PersistentVolumeClaimTemplate = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimTemplate");
  /** The definition k8s.#PersistentVolumeClaimVolumeSource of vela/k8s. */
  export const PersistentVolumeClaimVolumeSource = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimVolumeSource");
  /** The definition k8s.#PhotonPersistentDiskVolumeSource of vela/k8s. */
  export const PhotonPersistentDiskVolumeSource = packageSchema("vela/k8s", "k8s.#PhotonPersistentDiskVolumeSource");
  /** The definition k8s.#Pod of vela/k8s. */
  export const Pod = packageSchema("vela/k8s", "k8s.#Pod");
  /** The definition k8s.#PodAffinity of vela/k8s. */
  export const PodAffinity = packageSchema("vela/k8s", "k8s.#PodAffinity");
  /** The definition k8s.#PodAffinityTerm of vela/k8s. */
  export const PodAffinityTerm = packageSchema("vela/k8s", "k8s.#PodAffinityTerm");
  /** The definition k8s.#PodAntiAffinity of vela/k8s. */
  export const PodAntiAffinity = packageSchema("vela/k8s", "k8s.#PodAntiAffinity");
  /** The definition k8s.#PodCertificateProjection of vela/k8s. */
  export const PodCertificateProjection = packageSchema("vela/k8s", "k8s.#PodCertificateProjection");
  /** The definition k8s.#PodCondition of vela/k8s. */
  export const PodCondition = packageSchema("vela/k8s", "k8s.#PodCondition");
  /** The definition k8s.#PodDNSConfig of vela/k8s. */
  export const PodDNSConfig = packageSchema("vela/k8s", "k8s.#PodDNSConfig");
  /** The definition k8s.#PodDNSConfigOption of vela/k8s. */
  export const PodDNSConfigOption = packageSchema("vela/k8s", "k8s.#PodDNSConfigOption");
  /** The definition k8s.#PodExtendedResourceClaimStatus of vela/k8s. */
  export const PodExtendedResourceClaimStatus = packageSchema("vela/k8s", "k8s.#PodExtendedResourceClaimStatus");
  /** The definition k8s.#PodFailurePolicy of vela/k8s. */
  export const PodFailurePolicy = packageSchema("vela/k8s", "k8s.#PodFailurePolicy");
  /** The definition k8s.#PodFailurePolicyOnExitCodesRequirement of vela/k8s. */
  export const PodFailurePolicyOnExitCodesRequirement = packageSchema("vela/k8s", "k8s.#PodFailurePolicyOnExitCodesRequirement");
  /** The definition k8s.#PodFailurePolicyOnPodConditionsPattern of vela/k8s. */
  export const PodFailurePolicyOnPodConditionsPattern = packageSchema("vela/k8s", "k8s.#PodFailurePolicyOnPodConditionsPattern");
  /** The definition k8s.#PodFailurePolicyRule of vela/k8s. */
  export const PodFailurePolicyRule = packageSchema("vela/k8s", "k8s.#PodFailurePolicyRule");
  /** The definition k8s.#PodIP of vela/k8s. */
  export const PodIP = packageSchema("vela/k8s", "k8s.#PodIP");
  /** The definition k8s.#PodOS of vela/k8s. */
  export const PodOS = packageSchema("vela/k8s", "k8s.#PodOS");
  /** The definition k8s.#PodReadinessGate of vela/k8s. */
  export const PodReadinessGate = packageSchema("vela/k8s", "k8s.#PodReadinessGate");
  /** The definition k8s.#PodResourceClaim of vela/k8s. */
  export const PodResourceClaim = packageSchema("vela/k8s", "k8s.#PodResourceClaim");
  /** The definition k8s.#PodResourceClaimStatus of vela/k8s. */
  export const PodResourceClaimStatus = packageSchema("vela/k8s", "k8s.#PodResourceClaimStatus");
  /** The definition k8s.#PodSchedulingGate of vela/k8s. */
  export const PodSchedulingGate = packageSchema("vela/k8s", "k8s.#PodSchedulingGate");
  /** The definition k8s.#PodSchedulingGroup of vela/k8s. */
  export const PodSchedulingGroup = packageSchema("vela/k8s", "k8s.#PodSchedulingGroup");
  /** The definition k8s.#PodSecurityContext of vela/k8s. */
  export const PodSecurityContext = packageSchema("vela/k8s", "k8s.#PodSecurityContext");
  /** The definition k8s.#PodSpec of vela/k8s. */
  export const PodSpec = packageSchema("vela/k8s", "k8s.#PodSpec");
  /** The definition k8s.#PodStatus of vela/k8s. */
  export const PodStatus = packageSchema("vela/k8s", "k8s.#PodStatus");
  /** The definition k8s.#PodTemplateSpec of vela/k8s. */
  export const PodTemplateSpec = packageSchema("vela/k8s", "k8s.#PodTemplateSpec");
  /** The definition k8s.#PodVolumeHealth of vela/k8s. */
  export const PodVolumeHealth = packageSchema("vela/k8s", "k8s.#PodVolumeHealth");
  /** The definition k8s.#PodsMetricSource of vela/k8s. */
  export const PodsMetricSource = packageSchema("vela/k8s", "k8s.#PodsMetricSource");
  /** The definition k8s.#PodsMetricStatus of vela/k8s. */
  export const PodsMetricStatus = packageSchema("vela/k8s", "k8s.#PodsMetricStatus");
  /** The definition k8s.#PortStatus of vela/k8s. */
  export const PortStatus = packageSchema("vela/k8s", "k8s.#PortStatus");
  /** The definition k8s.#PortworxVolumeSource of vela/k8s. */
  export const PortworxVolumeSource = packageSchema("vela/k8s", "k8s.#PortworxVolumeSource");
  /** The definition k8s.#PreferredSchedulingTerm of vela/k8s. */
  export const PreferredSchedulingTerm = packageSchema("vela/k8s", "k8s.#PreferredSchedulingTerm");
  /** The definition k8s.#Probe of vela/k8s. */
  export const Probe = packageSchema("vela/k8s", "k8s.#Probe");
  /** The definition k8s.#ProbeHandler of vela/k8s. */
  export const ProbeHandler = packageSchema("vela/k8s", "k8s.#ProbeHandler");
  /** The definition k8s.#ProjectedVolumeSource of vela/k8s. */
  export const ProjectedVolumeSource = packageSchema("vela/k8s", "k8s.#ProjectedVolumeSource");
  /** The definition k8s.#QuobyteVolumeSource of vela/k8s. */
  export const QuobyteVolumeSource = packageSchema("vela/k8s", "k8s.#QuobyteVolumeSource");
  /** The definition k8s.#RBDVolumeSource of vela/k8s. */
  export const RBDVolumeSource = packageSchema("vela/k8s", "k8s.#RBDVolumeSource");
  /** The definition k8s.#ResourceClaim of vela/k8s. */
  export const ResourceClaim = packageSchema("vela/k8s", "k8s.#ResourceClaim");
  /** The definition k8s.#ResourceFieldSelector of vela/k8s. */
  export const ResourceFieldSelector = packageSchema("vela/k8s", "k8s.#ResourceFieldSelector");
  /** The definition k8s.#ResourceHealth of vela/k8s. */
  export const ResourceHealth = packageSchema("vela/k8s", "k8s.#ResourceHealth");
  /** The definition k8s.#ResourceMetricSource of vela/k8s. */
  export const ResourceMetricSource = packageSchema("vela/k8s", "k8s.#ResourceMetricSource");
  /** The definition k8s.#ResourceMetricStatus of vela/k8s. */
  export const ResourceMetricStatus = packageSchema("vela/k8s", "k8s.#ResourceMetricStatus");
  /** The definition k8s.#ResourceRequirements of vela/k8s. */
  export const ResourceRequirements = packageSchema("vela/k8s", "k8s.#ResourceRequirements");
  /** The definition k8s.#ResourceStatus of vela/k8s. */
  export const ResourceStatus = packageSchema("vela/k8s", "k8s.#ResourceStatus");
  /** The definition k8s.#RollingUpdateDaemonSet of vela/k8s. */
  export const RollingUpdateDaemonSet = packageSchema("vela/k8s", "k8s.#RollingUpdateDaemonSet");
  /** The definition k8s.#RollingUpdateDeployment of vela/k8s. */
  export const RollingUpdateDeployment = packageSchema("vela/k8s", "k8s.#RollingUpdateDeployment");
  /** The definition k8s.#RollingUpdateStatefulSetStrategy of vela/k8s. */
  export const RollingUpdateStatefulSetStrategy = packageSchema("vela/k8s", "k8s.#RollingUpdateStatefulSetStrategy");
  /** The definition k8s.#SELinuxOptions of vela/k8s. */
  export const SELinuxOptions = packageSchema("vela/k8s", "k8s.#SELinuxOptions");
  /** The definition k8s.#ScaleIOVolumeSource of vela/k8s. */
  export const ScaleIOVolumeSource = packageSchema("vela/k8s", "k8s.#ScaleIOVolumeSource");
  /** The definition k8s.#SeccompProfile of vela/k8s. */
  export const SeccompProfile = packageSchema("vela/k8s", "k8s.#SeccompProfile");
  /** The definition k8s.#Secret of vela/k8s. */
  export const Secret = packageSchema("vela/k8s", "k8s.#Secret");
  /** The definition k8s.#SecretEnvSource of vela/k8s. */
  export const SecretEnvSource = packageSchema("vela/k8s", "k8s.#SecretEnvSource");
  /** The definition k8s.#SecretKeySelector of vela/k8s. */
  export const SecretKeySelector = packageSchema("vela/k8s", "k8s.#SecretKeySelector");
  /** The definition k8s.#SecretProjection of vela/k8s. */
  export const SecretProjection = packageSchema("vela/k8s", "k8s.#SecretProjection");
  /** The definition k8s.#SecretVolumeSource of vela/k8s. */
  export const SecretVolumeSource = packageSchema("vela/k8s", "k8s.#SecretVolumeSource");
  /** The definition k8s.#SecurityContext of vela/k8s. */
  export const SecurityContext = packageSchema("vela/k8s", "k8s.#SecurityContext");
  /** The definition k8s.#Service of vela/k8s. */
  export const Service = packageSchema("vela/k8s", "k8s.#Service");
  /** The definition k8s.#ServiceAccountTokenProjection of vela/k8s. */
  export const ServiceAccountTokenProjection = packageSchema("vela/k8s", "k8s.#ServiceAccountTokenProjection");
  /** The definition k8s.#ServiceBackendPort of vela/k8s. */
  export const ServiceBackendPort = packageSchema("vela/k8s", "k8s.#ServiceBackendPort");
  /** The definition k8s.#ServicePort of vela/k8s. */
  export const ServicePort = packageSchema("vela/k8s", "k8s.#ServicePort");
  /** The definition k8s.#ServiceSpec of vela/k8s. */
  export const ServiceSpec = packageSchema("vela/k8s", "k8s.#ServiceSpec");
  /** The definition k8s.#ServiceStatus of vela/k8s. */
  export const ServiceStatus = packageSchema("vela/k8s", "k8s.#ServiceStatus");
  /** The definition k8s.#SessionAffinityConfig of vela/k8s. */
  export const SessionAffinityConfig = packageSchema("vela/k8s", "k8s.#SessionAffinityConfig");
  /** The definition k8s.#SleepAction of vela/k8s. */
  export const SleepAction = packageSchema("vela/k8s", "k8s.#SleepAction");
  /** The definition k8s.#StatefulSet of vela/k8s. */
  export const StatefulSet = packageSchema("vela/k8s", "k8s.#StatefulSet");
  /** The definition k8s.#StatefulSetCondition of vela/k8s. */
  export const StatefulSetCondition = packageSchema("vela/k8s", "k8s.#StatefulSetCondition");
  /** The definition k8s.#StatefulSetOrdinals of vela/k8s. */
  export const StatefulSetOrdinals = packageSchema("vela/k8s", "k8s.#StatefulSetOrdinals");
  /** The definition k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy of vela/k8s. */
  export const StatefulSetPersistentVolumeClaimRetentionPolicy = packageSchema("vela/k8s", "k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy");
  /** The definition k8s.#StatefulSetSpec of vela/k8s. */
  export const StatefulSetSpec = packageSchema("vela/k8s", "k8s.#StatefulSetSpec");
  /** The definition k8s.#StatefulSetStatus of vela/k8s. */
  export const StatefulSetStatus = packageSchema("vela/k8s", "k8s.#StatefulSetStatus");
  /** The definition k8s.#StatefulSetUpdateStrategy of vela/k8s. */
  export const StatefulSetUpdateStrategy = packageSchema("vela/k8s", "k8s.#StatefulSetUpdateStrategy");
  /** The definition k8s.#StorageOSVolumeSource of vela/k8s. */
  export const StorageOSVolumeSource = packageSchema("vela/k8s", "k8s.#StorageOSVolumeSource");
  /** The definition k8s.#SuccessPolicy of vela/k8s. */
  export const SuccessPolicy = packageSchema("vela/k8s", "k8s.#SuccessPolicy");
  /** The definition k8s.#SuccessPolicyRule of vela/k8s. */
  export const SuccessPolicyRule = packageSchema("vela/k8s", "k8s.#SuccessPolicyRule");
  /** The definition k8s.#Sysctl of vela/k8s. */
  export const Sysctl = packageSchema("vela/k8s", "k8s.#Sysctl");
  /** The definition k8s.#TCPSocketAction of vela/k8s. */
  export const TCPSocketAction = packageSchema("vela/k8s", "k8s.#TCPSocketAction");
  /** The definition k8s.#Toleration of vela/k8s. */
  export const Toleration = packageSchema("vela/k8s", "k8s.#Toleration");
  /** The definition k8s.#TopologyConstraint of vela/k8s. */
  export const TopologyConstraint = packageSchema("vela/k8s", "k8s.#TopologyConstraint");
  /** The definition k8s.#TopologySpreadConstraint of vela/k8s. */
  export const TopologySpreadConstraint = packageSchema("vela/k8s", "k8s.#TopologySpreadConstraint");
  /** The definition k8s.#TypeMeta of vela/k8s. */
  export const TypeMeta = packageSchema("vela/k8s", "k8s.#TypeMeta");
  /** The definition k8s.#TypedLocalObjectReference of vela/k8s. */
  export const TypedLocalObjectReference = packageSchema("vela/k8s", "k8s.#TypedLocalObjectReference");
  /** The definition k8s.#TypedObjectReference of vela/k8s. */
  export const TypedObjectReference = packageSchema("vela/k8s", "k8s.#TypedObjectReference");
  /** The definition k8s.#UncountedTerminatedPods of vela/k8s. */
  export const UncountedTerminatedPods = packageSchema("vela/k8s", "k8s.#UncountedTerminatedPods");
  /** The definition k8s.#Volume of vela/k8s. */
  export const Volume = packageSchema("vela/k8s", "k8s.#Volume");
  /** The definition k8s.#VolumeDevice of vela/k8s. */
  export const VolumeDevice = packageSchema("vela/k8s", "k8s.#VolumeDevice");
  /** The definition k8s.#VolumeHealthCondition of vela/k8s. */
  export const VolumeHealthCondition = packageSchema("vela/k8s", "k8s.#VolumeHealthCondition");
  /** The definition k8s.#VolumeHealthStatus of vela/k8s. */
  export const VolumeHealthStatus = packageSchema("vela/k8s", "k8s.#VolumeHealthStatus");
  /** The definition k8s.#VolumeMount of vela/k8s. */
  export const VolumeMount = packageSchema("vela/k8s", "k8s.#VolumeMount");
  /** The definition k8s.#VolumeMountStatus of vela/k8s. */
  export const VolumeMountStatus = packageSchema("vela/k8s", "k8s.#VolumeMountStatus");
  /** The definition k8s.#VolumeProjection of vela/k8s. */
  export const VolumeProjection = packageSchema("vela/k8s", "k8s.#VolumeProjection");
  /** The definition k8s.#VolumeResourceRequirements of vela/k8s. */
  export const VolumeResourceRequirements = packageSchema("vela/k8s", "k8s.#VolumeResourceRequirements");
  /** The definition k8s.#VolumeSource of vela/k8s. */
  export const VolumeSource = packageSchema("vela/k8s", "k8s.#VolumeSource");
  /** The definition k8s.#VolumeStatus of vela/k8s. */
  export const VolumeStatus = packageSchema("vela/k8s", "k8s.#VolumeStatus");
  /** The definition k8s.#VsphereVirtualDiskVolumeSource of vela/k8s. */
  export const VsphereVirtualDiskVolumeSource = packageSchema("vela/k8s", "k8s.#VsphereVirtualDiskVolumeSource");
  /** The definition k8s.#WeightedPodAffinityTerm of vela/k8s. */
  export const WeightedPodAffinityTerm = packageSchema("vela/k8s", "k8s.#WeightedPodAffinityTerm");
  /** The definition k8s.#WindowsSecurityContextOptions of vela/k8s. */
  export const WindowsSecurityContextOptions = packageSchema("vela/k8s", "k8s.#WindowsSecurityContextOptions");
  /** The definition k8s.#WorkloadPodGroupAllDisruptionMode of vela/k8s. */
  export const WorkloadPodGroupAllDisruptionMode = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupAllDisruptionMode");
  /** The definition k8s.#WorkloadPodGroupBasicSchedulingPolicy of vela/k8s. */
  export const WorkloadPodGroupBasicSchedulingPolicy = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupBasicSchedulingPolicy");
  /** The definition k8s.#WorkloadPodGroupDisruptionMode of vela/k8s. */
  export const WorkloadPodGroupDisruptionMode = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupDisruptionMode");
  /** The definition k8s.#WorkloadPodGroupGangSchedulingPolicy of vela/k8s. */
  export const WorkloadPodGroupGangSchedulingPolicy = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupGangSchedulingPolicy");
  /** The definition k8s.#WorkloadPodGroupResourceClaim of vela/k8s. */
  export const WorkloadPodGroupResourceClaim = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupResourceClaim");
  /** The definition k8s.#WorkloadPodGroupSchedulingConstraints of vela/k8s. */
  export const WorkloadPodGroupSchedulingConstraints = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingConstraints");
  /** The definition k8s.#WorkloadPodGroupSchedulingPolicy of vela/k8s. */
  export const WorkloadPodGroupSchedulingPolicy = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingPolicy");
  /** The definition k8s.#WorkloadPodGroupSingleDisruptionMode of vela/k8s. */
  export const WorkloadPodGroupSingleDisruptionMode = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupSingleDisruptionMode");
}

export namespace kube {
  export const Apply = provider<{ cluster?: Expr<string>; value: Expr<Record<string, Expr<unknown>>>; patch?: Expr<Record<string, Expr<unknown>>> }, { value?: Expr<Record<string, Expr<unknown>>>; err?: Expr<string> }>("vela/kube", "kube.#Apply");
  export const Patch = provider<{ cluster?: Expr<string>; value: Expr<Record<string, Expr<unknown>>>; patch: Expr<Record<string, Expr<unknown>>> }, { result?: Expr<Record<string, Expr<unknown>>> }>("vela/kube", "kube.#Patch");
  export const ApplyInParallel = provider<{ cluster?: Expr<string>; value: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }, { value?: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }>("vela/kube", "kube.#ApplyInParallel");
  export const Read = provider<{ cluster?: Expr<string>; value: Expr<Record<string, Expr<unknown>>> }, { value?: Expr<Record<string, Expr<unknown>>>; err?: Expr<string> }>("vela/kube", "kube.#Read");
  export const List = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, { values?: Expr<Record<string, Expr<unknown>>>; err?: Expr<string> }>("vela/kube", "kube.#List");
  export const Delete = provider<{ cluster?: Expr<string>; value?: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata?: Expr<{ name?: Expr<string>; namespace?: Expr<string> }> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, { value?: Expr<Record<string, Expr<unknown>>>; err?: Expr<string> }>("vela/kube", "kube.#Delete");
}

export namespace metrics {
  export const PromCheck = provider<{ query: Expr<string>; metricEndpoint?: Expr<string>; condition: Expr<string>; failDuration?: Expr<string>; duration?: Expr<string> }, { message?: Expr<string>; failed: Expr<boolean>; result: Expr<boolean> }>("vela/metrics", "metrics.#PromCheck");
}

export namespace multicluster {
  export const ListClusters = provider<Record<string, never>, { outputs: Expr<{ clusters: Expr<Array<Expr<string>>> }> }>("vela/multicluster", "multicluster.#ListClusters");
  export const GetPlacementsFromTopologyPolicies = provider<{ policies: Expr<Array<Expr<string>>> }, { placements: Expr<Array<Expr<{ cluster: Expr<string>; namespace: Expr<string> }>>> }>("vela/multicluster", "multicluster.#GetPlacementsFromTopologyPolicies");
  export const Deploy = provider<{ policies: Expr<Array<Expr<string>>>; parallelism: Expr<number>; ignoreTerraformComponent: Expr<boolean>; inlinePolicies?: Expr<unknown> }, Record<string, Expr<unknown>>>("vela/multicluster", "multicluster.#Deploy");
}

export namespace oam {
  export const ApplyComponent = provider<{ cluster?: Expr<string>; env?: Expr<string>; namespace?: Expr<string>; waitHealthy?: Expr<boolean>; value: Expr<Record<string, Expr<unknown>>>; patch?: Expr<Record<string, Expr<unknown>>> }, { output?: Expr<Record<string, Expr<unknown>>>; outputs?: Expr<Record<string, Expr<unknown>>> }>("vela/oam", "oam.#ApplyComponent");
  export const RenderComponent = provider<{ cluster?: Expr<string>; env?: Expr<string>; namespace?: Expr<string>; value: Expr<Record<string, Expr<unknown>>>; patch?: Expr<Record<string, Expr<unknown>>> }, { output?: Expr<Record<string, Expr<unknown>>>; outputs?: Expr<Record<string, Expr<unknown>>> }>("vela/oam", "oam.#RenderComponent");
  export const LoadComponets = provider<{ app?: Expr<string> }, { value?: Expr<Record<string, Expr<unknown>>> }>("vela/oam", "oam.#LoadComponets");
  export const LoadPolicies = provider<{ app?: Expr<string> }, { value?: Expr<Record<string, Expr<unknown>>> }>("vela/oam", "oam.#LoadPolicies");
  export const LoadComponetsInOrder = provider<{ app?: Expr<string> }, { value?: Expr<Array<Expr<unknown>>> }>("vela/oam", "oam.#LoadComponetsInOrder");
  /** The definition oam.#ApplyApplicationInParallel of vela/oam. */
  export const ApplyApplicationInParallel = packageSchema("vela/oam", "oam.#ApplyApplicationInParallel");
}

export namespace op {
  export const ListClusters = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#ListClusters");
  export const GetPlacementsFromTopologyPolicies = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#GetPlacementsFromTopologyPolicies");
  export const Deploy = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Deploy");
  /** deprecated */
  export const MakePlacementDecisions = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#MakePlacementDecisions");
  /** deprecated */
  export const PatchApplication = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#PatchApplication");
  export const ApplyComponent = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#ApplyComponent");
  export const RenderComponent = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#RenderComponent");
  export const LoadComponets = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#LoadComponets");
  export const LoadPolicies = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#LoadPolicies");
  export const LoadComponetsInOrder = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#LoadComponetsInOrder");
  export const LoadTerraformComponents = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#LoadTerraformComponents");
  export const GetConnectionStatus = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#GetConnectionStatus");
  export const CreateConfig = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#CreateConfig");
  export const DeleteConfig = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#DeleteConfig");
  export const ReadConfig = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#ReadConfig");
  export const ListConfig = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#ListConfig");
  export const SendEmail = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#SendEmail");
  export const HTTPDo = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#HTTPDo");
  export const Apply = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Apply");
  export const Patch = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Patch");
  export const ApplyInParallel = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#ApplyInParallel");
  export const Read = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Read");
  export const List = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#List");
  export const Delete = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Delete");
  export const PromCheck = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#PromCheck");
  export const DateToTimestamp = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#DateToTimestamp");
  export const TimestampToDate = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#TimestampToDate");
  export const PatchK8sObject = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#PatchK8sObject");
  export const ConvertString = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#ConvertString");
  export const Log = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Log");
  export const DoVar = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#DoVar");
  export const ConditionalWait = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#ConditionalWait");
  export const Suspend = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Suspend");
  export const Break = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Break");
  export const Fail = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Fail");
  export const Message = provider<Record<string, never>, Record<string, never>>("vela/op", "op.#Message");
  /** The definition op.#Placement of vela/op. */
  export const Placement = packageSchema("vela/op", "op.#Placement");
  /** The definition op.#PlacementDecision of vela/op. */
  export const PlacementDecision = packageSchema("vela/op", "op.#PlacementDecision");
  /** The definition op.#Component of vela/op. */
  export const Component = packageSchema("vela/op", "op.#Component");
  /** The definition op.#LoadEnvBindingEnv of vela/op. */
  export const LoadEnvBindingEnv = packageSchema("vela/op", "op.#LoadEnvBindingEnv");
  /** The definition op.#PrepareEnvBinding of vela/op. */
  export const PrepareEnvBinding = packageSchema("vela/op", "op.#PrepareEnvBinding");
  /** The definition op.#ApplyComponentsToEnv of vela/op. */
  export const ApplyComponentsToEnv = packageSchema("vela/op", "op.#ApplyComponentsToEnv");
  /** The definition op.#ApplyEnvBindApp of vela/op. */
  export const ApplyEnvBindApp = packageSchema("vela/op", "op.#ApplyEnvBindApp");
  /** The definition op.#Load of vela/op. */
  export const Load = packageSchema("vela/op", "op.#Load");
  /** The definition op.#LoadInOrder of vela/op. */
  export const LoadInOrder = packageSchema("vela/op", "op.#LoadInOrder");
  /** The definition op.#ApplyApplication of vela/op. */
  export const ApplyApplication = packageSchema("vela/op", "op.#ApplyApplication");
  /** The definition op.#ApplyApplicationInParallel of vela/op. */
  export const ApplyApplicationInParallel = packageSchema("vela/op", "op.#ApplyApplicationInParallel");
  /** The definition op.#ApplyComponentRemaining of vela/op. */
  export const ApplyComponentRemaining = packageSchema("vela/op", "op.#ApplyComponentRemaining");
  /** The definition op.#ApplyRemaining of vela/op. */
  export const ApplyRemaining = packageSchema("vela/op", "op.#ApplyRemaining");
  /** The definition op.#PrepareTerraformEnvBinding of vela/op. */
  export const PrepareTerraformEnvBinding = packageSchema("vela/op", "op.#PrepareTerraformEnvBinding");
  /** The definition op.#loadSecretInfo of vela/op. */
  export const loadSecretInfo = packageSchema("vela/op", "op.#loadSecretInfo");
  /** The definition op.#bindTerraformComponentToCluster of vela/op. */
  export const bindTerraformComponentToCluster = packageSchema("vela/op", "op.#bindTerraformComponentToCluster");
  /** The definition op.#DeployCloudResource of vela/op. */
  export const DeployCloudResource = packageSchema("vela/op", "op.#DeployCloudResource");
  /** The definition op.#ShareCloudResource of vela/op. */
  export const ShareCloudResource = packageSchema("vela/op", "op.#ShareCloudResource");
  /** The definition op.#HTTPGet of vela/op. */
  export const HTTPGet = packageSchema("vela/op", "op.#HTTPGet");
  /** The definition op.#HTTPPost of vela/op. */
  export const HTTPPost = packageSchema("vela/op", "op.#HTTPPost");
  /** The definition op.#HTTPPut of vela/op. */
  export const HTTPPut = packageSchema("vela/op", "op.#HTTPPut");
  /** The definition op.#HTTPDelete of vela/op. */
  export const HTTPDelete = packageSchema("vela/op", "op.#HTTPDelete");
  /** The definition op.#Steps of vela/op. */
  export const Steps = packageSchema("vela/op", "op.#Steps");
}

export namespace operation {
  /** operation.cue Starts an Operation for each component it selects, and waits for them. In a step of an Operation only. */
  export const Dispatch = provider<{ selector: Expr<{ componentType?: Expr<string>; matchLabels?: Expr<Record<string, Expr<string>>> }>; template: Expr<string>; cluster?: Expr<string>; parameters?: Expr<Record<string, Expr<unknown>>>; inheritParameters?: Expr<Array<Expr<string>>>; onChildFailure?: Expr<unknown>; onMissing?: Expr<"Fail" | "Skip">; retention?: Expr<Record<string, Expr<unknown>>> }, { succeeded: Expr<number>; failed: Expr<number>; children: Expr<Array<Expr<{ name: Expr<string>; step: Expr<string>; template: Expr<string>; component: Expr<string>; cluster: Expr<string>; phase?: Expr<string>; message?: Expr<string> }>>> }>("vela/operation", "operation.#Dispatch");
  /** Suspends, resumes, restarts, terminates or rolls back the workflow of the Application this Operation runs against. In a step of an Operation only. A rollback and a restart from one step need more than the Application's status: KubeVela does them itself for a template in the system namespace, and for any other they are done as whoever its steps run as. */
  export const ControlWorkflow = provider<{ action: Expr<"suspend" | "resume" | "restart" | "terminate" | "rollback">; step?: Expr<string> }, Record<string, never>>("vela/operation", "operation.#ControlWorkflow");
  /** Has the component this Operation migrates applied as its new type, and waits for it to be healthy. In a step of an Operation whose template has attach.hook.migrate only. The Application's rollout applies it, as it would without a migration. */
  export const MigrateComponent = provider<Record<string, Expr<unknown>>, Record<string, never>>("vela/operation", "operation.#MigrateComponent");
  /** Lets the Tenant or the Project this Operation removes go, and waits until it is gone. In a step of an Operation whose template has attach.hook.remove only. */
  export const RemoveTarget = provider<Record<string, Expr<unknown>>, Record<string, never>>("vela/operation", "operation.#RemoveTarget");
  /** Rolls out the new version of the addon this Operation upgrades, and waits until that has finished. In a step of an Operation whose template has attach.hook.upgrade only. */
  export const UpgradeAddon = provider<Record<string, Expr<unknown>>, Record<string, never>>("vela/operation", "operation.#UpgradeAddon");
  /** Records something on the target of this Operation: in status.operationStatus of its Application, in the entry for this component and cluster. In a step of an Operation only. KubeVela writes it, whoever the steps run as, and nowhere else. */
  export const WriteStatus = provider<{ patch: Expr<Record<string, Expr<unknown>>> }, Record<string, never>>("vela/operation", "operation.#WriteStatus");
}

export namespace platform {
  export type EnabledAddon = { name: Expr<string>; version: Expr<string>; registry: Expr<string>; phase: Expr<string>; healthy: Expr<boolean>; [field: string]: unknown };
  export type InstalledDefinition = { name: Expr<string>; objectName: Expr<string>; type: Expr<string>; namespace: Expr<string>; labels: Expr<Record<string, Expr<string>>>; description: Expr<string>; version: Expr<string>; revision: Expr<string>; deprecated: Expr<boolean>; [field: string]: unknown };
  /** #Info reads the version and feature gates of the KubeVela that evaluates the template: the controller, in a cluster. Only definitions installed in vela-system may call it. */
  export const Info = provider<Record<string, Expr<unknown>>, { version: Expr<string>; revision: Expr<string>; namespace: Expr<string>; featureGates: Expr<Record<string, Expr<boolean>>> }>("vela/platform", "platform.#Info");
  /** #Definitions reads the definitions of one type, sorted by name. Only definitions installed in vela-system may call it. */
  export const Definitions = provider<{ type: Expr<"component" | "trait" | "policy" | "workflow-step" | "source">; namespace?: Expr<string>; labels?: Expr<Record<string, Expr<string>>> }, { definitions: Expr<Array<Expr<InstalledDefinition>>> }>("vela/platform", "platform.#Definitions");
  /** #Definition reads one definition and the schema of its parameters. One that is not installed is found: false, not an error. Only definitions installed in vela-system may call it. */
  export const Definition = provider<{ type: Expr<"component" | "trait" | "policy" | "workflow-step" | "source">; name: Expr<string>; namespace?: Expr<string> }, { found: Expr<boolean>; parameters?: Expr<Record<string, Expr<unknown>>>; required: Expr<Array<Expr<string>>>; message: Expr<string> }>("vela/platform", "platform.#Definition");
  /** #Addons reads the enabled addons, sorted by name. Only definitions installed in vela-system may call it. */
  export const Addons = provider<Record<string, Expr<unknown>>, { addons: Expr<Array<Expr<EnabledAddon>>> }>("vela/platform", "platform.#Addons");
  /** #Addon reads one addon. One that is not enabled is found: false, not an error. Only definitions installed in vela-system may call it. */
  export const Addon = provider<{ name: Expr<string> }, { found: Expr<boolean> }>("vela/platform", "platform.#Addon");
  /** #Crates reads the installed crates, sorted by name. Only definitions installed in vela-system may call it. */
  export const Crates = provider<Record<string, Expr<unknown>>, { crates: Expr<Array<Expr<{ name: Expr<string>; version: Expr<string>; registry: Expr<string>; addon: Expr<string>; lines: Expr<Array<Expr<{ apiVersion: Expr<string>; state: Expr<string>; definitions: Expr<Array<Expr<string>>> }>>> }>>> }>("vela/platform", "platform.#Crates");
  /** The definition platform.#InstalledDefinition of vela/platform. */
  export const InstalledDefinition = packageSchema("vela/platform", "platform.#InstalledDefinition");
  /** The definition platform.#EnabledAddon of vela/platform. */
  export const EnabledAddon = packageSchema("vela/platform", "platform.#EnabledAddon");
}

export namespace ql {
  export const ListResourcesInApp = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#ListResourcesInApp");
  export const ListAppliedResources = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#ListAppliedResources");
  export const CollectPods = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#CollectPods");
  export const CollectServices = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#CollectServices");
  export const SearchEvents = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#SearchEvents");
  export const CollectLogsInPod = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#CollectLogsInPod");
  export const CollectServiceEndpoints = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#CollectServiceEndpoints");
  export const GetApplicationTree = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#GetApplicationTree");
  export const Apply = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#Apply");
  export const Patch = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#Patch");
  export const ApplyInParallel = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#ApplyInParallel");
  export const Read = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#Read");
  export const List = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#List");
  export const Delete = provider<Record<string, never>, Record<string, never>>("vela/ql", "ql.#Delete");
}

export namespace query {
  export const ListResourcesInApp = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>>; kind?: Expr<string>; apiVersion?: Expr<string> }>; withStatus?: Expr<boolean> }> }, { list?: Expr<Array<Expr<{ cluster: Expr<string>; component: Expr<string>; revision: Expr<string>; object: Expr<Record<string, Expr<unknown>>> }>>>; err?: Expr<string> }>("vela/query", "query.#ListResourcesInApp");
  export const ListAppliedResources = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>>; kind?: Expr<string>; apiVersion?: Expr<string> }> }> }, { list?: Expr<Array<Expr<{ name: Expr<string>; namespace?: Expr<string>; cluster?: Expr<string>; component?: Expr<string>; trait?: Expr<string>; kind?: Expr<string>; uid?: Expr<string>; apiVersion?: Expr<string>; resourceVersion?: Expr<string>; publishVersion?: Expr<string>; deployVersion?: Expr<string>; revision?: Expr<string>; latest?: Expr<boolean>; resourceTree?: Expr<Record<string, Expr<unknown>>> }>>>; err?: Expr<string> }>("vela/query", "query.#ListAppliedResources");
  export const CollectPods = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>>; kind: Expr<"Pod">; apiVersion: Expr<"v1"> }>; withTree: Expr<boolean> }> }, { list: Expr<Array<Expr<Record<string, Expr<unknown>>>>>; err?: Expr<string> }>("vela/query", "query.#CollectPods");
  export const CollectServices = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>>; kind: Expr<"Service">; apiVersion: Expr<"v1"> }>; withTree: Expr<boolean> }> }, { list: Expr<Array<Expr<Record<string, Expr<unknown>>>>>; err?: Expr<string> }>("vela/query", "query.#CollectServices");
  export const SearchEvents = provider<{ value: Expr<Record<string, Expr<unknown>>>; cluster: Expr<string> }, { list: Expr<Array<Expr<Record<string, Expr<unknown>>>>>; err?: Expr<string> }>("vela/query", "query.#SearchEvents");
  export const CollectLogsInPod = provider<{ cluster: Expr<string>; namespace: Expr<string>; pod: Expr<string>; options?: Expr<{ container: Expr<string>; previous?: Expr<boolean>; sinceSeconds?: Expr<unknown>; sinceTime?: Expr<unknown>; timestamps?: Expr<boolean>; tailLines?: Expr<unknown>; limitBytes?: Expr<unknown> }> }, { outputs?: Expr<{ logs?: Expr<string>; err?: Expr<string>; info?: Expr<{ fromDate: Expr<string>; toDate: Expr<string> }>; [field: string]: unknown }> }>("vela/query", "query.#CollectLogsInPod");
  export const CollectServiceEndpoints = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>> }>; withTree: Expr<boolean> }> }, { list?: Expr<Array<Expr<{ endpoint: Expr<{ protocol: Expr<string>; appProtocol?: Expr<string>; host?: Expr<string>; port: Expr<number>; portName?: Expr<string>; path?: Expr<string>; inner?: Expr<boolean> }>; ref: Expr<Record<string, Expr<unknown>>>; cluster?: Expr<string>; component?: Expr<string>; [field: string]: unknown }>>> }>("vela/query", "query.#CollectServiceEndpoints");
  export const GetApplicationTree = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>>; queryNewest?: Expr<boolean> }>; withTree: Expr<boolean> }> }, { list?: Expr<Array<Expr<{ name: Expr<string>; namespace?: Expr<string>; cluster?: Expr<string>; component?: Expr<string>; trait?: Expr<string>; kind?: Expr<string>; uid?: Expr<string>; apiVersion?: Expr<string>; resourceVersion?: Expr<string>; publishVersion?: Expr<string>; deployVersion?: Expr<string>; revision?: Expr<string>; latest?: Expr<boolean>; [field: string]: unknown }>>>; err?: Expr<string> }>("vela/query", "query.#GetApplicationTree");
  export const Apply = provider<Record<string, never>, Record<string, never>>("vela/query", "query.#Apply");
  export const Patch = provider<Record<string, never>, Record<string, never>>("vela/query", "query.#Patch");
  export const ApplyInParallel = provider<Record<string, never>, Record<string, never>>("vela/query", "query.#ApplyInParallel");
  export const Read = provider<Record<string, never>, Record<string, never>>("vela/query", "query.#Read");
  export const List = provider<Record<string, never>, Record<string, never>>("vela/query", "query.#List");
  export const Delete = provider<Record<string, never>, Record<string, never>>("vela/query", "query.#Delete");
}

export namespace registry {
  /** #ReadFile fetches a single file from a named addon registry. The registry is looked up in the cluster's registry ConfigMap, so a SourceDefinition names a registry the platform has already configured rather than carrying a URL and a token of its own. Whatever auth that registry was registered with is what the read uses. */
  export const ReadFile = provider<{ registry: Expr<string>; path: Expr<string>; ref?: Expr<string> }, { content: Expr<string>; found: Expr<boolean>; [field: string]: unknown }>("vela/registry", "registry.#ReadFile");
  /** #MustReadFile reads a file that has to be there. #ReadFile hands a missing file back as found: false, which is what an optional override wants. A required file wants the opposite - noticing at resolution time rather than rendering an empty value that looks like data - so this asserts found and lets the unification fail if the file is absent. */
  export const MustReadFile = provider<{ registry: Expr<string>; path: Expr<string>; ref?: Expr<string> }, { content: Expr<unknown>; found: Expr<boolean> }>("vela/registry", "registry.#MustReadFile");
  /** #ChartVersions lists a chart's versions in a Helm repository registry. Like the other listings below it reads a registry as the namespace it is called for sees it: a registry not granted to that namespace is refused, and a call with no namespace (outside a trigger) is too. */
  export const ChartVersions = provider<{ registry: Expr<string>; chart: Expr<string> }, { versions: Expr<Array<Expr<string>>> }>("vela/registry", "registry.#ChartVersions");
  /** #Tags lists a repository's tags in an OCI registry. */
  export const Tags = provider<{ registry: Expr<string>; repository: Expr<string> }, { tags: Expr<Array<Expr<string>>> }>("vela/registry", "registry.#Tags");
  /** #Digest is the manifest digest of one tag in an OCI registry. */
  export const Digest = provider<{ registry: Expr<string>; repository: Expr<string>; tag: Expr<string> }, { digest: Expr<string> }>("vela/registry", "registry.#Digest");
  /** #Refs lists a git registry's branches and tags, each to its commit. */
  export const Refs = provider<{ registry: Expr<string> }, { branch: Expr<string>; branches: Expr<Record<string, Expr<string>>>; tags: Expr<Record<string, Expr<string>>> }>("vela/registry", "registry.#Refs");
  /** #CrateVersions lists a crate's published versions in a crate or addon registry, as vela crate publish tags them. */
  export const CrateVersions = provider<{ registry: Expr<string>; crate: Expr<string> }, { versions: Expr<Array<Expr<string>>> }>("vela/registry", "registry.#CrateVersions");
  /** #AddonVersions lists an addon's versions in a versioned addon registry (a Helm repository or OCI one). A git registry keeps one version of each addon, and is refused. */
  export const AddonVersions = provider<{ registry: Expr<string>; addon: Expr<string> }, { versions: Expr<Array<Expr<string>>> }>("vela/registry", "registry.#AddonVersions");
  /** #PathCommit finds the newest commit on a git registry's branch that changed a path, reading the last 100 commits of the branch. */
  export const PathCommit = provider<{ registry: Expr<string>; ref: Expr<string>; path: Expr<string> }, { commit: Expr<string>; tree: Expr<string> }>("vela/registry", "registry.#PathCommit");
}

export namespace semver {
  /** #Highest returns the highest of versions within range. Versions that are not semver are skipped; none left is an error. */
  export const Highest = provider<{ versions: Expr<Array<Expr<string>>>; range?: Expr<string> }, { version: Expr<string> }>("vela/semver", "semver.#Highest");
  /** #Satisfies says whether version is within range. */
  export const Satisfies = provider<{ version: Expr<string>; range: Expr<string> }, { ok: Expr<boolean> }>("vela/semver", "semver.#Satisfies");
}

export namespace terraform {
  /** terraform.cue */
  export const LoadTerraformComponents = provider<Record<string, never>, { outputs: Expr<{ components: Expr<Array<Expr<unknown>>> }> }>("vela/terraform", "terraform.#LoadTerraformComponents");
  export const GetConnectionStatus = provider<{ inputs: Expr<{ componentName: Expr<string> }> }, { outputs: Expr<{ healthy?: Expr<boolean> }> }>("vela/terraform", "terraform.#GetConnectionStatus");
}

export namespace time {
  export const DateToTimestamp = provider<{ date: Expr<string>; layout?: Expr<string> }, { timestamp: Expr<unknown> }>("vela/time", "time.#DateToTimestamp");
  export const TimestampToDate = provider<{ timestamp: Expr<unknown>; layout?: Expr<string> }, { date: Expr<string> }>("vela/time", "time.#TimestampToDate");
}

export namespace util {
  export const PatchK8sObject = provider<{ value: Expr<Record<string, Expr<unknown>>>; patch: Expr<Record<string, Expr<unknown>>> }, { result: Expr<Record<string, Expr<unknown>>> }>("vela/util", "util.#PatchK8sObject");
  export const ConvertString = provider<{ bt: Expr<unknown> }, { str: Expr<string> }>("vela/util", "util.#ConvertString");
  export const Log = provider<{ data?: Expr<unknown>; level?: Expr<number>; source?: Expr<unknown> }, Record<string, never>>("vela/util", "util.#Log");
}

export namespace velaconfig {
  export type ObjectRef = { apiVersion: Expr<string>; kind: Expr<string>; name: Expr<string>; namespace?: Expr<string>; [field: string]: unknown };
  /** #Read reads a KubeVela Config. A Config is what `vela config create` produces and what a ConfigTemplate validates - the platform's own store of parameterised settings. Reading one through this provider rather than through the Secret it happens to live in means the source keeps working when Config graduates to a CRD. The result follows a ConfigTemplate's own shape: `output` is the Secret the template renders for the Config itself, and `outputs` are the extra objects it declares, keyed by the name the template gave each one. Both are references, never contents. A Config's outputs are frequently Secrets, so materialising them is left to the definition - see docs/examples/source-library/vela-config-outputs.cue, which ranges over these references with kube.#Get. It fails when the Config does not exist. vela/config's #Get says so instead, and defaults to the namespace of the Application rather than vela-system. */
  export const Read = provider<{ name: Expr<string>; namespace?: Expr<string> }, { properties: Expr<Record<string, Expr<unknown>>>; template: Expr<{ name: Expr<string>; namespace?: Expr<string> }>; output: Expr<ObjectRef>; outputs: Expr<Record<string, Expr<ObjectRef>>>; [field: string]: unknown }>("vela/velaconfig", "velaconfig.#Read");
  /** The definition velaconfig.#ObjectRef of vela/velaconfig. */
  export const ObjectRef = packageSchema("vela/velaconfig", "velaconfig.#ObjectRef");
}
