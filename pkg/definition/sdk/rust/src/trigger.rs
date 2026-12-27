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

/// ClusterHealthParams is what ClusterHealth takes.
#[derive(Default)]
pub struct ClusterHealthParams {
}

impl IntoValue for ClusterHealthParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ClusterHealthParams> for Val<ClusterHealthParams> {
    fn from(x: ClusterHealthParams) -> Self {
        as_val(x)
    }
}

/// ClusterHealthParamsRef reads a ClusterHealthParams through its fields.
pub struct ClusterHealthParamsRef(pub Ref<ClusterHealthParams>);

impl From<Ref<ClusterHealthParams>> for ClusterHealthParamsRef {
    fn from(r: Ref<ClusterHealthParams>) -> Self {
        ClusterHealthParamsRef(r)
    }
}

/// ClusterHealthReturnsClusters is generated.
#[derive(Default)]
pub struct ClusterHealthReturnsClusters {
    /// The cluster's name
    pub name: Val<String>,
    /// Whether it answered the latest probe
    pub healthy: Val<bool>,
    /// When it last turned healthy or unhealthy, RFC 3339
    pub since: Val<String>,
    /// How many seconds it has been so
    pub seconds: Val<i64>,
    /// The cluster's labels
    pub labels: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for ClusterHealthReturnsClusters {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("healthy", self.healthy.into_value()), ("since", self.since.into_value()), ("seconds", self.seconds.into_value()), ("labels", self.labels.into_value())])
    }
}

impl From<ClusterHealthReturnsClusters> for Val<ClusterHealthReturnsClusters> {
    fn from(x: ClusterHealthReturnsClusters) -> Self {
        as_val(x)
    }
}

/// ClusterHealthReturnsClustersRef reads a ClusterHealthReturnsClusters through its fields.
pub struct ClusterHealthReturnsClustersRef(pub Ref<ClusterHealthReturnsClusters>);

impl From<Ref<ClusterHealthReturnsClusters>> for ClusterHealthReturnsClustersRef {
    fn from(r: Ref<ClusterHealthReturnsClusters>) -> Self {
        ClusterHealthReturnsClustersRef(r)
    }
}

impl ClusterHealthReturnsClustersRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn healthy(&self) -> Ref<bool> {
        self.0.child("healthy")
    }
    pub fn since(&self) -> Ref<String> {
        self.0.child("since")
    }
    pub fn seconds(&self) -> Ref<i64> {
        self.0.child("seconds")
    }
    pub fn labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("labels")
    }
}

/// ClusterHealthReturns is what ClusterHealth returns.
#[derive(Default)]
pub struct ClusterHealthReturns {
    /// Whether vela-core is probing the clusters
    pub probing: Val<bool>,
    pub clusters: Val<Vec<Val<ClusterHealthReturnsClusters>>>,
}

impl IntoValue for ClusterHealthReturns {
    fn into_value(self) -> Value {
        fields(vec![("probing", self.probing.into_value()), ("clusters", self.clusters.into_value())])
    }
}

impl From<ClusterHealthReturns> for Val<ClusterHealthReturns> {
    fn from(x: ClusterHealthReturns) -> Self {
        as_val(x)
    }
}

/// ClusterHealthReturnsRef reads a ClusterHealthReturns through its fields.
pub struct ClusterHealthReturnsRef(pub Ref<ClusterHealthReturns>);

impl From<Ref<ClusterHealthReturns>> for ClusterHealthReturnsRef {
    fn from(r: Ref<ClusterHealthReturns>) -> Self {
        ClusterHealthReturnsRef(r)
    }
}

impl ClusterHealthReturnsRef {
    pub fn probing(&self) -> Ref<bool> {
        self.0.child("probing")
    }
    pub fn clusters(&self) -> Ref<Vec<Val<ClusterHealthReturnsClusters>>> {
        self.0.child("clusters")
    }
}

/// The action cluster.#Health of vela/cluster.
pub const CLUSTER_HEALTH: Action<ClusterHealthParams, ClusterHealthReturns, ClusterHealthReturnsRef> = Action::new("vela/cluster", "cluster.#Health", ClusterHealthReturnsRef);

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

/// HttpDoParamsRequestAuth is generated.
#[derive(Default)]
pub struct HttpDoParamsRequestAuth {
    /// The name of the Config holding them; its template names the scheme
    pub config: Val<String>,
}

impl IntoValue for HttpDoParamsRequestAuth {
    fn into_value(self) -> Value {
        fields(vec![("config", self.config.into_value())])
    }
}

