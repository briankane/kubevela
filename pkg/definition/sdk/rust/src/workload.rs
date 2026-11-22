//! Code generated from the provider packages; DO NOT EDIT.
#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]

use crate::{IntoValue, Ref, Val, Value, Action, as_val, fields};

/// AddonRenderParamsPlacement is generated.
#[derive(Default)]
pub struct AddonRenderParamsPlacement {
    pub clusters: Val<Vec<Val<String>>>,
    pub cluster_label_selector: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub allow_empty: Val<bool>,
}

impl IntoValue for AddonRenderParamsPlacement {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value()), ("clusterLabelSelector", self.cluster_label_selector.into_value()), ("allowEmpty", self.allow_empty.into_value())])
    }
}

impl From<AddonRenderParamsPlacement> for Val<AddonRenderParamsPlacement> {
    fn from(x: AddonRenderParamsPlacement) -> Self {
        as_val(x)
    }
}

/// AddonRenderParamsPlacementRef reads a AddonRenderParamsPlacement through its fields.
pub struct AddonRenderParamsPlacementRef(pub Ref<AddonRenderParamsPlacement>);

impl AddonRenderParamsPlacementRef {
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
    pub fn cluster_label_selector(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("clusterLabelSelector")
    }
    pub fn allow_empty(&self) -> Ref<bool> {
        self.0.child("allowEmpty")
    }
}

/// AddonRenderParams is what AddonRender takes.
#[derive(Default)]
pub struct AddonRenderParams {
    pub addon: Val<String>,
    pub version: Val<String>,
    pub registry: Val<String>,
    pub properties: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub skip_version_validate: Val<bool>,
    /// Namespace of the Application that installs the addon; the addon's modules install their definitions into it.
    pub namespace: Val<String>,
    /// Where the installer wants the addon. Absent means the addon places itself, if at all.
    pub placement: Val<AddonRenderParamsPlacement>,
}

impl IntoValue for AddonRenderParams {
    fn into_value(self) -> Value {
        fields(vec![("addon", self.addon.into_value()), ("version", self.version.into_value()), ("registry", self.registry.into_value()), ("properties", self.properties.into_value()), ("skipVersionValidate", self.skip_version_validate.into_value()), ("namespace", self.namespace.into_value()), ("placement", self.placement.into_value())])
    }
}

impl From<AddonRenderParams> for Val<AddonRenderParams> {
    fn from(x: AddonRenderParams) -> Self {
        as_val(x)
    }
}

/// AddonRenderParamsRef reads a AddonRenderParams through its fields.
pub struct AddonRenderParamsRef(pub Ref<AddonRenderParams>);

impl AddonRenderParamsRef {
    pub fn addon(&self) -> Ref<String> {
        self.0.child("addon")
    }
    pub fn version(&self) -> Ref<String> {
        self.0.child("version")
    }
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn properties(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("properties")
    }
    pub fn skip_version_validate(&self) -> Ref<bool> {
        self.0.child("skipVersionValidate")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn placement(&self) -> AddonRenderParamsPlacementRef {
        AddonRenderParamsPlacementRef(self.0.child("placement"))
    }
}

/// AddonRenderReturns is what AddonRender returns.
#[derive(Default)]
pub struct AddonRenderReturns {
    pub resolved_version: Val<String>,
    pub registry: Val<String>,
    pub application: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for AddonRenderReturns {
    fn into_value(self) -> Value {
        fields(vec![("resolvedVersion", self.resolved_version.into_value()), ("registry", self.registry.into_value()), ("application", self.application.into_value())])
    }
}

impl From<AddonRenderReturns> for Val<AddonRenderReturns> {
    fn from(x: AddonRenderReturns) -> Self {
        as_val(x)
    }
}

/// AddonRenderReturnsRef reads a AddonRenderReturns through its fields.
pub struct AddonRenderReturnsRef(pub Ref<AddonRenderReturns>);

impl AddonRenderReturnsRef {
    pub fn resolved_version(&self) -> Ref<String> {
        self.0.child("resolvedVersion")
    }
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn application(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("application")
    }
}

/// The action addon.#Render of vela/addon.
pub const ADDON_RENDER: Action<AddonRenderParams, AddonRenderReturns> = Action::new("vela/addon", "addon.#Render");

/// Base64EncodeParams is what Base64Encode takes.
#[derive(Default)]
pub struct Base64EncodeParams {
}

impl IntoValue for Base64EncodeParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<Base64EncodeParams> for Val<Base64EncodeParams> {
    fn from(x: Base64EncodeParams) -> Self {
        as_val(x)
    }
}

/// Base64EncodeParamsRef reads a Base64EncodeParams through its fields.
pub struct Base64EncodeParamsRef(pub Ref<Base64EncodeParams>);

/// Base64EncodeReturns is what Base64Encode returns.
#[derive(Default)]
pub struct Base64EncodeReturns {
}

impl IntoValue for Base64EncodeReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<Base64EncodeReturns> for Val<Base64EncodeReturns> {
    fn from(x: Base64EncodeReturns) -> Self {
        as_val(x)
    }
}

/// Base64EncodeReturnsRef reads a Base64EncodeReturns through its fields.
pub struct Base64EncodeReturnsRef(pub Ref<Base64EncodeReturns>);

/// The action base64.#Encode of vela/base64.
pub const BASE64_ENCODE: Action<Base64EncodeParams, Base64EncodeReturns> = Action::new("vela/base64", "base64.#Encode");

/// Base64DecodeParams is what Base64Decode takes.
#[derive(Default)]
pub struct Base64DecodeParams {
}

impl IntoValue for Base64DecodeParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<Base64DecodeParams> for Val<Base64DecodeParams> {
    fn from(x: Base64DecodeParams) -> Self {
        as_val(x)
    }
}

/// Base64DecodeParamsRef reads a Base64DecodeParams through its fields.
pub struct Base64DecodeParamsRef(pub Ref<Base64DecodeParams>);

/// Base64DecodeReturns is what Base64Decode returns.
#[derive(Default)]
pub struct Base64DecodeReturns {
}

impl IntoValue for Base64DecodeReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<Base64DecodeReturns> for Val<Base64DecodeReturns> {
    fn from(x: Base64DecodeReturns) -> Self {
        as_val(x)
    }
}

/// Base64DecodeReturnsRef reads a Base64DecodeReturns through its fields.
pub struct Base64DecodeReturnsRef(pub Ref<Base64DecodeReturns>);

/// The action base64.#Decode of vela/base64.
pub const BASE64_DECODE: Action<Base64DecodeParams, Base64DecodeReturns> = Action::new("vela/base64", "base64.#Decode");

/// ConfigImageRegistryParamsAuth is generated.
#[derive(Default)]
pub struct ConfigImageRegistryParamsAuth {
    /// Private Image registry username
    pub username: Val<String>,
    /// Private Image registry password
    pub password: Val<String>,
    /// Private Image registry email
    pub email: Val<String>,
}

impl IntoValue for ConfigImageRegistryParamsAuth {
    fn into_value(self) -> Value {
        fields(vec![("username", self.username.into_value()), ("password", self.password.into_value()), ("email", self.email.into_value())])
    }
}

impl From<ConfigImageRegistryParamsAuth> for Val<ConfigImageRegistryParamsAuth> {
    fn from(x: ConfigImageRegistryParamsAuth) -> Self {
        as_val(x)
    }
}

/// ConfigImageRegistryParamsAuthRef reads a ConfigImageRegistryParamsAuth through its fields.
pub struct ConfigImageRegistryParamsAuthRef(pub Ref<ConfigImageRegistryParamsAuth>);

impl ConfigImageRegistryParamsAuthRef {
    pub fn username(&self) -> Ref<String> {
        self.0.child("username")
    }
    pub fn password(&self) -> Ref<String> {
        self.0.child("password")
    }
    pub fn email(&self) -> Ref<String> {
        self.0.child("email")
    }
}

/// ConfigImageRegistryParams is what ConfigImageRegistry takes.
#[derive(Default)]
pub struct ConfigImageRegistryParams {
    /// Image registry FQDN, such as: index.docker.io
    pub registry: Val<String>,
    /// Authenticate the image registry
    pub auth: Val<ConfigImageRegistryParamsAuth>,
    /// For the registry server that uses the self-signed certificate
    pub insecure: Val<bool>,
    /// For the registry server that uses the HTTP protocol
    pub use_http: Val<bool>,
}

impl IntoValue for ConfigImageRegistryParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("auth", self.auth.into_value()), ("insecure", self.insecure.into_value()), ("useHTTP", self.use_http.into_value())])
    }
}

