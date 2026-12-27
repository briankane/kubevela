// Code generated from the provider packages; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.action

import io.kubevela.definitions.*

/** ApplicationRestartWorkflowParams is what ApplicationRestartWorkflow takes. */
class ApplicationRestartWorkflowParams : Val<ApplicationRestartWorkflowParams>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationRestartWorkflowParamsRef reads a ApplicationRestartWorkflowParams through its fields. */
class ApplicationRestartWorkflowParamsRef(val ref: Ref<ApplicationRestartWorkflowParams>)

/** ApplicationRestartWorkflowReturns is what ApplicationRestartWorkflow returns. */
class ApplicationRestartWorkflowReturns : Val<ApplicationRestartWorkflowReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationRestartWorkflowReturnsRef reads a ApplicationRestartWorkflowReturns through its fields. */
class ApplicationRestartWorkflowReturnsRef(val ref: Ref<ApplicationRestartWorkflowReturns>)

/** The action application.#RestartWorkflow of vela/application. */
val ApplicationRestartWorkflow: Action<ApplicationRestartWorkflowParams, ApplicationRestartWorkflowReturns, ApplicationRestartWorkflowReturnsRef> = Action("vela/application", "application.#RestartWorkflow", ::ApplicationRestartWorkflowReturnsRef)

/** ApplicationUpdateRevisionParams is what ApplicationUpdateRevision takes. */
class ApplicationUpdateRevisionParams(
    /** The publishVersion to set. Left out, an integer one goes up by one; the current one writes nothing */
    val version: Val<String>? = null,
) : Val<ApplicationUpdateRevisionParams>, Published {
    override fun publish(): Any? = fields("version" to version)
}

/** ApplicationUpdateRevisionParamsRef reads a ApplicationUpdateRevisionParams through its fields. */
class ApplicationUpdateRevisionParamsRef(val ref: Ref<ApplicationUpdateRevisionParams>) {
    val version: Ref<String> get() = ref.child("version")
}

/** ApplicationUpdateRevisionReturns is what ApplicationUpdateRevision returns. */
class ApplicationUpdateRevisionReturns : Val<ApplicationUpdateRevisionReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationUpdateRevisionReturnsRef reads a ApplicationUpdateRevisionReturns through its fields. */
class ApplicationUpdateRevisionReturnsRef(val ref: Ref<ApplicationUpdateRevisionReturns>)

/** The action application.#UpdateRevision of vela/application. */
val ApplicationUpdateRevision: Action<ApplicationUpdateRevisionParams, ApplicationUpdateRevisionReturns, ApplicationUpdateRevisionReturnsRef> = Action("vela/application", "application.#UpdateRevision", ::ApplicationUpdateRevisionReturnsRef)

/** ApplicationSuspendParams is what ApplicationSuspend takes. */
class ApplicationSuspendParams(
    /** The step to suspend. Left out, the whole workflow */
    val step: Val<String>? = null,
) : Val<ApplicationSuspendParams>, Published {
    override fun publish(): Any? = fields("step" to step)
}

/** ApplicationSuspendParamsRef reads a ApplicationSuspendParams through its fields. */
class ApplicationSuspendParamsRef(val ref: Ref<ApplicationSuspendParams>) {
    val step: Ref<String> get() = ref.child("step")
}

/** ApplicationSuspendReturns is what ApplicationSuspend returns. */
class ApplicationSuspendReturns : Val<ApplicationSuspendReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationSuspendReturnsRef reads a ApplicationSuspendReturns through its fields. */
class ApplicationSuspendReturnsRef(val ref: Ref<ApplicationSuspendReturns>)

/** The action application.#Suspend of vela/application. */
val ApplicationSuspend: Action<ApplicationSuspendParams, ApplicationSuspendReturns, ApplicationSuspendReturnsRef> = Action("vela/application", "application.#Suspend", ::ApplicationSuspendReturnsRef)

/** ApplicationResumeParams is what ApplicationResume takes. */
class ApplicationResumeParams(
    /** The step to resume. Left out, the whole workflow */
    val step: Val<String>? = null,
) : Val<ApplicationResumeParams>, Published {
    override fun publish(): Any? = fields("step" to step)
}

