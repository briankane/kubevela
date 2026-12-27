// Code generated from the provider packages; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.source

import io.kubevela.definitions.*

/** ApplicationGetParams is what ApplicationGet takes. */
class ApplicationGetParams(
    /** Name of the Application */
    val name: Val<String>? = null,
    /** Namespace it lives in. Defaults to the namespace of the Application this is called for */
    val namespace: Val<String>? = null,
) : Val<ApplicationGetParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** ApplicationGetParamsRef reads a ApplicationGetParams through its fields. */
class ApplicationGetParamsRef(val ref: Ref<ApplicationGetParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** ApplicationGetReturnsComponents is generated. */
class ApplicationGetReturnsComponents(
    val name: Val<String>? = null,
    val type: Val<String>? = null,
) : Val<ApplicationGetReturnsComponents>, Published {
    override fun publish(): Any? = fields("name" to name, "type" to type)
}

/** ApplicationGetReturnsComponentsRef reads a ApplicationGetReturnsComponents through its fields. */
class ApplicationGetReturnsComponentsRef(val ref: Ref<ApplicationGetReturnsComponents>) {
    val name: Ref<String> get() = ref.child("name")
    val type: Ref<String> get() = ref.child("type")
}

/** ApplicationGetReturnsServicesTraits is generated. */
class ApplicationGetReturnsServicesTraits(
    val type: Val<String>? = null,
    val healthy: Val<Boolean>? = null,
    /** The trait is waiting to be applied, so healthy says nothing yet */
    val pending: Val<Boolean>? = null,
    val message: Val<String>? = null,
) : Val<ApplicationGetReturnsServicesTraits>, Published {
    override fun publish(): Any? = fields("type" to type, "healthy" to healthy, "pending" to pending, "message" to message)
}

/** ApplicationGetReturnsServicesTraitsRef reads a ApplicationGetReturnsServicesTraits through its fields. */
class ApplicationGetReturnsServicesTraitsRef(val ref: Ref<ApplicationGetReturnsServicesTraits>) {
    val type: Ref<String> get() = ref.child("type")
    val healthy: Ref<Boolean> get() = ref.child("healthy")
    val pending: Ref<Boolean> get() = ref.child("pending")
    val message: Ref<String> get() = ref.child("message")
}

/** ApplicationGetReturnsServices is generated. */
class ApplicationGetReturnsServices(
    val name: Val<String>? = null,
    val cluster: Val<String>? = null,
    val namespace: Val<String>? = null,
    val healthy: Val<Boolean>? = null,
    val message: Val<String>? = null,
    val traits: Val<List<Val<ApplicationGetReturnsServicesTraits>>>? = null,
) : Val<ApplicationGetReturnsServices>, Published {
    override fun publish(): Any? = fields("name" to name, "cluster" to cluster, "namespace" to namespace, "healthy" to healthy, "message" to message, "traits" to traits)
}

/** ApplicationGetReturnsServicesRef reads a ApplicationGetReturnsServices through its fields. */
class ApplicationGetReturnsServicesRef(val ref: Ref<ApplicationGetReturnsServices>) {
    val name: Ref<String> get() = ref.child("name")
    val cluster: Ref<String> get() = ref.child("cluster")
    val namespace: Ref<String> get() = ref.child("namespace")
    val healthy: Ref<Boolean> get() = ref.child("healthy")
    val message: Ref<String> get() = ref.child("message")
    val traits: Ref<List<Val<ApplicationGetReturnsServicesTraits>>> get() = ref.child("traits")
}

/** ApplicationGetReturnsWorkflowSteps is generated. */
class ApplicationGetReturnsWorkflowSteps(
    val subSteps: Val<List<Val<Any?>>>? = null,
) : Val<ApplicationGetReturnsWorkflowSteps>, Published {
    override fun publish(): Any? = fields("subSteps" to subSteps)
}

/** ApplicationGetReturnsWorkflowStepsRef reads a ApplicationGetReturnsWorkflowSteps through its fields. */
class ApplicationGetReturnsWorkflowStepsRef(val ref: Ref<ApplicationGetReturnsWorkflowSteps>) {
    val subSteps: Ref<List<Val<Any?>>> get() = ref.child("subSteps")
}

/** ApplicationGetReturnsWorkflow is generated. */
class ApplicationGetReturnsWorkflow(
    val mode: Val<String>? = null,
    val phase: Val<String>? = null,
    val suspended: Val<Boolean>? = null,
    val terminated: Val<Boolean>? = null,
    val finished: Val<Boolean>? = null,
    val message: Val<String>? = null,
    val steps: Val<List<Val<ApplicationGetReturnsWorkflowSteps>>>? = null,
) : Val<ApplicationGetReturnsWorkflow>, Published {
    override fun publish(): Any? = fields("mode" to mode, "phase" to phase, "suspended" to suspended, "terminated" to terminated, "finished" to finished, "message" to message, "steps" to steps)
}

/** ApplicationGetReturnsWorkflowRef reads a ApplicationGetReturnsWorkflow through its fields. */
class ApplicationGetReturnsWorkflowRef(val ref: Ref<ApplicationGetReturnsWorkflow>) {
    val mode: Ref<String> get() = ref.child("mode")
    val phase: Ref<String> get() = ref.child("phase")
    val suspended: Ref<Boolean> get() = ref.child("suspended")
    val terminated: Ref<Boolean> get() = ref.child("terminated")
    val finished: Ref<Boolean> get() = ref.child("finished")
    val message: Ref<String> get() = ref.child("message")
    val steps: Ref<List<Val<ApplicationGetReturnsWorkflowSteps>>> get() = ref.child("steps")
}

/** ApplicationGetReturns is what ApplicationGet returns. */
class ApplicationGetReturns(
    /** Whether the Application exists. Every other field is empty when it does not */
    val found: Val<Boolean>? = null,
    /** The components of its spec, in order */
    val components: Val<List<Val<ApplicationGetReturnsComponents>>>? = null,
    /** The health of each component in each place it is deployed */
    val services: Val<List<Val<ApplicationGetReturnsServices>>>? = null,
    /** The workflow of the last run. Absent before the first */
    val workflow: Val<ApplicationGetReturnsWorkflow>? = null,
) : Val<ApplicationGetReturns>, Published {
    override fun publish(): Any? = fields("found" to found, "components" to components, "services" to services, "workflow" to workflow)
}

/** ApplicationGetReturnsRef reads a ApplicationGetReturns through its fields. */
class ApplicationGetReturnsRef(val ref: Ref<ApplicationGetReturns>) {
    val found: Ref<Boolean> get() = ref.child("found")
    val components: Ref<List<Val<ApplicationGetReturnsComponents>>> get() = ref.child("components")
    val services: Ref<List<Val<ApplicationGetReturnsServices>>> get() = ref.child("services")
    val workflow: ApplicationGetReturnsWorkflowRef get() = ApplicationGetReturnsWorkflowRef(ref.child("workflow"))
}

/** The action application.#Get of vela/application. */
val ApplicationGet: Action<ApplicationGetParams, ApplicationGetReturns, ApplicationGetReturnsRef> = Action("vela/application", "application.#Get", ::ApplicationGetReturnsRef)

/** ApplicationListParams is what ApplicationList takes. */
class ApplicationListParams(
    /** Namespace to list. Defaults to the namespace of the Application this is called for */
    val namespace: Val<String>? = null,
    /** Labels an Application must carry */
    val labels: Val<Map<String, Val<String>>>? = null,
) : Val<ApplicationListParams>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "labels" to labels)
}

/** ApplicationListParamsRef reads a ApplicationListParams through its fields. */
class ApplicationListParamsRef(val ref: Ref<ApplicationListParams>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val labels: Ref<Map<String, Val<String>>> get() = ref.child("labels")
}

