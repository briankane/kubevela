// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { packageSchema, provider } from "./typed";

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

export namespace base64 {
  export const Encode = provider<string, string>("vela/base64", "base64.#Encode");
  export const Decode = provider<string, string>("vela/base64", "base64.#Decode");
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
  /** The definition config.#Summary of vela/config. */
  export const Summary = packageSchema("vela/config", "config.#Summary");
  /** The definition config.#TemplateSummary of vela/config. */
  export const TemplateSummary = packageSchema("vela/config", "config.#TemplateSummary");
  /** The definition config.#ObjectRef of vela/config. */
  export const ObjectRef = packageSchema("vela/config", "config.#ObjectRef");
}

export namespace cue {
  export const StrategyUnify = provider<{ value: Expr<Record<string, Expr<unknown>>>; patch: Expr<Record<string, Expr<unknown>>> }, Record<string, Expr<unknown>>>("vela/cue", "cue.#StrategyUnify");
}

export namespace http {
  export const Do = provider<{ method?: Expr<"GET" | "POST" | "PUT" | "DELETE" | "PATCH" | "CONNECT" | "OPTIONS" | "TRACE" | "HEAD">; url: Expr<string>; request?: Expr<{ body?: Expr<string>; header?: Expr<Record<string, Expr<string>>>; trailer?: Expr<Record<string, Expr<string>>>; auth?: Expr<{ config: Expr<string> }>; [field: string]: unknown }> }, { body?: Expr<string>; header?: Expr<Record<string, Expr<Array<Expr<string>>>>>; trailer?: Expr<Record<string, Expr<Array<Expr<string>>>>>; statusCode?: Expr<number>; [field: string]: unknown }>("vela/http", "http.#Do");
  /** The definition http.#Get of vela/http. */
  export const Get = packageSchema("vela/http", "http.#Get");
  /** The definition http.#Post of vela/http. */
  export const Post = packageSchema("vela/http", "http.#Post");
  /** The definition http.#Put of vela/http. */
  export const Put = packageSchema("vela/http", "http.#Put");
  /** The definition http.#Patch of vela/http. */
  export const Patch = packageSchema("vela/http", "http.#Patch");
  /** The definition http.#Delete of vela/http. */
  export const Delete = packageSchema("vela/http", "http.#Delete");
  /** The definition http.#Connect of vela/http. */
  export const Connect = packageSchema("vela/http", "http.#Connect");
  /** The definition http.#OPTIONS of vela/http. */
  export const OPTIONS = packageSchema("vela/http", "http.#OPTIONS");
  /** The definition http.#TRACE of vela/http. */
  export const TRACE = packageSchema("vela/http", "http.#TRACE");
  /** The definition http.#Head of vela/http. */
  export const Head = packageSchema("vela/http", "http.#Head");
}

export namespace kube {
  export const Get = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Get");
  export const List = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#List");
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

export namespace velaconfig {
  export type ObjectRef = { apiVersion: Expr<string>; kind: Expr<string>; name: Expr<string>; namespace?: Expr<string>; [field: string]: unknown };
  /** #Read reads a KubeVela Config. A Config is what `vela config create` produces and what a ConfigTemplate validates - the platform's own store of parameterised settings. Reading one through this provider rather than through the Secret it happens to live in means the source keeps working when Config graduates to a CRD. The result follows a ConfigTemplate's own shape: `output` is the Secret the template renders for the Config itself, and `outputs` are the extra objects it declares, keyed by the name the template gave each one. Both are references, never contents. A Config's outputs are frequently Secrets, so materialising them is left to the definition - see docs/examples/source-library/vela-config-outputs.cue, which ranges over these references with kube.#Get. It fails when the Config does not exist. vela/config's #Get says so instead, and defaults to the namespace of the Application rather than vela-system. */
  export const Read = provider<{ name: Expr<string>; namespace?: Expr<string> }, { properties: Expr<Record<string, Expr<unknown>>>; template: Expr<{ name: Expr<string>; namespace?: Expr<string> }>; output: Expr<ObjectRef>; outputs: Expr<Record<string, Expr<ObjectRef>>>; [field: string]: unknown }>("vela/velaconfig", "velaconfig.#Read");
  /** The definition velaconfig.#ObjectRef of vela/velaconfig. */
  export const ObjectRef = packageSchema("vela/velaconfig", "velaconfig.#ObjectRef");
}