impl From<ConfigImageRegistryParams> for Val<ConfigImageRegistryParams> {
    fn from(x: ConfigImageRegistryParams) -> Self {
        as_val(x)
    }
}

/// ConfigImageRegistryParamsRef reads a ConfigImageRegistryParams through its fields.
pub struct ConfigImageRegistryParamsRef(pub Ref<ConfigImageRegistryParams>);

impl ConfigImageRegistryParamsRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn auth(&self) -> ConfigImageRegistryParamsAuthRef {
        ConfigImageRegistryParamsAuthRef(self.0.child("auth"))
    }
    pub fn insecure(&self) -> Ref<bool> {
        self.0.child("insecure")
    }
    pub fn use_http(&self) -> Ref<bool> {
        self.0.child("useHTTP")
    }
}

/// ConfigImageRegistryReturns is what ConfigImageRegistry returns.
#[derive(Default)]
pub struct ConfigImageRegistryReturns {
    /// The result of the response
    pub result: Val<bool>,
    /// The message of the response
    pub message: Val<String>,
}

impl IntoValue for ConfigImageRegistryReturns {
    fn into_value(self) -> Value {
        fields(vec![("result", self.result.into_value()), ("message", self.message.into_value())])
    }
}

impl From<ConfigImageRegistryReturns> for Val<ConfigImageRegistryReturns> {
    fn from(x: ConfigImageRegistryReturns) -> Self {
        as_val(x)
    }
}

/// ConfigImageRegistryReturnsRef reads a ConfigImageRegistryReturns through its fields.
pub struct ConfigImageRegistryReturnsRef(pub Ref<ConfigImageRegistryReturns>);

