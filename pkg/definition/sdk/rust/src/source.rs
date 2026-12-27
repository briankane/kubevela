//! Code generated from the provider packages; DO NOT EDIT.
#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]

use crate::{IntoValue, IntOrString, Ref, Val, Value, Action, PackageSchema, as_val, fields};

/// ApplicationGetParams is what ApplicationGet takes.
#[derive(Default)]
pub struct ApplicationGetParams {
    /// Name of the Application
    pub name: Val<String>,
    /// Namespace it lives in. Defaults to the namespace of the Application this is called for
    pub namespace: Val<String>,
}

impl IntoValue for ApplicationGetParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<ApplicationGetParams> for Val<ApplicationGetParams> {
    fn from(x: ApplicationGetParams) -> Self {
        as_val(x)
    }
}

/// ApplicationGetParamsRef reads a ApplicationGetParams through its fields.
pub struct ApplicationGetParamsRef(pub Ref<ApplicationGetParams>);

impl From<Ref<ApplicationGetParams>> for ApplicationGetParamsRef {
    fn from(r: Ref<ApplicationGetParams>) -> Self {
        ApplicationGetParamsRef(r)
    }
}

impl ApplicationGetParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// ApplicationGetReturnsComponents is generated.
#[derive(Default)]
pub struct ApplicationGetReturnsComponents {
    pub name: Val<String>,
    pub r#type: Val<String>,
}

impl IntoValue for ApplicationGetReturnsComponents {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("type", self.r#type.into_value())])
    }
}

impl From<ApplicationGetReturnsComponents> for Val<ApplicationGetReturnsComponents> {
    fn from(x: ApplicationGetReturnsComponents) -> Self {
        as_val(x)
    }
}

/// ApplicationGetReturnsComponentsRef reads a ApplicationGetReturnsComponents through its fields.
pub struct ApplicationGetReturnsComponentsRef(pub Ref<ApplicationGetReturnsComponents>);

impl From<Ref<ApplicationGetReturnsComponents>> for ApplicationGetReturnsComponentsRef {
    fn from(r: Ref<ApplicationGetReturnsComponents>) -> Self {
        ApplicationGetReturnsComponentsRef(r)
    }
}

impl ApplicationGetReturnsComponentsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
}

/// ApplicationGetReturnsServicesTraits is generated.
#[derive(Default)]
pub struct ApplicationGetReturnsServicesTraits {
    pub r#type: Val<String>,
    pub healthy: Val<bool>,
    /// The trait is waiting to be applied, so healthy says nothing yet
    pub pending: Val<bool>,
    pub message: Val<String>,
}

impl IntoValue for ApplicationGetReturnsServicesTraits {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("healthy", self.healthy.into_value()), ("pending", self.pending.into_value()), ("message", self.message.into_value())])
    }
}

impl From<ApplicationGetReturnsServicesTraits> for Val<ApplicationGetReturnsServicesTraits> {
    fn from(x: ApplicationGetReturnsServicesTraits) -> Self {
        as_val(x)
    }
}

/// ApplicationGetReturnsServicesTraitsRef reads a ApplicationGetReturnsServicesTraits through its fields.
pub struct ApplicationGetReturnsServicesTraitsRef(pub Ref<ApplicationGetReturnsServicesTraits>);

impl From<Ref<ApplicationGetReturnsServicesTraits>> for ApplicationGetReturnsServicesTraitsRef {
    fn from(r: Ref<ApplicationGetReturnsServicesTraits>) -> Self {
        ApplicationGetReturnsServicesTraitsRef(r)
    }
}

impl ApplicationGetReturnsServicesTraitsRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn healthy(&self) -> Ref<bool> {
        self.0.child("healthy")
    }
    pub fn pending(&self) -> Ref<bool> {
        self.0.child("pending")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// ApplicationGetReturnsServices is generated.
#[derive(Default)]
pub struct ApplicationGetReturnsServices {
    pub name: Val<String>,
    pub cluster: Val<String>,
    pub namespace: Val<String>,
    pub healthy: Val<bool>,
    pub message: Val<String>,
    pub traits: Val<Vec<Val<ApplicationGetReturnsServicesTraits>>>,
}

impl IntoValue for ApplicationGetReturnsServices {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("cluster", self.cluster.into_value()), ("namespace", self.namespace.into_value()), ("healthy", self.healthy.into_value()), ("message", self.message.into_value()), ("traits", self.traits.into_value())])
    }
}

impl From<ApplicationGetReturnsServices> for Val<ApplicationGetReturnsServices> {
    fn from(x: ApplicationGetReturnsServices) -> Self {
        as_val(x)
    }
}

/// ApplicationGetReturnsServicesRef reads a ApplicationGetReturnsServices through its fields.
pub struct ApplicationGetReturnsServicesRef(pub Ref<ApplicationGetReturnsServices>);

impl From<Ref<ApplicationGetReturnsServices>> for ApplicationGetReturnsServicesRef {
    fn from(r: Ref<ApplicationGetReturnsServices>) -> Self {
        ApplicationGetReturnsServicesRef(r)
    }
}

impl ApplicationGetReturnsServicesRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn healthy(&self) -> Ref<bool> {
        self.0.child("healthy")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
    pub fn traits(&self) -> Ref<Vec<Val<ApplicationGetReturnsServicesTraits>>> {
        self.0.child("traits")
    }
}

/// ApplicationGetReturnsWorkflowSteps is generated.
#[derive(Default)]
pub struct ApplicationGetReturnsWorkflowSteps {
    pub sub_steps: Val<Vec<Val<Value>>>,
}

impl IntoValue for ApplicationGetReturnsWorkflowSteps {
    fn into_value(self) -> Value {
        fields(vec![("subSteps", self.sub_steps.into_value())])
    }
}

impl From<ApplicationGetReturnsWorkflowSteps> for Val<ApplicationGetReturnsWorkflowSteps> {
    fn from(x: ApplicationGetReturnsWorkflowSteps) -> Self {
        as_val(x)
    }
}

/// ApplicationGetReturnsWorkflowStepsRef reads a ApplicationGetReturnsWorkflowSteps through its fields.
pub struct ApplicationGetReturnsWorkflowStepsRef(pub Ref<ApplicationGetReturnsWorkflowSteps>);

