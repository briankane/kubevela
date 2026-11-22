// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { provider } from "./typed";

export namespace base64 {
  export const Encode = provider<string, string>("vela/base64", "base64.#Encode");
  export const Decode = provider<string, string>("vela/base64", "base64.#Decode");
}

export namespace cue {
  export const StrategyUnify = provider<{ value: Expr<Record<string, Expr<unknown>>>; patch: Expr<Record<string, Expr<unknown>>> }, Record<string, Expr<unknown>>>("vela/cue", "cue.#StrategyUnify");
}

export namespace http {
  export const Do = provider<{ method?: Expr<"GET" | "POST" | "PUT" | "DELETE" | "PATCH" | "CONNECT" | "OPTIONS" | "TRACE">; url: Expr<string>; request?: Expr<{ body?: Expr<string>; header?: Expr<Record<string, Expr<string>>>; trailer?: Expr<Record<string, Expr<string>>>; [field: string]: unknown }> }, { body?: Expr<string>; header?: Expr<Record<string, Expr<Array<Expr<string>>>>>; trailer?: Expr<Record<string, Expr<Array<Expr<string>>>>>; statusCode?: Expr<number>; [field: string]: unknown }>("vela/http", "http.#Do");
}

export namespace kube {
  export const Get = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Get");
  export const List = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#List");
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
