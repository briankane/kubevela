// Code generated from the vela/definition schema and the context registry; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.schema

import io.kubevela.definitions.*

/** AppIdentity is generated. */
class AppIdentity(
    /** The Application's name */
    val appName: Val<String>? = null,
    /** The namespace being rendered for: the Application's, or the one a topology policy places the component in */
    val namespace: Val<String>? = null,
    /** The Application's own namespace, wherever the component is placed */
    val appNamespace: Val<String>? = null,
    /** Name of the current ApplicationRevision; empty before the first exists */
    val appRevision: Val<String>? = null,
    /** Revision ordinal; 0 before the first revision exists */
    val appRevisionNum: Val<Long>? = null,
    /** Labels on the Application, read by key */
    val appLabels: Val<Map<String, Val<String>>>? = null,
    /** Annotations on the Application, read by key */
    val appAnnotations: Val<Map<String, Val<String>>>? = null,
) : Val<AppIdentity>, Published {
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations)
}

/** AppIdentityRef reads a AppIdentity through its fields. */
class AppIdentityRef(val ref: Ref<AppIdentity>) {
    val appName: Ref<String> get() = ref.child("appName")
    val namespace: Ref<String> get() = ref.child("namespace")
    val appNamespace: Ref<String> get() = ref.child("appNamespace")
    val appRevision: Ref<String> get() = ref.child("appRevision")
    val appRevisionNum: Ref<Long> get() = ref.child("appRevisionNum")
    val appLabels: Ref<Map<String, Val<String>>> get() = ref.child("appLabels")
    val appAnnotations: Ref<Map<String, Val<String>>> get() = ref.child("appAnnotations")
}

/** ClusterIdentity is generated. */
class ClusterIdentity(
    /** The cluster being rendered for */
    val cluster: Val<String>? = null,
) : Val<ClusterIdentity>, Published {
    override fun publish(): Any? = fields("cluster" to cluster)
}

/** ClusterIdentityRef reads a ClusterIdentity through its fields. */
class ClusterIdentityRef(val ref: Ref<ClusterIdentity>) {
    val cluster: Ref<String> get() = ref.child("cluster")
}

/** ComponentContextClusterVersion is generated. */
class ComponentContextClusterVersion(
    val major: Val<String>? = null,
    val minor: Val<Long>? = null,
    val gitVersion: Val<String>? = null,
    val platform: Val<String>? = null,
) : Val<ComponentContextClusterVersion>, Published {
    override fun publish(): Any? = fields("major" to major, "minor" to minor, "gitVersion" to gitVersion, "platform" to platform)
}

/** ComponentContextClusterVersionRef reads a ComponentContextClusterVersion through its fields. */
class ComponentContextClusterVersionRef(val ref: Ref<ComponentContextClusterVersion>) {
    val major: Ref<String> get() = ref.child("major")
    val minor: Ref<Long> get() = ref.child("minor")
    val gitVersion: Ref<String> get() = ref.child("gitVersion")
    val platform: Ref<String> get() = ref.child("platform")
}

/** ComponentContext is generated. */
class ComponentContext(
    /** The Application's name */
    val appName: Val<String>? = null,
    /** The namespace being rendered for: the Application's, or the one a topology policy places the component in */
    val namespace: Val<String>? = null,
    /** The Application's own namespace, wherever the component is placed */
    val appNamespace: Val<String>? = null,
    /** Name of the current ApplicationRevision; empty before the first exists */
    val appRevision: Val<String>? = null,
    /** Revision ordinal; 0 before the first revision exists */
    val appRevisionNum: Val<Long>? = null,
    /** Labels on the Application, read by key */
    val appLabels: Val<Map<String, Val<String>>>? = null,
    /** Annotations on the Application, read by key */
    val appAnnotations: Val<Map<String, Val<String>>>? = null,
    /** Version of the target cluster. A struct, so never a cache-key segment */
    val clusterVersion: Val<ComponentContextClusterVersion>? = null,
    /** The publish version, when set */
    val publishVersion: Val<String>? = null,
    /** The workflow being executed, when set */
    val workflowName: Val<String>? = null,
    /** The cluster being rendered for */
    val cluster: Val<String>? = null,
    /** The component being rendered */
    val componentName: Val<String>? = null,
    /** The component's definition type */
    val componentType: Val<String>? = null,
    /** Name of the component revision */
    val revision: Val<String>? = null,
    /** Replica key, set by the replication policy */
    val replicaKey: Val<String>? = null,
    /** Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default */
    val custom: Val<Any?>? = null,
    /** The component being rendered */
    val name: Val<String>? = null,
) : Val<ComponentContext>, Published {
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations, "clusterVersion" to clusterVersion, "publishVersion" to publishVersion, "workflowName" to workflowName, "cluster" to cluster, "componentName" to componentName, "componentType" to componentType, "revision" to revision, "replicaKey" to replicaKey, "custom" to custom, "name" to name)
}

