// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { packageSchema, provider } from "./typed";

export namespace base64 {
  export const Encode = provider<string, string>("vela/base64", "base64.#Encode");
  export const Decode = provider<string, string>("vela/base64", "base64.#Decode");
}

export namespace cluster {
  /** #Health is each cluster's health as vela-core's cluster metrics manager last probed it, every --cluster-metrics-interval. It probes only with --enable-cluster-metrics; until then probing is false. */
  export const Health = provider<Record<string, Expr<unknown>>, { probing: Expr<boolean>; clusters: Expr<Array<Expr<{ name: Expr<string>; healthy: Expr<boolean>; since: Expr<string>; seconds: Expr<number>; labels: Expr<Record<string, Expr<string>>> }>>> }>("vela/cluster", "cluster.#Health");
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
  export type reference = { apiVersion: Expr<string>; kind: Expr<string>; metadata: Expr<{ name: Expr<string>; namespace?: Expr<string> }> };
  export const Get = provider<{ cluster?: Expr<string>; resource: Expr<reference> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Get");
  export const List = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#List");
  /** The definition kube.#reference of vela/kube. */
  export const reference = packageSchema("vela/kube", "kube.#reference");
}

export namespace prometheus {
  /** #Query runs an instant PromQL query against the Prometheus a Config in vela-system names by its url property. The Config is read with the access rules of any Config read, for the Application the call is made for. */
  export const Query = provider<{ config: Expr<string>; query: Expr<string> }, { resultType: Expr<string>; value: Expr<string>; samples: Expr<number> }>("vela/prometheus", "prometheus.#Query");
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

export namespace util {
  export const Truncate = provider<{ value: Expr<string>; maxLength: Expr<number>; delimiter?: Expr<string>; hashLength?: Expr<number>; prefix?: Expr<string>; preserveSegments?: Expr<boolean> }, { value?: Expr<string>; [field: string]: unknown }>("vela/util", "util.#Truncate");
}

export namespace velaconfig {
  export type ObjectRef = { apiVersion: Expr<string>; kind: Expr<string>; name: Expr<string>; namespace?: Expr<string>; [field: string]: unknown };
  /** #Read reads a KubeVela Config. A Config is what `vela config create` produces and what a ConfigTemplate validates - the platform's own store of parameterised settings. Reading one through this provider rather than through the Secret it happens to live in means the source keeps working when Config graduates to a CRD. The result follows a ConfigTemplate's own shape: `output` is the Secret the template renders for the Config itself, and `outputs` are the extra objects it declares, keyed by the name the template gave each one. Both are references, never contents. A Config's outputs are frequently Secrets, so materialising them is left to the definition - see docs/examples/source-library/vela-config-outputs.cue, which ranges over these references with kube.#Get. It fails when the Config does not exist. vela/config's #Get says so instead, and defaults to the namespace of the Application rather than vela-system. */
  export const Read = provider<{ name: Expr<string>; namespace?: Expr<string> }, { properties: Expr<Record<string, Expr<unknown>>>; template: Expr<{ name: Expr<string>; namespace?: Expr<string> }>; output: Expr<ObjectRef>; outputs: Expr<Record<string, Expr<ObjectRef>>>; [field: string]: unknown }>("vela/velaconfig", "velaconfig.#Read");
  /** The definition velaconfig.#ObjectRef of vela/velaconfig. */
  export const ObjectRef = packageSchema("vela/velaconfig", "velaconfig.#ObjectRef");
}
