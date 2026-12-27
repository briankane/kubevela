// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { packageSchema, provider } from "./typed";

export namespace application {
  export const RestartWorkflow = provider<Record<string, Expr<unknown>>, Record<string, Expr<unknown>>>("vela/application", "application.#RestartWorkflow");
  export const UpdateRevision = provider<{ version?: Expr<string> }, Record<string, Expr<unknown>>>("vela/application", "application.#UpdateRevision");
  export const Suspend = provider<{ step?: Expr<string> }, Record<string, Expr<unknown>>>("vela/application", "application.#Suspend");
  export const Resume = provider<{ step?: Expr<string> }, Record<string, Expr<unknown>>>("vela/application", "application.#Resume");
  export const Terminate = provider<Record<string, Expr<unknown>>, Record<string, Expr<unknown>>>("vela/application", "application.#Terminate");
  export const RestartStep = provider<{ step: Expr<string> }, Record<string, Expr<unknown>>>("vela/application", "application.#RestartStep");
  export const Rollback = provider<Record<string, Expr<unknown>>, Record<string, Expr<unknown>>>("vela/application", "application.#Rollback");
  export const PauseReconciliation = provider<Record<string, Expr<unknown>>, Record<string, Expr<unknown>>>("vela/application", "application.#PauseReconciliation");
  export const ResumeReconciliation = provider<Record<string, Expr<unknown>>, Record<string, Expr<unknown>>>("vela/application", "application.#ResumeReconciliation");
  export const RestartComponent = provider<{ component: Expr<string> }, Record<string, Expr<unknown>>>("vela/application", "application.#RestartComponent");
}

export namespace base64 {
  export const Encode = provider<string, string>("vela/base64", "base64.#Encode");
  export const Decode = provider<string, string>("vela/base64", "base64.#Decode");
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
  export const Apply = provider<{ cluster?: Expr<string>; resource: Expr<Record<string, Expr<unknown>>> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Apply");
  export const Get = provider<{ cluster?: Expr<string>; resource: Expr<reference> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Get");
  export const List = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#List");
  export const Patch = provider<{ cluster?: Expr<string>; resource: Expr<reference>; patch?: Expr<unknown> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Patch");
  /** The definition kube.#reference of vela/kube. */
  export const reference = packageSchema("vela/kube", "kube.#reference");
}

export namespace notify {
  export const Slack = provider<{ config: Expr<string>; text: Expr<string>; blocks?: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }, Record<string, Expr<unknown>>>("vela/notify", "notify.#Slack");
  export const Webhook = provider<{ config: Expr<string>; body: Expr<Record<string, Expr<unknown>>> }, Record<string, Expr<unknown>>>("vela/notify", "notify.#Webhook");
}

export namespace util {
  export const Truncate = provider<{ value: Expr<string>; maxLength: Expr<number>; delimiter?: Expr<string>; hashLength?: Expr<number>; prefix?: Expr<string>; preserveSegments?: Expr<boolean> }, { value?: Expr<string>; [field: string]: unknown }>("vela/util", "util.#Truncate");
}
