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
    /** Namespace of the Application that installs the addon; the addon's crates install their definitions into it. */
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
val AddonRender: Action<AddonRenderParams, AddonRenderReturns, AddonRenderReturnsRef> = Action("vela/addon", "addon.#Render", ::AddonRenderReturnsRef)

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
val ConfigImageRegistry: Action<ConfigImageRegistryParams, ConfigImageRegistryReturns, ConfigImageRegistryReturnsRef> = Action("vela/config", "config.#ImageRegistry", ::ConfigImageRegistryReturnsRef)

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
val ConfigHelmRepository: Action<ConfigHelmRepositoryParams, ConfigHelmRepositoryReturns, ConfigHelmRepositoryReturnsRef> = Action("vela/config", "config.#HelmRepository", ::ConfigHelmRepositoryReturnsRef)

/** CrateRenderParamsPlacement is generated. */
class CrateRenderParamsPlacement(
    val clusters: Val<List<Val<String>>>? = null,
    val clusterLabelSelector: Val<Map<String, Val<String>>>? = null,
    val allowEmpty: Val<Boolean>? = null,
) : Val<CrateRenderParamsPlacement>, Published {
    override fun publish(): Any? = fields("clusters" to clusters, "clusterLabelSelector" to clusterLabelSelector, "allowEmpty" to allowEmpty)
}

/** CrateRenderParamsPlacementRef reads a CrateRenderParamsPlacement through its fields. */
class CrateRenderParamsPlacementRef(val ref: Ref<CrateRenderParamsPlacement>) {
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
    val clusterLabelSelector: Ref<Map<String, Val<String>>> get() = ref.child("clusterLabelSelector")
    val allowEmpty: Ref<Boolean> get() = ref.child("allowEmpty")
}

/** CrateRenderParams is what CrateRender takes. */
class CrateRenderParams(
    val crate: Val<String>? = null,
    val registry: Val<String>? = null,
    val namespace: Val<String>? = null,
    val version: Val<String>? = null,
    val placement: Val<CrateRenderParamsPlacement>? = null,
    val install: Val<Map<String, Val<Any?>>>? = null,
) : Val<CrateRenderParams>, Published {
    override fun publish(): Any? = fields("crate" to crate, "registry" to registry, "namespace" to namespace, "version" to version, "placement" to placement, "install" to install)
}

/** CrateRenderParamsRef reads a CrateRenderParams through its fields. */
class CrateRenderParamsRef(val ref: Ref<CrateRenderParams>) {
    val crate: Ref<String> get() = ref.child("crate")
    val registry: Ref<String> get() = ref.child("registry")
    val namespace: Ref<String> get() = ref.child("namespace")
    val version: Ref<String> get() = ref.child("version")
    val placement: CrateRenderParamsPlacementRef get() = CrateRenderParamsPlacementRef(ref.child("placement"))
    val install: Ref<Map<String, Val<Any?>>> get() = ref.child("install")
}

/** CrateRenderReturns is what CrateRender returns. */
class CrateRenderReturns(
    val application: Val<Map<String, Val<Any?>>>? = null,
    val bootstrap: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
) : Val<CrateRenderReturns>, Published {
    override fun publish(): Any? = fields("application" to application, "bootstrap" to bootstrap)
}

/** CrateRenderReturnsRef reads a CrateRenderReturns through its fields. */
class CrateRenderReturnsRef(val ref: Ref<CrateRenderReturns>) {
    val application: Ref<Map<String, Val<Any?>>> get() = ref.child("application")
    val bootstrap: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("bootstrap")
}

/** The action crate.#Render of vela/crate. */
val CrateRender: Action<CrateRenderParams, CrateRenderReturns, CrateRenderReturnsRef> = Action("vela/crate", "crate.#Render", ::CrateRenderReturnsRef)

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
val HelmRender: Action<HelmRenderParams, HelmRenderReturns, HelmRenderReturnsRef> = Action("vela/helm", "helm.#Render", ::HelmRenderReturnsRef)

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

/** The definition k8s.#AWSElasticBlockStoreVolumeSource of vela/k8s. */
val K8sAWSElasticBlockStoreVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#AWSElasticBlockStoreVolumeSource")

/** The definition k8s.#Affinity of vela/k8s. */
val K8sAffinity: SchemaType = packageSchema("vela/k8s", "k8s.#Affinity")

/** The definition k8s.#AppArmorProfile of vela/k8s. */
val K8sAppArmorProfile: SchemaType = packageSchema("vela/k8s", "k8s.#AppArmorProfile")

/** The definition k8s.#AzureDiskVolumeSource of vela/k8s. */
val K8sAzureDiskVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#AzureDiskVolumeSource")

/** The definition k8s.#AzureFileVolumeSource of vela/k8s. */
val K8sAzureFileVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#AzureFileVolumeSource")

/** The definition k8s.#CSIVolumeSource of vela/k8s. */
val K8sCSIVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#CSIVolumeSource")

/** The definition k8s.#Capabilities of vela/k8s. */
val K8sCapabilities: SchemaType = packageSchema("vela/k8s", "k8s.#Capabilities")

/** The definition k8s.#CephFSVolumeSource of vela/k8s. */
val K8sCephFSVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#CephFSVolumeSource")

/** The definition k8s.#CinderVolumeSource of vela/k8s. */
val K8sCinderVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#CinderVolumeSource")

/** The definition k8s.#ClientIPConfig of vela/k8s. */
val K8sClientIPConfig: SchemaType = packageSchema("vela/k8s", "k8s.#ClientIPConfig")