impl ConfigImageRegistryReturnsRef {
    pub fn result(&self) -> Ref<bool> {
        self.0.child("result")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// The action config.#ImageRegistry of vela/config.
pub const CONFIG_IMAGE_REGISTRY: Action<ConfigImageRegistryParams, ConfigImageRegistryReturns> = Action::new("vela/config", "config.#ImageRegistry");

/// ConfigHelmRepositoryParams is what ConfigHelmRepository takes.
#[derive(Default)]
pub struct ConfigHelmRepositoryParams {
    /// The public url of the helm chart repository.
    pub url: Val<String>,
    /// The username of basic auth repo.
    pub username: Val<String>,
    /// The password of basic auth repo.
    pub password: Val<String>,
    /// The ca certificate of helm repository. Please encode this data with base64.
    pub ca_file: Val<String>,
}

impl IntoValue for ConfigHelmRepositoryParams {
    fn into_value(self) -> Value {
        fields(vec![("url", self.url.into_value()), ("username", self.username.into_value()), ("password", self.password.into_value()), ("caFile", self.ca_file.into_value())])
    }
}

impl From<ConfigHelmRepositoryParams> for Val<ConfigHelmRepositoryParams> {
    fn from(x: ConfigHelmRepositoryParams) -> Self {
        as_val(x)
    }
}

/// ConfigHelmRepositoryParamsRef reads a ConfigHelmRepositoryParams through its fields.
pub struct ConfigHelmRepositoryParamsRef(pub Ref<ConfigHelmRepositoryParams>);

impl ConfigHelmRepositoryParamsRef {
    pub fn url(&self) -> Ref<String> {
        self.0.child("url")
    }
    pub fn username(&self) -> Ref<String> {
        self.0.child("username")
    }
    pub fn password(&self) -> Ref<String> {
        self.0.child("password")
    }
    pub fn ca_file(&self) -> Ref<String> {
        self.0.child("caFile")
    }
}

/// ConfigHelmRepositoryReturns is what ConfigHelmRepository returns.
#[derive(Default)]
pub struct ConfigHelmRepositoryReturns {
    /// The result of the response
    pub result: Val<bool>,
    /// The message of the response
    pub message: Val<String>,
}

impl IntoValue for ConfigHelmRepositoryReturns {
    fn into_value(self) -> Value {
        fields(vec![("result", self.result.into_value()), ("message", self.message.into_value())])
    }
}

impl From<ConfigHelmRepositoryReturns> for Val<ConfigHelmRepositoryReturns> {
    fn from(x: ConfigHelmRepositoryReturns) -> Self {
        as_val(x)
    }
}

/// ConfigHelmRepositoryReturnsRef reads a ConfigHelmRepositoryReturns through its fields.
pub struct ConfigHelmRepositoryReturnsRef(pub Ref<ConfigHelmRepositoryReturns>);

impl ConfigHelmRepositoryReturnsRef {
    pub fn result(&self) -> Ref<bool> {
        self.0.child("result")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// The action config.#HelmRepository of vela/config.
pub const CONFIG_HELM_REPOSITORY: Action<ConfigHelmRepositoryParams, ConfigHelmRepositoryReturns> = Action::new("vela/config", "config.#HelmRepository");

/// CueStrategyUnifyParams is what CueStrategyUnify takes.
#[derive(Default)]
pub struct CueStrategyUnifyParams {
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub patch: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for CueStrategyUnifyParams {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value()), ("patch", self.patch.into_value())])
    }
}

impl From<CueStrategyUnifyParams> for Val<CueStrategyUnifyParams> {
    fn from(x: CueStrategyUnifyParams) -> Self {
        as_val(x)
    }
}

/// CueStrategyUnifyParamsRef reads a CueStrategyUnifyParams through its fields.
pub struct CueStrategyUnifyParamsRef(pub Ref<CueStrategyUnifyParams>);

impl CueStrategyUnifyParamsRef {
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn patch(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("patch")
    }
}

/// CueStrategyUnifyReturns is what CueStrategyUnify returns.
#[derive(Default)]
pub struct CueStrategyUnifyReturns {
}

impl IntoValue for CueStrategyUnifyReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<CueStrategyUnifyReturns> for Val<CueStrategyUnifyReturns> {
    fn from(x: CueStrategyUnifyReturns) -> Self {
        as_val(x)
    }
}

/// CueStrategyUnifyReturnsRef reads a CueStrategyUnifyReturns through its fields.
pub struct CueStrategyUnifyReturnsRef(pub Ref<CueStrategyUnifyReturns>);

/// The action cue.#StrategyUnify of vela/cue.
pub const CUE_STRATEGY_UNIFY: Action<CueStrategyUnifyParams, CueStrategyUnifyReturns> = Action::new("vela/cue", "cue.#StrategyUnify");

/// HelmRenderParamsChartAuthSecretRef is generated.
#[derive(Default)]
pub struct HelmRenderParamsChartAuthSecretRef {
    /// Secret name.
    pub name: Val<String>,
    /// Secret namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace; the release namespace is refused.
    pub namespace: Val<String>,
}

impl IntoValue for HelmRenderParamsChartAuthSecretRef {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<HelmRenderParamsChartAuthSecretRef> for Val<HelmRenderParamsChartAuthSecretRef> {
    fn from(x: HelmRenderParamsChartAuthSecretRef) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsChartAuthSecretRefRef reads a HelmRenderParamsChartAuthSecretRef through its fields.
pub struct HelmRenderParamsChartAuthSecretRefRef(pub Ref<HelmRenderParamsChartAuthSecretRef>);

impl HelmRenderParamsChartAuthSecretRefRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// HelmRenderParamsChartAuth is generated.
#[derive(Default)]
pub struct HelmRenderParamsChartAuth {
    /// Reference to a Kubernetes Secret containing credentials.
    pub secret_ref: Val<HelmRenderParamsChartAuthSecretRef>,
}

impl IntoValue for HelmRenderParamsChartAuth {
    fn into_value(self) -> Value {
        fields(vec![("secretRef", self.secret_ref.into_value())])
    }
}

impl From<HelmRenderParamsChartAuth> for Val<HelmRenderParamsChartAuth> {
    fn from(x: HelmRenderParamsChartAuth) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsChartAuthRef reads a HelmRenderParamsChartAuth through its fields.
pub struct HelmRenderParamsChartAuthRef(pub Ref<HelmRenderParamsChartAuth>);

impl HelmRenderParamsChartAuthRef {
    pub fn secret_ref(&self) -> HelmRenderParamsChartAuthSecretRefRef {
        HelmRenderParamsChartAuthSecretRefRef(self.0.child("secretRef"))
    }
}

/// HelmRenderParamsChart is generated.
#[derive(Default)]
pub struct HelmRenderParamsChart {
    /// Chart location (OCI: "oci://...", URL: "https://.../*.tgz", Repo: "chartname")
    pub source: Val<String>,
    /// Repository URL for repository-based charts
    pub repo_url: Val<String>,
    /// Version/tag for repository and OCI charts
    pub version: Val<String>,
    /// Authentication for private chart repositories. The referenced Secret MUST be one of: kubernetes.io/basic-auth, kubernetes.io/dockerconfigjson, kubernetes.io/tls, or Opaque. User-supplied bearer tokens MUST NOT be used with OCI sources; the registry performs its own Basic->Bearer exchange per the OCI Distribution Spec. Tokens are treated as opaque per RFC 7519.
    pub auth: Val<HelmRenderParamsChartAuth>,
}

impl IntoValue for HelmRenderParamsChart {
    fn into_value(self) -> Value {
        fields(vec![("source", self.source.into_value()), ("repoURL", self.repo_url.into_value()), ("version", self.version.into_value()), ("auth", self.auth.into_value())])
    }
}

impl From<HelmRenderParamsChart> for Val<HelmRenderParamsChart> {
    fn from(x: HelmRenderParamsChart) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsChartRef reads a HelmRenderParamsChart through its fields.
pub struct HelmRenderParamsChartRef(pub Ref<HelmRenderParamsChart>);

impl HelmRenderParamsChartRef {
    pub fn source(&self) -> Ref<String> {
        self.0.child("source")
    }
    pub fn repo_url(&self) -> Ref<String> {
        self.0.child("repoURL")
    }
    pub fn version(&self) -> Ref<String> {
        self.0.child("version")
    }
    pub fn auth(&self) -> HelmRenderParamsChartAuthRef {
        HelmRenderParamsChartAuthRef(self.0.child("auth"))
    }
}

/// HelmRenderParamsRelease is generated.
#[derive(Default)]
pub struct HelmRenderParamsRelease {
    /// Release name
    pub name: Val<String>,
    /// Target namespace
    pub namespace: Val<String>,
}

impl IntoValue for HelmRenderParamsRelease {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<HelmRenderParamsRelease> for Val<HelmRenderParamsRelease> {
    fn from(x: HelmRenderParamsRelease) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsReleaseRef reads a HelmRenderParamsRelease through its fields.
pub struct HelmRenderParamsReleaseRef(pub Ref<HelmRenderParamsRelease>);

impl HelmRenderParamsReleaseRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// HelmRenderParamsValuesFrom is generated.
#[derive(Default)]
pub struct HelmRenderParamsValuesFrom {
    /// Source kind. Only Secret and ConfigMap are supported.
    pub kind: Val<String>,
    /// Resource name
    pub name: Val<String>,
    /// Resource namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace.
    pub namespace: Val<String>,
    /// Specific key in ConfigMap/Secret
    pub key: Val<String>,
    /// Don't fail if source doesn't exist
    pub optional: Val<bool>,
}

impl IntoValue for HelmRenderParamsValuesFrom {
    fn into_value(self) -> Value {
        fields(vec![("kind", self.kind.into_value()), ("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("key", self.key.into_value()), ("optional", self.optional.into_value())])
    }
}

impl From<HelmRenderParamsValuesFrom> for Val<HelmRenderParamsValuesFrom> {
    fn from(x: HelmRenderParamsValuesFrom) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsValuesFromRef reads a HelmRenderParamsValuesFrom through its fields.
pub struct HelmRenderParamsValuesFromRef(pub Ref<HelmRenderParamsValuesFrom>);

impl HelmRenderParamsValuesFromRef {
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
}

/// HelmRenderParamsContext is generated.
#[derive(Default)]
pub struct HelmRenderParamsContext {
    /// Application name
    pub app_name: Val<String>,
    /// Application namespace
    pub app_namespace: Val<String>,
    /// Component name
    pub name: Val<String>,
    /// Component namespace
    pub namespace: Val<String>,
    /// Cluster the component is rendered for, the local cluster when unset
    pub cluster: Val<String>,
}

impl IntoValue for HelmRenderParamsContext {
    fn into_value(self) -> Value {
        fields(vec![("appName", self.app_name.into_value()), ("appNamespace", self.app_namespace.into_value()), ("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("cluster", self.cluster.into_value())])
    }
}

impl From<HelmRenderParamsContext> for Val<HelmRenderParamsContext> {
    fn from(x: HelmRenderParamsContext) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsContextRef reads a HelmRenderParamsContext through its fields.
pub struct HelmRenderParamsContextRef(pub Ref<HelmRenderParamsContext>);

impl HelmRenderParamsContextRef {
    pub fn app_name(&self) -> Ref<String> {
        self.0.child("appName")
    }
    pub fn app_namespace(&self) -> Ref<String> {
        self.0.child("appNamespace")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
}

/// HelmRenderParamsOptionsCache is generated.
#[derive(Default)]
pub struct HelmRenderParamsOptionsCache {
    /// Cache key prefix
    pub key: Val<String>,
    /// TTL for all versions
    pub ttl: Val<String>,
    /// TTL for immutable versions
    pub immutable_ttl: Val<String>,
    /// TTL for mutable versions
    pub mutable_ttl: Val<String>,
}

impl IntoValue for HelmRenderParamsOptionsCache {
    fn into_value(self) -> Value {
        fields(vec![("key", self.key.into_value()), ("ttl", self.ttl.into_value()), ("immutableTTL", self.immutable_ttl.into_value()), ("mutableTTL", self.mutable_ttl.into_value())])
    }
}

impl From<HelmRenderParamsOptionsCache> for Val<HelmRenderParamsOptionsCache> {
    fn from(x: HelmRenderParamsOptionsCache) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsOptionsCacheRef reads a HelmRenderParamsOptionsCache through its fields.
pub struct HelmRenderParamsOptionsCacheRef(pub Ref<HelmRenderParamsOptionsCache>);

impl HelmRenderParamsOptionsCacheRef {
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
    pub fn ttl(&self) -> Ref<String> {
        self.0.child("ttl")
    }
    pub fn immutable_ttl(&self) -> Ref<String> {
        self.0.child("immutableTTL")
    }
    pub fn mutable_ttl(&self) -> Ref<String> {
        self.0.child("mutableTTL")
    }
}

/// HelmRenderParamsOptionsPostRenderKustomize is generated.
#[derive(Default)]
pub struct HelmRenderParamsOptionsPostRenderKustomize {
    pub patches: Val<Vec<Val<Value>>>,
    pub patches_json6902: Val<Vec<Val<Value>>>,
    pub patches_strategic_merge: Val<Vec<Val<Value>>>,
    pub images: Val<Vec<Val<Value>>>,
    pub replicas: Val<Vec<Val<Value>>>,
}

impl IntoValue for HelmRenderParamsOptionsPostRenderKustomize {
    fn into_value(self) -> Value {
        fields(vec![("patches", self.patches.into_value()), ("patchesJson6902", self.patches_json6902.into_value()), ("patchesStrategicMerge", self.patches_strategic_merge.into_value()), ("images", self.images.into_value()), ("replicas", self.replicas.into_value())])
    }
}

impl From<HelmRenderParamsOptionsPostRenderKustomize> for Val<HelmRenderParamsOptionsPostRenderKustomize> {
    fn from(x: HelmRenderParamsOptionsPostRenderKustomize) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsOptionsPostRenderKustomizeRef reads a HelmRenderParamsOptionsPostRenderKustomize through its fields.
pub struct HelmRenderParamsOptionsPostRenderKustomizeRef(pub Ref<HelmRenderParamsOptionsPostRenderKustomize>);

impl HelmRenderParamsOptionsPostRenderKustomizeRef {
    pub fn patches(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("patches")
    }
    pub fn patches_json6902(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("patchesJson6902")
    }
    pub fn patches_strategic_merge(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("patchesStrategicMerge")
    }
    pub fn images(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("images")
    }
    pub fn replicas(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("replicas")
    }
}

/// HelmRenderParamsOptionsPostRenderExec is generated.
#[derive(Default)]
pub struct HelmRenderParamsOptionsPostRenderExec {
    pub command: Val<String>,
    pub args: Val<Vec<Val<Value>>>,
    pub env: Val<Vec<Val<Value>>>,
}

impl IntoValue for HelmRenderParamsOptionsPostRenderExec {
    fn into_value(self) -> Value {
        fields(vec![("command", self.command.into_value()), ("args", self.args.into_value()), ("env", self.env.into_value())])
    }
}

impl From<HelmRenderParamsOptionsPostRenderExec> for Val<HelmRenderParamsOptionsPostRenderExec> {
    fn from(x: HelmRenderParamsOptionsPostRenderExec) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsOptionsPostRenderExecRef reads a HelmRenderParamsOptionsPostRenderExec through its fields.
pub struct HelmRenderParamsOptionsPostRenderExecRef(pub Ref<HelmRenderParamsOptionsPostRenderExec>);

impl HelmRenderParamsOptionsPostRenderExecRef {
    pub fn command(&self) -> Ref<String> {
        self.0.child("command")
    }
    pub fn args(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("args")
    }
    pub fn env(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("env")
    }
}

/// HelmRenderParamsOptionsPostRender is generated.
#[derive(Default)]
pub struct HelmRenderParamsOptionsPostRender {
    /// Kustomize patches
    pub kustomize: Val<HelmRenderParamsOptionsPostRenderKustomize>,
    /// External binary
    pub exec: Val<HelmRenderParamsOptionsPostRenderExec>,
}

impl IntoValue for HelmRenderParamsOptionsPostRender {
    fn into_value(self) -> Value {
        fields(vec![("kustomize", self.kustomize.into_value()), ("exec", self.exec.into_value())])
    }
}

impl From<HelmRenderParamsOptionsPostRender> for Val<HelmRenderParamsOptionsPostRender> {
    fn from(x: HelmRenderParamsOptionsPostRender) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsOptionsPostRenderRef reads a HelmRenderParamsOptionsPostRender through its fields.
pub struct HelmRenderParamsOptionsPostRenderRef(pub Ref<HelmRenderParamsOptionsPostRender>);

impl HelmRenderParamsOptionsPostRenderRef {
    pub fn kustomize(&self) -> HelmRenderParamsOptionsPostRenderKustomizeRef {
        HelmRenderParamsOptionsPostRenderKustomizeRef(self.0.child("kustomize"))
    }
    pub fn exec(&self) -> HelmRenderParamsOptionsPostRenderExecRef {
        HelmRenderParamsOptionsPostRenderExecRef(self.0.child("exec"))
    }
}

/// HelmRenderParamsOptions is generated.
#[derive(Default)]
pub struct HelmRenderParamsOptions {
    /// Install CRDs from the chart's crds/ directory
    pub include_cr_ds: Val<bool>,
    /// Skip test resources
    pub skip_tests: Val<bool>,
    /// Skip hook resources
    pub skip_hooks: Val<bool>,
    /// Create namespace if it doesn't exist
    pub create_namespace: Val<bool>,
    /// Rendering and wait timeout (Helm SDK uses one value for both)
    pub timeout: Val<String>,
    /// Revisions to keep (upgrade-only; ignored on first install)
    pub max_history: Val<i64>,
    /// Rollback on failure
    pub atomic: Val<bool>,
    /// Wait for resources to become ready
    pub wait: Val<bool>,
    /// Force resource updates
    pub force: Val<bool>,
    /// Recreate pods (upgrade-only; ignored on first install)
    pub recreate_pods: Val<bool>,
    /// Cleanup on failure (upgrade-only; ignored on first install)
    pub cleanup_on_fail: Val<bool>,
    /// Cache configuration
    pub cache: Val<HelmRenderParamsOptionsCache>,
    /// Post-rendering configuration
    pub post_render: Val<HelmRenderParamsOptionsPostRender>,
}

impl IntoValue for HelmRenderParamsOptions {
    fn into_value(self) -> Value {
        fields(vec![("includeCRDs", self.include_cr_ds.into_value()), ("skipTests", self.skip_tests.into_value()), ("skipHooks", self.skip_hooks.into_value()), ("createNamespace", self.create_namespace.into_value()), ("timeout", self.timeout.into_value()), ("maxHistory", self.max_history.into_value()), ("atomic", self.atomic.into_value()), ("wait", self.wait.into_value()), ("force", self.force.into_value()), ("recreatePods", self.recreate_pods.into_value()), ("cleanupOnFail", self.cleanup_on_fail.into_value()), ("cache", self.cache.into_value()), ("postRender", self.post_render.into_value())])
    }
}

impl From<HelmRenderParamsOptions> for Val<HelmRenderParamsOptions> {
    fn from(x: HelmRenderParamsOptions) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsOptionsRef reads a HelmRenderParamsOptions through its fields.
pub struct HelmRenderParamsOptionsRef(pub Ref<HelmRenderParamsOptions>);

impl HelmRenderParamsOptionsRef {
    pub fn include_cr_ds(&self) -> Ref<bool> {
        self.0.child("includeCRDs")
    }
    pub fn skip_tests(&self) -> Ref<bool> {
        self.0.child("skipTests")
    }
    pub fn skip_hooks(&self) -> Ref<bool> {
        self.0.child("skipHooks")
    }
    pub fn create_namespace(&self) -> Ref<bool> {
        self.0.child("createNamespace")
    }
    pub fn timeout(&self) -> Ref<String> {
        self.0.child("timeout")
    }
    pub fn max_history(&self) -> Ref<i64> {
        self.0.child("maxHistory")
    }
    pub fn atomic(&self) -> Ref<bool> {
        self.0.child("atomic")
    }
    pub fn wait(&self) -> Ref<bool> {
        self.0.child("wait")
    }
    pub fn force(&self) -> Ref<bool> {
        self.0.child("force")
    }
    pub fn recreate_pods(&self) -> Ref<bool> {
        self.0.child("recreatePods")
    }
    pub fn cleanup_on_fail(&self) -> Ref<bool> {
        self.0.child("cleanupOnFail")
    }
    pub fn cache(&self) -> HelmRenderParamsOptionsCacheRef {
        HelmRenderParamsOptionsCacheRef(self.0.child("cache"))
    }
    pub fn post_render(&self) -> HelmRenderParamsOptionsPostRenderRef {
        HelmRenderParamsOptionsPostRenderRef(self.0.child("postRender"))
    }
}

/// HelmRenderParams is what HelmRender takes.
#[derive(Default)]
pub struct HelmRenderParams {
    /// Chart source configuration
    pub chart: Val<HelmRenderParamsChart>,
    /// Release configuration
    pub release: Val<HelmRenderParamsRelease>,
    /// Inline values for the chart
    pub values: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// Value sources to merge
    pub values_from: Val<Vec<Val<HelmRenderParamsValuesFrom>>>,
    /// KubeVela ownership context — injected as labels on every deployed resource
    pub context: Val<HelmRenderParamsContext>,
    /// Rendering options
    pub options: Val<HelmRenderParamsOptions>,
}

impl IntoValue for HelmRenderParams {
    fn into_value(self) -> Value {
        fields(vec![("chart", self.chart.into_value()), ("release", self.release.into_value()), ("values", self.values.into_value()), ("valuesFrom", self.values_from.into_value()), ("context", self.context.into_value()), ("options", self.options.into_value())])
    }
}

impl From<HelmRenderParams> for Val<HelmRenderParams> {
    fn from(x: HelmRenderParams) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsRef reads a HelmRenderParams through its fields.
pub struct HelmRenderParamsRef(pub Ref<HelmRenderParams>);

impl HelmRenderParamsRef {
    pub fn chart(&self) -> HelmRenderParamsChartRef {
        HelmRenderParamsChartRef(self.0.child("chart"))
    }
    pub fn release(&self) -> HelmRenderParamsReleaseRef {
        HelmRenderParamsReleaseRef(self.0.child("release"))
    }
    pub fn values(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("values")
    }
    pub fn values_from(&self) -> Ref<Vec<Val<HelmRenderParamsValuesFrom>>> {
        self.0.child("valuesFrom")
    }
    pub fn context(&self) -> HelmRenderParamsContextRef {
        HelmRenderParamsContextRef(self.0.child("context"))
    }
    pub fn options(&self) -> HelmRenderParamsOptionsRef {
        HelmRenderParamsOptionsRef(self.0.child("options"))
    }
}

/// HelmRenderReturnsResources is generated.
#[derive(Default)]
pub struct HelmRenderReturnsResources {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub metadata: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for HelmRenderReturnsResources {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value())])
    }
}

impl From<HelmRenderReturnsResources> for Val<HelmRenderReturnsResources> {
    fn from(x: HelmRenderReturnsResources) -> Self {
        as_val(x)
    }
}

/// HelmRenderReturnsResourcesRef reads a HelmRenderReturnsResources through its fields.
pub struct HelmRenderReturnsResourcesRef(pub Ref<HelmRenderReturnsResources>);

impl HelmRenderReturnsResourcesRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("metadata")
    }
}

/// HelmRenderReturns is what HelmRender returns.
#[derive(Default)]
pub struct HelmRenderReturns {
    /// Rendered Kubernetes resources
    pub resources: Val<Vec<Val<HelmRenderReturnsResources>>>,
    /// Chart notes
    pub notes: Val<String>,
}

impl IntoValue for HelmRenderReturns {
    fn into_value(self) -> Value {
        fields(vec![("resources", self.resources.into_value()), ("notes", self.notes.into_value())])
    }
}

impl From<HelmRenderReturns> for Val<HelmRenderReturns> {
    fn from(x: HelmRenderReturns) -> Self {
        as_val(x)
    }
}

/// HelmRenderReturnsRef reads a HelmRenderReturns through its fields.
pub struct HelmRenderReturnsRef(pub Ref<HelmRenderReturns>);

impl HelmRenderReturnsRef {
    pub fn resources(&self) -> Ref<Vec<Val<HelmRenderReturnsResources>>> {
        self.0.child("resources")
    }
    pub fn notes(&self) -> Ref<String> {
        self.0.child("notes")
    }
}

/// The action helm.#Render of vela/helm.
pub const HELM_RENDER: Action<HelmRenderParams, HelmRenderReturns> = Action::new("vela/helm", "helm.#Render");

/// HttpDoParamsRequest is generated.
#[derive(Default)]
pub struct HttpDoParamsRequest {
    /// The request body
    pub body: Val<String>,
    /// The header of the request
    pub header: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The trailer of the request
    pub trailer: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for HttpDoParamsRequest {
    fn into_value(self) -> Value {
        fields(vec![("body", self.body.into_value()), ("header", self.header.into_value()), ("trailer", self.trailer.into_value())])
    }
}

impl From<HttpDoParamsRequest> for Val<HttpDoParamsRequest> {
    fn from(x: HttpDoParamsRequest) -> Self {
        as_val(x)
    }
}

/// HttpDoParamsRequestRef reads a HttpDoParamsRequest through its fields.
pub struct HttpDoParamsRequestRef(pub Ref<HttpDoParamsRequest>);

impl HttpDoParamsRequestRef {
    pub fn body(&self) -> Ref<String> {
        self.0.child("body")
    }
    pub fn header(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("header")
    }
    pub fn trailer(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("trailer")
    }
}

/// HttpDoParams is what HttpDo takes.
#[derive(Default)]
pub struct HttpDoParams {
    /// The method of HTTP request
    pub method: Val<String>,
    /// The url to request
    pub url: Val<String>,
    /// The request config
    pub request: Val<HttpDoParamsRequest>,
}

impl IntoValue for HttpDoParams {
    fn into_value(self) -> Value {
        fields(vec![("method", self.method.into_value()), ("url", self.url.into_value()), ("request", self.request.into_value())])
    }
}

impl From<HttpDoParams> for Val<HttpDoParams> {
    fn from(x: HttpDoParams) -> Self {
        as_val(x)
    }
}

/// HttpDoParamsRef reads a HttpDoParams through its fields.
pub struct HttpDoParamsRef(pub Ref<HttpDoParams>);

impl HttpDoParamsRef {
    pub fn method(&self) -> Ref<String> {
        self.0.child("method")
    }
    pub fn url(&self) -> Ref<String> {
        self.0.child("url")
    }
    pub fn request(&self) -> HttpDoParamsRequestRef {
        HttpDoParamsRequestRef(self.0.child("request"))
    }
}

/// HttpDoReturns is what HttpDo returns.
#[derive(Default)]
pub struct HttpDoReturns {
    /// The body of the response
    pub body: Val<String>,
    /// The header of the response
    pub header: Val<std::collections::BTreeMap<String, Val<Vec<Val<String>>>>>,
    /// The trailer of the response
    pub trailer: Val<std::collections::BTreeMap<String, Val<Vec<Val<String>>>>>,
    /// The status code of the response
    pub status_code: Val<i64>,
}

impl IntoValue for HttpDoReturns {
    fn into_value(self) -> Value {
        fields(vec![("body", self.body.into_value()), ("header", self.header.into_value()), ("trailer", self.trailer.into_value()), ("statusCode", self.status_code.into_value())])
    }
}

impl From<HttpDoReturns> for Val<HttpDoReturns> {
    fn from(x: HttpDoReturns) -> Self {
        as_val(x)
    }
}

/// HttpDoReturnsRef reads a HttpDoReturns through its fields.
pub struct HttpDoReturnsRef(pub Ref<HttpDoReturns>);

impl HttpDoReturnsRef {
    pub fn body(&self) -> Ref<String> {
        self.0.child("body")
    }
    pub fn header(&self) -> Ref<std::collections::BTreeMap<String, Val<Vec<Val<String>>>>> {
        self.0.child("header")
    }
    pub fn trailer(&self) -> Ref<std::collections::BTreeMap<String, Val<Vec<Val<String>>>>> {
        self.0.child("trailer")
    }
    pub fn status_code(&self) -> Ref<i64> {
        self.0.child("statusCode")
    }
}

/// The action http.#Do of vela/http.
pub const HTTP_DO: Action<HttpDoParams, HttpDoReturns> = Action::new("vela/http", "http.#Do");

/// KubeApplyParamsOptionsThreeWayMergePatch is generated.
#[derive(Default)]
pub struct KubeApplyParamsOptionsThreeWayMergePatch {
    /// The strategy to apply the resource
    pub enabled: Val<bool>,
    /// The annotation prefix to use for the three way merge patch
    pub annotation_prefix: Val<String>,
}

impl IntoValue for KubeApplyParamsOptionsThreeWayMergePatch {
    fn into_value(self) -> Value {
        fields(vec![("enabled", self.enabled.into_value()), ("annotationPrefix", self.annotation_prefix.into_value())])
    }
}

impl From<KubeApplyParamsOptionsThreeWayMergePatch> for Val<KubeApplyParamsOptionsThreeWayMergePatch> {
    fn from(x: KubeApplyParamsOptionsThreeWayMergePatch) -> Self {
        as_val(x)
    }
}

/// KubeApplyParamsOptionsThreeWayMergePatchRef reads a KubeApplyParamsOptionsThreeWayMergePatch through its fields.
pub struct KubeApplyParamsOptionsThreeWayMergePatchRef(pub Ref<KubeApplyParamsOptionsThreeWayMergePatch>);

impl KubeApplyParamsOptionsThreeWayMergePatchRef {
    pub fn enabled(&self) -> Ref<bool> {
        self.0.child("enabled")
    }
    pub fn annotation_prefix(&self) -> Ref<String> {
        self.0.child("annotationPrefix")
    }
}

/// KubeApplyParamsOptions is generated.
#[derive(Default)]
pub struct KubeApplyParamsOptions {
    /// The strategy to apply the resource
    pub three_way_merge_patch: Val<KubeApplyParamsOptionsThreeWayMergePatch>,
}

impl IntoValue for KubeApplyParamsOptions {
    fn into_value(self) -> Value {
        fields(vec![("threeWayMergePatch", self.three_way_merge_patch.into_value())])
    }
}

impl From<KubeApplyParamsOptions> for Val<KubeApplyParamsOptions> {
    fn from(x: KubeApplyParamsOptions) -> Self {
        as_val(x)
    }
}

/// KubeApplyParamsOptionsRef reads a KubeApplyParamsOptions through its fields.
pub struct KubeApplyParamsOptionsRef(pub Ref<KubeApplyParamsOptions>);

impl KubeApplyParamsOptionsRef {
    pub fn three_way_merge_patch(&self) -> KubeApplyParamsOptionsThreeWayMergePatchRef {
        KubeApplyParamsOptionsThreeWayMergePatchRef(self.0.child("threeWayMergePatch"))
    }
}

/// KubeApplyParams is what KubeApply takes.
#[derive(Default)]
pub struct KubeApplyParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The resource to apply
    pub resource: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The options to apply
    pub options: Val<KubeApplyParamsOptions>,
}

impl IntoValue for KubeApplyParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("resource", self.resource.into_value()), ("options", self.options.into_value())])
    }
}

impl From<KubeApplyParams> for Val<KubeApplyParams> {
    fn from(x: KubeApplyParams) -> Self {
        as_val(x)
    }
}

/// KubeApplyParamsRef reads a KubeApplyParams through its fields.
pub struct KubeApplyParamsRef(pub Ref<KubeApplyParams>);

impl KubeApplyParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn resource(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("resource")
    }
    pub fn options(&self) -> KubeApplyParamsOptionsRef {
        KubeApplyParamsOptionsRef(self.0.child("options"))
    }
}

/// KubeApplyReturns is what KubeApply returns.
#[derive(Default)]
pub struct KubeApplyReturns {
}

impl IntoValue for KubeApplyReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<KubeApplyReturns> for Val<KubeApplyReturns> {
    fn from(x: KubeApplyReturns) -> Self {
        as_val(x)
    }
}

/// KubeApplyReturnsRef reads a KubeApplyReturns through its fields.
pub struct KubeApplyReturnsRef(pub Ref<KubeApplyReturns>);

/// The action kube.#Apply of vela/kube.
pub const KUBE_APPLY: Action<KubeApplyParams, KubeApplyReturns> = Action::new("vela/kube", "kube.#Apply");

/// KubeGetParamsResourceMetadata is generated.
#[derive(Default)]
pub struct KubeGetParamsResourceMetadata {
    /// The name of the resource
    pub name: Val<String>,
    /// The namespace of the resource
    pub namespace: Val<String>,
}

impl IntoValue for KubeGetParamsResourceMetadata {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<KubeGetParamsResourceMetadata> for Val<KubeGetParamsResourceMetadata> {
    fn from(x: KubeGetParamsResourceMetadata) -> Self {
        as_val(x)
    }
}

/// KubeGetParamsResourceMetadataRef reads a KubeGetParamsResourceMetadata through its fields.
pub struct KubeGetParamsResourceMetadataRef(pub Ref<KubeGetParamsResourceMetadata>);

impl KubeGetParamsResourceMetadataRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// KubeGetParamsResource is generated.
#[derive(Default)]
pub struct KubeGetParamsResource {
    /// The api version of the resource
    pub api_version: Val<String>,
    /// The kind of the resource
    pub kind: Val<String>,
    /// The metadata of the resource
    pub metadata: Val<KubeGetParamsResourceMetadata>,
}

impl IntoValue for KubeGetParamsResource {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value())])
    }
}

impl From<KubeGetParamsResource> for Val<KubeGetParamsResource> {
    fn from(x: KubeGetParamsResource) -> Self {
        as_val(x)
    }
}

/// KubeGetParamsResourceRef reads a KubeGetParamsResource through its fields.
pub struct KubeGetParamsResourceRef(pub Ref<KubeGetParamsResource>);

impl KubeGetParamsResourceRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> KubeGetParamsResourceMetadataRef {
        KubeGetParamsResourceMetadataRef(self.0.child("metadata"))
    }
}

/// KubeGetParams is what KubeGet takes.
#[derive(Default)]
pub struct KubeGetParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The resource to get
    pub resource: Val<KubeGetParamsResource>,
}

impl IntoValue for KubeGetParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("resource", self.resource.into_value())])
    }
}

impl From<KubeGetParams> for Val<KubeGetParams> {
    fn from(x: KubeGetParams) -> Self {
        as_val(x)
    }
}

/// KubeGetParamsRef reads a KubeGetParams through its fields.
pub struct KubeGetParamsRef(pub Ref<KubeGetParams>);

impl KubeGetParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn resource(&self) -> KubeGetParamsResourceRef {
        KubeGetParamsResourceRef(self.0.child("resource"))
    }
}

/// KubeGetReturns is what KubeGet returns.
#[derive(Default)]
pub struct KubeGetReturns {
}

impl IntoValue for KubeGetReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<KubeGetReturns> for Val<KubeGetReturns> {
    fn from(x: KubeGetReturns) -> Self {
        as_val(x)
    }
}

/// KubeGetReturnsRef reads a KubeGetReturns through its fields.
pub struct KubeGetReturnsRef(pub Ref<KubeGetReturns>);

/// The action kube.#Get of vela/kube.
pub const KUBE_GET: Action<KubeGetParams, KubeGetReturns> = Action::new("vela/kube", "kube.#Get");

/// KubeListParamsResource is generated.
#[derive(Default)]
pub struct KubeListParamsResource {
    /// The api version of the resource
    pub api_version: Val<String>,
    /// The kind of the resource
    pub kind: Val<String>,
}

impl IntoValue for KubeListParamsResource {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value())])
    }
}

