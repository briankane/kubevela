// Code generated from the Kubernetes API types; DO NOT EDIT.
import { Expr } from "./types";

export interface AWSElasticBlockStoreVolumeSource {
  volumeID: Expr<string>;
  fsType?: Expr<string>;
  partition?: Expr<number>;
  readOnly?: Expr<boolean>;
}

export interface Affinity {
  nodeAffinity?: Expr<NodeAffinity>;
  podAffinity?: Expr<PodAffinity>;
  podAntiAffinity?: Expr<PodAntiAffinity>;
}

export interface AppArmorProfile {
  type: Expr<string>;
  localhostProfile?: Expr<string>;
}

export interface AzureDiskVolumeSource {
  diskName: Expr<string>;
  diskURI: Expr<string>;
  cachingMode?: Expr<string>;
  fsType?: Expr<string>;
  readOnly?: Expr<boolean>;
  kind?: Expr<string>;
}

export interface AzureFileVolumeSource {
  secretName: Expr<string>;
  shareName: Expr<string>;
  readOnly?: Expr<boolean>;
}

export interface CSIVolumeSource {
  driver: Expr<string>;
  readOnly?: Expr<boolean>;
  fsType?: Expr<string>;
  volumeAttributes?: Expr<Record<string, Expr<string>>>;
  nodePublishSecretRef?: Expr<LocalObjectReference>;
}

export interface Capabilities {
  add?: Expr<Array<Expr<string>>>;
  drop?: Expr<Array<Expr<string>>>;
}

export interface CephFSVolumeSource {
  monitors: Expr<Array<Expr<string>>>;
  path?: Expr<string>;
  user?: Expr<string>;
  secretFile?: Expr<string>;
  secretRef?: Expr<LocalObjectReference>;
  readOnly?: Expr<boolean>;
}

export interface CinderVolumeSource {
  volumeID: Expr<string>;
  fsType?: Expr<string>;
  readOnly?: Expr<boolean>;
  secretRef?: Expr<LocalObjectReference>;
}

export interface ClientIPConfig {
  timeoutSeconds?: Expr<number>;
}

export interface ClusterTrustBundleProjection {
  name?: Expr<string>;
  signerName?: Expr<string>;
  labelSelector?: Expr<LabelSelector>;
  optional?: Expr<boolean>;
  path: Expr<string>;
  user?: Expr<number>;
}

export interface Condition {
  type: Expr<string>;
  status: Expr<string>;
  observedGeneration?: Expr<number>;
  lastTransitionTime: Expr<string>;
  reason: Expr<string>;
  message: Expr<string>;
}

export interface ConfigMap {
  apiVersion?: Expr<string>;
  kind?: Expr<string>;
  metadata?: Expr<ObjectMeta>;
  immutable?: Expr<boolean>;
  data?: Expr<Record<string, Expr<string>>>;
  binaryData?: Expr<Record<string, Expr<string>>>;
}

export interface ConfigMapEnvSource extends LocalObjectReference {
  optional?: Expr<boolean>;
}

export interface ConfigMapKeySelector extends LocalObjectReference {
  key: Expr<string>;
  optional?: Expr<boolean>;
}

export interface ConfigMapProjection extends LocalObjectReference {
  items?: Expr<Array<Expr<KeyToPath>>>;
  optional?: Expr<boolean>;
}

export interface ConfigMapVolumeSource extends LocalObjectReference {
  items?: Expr<Array<Expr<KeyToPath>>>;
  defaultMode?: Expr<number>;
  optional?: Expr<boolean>;
  defaultUser?: Expr<number>;
}

export interface Container {
  name: Expr<string>;
  image?: Expr<string>;
  command?: Expr<Array<Expr<string>>>;
  args?: Expr<Array<Expr<string>>>;
  workingDir?: Expr<string>;
  ports?: Expr<Array<Expr<ContainerPort>>>;
  envFrom?: Expr<Array<Expr<EnvFromSource>>>;
  env?: Expr<Array<Expr<EnvVar>>>;
  resources?: Expr<ResourceRequirements>;
  resizePolicy?: Expr<Array<Expr<ContainerResizePolicy>>>;
  restartPolicy?: Expr<string>;
  restartPolicyRules?: Expr<Array<Expr<ContainerRestartRule>>>;
  volumeMounts?: Expr<Array<Expr<VolumeMount>>>;
  volumeDevices?: Expr<Array<Expr<VolumeDevice>>>;
  livenessProbe?: Expr<Probe>;
  readinessProbe?: Expr<Probe>;
  startupProbe?: Expr<Probe>;
  lifecycle?: Expr<Lifecycle>;
  terminationMessagePath?: Expr<string>;
  terminationMessagePolicy?: Expr<string>;
  imagePullPolicy?: Expr<string>;
  securityContext?: Expr<SecurityContext>;
  stdin?: Expr<boolean>;
  stdinOnce?: Expr<boolean>;
  tty?: Expr<boolean>;
}

export interface ContainerExtendedResourceRequest {
  containerName: Expr<string>;
  resourceName: Expr<string>;
  requestName: Expr<string>;
}

export interface ContainerPort {
  name?: Expr<string>;
  hostPort?: Expr<number>;
  containerPort: Expr<number>;
  protocol?: Expr<string>;
  hostIP?: Expr<string>;
}

export interface ContainerResizePolicy {
  resourceName: Expr<string>;
  restartPolicy: Expr<string>;
}

export interface ContainerRestartRule {
  action?: Expr<string>;
  exitCodes?: Expr<ContainerRestartRuleOnExitCodes>;
}

export interface ContainerRestartRuleOnExitCodes {
  operator?: Expr<string>;
  values?: Expr<Array<Expr<number>>>;
}

export interface ContainerState {
  waiting?: Expr<ContainerStateWaiting>;
  running?: Expr<ContainerStateRunning>;
  terminated?: Expr<ContainerStateTerminated>;
}