/** ApplicationListReturns is what ApplicationList returns. */
class ApplicationListReturns(
    val applications: Val<List<Val<Any?>>>? = null,
) : Val<ApplicationListReturns>, Published {
    override fun publish(): Any? = fields("applications" to applications)
}

/** ApplicationListReturnsRef reads a ApplicationListReturns through its fields. */
class ApplicationListReturnsRef(val ref: Ref<ApplicationListReturns>) {
    val applications: Ref<List<Val<Any?>>> get() = ref.child("applications")
}

/** The action application.#List of vela/application. */
val ApplicationList: Action<ApplicationListParams, ApplicationListReturns, ApplicationListReturnsRef> = Action("vela/application", "application.#List", ::ApplicationListReturnsRef)

/** ApplicationRevisionsParams is what ApplicationRevisions takes. */
class ApplicationRevisionsParams(
    /** Name of the Application */
    val name: Val<String>? = null,
    /** Namespace it lives in. Defaults to the namespace of the Application this is called for */
    val namespace: Val<String>? = null,
) : Val<ApplicationRevisionsParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** ApplicationRevisionsParamsRef reads a ApplicationRevisionsParams through its fields. */
class ApplicationRevisionsParamsRef(val ref: Ref<ApplicationRevisionsParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** ApplicationRevisionsReturnsRevisions is generated. */
class ApplicationRevisionsReturnsRevisions(
    /** Name of the ApplicationRevision */
    val name: Val<String>? = null,
    /** The number it ends in */
    val revision: Val<Long>? = null,
    /** The publishVersion it was made with, empty when none was set */
    val publishVersion: Val<String>? = null,
    /** Whether its workflow finished successfully */
    val succeeded: Val<Boolean>? = null,
    /** When it was made, RFC 3339 in UTC */
    val createdAt: Val<String>? = null,
) : Val<ApplicationRevisionsReturnsRevisions>, Published {
    override fun publish(): Any? = fields("name" to name, "revision" to revision, "publishVersion" to publishVersion, "succeeded" to succeeded, "createdAt" to createdAt)
}

/** ApplicationRevisionsReturnsRevisionsRef reads a ApplicationRevisionsReturnsRevisions through its fields. */
class ApplicationRevisionsReturnsRevisionsRef(val ref: Ref<ApplicationRevisionsReturnsRevisions>) {
    val name: Ref<String> get() = ref.child("name")
    val revision: Ref<Long> get() = ref.child("revision")
    val publishVersion: Ref<String> get() = ref.child("publishVersion")
    val succeeded: Ref<Boolean> get() = ref.child("succeeded")
    val createdAt: Ref<String> get() = ref.child("createdAt")
}

/** ApplicationRevisionsReturns is what ApplicationRevisions returns. */
class ApplicationRevisionsReturns(
    val revisions: Val<List<Val<ApplicationRevisionsReturnsRevisions>>>? = null,
) : Val<ApplicationRevisionsReturns>, Published {
    override fun publish(): Any? = fields("revisions" to revisions)
}

/** ApplicationRevisionsReturnsRef reads a ApplicationRevisionsReturns through its fields. */
class ApplicationRevisionsReturnsRef(val ref: Ref<ApplicationRevisionsReturns>) {
    val revisions: Ref<List<Val<ApplicationRevisionsReturnsRevisions>>> get() = ref.child("revisions")
}

/** The action application.#Revisions of vela/application. */
val ApplicationRevisions: Action<ApplicationRevisionsParams, ApplicationRevisionsReturns, ApplicationRevisionsReturnsRef> = Action("vela/application", "application.#Revisions", ::ApplicationRevisionsReturnsRef)

/** Base64EncodeParams is what Base64Encode takes. */
class Base64EncodeParams : Val<Base64EncodeParams>, Published {
    override fun publish(): Any? = fields()
}

/** Base64EncodeParamsRef reads a Base64EncodeParams through its fields. */
class Base64EncodeParamsRef(val ref: Ref<Base64EncodeParams>)

/** Base64EncodeReturns is what Base64Encode returns. */
class Base64EncodeReturns : Val<Base64EncodeReturns>, Published {
    override fun publish(): Any? = fields()
}

/** Base64EncodeReturnsRef reads a Base64EncodeReturns through its fields. */
class Base64EncodeReturnsRef(val ref: Ref<Base64EncodeReturns>)

/** The action base64.#Encode of vela/base64. */
val Base64Encode: Action<Base64EncodeParams, Base64EncodeReturns, Base64EncodeReturnsRef> = Action("vela/base64", "base64.#Encode", ::Base64EncodeReturnsRef)

/** Base64DecodeParams is what Base64Decode takes. */
class Base64DecodeParams : Val<Base64DecodeParams>, Published {
    override fun publish(): Any? = fields()
}

/** Base64DecodeParamsRef reads a Base64DecodeParams through its fields. */
class Base64DecodeParamsRef(val ref: Ref<Base64DecodeParams>)

/** Base64DecodeReturns is what Base64Decode returns. */
class Base64DecodeReturns : Val<Base64DecodeReturns>, Published {
    override fun publish(): Any? = fields()
}

/** Base64DecodeReturnsRef reads a Base64DecodeReturns through its fields. */
class Base64DecodeReturnsRef(val ref: Ref<Base64DecodeReturns>)

/** The action base64.#Decode of vela/base64. */
val Base64Decode: Action<Base64DecodeParams, Base64DecodeReturns, Base64DecodeReturnsRef> = Action("vela/base64", "base64.#Decode", ::Base64DecodeReturnsRef)

/** ClusterGetParams is what ClusterGet takes. */
class ClusterGetParams(
    /** Name of the cluster. The one KubeVela runs on is "local" */
    val name: Val<String>? = null,
) : Val<ClusterGetParams>, Published {
    override fun publish(): Any? = fields("name" to name)
}

/** ClusterGetParamsRef reads a ClusterGetParams through its fields. */
class ClusterGetParamsRef(val ref: Ref<ClusterGetParams>) {
    val name: Ref<String> get() = ref.child("name")
}

/** ClusterGetReturns is what ClusterGet returns. */
class ClusterGetReturns(
    /** Whether the cluster is joined. Every other field is empty when it is not */
    val found: Val<Boolean>? = null,
) : Val<ClusterGetReturns>, Published {
    override fun publish(): Any? = fields("found" to found)
}

/** ClusterGetReturnsRef reads a ClusterGetReturns through its fields. */
class ClusterGetReturnsRef(val ref: Ref<ClusterGetReturns>) {
    val found: Ref<Boolean> get() = ref.child("found")
}

/** The action cluster.#Get of vela/cluster. */
val ClusterGet: Action<ClusterGetParams, ClusterGetReturns, ClusterGetReturnsRef> = Action("vela/cluster", "cluster.#Get", ::ClusterGetReturnsRef)

/** ClusterListParams is what ClusterList takes. */
class ClusterListParams(
    /** Labels a cluster must carry. "local" carries none, so any label leaves it out */
    val labels: Val<Map<String, Val<String>>>? = null,
) : Val<ClusterListParams>, Published {
    override fun publish(): Any? = fields("labels" to labels)
}

/** ClusterListParamsRef reads a ClusterListParams through its fields. */
class ClusterListParamsRef(val ref: Ref<ClusterListParams>) {
    val labels: Ref<Map<String, Val<String>>> get() = ref.child("labels")
}

/** ClusterListReturns is what ClusterList returns. */
class ClusterListReturns(
    val clusters: Val<List<Val<Any?>>>? = null,
) : Val<ClusterListReturns>, Published {
    override fun publish(): Any? = fields("clusters" to clusters)
}

/** ClusterListReturnsRef reads a ClusterListReturns through its fields. */
class ClusterListReturnsRef(val ref: Ref<ClusterListReturns>) {
    val clusters: Ref<List<Val<Any?>>> get() = ref.child("clusters")
}

/** The action cluster.#List of vela/cluster. */
val ClusterList: Action<ClusterListParams, ClusterListReturns, ClusterListReturnsRef> = Action("vela/cluster", "cluster.#List", ::ClusterListReturnsRef)

/** ConfigGetParams is what ConfigGet takes. */
class ConfigGetParams(
    /** Name of the Config */
    val name: Val<String>? = null,
    /** Namespace it lives in. Defaults to the namespace of the Application this is called for */
    val namespace: Val<String>? = null,
) : Val<ConfigGetParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** ConfigGetParamsRef reads a ConfigGetParams through its fields. */
class ConfigGetParamsRef(val ref: Ref<ConfigGetParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** ConfigGetReturns is what ConfigGet returns. */
class ConfigGetReturns(
    /** Whether the Config exists. Every other field is empty when it does not */
    val found: Val<Boolean>? = null,
    /** Why the controller could not render it, when the phase is Error */
    val message: Val<String>? = null,
    /** Reference to the Secret that holds it. Absent until the phase is Available */
    val output: Val<Any?>? = null,
    /** References to the other objects its template rendered, by the names the template gave them */
    val outputs: Val<Map<String, Val<Any?>>>? = null,
) : Val<ConfigGetReturns>, Published {
    override fun publish(): Any? = fields("found" to found, "message" to message, "output" to output, "outputs" to outputs)
}

/** ConfigGetReturnsRef reads a ConfigGetReturns through its fields. */
class ConfigGetReturnsRef(val ref: Ref<ConfigGetReturns>) {
    val found: Ref<Boolean> get() = ref.child("found")
    val message: Ref<String> get() = ref.child("message")
    val output: Ref<Any?> get() = ref.child("output")
    val outputs: Ref<Map<String, Val<Any?>>> get() = ref.child("outputs")
}

/** The action config.#Get of vela/config. */
val ConfigGet: Action<ConfigGetParams, ConfigGetReturns, ConfigGetReturnsRef> = Action("vela/config", "config.#Get", ::ConfigGetReturnsRef)

/** ConfigListParams is what ConfigList takes. */
class ConfigListParams(
    /** Namespace to list. Defaults to the namespace of the Application this is called for */
    val namespace: Val<String>? = null,
    /** Only the Configs of this template, as name or namespace/name. The namespace defaults to vela-system */
    val template: Val<String>? = null,
) : Val<ConfigListParams>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "template" to template)
}