/** ComponentContextRef reads a ComponentContext through its fields. */
class ComponentContextRef(val ref: Ref<ComponentContext>) {
    val appName: Ref<String> get() = ref.child("appName")
    val namespace: Ref<String> get() = ref.child("namespace")
    val appNamespace: Ref<String> get() = ref.child("appNamespace")
    val appRevision: Ref<String> get() = ref.child("appRevision")
    val appRevisionNum: Ref<Long> get() = ref.child("appRevisionNum")
    val appLabels: Ref<Map<String, Val<String>>> get() = ref.child("appLabels")
    val appAnnotations: Ref<Map<String, Val<String>>> get() = ref.child("appAnnotations")
    val clusterVersion: ComponentContextClusterVersionRef get() = ComponentContextClusterVersionRef(ref.child("clusterVersion"))
    val publishVersion: Ref<String> get() = ref.child("publishVersion")
    val workflowName: Ref<String> get() = ref.child("workflowName")
    val cluster: Ref<String> get() = ref.child("cluster")
    val componentName: Ref<String> get() = ref.child("componentName")
    val componentType: Ref<String> get() = ref.child("componentType")
    val revision: Ref<String> get() = ref.child("revision")
    val replicaKey: Ref<String> get() = ref.child("replicaKey")
    val custom: Ref<Any?> get() = ref.child("custom")
    val name: Ref<String> get() = ref.child("name")
}

/** ComponentIdentity is generated. */
class ComponentIdentity(
    /** The component being rendered */
    val componentName: Val<String>? = null,
    /** The component's definition type */
    val componentType: Val<String>? = null,
    /** Name of the component revision */
    val revision: Val<String>? = null,
    /** Replica key, set by the replication policy */
    val replicaKey: Val<String>? = null,
) : Val<ComponentIdentity>, Published {
    override fun publish(): Any? = fields("componentName" to componentName, "componentType" to componentType, "revision" to revision, "replicaKey" to replicaKey)
}

/** ComponentIdentityRef reads a ComponentIdentity through its fields. */
class ComponentIdentityRef(val ref: Ref<ComponentIdentity>) {
    val componentName: Ref<String> get() = ref.child("componentName")
    val componentType: Ref<String> get() = ref.child("componentType")
    val revision: Ref<String> get() = ref.child("revision")
    val replicaKey: Ref<String> get() = ref.child("replicaKey")
}

/** DeliveryIdentityClusterVersion is generated. */
class DeliveryIdentityClusterVersion(
    val major: Val<String>? = null,
    val minor: Val<Long>? = null,
    val gitVersion: Val<String>? = null,
    val platform: Val<String>? = null,
) : Val<DeliveryIdentityClusterVersion>, Published {
    override fun publish(): Any? = fields("major" to major, "minor" to minor, "gitVersion" to gitVersion, "platform" to platform)
}

/** DeliveryIdentityClusterVersionRef reads a DeliveryIdentityClusterVersion through its fields. */
class DeliveryIdentityClusterVersionRef(val ref: Ref<DeliveryIdentityClusterVersion>) {
    val major: Ref<String> get() = ref.child("major")
    val minor: Ref<Long> get() = ref.child("minor")
    val gitVersion: Ref<String> get() = ref.child("gitVersion")
    val platform: Ref<String> get() = ref.child("platform")
}

/** DeliveryIdentity is generated. */
class DeliveryIdentity(
    /** Version of the target cluster. A struct, so never a cache-key segment */
    val clusterVersion: Val<DeliveryIdentityClusterVersion>? = null,
    /** The publish version, when set */
    val publishVersion: Val<String>? = null,
    /** The workflow being executed, when set */
    val workflowName: Val<String>? = null,
) : Val<DeliveryIdentity>, Published {
    override fun publish(): Any? = fields("clusterVersion" to clusterVersion, "publishVersion" to publishVersion, "workflowName" to workflowName)
}