impl From<Ref<ApplicationGetReturnsWorkflowSteps>> for ApplicationGetReturnsWorkflowStepsRef {
    fn from(r: Ref<ApplicationGetReturnsWorkflowSteps>) -> Self {
        ApplicationGetReturnsWorkflowStepsRef(r)
    }
}

impl ApplicationGetReturnsWorkflowStepsRef {
    pub fn sub_steps(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("subSteps")
    }
}

/// ApplicationGetReturnsWorkflow is generated.
#[derive(Default)]
pub struct ApplicationGetReturnsWorkflow {
    pub mode: Val<String>,
    pub phase: Val<String>,
    pub suspended: Val<bool>,
    pub terminated: Val<bool>,
    pub finished: Val<bool>,
    pub message: Val<String>,
    pub steps: Val<Vec<Val<ApplicationGetReturnsWorkflowSteps>>>,
}

impl IntoValue for ApplicationGetReturnsWorkflow {
    fn into_value(self) -> Value {
        fields(vec![("mode", self.mode.into_value()), ("phase", self.phase.into_value()), ("suspended", self.suspended.into_value()), ("terminated", self.terminated.into_value()), ("finished", self.finished.into_value()), ("message", self.message.into_value()), ("steps", self.steps.into_value())])
    }
}

impl From<ApplicationGetReturnsWorkflow> for Val<ApplicationGetReturnsWorkflow> {
    fn from(x: ApplicationGetReturnsWorkflow) -> Self {
        as_val(x)
    }
}

/// ApplicationGetReturnsWorkflowRef reads a ApplicationGetReturnsWorkflow through its fields.
pub struct ApplicationGetReturnsWorkflowRef(pub Ref<ApplicationGetReturnsWorkflow>);

impl From<Ref<ApplicationGetReturnsWorkflow>> for ApplicationGetReturnsWorkflowRef {
    fn from(r: Ref<ApplicationGetReturnsWorkflow>) -> Self {
        ApplicationGetReturnsWorkflowRef(r)
    }
}

impl ApplicationGetReturnsWorkflowRef {
    pub fn mode(&self) -> Ref<String> {
        self.0.child("mode")
    }
    pub fn phase(&self) -> Ref<String> {
        self.0.child("phase")
    }
    pub fn suspended(&self) -> Ref<bool> {
        self.0.child("suspended")
    }
    pub fn terminated(&self) -> Ref<bool> {
        self.0.child("terminated")
    }
    pub fn finished(&self) -> Ref<bool> {
        self.0.child("finished")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
    pub fn steps(&self) -> Ref<Vec<Val<ApplicationGetReturnsWorkflowSteps>>> {
        self.0.child("steps")
    }
}

/// ApplicationGetReturns is what ApplicationGet returns.
#[derive(Default)]
pub struct ApplicationGetReturns {
    /// Whether the Application exists. Every other field is empty when it does not
    pub found: Val<bool>,
    /// The components of its spec, in order
    pub components: Val<Vec<Val<ApplicationGetReturnsComponents>>>,
    /// The health of each component in each place it is deployed
    pub services: Val<Vec<Val<ApplicationGetReturnsServices>>>,
    /// The workflow of the last run. Absent before the first
    pub workflow: Val<ApplicationGetReturnsWorkflow>,
}

impl IntoValue for ApplicationGetReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("components", self.components.into_value()), ("services", self.services.into_value()), ("workflow", self.workflow.into_value())])
    }
}

impl From<ApplicationGetReturns> for Val<ApplicationGetReturns> {
    fn from(x: ApplicationGetReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationGetReturnsRef reads a ApplicationGetReturns through its fields.
pub struct ApplicationGetReturnsRef(pub Ref<ApplicationGetReturns>);

impl From<Ref<ApplicationGetReturns>> for ApplicationGetReturnsRef {
    fn from(r: Ref<ApplicationGetReturns>) -> Self {
        ApplicationGetReturnsRef(r)
    }
}

impl ApplicationGetReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn components(&self) -> Ref<Vec<Val<ApplicationGetReturnsComponents>>> {
        self.0.child("components")
    }
    pub fn services(&self) -> Ref<Vec<Val<ApplicationGetReturnsServices>>> {
        self.0.child("services")
    }
    pub fn workflow(&self) -> ApplicationGetReturnsWorkflowRef {
        ApplicationGetReturnsWorkflowRef(self.0.child("workflow"))
    }
}

/// The action application.#Get of vela/application.
pub const APPLICATION_GET: Action<ApplicationGetParams, ApplicationGetReturns, ApplicationGetReturnsRef> = Action::new("vela/application", "application.#Get", ApplicationGetReturnsRef);

/// ApplicationListParams is what ApplicationList takes.
#[derive(Default)]
pub struct ApplicationListParams {
    /// Namespace to list. Defaults to the namespace of the Application this is called for
    pub namespace: Val<String>,
    /// Labels an Application must carry
    pub labels: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for ApplicationListParams {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("labels", self.labels.into_value())])
    }
}

impl From<ApplicationListParams> for Val<ApplicationListParams> {
    fn from(x: ApplicationListParams) -> Self {
        as_val(x)
    }
}

/// ApplicationListParamsRef reads a ApplicationListParams through its fields.
pub struct ApplicationListParamsRef(pub Ref<ApplicationListParams>);

impl From<Ref<ApplicationListParams>> for ApplicationListParamsRef {
    fn from(r: Ref<ApplicationListParams>) -> Self {
        ApplicationListParamsRef(r)
    }
}

impl ApplicationListParamsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("labels")
    }
}

/// ApplicationListReturns is what ApplicationList returns.
#[derive(Default)]
pub struct ApplicationListReturns {
    pub applications: Val<Vec<Val<Value>>>,
}

impl IntoValue for ApplicationListReturns {
    fn into_value(self) -> Value {
        fields(vec![("applications", self.applications.into_value())])
    }
}