/** The definition k8s.#ClusterTrustBundleProjection of vela/k8s. */
val K8sClusterTrustBundleProjection: SchemaType = packageSchema("vela/k8s", "k8s.#ClusterTrustBundleProjection")

/** The definition k8s.#Condition of vela/k8s. */
val K8sCondition: SchemaType = packageSchema("vela/k8s", "k8s.#Condition")

/** The definition k8s.#ConfigMap of vela/k8s. */
val K8sConfigMap: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMap")

/** The definition k8s.#ConfigMapEnvSource of vela/k8s. */
val K8sConfigMapEnvSource: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMapEnvSource")

/** The definition k8s.#ConfigMapKeySelector of vela/k8s. */
val K8sConfigMapKeySelector: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMapKeySelector")

/** The definition k8s.#ConfigMapProjection of vela/k8s. */
val K8sConfigMapProjection: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMapProjection")

/** The definition k8s.#ConfigMapVolumeSource of vela/k8s. */
val K8sConfigMapVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMapVolumeSource")

/** The definition k8s.#Container of vela/k8s. */
val K8sContainer: SchemaType = packageSchema("vela/k8s", "k8s.#Container")

/** The definition k8s.#ContainerExtendedResourceRequest of vela/k8s. */
val K8sContainerExtendedResourceRequest: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerExtendedResourceRequest")

/** The definition k8s.#ContainerPort of vela/k8s. */
val K8sContainerPort: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerPort")

/** The definition k8s.#ContainerResizePolicy of vela/k8s. */
val K8sContainerResizePolicy: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerResizePolicy")

/** The definition k8s.#ContainerResourceMetricSource of vela/k8s. */
val K8sContainerResourceMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerResourceMetricSource")

/** The definition k8s.#ContainerResourceMetricStatus of vela/k8s. */
val K8sContainerResourceMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerResourceMetricStatus")

/** The definition k8s.#ContainerRestartRule of vela/k8s. */
val K8sContainerRestartRule: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerRestartRule")

/** The definition k8s.#ContainerRestartRuleOnExitCodes of vela/k8s. */
val K8sContainerRestartRuleOnExitCodes: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerRestartRuleOnExitCodes")

/** The definition k8s.#ContainerState of vela/k8s. */
val K8sContainerState: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerState")

/** The definition k8s.#ContainerStateRunning of vela/k8s. */
val K8sContainerStateRunning: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerStateRunning")

/** The definition k8s.#ContainerStateTerminated of vela/k8s. */
val K8sContainerStateTerminated: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerStateTerminated")

/** The definition k8s.#ContainerStateWaiting of vela/k8s. */
val K8sContainerStateWaiting: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerStateWaiting")

/** The definition k8s.#ContainerStatus of vela/k8s. */
val K8sContainerStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerStatus")

/** The definition k8s.#ContainerUser of vela/k8s. */
val K8sContainerUser: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerUser")

/** The definition k8s.#CronJob of vela/k8s. */
val K8sCronJob: SchemaType = packageSchema("vela/k8s", "k8s.#CronJob")

/** The definition k8s.#CronJobSpec of vela/k8s. */
val K8sCronJobSpec: SchemaType = packageSchema("vela/k8s", "k8s.#CronJobSpec")

/** The definition k8s.#CronJobStatus of vela/k8s. */
val K8sCronJobStatus: SchemaType = packageSchema("vela/k8s", "k8s.#CronJobStatus")

/** The definition k8s.#CrossVersionObjectReference of vela/k8s. */
val K8sCrossVersionObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#CrossVersionObjectReference")

/** The definition k8s.#DaemonSet of vela/k8s. */
val K8sDaemonSet: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSet")

/** The definition k8s.#DaemonSetCondition of vela/k8s. */
val K8sDaemonSetCondition: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSetCondition")

/** The definition k8s.#DaemonSetSpec of vela/k8s. */
val K8sDaemonSetSpec: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSetSpec")

/** The definition k8s.#DaemonSetStatus of vela/k8s. */
val K8sDaemonSetStatus: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSetStatus")

/** The definition k8s.#DaemonSetUpdateStrategy of vela/k8s. */
val K8sDaemonSetUpdateStrategy: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSetUpdateStrategy")

/** The definition k8s.#Deployment of vela/k8s. */
val K8sDeployment: SchemaType = packageSchema("vela/k8s", "k8s.#Deployment")

/** The definition k8s.#DeploymentCondition of vela/k8s. */
val K8sDeploymentCondition: SchemaType = packageSchema("vela/k8s", "k8s.#DeploymentCondition")

/** The definition k8s.#DeploymentSpec of vela/k8s. */
val K8sDeploymentSpec: SchemaType = packageSchema("vela/k8s", "k8s.#DeploymentSpec")

/** The definition k8s.#DeploymentStatus of vela/k8s. */
val K8sDeploymentStatus: SchemaType = packageSchema("vela/k8s", "k8s.#DeploymentStatus")

/** The definition k8s.#DeploymentStrategy of vela/k8s. */
val K8sDeploymentStrategy: SchemaType = packageSchema("vela/k8s", "k8s.#DeploymentStrategy")

/** The definition k8s.#DownwardAPIProjection of vela/k8s. */
val K8sDownwardAPIProjection: SchemaType = packageSchema("vela/k8s", "k8s.#DownwardAPIProjection")

