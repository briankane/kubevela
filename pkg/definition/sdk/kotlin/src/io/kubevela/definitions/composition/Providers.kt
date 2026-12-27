// Code generated from the provider packages; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.composition

import io.kubevela.definitions.*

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

/** CompositionDiffParams is what CompositionDiff takes. */
class CompositionDiffParams(
    val desired: Val<Map<String, Val<Any?>>>? = null,
    val live: Val<Any?>? = null,
    /** sets are dotted paths of lists whose order means nothing. */
    val sets: Val<List<Val<String>>>? = null,
) : Val<CompositionDiffParams>, Published {
    override fun publish(): Any? = fields("desired" to desired, "live" to live, "sets" to sets)
}

/** CompositionDiffParamsRef reads a CompositionDiffParams through its fields. */
class CompositionDiffParamsRef(val ref: Ref<CompositionDiffParams>) {
    val desired: Ref<Map<String, Val<Any?>>> get() = ref.child("desired")
    val live: Ref<Any?> get() = ref.child("live")
    val sets: Ref<List<Val<String>>> get() = ref.child("sets")
}

/** CompositionDiffReturns is what CompositionDiff returns. */
class CompositionDiffReturns(
    val fields: Val<List<Val<String>>>? = null,
) : Val<CompositionDiffReturns>, Published {
    override fun publish(): Any? = fields("fields" to fields)
}

/** CompositionDiffReturnsRef reads a CompositionDiffReturns through its fields. */
class CompositionDiffReturnsRef(val ref: Ref<CompositionDiffReturns>) {
    val fields: Ref<List<Val<String>>> get() = ref.child("fields")
}

/** The action composition.#Diff of vela/composition. */
val CompositionDiff: Action<CompositionDiffParams, CompositionDiffReturns, CompositionDiffReturnsRef> = Action("vela/composition", "composition.#Diff", ::CompositionDiffReturnsRef)

/** CompositionRecordParamsReplaces is generated. */
class CompositionRecordParamsReplaces(
    val kind: Val<String>? = null,
    val id: Val<Map<String, Val<Any?>>>? = null,
) : Val<CompositionRecordParamsReplaces>, Published {
    override fun publish(): Any? = fields("kind" to kind, "id" to id)
}

/** CompositionRecordParamsReplacesRef reads a CompositionRecordParamsReplaces through its fields. */
class CompositionRecordParamsReplacesRef(val ref: Ref<CompositionRecordParamsReplaces>) {
    val kind: Ref<String> get() = ref.child("kind")
    val id: Ref<Map<String, Val<Any?>>> get() = ref.child("id")
}

/** CompositionRecordParams is what CompositionRecord takes. */
class CompositionRecordParams(
    val kind: Val<String>? = null,
    val id: Val<Map<String, Val<Any?>>>? = null,
    val fields: Val<Map<String, Val<Any?>>>? = null,
    /** at is where the object is read from, and desired what this placement asked it to be: placements recording one object with different desired values conflict. */
    val at: Val<String>? = null,
    val desired: Val<Map<String, Val<Any?>>>? = null,
    /** secret is written before the record is kept, and its values may then appear in no record, output or dispatched object. */
    val secret: Val<Any?>? = null,
    /** replaces is a record dropped as this one is kept, such as the operation that made the object. */
    val replaces: Val<CompositionRecordParamsReplaces>? = null,
) : Val<CompositionRecordParams>, Published {
    override fun publish(): Any? = fields("kind" to kind, "id" to id, "fields" to fields, "at" to at, "desired" to desired, "secret" to secret, "replaces" to replaces)
}

/** CompositionRecordParamsRef reads a CompositionRecordParams through its fields. */
class CompositionRecordParamsRef(val ref: Ref<CompositionRecordParams>) {
    val kind: Ref<String> get() = ref.child("kind")
    val id: Ref<Map<String, Val<Any?>>> get() = ref.child("id")
    val fields: Ref<Map<String, Val<Any?>>> get() = ref.child("fields")
    val at: Ref<String> get() = ref.child("at")
    val desired: Ref<Map<String, Val<Any?>>> get() = ref.child("desired")
    val secret: Ref<Any?> get() = ref.child("secret")
    val replaces: CompositionRecordParamsReplacesRef get() = CompositionRecordParamsReplacesRef(ref.child("replaces"))
}

