//! Code generated from the provider packages; DO NOT EDIT.
#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]

use crate::{IntoValue, IntOrString, Ref, Val, Value, Action, PackageSchema, as_val, fields};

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

impl From<Ref<AddonRenderParamsPlacement>> for AddonRenderParamsPlacementRef {
    fn from(r: Ref<AddonRenderParamsPlacement>) -> Self {
        AddonRenderParamsPlacementRef(r)
    }
}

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
    /// Namespace of the Application that installs the addon; the addon's crates install their definitions into it.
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

impl From<Ref<AddonRenderParams>> for AddonRenderParamsRef {
    fn from(r: Ref<AddonRenderParams>) -> Self {
        AddonRenderParamsRef(r)
    }
}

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

impl From<Ref<AddonRenderReturns>> for AddonRenderReturnsRef {
    fn from(r: Ref<AddonRenderReturns>) -> Self {
        AddonRenderReturnsRef(r)
    }
}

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
pub const ADDON_RENDER: Action<AddonRenderParams, AddonRenderReturns, AddonRenderReturnsRef> = Action::new("vela/addon", "addon.#Render", AddonRenderReturnsRef);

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

impl From<Ref<Base64EncodeParams>> for Base64EncodeParamsRef {
    fn from(r: Ref<Base64EncodeParams>) -> Self {
        Base64EncodeParamsRef(r)
    }
}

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

impl From<Ref<Base64EncodeReturns>> for Base64EncodeReturnsRef {
    fn from(r: Ref<Base64EncodeReturns>) -> Self {
        Base64EncodeReturnsRef(r)
    }
}

/// The action base64.#Encode of vela/base64.
pub const BASE64_ENCODE: Action<Base64EncodeParams, Base64EncodeReturns, Base64EncodeReturnsRef> = Action::new("vela/base64", "base64.#Encode", Base64EncodeReturnsRef);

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

impl From<Ref<Base64DecodeParams>> for Base64DecodeParamsRef {
    fn from(r: Ref<Base64DecodeParams>) -> Self {
        Base64DecodeParamsRef(r)
    }
}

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

impl From<Ref<Base64DecodeReturns>> for Base64DecodeReturnsRef {
    fn from(r: Ref<Base64DecodeReturns>) -> Self {
        Base64DecodeReturnsRef(r)
    }
}

/// The action base64.#Decode of vela/base64.
pub const BASE64_DECODE: Action<Base64DecodeParams, Base64DecodeReturns, Base64DecodeReturnsRef> = Action::new("vela/base64", "base64.#Decode", Base64DecodeReturnsRef);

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

impl From<Ref<ConfigImageRegistryParamsAuth>> for ConfigImageRegistryParamsAuthRef {
    fn from(r: Ref<ConfigImageRegistryParamsAuth>) -> Self {
        ConfigImageRegistryParamsAuthRef(r)
    }
}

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

impl From<Ref<ConfigImageRegistryParams>> for ConfigImageRegistryParamsRef {
    fn from(r: Ref<ConfigImageRegistryParams>) -> Self {
        ConfigImageRegistryParamsRef(r)
    }
}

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

impl From<Ref<ConfigImageRegistryReturns>> for ConfigImageRegistryReturnsRef {
    fn from(r: Ref<ConfigImageRegistryReturns>) -> Self {
        ConfigImageRegistryReturnsRef(r)
    }
}

impl ConfigImageRegistryReturnsRef {
    pub fn result(&self) -> Ref<bool> {
        self.0.child("result")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// The action config.#ImageRegistry of vela/config.
pub const CONFIG_IMAGE_REGISTRY: Action<ConfigImageRegistryParams, ConfigImageRegistryReturns, ConfigImageRegistryReturnsRef> = Action::new("vela/config", "config.#ImageRegistry", ConfigImageRegistryReturnsRef);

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

impl From<Ref<ConfigHelmRepositoryParams>> for ConfigHelmRepositoryParamsRef {
    fn from(r: Ref<ConfigHelmRepositoryParams>) -> Self {
        ConfigHelmRepositoryParamsRef(r)
    }
}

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

impl From<Ref<ConfigHelmRepositoryReturns>> for ConfigHelmRepositoryReturnsRef {
    fn from(r: Ref<ConfigHelmRepositoryReturns>) -> Self {
        ConfigHelmRepositoryReturnsRef(r)
    }
}

impl ConfigHelmRepositoryReturnsRef {
    pub fn result(&self) -> Ref<bool> {
        self.0.child("result")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// The action config.#HelmRepository of vela/config.
pub const CONFIG_HELM_REPOSITORY: Action<ConfigHelmRepositoryParams, ConfigHelmRepositoryReturns, ConfigHelmRepositoryReturnsRef> = Action::new("vela/config", "config.#HelmRepository", ConfigHelmRepositoryReturnsRef);

/// CrateRenderParamsPlacement is generated.
#[derive(Default)]
pub struct CrateRenderParamsPlacement {
    pub clusters: Val<Vec<Val<String>>>,
    pub cluster_label_selector: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub allow_empty: Val<bool>,
}

impl IntoValue for CrateRenderParamsPlacement {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value()), ("clusterLabelSelector", self.cluster_label_selector.into_value()), ("allowEmpty", self.allow_empty.into_value())])
    }
}

impl From<CrateRenderParamsPlacement> for Val<CrateRenderParamsPlacement> {
    fn from(x: CrateRenderParamsPlacement) -> Self {
        as_val(x)
    }
}

/// CrateRenderParamsPlacementRef reads a CrateRenderParamsPlacement through its fields.
pub struct CrateRenderParamsPlacementRef(pub Ref<CrateRenderParamsPlacement>);

impl From<Ref<CrateRenderParamsPlacement>> for CrateRenderParamsPlacementRef {
    fn from(r: Ref<CrateRenderParamsPlacement>) -> Self {
        CrateRenderParamsPlacementRef(r)
    }
}