/** The definition k8s.#DownwardAPIVolumeFile of vela/k8s. */
val K8sDownwardAPIVolumeFile: SchemaType = packageSchema("vela/k8s", "k8s.#DownwardAPIVolumeFile")

/** The definition k8s.#DownwardAPIVolumeSource of vela/k8s. */
val K8sDownwardAPIVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#DownwardAPIVolumeSource")

/** The definition k8s.#EmptyDirVolumeSource of vela/k8s. */
val K8sEmptyDirVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#EmptyDirVolumeSource")

/** The definition k8s.#EnvFromSource of vela/k8s. */
val K8sEnvFromSource: SchemaType = packageSchema("vela/k8s", "k8s.#EnvFromSource")

/** The definition k8s.#EnvVar of vela/k8s. */
val K8sEnvVar: SchemaType = packageSchema("vela/k8s", "k8s.#EnvVar")

/** The definition k8s.#EnvVarSource of vela/k8s. */
val K8sEnvVarSource: SchemaType = packageSchema("vela/k8s", "k8s.#EnvVarSource")

/** The definition k8s.#EphemeralContainer of vela/k8s. */
val K8sEphemeralContainer: SchemaType = packageSchema("vela/k8s", "k8s.#EphemeralContainer")

/** The definition k8s.#EphemeralContainerCommon of vela/k8s. */
val K8sEphemeralContainerCommon: SchemaType = packageSchema("vela/k8s", "k8s.#EphemeralContainerCommon")

/** The definition k8s.#EphemeralVolumeSource of vela/k8s. */
val K8sEphemeralVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#EphemeralVolumeSource")

/** The definition k8s.#EvictionResponder of vela/k8s. */
val K8sEvictionResponder: SchemaType = packageSchema("vela/k8s", "k8s.#EvictionResponder")

/** The definition k8s.#ExecAction of vela/k8s. */
val K8sExecAction: SchemaType = packageSchema("vela/k8s", "k8s.#ExecAction")

/** The definition k8s.#ExternalMetricSource of vela/k8s. */
val K8sExternalMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#ExternalMetricSource")

/** The definition k8s.#ExternalMetricStatus of vela/k8s. */
val K8sExternalMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ExternalMetricStatus")

/** The definition k8s.#FCVolumeSource of vela/k8s. */
val K8sFCVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#FCVolumeSource")

/** The definition k8s.#FieldsV1 of vela/k8s. */
val K8sFieldsV1: SchemaType = packageSchema("vela/k8s", "k8s.#FieldsV1")

/** The definition k8s.#FileKeySelector of vela/k8s. */
val K8sFileKeySelector: SchemaType = packageSchema("vela/k8s", "k8s.#FileKeySelector")

/** The definition k8s.#FlexVolumeSource of vela/k8s. */
val K8sFlexVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#FlexVolumeSource")

/** The definition k8s.#FlockerVolumeSource of vela/k8s. */
val K8sFlockerVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#FlockerVolumeSource")

/** The definition k8s.#GCEPersistentDiskVolumeSource of vela/k8s. */
val K8sGCEPersistentDiskVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#GCEPersistentDiskVolumeSource")

/** The definition k8s.#GRPCAction of vela/k8s. */
val K8sGRPCAction: SchemaType = packageSchema("vela/k8s", "k8s.#GRPCAction")

/** The definition k8s.#GitRepoVolumeSource of vela/k8s. */
val K8sGitRepoVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#GitRepoVolumeSource")

/** The definition k8s.#GlusterfsVolumeSource of vela/k8s. */
val K8sGlusterfsVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#GlusterfsVolumeSource")

/** The definition k8s.#HPAScalingPolicy of vela/k8s. */
val K8sHPAScalingPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#HPAScalingPolicy")

/** The definition k8s.#HPAScalingRules of vela/k8s. */
val K8sHPAScalingRules: SchemaType = packageSchema("vela/k8s", "k8s.#HPAScalingRules")

/** The definition k8s.#HTTPGetAction of vela/k8s. */
val K8sHTTPGetAction: SchemaType = packageSchema("vela/k8s", "k8s.#HTTPGetAction")

/** The definition k8s.#HTTPHeader of vela/k8s. */
val K8sHTTPHeader: SchemaType = packageSchema("vela/k8s", "k8s.#HTTPHeader")

/** The definition k8s.#HTTPIngressPath of vela/k8s. */
val K8sHTTPIngressPath: SchemaType = packageSchema("vela/k8s", "k8s.#HTTPIngressPath")

/** The definition k8s.#HTTPIngressRuleValue of vela/k8s. */
val K8sHTTPIngressRuleValue: SchemaType = packageSchema("vela/k8s", "k8s.#HTTPIngressRuleValue")

/** The definition k8s.#HorizontalPodAutoscaler of vela/k8s. */
val K8sHorizontalPodAutoscaler: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscaler")

/** The definition k8s.#HorizontalPodAutoscalerBehavior of vela/k8s. */
val K8sHorizontalPodAutoscalerBehavior: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerBehavior")

/** The definition k8s.#HorizontalPodAutoscalerCondition of vela/k8s. */
val K8sHorizontalPodAutoscalerCondition: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerCondition")

/** The definition k8s.#HorizontalPodAutoscalerSpec of vela/k8s. */
val K8sHorizontalPodAutoscalerSpec: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerSpec")

/** The definition k8s.#HorizontalPodAutoscalerStatus of vela/k8s. */
val K8sHorizontalPodAutoscalerStatus: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerStatus")