export interface ContainerStateRunning {
  startedAt?: Expr<string>;
}

export interface ContainerStateTerminated {
  exitCode: Expr<number>;
  signal?: Expr<number>;
  reason?: Expr<string>;
  message?: Expr<string>;
  startedAt?: Expr<string>;
  finishedAt?: Expr<string>;
  containerID?: Expr<string>;
}

export interface ContainerStateWaiting {
  reason?: Expr<string>;
  message?: Expr<string>;
}

export interface ContainerStatus {
  name: Expr<string>;
  state?: Expr<ContainerState>;
  lastState?: Expr<ContainerState>;
  ready: Expr<boolean>;
  restartCount: Expr<number>;
  image: Expr<string>;
  imageID: Expr<string>;
  containerID?: Expr<string>;
  started?: Expr<boolean>;
  allocatedResources?: Expr<Record<string, Expr<string | number>>>;
  resources?: Expr<ResourceRequirements>;
  volumeMounts?: Expr<Array<Expr<VolumeMountStatus>>>;
  user?: Expr<ContainerUser>;
  allocatedResourcesStatus?: Expr<Array<Expr<ResourceStatus>>>;
  stopSignal?: Expr<string>;
}

export interface ContainerUser {
  linux?: Expr<LinuxContainerUser>;
}

export interface Deployment {
  apiVersion?: Expr<string>;
  kind?: Expr<string>;
  metadata?: Expr<ObjectMeta>;
  spec?: Expr<DeploymentSpec>;
  status?: Expr<DeploymentStatus>;
}

export interface DeploymentCondition {
  type: Expr<string>;
  status: Expr<string>;
  lastUpdateTime?: Expr<string>;
  lastTransitionTime?: Expr<string>;
  reason?: Expr<string>;
  message?: Expr<string>;
}

export interface DeploymentSpec {
  replicas?: Expr<number>;
  selector?: Expr<LabelSelector>;
  template: Expr<PodTemplateSpec>;
  strategy?: Expr<DeploymentStrategy>;
  minReadySeconds?: Expr<number>;
  revisionHistoryLimit?: Expr<number>;
  paused?: Expr<boolean>;
  progressDeadlineSeconds?: Expr<number>;
}

export interface DeploymentStatus {
  observedGeneration?: Expr<number>;
  replicas?: Expr<number>;
  updatedReplicas?: Expr<number>;
  readyReplicas?: Expr<number>;
  availableReplicas?: Expr<number>;
  unavailableReplicas?: Expr<number>;
  terminatingReplicas?: Expr<number>;
  conditions?: Expr<Array<Expr<DeploymentCondition>>>;
  collisionCount?: Expr<number>;
}

export interface DeploymentStrategy {
  type?: Expr<string>;
  rollingUpdate?: Expr<RollingUpdateDeployment>;
}

export interface DownwardAPIProjection {
  items?: Expr<Array<Expr<DownwardAPIVolumeFile>>>;
}

export interface DownwardAPIVolumeFile {
  path: Expr<string>;
  fieldRef?: Expr<ObjectFieldSelector>;
  resourceFieldRef?: Expr<ResourceFieldSelector>;
  mode?: Expr<number>;
  user?: Expr<number>;
}

export interface DownwardAPIVolumeSource {
  items?: Expr<Array<Expr<DownwardAPIVolumeFile>>>;
  defaultMode?: Expr<number>;
  defaultUser?: Expr<number>;
}

export interface EmptyDirVolumeSource {
  medium?: Expr<string>;
  sizeLimit?: Expr<string | number>;
  mode?: Expr<number>;
}

export interface EndpointAddress {
  ip: Expr<string>;
  hostname?: Expr<string>;
  nodeName?: Expr<string>;
  targetRef?: Expr<ObjectReference>;
}

export interface EndpointPort {
  name?: Expr<string>;
  port: Expr<number>;
  protocol?: Expr<string>;
  appProtocol?: Expr<string>;
}

export interface EndpointSubset {
  addresses?: Expr<Array<Expr<EndpointAddress>>>;
  notReadyAddresses?: Expr<Array<Expr<EndpointAddress>>>;
  ports?: Expr<Array<Expr<EndpointPort>>>;
}

export interface Endpoints {
  apiVersion?: Expr<string>;
  kind?: Expr<string>;
  metadata?: Expr<ObjectMeta>;
  subsets?: Expr<Array<Expr<EndpointSubset>>>;
}

export interface EnvFromSource {
  prefix?: Expr<string>;
  configMapRef?: Expr<ConfigMapEnvSource>;
  secretRef?: Expr<SecretEnvSource>;
}

export interface EnvVar {
  name: Expr<string>;
  value?: Expr<string>;
  valueFrom?: Expr<EnvVarSource>;
}

export interface EnvVarSource {
  fieldRef?: Expr<ObjectFieldSelector>;
  resourceFieldRef?: Expr<ResourceFieldSelector>;
  configMapKeyRef?: Expr<ConfigMapKeySelector>;
  secretKeyRef?: Expr<SecretKeySelector>;
  fileKeyRef?: Expr<FileKeySelector>;
}

export interface EphemeralContainer extends EphemeralContainerCommon {
  targetContainerName?: Expr<string>;
}