/** DeliveryIdentityRef reads a DeliveryIdentity through its fields. */
class DeliveryIdentityRef(val ref: Ref<DeliveryIdentity>) {
    val clusterVersion: DeliveryIdentityClusterVersionRef get() = DeliveryIdentityClusterVersionRef(ref.child("clusterVersion"))
    val publishVersion: Ref<String> get() = ref.child("publishVersion")
    val workflowName: Ref<String> get() = ref.child("workflowName")
}

/** HTTPGet is generated. */
class HTTPGet(
    /** Path to request */
    val path: Val<String>? = null,
    /** Port to request on */
    val port: Val<Long>? = null,
    /** Host to connect to; the pod IP when unset */
    val host: Val<String>? = null,
    /** Scheme to connect with */
    val scheme: Val<String>? = null,
) : Val<HTTPGet>, Published {
    override fun publish(): Any? = fields("path" to path, "port" to port, "host" to host, "scheme" to scheme)
}

/** HTTPGetRef reads a HTTPGet through its fields. */
class HTTPGetRef(val ref: Ref<HTTPGet>) {
    val path: Ref<String> get() = ref.child("path")
    val port: Ref<Long> get() = ref.child("port")
    val host: Ref<String> get() = ref.child("host")
    val scheme: Ref<String> get() = ref.child("scheme")
}

/** PolicyIdentity is generated. */
class PolicyIdentity(
    /** The policy's name, from its spec.policies[] entry */
    val policyName: Val<String>? = null,
    /** The policy's type */
    val policyType: Val<String>? = null,
) : Val<PolicyIdentity>, Published {
    override fun publish(): Any? = fields("policyName" to policyName, "policyType" to policyType)
}

/** PolicyIdentityRef reads a PolicyIdentity through its fields. */
class PolicyIdentityRef(val ref: Ref<PolicyIdentity>) {
    val policyName: Ref<String> get() = ref.child("policyName")
    val policyType: Ref<String> get() = ref.child("policyType")
}

/** PolicyRenderedContextClusterVersion is generated. */
class PolicyRenderedContextClusterVersion(
    val major: Val<String>? = null,
    val minor: Val<Long>? = null,
    val gitVersion: Val<String>? = null,
    val platform: Val<String>? = null,
) : Val<PolicyRenderedContextClusterVersion>, Published {
    override fun publish(): Any? = fields("major" to major, "minor" to minor, "gitVersion" to gitVersion, "platform" to platform)
}

/** PolicyRenderedContextClusterVersionRef reads a PolicyRenderedContextClusterVersion through its fields. */
class PolicyRenderedContextClusterVersionRef(val ref: Ref<PolicyRenderedContextClusterVersion>) {
    val major: Ref<String> get() = ref.child("major")
    val minor: Ref<Long> get() = ref.child("minor")
    val gitVersion: Ref<String> get() = ref.child("gitVersion")
    val platform: Ref<String> get() = ref.child("platform")
}

/** PolicyRenderedContext is generated. */
class PolicyRenderedContext(
    /** The Application's name */
    val appName: Val<String>? = null,
    /** The namespace being rendered for: the Application's, or the one a topology policy places the component in */
    val namespace: Val<String>? = null,
    /** The Application's own namespace, wherever the component is placed */
    val appNamespace: Val<String>? = null,
    /** Name of the current ApplicationRevision; empty before the first exists */
    val appRevision: Val<String>? = null,
    /** Revision ordinal; 0 before the first revision exists */
    val appRevisionNum: Val<Long>? = null,
    /** Labels on the Application, read by key */
    val appLabels: Val<Map<String, Val<String>>>? = null,
    /** Annotations on the Application, read by key */
    val appAnnotations: Val<Map<String, Val<String>>>? = null,
    /** Version of the target cluster. A struct, so never a cache-key segment */
    val clusterVersion: Val<PolicyRenderedContextClusterVersion>? = null,
    /** The publish version, when set */
    val publishVersion: Val<String>? = null,
    /** The workflow being executed, when set */
    val workflowName: Val<String>? = null,
    /** The cluster being rendered for */
    val cluster: Val<String>? = null,
    /** Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default */
    val custom: Val<Any?>? = null,
    /** The policy's name, from its spec.policies[] entry */
    val policyName: Val<String>? = null,
    /** The policy's type */
    val policyType: Val<String>? = null,
    /** The policy being rendered */
    val name: Val<String>? = null,
) : Val<PolicyRenderedContext>, Published {
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations, "clusterVersion" to clusterVersion, "publishVersion" to publishVersion, "workflowName" to workflowName, "cluster" to cluster, "custom" to custom, "policyName" to policyName, "policyType" to policyType, "name" to name)
}