/** The definition k8s.#HostAlias of vela/k8s. */
val K8sHostAlias: SchemaType = packageSchema("vela/k8s", "k8s.#HostAlias")

/** The definition k8s.#HostIP of vela/k8s. */
val K8sHostIP: SchemaType = packageSchema("vela/k8s", "k8s.#HostIP")

/** The definition k8s.#HostPathVolumeSource of vela/k8s. */
val K8sHostPathVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#HostPathVolumeSource")

/** The definition k8s.#ISCSIVolumeSource of vela/k8s. */
val K8sISCSIVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ISCSIVolumeSource")

/** The definition k8s.#ImageVolumeSource of vela/k8s. */
val K8sImageVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ImageVolumeSource")

/** The definition k8s.#ImageVolumeStatus of vela/k8s. */
val K8sImageVolumeStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ImageVolumeStatus")

/** The definition k8s.#Ingress of vela/k8s. */
val K8sIngress: SchemaType = packageSchema("vela/k8s", "k8s.#Ingress")

/** The definition k8s.#IngressBackend of vela/k8s. */
val K8sIngressBackend: SchemaType = packageSchema("vela/k8s", "k8s.#IngressBackend")

/** The definition k8s.#IngressLoadBalancerIngress of vela/k8s. */
val K8sIngressLoadBalancerIngress: SchemaType = packageSchema("vela/k8s", "k8s.#IngressLoadBalancerIngress")

/** The definition k8s.#IngressLoadBalancerStatus of vela/k8s. */
val K8sIngressLoadBalancerStatus: SchemaType = packageSchema("vela/k8s", "k8s.#IngressLoadBalancerStatus")

/** The definition k8s.#IngressPortStatus of vela/k8s. */
val K8sIngressPortStatus: SchemaType = packageSchema("vela/k8s", "k8s.#IngressPortStatus")

/** The definition k8s.#IngressRule of vela/k8s. */
val K8sIngressRule: SchemaType = packageSchema("vela/k8s", "k8s.#IngressRule")

/** The definition k8s.#IngressRuleValue of vela/k8s. */
val K8sIngressRuleValue: SchemaType = packageSchema("vela/k8s", "k8s.#IngressRuleValue")

/** The definition k8s.#IngressServiceBackend of vela/k8s. */
val K8sIngressServiceBackend: SchemaType = packageSchema("vela/k8s", "k8s.#IngressServiceBackend")

/** The definition k8s.#IngressSpec of vela/k8s. */
val K8sIngressSpec: SchemaType = packageSchema("vela/k8s", "k8s.#IngressSpec")

/** The definition k8s.#IngressStatus of vela/k8s. */
val K8sIngressStatus: SchemaType = packageSchema("vela/k8s", "k8s.#IngressStatus")

/** The definition k8s.#IngressTLS of vela/k8s. */
val K8sIngressTLS: SchemaType = packageSchema("vela/k8s", "k8s.#IngressTLS")

/** The definition k8s.#Job of vela/k8s. */
val K8sJob: SchemaType = packageSchema("vela/k8s", "k8s.#Job")

/** The definition k8s.#JobCondition of vela/k8s. */
val K8sJobCondition: SchemaType = packageSchema("vela/k8s", "k8s.#JobCondition")

/** The definition k8s.#JobSchedulingConfiguration of vela/k8s. */
val K8sJobSchedulingConfiguration: SchemaType = packageSchema("vela/k8s", "k8s.#JobSchedulingConfiguration")

/** The definition k8s.#JobSpec of vela/k8s. */
val K8sJobSpec: SchemaType = packageSchema("vela/k8s", "k8s.#JobSpec")

/** The definition k8s.#JobStatus of vela/k8s. */
val K8sJobStatus: SchemaType = packageSchema("vela/k8s", "k8s.#JobStatus")

/** The definition k8s.#JobTemplateSpec of vela/k8s. */
val K8sJobTemplateSpec: SchemaType = packageSchema("vela/k8s", "k8s.#JobTemplateSpec")

/** The definition k8s.#KeyToPath of vela/k8s. */
val K8sKeyToPath: SchemaType = packageSchema("vela/k8s", "k8s.#KeyToPath")

/** The definition k8s.#LabelSelector of vela/k8s. */
val K8sLabelSelector: SchemaType = packageSchema("vela/k8s", "k8s.#LabelSelector")

/** The definition k8s.#LabelSelectorRequirement of vela/k8s. */
val K8sLabelSelectorRequirement: SchemaType = packageSchema("vela/k8s", "k8s.#LabelSelectorRequirement")

/** The definition k8s.#Lifecycle of vela/k8s. */
val K8sLifecycle: SchemaType = packageSchema("vela/k8s", "k8s.#Lifecycle")

/** The definition k8s.#LifecycleHandler of vela/k8s. */
val K8sLifecycleHandler: SchemaType = packageSchema("vela/k8s", "k8s.#LifecycleHandler")

/** The definition k8s.#LinuxContainerUser of vela/k8s. */
val K8sLinuxContainerUser: SchemaType = packageSchema("vela/k8s", "k8s.#LinuxContainerUser")

/** The definition k8s.#LoadBalancerIngress of vela/k8s. */
val K8sLoadBalancerIngress: SchemaType = packageSchema("vela/k8s", "k8s.#LoadBalancerIngress")

/** The definition k8s.#LoadBalancerStatus of vela/k8s. */
val K8sLoadBalancerStatus: SchemaType = packageSchema("vela/k8s", "k8s.#LoadBalancerStatus")

