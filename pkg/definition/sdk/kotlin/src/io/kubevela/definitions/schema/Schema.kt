// Code generated from the vela/definition schema and the context registry; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.schema

import io.kubevela.definitions.*

/** ActionTemplateContext is generated. */
class ActionTemplateContext(
    /** The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind */
    val sourceType: Val<String>? = null,
    /** What happened: the watch's type and cluster, a poll's changed key, or the cron's firing */
    val event: Val<Any?>? = null,
    /** The object or value the event is about */
    val data: Val<Any?>? = null,
    /** When the event happened, RFC 3339 */
    val timestamp: Val<String>? = null,
    /** For a watch, the fields that changed since the object was last seen */
    val changed: Val<Map<String, Val<Any?>>>? = null,
    /** For a watch, the object as it was before */
    val old: Val<Any?>? = null,
    /** For a poll, the value it read the time before */
    val previous: Val<Any?>? = null,
    /** The Application the action acts on */
    val appName: Val<String>? = null,
    /** The Application's namespace */
    val namespace: Val<String>? = null,
) : Val<ActionTemplateContext>, Published {
    override fun publish(): Any? = fields("sourceType" to sourceType, "event" to event, "data" to data, "timestamp" to timestamp, "changed" to changed, "old" to old, "previous" to previous, "appName" to appName, "namespace" to namespace)
}

/** ActionTemplateContextRef reads a ActionTemplateContext through its fields. */
class ActionTemplateContextRef(val ref: Ref<ActionTemplateContext>) {
    val sourceType: Ref<String> get() = ref.child("sourceType")
    val event: Ref<Any?> get() = ref.child("event")
    val data: Ref<Any?> get() = ref.child("data")
    val timestamp: Ref<String> get() = ref.child("timestamp")
    val changed: Ref<Map<String, Val<Any?>>> get() = ref.child("changed")
    val old: Ref<Any?> get() = ref.child("old")
    val previous: Ref<Any?> get() = ref.child("previous")
    val appName: Ref<String> get() = ref.child("appName")
    val namespace: Ref<String> get() = ref.child("namespace")
}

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

/** ComponentContextTenant is generated. */
class ComponentContextTenant(
    val name: Val<String>? = null,
    /** The Tenants above it, outermost first, and itself */
    val path: Val<List<Val<String>>>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
) : Val<ComponentContextTenant>, Published {
    override fun publish(): Any? = fields("name" to name, "path" to path, "attributes" to attributes)
}

/** ComponentContextTenantRef reads a ComponentContextTenant through its fields. */
class ComponentContextTenantRef(val ref: Ref<ComponentContextTenant>) {
    val name: Ref<String> get() = ref.child("name")
    val path: Ref<List<Val<String>>> get() = ref.child("path")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
}

/** ComponentContextProjectEnvironments is generated. */
class ComponentContextProjectEnvironments(
    val namespace: Val<String>? = null,
    val clusters: Val<List<Val<String>>>? = null,
) : Val<ComponentContextProjectEnvironments>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "clusters" to clusters)
}

/** ComponentContextProjectEnvironmentsRef reads a ComponentContextProjectEnvironments through its fields. */
class ComponentContextProjectEnvironmentsRef(val ref: Ref<ComponentContextProjectEnvironments>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
}

/** ComponentContextProject is generated. */
class ComponentContextProject(
    val name: Val<String>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
    val environments: Val<Map<String, Val<ComponentContextProjectEnvironments>>>? = null,
) : Val<ComponentContextProject>, Published {
    override fun publish(): Any? = fields("name" to name, "attributes" to attributes, "environments" to environments)
}

