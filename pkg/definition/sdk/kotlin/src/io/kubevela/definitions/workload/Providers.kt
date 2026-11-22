// Code generated from the provider packages; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.workload

import io.kubevela.definitions.*

/** AddonRenderParamsPlacement is generated. */
class AddonRenderParamsPlacement(
    val clusters: Val<List<Val<String>>>? = null,
    val clusterLabelSelector: Val<Map<String, Val<String>>>? = null,
    val allowEmpty: Val<Boolean>? = null,
) : Val<AddonRenderParamsPlacement>, Published {
    override fun publish(): Any? = fields("clusters" to clusters, "clusterLabelSelector" to clusterLabelSelector, "allowEmpty" to allowEmpty)
}

/** AddonRenderParamsPlacementRef reads a AddonRenderParamsPlacement through its fields. */
class AddonRenderParamsPlacementRef(val ref: Ref<AddonRenderParamsPlacement>) {
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
    val clusterLabelSelector: Ref<Map<String, Val<String>>> get() = ref.child("clusterLabelSelector")
    val allowEmpty: Ref<Boolean> get() = ref.child("allowEmpty")
}

/** AddonRenderParams is what AddonRender takes. */
class AddonRenderParams(
    val addon: Val<String>? = null,
    val version: Val<String>? = null,
    val registry: Val<String>? = null,
    val properties: Val<Map<String, Val<Any?>>>? = null,
    val skipVersionValidate: Val<Boolean>? = null,
    /** Namespace of the Application that installs the addon; the addon's modules install their definitions into it. */
    val namespace: Val<String>? = null,
    /** Where the installer wants the addon. Absent means the addon places itself, if at all. */
    val placement: Val<AddonRenderParamsPlacement>? = null,
) : Val<AddonRenderParams>, Published {
    override fun publish(): Any? = fields("addon" to addon, "version" to version, "registry" to registry, "properties" to properties, "skipVersionValidate" to skipVersionValidate, "namespace" to namespace, "placement" to placement)
}

/** AddonRenderParamsRef reads a AddonRenderParams through its fields. */
class AddonRenderParamsRef(val ref: Ref<AddonRenderParams>) {
    val addon: Ref<String> get() = ref.child("addon")
    val version: Ref<String> get() = ref.child("version")
    val registry: Ref<String> get() = ref.child("registry")
    val properties: Ref<Map<String, Val<Any?>>> get() = ref.child("properties")
    val skipVersionValidate: Ref<Boolean> get() = ref.child("skipVersionValidate")
    val namespace: Ref<String> get() = ref.child("namespace")
    val placement: AddonRenderParamsPlacementRef get() = AddonRenderParamsPlacementRef(ref.child("placement"))
}

/** AddonRenderReturns is what AddonRender returns. */
class AddonRenderReturns(
    val resolvedVersion: Val<String>? = null,
    val registry: Val<String>? = null,
    val application: Val<Map<String, Val<Any?>>>? = null,
) : Val<AddonRenderReturns>, Published {
    override fun publish(): Any? = fields("resolvedVersion" to resolvedVersion, "registry" to registry, "application" to application)
}

/** AddonRenderReturnsRef reads a AddonRenderReturns through its fields. */
class AddonRenderReturnsRef(val ref: Ref<AddonRenderReturns>) {
    val resolvedVersion: Ref<String> get() = ref.child("resolvedVersion")
    val registry: Ref<String> get() = ref.child("registry")
    val application: Ref<Map<String, Val<Any?>>> get() = ref.child("application")
}

/** The action addon.#Render of vela/addon. */
val AddonRender: Action<AddonRenderParams, AddonRenderReturns> = Action("vela/addon", "addon.#Render")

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
val Base64Encode: Action<Base64EncodeParams, Base64EncodeReturns> = Action("vela/base64", "base64.#Encode")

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
val Base64Decode: Action<Base64DecodeParams, Base64DecodeReturns> = Action("vela/base64", "base64.#Decode")

/** ConfigImageRegistryParamsAuth is generated. */
class ConfigImageRegistryParamsAuth(
    /** Private Image registry username */
    val username: Val<String>? = null,
    /** Private Image registry password */
    val password: Val<String>? = null,
    /** Private Image registry email */
    val email: Val<String>? = null,
) : Val<ConfigImageRegistryParamsAuth>, Published {
    override fun publish(): Any? = fields("username" to username, "password" to password, "email" to email)
}