impl From<HttpDoParamsRequestAuth> for Val<HttpDoParamsRequestAuth> {
    fn from(x: HttpDoParamsRequestAuth) -> Self {
        as_val(x)
    }
}

/// HttpDoParamsRequestAuthRef reads a HttpDoParamsRequestAuth through its fields.
pub struct HttpDoParamsRequestAuthRef(pub Ref<HttpDoParamsRequestAuth>);

impl From<Ref<HttpDoParamsRequestAuth>> for HttpDoParamsRequestAuthRef {
    fn from(r: Ref<HttpDoParamsRequestAuth>) -> Self {
        HttpDoParamsRequestAuthRef(r)
    }
}

impl HttpDoParamsRequestAuthRef {
    pub fn config(&self) -> Ref<String> {
        self.0.child("config")
    }
}

/// HttpDoParamsRequest is generated.
#[derive(Default)]
pub struct HttpDoParamsRequest {
    /// The request body
    pub body: Val<String>,
    /// The header of the request
    pub header: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The trailer of the request
    pub trailer: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The credentials to send, applied by the provider so the secret never enters CUE
    pub auth: Val<HttpDoParamsRequestAuth>,
}

impl IntoValue for HttpDoParamsRequest {
    fn into_value(self) -> Value {
        fields(vec![("body", self.body.into_value()), ("header", self.header.into_value()), ("trailer", self.trailer.into_value()), ("auth", self.auth.into_value())])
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
    pub fn auth(&self) -> HttpDoParamsRequestAuthRef {
        HttpDoParamsRequestAuthRef(self.0.child("auth"))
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

/// KubeGetParams is what KubeGet takes.
#[derive(Default)]
pub struct KubeGetParams {
    /// The hub only: leave it out
    pub cluster: Val<String>,
    /// The resource to get
    pub resource: Val<Value>,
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
    pub fn resource(&self) -> Ref<Value> {
        self.0.child("resource")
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
    pub api_version: Val<String>,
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
    /// The Application's namespace, or left out
    pub namespace: Val<String>,
    /// The labels to match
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
    /// The hub only: leave it out
    pub cluster: Val<String>,
    /// The kind to list
    pub resource: Val<KubeListParamsResource>,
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

/// PrometheusQueryParams is what PrometheusQuery takes.
#[derive(Default)]
pub struct PrometheusQueryParams {
    /// A Config in vela-system whose url property is the Prometheus
    pub config: Val<String>,
    /// The PromQL query
    pub query: Val<String>,
}

impl IntoValue for PrometheusQueryParams {
    fn into_value(self) -> Value {
        fields(vec![("config", self.config.into_value()), ("query", self.query.into_value())])
    }
}

impl From<PrometheusQueryParams> for Val<PrometheusQueryParams> {
    fn from(x: PrometheusQueryParams) -> Self {
        as_val(x)
    }
}

/// PrometheusQueryParamsRef reads a PrometheusQueryParams through its fields.
pub struct PrometheusQueryParamsRef(pub Ref<PrometheusQueryParams>);

impl From<Ref<PrometheusQueryParams>> for PrometheusQueryParamsRef {
    fn from(r: Ref<PrometheusQueryParams>) -> Self {
        PrometheusQueryParamsRef(r)
    }
}

impl PrometheusQueryParamsRef {
    pub fn config(&self) -> Ref<String> {
        self.0.child("config")
    }
    pub fn query(&self) -> Ref<String> {
        self.0.child("query")
    }
}

/// PrometheusQueryReturns is what PrometheusQuery returns.
#[derive(Default)]
pub struct PrometheusQueryReturns {
    /// scalar or vector
    pub result_type: Val<String>,
    /// The first sample's value, as Prometheus writes it; empty with no samples
    pub value: Val<String>,
    /// How many samples the result has
    pub samples: Val<i64>,
}

impl IntoValue for PrometheusQueryReturns {
    fn into_value(self) -> Value {
        fields(vec![("resultType", self.result_type.into_value()), ("value", self.value.into_value()), ("samples", self.samples.into_value())])
    }
}

impl From<PrometheusQueryReturns> for Val<PrometheusQueryReturns> {
    fn from(x: PrometheusQueryReturns) -> Self {
        as_val(x)
    }
}

/// PrometheusQueryReturnsRef reads a PrometheusQueryReturns through its fields.
pub struct PrometheusQueryReturnsRef(pub Ref<PrometheusQueryReturns>);

impl From<Ref<PrometheusQueryReturns>> for PrometheusQueryReturnsRef {
    fn from(r: Ref<PrometheusQueryReturns>) -> Self {
        PrometheusQueryReturnsRef(r)
    }
}

impl PrometheusQueryReturnsRef {
    pub fn result_type(&self) -> Ref<String> {
        self.0.child("resultType")
    }
    pub fn value(&self) -> Ref<String> {
        self.0.child("value")
    }
    pub fn samples(&self) -> Ref<i64> {
        self.0.child("samples")
    }
}

/// The action prometheus.#Query of vela/prometheus.
pub const PROMETHEUS_QUERY: Action<PrometheusQueryParams, PrometheusQueryReturns, PrometheusQueryReturnsRef> = Action::new("vela/prometheus", "prometheus.#Query", PrometheusQueryReturnsRef);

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

/// RegistryChartVersionsParams is what RegistryChartVersions takes.
#[derive(Default)]
pub struct RegistryChartVersionsParams {
    /// Name of a Helm repository registry
    pub registry: Val<String>,
    /// The chart
    pub chart: Val<String>,
}

impl IntoValue for RegistryChartVersionsParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("chart", self.chart.into_value())])
    }
}

impl From<RegistryChartVersionsParams> for Val<RegistryChartVersionsParams> {
    fn from(x: RegistryChartVersionsParams) -> Self {
        as_val(x)
    }
}

/// RegistryChartVersionsParamsRef reads a RegistryChartVersionsParams through its fields.
pub struct RegistryChartVersionsParamsRef(pub Ref<RegistryChartVersionsParams>);

impl From<Ref<RegistryChartVersionsParams>> for RegistryChartVersionsParamsRef {
    fn from(r: Ref<RegistryChartVersionsParams>) -> Self {
        RegistryChartVersionsParamsRef(r)
    }
}

impl RegistryChartVersionsParamsRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn chart(&self) -> Ref<String> {
        self.0.child("chart")
    }
}