/** The definition k8s.#LocalObjectReference of vela/k8s. */
val K8sLocalObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#LocalObjectReference")

/** The definition k8s.#ManagedFieldsEntry of vela/k8s. */
val K8sManagedFieldsEntry: SchemaType = packageSchema("vela/k8s", "k8s.#ManagedFieldsEntry")

/** The definition k8s.#MetricIdentifier of vela/k8s. */
val K8sMetricIdentifier: SchemaType = packageSchema("vela/k8s", "k8s.#MetricIdentifier")

/** The definition k8s.#MetricSpec of vela/k8s. */
val K8sMetricSpec: SchemaType = packageSchema("vela/k8s", "k8s.#MetricSpec")

/** The definition k8s.#MetricStatus of vela/k8s. */
val K8sMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#MetricStatus")

/** The definition k8s.#MetricTarget of vela/k8s. */
val K8sMetricTarget: SchemaType = packageSchema("vela/k8s", "k8s.#MetricTarget")

/** The definition k8s.#MetricValueStatus of vela/k8s. */
val K8sMetricValueStatus: SchemaType = packageSchema("vela/k8s", "k8s.#MetricValueStatus")

/** The definition k8s.#ModifyVolumeStatus of vela/k8s. */
val K8sModifyVolumeStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ModifyVolumeStatus")

/** The definition k8s.#NFSVolumeSource of vela/k8s. */
val K8sNFSVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#NFSVolumeSource")

/** The definition k8s.#NodeAffinity of vela/k8s. */
val K8sNodeAffinity: SchemaType = packageSchema("vela/k8s", "k8s.#NodeAffinity")

/** The definition k8s.#NodeAllocatableMappedResources of vela/k8s. */
val K8sNodeAllocatableMappedResources: SchemaType = packageSchema("vela/k8s", "k8s.#NodeAllocatableMappedResources")

/** The definition k8s.#NodeAllocatableOverheadResources of vela/k8s. */
val K8sNodeAllocatableOverheadResources: SchemaType = packageSchema("vela/k8s", "k8s.#NodeAllocatableOverheadResources")

/** The definition k8s.#NodeAllocatableResourceClaimStatus of vela/k8s. */
val K8sNodeAllocatableResourceClaimStatus: SchemaType = packageSchema("vela/k8s", "k8s.#NodeAllocatableResourceClaimStatus")

/** The definition k8s.#NodeSelector of vela/k8s. */
val K8sNodeSelector: SchemaType = packageSchema("vela/k8s", "k8s.#NodeSelector")

/** The definition k8s.#NodeSelectorRequirement of vela/k8s. */
val K8sNodeSelectorRequirement: SchemaType = packageSchema("vela/k8s", "k8s.#NodeSelectorRequirement")

/** The definition k8s.#NodeSelectorTerm of vela/k8s. */
val K8sNodeSelectorTerm: SchemaType = packageSchema("vela/k8s", "k8s.#NodeSelectorTerm")

/** The definition k8s.#ObjectFieldSelector of vela/k8s. */
val K8sObjectFieldSelector: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectFieldSelector")

/** The definition k8s.#ObjectMeta of vela/k8s. */
val K8sObjectMeta: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectMeta")

/** The definition k8s.#ObjectMetricSource of vela/k8s. */
val K8sObjectMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectMetricSource")

/** The definition k8s.#ObjectMetricStatus of vela/k8s. */
val K8sObjectMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectMetricStatus")

/** The definition k8s.#ObjectReference of vela/k8s. */
val K8sObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectReference")

/** The definition k8s.#OwnerReference of vela/k8s. */
val K8sOwnerReference: SchemaType = packageSchema("vela/k8s", "k8s.#OwnerReference")

/** The definition k8s.#PersistentVolumeClaim of vela/k8s. */
val K8sPersistentVolumeClaim: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaim")

/** The definition k8s.#PersistentVolumeClaimCondition of vela/k8s. */
val K8sPersistentVolumeClaimCondition: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimCondition")

/** The definition k8s.#PersistentVolumeClaimSpec of vela/k8s. */
val K8sPersistentVolumeClaimSpec: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimSpec")

/** The definition k8s.#PersistentVolumeClaimStatus of vela/k8s. */
val K8sPersistentVolumeClaimStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimStatus")

/** The definition k8s.#PersistentVolumeClaimTemplate of vela/k8s. */
val K8sPersistentVolumeClaimTemplate: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimTemplate")

/** The definition k8s.#PersistentVolumeClaimVolumeSource of vela/k8s. */
val K8sPersistentVolumeClaimVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimVolumeSource")

/** The definition k8s.#PhotonPersistentDiskVolumeSource of vela/k8s. */
val K8sPhotonPersistentDiskVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#PhotonPersistentDiskVolumeSource")

/** The definition k8s.#Pod of vela/k8s. */
val K8sPod: SchemaType = packageSchema("vela/k8s", "k8s.#Pod")

/** The definition k8s.#PodAffinity of vela/k8s. */
val K8sPodAffinity: SchemaType = packageSchema("vela/k8s", "k8s.#PodAffinity")

/** The definition k8s.#PodAffinityTerm of vela/k8s. */
val K8sPodAffinityTerm: SchemaType = packageSchema("vela/k8s", "k8s.#PodAffinityTerm")

/** The definition k8s.#PodAntiAffinity of vela/k8s. */
val K8sPodAntiAffinity: SchemaType = packageSchema("vela/k8s", "k8s.#PodAntiAffinity")