/** ConfigImageRegistryParamsAuthRef reads a ConfigImageRegistryParamsAuth through its fields. */
class ConfigImageRegistryParamsAuthRef(val ref: Ref<ConfigImageRegistryParamsAuth>) {
    val username: Ref<String> get() = ref.child("username")
    val password: Ref<String> get() = ref.child("password")
    val email: Ref<String> get() = ref.child("email")
}

/** ConfigImageRegistryParams is what ConfigImageRegistry takes. */
class ConfigImageRegistryParams(
    /** Image registry FQDN, such as: index.docker.io */
    val registry: Val<String>? = null,
    /** Authenticate the image registry */
    val auth: Val<ConfigImageRegistryParamsAuth>? = null,
    /** For the registry server that uses the self-signed certificate */
    val insecure: Val<Boolean>? = null,
    /** For the registry server that uses the HTTP protocol */
    val useHTTP: Val<Boolean>? = null,
) : Val<ConfigImageRegistryParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "auth" to auth, "insecure" to insecure, "useHTTP" to useHTTP)
}

/** ConfigImageRegistryParamsRef reads a ConfigImageRegistryParams through its fields. */
class ConfigImageRegistryParamsRef(val ref: Ref<ConfigImageRegistryParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val auth: ConfigImageRegistryParamsAuthRef get() = ConfigImageRegistryParamsAuthRef(ref.child("auth"))
    val insecure: Ref<Boolean> get() = ref.child("insecure")
    val useHTTP: Ref<Boolean> get() = ref.child("useHTTP")
}

/** ConfigImageRegistryReturns is what ConfigImageRegistry returns. */
class ConfigImageRegistryReturns(
    /** The result of the response */
    val result: Val<Boolean>? = null,
    /** The message of the response */
    val message: Val<String>? = null,
) : Val<ConfigImageRegistryReturns>, Published {
    override fun publish(): Any? = fields("result" to result, "message" to message)
}

/** ConfigImageRegistryReturnsRef reads a ConfigImageRegistryReturns through its fields. */
class ConfigImageRegistryReturnsRef(val ref: Ref<ConfigImageRegistryReturns>) {
    val result: Ref<Boolean> get() = ref.child("result")
    val message: Ref<String> get() = ref.child("message")
}

/** The action config.#ImageRegistry of vela/config. */
val ConfigImageRegistry: Action<ConfigImageRegistryParams, ConfigImageRegistryReturns> = Action("vela/config", "config.#ImageRegistry")

/** ConfigHelmRepositoryParams is what ConfigHelmRepository takes. */
class ConfigHelmRepositoryParams(
    /** The public url of the helm chart repository. */
    val url: Val<String>? = null,
    /** The username of basic auth repo. */
    val username: Val<String>? = null,
    /** The password of basic auth repo. */
    val password: Val<String>? = null,
    /** The ca certificate of helm repository. Please encode this data with base64. */
    val caFile: Val<String>? = null,
) : Val<ConfigHelmRepositoryParams>, Published {
    override fun publish(): Any? = fields("url" to url, "username" to username, "password" to password, "caFile" to caFile)
}

/** ConfigHelmRepositoryParamsRef reads a ConfigHelmRepositoryParams through its fields. */
class ConfigHelmRepositoryParamsRef(val ref: Ref<ConfigHelmRepositoryParams>) {
    val url: Ref<String> get() = ref.child("url")
    val username: Ref<String> get() = ref.child("username")
    val password: Ref<String> get() = ref.child("password")
    val caFile: Ref<String> get() = ref.child("caFile")
}

/** ConfigHelmRepositoryReturns is what ConfigHelmRepository returns. */
class ConfigHelmRepositoryReturns(
    /** The result of the response */
    val result: Val<Boolean>? = null,
    /** The message of the response */
    val message: Val<String>? = null,
) : Val<ConfigHelmRepositoryReturns>, Published {
    override fun publish(): Any? = fields("result" to result, "message" to message)
}