impl From<KubeListParamsResource> for Val<KubeListParamsResource> {
    fn from(x: KubeListParamsResource) -> Self {
        as_val(x)
    }
}

/// KubeListParamsResourceRef reads a KubeListParamsResource through its fields.
pub struct KubeListParamsResourceRef(pub Ref<KubeListParamsResource>);

impl KubeListParamsResourceRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
}

/// KubeListParamsFilter is generated.
#[derive(Default)]
pub struct KubeListParamsFilter {
    /// The namespace to list the resources
    pub namespace: Val<String>,
    /// The label selector to filter the resources
    pub matching_labels: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for KubeListParamsFilter {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("matchingLabels", self.matching_labels.into_value())])
    }
}

impl From<KubeListParamsFilter> for Val<KubeListParamsFilter> {
    fn from(x: KubeListParamsFilter) -> Self {
        as_val(x)
    }
}

/// KubeListParamsFilterRef reads a KubeListParamsFilter through its fields.
pub struct KubeListParamsFilterRef(pub Ref<KubeListParamsFilter>);

impl KubeListParamsFilterRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn matching_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("matchingLabels")
    }
}

/// KubeListParams is what KubeList takes.
#[derive(Default)]
pub struct KubeListParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The resource to list
    pub resource: Val<KubeListParamsResource>,
    /// The filter to list the resources
    pub filter: Val<KubeListParamsFilter>,
}