/** ComponentContextProjectRef reads a ComponentContextProject through its fields. */
class ComponentContextProjectRef(val ref: Ref<ComponentContextProject>) {
    val name: Ref<String> get() = ref.child("name")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
    val environments: Ref<Map<String, Val<ComponentContextProjectEnvironments>>> get() = ref.child("environments")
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
    /** The Tenant the Application's project belongs to */
    val tenant: Val<ComponentContextTenant>? = null,
    /** The project the Application is in */
    val project: Val<ComponentContextProject>? = null,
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
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations, "tenant" to tenant, "project" to project, "clusterVersion" to clusterVersion, "publishVersion" to publishVersion, "workflowName" to workflowName, "cluster" to cluster, "componentName" to componentName, "componentType" to componentType, "revision" to revision, "replicaKey" to replicaKey, "custom" to custom, "name" to name)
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
    val tenant: ComponentContextTenantRef get() = ComponentContextTenantRef(ref.child("tenant"))
    val project: ComponentContextProjectRef get() = ComponentContextProjectRef(ref.child("project"))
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

/** Event is generated. */
class Event(
    /** The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind */
    val sourceType: Val<String>? = null,
    /** What happened: the watch's type and cluster, a poll's changed key, or the cron's firing */
    val event: Val<Any?>? = null,
    /** The object or value the event is about */
    val data: Val<Any?>? = null,
    /** When the event happened, RFC 3339 */
    val timestamp: Val<String>? = null,
    /** For a watch, the fields that changed since the object was last seen */
    val changed: Val<Map<String, Val<Any?>>>? = null,
    /** For a watch, the object as it was before */
    val old: Val<Any?>? = null,
    /** For a poll, the value it read the time before */
    val previous: Val<Any?>? = null,
) : Val<Event>, Published {
    override fun publish(): Any? = fields("sourceType" to sourceType, "event" to event, "data" to data, "timestamp" to timestamp, "changed" to changed, "old" to old, "previous" to previous)
}