/// RegistryChartVersionsReturns is what RegistryChartVersions returns.
#[derive(Default)]
pub struct RegistryChartVersionsReturns {
    pub versions: Val<Vec<Val<String>>>,
}

impl IntoValue for RegistryChartVersionsReturns {
    fn into_value(self) -> Value {
        fields(vec![("versions", self.versions.into_value())])
    }
}

impl From<RegistryChartVersionsReturns> for Val<RegistryChartVersionsReturns> {
    fn from(x: RegistryChartVersionsReturns) -> Self {
        as_val(x)
    }
}

/// RegistryChartVersionsReturnsRef reads a RegistryChartVersionsReturns through its fields.
pub struct RegistryChartVersionsReturnsRef(pub Ref<RegistryChartVersionsReturns>);

impl From<Ref<RegistryChartVersionsReturns>> for RegistryChartVersionsReturnsRef {
    fn from(r: Ref<RegistryChartVersionsReturns>) -> Self {
        RegistryChartVersionsReturnsRef(r)
    }
}

impl RegistryChartVersionsReturnsRef {
    pub fn versions(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("versions")
    }
}

/// The action registry.#ChartVersions of vela/registry.
pub const REGISTRY_CHART_VERSIONS: Action<RegistryChartVersionsParams, RegistryChartVersionsReturns, RegistryChartVersionsReturnsRef> = Action::new("vela/registry", "registry.#ChartVersions", RegistryChartVersionsReturnsRef);

/// RegistryTagsParams is what RegistryTags takes.
#[derive(Default)]
pub struct RegistryTagsParams {
    /// Name of an OCI registry
    pub registry: Val<String>,
    /// The repository within it
    pub repository: Val<String>,
}

impl IntoValue for RegistryTagsParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("repository", self.repository.into_value())])
    }
}

impl From<RegistryTagsParams> for Val<RegistryTagsParams> {
    fn from(x: RegistryTagsParams) -> Self {
        as_val(x)
    }
}

/// RegistryTagsParamsRef reads a RegistryTagsParams through its fields.
pub struct RegistryTagsParamsRef(pub Ref<RegistryTagsParams>);

impl From<Ref<RegistryTagsParams>> for RegistryTagsParamsRef {
    fn from(r: Ref<RegistryTagsParams>) -> Self {
        RegistryTagsParamsRef(r)
    }
}

impl RegistryTagsParamsRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn repository(&self) -> Ref<String> {
        self.0.child("repository")
    }
}

/// RegistryTagsReturns is what RegistryTags returns.
#[derive(Default)]
pub struct RegistryTagsReturns {
    pub tags: Val<Vec<Val<String>>>,
}

impl IntoValue for RegistryTagsReturns {
    fn into_value(self) -> Value {
        fields(vec![("tags", self.tags.into_value())])
    }
}