/** ConfigListParamsRef reads a ConfigListParams through its fields. */
class ConfigListParamsRef(val ref: Ref<ConfigListParams>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val template: Ref<String> get() = ref.child("template")
}

/** ConfigListReturnsConfigs is generated. */
class ConfigListReturnsConfigs(
    /** The Config is sensitive, so its properties are left out */
    val sensitive: Val<Boolean>? = null,
) : Val<ConfigListReturnsConfigs>, Published {
    override fun publish(): Any? = fields("sensitive" to sensitive)
}

/** ConfigListReturnsConfigsRef reads a ConfigListReturnsConfigs through its fields. */
class ConfigListReturnsConfigsRef(val ref: Ref<ConfigListReturnsConfigs>) {
    val sensitive: Ref<Boolean> get() = ref.child("sensitive")
}

/** ConfigListReturns is what ConfigList returns. */
class ConfigListReturns(
    val configs: Val<List<Val<ConfigListReturnsConfigs>>>? = null,
) : Val<ConfigListReturns>, Published {
    override fun publish(): Any? = fields("configs" to configs)
}

/** ConfigListReturnsRef reads a ConfigListReturns through its fields. */
class ConfigListReturnsRef(val ref: Ref<ConfigListReturns>) {
    val configs: Ref<List<Val<ConfigListReturnsConfigs>>> get() = ref.child("configs")
}

/** The action config.#List of vela/config. */
val ConfigList: Action<ConfigListParams, ConfigListReturns, ConfigListReturnsRef> = Action("vela/config", "config.#List", ::ConfigListReturnsRef)