/** EventRef reads a Event through its fields. */
class EventRef(val ref: Ref<Event>) {
    val sourceType: Ref<String> get() = ref.child("sourceType")
    val event: Ref<Any?> get() = ref.child("event")
    val data: Ref<Any?> get() = ref.child("data")
    val timestamp: Ref<String> get() = ref.child("timestamp")
    val changed: Ref<Map<String, Val<Any?>>> get() = ref.child("changed")
    val old: Ref<Any?> get() = ref.child("old")
    val previous: Ref<Any?> get() = ref.child("previous")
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

/** OperationIdentity is generated. */
class OperationIdentity(
    /** The Operation's name */
    val operationName: Val<String>? = null,
    /** What the Operation acts on: Component, Application or None */
    val operationScope: Val<String>? = null,
    /** The Operation's parameters, with their defaults filled in. Typed at admission by the template's own schema */
    val operationParams: Val<Map<String, Val<Any?>>>? = null,
    /** When the Operation started, in RFC 3339 */
    val startTime: Val<String>? = null,
    /** The namespace the Operation is in */
    val namespace: Val<String>? = null,
) : Val<OperationIdentity>, Published {
    override fun publish(): Any? = fields("operationName" to operationName, "operationScope" to operationScope, "operationParams" to operationParams, "startTime" to startTime, "namespace" to namespace)
}

/** OperationIdentityRef reads a OperationIdentity through its fields. */
class OperationIdentityRef(val ref: Ref<OperationIdentity>) {
    val operationName: Ref<String> get() = ref.child("operationName")
    val operationScope: Ref<String> get() = ref.child("operationScope")
    val operationParams: Ref<Map<String, Val<Any?>>> get() = ref.child("operationParams")
    val startTime: Ref<String> get() = ref.child("startTime")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** OperationTargetStatus is generated. */
class OperationTargetStatus(
    val healthy: Val<Boolean>? = null,
    val message: Val<String>? = null,
    val details: Val<Map<String, Val<Any?>>>? = null,
) : Val<OperationTargetStatus>, Published {
    override fun publish(): Any? = fields("healthy" to healthy, "message" to message, "details" to details)
}

/** OperationTargetStatusRef reads a OperationTargetStatus through its fields. */
class OperationTargetStatusRef(val ref: Ref<OperationTargetStatus>) {
    val healthy: Ref<Boolean> get() = ref.child("healthy")
    val message: Ref<String> get() = ref.child("message")
    val details: Ref<Map<String, Val<Any?>>> get() = ref.child("details")
}

/** OperationTarget is generated. */
class OperationTarget(
    /** The component acted on */
    val componentName: Val<String>? = null,
    /** The component's definition type */
    val componentType: Val<String>? = null,
    /** The component's properties */
    val componentParams: Val<Map<String, Val<Any?>>>? = null,
    /** The component's health in this cluster */
    val status: Val<OperationTargetStatus>? = null,
    /** The component's main object as it is now */
    val output: Val<Any?>? = null,
    /** The component's other objects as they are now, by the name its template or trait gives them */
    val outputs: Val<Map<String, Val<Any?>>>? = null,
    /** Replica key, set by the replication policy */
    val replicaKey: Val<String>? = null,
) : Val<OperationTarget>, Published {
    override fun publish(): Any? = fields("componentName" to componentName, "componentType" to componentType, "componentParams" to componentParams, "status" to status, "output" to output, "outputs" to outputs, "replicaKey" to replicaKey)
}

/** OperationTargetRef reads a OperationTarget through its fields. */
class OperationTargetRef(val ref: Ref<OperationTarget>) {
    val componentName: Ref<String> get() = ref.child("componentName")
    val componentType: Ref<String> get() = ref.child("componentType")
    val componentParams: Ref<Map<String, Val<Any?>>> get() = ref.child("componentParams")
    val status: OperationTargetStatusRef get() = OperationTargetStatusRef(ref.child("status"))
    val output: Ref<Any?> get() = ref.child("output")
    val outputs: Ref<Map<String, Val<Any?>>> get() = ref.child("outputs")
    val replicaKey: Ref<String> get() = ref.child("replicaKey")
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

/** PolicyTemplateContextTenant is generated. */
class PolicyTemplateContextTenant(
    val name: Val<String>? = null,
    /** The Tenants above it, outermost first, and itself */
    val path: Val<List<Val<String>>>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
) : Val<PolicyTemplateContextTenant>, Published {
    override fun publish(): Any? = fields("name" to name, "path" to path, "attributes" to attributes)
}

/** PolicyTemplateContextTenantRef reads a PolicyTemplateContextTenant through its fields. */
class PolicyTemplateContextTenantRef(val ref: Ref<PolicyTemplateContextTenant>) {
    val name: Ref<String> get() = ref.child("name")
    val path: Ref<List<Val<String>>> get() = ref.child("path")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
}

/** PolicyTemplateContextProjectEnvironments is generated. */
class PolicyTemplateContextProjectEnvironments(
    val namespace: Val<String>? = null,
    val clusters: Val<List<Val<String>>>? = null,
) : Val<PolicyTemplateContextProjectEnvironments>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "clusters" to clusters)
}

/** PolicyTemplateContextProjectEnvironmentsRef reads a PolicyTemplateContextProjectEnvironments through its fields. */
class PolicyTemplateContextProjectEnvironmentsRef(val ref: Ref<PolicyTemplateContextProjectEnvironments>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
}

/** PolicyTemplateContextProject is generated. */
class PolicyTemplateContextProject(
    val name: Val<String>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
    val environments: Val<Map<String, Val<PolicyTemplateContextProjectEnvironments>>>? = null,
) : Val<PolicyTemplateContextProject>, Published {
    override fun publish(): Any? = fields("name" to name, "attributes" to attributes, "environments" to environments)
}

/** PolicyTemplateContextProjectRef reads a PolicyTemplateContextProject through its fields. */
class PolicyTemplateContextProjectRef(val ref: Ref<PolicyTemplateContextProject>) {
    val name: Ref<String> get() = ref.child("name")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
    val environments: Ref<Map<String, Val<PolicyTemplateContextProjectEnvironments>>> get() = ref.child("environments")
}

/** PolicyTemplateContextClusterVersion is generated. */
class PolicyTemplateContextClusterVersion(
    val major: Val<String>? = null,
    val minor: Val<Long>? = null,
    val gitVersion: Val<String>? = null,
    val platform: Val<String>? = null,
) : Val<PolicyTemplateContextClusterVersion>, Published {
    override fun publish(): Any? = fields("major" to major, "minor" to minor, "gitVersion" to gitVersion, "platform" to platform)
}

/** PolicyTemplateContextClusterVersionRef reads a PolicyTemplateContextClusterVersion through its fields. */
class PolicyTemplateContextClusterVersionRef(val ref: Ref<PolicyTemplateContextClusterVersion>) {
    val major: Ref<String> get() = ref.child("major")
    val minor: Ref<Long> get() = ref.child("minor")
    val gitVersion: Ref<String> get() = ref.child("gitVersion")
    val platform: Ref<String> get() = ref.child("platform")
}

/** PolicyTemplateContext is generated. */
class PolicyTemplateContext(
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
    /** The Tenant the Application's project belongs to */
    val tenant: Val<PolicyTemplateContextTenant>? = null,
    /** The project the Application is in */
    val project: Val<PolicyTemplateContextProject>? = null,
    /** Version of the target cluster. A struct, so never a cache-key segment */
    val clusterVersion: Val<PolicyTemplateContextClusterVersion>? = null,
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
    val policyRevisionName: Val<String>? = null,
    val policyRevisionHash: Val<String>? = null,
    val policyRevision: Val<Long>? = null,
    /** The policy being rendered */
    val name: Val<String>? = null,
    /** Each component's rendered resources, by component name: ready, workload, and traits by type and resource */
    val artifacts: Val<Map<String, Val<Map<String, Val<Any?>>>>>? = null,
    /** The Application's components, as its spec writes them; for an Application-scoped policy */
    val appComponents: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
    /** The Application's workflow, as its spec writes it; for an Application-scoped policy */
    val appWorkflow: Val<Any?>? = null,
    /** The Application's policies, as its spec writes them; for an Application-scoped policy */
    val appPolicies: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
) : Val<PolicyTemplateContext>, Published {
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations, "tenant" to tenant, "project" to project, "clusterVersion" to clusterVersion, "publishVersion" to publishVersion, "workflowName" to workflowName, "cluster" to cluster, "custom" to custom, "policyName" to policyName, "policyType" to policyType, "policyRevisionName" to policyRevisionName, "policyRevisionHash" to policyRevisionHash, "policyRevision" to policyRevision, "name" to name, "artifacts" to artifacts, "appComponents" to appComponents, "appWorkflow" to appWorkflow, "appPolicies" to appPolicies)
}