impl From<RegistryTagsReturns> for Val<RegistryTagsReturns> {
    fn from(x: RegistryTagsReturns) -> Self {
        as_val(x)
    }
}

/// RegistryTagsReturnsRef reads a RegistryTagsReturns through its fields.
pub struct RegistryTagsReturnsRef(pub Ref<RegistryTagsReturns>);

impl From<Ref<RegistryTagsReturns>> for RegistryTagsReturnsRef {
    fn from(r: Ref<RegistryTagsReturns>) -> Self {
        RegistryTagsReturnsRef(r)
    }
}

impl RegistryTagsReturnsRef {
    pub fn tags(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("tags")
    }
}

/// The action registry.#Tags of vela/registry.
pub const REGISTRY_TAGS: Action<RegistryTagsParams, RegistryTagsReturns, RegistryTagsReturnsRef> = Action::new("vela/registry", "registry.#Tags", RegistryTagsReturnsRef);

/// RegistryDigestParams is what RegistryDigest takes.
#[derive(Default)]
pub struct RegistryDigestParams {
    /// Name of an OCI registry
    pub registry: Val<String>,
    /// The repository within it
    pub repository: Val<String>,
    /// The tag
    pub tag: Val<String>,
}

impl IntoValue for RegistryDigestParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("repository", self.repository.into_value()), ("tag", self.tag.into_value())])
    }
}

impl From<RegistryDigestParams> for Val<RegistryDigestParams> {
    fn from(x: RegistryDigestParams) -> Self {
        as_val(x)
    }
}

/// RegistryDigestParamsRef reads a RegistryDigestParams through its fields.
pub struct RegistryDigestParamsRef(pub Ref<RegistryDigestParams>);

impl From<Ref<RegistryDigestParams>> for RegistryDigestParamsRef {
    fn from(r: Ref<RegistryDigestParams>) -> Self {
        RegistryDigestParamsRef(r)
    }
}

impl RegistryDigestParamsRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn repository(&self) -> Ref<String> {
        self.0.child("repository")
    }
    pub fn tag(&self) -> Ref<String> {
        self.0.child("tag")
    }
}

/// RegistryDigestReturns is what RegistryDigest returns.
#[derive(Default)]
pub struct RegistryDigestReturns {
    pub digest: Val<String>,
}

impl IntoValue for RegistryDigestReturns {
    fn into_value(self) -> Value {
        fields(vec![("digest", self.digest.into_value())])
    }
}

impl From<RegistryDigestReturns> for Val<RegistryDigestReturns> {
    fn from(x: RegistryDigestReturns) -> Self {
        as_val(x)
    }
}

/// RegistryDigestReturnsRef reads a RegistryDigestReturns through its fields.
pub struct RegistryDigestReturnsRef(pub Ref<RegistryDigestReturns>);

impl From<Ref<RegistryDigestReturns>> for RegistryDigestReturnsRef {
    fn from(r: Ref<RegistryDigestReturns>) -> Self {
        RegistryDigestReturnsRef(r)
    }
}

impl RegistryDigestReturnsRef {
    pub fn digest(&self) -> Ref<String> {
        self.0.child("digest")
    }
}

/// The action registry.#Digest of vela/registry.
pub const REGISTRY_DIGEST: Action<RegistryDigestParams, RegistryDigestReturns, RegistryDigestReturnsRef> = Action::new("vela/registry", "registry.#Digest", RegistryDigestReturnsRef);

/// RegistryRefsParams is what RegistryRefs takes.
#[derive(Default)]
pub struct RegistryRefsParams {
    /// Name of a git registry
    pub registry: Val<String>,
}

impl IntoValue for RegistryRefsParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value())])
    }
}

impl From<RegistryRefsParams> for Val<RegistryRefsParams> {
    fn from(x: RegistryRefsParams) -> Self {
        as_val(x)
    }
}

/// RegistryRefsParamsRef reads a RegistryRefsParams through its fields.
pub struct RegistryRefsParamsRef(pub Ref<RegistryRefsParams>);

impl From<Ref<RegistryRefsParams>> for RegistryRefsParamsRef {
    fn from(r: Ref<RegistryRefsParams>) -> Self {
        RegistryRefsParamsRef(r)
    }
}

impl RegistryRefsParamsRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
}

