// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { provider } from "./typed";

export namespace builtin {
  export const DoVar = provider<{ method?: Expr<"Get" | "Put">; path: Expr<string>; value?: Expr<unknown> }, { value: Expr<unknown> }>("vela/builtin", "builtin.#DoVar");
  export const ConditionalWait = provider<{ continue?: Expr<boolean>; message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#ConditionalWait");
  export const Suspend = provider<{ duration?: Expr<string>; message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Suspend");
  export const Break = provider<{ message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Break");
  export const Fail = provider<{ message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Fail");
  export const Message = provider<{ message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Message");
}

export namespace kube {
  export const Apply = provider<{ cluster?: Expr<string>; value: Expr<Record<string, Expr<unknown>>>; patch?: Expr<Record<string, Expr<unknown>>> }, { value?: Expr<Record<string, Expr<unknown>>>; err?: Expr<string> }>("vela/kube", "kube.#Apply");
  export const Patch = provider<{ cluster?: Expr<string>; value: Expr<Record<string, Expr<unknown>>>; patch: Expr<Record<string, Expr<unknown>>> }, { result?: Expr<Record<string, Expr<unknown>>> }>("vela/kube", "kube.#Patch");
  export const ApplyInParallel = provider<{ cluster?: Expr<string>; value: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }, { value?: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }>("vela/kube", "kube.#ApplyInParallel");
  export const Read = provider<{ cluster?: Expr<string>; value: Expr<Record<string, Expr<unknown>>> }, { value?: Expr<Record<string, Expr<unknown>>>; err?: Expr<string> }>("vela/kube", "kube.#Read");
  export const List = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, { values?: Expr<Record<string, Expr<unknown>>>; err?: Expr<string> }>("vela/kube", "kube.#List");
  export const Delete = provider<{ cluster?: Expr<string>; value?: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata?: Expr<{ name?: Expr<string>; namespace?: Expr<string> }> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, { value?: Expr<Record<string, Expr<unknown>>>; err?: Expr<string> }>("vela/kube", "kube.#Delete");
}
