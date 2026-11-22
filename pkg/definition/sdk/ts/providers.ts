// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { provider } from "./typed";

export namespace addon {
  export const Render = provider<{ addon: Expr<string>; version?: Expr<string>; registry?: Expr<string>; properties: Expr<Record<string, Expr<unknown>>>; skipVersionValidate?: Expr<boolean>; namespace?: Expr<string>; placement?: Expr<{ clusters?: Expr<Array<Expr<string>>>; clusterLabelSelector?: Expr<Record<string, Expr<string>>>; allowEmpty?: Expr<boolean> }> }, { resolvedVersion: Expr<string>; registry: Expr<string>; application: Expr<Record<string, Expr<unknown>>>; [field: string]: unknown }>("vela/addon", "addon.#Render");
}

export namespace builtin {
  export const DoVar = provider<{ method?: Expr<"Get" | "Put">; path: Expr<string>; value?: Expr<unknown> }, { value: Expr<unknown> }>("vela/builtin", "builtin.#DoVar");
  export const ConditionalWait = provider<{ continue?: Expr<boolean>; message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#ConditionalWait");
  export const Suspend = provider<{ duration?: Expr<string>; message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Suspend");
  export const Break = provider<{ message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Break");
  export const Fail = provider<{ message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Fail");
  export const Message = provider<{ message?: Expr<string> }, Record<string, never>>("vela/builtin", "builtin.#Message");
}

export namespace config {
  export const CreateConfig = provider<{ name: Expr<string>; namespace: Expr<string>; template?: Expr<string>; config: Expr<Record<string, Expr<unknown>>> }, Record<string, never>>("vela/config", "config.#CreateConfig");
  export const DeleteConfig = provider<{ name: Expr<string>; namespace: Expr<string> }, Record<string, never>>("vela/config", "config.#DeleteConfig");
  export const ReadConfig = provider<{ name: Expr<string>; namespace: Expr<string> }, { config: Expr<Record<string, Expr<unknown>>> }>("vela/config", "config.#ReadConfig");
  export const ListConfig = provider<{ template: Expr<string>; namespace: Expr<string> }, { configs: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }>("vela/config", "config.#ListConfig");
}

export namespace email {
  export const SendEmail = provider<{ from: Expr<{ address: Expr<string>; alias?: Expr<string>; password: Expr<string>; host: Expr<string>; port: Expr<number> }>; to: Expr<Array<Expr<string>>>; content: Expr<{ subject: Expr<string>; body: Expr<string> }> }, Record<string, never>>("vela/email", "email.#SendEmail");
}

export namespace helm {
  export const Render = provider<{ chart: Expr<{ source: Expr<string>; repoURL?: Expr<string>; version?: Expr<string>; auth?: Expr<{ secretRef?: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }> }>; release?: Expr<{ name?: Expr<string>; namespace?: Expr<string> }>; values?: Expr<Record<string, Expr<unknown>>>; valuesFrom?: Expr<Array<Expr<{ kind: Expr<"Secret" | "ConfigMap">; name: Expr<string>; namespace?: Expr<string>; key?: Expr<string>; optional?: Expr<boolean> }>>>; context?: Expr<{ appName: Expr<string>; appNamespace: Expr<string>; name: Expr<string>; namespace: Expr<string>; cluster?: Expr<string> }>; options?: Expr<{ includeCRDs?: Expr<boolean>; skipTests?: Expr<boolean>; skipHooks?: Expr<boolean>; createNamespace?: Expr<boolean>; timeout?: Expr<string>; maxHistory?: Expr<number>; atomic?: Expr<boolean>; wait?: Expr<boolean>; force?: Expr<boolean>; recreatePods?: Expr<boolean>; cleanupOnFail?: Expr<boolean>; cache?: Expr<{ key?: Expr<string>; ttl?: Expr<string>; immutableTTL?: Expr<string>; mutableTTL?: Expr<string> }>; postRender?: Expr<{ kustomize?: Expr<{ patches?: Expr<Array<Expr<unknown>>>; patchesJson6902?: Expr<Array<Expr<unknown>>>; patchesStrategicMerge?: Expr<Array<Expr<unknown>>>; images?: Expr<Array<Expr<unknown>>>; replicas?: Expr<Array<Expr<unknown>>> }>; exec?: Expr<{ command: Expr<string>; args?: Expr<Array<Expr<unknown>>>; env?: Expr<Array<Expr<unknown>>> }> }> }> }, { resources: Expr<Array<Expr<{ apiVersion?: Expr<string>; kind?: Expr<string>; metadata?: Expr<Record<string, Expr<unknown>>>; [field: string]: unknown }>>>; notes?: Expr<string> }>("vela/helm", "helm.#Render");
}

export namespace http {
  export const HTTPDo = provider<{ method?: Expr<"GET" | "POST" | "PUT" | "DELETE">; url: Expr<string>; request?: Expr<{ timeout?: Expr<string>; body?: Expr<string>; header?: Expr<Record<string, Expr<string>>>; trailer?: Expr<Record<string, Expr<string>>>; ratelimiter?: Expr<{ limit: Expr<number>; period: Expr<string> }>; headersFromSecret?: Expr<Array<Expr<{ header: Expr<string>; secret: Expr<string>; key: Expr<string> }>>>; [field: string]: unknown }>; tls_config?: Expr<{ secret: Expr<string>; namespace?: Expr<string> }> }, { body: Expr<string>; header?: Expr<Record<string, Expr<Array<Expr<string>>>>>; trailer?: Expr<Record<string, Expr<Array<Expr<string>>>>>; statusCode: Expr<number>; [field: string]: unknown }>("vela/http", "http.#HTTPDo");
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

export namespace module_ {
  export const Render = provider<{ module: Expr<string>; registry?: Expr<string>; namespace?: Expr<string>; version?: Expr<string>; placement?: Expr<{ clusters?: Expr<Array<Expr<string>>>; clusterLabelSelector?: Expr<Record<string, Expr<string>>>; allowEmpty?: Expr<boolean> }> }, { application: Expr<Record<string, Expr<unknown>>>; [field: string]: unknown }>("vela/module", "module.#Render");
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
  export const ListResourcesInApp = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>>; kind?: Expr<string>; apiVersion?: Expr<string> }>; withStatus?: Expr<boolean> }> }, { list?: Expr<Array<Expr<{ cluster: Expr<string>; component: Expr<string>; revision: Expr<string>; object: Expr<Record<string, Expr<unknown>>> }>>> }>("vela/query", "query.#ListResourcesInApp");
  export const ListAppliedResources = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>>; kind?: Expr<string>; apiVersion?: Expr<string> }> }> }, { list?: Expr<Array<Expr<{ name: Expr<string>; namespace?: Expr<string>; cluster?: Expr<string>; component?: Expr<string>; trait?: Expr<string>; kind?: Expr<string>; uid?: Expr<string>; apiVersion?: Expr<string>; resourceVersion?: Expr<string>; publishVersion?: Expr<string>; deployVersion?: Expr<string>; revision?: Expr<string>; latest?: Expr<boolean>; resourceTree?: Expr<Record<string, Expr<unknown>>> }>>> }>("vela/query", "query.#ListAppliedResources");
  export const CollectPods = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>>; kind: Expr<"Pod">; apiVersion: Expr<"v1"> }>; withTree: Expr<boolean> }> }, { list: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }>("vela/query", "query.#CollectPods");
  export const CollectServices = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>>; kind: Expr<"Service">; apiVersion: Expr<"v1"> }>; withTree: Expr<boolean> }> }, { list: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }>("vela/query", "query.#CollectServices");
  export const SearchEvents = provider<{ value: Expr<Record<string, Expr<unknown>>>; cluster: Expr<string> }, { list: Expr<Array<Expr<Record<string, Expr<unknown>>>>> }>("vela/query", "query.#SearchEvents");
  export const CollectLogsInPod = provider<{ cluster: Expr<string>; namespace: Expr<string>; pod: Expr<string>; options?: Expr<{ container: Expr<string>; previous?: Expr<boolean>; sinceSeconds?: Expr<unknown>; sinceTime?: Expr<unknown>; timestamps?: Expr<boolean>; tailLines?: Expr<unknown>; limitBytes?: Expr<unknown> }> }, { outputs?: Expr<{ logs?: Expr<string>; err?: Expr<string>; info?: Expr<{ fromDate: Expr<string>; toDate: Expr<string> }>; [field: string]: unknown }> }>("vela/query", "query.#CollectLogsInPod");
  export const CollectServiceEndpoints = provider<{ app: Expr<{ name: Expr<string>; namespace: Expr<string>; filter?: Expr<{ cluster?: Expr<string>; clusterNamespace?: Expr<string>; components?: Expr<Array<Expr<string>>> }>; withTree: Expr<boolean> }> }, { list?: Expr<Array<Expr<{ endpoint: Expr<{ protocol: Expr<string>; appProtocol?: Expr<string>; host?: Expr<string>; port: Expr<number>; portName?: Expr<string>; path?: Expr<string>; inner?: Expr<boolean> }>; ref: Expr<Record<string, Expr<unknown>>>; cluster?: Expr<string>; component?: Expr<string>; [field: string]: unknown }>>> }>("vela/query", "query.#CollectServiceEndpoints");
  export const GetApplicationTree = provider<Record<string, never>, Record<string, never>>("vela/query", "query.#GetApplicationTree");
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
  /** #Read reads a KubeVela Config. A Config is what `vela config create` produces and what a ConfigTemplate validates - the platform's own store of parameterised settings. Reading one through this provider rather than through the Secret it happens to live in means the source keeps working when Config graduates to a CRD. The result follows a ConfigTemplate's own shape: `output` is the Secret the template renders for the Config itself, and `outputs` are the extra objects it declares, keyed by the name the template gave each one. Both are references, never contents. A Config's outputs are frequently Secrets, so materialising them is left to the definition - see docs/examples/source-library/vela-config-outputs.cue, which ranges over these references with kube.#Get. */
  export const Read = provider<{ name: Expr<string>; namespace?: Expr<string> }, { properties: Expr<Record<string, Expr<unknown>>>; template: Expr<{ name: Expr<string>; namespace?: Expr<string> }>; output: Expr<ObjectRef>; outputs: Expr<Record<string, Expr<ObjectRef>>>; [field: string]: unknown }>("vela/velaconfig", "velaconfig.#Read");
}