/** ApplicationResumeParamsRef reads a ApplicationResumeParams through its fields. */
class ApplicationResumeParamsRef(val ref: Ref<ApplicationResumeParams>) {
    val step: Ref<String> get() = ref.child("step")
}

/** ApplicationResumeReturns is what ApplicationResume returns. */
class ApplicationResumeReturns : Val<ApplicationResumeReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationResumeReturnsRef reads a ApplicationResumeReturns through its fields. */
class ApplicationResumeReturnsRef(val ref: Ref<ApplicationResumeReturns>)

/** The action application.#Resume of vela/application. */
val ApplicationResume: Action<ApplicationResumeParams, ApplicationResumeReturns, ApplicationResumeReturnsRef> = Action("vela/application", "application.#Resume", ::ApplicationResumeReturnsRef)

/** ApplicationTerminateParams is what ApplicationTerminate takes. */
class ApplicationTerminateParams : Val<ApplicationTerminateParams>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationTerminateParamsRef reads a ApplicationTerminateParams through its fields. */
class ApplicationTerminateParamsRef(val ref: Ref<ApplicationTerminateParams>)

/** ApplicationTerminateReturns is what ApplicationTerminate returns. */
class ApplicationTerminateReturns : Val<ApplicationTerminateReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationTerminateReturnsRef reads a ApplicationTerminateReturns through its fields. */
class ApplicationTerminateReturnsRef(val ref: Ref<ApplicationTerminateReturns>)

/** The action application.#Terminate of vela/application. */
val ApplicationTerminate: Action<ApplicationTerminateParams, ApplicationTerminateReturns, ApplicationTerminateReturnsRef> = Action("vela/application", "application.#Terminate", ::ApplicationTerminateReturnsRef)

/** ApplicationRestartStepParams is what ApplicationRestartStep takes. */
class ApplicationRestartStepParams(
    /** The step to run again, with the steps after it */
    val step: Val<String>? = null,
) : Val<ApplicationRestartStepParams>, Published {
    override fun publish(): Any? = fields("step" to step)
}

/** ApplicationRestartStepParamsRef reads a ApplicationRestartStepParams through its fields. */
class ApplicationRestartStepParamsRef(val ref: Ref<ApplicationRestartStepParams>) {
    val step: Ref<String> get() = ref.child("step")
}

/** ApplicationRestartStepReturns is what ApplicationRestartStep returns. */
class ApplicationRestartStepReturns : Val<ApplicationRestartStepReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationRestartStepReturnsRef reads a ApplicationRestartStepReturns through its fields. */
class ApplicationRestartStepReturnsRef(val ref: Ref<ApplicationRestartStepReturns>)

/** The action application.#RestartStep of vela/application. */
val ApplicationRestartStep: Action<ApplicationRestartStepParams, ApplicationRestartStepReturns, ApplicationRestartStepReturnsRef> = Action("vela/application", "application.#RestartStep", ::ApplicationRestartStepReturnsRef)

/** ApplicationRollbackParams is what ApplicationRollback takes. */
class ApplicationRollbackParams : Val<ApplicationRollbackParams>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationRollbackParamsRef reads a ApplicationRollbackParams through its fields. */
class ApplicationRollbackParamsRef(val ref: Ref<ApplicationRollbackParams>)

/** ApplicationRollbackReturns is what ApplicationRollback returns. */
class ApplicationRollbackReturns : Val<ApplicationRollbackReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationRollbackReturnsRef reads a ApplicationRollbackReturns through its fields. */
class ApplicationRollbackReturnsRef(val ref: Ref<ApplicationRollbackReturns>)

/** The action application.#Rollback of vela/application. */
val ApplicationRollback: Action<ApplicationRollbackParams, ApplicationRollbackReturns, ApplicationRollbackReturnsRef> = Action("vela/application", "application.#Rollback", ::ApplicationRollbackReturnsRef)

