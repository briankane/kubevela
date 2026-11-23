// Code generated from the Kubernetes API types; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.k8s

import io.kubevela.definitions.*

/** AWSElasticBlockStoreVolumeSource is the Kubernetes API type, every field taking a Val. */
class AWSElasticBlockStoreVolumeSource(
    val volumeID: Val<String>? = null,
    val fsType: Val<String>? = null,
    val partition: Val<Long>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<AWSElasticBlockStoreVolumeSource>, Published {
    override fun publish(): Any? = fields("volumeID" to volumeID, "fsType" to fsType, "partition" to partition, "readOnly" to readOnly)
}

/** AWSElasticBlockStoreVolumeSourceRef reads a AWSElasticBlockStoreVolumeSource through its fields. */
class AWSElasticBlockStoreVolumeSourceRef(val ref: Ref<AWSElasticBlockStoreVolumeSource>) {
    val volumeID: Ref<String> get() = ref.child("volumeID")
    val fsType: Ref<String> get() = ref.child("fsType")
    val partition: Ref<Long> get() = ref.child("partition")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** Affinity is the Kubernetes API type, every field taking a Val. */
class Affinity(
    val nodeAffinity: Val<NodeAffinity>? = null,
    val podAffinity: Val<PodAffinity>? = null,
    val podAntiAffinity: Val<PodAntiAffinity>? = null,
) : Val<Affinity>, Published {
    override fun publish(): Any? = fields("nodeAffinity" to nodeAffinity, "podAffinity" to podAffinity, "podAntiAffinity" to podAntiAffinity)
}

/** AffinityRef reads a Affinity through its fields. */
class AffinityRef(val ref: Ref<Affinity>) {
    val nodeAffinity: NodeAffinityRef get() = NodeAffinityRef(ref.child("nodeAffinity"))
    val podAffinity: PodAffinityRef get() = PodAffinityRef(ref.child("podAffinity"))
    val podAntiAffinity: PodAntiAffinityRef get() = PodAntiAffinityRef(ref.child("podAntiAffinity"))
}

/** AppArmorProfile is the Kubernetes API type, every field taking a Val. */
class AppArmorProfile(
    val type: Val<String>? = null,
    val localhostProfile: Val<String>? = null,
) : Val<AppArmorProfile>, Published {
    override fun publish(): Any? = fields("type" to type, "localhostProfile" to localhostProfile)
}

/** AppArmorProfileRef reads a AppArmorProfile through its fields. */
class AppArmorProfileRef(val ref: Ref<AppArmorProfile>) {
    val type: Ref<String> get() = ref.child("type")
    val localhostProfile: Ref<String> get() = ref.child("localhostProfile")
}

/** AzureDiskVolumeSource is the Kubernetes API type, every field taking a Val. */
class AzureDiskVolumeSource(
    val diskName: Val<String>? = null,
    val diskURI: Val<String>? = null,
    val cachingMode: Val<String>? = null,
    val fsType: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
    val kind: Val<String>? = null,
) : Val<AzureDiskVolumeSource>, Published {
    override fun publish(): Any? = fields("diskName" to diskName, "diskURI" to diskURI, "cachingMode" to cachingMode, "fsType" to fsType, "readOnly" to readOnly, "kind" to kind)
}

/** AzureDiskVolumeSourceRef reads a AzureDiskVolumeSource through its fields. */
class AzureDiskVolumeSourceRef(val ref: Ref<AzureDiskVolumeSource>) {
    val diskName: Ref<String> get() = ref.child("diskName")
    val diskURI: Ref<String> get() = ref.child("diskURI")
    val cachingMode: Ref<String> get() = ref.child("cachingMode")
    val fsType: Ref<String> get() = ref.child("fsType")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val kind: Ref<String> get() = ref.child("kind")
}

/** AzureFileVolumeSource is the Kubernetes API type, every field taking a Val. */
class AzureFileVolumeSource(
    val secretName: Val<String>? = null,
    val shareName: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<AzureFileVolumeSource>, Published {
    override fun publish(): Any? = fields("secretName" to secretName, "shareName" to shareName, "readOnly" to readOnly)
}

/** AzureFileVolumeSourceRef reads a AzureFileVolumeSource through its fields. */
class AzureFileVolumeSourceRef(val ref: Ref<AzureFileVolumeSource>) {
    val secretName: Ref<String> get() = ref.child("secretName")
    val shareName: Ref<String> get() = ref.child("shareName")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** CSIVolumeSource is the Kubernetes API type, every field taking a Val. */
class CSIVolumeSource(
    val driver: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
    val fsType: Val<String>? = null,
    val volumeAttributes: Val<Map<String, Val<String>>>? = null,
    val nodePublishSecretRef: Val<LocalObjectReference>? = null,
) : Val<CSIVolumeSource>, Published {
    override fun publish(): Any? = fields("driver" to driver, "readOnly" to readOnly, "fsType" to fsType, "volumeAttributes" to volumeAttributes, "nodePublishSecretRef" to nodePublishSecretRef)
}

/** CSIVolumeSourceRef reads a CSIVolumeSource through its fields. */
class CSIVolumeSourceRef(val ref: Ref<CSIVolumeSource>) {
    val driver: Ref<String> get() = ref.child("driver")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val fsType: Ref<String> get() = ref.child("fsType")
    val volumeAttributes: Ref<Map<String, Val<String>>> get() = ref.child("volumeAttributes")
    val nodePublishSecretRef: LocalObjectReferenceRef get() = LocalObjectReferenceRef(ref.child("nodePublishSecretRef"))
}

/** Capabilities is the Kubernetes API type, every field taking a Val. */
class Capabilities(
    val add: Val<List<Val<String>>>? = null,
    val drop: Val<List<Val<String>>>? = null,
) : Val<Capabilities>, Published {
    override fun publish(): Any? = fields("add" to add, "drop" to drop)
}

/** CapabilitiesRef reads a Capabilities through its fields. */
class CapabilitiesRef(val ref: Ref<Capabilities>) {
    val add: Ref<List<Val<String>>> get() = ref.child("add")
    val drop: Ref<List<Val<String>>> get() = ref.child("drop")
}

/** CephFSVolumeSource is the Kubernetes API type, every field taking a Val. */
class CephFSVolumeSource(
    val monitors: Val<List<Val<String>>>? = null,
    val path: Val<String>? = null,
    val user: Val<String>? = null,
    val secretFile: Val<String>? = null,
    val secretRef: Val<LocalObjectReference>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<CephFSVolumeSource>, Published {
    override fun publish(): Any? = fields("monitors" to monitors, "path" to path, "user" to user, "secretFile" to secretFile, "secretRef" to secretRef, "readOnly" to readOnly)
}

/** CephFSVolumeSourceRef reads a CephFSVolumeSource through its fields. */
class CephFSVolumeSourceRef(val ref: Ref<CephFSVolumeSource>) {
    val monitors: Ref<List<Val<String>>> get() = ref.child("monitors")
    val path: Ref<String> get() = ref.child("path")
    val user: Ref<String> get() = ref.child("user")
    val secretFile: Ref<String> get() = ref.child("secretFile")
    val secretRef: LocalObjectReferenceRef get() = LocalObjectReferenceRef(ref.child("secretRef"))
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** CinderVolumeSource is the Kubernetes API type, every field taking a Val. */
class CinderVolumeSource(
    val volumeID: Val<String>? = null,
    val fsType: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
    val secretRef: Val<LocalObjectReference>? = null,
) : Val<CinderVolumeSource>, Published {
    override fun publish(): Any? = fields("volumeID" to volumeID, "fsType" to fsType, "readOnly" to readOnly, "secretRef" to secretRef)
}

/** CinderVolumeSourceRef reads a CinderVolumeSource through its fields. */
class CinderVolumeSourceRef(val ref: Ref<CinderVolumeSource>) {
    val volumeID: Ref<String> get() = ref.child("volumeID")
    val fsType: Ref<String> get() = ref.child("fsType")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val secretRef: LocalObjectReferenceRef get() = LocalObjectReferenceRef(ref.child("secretRef"))
}

/** ClientIPConfig is the Kubernetes API type, every field taking a Val. */
class ClientIPConfig(
    val timeoutSeconds: Val<Long>? = null,
) : Val<ClientIPConfig>, Published {
    override fun publish(): Any? = fields("timeoutSeconds" to timeoutSeconds)
}

/** ClientIPConfigRef reads a ClientIPConfig through its fields. */
class ClientIPConfigRef(val ref: Ref<ClientIPConfig>) {
    val timeoutSeconds: Ref<Long> get() = ref.child("timeoutSeconds")
}

/** ClusterTrustBundleProjection is the Kubernetes API type, every field taking a Val. */
class ClusterTrustBundleProjection(
    val name: Val<String>? = null,
    val signerName: Val<String>? = null,
    val labelSelector: Val<LabelSelector>? = null,
    val optional: Val<Boolean>? = null,
    val path: Val<String>? = null,
    val user: Val<Long>? = null,
) : Val<ClusterTrustBundleProjection>, Published {
    override fun publish(): Any? = fields("name" to name, "signerName" to signerName, "labelSelector" to labelSelector, "optional" to optional, "path" to path, "user" to user)
}

/** ClusterTrustBundleProjectionRef reads a ClusterTrustBundleProjection through its fields. */
class ClusterTrustBundleProjectionRef(val ref: Ref<ClusterTrustBundleProjection>) {
    val name: Ref<String> get() = ref.child("name")
    val signerName: Ref<String> get() = ref.child("signerName")
    val labelSelector: LabelSelectorRef get() = LabelSelectorRef(ref.child("labelSelector"))
    val optional: Ref<Boolean> get() = ref.child("optional")
    val path: Ref<String> get() = ref.child("path")
    val user: Ref<Long> get() = ref.child("user")
}

/** Condition is the Kubernetes API type, every field taking a Val. */
class Condition(
    val type: Val<String>? = null,
    val status: Val<String>? = null,
    val observedGeneration: Val<Long>? = null,
    val lastTransitionTime: Val<String>? = null,
    val reason: Val<String>? = null,
    val message: Val<String>? = null,
) : Val<Condition>, Published {
    override fun publish(): Any? = fields("type" to type, "status" to status, "observedGeneration" to observedGeneration, "lastTransitionTime" to lastTransitionTime, "reason" to reason, "message" to message)
}

/** ConditionRef reads a Condition through its fields. */
class ConditionRef(val ref: Ref<Condition>) {
    val type: Ref<String> get() = ref.child("type")
    val status: Ref<String> get() = ref.child("status")
    val observedGeneration: Ref<Long> get() = ref.child("observedGeneration")
    val lastTransitionTime: Ref<String> get() = ref.child("lastTransitionTime")
    val reason: Ref<String> get() = ref.child("reason")
    val message: Ref<String> get() = ref.child("message")
}

/** ConfigMap is the Kubernetes API type, every field taking a Val. */
class ConfigMap(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<ObjectMeta>? = null,
    val immutable: Val<Boolean>? = null,
    val data: Val<Map<String, Val<String>>>? = null,
    val binaryData: Val<Map<String, Val<String>>>? = null,
) : Val<ConfigMap>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata, "immutable" to immutable, "data" to data, "binaryData" to binaryData)
}

/** ConfigMapRef reads a ConfigMap through its fields. */
class ConfigMapRef(val ref: Ref<ConfigMap>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val immutable: Ref<Boolean> get() = ref.child("immutable")
    val data: Ref<Map<String, Val<String>>> get() = ref.child("data")
    val binaryData: Ref<Map<String, Val<String>>> get() = ref.child("binaryData")
}

/** ConfigMapEnvSource is the Kubernetes API type, every field taking a Val. */
class ConfigMapEnvSource(
    val name: Val<String>? = null,
    val optional: Val<Boolean>? = null,
) : Val<ConfigMapEnvSource>, Published {
    override fun publish(): Any? = fields("name" to name, "optional" to optional)
}

/** ConfigMapEnvSourceRef reads a ConfigMapEnvSource through its fields. */
class ConfigMapEnvSourceRef(val ref: Ref<ConfigMapEnvSource>) {
    val name: Ref<String> get() = ref.child("name")
    val optional: Ref<Boolean> get() = ref.child("optional")
}

/** ConfigMapKeySelector is the Kubernetes API type, every field taking a Val. */
class ConfigMapKeySelector(
    val name: Val<String>? = null,
    val key: Val<String>? = null,
    val optional: Val<Boolean>? = null,
) : Val<ConfigMapKeySelector>, Published {
    override fun publish(): Any? = fields("name" to name, "key" to key, "optional" to optional)
}

/** ConfigMapKeySelectorRef reads a ConfigMapKeySelector through its fields. */
class ConfigMapKeySelectorRef(val ref: Ref<ConfigMapKeySelector>) {
    val name: Ref<String> get() = ref.child("name")
    val key: Ref<String> get() = ref.child("key")
    val optional: Ref<Boolean> get() = ref.child("optional")
}

/** ConfigMapProjection is the Kubernetes API type, every field taking a Val. */
class ConfigMapProjection(
    val name: Val<String>? = null,
    val items: Val<List<Val<KeyToPath>>>? = null,
    val optional: Val<Boolean>? = null,
) : Val<ConfigMapProjection>, Published {
    override fun publish(): Any? = fields("name" to name, "items" to items, "optional" to optional)
}

/** ConfigMapProjectionRef reads a ConfigMapProjection through its fields. */
class ConfigMapProjectionRef(val ref: Ref<ConfigMapProjection>) {
    val name: Ref<String> get() = ref.child("name")
    val items: Ref<List<Val<KeyToPath>>> get() = ref.child("items")
    val optional: Ref<Boolean> get() = ref.child("optional")
}

/** ConfigMapVolumeSource is the Kubernetes API type, every field taking a Val. */
class ConfigMapVolumeSource(
    val name: Val<String>? = null,
    val items: Val<List<Val<KeyToPath>>>? = null,
    val defaultMode: Val<Long>? = null,
    val optional: Val<Boolean>? = null,
    val defaultUser: Val<Long>? = null,
) : Val<ConfigMapVolumeSource>, Published {
    override fun publish(): Any? = fields("name" to name, "items" to items, "defaultMode" to defaultMode, "optional" to optional, "defaultUser" to defaultUser)
}

/** ConfigMapVolumeSourceRef reads a ConfigMapVolumeSource through its fields. */
class ConfigMapVolumeSourceRef(val ref: Ref<ConfigMapVolumeSource>) {
    val name: Ref<String> get() = ref.child("name")
    val items: Ref<List<Val<KeyToPath>>> get() = ref.child("items")
    val defaultMode: Ref<Long> get() = ref.child("defaultMode")
    val optional: Ref<Boolean> get() = ref.child("optional")
    val defaultUser: Ref<Long> get() = ref.child("defaultUser")
}

/** Container is the Kubernetes API type, every field taking a Val. */
class Container(
    val name: Val<String>? = null,
    val image: Val<String>? = null,
    val command: Val<List<Val<String>>>? = null,
    val args: Val<List<Val<String>>>? = null,
    val workingDir: Val<String>? = null,
    val ports: Val<List<Val<ContainerPort>>>? = null,
    val envFrom: Val<List<Val<EnvFromSource>>>? = null,
    val env: Val<List<Val<EnvVar>>>? = null,
    val resources: Val<ResourceRequirements>? = null,
    val resizePolicy: Val<List<Val<ContainerResizePolicy>>>? = null,
    val restartPolicy: Val<String>? = null,
    val restartPolicyRules: Val<List<Val<ContainerRestartRule>>>? = null,
    val volumeMounts: Val<List<Val<VolumeMount>>>? = null,
    val volumeDevices: Val<List<Val<VolumeDevice>>>? = null,
    val livenessProbe: Val<Probe>? = null,
    val readinessProbe: Val<Probe>? = null,
    val startupProbe: Val<Probe>? = null,
    val lifecycle: Val<Lifecycle>? = null,
    val terminationMessagePath: Val<String>? = null,
    val terminationMessagePolicy: Val<String>? = null,
    val imagePullPolicy: Val<String>? = null,
    val securityContext: Val<SecurityContext>? = null,
    val stdin: Val<Boolean>? = null,
    val stdinOnce: Val<Boolean>? = null,
    val tty: Val<Boolean>? = null,
) : Val<Container>, Published {
    override fun publish(): Any? = fields("name" to name, "image" to image, "command" to command, "args" to args, "workingDir" to workingDir, "ports" to ports, "envFrom" to envFrom, "env" to env, "resources" to resources, "resizePolicy" to resizePolicy, "restartPolicy" to restartPolicy, "restartPolicyRules" to restartPolicyRules, "volumeMounts" to volumeMounts, "volumeDevices" to volumeDevices, "livenessProbe" to livenessProbe, "readinessProbe" to readinessProbe, "startupProbe" to startupProbe, "lifecycle" to lifecycle, "terminationMessagePath" to terminationMessagePath, "terminationMessagePolicy" to terminationMessagePolicy, "imagePullPolicy" to imagePullPolicy, "securityContext" to securityContext, "stdin" to stdin, "stdinOnce" to stdinOnce, "tty" to tty)
}

/** ContainerRef reads a Container through its fields. */
class ContainerRef(val ref: Ref<Container>) {
    val name: Ref<String> get() = ref.child("name")
    val image: Ref<String> get() = ref.child("image")
    val command: Ref<List<Val<String>>> get() = ref.child("command")
    val args: Ref<List<Val<String>>> get() = ref.child("args")
    val workingDir: Ref<String> get() = ref.child("workingDir")
    val ports: Ref<List<Val<ContainerPort>>> get() = ref.child("ports")
    val envFrom: Ref<List<Val<EnvFromSource>>> get() = ref.child("envFrom")
    val env: Ref<List<Val<EnvVar>>> get() = ref.child("env")
    val resources: ResourceRequirementsRef get() = ResourceRequirementsRef(ref.child("resources"))
    val resizePolicy: Ref<List<Val<ContainerResizePolicy>>> get() = ref.child("resizePolicy")
    val restartPolicy: Ref<String> get() = ref.child("restartPolicy")
    val restartPolicyRules: Ref<List<Val<ContainerRestartRule>>> get() = ref.child("restartPolicyRules")
    val volumeMounts: Ref<List<Val<VolumeMount>>> get() = ref.child("volumeMounts")
    val volumeDevices: Ref<List<Val<VolumeDevice>>> get() = ref.child("volumeDevices")
    val livenessProbe: ProbeRef get() = ProbeRef(ref.child("livenessProbe"))
    val readinessProbe: ProbeRef get() = ProbeRef(ref.child("readinessProbe"))
    val startupProbe: ProbeRef get() = ProbeRef(ref.child("startupProbe"))
    val lifecycle: LifecycleRef get() = LifecycleRef(ref.child("lifecycle"))
    val terminationMessagePath: Ref<String> get() = ref.child("terminationMessagePath")
    val terminationMessagePolicy: Ref<String> get() = ref.child("terminationMessagePolicy")
    val imagePullPolicy: Ref<String> get() = ref.child("imagePullPolicy")
    val securityContext: SecurityContextRef get() = SecurityContextRef(ref.child("securityContext"))
    val stdin: Ref<Boolean> get() = ref.child("stdin")
    val stdinOnce: Ref<Boolean> get() = ref.child("stdinOnce")
    val tty: Ref<Boolean> get() = ref.child("tty")
}

/** ContainerExtendedResourceRequest is the Kubernetes API type, every field taking a Val. */
class ContainerExtendedResourceRequest(
    val containerName: Val<String>? = null,
    val resourceName: Val<String>? = null,
    val requestName: Val<String>? = null,
) : Val<ContainerExtendedResourceRequest>, Published {
    override fun publish(): Any? = fields("containerName" to containerName, "resourceName" to resourceName, "requestName" to requestName)
}

/** ContainerExtendedResourceRequestRef reads a ContainerExtendedResourceRequest through its fields. */
class ContainerExtendedResourceRequestRef(val ref: Ref<ContainerExtendedResourceRequest>) {
    val containerName: Ref<String> get() = ref.child("containerName")
    val resourceName: Ref<String> get() = ref.child("resourceName")
    val requestName: Ref<String> get() = ref.child("requestName")
}

/** ContainerPort is the Kubernetes API type, every field taking a Val. */
class ContainerPort(
    val name: Val<String>? = null,
    val hostPort: Val<Long>? = null,
    val containerPort: Val<Long>? = null,
    val protocol: Val<String>? = null,
    val hostIP: Val<String>? = null,
) : Val<ContainerPort>, Published {
    override fun publish(): Any? = fields("name" to name, "hostPort" to hostPort, "containerPort" to containerPort, "protocol" to protocol, "hostIP" to hostIP)
}

/** ContainerPortRef reads a ContainerPort through its fields. */
class ContainerPortRef(val ref: Ref<ContainerPort>) {
    val name: Ref<String> get() = ref.child("name")
    val hostPort: Ref<Long> get() = ref.child("hostPort")
    val containerPort: Ref<Long> get() = ref.child("containerPort")
    val protocol: Ref<String> get() = ref.child("protocol")
    val hostIP: Ref<String> get() = ref.child("hostIP")
}

/** ContainerResizePolicy is the Kubernetes API type, every field taking a Val. */
class ContainerResizePolicy(
    val resourceName: Val<String>? = null,
    val restartPolicy: Val<String>? = null,
) : Val<ContainerResizePolicy>, Published {
    override fun publish(): Any? = fields("resourceName" to resourceName, "restartPolicy" to restartPolicy)
}

/** ContainerResizePolicyRef reads a ContainerResizePolicy through its fields. */
class ContainerResizePolicyRef(val ref: Ref<ContainerResizePolicy>) {
    val resourceName: Ref<String> get() = ref.child("resourceName")
    val restartPolicy: Ref<String> get() = ref.child("restartPolicy")
}

/** ContainerRestartRule is the Kubernetes API type, every field taking a Val. */
class ContainerRestartRule(
    val action: Val<String>? = null,
    val exitCodes: Val<ContainerRestartRuleOnExitCodes>? = null,
) : Val<ContainerRestartRule>, Published {
    override fun publish(): Any? = fields("action" to action, "exitCodes" to exitCodes)
}

/** ContainerRestartRuleRef reads a ContainerRestartRule through its fields. */
class ContainerRestartRuleRef(val ref: Ref<ContainerRestartRule>) {
    val action: Ref<String> get() = ref.child("action")
    val exitCodes: ContainerRestartRuleOnExitCodesRef get() = ContainerRestartRuleOnExitCodesRef(ref.child("exitCodes"))
}

/** ContainerRestartRuleOnExitCodes is the Kubernetes API type, every field taking a Val. */
class ContainerRestartRuleOnExitCodes(
    val operator: Val<String>? = null,
    val values: Val<List<Val<Long>>>? = null,
) : Val<ContainerRestartRuleOnExitCodes>, Published {
    override fun publish(): Any? = fields("operator" to operator, "values" to values)
}

/** ContainerRestartRuleOnExitCodesRef reads a ContainerRestartRuleOnExitCodes through its fields. */
class ContainerRestartRuleOnExitCodesRef(val ref: Ref<ContainerRestartRuleOnExitCodes>) {
    val operator: Ref<String> get() = ref.child("operator")
    val values: Ref<List<Val<Long>>> get() = ref.child("values")
}

/** ContainerState is the Kubernetes API type, every field taking a Val. */
class ContainerState(
    val waiting: Val<ContainerStateWaiting>? = null,
    val running: Val<ContainerStateRunning>? = null,
    val terminated: Val<ContainerStateTerminated>? = null,
) : Val<ContainerState>, Published {
    override fun publish(): Any? = fields("waiting" to waiting, "running" to running, "terminated" to terminated)
}

/** ContainerStateRef reads a ContainerState through its fields. */
class ContainerStateRef(val ref: Ref<ContainerState>) {
    val waiting: ContainerStateWaitingRef get() = ContainerStateWaitingRef(ref.child("waiting"))
    val running: ContainerStateRunningRef get() = ContainerStateRunningRef(ref.child("running"))
    val terminated: ContainerStateTerminatedRef get() = ContainerStateTerminatedRef(ref.child("terminated"))
}

/** ContainerStateRunning is the Kubernetes API type, every field taking a Val. */
class ContainerStateRunning(
    val startedAt: Val<String>? = null,
) : Val<ContainerStateRunning>, Published {
    override fun publish(): Any? = fields("startedAt" to startedAt)
}

/** ContainerStateRunningRef reads a ContainerStateRunning through its fields. */
class ContainerStateRunningRef(val ref: Ref<ContainerStateRunning>) {
    val startedAt: Ref<String> get() = ref.child("startedAt")
}

/** ContainerStateTerminated is the Kubernetes API type, every field taking a Val. */
class ContainerStateTerminated(
    val exitCode: Val<Long>? = null,
    val signal: Val<Long>? = null,
    val reason: Val<String>? = null,
    val message: Val<String>? = null,
    val startedAt: Val<String>? = null,
    val finishedAt: Val<String>? = null,
    val containerID: Val<String>? = null,
) : Val<ContainerStateTerminated>, Published {
    override fun publish(): Any? = fields("exitCode" to exitCode, "signal" to signal, "reason" to reason, "message" to message, "startedAt" to startedAt, "finishedAt" to finishedAt, "containerID" to containerID)
}

/** ContainerStateTerminatedRef reads a ContainerStateTerminated through its fields. */
class ContainerStateTerminatedRef(val ref: Ref<ContainerStateTerminated>) {
    val exitCode: Ref<Long> get() = ref.child("exitCode")
    val signal: Ref<Long> get() = ref.child("signal")
    val reason: Ref<String> get() = ref.child("reason")
    val message: Ref<String> get() = ref.child("message")
    val startedAt: Ref<String> get() = ref.child("startedAt")
    val finishedAt: Ref<String> get() = ref.child("finishedAt")
    val containerID: Ref<String> get() = ref.child("containerID")
}

/** ContainerStateWaiting is the Kubernetes API type, every field taking a Val. */
class ContainerStateWaiting(
    val reason: Val<String>? = null,
    val message: Val<String>? = null,
) : Val<ContainerStateWaiting>, Published {
    override fun publish(): Any? = fields("reason" to reason, "message" to message)
}

/** ContainerStateWaitingRef reads a ContainerStateWaiting through its fields. */
class ContainerStateWaitingRef(val ref: Ref<ContainerStateWaiting>) {
    val reason: Ref<String> get() = ref.child("reason")
    val message: Ref<String> get() = ref.child("message")
}

/** ContainerStatus is the Kubernetes API type, every field taking a Val. */
class ContainerStatus(
    val name: Val<String>? = null,
    val state: Val<ContainerState>? = null,
    val lastState: Val<ContainerState>? = null,
    val ready: Val<Boolean>? = null,
    val restartCount: Val<Long>? = null,
    val image: Val<String>? = null,
    val imageID: Val<String>? = null,
    val containerID: Val<String>? = null,
    val started: Val<Boolean>? = null,
    val allocatedResources: Val<Map<String, Val<String>>>? = null,
    val resources: Val<ResourceRequirements>? = null,
    val volumeMounts: Val<List<Val<VolumeMountStatus>>>? = null,
    val user: Val<ContainerUser>? = null,
    val allocatedResourcesStatus: Val<List<Val<ResourceStatus>>>? = null,
    val stopSignal: Val<String>? = null,
) : Val<ContainerStatus>, Published {
    override fun publish(): Any? = fields("name" to name, "state" to state, "lastState" to lastState, "ready" to ready, "restartCount" to restartCount, "image" to image, "imageID" to imageID, "containerID" to containerID, "started" to started, "allocatedResources" to allocatedResources, "resources" to resources, "volumeMounts" to volumeMounts, "user" to user, "allocatedResourcesStatus" to allocatedResourcesStatus, "stopSignal" to stopSignal)
}

/** ContainerStatusRef reads a ContainerStatus through its fields. */
class ContainerStatusRef(val ref: Ref<ContainerStatus>) {
    val name: Ref<String> get() = ref.child("name")
    val state: ContainerStateRef get() = ContainerStateRef(ref.child("state"))
    val lastState: ContainerStateRef get() = ContainerStateRef(ref.child("lastState"))
    val ready: Ref<Boolean> get() = ref.child("ready")
    val restartCount: Ref<Long> get() = ref.child("restartCount")
    val image: Ref<String> get() = ref.child("image")
    val imageID: Ref<String> get() = ref.child("imageID")
    val containerID: Ref<String> get() = ref.child("containerID")
    val started: Ref<Boolean> get() = ref.child("started")
    val allocatedResources: Ref<Map<String, Val<String>>> get() = ref.child("allocatedResources")
    val resources: ResourceRequirementsRef get() = ResourceRequirementsRef(ref.child("resources"))
    val volumeMounts: Ref<List<Val<VolumeMountStatus>>> get() = ref.child("volumeMounts")
    val user: ContainerUserRef get() = ContainerUserRef(ref.child("user"))
    val allocatedResourcesStatus: Ref<List<Val<ResourceStatus>>> get() = ref.child("allocatedResourcesStatus")
    val stopSignal: Ref<String> get() = ref.child("stopSignal")
}

/** ContainerUser is the Kubernetes API type, every field taking a Val. */
class ContainerUser(
    val linux: Val<LinuxContainerUser>? = null,
) : Val<ContainerUser>, Published {
    override fun publish(): Any? = fields("linux" to linux)
}

/** ContainerUserRef reads a ContainerUser through its fields. */
class ContainerUserRef(val ref: Ref<ContainerUser>) {
    val linux: LinuxContainerUserRef get() = LinuxContainerUserRef(ref.child("linux"))
}

/** Deployment is the Kubernetes API type, every field taking a Val. */
class Deployment(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<ObjectMeta>? = null,
    val spec: Val<DeploymentSpec>? = null,
    val status: Val<DeploymentStatus>? = null,
) : Val<Deployment>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata, "spec" to spec, "status" to status)
}

/** DeploymentRef reads a Deployment through its fields. */
class DeploymentRef(val ref: Ref<Deployment>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val spec: DeploymentSpecRef get() = DeploymentSpecRef(ref.child("spec"))
    val status: DeploymentStatusRef get() = DeploymentStatusRef(ref.child("status"))
}

/** DeploymentCondition is the Kubernetes API type, every field taking a Val. */
class DeploymentCondition(
    val type: Val<String>? = null,
    val status: Val<String>? = null,
    val lastUpdateTime: Val<String>? = null,
    val lastTransitionTime: Val<String>? = null,
    val reason: Val<String>? = null,
    val message: Val<String>? = null,
) : Val<DeploymentCondition>, Published {
    override fun publish(): Any? = fields("type" to type, "status" to status, "lastUpdateTime" to lastUpdateTime, "lastTransitionTime" to lastTransitionTime, "reason" to reason, "message" to message)
}

/** DeploymentConditionRef reads a DeploymentCondition through its fields. */
class DeploymentConditionRef(val ref: Ref<DeploymentCondition>) {
    val type: Ref<String> get() = ref.child("type")
    val status: Ref<String> get() = ref.child("status")
    val lastUpdateTime: Ref<String> get() = ref.child("lastUpdateTime")
    val lastTransitionTime: Ref<String> get() = ref.child("lastTransitionTime")
    val reason: Ref<String> get() = ref.child("reason")
    val message: Ref<String> get() = ref.child("message")
}

/** DeploymentSpec is the Kubernetes API type, every field taking a Val. */
class DeploymentSpec(
    val replicas: Val<Long>? = null,
    val selector: Val<LabelSelector>? = null,
    val template: Val<PodTemplateSpec>? = null,
    val strategy: Val<DeploymentStrategy>? = null,
    val minReadySeconds: Val<Long>? = null,
    val revisionHistoryLimit: Val<Long>? = null,
    val paused: Val<Boolean>? = null,
    val progressDeadlineSeconds: Val<Long>? = null,
) : Val<DeploymentSpec>, Published {
    override fun publish(): Any? = fields("replicas" to replicas, "selector" to selector, "template" to template, "strategy" to strategy, "minReadySeconds" to minReadySeconds, "revisionHistoryLimit" to revisionHistoryLimit, "paused" to paused, "progressDeadlineSeconds" to progressDeadlineSeconds)
}

/** DeploymentSpecRef reads a DeploymentSpec through its fields. */
class DeploymentSpecRef(val ref: Ref<DeploymentSpec>) {
    val replicas: Ref<Long> get() = ref.child("replicas")
    val selector: LabelSelectorRef get() = LabelSelectorRef(ref.child("selector"))
    val template: PodTemplateSpecRef get() = PodTemplateSpecRef(ref.child("template"))
    val strategy: DeploymentStrategyRef get() = DeploymentStrategyRef(ref.child("strategy"))
    val minReadySeconds: Ref<Long> get() = ref.child("minReadySeconds")
    val revisionHistoryLimit: Ref<Long> get() = ref.child("revisionHistoryLimit")
    val paused: Ref<Boolean> get() = ref.child("paused")
    val progressDeadlineSeconds: Ref<Long> get() = ref.child("progressDeadlineSeconds")
}

/** DeploymentStatus is the Kubernetes API type, every field taking a Val. */
class DeploymentStatus(
    val observedGeneration: Val<Long>? = null,
    val replicas: Val<Long>? = null,
    val updatedReplicas: Val<Long>? = null,
    val readyReplicas: Val<Long>? = null,
    val availableReplicas: Val<Long>? = null,
    val unavailableReplicas: Val<Long>? = null,
    val terminatingReplicas: Val<Long>? = null,
    val conditions: Val<List<Val<DeploymentCondition>>>? = null,
    val collisionCount: Val<Long>? = null,
) : Val<DeploymentStatus>, Published {
    override fun publish(): Any? = fields("observedGeneration" to observedGeneration, "replicas" to replicas, "updatedReplicas" to updatedReplicas, "readyReplicas" to readyReplicas, "availableReplicas" to availableReplicas, "unavailableReplicas" to unavailableReplicas, "terminatingReplicas" to terminatingReplicas, "conditions" to conditions, "collisionCount" to collisionCount)
}

/** DeploymentStatusRef reads a DeploymentStatus through its fields. */
class DeploymentStatusRef(val ref: Ref<DeploymentStatus>) {
    val observedGeneration: Ref<Long> get() = ref.child("observedGeneration")
    val replicas: Ref<Long> get() = ref.child("replicas")
    val updatedReplicas: Ref<Long> get() = ref.child("updatedReplicas")
    val readyReplicas: Ref<Long> get() = ref.child("readyReplicas")
    val availableReplicas: Ref<Long> get() = ref.child("availableReplicas")
    val unavailableReplicas: Ref<Long> get() = ref.child("unavailableReplicas")
    val terminatingReplicas: Ref<Long> get() = ref.child("terminatingReplicas")
    val conditions: Ref<List<Val<DeploymentCondition>>> get() = ref.child("conditions")
    val collisionCount: Ref<Long> get() = ref.child("collisionCount")
}

/** DeploymentStrategy is the Kubernetes API type, every field taking a Val. */
class DeploymentStrategy(
    val type: Val<String>? = null,
    val rollingUpdate: Val<RollingUpdateDeployment>? = null,
) : Val<DeploymentStrategy>, Published {
    override fun publish(): Any? = fields("type" to type, "rollingUpdate" to rollingUpdate)
}

/** DeploymentStrategyRef reads a DeploymentStrategy through its fields. */
class DeploymentStrategyRef(val ref: Ref<DeploymentStrategy>) {
    val type: Ref<String> get() = ref.child("type")
    val rollingUpdate: RollingUpdateDeploymentRef get() = RollingUpdateDeploymentRef(ref.child("rollingUpdate"))
}

/** DownwardAPIProjection is the Kubernetes API type, every field taking a Val. */
class DownwardAPIProjection(
    val items: Val<List<Val<DownwardAPIVolumeFile>>>? = null,
) : Val<DownwardAPIProjection>, Published {
    override fun publish(): Any? = fields("items" to items)
}

/** DownwardAPIProjectionRef reads a DownwardAPIProjection through its fields. */
class DownwardAPIProjectionRef(val ref: Ref<DownwardAPIProjection>) {
    val items: Ref<List<Val<DownwardAPIVolumeFile>>> get() = ref.child("items")
}

/** DownwardAPIVolumeFile is the Kubernetes API type, every field taking a Val. */
class DownwardAPIVolumeFile(
    val path: Val<String>? = null,
    val fieldRef: Val<ObjectFieldSelector>? = null,
    val resourceFieldRef: Val<ResourceFieldSelector>? = null,
    val mode: Val<Long>? = null,
    val user: Val<Long>? = null,
) : Val<DownwardAPIVolumeFile>, Published {
    override fun publish(): Any? = fields("path" to path, "fieldRef" to fieldRef, "resourceFieldRef" to resourceFieldRef, "mode" to mode, "user" to user)
}

/** DownwardAPIVolumeFileRef reads a DownwardAPIVolumeFile through its fields. */
class DownwardAPIVolumeFileRef(val ref: Ref<DownwardAPIVolumeFile>) {
    val path: Ref<String> get() = ref.child("path")
    val fieldRef: ObjectFieldSelectorRef get() = ObjectFieldSelectorRef(ref.child("fieldRef"))
    val resourceFieldRef: ResourceFieldSelectorRef get() = ResourceFieldSelectorRef(ref.child("resourceFieldRef"))
    val mode: Ref<Long> get() = ref.child("mode")
    val user: Ref<Long> get() = ref.child("user")
}

/** DownwardAPIVolumeSource is the Kubernetes API type, every field taking a Val. */
class DownwardAPIVolumeSource(
    val items: Val<List<Val<DownwardAPIVolumeFile>>>? = null,
    val defaultMode: Val<Long>? = null,
    val defaultUser: Val<Long>? = null,
) : Val<DownwardAPIVolumeSource>, Published {
    override fun publish(): Any? = fields("items" to items, "defaultMode" to defaultMode, "defaultUser" to defaultUser)
}

/** DownwardAPIVolumeSourceRef reads a DownwardAPIVolumeSource through its fields. */
class DownwardAPIVolumeSourceRef(val ref: Ref<DownwardAPIVolumeSource>) {
    val items: Ref<List<Val<DownwardAPIVolumeFile>>> get() = ref.child("items")
    val defaultMode: Ref<Long> get() = ref.child("defaultMode")
    val defaultUser: Ref<Long> get() = ref.child("defaultUser")
}

/** EmptyDirVolumeSource is the Kubernetes API type, every field taking a Val. */
class EmptyDirVolumeSource(
    val medium: Val<String>? = null,
    val sizeLimit: Val<String>? = null,
    val mode: Val<Long>? = null,
) : Val<EmptyDirVolumeSource>, Published {
    override fun publish(): Any? = fields("medium" to medium, "sizeLimit" to sizeLimit, "mode" to mode)
}

/** EmptyDirVolumeSourceRef reads a EmptyDirVolumeSource through its fields. */
class EmptyDirVolumeSourceRef(val ref: Ref<EmptyDirVolumeSource>) {
    val medium: Ref<String> get() = ref.child("medium")
    val sizeLimit: Ref<String> get() = ref.child("sizeLimit")
    val mode: Ref<Long> get() = ref.child("mode")
}

/** EndpointAddress is the Kubernetes API type, every field taking a Val. */
class EndpointAddress(
    val ip: Val<String>? = null,
    val hostname: Val<String>? = null,
    val nodeName: Val<String>? = null,
    val targetRef: Val<ObjectReference>? = null,
) : Val<EndpointAddress>, Published {
    override fun publish(): Any? = fields("ip" to ip, "hostname" to hostname, "nodeName" to nodeName, "targetRef" to targetRef)
}

/** EndpointAddressRef reads a EndpointAddress through its fields. */
class EndpointAddressRef(val ref: Ref<EndpointAddress>) {
    val ip: Ref<String> get() = ref.child("ip")
    val hostname: Ref<String> get() = ref.child("hostname")
    val nodeName: Ref<String> get() = ref.child("nodeName")
    val targetRef: ObjectReferenceRef get() = ObjectReferenceRef(ref.child("targetRef"))
}

/** EndpointPort is the Kubernetes API type, every field taking a Val. */
class EndpointPort(
    val name: Val<String>? = null,
    val port: Val<Long>? = null,
    val protocol: Val<String>? = null,
    val appProtocol: Val<String>? = null,
) : Val<EndpointPort>, Published {
    override fun publish(): Any? = fields("name" to name, "port" to port, "protocol" to protocol, "appProtocol" to appProtocol)
}

/** EndpointPortRef reads a EndpointPort through its fields. */
class EndpointPortRef(val ref: Ref<EndpointPort>) {
    val name: Ref<String> get() = ref.child("name")
    val port: Ref<Long> get() = ref.child("port")
    val protocol: Ref<String> get() = ref.child("protocol")
    val appProtocol: Ref<String> get() = ref.child("appProtocol")
}

/** EndpointSubset is the Kubernetes API type, every field taking a Val. */
class EndpointSubset(
    val addresses: Val<List<Val<EndpointAddress>>>? = null,
    val notReadyAddresses: Val<List<Val<EndpointAddress>>>? = null,
    val ports: Val<List<Val<EndpointPort>>>? = null,
) : Val<EndpointSubset>, Published {
    override fun publish(): Any? = fields("addresses" to addresses, "notReadyAddresses" to notReadyAddresses, "ports" to ports)
}

/** EndpointSubsetRef reads a EndpointSubset through its fields. */
class EndpointSubsetRef(val ref: Ref<EndpointSubset>) {
    val addresses: Ref<List<Val<EndpointAddress>>> get() = ref.child("addresses")
    val notReadyAddresses: Ref<List<Val<EndpointAddress>>> get() = ref.child("notReadyAddresses")
    val ports: Ref<List<Val<EndpointPort>>> get() = ref.child("ports")
}

/** Endpoints is the Kubernetes API type, every field taking a Val. */
class Endpoints(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<ObjectMeta>? = null,
    val subsets: Val<List<Val<EndpointSubset>>>? = null,
) : Val<Endpoints>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata, "subsets" to subsets)
}