impl From<ApplicationListReturns> for Val<ApplicationListReturns> {
    fn from(x: ApplicationListReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationListReturnsRef reads a ApplicationListReturns through its fields.
pub struct ApplicationListReturnsRef(pub Ref<ApplicationListReturns>);

impl From<Ref<ApplicationListReturns>> for ApplicationListReturnsRef {
    fn from(r: Ref<ApplicationListReturns>) -> Self {
        ApplicationListReturnsRef(r)
    }
}

impl ApplicationListReturnsRef {
    pub fn applications(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("applications")
    }
}

/// The action application.#List of vela/application.
pub const APPLICATION_LIST: Action<ApplicationListParams, ApplicationListReturns, ApplicationListReturnsRef> = Action::new("vela/application", "application.#List", ApplicationListReturnsRef);

/// ApplicationRevisionsParams is what ApplicationRevisions takes.
#[derive(Default)]
pub struct ApplicationRevisionsParams {
    /// Name of the Application
    pub name: Val<String>,
    /// Namespace it lives in. Defaults to the namespace of the Application this is called for
    pub namespace: Val<String>,
}

impl IntoValue for ApplicationRevisionsParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<ApplicationRevisionsParams> for Val<ApplicationRevisionsParams> {
    fn from(x: ApplicationRevisionsParams) -> Self {
        as_val(x)
    }
}

/// ApplicationRevisionsParamsRef reads a ApplicationRevisionsParams through its fields.
pub struct ApplicationRevisionsParamsRef(pub Ref<ApplicationRevisionsParams>);

impl From<Ref<ApplicationRevisionsParams>> for ApplicationRevisionsParamsRef {
    fn from(r: Ref<ApplicationRevisionsParams>) -> Self {
        ApplicationRevisionsParamsRef(r)
    }
}

impl ApplicationRevisionsParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// ApplicationRevisionsReturnsRevisions is generated.
#[derive(Default)]
pub struct ApplicationRevisionsReturnsRevisions {
    /// Name of the ApplicationRevision
    pub name: Val<String>,
    /// The number it ends in
    pub revision: Val<i64>,
    /// The publishVersion it was made with, empty when none was set
    pub publish_version: Val<String>,
    /// Whether its workflow finished successfully
    pub succeeded: Val<bool>,
    /// When it was made, RFC 3339 in UTC
    pub created_at: Val<String>,
}

impl IntoValue for ApplicationRevisionsReturnsRevisions {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("revision", self.revision.into_value()), ("publishVersion", self.publish_version.into_value()), ("succeeded", self.succeeded.into_value()), ("createdAt", self.created_at.into_value())])
    }
}

impl From<ApplicationRevisionsReturnsRevisions> for Val<ApplicationRevisionsReturnsRevisions> {
    fn from(x: ApplicationRevisionsReturnsRevisions) -> Self {
        as_val(x)
    }
}

/// ApplicationRevisionsReturnsRevisionsRef reads a ApplicationRevisionsReturnsRevisions through its fields.
pub struct ApplicationRevisionsReturnsRevisionsRef(pub Ref<ApplicationRevisionsReturnsRevisions>);

impl From<Ref<ApplicationRevisionsReturnsRevisions>> for ApplicationRevisionsReturnsRevisionsRef {
    fn from(r: Ref<ApplicationRevisionsReturnsRevisions>) -> Self {
        ApplicationRevisionsReturnsRevisionsRef(r)
    }
}

impl ApplicationRevisionsReturnsRevisionsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn revision(&self) -> Ref<i64> {
        self.0.child("revision")
    }
    pub fn publish_version(&self) -> Ref<String> {
        self.0.child("publishVersion")
    }
    pub fn succeeded(&self) -> Ref<bool> {
        self.0.child("succeeded")
    }
    pub fn created_at(&self) -> Ref<String> {
        self.0.child("createdAt")
    }
}

/// ApplicationRevisionsReturns is what ApplicationRevisions returns.
#[derive(Default)]
pub struct ApplicationRevisionsReturns {
    pub revisions: Val<Vec<Val<ApplicationRevisionsReturnsRevisions>>>,
}

impl IntoValue for ApplicationRevisionsReturns {
    fn into_value(self) -> Value {
        fields(vec![("revisions", self.revisions.into_value())])
    }
}

impl From<ApplicationRevisionsReturns> for Val<ApplicationRevisionsReturns> {
    fn from(x: ApplicationRevisionsReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationRevisionsReturnsRef reads a ApplicationRevisionsReturns through its fields.
pub struct ApplicationRevisionsReturnsRef(pub Ref<ApplicationRevisionsReturns>);

impl From<Ref<ApplicationRevisionsReturns>> for ApplicationRevisionsReturnsRef {
    fn from(r: Ref<ApplicationRevisionsReturns>) -> Self {
        ApplicationRevisionsReturnsRef(r)
    }
}

impl ApplicationRevisionsReturnsRef {
    pub fn revisions(&self) -> Ref<Vec<Val<ApplicationRevisionsReturnsRevisions>>> {
        self.0.child("revisions")
    }
}

/// The action application.#Revisions of vela/application.
pub const APPLICATION_REVISIONS: Action<ApplicationRevisionsParams, ApplicationRevisionsReturns, ApplicationRevisionsReturnsRef> = Action::new("vela/application", "application.#Revisions", ApplicationRevisionsReturnsRef);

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

/// ClusterGetParams is what ClusterGet takes.
#[derive(Default)]
pub struct ClusterGetParams {
    /// Name of the cluster. The one KubeVela runs on is "local"
    pub name: Val<String>,
}

impl IntoValue for ClusterGetParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value())])
    }
}

impl From<ClusterGetParams> for Val<ClusterGetParams> {
    fn from(x: ClusterGetParams) -> Self {
        as_val(x)
    }
}

/// ClusterGetParamsRef reads a ClusterGetParams through its fields.
pub struct ClusterGetParamsRef(pub Ref<ClusterGetParams>);

impl From<Ref<ClusterGetParams>> for ClusterGetParamsRef {
    fn from(r: Ref<ClusterGetParams>) -> Self {
        ClusterGetParamsRef(r)
    }
}

impl ClusterGetParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// ClusterGetReturns is what ClusterGet returns.
#[derive(Default)]
pub struct ClusterGetReturns {
    /// Whether the cluster is joined. Every other field is empty when it is not
    pub found: Val<bool>,
}

impl IntoValue for ClusterGetReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value())])
    }
}

impl From<ClusterGetReturns> for Val<ClusterGetReturns> {
    fn from(x: ClusterGetReturns) -> Self {
        as_val(x)
    }
}

/// ClusterGetReturnsRef reads a ClusterGetReturns through its fields.
pub struct ClusterGetReturnsRef(pub Ref<ClusterGetReturns>);

impl From<Ref<ClusterGetReturns>> for ClusterGetReturnsRef {
    fn from(r: Ref<ClusterGetReturns>) -> Self {
        ClusterGetReturnsRef(r)
    }
}