impl IntoValue for KubeListParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("resource", self.resource.into_value()), ("filter", self.filter.into_value())])
    }
}

impl From<KubeListParams> for Val<KubeListParams> {
    fn from(x: KubeListParams) -> Self {
        as_val(x)
    }
}

/// KubeListParamsRef reads a KubeListParams through its fields.
pub struct KubeListParamsRef(pub Ref<KubeListParams>);

impl KubeListParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn resource(&self) -> KubeListParamsResourceRef {
        KubeListParamsResourceRef(self.0.child("resource"))
    }
    pub fn filter(&self) -> KubeListParamsFilterRef {
        KubeListParamsFilterRef(self.0.child("filter"))
    }
}

/// KubeListReturns is what KubeList returns.
#[derive(Default)]
pub struct KubeListReturns {
}

impl IntoValue for KubeListReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<KubeListReturns> for Val<KubeListReturns> {
    fn from(x: KubeListReturns) -> Self {
        as_val(x)
    }
}

/// KubeListReturnsRef reads a KubeListReturns through its fields.
pub struct KubeListReturnsRef(pub Ref<KubeListReturns>);

/// The action kube.#List of vela/kube.
pub const KUBE_LIST: Action<KubeListParams, KubeListReturns> = Action::new("vela/kube", "kube.#List");