/** EndpointsRef reads a Endpoints through its fields. */
class EndpointsRef(val ref: Ref<Endpoints>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val subsets: Ref<List<Val<EndpointSubset>>> get() = ref.child("subsets")
}

/** EnvFromSource is the Kubernetes API type, every field taking a Val. */
class EnvFromSource(
    val prefix: Val<String>? = null,
    val configMapRef: Val<ConfigMapEnvSource>? = null,
    val secretRef: Val<SecretEnvSource>? = null,
) : Val<EnvFromSource>, Published {
    override fun publish(): Any? = fields("prefix" to prefix, "configMapRef" to configMapRef, "secretRef" to secretRef)
}

/** EnvFromSourceRef reads a EnvFromSource through its fields. */
class EnvFromSourceRef(val ref: Ref<EnvFromSource>) {
    val prefix: Ref<String> get() = ref.child("prefix")
    val configMapRef: ConfigMapEnvSourceRef get() = ConfigMapEnvSourceRef(ref.child("configMapRef"))
    val secretRef: SecretEnvSourceRef get() = SecretEnvSourceRef(ref.child("secretRef"))
}

/** EnvVar is the Kubernetes API type, every field taking a Val. */
class EnvVar(
    val name: Val<String>? = null,
    val value: Val<String>? = null,
    val valueFrom: Val<EnvVarSource>? = null,
) : Val<EnvVar>, Published {
    override fun publish(): Any? = fields("name" to name, "value" to value, "valueFrom" to valueFrom)
}

/** EnvVarRef reads a EnvVar through its fields. */
class EnvVarRef(val ref: Ref<EnvVar>) {
    val name: Ref<String> get() = ref.child("name")
    val value: Ref<String> get() = ref.child("value")
    val valueFrom: EnvVarSourceRef get() = EnvVarSourceRef(ref.child("valueFrom"))
}

/** EnvVarSource is the Kubernetes API type, every field taking a Val. */
class EnvVarSource(
    val fieldRef: Val<ObjectFieldSelector>? = null,
    val resourceFieldRef: Val<ResourceFieldSelector>? = null,
    val configMapKeyRef: Val<ConfigMapKeySelector>? = null,
    val secretKeyRef: Val<SecretKeySelector>? = null,
    val fileKeyRef: Val<FileKeySelector>? = null,
) : Val<EnvVarSource>, Published {
    override fun publish(): Any? = fields("fieldRef" to fieldRef, "resourceFieldRef" to resourceFieldRef, "configMapKeyRef" to configMapKeyRef, "secretKeyRef" to secretKeyRef, "fileKeyRef" to fileKeyRef)
}

/** EnvVarSourceRef reads a EnvVarSource through its fields. */
class EnvVarSourceRef(val ref: Ref<EnvVarSource>) {
    val fieldRef: ObjectFieldSelectorRef get() = ObjectFieldSelectorRef(ref.child("fieldRef"))
    val resourceFieldRef: ResourceFieldSelectorRef get() = ResourceFieldSelectorRef(ref.child("resourceFieldRef"))
    val configMapKeyRef: ConfigMapKeySelectorRef get() = ConfigMapKeySelectorRef(ref.child("configMapKeyRef"))
    val secretKeyRef: SecretKeySelectorRef get() = SecretKeySelectorRef(ref.child("secretKeyRef"))
    val fileKeyRef: FileKeySelectorRef get() = FileKeySelectorRef(ref.child("fileKeyRef"))
}

/** EphemeralContainer is the Kubernetes API type, every field taking a Val. */
class EphemeralContainer(
    val name: Val<String>? = null,
    val image: Val<String>? = null,
    val command: Val<List<Val<String>>>? = null,
    val args: Val<List<Val<String>>>? = null,
    val workingDir: Val<String>? = null,
    val ports: Val<List<Val<ContainerPort>>>? = null,
    val envFrom: Val<List<Val<EnvFromSource>>>? = null,
    val env: Val<List<Val<EnvVar>>>? = null,
    val resources: Val<ResourceRequirements>? = null,
    val resizePolicy: Val<List<Val<ContainerResizePolicy>>>? = null,
    val restartPolicy: Val<String>? = null,
    val restartPolicyRules: Val<List<Val<ContainerRestartRule>>>? = null,
    val volumeMounts: Val<List<Val<VolumeMount>>>? = null,
    val volumeDevices: Val<List<Val<VolumeDevice>>>? = null,
    val livenessProbe: Val<Probe>? = null,
    val readinessProbe: Val<Probe>? = null,
    val startupProbe: Val<Probe>? = null,
    val lifecycle: Val<Lifecycle>? = null,
    val terminationMessagePath: Val<String>? = null,
    val terminationMessagePolicy: Val<String>? = null,
    val imagePullPolicy: Val<String>? = null,
    val securityContext: Val<SecurityContext>? = null,
    val stdin: Val<Boolean>? = null,
    val stdinOnce: Val<Boolean>? = null,
    val tty: Val<Boolean>? = null,
    val targetContainerName: Val<String>? = null,
) : Val<EphemeralContainer>, Published {
    override fun publish(): Any? = fields("name" to name, "image" to image, "command" to command, "args" to args, "workingDir" to workingDir, "ports" to ports, "envFrom" to envFrom, "env" to env, "resources" to resources, "resizePolicy" to resizePolicy, "restartPolicy" to restartPolicy, "restartPolicyRules" to restartPolicyRules, "volumeMounts" to volumeMounts, "volumeDevices" to volumeDevices, "livenessProbe" to livenessProbe, "readinessProbe" to readinessProbe, "startupProbe" to startupProbe, "lifecycle" to lifecycle, "terminationMessagePath" to terminationMessagePath, "terminationMessagePolicy" to terminationMessagePolicy, "imagePullPolicy" to imagePullPolicy, "securityContext" to securityContext, "stdin" to stdin, "stdinOnce" to stdinOnce, "tty" to tty, "targetContainerName" to targetContainerName)
}

/** EphemeralContainerRef reads a EphemeralContainer through its fields. */
class EphemeralContainerRef(val ref: Ref<EphemeralContainer>) {
    val name: Ref<String> get() = ref.child("name")
    val image: Ref<String> get() = ref.child("image")
    val command: Ref<List<Val<String>>> get() = ref.child("command")
    val args: Ref<List<Val<String>>> get() = ref.child("args")
    val workingDir: Ref<String> get() = ref.child("workingDir")
    val ports: Ref<List<Val<ContainerPort>>> get() = ref.child("ports")
    val envFrom: Ref<List<Val<EnvFromSource>>> get() = ref.child("envFrom")
    val env: Ref<List<Val<EnvVar>>> get() = ref.child("env")
    val resources: ResourceRequirementsRef get() = ResourceRequirementsRef(ref.child("resources"))
    val resizePolicy: Ref<List<Val<ContainerResizePolicy>>> get() = ref.child("resizePolicy")
    val restartPolicy: Ref<String> get() = ref.child("restartPolicy")
    val restartPolicyRules: Ref<List<Val<ContainerRestartRule>>> get() = ref.child("restartPolicyRules")
    val volumeMounts: Ref<List<Val<VolumeMount>>> get() = ref.child("volumeMounts")
    val volumeDevices: Ref<List<Val<VolumeDevice>>> get() = ref.child("volumeDevices")
    val livenessProbe: ProbeRef get() = ProbeRef(ref.child("livenessProbe"))
    val readinessProbe: ProbeRef get() = ProbeRef(ref.child("readinessProbe"))
    val startupProbe: ProbeRef get() = ProbeRef(ref.child("startupProbe"))
    val lifecycle: LifecycleRef get() = LifecycleRef(ref.child("lifecycle"))
    val terminationMessagePath: Ref<String> get() = ref.child("terminationMessagePath")
    val terminationMessagePolicy: Ref<String> get() = ref.child("terminationMessagePolicy")
    val imagePullPolicy: Ref<String> get() = ref.child("imagePullPolicy")
    val securityContext: SecurityContextRef get() = SecurityContextRef(ref.child("securityContext"))
    val stdin: Ref<Boolean> get() = ref.child("stdin")
    val stdinOnce: Ref<Boolean> get() = ref.child("stdinOnce")
    val tty: Ref<Boolean> get() = ref.child("tty")
    val targetContainerName: Ref<String> get() = ref.child("targetContainerName")
}

/** EphemeralContainerCommon is the Kubernetes API type, every field taking a Val. */
class EphemeralContainerCommon(
    val name: Val<String>? = null,
    val image: Val<String>? = null,
    val command: Val<List<Val<String>>>? = null,
    val args: Val<List<Val<String>>>? = null,
    val workingDir: Val<String>? = null,
    val ports: Val<List<Val<ContainerPort>>>? = null,
    val envFrom: Val<List<Val<EnvFromSource>>>? = null,
    val env: Val<List<Val<EnvVar>>>? = null,
    val resources: Val<ResourceRequirements>? = null,
    val resizePolicy: Val<List<Val<ContainerResizePolicy>>>? = null,
    val restartPolicy: Val<String>? = null,
    val restartPolicyRules: Val<List<Val<ContainerRestartRule>>>? = null,
    val volumeMounts: Val<List<Val<VolumeMount>>>? = null,
    val volumeDevices: Val<List<Val<VolumeDevice>>>? = null,
    val livenessProbe: Val<Probe>? = null,
    val readinessProbe: Val<Probe>? = null,
    val startupProbe: Val<Probe>? = null,
    val lifecycle: Val<Lifecycle>? = null,
    val terminationMessagePath: Val<String>? = null,
    val terminationMessagePolicy: Val<String>? = null,
    val imagePullPolicy: Val<String>? = null,
    val securityContext: Val<SecurityContext>? = null,
    val stdin: Val<Boolean>? = null,
    val stdinOnce: Val<Boolean>? = null,
    val tty: Val<Boolean>? = null,
) : Val<EphemeralContainerCommon>, Published {
    override fun publish(): Any? = fields("name" to name, "image" to image, "command" to command, "args" to args, "workingDir" to workingDir, "ports" to ports, "envFrom" to envFrom, "env" to env, "resources" to resources, "resizePolicy" to resizePolicy, "restartPolicy" to restartPolicy, "restartPolicyRules" to restartPolicyRules, "volumeMounts" to volumeMounts, "volumeDevices" to volumeDevices, "livenessProbe" to livenessProbe, "readinessProbe" to readinessProbe, "startupProbe" to startupProbe, "lifecycle" to lifecycle, "terminationMessagePath" to terminationMessagePath, "terminationMessagePolicy" to terminationMessagePolicy, "imagePullPolicy" to imagePullPolicy, "securityContext" to securityContext, "stdin" to stdin, "stdinOnce" to stdinOnce, "tty" to tty)
}