/// RegistryRefsReturns is what RegistryRefs returns.
#[derive(Default)]
pub struct RegistryRefsReturns {
    /// The branch the registry's URL names, or else the remote's default
    pub branch: Val<String>,
    pub branches: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub tags: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for RegistryRefsReturns {
    fn into_value(self) -> Value {
        fields(vec![("branch", self.branch.into_value()), ("branches", self.branches.into_value()), ("tags", self.tags.into_value())])
    }
}

impl From<RegistryRefsReturns> for Val<RegistryRefsReturns> {
    fn from(x: RegistryRefsReturns) -> Self {
        as_val(x)
    }
}

/// RegistryRefsReturnsRef reads a RegistryRefsReturns through its fields.
pub struct RegistryRefsReturnsRef(pub Ref<RegistryRefsReturns>);

impl From<Ref<RegistryRefsReturns>> for RegistryRefsReturnsRef {
    fn from(r: Ref<RegistryRefsReturns>) -> Self {
        RegistryRefsReturnsRef(r)
    }
}

impl RegistryRefsReturnsRef {
    pub fn branch(&self) -> Ref<String> {
        self.0.child("branch")
    }
    pub fn branches(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("branches")
    }
    pub fn tags(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("tags")
    }
}

/// The action registry.#Refs of vela/registry.
pub const REGISTRY_REFS: Action<RegistryRefsParams, RegistryRefsReturns, RegistryRefsReturnsRef> = Action::new("vela/registry", "registry.#Refs", RegistryRefsReturnsRef);

/// RegistryCrateVersionsParams is what RegistryCrateVersions takes.
#[derive(Default)]
pub struct RegistryCrateVersionsParams {
    /// Name of the registry
    pub registry: Val<String>,
    /// The crate
    pub crate_: Val<String>,
}

impl IntoValue for RegistryCrateVersionsParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("crate", self.crate_.into_value())])
    }
}

impl From<RegistryCrateVersionsParams> for Val<RegistryCrateVersionsParams> {
    fn from(x: RegistryCrateVersionsParams) -> Self {
        as_val(x)
    }
}

/// RegistryCrateVersionsParamsRef reads a RegistryCrateVersionsParams through its fields.
pub struct RegistryCrateVersionsParamsRef(pub Ref<RegistryCrateVersionsParams>);

impl From<Ref<RegistryCrateVersionsParams>> for RegistryCrateVersionsParamsRef {
    fn from(r: Ref<RegistryCrateVersionsParams>) -> Self {
        RegistryCrateVersionsParamsRef(r)
    }
}

impl RegistryCrateVersionsParamsRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn crate_(&self) -> Ref<String> {
        self.0.child("crate")
    }
}

/// RegistryCrateVersionsReturns is what RegistryCrateVersions returns.
#[derive(Default)]
pub struct RegistryCrateVersionsReturns {
    pub versions: Val<Vec<Val<String>>>,
}

impl IntoValue for RegistryCrateVersionsReturns {
    fn into_value(self) -> Value {
        fields(vec![("versions", self.versions.into_value())])
    }
}

impl From<RegistryCrateVersionsReturns> for Val<RegistryCrateVersionsReturns> {
    fn from(x: RegistryCrateVersionsReturns) -> Self {
        as_val(x)
    }
}

/// RegistryCrateVersionsReturnsRef reads a RegistryCrateVersionsReturns through its fields.
pub struct RegistryCrateVersionsReturnsRef(pub Ref<RegistryCrateVersionsReturns>);

impl From<Ref<RegistryCrateVersionsReturns>> for RegistryCrateVersionsReturnsRef {
    fn from(r: Ref<RegistryCrateVersionsReturns>) -> Self {
        RegistryCrateVersionsReturnsRef(r)
    }
}

impl RegistryCrateVersionsReturnsRef {
    pub fn versions(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("versions")
    }
}

/// The action registry.#CrateVersions of vela/registry.
pub const REGISTRY_CRATE_VERSIONS: Action<RegistryCrateVersionsParams, RegistryCrateVersionsReturns, RegistryCrateVersionsReturnsRef> = Action::new("vela/registry", "registry.#CrateVersions", RegistryCrateVersionsReturnsRef);

/// RegistryAddonVersionsParams is what RegistryAddonVersions takes.
#[derive(Default)]
pub struct RegistryAddonVersionsParams {
    /// Name of the addon registry
    pub registry: Val<String>,
    /// The addon
    pub addon: Val<String>,
}

impl IntoValue for RegistryAddonVersionsParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("addon", self.addon.into_value())])
    }
}

impl From<RegistryAddonVersionsParams> for Val<RegistryAddonVersionsParams> {
    fn from(x: RegistryAddonVersionsParams) -> Self {
        as_val(x)
    }
}

/// RegistryAddonVersionsParamsRef reads a RegistryAddonVersionsParams through its fields.
pub struct RegistryAddonVersionsParamsRef(pub Ref<RegistryAddonVersionsParams>);