export interface EphemeralContainerCommon {
  name: Expr<string>;
  image?: Expr<string>;
  command?: Expr<Array<Expr<string>>>;
  args?: Expr<Array<Expr<string>>>;
  workingDir?: Expr<string>;
  ports?: Expr<Array<Expr<ContainerPort>>>;
  envFrom?: Expr<Array<Expr<EnvFromSource>>>;
  env?: Expr<Array<Expr<EnvVar>>>;
  resources?: Expr<ResourceRequirements>;
  resizePolicy?: Expr<Array<Expr<ContainerResizePolicy>>>;
  restartPolicy?: Expr<string>;
  restartPolicyRules?: Expr<Array<Expr<ContainerRestartRule>>>;
  volumeMounts?: Expr<Array<Expr<VolumeMount>>>;
  volumeDevices?: Expr<Array<Expr<VolumeDevice>>>;
  livenessProbe?: Expr<Probe>;
  readinessProbe?: Expr<Probe>;
  startupProbe?: Expr<Probe>;
  lifecycle?: Expr<Lifecycle>;
  terminationMessagePath?: Expr<string>;
  terminationMessagePolicy?: Expr<string>;
  imagePullPolicy?: Expr<string>;
  securityContext?: Expr<SecurityContext>;
  stdin?: Expr<boolean>;
  stdinOnce?: Expr<boolean>;
  tty?: Expr<boolean>;
}

export interface EphemeralVolumeSource {
  volumeClaimTemplate?: Expr<PersistentVolumeClaimTemplate>;
}

export interface EvictionResponder {
  name: Expr<string>;
  priority?: Expr<number>;
}

export interface ExecAction {
  command?: Expr<Array<Expr<string>>>;
}

export interface FCVolumeSource {
  targetWWNs?: Expr<Array<Expr<string>>>;
  lun?: Expr<number>;
  fsType?: Expr<string>;
  readOnly?: Expr<boolean>;
  wwids?: Expr<Array<Expr<string>>>;
}

export interface FieldsV1 {

}

export interface FileKeySelector {
  volumeName: Expr<string>;
  path: Expr<string>;
  key: Expr<string>;
  optional?: Expr<boolean>;
}

export interface FlexVolumeSource {
  driver: Expr<string>;
  fsType?: Expr<string>;
  secretRef?: Expr<LocalObjectReference>;
  readOnly?: Expr<boolean>;
  options?: Expr<Record<string, Expr<string>>>;
}

export interface FlockerVolumeSource {
  datasetName?: Expr<string>;
  datasetUUID?: Expr<string>;
}

export interface GCEPersistentDiskVolumeSource {
  pdName: Expr<string>;
  fsType?: Expr<string>;
  partition?: Expr<number>;
  readOnly?: Expr<boolean>;
}

export interface GRPCAction {
  port: Expr<number>;
  service?: Expr<string>;
  mode?: Expr<string>;
}

export interface GitRepoVolumeSource {
  repository: Expr<string>;
  revision?: Expr<string>;
  directory?: Expr<string>;
}

export interface GlusterfsVolumeSource {
  endpoints: Expr<string>;
  path: Expr<string>;
  readOnly?: Expr<boolean>;
}

export interface HTTPGetAction {
  path?: Expr<string>;
  port: Expr<number | string>;
  host?: Expr<string>;
  scheme?: Expr<string>;
  httpHeaders?: Expr<Array<Expr<HTTPHeader>>>;
  protocol?: Expr<string>;
}

export interface HTTPHeader {
  name: Expr<string>;
  value: Expr<string>;
}

export interface HostAlias {
  ip: Expr<string>;
  hostnames?: Expr<Array<Expr<string>>>;
}

export interface HostIP {
  ip: Expr<string>;
}

export interface HostPathVolumeSource {
  path: Expr<string>;
  type?: Expr<string>;
}

export interface ISCSIVolumeSource {
  targetPortal: Expr<string>;
  iqn: Expr<string>;
  lun: Expr<number>;
  iscsiInterface?: Expr<string>;
  fsType?: Expr<string>;
  readOnly?: Expr<boolean>;
  portals?: Expr<Array<Expr<string>>>;
  chapAuthDiscovery?: Expr<boolean>;
  chapAuthSession?: Expr<boolean>;
  secretRef?: Expr<LocalObjectReference>;
  initiatorName?: Expr<string>;
}

export interface ImageVolumeSource {
  reference?: Expr<string>;
  pullPolicy?: Expr<string>;
}

export interface ImageVolumeStatus {
  imageRef?: Expr<string>;
}

export interface Job {
  apiVersion?: Expr<string>;
  kind?: Expr<string>;
  metadata?: Expr<ObjectMeta>;
  spec?: Expr<JobSpec>;
  status?: Expr<JobStatus>;
}

export interface JobCondition {
  type: Expr<string>;
  status: Expr<string>;
  lastProbeTime?: Expr<string>;
  lastTransitionTime?: Expr<string>;
  reason?: Expr<string>;
  message?: Expr<string>;
}

export interface JobSchedulingConfiguration {
  schedulingPolicy?: Expr<WorkloadPodGroupSchedulingPolicy>;
  schedulingConstraints?: Expr<WorkloadPodGroupSchedulingConstraints>;
  disruptionMode?: Expr<WorkloadPodGroupDisruptionMode>;
  resourceClaims?: Expr<Array<Expr<WorkloadPodGroupResourceClaim>>>;
}

export interface JobSpec {
  parallelism?: Expr<number>;
  completions?: Expr<number>;
  activeDeadlineSeconds?: Expr<number>;
  podFailurePolicy?: Expr<PodFailurePolicy>;
  successPolicy?: Expr<SuccessPolicy>;
  backoffLimit?: Expr<number>;
  backoffLimitPerIndex?: Expr<number>;
  maxFailedIndexes?: Expr<number>;
  selector?: Expr<LabelSelector>;
  manualSelector?: Expr<boolean>;
  template: Expr<PodTemplateSpec>;
  ttlSecondsAfterFinished?: Expr<number>;
  completionMode?: Expr<string>;
  suspend?: Expr<boolean>;
  podReplacementPolicy?: Expr<string>;
  managedBy?: Expr<string>;
  scheduling?: Expr<JobSchedulingConfiguration>;
}

export interface JobStatus {
  conditions?: Expr<Array<Expr<JobCondition>>>;
  startTime?: Expr<string>;
  completionTime?: Expr<string>;
  active?: Expr<number>;
  succeeded?: Expr<number>;
  failed?: Expr<number>;
  terminating?: Expr<number>;
  completedIndexes?: Expr<string>;
  failedIndexes?: Expr<string>;
  uncountedTerminatedPods?: Expr<UncountedTerminatedPods>;
  ready?: Expr<number>;
}

