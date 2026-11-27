//! Code generated from the provider packages; DO NOT EDIT.
#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]

use crate::{IntoValue, IntOrString, Ref, Val, Value, Action, PackageSchema, as_val, fields};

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

/// The definition velaconfig.#ObjectRef of vela/velaconfig.
pub const VELACONFIG_OBJECT_REF: PackageSchema = PackageSchema::new("vela/velaconfig", "velaconfig.#ObjectRef");
