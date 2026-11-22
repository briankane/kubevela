// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { provider } from "./typed";

export namespace addon {
  export const Render = provider<{ addon: Expr<string>; version?: Expr<string>; registry?: Expr<string>; properties: Expr<Record<string, Expr<unknown>>>; skipVersionValidate?: Expr<boolean>; namespace?: Expr<string>; placement?: Expr<{ clusters?: Expr<Array<Expr<string>>>; clusterLabelSelector?: Expr<Record<string, Expr<string>>>; allowEmpty?: Expr<boolean> }> }, { resolvedVersion: Expr<string>; registry: Expr<string>; application: Expr<Record<string, Expr<unknown>>>; [field: string]: unknown }>("vela/addon", "addon.#Render");
}

export namespace base64 {
  export const Encode = provider<string, string>("vela/base64", "base64.#Encode");
  export const Decode = provider<string, string>("vela/base64", "base64.#Decode");
}

export namespace config {
  export const ImageRegistry = provider<{ registry?: Expr<string>; auth?: Expr<{ username: Expr<string>; password: Expr<string>; email?: Expr<string> }>; insecure?: Expr<boolean>; useHTTP?: Expr<boolean> }, { result: Expr<boolean>; message: Expr<string>; [field: string]: unknown }>("vela/config", "config.#ImageRegistry");
  export const HelmRepository = provider<{ url: Expr<string>; username?: Expr<string>; password?: Expr<string>; caFile?: Expr<string> }, { result: Expr<boolean>; message: Expr<string>; [field: string]: unknown }>("vela/config", "config.#HelmRepository");
}

export namespace cue {
  export const StrategyUnify = provider<{ value: Expr<Record<string, Expr<unknown>>>; patch: Expr<Record<string, Expr<unknown>>> }, Record<string, Expr<unknown>>>("vela/cue", "cue.#StrategyUnify");
}

export namespace helm {
  export const Render = provider<{ chart: Expr<{ source: Expr<string>; repoURL?: Expr<string>; version?: Expr<string>; auth?: Expr<{ secretRef?: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }> }>; release?: Expr<{ name?: Expr<string>; namespace?: Expr<string> }>; values?: Expr<Record<string, Expr<unknown>>>; valuesFrom?: Expr<Array<Expr<{ kind: Expr<"Secret" | "ConfigMap">; name: Expr<string>; namespace?: Expr<string>; key?: Expr<string>; optional?: Expr<boolean> }>>>; context?: Expr<{ appName: Expr<string>; appNamespace: Expr<string>; name: Expr<string>; namespace: Expr<string>; cluster?: Expr<string> }>; options?: Expr<{ includeCRDs?: Expr<boolean>; skipTests?: Expr<boolean>; skipHooks?: Expr<boolean>; createNamespace?: Expr<boolean>; timeout?: Expr<string>; maxHistory?: Expr<number>; atomic?: Expr<boolean>; wait?: Expr<boolean>; force?: Expr<boolean>; recreatePods?: Expr<boolean>; cleanupOnFail?: Expr<boolean>; cache?: Expr<{ key?: Expr<string>; ttl?: Expr<string>; immutableTTL?: Expr<string>; mutableTTL?: Expr<string> }>; postRender?: Expr<{ kustomize?: Expr<{ patches?: Expr<Array<Expr<unknown>>>; patchesJson6902?: Expr<Array<Expr<unknown>>>; patchesStrategicMerge?: Expr<Array<Expr<unknown>>>; images?: Expr<Array<Expr<unknown>>>; replicas?: Expr<Array<Expr<unknown>>> }>; exec?: Expr<{ command: Expr<string>; args?: Expr<Array<Expr<unknown>>>; env?: Expr<Array<Expr<unknown>>> }> }> }> }, { resources: Expr<Array<Expr<{ apiVersion?: Expr<string>; kind?: Expr<string>; metadata?: Expr<Record<string, Expr<unknown>>>; [field: string]: unknown }>>>; notes?: Expr<string> }>("vela/helm", "helm.#Render");
}

export namespace http {
  export const Do = provider<{ method?: Expr<"GET" | "POST" | "PUT" | "DELETE" | "PATCH" | "CONNECT" | "OPTIONS" | "TRACE">; url: Expr<string>; request?: Expr<{ body?: Expr<string>; header?: Expr<Record<string, Expr<string>>>; trailer?: Expr<Record<string, Expr<string>>>; [field: string]: unknown }> }, { body?: Expr<string>; header?: Expr<Record<string, Expr<Array<Expr<string>>>>>; trailer?: Expr<Record<string, Expr<Array<Expr<string>>>>>; statusCode?: Expr<number>; [field: string]: unknown }>("vela/http", "http.#Do");
}

export namespace kube {
  export const Apply = provider<{ cluster?: Expr<string>; resource: Expr<Record<string, Expr<unknown>>>; options?: Expr<{ threeWayMergePatch?: Expr<{ enabled?: Expr<boolean>; annotationPrefix?: Expr<string> }> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Apply");
  export const Get = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Get");
  export const List = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#List");
  export const Patch = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }>; patch?: Expr<unknown> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Patch");
}

export namespace module_ {
  export const Render = provider<{ module: Expr<string>; registry?: Expr<string>; namespace?: Expr<string>; version?: Expr<string>; placement?: Expr<{ clusters?: Expr<Array<Expr<string>>>; clusterLabelSelector?: Expr<Record<string, Expr<string>>>; allowEmpty?: Expr<boolean> }> }, { application: Expr<Record<string, Expr<unknown>>>; [field: string]: unknown }>("vela/module", "module.#Render");
}

export namespace registry {
  /** #ReadFile fetches a single file from a named addon registry. The registry is looked up in the cluster's registry ConfigMap, so a SourceDefinition names a registry the platform has already configured rather than carrying a URL and a token of its own. Whatever auth that registry was registered with is what the read uses. */
  export const ReadFile = provider<{ registry: Expr<string>; path: Expr<string>; ref?: Expr<string> }, { content: Expr<string>; found: Expr<boolean>; [field: string]: unknown }>("vela/registry", "registry.#ReadFile");
}

export namespace velaconfig {
  export type ObjectRef = { apiVersion: Expr<string>; kind: Expr<string>; name: Expr<string>; namespace?: Expr<string>; [field: string]: unknown };
  /** #Read reads a KubeVela Config. A Config is what `vela config create` produces and what a ConfigTemplate validates - the platform's own store of parameterised settings. Reading one through this provider rather than through the Secret it happens to live in means the source keeps working when Config graduates to a CRD. The result follows a ConfigTemplate's own shape: `output` is the Secret the template renders for the Config itself, and `outputs` are the extra objects it declares, keyed by the name the template gave each one. Both are references, never contents. A Config's outputs are frequently Secrets, so materialising them is left to the definition - see docs/examples/source-library/vela-config-outputs.cue, which ranges over these references with kube.#Get. */
  export const Read = provider<{ name: Expr<string>; namespace?: Expr<string> }, { properties: Expr<Record<string, Expr<unknown>>>; template: Expr<{ name: Expr<string>; namespace?: Expr<string> }>; output: Expr<ObjectRef>; outputs: Expr<Record<string, Expr<ObjectRef>>>; [field: string]: unknown }>("vela/velaconfig", "velaconfig.#Read");
}