/** ConfigTemplateParams is what ConfigTemplate takes. */
class ConfigTemplateParams(
    /** Name of the ConfigTemplate */
    val name: Val<String>? = null,
    /** Namespace it lives in. Defaults to vela-system */
    val namespace: Val<String>? = null,
) : Val<ConfigTemplateParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** ConfigTemplateParamsRef reads a ConfigTemplateParams through its fields. */
class ConfigTemplateParamsRef(val ref: Ref<ConfigTemplateParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** ConfigTemplateReturns is what ConfigTemplate returns. */
class ConfigTemplateReturns(
    /** Whether the template exists. Every other field is empty when it does not */
    val found: Val<Boolean>? = null,
    /** Why the controller could not read it, when the phase is Error */
    val message: Val<String>? = null,
    /** OpenAPI schema of the properties. Absent until the phase is Available */
    val schema: Val<Map<String, Val<Any?>>>? = null,
) : Val<ConfigTemplateReturns>, Published {
    override fun publish(): Any? = fields("found" to found, "message" to message, "schema" to schema)
}

/** ConfigTemplateReturnsRef reads a ConfigTemplateReturns through its fields. */
class ConfigTemplateReturnsRef(val ref: Ref<ConfigTemplateReturns>) {
    val found: Ref<Boolean> get() = ref.child("found")
    val message: Ref<String> get() = ref.child("message")
    val schema: Ref<Map<String, Val<Any?>>> get() = ref.child("schema")
}

/** The action config.#Template of vela/config. */
val ConfigTemplate: Action<ConfigTemplateParams, ConfigTemplateReturns, ConfigTemplateReturnsRef> = Action("vela/config", "config.#Template", ::ConfigTemplateReturnsRef)

/** ConfigTemplatesParams is what ConfigTemplates takes. */
class ConfigTemplatesParams(
    /** Namespace to list. Defaults to vela-system */
    val namespace: Val<String>? = null,
) : Val<ConfigTemplatesParams>, Published {
    override fun publish(): Any? = fields("namespace" to namespace)
}

/** ConfigTemplatesParamsRef reads a ConfigTemplatesParams through its fields. */
class ConfigTemplatesParamsRef(val ref: Ref<ConfigTemplatesParams>) {
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** ConfigTemplatesReturns is what ConfigTemplates returns. */
class ConfigTemplatesReturns(
    val templates: Val<List<Val<Any?>>>? = null,
) : Val<ConfigTemplatesReturns>, Published {
    override fun publish(): Any? = fields("templates" to templates)
}

/** ConfigTemplatesReturnsRef reads a ConfigTemplatesReturns through its fields. */
class ConfigTemplatesReturnsRef(val ref: Ref<ConfigTemplatesReturns>) {
    val templates: Ref<List<Val<Any?>>> get() = ref.child("templates")
}

/** The action config.#Templates of vela/config. */
val ConfigTemplates: Action<ConfigTemplatesParams, ConfigTemplatesReturns, ConfigTemplatesReturnsRef> = Action("vela/config", "config.#Templates", ::ConfigTemplatesReturnsRef)

/** CueStrategyUnifyParams is what CueStrategyUnify takes. */
class CueStrategyUnifyParams(
    val value: Val<Map<String, Val<Any?>>>? = null,
    val patch: Val<Map<String, Val<Any?>>>? = null,
) : Val<CueStrategyUnifyParams>, Published {
    override fun publish(): Any? = fields("value" to value, "patch" to patch)
}

/** CueStrategyUnifyParamsRef reads a CueStrategyUnifyParams through its fields. */
class CueStrategyUnifyParamsRef(val ref: Ref<CueStrategyUnifyParams>) {
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val patch: Ref<Map<String, Val<Any?>>> get() = ref.child("patch")
}

/** CueStrategyUnifyReturns is what CueStrategyUnify returns. */
class CueStrategyUnifyReturns : Val<CueStrategyUnifyReturns>, Published {
    override fun publish(): Any? = fields()
}

/** CueStrategyUnifyReturnsRef reads a CueStrategyUnifyReturns through its fields. */
class CueStrategyUnifyReturnsRef(val ref: Ref<CueStrategyUnifyReturns>)

/** The action cue.#StrategyUnify of vela/cue. */
val CueStrategyUnify: Action<CueStrategyUnifyParams, CueStrategyUnifyReturns, CueStrategyUnifyReturnsRef> = Action("vela/cue", "cue.#StrategyUnify", ::CueStrategyUnifyReturnsRef)

/** HttpDoParamsRequestAuth is generated. */
class HttpDoParamsRequestAuth(
    /** The name of the Config holding them; its template names the scheme */
    val config: Val<String>? = null,
) : Val<HttpDoParamsRequestAuth>, Published {
    override fun publish(): Any? = fields("config" to config)
}

/** HttpDoParamsRequestAuthRef reads a HttpDoParamsRequestAuth through its fields. */
class HttpDoParamsRequestAuthRef(val ref: Ref<HttpDoParamsRequestAuth>) {
    val config: Ref<String> get() = ref.child("config")
}

/** HttpDoParamsRequest is generated. */
class HttpDoParamsRequest(
    /** The request body */
    val body: Val<String>? = null,
    /** The header of the request */
    val header: Val<Map<String, Val<String>>>? = null,
    /** The trailer of the request */
    val trailer: Val<Map<String, Val<String>>>? = null,
    /** The credentials to send, applied by the provider so the secret never enters CUE */
    val auth: Val<HttpDoParamsRequestAuth>? = null,
) : Val<HttpDoParamsRequest>, Published {
    override fun publish(): Any? = fields("body" to body, "header" to header, "trailer" to trailer, "auth" to auth)
}

/** HttpDoParamsRequestRef reads a HttpDoParamsRequest through its fields. */
class HttpDoParamsRequestRef(val ref: Ref<HttpDoParamsRequest>) {
    val body: Ref<String> get() = ref.child("body")
    val header: Ref<Map<String, Val<String>>> get() = ref.child("header")
    val trailer: Ref<Map<String, Val<String>>> get() = ref.child("trailer")
    val auth: HttpDoParamsRequestAuthRef get() = HttpDoParamsRequestAuthRef(ref.child("auth"))
}

/** HttpDoParams is what HttpDo takes. */
class HttpDoParams(
    /** The method of HTTP request */
    val method: Val<String>? = null,
    /** The url to request */
    val url: Val<String>? = null,
    /** The request config */
    val request: Val<HttpDoParamsRequest>? = null,
) : Val<HttpDoParams>, Published {
    override fun publish(): Any? = fields("method" to method, "url" to url, "request" to request)
}

/** HttpDoParamsRef reads a HttpDoParams through its fields. */
class HttpDoParamsRef(val ref: Ref<HttpDoParams>) {
    val method: Ref<String> get() = ref.child("method")
    val url: Ref<String> get() = ref.child("url")
    val request: HttpDoParamsRequestRef get() = HttpDoParamsRequestRef(ref.child("request"))
}

/** HttpDoReturns is what HttpDo returns. */
class HttpDoReturns(
    /** The body of the response */
    val body: Val<String>? = null,
    /** The header of the response */
    val header: Val<Map<String, Val<List<Val<String>>>>>? = null,
    /** The trailer of the response */
    val trailer: Val<Map<String, Val<List<Val<String>>>>>? = null,
    /** The status code of the response */
    val statusCode: Val<Long>? = null,
) : Val<HttpDoReturns>, Published {
    override fun publish(): Any? = fields("body" to body, "header" to header, "trailer" to trailer, "statusCode" to statusCode)
}

/** HttpDoReturnsRef reads a HttpDoReturns through its fields. */
class HttpDoReturnsRef(val ref: Ref<HttpDoReturns>) {
    val body: Ref<String> get() = ref.child("body")
    val header: Ref<Map<String, Val<List<Val<String>>>>> get() = ref.child("header")
    val trailer: Ref<Map<String, Val<List<Val<String>>>>> get() = ref.child("trailer")
    val statusCode: Ref<Long> get() = ref.child("statusCode")
}

/** The action http.#Do of vela/http. */
val HttpDo: Action<HttpDoParams, HttpDoReturns, HttpDoReturnsRef> = Action("vela/http", "http.#Do", ::HttpDoReturnsRef)

/** KubeGetParamsResourceMetadata is generated. */
class KubeGetParamsResourceMetadata(
    /** The name of the resource */
    val name: Val<String>? = null,
    /** The namespace of the resource */
    val namespace: Val<String>? = null,
) : Val<KubeGetParamsResourceMetadata>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** KubeGetParamsResourceMetadataRef reads a KubeGetParamsResourceMetadata through its fields. */
class KubeGetParamsResourceMetadataRef(val ref: Ref<KubeGetParamsResourceMetadata>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** KubeGetParamsResource is generated. */
class KubeGetParamsResource(
    /** The api version of the resource */
    val apiVersion: Val<String>? = null,
    /** The kind of the resource */
    val kind: Val<String>? = null,
    /** The metadata of the resource */
    val metadata: Val<KubeGetParamsResourceMetadata>? = null,
) : Val<KubeGetParamsResource>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata)
}

/** KubeGetParamsResourceRef reads a KubeGetParamsResource through its fields. */
class KubeGetParamsResourceRef(val ref: Ref<KubeGetParamsResource>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: KubeGetParamsResourceMetadataRef get() = KubeGetParamsResourceMetadataRef(ref.child("metadata"))
}

/** KubeGetParams is what KubeGet takes. */
class KubeGetParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resource to get */
    val resource: Val<KubeGetParamsResource>? = null,
) : Val<KubeGetParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "resource" to resource)
}

/** KubeGetParamsRef reads a KubeGetParams through its fields. */
class KubeGetParamsRef(val ref: Ref<KubeGetParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val resource: KubeGetParamsResourceRef get() = KubeGetParamsResourceRef(ref.child("resource"))
}

/** KubeGetReturns is what KubeGet returns. */
class KubeGetReturns : Val<KubeGetReturns>, Published {
    override fun publish(): Any? = fields()
}

/** KubeGetReturnsRef reads a KubeGetReturns through its fields. */
class KubeGetReturnsRef(val ref: Ref<KubeGetReturns>)

/** The action kube.#Get of vela/kube. */
val KubeGet: Action<KubeGetParams, KubeGetReturns, KubeGetReturnsRef> = Action("vela/kube", "kube.#Get", ::KubeGetReturnsRef)

/** KubeListParamsResource is generated. */
class KubeListParamsResource(
    /** The api version of the resource */
    val apiVersion: Val<String>? = null,
    /** The kind of the resource */
    val kind: Val<String>? = null,
) : Val<KubeListParamsResource>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind)
}

/** KubeListParamsResourceRef reads a KubeListParamsResource through its fields. */
class KubeListParamsResourceRef(val ref: Ref<KubeListParamsResource>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
}

/** KubeListParamsFilter is generated. */
class KubeListParamsFilter(
    /** The namespace to list the resources */
    val namespace: Val<String>? = null,
    /** The label selector to filter the resources */
    val matchingLabels: Val<Map<String, Val<Any?>>>? = null,
) : Val<KubeListParamsFilter>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "matchingLabels" to matchingLabels)
}

/** KubeListParamsFilterRef reads a KubeListParamsFilter through its fields. */
class KubeListParamsFilterRef(val ref: Ref<KubeListParamsFilter>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val matchingLabels: Ref<Map<String, Val<Any?>>> get() = ref.child("matchingLabels")
}

/** KubeListParams is what KubeList takes. */
class KubeListParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resource to list */
    val resource: Val<KubeListParamsResource>? = null,
    /** The filter to list the resources */
    val filter: Val<KubeListParamsFilter>? = null,
) : Val<KubeListParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "resource" to resource, "filter" to filter)
}