impl CrateRenderParamsPlacementRef {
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

/// CrateRenderParams is what CrateRender takes.
#[derive(Default)]
pub struct CrateRenderParams {
    pub crate_: Val<String>,
    pub registry: Val<String>,
    pub namespace: Val<String>,
    pub version: Val<String>,
    pub placement: Val<CrateRenderParamsPlacement>,
    pub install: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for CrateRenderParams {
    fn into_value(self) -> Value {
        fields(vec![("crate", self.crate_.into_value()), ("registry", self.registry.into_value()), ("namespace", self.namespace.into_value()), ("version", self.version.into_value()), ("placement", self.placement.into_value()), ("install", self.install.into_value())])
    }
}

impl From<CrateRenderParams> for Val<CrateRenderParams> {
    fn from(x: CrateRenderParams) -> Self {
        as_val(x)
    }
}

/// CrateRenderParamsRef reads a CrateRenderParams through its fields.
pub struct CrateRenderParamsRef(pub Ref<CrateRenderParams>);

impl From<Ref<CrateRenderParams>> for CrateRenderParamsRef {
    fn from(r: Ref<CrateRenderParams>) -> Self {
        CrateRenderParamsRef(r)
    }
}

impl CrateRenderParamsRef {
    pub fn crate_(&self) -> Ref<String> {
        self.0.child("crate")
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
    pub fn placement(&self) -> CrateRenderParamsPlacementRef {
        CrateRenderParamsPlacementRef(self.0.child("placement"))
    }
    pub fn install(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("install")
    }
}

/// CrateRenderReturns is what CrateRender returns.
#[derive(Default)]
pub struct CrateRenderReturns {
    pub application: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub bootstrap: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
}

impl IntoValue for CrateRenderReturns {
    fn into_value(self) -> Value {
        fields(vec![("application", self.application.into_value()), ("bootstrap", self.bootstrap.into_value())])
    }
}

impl From<CrateRenderReturns> for Val<CrateRenderReturns> {
    fn from(x: CrateRenderReturns) -> Self {
        as_val(x)
    }
}

/// CrateRenderReturnsRef reads a CrateRenderReturns through its fields.
pub struct CrateRenderReturnsRef(pub Ref<CrateRenderReturns>);

impl From<Ref<CrateRenderReturns>> for CrateRenderReturnsRef {
    fn from(r: Ref<CrateRenderReturns>) -> Self {
        CrateRenderReturnsRef(r)
    }
}

impl CrateRenderReturnsRef {
    pub fn application(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("application")
    }
    pub fn bootstrap(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("bootstrap")
    }
}

/// The action crate.#Render of vela/crate.
pub const CRATE_RENDER: Action<CrateRenderParams, CrateRenderReturns, CrateRenderReturnsRef> = Action::new("vela/crate", "crate.#Render", CrateRenderReturnsRef);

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

impl From<Ref<CueStrategyUnifyParams>> for CueStrategyUnifyParamsRef {
    fn from(r: Ref<CueStrategyUnifyParams>) -> Self {
        CueStrategyUnifyParamsRef(r)
    }
}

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

impl From<Ref<CueStrategyUnifyReturns>> for CueStrategyUnifyReturnsRef {
    fn from(r: Ref<CueStrategyUnifyReturns>) -> Self {
        CueStrategyUnifyReturnsRef(r)
    }
}

/// The action cue.#StrategyUnify of vela/cue.
pub const CUE_STRATEGY_UNIFY: Action<CueStrategyUnifyParams, CueStrategyUnifyReturns, CueStrategyUnifyReturnsRef> = Action::new("vela/cue", "cue.#StrategyUnify", CueStrategyUnifyReturnsRef);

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

impl From<Ref<HelmRenderParamsChartAuthSecretRef>> for HelmRenderParamsChartAuthSecretRefRef {
    fn from(r: Ref<HelmRenderParamsChartAuthSecretRef>) -> Self {
        HelmRenderParamsChartAuthSecretRefRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsChartAuth>> for HelmRenderParamsChartAuthRef {
    fn from(r: Ref<HelmRenderParamsChartAuth>) -> Self {
        HelmRenderParamsChartAuthRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsChart>> for HelmRenderParamsChartRef {
    fn from(r: Ref<HelmRenderParamsChart>) -> Self {
        HelmRenderParamsChartRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsRelease>> for HelmRenderParamsReleaseRef {
    fn from(r: Ref<HelmRenderParamsRelease>) -> Self {
        HelmRenderParamsReleaseRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsValuesFrom>> for HelmRenderParamsValuesFromRef {
    fn from(r: Ref<HelmRenderParamsValuesFrom>) -> Self {
        HelmRenderParamsValuesFromRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsContext>> for HelmRenderParamsContextRef {
    fn from(r: Ref<HelmRenderParamsContext>) -> Self {
        HelmRenderParamsContextRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsOptionsCache>> for HelmRenderParamsOptionsCacheRef {
    fn from(r: Ref<HelmRenderParamsOptionsCache>) -> Self {
        HelmRenderParamsOptionsCacheRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsOptionsPostRenderKustomize>> for HelmRenderParamsOptionsPostRenderKustomizeRef {
    fn from(r: Ref<HelmRenderParamsOptionsPostRenderKustomize>) -> Self {
        HelmRenderParamsOptionsPostRenderKustomizeRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsOptionsPostRenderExec>> for HelmRenderParamsOptionsPostRenderExecRef {
    fn from(r: Ref<HelmRenderParamsOptionsPostRenderExec>) -> Self {
        HelmRenderParamsOptionsPostRenderExecRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsOptionsPostRender>> for HelmRenderParamsOptionsPostRenderRef {
    fn from(r: Ref<HelmRenderParamsOptionsPostRender>) -> Self {
        HelmRenderParamsOptionsPostRenderRef(r)
    }
}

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

impl From<Ref<HelmRenderParamsOptions>> for HelmRenderParamsOptionsRef {
    fn from(r: Ref<HelmRenderParamsOptions>) -> Self {
        HelmRenderParamsOptionsRef(r)
    }
}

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

impl From<Ref<HelmRenderParams>> for HelmRenderParamsRef {
    fn from(r: Ref<HelmRenderParams>) -> Self {
        HelmRenderParamsRef(r)
    }
}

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

impl From<Ref<HelmRenderReturnsResources>> for HelmRenderReturnsResourcesRef {
    fn from(r: Ref<HelmRenderReturnsResources>) -> Self {
        HelmRenderReturnsResourcesRef(r)
    }
}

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

impl From<Ref<HelmRenderReturns>> for HelmRenderReturnsRef {
    fn from(r: Ref<HelmRenderReturns>) -> Self {
        HelmRenderReturnsRef(r)
    }
}

impl HelmRenderReturnsRef {
    pub fn resources(&self) -> Ref<Vec<Val<HelmRenderReturnsResources>>> {
        self.0.child("resources")
    }
    pub fn notes(&self) -> Ref<String> {
        self.0.child("notes")
    }
}

/// The action helm.#Render of vela/helm.
pub const HELM_RENDER: Action<HelmRenderParams, HelmRenderReturns, HelmRenderReturnsRef> = Action::new("vela/helm", "helm.#Render", HelmRenderReturnsRef);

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

impl From<Ref<HttpDoParamsRequest>> for HttpDoParamsRequestRef {
    fn from(r: Ref<HttpDoParamsRequest>) -> Self {
        HttpDoParamsRequestRef(r)
    }
}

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

impl From<Ref<HttpDoParams>> for HttpDoParamsRef {
    fn from(r: Ref<HttpDoParams>) -> Self {
        HttpDoParamsRef(r)
    }
}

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

impl From<Ref<HttpDoReturns>> for HttpDoReturnsRef {
    fn from(r: Ref<HttpDoReturns>) -> Self {
        HttpDoReturnsRef(r)
    }
}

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
pub const HTTP_DO: Action<HttpDoParams, HttpDoReturns, HttpDoReturnsRef> = Action::new("vela/http", "http.#Do", HttpDoReturnsRef);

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

impl From<Ref<KubeApplyParamsOptionsThreeWayMergePatch>> for KubeApplyParamsOptionsThreeWayMergePatchRef {
    fn from(r: Ref<KubeApplyParamsOptionsThreeWayMergePatch>) -> Self {
        KubeApplyParamsOptionsThreeWayMergePatchRef(r)
    }
}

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

impl From<Ref<KubeApplyParamsOptions>> for KubeApplyParamsOptionsRef {
    fn from(r: Ref<KubeApplyParamsOptions>) -> Self {
        KubeApplyParamsOptionsRef(r)
    }
}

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

impl From<Ref<KubeApplyParams>> for KubeApplyParamsRef {
    fn from(r: Ref<KubeApplyParams>) -> Self {
        KubeApplyParamsRef(r)
    }
}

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

impl From<Ref<KubeApplyReturns>> for KubeApplyReturnsRef {
    fn from(r: Ref<KubeApplyReturns>) -> Self {
        KubeApplyReturnsRef(r)
    }
}

/// The action kube.#Apply of vela/kube.
pub const KUBE_APPLY: Action<KubeApplyParams, KubeApplyReturns, KubeApplyReturnsRef> = Action::new("vela/kube", "kube.#Apply", KubeApplyReturnsRef);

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

impl From<Ref<KubeGetParamsResourceMetadata>> for KubeGetParamsResourceMetadataRef {
    fn from(r: Ref<KubeGetParamsResourceMetadata>) -> Self {
        KubeGetParamsResourceMetadataRef(r)
    }
}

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

impl From<Ref<KubeGetParamsResource>> for KubeGetParamsResourceRef {
    fn from(r: Ref<KubeGetParamsResource>) -> Self {
        KubeGetParamsResourceRef(r)
    }
}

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

impl From<Ref<KubeGetParams>> for KubeGetParamsRef {
    fn from(r: Ref<KubeGetParams>) -> Self {
        KubeGetParamsRef(r)
    }
}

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

impl From<Ref<KubeGetReturns>> for KubeGetReturnsRef {
    fn from(r: Ref<KubeGetReturns>) -> Self {
        KubeGetReturnsRef(r)
    }
}

/// The action kube.#Get of vela/kube.
pub const KUBE_GET: Action<KubeGetParams, KubeGetReturns, KubeGetReturnsRef> = Action::new("vela/kube", "kube.#Get", KubeGetReturnsRef);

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

impl From<Ref<KubeListParamsResource>> for KubeListParamsResourceRef {
    fn from(r: Ref<KubeListParamsResource>) -> Self {
        KubeListParamsResourceRef(r)
    }
}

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

impl From<Ref<KubeListParamsFilter>> for KubeListParamsFilterRef {
    fn from(r: Ref<KubeListParamsFilter>) -> Self {
        KubeListParamsFilterRef(r)
    }
}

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

impl From<Ref<KubeListParams>> for KubeListParamsRef {
    fn from(r: Ref<KubeListParams>) -> Self {
        KubeListParamsRef(r)
    }
}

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

impl From<Ref<KubeListReturns>> for KubeListReturnsRef {
    fn from(r: Ref<KubeListReturns>) -> Self {
        KubeListReturnsRef(r)
    }
}

/// The action kube.#List of vela/kube.
pub const KUBE_LIST: Action<KubeListParams, KubeListReturns, KubeListReturnsRef> = Action::new("vela/kube", "kube.#List", KubeListReturnsRef);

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

impl From<Ref<KubePatchParamsResourceMetadata>> for KubePatchParamsResourceMetadataRef {
    fn from(r: Ref<KubePatchParamsResourceMetadata>) -> Self {
        KubePatchParamsResourceMetadataRef(r)
    }
}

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

impl From<Ref<KubePatchParamsResource>> for KubePatchParamsResourceRef {
    fn from(r: Ref<KubePatchParamsResource>) -> Self {
        KubePatchParamsResourceRef(r)
    }
}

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

impl From<Ref<KubePatchParams>> for KubePatchParamsRef {
    fn from(r: Ref<KubePatchParams>) -> Self {
        KubePatchParamsRef(r)
    }
}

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

impl From<Ref<KubePatchReturns>> for KubePatchReturnsRef {
    fn from(r: Ref<KubePatchReturns>) -> Self {
        KubePatchReturnsRef(r)
    }
}

/// The action kube.#Patch of vela/kube.
pub const KUBE_PATCH: Action<KubePatchParams, KubePatchReturns, KubePatchReturnsRef> = Action::new("vela/kube", "kube.#Patch", KubePatchReturnsRef);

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

impl From<Ref<RegistryReadFileParams>> for RegistryReadFileParamsRef {
    fn from(r: Ref<RegistryReadFileParams>) -> Self {
        RegistryReadFileParamsRef(r)
    }
}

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

impl From<Ref<RegistryReadFileReturns>> for RegistryReadFileReturnsRef {
    fn from(r: Ref<RegistryReadFileReturns>) -> Self {
        RegistryReadFileReturnsRef(r)
    }
}

impl RegistryReadFileReturnsRef {
    pub fn content(&self) -> Ref<String> {
        self.0.child("content")
    }
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action registry.#ReadFile of vela/registry.
pub const REGISTRY_READ_FILE: Action<RegistryReadFileParams, RegistryReadFileReturns, RegistryReadFileReturnsRef> = Action::new("vela/registry", "registry.#ReadFile", RegistryReadFileReturnsRef);

/// RegistryMustReadFileParams is what RegistryMustReadFile takes.
#[derive(Default)]
pub struct RegistryMustReadFileParams {
    pub registry: Val<String>,
    pub path: Val<String>,
    pub r#ref: Val<String>,
}

impl IntoValue for RegistryMustReadFileParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("path", self.path.into_value()), ("ref", self.r#ref.into_value())])
    }
}

impl From<RegistryMustReadFileParams> for Val<RegistryMustReadFileParams> {
    fn from(x: RegistryMustReadFileParams) -> Self {
        as_val(x)
    }
}

/// RegistryMustReadFileParamsRef reads a RegistryMustReadFileParams through its fields.
pub struct RegistryMustReadFileParamsRef(pub Ref<RegistryMustReadFileParams>);

impl From<Ref<RegistryMustReadFileParams>> for RegistryMustReadFileParamsRef {
    fn from(r: Ref<RegistryMustReadFileParams>) -> Self {
        RegistryMustReadFileParamsRef(r)
    }
}

impl RegistryMustReadFileParamsRef {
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

/// RegistryMustReadFileReturns is what RegistryMustReadFile returns.
#[derive(Default)]
pub struct RegistryMustReadFileReturns {
    pub content: Val<Value>,
    pub found: Val<bool>,
}

impl IntoValue for RegistryMustReadFileReturns {
    fn into_value(self) -> Value {
        fields(vec![("content", self.content.into_value()), ("found", self.found.into_value())])
    }
}

impl From<RegistryMustReadFileReturns> for Val<RegistryMustReadFileReturns> {
    fn from(x: RegistryMustReadFileReturns) -> Self {
        as_val(x)
    }
}

/// RegistryMustReadFileReturnsRef reads a RegistryMustReadFileReturns through its fields.
pub struct RegistryMustReadFileReturnsRef(pub Ref<RegistryMustReadFileReturns>);

impl From<Ref<RegistryMustReadFileReturns>> for RegistryMustReadFileReturnsRef {
    fn from(r: Ref<RegistryMustReadFileReturns>) -> Self {
        RegistryMustReadFileReturnsRef(r)
    }
}

impl RegistryMustReadFileReturnsRef {
    pub fn content(&self) -> Ref<Value> {
        self.0.child("content")
    }
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action registry.#MustReadFile of vela/registry.
pub const REGISTRY_MUST_READ_FILE: Action<RegistryMustReadFileParams, RegistryMustReadFileReturns, RegistryMustReadFileReturnsRef> = Action::new("vela/registry", "registry.#MustReadFile", RegistryMustReadFileReturnsRef);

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

impl From<Ref<VelaconfigReadParams>> for VelaconfigReadParamsRef {
    fn from(r: Ref<VelaconfigReadParams>) -> Self {
        VelaconfigReadParamsRef(r)
    }
}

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

impl From<Ref<VelaconfigReadReturnsTemplate>> for VelaconfigReadReturnsTemplateRef {
    fn from(r: Ref<VelaconfigReadReturnsTemplate>) -> Self {
        VelaconfigReadReturnsTemplateRef(r)
    }
}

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

impl From<Ref<VelaconfigReadReturns>> for VelaconfigReadReturnsRef {
    fn from(r: Ref<VelaconfigReadReturns>) -> Self {
        VelaconfigReadReturnsRef(r)
    }
}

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
pub const VELACONFIG_READ: Action<VelaconfigReadParams, VelaconfigReadReturns, VelaconfigReadReturnsRef> = Action::new("vela/velaconfig", "velaconfig.#Read", VelaconfigReadReturnsRef);

/// The definition http.#Get of vela/http.
pub const HTTP_GET: PackageSchema = PackageSchema::new("vela/http", "http.#Get");

/// The definition http.#Post of vela/http.
pub const HTTP_POST: PackageSchema = PackageSchema::new("vela/http", "http.#Post");

/// The definition http.#Put of vela/http.
pub const HTTP_PUT: PackageSchema = PackageSchema::new("vela/http", "http.#Put");

/// The definition http.#Patch of vela/http.
pub const HTTP_PATCH: PackageSchema = PackageSchema::new("vela/http", "http.#Patch");

/// The definition http.#Delete of vela/http.
pub const HTTP_DELETE: PackageSchema = PackageSchema::new("vela/http", "http.#Delete");

/// The definition http.#Connect of vela/http.
pub const HTTP_CONNECT: PackageSchema = PackageSchema::new("vela/http", "http.#Connect");

/// The definition http.#OPTIONS of vela/http.
pub const HTTP_OPTIONS: PackageSchema = PackageSchema::new("vela/http", "http.#OPTIONS");

/// The definition http.#TRACE of vela/http.
pub const HTTP_TRACE: PackageSchema = PackageSchema::new("vela/http", "http.#TRACE");

/// The definition http.#Head of vela/http.
pub const HTTP_HEAD: PackageSchema = PackageSchema::new("vela/http", "http.#Head");

/// The definition k8s.#AWSElasticBlockStoreVolumeSource of vela/k8s.
pub const K8S_AWS_ELASTIC_BLOCK_STORE_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#AWSElasticBlockStoreVolumeSource");

/// The definition k8s.#Affinity of vela/k8s.
pub const K8S_AFFINITY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Affinity");

/// The definition k8s.#AppArmorProfile of vela/k8s.
pub const K8S_APP_ARMOR_PROFILE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#AppArmorProfile");

/// The definition k8s.#AzureDiskVolumeSource of vela/k8s.
pub const K8S_AZURE_DISK_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#AzureDiskVolumeSource");

/// The definition k8s.#AzureFileVolumeSource of vela/k8s.
pub const K8S_AZURE_FILE_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#AzureFileVolumeSource");

/// The definition k8s.#CSIVolumeSource of vela/k8s.
pub const K8S_CSI_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#CSIVolumeSource");

/// The definition k8s.#Capabilities of vela/k8s.
pub const K8S_CAPABILITIES: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Capabilities");

/// The definition k8s.#CephFSVolumeSource of vela/k8s.
pub const K8S_CEPH_FS_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#CephFSVolumeSource");

/// The definition k8s.#CinderVolumeSource of vela/k8s.
pub const K8S_CINDER_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#CinderVolumeSource");

/// The definition k8s.#ClientIPConfig of vela/k8s.
pub const K8S_CLIENT_IP_CONFIG: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ClientIPConfig");

/// The definition k8s.#ClusterTrustBundleProjection of vela/k8s.
pub const K8S_CLUSTER_TRUST_BUNDLE_PROJECTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ClusterTrustBundleProjection");

/// The definition k8s.#Condition of vela/k8s.
pub const K8S_CONDITION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Condition");

/// The definition k8s.#ConfigMap of vela/k8s.
pub const K8S_CONFIG_MAP: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ConfigMap");

/// The definition k8s.#ConfigMapEnvSource of vela/k8s.
pub const K8S_CONFIG_MAP_ENV_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ConfigMapEnvSource");

/// The definition k8s.#ConfigMapKeySelector of vela/k8s.
pub const K8S_CONFIG_MAP_KEY_SELECTOR: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ConfigMapKeySelector");

/// The definition k8s.#ConfigMapProjection of vela/k8s.
pub const K8S_CONFIG_MAP_PROJECTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ConfigMapProjection");

/// The definition k8s.#ConfigMapVolumeSource of vela/k8s.
pub const K8S_CONFIG_MAP_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ConfigMapVolumeSource");

/// The definition k8s.#Container of vela/k8s.
pub const K8S_CONTAINER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Container");

/// The definition k8s.#ContainerExtendedResourceRequest of vela/k8s.
pub const K8S_CONTAINER_EXTENDED_RESOURCE_REQUEST: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerExtendedResourceRequest");

/// The definition k8s.#ContainerPort of vela/k8s.
pub const K8S_CONTAINER_PORT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerPort");

/// The definition k8s.#ContainerResizePolicy of vela/k8s.
pub const K8S_CONTAINER_RESIZE_POLICY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerResizePolicy");

/// The definition k8s.#ContainerResourceMetricSource of vela/k8s.
pub const K8S_CONTAINER_RESOURCE_METRIC_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerResourceMetricSource");

/// The definition k8s.#ContainerResourceMetricStatus of vela/k8s.
pub const K8S_CONTAINER_RESOURCE_METRIC_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerResourceMetricStatus");

/// The definition k8s.#ContainerRestartRule of vela/k8s.
pub const K8S_CONTAINER_RESTART_RULE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerRestartRule");

/// The definition k8s.#ContainerRestartRuleOnExitCodes of vela/k8s.
pub const K8S_CONTAINER_RESTART_RULE_ON_EXIT_CODES: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerRestartRuleOnExitCodes");

/// The definition k8s.#ContainerState of vela/k8s.
pub const K8S_CONTAINER_STATE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerState");

/// The definition k8s.#ContainerStateRunning of vela/k8s.
pub const K8S_CONTAINER_STATE_RUNNING: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerStateRunning");

/// The definition k8s.#ContainerStateTerminated of vela/k8s.
pub const K8S_CONTAINER_STATE_TERMINATED: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerStateTerminated");

/// The definition k8s.#ContainerStateWaiting of vela/k8s.
pub const K8S_CONTAINER_STATE_WAITING: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerStateWaiting");

/// The definition k8s.#ContainerStatus of vela/k8s.
pub const K8S_CONTAINER_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerStatus");

/// The definition k8s.#ContainerUser of vela/k8s.
pub const K8S_CONTAINER_USER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ContainerUser");

/// The definition k8s.#CronJob of vela/k8s.
pub const K8S_CRON_JOB: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#CronJob");

/// The definition k8s.#CronJobSpec of vela/k8s.
pub const K8S_CRON_JOB_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#CronJobSpec");

/// The definition k8s.#CronJobStatus of vela/k8s.
pub const K8S_CRON_JOB_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#CronJobStatus");

/// The definition k8s.#CrossVersionObjectReference of vela/k8s.
pub const K8S_CROSS_VERSION_OBJECT_REFERENCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#CrossVersionObjectReference");

/// The definition k8s.#DaemonSet of vela/k8s.
pub const K8S_DAEMON_SET: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DaemonSet");

/// The definition k8s.#DaemonSetCondition of vela/k8s.
pub const K8S_DAEMON_SET_CONDITION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DaemonSetCondition");

/// The definition k8s.#DaemonSetSpec of vela/k8s.
pub const K8S_DAEMON_SET_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DaemonSetSpec");

/// The definition k8s.#DaemonSetStatus of vela/k8s.
pub const K8S_DAEMON_SET_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DaemonSetStatus");

/// The definition k8s.#DaemonSetUpdateStrategy of vela/k8s.
pub const K8S_DAEMON_SET_UPDATE_STRATEGY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DaemonSetUpdateStrategy");

/// The definition k8s.#Deployment of vela/k8s.
pub const K8S_DEPLOYMENT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Deployment");

/// The definition k8s.#DeploymentCondition of vela/k8s.
pub const K8S_DEPLOYMENT_CONDITION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DeploymentCondition");

/// The definition k8s.#DeploymentSpec of vela/k8s.
pub const K8S_DEPLOYMENT_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DeploymentSpec");

/// The definition k8s.#DeploymentStatus of vela/k8s.
pub const K8S_DEPLOYMENT_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DeploymentStatus");

/// The definition k8s.#DeploymentStrategy of vela/k8s.
pub const K8S_DEPLOYMENT_STRATEGY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DeploymentStrategy");

/// The definition k8s.#DownwardAPIProjection of vela/k8s.
pub const K8S_DOWNWARD_API_PROJECTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DownwardAPIProjection");

/// The definition k8s.#DownwardAPIVolumeFile of vela/k8s.
pub const K8S_DOWNWARD_API_VOLUME_FILE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DownwardAPIVolumeFile");

/// The definition k8s.#DownwardAPIVolumeSource of vela/k8s.
pub const K8S_DOWNWARD_API_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#DownwardAPIVolumeSource");

/// The definition k8s.#EmptyDirVolumeSource of vela/k8s.
pub const K8S_EMPTY_DIR_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#EmptyDirVolumeSource");

/// The definition k8s.#EnvFromSource of vela/k8s.
pub const K8S_ENV_FROM_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#EnvFromSource");

/// The definition k8s.#EnvVar of vela/k8s.
pub const K8S_ENV_VAR: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#EnvVar");

/// The definition k8s.#EnvVarSource of vela/k8s.
pub const K8S_ENV_VAR_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#EnvVarSource");

/// The definition k8s.#EphemeralContainer of vela/k8s.
pub const K8S_EPHEMERAL_CONTAINER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#EphemeralContainer");

/// The definition k8s.#EphemeralContainerCommon of vela/k8s.
pub const K8S_EPHEMERAL_CONTAINER_COMMON: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#EphemeralContainerCommon");

/// The definition k8s.#EphemeralVolumeSource of vela/k8s.
pub const K8S_EPHEMERAL_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#EphemeralVolumeSource");

/// The definition k8s.#EvictionResponder of vela/k8s.
pub const K8S_EVICTION_RESPONDER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#EvictionResponder");

/// The definition k8s.#ExecAction of vela/k8s.
pub const K8S_EXEC_ACTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ExecAction");

/// The definition k8s.#ExternalMetricSource of vela/k8s.
pub const K8S_EXTERNAL_METRIC_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ExternalMetricSource");

/// The definition k8s.#ExternalMetricStatus of vela/k8s.
pub const K8S_EXTERNAL_METRIC_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ExternalMetricStatus");

/// The definition k8s.#FCVolumeSource of vela/k8s.
pub const K8S_FC_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#FCVolumeSource");

/// The definition k8s.#FieldsV1 of vela/k8s.
pub const K8S_FIELDS_V1: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#FieldsV1");

/// The definition k8s.#FileKeySelector of vela/k8s.
pub const K8S_FILE_KEY_SELECTOR: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#FileKeySelector");

/// The definition k8s.#FlexVolumeSource of vela/k8s.
pub const K8S_FLEX_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#FlexVolumeSource");

/// The definition k8s.#FlockerVolumeSource of vela/k8s.
pub const K8S_FLOCKER_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#FlockerVolumeSource");

/// The definition k8s.#GCEPersistentDiskVolumeSource of vela/k8s.
pub const K8S_GCE_PERSISTENT_DISK_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#GCEPersistentDiskVolumeSource");

/// The definition k8s.#GRPCAction of vela/k8s.
pub const K8S_GRPC_ACTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#GRPCAction");

/// The definition k8s.#GitRepoVolumeSource of vela/k8s.
pub const K8S_GIT_REPO_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#GitRepoVolumeSource");

/// The definition k8s.#GlusterfsVolumeSource of vela/k8s.
pub const K8S_GLUSTERFS_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#GlusterfsVolumeSource");

/// The definition k8s.#HPAScalingPolicy of vela/k8s.
pub const K8S_HPA_SCALING_POLICY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HPAScalingPolicy");

/// The definition k8s.#HPAScalingRules of vela/k8s.
pub const K8S_HPA_SCALING_RULES: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HPAScalingRules");

/// The definition k8s.#HTTPGetAction of vela/k8s.
pub const K8S_HTTP_GET_ACTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HTTPGetAction");

/// The definition k8s.#HTTPHeader of vela/k8s.
pub const K8S_HTTP_HEADER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HTTPHeader");

/// The definition k8s.#HTTPIngressPath of vela/k8s.
pub const K8S_HTTP_INGRESS_PATH: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HTTPIngressPath");

/// The definition k8s.#HTTPIngressRuleValue of vela/k8s.
pub const K8S_HTTP_INGRESS_RULE_VALUE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HTTPIngressRuleValue");

/// The definition k8s.#HorizontalPodAutoscaler of vela/k8s.
pub const K8S_HORIZONTAL_POD_AUTOSCALER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HorizontalPodAutoscaler");

/// The definition k8s.#HorizontalPodAutoscalerBehavior of vela/k8s.
pub const K8S_HORIZONTAL_POD_AUTOSCALER_BEHAVIOR: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HorizontalPodAutoscalerBehavior");

/// The definition k8s.#HorizontalPodAutoscalerCondition of vela/k8s.
pub const K8S_HORIZONTAL_POD_AUTOSCALER_CONDITION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HorizontalPodAutoscalerCondition");

/// The definition k8s.#HorizontalPodAutoscalerSpec of vela/k8s.
pub const K8S_HORIZONTAL_POD_AUTOSCALER_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HorizontalPodAutoscalerSpec");

/// The definition k8s.#HorizontalPodAutoscalerStatus of vela/k8s.
pub const K8S_HORIZONTAL_POD_AUTOSCALER_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HorizontalPodAutoscalerStatus");

/// The definition k8s.#HostAlias of vela/k8s.
pub const K8S_HOST_ALIAS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HostAlias");

/// The definition k8s.#HostIP of vela/k8s.
pub const K8S_HOST_IP: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HostIP");

/// The definition k8s.#HostPathVolumeSource of vela/k8s.
pub const K8S_HOST_PATH_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#HostPathVolumeSource");

/// The definition k8s.#ISCSIVolumeSource of vela/k8s.
pub const K8S_ISCSI_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ISCSIVolumeSource");

/// The definition k8s.#ImageVolumeSource of vela/k8s.
pub const K8S_IMAGE_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ImageVolumeSource");

/// The definition k8s.#ImageVolumeStatus of vela/k8s.
pub const K8S_IMAGE_VOLUME_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ImageVolumeStatus");

/// The definition k8s.#Ingress of vela/k8s.
pub const K8S_INGRESS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Ingress");

/// The definition k8s.#IngressBackend of vela/k8s.
pub const K8S_INGRESS_BACKEND: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressBackend");

/// The definition k8s.#IngressLoadBalancerIngress of vela/k8s.
pub const K8S_INGRESS_LOAD_BALANCER_INGRESS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressLoadBalancerIngress");

/// The definition k8s.#IngressLoadBalancerStatus of vela/k8s.
pub const K8S_INGRESS_LOAD_BALANCER_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressLoadBalancerStatus");

/// The definition k8s.#IngressPortStatus of vela/k8s.
pub const K8S_INGRESS_PORT_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressPortStatus");

/// The definition k8s.#IngressRule of vela/k8s.
pub const K8S_INGRESS_RULE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressRule");

/// The definition k8s.#IngressRuleValue of vela/k8s.
pub const K8S_INGRESS_RULE_VALUE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressRuleValue");

/// The definition k8s.#IngressServiceBackend of vela/k8s.
pub const K8S_INGRESS_SERVICE_BACKEND: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressServiceBackend");

/// The definition k8s.#IngressSpec of vela/k8s.
pub const K8S_INGRESS_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressSpec");

/// The definition k8s.#IngressStatus of vela/k8s.
pub const K8S_INGRESS_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressStatus");

/// The definition k8s.#IngressTLS of vela/k8s.
pub const K8S_INGRESS_TLS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#IngressTLS");

/// The definition k8s.#Job of vela/k8s.
pub const K8S_JOB: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Job");

/// The definition k8s.#JobCondition of vela/k8s.
pub const K8S_JOB_CONDITION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#JobCondition");

/// The definition k8s.#JobSchedulingConfiguration of vela/k8s.
pub const K8S_JOB_SCHEDULING_CONFIGURATION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#JobSchedulingConfiguration");

/// The definition k8s.#JobSpec of vela/k8s.
pub const K8S_JOB_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#JobSpec");

/// The definition k8s.#JobStatus of vela/k8s.
pub const K8S_JOB_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#JobStatus");

/// The definition k8s.#JobTemplateSpec of vela/k8s.
pub const K8S_JOB_TEMPLATE_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#JobTemplateSpec");

/// The definition k8s.#KeyToPath of vela/k8s.
pub const K8S_KEY_TO_PATH: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#KeyToPath");

/// The definition k8s.#LabelSelector of vela/k8s.
pub const K8S_LABEL_SELECTOR: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#LabelSelector");

/// The definition k8s.#LabelSelectorRequirement of vela/k8s.
pub const K8S_LABEL_SELECTOR_REQUIREMENT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#LabelSelectorRequirement");

/// The definition k8s.#Lifecycle of vela/k8s.
pub const K8S_LIFECYCLE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Lifecycle");

/// The definition k8s.#LifecycleHandler of vela/k8s.
pub const K8S_LIFECYCLE_HANDLER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#LifecycleHandler");

/// The definition k8s.#LinuxContainerUser of vela/k8s.
pub const K8S_LINUX_CONTAINER_USER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#LinuxContainerUser");

/// The definition k8s.#LoadBalancerIngress of vela/k8s.
pub const K8S_LOAD_BALANCER_INGRESS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#LoadBalancerIngress");

/// The definition k8s.#LoadBalancerStatus of vela/k8s.
pub const K8S_LOAD_BALANCER_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#LoadBalancerStatus");

/// The definition k8s.#LocalObjectReference of vela/k8s.
pub const K8S_LOCAL_OBJECT_REFERENCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#LocalObjectReference");

/// The definition k8s.#ManagedFieldsEntry of vela/k8s.
pub const K8S_MANAGED_FIELDS_ENTRY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ManagedFieldsEntry");

/// The definition k8s.#MetricIdentifier of vela/k8s.
pub const K8S_METRIC_IDENTIFIER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#MetricIdentifier");

/// The definition k8s.#MetricSpec of vela/k8s.
pub const K8S_METRIC_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#MetricSpec");

/// The definition k8s.#MetricStatus of vela/k8s.
pub const K8S_METRIC_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#MetricStatus");

/// The definition k8s.#MetricTarget of vela/k8s.
pub const K8S_METRIC_TARGET: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#MetricTarget");

/// The definition k8s.#MetricValueStatus of vela/k8s.
pub const K8S_METRIC_VALUE_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#MetricValueStatus");

/// The definition k8s.#ModifyVolumeStatus of vela/k8s.
pub const K8S_MODIFY_VOLUME_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ModifyVolumeStatus");

/// The definition k8s.#NFSVolumeSource of vela/k8s.
pub const K8S_NFS_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#NFSVolumeSource");

/// The definition k8s.#NodeAffinity of vela/k8s.
pub const K8S_NODE_AFFINITY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#NodeAffinity");

/// The definition k8s.#NodeAllocatableMappedResources of vela/k8s.
pub const K8S_NODE_ALLOCATABLE_MAPPED_RESOURCES: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#NodeAllocatableMappedResources");

/// The definition k8s.#NodeAllocatableOverheadResources of vela/k8s.
pub const K8S_NODE_ALLOCATABLE_OVERHEAD_RESOURCES: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#NodeAllocatableOverheadResources");

/// The definition k8s.#NodeAllocatableResourceClaimStatus of vela/k8s.
pub const K8S_NODE_ALLOCATABLE_RESOURCE_CLAIM_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#NodeAllocatableResourceClaimStatus");

/// The definition k8s.#NodeSelector of vela/k8s.
pub const K8S_NODE_SELECTOR: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#NodeSelector");

/// The definition k8s.#NodeSelectorRequirement of vela/k8s.
pub const K8S_NODE_SELECTOR_REQUIREMENT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#NodeSelectorRequirement");

/// The definition k8s.#NodeSelectorTerm of vela/k8s.
pub const K8S_NODE_SELECTOR_TERM: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#NodeSelectorTerm");

/// The definition k8s.#ObjectFieldSelector of vela/k8s.
pub const K8S_OBJECT_FIELD_SELECTOR: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ObjectFieldSelector");

/// The definition k8s.#ObjectMeta of vela/k8s.
pub const K8S_OBJECT_META: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ObjectMeta");

/// The definition k8s.#ObjectMetricSource of vela/k8s.
pub const K8S_OBJECT_METRIC_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ObjectMetricSource");

/// The definition k8s.#ObjectMetricStatus of vela/k8s.
pub const K8S_OBJECT_METRIC_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ObjectMetricStatus");

/// The definition k8s.#ObjectReference of vela/k8s.
pub const K8S_OBJECT_REFERENCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ObjectReference");

/// The definition k8s.#OwnerReference of vela/k8s.
pub const K8S_OWNER_REFERENCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#OwnerReference");

/// The definition k8s.#PersistentVolumeClaim of vela/k8s.
pub const K8S_PERSISTENT_VOLUME_CLAIM: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PersistentVolumeClaim");

/// The definition k8s.#PersistentVolumeClaimCondition of vela/k8s.
pub const K8S_PERSISTENT_VOLUME_CLAIM_CONDITION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PersistentVolumeClaimCondition");

/// The definition k8s.#PersistentVolumeClaimSpec of vela/k8s.
pub const K8S_PERSISTENT_VOLUME_CLAIM_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PersistentVolumeClaimSpec");

/// The definition k8s.#PersistentVolumeClaimStatus of vela/k8s.
pub const K8S_PERSISTENT_VOLUME_CLAIM_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PersistentVolumeClaimStatus");

/// The definition k8s.#PersistentVolumeClaimTemplate of vela/k8s.
pub const K8S_PERSISTENT_VOLUME_CLAIM_TEMPLATE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PersistentVolumeClaimTemplate");

/// The definition k8s.#PersistentVolumeClaimVolumeSource of vela/k8s.
pub const K8S_PERSISTENT_VOLUME_CLAIM_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PersistentVolumeClaimVolumeSource");

/// The definition k8s.#PhotonPersistentDiskVolumeSource of vela/k8s.
pub const K8S_PHOTON_PERSISTENT_DISK_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PhotonPersistentDiskVolumeSource");

/// The definition k8s.#Pod of vela/k8s.
pub const K8S_POD: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Pod");

/// The definition k8s.#PodAffinity of vela/k8s.
pub const K8S_POD_AFFINITY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodAffinity");

/// The definition k8s.#PodAffinityTerm of vela/k8s.
pub const K8S_POD_AFFINITY_TERM: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodAffinityTerm");

/// The definition k8s.#PodAntiAffinity of vela/k8s.
pub const K8S_POD_ANTI_AFFINITY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodAntiAffinity");

/// The definition k8s.#PodCertificateProjection of vela/k8s.
pub const K8S_POD_CERTIFICATE_PROJECTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodCertificateProjection");

/// The definition k8s.#PodCondition of vela/k8s.
pub const K8S_POD_CONDITION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodCondition");

/// The definition k8s.#PodDNSConfig of vela/k8s.
pub const K8S_POD_DNS_CONFIG: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodDNSConfig");

/// The definition k8s.#PodDNSConfigOption of vela/k8s.
pub const K8S_POD_DNS_CONFIG_OPTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodDNSConfigOption");

/// The definition k8s.#PodExtendedResourceClaimStatus of vela/k8s.
pub const K8S_POD_EXTENDED_RESOURCE_CLAIM_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodExtendedResourceClaimStatus");

/// The definition k8s.#PodFailurePolicy of vela/k8s.
pub const K8S_POD_FAILURE_POLICY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodFailurePolicy");

/// The definition k8s.#PodFailurePolicyOnExitCodesRequirement of vela/k8s.
pub const K8S_POD_FAILURE_POLICY_ON_EXIT_CODES_REQUIREMENT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodFailurePolicyOnExitCodesRequirement");

/// The definition k8s.#PodFailurePolicyOnPodConditionsPattern of vela/k8s.
pub const K8S_POD_FAILURE_POLICY_ON_POD_CONDITIONS_PATTERN: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodFailurePolicyOnPodConditionsPattern");

/// The definition k8s.#PodFailurePolicyRule of vela/k8s.
pub const K8S_POD_FAILURE_POLICY_RULE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodFailurePolicyRule");

/// The definition k8s.#PodIP of vela/k8s.
pub const K8S_POD_IP: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodIP");

/// The definition k8s.#PodOS of vela/k8s.
pub const K8S_POD_OS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodOS");

/// The definition k8s.#PodReadinessGate of vela/k8s.
pub const K8S_POD_READINESS_GATE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodReadinessGate");

/// The definition k8s.#PodResourceClaim of vela/k8s.
pub const K8S_POD_RESOURCE_CLAIM: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodResourceClaim");

/// The definition k8s.#PodResourceClaimStatus of vela/k8s.
pub const K8S_POD_RESOURCE_CLAIM_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodResourceClaimStatus");

/// The definition k8s.#PodSchedulingGate of vela/k8s.
pub const K8S_POD_SCHEDULING_GATE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodSchedulingGate");

/// The definition k8s.#PodSchedulingGroup of vela/k8s.
pub const K8S_POD_SCHEDULING_GROUP: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodSchedulingGroup");

/// The definition k8s.#PodSecurityContext of vela/k8s.
pub const K8S_POD_SECURITY_CONTEXT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodSecurityContext");

/// The definition k8s.#PodSpec of vela/k8s.
pub const K8S_POD_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodSpec");

/// The definition k8s.#PodStatus of vela/k8s.
pub const K8S_POD_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodStatus");

/// The definition k8s.#PodTemplateSpec of vela/k8s.
pub const K8S_POD_TEMPLATE_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodTemplateSpec");

/// The definition k8s.#PodVolumeHealth of vela/k8s.
pub const K8S_POD_VOLUME_HEALTH: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodVolumeHealth");

/// The definition k8s.#PodsMetricSource of vela/k8s.
pub const K8S_PODS_METRIC_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodsMetricSource");

/// The definition k8s.#PodsMetricStatus of vela/k8s.
pub const K8S_PODS_METRIC_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PodsMetricStatus");

/// The definition k8s.#PortStatus of vela/k8s.
pub const K8S_PORT_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PortStatus");

/// The definition k8s.#PortworxVolumeSource of vela/k8s.
pub const K8S_PORTWORX_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PortworxVolumeSource");

/// The definition k8s.#PreferredSchedulingTerm of vela/k8s.
pub const K8S_PREFERRED_SCHEDULING_TERM: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#PreferredSchedulingTerm");

/// The definition k8s.#Probe of vela/k8s.
pub const K8S_PROBE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Probe");

/// The definition k8s.#ProbeHandler of vela/k8s.
pub const K8S_PROBE_HANDLER: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ProbeHandler");

/// The definition k8s.#ProjectedVolumeSource of vela/k8s.
pub const K8S_PROJECTED_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ProjectedVolumeSource");

/// The definition k8s.#QuobyteVolumeSource of vela/k8s.
pub const K8S_QUOBYTE_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#QuobyteVolumeSource");

/// The definition k8s.#RBDVolumeSource of vela/k8s.
pub const K8S_RBD_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#RBDVolumeSource");

/// The definition k8s.#ResourceClaim of vela/k8s.
pub const K8S_RESOURCE_CLAIM: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ResourceClaim");

/// The definition k8s.#ResourceFieldSelector of vela/k8s.
pub const K8S_RESOURCE_FIELD_SELECTOR: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ResourceFieldSelector");

/// The definition k8s.#ResourceHealth of vela/k8s.
pub const K8S_RESOURCE_HEALTH: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ResourceHealth");

/// The definition k8s.#ResourceMetricSource of vela/k8s.
pub const K8S_RESOURCE_METRIC_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ResourceMetricSource");

/// The definition k8s.#ResourceMetricStatus of vela/k8s.
pub const K8S_RESOURCE_METRIC_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ResourceMetricStatus");

/// The definition k8s.#ResourceRequirements of vela/k8s.
pub const K8S_RESOURCE_REQUIREMENTS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ResourceRequirements");

/// The definition k8s.#ResourceStatus of vela/k8s.
pub const K8S_RESOURCE_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ResourceStatus");

/// The definition k8s.#RollingUpdateDaemonSet of vela/k8s.
pub const K8S_ROLLING_UPDATE_DAEMON_SET: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#RollingUpdateDaemonSet");

/// The definition k8s.#RollingUpdateDeployment of vela/k8s.
pub const K8S_ROLLING_UPDATE_DEPLOYMENT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#RollingUpdateDeployment");

/// The definition k8s.#RollingUpdateStatefulSetStrategy of vela/k8s.
pub const K8S_ROLLING_UPDATE_STATEFUL_SET_STRATEGY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#RollingUpdateStatefulSetStrategy");

/// The definition k8s.#SELinuxOptions of vela/k8s.
pub const K8S_SE_LINUX_OPTIONS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SELinuxOptions");

/// The definition k8s.#ScaleIOVolumeSource of vela/k8s.
pub const K8S_SCALE_IO_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ScaleIOVolumeSource");

/// The definition k8s.#SeccompProfile of vela/k8s.
pub const K8S_SECCOMP_PROFILE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SeccompProfile");

/// The definition k8s.#Secret of vela/k8s.
pub const K8S_SECRET: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Secret");

/// The definition k8s.#SecretEnvSource of vela/k8s.
pub const K8S_SECRET_ENV_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SecretEnvSource");

/// The definition k8s.#SecretKeySelector of vela/k8s.
pub const K8S_SECRET_KEY_SELECTOR: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SecretKeySelector");

/// The definition k8s.#SecretProjection of vela/k8s.
pub const K8S_SECRET_PROJECTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SecretProjection");

/// The definition k8s.#SecretVolumeSource of vela/k8s.
pub const K8S_SECRET_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SecretVolumeSource");

/// The definition k8s.#SecurityContext of vela/k8s.
pub const K8S_SECURITY_CONTEXT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SecurityContext");

/// The definition k8s.#Service of vela/k8s.
pub const K8S_SERVICE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Service");

/// The definition k8s.#ServiceAccountTokenProjection of vela/k8s.
pub const K8S_SERVICE_ACCOUNT_TOKEN_PROJECTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ServiceAccountTokenProjection");

/// The definition k8s.#ServiceBackendPort of vela/k8s.
pub const K8S_SERVICE_BACKEND_PORT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ServiceBackendPort");

/// The definition k8s.#ServicePort of vela/k8s.
pub const K8S_SERVICE_PORT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ServicePort");

/// The definition k8s.#ServiceSpec of vela/k8s.
pub const K8S_SERVICE_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ServiceSpec");

/// The definition k8s.#ServiceStatus of vela/k8s.
pub const K8S_SERVICE_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#ServiceStatus");

/// The definition k8s.#SessionAffinityConfig of vela/k8s.
pub const K8S_SESSION_AFFINITY_CONFIG: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SessionAffinityConfig");

/// The definition k8s.#SleepAction of vela/k8s.
pub const K8S_SLEEP_ACTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SleepAction");

/// The definition k8s.#StatefulSet of vela/k8s.
pub const K8S_STATEFUL_SET: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#StatefulSet");

/// The definition k8s.#StatefulSetCondition of vela/k8s.
pub const K8S_STATEFUL_SET_CONDITION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#StatefulSetCondition");

/// The definition k8s.#StatefulSetOrdinals of vela/k8s.
pub const K8S_STATEFUL_SET_ORDINALS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#StatefulSetOrdinals");

/// The definition k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy of vela/k8s.
pub const K8S_STATEFUL_SET_PERSISTENT_VOLUME_CLAIM_RETENTION_POLICY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy");

/// The definition k8s.#StatefulSetSpec of vela/k8s.
pub const K8S_STATEFUL_SET_SPEC: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#StatefulSetSpec");

/// The definition k8s.#StatefulSetStatus of vela/k8s.
pub const K8S_STATEFUL_SET_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#StatefulSetStatus");

/// The definition k8s.#StatefulSetUpdateStrategy of vela/k8s.
pub const K8S_STATEFUL_SET_UPDATE_STRATEGY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#StatefulSetUpdateStrategy");

/// The definition k8s.#StorageOSVolumeSource of vela/k8s.
pub const K8S_STORAGE_OS_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#StorageOSVolumeSource");

/// The definition k8s.#SuccessPolicy of vela/k8s.
pub const K8S_SUCCESS_POLICY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SuccessPolicy");

/// The definition k8s.#SuccessPolicyRule of vela/k8s.
pub const K8S_SUCCESS_POLICY_RULE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#SuccessPolicyRule");

/// The definition k8s.#Sysctl of vela/k8s.
pub const K8S_SYSCTL: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Sysctl");

/// The definition k8s.#TCPSocketAction of vela/k8s.
pub const K8S_TCP_SOCKET_ACTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#TCPSocketAction");

/// The definition k8s.#Toleration of vela/k8s.
pub const K8S_TOLERATION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Toleration");

/// The definition k8s.#TopologyConstraint of vela/k8s.
pub const K8S_TOPOLOGY_CONSTRAINT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#TopologyConstraint");

/// The definition k8s.#TopologySpreadConstraint of vela/k8s.
pub const K8S_TOPOLOGY_SPREAD_CONSTRAINT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#TopologySpreadConstraint");

/// The definition k8s.#TypeMeta of vela/k8s.
pub const K8S_TYPE_META: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#TypeMeta");

/// The definition k8s.#TypedLocalObjectReference of vela/k8s.
pub const K8S_TYPED_LOCAL_OBJECT_REFERENCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#TypedLocalObjectReference");

/// The definition k8s.#TypedObjectReference of vela/k8s.
pub const K8S_TYPED_OBJECT_REFERENCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#TypedObjectReference");

/// The definition k8s.#UncountedTerminatedPods of vela/k8s.
pub const K8S_UNCOUNTED_TERMINATED_PODS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#UncountedTerminatedPods");

/// The definition k8s.#Volume of vela/k8s.
pub const K8S_VOLUME: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#Volume");

/// The definition k8s.#VolumeDevice of vela/k8s.
pub const K8S_VOLUME_DEVICE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VolumeDevice");

/// The definition k8s.#VolumeHealthCondition of vela/k8s.
pub const K8S_VOLUME_HEALTH_CONDITION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VolumeHealthCondition");

/// The definition k8s.#VolumeHealthStatus of vela/k8s.
pub const K8S_VOLUME_HEALTH_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VolumeHealthStatus");

/// The definition k8s.#VolumeMount of vela/k8s.
pub const K8S_VOLUME_MOUNT: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VolumeMount");

/// The definition k8s.#VolumeMountStatus of vela/k8s.
pub const K8S_VOLUME_MOUNT_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VolumeMountStatus");

/// The definition k8s.#VolumeProjection of vela/k8s.
pub const K8S_VOLUME_PROJECTION: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VolumeProjection");

/// The definition k8s.#VolumeResourceRequirements of vela/k8s.
pub const K8S_VOLUME_RESOURCE_REQUIREMENTS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VolumeResourceRequirements");

/// The definition k8s.#VolumeSource of vela/k8s.
pub const K8S_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VolumeSource");

/// The definition k8s.#VolumeStatus of vela/k8s.
pub const K8S_VOLUME_STATUS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VolumeStatus");

/// The definition k8s.#VsphereVirtualDiskVolumeSource of vela/k8s.
pub const K8S_VSPHERE_VIRTUAL_DISK_VOLUME_SOURCE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#VsphereVirtualDiskVolumeSource");

/// The definition k8s.#WeightedPodAffinityTerm of vela/k8s.
pub const K8S_WEIGHTED_POD_AFFINITY_TERM: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WeightedPodAffinityTerm");

/// The definition k8s.#WindowsSecurityContextOptions of vela/k8s.
pub const K8S_WINDOWS_SECURITY_CONTEXT_OPTIONS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WindowsSecurityContextOptions");

/// The definition k8s.#WorkloadPodGroupAllDisruptionMode of vela/k8s.
pub const K8S_WORKLOAD_POD_GROUP_ALL_DISRUPTION_MODE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WorkloadPodGroupAllDisruptionMode");

/// The definition k8s.#WorkloadPodGroupBasicSchedulingPolicy of vela/k8s.
pub const K8S_WORKLOAD_POD_GROUP_BASIC_SCHEDULING_POLICY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WorkloadPodGroupBasicSchedulingPolicy");

/// The definition k8s.#WorkloadPodGroupDisruptionMode of vela/k8s.
pub const K8S_WORKLOAD_POD_GROUP_DISRUPTION_MODE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WorkloadPodGroupDisruptionMode");

/// The definition k8s.#WorkloadPodGroupGangSchedulingPolicy of vela/k8s.
pub const K8S_WORKLOAD_POD_GROUP_GANG_SCHEDULING_POLICY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WorkloadPodGroupGangSchedulingPolicy");

/// The definition k8s.#WorkloadPodGroupResourceClaim of vela/k8s.
pub const K8S_WORKLOAD_POD_GROUP_RESOURCE_CLAIM: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WorkloadPodGroupResourceClaim");

/// The definition k8s.#WorkloadPodGroupSchedulingConstraints of vela/k8s.
pub const K8S_WORKLOAD_POD_GROUP_SCHEDULING_CONSTRAINTS: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WorkloadPodGroupSchedulingConstraints");

/// The definition k8s.#WorkloadPodGroupSchedulingPolicy of vela/k8s.
pub const K8S_WORKLOAD_POD_GROUP_SCHEDULING_POLICY: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WorkloadPodGroupSchedulingPolicy");

/// The definition k8s.#WorkloadPodGroupSingleDisruptionMode of vela/k8s.
pub const K8S_WORKLOAD_POD_GROUP_SINGLE_DISRUPTION_MODE: PackageSchema = PackageSchema::new("vela/k8s", "k8s.#WorkloadPodGroupSingleDisruptionMode");

/// The definition velaconfig.#ObjectRef of vela/velaconfig.
pub const VELACONFIG_OBJECT_REF: PackageSchema = PackageSchema::new("vela/velaconfig", "velaconfig.#ObjectRef");