export interface KeyToPath {
  key: Expr<string>;
  path: Expr<string>;
  mode?: Expr<number>;
  user?: Expr<number>;
}

export interface LabelSelector {
  matchLabels?: Expr<Record<string, Expr<string>>>;
  matchExpressions?: Expr<Array<Expr<LabelSelectorRequirement>>>;
}

export interface LabelSelectorRequirement {
  key: Expr<string>;
  operator: Expr<string>;
  values?: Expr<Array<Expr<string>>>;
}

export interface Lifecycle {
  postStart?: Expr<LifecycleHandler>;
  preStop?: Expr<LifecycleHandler>;
  stopSignal?: Expr<string>;
}

export interface LifecycleHandler {
  exec?: Expr<ExecAction>;
  httpGet?: Expr<HTTPGetAction>;
  tcpSocket?: Expr<TCPSocketAction>;
  sleep?: Expr<SleepAction>;
}

export interface LinuxContainerUser {
  uid: Expr<number>;
  gid: Expr<number>;
  supplementalGroups?: Expr<Array<Expr<number>>>;
}

export interface LoadBalancerIngress {
  ip?: Expr<string>;
  hostname?: Expr<string>;
  ipMode?: Expr<string>;
  ports?: Expr<Array<Expr<PortStatus>>>;
}

export interface LoadBalancerStatus {
  ingress?: Expr<Array<Expr<LoadBalancerIngress>>>;
}

export interface LocalObjectReference {
  name?: Expr<string>;
}

export interface ManagedFieldsEntry {
  manager?: Expr<string>;
  operation?: Expr<string>;
  apiVersion?: Expr<string>;
  time?: Expr<string>;
  fieldsType?: Expr<string>;
  fieldsV1?: Expr<FieldsV1>;
  subresource?: Expr<string>;
}

export interface NFSVolumeSource {
  server: Expr<string>;
  path: Expr<string>;
  readOnly?: Expr<boolean>;
}

export interface NodeAffinity {
  requiredDuringSchedulingIgnoredDuringExecution?: Expr<NodeSelector>;
  preferredDuringSchedulingIgnoredDuringExecution?: Expr<Array<Expr<PreferredSchedulingTerm>>>;
}

export interface NodeAllocatableMappedResources {
  name: Expr<string>;
  quantity?: Expr<string | number>;
}

export interface NodeAllocatableOverheadResources {
  name: Expr<string>;
  perPod?: Expr<string | number>;
  perContainer?: Expr<string | number>;
}

export interface NodeAllocatableResourceClaimStatus {
  resourceClaimName: Expr<string>;
  containers?: Expr<Array<Expr<string>>>;
  mapping?: Expr<Array<Expr<NodeAllocatableMappedResources>>>;
  overhead?: Expr<Array<Expr<NodeAllocatableOverheadResources>>>;
}

export interface NodeSelector {
  nodeSelectorTerms: Expr<Array<Expr<NodeSelectorTerm>>>;
}

export interface NodeSelectorRequirement {
  key: Expr<string>;
  operator: Expr<string>;
  values?: Expr<Array<Expr<string>>>;
}

export interface NodeSelectorTerm {
  matchExpressions?: Expr<Array<Expr<NodeSelectorRequirement>>>;
  matchFields?: Expr<Array<Expr<NodeSelectorRequirement>>>;
}

export interface ObjectFieldSelector {
  apiVersion?: Expr<string>;
  fieldPath: Expr<string>;
}

export interface ObjectMeta {
  name?: Expr<string>;
  generateName?: Expr<string>;
  namespace?: Expr<string>;
  selfLink?: Expr<string>;
  uid?: Expr<string>;
  resourceVersion?: Expr<string>;
  generation?: Expr<number>;
  creationTimestamp?: Expr<string>;
  deletionTimestamp?: Expr<string>;
  deletionGracePeriodSeconds?: Expr<number>;
  labels?: Expr<Record<string, Expr<string>>>;
  annotations?: Expr<Record<string, Expr<string>>>;
  ownerReferences?: Expr<Array<Expr<OwnerReference>>>;
  finalizers?: Expr<Array<Expr<string>>>;
  managedFields?: Expr<Array<Expr<ManagedFieldsEntry>>>;
}

export interface ObjectReference {
  kind?: Expr<string>;
  namespace?: Expr<string>;
  name?: Expr<string>;
  uid?: Expr<string>;
  apiVersion?: Expr<string>;
  resourceVersion?: Expr<string>;
  fieldPath?: Expr<string>;
}

export interface OwnerReference {
  apiVersion: Expr<string>;
  kind: Expr<string>;
  name: Expr<string>;
  uid: Expr<string>;
  controller?: Expr<boolean>;
  blockOwnerDeletion?: Expr<boolean>;
}

export interface PersistentVolumeClaimSpec {
  accessModes?: Expr<Array<Expr<string>>>;
  selector?: Expr<LabelSelector>;
  resources?: Expr<VolumeResourceRequirements>;
  volumeName?: Expr<string>;
  storageClassName?: Expr<string>;
  volumeMode?: Expr<string>;
  dataSource?: Expr<TypedLocalObjectReference>;
  dataSourceRef?: Expr<TypedObjectReference>;
  volumeAttributesClassName?: Expr<string>;
}

export interface PersistentVolumeClaimTemplate {
  metadata?: Expr<ObjectMeta>;
  spec: Expr<PersistentVolumeClaimSpec>;
}

export interface PersistentVolumeClaimVolumeSource {
  claimName: Expr<string>;
  readOnly?: Expr<boolean>;
}

export interface PhotonPersistentDiskVolumeSource {
  pdID: Expr<string>;
  fsType?: Expr<string>;
}