/** KubeListParamsRef reads a KubeListParams through its fields. */
class KubeListParamsRef(val ref: Ref<KubeListParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val resource: KubeListParamsResourceRef get() = KubeListParamsResourceRef(ref.child("resource"))
    val filter: KubeListParamsFilterRef get() = KubeListParamsFilterRef(ref.child("filter"))
}

/** KubeListReturns is what KubeList returns. */
class KubeListReturns : Val<KubeListReturns>, Published {
    override fun publish(): Any? = fields()
}

/** KubeListReturnsRef reads a KubeListReturns through its fields. */
class KubeListReturnsRef(val ref: Ref<KubeListReturns>)

/** The action kube.#List of vela/kube. */
val KubeList: Action<KubeListParams, KubeListReturns, KubeListReturnsRef> = Action("vela/kube", "kube.#List", ::KubeListReturnsRef)

/** PlatformInfoParams is what PlatformInfo takes. */
class PlatformInfoParams : Val<PlatformInfoParams>, Published {
    override fun publish(): Any? = fields()
}

/** PlatformInfoParamsRef reads a PlatformInfoParams through its fields. */
class PlatformInfoParamsRef(val ref: Ref<PlatformInfoParams>)

/** PlatformInfoReturns is what PlatformInfo returns. */
class PlatformInfoReturns(
    /** The KubeVela version, such as v1.13.0 */
    val version: Val<String>? = null,
    /** The commit it was built from */
    val revision: Val<String>? = null,
    /** The namespace KubeVela's own definitions are installed in */
    val namespace: Val<String>? = null,
    /** Whether each of KubeVela's feature gates is on */
    val featureGates: Val<Map<String, Val<Boolean>>>? = null,
) : Val<PlatformInfoReturns>, Published {
    override fun publish(): Any? = fields("version" to version, "revision" to revision, "namespace" to namespace, "featureGates" to featureGates)
}

/** PlatformInfoReturnsRef reads a PlatformInfoReturns through its fields. */
class PlatformInfoReturnsRef(val ref: Ref<PlatformInfoReturns>) {
    val version: Ref<String> get() = ref.child("version")
    val revision: Ref<String> get() = ref.child("revision")
    val namespace: Ref<String> get() = ref.child("namespace")
    val featureGates: Ref<Map<String, Val<Boolean>>> get() = ref.child("featureGates")
}

/** The action platform.#Info of vela/platform. */
val PlatformInfo: Action<PlatformInfoParams, PlatformInfoReturns, PlatformInfoReturnsRef> = Action("vela/platform", "platform.#Info", ::PlatformInfoReturnsRef)

/** PlatformDefinitionsParams is what PlatformDefinitions takes. */
class PlatformDefinitionsParams(
    /** Which definitions to read */
    val type: Val<String>? = null,
    /** Namespace they are installed in. Defaults to vela-system */
    val namespace: Val<String>? = null,
    /** Labels a definition must carry */
    val labels: Val<Map<String, Val<String>>>? = null,
) : Val<PlatformDefinitionsParams>, Published {
    override fun publish(): Any? = fields("type" to type, "namespace" to namespace, "labels" to labels)
}

/** PlatformDefinitionsParamsRef reads a PlatformDefinitionsParams through its fields. */
class PlatformDefinitionsParamsRef(val ref: Ref<PlatformDefinitionsParams>) {
    val type: Ref<String> get() = ref.child("type")
    val namespace: Ref<String> get() = ref.child("namespace")
    val labels: Ref<Map<String, Val<String>>> get() = ref.child("labels")
}

/** PlatformDefinitionsReturns is what PlatformDefinitions returns. */
class PlatformDefinitionsReturns(
    val definitions: Val<List<Val<Any?>>>? = null,
) : Val<PlatformDefinitionsReturns>, Published {
    override fun publish(): Any? = fields("definitions" to definitions)
}

/** PlatformDefinitionsReturnsRef reads a PlatformDefinitionsReturns through its fields. */
class PlatformDefinitionsReturnsRef(val ref: Ref<PlatformDefinitionsReturns>) {
    val definitions: Ref<List<Val<Any?>>> get() = ref.child("definitions")
}

/** The action platform.#Definitions of vela/platform. */
val PlatformDefinitions: Action<PlatformDefinitionsParams, PlatformDefinitionsReturns, PlatformDefinitionsReturnsRef> = Action("vela/platform", "platform.#Definitions", ::PlatformDefinitionsReturnsRef)

/** PlatformDefinitionParams is what PlatformDefinition takes. */
class PlatformDefinitionParams(
    /** The type of the definition */
    val type: Val<String>? = null,
    /** Its name, as an Application writes it and without a version */
    val name: Val<String>? = null,
    /** Namespace it is installed in. Defaults to vela-system */
    val namespace: Val<String>? = null,
) : Val<PlatformDefinitionParams>, Published {
    override fun publish(): Any? = fields("type" to type, "name" to name, "namespace" to namespace)
}

/** PlatformDefinitionParamsRef reads a PlatformDefinitionParams through its fields. */
class PlatformDefinitionParamsRef(val ref: Ref<PlatformDefinitionParams>) {
    val type: Ref<String> get() = ref.child("type")
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** PlatformDefinitionReturns is what PlatformDefinition returns. */
class PlatformDefinitionReturns(
    /** Whether the definition is installed. Every other field is empty when it is not */
    val found: Val<Boolean>? = null,
    /** The JSON Schema of its parameters. Absent when it could not be read, and message says why */
    val parameters: Val<Map<String, Val<Any?>>>? = null,
    /** The parameters that must be given, being required and without a default */
    val required: Val<List<Val<String>>>? = null,
    /** Why parameters is absent, or what it may lack. Empty otherwise */
    val message: Val<String>? = null,
) : Val<PlatformDefinitionReturns>, Published {
    override fun publish(): Any? = fields("found" to found, "parameters" to parameters, "required" to required, "message" to message)
}

/** PlatformDefinitionReturnsRef reads a PlatformDefinitionReturns through its fields. */
class PlatformDefinitionReturnsRef(val ref: Ref<PlatformDefinitionReturns>) {
    val found: Ref<Boolean> get() = ref.child("found")
    val parameters: Ref<Map<String, Val<Any?>>> get() = ref.child("parameters")
    val required: Ref<List<Val<String>>> get() = ref.child("required")
    val message: Ref<String> get() = ref.child("message")
}

/** The action platform.#Definition of vela/platform. */
val PlatformDefinition: Action<PlatformDefinitionParams, PlatformDefinitionReturns, PlatformDefinitionReturnsRef> = Action("vela/platform", "platform.#Definition", ::PlatformDefinitionReturnsRef)

/** PlatformAddonsParams is what PlatformAddons takes. */
class PlatformAddonsParams : Val<PlatformAddonsParams>, Published {
    override fun publish(): Any? = fields()
}

/** PlatformAddonsParamsRef reads a PlatformAddonsParams through its fields. */
class PlatformAddonsParamsRef(val ref: Ref<PlatformAddonsParams>)

/** PlatformAddonsReturns is what PlatformAddons returns. */
class PlatformAddonsReturns(
    val addons: Val<List<Val<Any?>>>? = null,
) : Val<PlatformAddonsReturns>, Published {
    override fun publish(): Any? = fields("addons" to addons)
}

/** PlatformAddonsReturnsRef reads a PlatformAddonsReturns through its fields. */
class PlatformAddonsReturnsRef(val ref: Ref<PlatformAddonsReturns>) {
    val addons: Ref<List<Val<Any?>>> get() = ref.child("addons")
}

/** The action platform.#Addons of vela/platform. */
val PlatformAddons: Action<PlatformAddonsParams, PlatformAddonsReturns, PlatformAddonsReturnsRef> = Action("vela/platform", "platform.#Addons", ::PlatformAddonsReturnsRef)

/** PlatformAddonParams is what PlatformAddon takes. */
class PlatformAddonParams(
    /** Name of the addon */
    val name: Val<String>? = null,
) : Val<PlatformAddonParams>, Published {
    override fun publish(): Any? = fields("name" to name)
}

/** PlatformAddonParamsRef reads a PlatformAddonParams through its fields. */
class PlatformAddonParamsRef(val ref: Ref<PlatformAddonParams>) {
    val name: Ref<String> get() = ref.child("name")
}

/** PlatformAddonReturns is what PlatformAddon returns. */
class PlatformAddonReturns(
    /** Whether the addon is enabled. Every other field is empty when it is not */
    val found: Val<Boolean>? = null,
) : Val<PlatformAddonReturns>, Published {
    override fun publish(): Any? = fields("found" to found)
}

/** PlatformAddonReturnsRef reads a PlatformAddonReturns through its fields. */
class PlatformAddonReturnsRef(val ref: Ref<PlatformAddonReturns>) {
    val found: Ref<Boolean> get() = ref.child("found")
}

/** The action platform.#Addon of vela/platform. */
val PlatformAddon: Action<PlatformAddonParams, PlatformAddonReturns, PlatformAddonReturnsRef> = Action("vela/platform", "platform.#Addon", ::PlatformAddonReturnsRef)

/** PlatformCratesParams is what PlatformCrates takes. */
class PlatformCratesParams : Val<PlatformCratesParams>, Published {
    override fun publish(): Any? = fields()
}

/** PlatformCratesParamsRef reads a PlatformCratesParams through its fields. */
class PlatformCratesParamsRef(val ref: Ref<PlatformCratesParams>)

/** PlatformCratesReturnsCratesLines is generated. */
class PlatformCratesReturnsCratesLines(
    /** The line, such as v1alpha1 */
    val apiVersion: Val<String>? = null,
    /** installed, pending, deprecated, retired or off */
    val state: Val<String>? = null,
    /** The definitions installed, as an Application names them */
    val definitions: Val<List<Val<String>>>? = null,
) : Val<PlatformCratesReturnsCratesLines>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "state" to state, "definitions" to definitions)
}