/** EphemeralContainerCommonRef reads a EphemeralContainerCommon through its fields. */
class EphemeralContainerCommonRef(val ref: Ref<EphemeralContainerCommon>) {
    val name: Ref<String> get() = ref.child("name")
    val image: Ref<String> get() = ref.child("image")
    val command: Ref<List<Val<String>>> get() = ref.child("command")
    val args: Ref<List<Val<String>>> get() = ref.child("args")
    val workingDir: Ref<String> get() = ref.child("workingDir")
    val ports: Ref<List<Val<ContainerPort>>> get() = ref.child("ports")
    val envFrom: Ref<List<Val<EnvFromSource>>> get() = ref.child("envFrom")
    val env: Ref<List<Val<EnvVar>>> get() = ref.child("env")
    val resources: ResourceRequirementsRef get() = ResourceRequirementsRef(ref.child("resources"))
    val resizePolicy: Ref<List<Val<ContainerResizePolicy>>> get() = ref.child("resizePolicy")
    val restartPolicy: Ref<String> get() = ref.child("restartPolicy")
    val restartPolicyRules: Ref<List<Val<ContainerRestartRule>>> get() = ref.child("restartPolicyRules")
    val volumeMounts: Ref<List<Val<VolumeMount>>> get() = ref.child("volumeMounts")
    val volumeDevices: Ref<List<Val<VolumeDevice>>> get() = ref.child("volumeDevices")
    val livenessProbe: ProbeRef get() = ProbeRef(ref.child("livenessProbe"))
    val readinessProbe: ProbeRef get() = ProbeRef(ref.child("readinessProbe"))
    val startupProbe: ProbeRef get() = ProbeRef(ref.child("startupProbe"))
    val lifecycle: LifecycleRef get() = LifecycleRef(ref.child("lifecycle"))
    val terminationMessagePath: Ref<String> get() = ref.child("terminationMessagePath")
    val terminationMessagePolicy: Ref<String> get() = ref.child("terminationMessagePolicy")
    val imagePullPolicy: Ref<String> get() = ref.child("imagePullPolicy")
    val securityContext: SecurityContextRef get() = SecurityContextRef(ref.child("securityContext"))
    val stdin: Ref<Boolean> get() = ref.child("stdin")
    val stdinOnce: Ref<Boolean> get() = ref.child("stdinOnce")
    val tty: Ref<Boolean> get() = ref.child("tty")
}

/** EphemeralVolumeSource is the Kubernetes API type, every field taking a Val. */
class EphemeralVolumeSource(
    val volumeClaimTemplate: Val<PersistentVolumeClaimTemplate>? = null,
) : Val<EphemeralVolumeSource>, Published {
    override fun publish(): Any? = fields("volumeClaimTemplate" to volumeClaimTemplate)
}

/** EphemeralVolumeSourceRef reads a EphemeralVolumeSource through its fields. */
class EphemeralVolumeSourceRef(val ref: Ref<EphemeralVolumeSource>) {
    val volumeClaimTemplate: PersistentVolumeClaimTemplateRef get() = PersistentVolumeClaimTemplateRef(ref.child("volumeClaimTemplate"))
}

/** EvictionResponder is the Kubernetes API type, every field taking a Val. */
class EvictionResponder(
    val name: Val<String>? = null,
    val priority: Val<Long>? = null,
) : Val<EvictionResponder>, Published {
    override fun publish(): Any? = fields("name" to name, "priority" to priority)
}

/** EvictionResponderRef reads a EvictionResponder through its fields. */
class EvictionResponderRef(val ref: Ref<EvictionResponder>) {
    val name: Ref<String> get() = ref.child("name")
    val priority: Ref<Long> get() = ref.child("priority")
}

/** ExecAction is the Kubernetes API type, every field taking a Val. */
class ExecAction(
    val command: Val<List<Val<String>>>? = null,
) : Val<ExecAction>, Published {
    override fun publish(): Any? = fields("command" to command)
}

/** ExecActionRef reads a ExecAction through its fields. */
class ExecActionRef(val ref: Ref<ExecAction>) {
    val command: Ref<List<Val<String>>> get() = ref.child("command")
}

/** FCVolumeSource is the Kubernetes API type, every field taking a Val. */
class FCVolumeSource(
    val targetWWNs: Val<List<Val<String>>>? = null,
    val lun: Val<Long>? = null,
    val fsType: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
    val wwids: Val<List<Val<String>>>? = null,
) : Val<FCVolumeSource>, Published {
    override fun publish(): Any? = fields("targetWWNs" to targetWWNs, "lun" to lun, "fsType" to fsType, "readOnly" to readOnly, "wwids" to wwids)
}

/** FCVolumeSourceRef reads a FCVolumeSource through its fields. */
class FCVolumeSourceRef(val ref: Ref<FCVolumeSource>) {
    val targetWWNs: Ref<List<Val<String>>> get() = ref.child("targetWWNs")
    val lun: Ref<Long> get() = ref.child("lun")
    val fsType: Ref<String> get() = ref.child("fsType")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val wwids: Ref<List<Val<String>>> get() = ref.child("wwids")
}

/** FieldsV1 is the Kubernetes API type, every field taking a Val. */
class FieldsV1 : Val<FieldsV1>, Published {
    override fun publish(): Any? = fields()
}

/** FieldsV1Ref reads a FieldsV1 through its fields. */
class FieldsV1Ref(val ref: Ref<FieldsV1>)

/** FileKeySelector is the Kubernetes API type, every field taking a Val. */
class FileKeySelector(
    val volumeName: Val<String>? = null,
    val path: Val<String>? = null,
    val key: Val<String>? = null,
    val optional: Val<Boolean>? = null,
) : Val<FileKeySelector>, Published {
    override fun publish(): Any? = fields("volumeName" to volumeName, "path" to path, "key" to key, "optional" to optional)
}

/** FileKeySelectorRef reads a FileKeySelector through its fields. */
class FileKeySelectorRef(val ref: Ref<FileKeySelector>) {
    val volumeName: Ref<String> get() = ref.child("volumeName")
    val path: Ref<String> get() = ref.child("path")
    val key: Ref<String> get() = ref.child("key")
    val optional: Ref<Boolean> get() = ref.child("optional")
}

/** FlexVolumeSource is the Kubernetes API type, every field taking a Val. */
class FlexVolumeSource(
    val driver: Val<String>? = null,
    val fsType: Val<String>? = null,
    val secretRef: Val<LocalObjectReference>? = null,
    val readOnly: Val<Boolean>? = null,
    val options: Val<Map<String, Val<String>>>? = null,
) : Val<FlexVolumeSource>, Published {
    override fun publish(): Any? = fields("driver" to driver, "fsType" to fsType, "secretRef" to secretRef, "readOnly" to readOnly, "options" to options)
}

/** FlexVolumeSourceRef reads a FlexVolumeSource through its fields. */
class FlexVolumeSourceRef(val ref: Ref<FlexVolumeSource>) {
    val driver: Ref<String> get() = ref.child("driver")
    val fsType: Ref<String> get() = ref.child("fsType")
    val secretRef: LocalObjectReferenceRef get() = LocalObjectReferenceRef(ref.child("secretRef"))
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val options: Ref<Map<String, Val<String>>> get() = ref.child("options")
}

/** FlockerVolumeSource is the Kubernetes API type, every field taking a Val. */
class FlockerVolumeSource(
    val datasetName: Val<String>? = null,
    val datasetUUID: Val<String>? = null,
) : Val<FlockerVolumeSource>, Published {
    override fun publish(): Any? = fields("datasetName" to datasetName, "datasetUUID" to datasetUUID)
}

/** FlockerVolumeSourceRef reads a FlockerVolumeSource through its fields. */
class FlockerVolumeSourceRef(val ref: Ref<FlockerVolumeSource>) {
    val datasetName: Ref<String> get() = ref.child("datasetName")
    val datasetUUID: Ref<String> get() = ref.child("datasetUUID")
}