/** CompositionRecordReturns is what CompositionRecord returns. */
class CompositionRecordReturns : Val<CompositionRecordReturns>, Published {
    override fun publish(): Any? = fields()
}

/** CompositionRecordReturnsRef reads a CompositionRecordReturns through its fields. */
class CompositionRecordReturnsRef(val ref: Ref<CompositionRecordReturns>)

/** The action composition.#Record of vela/composition. */
val CompositionRecord: Action<CompositionRecordParams, CompositionRecordReturns, CompositionRecordReturnsRef> = Action("vela/composition", "composition.#Record", ::CompositionRecordReturnsRef)

/** CompositionForgetParams is what CompositionForget takes. */
class CompositionForgetParams(
    val kind: Val<String>? = null,
    val id: Val<Map<String, Val<Any?>>>? = null,
) : Val<CompositionForgetParams>, Published {
    override fun publish(): Any? = fields("kind" to kind, "id" to id)
}

/** CompositionForgetParamsRef reads a CompositionForgetParams through its fields. */
class CompositionForgetParamsRef(val ref: Ref<CompositionForgetParams>) {
    val kind: Ref<String> get() = ref.child("kind")
    val id: Ref<Map<String, Val<Any?>>> get() = ref.child("id")
}

/** CompositionForgetReturns is what CompositionForget returns. */
class CompositionForgetReturns : Val<CompositionForgetReturns>, Published {
    override fun publish(): Any? = fields()
}

/** CompositionForgetReturnsRef reads a CompositionForgetReturns through its fields. */
class CompositionForgetReturnsRef(val ref: Ref<CompositionForgetReturns>)

/** The action composition.#Forget of vela/composition. */
val CompositionForget: Action<CompositionForgetParams, CompositionForgetReturns, CompositionForgetReturnsRef> = Action("vela/composition", "composition.#Forget", ::CompositionForgetReturnsRef)

/** CompositionWriteSecretParams is what CompositionWriteSecret takes. */
class CompositionWriteSecretParams : Val<CompositionWriteSecretParams>, Published {
    override fun publish(): Any? = fields()
}

/** CompositionWriteSecretParamsRef reads a CompositionWriteSecretParams through its fields. */
class CompositionWriteSecretParamsRef(val ref: Ref<CompositionWriteSecretParams>)

/** CompositionWriteSecretReturns is what CompositionWriteSecret returns. */
class CompositionWriteSecretReturns : Val<CompositionWriteSecretReturns>, Published {
    override fun publish(): Any? = fields()
}

/** CompositionWriteSecretReturnsRef reads a CompositionWriteSecretReturns through its fields. */
class CompositionWriteSecretReturnsRef(val ref: Ref<CompositionWriteSecretReturns>)

/** The action composition.#WriteSecret of vela/composition. */
val CompositionWriteSecret: Action<CompositionWriteSecretParams, CompositionWriteSecretReturns, CompositionWriteSecretReturnsRef> = Action("vela/composition", "composition.#WriteSecret", ::CompositionWriteSecretReturnsRef)

/** CompositionClaimParams is what CompositionClaim takes. */
class CompositionClaimParams(
    val kind: Val<String>? = null,
    val at: Val<String>? = null,
    val desired: Val<Map<String, Val<Any?>>>? = null,
) : Val<CompositionClaimParams>, Published {
    override fun publish(): Any? = fields("kind" to kind, "at" to at, "desired" to desired)
}

/** CompositionClaimParamsRef reads a CompositionClaimParams through its fields. */
class CompositionClaimParamsRef(val ref: Ref<CompositionClaimParams>) {
    val kind: Ref<String> get() = ref.child("kind")
    val at: Ref<String> get() = ref.child("at")
    val desired: Ref<Map<String, Val<Any?>>> get() = ref.child("desired")
}