/** ConfigHelmRepositoryReturnsRef reads a ConfigHelmRepositoryReturns through its fields. */
class ConfigHelmRepositoryReturnsRef(val ref: Ref<ConfigHelmRepositoryReturns>) {
    val result: Ref<Boolean> get() = ref.child("result")
    val message: Ref<String> get() = ref.child("message")
}

/** The action config.#HelmRepository of vela/config. */
val ConfigHelmRepository: Action<ConfigHelmRepositoryParams, ConfigHelmRepositoryReturns> = Action("vela/config", "config.#HelmRepository")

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
val CueStrategyUnify: Action<CueStrategyUnifyParams, CueStrategyUnifyReturns> = Action("vela/cue", "cue.#StrategyUnify")

/** HelmRenderParamsChartAuthSecretRef is generated. */
class HelmRenderParamsChartAuthSecretRef(
    /** Secret name. */
    val name: Val<String>? = null,
    /** Secret namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace; the release namespace is refused. */
    val namespace: Val<String>? = null,
) : Val<HelmRenderParamsChartAuthSecretRef>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** HelmRenderParamsChartAuthSecretRefRef reads a HelmRenderParamsChartAuthSecretRef through its fields. */
class HelmRenderParamsChartAuthSecretRefRef(val ref: Ref<HelmRenderParamsChartAuthSecretRef>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** HelmRenderParamsChartAuth is generated. */
class HelmRenderParamsChartAuth(
    /** Reference to a Kubernetes Secret containing credentials. */
    val secretRef: Val<HelmRenderParamsChartAuthSecretRef>? = null,
) : Val<HelmRenderParamsChartAuth>, Published {
    override fun publish(): Any? = fields("secretRef" to secretRef)
}

/** HelmRenderParamsChartAuthRef reads a HelmRenderParamsChartAuth through its fields. */
class HelmRenderParamsChartAuthRef(val ref: Ref<HelmRenderParamsChartAuth>) {
    val secretRef: HelmRenderParamsChartAuthSecretRefRef get() = HelmRenderParamsChartAuthSecretRefRef(ref.child("secretRef"))
}

/** HelmRenderParamsChart is generated. */
class HelmRenderParamsChart(
    /** Chart location (OCI: "oci://...", URL: "https://...&#47;*.tgz", Repo: "chartname") */
    val source: Val<String>? = null,
    /** Repository URL for repository-based charts */
    val repoURL: Val<String>? = null,
    /** Version/tag for repository and OCI charts */
    val version: Val<String>? = null,
    /** Authentication for private chart repositories. The referenced Secret MUST be one of: kubernetes.io/basic-auth, kubernetes.io/dockerconfigjson, kubernetes.io/tls, or Opaque. User-supplied bearer tokens MUST NOT be used with OCI sources; the registry performs its own Basic->Bearer exchange per the OCI Distribution Spec. Tokens are treated as opaque per RFC 7519. */
    val auth: Val<HelmRenderParamsChartAuth>? = null,
) : Val<HelmRenderParamsChart>, Published {
    override fun publish(): Any? = fields("source" to source, "repoURL" to repoURL, "version" to version, "auth" to auth)
}

/** HelmRenderParamsChartRef reads a HelmRenderParamsChart through its fields. */
class HelmRenderParamsChartRef(val ref: Ref<HelmRenderParamsChart>) {
    val source: Ref<String> get() = ref.child("source")
    val repoURL: Ref<String> get() = ref.child("repoURL")
    val version: Ref<String> get() = ref.child("version")
    val auth: HelmRenderParamsChartAuthRef get() = HelmRenderParamsChartAuthRef(ref.child("auth"))
}

/** HelmRenderParamsRelease is generated. */
class HelmRenderParamsRelease(
    /** Release name */
    val name: Val<String>? = null,
    /** Target namespace */
    val namespace: Val<String>? = null,
) : Val<HelmRenderParamsRelease>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** HelmRenderParamsReleaseRef reads a HelmRenderParamsRelease through its fields. */
class HelmRenderParamsReleaseRef(val ref: Ref<HelmRenderParamsRelease>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** HelmRenderParamsValuesFrom is generated. */
class HelmRenderParamsValuesFrom(
    /** Source kind. Only Secret and ConfigMap are supported. */
    val kind: Val<String>? = null,
    /** Resource name */
    val name: Val<String>? = null,
    /** Resource namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace. */
    val namespace: Val<String>? = null,
    /** Specific key in ConfigMap/Secret */
    val key: Val<String>? = null,
    /** Don't fail if source doesn't exist */
    val optional: Val<Boolean>? = null,
) : Val<HelmRenderParamsValuesFrom>, Published {
    override fun publish(): Any? = fields("kind" to kind, "name" to name, "namespace" to namespace, "key" to key, "optional" to optional)
}

/** HelmRenderParamsValuesFromRef reads a HelmRenderParamsValuesFrom through its fields. */
class HelmRenderParamsValuesFromRef(val ref: Ref<HelmRenderParamsValuesFrom>) {
    val kind: Ref<String> get() = ref.child("kind")
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val key: Ref<String> get() = ref.child("key")
    val optional: Ref<Boolean> get() = ref.child("optional")
}

/** HelmRenderParamsContext is generated. */
class HelmRenderParamsContext(
    /** Application name */
    val appName: Val<String>? = null,
    /** Application namespace */
    val appNamespace: Val<String>? = null,
    /** Component name */
    val name: Val<String>? = null,
    /** Component namespace */
    val namespace: Val<String>? = null,
    /** Cluster the component is rendered for, the local cluster when unset */
    val cluster: Val<String>? = null,
) : Val<HelmRenderParamsContext>, Published {
    override fun publish(): Any? = fields("appName" to appName, "appNamespace" to appNamespace, "name" to name, "namespace" to namespace, "cluster" to cluster)
}

/** HelmRenderParamsContextRef reads a HelmRenderParamsContext through its fields. */
class HelmRenderParamsContextRef(val ref: Ref<HelmRenderParamsContext>) {
    val appName: Ref<String> get() = ref.child("appName")
    val appNamespace: Ref<String> get() = ref.child("appNamespace")
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val cluster: Ref<String> get() = ref.child("cluster")
}

/** HelmRenderParamsOptionsCache is generated. */
class HelmRenderParamsOptionsCache(
    /** Cache key prefix */
    val key: Val<String>? = null,
    /** TTL for all versions */
    val ttl: Val<String>? = null,
    /** TTL for immutable versions */
    val immutableTTL: Val<String>? = null,
    /** TTL for mutable versions */
    val mutableTTL: Val<String>? = null,
) : Val<HelmRenderParamsOptionsCache>, Published {
    override fun publish(): Any? = fields("key" to key, "ttl" to ttl, "immutableTTL" to immutableTTL, "mutableTTL" to mutableTTL)
}

/** HelmRenderParamsOptionsCacheRef reads a HelmRenderParamsOptionsCache through its fields. */
class HelmRenderParamsOptionsCacheRef(val ref: Ref<HelmRenderParamsOptionsCache>) {
    val key: Ref<String> get() = ref.child("key")
    val ttl: Ref<String> get() = ref.child("ttl")
    val immutableTTL: Ref<String> get() = ref.child("immutableTTL")
    val mutableTTL: Ref<String> get() = ref.child("mutableTTL")
}

/** HelmRenderParamsOptionsPostRenderKustomize is generated. */
class HelmRenderParamsOptionsPostRenderKustomize(
    val patches: Val<List<Val<Any?>>>? = null,
    val patchesJson6902: Val<List<Val<Any?>>>? = null,
    val patchesStrategicMerge: Val<List<Val<Any?>>>? = null,
    val images: Val<List<Val<Any?>>>? = null,
    val replicas: Val<List<Val<Any?>>>? = null,
) : Val<HelmRenderParamsOptionsPostRenderKustomize>, Published {
    override fun publish(): Any? = fields("patches" to patches, "patchesJson6902" to patchesJson6902, "patchesStrategicMerge" to patchesStrategicMerge, "images" to images, "replicas" to replicas)
}

/** HelmRenderParamsOptionsPostRenderKustomizeRef reads a HelmRenderParamsOptionsPostRenderKustomize through its fields. */
class HelmRenderParamsOptionsPostRenderKustomizeRef(val ref: Ref<HelmRenderParamsOptionsPostRenderKustomize>) {
    val patches: Ref<List<Val<Any?>>> get() = ref.child("patches")
    val patchesJson6902: Ref<List<Val<Any?>>> get() = ref.child("patchesJson6902")
    val patchesStrategicMerge: Ref<List<Val<Any?>>> get() = ref.child("patchesStrategicMerge")
    val images: Ref<List<Val<Any?>>> get() = ref.child("images")
    val replicas: Ref<List<Val<Any?>>> get() = ref.child("replicas")
}

/** HelmRenderParamsOptionsPostRenderExec is generated. */
class HelmRenderParamsOptionsPostRenderExec(
    val command: Val<String>? = null,
    val args: Val<List<Val<Any?>>>? = null,
    val env: Val<List<Val<Any?>>>? = null,
) : Val<HelmRenderParamsOptionsPostRenderExec>, Published {
    override fun publish(): Any? = fields("command" to command, "args" to args, "env" to env)
}

/** HelmRenderParamsOptionsPostRenderExecRef reads a HelmRenderParamsOptionsPostRenderExec through its fields. */
class HelmRenderParamsOptionsPostRenderExecRef(val ref: Ref<HelmRenderParamsOptionsPostRenderExec>) {
    val command: Ref<String> get() = ref.child("command")
    val args: Ref<List<Val<Any?>>> get() = ref.child("args")
    val env: Ref<List<Val<Any?>>> get() = ref.child("env")
}

/** HelmRenderParamsOptionsPostRender is generated. */
class HelmRenderParamsOptionsPostRender(
    /** Kustomize patches */
    val kustomize: Val<HelmRenderParamsOptionsPostRenderKustomize>? = null,
    /** External binary */
    val exec: Val<HelmRenderParamsOptionsPostRenderExec>? = null,
) : Val<HelmRenderParamsOptionsPostRender>, Published {
    override fun publish(): Any? = fields("kustomize" to kustomize, "exec" to exec)
}

/** HelmRenderParamsOptionsPostRenderRef reads a HelmRenderParamsOptionsPostRender through its fields. */
class HelmRenderParamsOptionsPostRenderRef(val ref: Ref<HelmRenderParamsOptionsPostRender>) {
    val kustomize: HelmRenderParamsOptionsPostRenderKustomizeRef get() = HelmRenderParamsOptionsPostRenderKustomizeRef(ref.child("kustomize"))
    val exec: HelmRenderParamsOptionsPostRenderExecRef get() = HelmRenderParamsOptionsPostRenderExecRef(ref.child("exec"))
}

/** HelmRenderParamsOptions is generated. */
class HelmRenderParamsOptions(
    /** Install CRDs from the chart's crds/ directory */
    val includeCRDs: Val<Boolean>? = null,
    /** Skip test resources */
    val skipTests: Val<Boolean>? = null,
    /** Skip hook resources */
    val skipHooks: Val<Boolean>? = null,
    /** Create namespace if it doesn't exist */
    val createNamespace: Val<Boolean>? = null,
    /** Rendering and wait timeout (Helm SDK uses one value for both) */
    val timeout: Val<String>? = null,
    /** Revisions to keep (upgrade-only; ignored on first install) */
    val maxHistory: Val<Long>? = null,
    /** Rollback on failure */
    val atomic: Val<Boolean>? = null,
    /** Wait for resources to become ready */
    val wait: Val<Boolean>? = null,
    /** Force resource updates */
    val force: Val<Boolean>? = null,
    /** Recreate pods (upgrade-only; ignored on first install) */
    val recreatePods: Val<Boolean>? = null,
    /** Cleanup on failure (upgrade-only; ignored on first install) */
    val cleanupOnFail: Val<Boolean>? = null,
    /** Cache configuration */
    val cache: Val<HelmRenderParamsOptionsCache>? = null,
    /** Post-rendering configuration */
    val postRender: Val<HelmRenderParamsOptionsPostRender>? = null,
) : Val<HelmRenderParamsOptions>, Published {
    override fun publish(): Any? = fields("includeCRDs" to includeCRDs, "skipTests" to skipTests, "skipHooks" to skipHooks, "createNamespace" to createNamespace, "timeout" to timeout, "maxHistory" to maxHistory, "atomic" to atomic, "wait" to wait, "force" to force, "recreatePods" to recreatePods, "cleanupOnFail" to cleanupOnFail, "cache" to cache, "postRender" to postRender)
}

/** HelmRenderParamsOptionsRef reads a HelmRenderParamsOptions through its fields. */
class HelmRenderParamsOptionsRef(val ref: Ref<HelmRenderParamsOptions>) {
    val includeCRDs: Ref<Boolean> get() = ref.child("includeCRDs")
    val skipTests: Ref<Boolean> get() = ref.child("skipTests")
    val skipHooks: Ref<Boolean> get() = ref.child("skipHooks")
    val createNamespace: Ref<Boolean> get() = ref.child("createNamespace")
    val timeout: Ref<String> get() = ref.child("timeout")
    val maxHistory: Ref<Long> get() = ref.child("maxHistory")
    val atomic: Ref<Boolean> get() = ref.child("atomic")
    val wait: Ref<Boolean> get() = ref.child("wait")
    val force: Ref<Boolean> get() = ref.child("force")
    val recreatePods: Ref<Boolean> get() = ref.child("recreatePods")
    val cleanupOnFail: Ref<Boolean> get() = ref.child("cleanupOnFail")
    val cache: HelmRenderParamsOptionsCacheRef get() = HelmRenderParamsOptionsCacheRef(ref.child("cache"))
    val postRender: HelmRenderParamsOptionsPostRenderRef get() = HelmRenderParamsOptionsPostRenderRef(ref.child("postRender"))
}

/** HelmRenderParams is what HelmRender takes. */
class HelmRenderParams(
    /** Chart source configuration */
    val chart: Val<HelmRenderParamsChart>? = null,
    /** Release configuration */
    val release: Val<HelmRenderParamsRelease>? = null,
    /** Inline values for the chart */
    val values: Val<Map<String, Val<Any?>>>? = null,
    /** Value sources to merge */
    val valuesFrom: Val<List<Val<HelmRenderParamsValuesFrom>>>? = null,
    /** KubeVela ownership context — injected as labels on every deployed resource */
    val context: Val<HelmRenderParamsContext>? = null,
    /** Rendering options */
    val options: Val<HelmRenderParamsOptions>? = null,
) : Val<HelmRenderParams>, Published {
    override fun publish(): Any? = fields("chart" to chart, "release" to release, "values" to values, "valuesFrom" to valuesFrom, "context" to context, "options" to options)
}

/** HelmRenderParamsRef reads a HelmRenderParams through its fields. */
class HelmRenderParamsRef(val ref: Ref<HelmRenderParams>) {
    val chart: HelmRenderParamsChartRef get() = HelmRenderParamsChartRef(ref.child("chart"))
    val release: HelmRenderParamsReleaseRef get() = HelmRenderParamsReleaseRef(ref.child("release"))
    val values: Ref<Map<String, Val<Any?>>> get() = ref.child("values")
    val valuesFrom: Ref<List<Val<HelmRenderParamsValuesFrom>>> get() = ref.child("valuesFrom")
    val context: HelmRenderParamsContextRef get() = HelmRenderParamsContextRef(ref.child("context"))
    val options: HelmRenderParamsOptionsRef get() = HelmRenderParamsOptionsRef(ref.child("options"))
}

/** HelmRenderReturnsResources is generated. */
class HelmRenderReturnsResources(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<Map<String, Val<Any?>>>? = null,
) : Val<HelmRenderReturnsResources>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata)
}