/// KubePatchParamsResourceMetadata is generated.
#[derive(Default)]
pub struct KubePatchParamsResourceMetadata {
    /// The name of the resource
    pub name: Val<String>,
    /// The namespace of the resource
    pub namespace: Val<String>,
}

impl IntoValue for KubePatchParamsResourceMetadata {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<KubePatchParamsResourceMetadata> for Val<KubePatchParamsResourceMetadata> {
    fn from(x: KubePatchParamsResourceMetadata) -> Self {
        as_val(x)
    }
}

/// KubePatchParamsResourceMetadataRef reads a KubePatchParamsResourceMetadata through its fields.
pub struct KubePatchParamsResourceMetadataRef(pub Ref<KubePatchParamsResourceMetadata>);

impl KubePatchParamsResourceMetadataRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// KubePatchParamsResource is generated.
#[derive(Default)]
pub struct KubePatchParamsResource {
    /// The api version of the resource
    pub api_version: Val<String>,
    /// The kind of the resource
    pub kind: Val<String>,
    /// The metadata of the resource
    pub metadata: Val<KubePatchParamsResourceMetadata>,
}

impl IntoValue for KubePatchParamsResource {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value())])
    }
}

impl From<KubePatchParamsResource> for Val<KubePatchParamsResource> {
    fn from(x: KubePatchParamsResource) -> Self {
        as_val(x)
    }
}