/** GCEPersistentDiskVolumeSource is the Kubernetes API type, every field taking a Val. */
class GCEPersistentDiskVolumeSource(
    val pdName: Val<String>? = null,
    val fsType: Val<String>? = null,
    val partition: Val<Long>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<GCEPersistentDiskVolumeSource>, Published {
    override fun publish(): Any? = fields("pdName" to pdName, "fsType" to fsType, "partition" to partition, "readOnly" to readOnly)
}

/** GCEPersistentDiskVolumeSourceRef reads a GCEPersistentDiskVolumeSource through its fields. */
class GCEPersistentDiskVolumeSourceRef(val ref: Ref<GCEPersistentDiskVolumeSource>) {
    val pdName: Ref<String> get() = ref.child("pdName")
    val fsType: Ref<String> get() = ref.child("fsType")
    val partition: Ref<Long> get() = ref.child("partition")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** GRPCAction is the Kubernetes API type, every field taking a Val. */
class GRPCAction(
    val port: Val<Long>? = null,
    val service: Val<String>? = null,
    val mode: Val<String>? = null,
) : Val<GRPCAction>, Published {
    override fun publish(): Any? = fields("port" to port, "service" to service, "mode" to mode)
}

/** GRPCActionRef reads a GRPCAction through its fields. */
class GRPCActionRef(val ref: Ref<GRPCAction>) {
    val port: Ref<Long> get() = ref.child("port")
    val service: Ref<String> get() = ref.child("service")
    val mode: Ref<String> get() = ref.child("mode")
}

/** GitRepoVolumeSource is the Kubernetes API type, every field taking a Val. */
class GitRepoVolumeSource(
    val repository: Val<String>? = null,
    val revision: Val<String>? = null,
    val directory: Val<String>? = null,
) : Val<GitRepoVolumeSource>, Published {
    override fun publish(): Any? = fields("repository" to repository, "revision" to revision, "directory" to directory)
}

/** GitRepoVolumeSourceRef reads a GitRepoVolumeSource through its fields. */
class GitRepoVolumeSourceRef(val ref: Ref<GitRepoVolumeSource>) {
    val repository: Ref<String> get() = ref.child("repository")
    val revision: Ref<String> get() = ref.child("revision")
    val directory: Ref<String> get() = ref.child("directory")
}

/** GlusterfsVolumeSource is the Kubernetes API type, every field taking a Val. */
class GlusterfsVolumeSource(
    val endpoints: Val<String>? = null,
    val path: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<GlusterfsVolumeSource>, Published {
    override fun publish(): Any? = fields("endpoints" to endpoints, "path" to path, "readOnly" to readOnly)
}

/** GlusterfsVolumeSourceRef reads a GlusterfsVolumeSource through its fields. */
class GlusterfsVolumeSourceRef(val ref: Ref<GlusterfsVolumeSource>) {
    val endpoints: Ref<String> get() = ref.child("endpoints")
    val path: Ref<String> get() = ref.child("path")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** HTTPGetAction is the Kubernetes API type, every field taking a Val. */
class HTTPGetAction(
    val path: Val<String>? = null,
    val port: Val<IntOrString>? = null,
    val host: Val<String>? = null,
    val scheme: Val<String>? = null,
    val httpHeaders: Val<List<Val<HTTPHeader>>>? = null,
    val protocol: Val<String>? = null,
) : Val<HTTPGetAction>, Published {
    override fun publish(): Any? = fields("path" to path, "port" to port, "host" to host, "scheme" to scheme, "httpHeaders" to httpHeaders, "protocol" to protocol)
}

/** HTTPGetActionRef reads a HTTPGetAction through its fields. */
class HTTPGetActionRef(val ref: Ref<HTTPGetAction>) {
    val path: Ref<String> get() = ref.child("path")
    val port: Ref<IntOrString> get() = ref.child("port")
    val host: Ref<String> get() = ref.child("host")
    val scheme: Ref<String> get() = ref.child("scheme")
    val httpHeaders: Ref<List<Val<HTTPHeader>>> get() = ref.child("httpHeaders")
    val protocol: Ref<String> get() = ref.child("protocol")
}

/** HTTPHeader is the Kubernetes API type, every field taking a Val. */
class HTTPHeader(
    val name: Val<String>? = null,
    val value: Val<String>? = null,
) : Val<HTTPHeader>, Published {
    override fun publish(): Any? = fields("name" to name, "value" to value)
}

/** HTTPHeaderRef reads a HTTPHeader through its fields. */
class HTTPHeaderRef(val ref: Ref<HTTPHeader>) {
    val name: Ref<String> get() = ref.child("name")
    val value: Ref<String> get() = ref.child("value")
}

/** HostAlias is the Kubernetes API type, every field taking a Val. */
class HostAlias(
    val ip: Val<String>? = null,
    val hostnames: Val<List<Val<String>>>? = null,
) : Val<HostAlias>, Published {
    override fun publish(): Any? = fields("ip" to ip, "hostnames" to hostnames)
}

/** HostAliasRef reads a HostAlias through its fields. */
class HostAliasRef(val ref: Ref<HostAlias>) {
    val ip: Ref<String> get() = ref.child("ip")
    val hostnames: Ref<List<Val<String>>> get() = ref.child("hostnames")
}

/** HostIP is the Kubernetes API type, every field taking a Val. */
class HostIP(
    val ip: Val<String>? = null,
) : Val<HostIP>, Published {
    override fun publish(): Any? = fields("ip" to ip)
}

/** HostIPRef reads a HostIP through its fields. */
class HostIPRef(val ref: Ref<HostIP>) {
    val ip: Ref<String> get() = ref.child("ip")
}

/** HostPathVolumeSource is the Kubernetes API type, every field taking a Val. */
class HostPathVolumeSource(
    val path: Val<String>? = null,
    val type: Val<String>? = null,
) : Val<HostPathVolumeSource>, Published {
    override fun publish(): Any? = fields("path" to path, "type" to type)
}

/** HostPathVolumeSourceRef reads a HostPathVolumeSource through its fields. */
class HostPathVolumeSourceRef(val ref: Ref<HostPathVolumeSource>) {
    val path: Ref<String> get() = ref.child("path")
    val type: Ref<String> get() = ref.child("type")
}

/** ISCSIVolumeSource is the Kubernetes API type, every field taking a Val. */
class ISCSIVolumeSource(
    val targetPortal: Val<String>? = null,
    val iqn: Val<String>? = null,
    val lun: Val<Long>? = null,
    val iscsiInterface: Val<String>? = null,
    val fsType: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
    val portals: Val<List<Val<String>>>? = null,
    val chapAuthDiscovery: Val<Boolean>? = null,
    val chapAuthSession: Val<Boolean>? = null,
    val secretRef: Val<LocalObjectReference>? = null,
    val initiatorName: Val<String>? = null,
) : Val<ISCSIVolumeSource>, Published {
    override fun publish(): Any? = fields("targetPortal" to targetPortal, "iqn" to iqn, "lun" to lun, "iscsiInterface" to iscsiInterface, "fsType" to fsType, "readOnly" to readOnly, "portals" to portals, "chapAuthDiscovery" to chapAuthDiscovery, "chapAuthSession" to chapAuthSession, "secretRef" to secretRef, "initiatorName" to initiatorName)
}

/** ISCSIVolumeSourceRef reads a ISCSIVolumeSource through its fields. */
class ISCSIVolumeSourceRef(val ref: Ref<ISCSIVolumeSource>) {
    val targetPortal: Ref<String> get() = ref.child("targetPortal")
    val iqn: Ref<String> get() = ref.child("iqn")
    val lun: Ref<Long> get() = ref.child("lun")
    val iscsiInterface: Ref<String> get() = ref.child("iscsiInterface")
    val fsType: Ref<String> get() = ref.child("fsType")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val portals: Ref<List<Val<String>>> get() = ref.child("portals")
    val chapAuthDiscovery: Ref<Boolean> get() = ref.child("chapAuthDiscovery")
    val chapAuthSession: Ref<Boolean> get() = ref.child("chapAuthSession")
    val secretRef: LocalObjectReferenceRef get() = LocalObjectReferenceRef(ref.child("secretRef"))
    val initiatorName: Ref<String> get() = ref.child("initiatorName")
}

/** ImageVolumeSource is the Kubernetes API type, every field taking a Val. */
class ImageVolumeSource(
    val reference: Val<String>? = null,
    val pullPolicy: Val<String>? = null,
) : Val<ImageVolumeSource>, Published {
    override fun publish(): Any? = fields("reference" to reference, "pullPolicy" to pullPolicy)
}

/** ImageVolumeSourceRef reads a ImageVolumeSource through its fields. */
class ImageVolumeSourceRef(val ref: Ref<ImageVolumeSource>) {
    val reference: Ref<String> get() = ref.child("reference")
    val pullPolicy: Ref<String> get() = ref.child("pullPolicy")
}

/** ImageVolumeStatus is the Kubernetes API type, every field taking a Val. */
class ImageVolumeStatus(
    val imageRef: Val<String>? = null,
) : Val<ImageVolumeStatus>, Published {
    override fun publish(): Any? = fields("imageRef" to imageRef)
}

/** ImageVolumeStatusRef reads a ImageVolumeStatus through its fields. */
class ImageVolumeStatusRef(val ref: Ref<ImageVolumeStatus>) {
    val imageRef: Ref<String> get() = ref.child("imageRef")
}

/** Job is the Kubernetes API type, every field taking a Val. */
class Job(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<ObjectMeta>? = null,
    val spec: Val<JobSpec>? = null,
    val status: Val<JobStatus>? = null,
) : Val<Job>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata, "spec" to spec, "status" to status)
}

/** JobRef reads a Job through its fields. */
class JobRef(val ref: Ref<Job>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val spec: JobSpecRef get() = JobSpecRef(ref.child("spec"))
    val status: JobStatusRef get() = JobStatusRef(ref.child("status"))
}

/** JobCondition is the Kubernetes API type, every field taking a Val. */
class JobCondition(
    val type: Val<String>? = null,
    val status: Val<String>? = null,
    val lastProbeTime: Val<String>? = null,
    val lastTransitionTime: Val<String>? = null,
    val reason: Val<String>? = null,
    val message: Val<String>? = null,
) : Val<JobCondition>, Published {
    override fun publish(): Any? = fields("type" to type, "status" to status, "lastProbeTime" to lastProbeTime, "lastTransitionTime" to lastTransitionTime, "reason" to reason, "message" to message)
}

/** JobConditionRef reads a JobCondition through its fields. */
class JobConditionRef(val ref: Ref<JobCondition>) {
    val type: Ref<String> get() = ref.child("type")
    val status: Ref<String> get() = ref.child("status")
    val lastProbeTime: Ref<String> get() = ref.child("lastProbeTime")
    val lastTransitionTime: Ref<String> get() = ref.child("lastTransitionTime")
    val reason: Ref<String> get() = ref.child("reason")
    val message: Ref<String> get() = ref.child("message")
}

/** JobSchedulingConfiguration is the Kubernetes API type, every field taking a Val. */
class JobSchedulingConfiguration(
    val schedulingPolicy: Val<WorkloadPodGroupSchedulingPolicy>? = null,
    val schedulingConstraints: Val<WorkloadPodGroupSchedulingConstraints>? = null,
    val disruptionMode: Val<WorkloadPodGroupDisruptionMode>? = null,
    val resourceClaims: Val<List<Val<WorkloadPodGroupResourceClaim>>>? = null,
) : Val<JobSchedulingConfiguration>, Published {
    override fun publish(): Any? = fields("schedulingPolicy" to schedulingPolicy, "schedulingConstraints" to schedulingConstraints, "disruptionMode" to disruptionMode, "resourceClaims" to resourceClaims)
}

/** JobSchedulingConfigurationRef reads a JobSchedulingConfiguration through its fields. */
class JobSchedulingConfigurationRef(val ref: Ref<JobSchedulingConfiguration>) {
    val schedulingPolicy: WorkloadPodGroupSchedulingPolicyRef get() = WorkloadPodGroupSchedulingPolicyRef(ref.child("schedulingPolicy"))
    val schedulingConstraints: WorkloadPodGroupSchedulingConstraintsRef get() = WorkloadPodGroupSchedulingConstraintsRef(ref.child("schedulingConstraints"))
    val disruptionMode: WorkloadPodGroupDisruptionModeRef get() = WorkloadPodGroupDisruptionModeRef(ref.child("disruptionMode"))
    val resourceClaims: Ref<List<Val<WorkloadPodGroupResourceClaim>>> get() = ref.child("resourceClaims")
}

/** JobSpec is the Kubernetes API type, every field taking a Val. */
class JobSpec(
    val parallelism: Val<Long>? = null,
    val completions: Val<Long>? = null,
    val activeDeadlineSeconds: Val<Long>? = null,
    val podFailurePolicy: Val<PodFailurePolicy>? = null,
    val successPolicy: Val<SuccessPolicy>? = null,
    val backoffLimit: Val<Long>? = null,
    val backoffLimitPerIndex: Val<Long>? = null,
    val maxFailedIndexes: Val<Long>? = null,
    val selector: Val<LabelSelector>? = null,
    val manualSelector: Val<Boolean>? = null,
    val template: Val<PodTemplateSpec>? = null,
    val ttlSecondsAfterFinished: Val<Long>? = null,
    val completionMode: Val<String>? = null,
    val suspend: Val<Boolean>? = null,
    val podReplacementPolicy: Val<String>? = null,
    val managedBy: Val<String>? = null,
    val scheduling: Val<JobSchedulingConfiguration>? = null,
) : Val<JobSpec>, Published {
    override fun publish(): Any? = fields("parallelism" to parallelism, "completions" to completions, "activeDeadlineSeconds" to activeDeadlineSeconds, "podFailurePolicy" to podFailurePolicy, "successPolicy" to successPolicy, "backoffLimit" to backoffLimit, "backoffLimitPerIndex" to backoffLimitPerIndex, "maxFailedIndexes" to maxFailedIndexes, "selector" to selector, "manualSelector" to manualSelector, "template" to template, "ttlSecondsAfterFinished" to ttlSecondsAfterFinished, "completionMode" to completionMode, "suspend" to suspend, "podReplacementPolicy" to podReplacementPolicy, "managedBy" to managedBy, "scheduling" to scheduling)
}

/** JobSpecRef reads a JobSpec through its fields. */
class JobSpecRef(val ref: Ref<JobSpec>) {
    val parallelism: Ref<Long> get() = ref.child("parallelism")
    val completions: Ref<Long> get() = ref.child("completions")
    val activeDeadlineSeconds: Ref<Long> get() = ref.child("activeDeadlineSeconds")
    val podFailurePolicy: PodFailurePolicyRef get() = PodFailurePolicyRef(ref.child("podFailurePolicy"))
    val successPolicy: SuccessPolicyRef get() = SuccessPolicyRef(ref.child("successPolicy"))
    val backoffLimit: Ref<Long> get() = ref.child("backoffLimit")
    val backoffLimitPerIndex: Ref<Long> get() = ref.child("backoffLimitPerIndex")
    val maxFailedIndexes: Ref<Long> get() = ref.child("maxFailedIndexes")
    val selector: LabelSelectorRef get() = LabelSelectorRef(ref.child("selector"))
    val manualSelector: Ref<Boolean> get() = ref.child("manualSelector")
    val template: PodTemplateSpecRef get() = PodTemplateSpecRef(ref.child("template"))
    val ttlSecondsAfterFinished: Ref<Long> get() = ref.child("ttlSecondsAfterFinished")
    val completionMode: Ref<String> get() = ref.child("completionMode")
    val suspend: Ref<Boolean> get() = ref.child("suspend")
    val podReplacementPolicy: Ref<String> get() = ref.child("podReplacementPolicy")
    val managedBy: Ref<String> get() = ref.child("managedBy")
    val scheduling: JobSchedulingConfigurationRef get() = JobSchedulingConfigurationRef(ref.child("scheduling"))
}

/** JobStatus is the Kubernetes API type, every field taking a Val. */
class JobStatus(
    val conditions: Val<List<Val<JobCondition>>>? = null,
    val startTime: Val<String>? = null,
    val completionTime: Val<String>? = null,
    val active: Val<Long>? = null,
    val succeeded: Val<Long>? = null,
    val failed: Val<Long>? = null,
    val terminating: Val<Long>? = null,
    val completedIndexes: Val<String>? = null,
    val failedIndexes: Val<String>? = null,
    val uncountedTerminatedPods: Val<UncountedTerminatedPods>? = null,
    val ready: Val<Long>? = null,
) : Val<JobStatus>, Published {
    override fun publish(): Any? = fields("conditions" to conditions, "startTime" to startTime, "completionTime" to completionTime, "active" to active, "succeeded" to succeeded, "failed" to failed, "terminating" to terminating, "completedIndexes" to completedIndexes, "failedIndexes" to failedIndexes, "uncountedTerminatedPods" to uncountedTerminatedPods, "ready" to ready)
}

/** JobStatusRef reads a JobStatus through its fields. */
class JobStatusRef(val ref: Ref<JobStatus>) {
    val conditions: Ref<List<Val<JobCondition>>> get() = ref.child("conditions")
    val startTime: Ref<String> get() = ref.child("startTime")
    val completionTime: Ref<String> get() = ref.child("completionTime")
    val active: Ref<Long> get() = ref.child("active")
    val succeeded: Ref<Long> get() = ref.child("succeeded")
    val failed: Ref<Long> get() = ref.child("failed")
    val terminating: Ref<Long> get() = ref.child("terminating")
    val completedIndexes: Ref<String> get() = ref.child("completedIndexes")
    val failedIndexes: Ref<String> get() = ref.child("failedIndexes")
    val uncountedTerminatedPods: UncountedTerminatedPodsRef get() = UncountedTerminatedPodsRef(ref.child("uncountedTerminatedPods"))
    val ready: Ref<Long> get() = ref.child("ready")
}

/** KeyToPath is the Kubernetes API type, every field taking a Val. */
class KeyToPath(
    val key: Val<String>? = null,
    val path: Val<String>? = null,
    val mode: Val<Long>? = null,
    val user: Val<Long>? = null,
) : Val<KeyToPath>, Published {
    override fun publish(): Any? = fields("key" to key, "path" to path, "mode" to mode, "user" to user)
}

/** KeyToPathRef reads a KeyToPath through its fields. */
class KeyToPathRef(val ref: Ref<KeyToPath>) {
    val key: Ref<String> get() = ref.child("key")
    val path: Ref<String> get() = ref.child("path")
    val mode: Ref<Long> get() = ref.child("mode")
    val user: Ref<Long> get() = ref.child("user")
}

/** LabelSelector is the Kubernetes API type, every field taking a Val. */
class LabelSelector(
    val matchLabels: Val<Map<String, Val<String>>>? = null,
    val matchExpressions: Val<List<Val<LabelSelectorRequirement>>>? = null,
) : Val<LabelSelector>, Published {
    override fun publish(): Any? = fields("matchLabels" to matchLabels, "matchExpressions" to matchExpressions)
}

/** LabelSelectorRef reads a LabelSelector through its fields. */
class LabelSelectorRef(val ref: Ref<LabelSelector>) {
    val matchLabels: Ref<Map<String, Val<String>>> get() = ref.child("matchLabels")
    val matchExpressions: Ref<List<Val<LabelSelectorRequirement>>> get() = ref.child("matchExpressions")
}

/** LabelSelectorRequirement is the Kubernetes API type, every field taking a Val. */
class LabelSelectorRequirement(
    val key: Val<String>? = null,
    val operator: Val<String>? = null,
    val values: Val<List<Val<String>>>? = null,
) : Val<LabelSelectorRequirement>, Published {
    override fun publish(): Any? = fields("key" to key, "operator" to operator, "values" to values)
}

/** LabelSelectorRequirementRef reads a LabelSelectorRequirement through its fields. */
class LabelSelectorRequirementRef(val ref: Ref<LabelSelectorRequirement>) {
    val key: Ref<String> get() = ref.child("key")
    val operator: Ref<String> get() = ref.child("operator")
    val values: Ref<List<Val<String>>> get() = ref.child("values")
}

/** Lifecycle is the Kubernetes API type, every field taking a Val. */
class Lifecycle(
    val postStart: Val<LifecycleHandler>? = null,
    val preStop: Val<LifecycleHandler>? = null,
    val stopSignal: Val<String>? = null,
) : Val<Lifecycle>, Published {
    override fun publish(): Any? = fields("postStart" to postStart, "preStop" to preStop, "stopSignal" to stopSignal)
}

/** LifecycleRef reads a Lifecycle through its fields. */
class LifecycleRef(val ref: Ref<Lifecycle>) {
    val postStart: LifecycleHandlerRef get() = LifecycleHandlerRef(ref.child("postStart"))
    val preStop: LifecycleHandlerRef get() = LifecycleHandlerRef(ref.child("preStop"))
    val stopSignal: Ref<String> get() = ref.child("stopSignal")
}

/** LifecycleHandler is the Kubernetes API type, every field taking a Val. */
class LifecycleHandler(
    val exec: Val<ExecAction>? = null,
    val httpGet: Val<HTTPGetAction>? = null,
    val tcpSocket: Val<TCPSocketAction>? = null,
    val sleep: Val<SleepAction>? = null,
) : Val<LifecycleHandler>, Published {
    override fun publish(): Any? = fields("exec" to exec, "httpGet" to httpGet, "tcpSocket" to tcpSocket, "sleep" to sleep)
}

/** LifecycleHandlerRef reads a LifecycleHandler through its fields. */
class LifecycleHandlerRef(val ref: Ref<LifecycleHandler>) {
    val exec: ExecActionRef get() = ExecActionRef(ref.child("exec"))
    val httpGet: HTTPGetActionRef get() = HTTPGetActionRef(ref.child("httpGet"))
    val tcpSocket: TCPSocketActionRef get() = TCPSocketActionRef(ref.child("tcpSocket"))
    val sleep: SleepActionRef get() = SleepActionRef(ref.child("sleep"))
}

/** LinuxContainerUser is the Kubernetes API type, every field taking a Val. */
class LinuxContainerUser(
    val uid: Val<Long>? = null,
    val gid: Val<Long>? = null,
    val supplementalGroups: Val<List<Val<Long>>>? = null,
) : Val<LinuxContainerUser>, Published {
    override fun publish(): Any? = fields("uid" to uid, "gid" to gid, "supplementalGroups" to supplementalGroups)
}

/** LinuxContainerUserRef reads a LinuxContainerUser through its fields. */
class LinuxContainerUserRef(val ref: Ref<LinuxContainerUser>) {
    val uid: Ref<Long> get() = ref.child("uid")
    val gid: Ref<Long> get() = ref.child("gid")
    val supplementalGroups: Ref<List<Val<Long>>> get() = ref.child("supplementalGroups")
}

/** LoadBalancerIngress is the Kubernetes API type, every field taking a Val. */
class LoadBalancerIngress(
    val ip: Val<String>? = null,
    val hostname: Val<String>? = null,
    val ipMode: Val<String>? = null,
    val ports: Val<List<Val<PortStatus>>>? = null,
) : Val<LoadBalancerIngress>, Published {
    override fun publish(): Any? = fields("ip" to ip, "hostname" to hostname, "ipMode" to ipMode, "ports" to ports)
}

/** LoadBalancerIngressRef reads a LoadBalancerIngress through its fields. */
class LoadBalancerIngressRef(val ref: Ref<LoadBalancerIngress>) {
    val ip: Ref<String> get() = ref.child("ip")
    val hostname: Ref<String> get() = ref.child("hostname")
    val ipMode: Ref<String> get() = ref.child("ipMode")
    val ports: Ref<List<Val<PortStatus>>> get() = ref.child("ports")
}

/** LoadBalancerStatus is the Kubernetes API type, every field taking a Val. */
class LoadBalancerStatus(
    val ingress: Val<List<Val<LoadBalancerIngress>>>? = null,
) : Val<LoadBalancerStatus>, Published {
    override fun publish(): Any? = fields("ingress" to ingress)
}

/** LoadBalancerStatusRef reads a LoadBalancerStatus through its fields. */
class LoadBalancerStatusRef(val ref: Ref<LoadBalancerStatus>) {
    val ingress: Ref<List<Val<LoadBalancerIngress>>> get() = ref.child("ingress")
}

/** LocalObjectReference is the Kubernetes API type, every field taking a Val. */
class LocalObjectReference(
    val name: Val<String>? = null,
) : Val<LocalObjectReference>, Published {
    override fun publish(): Any? = fields("name" to name)
}

/** LocalObjectReferenceRef reads a LocalObjectReference through its fields. */
class LocalObjectReferenceRef(val ref: Ref<LocalObjectReference>) {
    val name: Ref<String> get() = ref.child("name")
}

/** ManagedFieldsEntry is the Kubernetes API type, every field taking a Val. */
class ManagedFieldsEntry(
    val manager: Val<String>? = null,
    val operation: Val<String>? = null,
    val apiVersion: Val<String>? = null,
    val time: Val<String>? = null,
    val fieldsType: Val<String>? = null,
    val fieldsV1: Val<FieldsV1>? = null,
    val subresource: Val<String>? = null,
) : Val<ManagedFieldsEntry>, Published {
    override fun publish(): Any? = fields("manager" to manager, "operation" to operation, "apiVersion" to apiVersion, "time" to time, "fieldsType" to fieldsType, "fieldsV1" to fieldsV1, "subresource" to subresource)
}

/** ManagedFieldsEntryRef reads a ManagedFieldsEntry through its fields. */
class ManagedFieldsEntryRef(val ref: Ref<ManagedFieldsEntry>) {
    val manager: Ref<String> get() = ref.child("manager")
    val operation: Ref<String> get() = ref.child("operation")
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val time: Ref<String> get() = ref.child("time")
    val fieldsType: Ref<String> get() = ref.child("fieldsType")
    val fieldsV1: FieldsV1Ref get() = FieldsV1Ref(ref.child("fieldsV1"))
    val subresource: Ref<String> get() = ref.child("subresource")
}

/** NFSVolumeSource is the Kubernetes API type, every field taking a Val. */
class NFSVolumeSource(
    val server: Val<String>? = null,
    val path: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<NFSVolumeSource>, Published {
    override fun publish(): Any? = fields("server" to server, "path" to path, "readOnly" to readOnly)
}

/** NFSVolumeSourceRef reads a NFSVolumeSource through its fields. */
class NFSVolumeSourceRef(val ref: Ref<NFSVolumeSource>) {
    val server: Ref<String> get() = ref.child("server")
    val path: Ref<String> get() = ref.child("path")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** NodeAffinity is the Kubernetes API type, every field taking a Val. */
class NodeAffinity(
    val requiredDuringSchedulingIgnoredDuringExecution: Val<NodeSelector>? = null,
    val preferredDuringSchedulingIgnoredDuringExecution: Val<List<Val<PreferredSchedulingTerm>>>? = null,
) : Val<NodeAffinity>, Published {
    override fun publish(): Any? = fields("requiredDuringSchedulingIgnoredDuringExecution" to requiredDuringSchedulingIgnoredDuringExecution, "preferredDuringSchedulingIgnoredDuringExecution" to preferredDuringSchedulingIgnoredDuringExecution)
}

/** NodeAffinityRef reads a NodeAffinity through its fields. */
class NodeAffinityRef(val ref: Ref<NodeAffinity>) {
    val requiredDuringSchedulingIgnoredDuringExecution: NodeSelectorRef get() = NodeSelectorRef(ref.child("requiredDuringSchedulingIgnoredDuringExecution"))
    val preferredDuringSchedulingIgnoredDuringExecution: Ref<List<Val<PreferredSchedulingTerm>>> get() = ref.child("preferredDuringSchedulingIgnoredDuringExecution")
}

/** NodeAllocatableMappedResources is the Kubernetes API type, every field taking a Val. */
class NodeAllocatableMappedResources(
    val name: Val<String>? = null,
    val quantity: Val<String>? = null,
) : Val<NodeAllocatableMappedResources>, Published {
    override fun publish(): Any? = fields("name" to name, "quantity" to quantity)
}

/** NodeAllocatableMappedResourcesRef reads a NodeAllocatableMappedResources through its fields. */
class NodeAllocatableMappedResourcesRef(val ref: Ref<NodeAllocatableMappedResources>) {
    val name: Ref<String> get() = ref.child("name")
    val quantity: Ref<String> get() = ref.child("quantity")
}

/** NodeAllocatableOverheadResources is the Kubernetes API type, every field taking a Val. */
class NodeAllocatableOverheadResources(
    val name: Val<String>? = null,
    val perPod: Val<String>? = null,
    val perContainer: Val<String>? = null,
) : Val<NodeAllocatableOverheadResources>, Published {
    override fun publish(): Any? = fields("name" to name, "perPod" to perPod, "perContainer" to perContainer)
}

/** NodeAllocatableOverheadResourcesRef reads a NodeAllocatableOverheadResources through its fields. */
class NodeAllocatableOverheadResourcesRef(val ref: Ref<NodeAllocatableOverheadResources>) {
    val name: Ref<String> get() = ref.child("name")
    val perPod: Ref<String> get() = ref.child("perPod")
    val perContainer: Ref<String> get() = ref.child("perContainer")
}

/** NodeAllocatableResourceClaimStatus is the Kubernetes API type, every field taking a Val. */
class NodeAllocatableResourceClaimStatus(
    val resourceClaimName: Val<String>? = null,
    val containers: Val<List<Val<String>>>? = null,
    val mapping: Val<List<Val<NodeAllocatableMappedResources>>>? = null,
    val overhead: Val<List<Val<NodeAllocatableOverheadResources>>>? = null,
) : Val<NodeAllocatableResourceClaimStatus>, Published {
    override fun publish(): Any? = fields("resourceClaimName" to resourceClaimName, "containers" to containers, "mapping" to mapping, "overhead" to overhead)
}

/** NodeAllocatableResourceClaimStatusRef reads a NodeAllocatableResourceClaimStatus through its fields. */
class NodeAllocatableResourceClaimStatusRef(val ref: Ref<NodeAllocatableResourceClaimStatus>) {
    val resourceClaimName: Ref<String> get() = ref.child("resourceClaimName")
    val containers: Ref<List<Val<String>>> get() = ref.child("containers")
    val mapping: Ref<List<Val<NodeAllocatableMappedResources>>> get() = ref.child("mapping")
    val overhead: Ref<List<Val<NodeAllocatableOverheadResources>>> get() = ref.child("overhead")
}

/** NodeSelector is the Kubernetes API type, every field taking a Val. */
class NodeSelector(
    val nodeSelectorTerms: Val<List<Val<NodeSelectorTerm>>>? = null,
) : Val<NodeSelector>, Published {
    override fun publish(): Any? = fields("nodeSelectorTerms" to nodeSelectorTerms)
}

/** NodeSelectorRef reads a NodeSelector through its fields. */
class NodeSelectorRef(val ref: Ref<NodeSelector>) {
    val nodeSelectorTerms: Ref<List<Val<NodeSelectorTerm>>> get() = ref.child("nodeSelectorTerms")
}

/** NodeSelectorRequirement is the Kubernetes API type, every field taking a Val. */
class NodeSelectorRequirement(
    val key: Val<String>? = null,
    val operator: Val<String>? = null,
    val values: Val<List<Val<String>>>? = null,
) : Val<NodeSelectorRequirement>, Published {
    override fun publish(): Any? = fields("key" to key, "operator" to operator, "values" to values)
}

/** NodeSelectorRequirementRef reads a NodeSelectorRequirement through its fields. */
class NodeSelectorRequirementRef(val ref: Ref<NodeSelectorRequirement>) {
    val key: Ref<String> get() = ref.child("key")
    val operator: Ref<String> get() = ref.child("operator")
    val values: Ref<List<Val<String>>> get() = ref.child("values")
}

/** NodeSelectorTerm is the Kubernetes API type, every field taking a Val. */
class NodeSelectorTerm(
    val matchExpressions: Val<List<Val<NodeSelectorRequirement>>>? = null,
    val matchFields: Val<List<Val<NodeSelectorRequirement>>>? = null,
) : Val<NodeSelectorTerm>, Published {
    override fun publish(): Any? = fields("matchExpressions" to matchExpressions, "matchFields" to matchFields)
}

/** NodeSelectorTermRef reads a NodeSelectorTerm through its fields. */
class NodeSelectorTermRef(val ref: Ref<NodeSelectorTerm>) {
    val matchExpressions: Ref<List<Val<NodeSelectorRequirement>>> get() = ref.child("matchExpressions")
    val matchFields: Ref<List<Val<NodeSelectorRequirement>>> get() = ref.child("matchFields")
}

/** ObjectFieldSelector is the Kubernetes API type, every field taking a Val. */
class ObjectFieldSelector(
    val apiVersion: Val<String>? = null,
    val fieldPath: Val<String>? = null,
) : Val<ObjectFieldSelector>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "fieldPath" to fieldPath)
}

/** ObjectFieldSelectorRef reads a ObjectFieldSelector through its fields. */
class ObjectFieldSelectorRef(val ref: Ref<ObjectFieldSelector>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val fieldPath: Ref<String> get() = ref.child("fieldPath")
}

/** ObjectMeta is the Kubernetes API type, every field taking a Val. */
class ObjectMeta(
    val name: Val<String>? = null,
    val generateName: Val<String>? = null,
    val namespace: Val<String>? = null,
    val selfLink: Val<String>? = null,
    val uid: Val<String>? = null,
    val resourceVersion: Val<String>? = null,
    val generation: Val<Long>? = null,
    val creationTimestamp: Val<String>? = null,
    val deletionTimestamp: Val<String>? = null,
    val deletionGracePeriodSeconds: Val<Long>? = null,
    val labels: Val<Map<String, Val<String>>>? = null,
    val annotations: Val<Map<String, Val<String>>>? = null,
    val ownerReferences: Val<List<Val<OwnerReference>>>? = null,
    val finalizers: Val<List<Val<String>>>? = null,
    val managedFields: Val<List<Val<ManagedFieldsEntry>>>? = null,
) : Val<ObjectMeta>, Published {
    override fun publish(): Any? = fields("name" to name, "generateName" to generateName, "namespace" to namespace, "selfLink" to selfLink, "uid" to uid, "resourceVersion" to resourceVersion, "generation" to generation, "creationTimestamp" to creationTimestamp, "deletionTimestamp" to deletionTimestamp, "deletionGracePeriodSeconds" to deletionGracePeriodSeconds, "labels" to labels, "annotations" to annotations, "ownerReferences" to ownerReferences, "finalizers" to finalizers, "managedFields" to managedFields)
}

/** ObjectMetaRef reads a ObjectMeta through its fields. */
class ObjectMetaRef(val ref: Ref<ObjectMeta>) {
    val name: Ref<String> get() = ref.child("name")
    val generateName: Ref<String> get() = ref.child("generateName")
    val namespace: Ref<String> get() = ref.child("namespace")
    val selfLink: Ref<String> get() = ref.child("selfLink")
    val uid: Ref<String> get() = ref.child("uid")
    val resourceVersion: Ref<String> get() = ref.child("resourceVersion")
    val generation: Ref<Long> get() = ref.child("generation")
    val creationTimestamp: Ref<String> get() = ref.child("creationTimestamp")
    val deletionTimestamp: Ref<String> get() = ref.child("deletionTimestamp")
    val deletionGracePeriodSeconds: Ref<Long> get() = ref.child("deletionGracePeriodSeconds")
    val labels: Ref<Map<String, Val<String>>> get() = ref.child("labels")
    val annotations: Ref<Map<String, Val<String>>> get() = ref.child("annotations")
    val ownerReferences: Ref<List<Val<OwnerReference>>> get() = ref.child("ownerReferences")
    val finalizers: Ref<List<Val<String>>> get() = ref.child("finalizers")
    val managedFields: Ref<List<Val<ManagedFieldsEntry>>> get() = ref.child("managedFields")
}

/** ObjectReference is the Kubernetes API type, every field taking a Val. */
class ObjectReference(
    val kind: Val<String>? = null,
    val namespace: Val<String>? = null,
    val name: Val<String>? = null,
    val uid: Val<String>? = null,
    val apiVersion: Val<String>? = null,
    val resourceVersion: Val<String>? = null,
    val fieldPath: Val<String>? = null,
) : Val<ObjectReference>, Published {
    override fun publish(): Any? = fields("kind" to kind, "namespace" to namespace, "name" to name, "uid" to uid, "apiVersion" to apiVersion, "resourceVersion" to resourceVersion, "fieldPath" to fieldPath)
}

/** ObjectReferenceRef reads a ObjectReference through its fields. */
class ObjectReferenceRef(val ref: Ref<ObjectReference>) {
    val kind: Ref<String> get() = ref.child("kind")
    val namespace: Ref<String> get() = ref.child("namespace")
    val name: Ref<String> get() = ref.child("name")
    val uid: Ref<String> get() = ref.child("uid")
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val resourceVersion: Ref<String> get() = ref.child("resourceVersion")
    val fieldPath: Ref<String> get() = ref.child("fieldPath")
}

/** OwnerReference is the Kubernetes API type, every field taking a Val. */
class OwnerReference(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val name: Val<String>? = null,
    val uid: Val<String>? = null,
    val controller: Val<Boolean>? = null,
    val blockOwnerDeletion: Val<Boolean>? = null,
) : Val<OwnerReference>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "name" to name, "uid" to uid, "controller" to controller, "blockOwnerDeletion" to blockOwnerDeletion)
}

/** OwnerReferenceRef reads a OwnerReference through its fields. */
class OwnerReferenceRef(val ref: Ref<OwnerReference>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val name: Ref<String> get() = ref.child("name")
    val uid: Ref<String> get() = ref.child("uid")
    val controller: Ref<Boolean> get() = ref.child("controller")
    val blockOwnerDeletion: Ref<Boolean> get() = ref.child("blockOwnerDeletion")
}

/** PersistentVolumeClaimSpec is the Kubernetes API type, every field taking a Val. */
class PersistentVolumeClaimSpec(
    val accessModes: Val<List<Val<String>>>? = null,
    val selector: Val<LabelSelector>? = null,
    val resources: Val<VolumeResourceRequirements>? = null,
    val volumeName: Val<String>? = null,
    val storageClassName: Val<String>? = null,
    val volumeMode: Val<String>? = null,
    val dataSource: Val<TypedLocalObjectReference>? = null,
    val dataSourceRef: Val<TypedObjectReference>? = null,
    val volumeAttributesClassName: Val<String>? = null,
) : Val<PersistentVolumeClaimSpec>, Published {
    override fun publish(): Any? = fields("accessModes" to accessModes, "selector" to selector, "resources" to resources, "volumeName" to volumeName, "storageClassName" to storageClassName, "volumeMode" to volumeMode, "dataSource" to dataSource, "dataSourceRef" to dataSourceRef, "volumeAttributesClassName" to volumeAttributesClassName)
}

/** PersistentVolumeClaimSpecRef reads a PersistentVolumeClaimSpec through its fields. */
class PersistentVolumeClaimSpecRef(val ref: Ref<PersistentVolumeClaimSpec>) {
    val accessModes: Ref<List<Val<String>>> get() = ref.child("accessModes")
    val selector: LabelSelectorRef get() = LabelSelectorRef(ref.child("selector"))
    val resources: VolumeResourceRequirementsRef get() = VolumeResourceRequirementsRef(ref.child("resources"))
    val volumeName: Ref<String> get() = ref.child("volumeName")
    val storageClassName: Ref<String> get() = ref.child("storageClassName")
    val volumeMode: Ref<String> get() = ref.child("volumeMode")
    val dataSource: TypedLocalObjectReferenceRef get() = TypedLocalObjectReferenceRef(ref.child("dataSource"))
    val dataSourceRef: TypedObjectReferenceRef get() = TypedObjectReferenceRef(ref.child("dataSourceRef"))
    val volumeAttributesClassName: Ref<String> get() = ref.child("volumeAttributesClassName")
}

/** PersistentVolumeClaimTemplate is the Kubernetes API type, every field taking a Val. */
class PersistentVolumeClaimTemplate(
    val metadata: Val<ObjectMeta>? = null,
    val spec: Val<PersistentVolumeClaimSpec>? = null,
) : Val<PersistentVolumeClaimTemplate>, Published {
    override fun publish(): Any? = fields("metadata" to metadata, "spec" to spec)
}

/** PersistentVolumeClaimTemplateRef reads a PersistentVolumeClaimTemplate through its fields. */
class PersistentVolumeClaimTemplateRef(val ref: Ref<PersistentVolumeClaimTemplate>) {
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val spec: PersistentVolumeClaimSpecRef get() = PersistentVolumeClaimSpecRef(ref.child("spec"))
}

/** PersistentVolumeClaimVolumeSource is the Kubernetes API type, every field taking a Val. */
class PersistentVolumeClaimVolumeSource(
    val claimName: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<PersistentVolumeClaimVolumeSource>, Published {
    override fun publish(): Any? = fields("claimName" to claimName, "readOnly" to readOnly)
}

/** PersistentVolumeClaimVolumeSourceRef reads a PersistentVolumeClaimVolumeSource through its fields. */
class PersistentVolumeClaimVolumeSourceRef(val ref: Ref<PersistentVolumeClaimVolumeSource>) {
    val claimName: Ref<String> get() = ref.child("claimName")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** PhotonPersistentDiskVolumeSource is the Kubernetes API type, every field taking a Val. */
class PhotonPersistentDiskVolumeSource(
    val pdID: Val<String>? = null,
    val fsType: Val<String>? = null,
) : Val<PhotonPersistentDiskVolumeSource>, Published {
    override fun publish(): Any? = fields("pdID" to pdID, "fsType" to fsType)
}

/** PhotonPersistentDiskVolumeSourceRef reads a PhotonPersistentDiskVolumeSource through its fields. */
class PhotonPersistentDiskVolumeSourceRef(val ref: Ref<PhotonPersistentDiskVolumeSource>) {
    val pdID: Ref<String> get() = ref.child("pdID")
    val fsType: Ref<String> get() = ref.child("fsType")
}

/** Pod is the Kubernetes API type, every field taking a Val. */
class Pod(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<ObjectMeta>? = null,
    val spec: Val<PodSpec>? = null,
    val status: Val<PodStatus>? = null,
) : Val<Pod>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata, "spec" to spec, "status" to status)
}

/** PodRef reads a Pod through its fields. */
class PodRef(val ref: Ref<Pod>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val spec: PodSpecRef get() = PodSpecRef(ref.child("spec"))
    val status: PodStatusRef get() = PodStatusRef(ref.child("status"))
}

/** PodAffinity is the Kubernetes API type, every field taking a Val. */
class PodAffinity(
    val requiredDuringSchedulingIgnoredDuringExecution: Val<List<Val<PodAffinityTerm>>>? = null,
    val preferredDuringSchedulingIgnoredDuringExecution: Val<List<Val<WeightedPodAffinityTerm>>>? = null,
) : Val<PodAffinity>, Published {
    override fun publish(): Any? = fields("requiredDuringSchedulingIgnoredDuringExecution" to requiredDuringSchedulingIgnoredDuringExecution, "preferredDuringSchedulingIgnoredDuringExecution" to preferredDuringSchedulingIgnoredDuringExecution)
}

/** PodAffinityRef reads a PodAffinity through its fields. */
class PodAffinityRef(val ref: Ref<PodAffinity>) {
    val requiredDuringSchedulingIgnoredDuringExecution: Ref<List<Val<PodAffinityTerm>>> get() = ref.child("requiredDuringSchedulingIgnoredDuringExecution")
    val preferredDuringSchedulingIgnoredDuringExecution: Ref<List<Val<WeightedPodAffinityTerm>>> get() = ref.child("preferredDuringSchedulingIgnoredDuringExecution")
}