/** PolicyRenderedContextRef reads a PolicyRenderedContext through its fields. */
class PolicyRenderedContextRef(val ref: Ref<PolicyRenderedContext>) {
    val appName: Ref<String> get() = ref.child("appName")
    val namespace: Ref<String> get() = ref.child("namespace")
    val appNamespace: Ref<String> get() = ref.child("appNamespace")
    val appRevision: Ref<String> get() = ref.child("appRevision")
    val appRevisionNum: Ref<Long> get() = ref.child("appRevisionNum")
    val appLabels: Ref<Map<String, Val<String>>> get() = ref.child("appLabels")
    val appAnnotations: Ref<Map<String, Val<String>>> get() = ref.child("appAnnotations")
    val clusterVersion: PolicyRenderedContextClusterVersionRef get() = PolicyRenderedContextClusterVersionRef(ref.child("clusterVersion"))
    val publishVersion: Ref<String> get() = ref.child("publishVersion")
    val workflowName: Ref<String> get() = ref.child("workflowName")
    val cluster: Ref<String> get() = ref.child("cluster")
    val custom: Ref<Any?> get() = ref.child("custom")
    val policyName: Ref<String> get() = ref.child("policyName")
    val policyType: Ref<String> get() = ref.child("policyType")
    val name: Ref<String> get() = ref.child("name")
}

/** PolicyRevisionIdentity is generated. */
class PolicyRevisionIdentity(
    val policyRevisionName: Val<String>? = null,
    val policyRevisionHash: Val<String>? = null,
    val policyRevision: Val<Long>? = null,
) : Val<PolicyRevisionIdentity>, Published {
    override fun publish(): Any? = fields("policyRevisionName" to policyRevisionName, "policyRevisionHash" to policyRevisionHash, "policyRevision" to policyRevision)
}

/** PolicyRevisionIdentityRef reads a PolicyRevisionIdentity through its fields. */
class PolicyRevisionIdentityRef(val ref: Ref<PolicyRevisionIdentity>) {
    val policyRevisionName: Ref<String> get() = ref.child("policyRevisionName")
    val policyRevisionHash: Ref<String> get() = ref.child("policyRevisionHash")
    val policyRevision: Ref<Long> get() = ref.child("policyRevision")
}

/** PublishedContext is generated. */
class PublishedContext(
    /** Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default */
    val custom: Val<Any?>? = null,
) : Val<PublishedContext>, Published {
    override fun publish(): Any? = fields("custom" to custom)
}

/** PublishedContextRef reads a PublishedContext through its fields. */
class PublishedContextRef(val ref: Ref<PublishedContext>) {
    val custom: Ref<Any?> get() = ref.child("custom")
}

/** StatusKstatusExclude is generated. */
class StatusKstatusExclude(
    val output: Val<String>? = null,
    val group: Val<String>? = null,
    val kind: Val<String>? = null,
    val name: Val<String>? = null,
) : Val<StatusKstatusExclude>, Published {
    override fun publish(): Any? = fields("output" to output, "group" to group, "kind" to kind, "name" to name)
}

/** StatusKstatusExcludeRef reads a StatusKstatusExclude through its fields. */
class StatusKstatusExcludeRef(val ref: Ref<StatusKstatusExclude>) {
    val output: Ref<String> get() = ref.child("output")
    val group: Ref<String> get() = ref.child("group")
    val kind: Ref<String> get() = ref.child("kind")
    val name: Ref<String> get() = ref.child("name")
}