impl From<Ref<RegistryAddonVersionsParams>> for RegistryAddonVersionsParamsRef {
    fn from(r: Ref<RegistryAddonVersionsParams>) -> Self {
        RegistryAddonVersionsParamsRef(r)
    }
}

impl RegistryAddonVersionsParamsRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn addon(&self) -> Ref<String> {
        self.0.child("addon")
    }
}

/// RegistryAddonVersionsReturns is what RegistryAddonVersions returns.
#[derive(Default)]
pub struct RegistryAddonVersionsReturns {
    pub versions: Val<Vec<Val<String>>>,
}

impl IntoValue for RegistryAddonVersionsReturns {
    fn into_value(self) -> Value {
        fields(vec![("versions", self.versions.into_value())])
    }
}

impl From<RegistryAddonVersionsReturns> for Val<RegistryAddonVersionsReturns> {
    fn from(x: RegistryAddonVersionsReturns) -> Self {
        as_val(x)
    }
}

/// RegistryAddonVersionsReturnsRef reads a RegistryAddonVersionsReturns through its fields.
pub struct RegistryAddonVersionsReturnsRef(pub Ref<RegistryAddonVersionsReturns>);

impl From<Ref<RegistryAddonVersionsReturns>> for RegistryAddonVersionsReturnsRef {
    fn from(r: Ref<RegistryAddonVersionsReturns>) -> Self {
        RegistryAddonVersionsReturnsRef(r)
    }
}

impl RegistryAddonVersionsReturnsRef {
    pub fn versions(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("versions")
    }
}

/// The action registry.#AddonVersions of vela/registry.
pub const REGISTRY_ADDON_VERSIONS: Action<RegistryAddonVersionsParams, RegistryAddonVersionsReturns, RegistryAddonVersionsReturnsRef> = Action::new("vela/registry", "registry.#AddonVersions", RegistryAddonVersionsReturnsRef);

/// RegistryPathCommitParams is what RegistryPathCommit takes.
#[derive(Default)]
pub struct RegistryPathCommitParams {
    /// Name of a git registry
    pub registry: Val<String>,
    /// The branch
    pub r#ref: Val<String>,
    /// A file or directory in the repository, such as deploy/prod
    pub path: Val<String>,
}

impl IntoValue for RegistryPathCommitParams {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("ref", self.r#ref.into_value()), ("path", self.path.into_value())])
    }
}

impl From<RegistryPathCommitParams> for Val<RegistryPathCommitParams> {
    fn from(x: RegistryPathCommitParams) -> Self {
        as_val(x)
    }
}

/// RegistryPathCommitParamsRef reads a RegistryPathCommitParams through its fields.
pub struct RegistryPathCommitParamsRef(pub Ref<RegistryPathCommitParams>);

impl From<Ref<RegistryPathCommitParams>> for RegistryPathCommitParamsRef {
    fn from(r: Ref<RegistryPathCommitParams>) -> Self {
        RegistryPathCommitParamsRef(r)
    }
}

impl RegistryPathCommitParamsRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn r#ref(&self) -> Ref<String> {
        self.0.child("ref")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
}

/// RegistryPathCommitReturns is what RegistryPathCommit returns.
#[derive(Default)]
pub struct RegistryPathCommitReturns {
    /// The newest commit that changed the path; empty if none within the commits read
    pub commit: Val<String>,
    /// The path's git object at the branch's tip
    pub tree: Val<String>,
}

impl IntoValue for RegistryPathCommitReturns {
    fn into_value(self) -> Value {
        fields(vec![("commit", self.commit.into_value()), ("tree", self.tree.into_value())])
    }
}

impl From<RegistryPathCommitReturns> for Val<RegistryPathCommitReturns> {
    fn from(x: RegistryPathCommitReturns) -> Self {
        as_val(x)
    }
}

/// RegistryPathCommitReturnsRef reads a RegistryPathCommitReturns through its fields.
pub struct RegistryPathCommitReturnsRef(pub Ref<RegistryPathCommitReturns>);

impl From<Ref<RegistryPathCommitReturns>> for RegistryPathCommitReturnsRef {
    fn from(r: Ref<RegistryPathCommitReturns>) -> Self {
        RegistryPathCommitReturnsRef(r)
    }
}

impl RegistryPathCommitReturnsRef {
    pub fn commit(&self) -> Ref<String> {
        self.0.child("commit")
    }
    pub fn tree(&self) -> Ref<String> {
        self.0.child("tree")
    }
}