/** CompositionClaimReturns is what CompositionClaim returns. */
class CompositionClaimReturns(
    val ok: Val<Boolean>? = null,
) : Val<CompositionClaimReturns>, Published {
    override fun publish(): Any? = fields("ok" to ok)
}

/** CompositionClaimReturnsRef reads a CompositionClaimReturns through its fields. */
class CompositionClaimReturnsRef(val ref: Ref<CompositionClaimReturns>) {
    val ok: Ref<Boolean> get() = ref.child("ok")
}

/** The action composition.#Claim of vela/composition. */
val CompositionClaim: Action<CompositionClaimParams, CompositionClaimReturns, CompositionClaimReturnsRef> = Action("vela/composition", "composition.#Claim", ::CompositionClaimReturnsRef)

/** CompositionComponentParamsOutputs is generated. */
class CompositionComponentParamsOutputs(
    val name: Val<String>? = null,
    val valueFrom: Val<String>? = null,
) : Val<CompositionComponentParamsOutputs>, Published {
    override fun publish(): Any? = fields("name" to name, "valueFrom" to valueFrom)
}

/** CompositionComponentParamsOutputsRef reads a CompositionComponentParamsOutputs through its fields. */
class CompositionComponentParamsOutputsRef(val ref: Ref<CompositionComponentParamsOutputs>) {
    val name: Ref<String> get() = ref.child("name")
    val valueFrom: Ref<String> get() = ref.child("valueFrom")
}

/** CompositionComponentParams is what CompositionComponent takes. */
class CompositionComponentParams(
    val name: Val<String>? = null,
    val type: Val<String>? = null,
    val properties: Val<Map<String, Val<Any?>>>? = null,
    /** outputs names what a plain component passes on, each read from its live objects as an Application component's outputs are. */
    val outputs: Val<List<Val<CompositionComponentParamsOutputs>>>? = null,
) : Val<CompositionComponentParams>, Published {
    override fun publish(): Any? = fields("name" to name, "type" to type, "properties" to properties, "outputs" to outputs)
}

/** CompositionComponentParamsRef reads a CompositionComponentParams through its fields. */
class CompositionComponentParamsRef(val ref: Ref<CompositionComponentParams>) {
    val name: Ref<String> get() = ref.child("name")
    val type: Ref<String> get() = ref.child("type")
    val properties: Ref<Map<String, Val<Any?>>> get() = ref.child("properties")
    val outputs: Ref<List<Val<CompositionComponentParamsOutputs>>> get() = ref.child("outputs")
}

/** CompositionComponentReturns is what CompositionComponent returns. */
class CompositionComponentReturns(
    val settled: Val<Boolean>? = null,
    val healthy: Val<Boolean>? = null,
    val failed: Val<Boolean>? = null,
    val outputs: Val<Map<String, Val<Any?>>>? = null,
    val errs: Val<List<Val<String>>>? = null,
) : Val<CompositionComponentReturns>, Published {
    override fun publish(): Any? = fields("settled" to settled, "healthy" to healthy, "failed" to failed, "outputs" to outputs, "errs" to errs)
}

/** CompositionComponentReturnsRef reads a CompositionComponentReturns through its fields. */
class CompositionComponentReturnsRef(val ref: Ref<CompositionComponentReturns>) {
    val settled: Ref<Boolean> get() = ref.child("settled")
    val healthy: Ref<Boolean> get() = ref.child("healthy")
    val failed: Ref<Boolean> get() = ref.child("failed")
    val outputs: Ref<Map<String, Val<Any?>>> get() = ref.child("outputs")
    val errs: Ref<List<Val<String>>> get() = ref.child("errs")
}

/** The action composition.#Component of vela/composition. */
val CompositionComponent: Action<CompositionComponentParams, CompositionComponentReturns, CompositionComponentReturnsRef> = Action("vela/composition", "composition.#Component", ::CompositionComponentReturnsRef)