/** StatusKstatus is generated. */
class StatusKstatus(
    val enabled: Val<Boolean>? = null,
    val strict: Val<Boolean>? = null,
    val exclude: Val<List<Val<StatusKstatusExclude>>>? = null,
) : Val<StatusKstatus>, Published {
    override fun publish(): Any? = fields("enabled" to enabled, "strict" to strict, "exclude" to exclude)
}

/** StatusKstatusRef reads a StatusKstatus through its fields. */
class StatusKstatusRef(val ref: Ref<StatusKstatus>) {
    val enabled: Ref<Boolean> get() = ref.child("enabled")
    val strict: Ref<Boolean> get() = ref.child("strict")
    val exclude: Ref<List<Val<StatusKstatusExclude>>> get() = ref.child("exclude")
}

/** Status is generated. */
class Status(
    val healthy: Val<Boolean>? = null,
    val message: Val<String>? = null,
    val details: Val<Map<String, Val<Any?>>>? = null,
    /** kstatus, when enabled, also judges the outputs with kstatus, the readiness rules kubectl and Flux use. */
    val kstatus: Val<StatusKstatus>? = null,
) : Val<Status>, Published {
    override fun publish(): Any? = fields("healthy" to healthy, "message" to message, "details" to details, "kstatus" to kstatus)
}

/** StatusRef reads a Status through its fields. */
class StatusRef(val ref: Ref<Status>) {
    val healthy: Ref<Boolean> get() = ref.child("healthy")
    val message: Ref<String> get() = ref.child("message")
    val details: Ref<Map<String, Val<Any?>>> get() = ref.child("details")
    val kstatus: StatusKstatusRef get() = StatusKstatusRef(ref.child("kstatus"))
}

/** StepIdentity is generated. */
class StepIdentity(
    /** The step being rendered */
    val stepName: Val<String>? = null,
    /** The step's definition type */
    val stepType: Val<String>? = null,
) : Val<StepIdentity>, Published {
    override fun publish(): Any? = fields("stepName" to stepName, "stepType" to stepType)
}

/** StepIdentityRef reads a StepIdentity through its fields. */
class StepIdentityRef(val ref: Ref<StepIdentity>) {
    val stepName: Ref<String> get() = ref.child("stepName")
    val stepType: Ref<String> get() = ref.child("stepType")
}

/** StepRun is generated. */
class StepRun(
    /** The step being run */
    val stepName: Val<String>? = null,
    /** The step's ID in the workflow status */
    val stepSessionID: Val<String>? = null,
) : Val<StepRun>, Published {
    override fun publish(): Any? = fields("stepName" to stepName, "stepSessionID" to stepSessionID)
}

/** StepRunRef reads a StepRun through its fields. */
class StepRunRef(val ref: Ref<StepRun>) {
    val stepName: Ref<String> get() = ref.child("stepName")
    val stepSessionID: Ref<String> get() = ref.child("stepSessionID")
}

/** TraitContextClusterVersion is generated. */
class TraitContextClusterVersion(
    val major: Val<String>? = null,
    val minor: Val<Long>? = null,
    val gitVersion: Val<String>? = null,
    val platform: Val<String>? = null,
) : Val<TraitContextClusterVersion>, Published {
    override fun publish(): Any? = fields("major" to major, "minor" to minor, "gitVersion" to gitVersion, "platform" to platform)
}

/** TraitContextClusterVersionRef reads a TraitContextClusterVersion through its fields. */
class TraitContextClusterVersionRef(val ref: Ref<TraitContextClusterVersion>) {
    val major: Ref<String> get() = ref.child("major")
    val minor: Ref<Long> get() = ref.child("minor")
    val gitVersion: Ref<String> get() = ref.child("gitVersion")
    val platform: Ref<String> get() = ref.child("platform")
}