/** PodAffinityTerm is the Kubernetes API type, every field taking a Val. */
class PodAffinityTerm(
    val labelSelector: Val<LabelSelector>? = null,
    val namespaces: Val<List<Val<String>>>? = null,
    val topologyKey: Val<String>? = null,
    val namespaceSelector: Val<LabelSelector>? = null,
    val matchLabelKeys: Val<List<Val<String>>>? = null,
    val mismatchLabelKeys: Val<List<Val<String>>>? = null,
) : Val<PodAffinityTerm>, Published {
    override fun publish(): Any? = fields("labelSelector" to labelSelector, "namespaces" to namespaces, "topologyKey" to topologyKey, "namespaceSelector" to namespaceSelector, "matchLabelKeys" to matchLabelKeys, "mismatchLabelKeys" to mismatchLabelKeys)
}

/** PodAffinityTermRef reads a PodAffinityTerm through its fields. */
class PodAffinityTermRef(val ref: Ref<PodAffinityTerm>) {
    val labelSelector: LabelSelectorRef get() = LabelSelectorRef(ref.child("labelSelector"))
    val namespaces: Ref<List<Val<String>>> get() = ref.child("namespaces")
    val topologyKey: Ref<String> get() = ref.child("topologyKey")
    val namespaceSelector: LabelSelectorRef get() = LabelSelectorRef(ref.child("namespaceSelector"))
    val matchLabelKeys: Ref<List<Val<String>>> get() = ref.child("matchLabelKeys")
    val mismatchLabelKeys: Ref<List<Val<String>>> get() = ref.child("mismatchLabelKeys")
}

/** PodAntiAffinity is the Kubernetes API type, every field taking a Val. */
class PodAntiAffinity(
    val requiredDuringSchedulingIgnoredDuringExecution: Val<List<Val<PodAffinityTerm>>>? = null,
    val preferredDuringSchedulingIgnoredDuringExecution: Val<List<Val<WeightedPodAffinityTerm>>>? = null,
) : Val<PodAntiAffinity>, Published {
    override fun publish(): Any? = fields("requiredDuringSchedulingIgnoredDuringExecution" to requiredDuringSchedulingIgnoredDuringExecution, "preferredDuringSchedulingIgnoredDuringExecution" to preferredDuringSchedulingIgnoredDuringExecution)
}

/** PodAntiAffinityRef reads a PodAntiAffinity through its fields. */
class PodAntiAffinityRef(val ref: Ref<PodAntiAffinity>) {
    val requiredDuringSchedulingIgnoredDuringExecution: Ref<List<Val<PodAffinityTerm>>> get() = ref.child("requiredDuringSchedulingIgnoredDuringExecution")
    val preferredDuringSchedulingIgnoredDuringExecution: Ref<List<Val<WeightedPodAffinityTerm>>> get() = ref.child("preferredDuringSchedulingIgnoredDuringExecution")
}

/** PodCertificateProjection is the Kubernetes API type, every field taking a Val. */
class PodCertificateProjection(
    val signerName: Val<String>? = null,
    val keyType: Val<String>? = null,
    val maxExpirationSeconds: Val<Long>? = null,
    val credentialBundlePath: Val<String>? = null,
    val keyPath: Val<String>? = null,
    val certificateChainPath: Val<String>? = null,
    val userAnnotations: Val<Map<String, Val<String>>>? = null,
    val user: Val<Long>? = null,
) : Val<PodCertificateProjection>, Published {
    override fun publish(): Any? = fields("signerName" to signerName, "keyType" to keyType, "maxExpirationSeconds" to maxExpirationSeconds, "credentialBundlePath" to credentialBundlePath, "keyPath" to keyPath, "certificateChainPath" to certificateChainPath, "userAnnotations" to userAnnotations, "user" to user)
}

/** PodCertificateProjectionRef reads a PodCertificateProjection through its fields. */
class PodCertificateProjectionRef(val ref: Ref<PodCertificateProjection>) {
    val signerName: Ref<String> get() = ref.child("signerName")
    val keyType: Ref<String> get() = ref.child("keyType")
    val maxExpirationSeconds: Ref<Long> get() = ref.child("maxExpirationSeconds")
    val credentialBundlePath: Ref<String> get() = ref.child("credentialBundlePath")
    val keyPath: Ref<String> get() = ref.child("keyPath")
    val certificateChainPath: Ref<String> get() = ref.child("certificateChainPath")
    val userAnnotations: Ref<Map<String, Val<String>>> get() = ref.child("userAnnotations")
    val user: Ref<Long> get() = ref.child("user")
}

/** PodCondition is the Kubernetes API type, every field taking a Val. */
class PodCondition(
    val type: Val<String>? = null,
    val observedGeneration: Val<Long>? = null,
    val status: Val<String>? = null,
    val lastProbeTime: Val<String>? = null,
    val lastTransitionTime: Val<String>? = null,
    val reason: Val<String>? = null,
    val message: Val<String>? = null,
) : Val<PodCondition>, Published {
    override fun publish(): Any? = fields("type" to type, "observedGeneration" to observedGeneration, "status" to status, "lastProbeTime" to lastProbeTime, "lastTransitionTime" to lastTransitionTime, "reason" to reason, "message" to message)
}

/** PodConditionRef reads a PodCondition through its fields. */
class PodConditionRef(val ref: Ref<PodCondition>) {
    val type: Ref<String> get() = ref.child("type")
    val observedGeneration: Ref<Long> get() = ref.child("observedGeneration")
    val status: Ref<String> get() = ref.child("status")
    val lastProbeTime: Ref<String> get() = ref.child("lastProbeTime")
    val lastTransitionTime: Ref<String> get() = ref.child("lastTransitionTime")
    val reason: Ref<String> get() = ref.child("reason")
    val message: Ref<String> get() = ref.child("message")
}

/** PodDNSConfig is the Kubernetes API type, every field taking a Val. */
class PodDNSConfig(
    val nameservers: Val<List<Val<String>>>? = null,
    val searches: Val<List<Val<String>>>? = null,
    val options: Val<List<Val<PodDNSConfigOption>>>? = null,
) : Val<PodDNSConfig>, Published {
    override fun publish(): Any? = fields("nameservers" to nameservers, "searches" to searches, "options" to options)
}

/** PodDNSConfigRef reads a PodDNSConfig through its fields. */
class PodDNSConfigRef(val ref: Ref<PodDNSConfig>) {
    val nameservers: Ref<List<Val<String>>> get() = ref.child("nameservers")
    val searches: Ref<List<Val<String>>> get() = ref.child("searches")
    val options: Ref<List<Val<PodDNSConfigOption>>> get() = ref.child("options")
}

/** PodDNSConfigOption is the Kubernetes API type, every field taking a Val. */
class PodDNSConfigOption(
    val name: Val<String>? = null,
    val value: Val<String>? = null,
) : Val<PodDNSConfigOption>, Published {
    override fun publish(): Any? = fields("name" to name, "value" to value)
}

/** PodDNSConfigOptionRef reads a PodDNSConfigOption through its fields. */
class PodDNSConfigOptionRef(val ref: Ref<PodDNSConfigOption>) {
    val name: Ref<String> get() = ref.child("name")
    val value: Ref<String> get() = ref.child("value")
}

/** PodExtendedResourceClaimStatus is the Kubernetes API type, every field taking a Val. */
class PodExtendedResourceClaimStatus(
    val requestMappings: Val<List<Val<ContainerExtendedResourceRequest>>>? = null,
    val resourceClaimName: Val<String>? = null,
) : Val<PodExtendedResourceClaimStatus>, Published {
    override fun publish(): Any? = fields("requestMappings" to requestMappings, "resourceClaimName" to resourceClaimName)
}

/** PodExtendedResourceClaimStatusRef reads a PodExtendedResourceClaimStatus through its fields. */
class PodExtendedResourceClaimStatusRef(val ref: Ref<PodExtendedResourceClaimStatus>) {
    val requestMappings: Ref<List<Val<ContainerExtendedResourceRequest>>> get() = ref.child("requestMappings")
    val resourceClaimName: Ref<String> get() = ref.child("resourceClaimName")
}

/** PodFailurePolicy is the Kubernetes API type, every field taking a Val. */
class PodFailurePolicy(
    val rules: Val<List<Val<PodFailurePolicyRule>>>? = null,
) : Val<PodFailurePolicy>, Published {
    override fun publish(): Any? = fields("rules" to rules)
}

/** PodFailurePolicyRef reads a PodFailurePolicy through its fields. */
class PodFailurePolicyRef(val ref: Ref<PodFailurePolicy>) {
    val rules: Ref<List<Val<PodFailurePolicyRule>>> get() = ref.child("rules")
}

/** PodFailurePolicyOnExitCodesRequirement is the Kubernetes API type, every field taking a Val. */
class PodFailurePolicyOnExitCodesRequirement(
    val containerName: Val<String>? = null,
    val operator: Val<String>? = null,
    val values: Val<List<Val<Long>>>? = null,
) : Val<PodFailurePolicyOnExitCodesRequirement>, Published {
    override fun publish(): Any? = fields("containerName" to containerName, "operator" to operator, "values" to values)
}

/** PodFailurePolicyOnExitCodesRequirementRef reads a PodFailurePolicyOnExitCodesRequirement through its fields. */
class PodFailurePolicyOnExitCodesRequirementRef(val ref: Ref<PodFailurePolicyOnExitCodesRequirement>) {
    val containerName: Ref<String> get() = ref.child("containerName")
    val operator: Ref<String> get() = ref.child("operator")
    val values: Ref<List<Val<Long>>> get() = ref.child("values")
}

/** PodFailurePolicyOnPodConditionsPattern is the Kubernetes API type, every field taking a Val. */
class PodFailurePolicyOnPodConditionsPattern(
    val type: Val<String>? = null,
    val status: Val<String>? = null,
) : Val<PodFailurePolicyOnPodConditionsPattern>, Published {
    override fun publish(): Any? = fields("type" to type, "status" to status)
}

/** PodFailurePolicyOnPodConditionsPatternRef reads a PodFailurePolicyOnPodConditionsPattern through its fields. */
class PodFailurePolicyOnPodConditionsPatternRef(val ref: Ref<PodFailurePolicyOnPodConditionsPattern>) {
    val type: Ref<String> get() = ref.child("type")
    val status: Ref<String> get() = ref.child("status")
}

/** PodFailurePolicyRule is the Kubernetes API type, every field taking a Val. */
class PodFailurePolicyRule(
    val action: Val<String>? = null,
    val onExitCodes: Val<PodFailurePolicyOnExitCodesRequirement>? = null,
    val onPodConditions: Val<List<Val<PodFailurePolicyOnPodConditionsPattern>>>? = null,
) : Val<PodFailurePolicyRule>, Published {
    override fun publish(): Any? = fields("action" to action, "onExitCodes" to onExitCodes, "onPodConditions" to onPodConditions)
}

/** PodFailurePolicyRuleRef reads a PodFailurePolicyRule through its fields. */
class PodFailurePolicyRuleRef(val ref: Ref<PodFailurePolicyRule>) {
    val action: Ref<String> get() = ref.child("action")
    val onExitCodes: PodFailurePolicyOnExitCodesRequirementRef get() = PodFailurePolicyOnExitCodesRequirementRef(ref.child("onExitCodes"))
    val onPodConditions: Ref<List<Val<PodFailurePolicyOnPodConditionsPattern>>> get() = ref.child("onPodConditions")
}

/** PodIP is the Kubernetes API type, every field taking a Val. */
class PodIP(
    val ip: Val<String>? = null,
) : Val<PodIP>, Published {
    override fun publish(): Any? = fields("ip" to ip)
}

/** PodIPRef reads a PodIP through its fields. */
class PodIPRef(val ref: Ref<PodIP>) {
    val ip: Ref<String> get() = ref.child("ip")
}

/** PodOS is the Kubernetes API type, every field taking a Val. */
class PodOS(
    val name: Val<String>? = null,
) : Val<PodOS>, Published {
    override fun publish(): Any? = fields("name" to name)
}

/** PodOSRef reads a PodOS through its fields. */
class PodOSRef(val ref: Ref<PodOS>) {
    val name: Ref<String> get() = ref.child("name")
}

/** PodReadinessGate is the Kubernetes API type, every field taking a Val. */
class PodReadinessGate(
    val conditionType: Val<String>? = null,
) : Val<PodReadinessGate>, Published {
    override fun publish(): Any? = fields("conditionType" to conditionType)
}

/** PodReadinessGateRef reads a PodReadinessGate through its fields. */
class PodReadinessGateRef(val ref: Ref<PodReadinessGate>) {
    val conditionType: Ref<String> get() = ref.child("conditionType")
}

/** PodResourceClaim is the Kubernetes API type, every field taking a Val. */
class PodResourceClaim(
    val name: Val<String>? = null,
    val resourceClaimName: Val<String>? = null,
    val resourceClaimTemplateName: Val<String>? = null,
) : Val<PodResourceClaim>, Published {
    override fun publish(): Any? = fields("name" to name, "resourceClaimName" to resourceClaimName, "resourceClaimTemplateName" to resourceClaimTemplateName)
}

/** PodResourceClaimRef reads a PodResourceClaim through its fields. */
class PodResourceClaimRef(val ref: Ref<PodResourceClaim>) {
    val name: Ref<String> get() = ref.child("name")
    val resourceClaimName: Ref<String> get() = ref.child("resourceClaimName")
    val resourceClaimTemplateName: Ref<String> get() = ref.child("resourceClaimTemplateName")
}

/** PodResourceClaimStatus is the Kubernetes API type, every field taking a Val. */
class PodResourceClaimStatus(
    val name: Val<String>? = null,
    val resourceClaimName: Val<String>? = null,
) : Val<PodResourceClaimStatus>, Published {
    override fun publish(): Any? = fields("name" to name, "resourceClaimName" to resourceClaimName)
}

/** PodResourceClaimStatusRef reads a PodResourceClaimStatus through its fields. */
class PodResourceClaimStatusRef(val ref: Ref<PodResourceClaimStatus>) {
    val name: Ref<String> get() = ref.child("name")
    val resourceClaimName: Ref<String> get() = ref.child("resourceClaimName")
}

/** PodSchedulingGate is the Kubernetes API type, every field taking a Val. */
class PodSchedulingGate(
    val name: Val<String>? = null,
) : Val<PodSchedulingGate>, Published {
    override fun publish(): Any? = fields("name" to name)
}

/** PodSchedulingGateRef reads a PodSchedulingGate through its fields. */
class PodSchedulingGateRef(val ref: Ref<PodSchedulingGate>) {
    val name: Ref<String> get() = ref.child("name")
}

/** PodSchedulingGroup is the Kubernetes API type, every field taking a Val. */
class PodSchedulingGroup(
    val podGroupName: Val<String>? = null,
) : Val<PodSchedulingGroup>, Published {
    override fun publish(): Any? = fields("podGroupName" to podGroupName)
}

/** PodSchedulingGroupRef reads a PodSchedulingGroup through its fields. */
class PodSchedulingGroupRef(val ref: Ref<PodSchedulingGroup>) {
    val podGroupName: Ref<String> get() = ref.child("podGroupName")
}

/** PodSecurityContext is the Kubernetes API type, every field taking a Val. */
class PodSecurityContext(
    val seLinuxOptions: Val<SELinuxOptions>? = null,
    val windowsOptions: Val<WindowsSecurityContextOptions>? = null,
    val runAsUser: Val<Long>? = null,
    val runAsGroup: Val<Long>? = null,
    val runAsNonRoot: Val<Boolean>? = null,
    val supplementalGroups: Val<List<Val<Long>>>? = null,
    val supplementalGroupsPolicy: Val<String>? = null,
    val fsGroup: Val<Long>? = null,
    val sysctls: Val<List<Val<Sysctl>>>? = null,
    val fsGroupChangePolicy: Val<String>? = null,
    val seccompProfile: Val<SeccompProfile>? = null,
    val appArmorProfile: Val<AppArmorProfile>? = null,
    val seLinuxChangePolicy: Val<String>? = null,
) : Val<PodSecurityContext>, Published {
    override fun publish(): Any? = fields("seLinuxOptions" to seLinuxOptions, "windowsOptions" to windowsOptions, "runAsUser" to runAsUser, "runAsGroup" to runAsGroup, "runAsNonRoot" to runAsNonRoot, "supplementalGroups" to supplementalGroups, "supplementalGroupsPolicy" to supplementalGroupsPolicy, "fsGroup" to fsGroup, "sysctls" to sysctls, "fsGroupChangePolicy" to fsGroupChangePolicy, "seccompProfile" to seccompProfile, "appArmorProfile" to appArmorProfile, "seLinuxChangePolicy" to seLinuxChangePolicy)
}

/** PodSecurityContextRef reads a PodSecurityContext through its fields. */
class PodSecurityContextRef(val ref: Ref<PodSecurityContext>) {
    val seLinuxOptions: SELinuxOptionsRef get() = SELinuxOptionsRef(ref.child("seLinuxOptions"))
    val windowsOptions: WindowsSecurityContextOptionsRef get() = WindowsSecurityContextOptionsRef(ref.child("windowsOptions"))
    val runAsUser: Ref<Long> get() = ref.child("runAsUser")
    val runAsGroup: Ref<Long> get() = ref.child("runAsGroup")
    val runAsNonRoot: Ref<Boolean> get() = ref.child("runAsNonRoot")
    val supplementalGroups: Ref<List<Val<Long>>> get() = ref.child("supplementalGroups")
    val supplementalGroupsPolicy: Ref<String> get() = ref.child("supplementalGroupsPolicy")
    val fsGroup: Ref<Long> get() = ref.child("fsGroup")
    val sysctls: Ref<List<Val<Sysctl>>> get() = ref.child("sysctls")
    val fsGroupChangePolicy: Ref<String> get() = ref.child("fsGroupChangePolicy")
    val seccompProfile: SeccompProfileRef get() = SeccompProfileRef(ref.child("seccompProfile"))
    val appArmorProfile: AppArmorProfileRef get() = AppArmorProfileRef(ref.child("appArmorProfile"))
    val seLinuxChangePolicy: Ref<String> get() = ref.child("seLinuxChangePolicy")
}

/** PodSpec is the Kubernetes API type, every field taking a Val. */
class PodSpec(
    val volumes: Val<List<Val<Volume>>>? = null,
    val initContainers: Val<List<Val<Container>>>? = null,
    val containers: Val<List<Val<Container>>>? = null,
    val ephemeralContainers: Val<List<Val<EphemeralContainer>>>? = null,
    val restartPolicy: Val<String>? = null,
    val terminationGracePeriodSeconds: Val<Long>? = null,
    val activeDeadlineSeconds: Val<Long>? = null,
    val dnsPolicy: Val<String>? = null,
    val nodeSelector: Val<Map<String, Val<String>>>? = null,
    val serviceAccountName: Val<String>? = null,
    val serviceAccount: Val<String>? = null,
    val automountServiceAccountToken: Val<Boolean>? = null,
    val nodeName: Val<String>? = null,
    val hostNetwork: Val<Boolean>? = null,
    val hostPID: Val<Boolean>? = null,
    val hostIPC: Val<Boolean>? = null,
    val shareProcessNamespace: Val<Boolean>? = null,
    val securityContext: Val<PodSecurityContext>? = null,
    val imagePullSecrets: Val<List<Val<LocalObjectReference>>>? = null,
    val hostname: Val<String>? = null,
    val subdomain: Val<String>? = null,
    val affinity: Val<Affinity>? = null,
    val schedulerName: Val<String>? = null,
    val tolerations: Val<List<Val<Toleration>>>? = null,
    val hostAliases: Val<List<Val<HostAlias>>>? = null,
    val priorityClassName: Val<String>? = null,
    val priority: Val<Long>? = null,
    val dnsConfig: Val<PodDNSConfig>? = null,
    val readinessGates: Val<List<Val<PodReadinessGate>>>? = null,
    val runtimeClassName: Val<String>? = null,
    val enableServiceLinks: Val<Boolean>? = null,
    val preemptionPolicy: Val<String>? = null,
    val overhead: Val<Map<String, Val<String>>>? = null,
    val topologySpreadConstraints: Val<List<Val<TopologySpreadConstraint>>>? = null,
    val setHostnameAsFQDN: Val<Boolean>? = null,
    val os: Val<PodOS>? = null,
    val hostUsers: Val<Boolean>? = null,
    val schedulingGates: Val<List<Val<PodSchedulingGate>>>? = null,
    val resourceClaims: Val<List<Val<PodResourceClaim>>>? = null,
    val resources: Val<ResourceRequirements>? = null,
    val hostnameOverride: Val<String>? = null,
    val schedulingGroup: Val<PodSchedulingGroup>? = null,
    val evictionResponders: Val<List<Val<EvictionResponder>>>? = null,
) : Val<PodSpec>, Published {
    override fun publish(): Any? = fields("volumes" to volumes, "initContainers" to initContainers, "containers" to containers, "ephemeralContainers" to ephemeralContainers, "restartPolicy" to restartPolicy, "terminationGracePeriodSeconds" to terminationGracePeriodSeconds, "activeDeadlineSeconds" to activeDeadlineSeconds, "dnsPolicy" to dnsPolicy, "nodeSelector" to nodeSelector, "serviceAccountName" to serviceAccountName, "serviceAccount" to serviceAccount, "automountServiceAccountToken" to automountServiceAccountToken, "nodeName" to nodeName, "hostNetwork" to hostNetwork, "hostPID" to hostPID, "hostIPC" to hostIPC, "shareProcessNamespace" to shareProcessNamespace, "securityContext" to securityContext, "imagePullSecrets" to imagePullSecrets, "hostname" to hostname, "subdomain" to subdomain, "affinity" to affinity, "schedulerName" to schedulerName, "tolerations" to tolerations, "hostAliases" to hostAliases, "priorityClassName" to priorityClassName, "priority" to priority, "dnsConfig" to dnsConfig, "readinessGates" to readinessGates, "runtimeClassName" to runtimeClassName, "enableServiceLinks" to enableServiceLinks, "preemptionPolicy" to preemptionPolicy, "overhead" to overhead, "topologySpreadConstraints" to topologySpreadConstraints, "setHostnameAsFQDN" to setHostnameAsFQDN, "os" to os, "hostUsers" to hostUsers, "schedulingGates" to schedulingGates, "resourceClaims" to resourceClaims, "resources" to resources, "hostnameOverride" to hostnameOverride, "schedulingGroup" to schedulingGroup, "evictionResponders" to evictionResponders)
}

/** PodSpecRef reads a PodSpec through its fields. */
class PodSpecRef(val ref: Ref<PodSpec>) {
    val volumes: Ref<List<Val<Volume>>> get() = ref.child("volumes")
    val initContainers: Ref<List<Val<Container>>> get() = ref.child("initContainers")
    val containers: Ref<List<Val<Container>>> get() = ref.child("containers")
    val ephemeralContainers: Ref<List<Val<EphemeralContainer>>> get() = ref.child("ephemeralContainers")
    val restartPolicy: Ref<String> get() = ref.child("restartPolicy")
    val terminationGracePeriodSeconds: Ref<Long> get() = ref.child("terminationGracePeriodSeconds")
    val activeDeadlineSeconds: Ref<Long> get() = ref.child("activeDeadlineSeconds")
    val dnsPolicy: Ref<String> get() = ref.child("dnsPolicy")
    val nodeSelector: Ref<Map<String, Val<String>>> get() = ref.child("nodeSelector")
    val serviceAccountName: Ref<String> get() = ref.child("serviceAccountName")
    val serviceAccount: Ref<String> get() = ref.child("serviceAccount")
    val automountServiceAccountToken: Ref<Boolean> get() = ref.child("automountServiceAccountToken")
    val nodeName: Ref<String> get() = ref.child("nodeName")
    val hostNetwork: Ref<Boolean> get() = ref.child("hostNetwork")
    val hostPID: Ref<Boolean> get() = ref.child("hostPID")
    val hostIPC: Ref<Boolean> get() = ref.child("hostIPC")
    val shareProcessNamespace: Ref<Boolean> get() = ref.child("shareProcessNamespace")
    val securityContext: PodSecurityContextRef get() = PodSecurityContextRef(ref.child("securityContext"))
    val imagePullSecrets: Ref<List<Val<LocalObjectReference>>> get() = ref.child("imagePullSecrets")
    val hostname: Ref<String> get() = ref.child("hostname")
    val subdomain: Ref<String> get() = ref.child("subdomain")
    val affinity: AffinityRef get() = AffinityRef(ref.child("affinity"))
    val schedulerName: Ref<String> get() = ref.child("schedulerName")
    val tolerations: Ref<List<Val<Toleration>>> get() = ref.child("tolerations")
    val hostAliases: Ref<List<Val<HostAlias>>> get() = ref.child("hostAliases")
    val priorityClassName: Ref<String> get() = ref.child("priorityClassName")
    val priority: Ref<Long> get() = ref.child("priority")
    val dnsConfig: PodDNSConfigRef get() = PodDNSConfigRef(ref.child("dnsConfig"))
    val readinessGates: Ref<List<Val<PodReadinessGate>>> get() = ref.child("readinessGates")
    val runtimeClassName: Ref<String> get() = ref.child("runtimeClassName")
    val enableServiceLinks: Ref<Boolean> get() = ref.child("enableServiceLinks")
    val preemptionPolicy: Ref<String> get() = ref.child("preemptionPolicy")
    val overhead: Ref<Map<String, Val<String>>> get() = ref.child("overhead")
    val topologySpreadConstraints: Ref<List<Val<TopologySpreadConstraint>>> get() = ref.child("topologySpreadConstraints")
    val setHostnameAsFQDN: Ref<Boolean> get() = ref.child("setHostnameAsFQDN")
    val os: PodOSRef get() = PodOSRef(ref.child("os"))
    val hostUsers: Ref<Boolean> get() = ref.child("hostUsers")
    val schedulingGates: Ref<List<Val<PodSchedulingGate>>> get() = ref.child("schedulingGates")
    val resourceClaims: Ref<List<Val<PodResourceClaim>>> get() = ref.child("resourceClaims")
    val resources: ResourceRequirementsRef get() = ResourceRequirementsRef(ref.child("resources"))
    val hostnameOverride: Ref<String> get() = ref.child("hostnameOverride")
    val schedulingGroup: PodSchedulingGroupRef get() = PodSchedulingGroupRef(ref.child("schedulingGroup"))
    val evictionResponders: Ref<List<Val<EvictionResponder>>> get() = ref.child("evictionResponders")
}