impl ClusterGetReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action cluster.#Get of vela/cluster.
pub const CLUSTER_GET: Action<ClusterGetParams, ClusterGetReturns, ClusterGetReturnsRef> = Action::new("vela/cluster", "cluster.#Get", ClusterGetReturnsRef);

/// ClusterListParams is what ClusterList takes.
#[derive(Default)]
pub struct ClusterListParams {
    /// Labels a cluster must carry. "local" carries none, so any label leaves it out
    pub labels: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for ClusterListParams {
    fn into_value(self) -> Value {
        fields(vec![("labels", self.labels.into_value())])
    }
}

impl From<ClusterListParams> for Val<ClusterListParams> {
    fn from(x: ClusterListParams) -> Self {
        as_val(x)
    }
}

/// ClusterListParamsRef reads a ClusterListParams through its fields.
pub struct ClusterListParamsRef(pub Ref<ClusterListParams>);

impl From<Ref<ClusterListParams>> for ClusterListParamsRef {
    fn from(r: Ref<ClusterListParams>) -> Self {
        ClusterListParamsRef(r)
    }
}

impl ClusterListParamsRef {
    pub fn labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("labels")
    }
}

/// ClusterListReturns is what ClusterList returns.
#[derive(Default)]
pub struct ClusterListReturns {
    pub clusters: Val<Vec<Val<Value>>>,
}

impl IntoValue for ClusterListReturns {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value())])
    }
}

impl From<ClusterListReturns> for Val<ClusterListReturns> {
    fn from(x: ClusterListReturns) -> Self {
        as_val(x)
    }
}

/// ClusterListReturnsRef reads a ClusterListReturns through its fields.
pub struct ClusterListReturnsRef(pub Ref<ClusterListReturns>);

impl From<Ref<ClusterListReturns>> for ClusterListReturnsRef {
    fn from(r: Ref<ClusterListReturns>) -> Self {
        ClusterListReturnsRef(r)
    }
}

impl ClusterListReturnsRef {
    pub fn clusters(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("clusters")
    }
}

/// The action cluster.#List of vela/cluster.
pub const CLUSTER_LIST: Action<ClusterListParams, ClusterListReturns, ClusterListReturnsRef> = Action::new("vela/cluster", "cluster.#List", ClusterListReturnsRef);

/// ConfigGetParams is what ConfigGet takes.
#[derive(Default)]
pub struct ConfigGetParams {
    /// Name of the Config
    pub name: Val<String>,
    /// Namespace it lives in. Defaults to the namespace of the Application this is called for
    pub namespace: Val<String>,
}

impl IntoValue for ConfigGetParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<ConfigGetParams> for Val<ConfigGetParams> {
    fn from(x: ConfigGetParams) -> Self {
        as_val(x)
    }
}

/// ConfigGetParamsRef reads a ConfigGetParams through its fields.
pub struct ConfigGetParamsRef(pub Ref<ConfigGetParams>);

impl From<Ref<ConfigGetParams>> for ConfigGetParamsRef {
    fn from(r: Ref<ConfigGetParams>) -> Self {
        ConfigGetParamsRef(r)
    }
}

impl ConfigGetParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// ConfigGetReturns is what ConfigGet returns.
#[derive(Default)]
pub struct ConfigGetReturns {
    /// Whether the Config exists. Every other field is empty when it does not
    pub found: Val<bool>,
    /// Why the controller could not render it, when the phase is Error
    pub message: Val<String>,
    /// Reference to the Secret that holds it. Absent until the phase is Available
    pub output: Val<Value>,
    /// References to the other objects its template rendered, by the names the template gave them
    pub outputs: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for ConfigGetReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("message", self.message.into_value()), ("output", self.output.into_value()), ("outputs", self.outputs.into_value())])
    }
}

impl From<ConfigGetReturns> for Val<ConfigGetReturns> {
    fn from(x: ConfigGetReturns) -> Self {
        as_val(x)
    }
}

/// ConfigGetReturnsRef reads a ConfigGetReturns through its fields.
pub struct ConfigGetReturnsRef(pub Ref<ConfigGetReturns>);

impl From<Ref<ConfigGetReturns>> for ConfigGetReturnsRef {
    fn from(r: Ref<ConfigGetReturns>) -> Self {
        ConfigGetReturnsRef(r)
    }
}

impl ConfigGetReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
    pub fn output(&self) -> Ref<Value> {
        self.0.child("output")
    }
    pub fn outputs(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("outputs")
    }
}

/// The action config.#Get of vela/config.
pub const CONFIG_GET: Action<ConfigGetParams, ConfigGetReturns, ConfigGetReturnsRef> = Action::new("vela/config", "config.#Get", ConfigGetReturnsRef);

/// ConfigListParams is what ConfigList takes.
#[derive(Default)]
pub struct ConfigListParams {
    /// Namespace to list. Defaults to the namespace of the Application this is called for
    pub namespace: Val<String>,
    /// Only the Configs of this template, as name or namespace/name. The namespace defaults to vela-system
    pub template: Val<String>,
}

impl IntoValue for ConfigListParams {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("template", self.template.into_value())])
    }
}

impl From<ConfigListParams> for Val<ConfigListParams> {
    fn from(x: ConfigListParams) -> Self {
        as_val(x)
    }
}

/// ConfigListParamsRef reads a ConfigListParams through its fields.
pub struct ConfigListParamsRef(pub Ref<ConfigListParams>);

impl From<Ref<ConfigListParams>> for ConfigListParamsRef {
    fn from(r: Ref<ConfigListParams>) -> Self {
        ConfigListParamsRef(r)
    }
}

impl ConfigListParamsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn template(&self) -> Ref<String> {
        self.0.child("template")
    }
}

/// ConfigListReturnsConfigs is generated.
#[derive(Default)]
pub struct ConfigListReturnsConfigs {
    /// The Config is sensitive, so its properties are left out
    pub sensitive: Val<bool>,
}

impl IntoValue for ConfigListReturnsConfigs {
    fn into_value(self) -> Value {
        fields(vec![("sensitive", self.sensitive.into_value())])
    }
}

impl From<ConfigListReturnsConfigs> for Val<ConfigListReturnsConfigs> {
    fn from(x: ConfigListReturnsConfigs) -> Self {
        as_val(x)
    }
}