/** CompositionWaitParams is what CompositionWait takes. */
class CompositionWaitParams(
    val `continue`: Val<Boolean>? = null,
    val message: Val<String>? = null,
) : Val<CompositionWaitParams>, Published {
    override fun publish(): Any? = fields("continue" to `continue`, "message" to message)
}

/** CompositionWaitParamsRef reads a CompositionWaitParams through its fields. */
class CompositionWaitParamsRef(val ref: Ref<CompositionWaitParams>) {
    val `continue`: Ref<Boolean> get() = ref.child("continue")
    val message: Ref<String> get() = ref.child("message")
}

/** CompositionWaitReturns is what CompositionWait returns. */
class CompositionWaitReturns : Val<CompositionWaitReturns>, Published {
    override fun publish(): Any? = fields()
}

/** CompositionWaitReturnsRef reads a CompositionWaitReturns through its fields. */
class CompositionWaitReturnsRef(val ref: Ref<CompositionWaitReturns>)

/** The action composition.#Wait of vela/composition. */
val CompositionWait: Action<CompositionWaitParams, CompositionWaitReturns, CompositionWaitReturnsRef> = Action("vela/composition", "composition.#Wait", ::CompositionWaitReturnsRef)

/** ConfigReadConfigParams is what ConfigReadConfig takes. */
class ConfigReadConfigParams(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
) : Val<ConfigReadConfigParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** ConfigReadConfigParamsRef reads a ConfigReadConfigParams through its fields. */
class ConfigReadConfigParamsRef(val ref: Ref<ConfigReadConfigParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** ConfigReadConfigReturns is what ConfigReadConfig returns. */
class ConfigReadConfigReturns(
    val config: Val<Map<String, Val<Any?>>>? = null,
) : Val<ConfigReadConfigReturns>, Published {
    override fun publish(): Any? = fields("config" to config)
}

/** ConfigReadConfigReturnsRef reads a ConfigReadConfigReturns through its fields. */
class ConfigReadConfigReturnsRef(val ref: Ref<ConfigReadConfigReturns>) {
    val config: Ref<Map<String, Val<Any?>>> get() = ref.child("config")
}

/** The action config.#ReadConfig of vela/config. */
val ConfigReadConfig: Action<ConfigReadConfigParams, ConfigReadConfigReturns, ConfigReadConfigReturnsRef> = Action("vela/config", "config.#ReadConfig", ::ConfigReadConfigReturnsRef)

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

/** KubeApplyParamsOptionsThreeWayMergePatch is generated. */
class KubeApplyParamsOptionsThreeWayMergePatch(
    /** The strategy to apply the resource */
    val enabled: Val<Boolean>? = null,
    /** The annotation prefix to use for the three way merge patch */
    val annotationPrefix: Val<String>? = null,
) : Val<KubeApplyParamsOptionsThreeWayMergePatch>, Published {
    override fun publish(): Any? = fields("enabled" to enabled, "annotationPrefix" to annotationPrefix)
}

/** KubeApplyParamsOptionsThreeWayMergePatchRef reads a KubeApplyParamsOptionsThreeWayMergePatch through its fields. */
class KubeApplyParamsOptionsThreeWayMergePatchRef(val ref: Ref<KubeApplyParamsOptionsThreeWayMergePatch>) {
    val enabled: Ref<Boolean> get() = ref.child("enabled")
    val annotationPrefix: Ref<String> get() = ref.child("annotationPrefix")
}

/** KubeApplyParamsOptions is generated. */
class KubeApplyParamsOptions(
    /** The strategy to apply the resource */
    val threeWayMergePatch: Val<KubeApplyParamsOptionsThreeWayMergePatch>? = null,
) : Val<KubeApplyParamsOptions>, Published {
    override fun publish(): Any? = fields("threeWayMergePatch" to threeWayMergePatch)
}

/** KubeApplyParamsOptionsRef reads a KubeApplyParamsOptions through its fields. */
class KubeApplyParamsOptionsRef(val ref: Ref<KubeApplyParamsOptions>) {
    val threeWayMergePatch: KubeApplyParamsOptionsThreeWayMergePatchRef get() = KubeApplyParamsOptionsThreeWayMergePatchRef(ref.child("threeWayMergePatch"))
}

/** KubeApplyParams is what KubeApply takes. */
class KubeApplyParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resource to apply */
    val resource: Val<Map<String, Val<Any?>>>? = null,
    /** The options to apply */
    val options: Val<KubeApplyParamsOptions>? = null,
) : Val<KubeApplyParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "resource" to resource, "options" to options)
}

