// Code generated from the provider packages; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.trigger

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

/** ClusterHealthParams is what ClusterHealth takes. */
class ClusterHealthParams : Val<ClusterHealthParams>, Published {
    override fun publish(): Any? = fields()
}

/** ClusterHealthParamsRef reads a ClusterHealthParams through its fields. */
class ClusterHealthParamsRef(val ref: Ref<ClusterHealthParams>)

/** ClusterHealthReturnsClusters is generated. */
class ClusterHealthReturnsClusters(
    /** The cluster's name */
    val name: Val<String>? = null,
    /** Whether it answered the latest probe */
    val healthy: Val<Boolean>? = null,
    /** When it last turned healthy or unhealthy, RFC 3339 */
    val since: Val<String>? = null,
    /** How many seconds it has been so */
    val seconds: Val<Long>? = null,
    /** The cluster's labels */
    val labels: Val<Map<String, Val<String>>>? = null,
) : Val<ClusterHealthReturnsClusters>, Published {
    override fun publish(): Any? = fields("name" to name, "healthy" to healthy, "since" to since, "seconds" to seconds, "labels" to labels)
}

/** ClusterHealthReturnsClustersRef reads a ClusterHealthReturnsClusters through its fields. */
class ClusterHealthReturnsClustersRef(val ref: Ref<ClusterHealthReturnsClusters>) {
    val name: Ref<String> get() = ref.child("name")
    val healthy: Ref<Boolean> get() = ref.child("healthy")
    val since: Ref<String> get() = ref.child("since")
    val seconds: Ref<Long> get() = ref.child("seconds")
    val labels: Ref<Map<String, Val<String>>> get() = ref.child("labels")
}

/** ClusterHealthReturns is what ClusterHealth returns. */
class ClusterHealthReturns(
    /** Whether vela-core is probing the clusters */
    val probing: Val<Boolean>? = null,
    val clusters: Val<List<Val<ClusterHealthReturnsClusters>>>? = null,
) : Val<ClusterHealthReturns>, Published {
    override fun publish(): Any? = fields("probing" to probing, "clusters" to clusters)
}

/** ClusterHealthReturnsRef reads a ClusterHealthReturns through its fields. */
class ClusterHealthReturnsRef(val ref: Ref<ClusterHealthReturns>) {
    val probing: Ref<Boolean> get() = ref.child("probing")
    val clusters: Ref<List<Val<ClusterHealthReturnsClusters>>> get() = ref.child("clusters")
}

/** The action cluster.#Health of vela/cluster. */
val ClusterHealth: Action<ClusterHealthParams, ClusterHealthReturns, ClusterHealthReturnsRef> = Action("vela/cluster", "cluster.#Health", ::ClusterHealthReturnsRef)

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

/** PrometheusQueryParams is what PrometheusQuery takes. */
class PrometheusQueryParams(
    /** A Config in vela-system whose url property is the Prometheus */
    val config: Val<String>? = null,
    /** The PromQL query */
    val query: Val<String>? = null,
) : Val<PrometheusQueryParams>, Published {
    override fun publish(): Any? = fields("config" to config, "query" to query)
}

/** PrometheusQueryParamsRef reads a PrometheusQueryParams through its fields. */
class PrometheusQueryParamsRef(val ref: Ref<PrometheusQueryParams>) {
    val config: Ref<String> get() = ref.child("config")
    val query: Ref<String> get() = ref.child("query")
}

/** PrometheusQueryReturns is what PrometheusQuery returns. */
class PrometheusQueryReturns(
    /** scalar or vector */
    val resultType: Val<String>? = null,
    /** The first sample's value, as Prometheus writes it; empty with no samples */
    val value: Val<String>? = null,
    /** How many samples the result has */
    val samples: Val<Long>? = null,
) : Val<PrometheusQueryReturns>, Published {
    override fun publish(): Any? = fields("resultType" to resultType, "value" to value, "samples" to samples)
}