/** PlatformCratesReturnsCratesLinesRef reads a PlatformCratesReturnsCratesLines through its fields. */
class PlatformCratesReturnsCratesLinesRef(val ref: Ref<PlatformCratesReturnsCratesLines>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val state: Ref<String> get() = ref.child("state")
    val definitions: Ref<List<Val<String>>> get() = ref.child("definitions")
}

/** PlatformCratesReturnsCrates is generated. */
class PlatformCratesReturnsCrates(
    val name: Val<String>? = null,
    /** The version installed. Empty when its definitions were applied by hand */
    val version: Val<String>? = null,
    /** The crate registry it came from */
    val registry: Val<String>? = null,
    /** The addon that installed it, empty when none did */
    val addon: Val<String>? = null,
    val lines: Val<List<Val<PlatformCratesReturnsCratesLines>>>? = null,
) : Val<PlatformCratesReturnsCrates>, Published {
    override fun publish(): Any? = fields("name" to name, "version" to version, "registry" to registry, "addon" to addon, "lines" to lines)
}

/** PlatformCratesReturnsCratesRef reads a PlatformCratesReturnsCrates through its fields. */
class PlatformCratesReturnsCratesRef(val ref: Ref<PlatformCratesReturnsCrates>) {
    val name: Ref<String> get() = ref.child("name")
    val version: Ref<String> get() = ref.child("version")
    val registry: Ref<String> get() = ref.child("registry")
    val addon: Ref<String> get() = ref.child("addon")
    val lines: Ref<List<Val<PlatformCratesReturnsCratesLines>>> get() = ref.child("lines")
}

/** PlatformCratesReturns is what PlatformCrates returns. */
class PlatformCratesReturns(
    val crates: Val<List<Val<PlatformCratesReturnsCrates>>>? = null,
) : Val<PlatformCratesReturns>, Published {
    override fun publish(): Any? = fields("crates" to crates)
}

/** PlatformCratesReturnsRef reads a PlatformCratesReturns through its fields. */
class PlatformCratesReturnsRef(val ref: Ref<PlatformCratesReturns>) {
    val crates: Ref<List<Val<PlatformCratesReturnsCrates>>> get() = ref.child("crates")
}

/** The action platform.#Crates of vela/platform. */
val PlatformCrates: Action<PlatformCratesParams, PlatformCratesReturns, PlatformCratesReturnsRef> = Action("vela/platform", "platform.#Crates", ::PlatformCratesReturnsRef)

/** RegistryReadFileParams is what RegistryReadFile takes. */
class RegistryReadFileParams(
    /** Name of a registry configured in this cluster, as listed by `vela registry ls` */
    val registry: Val<String>? = null,
    /** Path of the file within the registry, relative to the registry's own root path */
    val path: Val<String>? = null,
    /** Branch, tag or commit to read at. Defaults to whatever the registry's URL pinned. */
    val ref: Val<String>? = null,
) : Val<RegistryReadFileParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "path" to path, "ref" to ref)
}

/** RegistryReadFileParamsRef reads a RegistryReadFileParams through its fields. */
class RegistryReadFileParamsRef(val ref: Ref<RegistryReadFileParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val path: Ref<String> get() = ref.child("path")
    val ref_: Ref<String> get() = ref.child("ref")
}

/** RegistryReadFileReturns is what RegistryReadFile returns. */
class RegistryReadFileReturns(
    /** The file contents, verbatim. Empty when found is false. */
    val content: Val<String>? = null,
    /** Whether the registry had the file. A missing file is reported here rather than as an error, so an optional file can be read and fallen back on. */
    val found: Val<Boolean>? = null,
) : Val<RegistryReadFileReturns>, Published {
    override fun publish(): Any? = fields("content" to content, "found" to found)
}

/** RegistryReadFileReturnsRef reads a RegistryReadFileReturns through its fields. */
class RegistryReadFileReturnsRef(val ref: Ref<RegistryReadFileReturns>) {
    val content: Ref<String> get() = ref.child("content")
    val found: Ref<Boolean> get() = ref.child("found")
}

/** The action registry.#ReadFile of vela/registry. */
val RegistryReadFile: Action<RegistryReadFileParams, RegistryReadFileReturns, RegistryReadFileReturnsRef> = Action("vela/registry", "registry.#ReadFile", ::RegistryReadFileReturnsRef)

/** RegistryMustReadFileParams is what RegistryMustReadFile takes. */
class RegistryMustReadFileParams(
    val registry: Val<String>? = null,
    val path: Val<String>? = null,
    val ref: Val<String>? = null,
) : Val<RegistryMustReadFileParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "path" to path, "ref" to ref)
}

/** RegistryMustReadFileParamsRef reads a RegistryMustReadFileParams through its fields. */
class RegistryMustReadFileParamsRef(val ref: Ref<RegistryMustReadFileParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val path: Ref<String> get() = ref.child("path")
    val ref_: Ref<String> get() = ref.child("ref")
}

/** RegistryMustReadFileReturns is what RegistryMustReadFile returns. */
class RegistryMustReadFileReturns(
    val content: Val<Any?>? = null,
    val found: Val<Boolean>? = null,
) : Val<RegistryMustReadFileReturns>, Published {
    override fun publish(): Any? = fields("content" to content, "found" to found)
}

/** RegistryMustReadFileReturnsRef reads a RegistryMustReadFileReturns through its fields. */
class RegistryMustReadFileReturnsRef(val ref: Ref<RegistryMustReadFileReturns>) {
    val content: Ref<Any?> get() = ref.child("content")
    val found: Ref<Boolean> get() = ref.child("found")
}