/** The definition k8s.#PodCertificateProjection of vela/k8s. */
val K8sPodCertificateProjection: SchemaType = packageSchema("vela/k8s", "k8s.#PodCertificateProjection")

/** The definition k8s.#PodCondition of vela/k8s. */
val K8sPodCondition: SchemaType = packageSchema("vela/k8s", "k8s.#PodCondition")

/** The definition k8s.#PodDNSConfig of vela/k8s. */
val K8sPodDNSConfig: SchemaType = packageSchema("vela/k8s", "k8s.#PodDNSConfig")

/** The definition k8s.#PodDNSConfigOption of vela/k8s. */
val K8sPodDNSConfigOption: SchemaType = packageSchema("vela/k8s", "k8s.#PodDNSConfigOption")

/** The definition k8s.#PodExtendedResourceClaimStatus of vela/k8s. */
val K8sPodExtendedResourceClaimStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PodExtendedResourceClaimStatus")

/** The definition k8s.#PodFailurePolicy of vela/k8s. */
val K8sPodFailurePolicy: SchemaType = packageSchema("vela/k8s", "k8s.#PodFailurePolicy")

/** The definition k8s.#PodFailurePolicyOnExitCodesRequirement of vela/k8s. */
val K8sPodFailurePolicyOnExitCodesRequirement: SchemaType = packageSchema("vela/k8s", "k8s.#PodFailurePolicyOnExitCodesRequirement")

/** The definition k8s.#PodFailurePolicyOnPodConditionsPattern of vela/k8s. */
val K8sPodFailurePolicyOnPodConditionsPattern: SchemaType = packageSchema("vela/k8s", "k8s.#PodFailurePolicyOnPodConditionsPattern")

/** The definition k8s.#PodFailurePolicyRule of vela/k8s. */
val K8sPodFailurePolicyRule: SchemaType = packageSchema("vela/k8s", "k8s.#PodFailurePolicyRule")

/** The definition k8s.#PodIP of vela/k8s. */
val K8sPodIP: SchemaType = packageSchema("vela/k8s", "k8s.#PodIP")

/** The definition k8s.#PodOS of vela/k8s. */
val K8sPodOS: SchemaType = packageSchema("vela/k8s", "k8s.#PodOS")

/** The definition k8s.#PodReadinessGate of vela/k8s. */
val K8sPodReadinessGate: SchemaType = packageSchema("vela/k8s", "k8s.#PodReadinessGate")

/** The definition k8s.#PodResourceClaim of vela/k8s. */
val K8sPodResourceClaim: SchemaType = packageSchema("vela/k8s", "k8s.#PodResourceClaim")

/** The definition k8s.#PodResourceClaimStatus of vela/k8s. */
val K8sPodResourceClaimStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PodResourceClaimStatus")

/** The definition k8s.#PodSchedulingGate of vela/k8s. */
val K8sPodSchedulingGate: SchemaType = packageSchema("vela/k8s", "k8s.#PodSchedulingGate")

/** The definition k8s.#PodSchedulingGroup of vela/k8s. */
val K8sPodSchedulingGroup: SchemaType = packageSchema("vela/k8s", "k8s.#PodSchedulingGroup")

/** The definition k8s.#PodSecurityContext of vela/k8s. */
val K8sPodSecurityContext: SchemaType = packageSchema("vela/k8s", "k8s.#PodSecurityContext")

/** The definition k8s.#PodSpec of vela/k8s. */
val K8sPodSpec: SchemaType = packageSchema("vela/k8s", "k8s.#PodSpec")

/** The definition k8s.#PodStatus of vela/k8s. */
val K8sPodStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PodStatus")

/** The definition k8s.#PodTemplateSpec of vela/k8s. */
val K8sPodTemplateSpec: SchemaType = packageSchema("vela/k8s", "k8s.#PodTemplateSpec")

/** The definition k8s.#PodVolumeHealth of vela/k8s. */
val K8sPodVolumeHealth: SchemaType = packageSchema("vela/k8s", "k8s.#PodVolumeHealth")

/** The definition k8s.#PodsMetricSource of vela/k8s. */
val K8sPodsMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#PodsMetricSource")

/** The definition k8s.#PodsMetricStatus of vela/k8s. */
val K8sPodsMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PodsMetricStatus")

/** The definition k8s.#PortStatus of vela/k8s. */
val K8sPortStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PortStatus")

/** The definition k8s.#PortworxVolumeSource of vela/k8s. */
val K8sPortworxVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#PortworxVolumeSource")

/** The definition k8s.#PreferredSchedulingTerm of vela/k8s. */
val K8sPreferredSchedulingTerm: SchemaType = packageSchema("vela/k8s", "k8s.#PreferredSchedulingTerm")

/** The definition k8s.#Probe of vela/k8s. */
val K8sProbe: SchemaType = packageSchema("vela/k8s", "k8s.#Probe")

/** The definition k8s.#ProbeHandler of vela/k8s. */
val K8sProbeHandler: SchemaType = packageSchema("vela/k8s", "k8s.#ProbeHandler")

/** The definition k8s.#ProjectedVolumeSource of vela/k8s. */
val K8sProjectedVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ProjectedVolumeSource")

/** The definition k8s.#QuobyteVolumeSource of vela/k8s. */
val K8sQuobyteVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#QuobyteVolumeSource")

/** The definition k8s.#RBDVolumeSource of vela/k8s. */
val K8sRBDVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#RBDVolumeSource")