/// ConfigListReturnsConfigsRef reads a ConfigListReturnsConfigs through its fields.
pub struct ConfigListReturnsConfigsRef(pub Ref<ConfigListReturnsConfigs>);

impl From<Ref<ConfigListReturnsConfigs>> for ConfigListReturnsConfigsRef {
    fn from(r: Ref<ConfigListReturnsConfigs>) -> Self {
        ConfigListReturnsConfigsRef(r)
    }
}

impl ConfigListReturnsConfigsRef {
    pub fn sensitive(&self) -> Ref<bool> {
        self.0.child("sensitive")
    }
}

/// ConfigListReturns is what ConfigList returns.
#[derive(Default)]
pub struct ConfigListReturns {
    pub configs: Val<Vec<Val<ConfigListReturnsConfigs>>>,
}

impl IntoValue for ConfigListReturns {
    fn into_value(self) -> Value {
        fields(vec![("configs", self.configs.into_value())])
    }
}

impl From<ConfigListReturns> for Val<ConfigListReturns> {
    fn from(x: ConfigListReturns) -> Self {
        as_val(x)
    }
}

/// ConfigListReturnsRef reads a ConfigListReturns through its fields.
pub struct ConfigListReturnsRef(pub Ref<ConfigListReturns>);

impl From<Ref<ConfigListReturns>> for ConfigListReturnsRef {
    fn from(r: Ref<ConfigListReturns>) -> Self {
        ConfigListReturnsRef(r)
    }
}

impl ConfigListReturnsRef {
    pub fn configs(&self) -> Ref<Vec<Val<ConfigListReturnsConfigs>>> {
        self.0.child("configs")
    }
}

/// The action config.#List of vela/config.
pub const CONFIG_LIST: Action<ConfigListParams, ConfigListReturns, ConfigListReturnsRef> = Action::new("vela/config", "config.#List", ConfigListReturnsRef);

/// ConfigTemplateParams is what ConfigTemplate takes.
#[derive(Default)]
pub struct ConfigTemplateParams {
    /// Name of the ConfigTemplate
    pub name: Val<String>,
    /// Namespace it lives in. Defaults to vela-system
    pub namespace: Val<String>,
}

impl IntoValue for ConfigTemplateParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<ConfigTemplateParams> for Val<ConfigTemplateParams> {
    fn from(x: ConfigTemplateParams) -> Self {
        as_val(x)
    }
}

/// ConfigTemplateParamsRef reads a ConfigTemplateParams through its fields.
pub struct ConfigTemplateParamsRef(pub Ref<ConfigTemplateParams>);

impl From<Ref<ConfigTemplateParams>> for ConfigTemplateParamsRef {
    fn from(r: Ref<ConfigTemplateParams>) -> Self {
        ConfigTemplateParamsRef(r)
    }
}

impl ConfigTemplateParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// ConfigTemplateReturns is what ConfigTemplate returns.
#[derive(Default)]
pub struct ConfigTemplateReturns {
    /// Whether the template exists. Every other field is empty when it does not
    pub found: Val<bool>,
    /// Why the controller could not read it, when the phase is Error
    pub message: Val<String>,
    /// OpenAPI schema of the properties. Absent until the phase is Available
    pub schema: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for ConfigTemplateReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("message", self.message.into_value()), ("schema", self.schema.into_value())])
    }
}

impl From<ConfigTemplateReturns> for Val<ConfigTemplateReturns> {
    fn from(x: ConfigTemplateReturns) -> Self {
        as_val(x)
    }
}

/// ConfigTemplateReturnsRef reads a ConfigTemplateReturns through its fields.
pub struct ConfigTemplateReturnsRef(pub Ref<ConfigTemplateReturns>);

impl From<Ref<ConfigTemplateReturns>> for ConfigTemplateReturnsRef {
    fn from(r: Ref<ConfigTemplateReturns>) -> Self {
        ConfigTemplateReturnsRef(r)
    }
}

impl ConfigTemplateReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
    pub fn schema(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("schema")
    }
}

/// The action config.#Template of vela/config.
pub const CONFIG_TEMPLATE: Action<ConfigTemplateParams, ConfigTemplateReturns, ConfigTemplateReturnsRef> = Action::new("vela/config", "config.#Template", ConfigTemplateReturnsRef);

/// ConfigTemplatesParams is what ConfigTemplates takes.
#[derive(Default)]
pub struct ConfigTemplatesParams {
    /// Namespace to list. Defaults to vela-system
    pub namespace: Val<String>,
}

impl IntoValue for ConfigTemplatesParams {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value())])
    }
}

impl From<ConfigTemplatesParams> for Val<ConfigTemplatesParams> {
    fn from(x: ConfigTemplatesParams) -> Self {
        as_val(x)
    }
}

/// ConfigTemplatesParamsRef reads a ConfigTemplatesParams through its fields.
pub struct ConfigTemplatesParamsRef(pub Ref<ConfigTemplatesParams>);

impl From<Ref<ConfigTemplatesParams>> for ConfigTemplatesParamsRef {
    fn from(r: Ref<ConfigTemplatesParams>) -> Self {
        ConfigTemplatesParamsRef(r)
    }
}

impl ConfigTemplatesParamsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// ConfigTemplatesReturns is what ConfigTemplates returns.
#[derive(Default)]
pub struct ConfigTemplatesReturns {
    pub templates: Val<Vec<Val<Value>>>,
}

impl IntoValue for ConfigTemplatesReturns {
    fn into_value(self) -> Value {
        fields(vec![("templates", self.templates.into_value())])
    }
}

impl From<ConfigTemplatesReturns> for Val<ConfigTemplatesReturns> {
    fn from(x: ConfigTemplatesReturns) -> Self {
        as_val(x)
    }
}

/// ConfigTemplatesReturnsRef reads a ConfigTemplatesReturns through its fields.
pub struct ConfigTemplatesReturnsRef(pub Ref<ConfigTemplatesReturns>);

impl From<Ref<ConfigTemplatesReturns>> for ConfigTemplatesReturnsRef {
    fn from(r: Ref<ConfigTemplatesReturns>) -> Self {
        ConfigTemplatesReturnsRef(r)
    }
}

impl ConfigTemplatesReturnsRef {
    pub fn templates(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("templates")
    }
}

/// The action config.#Templates of vela/config.
pub const CONFIG_TEMPLATES: Action<ConfigTemplatesParams, ConfigTemplatesReturns, ConfigTemplatesReturnsRef> = Action::new("vela/config", "config.#Templates", ConfigTemplatesReturnsRef);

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