/// KubePatchParamsResourceRef reads a KubePatchParamsResource through its fields.
pub struct KubePatchParamsResourceRef(pub Ref<KubePatchParamsResource>);

impl KubePatchParamsResourceRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> KubePatchParamsResourceMetadataRef {
        KubePatchParamsResourceMetadataRef(self.0.child("metadata"))
    }
}

/// KubePatchParams is what KubePatch takes.
#[derive(Default)]
pub struct KubePatchParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The resource to patch
    pub resource: Val<KubePatchParamsResource>,
    /// The patch to be applied to the resource with kubernetes patch
    pub patch: Val<Value>,
}

impl IntoValue for KubePatchParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("resource", self.resource.into_value()), ("patch", self.patch.into_value())])
    }
}

impl From<KubePatchParams> for Val<KubePatchParams> {
    fn from(x: KubePatchParams) -> Self {
        as_val(x)
    }
}

/// KubePatchParamsRef reads a KubePatchParams through its fields.
pub struct KubePatchParamsRef(pub Ref<KubePatchParams>);

impl KubePatchParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn resource(&self) -> KubePatchParamsResourceRef {
        KubePatchParamsResourceRef(self.0.child("resource"))
    }
    pub fn patch(&self) -> Ref<Value> {
        self.0.child("patch")
    }
}

/// KubePatchReturns is what KubePatch returns.
#[derive(Default)]
pub struct KubePatchReturns {
}

impl IntoValue for KubePatchReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<KubePatchReturns> for Val<KubePatchReturns> {
    fn from(x: KubePatchReturns) -> Self {
        as_val(x)
    }
}

/// KubePatchReturnsRef reads a KubePatchReturns through its fields.
pub struct KubePatchReturnsRef(pub Ref<KubePatchReturns>);

/// The action kube.#Patch of vela/kube.
pub const KUBE_PATCH: Action<KubePatchParams, KubePatchReturns> = Action::new("vela/kube", "kube.#Patch");

/// ModuleRenderParamsPlacement is generated.
#[derive(Default)]
pub struct ModuleRenderParamsPlacement {
    pub clusters: Val<Vec<Val<String>>>,
    pub cluster_label_selector: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub allow_empty: Val<bool>,
}

impl IntoValue for ModuleRenderParamsPlacement {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value()), ("clusterLabelSelector", self.cluster_label_selector.into_value()), ("allowEmpty", self.allow_empty.into_value())])
    }
}

impl From<ModuleRenderParamsPlacement> for Val<ModuleRenderParamsPlacement> {
    fn from(x: ModuleRenderParamsPlacement) -> Self {
        as_val(x)
    }
}

/// ModuleRenderParamsPlacementRef reads a ModuleRenderParamsPlacement through its fields.
pub struct ModuleRenderParamsPlacementRef(pub Ref<ModuleRenderParamsPlacement>);

impl ModuleRenderParamsPlacementRef {
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
    pub fn cluster_label_selector(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("clusterLabelSelector")
    }
    pub fn allow_empty(&self) -> Ref<bool> {
        self.0.child("allowEmpty")
    }
}