/** HelmRenderReturnsResourcesRef reads a HelmRenderReturnsResources through its fields. */
class HelmRenderReturnsResourcesRef(val ref: Ref<HelmRenderReturnsResources>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: Ref<Map<String, Val<Any?>>> get() = ref.child("metadata")
}

/** HelmRenderReturns is what HelmRender returns. */
class HelmRenderReturns(
    /** Rendered Kubernetes resources */
    val resources: Val<List<Val<HelmRenderReturnsResources>>>? = null,
    /** Chart notes */
    val notes: Val<String>? = null,
) : Val<HelmRenderReturns>, Published {
    override fun publish(): Any? = fields("resources" to resources, "notes" to notes)
}

/** HelmRenderReturnsRef reads a HelmRenderReturns through its fields. */
class HelmRenderReturnsRef(val ref: Ref<HelmRenderReturns>) {
    val resources: Ref<List<Val<HelmRenderReturnsResources>>> get() = ref.child("resources")
    val notes: Ref<String> get() = ref.child("notes")
}

/** The action helm.#Render of vela/helm. */
val HelmRender: Action<HelmRenderParams, HelmRenderReturns> = Action("vela/helm", "helm.#Render")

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
val HttpDo: Action<HttpDoParams, HttpDoReturns> = Action("vela/http", "http.#Do")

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
val KubeApply: Action<KubeApplyParams, KubeApplyReturns> = Action("vela/kube", "kube.#Apply")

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
val KubeGet: Action<KubeGetParams, KubeGetReturns> = Action("vela/kube", "kube.#Get")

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
val KubeList: Action<KubeListParams, KubeListReturns> = Action("vela/kube", "kube.#List")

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
val KubePatch: Action<KubePatchParams, KubePatchReturns> = Action("vela/kube", "kube.#Patch")