/// PlatformInfoParams is what PlatformInfo takes.
#[derive(Default)]
pub struct PlatformInfoParams {
}

impl IntoValue for PlatformInfoParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<PlatformInfoParams> for Val<PlatformInfoParams> {
    fn from(x: PlatformInfoParams) -> Self {
        as_val(x)
    }
}

/// PlatformInfoParamsRef reads a PlatformInfoParams through its fields.
pub struct PlatformInfoParamsRef(pub Ref<PlatformInfoParams>);

impl From<Ref<PlatformInfoParams>> for PlatformInfoParamsRef {
    fn from(r: Ref<PlatformInfoParams>) -> Self {
        PlatformInfoParamsRef(r)
    }
}

/// PlatformInfoReturns is what PlatformInfo returns.
#[derive(Default)]
pub struct PlatformInfoReturns {
    /// The KubeVela version, such as v1.13.0
    pub version: Val<String>,
    /// The commit it was built from
    pub revision: Val<String>,
    /// The namespace KubeVela's own definitions are installed in
    pub namespace: Val<String>,
    /// Whether each of KubeVela's feature gates is on
    pub feature_gates: Val<std::collections::BTreeMap<String, Val<bool>>>,
}

impl IntoValue for PlatformInfoReturns {
    fn into_value(self) -> Value {
        fields(vec![("version", self.version.into_value()), ("revision", self.revision.into_value()), ("namespace", self.namespace.into_value()), ("featureGates", self.feature_gates.into_value())])
    }
}

impl From<PlatformInfoReturns> for Val<PlatformInfoReturns> {
    fn from(x: PlatformInfoReturns) -> Self {
        as_val(x)
    }
}

/// PlatformInfoReturnsRef reads a PlatformInfoReturns through its fields.
pub struct PlatformInfoReturnsRef(pub Ref<PlatformInfoReturns>);

impl From<Ref<PlatformInfoReturns>> for PlatformInfoReturnsRef {
    fn from(r: Ref<PlatformInfoReturns>) -> Self {
        PlatformInfoReturnsRef(r)
    }
}

impl PlatformInfoReturnsRef {
    pub fn version(&self) -> Ref<String> {
        self.0.child("version")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn feature_gates(&self) -> Ref<std::collections::BTreeMap<String, Val<bool>>> {
        self.0.child("featureGates")
    }
}

/// The action platform.#Info of vela/platform.
pub const PLATFORM_INFO: Action<PlatformInfoParams, PlatformInfoReturns, PlatformInfoReturnsRef> = Action::new("vela/platform", "platform.#Info", PlatformInfoReturnsRef);

/// PlatformDefinitionsParams is what PlatformDefinitions takes.
#[derive(Default)]
pub struct PlatformDefinitionsParams {
    /// Which definitions to read
    pub r#type: Val<String>,
    /// Namespace they are installed in. Defaults to vela-system
    pub namespace: Val<String>,
    /// Labels a definition must carry
    pub labels: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for PlatformDefinitionsParams {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("namespace", self.namespace.into_value()), ("labels", self.labels.into_value())])
    }
}

impl From<PlatformDefinitionsParams> for Val<PlatformDefinitionsParams> {
    fn from(x: PlatformDefinitionsParams) -> Self {
        as_val(x)
    }
}

/// PlatformDefinitionsParamsRef reads a PlatformDefinitionsParams through its fields.
pub struct PlatformDefinitionsParamsRef(pub Ref<PlatformDefinitionsParams>);

impl From<Ref<PlatformDefinitionsParams>> for PlatformDefinitionsParamsRef {
    fn from(r: Ref<PlatformDefinitionsParams>) -> Self {
        PlatformDefinitionsParamsRef(r)
    }
}

impl PlatformDefinitionsParamsRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("labels")
    }
}

/// PlatformDefinitionsReturns is what PlatformDefinitions returns.
#[derive(Default)]
pub struct PlatformDefinitionsReturns {
    pub definitions: Val<Vec<Val<Value>>>,
}

impl IntoValue for PlatformDefinitionsReturns {
    fn into_value(self) -> Value {
        fields(vec![("definitions", self.definitions.into_value())])
    }
}

impl From<PlatformDefinitionsReturns> for Val<PlatformDefinitionsReturns> {
    fn from(x: PlatformDefinitionsReturns) -> Self {
        as_val(x)
    }
}

/// PlatformDefinitionsReturnsRef reads a PlatformDefinitionsReturns through its fields.
pub struct PlatformDefinitionsReturnsRef(pub Ref<PlatformDefinitionsReturns>);

impl From<Ref<PlatformDefinitionsReturns>> for PlatformDefinitionsReturnsRef {
    fn from(r: Ref<PlatformDefinitionsReturns>) -> Self {
        PlatformDefinitionsReturnsRef(r)
    }
}

impl PlatformDefinitionsReturnsRef {
    pub fn definitions(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("definitions")
    }
}

/// The action platform.#Definitions of vela/platform.
pub const PLATFORM_DEFINITIONS: Action<PlatformDefinitionsParams, PlatformDefinitionsReturns, PlatformDefinitionsReturnsRef> = Action::new("vela/platform", "platform.#Definitions", PlatformDefinitionsReturnsRef);

/// PlatformDefinitionParams is what PlatformDefinition takes.
#[derive(Default)]
pub struct PlatformDefinitionParams {
    /// The type of the definition
    pub r#type: Val<String>,
    /// Its name, as an Application writes it and without a version
    pub name: Val<String>,
    /// Namespace it is installed in. Defaults to vela-system
    pub namespace: Val<String>,
}