/** ApplicationPauseReconciliationParams is what ApplicationPauseReconciliation takes. */
class ApplicationPauseReconciliationParams : Val<ApplicationPauseReconciliationParams>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationPauseReconciliationParamsRef reads a ApplicationPauseReconciliationParams through its fields. */
class ApplicationPauseReconciliationParamsRef(val ref: Ref<ApplicationPauseReconciliationParams>)

/** ApplicationPauseReconciliationReturns is what ApplicationPauseReconciliation returns. */
class ApplicationPauseReconciliationReturns : Val<ApplicationPauseReconciliationReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationPauseReconciliationReturnsRef reads a ApplicationPauseReconciliationReturns through its fields. */
class ApplicationPauseReconciliationReturnsRef(val ref: Ref<ApplicationPauseReconciliationReturns>)

/** The action application.#PauseReconciliation of vela/application. */
val ApplicationPauseReconciliation: Action<ApplicationPauseReconciliationParams, ApplicationPauseReconciliationReturns, ApplicationPauseReconciliationReturnsRef> = Action("vela/application", "application.#PauseReconciliation", ::ApplicationPauseReconciliationReturnsRef)

/** ApplicationResumeReconciliationParams is what ApplicationResumeReconciliation takes. */
class ApplicationResumeReconciliationParams : Val<ApplicationResumeReconciliationParams>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationResumeReconciliationParamsRef reads a ApplicationResumeReconciliationParams through its fields. */
class ApplicationResumeReconciliationParamsRef(val ref: Ref<ApplicationResumeReconciliationParams>)

/** ApplicationResumeReconciliationReturns is what ApplicationResumeReconciliation returns. */
class ApplicationResumeReconciliationReturns : Val<ApplicationResumeReconciliationReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationResumeReconciliationReturnsRef reads a ApplicationResumeReconciliationReturns through its fields. */
class ApplicationResumeReconciliationReturnsRef(val ref: Ref<ApplicationResumeReconciliationReturns>)

/** The action application.#ResumeReconciliation of vela/application. */
val ApplicationResumeReconciliation: Action<ApplicationResumeReconciliationParams, ApplicationResumeReconciliationReturns, ApplicationResumeReconciliationReturnsRef> = Action("vela/application", "application.#ResumeReconciliation", ::ApplicationResumeReconciliationReturnsRef)

/** ApplicationRestartComponentParams is what ApplicationRestartComponent takes. */
class ApplicationRestartComponentParams(
    /** The component whose Deployments, StatefulSets and DaemonSets roll their pods */
    val component: Val<String>? = null,
) : Val<ApplicationRestartComponentParams>, Published {
    override fun publish(): Any? = fields("component" to component)
}

/** ApplicationRestartComponentParamsRef reads a ApplicationRestartComponentParams through its fields. */
class ApplicationRestartComponentParamsRef(val ref: Ref<ApplicationRestartComponentParams>) {
    val component: Ref<String> get() = ref.child("component")
}

/** ApplicationRestartComponentReturns is what ApplicationRestartComponent returns. */
class ApplicationRestartComponentReturns : Val<ApplicationRestartComponentReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ApplicationRestartComponentReturnsRef reads a ApplicationRestartComponentReturns through its fields. */
class ApplicationRestartComponentReturnsRef(val ref: Ref<ApplicationRestartComponentReturns>)

/** The action application.#RestartComponent of vela/application. */
val ApplicationRestartComponent: Action<ApplicationRestartComponentParams, ApplicationRestartComponentReturns, ApplicationRestartComponentReturnsRef> = Action("vela/application", "application.#RestartComponent", ::ApplicationRestartComponentReturnsRef)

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

/** KubeApplyParams is what KubeApply takes. */
class KubeApplyParams(
    /** The hub only: leave it out */
    val cluster: Val<String>? = null,
    /** The resource to apply, with server-side apply */
    val resource: Val<Map<String, Val<Any?>>>? = null,
) : Val<KubeApplyParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "resource" to resource)
}