/** TraitContext is generated. */
class TraitContext(
    /** The Application's name */
    val appName: Val<String>? = null,
    /** The namespace being rendered for: the Application's, or the one a topology policy places the component in */
    val namespace: Val<String>? = null,
    /** The Application's own namespace, wherever the component is placed */
    val appNamespace: Val<String>? = null,
    /** Name of the current ApplicationRevision; empty before the first exists */
    val appRevision: Val<String>? = null,
    /** Revision ordinal; 0 before the first revision exists */
    val appRevisionNum: Val<Long>? = null,
    /** Labels on the Application, read by key */
    val appLabels: Val<Map<String, Val<String>>>? = null,
    /** Annotations on the Application, read by key */
    val appAnnotations: Val<Map<String, Val<String>>>? = null,
    /** Version of the target cluster. A struct, so never a cache-key segment */
    val clusterVersion: Val<TraitContextClusterVersion>? = null,
    /** The publish version, when set */
    val publishVersion: Val<String>? = null,
    /** The workflow being executed, when set */
    val workflowName: Val<String>? = null,
    /** The cluster being rendered for */
    val cluster: Val<String>? = null,
    /** The component being rendered */
    val componentName: Val<String>? = null,
    /** The component's definition type */
    val componentType: Val<String>? = null,
    /** Name of the component revision */
    val revision: Val<String>? = null,
    /** Replica key, set by the replication policy */
    val replicaKey: Val<String>? = null,
    /** Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default */
    val custom: Val<Any?>? = null,
    /** The component being rendered */
    val name: Val<String>? = null,
    /** The trait's definition type */
    val traitType: Val<String>? = null,
) : Val<TraitContext>, Published {
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations, "clusterVersion" to clusterVersion, "publishVersion" to publishVersion, "workflowName" to workflowName, "cluster" to cluster, "componentName" to componentName, "componentType" to componentType, "revision" to revision, "replicaKey" to replicaKey, "custom" to custom, "name" to name, "traitType" to traitType)
}

/** TraitContextRef reads a TraitContext through its fields. */
class TraitContextRef(val ref: Ref<TraitContext>) {
    val appName: Ref<String> get() = ref.child("appName")
    val namespace: Ref<String> get() = ref.child("namespace")
    val appNamespace: Ref<String> get() = ref.child("appNamespace")
    val appRevision: Ref<String> get() = ref.child("appRevision")
    val appRevisionNum: Ref<Long> get() = ref.child("appRevisionNum")
    val appLabels: Ref<Map<String, Val<String>>> get() = ref.child("appLabels")
    val appAnnotations: Ref<Map<String, Val<String>>> get() = ref.child("appAnnotations")
    val clusterVersion: TraitContextClusterVersionRef get() = TraitContextClusterVersionRef(ref.child("clusterVersion"))
    val publishVersion: Ref<String> get() = ref.child("publishVersion")
    val workflowName: Ref<String> get() = ref.child("workflowName")
    val cluster: Ref<String> get() = ref.child("cluster")
    val componentName: Ref<String> get() = ref.child("componentName")
    val componentType: Ref<String> get() = ref.child("componentType")
    val revision: Ref<String> get() = ref.child("revision")
    val replicaKey: Ref<String> get() = ref.child("replicaKey")
    val custom: Ref<Any?> get() = ref.child("custom")
    val name: Ref<String> get() = ref.child("name")
    val traitType: Ref<String> get() = ref.child("traitType")
}

/** TraitIdentity is generated. */
class TraitIdentity(
    /** The trait's definition type */
    val traitType: Val<String>? = null,
) : Val<TraitIdentity>, Published {
    override fun publish(): Any? = fields("traitType" to traitType)
}

/** TraitIdentityRef reads a TraitIdentity through its fields. */
class TraitIdentityRef(val ref: Ref<TraitIdentity>) {
    val traitType: Ref<String> get() = ref.child("traitType")
}

/** WorkflowstepTemplateContextClusterVersion is generated. */
class WorkflowstepTemplateContextClusterVersion(
    val major: Val<String>? = null,
    val minor: Val<Long>? = null,
    val gitVersion: Val<String>? = null,
    val platform: Val<String>? = null,
) : Val<WorkflowstepTemplateContextClusterVersion>, Published {
    override fun publish(): Any? = fields("major" to major, "minor" to minor, "gitVersion" to gitVersion, "platform" to platform)
}

/** WorkflowstepTemplateContextClusterVersionRef reads a WorkflowstepTemplateContextClusterVersion through its fields. */
class WorkflowstepTemplateContextClusterVersionRef(val ref: Ref<WorkflowstepTemplateContextClusterVersion>) {
    val major: Ref<String> get() = ref.child("major")
    val minor: Ref<Long> get() = ref.child("minor")
    val gitVersion: Ref<String> get() = ref.child("gitVersion")
    val platform: Ref<String> get() = ref.child("platform")
}