/** PodStatus is the Kubernetes API type, every field taking a Val. */
class PodStatus(
    val observedGeneration: Val<Long>? = null,
    val phase: Val<String>? = null,
    val conditions: Val<List<Val<PodCondition>>>? = null,
    val message: Val<String>? = null,
    val reason: Val<String>? = null,
    val nominatedNodeName: Val<String>? = null,
    val hostIP: Val<String>? = null,
    val hostIPs: Val<List<Val<HostIP>>>? = null,
    val podIP: Val<String>? = null,
    val podIPs: Val<List<Val<PodIP>>>? = null,
    val startTime: Val<String>? = null,
    val initContainerStatuses: Val<List<Val<ContainerStatus>>>? = null,
    val containerStatuses: Val<List<Val<ContainerStatus>>>? = null,
    val qosClass: Val<String>? = null,
    val ephemeralContainerStatuses: Val<List<Val<ContainerStatus>>>? = null,
    val resize: Val<String>? = null,
    val resourceClaimStatuses: Val<List<Val<PodResourceClaimStatus>>>? = null,
    val extendedResourceClaimStatus: Val<PodExtendedResourceClaimStatus>? = null,
    val allocatedResources: Val<Map<String, Val<String>>>? = null,
    val resources: Val<ResourceRequirements>? = null,
    val nodeAllocatableResourceClaimStatuses: Val<List<Val<NodeAllocatableResourceClaimStatus>>>? = null,
    val volumeHealth: Val<List<Val<PodVolumeHealth>>>? = null,
) : Val<PodStatus>, Published {
    override fun publish(): Any? = fields("observedGeneration" to observedGeneration, "phase" to phase, "conditions" to conditions, "message" to message, "reason" to reason, "nominatedNodeName" to nominatedNodeName, "hostIP" to hostIP, "hostIPs" to hostIPs, "podIP" to podIP, "podIPs" to podIPs, "startTime" to startTime, "initContainerStatuses" to initContainerStatuses, "containerStatuses" to containerStatuses, "qosClass" to qosClass, "ephemeralContainerStatuses" to ephemeralContainerStatuses, "resize" to resize, "resourceClaimStatuses" to resourceClaimStatuses, "extendedResourceClaimStatus" to extendedResourceClaimStatus, "allocatedResources" to allocatedResources, "resources" to resources, "nodeAllocatableResourceClaimStatuses" to nodeAllocatableResourceClaimStatuses, "volumeHealth" to volumeHealth)
}

/** PodStatusRef reads a PodStatus through its fields. */
class PodStatusRef(val ref: Ref<PodStatus>) {
    val observedGeneration: Ref<Long> get() = ref.child("observedGeneration")
    val phase: Ref<String> get() = ref.child("phase")
    val conditions: Ref<List<Val<PodCondition>>> get() = ref.child("conditions")
    val message: Ref<String> get() = ref.child("message")
    val reason: Ref<String> get() = ref.child("reason")
    val nominatedNodeName: Ref<String> get() = ref.child("nominatedNodeName")
    val hostIP: Ref<String> get() = ref.child("hostIP")
    val hostIPs: Ref<List<Val<HostIP>>> get() = ref.child("hostIPs")
    val podIP: Ref<String> get() = ref.child("podIP")
    val podIPs: Ref<List<Val<PodIP>>> get() = ref.child("podIPs")
    val startTime: Ref<String> get() = ref.child("startTime")
    val initContainerStatuses: Ref<List<Val<ContainerStatus>>> get() = ref.child("initContainerStatuses")
    val containerStatuses: Ref<List<Val<ContainerStatus>>> get() = ref.child("containerStatuses")
    val qosClass: Ref<String> get() = ref.child("qosClass")
    val ephemeralContainerStatuses: Ref<List<Val<ContainerStatus>>> get() = ref.child("ephemeralContainerStatuses")
    val resize: Ref<String> get() = ref.child("resize")
    val resourceClaimStatuses: Ref<List<Val<PodResourceClaimStatus>>> get() = ref.child("resourceClaimStatuses")
    val extendedResourceClaimStatus: PodExtendedResourceClaimStatusRef get() = PodExtendedResourceClaimStatusRef(ref.child("extendedResourceClaimStatus"))
    val allocatedResources: Ref<Map<String, Val<String>>> get() = ref.child("allocatedResources")
    val resources: ResourceRequirementsRef get() = ResourceRequirementsRef(ref.child("resources"))
    val nodeAllocatableResourceClaimStatuses: Ref<List<Val<NodeAllocatableResourceClaimStatus>>> get() = ref.child("nodeAllocatableResourceClaimStatuses")
    val volumeHealth: Ref<List<Val<PodVolumeHealth>>> get() = ref.child("volumeHealth")
}

/** PodTemplateSpec is the Kubernetes API type, every field taking a Val. */
class PodTemplateSpec(
    val metadata: Val<ObjectMeta>? = null,
    val spec: Val<PodSpec>? = null,
) : Val<PodTemplateSpec>, Published {
    override fun publish(): Any? = fields("metadata" to metadata, "spec" to spec)
}

/** PodTemplateSpecRef reads a PodTemplateSpec through its fields. */
class PodTemplateSpecRef(val ref: Ref<PodTemplateSpec>) {
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val spec: PodSpecRef get() = PodSpecRef(ref.child("spec"))
}

/** PodVolumeHealth is the Kubernetes API type, every field taking a Val. */
class PodVolumeHealth(
    val name: Val<String>? = null,
    val healthConditions: Val<List<Val<VolumeHealthCondition>>>? = null,
    val lastTransitionTime: Val<String>? = null,
) : Val<PodVolumeHealth>, Published {
    override fun publish(): Any? = fields("name" to name, "healthConditions" to healthConditions, "lastTransitionTime" to lastTransitionTime)
}

/** PodVolumeHealthRef reads a PodVolumeHealth through its fields. */
class PodVolumeHealthRef(val ref: Ref<PodVolumeHealth>) {
    val name: Ref<String> get() = ref.child("name")
    val healthConditions: Ref<List<Val<VolumeHealthCondition>>> get() = ref.child("healthConditions")
    val lastTransitionTime: Ref<String> get() = ref.child("lastTransitionTime")
}

/** PortStatus is the Kubernetes API type, every field taking a Val. */
class PortStatus(
    val port: Val<Long>? = null,
    val protocol: Val<String>? = null,
    val error: Val<String>? = null,
) : Val<PortStatus>, Published {
    override fun publish(): Any? = fields("port" to port, "protocol" to protocol, "error" to error)
}

/** PortStatusRef reads a PortStatus through its fields. */
class PortStatusRef(val ref: Ref<PortStatus>) {
    val port: Ref<Long> get() = ref.child("port")
    val protocol: Ref<String> get() = ref.child("protocol")
    val error: Ref<String> get() = ref.child("error")
}

/** PortworxVolumeSource is the Kubernetes API type, every field taking a Val. */
class PortworxVolumeSource(
    val volumeID: Val<String>? = null,
    val fsType: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<PortworxVolumeSource>, Published {
    override fun publish(): Any? = fields("volumeID" to volumeID, "fsType" to fsType, "readOnly" to readOnly)
}

/** PortworxVolumeSourceRef reads a PortworxVolumeSource through its fields. */
class PortworxVolumeSourceRef(val ref: Ref<PortworxVolumeSource>) {
    val volumeID: Ref<String> get() = ref.child("volumeID")
    val fsType: Ref<String> get() = ref.child("fsType")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** PreferredSchedulingTerm is the Kubernetes API type, every field taking a Val. */
class PreferredSchedulingTerm(
    val weight: Val<Long>? = null,
    val preference: Val<NodeSelectorTerm>? = null,
) : Val<PreferredSchedulingTerm>, Published {
    override fun publish(): Any? = fields("weight" to weight, "preference" to preference)
}

/** PreferredSchedulingTermRef reads a PreferredSchedulingTerm through its fields. */
class PreferredSchedulingTermRef(val ref: Ref<PreferredSchedulingTerm>) {
    val weight: Ref<Long> get() = ref.child("weight")
    val preference: NodeSelectorTermRef get() = NodeSelectorTermRef(ref.child("preference"))
}

/** Probe is the Kubernetes API type, every field taking a Val. */
class Probe(
    val exec: Val<ExecAction>? = null,
    val httpGet: Val<HTTPGetAction>? = null,
    val tcpSocket: Val<TCPSocketAction>? = null,
    val grpc: Val<GRPCAction>? = null,
    val initialDelaySeconds: Val<Long>? = null,
    val timeoutSeconds: Val<Long>? = null,
    val periodSeconds: Val<Long>? = null,
    val successThreshold: Val<Long>? = null,
    val failureThreshold: Val<Long>? = null,
    val terminationGracePeriodSeconds: Val<Long>? = null,
) : Val<Probe>, Published {
    override fun publish(): Any? = fields("exec" to exec, "httpGet" to httpGet, "tcpSocket" to tcpSocket, "grpc" to grpc, "initialDelaySeconds" to initialDelaySeconds, "timeoutSeconds" to timeoutSeconds, "periodSeconds" to periodSeconds, "successThreshold" to successThreshold, "failureThreshold" to failureThreshold, "terminationGracePeriodSeconds" to terminationGracePeriodSeconds)
}

/** ProbeRef reads a Probe through its fields. */
class ProbeRef(val ref: Ref<Probe>) {
    val exec: ExecActionRef get() = ExecActionRef(ref.child("exec"))
    val httpGet: HTTPGetActionRef get() = HTTPGetActionRef(ref.child("httpGet"))
    val tcpSocket: TCPSocketActionRef get() = TCPSocketActionRef(ref.child("tcpSocket"))
    val grpc: GRPCActionRef get() = GRPCActionRef(ref.child("grpc"))
    val initialDelaySeconds: Ref<Long> get() = ref.child("initialDelaySeconds")
    val timeoutSeconds: Ref<Long> get() = ref.child("timeoutSeconds")
    val periodSeconds: Ref<Long> get() = ref.child("periodSeconds")
    val successThreshold: Ref<Long> get() = ref.child("successThreshold")
    val failureThreshold: Ref<Long> get() = ref.child("failureThreshold")
    val terminationGracePeriodSeconds: Ref<Long> get() = ref.child("terminationGracePeriodSeconds")
}

/** ProbeHandler is the Kubernetes API type, every field taking a Val. */
class ProbeHandler(
    val exec: Val<ExecAction>? = null,
    val httpGet: Val<HTTPGetAction>? = null,
    val tcpSocket: Val<TCPSocketAction>? = null,
    val grpc: Val<GRPCAction>? = null,
) : Val<ProbeHandler>, Published {
    override fun publish(): Any? = fields("exec" to exec, "httpGet" to httpGet, "tcpSocket" to tcpSocket, "grpc" to grpc)
}

/** ProbeHandlerRef reads a ProbeHandler through its fields. */
class ProbeHandlerRef(val ref: Ref<ProbeHandler>) {
    val exec: ExecActionRef get() = ExecActionRef(ref.child("exec"))
    val httpGet: HTTPGetActionRef get() = HTTPGetActionRef(ref.child("httpGet"))
    val tcpSocket: TCPSocketActionRef get() = TCPSocketActionRef(ref.child("tcpSocket"))
    val grpc: GRPCActionRef get() = GRPCActionRef(ref.child("grpc"))
}

/** ProjectedVolumeSource is the Kubernetes API type, every field taking a Val. */
class ProjectedVolumeSource(
    val sources: Val<List<Val<VolumeProjection>>>? = null,
    val defaultMode: Val<Long>? = null,
    val defaultUser: Val<Long>? = null,
) : Val<ProjectedVolumeSource>, Published {
    override fun publish(): Any? = fields("sources" to sources, "defaultMode" to defaultMode, "defaultUser" to defaultUser)
}

/** ProjectedVolumeSourceRef reads a ProjectedVolumeSource through its fields. */
class ProjectedVolumeSourceRef(val ref: Ref<ProjectedVolumeSource>) {
    val sources: Ref<List<Val<VolumeProjection>>> get() = ref.child("sources")
    val defaultMode: Ref<Long> get() = ref.child("defaultMode")
    val defaultUser: Ref<Long> get() = ref.child("defaultUser")
}

/** QuobyteVolumeSource is the Kubernetes API type, every field taking a Val. */
class QuobyteVolumeSource(
    val registry: Val<String>? = null,
    val volume: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
    val user: Val<String>? = null,
    val group: Val<String>? = null,
    val tenant: Val<String>? = null,
) : Val<QuobyteVolumeSource>, Published {
    override fun publish(): Any? = fields("registry" to registry, "volume" to volume, "readOnly" to readOnly, "user" to user, "group" to group, "tenant" to tenant)
}

/** QuobyteVolumeSourceRef reads a QuobyteVolumeSource through its fields. */
class QuobyteVolumeSourceRef(val ref: Ref<QuobyteVolumeSource>) {
    val registry: Ref<String> get() = ref.child("registry")
    val volume: Ref<String> get() = ref.child("volume")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val user: Ref<String> get() = ref.child("user")
    val group: Ref<String> get() = ref.child("group")
    val tenant: Ref<String> get() = ref.child("tenant")
}

/** RBDVolumeSource is the Kubernetes API type, every field taking a Val. */
class RBDVolumeSource(
    val monitors: Val<List<Val<String>>>? = null,
    val image: Val<String>? = null,
    val fsType: Val<String>? = null,
    val pool: Val<String>? = null,
    val user: Val<String>? = null,
    val keyring: Val<String>? = null,
    val secretRef: Val<LocalObjectReference>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<RBDVolumeSource>, Published {
    override fun publish(): Any? = fields("monitors" to monitors, "image" to image, "fsType" to fsType, "pool" to pool, "user" to user, "keyring" to keyring, "secretRef" to secretRef, "readOnly" to readOnly)
}

/** RBDVolumeSourceRef reads a RBDVolumeSource through its fields. */
class RBDVolumeSourceRef(val ref: Ref<RBDVolumeSource>) {
    val monitors: Ref<List<Val<String>>> get() = ref.child("monitors")
    val image: Ref<String> get() = ref.child("image")
    val fsType: Ref<String> get() = ref.child("fsType")
    val pool: Ref<String> get() = ref.child("pool")
    val user: Ref<String> get() = ref.child("user")
    val keyring: Ref<String> get() = ref.child("keyring")
    val secretRef: LocalObjectReferenceRef get() = LocalObjectReferenceRef(ref.child("secretRef"))
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** ResourceClaim is the Kubernetes API type, every field taking a Val. */
class ResourceClaim(
    val name: Val<String>? = null,
    val request: Val<String>? = null,
) : Val<ResourceClaim>, Published {
    override fun publish(): Any? = fields("name" to name, "request" to request)
}

/** ResourceClaimRef reads a ResourceClaim through its fields. */
class ResourceClaimRef(val ref: Ref<ResourceClaim>) {
    val name: Ref<String> get() = ref.child("name")
    val request: Ref<String> get() = ref.child("request")
}

/** ResourceFieldSelector is the Kubernetes API type, every field taking a Val. */
class ResourceFieldSelector(
    val containerName: Val<String>? = null,
    val resource: Val<String>? = null,
    val divisor: Val<String>? = null,
) : Val<ResourceFieldSelector>, Published {
    override fun publish(): Any? = fields("containerName" to containerName, "resource" to resource, "divisor" to divisor)
}

/** ResourceFieldSelectorRef reads a ResourceFieldSelector through its fields. */
class ResourceFieldSelectorRef(val ref: Ref<ResourceFieldSelector>) {
    val containerName: Ref<String> get() = ref.child("containerName")
    val resource: Ref<String> get() = ref.child("resource")
    val divisor: Ref<String> get() = ref.child("divisor")
}

/** ResourceHealth is the Kubernetes API type, every field taking a Val. */
class ResourceHealth(
    val resourceID: Val<String>? = null,
    val health: Val<String>? = null,
    val message: Val<String>? = null,
) : Val<ResourceHealth>, Published {
    override fun publish(): Any? = fields("resourceID" to resourceID, "health" to health, "message" to message)
}

/** ResourceHealthRef reads a ResourceHealth through its fields. */
class ResourceHealthRef(val ref: Ref<ResourceHealth>) {
    val resourceID: Ref<String> get() = ref.child("resourceID")
    val health: Ref<String> get() = ref.child("health")
    val message: Ref<String> get() = ref.child("message")
}

/** ResourceRequirements is the Kubernetes API type, every field taking a Val. */
class ResourceRequirements(
    val limits: Val<Map<String, Val<String>>>? = null,
    val requests: Val<Map<String, Val<String>>>? = null,
    val claims: Val<List<Val<ResourceClaim>>>? = null,
) : Val<ResourceRequirements>, Published {
    override fun publish(): Any? = fields("limits" to limits, "requests" to requests, "claims" to claims)
}

/** ResourceRequirementsRef reads a ResourceRequirements through its fields. */
class ResourceRequirementsRef(val ref: Ref<ResourceRequirements>) {
    val limits: Ref<Map<String, Val<String>>> get() = ref.child("limits")
    val requests: Ref<Map<String, Val<String>>> get() = ref.child("requests")
    val claims: Ref<List<Val<ResourceClaim>>> get() = ref.child("claims")
}

/** ResourceStatus is the Kubernetes API type, every field taking a Val. */
class ResourceStatus(
    val name: Val<String>? = null,
    val resources: Val<List<Val<ResourceHealth>>>? = null,
) : Val<ResourceStatus>, Published {
    override fun publish(): Any? = fields("name" to name, "resources" to resources)
}

/** ResourceStatusRef reads a ResourceStatus through its fields. */
class ResourceStatusRef(val ref: Ref<ResourceStatus>) {
    val name: Ref<String> get() = ref.child("name")
    val resources: Ref<List<Val<ResourceHealth>>> get() = ref.child("resources")
}

/** RollingUpdateDeployment is the Kubernetes API type, every field taking a Val. */
class RollingUpdateDeployment(
    val maxUnavailable: Val<IntOrString>? = null,
    val maxSurge: Val<IntOrString>? = null,
) : Val<RollingUpdateDeployment>, Published {
    override fun publish(): Any? = fields("maxUnavailable" to maxUnavailable, "maxSurge" to maxSurge)
}

/** RollingUpdateDeploymentRef reads a RollingUpdateDeployment through its fields. */
class RollingUpdateDeploymentRef(val ref: Ref<RollingUpdateDeployment>) {
    val maxUnavailable: Ref<IntOrString> get() = ref.child("maxUnavailable")
    val maxSurge: Ref<IntOrString> get() = ref.child("maxSurge")
}

/** SELinuxOptions is the Kubernetes API type, every field taking a Val. */
class SELinuxOptions(
    val user: Val<String>? = null,
    val role: Val<String>? = null,
    val type: Val<String>? = null,
    val level: Val<String>? = null,
) : Val<SELinuxOptions>, Published {
    override fun publish(): Any? = fields("user" to user, "role" to role, "type" to type, "level" to level)
}

/** SELinuxOptionsRef reads a SELinuxOptions through its fields. */
class SELinuxOptionsRef(val ref: Ref<SELinuxOptions>) {
    val user: Ref<String> get() = ref.child("user")
    val role: Ref<String> get() = ref.child("role")
    val type: Ref<String> get() = ref.child("type")
    val level: Ref<String> get() = ref.child("level")
}

/** ScaleIOVolumeSource is the Kubernetes API type, every field taking a Val. */
class ScaleIOVolumeSource(
    val gateway: Val<String>? = null,
    val system: Val<String>? = null,
    val secretRef: Val<LocalObjectReference>? = null,
    val sslEnabled: Val<Boolean>? = null,
    val protectionDomain: Val<String>? = null,
    val storagePool: Val<String>? = null,
    val storageMode: Val<String>? = null,
    val volumeName: Val<String>? = null,
    val fsType: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
) : Val<ScaleIOVolumeSource>, Published {
    override fun publish(): Any? = fields("gateway" to gateway, "system" to system, "secretRef" to secretRef, "sslEnabled" to sslEnabled, "protectionDomain" to protectionDomain, "storagePool" to storagePool, "storageMode" to storageMode, "volumeName" to volumeName, "fsType" to fsType, "readOnly" to readOnly)
}

/** ScaleIOVolumeSourceRef reads a ScaleIOVolumeSource through its fields. */
class ScaleIOVolumeSourceRef(val ref: Ref<ScaleIOVolumeSource>) {
    val gateway: Ref<String> get() = ref.child("gateway")
    val system: Ref<String> get() = ref.child("system")
    val secretRef: LocalObjectReferenceRef get() = LocalObjectReferenceRef(ref.child("secretRef"))
    val sslEnabled: Ref<Boolean> get() = ref.child("sslEnabled")
    val protectionDomain: Ref<String> get() = ref.child("protectionDomain")
    val storagePool: Ref<String> get() = ref.child("storagePool")
    val storageMode: Ref<String> get() = ref.child("storageMode")
    val volumeName: Ref<String> get() = ref.child("volumeName")
    val fsType: Ref<String> get() = ref.child("fsType")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
}

/** SeccompProfile is the Kubernetes API type, every field taking a Val. */
class SeccompProfile(
    val type: Val<String>? = null,
    val localhostProfile: Val<String>? = null,
) : Val<SeccompProfile>, Published {
    override fun publish(): Any? = fields("type" to type, "localhostProfile" to localhostProfile)
}

/** SeccompProfileRef reads a SeccompProfile through its fields. */
class SeccompProfileRef(val ref: Ref<SeccompProfile>) {
    val type: Ref<String> get() = ref.child("type")
    val localhostProfile: Ref<String> get() = ref.child("localhostProfile")
}

/** Secret is the Kubernetes API type, every field taking a Val. */
class Secret(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<ObjectMeta>? = null,
    val immutable: Val<Boolean>? = null,
    val data: Val<Map<String, Val<String>>>? = null,
    val stringData: Val<Map<String, Val<String>>>? = null,
    val type: Val<String>? = null,
) : Val<Secret>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata, "immutable" to immutable, "data" to data, "stringData" to stringData, "type" to type)
}

/** SecretRef reads a Secret through its fields. */
class SecretRef(val ref: Ref<Secret>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val immutable: Ref<Boolean> get() = ref.child("immutable")
    val data: Ref<Map<String, Val<String>>> get() = ref.child("data")
    val stringData: Ref<Map<String, Val<String>>> get() = ref.child("stringData")
    val type: Ref<String> get() = ref.child("type")
}

/** SecretEnvSource is the Kubernetes API type, every field taking a Val. */
class SecretEnvSource(
    val name: Val<String>? = null,
    val optional: Val<Boolean>? = null,
) : Val<SecretEnvSource>, Published {
    override fun publish(): Any? = fields("name" to name, "optional" to optional)
}

/** SecretEnvSourceRef reads a SecretEnvSource through its fields. */
class SecretEnvSourceRef(val ref: Ref<SecretEnvSource>) {
    val name: Ref<String> get() = ref.child("name")
    val optional: Ref<Boolean> get() = ref.child("optional")
}

/** SecretKeySelector is the Kubernetes API type, every field taking a Val. */
class SecretKeySelector(
    val name: Val<String>? = null,
    val key: Val<String>? = null,
    val optional: Val<Boolean>? = null,
) : Val<SecretKeySelector>, Published {
    override fun publish(): Any? = fields("name" to name, "key" to key, "optional" to optional)
}

/** SecretKeySelectorRef reads a SecretKeySelector through its fields. */
class SecretKeySelectorRef(val ref: Ref<SecretKeySelector>) {
    val name: Ref<String> get() = ref.child("name")
    val key: Ref<String> get() = ref.child("key")
    val optional: Ref<Boolean> get() = ref.child("optional")
}

/** SecretProjection is the Kubernetes API type, every field taking a Val. */
class SecretProjection(
    val name: Val<String>? = null,
    val items: Val<List<Val<KeyToPath>>>? = null,
    val optional: Val<Boolean>? = null,
) : Val<SecretProjection>, Published {
    override fun publish(): Any? = fields("name" to name, "items" to items, "optional" to optional)
}

/** SecretProjectionRef reads a SecretProjection through its fields. */
class SecretProjectionRef(val ref: Ref<SecretProjection>) {
    val name: Ref<String> get() = ref.child("name")
    val items: Ref<List<Val<KeyToPath>>> get() = ref.child("items")
    val optional: Ref<Boolean> get() = ref.child("optional")
}

/** SecretVolumeSource is the Kubernetes API type, every field taking a Val. */
class SecretVolumeSource(
    val secretName: Val<String>? = null,
    val items: Val<List<Val<KeyToPath>>>? = null,
    val defaultMode: Val<Long>? = null,
    val optional: Val<Boolean>? = null,
    val defaultUser: Val<Long>? = null,
) : Val<SecretVolumeSource>, Published {
    override fun publish(): Any? = fields("secretName" to secretName, "items" to items, "defaultMode" to defaultMode, "optional" to optional, "defaultUser" to defaultUser)
}

/** SecretVolumeSourceRef reads a SecretVolumeSource through its fields. */
class SecretVolumeSourceRef(val ref: Ref<SecretVolumeSource>) {
    val secretName: Ref<String> get() = ref.child("secretName")
    val items: Ref<List<Val<KeyToPath>>> get() = ref.child("items")
    val defaultMode: Ref<Long> get() = ref.child("defaultMode")
    val optional: Ref<Boolean> get() = ref.child("optional")
    val defaultUser: Ref<Long> get() = ref.child("defaultUser")
}

/** SecurityContext is the Kubernetes API type, every field taking a Val. */
class SecurityContext(
    val capabilities: Val<Capabilities>? = null,
    val privileged: Val<Boolean>? = null,
    val seLinuxOptions: Val<SELinuxOptions>? = null,
    val windowsOptions: Val<WindowsSecurityContextOptions>? = null,
    val runAsUser: Val<Long>? = null,
    val runAsGroup: Val<Long>? = null,
    val runAsNonRoot: Val<Boolean>? = null,
    val readOnlyRootFilesystem: Val<Boolean>? = null,
    val allowPrivilegeEscalation: Val<Boolean>? = null,
    val procMount: Val<String>? = null,
    val seccompProfile: Val<SeccompProfile>? = null,
    val appArmorProfile: Val<AppArmorProfile>? = null,
) : Val<SecurityContext>, Published {
    override fun publish(): Any? = fields("capabilities" to capabilities, "privileged" to privileged, "seLinuxOptions" to seLinuxOptions, "windowsOptions" to windowsOptions, "runAsUser" to runAsUser, "runAsGroup" to runAsGroup, "runAsNonRoot" to runAsNonRoot, "readOnlyRootFilesystem" to readOnlyRootFilesystem, "allowPrivilegeEscalation" to allowPrivilegeEscalation, "procMount" to procMount, "seccompProfile" to seccompProfile, "appArmorProfile" to appArmorProfile)
}

/** SecurityContextRef reads a SecurityContext through its fields. */
class SecurityContextRef(val ref: Ref<SecurityContext>) {
    val capabilities: CapabilitiesRef get() = CapabilitiesRef(ref.child("capabilities"))
    val privileged: Ref<Boolean> get() = ref.child("privileged")
    val seLinuxOptions: SELinuxOptionsRef get() = SELinuxOptionsRef(ref.child("seLinuxOptions"))
    val windowsOptions: WindowsSecurityContextOptionsRef get() = WindowsSecurityContextOptionsRef(ref.child("windowsOptions"))
    val runAsUser: Ref<Long> get() = ref.child("runAsUser")
    val runAsGroup: Ref<Long> get() = ref.child("runAsGroup")
    val runAsNonRoot: Ref<Boolean> get() = ref.child("runAsNonRoot")
    val readOnlyRootFilesystem: Ref<Boolean> get() = ref.child("readOnlyRootFilesystem")
    val allowPrivilegeEscalation: Ref<Boolean> get() = ref.child("allowPrivilegeEscalation")
    val procMount: Ref<String> get() = ref.child("procMount")
    val seccompProfile: SeccompProfileRef get() = SeccompProfileRef(ref.child("seccompProfile"))
    val appArmorProfile: AppArmorProfileRef get() = AppArmorProfileRef(ref.child("appArmorProfile"))
}

/** Service is the Kubernetes API type, every field taking a Val. */
class Service(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<ObjectMeta>? = null,
    val spec: Val<ServiceSpec>? = null,
    val status: Val<ServiceStatus>? = null,
) : Val<Service>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata, "spec" to spec, "status" to status)
}