export interface Pod {
  apiVersion?: Expr<string>;
  kind?: Expr<string>;
  metadata?: Expr<ObjectMeta>;
  spec?: Expr<PodSpec>;
  status?: Expr<PodStatus>;
}

export interface PodAffinity {
  requiredDuringSchedulingIgnoredDuringExecution?: Expr<Array<Expr<PodAffinityTerm>>>;
  preferredDuringSchedulingIgnoredDuringExecution?: Expr<Array<Expr<WeightedPodAffinityTerm>>>;
}

export interface PodAffinityTerm {
  labelSelector?: Expr<LabelSelector>;
  namespaces?: Expr<Array<Expr<string>>>;
  topologyKey: Expr<string>;
  namespaceSelector?: Expr<LabelSelector>;
  matchLabelKeys?: Expr<Array<Expr<string>>>;
  mismatchLabelKeys?: Expr<Array<Expr<string>>>;
}

export interface PodAntiAffinity {
  requiredDuringSchedulingIgnoredDuringExecution?: Expr<Array<Expr<PodAffinityTerm>>>;
  preferredDuringSchedulingIgnoredDuringExecution?: Expr<Array<Expr<WeightedPodAffinityTerm>>>;
}

export interface PodCertificateProjection {
  signerName?: Expr<string>;
  keyType?: Expr<string>;
  maxExpirationSeconds?: Expr<number>;
  credentialBundlePath?: Expr<string>;
  keyPath?: Expr<string>;
  certificateChainPath?: Expr<string>;
  userAnnotations?: Expr<Record<string, Expr<string>>>;
  user?: Expr<number>;
}

export interface PodCondition {
  type: Expr<string>;
  observedGeneration?: Expr<number>;
  status: Expr<string>;
  lastProbeTime?: Expr<string>;
  lastTransitionTime?: Expr<string>;
  reason?: Expr<string>;
  message?: Expr<string>;
}

export interface PodDNSConfig {
  nameservers?: Expr<Array<Expr<string>>>;
  searches?: Expr<Array<Expr<string>>>;
  options?: Expr<Array<Expr<PodDNSConfigOption>>>;
}

export interface PodDNSConfigOption {
  name?: Expr<string>;
  value?: Expr<string>;
}

export interface PodExtendedResourceClaimStatus {
  requestMappings: Expr<Array<Expr<ContainerExtendedResourceRequest>>>;
  resourceClaimName: Expr<string>;
}

export interface PodFailurePolicy {
  rules: Expr<Array<Expr<PodFailurePolicyRule>>>;
}

export interface PodFailurePolicyOnExitCodesRequirement {
  containerName?: Expr<string>;
  operator: Expr<string>;
  values: Expr<Array<Expr<number>>>;
}

export interface PodFailurePolicyOnPodConditionsPattern {
  type: Expr<string>;
  status: Expr<string>;
}

export interface PodFailurePolicyRule {
  action: Expr<string>;
  onExitCodes?: Expr<PodFailurePolicyOnExitCodesRequirement>;
  onPodConditions?: Expr<Array<Expr<PodFailurePolicyOnPodConditionsPattern>>>;
}

export interface PodIP {
  ip: Expr<string>;
}

export interface PodOS {
  name: Expr<string>;
}

export interface PodReadinessGate {
  conditionType: Expr<string>;
}

export interface PodResourceClaim {
  name: Expr<string>;
  resourceClaimName?: Expr<string>;
  resourceClaimTemplateName?: Expr<string>;
}

export interface PodResourceClaimStatus {
  name: Expr<string>;
  resourceClaimName?: Expr<string>;
}

export interface PodSchedulingGate {
  name: Expr<string>;
}

export interface PodSchedulingGroup {
  podGroupName?: Expr<string>;
}

export interface PodSecurityContext {
  seLinuxOptions?: Expr<SELinuxOptions>;
  windowsOptions?: Expr<WindowsSecurityContextOptions>;
  runAsUser?: Expr<number>;
  runAsGroup?: Expr<number>;
  runAsNonRoot?: Expr<boolean>;
  supplementalGroups?: Expr<Array<Expr<number>>>;
  supplementalGroupsPolicy?: Expr<string>;
  fsGroup?: Expr<number>;
  sysctls?: Expr<Array<Expr<Sysctl>>>;
  fsGroupChangePolicy?: Expr<string>;
  seccompProfile?: Expr<SeccompProfile>;
  appArmorProfile?: Expr<AppArmorProfile>;
  seLinuxChangePolicy?: Expr<string>;
}

export interface PodSpec {
  volumes?: Expr<Array<Expr<Volume>>>;
  initContainers?: Expr<Array<Expr<Container>>>;
  containers: Expr<Array<Expr<Container>>>;
  ephemeralContainers?: Expr<Array<Expr<EphemeralContainer>>>;
  restartPolicy?: Expr<string>;
  terminationGracePeriodSeconds?: Expr<number>;
  activeDeadlineSeconds?: Expr<number>;
  dnsPolicy?: Expr<string>;
  nodeSelector?: Expr<Record<string, Expr<string>>>;
  serviceAccountName?: Expr<string>;
  serviceAccount?: Expr<string>;
  automountServiceAccountToken?: Expr<boolean>;
  nodeName?: Expr<string>;
  hostNetwork?: Expr<boolean>;
  hostPID?: Expr<boolean>;
  hostIPC?: Expr<boolean>;
  shareProcessNamespace?: Expr<boolean>;
  securityContext?: Expr<PodSecurityContext>;
  imagePullSecrets?: Expr<Array<Expr<LocalObjectReference>>>;
  hostname?: Expr<string>;
  subdomain?: Expr<string>;
  affinity?: Expr<Affinity>;
  schedulerName?: Expr<string>;
  tolerations?: Expr<Array<Expr<Toleration>>>;
  hostAliases?: Expr<Array<Expr<HostAlias>>>;
  priorityClassName?: Expr<string>;
  priority?: Expr<number>;
  dnsConfig?: Expr<PodDNSConfig>;
  readinessGates?: Expr<Array<Expr<PodReadinessGate>>>;
  runtimeClassName?: Expr<string>;
  enableServiceLinks?: Expr<boolean>;
  preemptionPolicy?: Expr<string>;
  overhead?: Expr<Record<string, Expr<string | number>>>;
  topologySpreadConstraints?: Expr<Array<Expr<TopologySpreadConstraint>>>;
  setHostnameAsFQDN?: Expr<boolean>;
  os?: Expr<PodOS>;
  hostUsers?: Expr<boolean>;
  schedulingGates?: Expr<Array<Expr<PodSchedulingGate>>>;
  resourceClaims?: Expr<Array<Expr<PodResourceClaim>>>;
  resources?: Expr<ResourceRequirements>;
  hostnameOverride?: Expr<string>;
  schedulingGroup?: Expr<PodSchedulingGroup>;
  evictionResponders?: Expr<Array<Expr<EvictionResponder>>>;
}