/** PolicyTemplateContextRef reads a PolicyTemplateContext through its fields. */
class PolicyTemplateContextRef(val ref: Ref<PolicyTemplateContext>) {
    val appName: Ref<String> get() = ref.child("appName")
    val namespace: Ref<String> get() = ref.child("namespace")
    val appNamespace: Ref<String> get() = ref.child("appNamespace")
    val appRevision: Ref<String> get() = ref.child("appRevision")
    val appRevisionNum: Ref<Long> get() = ref.child("appRevisionNum")
    val appLabels: Ref<Map<String, Val<String>>> get() = ref.child("appLabels")
    val appAnnotations: Ref<Map<String, Val<String>>> get() = ref.child("appAnnotations")
    val tenant: PolicyTemplateContextTenantRef get() = PolicyTemplateContextTenantRef(ref.child("tenant"))
    val project: PolicyTemplateContextProjectRef get() = PolicyTemplateContextProjectRef(ref.child("project"))
    val clusterVersion: PolicyTemplateContextClusterVersionRef get() = PolicyTemplateContextClusterVersionRef(ref.child("clusterVersion"))
    val publishVersion: Ref<String> get() = ref.child("publishVersion")
    val workflowName: Ref<String> get() = ref.child("workflowName")
    val cluster: Ref<String> get() = ref.child("cluster")
    val custom: Ref<Any?> get() = ref.child("custom")
    val policyName: Ref<String> get() = ref.child("policyName")
    val policyType: Ref<String> get() = ref.child("policyType")
    val policyRevisionName: Ref<String> get() = ref.child("policyRevisionName")
    val policyRevisionHash: Ref<String> get() = ref.child("policyRevisionHash")
    val policyRevision: Ref<Long> get() = ref.child("policyRevision")
    val name: Ref<String> get() = ref.child("name")
    val artifacts: Ref<Map<String, Val<Map<String, Val<Any?>>>>> get() = ref.child("artifacts")
    val appComponents: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("appComponents")
    val appWorkflow: Ref<Any?> get() = ref.child("appWorkflow")
    val appPolicies: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("appPolicies")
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

/** SourceTemplateContext is generated. */
class SourceTemplateContext(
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
    /** The cluster being rendered for */
    val cluster: Val<String>? = null,
    /** The source's name in the Application */
    val name: Val<String>? = null,
) : Val<SourceTemplateContext>, Published {
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations, "cluster" to cluster, "name" to name)
}