/** The action registry.#MustReadFile of vela/registry. */
val RegistryMustReadFile: Action<RegistryMustReadFileParams, RegistryMustReadFileReturns, RegistryMustReadFileReturnsRef> = Action("vela/registry", "registry.#MustReadFile", ::RegistryMustReadFileReturnsRef)

/** RegistryChartVersionsParams is what RegistryChartVersions takes. */
class RegistryChartVersionsParams(
    /** Name of a Helm repository registry */
    val registry: Val<String>? = null,
    /** The chart */
    val chart: Val<String>? = null,
) : Val<RegistryChartVersionsParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "chart" to chart)
}

/** RegistryChartVersionsParamsRef reads a RegistryChartVersionsParams through its fields. */
class RegistryChartVersionsParamsRef(val ref: Ref<RegistryChartVersionsParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val chart: Ref<String> get() = ref.child("chart")
}

/** RegistryChartVersionsReturns is what RegistryChartVersions returns. */
class RegistryChartVersionsReturns(
    val versions: Val<List<Val<String>>>? = null,
) : Val<RegistryChartVersionsReturns>, Published {
    override fun publish(): Any? = fields("versions" to versions)
}

/** RegistryChartVersionsReturnsRef reads a RegistryChartVersionsReturns through its fields. */
class RegistryChartVersionsReturnsRef(val ref: Ref<RegistryChartVersionsReturns>) {
    val versions: Ref<List<Val<String>>> get() = ref.child("versions")
}

/** The action registry.#ChartVersions of vela/registry. */
val RegistryChartVersions: Action<RegistryChartVersionsParams, RegistryChartVersionsReturns, RegistryChartVersionsReturnsRef> = Action("vela/registry", "registry.#ChartVersions", ::RegistryChartVersionsReturnsRef)

/** RegistryTagsParams is what RegistryTags takes. */
class RegistryTagsParams(
    /** Name of an OCI registry */
    val registry: Val<String>? = null,
    /** The repository within it */
    val repository: Val<String>? = null,
) : Val<RegistryTagsParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "repository" to repository)
}

/** RegistryTagsParamsRef reads a RegistryTagsParams through its fields. */
class RegistryTagsParamsRef(val ref: Ref<RegistryTagsParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val repository: Ref<String> get() = ref.child("repository")
}

/** RegistryTagsReturns is what RegistryTags returns. */
class RegistryTagsReturns(
    val tags: Val<List<Val<String>>>? = null,
) : Val<RegistryTagsReturns>, Published {
    override fun publish(): Any? = fields("tags" to tags)
}

/** RegistryTagsReturnsRef reads a RegistryTagsReturns through its fields. */
class RegistryTagsReturnsRef(val ref: Ref<RegistryTagsReturns>) {
    val tags: Ref<List<Val<String>>> get() = ref.child("tags")
}

/** The action registry.#Tags of vela/registry. */
val RegistryTags: Action<RegistryTagsParams, RegistryTagsReturns, RegistryTagsReturnsRef> = Action("vela/registry", "registry.#Tags", ::RegistryTagsReturnsRef)

/** RegistryDigestParams is what RegistryDigest takes. */
class RegistryDigestParams(
    /** Name of an OCI registry */
    val registry: Val<String>? = null,
    /** The repository within it */
    val repository: Val<String>? = null,
    /** The tag */
    val tag: Val<String>? = null,
) : Val<RegistryDigestParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "repository" to repository, "tag" to tag)
}

/** RegistryDigestParamsRef reads a RegistryDigestParams through its fields. */
class RegistryDigestParamsRef(val ref: Ref<RegistryDigestParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val repository: Ref<String> get() = ref.child("repository")
    val tag: Ref<String> get() = ref.child("tag")
}

/** RegistryDigestReturns is what RegistryDigest returns. */
class RegistryDigestReturns(
    val digest: Val<String>? = null,
) : Val<RegistryDigestReturns>, Published {
    override fun publish(): Any? = fields("digest" to digest)
}

/** RegistryDigestReturnsRef reads a RegistryDigestReturns through its fields. */
class RegistryDigestReturnsRef(val ref: Ref<RegistryDigestReturns>) {
    val digest: Ref<String> get() = ref.child("digest")
}

/** The action registry.#Digest of vela/registry. */
val RegistryDigest: Action<RegistryDigestParams, RegistryDigestReturns, RegistryDigestReturnsRef> = Action("vela/registry", "registry.#Digest", ::RegistryDigestReturnsRef)

/** RegistryRefsParams is what RegistryRefs takes. */
class RegistryRefsParams(
    /** Name of a git registry */
    val registry: Val<String>? = null,
) : Val<RegistryRefsParams>, Published {
    override fun publish(): Any? = fields("registry" to registry)
}

/** RegistryRefsParamsRef reads a RegistryRefsParams through its fields. */
class RegistryRefsParamsRef(val ref: Ref<RegistryRefsParams>) {
    val registry: Ref<String> get() = ref.child("registry")
}

/** RegistryRefsReturns is what RegistryRefs returns. */
class RegistryRefsReturns(
    /** The branch the registry's URL names, or else the remote's default */
    val branch: Val<String>? = null,
    val branches: Val<Map<String, Val<String>>>? = null,
    val tags: Val<Map<String, Val<String>>>? = null,
) : Val<RegistryRefsReturns>, Published {
    override fun publish(): Any? = fields("branch" to branch, "branches" to branches, "tags" to tags)
}

/** RegistryRefsReturnsRef reads a RegistryRefsReturns through its fields. */
class RegistryRefsReturnsRef(val ref: Ref<RegistryRefsReturns>) {
    val branch: Ref<String> get() = ref.child("branch")
    val branches: Ref<Map<String, Val<String>>> get() = ref.child("branches")
    val tags: Ref<Map<String, Val<String>>> get() = ref.child("tags")
}

/** The action registry.#Refs of vela/registry. */
val RegistryRefs: Action<RegistryRefsParams, RegistryRefsReturns, RegistryRefsReturnsRef> = Action("vela/registry", "registry.#Refs", ::RegistryRefsReturnsRef)

/** RegistryCrateVersionsParams is what RegistryCrateVersions takes. */
class RegistryCrateVersionsParams(
    /** Name of the registry */
    val registry: Val<String>? = null,
    /** The crate */
    val crate: Val<String>? = null,
) : Val<RegistryCrateVersionsParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "crate" to crate)
}

/** RegistryCrateVersionsParamsRef reads a RegistryCrateVersionsParams through its fields. */
class RegistryCrateVersionsParamsRef(val ref: Ref<RegistryCrateVersionsParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val crate: Ref<String> get() = ref.child("crate")
}

/** RegistryCrateVersionsReturns is what RegistryCrateVersions returns. */
class RegistryCrateVersionsReturns(
    val versions: Val<List<Val<String>>>? = null,
) : Val<RegistryCrateVersionsReturns>, Published {
    override fun publish(): Any? = fields("versions" to versions)
}

/** RegistryCrateVersionsReturnsRef reads a RegistryCrateVersionsReturns through its fields. */
class RegistryCrateVersionsReturnsRef(val ref: Ref<RegistryCrateVersionsReturns>) {
    val versions: Ref<List<Val<String>>> get() = ref.child("versions")
}

/** The action registry.#CrateVersions of vela/registry. */
val RegistryCrateVersions: Action<RegistryCrateVersionsParams, RegistryCrateVersionsReturns, RegistryCrateVersionsReturnsRef> = Action("vela/registry", "registry.#CrateVersions", ::RegistryCrateVersionsReturnsRef)

/** RegistryAddonVersionsParams is what RegistryAddonVersions takes. */
class RegistryAddonVersionsParams(
    /** Name of the addon registry */
    val registry: Val<String>? = null,
    /** The addon */
    val addon: Val<String>? = null,
) : Val<RegistryAddonVersionsParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "addon" to addon)
}