impl IntoValue for PlatformDefinitionParams {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<PlatformDefinitionParams> for Val<PlatformDefinitionParams> {
    fn from(x: PlatformDefinitionParams) -> Self {
        as_val(x)
    }
}

/// PlatformDefinitionParamsRef reads a PlatformDefinitionParams through its fields.
pub struct PlatformDefinitionParamsRef(pub Ref<PlatformDefinitionParams>);

impl From<Ref<PlatformDefinitionParams>> for PlatformDefinitionParamsRef {
    fn from(r: Ref<PlatformDefinitionParams>) -> Self {
        PlatformDefinitionParamsRef(r)
    }
}

impl PlatformDefinitionParamsRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// PlatformDefinitionReturns is what PlatformDefinition returns.
#[derive(Default)]
pub struct PlatformDefinitionReturns {
    /// Whether the definition is installed. Every other field is empty when it is not
    pub found: Val<bool>,
    /// The JSON Schema of its parameters. Absent when it could not be read, and message says why
    pub parameters: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The parameters that must be given, being required and without a default
    pub required: Val<Vec<Val<String>>>,
    /// Why parameters is absent, or what it may lack. Empty otherwise
    pub message: Val<String>,
}

impl IntoValue for PlatformDefinitionReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("parameters", self.parameters.into_value()), ("required", self.required.into_value()), ("message", self.message.into_value())])
    }
}

impl From<PlatformDefinitionReturns> for Val<PlatformDefinitionReturns> {
    fn from(x: PlatformDefinitionReturns) -> Self {
        as_val(x)
    }
}

/// PlatformDefinitionReturnsRef reads a PlatformDefinitionReturns through its fields.
pub struct PlatformDefinitionReturnsRef(pub Ref<PlatformDefinitionReturns>);

impl From<Ref<PlatformDefinitionReturns>> for PlatformDefinitionReturnsRef {
    fn from(r: Ref<PlatformDefinitionReturns>) -> Self {
        PlatformDefinitionReturnsRef(r)
    }
}

impl PlatformDefinitionReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn parameters(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("parameters")
    }
    pub fn required(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("required")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// The action platform.#Definition of vela/platform.
pub const PLATFORM_DEFINITION: Action<PlatformDefinitionParams, PlatformDefinitionReturns, PlatformDefinitionReturnsRef> = Action::new("vela/platform", "platform.#Definition", PlatformDefinitionReturnsRef);

/// PlatformAddonsParams is what PlatformAddons takes.
#[derive(Default)]
pub struct PlatformAddonsParams {
}

impl IntoValue for PlatformAddonsParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<PlatformAddonsParams> for Val<PlatformAddonsParams> {
    fn from(x: PlatformAddonsParams) -> Self {
        as_val(x)
    }
}

/// PlatformAddonsParamsRef reads a PlatformAddonsParams through its fields.
pub struct PlatformAddonsParamsRef(pub Ref<PlatformAddonsParams>);

impl From<Ref<PlatformAddonsParams>> for PlatformAddonsParamsRef {
    fn from(r: Ref<PlatformAddonsParams>) -> Self {
        PlatformAddonsParamsRef(r)
    }
}

/// PlatformAddonsReturns is what PlatformAddons returns.
#[derive(Default)]
pub struct PlatformAddonsReturns {
    pub addons: Val<Vec<Val<Value>>>,
}

impl IntoValue for PlatformAddonsReturns {
    fn into_value(self) -> Value {
        fields(vec![("addons", self.addons.into_value())])
    }
}

impl From<PlatformAddonsReturns> for Val<PlatformAddonsReturns> {
    fn from(x: PlatformAddonsReturns) -> Self {
        as_val(x)
    }
}

/// PlatformAddonsReturnsRef reads a PlatformAddonsReturns through its fields.
pub struct PlatformAddonsReturnsRef(pub Ref<PlatformAddonsReturns>);

impl From<Ref<PlatformAddonsReturns>> for PlatformAddonsReturnsRef {
    fn from(r: Ref<PlatformAddonsReturns>) -> Self {
        PlatformAddonsReturnsRef(r)
    }
}

impl PlatformAddonsReturnsRef {
    pub fn addons(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("addons")
    }
}

/// The action platform.#Addons of vela/platform.
pub const PLATFORM_ADDONS: Action<PlatformAddonsParams, PlatformAddonsReturns, PlatformAddonsReturnsRef> = Action::new("vela/platform", "platform.#Addons", PlatformAddonsReturnsRef);

/// PlatformAddonParams is what PlatformAddon takes.
#[derive(Default)]
pub struct PlatformAddonParams {
    /// Name of the addon
    pub name: Val<String>,
}

impl IntoValue for PlatformAddonParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value())])
    }
}

impl From<PlatformAddonParams> for Val<PlatformAddonParams> {
    fn from(x: PlatformAddonParams) -> Self {
        as_val(x)
    }
}

/// PlatformAddonParamsRef reads a PlatformAddonParams through its fields.
pub struct PlatformAddonParamsRef(pub Ref<PlatformAddonParams>);

impl From<Ref<PlatformAddonParams>> for PlatformAddonParamsRef {
    fn from(r: Ref<PlatformAddonParams>) -> Self {
        PlatformAddonParamsRef(r)
    }
}

impl PlatformAddonParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// PlatformAddonReturns is what PlatformAddon returns.
#[derive(Default)]
pub struct PlatformAddonReturns {
    /// Whether the addon is enabled. Every other field is empty when it is not
    pub found: Val<bool>,
}

impl IntoValue for PlatformAddonReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value())])
    }
}

impl From<PlatformAddonReturns> for Val<PlatformAddonReturns> {
    fn from(x: PlatformAddonReturns) -> Self {
        as_val(x)
    }
}

/// PlatformAddonReturnsRef reads a PlatformAddonReturns through its fields.
pub struct PlatformAddonReturnsRef(pub Ref<PlatformAddonReturns>);

impl From<Ref<PlatformAddonReturns>> for PlatformAddonReturnsRef {
    fn from(r: Ref<PlatformAddonReturns>) -> Self {
        PlatformAddonReturnsRef(r)
    }
}

impl PlatformAddonReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action platform.#Addon of vela/platform.
pub const PLATFORM_ADDON: Action<PlatformAddonParams, PlatformAddonReturns, PlatformAddonReturnsRef> = Action::new("vela/platform", "platform.#Addon", PlatformAddonReturnsRef);

/// PlatformCratesParams is what PlatformCrates takes.
#[derive(Default)]
pub struct PlatformCratesParams {
}

impl IntoValue for PlatformCratesParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<PlatformCratesParams> for Val<PlatformCratesParams> {
    fn from(x: PlatformCratesParams) -> Self {
        as_val(x)
    }
}

/// PlatformCratesParamsRef reads a PlatformCratesParams through its fields.
pub struct PlatformCratesParamsRef(pub Ref<PlatformCratesParams>);