/** The definition k8s.#ResourceClaim of vela/k8s. */
val K8sResourceClaim: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceClaim")

/** The definition k8s.#ResourceFieldSelector of vela/k8s. */
val K8sResourceFieldSelector: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceFieldSelector")

/** The definition k8s.#ResourceHealth of vela/k8s. */
val K8sResourceHealth: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceHealth")

/** The definition k8s.#ResourceMetricSource of vela/k8s. */
val K8sResourceMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceMetricSource")

/** The definition k8s.#ResourceMetricStatus of vela/k8s. */
val K8sResourceMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceMetricStatus")

/** The definition k8s.#ResourceRequirements of vela/k8s. */
val K8sResourceRequirements: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceRequirements")

/** The definition k8s.#ResourceStatus of vela/k8s. */
val K8sResourceStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceStatus")

/** The definition k8s.#RollingUpdateDaemonSet of vela/k8s. */
val K8sRollingUpdateDaemonSet: SchemaType = packageSchema("vela/k8s", "k8s.#RollingUpdateDaemonSet")

/** The definition k8s.#RollingUpdateDeployment of vela/k8s. */
val K8sRollingUpdateDeployment: SchemaType = packageSchema("vela/k8s", "k8s.#RollingUpdateDeployment")

/** The definition k8s.#RollingUpdateStatefulSetStrategy of vela/k8s. */
val K8sRollingUpdateStatefulSetStrategy: SchemaType = packageSchema("vela/k8s", "k8s.#RollingUpdateStatefulSetStrategy")

/** The definition k8s.#SELinuxOptions of vela/k8s. */
val K8sSELinuxOptions: SchemaType = packageSchema("vela/k8s", "k8s.#SELinuxOptions")

/** The definition k8s.#ScaleIOVolumeSource of vela/k8s. */
val K8sScaleIOVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ScaleIOVolumeSource")

/** The definition k8s.#SeccompProfile of vela/k8s. */
val K8sSeccompProfile: SchemaType = packageSchema("vela/k8s", "k8s.#SeccompProfile")

/** The definition k8s.#Secret of vela/k8s. */
val K8sSecret: SchemaType = packageSchema("vela/k8s", "k8s.#Secret")

/** The definition k8s.#SecretEnvSource of vela/k8s. */
val K8sSecretEnvSource: SchemaType = packageSchema("vela/k8s", "k8s.#SecretEnvSource")

/** The definition k8s.#SecretKeySelector of vela/k8s. */
val K8sSecretKeySelector: SchemaType = packageSchema("vela/k8s", "k8s.#SecretKeySelector")

/** The definition k8s.#SecretProjection of vela/k8s. */
val K8sSecretProjection: SchemaType = packageSchema("vela/k8s", "k8s.#SecretProjection")

/** The definition k8s.#SecretVolumeSource of vela/k8s. */
val K8sSecretVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#SecretVolumeSource")

/** The definition k8s.#SecurityContext of vela/k8s. */
val K8sSecurityContext: SchemaType = packageSchema("vela/k8s", "k8s.#SecurityContext")

/** The definition k8s.#Service of vela/k8s. */
val K8sService: SchemaType = packageSchema("vela/k8s", "k8s.#Service")

/** The definition k8s.#ServiceAccountTokenProjection of vela/k8s. */
val K8sServiceAccountTokenProjection: SchemaType = packageSchema("vela/k8s", "k8s.#ServiceAccountTokenProjection")

/** The definition k8s.#ServiceBackendPort of vela/k8s. */
val K8sServiceBackendPort: SchemaType = packageSchema("vela/k8s", "k8s.#ServiceBackendPort")

/** The definition k8s.#ServicePort of vela/k8s. */
val K8sServicePort: SchemaType = packageSchema("vela/k8s", "k8s.#ServicePort")

/** The definition k8s.#ServiceSpec of vela/k8s. */
val K8sServiceSpec: SchemaType = packageSchema("vela/k8s", "k8s.#ServiceSpec")

/** The definition k8s.#ServiceStatus of vela/k8s. */
val K8sServiceStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ServiceStatus")

/** The definition k8s.#SessionAffinityConfig of vela/k8s. */
val K8sSessionAffinityConfig: SchemaType = packageSchema("vela/k8s", "k8s.#SessionAffinityConfig")

/** The definition k8s.#SleepAction of vela/k8s. */
val K8sSleepAction: SchemaType = packageSchema("vela/k8s", "k8s.#SleepAction")

/** The definition k8s.#StatefulSet of vela/k8s. */
val K8sStatefulSet: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSet")

/** The definition k8s.#StatefulSetCondition of vela/k8s. */
val K8sStatefulSetCondition: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetCondition")

/** The definition k8s.#StatefulSetOrdinals of vela/k8s. */
val K8sStatefulSetOrdinals: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetOrdinals")

/** The definition k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy of vela/k8s. */
val K8sStatefulSetPersistentVolumeClaimRetentionPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy")

/** The definition k8s.#StatefulSetSpec of vela/k8s. */
val K8sStatefulSetSpec: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetSpec")

/** The definition k8s.#StatefulSetStatus of vela/k8s. */
val K8sStatefulSetStatus: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetStatus")

/** The definition k8s.#StatefulSetUpdateStrategy of vela/k8s. */
val K8sStatefulSetUpdateStrategy: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetUpdateStrategy")

/** The definition k8s.#StorageOSVolumeSource of vela/k8s. */
val K8sStorageOSVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#StorageOSVolumeSource")