/// The action registry.#PathCommit of vela/registry.
pub const REGISTRY_PATH_COMMIT: Action<RegistryPathCommitParams, RegistryPathCommitReturns, RegistryPathCommitReturnsRef> = Action::new("vela/registry", "registry.#PathCommit", RegistryPathCommitReturnsRef);

/// SemverHighestParams is what SemverHighest takes.
#[derive(Default)]
pub struct SemverHighestParams {
    /// The versions to choose from, such as a registry's tags
    pub versions: Val<Vec<Val<String>>>,
    /// A semver range, such as ^1.2 or >=1.0 <2.0; unset takes any release, not a prerelease
    pub range: Val<String>,
}

impl IntoValue for SemverHighestParams {
    fn into_value(self) -> Value {
        fields(vec![("versions", self.versions.into_value()), ("range", self.range.into_value())])
    }
}

impl From<SemverHighestParams> for Val<SemverHighestParams> {
    fn from(x: SemverHighestParams) -> Self {
        as_val(x)
    }
}

/// SemverHighestParamsRef reads a SemverHighestParams through its fields.
pub struct SemverHighestParamsRef(pub Ref<SemverHighestParams>);

impl From<Ref<SemverHighestParams>> for SemverHighestParamsRef {
    fn from(r: Ref<SemverHighestParams>) -> Self {
        SemverHighestParamsRef(r)
    }
}

impl SemverHighestParamsRef {
    pub fn versions(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("versions")
    }
    pub fn range(&self) -> Ref<String> {
        self.0.child("range")
    }
}

/// SemverHighestReturns is what SemverHighest returns.
#[derive(Default)]
pub struct SemverHighestReturns {
    /// The version chosen, as written in versions
    pub version: Val<String>,
}

impl IntoValue for SemverHighestReturns {
    fn into_value(self) -> Value {
        fields(vec![("version", self.version.into_value())])
    }
}

impl From<SemverHighestReturns> for Val<SemverHighestReturns> {
    fn from(x: SemverHighestReturns) -> Self {
        as_val(x)
    }
}

/// SemverHighestReturnsRef reads a SemverHighestReturns through its fields.
pub struct SemverHighestReturnsRef(pub Ref<SemverHighestReturns>);

impl From<Ref<SemverHighestReturns>> for SemverHighestReturnsRef {
    fn from(r: Ref<SemverHighestReturns>) -> Self {
        SemverHighestReturnsRef(r)
    }
}

impl SemverHighestReturnsRef {
    pub fn version(&self) -> Ref<String> {
        self.0.child("version")
    }
}

/// The action semver.#Highest of vela/semver.
pub const SEMVER_HIGHEST: Action<SemverHighestParams, SemverHighestReturns, SemverHighestReturnsRef> = Action::new("vela/semver", "semver.#Highest", SemverHighestReturnsRef);

/// SemverSatisfiesParams is what SemverSatisfies takes.
#[derive(Default)]
pub struct SemverSatisfiesParams {
    pub version: Val<String>,
    pub range: Val<String>,
}

impl IntoValue for SemverSatisfiesParams {
    fn into_value(self) -> Value {
        fields(vec![("version", self.version.into_value()), ("range", self.range.into_value())])
    }
}

impl From<SemverSatisfiesParams> for Val<SemverSatisfiesParams> {
    fn from(x: SemverSatisfiesParams) -> Self {
        as_val(x)
    }
}

/// SemverSatisfiesParamsRef reads a SemverSatisfiesParams through its fields.
pub struct SemverSatisfiesParamsRef(pub Ref<SemverSatisfiesParams>);

impl From<Ref<SemverSatisfiesParams>> for SemverSatisfiesParamsRef {
    fn from(r: Ref<SemverSatisfiesParams>) -> Self {
        SemverSatisfiesParamsRef(r)
    }
}

impl SemverSatisfiesParamsRef {
    pub fn version(&self) -> Ref<String> {
        self.0.child("version")
    }
    pub fn range(&self) -> Ref<String> {
        self.0.child("range")
    }
}

/// SemverSatisfiesReturns is what SemverSatisfies returns.
#[derive(Default)]
pub struct SemverSatisfiesReturns {
    pub ok: Val<bool>,
}

impl IntoValue for SemverSatisfiesReturns {
    fn into_value(self) -> Value {
        fields(vec![("ok", self.ok.into_value())])
    }
}

impl From<SemverSatisfiesReturns> for Val<SemverSatisfiesReturns> {
    fn from(x: SemverSatisfiesReturns) -> Self {
        as_val(x)
    }
}

/// SemverSatisfiesReturnsRef reads a SemverSatisfiesReturns through its fields.
pub struct SemverSatisfiesReturnsRef(pub Ref<SemverSatisfiesReturns>);