/** ModuleRenderParamsPlacement is generated. */
class ModuleRenderParamsPlacement(
    val clusters: Val<List<Val<String>>>? = null,
    val clusterLabelSelector: Val<Map<String, Val<String>>>? = null,
    val allowEmpty: Val<Boolean>? = null,
) : Val<ModuleRenderParamsPlacement>, Published {
    override fun publish(): Any? = fields("clusters" to clusters, "clusterLabelSelector" to clusterLabelSelector, "allowEmpty" to allowEmpty)
}

/** ModuleRenderParamsPlacementRef reads a ModuleRenderParamsPlacement through its fields. */
class ModuleRenderParamsPlacementRef(val ref: Ref<ModuleRenderParamsPlacement>) {
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
    val clusterLabelSelector: Ref<Map<String, Val<String>>> get() = ref.child("clusterLabelSelector")
    val allowEmpty: Ref<Boolean> get() = ref.child("allowEmpty")
}

/** ModuleRenderParams is what ModuleRender takes. */
class ModuleRenderParams(
    val module: Val<String>? = null,
    val registry: Val<String>? = null,
    val namespace: Val<String>? = null,
    val version: Val<String>? = null,
    val placement: Val<ModuleRenderParamsPlacement>? = null,
) : Val<ModuleRenderParams>, Published {
    override fun publish(): Any? = fields("module" to module, "registry" to registry, "namespace" to namespace, "version" to version, "placement" to placement)
}