/** PrometheusQueryReturnsRef reads a PrometheusQueryReturns through its fields. */
class PrometheusQueryReturnsRef(val ref: Ref<PrometheusQueryReturns>) {
    val resultType: Ref<String> get() = ref.child("resultType")
    val value: Ref<String> get() = ref.child("value")
    val samples: Ref<Long> get() = ref.child("samples")
}

/** The action prometheus.#Query of vela/prometheus. */
val PrometheusQuery: Action<PrometheusQueryParams, PrometheusQueryReturns, PrometheusQueryReturnsRef> = Action("vela/prometheus", "prometheus.#Query", ::PrometheusQueryReturnsRef)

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

/** SemverHighestParams is what SemverHighest takes. */
class SemverHighestParams(
    /** The versions to choose from, such as a registry's tags */
    val versions: Val<List<Val<String>>>? = null,
    /** A semver range, such as ^1.2 or >=1.0 <2.0; unset takes any release, not a prerelease */
    val range: Val<String>? = null,
) : Val<SemverHighestParams>, Published {
    override fun publish(): Any? = fields("versions" to versions, "range" to range)
}

/** SemverHighestParamsRef reads a SemverHighestParams through its fields. */
class SemverHighestParamsRef(val ref: Ref<SemverHighestParams>) {
    val versions: Ref<List<Val<String>>> get() = ref.child("versions")
    val range: Ref<String> get() = ref.child("range")
}

/** SemverHighestReturns is what SemverHighest returns. */
class SemverHighestReturns(
    /** The version chosen, as written in versions */
    val version: Val<String>? = null,
) : Val<SemverHighestReturns>, Published {
    override fun publish(): Any? = fields("version" to version)
}

/** SemverHighestReturnsRef reads a SemverHighestReturns through its fields. */
class SemverHighestReturnsRef(val ref: Ref<SemverHighestReturns>) {
    val version: Ref<String> get() = ref.child("version")
}

/** The action semver.#Highest of vela/semver. */
val SemverHighest: Action<SemverHighestParams, SemverHighestReturns, SemverHighestReturnsRef> = Action("vela/semver", "semver.#Highest", ::SemverHighestReturnsRef)

/** SemverSatisfiesParams is what SemverSatisfies takes. */
class SemverSatisfiesParams(
    val version: Val<String>? = null,
    val range: Val<String>? = null,
) : Val<SemverSatisfiesParams>, Published {
    override fun publish(): Any? = fields("version" to version, "range" to range)
}

/** SemverSatisfiesParamsRef reads a SemverSatisfiesParams through its fields. */
class SemverSatisfiesParamsRef(val ref: Ref<SemverSatisfiesParams>) {
    val version: Ref<String> get() = ref.child("version")
    val range: Ref<String> get() = ref.child("range")
}

/** SemverSatisfiesReturns is what SemverSatisfies returns. */
class SemverSatisfiesReturns(
    val ok: Val<Boolean>? = null,
) : Val<SemverSatisfiesReturns>, Published {
    override fun publish(): Any? = fields("ok" to ok)
}

/** SemverSatisfiesReturnsRef reads a SemverSatisfiesReturns through its fields. */
class SemverSatisfiesReturnsRef(val ref: Ref<SemverSatisfiesReturns>) {
    val ok: Ref<Boolean> get() = ref.child("ok")
}

/** The action semver.#Satisfies of vela/semver. */
val SemverSatisfies: Action<SemverSatisfiesParams, SemverSatisfiesReturns, SemverSatisfiesReturnsRef> = Action("vela/semver", "semver.#Satisfies", ::SemverSatisfiesReturnsRef)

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

/** The definition kube.#reference of vela/kube. */
val Kubereference: SchemaType = packageSchema("vela/kube", "kube.#reference")

/** The definition velaconfig.#ObjectRef of vela/velaconfig. */
val VelaconfigObjectRef: SchemaType = packageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