/** SourceTemplateContextRef reads a SourceTemplateContext through its fields. */
class SourceTemplateContextRef(val ref: Ref<SourceTemplateContext>) {
    val appName: Ref<String> get() = ref.child("appName")
    val namespace: Ref<String> get() = ref.child("namespace")
    val appNamespace: Ref<String> get() = ref.child("appNamespace")
    val appRevision: Ref<String> get() = ref.child("appRevision")
    val appRevisionNum: Ref<Long> get() = ref.child("appRevisionNum")
    val appLabels: Ref<Map<String, Val<String>>> get() = ref.child("appLabels")
    val appAnnotations: Ref<Map<String, Val<String>>> get() = ref.child("appAnnotations")
    val cluster: Ref<String> get() = ref.child("cluster")
    val name: Ref<String> get() = ref.child("name")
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

/** TenancyIdentityTenant is generated. */
class TenancyIdentityTenant(
    val name: Val<String>? = null,
    /** The Tenants above it, outermost first, and itself */
    val path: Val<List<Val<String>>>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
) : Val<TenancyIdentityTenant>, Published {
    override fun publish(): Any? = fields("name" to name, "path" to path, "attributes" to attributes)
}

/** TenancyIdentityTenantRef reads a TenancyIdentityTenant through its fields. */
class TenancyIdentityTenantRef(val ref: Ref<TenancyIdentityTenant>) {
    val name: Ref<String> get() = ref.child("name")
    val path: Ref<List<Val<String>>> get() = ref.child("path")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
}

/** TenancyIdentityProjectEnvironments is generated. */
class TenancyIdentityProjectEnvironments(
    val namespace: Val<String>? = null,
    val clusters: Val<List<Val<String>>>? = null,
) : Val<TenancyIdentityProjectEnvironments>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "clusters" to clusters)
}

/** TenancyIdentityProjectEnvironmentsRef reads a TenancyIdentityProjectEnvironments through its fields. */
class TenancyIdentityProjectEnvironmentsRef(val ref: Ref<TenancyIdentityProjectEnvironments>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
}

/** TenancyIdentityProject is generated. */
class TenancyIdentityProject(
    val name: Val<String>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
    val environments: Val<Map<String, Val<TenancyIdentityProjectEnvironments>>>? = null,
) : Val<TenancyIdentityProject>, Published {
    override fun publish(): Any? = fields("name" to name, "attributes" to attributes, "environments" to environments)
}

/** TenancyIdentityProjectRef reads a TenancyIdentityProject through its fields. */
class TenancyIdentityProjectRef(val ref: Ref<TenancyIdentityProject>) {
    val name: Ref<String> get() = ref.child("name")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
    val environments: Ref<Map<String, Val<TenancyIdentityProjectEnvironments>>> get() = ref.child("environments")
}

/** TenancyIdentity is generated. */
class TenancyIdentity(
    /** The Tenant the Application's project belongs to */
    val tenant: Val<TenancyIdentityTenant>? = null,
    /** The project the Application is in */
    val project: Val<TenancyIdentityProject>? = null,
) : Val<TenancyIdentity>, Published {
    override fun publish(): Any? = fields("tenant" to tenant, "project" to project)
}