/** KubeApplyParamsRef reads a KubeApplyParams through its fields. */
class KubeApplyParamsRef(val ref: Ref<KubeApplyParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val resource: Ref<Map<String, Val<Any?>>> get() = ref.child("resource")
    val options: KubeApplyParamsOptionsRef get() = KubeApplyParamsOptionsRef(ref.child("options"))
}

/** KubeApplyReturns is what KubeApply returns. */
class KubeApplyReturns : Val<KubeApplyReturns>, Published {
    override fun publish(): Any? = fields()
}

/** KubeApplyReturnsRef reads a KubeApplyReturns through its fields. */
class KubeApplyReturnsRef(val ref: Ref<KubeApplyReturns>)

/** The action kube.#Apply of vela/kube. */
val KubeApply: Action<KubeApplyParams, KubeApplyReturns, KubeApplyReturnsRef> = Action("vela/kube", "kube.#Apply", ::KubeApplyReturnsRef)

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

/** KubePatchParamsResourceMetadata is generated. */
class KubePatchParamsResourceMetadata(
    /** The name of the resource */
    val name: Val<String>? = null,
    /** The namespace of the resource */
    val namespace: Val<String>? = null,
) : Val<KubePatchParamsResourceMetadata>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** KubePatchParamsResourceMetadataRef reads a KubePatchParamsResourceMetadata through its fields. */
class KubePatchParamsResourceMetadataRef(val ref: Ref<KubePatchParamsResourceMetadata>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** KubePatchParamsResource is generated. */
class KubePatchParamsResource(
    /** The api version of the resource */
    val apiVersion: Val<String>? = null,
    /** The kind of the resource */
    val kind: Val<String>? = null,
    /** The metadata of the resource */
    val metadata: Val<KubePatchParamsResourceMetadata>? = null,
) : Val<KubePatchParamsResource>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata)
}

/** KubePatchParamsResourceRef reads a KubePatchParamsResource through its fields. */
class KubePatchParamsResourceRef(val ref: Ref<KubePatchParamsResource>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: KubePatchParamsResourceMetadataRef get() = KubePatchParamsResourceMetadataRef(ref.child("metadata"))
}

/** KubePatchParams is what KubePatch takes. */
class KubePatchParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resource to patch */
    val resource: Val<KubePatchParamsResource>? = null,
    /** The patch to be applied to the resource with kubernetes patch */
    val patch: Val<Any?>? = null,
) : Val<KubePatchParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "resource" to resource, "patch" to patch)
}

/** KubePatchParamsRef reads a KubePatchParams through its fields. */
class KubePatchParamsRef(val ref: Ref<KubePatchParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val resource: KubePatchParamsResourceRef get() = KubePatchParamsResourceRef(ref.child("resource"))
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

/** The definition composition.#SecretData of vela/composition. */
val CompositionSecretData: SchemaType = packageSchema("vela/composition", "composition.#SecretData")

/** The definition composition.#Resource of vela/composition. */
val CompositionResource: SchemaType = packageSchema("vela/composition", "composition.#Resource")

/** The definition composition.#Observe of vela/composition. */
val CompositionObserve: SchemaType = packageSchema("vela/composition", "composition.#Observe")

/** The definition composition.#Remove of vela/composition. */
val CompositionRemove: SchemaType = packageSchema("vela/composition", "composition.#Remove")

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