/** ServiceRef reads a Service through its fields. */
class ServiceRef(val ref: Ref<Service>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val spec: ServiceSpecRef get() = ServiceSpecRef(ref.child("spec"))
    val status: ServiceStatusRef get() = ServiceStatusRef(ref.child("status"))
}

/** ServiceAccount is the Kubernetes API type, every field taking a Val. */
class ServiceAccount(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<ObjectMeta>? = null,
    val secrets: Val<List<Val<ObjectReference>>>? = null,
    val imagePullSecrets: Val<List<Val<LocalObjectReference>>>? = null,
    val automountServiceAccountToken: Val<Boolean>? = null,
) : Val<ServiceAccount>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata, "secrets" to secrets, "imagePullSecrets" to imagePullSecrets, "automountServiceAccountToken" to automountServiceAccountToken)
}

/** ServiceAccountRef reads a ServiceAccount through its fields. */
class ServiceAccountRef(val ref: Ref<ServiceAccount>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: ObjectMetaRef get() = ObjectMetaRef(ref.child("metadata"))
    val secrets: Ref<List<Val<ObjectReference>>> get() = ref.child("secrets")
    val imagePullSecrets: Ref<List<Val<LocalObjectReference>>> get() = ref.child("imagePullSecrets")
    val automountServiceAccountToken: Ref<Boolean> get() = ref.child("automountServiceAccountToken")
}

/** ServiceAccountTokenProjection is the Kubernetes API type, every field taking a Val. */
class ServiceAccountTokenProjection(
    val audience: Val<String>? = null,
    val expirationSeconds: Val<Long>? = null,
    val path: Val<String>? = null,
    val user: Val<Long>? = null,
) : Val<ServiceAccountTokenProjection>, Published {
    override fun publish(): Any? = fields("audience" to audience, "expirationSeconds" to expirationSeconds, "path" to path, "user" to user)
}

/** ServiceAccountTokenProjectionRef reads a ServiceAccountTokenProjection through its fields. */
class ServiceAccountTokenProjectionRef(val ref: Ref<ServiceAccountTokenProjection>) {
    val audience: Ref<String> get() = ref.child("audience")
    val expirationSeconds: Ref<Long> get() = ref.child("expirationSeconds")
    val path: Ref<String> get() = ref.child("path")
    val user: Ref<Long> get() = ref.child("user")
}

/** ServicePort is the Kubernetes API type, every field taking a Val. */
class ServicePort(
    val name: Val<String>? = null,
    val protocol: Val<String>? = null,
    val appProtocol: Val<String>? = null,
    val port: Val<Long>? = null,
    val targetPort: Val<IntOrString>? = null,
    val nodePort: Val<Long>? = null,
) : Val<ServicePort>, Published {
    override fun publish(): Any? = fields("name" to name, "protocol" to protocol, "appProtocol" to appProtocol, "port" to port, "targetPort" to targetPort, "nodePort" to nodePort)
}

/** ServicePortRef reads a ServicePort through its fields. */
class ServicePortRef(val ref: Ref<ServicePort>) {
    val name: Ref<String> get() = ref.child("name")
    val protocol: Ref<String> get() = ref.child("protocol")
    val appProtocol: Ref<String> get() = ref.child("appProtocol")
    val port: Ref<Long> get() = ref.child("port")
    val targetPort: Ref<IntOrString> get() = ref.child("targetPort")
    val nodePort: Ref<Long> get() = ref.child("nodePort")
}

/** ServiceSpec is the Kubernetes API type, every field taking a Val. */
class ServiceSpec(
    val ports: Val<List<Val<ServicePort>>>? = null,
    val selector: Val<Map<String, Val<String>>>? = null,
    val clusterIP: Val<String>? = null,
    val clusterIPs: Val<List<Val<String>>>? = null,
    val type: Val<String>? = null,
    val externalIPs: Val<List<Val<String>>>? = null,
    val sessionAffinity: Val<String>? = null,
    val loadBalancerIP: Val<String>? = null,
    val loadBalancerSourceRanges: Val<List<Val<String>>>? = null,
    val externalName: Val<String>? = null,
    val externalTrafficPolicy: Val<String>? = null,
    val healthCheckNodePort: Val<Long>? = null,
    val publishNotReadyAddresses: Val<Boolean>? = null,
    val sessionAffinityConfig: Val<SessionAffinityConfig>? = null,
    val ipFamilies: Val<List<Val<String>>>? = null,
    val ipFamilyPolicy: Val<String>? = null,
    val allocateLoadBalancerNodePorts: Val<Boolean>? = null,
    val loadBalancerClass: Val<String>? = null,
    val internalTrafficPolicy: Val<String>? = null,
    val trafficDistribution: Val<String>? = null,
) : Val<ServiceSpec>, Published {
    override fun publish(): Any? = fields("ports" to ports, "selector" to selector, "clusterIP" to clusterIP, "clusterIPs" to clusterIPs, "type" to type, "externalIPs" to externalIPs, "sessionAffinity" to sessionAffinity, "loadBalancerIP" to loadBalancerIP, "loadBalancerSourceRanges" to loadBalancerSourceRanges, "externalName" to externalName, "externalTrafficPolicy" to externalTrafficPolicy, "healthCheckNodePort" to healthCheckNodePort, "publishNotReadyAddresses" to publishNotReadyAddresses, "sessionAffinityConfig" to sessionAffinityConfig, "ipFamilies" to ipFamilies, "ipFamilyPolicy" to ipFamilyPolicy, "allocateLoadBalancerNodePorts" to allocateLoadBalancerNodePorts, "loadBalancerClass" to loadBalancerClass, "internalTrafficPolicy" to internalTrafficPolicy, "trafficDistribution" to trafficDistribution)
}

/** ServiceSpecRef reads a ServiceSpec through its fields. */
class ServiceSpecRef(val ref: Ref<ServiceSpec>) {
    val ports: Ref<List<Val<ServicePort>>> get() = ref.child("ports")
    val selector: Ref<Map<String, Val<String>>> get() = ref.child("selector")
    val clusterIP: Ref<String> get() = ref.child("clusterIP")
    val clusterIPs: Ref<List<Val<String>>> get() = ref.child("clusterIPs")
    val type: Ref<String> get() = ref.child("type")
    val externalIPs: Ref<List<Val<String>>> get() = ref.child("externalIPs")
    val sessionAffinity: Ref<String> get() = ref.child("sessionAffinity")
    val loadBalancerIP: Ref<String> get() = ref.child("loadBalancerIP")
    val loadBalancerSourceRanges: Ref<List<Val<String>>> get() = ref.child("loadBalancerSourceRanges")
    val externalName: Ref<String> get() = ref.child("externalName")
    val externalTrafficPolicy: Ref<String> get() = ref.child("externalTrafficPolicy")
    val healthCheckNodePort: Ref<Long> get() = ref.child("healthCheckNodePort")
    val publishNotReadyAddresses: Ref<Boolean> get() = ref.child("publishNotReadyAddresses")
    val sessionAffinityConfig: SessionAffinityConfigRef get() = SessionAffinityConfigRef(ref.child("sessionAffinityConfig"))
    val ipFamilies: Ref<List<Val<String>>> get() = ref.child("ipFamilies")
    val ipFamilyPolicy: Ref<String> get() = ref.child("ipFamilyPolicy")
    val allocateLoadBalancerNodePorts: Ref<Boolean> get() = ref.child("allocateLoadBalancerNodePorts")
    val loadBalancerClass: Ref<String> get() = ref.child("loadBalancerClass")
    val internalTrafficPolicy: Ref<String> get() = ref.child("internalTrafficPolicy")
    val trafficDistribution: Ref<String> get() = ref.child("trafficDistribution")
}

/** ServiceStatus is the Kubernetes API type, every field taking a Val. */
class ServiceStatus(
    val loadBalancer: Val<LoadBalancerStatus>? = null,
    val conditions: Val<List<Val<Condition>>>? = null,
) : Val<ServiceStatus>, Published {
    override fun publish(): Any? = fields("loadBalancer" to loadBalancer, "conditions" to conditions)
}

/** ServiceStatusRef reads a ServiceStatus through its fields. */
class ServiceStatusRef(val ref: Ref<ServiceStatus>) {
    val loadBalancer: LoadBalancerStatusRef get() = LoadBalancerStatusRef(ref.child("loadBalancer"))
    val conditions: Ref<List<Val<Condition>>> get() = ref.child("conditions")
}

/** SessionAffinityConfig is the Kubernetes API type, every field taking a Val. */
class SessionAffinityConfig(
    val clientIP: Val<ClientIPConfig>? = null,
) : Val<SessionAffinityConfig>, Published {
    override fun publish(): Any? = fields("clientIP" to clientIP)
}

/** SessionAffinityConfigRef reads a SessionAffinityConfig through its fields. */
class SessionAffinityConfigRef(val ref: Ref<SessionAffinityConfig>) {
    val clientIP: ClientIPConfigRef get() = ClientIPConfigRef(ref.child("clientIP"))
}

/** SleepAction is the Kubernetes API type, every field taking a Val. */
class SleepAction(
    val seconds: Val<Long>? = null,
) : Val<SleepAction>, Published {
    override fun publish(): Any? = fields("seconds" to seconds)
}

/** SleepActionRef reads a SleepAction through its fields. */
class SleepActionRef(val ref: Ref<SleepAction>) {
    val seconds: Ref<Long> get() = ref.child("seconds")
}

/** StorageOSVolumeSource is the Kubernetes API type, every field taking a Val. */
class StorageOSVolumeSource(
    val volumeName: Val<String>? = null,
    val volumeNamespace: Val<String>? = null,
    val fsType: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
    val secretRef: Val<LocalObjectReference>? = null,
) : Val<StorageOSVolumeSource>, Published {
    override fun publish(): Any? = fields("volumeName" to volumeName, "volumeNamespace" to volumeNamespace, "fsType" to fsType, "readOnly" to readOnly, "secretRef" to secretRef)
}

/** StorageOSVolumeSourceRef reads a StorageOSVolumeSource through its fields. */
class StorageOSVolumeSourceRef(val ref: Ref<StorageOSVolumeSource>) {
    val volumeName: Ref<String> get() = ref.child("volumeName")
    val volumeNamespace: Ref<String> get() = ref.child("volumeNamespace")
    val fsType: Ref<String> get() = ref.child("fsType")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val secretRef: LocalObjectReferenceRef get() = LocalObjectReferenceRef(ref.child("secretRef"))
}

/** SuccessPolicy is the Kubernetes API type, every field taking a Val. */
class SuccessPolicy(
    val rules: Val<List<Val<SuccessPolicyRule>>>? = null,
) : Val<SuccessPolicy>, Published {
    override fun publish(): Any? = fields("rules" to rules)
}

/** SuccessPolicyRef reads a SuccessPolicy through its fields. */
class SuccessPolicyRef(val ref: Ref<SuccessPolicy>) {
    val rules: Ref<List<Val<SuccessPolicyRule>>> get() = ref.child("rules")
}

/** SuccessPolicyRule is the Kubernetes API type, every field taking a Val. */
class SuccessPolicyRule(
    val succeededIndexes: Val<String>? = null,
    val succeededCount: Val<Long>? = null,
) : Val<SuccessPolicyRule>, Published {
    override fun publish(): Any? = fields("succeededIndexes" to succeededIndexes, "succeededCount" to succeededCount)
}

/** SuccessPolicyRuleRef reads a SuccessPolicyRule through its fields. */
class SuccessPolicyRuleRef(val ref: Ref<SuccessPolicyRule>) {
    val succeededIndexes: Ref<String> get() = ref.child("succeededIndexes")
    val succeededCount: Ref<Long> get() = ref.child("succeededCount")
}

/** Sysctl is the Kubernetes API type, every field taking a Val. */
class Sysctl(
    val name: Val<String>? = null,
    val value: Val<String>? = null,
) : Val<Sysctl>, Published {
    override fun publish(): Any? = fields("name" to name, "value" to value)
}

/** SysctlRef reads a Sysctl through its fields. */
class SysctlRef(val ref: Ref<Sysctl>) {
    val name: Ref<String> get() = ref.child("name")
    val value: Ref<String> get() = ref.child("value")
}

/** TCPSocketAction is the Kubernetes API type, every field taking a Val. */
class TCPSocketAction(
    val port: Val<IntOrString>? = null,
    val host: Val<String>? = null,
) : Val<TCPSocketAction>, Published {
    override fun publish(): Any? = fields("port" to port, "host" to host)
}

/** TCPSocketActionRef reads a TCPSocketAction through its fields. */
class TCPSocketActionRef(val ref: Ref<TCPSocketAction>) {
    val port: Ref<IntOrString> get() = ref.child("port")
    val host: Ref<String> get() = ref.child("host")
}

/** Toleration is the Kubernetes API type, every field taking a Val. */
class Toleration(
    val key: Val<String>? = null,
    val operator: Val<String>? = null,
    val value: Val<String>? = null,
    val effect: Val<String>? = null,
    val tolerationSeconds: Val<Long>? = null,
) : Val<Toleration>, Published {
    override fun publish(): Any? = fields("key" to key, "operator" to operator, "value" to value, "effect" to effect, "tolerationSeconds" to tolerationSeconds)
}

/** TolerationRef reads a Toleration through its fields. */
class TolerationRef(val ref: Ref<Toleration>) {
    val key: Ref<String> get() = ref.child("key")
    val operator: Ref<String> get() = ref.child("operator")
    val value: Ref<String> get() = ref.child("value")
    val effect: Ref<String> get() = ref.child("effect")
    val tolerationSeconds: Ref<Long> get() = ref.child("tolerationSeconds")
}

/** TopologyConstraint is the Kubernetes API type, every field taking a Val. */
class TopologyConstraint(
    val key: Val<String>? = null,
) : Val<TopologyConstraint>, Published {
    override fun publish(): Any? = fields("key" to key)
}

/** TopologyConstraintRef reads a TopologyConstraint through its fields. */
class TopologyConstraintRef(val ref: Ref<TopologyConstraint>) {
    val key: Ref<String> get() = ref.child("key")
}

/** TopologySpreadConstraint is the Kubernetes API type, every field taking a Val. */
class TopologySpreadConstraint(
    val maxSkew: Val<Long>? = null,
    val topologyKey: Val<String>? = null,
    val whenUnsatisfiable: Val<String>? = null,
    val labelSelector: Val<LabelSelector>? = null,
    val minDomains: Val<Long>? = null,
    val nodeAffinityPolicy: Val<String>? = null,
    val nodeTaintsPolicy: Val<String>? = null,
    val matchLabelKeys: Val<List<Val<String>>>? = null,
) : Val<TopologySpreadConstraint>, Published {
    override fun publish(): Any? = fields("maxSkew" to maxSkew, "topologyKey" to topologyKey, "whenUnsatisfiable" to whenUnsatisfiable, "labelSelector" to labelSelector, "minDomains" to minDomains, "nodeAffinityPolicy" to nodeAffinityPolicy, "nodeTaintsPolicy" to nodeTaintsPolicy, "matchLabelKeys" to matchLabelKeys)
}

/** TopologySpreadConstraintRef reads a TopologySpreadConstraint through its fields. */
class TopologySpreadConstraintRef(val ref: Ref<TopologySpreadConstraint>) {
    val maxSkew: Ref<Long> get() = ref.child("maxSkew")
    val topologyKey: Ref<String> get() = ref.child("topologyKey")
    val whenUnsatisfiable: Ref<String> get() = ref.child("whenUnsatisfiable")
    val labelSelector: LabelSelectorRef get() = LabelSelectorRef(ref.child("labelSelector"))
    val minDomains: Ref<Long> get() = ref.child("minDomains")
    val nodeAffinityPolicy: Ref<String> get() = ref.child("nodeAffinityPolicy")
    val nodeTaintsPolicy: Ref<String> get() = ref.child("nodeTaintsPolicy")
    val matchLabelKeys: Ref<List<Val<String>>> get() = ref.child("matchLabelKeys")
}

/** TypeMeta is the Kubernetes API type, every field taking a Val. */
class TypeMeta(
    val kind: Val<String>? = null,
    val apiVersion: Val<String>? = null,
) : Val<TypeMeta>, Published {
    override fun publish(): Any? = fields("kind" to kind, "apiVersion" to apiVersion)
}

/** TypeMetaRef reads a TypeMeta through its fields. */
class TypeMetaRef(val ref: Ref<TypeMeta>) {
    val kind: Ref<String> get() = ref.child("kind")
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
}

/** TypedLocalObjectReference is the Kubernetes API type, every field taking a Val. */
class TypedLocalObjectReference(
    val apiGroup: Val<String>? = null,
    val kind: Val<String>? = null,
    val name: Val<String>? = null,
) : Val<TypedLocalObjectReference>, Published {
    override fun publish(): Any? = fields("apiGroup" to apiGroup, "kind" to kind, "name" to name)
}

/** TypedLocalObjectReferenceRef reads a TypedLocalObjectReference through its fields. */
class TypedLocalObjectReferenceRef(val ref: Ref<TypedLocalObjectReference>) {
    val apiGroup: Ref<String> get() = ref.child("apiGroup")
    val kind: Ref<String> get() = ref.child("kind")
    val name: Ref<String> get() = ref.child("name")
}

/** TypedObjectReference is the Kubernetes API type, every field taking a Val. */
class TypedObjectReference(
    val apiGroup: Val<String>? = null,
    val kind: Val<String>? = null,
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
) : Val<TypedObjectReference>, Published {
    override fun publish(): Any? = fields("apiGroup" to apiGroup, "kind" to kind, "name" to name, "namespace" to namespace)
}