impl From<Ref<SemverSatisfiesReturns>> for SemverSatisfiesReturnsRef {
    fn from(r: Ref<SemverSatisfiesReturns>) -> Self {
        SemverSatisfiesReturnsRef(r)
    }
}

impl SemverSatisfiesReturnsRef {
    pub fn ok(&self) -> Ref<bool> {
        self.0.child("ok")
    }
}

/// The action semver.#Satisfies of vela/semver.
pub const SEMVER_SATISFIES: Action<SemverSatisfiesParams, SemverSatisfiesReturns, SemverSatisfiesReturnsRef> = Action::new("vela/semver", "semver.#Satisfies", SemverSatisfiesReturnsRef);

/// UtilTruncateParams is what UtilTruncate takes.
#[derive(Default)]
pub struct UtilTruncateParams {
    /// The raw desired value
    pub value: Val<String>,
    /// The hard length cap (counted in runes), applied to the whole result
    pub max_length: Val<i64>,
    /// Delimiter joining the prefix, truncated base, and hash suffix
    pub delimiter: Val<String>,
    /// Number of hex chars in the uniqueness suffix, at most 64 (the width of a sha256 digest)
    pub hash_length: Val<i64>,
    /// Prefix always preserved verbatim and counted against maxLength
    pub prefix: Val<String>,
    /// Trim the base back to the last delimiter so it never ends in a partial segment
    pub preserve_segments: Val<bool>,
}

impl IntoValue for UtilTruncateParams {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value()), ("maxLength", self.max_length.into_value()), ("delimiter", self.delimiter.into_value()), ("hashLength", self.hash_length.into_value()), ("prefix", self.prefix.into_value()), ("preserveSegments", self.preserve_segments.into_value())])
    }
}

impl From<UtilTruncateParams> for Val<UtilTruncateParams> {
    fn from(x: UtilTruncateParams) -> Self {
        as_val(x)
    }
}

/// UtilTruncateParamsRef reads a UtilTruncateParams through its fields.
pub struct UtilTruncateParamsRef(pub Ref<UtilTruncateParams>);

impl From<Ref<UtilTruncateParams>> for UtilTruncateParamsRef {
    fn from(r: Ref<UtilTruncateParams>) -> Self {
        UtilTruncateParamsRef(r)
    }
}

impl UtilTruncateParamsRef {
    pub fn value(&self) -> Ref<String> {
        self.0.child("value")
    }
    pub fn max_length(&self) -> Ref<i64> {
        self.0.child("maxLength")
    }
    pub fn delimiter(&self) -> Ref<String> {
        self.0.child("delimiter")
    }
    pub fn hash_length(&self) -> Ref<i64> {
        self.0.child("hashLength")
    }
    pub fn prefix(&self) -> Ref<String> {
        self.0.child("prefix")
    }
    pub fn preserve_segments(&self) -> Ref<bool> {
        self.0.child("preserveSegments")
    }
}

/// UtilTruncateReturns is what UtilTruncate returns.
#[derive(Default)]
pub struct UtilTruncateReturns {
    /// The value, guaranteed <= maxLength runes
    pub value: Val<String>,
}

impl IntoValue for UtilTruncateReturns {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value())])
    }
}

impl From<UtilTruncateReturns> for Val<UtilTruncateReturns> {
    fn from(x: UtilTruncateReturns) -> Self {
        as_val(x)
    }
}

/// UtilTruncateReturnsRef reads a UtilTruncateReturns through its fields.
pub struct UtilTruncateReturnsRef(pub Ref<UtilTruncateReturns>);

impl From<Ref<UtilTruncateReturns>> for UtilTruncateReturnsRef {
    fn from(r: Ref<UtilTruncateReturns>) -> Self {
        UtilTruncateReturnsRef(r)
    }
}

impl UtilTruncateReturnsRef {
    pub fn value(&self) -> Ref<String> {
        self.0.child("value")
    }
}

/// The action util.#Truncate of vela/util.
pub const UTIL_TRUNCATE: Action<UtilTruncateParams, UtilTruncateReturns, UtilTruncateReturnsRef> = Action::new("vela/util", "util.#Truncate", UtilTruncateReturnsRef);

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

/// The definition kube.#reference of vela/kube.
pub const KUBEREFERENCE: PackageSchema = PackageSchema::new("vela/kube", "kube.#reference");

/// The definition velaconfig.#ObjectRef of vela/velaconfig.
pub const VELACONFIG_OBJECT_REF: PackageSchema = PackageSchema::new("vela/velaconfig", "velaconfig.#ObjectRef");