/** TenancyIdentityRef reads a TenancyIdentity through its fields. */
class TenancyIdentityRef(val ref: Ref<TenancyIdentity>) {
    val tenant: TenancyIdentityTenantRef get() = TenancyIdentityTenantRef(ref.child("tenant"))
    val project: TenancyIdentityProjectRef get() = TenancyIdentityProjectRef(ref.child("project"))
}

/** TraitContextTenant is generated. */
class TraitContextTenant(
    val name: Val<String>? = null,
    /** The Tenants above it, outermost first, and itself */
    val path: Val<List<Val<String>>>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
) : Val<TraitContextTenant>, Published {
    override fun publish(): Any? = fields("name" to name, "path" to path, "attributes" to attributes)
}

/** TraitContextTenantRef reads a TraitContextTenant through its fields. */
class TraitContextTenantRef(val ref: Ref<TraitContextTenant>) {
    val name: Ref<String> get() = ref.child("name")
    val path: Ref<List<Val<String>>> get() = ref.child("path")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
}

/** TraitContextProjectEnvironments is generated. */
class TraitContextProjectEnvironments(
    val namespace: Val<String>? = null,
    val clusters: Val<List<Val<String>>>? = null,
) : Val<TraitContextProjectEnvironments>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "clusters" to clusters)
}

/** TraitContextProjectEnvironmentsRef reads a TraitContextProjectEnvironments through its fields. */
class TraitContextProjectEnvironmentsRef(val ref: Ref<TraitContextProjectEnvironments>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
}

/** TraitContextProject is generated. */
class TraitContextProject(
    val name: Val<String>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
    val environments: Val<Map<String, Val<TraitContextProjectEnvironments>>>? = null,
) : Val<TraitContextProject>, Published {
    override fun publish(): Any? = fields("name" to name, "attributes" to attributes, "environments" to environments)
}

/** TraitContextProjectRef reads a TraitContextProject through its fields. */
class TraitContextProjectRef(val ref: Ref<TraitContextProject>) {
    val name: Ref<String> get() = ref.child("name")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
    val environments: Ref<Map<String, Val<TraitContextProjectEnvironments>>> get() = ref.child("environments")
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
    /** The Tenant the Application's project belongs to */
    val tenant: Val<TraitContextTenant>? = null,
    /** The project the Application is in */
    val project: Val<TraitContextProject>? = null,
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
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations, "tenant" to tenant, "project" to project, "clusterVersion" to clusterVersion, "publishVersion" to publishVersion, "workflowName" to workflowName, "cluster" to cluster, "componentName" to componentName, "componentType" to componentType, "revision" to revision, "replicaKey" to replicaKey, "custom" to custom, "name" to name, "traitType" to traitType)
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
    val tenant: TraitContextTenantRef get() = TraitContextTenantRef(ref.child("tenant"))
    val project: TraitContextProjectRef get() = TraitContextProjectRef(ref.child("project"))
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

/** TriggerTemplateContext is generated. */
class TriggerTemplateContext(
    /** The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind */
    val sourceType: Val<String>? = null,
    /** What happened: the watch's type and cluster, a poll's changed key, or the cron's firing */
    val event: Val<Any?>? = null,
    /** The object or value the event is about */
    val data: Val<Any?>? = null,
    /** When the event happened, RFC 3339 */
    val timestamp: Val<String>? = null,
    /** For a watch, the fields that changed since the object was last seen */
    val changed: Val<Map<String, Val<Any?>>>? = null,
    /** For a watch, the object as it was before */
    val old: Val<Any?>? = null,
    /** For a poll, the value it read the time before */
    val previous: Val<Any?>? = null,
    /** The Application whose trigger this is */
    val appName: Val<String>? = null,
    /** The Application's namespace */
    val namespace: Val<String>? = null,
) : Val<TriggerTemplateContext>, Published {
    override fun publish(): Any? = fields("sourceType" to sourceType, "event" to event, "data" to data, "timestamp" to timestamp, "changed" to changed, "old" to old, "previous" to previous, "appName" to appName, "namespace" to namespace)
}

