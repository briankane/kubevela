// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { packageSchema, provider } from "./typed";

export namespace base64 {
  export const Encode = provider<string, string>("vela/base64", "base64.#Encode");
  export const Decode = provider<string, string>("vela/base64", "base64.#Decode");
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
  /** #ReadConfig reads a Config's properties, such as an API credential. A composition reads only Configs in its Application's namespace. */
  export const ReadConfig = provider<{ name: Expr<string>; namespace: Expr<string> }, { config: Expr<Record<string, Expr<unknown>>> }>("vela/config", "config.#ReadConfig");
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
  export const Apply = provider<{ cluster?: Expr<string>; resource: Expr<Record<string, Expr<unknown>>>; options?: Expr<{ threeWayMergePatch?: Expr<{ enabled?: Expr<boolean>; annotationPrefix?: Expr<string> }> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Apply");
  export const Get = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Get");
  export const List = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#List");
  export const Patch = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }>; patch?: Expr<unknown> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Patch");
}

export namespace util {
  export const Truncate = provider<{ value: Expr<string>; maxLength: Expr<number>; delimiter?: Expr<string>; hashLength?: Expr<number>; prefix?: Expr<string>; preserveSegments?: Expr<boolean> }, { value?: Expr<string>; [field: string]: unknown }>("vela/util", "util.#Truncate");
}