export interface PodStatus {
  observedGeneration?: Expr<number>;
  phase?: Expr<string>;
  conditions?: Expr<Array<Expr<PodCondition>>>;
  message?: Expr<string>;
  reason?: Expr<string>;
  nominatedNodeName?: Expr<string>;
  hostIP?: Expr<string>;
  hostIPs?: Expr<Array<Expr<HostIP>>>;
  podIP?: Expr<string>;
  podIPs?: Expr<Array<Expr<PodIP>>>;
  startTime?: Expr<string>;
  initContainerStatuses?: Expr<Array<Expr<ContainerStatus>>>;
  containerStatuses?: Expr<Array<Expr<ContainerStatus>>>;
  qosClass?: Expr<string>;
  ephemeralContainerStatuses?: Expr<Array<Expr<ContainerStatus>>>;
  resize?: Expr<string>;
  resourceClaimStatuses?: Expr<Array<Expr<PodResourceClaimStatus>>>;
  extendedResourceClaimStatus?: Expr<PodExtendedResourceClaimStatus>;
  allocatedResources?: Expr<Record<string, Expr<string | number>>>;
  resources?: Expr<ResourceRequirements>;
  nodeAllocatableResourceClaimStatuses?: Expr<Array<Expr<NodeAllocatableResourceClaimStatus>>>;
  volumeHealth?: Expr<Array<Expr<PodVolumeHealth>>>;
}

export interface PodTemplateSpec {
  metadata?: Expr<ObjectMeta>;
  spec?: Expr<PodSpec>;
}

export interface PodVolumeHealth {
  name: Expr<string>;
  healthConditions?: Expr<Array<Expr<VolumeHealthCondition>>>;
  lastTransitionTime?: Expr<string>;
}

export interface PortStatus {
  port: Expr<number>;
  protocol: Expr<string>;
  error?: Expr<string>;
}

export interface PortworxVolumeSource {
  volumeID: Expr<string>;
  fsType?: Expr<string>;
  readOnly?: Expr<boolean>;
}

export interface PreferredSchedulingTerm {
  weight: Expr<number>;
  preference: Expr<NodeSelectorTerm>;
}

export interface Probe extends ProbeHandler {
  initialDelaySeconds?: Expr<number>;
  timeoutSeconds?: Expr<number>;
  periodSeconds?: Expr<number>;
  successThreshold?: Expr<number>;
  failureThreshold?: Expr<number>;
  terminationGracePeriodSeconds?: Expr<number>;
}

export interface ProbeHandler {
  exec?: Expr<ExecAction>;
  httpGet?: Expr<HTTPGetAction>;
  tcpSocket?: Expr<TCPSocketAction>;
  grpc?: Expr<GRPCAction>;
}

export interface ProjectedVolumeSource {
  sources: Expr<Array<Expr<VolumeProjection>>>;
  defaultMode?: Expr<number>;
  defaultUser?: Expr<number>;
}

export interface QuobyteVolumeSource {
  registry: Expr<string>;
  volume: Expr<string>;
  readOnly?: Expr<boolean>;
  user?: Expr<string>;
  group?: Expr<string>;
  tenant?: Expr<string>;
}

export interface RBDVolumeSource {
  monitors: Expr<Array<Expr<string>>>;
  image: Expr<string>;
  fsType?: Expr<string>;
  pool?: Expr<string>;
  user?: Expr<string>;
  keyring?: Expr<string>;
  secretRef?: Expr<LocalObjectReference>;
  readOnly?: Expr<boolean>;
}

export interface ResourceClaim {
  name: Expr<string>;
  request?: Expr<string>;
}

export interface ResourceFieldSelector {
  containerName?: Expr<string>;
  resource: Expr<string>;
  divisor?: Expr<string | number>;
}

export interface ResourceHealth {
  resourceID: Expr<string>;
  health?: Expr<string>;
  message?: Expr<string>;
}

export interface ResourceRequirements {
  limits?: Expr<Record<string, Expr<string | number>>>;
  requests?: Expr<Record<string, Expr<string | number>>>;
  claims?: Expr<Array<Expr<ResourceClaim>>>;
}

export interface ResourceStatus {
  name: Expr<string>;
  resources?: Expr<Array<Expr<ResourceHealth>>>;
}

export interface RollingUpdateDeployment {
  maxUnavailable?: Expr<number | string>;
  maxSurge?: Expr<number | string>;
}

export interface SELinuxOptions {
  user?: Expr<string>;
  role?: Expr<string>;
  type?: Expr<string>;
  level?: Expr<string>;
}