impl From<Ref<PlatformCratesParams>> for PlatformCratesParamsRef {
    fn from(r: Ref<PlatformCratesParams>) -> Self {
        PlatformCratesParamsRef(r)
    }
}

/// PlatformCratesReturnsCratesLines is generated.
#[derive(Default)]
pub struct PlatformCratesReturnsCratesLines {
    /// The line, such as v1alpha1
    pub api_version: Val<String>,
    /// installed, pending, deprecated, retired or off
    pub state: Val<String>,
    /// The definitions installed, as an Application names them
    pub definitions: Val<Vec<Val<String>>>,
}

impl IntoValue for PlatformCratesReturnsCratesLines {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("state", self.state.into_value()), ("definitions", self.definitions.into_value())])
    }
}

impl From<PlatformCratesReturnsCratesLines> for Val<PlatformCratesReturnsCratesLines> {
    fn from(x: PlatformCratesReturnsCratesLines) -> Self {
        as_val(x)
    }
}

/// PlatformCratesReturnsCratesLinesRef reads a PlatformCratesReturnsCratesLines through its fields.
pub struct PlatformCratesReturnsCratesLinesRef(pub Ref<PlatformCratesReturnsCratesLines>);

impl From<Ref<PlatformCratesReturnsCratesLines>> for PlatformCratesReturnsCratesLinesRef {
    fn from(r: Ref<PlatformCratesReturnsCratesLines>) -> Self {
        PlatformCratesReturnsCratesLinesRef(r)
    }
}

impl PlatformCratesReturnsCratesLinesRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn state(&self) -> Ref<String> {
        self.0.child("state")
    }
    pub fn definitions(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("definitions")
    }
}

/// PlatformCratesReturnsCrates is generated.
#[derive(Default)]
pub struct PlatformCratesReturnsCrates {
    pub name: Val<String>,
    /// The version installed. Empty when its definitions were applied by hand
    pub version: Val<String>,
    /// The crate registry it came from
    pub registry: Val<String>,
    /// The addon that installed it, empty when none did
    pub addon: Val<String>,
    pub lines: Val<Vec<Val<PlatformCratesReturnsCratesLines>>>,
}

impl IntoValue for PlatformCratesReturnsCrates {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("version", self.version.into_value()), ("registry", self.registry.into_value()), ("addon", self.addon.into_value()), ("lines", self.lines.into_value())])
    }
}

impl From<PlatformCratesReturnsCrates> for Val<PlatformCratesReturnsCrates> {
    fn from(x: PlatformCratesReturnsCrates) -> Self {
        as_val(x)
    }
}

/// PlatformCratesReturnsCratesRef reads a PlatformCratesReturnsCrates through its fields.
pub struct PlatformCratesReturnsCratesRef(pub Ref<PlatformCratesReturnsCrates>);

impl From<Ref<PlatformCratesReturnsCrates>> for PlatformCratesReturnsCratesRef {
    fn from(r: Ref<PlatformCratesReturnsCrates>) -> Self {
        PlatformCratesReturnsCratesRef(r)
    }
}

impl PlatformCratesReturnsCratesRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn version(&self) -> Ref<String> {
        self.0.child("version")
    }
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn addon(&self) -> Ref<String> {
        self.0.child("addon")
    }
    pub fn lines(&self) -> Ref<Vec<Val<PlatformCratesReturnsCratesLines>>> {
        self.0.child("lines")
    }
}

/// PlatformCratesReturns is what PlatformCrates returns.
#[derive(Default)]
pub struct PlatformCratesReturns {
    pub crates: Val<Vec<Val<PlatformCratesReturnsCrates>>>,
}

impl IntoValue for PlatformCratesReturns {
    fn into_value(self) -> Value {
        fields(vec![("crates", self.crates.into_value())])
    }
}

impl From<PlatformCratesReturns> for Val<PlatformCratesReturns> {
    fn from(x: PlatformCratesReturns) -> Self {
        as_val(x)
    }
}

/// PlatformCratesReturnsRef reads a PlatformCratesReturns through its fields.
pub struct PlatformCratesReturnsRef(pub Ref<PlatformCratesReturns>);

impl From<Ref<PlatformCratesReturns>> for PlatformCratesReturnsRef {
    fn from(r: Ref<PlatformCratesReturns>) -> Self {
        PlatformCratesReturnsRef(r)
    }
}

impl PlatformCratesReturnsRef {
    pub fn crates(&self) -> Ref<Vec<Val<PlatformCratesReturnsCrates>>> {
        self.0.child("crates")
    }
}

/// The action platform.#Crates of vela/platform.
pub const PLATFORM_CRATES: Action<PlatformCratesParams, PlatformCratesReturns, PlatformCratesReturnsRef> = Action::new("vela/platform", "platform.#Crates", PlatformCratesReturnsRef);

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

/// The definition application.#Summary of vela/application.
pub const APPLICATION_SUMMARY: PackageSchema = PackageSchema::new("vela/application", "application.#Summary");

/// The definition application.#Step of vela/application.
pub const APPLICATION_STEP: PackageSchema = PackageSchema::new("vela/application", "application.#Step");

/// The definition cluster.#Cluster of vela/cluster.
pub const CLUSTER_CLUSTER: PackageSchema = PackageSchema::new("vela/cluster", "cluster.#Cluster");

/// The definition config.#Summary of vela/config.
pub const CONFIG_SUMMARY: PackageSchema = PackageSchema::new("vela/config", "config.#Summary");

/// The definition config.#TemplateSummary of vela/config.
pub const CONFIG_TEMPLATE_SUMMARY: PackageSchema = PackageSchema::new("vela/config", "config.#TemplateSummary");

/// The definition config.#ObjectRef of vela/config.
pub const CONFIG_OBJECT_REF: PackageSchema = PackageSchema::new("vela/config", "config.#ObjectRef");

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

/// The definition platform.#InstalledDefinition of vela/platform.
pub const PLATFORM_INSTALLED_DEFINITION: PackageSchema = PackageSchema::new("vela/platform", "platform.#InstalledDefinition");

/// The definition platform.#EnabledAddon of vela/platform.
pub const PLATFORM_ENABLED_ADDON: PackageSchema = PackageSchema::new("vela/platform", "platform.#EnabledAddon");

/// The definition velaconfig.#ObjectRef of vela/velaconfig.
pub const VELACONFIG_OBJECT_REF: PackageSchema = PackageSchema::new("vela/velaconfig", "velaconfig.#ObjectRef");