/** WorkflowstepTemplateContextEach is generated. */
class WorkflowstepTemplateContextEach(
    val item: Val<Any?>? = null,
    val index: Val<Long>? = null,
    /** The item's forEach.key, or its index when the loop has none. */
    val key: Val<String>? = null,
) : Val<WorkflowstepTemplateContextEach>, Published {
    override fun publish(): Any? = fields("item" to item, "index" to index, "key" to key)
}

/** WorkflowstepTemplateContextEachRef reads a WorkflowstepTemplateContextEach through its fields. */
class WorkflowstepTemplateContextEachRef(val ref: Ref<WorkflowstepTemplateContextEach>) {
    val item: Ref<Any?> get() = ref.child("item")
    val index: Ref<Long> get() = ref.child("index")
    val key: Ref<String> get() = ref.child("key")
}

/** WorkflowstepTemplateContext is generated. */
class WorkflowstepTemplateContext(
    /** The Application's name */
    val appName: Val<String>? = null,
    /** The namespace being rendered for: the Application's, or the one a topology policy places the component in */
    val namespace: Val<String>? = null,
    /** The Application's own namespace, wherever the component is placed */
    val appNamespace: Val<String>? = null,
    /** Name of the current ApplicationRevision; empty before the first exists */
    val appRevision: Val<String>? = null,
    /** Revision ordinal; 0 before the first revision exists */
    val appRevisionNum: Val<Long>? = null,
    /** Labels on the Application, read by key */
    val appLabels: Val<Map<String, Val<String>>>? = null,
    /** Annotations on the Application, read by key */
    val appAnnotations: Val<Map<String, Val<String>>>? = null,
    /** Version of the target cluster. A struct, so never a cache-key segment */
    val clusterVersion: Val<WorkflowstepTemplateContextClusterVersion>? = null,
    /** The publish version, when set */
    val publishVersion: Val<String>? = null,
    /** The workflow being executed, when set */
    val workflowName: Val<String>? = null,
    /** Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default */
    val custom: Val<Any?>? = null,
    /** The step being run */
    val stepName: Val<String>? = null,
    /** The step's ID in the workflow status */
    val stepSessionID: Val<String>? = null,
    /** The Application; read stepName for the step */
    val name: Val<String>? = null,
    /** The pass of a forEach running the step: the item and its index. Set only inside a forEach */
    val each: Val<WorkflowstepTemplateContextEach>? = null,
) : Val<WorkflowstepTemplateContext>, Published {
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations, "clusterVersion" to clusterVersion, "publishVersion" to publishVersion, "workflowName" to workflowName, "custom" to custom, "stepName" to stepName, "stepSessionID" to stepSessionID, "name" to name, "each" to each)
}

/** WorkflowstepTemplateContextRef reads a WorkflowstepTemplateContext through its fields. */
class WorkflowstepTemplateContextRef(val ref: Ref<WorkflowstepTemplateContext>) {
    val appName: Ref<String> get() = ref.child("appName")
    val namespace: Ref<String> get() = ref.child("namespace")
    val appNamespace: Ref<String> get() = ref.child("appNamespace")
    val appRevision: Ref<String> get() = ref.child("appRevision")
    val appRevisionNum: Ref<Long> get() = ref.child("appRevisionNum")
    val appLabels: Ref<Map<String, Val<String>>> get() = ref.child("appLabels")
    val appAnnotations: Ref<Map<String, Val<String>>> get() = ref.child("appAnnotations")
    val clusterVersion: WorkflowstepTemplateContextClusterVersionRef get() = WorkflowstepTemplateContextClusterVersionRef(ref.child("clusterVersion"))
    val publishVersion: Ref<String> get() = ref.child("publishVersion")
    val workflowName: Ref<String> get() = ref.child("workflowName")
    val custom: Ref<Any?> get() = ref.child("custom")
    val stepName: Ref<String> get() = ref.child("stepName")
    val stepSessionID: Ref<String> get() = ref.child("stepSessionID")
    val name: Ref<String> get() = ref.child("name")
    val each: WorkflowstepTemplateContextEachRef get() = WorkflowstepTemplateContextEachRef(ref.child("each"))
}

/** The built-in type HTTPGet, for a parameter. */
val HTTPGetType: TypeOf<HTTPGet> = TypeOf("definition.#HTTPGet")