/// ModuleRenderParams is what ModuleRender takes.
#[derive(Default)]
pub struct ModuleRenderParams {
    pub module: Val<String>,
    pub registry: Val<String>,
    pub namespace: Val<String>,
    pub version: Val<String>,
    pub placement: Val<ModuleRenderParamsPlacement>,
}

impl IntoValue for ModuleRenderParams {
    fn into_value(self) -> Value {
        fields(vec![("module", self.module.into_value()), ("registry", self.registry.into_value()), ("namespace", self.namespace.into_value()), ("version", self.version.into_value()), ("placement", self.placement.into_value())])
    }
}

impl From<ModuleRenderParams> for Val<ModuleRenderParams> {
    fn from(x: ModuleRenderParams) -> Self {
        as_val(x)
    }
}

/// ModuleRenderParamsRef reads a ModuleRenderParams through its fields.
pub struct ModuleRenderParamsRef(pub Ref<ModuleRenderParams>);

impl ModuleRenderParamsRef {
    pub fn module(&self) -> Ref<String> {
        self.0.child("module")
    }
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn version(&self) -> Ref<String> {
        self.0.child("version")
    }
    pub fn placement(&self) -> ModuleRenderParamsPlacementRef {
        ModuleRenderParamsPlacementRef(self.0.child("placement"))
    }
}

/// ModuleRenderReturns is what ModuleRender returns.
#[derive(Default)]
pub struct ModuleRenderReturns {
    pub application: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for ModuleRenderReturns {
    fn into_value(self) -> Value {
        fields(vec![("application", self.application.into_value())])
    }
}

impl From<ModuleRenderReturns> for Val<ModuleRenderReturns> {
    fn from(x: ModuleRenderReturns) -> Self {
        as_val(x)
    }
}

/// ModuleRenderReturnsRef reads a ModuleRenderReturns through its fields.
pub struct ModuleRenderReturnsRef(pub Ref<ModuleRenderReturns>);

impl ModuleRenderReturnsRef {
    pub fn application(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("application")
    }
}

/// The action module.#Render of vela/module.
pub const MODULE_RENDER: Action<ModuleRenderParams, ModuleRenderReturns> = Action::new("vela/module", "module.#Render");

/// RegistryReadFileParams is what RegistryReadFile takes.
#[derive(Default)]
pub struct RegistryReadFileParams {
    /// Name of a registry configured in this cluster, as listed by `vela registry ls`
    pub registry: Val<String>,
    /// Path of the file within the registry, relative to the registry's own root path
    pub path: Val<String>,
    /// Branch, tag or commit to read at. Defaults to whatever the registry's URL pinned.
    pub r#ref: Val<String>,
}

impl IntoValue for RegistryReadFileParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("path", self.path.into_value()), ("ref", self.r#ref.into_value())])
    }
}

impl From<RegistryReadFileParams> for Val<RegistryReadFileParams> {
    fn from(x: RegistryReadFileParams) -> Self {
        as_val(x)
    }
}

/// RegistryReadFileParamsRef reads a RegistryReadFileParams through its fields.
pub struct RegistryReadFileParamsRef(pub Ref<RegistryReadFileParams>);

impl RegistryReadFileParamsRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn r#ref(&self) -> Ref<String> {
        self.0.child("ref")
    }
}

/// RegistryReadFileReturns is what RegistryReadFile returns.
#[derive(Default)]
pub struct RegistryReadFileReturns {
    /// The file contents, verbatim. Empty when found is false.
    pub content: Val<String>,
    /// Whether the registry had the file. A missing file is reported here rather than as an error, so an optional file can be read and fallen back on.
    pub found: Val<bool>,
}

impl IntoValue for RegistryReadFileReturns {
    fn into_value(self) -> Value {
        fields(vec![("content", self.content.into_value()), ("found", self.found.into_value())])
    }
}

impl From<RegistryReadFileReturns> for Val<RegistryReadFileReturns> {
    fn from(x: RegistryReadFileReturns) -> Self {
        as_val(x)
    }
}

/// RegistryReadFileReturnsRef reads a RegistryReadFileReturns through its fields.
pub struct RegistryReadFileReturnsRef(pub Ref<RegistryReadFileReturns>);

impl RegistryReadFileReturnsRef {
    pub fn content(&self) -> Ref<String> {
        self.0.child("content")
    }
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action registry.#ReadFile of vela/registry.
pub const REGISTRY_READ_FILE: Action<RegistryReadFileParams, RegistryReadFileReturns> = Action::new("vela/registry", "registry.#ReadFile");

/// VelaconfigReadParams is what VelaconfigRead takes.
#[derive(Default)]
pub struct VelaconfigReadParams {
    /// Name of the Config
    pub name: Val<String>,
    /// Namespace it lives in. Defaults to vela-system.
    pub namespace: Val<String>,
}

impl IntoValue for VelaconfigReadParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<VelaconfigReadParams> for Val<VelaconfigReadParams> {
    fn from(x: VelaconfigReadParams) -> Self {
        as_val(x)
    }
}

/// VelaconfigReadParamsRef reads a VelaconfigReadParams through its fields.
pub struct VelaconfigReadParamsRef(pub Ref<VelaconfigReadParams>);

impl VelaconfigReadParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// VelaconfigReadReturnsTemplate is generated.
#[derive(Default)]
pub struct VelaconfigReadReturnsTemplate {
    pub name: Val<String>,
    pub namespace: Val<String>,
}

impl IntoValue for VelaconfigReadReturnsTemplate {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<VelaconfigReadReturnsTemplate> for Val<VelaconfigReadReturnsTemplate> {
    fn from(x: VelaconfigReadReturnsTemplate) -> Self {
        as_val(x)
    }
}

/// VelaconfigReadReturnsTemplateRef reads a VelaconfigReadReturnsTemplate through its fields.
pub struct VelaconfigReadReturnsTemplateRef(pub Ref<VelaconfigReadReturnsTemplate>);

impl VelaconfigReadReturnsTemplateRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// VelaconfigReadReturns is what VelaconfigRead returns.
#[derive(Default)]
pub struct VelaconfigReadReturns {
    /// The properties the Config was created with
    pub properties: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The ConfigTemplate it was rendered from
    pub template: Val<VelaconfigReadReturnsTemplate>,
    /// Reference to the Secret the template's `output` rendered into
    pub output: Val<Value>,
    /// References to the template's `outputs`, under the names it gave them
    pub outputs: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for VelaconfigReadReturns {
    fn into_value(self) -> Value {
        fields(vec![("properties", self.properties.into_value()), ("template", self.template.into_value()), ("output", self.output.into_value()), ("outputs", self.outputs.into_value())])
    }
}

impl From<VelaconfigReadReturns> for Val<VelaconfigReadReturns> {
    fn from(x: VelaconfigReadReturns) -> Self {
        as_val(x)
    }
}

/// VelaconfigReadReturnsRef reads a VelaconfigReadReturns through its fields.
pub struct VelaconfigReadReturnsRef(pub Ref<VelaconfigReadReturns>);

impl VelaconfigReadReturnsRef {
    pub fn properties(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("properties")
    }
    pub fn template(&self) -> VelaconfigReadReturnsTemplateRef {
        VelaconfigReadReturnsTemplateRef(self.0.child("template"))
    }
    pub fn output(&self) -> Ref<Value> {
        self.0.child("output")
    }
    pub fn outputs(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("outputs")
    }
}

/// The action velaconfig.#Read of vela/velaconfig.
pub const VELACONFIG_READ: Action<VelaconfigReadParams, VelaconfigReadReturns> = Action::new("vela/velaconfig", "velaconfig.#Read");