/** KubeApplyParamsRef reads a KubeApplyParams through its fields. */
class KubeApplyParamsRef(val ref: Ref<KubeApplyParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val resource: Ref<Map<String, Val<Any?>>> get() = ref.child("resource")
}

/** KubeApplyReturns is what KubeApply returns. */
class KubeApplyReturns : Val<KubeApplyReturns>, Published {
    override fun publish(): Any? = fields()
}

/** KubeApplyReturnsRef reads a KubeApplyReturns through its fields. */
class KubeApplyReturnsRef(val ref: Ref<KubeApplyReturns>)

/** The action kube.#Apply of vela/kube. */
val KubeApply: Action<KubeApplyParams, KubeApplyReturns, KubeApplyReturnsRef> = Action("vela/kube", "kube.#Apply", ::KubeApplyReturnsRef)

/** KubeGetParams is what KubeGet takes. */
class KubeGetParams(
    /** The hub only: leave it out */
    val cluster: Val<String>? = null,
    /** The resource to get */
    val resource: Val<Any?>? = null,
) : Val<KubeGetParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "resource" to resource)
}

/** KubeGetParamsRef reads a KubeGetParams through its fields. */
class KubeGetParamsRef(val ref: Ref<KubeGetParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val resource: Ref<Any?> get() = ref.child("resource")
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
    val apiVersion: Val<String>? = null,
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
    /** The Application's namespace, or left out */
    val namespace: Val<String>? = null,
    /** The labels to match */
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
    /** The hub only: leave it out */
    val cluster: Val<String>? = null,
    /** The kind to list */
    val resource: Val<KubeListParamsResource>? = null,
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

/** KubePatchParams is what KubePatch takes. */
class KubePatchParams(
    /** The hub only: leave it out */
    val cluster: Val<String>? = null,
    /** The resource to patch */
    val resource: Val<Any?>? = null,
    /** The Kubernetes patch */
    val patch: Val<Any?>? = null,
) : Val<KubePatchParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "resource" to resource, "patch" to patch)
}

/** KubePatchParamsRef reads a KubePatchParams through its fields. */
class KubePatchParamsRef(val ref: Ref<KubePatchParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val resource: Ref<Any?> get() = ref.child("resource")
    val patch: Ref<Any?> get() = ref.child("patch")
}

/** KubePatchReturns is what KubePatch returns. */
class KubePatchReturns : Val<KubePatchReturns>, Published {
    override fun publish(): Any? = fields()
}

/** KubePatchReturnsRef reads a KubePatchReturns through its fields. */
class KubePatchReturnsRef(val ref: Ref<KubePatchReturns>)

/** The action kube.#Patch of vela/kube. */
val KubePatch: Action<KubePatchParams, KubePatchReturns, KubePatchReturnsRef> = Action("vela/kube", "kube.#Patch", ::KubePatchReturnsRef)

/** NotifySlackParams is what NotifySlack takes. */
class NotifySlackParams(
    /** A Config whose url property is a Slack incoming webhook */
    val config: Val<String>? = null,
    /** The message, in Slack's mrkdwn */
    val text: Val<String>? = null,
    /** Slack Block Kit blocks, shown in place of text where Slack can */
    val blocks: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
) : Val<NotifySlackParams>, Published {
    override fun publish(): Any? = fields("config" to config, "text" to text, "blocks" to blocks)
}

/** NotifySlackParamsRef reads a NotifySlackParams through its fields. */
class NotifySlackParamsRef(val ref: Ref<NotifySlackParams>) {
    val config: Ref<String> get() = ref.child("config")
    val text: Ref<String> get() = ref.child("text")
    val blocks: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("blocks")
}

/** NotifySlackReturns is what NotifySlack returns. */
class NotifySlackReturns : Val<NotifySlackReturns>, Published {
    override fun publish(): Any? = fields()
}

/** NotifySlackReturnsRef reads a NotifySlackReturns through its fields. */
class NotifySlackReturnsRef(val ref: Ref<NotifySlackReturns>)

/** The action notify.#Slack of vela/notify. */
val NotifySlack: Action<NotifySlackParams, NotifySlackReturns, NotifySlackReturnsRef> = Action("vela/notify", "notify.#Slack", ::NotifySlackReturnsRef)