/** TypedObjectReferenceRef reads a TypedObjectReference through its fields. */
class TypedObjectReferenceRef(val ref: Ref<TypedObjectReference>) {
    val apiGroup: Ref<String> get() = ref.child("apiGroup")
    val kind: Ref<String> get() = ref.child("kind")
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** UncountedTerminatedPods is the Kubernetes API type, every field taking a Val. */
class UncountedTerminatedPods(
    val succeeded: Val<List<Val<String>>>? = null,
    val failed: Val<List<Val<String>>>? = null,
) : Val<UncountedTerminatedPods>, Published {
    override fun publish(): Any? = fields("succeeded" to succeeded, "failed" to failed)
}

/** UncountedTerminatedPodsRef reads a UncountedTerminatedPods through its fields. */
class UncountedTerminatedPodsRef(val ref: Ref<UncountedTerminatedPods>) {
    val succeeded: Ref<List<Val<String>>> get() = ref.child("succeeded")
    val failed: Ref<List<Val<String>>> get() = ref.child("failed")
}

/** Volume is the Kubernetes API type, every field taking a Val. */
class Volume(
    val name: Val<String>? = null,
    val hostPath: Val<HostPathVolumeSource>? = null,
    val emptyDir: Val<EmptyDirVolumeSource>? = null,
    val gcePersistentDisk: Val<GCEPersistentDiskVolumeSource>? = null,
    val awsElasticBlockStore: Val<AWSElasticBlockStoreVolumeSource>? = null,
    val gitRepo: Val<GitRepoVolumeSource>? = null,
    val secret: Val<SecretVolumeSource>? = null,
    val nfs: Val<NFSVolumeSource>? = null,
    val iscsi: Val<ISCSIVolumeSource>? = null,
    val glusterfs: Val<GlusterfsVolumeSource>? = null,
    val persistentVolumeClaim: Val<PersistentVolumeClaimVolumeSource>? = null,
    val rbd: Val<RBDVolumeSource>? = null,
    val flexVolume: Val<FlexVolumeSource>? = null,
    val cinder: Val<CinderVolumeSource>? = null,
    val cephfs: Val<CephFSVolumeSource>? = null,
    val flocker: Val<FlockerVolumeSource>? = null,
    val downwardAPI: Val<DownwardAPIVolumeSource>? = null,
    val fc: Val<FCVolumeSource>? = null,
    val azureFile: Val<AzureFileVolumeSource>? = null,
    val configMap: Val<ConfigMapVolumeSource>? = null,
    val vsphereVolume: Val<VsphereVirtualDiskVolumeSource>? = null,
    val quobyte: Val<QuobyteVolumeSource>? = null,
    val azureDisk: Val<AzureDiskVolumeSource>? = null,
    val photonPersistentDisk: Val<PhotonPersistentDiskVolumeSource>? = null,
    val projected: Val<ProjectedVolumeSource>? = null,
    val portworxVolume: Val<PortworxVolumeSource>? = null,
    val scaleIO: Val<ScaleIOVolumeSource>? = null,
    val storageos: Val<StorageOSVolumeSource>? = null,
    val csi: Val<CSIVolumeSource>? = null,
    val ephemeral: Val<EphemeralVolumeSource>? = null,
    val image: Val<ImageVolumeSource>? = null,
) : Val<Volume>, Published {
    override fun publish(): Any? = fields("name" to name, "hostPath" to hostPath, "emptyDir" to emptyDir, "gcePersistentDisk" to gcePersistentDisk, "awsElasticBlockStore" to awsElasticBlockStore, "gitRepo" to gitRepo, "secret" to secret, "nfs" to nfs, "iscsi" to iscsi, "glusterfs" to glusterfs, "persistentVolumeClaim" to persistentVolumeClaim, "rbd" to rbd, "flexVolume" to flexVolume, "cinder" to cinder, "cephfs" to cephfs, "flocker" to flocker, "downwardAPI" to downwardAPI, "fc" to fc, "azureFile" to azureFile, "configMap" to configMap, "vsphereVolume" to vsphereVolume, "quobyte" to quobyte, "azureDisk" to azureDisk, "photonPersistentDisk" to photonPersistentDisk, "projected" to projected, "portworxVolume" to portworxVolume, "scaleIO" to scaleIO, "storageos" to storageos, "csi" to csi, "ephemeral" to ephemeral, "image" to image)
}

/** VolumeRef reads a Volume through its fields. */
class VolumeRef(val ref: Ref<Volume>) {
    val name: Ref<String> get() = ref.child("name")
    val hostPath: HostPathVolumeSourceRef get() = HostPathVolumeSourceRef(ref.child("hostPath"))
    val emptyDir: EmptyDirVolumeSourceRef get() = EmptyDirVolumeSourceRef(ref.child("emptyDir"))
    val gcePersistentDisk: GCEPersistentDiskVolumeSourceRef get() = GCEPersistentDiskVolumeSourceRef(ref.child("gcePersistentDisk"))
    val awsElasticBlockStore: AWSElasticBlockStoreVolumeSourceRef get() = AWSElasticBlockStoreVolumeSourceRef(ref.child("awsElasticBlockStore"))
    val gitRepo: GitRepoVolumeSourceRef get() = GitRepoVolumeSourceRef(ref.child("gitRepo"))
    val secret: SecretVolumeSourceRef get() = SecretVolumeSourceRef(ref.child("secret"))
    val nfs: NFSVolumeSourceRef get() = NFSVolumeSourceRef(ref.child("nfs"))
    val iscsi: ISCSIVolumeSourceRef get() = ISCSIVolumeSourceRef(ref.child("iscsi"))
    val glusterfs: GlusterfsVolumeSourceRef get() = GlusterfsVolumeSourceRef(ref.child("glusterfs"))
    val persistentVolumeClaim: PersistentVolumeClaimVolumeSourceRef get() = PersistentVolumeClaimVolumeSourceRef(ref.child("persistentVolumeClaim"))
    val rbd: RBDVolumeSourceRef get() = RBDVolumeSourceRef(ref.child("rbd"))
    val flexVolume: FlexVolumeSourceRef get() = FlexVolumeSourceRef(ref.child("flexVolume"))
    val cinder: CinderVolumeSourceRef get() = CinderVolumeSourceRef(ref.child("cinder"))
    val cephfs: CephFSVolumeSourceRef get() = CephFSVolumeSourceRef(ref.child("cephfs"))
    val flocker: FlockerVolumeSourceRef get() = FlockerVolumeSourceRef(ref.child("flocker"))
    val downwardAPI: DownwardAPIVolumeSourceRef get() = DownwardAPIVolumeSourceRef(ref.child("downwardAPI"))
    val fc: FCVolumeSourceRef get() = FCVolumeSourceRef(ref.child("fc"))
    val azureFile: AzureFileVolumeSourceRef get() = AzureFileVolumeSourceRef(ref.child("azureFile"))
    val configMap: ConfigMapVolumeSourceRef get() = ConfigMapVolumeSourceRef(ref.child("configMap"))
    val vsphereVolume: VsphereVirtualDiskVolumeSourceRef get() = VsphereVirtualDiskVolumeSourceRef(ref.child("vsphereVolume"))
    val quobyte: QuobyteVolumeSourceRef get() = QuobyteVolumeSourceRef(ref.child("quobyte"))
    val azureDisk: AzureDiskVolumeSourceRef get() = AzureDiskVolumeSourceRef(ref.child("azureDisk"))
    val photonPersistentDisk: PhotonPersistentDiskVolumeSourceRef get() = PhotonPersistentDiskVolumeSourceRef(ref.child("photonPersistentDisk"))
    val projected: ProjectedVolumeSourceRef get() = ProjectedVolumeSourceRef(ref.child("projected"))
    val portworxVolume: PortworxVolumeSourceRef get() = PortworxVolumeSourceRef(ref.child("portworxVolume"))
    val scaleIO: ScaleIOVolumeSourceRef get() = ScaleIOVolumeSourceRef(ref.child("scaleIO"))
    val storageos: StorageOSVolumeSourceRef get() = StorageOSVolumeSourceRef(ref.child("storageos"))
    val csi: CSIVolumeSourceRef get() = CSIVolumeSourceRef(ref.child("csi"))
    val ephemeral: EphemeralVolumeSourceRef get() = EphemeralVolumeSourceRef(ref.child("ephemeral"))
    val image: ImageVolumeSourceRef get() = ImageVolumeSourceRef(ref.child("image"))
}

/** VolumeDevice is the Kubernetes API type, every field taking a Val. */
class VolumeDevice(
    val name: Val<String>? = null,
    val devicePath: Val<String>? = null,
) : Val<VolumeDevice>, Published {
    override fun publish(): Any? = fields("name" to name, "devicePath" to devicePath)
}

/** VolumeDeviceRef reads a VolumeDevice through its fields. */
class VolumeDeviceRef(val ref: Ref<VolumeDevice>) {
    val name: Ref<String> get() = ref.child("name")
    val devicePath: Ref<String> get() = ref.child("devicePath")
}

/** VolumeHealthCondition is the Kubernetes API type, every field taking a Val. */
class VolumeHealthCondition(
    val status: Val<String>? = null,
    val reason: Val<String>? = null,
    val message: Val<String>? = null,
) : Val<VolumeHealthCondition>, Published {
    override fun publish(): Any? = fields("status" to status, "reason" to reason, "message" to message)
}

/** VolumeHealthConditionRef reads a VolumeHealthCondition through its fields. */
class VolumeHealthConditionRef(val ref: Ref<VolumeHealthCondition>) {
    val status: Ref<String> get() = ref.child("status")
    val reason: Ref<String> get() = ref.child("reason")
    val message: Ref<String> get() = ref.child("message")
}

/** VolumeMount is the Kubernetes API type, every field taking a Val. */
class VolumeMount(
    val name: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
    val recursiveReadOnly: Val<String>? = null,
    val mountPath: Val<String>? = null,
    val subPath: Val<String>? = null,
    val mountPropagation: Val<String>? = null,
    val subPathExpr: Val<String>? = null,
    val bindMountOptions: Val<List<Val<String>>>? = null,
) : Val<VolumeMount>, Published {
    override fun publish(): Any? = fields("name" to name, "readOnly" to readOnly, "recursiveReadOnly" to recursiveReadOnly, "mountPath" to mountPath, "subPath" to subPath, "mountPropagation" to mountPropagation, "subPathExpr" to subPathExpr, "bindMountOptions" to bindMountOptions)
}

/** VolumeMountRef reads a VolumeMount through its fields. */
class VolumeMountRef(val ref: Ref<VolumeMount>) {
    val name: Ref<String> get() = ref.child("name")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val recursiveReadOnly: Ref<String> get() = ref.child("recursiveReadOnly")
    val mountPath: Ref<String> get() = ref.child("mountPath")
    val subPath: Ref<String> get() = ref.child("subPath")
    val mountPropagation: Ref<String> get() = ref.child("mountPropagation")
    val subPathExpr: Ref<String> get() = ref.child("subPathExpr")
    val bindMountOptions: Ref<List<Val<String>>> get() = ref.child("bindMountOptions")
}

/** VolumeMountStatus is the Kubernetes API type, every field taking a Val. */
class VolumeMountStatus(
    val name: Val<String>? = null,
    val mountPath: Val<String>? = null,
    val readOnly: Val<Boolean>? = null,
    val recursiveReadOnly: Val<String>? = null,
    val volumeStatus: Val<VolumeStatus>? = null,
) : Val<VolumeMountStatus>, Published {
    override fun publish(): Any? = fields("name" to name, "mountPath" to mountPath, "readOnly" to readOnly, "recursiveReadOnly" to recursiveReadOnly, "volumeStatus" to volumeStatus)
}

/** VolumeMountStatusRef reads a VolumeMountStatus through its fields. */
class VolumeMountStatusRef(val ref: Ref<VolumeMountStatus>) {
    val name: Ref<String> get() = ref.child("name")
    val mountPath: Ref<String> get() = ref.child("mountPath")
    val readOnly: Ref<Boolean> get() = ref.child("readOnly")
    val recursiveReadOnly: Ref<String> get() = ref.child("recursiveReadOnly")
    val volumeStatus: VolumeStatusRef get() = VolumeStatusRef(ref.child("volumeStatus"))
}

/** VolumeProjection is the Kubernetes API type, every field taking a Val. */
class VolumeProjection(
    val secret: Val<SecretProjection>? = null,
    val downwardAPI: Val<DownwardAPIProjection>? = null,
    val configMap: Val<ConfigMapProjection>? = null,
    val serviceAccountToken: Val<ServiceAccountTokenProjection>? = null,
    val clusterTrustBundle: Val<ClusterTrustBundleProjection>? = null,
    val podCertificate: Val<PodCertificateProjection>? = null,
) : Val<VolumeProjection>, Published {
    override fun publish(): Any? = fields("secret" to secret, "downwardAPI" to downwardAPI, "configMap" to configMap, "serviceAccountToken" to serviceAccountToken, "clusterTrustBundle" to clusterTrustBundle, "podCertificate" to podCertificate)
}

/** VolumeProjectionRef reads a VolumeProjection through its fields. */
class VolumeProjectionRef(val ref: Ref<VolumeProjection>) {
    val secret: SecretProjectionRef get() = SecretProjectionRef(ref.child("secret"))
    val downwardAPI: DownwardAPIProjectionRef get() = DownwardAPIProjectionRef(ref.child("downwardAPI"))
    val configMap: ConfigMapProjectionRef get() = ConfigMapProjectionRef(ref.child("configMap"))
    val serviceAccountToken: ServiceAccountTokenProjectionRef get() = ServiceAccountTokenProjectionRef(ref.child("serviceAccountToken"))
    val clusterTrustBundle: ClusterTrustBundleProjectionRef get() = ClusterTrustBundleProjectionRef(ref.child("clusterTrustBundle"))
    val podCertificate: PodCertificateProjectionRef get() = PodCertificateProjectionRef(ref.child("podCertificate"))
}

/** VolumeResourceRequirements is the Kubernetes API type, every field taking a Val. */
class VolumeResourceRequirements(
    val limits: Val<Map<String, Val<String>>>? = null,
    val requests: Val<Map<String, Val<String>>>? = null,
) : Val<VolumeResourceRequirements>, Published {
    override fun publish(): Any? = fields("limits" to limits, "requests" to requests)
}

/** VolumeResourceRequirementsRef reads a VolumeResourceRequirements through its fields. */
class VolumeResourceRequirementsRef(val ref: Ref<VolumeResourceRequirements>) {
    val limits: Ref<Map<String, Val<String>>> get() = ref.child("limits")
    val requests: Ref<Map<String, Val<String>>> get() = ref.child("requests")
}

/** VolumeSource is the Kubernetes API type, every field taking a Val. */
class VolumeSource(
    val hostPath: Val<HostPathVolumeSource>? = null,
    val emptyDir: Val<EmptyDirVolumeSource>? = null,
    val gcePersistentDisk: Val<GCEPersistentDiskVolumeSource>? = null,
    val awsElasticBlockStore: Val<AWSElasticBlockStoreVolumeSource>? = null,
    val gitRepo: Val<GitRepoVolumeSource>? = null,
    val secret: Val<SecretVolumeSource>? = null,
    val nfs: Val<NFSVolumeSource>? = null,
    val iscsi: Val<ISCSIVolumeSource>? = null,
    val glusterfs: Val<GlusterfsVolumeSource>? = null,
    val persistentVolumeClaim: Val<PersistentVolumeClaimVolumeSource>? = null,
    val rbd: Val<RBDVolumeSource>? = null,
    val flexVolume: Val<FlexVolumeSource>? = null,
    val cinder: Val<CinderVolumeSource>? = null,
    val cephfs: Val<CephFSVolumeSource>? = null,
    val flocker: Val<FlockerVolumeSource>? = null,
    val downwardAPI: Val<DownwardAPIVolumeSource>? = null,
    val fc: Val<FCVolumeSource>? = null,
    val azureFile: Val<AzureFileVolumeSource>? = null,
    val configMap: Val<ConfigMapVolumeSource>? = null,
    val vsphereVolume: Val<VsphereVirtualDiskVolumeSource>? = null,
    val quobyte: Val<QuobyteVolumeSource>? = null,
    val azureDisk: Val<AzureDiskVolumeSource>? = null,
    val photonPersistentDisk: Val<PhotonPersistentDiskVolumeSource>? = null,
    val projected: Val<ProjectedVolumeSource>? = null,
    val portworxVolume: Val<PortworxVolumeSource>? = null,
    val scaleIO: Val<ScaleIOVolumeSource>? = null,
    val storageos: Val<StorageOSVolumeSource>? = null,
    val csi: Val<CSIVolumeSource>? = null,
    val ephemeral: Val<EphemeralVolumeSource>? = null,
    val image: Val<ImageVolumeSource>? = null,
) : Val<VolumeSource>, Published {
    override fun publish(): Any? = fields("hostPath" to hostPath, "emptyDir" to emptyDir, "gcePersistentDisk" to gcePersistentDisk, "awsElasticBlockStore" to awsElasticBlockStore, "gitRepo" to gitRepo, "secret" to secret, "nfs" to nfs, "iscsi" to iscsi, "glusterfs" to glusterfs, "persistentVolumeClaim" to persistentVolumeClaim, "rbd" to rbd, "flexVolume" to flexVolume, "cinder" to cinder, "cephfs" to cephfs, "flocker" to flocker, "downwardAPI" to downwardAPI, "fc" to fc, "azureFile" to azureFile, "configMap" to configMap, "vsphereVolume" to vsphereVolume, "quobyte" to quobyte, "azureDisk" to azureDisk, "photonPersistentDisk" to photonPersistentDisk, "projected" to projected, "portworxVolume" to portworxVolume, "scaleIO" to scaleIO, "storageos" to storageos, "csi" to csi, "ephemeral" to ephemeral, "image" to image)
}

/** VolumeSourceRef reads a VolumeSource through its fields. */
class VolumeSourceRef(val ref: Ref<VolumeSource>) {
    val hostPath: HostPathVolumeSourceRef get() = HostPathVolumeSourceRef(ref.child("hostPath"))
    val emptyDir: EmptyDirVolumeSourceRef get() = EmptyDirVolumeSourceRef(ref.child("emptyDir"))
    val gcePersistentDisk: GCEPersistentDiskVolumeSourceRef get() = GCEPersistentDiskVolumeSourceRef(ref.child("gcePersistentDisk"))
    val awsElasticBlockStore: AWSElasticBlockStoreVolumeSourceRef get() = AWSElasticBlockStoreVolumeSourceRef(ref.child("awsElasticBlockStore"))
    val gitRepo: GitRepoVolumeSourceRef get() = GitRepoVolumeSourceRef(ref.child("gitRepo"))
    val secret: SecretVolumeSourceRef get() = SecretVolumeSourceRef(ref.child("secret"))
    val nfs: NFSVolumeSourceRef get() = NFSVolumeSourceRef(ref.child("nfs"))
    val iscsi: ISCSIVolumeSourceRef get() = ISCSIVolumeSourceRef(ref.child("iscsi"))
    val glusterfs: GlusterfsVolumeSourceRef get() = GlusterfsVolumeSourceRef(ref.child("glusterfs"))
    val persistentVolumeClaim: PersistentVolumeClaimVolumeSourceRef get() = PersistentVolumeClaimVolumeSourceRef(ref.child("persistentVolumeClaim"))
    val rbd: RBDVolumeSourceRef get() = RBDVolumeSourceRef(ref.child("rbd"))
    val flexVolume: FlexVolumeSourceRef get() = FlexVolumeSourceRef(ref.child("flexVolume"))
    val cinder: CinderVolumeSourceRef get() = CinderVolumeSourceRef(ref.child("cinder"))
    val cephfs: CephFSVolumeSourceRef get() = CephFSVolumeSourceRef(ref.child("cephfs"))
    val flocker: FlockerVolumeSourceRef get() = FlockerVolumeSourceRef(ref.child("flocker"))
    val downwardAPI: DownwardAPIVolumeSourceRef get() = DownwardAPIVolumeSourceRef(ref.child("downwardAPI"))
    val fc: FCVolumeSourceRef get() = FCVolumeSourceRef(ref.child("fc"))
    val azureFile: AzureFileVolumeSourceRef get() = AzureFileVolumeSourceRef(ref.child("azureFile"))
    val configMap: ConfigMapVolumeSourceRef get() = ConfigMapVolumeSourceRef(ref.child("configMap"))
    val vsphereVolume: VsphereVirtualDiskVolumeSourceRef get() = VsphereVirtualDiskVolumeSourceRef(ref.child("vsphereVolume"))
    val quobyte: QuobyteVolumeSourceRef get() = QuobyteVolumeSourceRef(ref.child("quobyte"))
    val azureDisk: AzureDiskVolumeSourceRef get() = AzureDiskVolumeSourceRef(ref.child("azureDisk"))
    val photonPersistentDisk: PhotonPersistentDiskVolumeSourceRef get() = PhotonPersistentDiskVolumeSourceRef(ref.child("photonPersistentDisk"))
    val projected: ProjectedVolumeSourceRef get() = ProjectedVolumeSourceRef(ref.child("projected"))
    val portworxVolume: PortworxVolumeSourceRef get() = PortworxVolumeSourceRef(ref.child("portworxVolume"))
    val scaleIO: ScaleIOVolumeSourceRef get() = ScaleIOVolumeSourceRef(ref.child("scaleIO"))
    val storageos: StorageOSVolumeSourceRef get() = StorageOSVolumeSourceRef(ref.child("storageos"))
    val csi: CSIVolumeSourceRef get() = CSIVolumeSourceRef(ref.child("csi"))
    val ephemeral: EphemeralVolumeSourceRef get() = EphemeralVolumeSourceRef(ref.child("ephemeral"))
    val image: ImageVolumeSourceRef get() = ImageVolumeSourceRef(ref.child("image"))
}

/** VolumeStatus is the Kubernetes API type, every field taking a Val. */
class VolumeStatus(
    val image: Val<ImageVolumeStatus>? = null,
) : Val<VolumeStatus>, Published {
    override fun publish(): Any? = fields("image" to image)
}

/** VolumeStatusRef reads a VolumeStatus through its fields. */
class VolumeStatusRef(val ref: Ref<VolumeStatus>) {
    val image: ImageVolumeStatusRef get() = ImageVolumeStatusRef(ref.child("image"))
}

/** VsphereVirtualDiskVolumeSource is the Kubernetes API type, every field taking a Val. */
class VsphereVirtualDiskVolumeSource(
    val volumePath: Val<String>? = null,
    val fsType: Val<String>? = null,
    val storagePolicyName: Val<String>? = null,
    val storagePolicyID: Val<String>? = null,
) : Val<VsphereVirtualDiskVolumeSource>, Published {
    override fun publish(): Any? = fields("volumePath" to volumePath, "fsType" to fsType, "storagePolicyName" to storagePolicyName, "storagePolicyID" to storagePolicyID)
}

/** VsphereVirtualDiskVolumeSourceRef reads a VsphereVirtualDiskVolumeSource through its fields. */
class VsphereVirtualDiskVolumeSourceRef(val ref: Ref<VsphereVirtualDiskVolumeSource>) {
    val volumePath: Ref<String> get() = ref.child("volumePath")
    val fsType: Ref<String> get() = ref.child("fsType")
    val storagePolicyName: Ref<String> get() = ref.child("storagePolicyName")
    val storagePolicyID: Ref<String> get() = ref.child("storagePolicyID")
}

/** WeightedPodAffinityTerm is the Kubernetes API type, every field taking a Val. */
class WeightedPodAffinityTerm(
    val weight: Val<Long>? = null,
    val podAffinityTerm: Val<PodAffinityTerm>? = null,
) : Val<WeightedPodAffinityTerm>, Published {
    override fun publish(): Any? = fields("weight" to weight, "podAffinityTerm" to podAffinityTerm)
}

/** WeightedPodAffinityTermRef reads a WeightedPodAffinityTerm through its fields. */
class WeightedPodAffinityTermRef(val ref: Ref<WeightedPodAffinityTerm>) {
    val weight: Ref<Long> get() = ref.child("weight")
    val podAffinityTerm: PodAffinityTermRef get() = PodAffinityTermRef(ref.child("podAffinityTerm"))
}

/** WindowsSecurityContextOptions is the Kubernetes API type, every field taking a Val. */
class WindowsSecurityContextOptions(
    val gmsaCredentialSpecName: Val<String>? = null,
    val gmsaCredentialSpec: Val<String>? = null,
    val runAsUserName: Val<String>? = null,
    val hostProcess: Val<Boolean>? = null,
) : Val<WindowsSecurityContextOptions>, Published {
    override fun publish(): Any? = fields("gmsaCredentialSpecName" to gmsaCredentialSpecName, "gmsaCredentialSpec" to gmsaCredentialSpec, "runAsUserName" to runAsUserName, "hostProcess" to hostProcess)
}

/** WindowsSecurityContextOptionsRef reads a WindowsSecurityContextOptions through its fields. */
class WindowsSecurityContextOptionsRef(val ref: Ref<WindowsSecurityContextOptions>) {
    val gmsaCredentialSpecName: Ref<String> get() = ref.child("gmsaCredentialSpecName")
    val gmsaCredentialSpec: Ref<String> get() = ref.child("gmsaCredentialSpec")
    val runAsUserName: Ref<String> get() = ref.child("runAsUserName")
    val hostProcess: Ref<Boolean> get() = ref.child("hostProcess")
}

/** WorkloadPodGroupAllDisruptionMode is the Kubernetes API type, every field taking a Val. */
class WorkloadPodGroupAllDisruptionMode : Val<WorkloadPodGroupAllDisruptionMode>, Published {
    override fun publish(): Any? = fields()
}

/** WorkloadPodGroupAllDisruptionModeRef reads a WorkloadPodGroupAllDisruptionMode through its fields. */
class WorkloadPodGroupAllDisruptionModeRef(val ref: Ref<WorkloadPodGroupAllDisruptionMode>)

/** WorkloadPodGroupBasicSchedulingPolicy is the Kubernetes API type, every field taking a Val. */
class WorkloadPodGroupBasicSchedulingPolicy : Val<WorkloadPodGroupBasicSchedulingPolicy>, Published {
    override fun publish(): Any? = fields()
}

/** WorkloadPodGroupBasicSchedulingPolicyRef reads a WorkloadPodGroupBasicSchedulingPolicy through its fields. */
class WorkloadPodGroupBasicSchedulingPolicyRef(val ref: Ref<WorkloadPodGroupBasicSchedulingPolicy>)

/** WorkloadPodGroupDisruptionMode is the Kubernetes API type, every field taking a Val. */
class WorkloadPodGroupDisruptionMode(
    val single: Val<WorkloadPodGroupSingleDisruptionMode>? = null,
    val all: Val<WorkloadPodGroupAllDisruptionMode>? = null,
) : Val<WorkloadPodGroupDisruptionMode>, Published {
    override fun publish(): Any? = fields("single" to single, "all" to all)
}

/** WorkloadPodGroupDisruptionModeRef reads a WorkloadPodGroupDisruptionMode through its fields. */
class WorkloadPodGroupDisruptionModeRef(val ref: Ref<WorkloadPodGroupDisruptionMode>) {
    val single: WorkloadPodGroupSingleDisruptionModeRef get() = WorkloadPodGroupSingleDisruptionModeRef(ref.child("single"))
    val all: WorkloadPodGroupAllDisruptionModeRef get() = WorkloadPodGroupAllDisruptionModeRef(ref.child("all"))
}

/** WorkloadPodGroupGangSchedulingPolicy is the Kubernetes API type, every field taking a Val. */
class WorkloadPodGroupGangSchedulingPolicy(
    val minCount: Val<Long>? = null,
) : Val<WorkloadPodGroupGangSchedulingPolicy>, Published {
    override fun publish(): Any? = fields("minCount" to minCount)
}

/** WorkloadPodGroupGangSchedulingPolicyRef reads a WorkloadPodGroupGangSchedulingPolicy through its fields. */
class WorkloadPodGroupGangSchedulingPolicyRef(val ref: Ref<WorkloadPodGroupGangSchedulingPolicy>) {
    val minCount: Ref<Long> get() = ref.child("minCount")
}

/** WorkloadPodGroupResourceClaim is the Kubernetes API type, every field taking a Val. */
class WorkloadPodGroupResourceClaim(
    val name: Val<String>? = null,
    val resourceClaimName: Val<String>? = null,
    val resourceClaimTemplateName: Val<String>? = null,
) : Val<WorkloadPodGroupResourceClaim>, Published {
    override fun publish(): Any? = fields("name" to name, "resourceClaimName" to resourceClaimName, "resourceClaimTemplateName" to resourceClaimTemplateName)
}

/** WorkloadPodGroupResourceClaimRef reads a WorkloadPodGroupResourceClaim through its fields. */
class WorkloadPodGroupResourceClaimRef(val ref: Ref<WorkloadPodGroupResourceClaim>) {
    val name: Ref<String> get() = ref.child("name")
    val resourceClaimName: Ref<String> get() = ref.child("resourceClaimName")
    val resourceClaimTemplateName: Ref<String> get() = ref.child("resourceClaimTemplateName")
}

/** WorkloadPodGroupSchedulingConstraints is the Kubernetes API type, every field taking a Val. */
class WorkloadPodGroupSchedulingConstraints(
    val topology: Val<List<Val<TopologyConstraint>>>? = null,
) : Val<WorkloadPodGroupSchedulingConstraints>, Published {
    override fun publish(): Any? = fields("topology" to topology)
}

/** WorkloadPodGroupSchedulingConstraintsRef reads a WorkloadPodGroupSchedulingConstraints through its fields. */
class WorkloadPodGroupSchedulingConstraintsRef(val ref: Ref<WorkloadPodGroupSchedulingConstraints>) {
    val topology: Ref<List<Val<TopologyConstraint>>> get() = ref.child("topology")
}

/** WorkloadPodGroupSchedulingPolicy is the Kubernetes API type, every field taking a Val. */
class WorkloadPodGroupSchedulingPolicy(
    val basic: Val<WorkloadPodGroupBasicSchedulingPolicy>? = null,
    val gang: Val<WorkloadPodGroupGangSchedulingPolicy>? = null,
) : Val<WorkloadPodGroupSchedulingPolicy>, Published {
    override fun publish(): Any? = fields("basic" to basic, "gang" to gang)
}

/** WorkloadPodGroupSchedulingPolicyRef reads a WorkloadPodGroupSchedulingPolicy through its fields. */
class WorkloadPodGroupSchedulingPolicyRef(val ref: Ref<WorkloadPodGroupSchedulingPolicy>) {
    val basic: WorkloadPodGroupBasicSchedulingPolicyRef get() = WorkloadPodGroupBasicSchedulingPolicyRef(ref.child("basic"))
    val gang: WorkloadPodGroupGangSchedulingPolicyRef get() = WorkloadPodGroupGangSchedulingPolicyRef(ref.child("gang"))
}

/** WorkloadPodGroupSingleDisruptionMode is the Kubernetes API type, every field taking a Val. */
class WorkloadPodGroupSingleDisruptionMode : Val<WorkloadPodGroupSingleDisruptionMode>, Published {
    override fun publish(): Any? = fields()
}

/** WorkloadPodGroupSingleDisruptionModeRef reads a WorkloadPodGroupSingleDisruptionMode through its fields. */
class WorkloadPodGroupSingleDisruptionModeRef(val ref: Ref<WorkloadPodGroupSingleDisruptionMode>)