/** TriggerTemplateContextRef reads a TriggerTemplateContext through its fields. */
class TriggerTemplateContextRef(val ref: Ref<TriggerTemplateContext>) {
    val sourceType: Ref<String> get() = ref.child("sourceType")
    val event: Ref<Any?> get() = ref.child("event")
    val data: Ref<Any?> get() = ref.child("data")
    val timestamp: Ref<String> get() = ref.child("timestamp")
    val changed: Ref<Map<String, Val<Any?>>> get() = ref.child("changed")
    val old: Ref<Any?> get() = ref.child("old")
    val previous: Ref<Any?> get() = ref.child("previous")
    val appName: Ref<String> get() = ref.child("appName")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** WorkflowstepTemplateContextTenant is generated. */
class WorkflowstepTemplateContextTenant(
    val name: Val<String>? = null,
    /** The Tenants above it, outermost first, and itself */
    val path: Val<List<Val<String>>>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
) : Val<WorkflowstepTemplateContextTenant>, Published {
    override fun publish(): Any? = fields("name" to name, "path" to path, "attributes" to attributes)
}

/** WorkflowstepTemplateContextTenantRef reads a WorkflowstepTemplateContextTenant through its fields. */
class WorkflowstepTemplateContextTenantRef(val ref: Ref<WorkflowstepTemplateContextTenant>) {
    val name: Ref<String> get() = ref.child("name")
    val path: Ref<List<Val<String>>> get() = ref.child("path")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
}

/** WorkflowstepTemplateContextProjectEnvironments is generated. */
class WorkflowstepTemplateContextProjectEnvironments(
    val namespace: Val<String>? = null,
    val clusters: Val<List<Val<String>>>? = null,
) : Val<WorkflowstepTemplateContextProjectEnvironments>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "clusters" to clusters)
}

/** WorkflowstepTemplateContextProjectEnvironmentsRef reads a WorkflowstepTemplateContextProjectEnvironments through its fields. */
class WorkflowstepTemplateContextProjectEnvironmentsRef(val ref: Ref<WorkflowstepTemplateContextProjectEnvironments>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
}

/** WorkflowstepTemplateContextProject is generated. */
class WorkflowstepTemplateContextProject(
    val name: Val<String>? = null,
    val attributes: Val<Map<String, Val<String>>>? = null,
    val environments: Val<Map<String, Val<WorkflowstepTemplateContextProjectEnvironments>>>? = null,
) : Val<WorkflowstepTemplateContextProject>, Published {
    override fun publish(): Any? = fields("name" to name, "attributes" to attributes, "environments" to environments)
}

/** WorkflowstepTemplateContextProjectRef reads a WorkflowstepTemplateContextProject through its fields. */
class WorkflowstepTemplateContextProjectRef(val ref: Ref<WorkflowstepTemplateContextProject>) {
    val name: Ref<String> get() = ref.child("name")
    val attributes: Ref<Map<String, Val<String>>> get() = ref.child("attributes")
    val environments: Ref<Map<String, Val<WorkflowstepTemplateContextProjectEnvironments>>> get() = ref.child("environments")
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
    /** The Tenant the Application's project belongs to */
    val tenant: Val<WorkflowstepTemplateContextTenant>? = null,
    /** The project the Application is in */
    val project: Val<WorkflowstepTemplateContextProject>? = null,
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
    override fun publish(): Any? = fields("appName" to appName, "namespace" to namespace, "appNamespace" to appNamespace, "appRevision" to appRevision, "appRevisionNum" to appRevisionNum, "appLabels" to appLabels, "appAnnotations" to appAnnotations, "tenant" to tenant, "project" to project, "clusterVersion" to clusterVersion, "publishVersion" to publishVersion, "workflowName" to workflowName, "custom" to custom, "stepName" to stepName, "stepSessionID" to stepSessionID, "name" to name, "each" to each)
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
    val tenant: WorkflowstepTemplateContextTenantRef get() = WorkflowstepTemplateContextTenantRef(ref.child("tenant"))
    val project: WorkflowstepTemplateContextProjectRef get() = WorkflowstepTemplateContextProjectRef(ref.child("project"))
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