/** NotifyWebhookParams is what NotifyWebhook takes. */
class NotifyWebhookParams(
    /** A Config whose url property is the endpoint, with optional headers */
    val config: Val<String>? = null,
    /** The JSON object to POST */
    val body: Val<Map<String, Val<Any?>>>? = null,
) : Val<NotifyWebhookParams>, Published {
    override fun publish(): Any? = fields("config" to config, "body" to body)
}

/** NotifyWebhookParamsRef reads a NotifyWebhookParams through its fields. */
class NotifyWebhookParamsRef(val ref: Ref<NotifyWebhookParams>) {
    val config: Ref<String> get() = ref.child("config")
    val body: Ref<Map<String, Val<Any?>>> get() = ref.child("body")
}

/** NotifyWebhookReturns is what NotifyWebhook returns. */
class NotifyWebhookReturns : Val<NotifyWebhookReturns>, Published {
    override fun publish(): Any? = fields()
}

/** NotifyWebhookReturnsRef reads a NotifyWebhookReturns through its fields. */
class NotifyWebhookReturnsRef(val ref: Ref<NotifyWebhookReturns>)

/** The action notify.#Webhook of vela/notify. */
val NotifyWebhook: Action<NotifyWebhookParams, NotifyWebhookReturns, NotifyWebhookReturnsRef> = Action("vela/notify", "notify.#Webhook", ::NotifyWebhookReturnsRef)

/** UtilTruncateParams is what UtilTruncate takes. */
class UtilTruncateParams(
    /** The raw desired value */
    val value: Val<String>? = null,
    /** The hard length cap (counted in runes), applied to the whole result */
    val maxLength: Val<Long>? = null,
    /** Delimiter joining the prefix, truncated base, and hash suffix */
    val delimiter: Val<String>? = null,
    /** Number of hex chars in the uniqueness suffix, at most 64 (the width of a sha256 digest) */
    val hashLength: Val<Long>? = null,
    /** Prefix always preserved verbatim and counted against maxLength */
    val prefix: Val<String>? = null,
    /** Trim the base back to the last delimiter so it never ends in a partial segment */
    val preserveSegments: Val<Boolean>? = null,
) : Val<UtilTruncateParams>, Published {
    override fun publish(): Any? = fields("value" to value, "maxLength" to maxLength, "delimiter" to delimiter, "hashLength" to hashLength, "prefix" to prefix, "preserveSegments" to preserveSegments)
}

/** UtilTruncateParamsRef reads a UtilTruncateParams through its fields. */
class UtilTruncateParamsRef(val ref: Ref<UtilTruncateParams>) {
    val value: Ref<String> get() = ref.child("value")
    val maxLength: Ref<Long> get() = ref.child("maxLength")
    val delimiter: Ref<String> get() = ref.child("delimiter")
    val hashLength: Ref<Long> get() = ref.child("hashLength")
    val prefix: Ref<String> get() = ref.child("prefix")
    val preserveSegments: Ref<Boolean> get() = ref.child("preserveSegments")
}

/** UtilTruncateReturns is what UtilTruncate returns. */
class UtilTruncateReturns(
    /** The value, guaranteed <= maxLength runes */
    val value: Val<String>? = null,
) : Val<UtilTruncateReturns>, Published {
    override fun publish(): Any? = fields("value" to value)
}

/** UtilTruncateReturnsRef reads a UtilTruncateReturns through its fields. */
class UtilTruncateReturnsRef(val ref: Ref<UtilTruncateReturns>) {
    val value: Ref<String> get() = ref.child("value")
}

/** The action util.#Truncate of vela/util. */
val UtilTruncate: Action<UtilTruncateParams, UtilTruncateReturns, UtilTruncateReturnsRef> = Action("vela/util", "util.#Truncate", ::UtilTruncateReturnsRef)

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

/** The definition kube.#reference of vela/kube. */
val Kubereference: SchemaType = packageSchema("vela/kube", "kube.#reference")