export interface ScaleIOVolumeSource {
  gateway: Expr<string>;
  system: Expr<string>;
  secretRef?: Expr<LocalObjectReference>;
  sslEnabled?: Expr<boolean>;
  protectionDomain?: Expr<string>;
  storagePool?: Expr<string>;
  storageMode?: Expr<string>;
  volumeName?: Expr<string>;
  fsType?: Expr<string>;
  readOnly?: Expr<boolean>;
}

export interface SeccompProfile {
  type: Expr<string>;
  localhostProfile?: Expr<string>;
}

export interface Secret {
  apiVersion?: Expr<string>;
  kind?: Expr<string>;
  metadata?: Expr<ObjectMeta>;
  immutable?: Expr<boolean>;
  data?: Expr<Record<string, Expr<string>>>;
  stringData?: Expr<Record<string, Expr<string>>>;
  type?: Expr<string>;
}

export interface SecretEnvSource extends LocalObjectReference {
  optional?: Expr<boolean>;
}

export interface SecretKeySelector extends LocalObjectReference {
  key: Expr<string>;
  optional?: Expr<boolean>;
}

export interface SecretProjection extends LocalObjectReference {
  items?: Expr<Array<Expr<KeyToPath>>>;
  optional?: Expr<boolean>;
}

export interface SecretVolumeSource {
  secretName?: Expr<string>;
  items?: Expr<Array<Expr<KeyToPath>>>;
  defaultMode?: Expr<number>;
  optional?: Expr<boolean>;
  defaultUser?: Expr<number>;
}

export interface SecurityContext {
  capabilities?: Expr<Capabilities>;
  privileged?: Expr<boolean>;
  seLinuxOptions?: Expr<SELinuxOptions>;
  windowsOptions?: Expr<WindowsSecurityContextOptions>;
  runAsUser?: Expr<number>;
  runAsGroup?: Expr<number>;
  runAsNonRoot?: Expr<boolean>;
  readOnlyRootFilesystem?: Expr<boolean>;
  allowPrivilegeEscalation?: Expr<boolean>;
  procMount?: Expr<string>;
  seccompProfile?: Expr<SeccompProfile>;
  appArmorProfile?: Expr<AppArmorProfile>;
}

export interface Service {
  apiVersion?: Expr<string>;
  kind?: Expr<string>;
  metadata?: Expr<ObjectMeta>;
  spec?: Expr<ServiceSpec>;
  status?: Expr<ServiceStatus>;
}

export interface ServiceAccount {
  apiVersion?: Expr<string>;
  kind?: Expr<string>;
  metadata?: Expr<ObjectMeta>;
  secrets?: Expr<Array<Expr<ObjectReference>>>;
  imagePullSecrets?: Expr<Array<Expr<LocalObjectReference>>>;
  automountServiceAccountToken?: Expr<boolean>;
}

export interface ServiceAccountTokenProjection {
  audience?: Expr<string>;
  expirationSeconds?: Expr<number>;
  path: Expr<string>;
  user?: Expr<number>;
}

export interface ServicePort {
  name?: Expr<string>;
  protocol?: Expr<string>;
  appProtocol?: Expr<string>;
  port: Expr<number>;
  targetPort?: Expr<number | string>;
  nodePort?: Expr<number>;
}

export interface ServiceSpec {
  ports?: Expr<Array<Expr<ServicePort>>>;
  selector?: Expr<Record<string, Expr<string>>>;
  clusterIP?: Expr<string>;
  clusterIPs?: Expr<Array<Expr<string>>>;
  type?: Expr<string>;
  externalIPs?: Expr<Array<Expr<string>>>;
  sessionAffinity?: Expr<string>;
  loadBalancerIP?: Expr<string>;
  loadBalancerSourceRanges?: Expr<Array<Expr<string>>>;
  externalName?: Expr<string>;
  externalTrafficPolicy?: Expr<string>;
  healthCheckNodePort?: Expr<number>;
  publishNotReadyAddresses?: Expr<boolean>;
  sessionAffinityConfig?: Expr<SessionAffinityConfig>;
  ipFamilies?: Expr<Array<Expr<string>>>;
  ipFamilyPolicy?: Expr<string>;
  allocateLoadBalancerNodePorts?: Expr<boolean>;
  loadBalancerClass?: Expr<string>;
  internalTrafficPolicy?: Expr<string>;
  trafficDistribution?: Expr<string>;
}

export interface ServiceStatus {
  loadBalancer?: Expr<LoadBalancerStatus>;
  conditions?: Expr<Array<Expr<Condition>>>;
}

export interface SessionAffinityConfig {
  clientIP?: Expr<ClientIPConfig>;
}

export interface SleepAction {
  seconds: Expr<number>;
}

export interface StorageOSVolumeSource {
  volumeName?: Expr<string>;
  volumeNamespace?: Expr<string>;
  fsType?: Expr<string>;
  readOnly?: Expr<boolean>;
  secretRef?: Expr<LocalObjectReference>;
}

export interface SuccessPolicy {
  rules: Expr<Array<Expr<SuccessPolicyRule>>>;
}

export interface SuccessPolicyRule {
  succeededIndexes?: Expr<string>;
  succeededCount?: Expr<number>;
}

export interface Sysctl {
  name: Expr<string>;
  value: Expr<string>;
}

export interface TCPSocketAction {
  port: Expr<number | string>;
  host?: Expr<string>;
}

export interface Toleration {
  key?: Expr<string>;
  operator?: Expr<string>;
  value?: Expr<string>;
  effect?: Expr<string>;
  tolerationSeconds?: Expr<number>;
}

export interface TopologyConstraint {
  key: Expr<string>;
}

export interface TopologySpreadConstraint {
  maxSkew: Expr<number>;
  topologyKey: Expr<string>;
  whenUnsatisfiable: Expr<string>;
  labelSelector?: Expr<LabelSelector>;
  minDomains?: Expr<number>;
  nodeAffinityPolicy?: Expr<string>;
  nodeTaintsPolicy?: Expr<string>;
  matchLabelKeys?: Expr<Array<Expr<string>>>;
}