/** RegistryAddonVersionsParamsRef reads a RegistryAddonVersionsParams through its fields. */
class RegistryAddonVersionsParamsRef(val ref: Ref<RegistryAddonVersionsParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val addon: Ref<String> get() = ref.child("addon")
}

/** RegistryAddonVersionsReturns is what RegistryAddonVersions returns. */
class RegistryAddonVersionsReturns(
    val versions: Val<List<Val<String>>>? = null,
) : Val<RegistryAddonVersionsReturns>, Published {
    override fun publish(): Any? = fields("versions" to versions)
}

/** RegistryAddonVersionsReturnsRef reads a RegistryAddonVersionsReturns through its fields. */
class RegistryAddonVersionsReturnsRef(val ref: Ref<RegistryAddonVersionsReturns>) {
    val versions: Ref<List<Val<String>>> get() = ref.child("versions")
}

/** The action registry.#AddonVersions of vela/registry. */
val RegistryAddonVersions: Action<RegistryAddonVersionsParams, RegistryAddonVersionsReturns, RegistryAddonVersionsReturnsRef> = Action("vela/registry", "registry.#AddonVersions", ::RegistryAddonVersionsReturnsRef)

/** RegistryPathCommitParams is what RegistryPathCommit takes. */
class RegistryPathCommitParams(
    /** Name of a git registry */
    val registry: Val<String>? = null,
    /** The branch */
    val ref: Val<String>? = null,
    /** A file or directory in the repository, such as deploy/prod */
    val path: Val<String>? = null,
) : Val<RegistryPathCommitParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "ref" to ref, "path" to path)
}

/** RegistryPathCommitParamsRef reads a RegistryPathCommitParams through its fields. */
class RegistryPathCommitParamsRef(val ref: Ref<RegistryPathCommitParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val ref_: Ref<String> get() = ref.child("ref")
    val path: Ref<String> get() = ref.child("path")
}

/** RegistryPathCommitReturns is what RegistryPathCommit returns. */
class RegistryPathCommitReturns(
    /** The newest commit that changed the path; empty if none within the commits read */
    val commit: Val<String>? = null,
    /** The path's git object at the branch's tip */
    val tree: Val<String>? = null,
) : Val<RegistryPathCommitReturns>, Published {
    override fun publish(): Any? = fields("commit" to commit, "tree" to tree)
}

/** RegistryPathCommitReturnsRef reads a RegistryPathCommitReturns through its fields. */
class RegistryPathCommitReturnsRef(val ref: Ref<RegistryPathCommitReturns>) {
    val commit: Ref<String> get() = ref.child("commit")
    val tree: Ref<String> get() = ref.child("tree")
}

/** The action registry.#PathCommit of vela/registry. */
val RegistryPathCommit: Action<RegistryPathCommitParams, RegistryPathCommitReturns, RegistryPathCommitReturnsRef> = Action("vela/registry", "registry.#PathCommit", ::RegistryPathCommitReturnsRef)

/** VelaconfigReadParams is what VelaconfigRead takes. */
class VelaconfigReadParams(
    /** Name of the Config */
    val name: Val<String>? = null,
    /** Namespace it lives in. Defaults to vela-system. */
    val namespace: Val<String>? = null,
) : Val<VelaconfigReadParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** VelaconfigReadParamsRef reads a VelaconfigReadParams through its fields. */
class VelaconfigReadParamsRef(val ref: Ref<VelaconfigReadParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** VelaconfigReadReturnsTemplate is generated. */
class VelaconfigReadReturnsTemplate(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
) : Val<VelaconfigReadReturnsTemplate>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** VelaconfigReadReturnsTemplateRef reads a VelaconfigReadReturnsTemplate through its fields. */
class VelaconfigReadReturnsTemplateRef(val ref: Ref<VelaconfigReadReturnsTemplate>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** VelaconfigReadReturns is what VelaconfigRead returns. */
class VelaconfigReadReturns(
    /** The properties the Config was created with */
    val properties: Val<Map<String, Val<Any?>>>? = null,
    /** The ConfigTemplate it was rendered from */
    val template: Val<VelaconfigReadReturnsTemplate>? = null,
    /** Reference to the Secret the template's `output` rendered into */
    val output: Val<Any?>? = null,
    /** References to the template's `outputs`, under the names it gave them */
    val outputs: Val<Map<String, Val<Any?>>>? = null,
) : Val<VelaconfigReadReturns>, Published {
    override fun publish(): Any? = fields("properties" to properties, "template" to template, "output" to output, "outputs" to outputs)
}

/** VelaconfigReadReturnsRef reads a VelaconfigReadReturns through its fields. */
class VelaconfigReadReturnsRef(val ref: Ref<VelaconfigReadReturns>) {
    val properties: Ref<Map<String, Val<Any?>>> get() = ref.child("properties")
    val template: VelaconfigReadReturnsTemplateRef get() = VelaconfigReadReturnsTemplateRef(ref.child("template"))
    val output: Ref<Any?> get() = ref.child("output")
    val outputs: Ref<Map<String, Val<Any?>>> get() = ref.child("outputs")
}

/** The action velaconfig.#Read of vela/velaconfig. */
val VelaconfigRead: Action<VelaconfigReadParams, VelaconfigReadReturns, VelaconfigReadReturnsRef> = Action("vela/velaconfig", "velaconfig.#Read", ::VelaconfigReadReturnsRef)

/** The definition application.#Summary of vela/application. */
val ApplicationSummary: SchemaType = packageSchema("vela/application", "application.#Summary")

/** The definition application.#Step of vela/application. */
val ApplicationStep: SchemaType = packageSchema("vela/application", "application.#Step")

/** The definition cluster.#Cluster of vela/cluster. */
val ClusterCluster: SchemaType = packageSchema("vela/cluster", "cluster.#Cluster")

/** The definition config.#Summary of vela/config. */
val ConfigSummary: SchemaType = packageSchema("vela/config", "config.#Summary")

/** The definition config.#TemplateSummary of vela/config. */
val ConfigTemplateSummary: SchemaType = packageSchema("vela/config", "config.#TemplateSummary")

/** The definition config.#ObjectRef of vela/config. */
val ConfigObjectRef: SchemaType = packageSchema("vela/config", "config.#ObjectRef")

/** The definition http.#Get of vela/http. */
val HttpGet: SchemaType = packageSchema("vela/http", "http.#Get")

/** The definition http.#Post of vela/http. */
val HttpPost: SchemaType = packageSchema("vela/http", "http.#Post")

/** The definition http.#Put of vela/http. */
val HttpPut: SchemaType = packageSchema("vela/http", "http.#Put")

/** The definition http.#Patch of vela/http. */
val HttpPatch: SchemaType = packageSchema("vela/http", "http.#Patch")

/** The definition http.#Delete of vela/http. */
val HttpDelete: SchemaType = packageSchema("vela/http", "http.#Delete")

/** The definition http.#Connect of vela/http. */
val HttpConnect: SchemaType = packageSchema("vela/http", "http.#Connect")

/** The definition http.#OPTIONS of vela/http. */
val HttpOPTIONS: SchemaType = packageSchema("vela/http", "http.#OPTIONS")

/** The definition http.#TRACE of vela/http. */
val HttpTRACE: SchemaType = packageSchema("vela/http", "http.#TRACE")

/** The definition http.#Head of vela/http. */
val HttpHead: SchemaType = packageSchema("vela/http", "http.#Head")

/** The definition platform.#InstalledDefinition of vela/platform. */
val PlatformInstalledDefinition: SchemaType = packageSchema("vela/platform", "platform.#InstalledDefinition")

/** The definition platform.#EnabledAddon of vela/platform. */
val PlatformEnabledAddon: SchemaType = packageSchema("vela/platform", "platform.#EnabledAddon")

/** The definition velaconfig.#ObjectRef of vela/velaconfig. */
val VelaconfigObjectRef: SchemaType = packageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