/** ModuleRenderParamsRef reads a ModuleRenderParams through its fields. */
class ModuleRenderParamsRef(val ref: Ref<ModuleRenderParams>) {
    val module: Ref<String> get() = ref.child("module")
    val registry: Ref<String> get() = ref.child("registry")
    val namespace: Ref<String> get() = ref.child("namespace")
    val version: Ref<String> get() = ref.child("version")
    val placement: ModuleRenderParamsPlacementRef get() = ModuleRenderParamsPlacementRef(ref.child("placement"))
}

/** ModuleRenderReturns is what ModuleRender returns. */
class ModuleRenderReturns(
    val application: Val<Map<String, Val<Any?>>>? = null,
) : Val<ModuleRenderReturns>, Published {
    override fun publish(): Any? = fields("application" to application)
}

/** ModuleRenderReturnsRef reads a ModuleRenderReturns through its fields. */
class ModuleRenderReturnsRef(val ref: Ref<ModuleRenderReturns>) {
    val application: Ref<Map<String, Val<Any?>>> get() = ref.child("application")
}

/** The action module.#Render of vela/module. */
val ModuleRender: Action<ModuleRenderParams, ModuleRenderReturns> = Action("vela/module", "module.#Render")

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
val RegistryReadFile: Action<RegistryReadFileParams, RegistryReadFileReturns> = Action("vela/registry", "registry.#ReadFile")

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
val VelaconfigRead: Action<VelaconfigReadParams, VelaconfigReadReturns> = Action("vela/velaconfig", "velaconfig.#Read")