export interface TypeMeta {
  kind?: Expr<string>;
  apiVersion?: Expr<string>;
}

export interface TypedLocalObjectReference {
  apiGroup?: Expr<string>;
  kind: Expr<string>;
  name: Expr<string>;
}

export interface TypedObjectReference {
  apiGroup?: Expr<string>;
  kind: Expr<string>;
  name: Expr<string>;
  namespace?: Expr<string>;
}

export interface UncountedTerminatedPods {
  succeeded?: Expr<Array<Expr<string>>>;
  failed?: Expr<Array<Expr<string>>>;
}

export interface Volume extends VolumeSource {
  name: Expr<string>;
}

export interface VolumeDevice {
  name: Expr<string>;
  devicePath: Expr<string>;
}

export interface VolumeHealthCondition {
  status: Expr<string>;
  reason: Expr<string>;
  message?: Expr<string>;
}

export interface VolumeMount {
  name: Expr<string>;
  readOnly?: Expr<boolean>;
  recursiveReadOnly?: Expr<string>;
  mountPath: Expr<string>;
  subPath?: Expr<string>;
  mountPropagation?: Expr<string>;
  subPathExpr?: Expr<string>;
  bindMountOptions?: Expr<Array<Expr<string>>>;
}

export interface VolumeMountStatus {
  name: Expr<string>;
  mountPath: Expr<string>;
  readOnly?: Expr<boolean>;
  recursiveReadOnly?: Expr<string>;
  volumeStatus?: Expr<VolumeStatus>;
}

export interface VolumeProjection {
  secret?: Expr<SecretProjection>;
  downwardAPI?: Expr<DownwardAPIProjection>;
  configMap?: Expr<ConfigMapProjection>;
  serviceAccountToken?: Expr<ServiceAccountTokenProjection>;
  clusterTrustBundle?: Expr<ClusterTrustBundleProjection>;
  podCertificate?: Expr<PodCertificateProjection>;
}

export interface VolumeResourceRequirements {
  limits?: Expr<Record<string, Expr<string | number>>>;
  requests?: Expr<Record<string, Expr<string | number>>>;
}

export interface VolumeSource {
  hostPath?: Expr<HostPathVolumeSource>;
  emptyDir?: Expr<EmptyDirVolumeSource>;
  gcePersistentDisk?: Expr<GCEPersistentDiskVolumeSource>;
  awsElasticBlockStore?: Expr<AWSElasticBlockStoreVolumeSource>;
  gitRepo?: Expr<GitRepoVolumeSource>;
  secret?: Expr<SecretVolumeSource>;
  nfs?: Expr<NFSVolumeSource>;
  iscsi?: Expr<ISCSIVolumeSource>;
  glusterfs?: Expr<GlusterfsVolumeSource>;
  persistentVolumeClaim?: Expr<PersistentVolumeClaimVolumeSource>;
  rbd?: Expr<RBDVolumeSource>;
  flexVolume?: Expr<FlexVolumeSource>;
  cinder?: Expr<CinderVolumeSource>;
  cephfs?: Expr<CephFSVolumeSource>;
  flocker?: Expr<FlockerVolumeSource>;
  downwardAPI?: Expr<DownwardAPIVolumeSource>;
  fc?: Expr<FCVolumeSource>;
  azureFile?: Expr<AzureFileVolumeSource>;
  configMap?: Expr<ConfigMapVolumeSource>;
  vsphereVolume?: Expr<VsphereVirtualDiskVolumeSource>;
  quobyte?: Expr<QuobyteVolumeSource>;
  azureDisk?: Expr<AzureDiskVolumeSource>;
  photonPersistentDisk?: Expr<PhotonPersistentDiskVolumeSource>;
  projected?: Expr<ProjectedVolumeSource>;
  portworxVolume?: Expr<PortworxVolumeSource>;
  scaleIO?: Expr<ScaleIOVolumeSource>;
  storageos?: Expr<StorageOSVolumeSource>;
  csi?: Expr<CSIVolumeSource>;
  ephemeral?: Expr<EphemeralVolumeSource>;
  image?: Expr<ImageVolumeSource>;
}

export interface VolumeStatus {
  image?: Expr<ImageVolumeStatus>;
}

export interface VsphereVirtualDiskVolumeSource {
  volumePath: Expr<string>;
  fsType?: Expr<string>;
  storagePolicyName?: Expr<string>;
  storagePolicyID?: Expr<string>;
}

export interface WeightedPodAffinityTerm {
  weight: Expr<number>;
  podAffinityTerm: Expr<PodAffinityTerm>;
}

export interface WindowsSecurityContextOptions {
  gmsaCredentialSpecName?: Expr<string>;
  gmsaCredentialSpec?: Expr<string>;
  runAsUserName?: Expr<string>;
  hostProcess?: Expr<boolean>;
}

export interface WorkloadPodGroupAllDisruptionMode {

}

export interface WorkloadPodGroupBasicSchedulingPolicy {

}

export interface WorkloadPodGroupDisruptionMode {
  single?: Expr<WorkloadPodGroupSingleDisruptionMode>;
  all?: Expr<WorkloadPodGroupAllDisruptionMode>;
}

export interface WorkloadPodGroupGangSchedulingPolicy {
  minCount?: Expr<number>;
}

export interface WorkloadPodGroupResourceClaim {
  name: Expr<string>;
  resourceClaimName?: Expr<string>;
  resourceClaimTemplateName?: Expr<string>;
}

export interface WorkloadPodGroupSchedulingConstraints {
  topology?: Expr<Array<Expr<TopologyConstraint>>>;
}

export interface WorkloadPodGroupSchedulingPolicy {
  basic?: Expr<WorkloadPodGroupBasicSchedulingPolicy>;
  gang?: Expr<WorkloadPodGroupGangSchedulingPolicy>;
}

export interface WorkloadPodGroupSingleDisruptionMode {

}
