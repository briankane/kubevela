// Code generated from the provider packages; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.source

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

/** HttpDoParamsRequest is generated. */
class HttpDoParamsRequest(
    /** The request body */
    val body: Val<String>? = null,
    /** The header of the request */
    val header: Val<Map<String, Val<String>>>? = null,
    /** The trailer of the request */
    val trailer: Val<Map<String, Val<String>>>? = null,
) : Val<HttpDoParamsRequest>, Published {
    override fun publish(): Any? = fields("body" to body, "header" to header, "trailer" to trailer)
}

/** HttpDoParamsRequestRef reads a HttpDoParamsRequest through its fields. */
class HttpDoParamsRequestRef(val ref: Ref<HttpDoParamsRequest>) {
    val body: Ref<String> get() = ref.child("body")
    val header: Ref<Map<String, Val<String>>> get() = ref.child("header")
    val trailer: Ref<Map<String, Val<String>>> get() = ref.child("trailer")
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

/** The definition velaconfig.#ObjectRef of vela/velaconfig. */
val VelaconfigObjectRef: SchemaType = packageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