/** The definition k8s.#SuccessPolicy of vela/k8s. */
val K8sSuccessPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#SuccessPolicy")

/** The definition k8s.#SuccessPolicyRule of vela/k8s. */
val K8sSuccessPolicyRule: SchemaType = packageSchema("vela/k8s", "k8s.#SuccessPolicyRule")

/** The definition k8s.#Sysctl of vela/k8s. */
val K8sSysctl: SchemaType = packageSchema("vela/k8s", "k8s.#Sysctl")

/** The definition k8s.#TCPSocketAction of vela/k8s. */
val K8sTCPSocketAction: SchemaType = packageSchema("vela/k8s", "k8s.#TCPSocketAction")

/** The definition k8s.#Toleration of vela/k8s. */
val K8sToleration: SchemaType = packageSchema("vela/k8s", "k8s.#Toleration")

/** The definition k8s.#TopologyConstraint of vela/k8s. */
val K8sTopologyConstraint: SchemaType = packageSchema("vela/k8s", "k8s.#TopologyConstraint")

/** The definition k8s.#TopologySpreadConstraint of vela/k8s. */
val K8sTopologySpreadConstraint: SchemaType = packageSchema("vela/k8s", "k8s.#TopologySpreadConstraint")

/** The definition k8s.#TypeMeta of vela/k8s. */
val K8sTypeMeta: SchemaType = packageSchema("vela/k8s", "k8s.#TypeMeta")

/** The definition k8s.#TypedLocalObjectReference of vela/k8s. */
val K8sTypedLocalObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#TypedLocalObjectReference")

/** The definition k8s.#TypedObjectReference of vela/k8s. */
val K8sTypedObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#TypedObjectReference")

/** The definition k8s.#UncountedTerminatedPods of vela/k8s. */
val K8sUncountedTerminatedPods: SchemaType = packageSchema("vela/k8s", "k8s.#UncountedTerminatedPods")

/** The definition k8s.#Volume of vela/k8s. */
val K8sVolume: SchemaType = packageSchema("vela/k8s", "k8s.#Volume")

/** The definition k8s.#VolumeDevice of vela/k8s. */
val K8sVolumeDevice: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeDevice")

/** The definition k8s.#VolumeHealthCondition of vela/k8s. */
val K8sVolumeHealthCondition: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeHealthCondition")

/** The definition k8s.#VolumeHealthStatus of vela/k8s. */
val K8sVolumeHealthStatus: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeHealthStatus")

/** The definition k8s.#VolumeMount of vela/k8s. */
val K8sVolumeMount: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeMount")

/** The definition k8s.#VolumeMountStatus of vela/k8s. */
val K8sVolumeMountStatus: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeMountStatus")

/** The definition k8s.#VolumeProjection of vela/k8s. */
val K8sVolumeProjection: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeProjection")

/** The definition k8s.#VolumeResourceRequirements of vela/k8s. */
val K8sVolumeResourceRequirements: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeResourceRequirements")

/** The definition k8s.#VolumeSource of vela/k8s. */
val K8sVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeSource")

/** The definition k8s.#VolumeStatus of vela/k8s. */
val K8sVolumeStatus: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeStatus")

/** The definition k8s.#VsphereVirtualDiskVolumeSource of vela/k8s. */
val K8sVsphereVirtualDiskVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#VsphereVirtualDiskVolumeSource")

/** The definition k8s.#WeightedPodAffinityTerm of vela/k8s. */
val K8sWeightedPodAffinityTerm: SchemaType = packageSchema("vela/k8s", "k8s.#WeightedPodAffinityTerm")

/** The definition k8s.#WindowsSecurityContextOptions of vela/k8s. */
val K8sWindowsSecurityContextOptions: SchemaType = packageSchema("vela/k8s", "k8s.#WindowsSecurityContextOptions")

/** The definition k8s.#WorkloadPodGroupAllDisruptionMode of vela/k8s. */
val K8sWorkloadPodGroupAllDisruptionMode: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupAllDisruptionMode")

/** The definition k8s.#WorkloadPodGroupBasicSchedulingPolicy of vela/k8s. */
val K8sWorkloadPodGroupBasicSchedulingPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupBasicSchedulingPolicy")

/** The definition k8s.#WorkloadPodGroupDisruptionMode of vela/k8s. */
val K8sWorkloadPodGroupDisruptionMode: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupDisruptionMode")

/** The definition k8s.#WorkloadPodGroupGangSchedulingPolicy of vela/k8s. */
val K8sWorkloadPodGroupGangSchedulingPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupGangSchedulingPolicy")

/** The definition k8s.#WorkloadPodGroupResourceClaim of vela/k8s. */
val K8sWorkloadPodGroupResourceClaim: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupResourceClaim")

/** The definition k8s.#WorkloadPodGroupSchedulingConstraints of vela/k8s. */
val K8sWorkloadPodGroupSchedulingConstraints: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingConstraints")

/** The definition k8s.#WorkloadPodGroupSchedulingPolicy of vela/k8s. */
val K8sWorkloadPodGroupSchedulingPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingPolicy")

/** The definition k8s.#WorkloadPodGroupSingleDisruptionMode of vela/k8s. */
val K8sWorkloadPodGroupSingleDisruptionMode: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupSingleDisruptionMode")

/** The definition velaconfig.#ObjectRef of vela/velaconfig. */
val VelaconfigObjectRef: SchemaType = packageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
