// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "./types";
import { packageSchema, provider } from "./typed";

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

export namespace crate {
  export const Render = provider<{ crate: Expr<string>; registry?: Expr<string>; namespace?: Expr<string>; version?: Expr<string>; placement?: Expr<{ clusters?: Expr<Array<Expr<string>>>; clusterLabelSelector?: Expr<Record<string, Expr<string>>>; allowEmpty?: Expr<boolean> }>; install?: Expr<Record<string, Expr<unknown>>> }, { application: Expr<Record<string, Expr<unknown>>>; bootstrap: Expr<Array<Expr<Record<string, Expr<unknown>>>>>; [field: string]: unknown }>("vela/crate", "crate.#Render");
}

export namespace cue {
  export const StrategyUnify = provider<{ value: Expr<Record<string, Expr<unknown>>>; patch: Expr<Record<string, Expr<unknown>>> }, Record<string, Expr<unknown>>>("vela/cue", "cue.#StrategyUnify");
}

export namespace helm {
  export const Render = provider<{ chart: Expr<{ source: Expr<string>; repoURL?: Expr<string>; version?: Expr<string>; auth?: Expr<{ secretRef?: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }> }>; release?: Expr<{ name?: Expr<string>; namespace?: Expr<string> }>; values?: Expr<Record<string, Expr<unknown>>>; valuesFrom?: Expr<Array<Expr<{ kind: Expr<"Secret" | "ConfigMap">; name: Expr<string>; namespace?: Expr<string>; key?: Expr<string>; optional?: Expr<boolean> }>>>; context?: Expr<{ appName: Expr<string>; appNamespace: Expr<string>; name: Expr<string>; namespace: Expr<string>; cluster?: Expr<string> }>; options?: Expr<{ includeCRDs?: Expr<boolean>; skipTests?: Expr<boolean>; skipHooks?: Expr<boolean>; createNamespace?: Expr<boolean>; timeout?: Expr<string>; maxHistory?: Expr<number>; atomic?: Expr<boolean>; wait?: Expr<boolean>; force?: Expr<boolean>; recreatePods?: Expr<boolean>; cleanupOnFail?: Expr<boolean>; cache?: Expr<{ key?: Expr<string>; ttl?: Expr<string>; immutableTTL?: Expr<string>; mutableTTL?: Expr<string> }>; postRender?: Expr<{ kustomize?: Expr<{ patches?: Expr<Array<Expr<unknown>>>; patchesJson6902?: Expr<Array<Expr<unknown>>>; patchesStrategicMerge?: Expr<Array<Expr<unknown>>>; images?: Expr<Array<Expr<unknown>>>; replicas?: Expr<Array<Expr<unknown>>> }>; exec?: Expr<{ command: Expr<string>; args?: Expr<Array<Expr<unknown>>>; env?: Expr<Array<Expr<unknown>>> }> }> }> }, { resources: Expr<Array<Expr<{ apiVersion?: Expr<string>; kind?: Expr<string>; metadata?: Expr<Record<string, Expr<unknown>>>; [field: string]: unknown }>>>; notes?: Expr<string> }>("vela/helm", "helm.#Render");
}

export namespace http {
  export const Do = provider<{ method?: Expr<"GET" | "POST" | "PUT" | "DELETE" | "PATCH" | "CONNECT" | "OPTIONS" | "TRACE" | "HEAD">; url: Expr<string>; request?: Expr<{ body?: Expr<string>; header?: Expr<Record<string, Expr<string>>>; trailer?: Expr<Record<string, Expr<string>>>; [field: string]: unknown }> }, { body?: Expr<string>; header?: Expr<Record<string, Expr<Array<Expr<string>>>>>; trailer?: Expr<Record<string, Expr<Array<Expr<string>>>>>; statusCode?: Expr<number>; [field: string]: unknown }>("vela/http", "http.#Do");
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
  export const Apply = provider<{ cluster?: Expr<string>; resource: Expr<Record<string, Expr<unknown>>>; options?: Expr<{ threeWayMergePatch?: Expr<{ enabled?: Expr<boolean>; annotationPrefix?: Expr<string> }> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Apply");
  export const Get = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Get");
  export const List = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string> }>; filter?: Expr<{ namespace?: Expr<string>; matchingLabels?: Expr<Record<string, Expr<unknown>>> }> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#List");
  export const Patch = provider<{ cluster?: Expr<string>; resource: Expr<{ apiVersion: Expr<string>; kind: Expr<string>; metadata: Expr<{ name: Expr<string>; namespace?: Expr<string> }> }>; patch?: Expr<unknown> }, Record<string, Expr<unknown>>>("vela/kube", "kube.#Patch");
}

export namespace registry {
  /** #ReadFile fetches a single file from a named addon registry. The registry is looked up in the cluster's registry ConfigMap, so a SourceDefinition names a registry the platform has already configured rather than carrying a URL and a token of its own. Whatever auth that registry was registered with is what the read uses. */
  export const ReadFile = provider<{ registry: Expr<string>; path: Expr<string>; ref?: Expr<string> }, { content: Expr<string>; found: Expr<boolean>; [field: string]: unknown }>("vela/registry", "registry.#ReadFile");
  /** #MustReadFile reads a file that has to be there. #ReadFile hands a missing file back as found: false, which is what an optional override wants. A required file wants the opposite - noticing at resolution time rather than rendering an empty value that looks like data - so this asserts found and lets the unification fail if the file is absent. */
  export const MustReadFile = provider<{ registry: Expr<string>; path: Expr<string>; ref?: Expr<string> }, { content: Expr<unknown>; found: Expr<boolean> }>("vela/registry", "registry.#MustReadFile");
}

export namespace velaconfig {
  export type ObjectRef = { apiVersion: Expr<string>; kind: Expr<string>; name: Expr<string>; namespace?: Expr<string>; [field: string]: unknown };
  /** #Read reads a KubeVela Config. A Config is what `vela config create` produces and what a ConfigTemplate validates - the platform's own store of parameterised settings. Reading one through this provider rather than through the Secret it happens to live in means the source keeps working when Config graduates to a CRD. The result follows a ConfigTemplate's own shape: `output` is the Secret the template renders for the Config itself, and `outputs` are the extra objects it declares, keyed by the name the template gave each one. Both are references, never contents. A Config's outputs are frequently Secrets, so materialising them is left to the definition - see docs/examples/source-library/vela-config-outputs.cue, which ranges over these references with kube.#Get. */
  export const Read = provider<{ name: Expr<string>; namespace?: Expr<string> }, { properties: Expr<Record<string, Expr<unknown>>>; template: Expr<{ name: Expr<string>; namespace?: Expr<string> }>; output: Expr<ObjectRef>; outputs: Expr<Record<string, Expr<ObjectRef>>>; [field: string]: unknown }>("vela/velaconfig", "velaconfig.#Read");
  /** The definition velaconfig.#ObjectRef of vela/velaconfig. */
  export const ObjectRef = packageSchema("vela/velaconfig", "velaconfig.#ObjectRef");
}
