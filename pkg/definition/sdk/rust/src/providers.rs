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
    /// Breaking upgrade boundaries, named by the addon, that the installer accepts crossing.
    pub acknowledge: Val<Vec<Val<String>>>,
}

impl IntoValue for AddonRenderParams {
    fn into_value(self) -> Value {
        fields(vec![("addon", self.addon.into_value()), ("version", self.version.into_value()), ("registry", self.registry.into_value()), ("properties", self.properties.into_value()), ("skipVersionValidate", self.skip_version_validate.into_value()), ("namespace", self.namespace.into_value()), ("placement", self.placement.into_value()), ("acknowledge", self.acknowledge.into_value())])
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
    pub fn acknowledge(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("acknowledge")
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

/// BuiltinDoVarParams is what BuiltinDoVar takes.
#[derive(Default)]
pub struct BuiltinDoVarParams {
    /// The method to call on the variable
    pub method: Val<String>,
    /// The path to the variable
    pub path: Val<String>,
    /// The value of the variable
    pub value: Val<Value>,
}

impl IntoValue for BuiltinDoVarParams {
    fn into_value(self) -> Value {
        fields(vec![("method", self.method.into_value()), ("path", self.path.into_value()), ("value", self.value.into_value())])
    }
}

impl From<BuiltinDoVarParams> for Val<BuiltinDoVarParams> {
    fn from(x: BuiltinDoVarParams) -> Self {
        as_val(x)
    }
}

/// BuiltinDoVarParamsRef reads a BuiltinDoVarParams through its fields.
pub struct BuiltinDoVarParamsRef(pub Ref<BuiltinDoVarParams>);

impl From<Ref<BuiltinDoVarParams>> for BuiltinDoVarParamsRef {
    fn from(r: Ref<BuiltinDoVarParams>) -> Self {
        BuiltinDoVarParamsRef(r)
    }
}

impl BuiltinDoVarParamsRef {
    pub fn method(&self) -> Ref<String> {
        self.0.child("method")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn value(&self) -> Ref<Value> {
        self.0.child("value")
    }
}

/// BuiltinDoVarReturns is what BuiltinDoVar returns.
#[derive(Default)]
pub struct BuiltinDoVarReturns {
    /// The value of the variable
    pub value: Val<Value>,
}

impl IntoValue for BuiltinDoVarReturns {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value())])
    }
}

impl From<BuiltinDoVarReturns> for Val<BuiltinDoVarReturns> {
    fn from(x: BuiltinDoVarReturns) -> Self {
        as_val(x)
    }
}

/// BuiltinDoVarReturnsRef reads a BuiltinDoVarReturns through its fields.
pub struct BuiltinDoVarReturnsRef(pub Ref<BuiltinDoVarReturns>);

impl From<Ref<BuiltinDoVarReturns>> for BuiltinDoVarReturnsRef {
    fn from(r: Ref<BuiltinDoVarReturns>) -> Self {
        BuiltinDoVarReturnsRef(r)
    }
}

impl BuiltinDoVarReturnsRef {
    pub fn value(&self) -> Ref<Value> {
        self.0.child("value")
    }
}

/// The action builtin.#DoVar of vela/builtin.
pub const BUILTIN_DO_VAR: Action<BuiltinDoVarParams, BuiltinDoVarReturns, BuiltinDoVarReturnsRef> = Action::new("vela/builtin", "builtin.#DoVar", BuiltinDoVarReturnsRef);

/// BuiltinConditionalWaitParams is what BuiltinConditionalWait takes.
#[derive(Default)]
pub struct BuiltinConditionalWaitParams {
    /// If continue is false, the step will wait for continue to be true.
    pub r#continue: Val<bool>,
    /// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
    pub message: Val<String>,
}

impl IntoValue for BuiltinConditionalWaitParams {
    fn into_value(self) -> Value {
        fields(vec![("continue", self.r#continue.into_value()), ("message", self.message.into_value())])
    }
}

impl From<BuiltinConditionalWaitParams> for Val<BuiltinConditionalWaitParams> {
    fn from(x: BuiltinConditionalWaitParams) -> Self {
        as_val(x)
    }
}

/// BuiltinConditionalWaitParamsRef reads a BuiltinConditionalWaitParams through its fields.
pub struct BuiltinConditionalWaitParamsRef(pub Ref<BuiltinConditionalWaitParams>);

impl From<Ref<BuiltinConditionalWaitParams>> for BuiltinConditionalWaitParamsRef {
    fn from(r: Ref<BuiltinConditionalWaitParams>) -> Self {
        BuiltinConditionalWaitParamsRef(r)
    }
}

impl BuiltinConditionalWaitParamsRef {
    pub fn r#continue(&self) -> Ref<bool> {
        self.0.child("continue")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// BuiltinConditionalWaitReturns is what BuiltinConditionalWait returns.
#[derive(Default)]
pub struct BuiltinConditionalWaitReturns {
}

impl IntoValue for BuiltinConditionalWaitReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<BuiltinConditionalWaitReturns> for Val<BuiltinConditionalWaitReturns> {
    fn from(x: BuiltinConditionalWaitReturns) -> Self {
        as_val(x)
    }
}

/// BuiltinConditionalWaitReturnsRef reads a BuiltinConditionalWaitReturns through its fields.
pub struct BuiltinConditionalWaitReturnsRef(pub Ref<BuiltinConditionalWaitReturns>);

impl From<Ref<BuiltinConditionalWaitReturns>> for BuiltinConditionalWaitReturnsRef {
    fn from(r: Ref<BuiltinConditionalWaitReturns>) -> Self {
        BuiltinConditionalWaitReturnsRef(r)
    }
}

/// The action builtin.#ConditionalWait of vela/builtin.
pub const BUILTIN_CONDITIONAL_WAIT: Action<BuiltinConditionalWaitParams, BuiltinConditionalWaitReturns, BuiltinConditionalWaitReturnsRef> = Action::new("vela/builtin", "builtin.#ConditionalWait", BuiltinConditionalWaitReturnsRef);

/// BuiltinSuspendParams is what BuiltinSuspend takes.
#[derive(Default)]
pub struct BuiltinSuspendParams {
    /// Specify the wait duration time to resume automaticlly such as "30s", "1min" or "2m15s"
    pub duration: Val<String>,
    /// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
    pub message: Val<String>,
}

impl IntoValue for BuiltinSuspendParams {
    fn into_value(self) -> Value {
        fields(vec![("duration", self.duration.into_value()), ("message", self.message.into_value())])
    }
}

impl From<BuiltinSuspendParams> for Val<BuiltinSuspendParams> {
    fn from(x: BuiltinSuspendParams) -> Self {
        as_val(x)
    }
}

/// BuiltinSuspendParamsRef reads a BuiltinSuspendParams through its fields.
pub struct BuiltinSuspendParamsRef(pub Ref<BuiltinSuspendParams>);

impl From<Ref<BuiltinSuspendParams>> for BuiltinSuspendParamsRef {
    fn from(r: Ref<BuiltinSuspendParams>) -> Self {
        BuiltinSuspendParamsRef(r)
    }
}

impl BuiltinSuspendParamsRef {
    pub fn duration(&self) -> Ref<String> {
        self.0.child("duration")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// BuiltinSuspendReturns is what BuiltinSuspend returns.
#[derive(Default)]
pub struct BuiltinSuspendReturns {
}

impl IntoValue for BuiltinSuspendReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<BuiltinSuspendReturns> for Val<BuiltinSuspendReturns> {
    fn from(x: BuiltinSuspendReturns) -> Self {
        as_val(x)
    }
}

/// BuiltinSuspendReturnsRef reads a BuiltinSuspendReturns through its fields.
pub struct BuiltinSuspendReturnsRef(pub Ref<BuiltinSuspendReturns>);

impl From<Ref<BuiltinSuspendReturns>> for BuiltinSuspendReturnsRef {
    fn from(r: Ref<BuiltinSuspendReturns>) -> Self {
        BuiltinSuspendReturnsRef(r)
    }
}

/// The action builtin.#Suspend of vela/builtin.
pub const BUILTIN_SUSPEND: Action<BuiltinSuspendParams, BuiltinSuspendReturns, BuiltinSuspendReturnsRef> = Action::new("vela/builtin", "builtin.#Suspend", BuiltinSuspendReturnsRef);

/// BuiltinBreakParams is what BuiltinBreak takes.
#[derive(Default)]
pub struct BuiltinBreakParams {
    /// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
    pub message: Val<String>,
}

impl IntoValue for BuiltinBreakParams {
    fn into_value(self) -> Value {
        fields(vec![("message", self.message.into_value())])
    }
}

impl From<BuiltinBreakParams> for Val<BuiltinBreakParams> {
    fn from(x: BuiltinBreakParams) -> Self {
        as_val(x)
    }
}

/// BuiltinBreakParamsRef reads a BuiltinBreakParams through its fields.
pub struct BuiltinBreakParamsRef(pub Ref<BuiltinBreakParams>);

impl From<Ref<BuiltinBreakParams>> for BuiltinBreakParamsRef {
    fn from(r: Ref<BuiltinBreakParams>) -> Self {
        BuiltinBreakParamsRef(r)
    }
}

impl BuiltinBreakParamsRef {
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// BuiltinBreakReturns is what BuiltinBreak returns.
#[derive(Default)]
pub struct BuiltinBreakReturns {
}

impl IntoValue for BuiltinBreakReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<BuiltinBreakReturns> for Val<BuiltinBreakReturns> {
    fn from(x: BuiltinBreakReturns) -> Self {
        as_val(x)
    }
}

/// BuiltinBreakReturnsRef reads a BuiltinBreakReturns through its fields.
pub struct BuiltinBreakReturnsRef(pub Ref<BuiltinBreakReturns>);

impl From<Ref<BuiltinBreakReturns>> for BuiltinBreakReturnsRef {
    fn from(r: Ref<BuiltinBreakReturns>) -> Self {
        BuiltinBreakReturnsRef(r)
    }
}

/// The action builtin.#Break of vela/builtin.
pub const BUILTIN_BREAK: Action<BuiltinBreakParams, BuiltinBreakReturns, BuiltinBreakReturnsRef> = Action::new("vela/builtin", "builtin.#Break", BuiltinBreakReturnsRef);

/// BuiltinFailParams is what BuiltinFail takes.
#[derive(Default)]
pub struct BuiltinFailParams {
    /// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
    pub message: Val<String>,
}

impl IntoValue for BuiltinFailParams {
    fn into_value(self) -> Value {
        fields(vec![("message", self.message.into_value())])
    }
}

impl From<BuiltinFailParams> for Val<BuiltinFailParams> {
    fn from(x: BuiltinFailParams) -> Self {
        as_val(x)
    }
}

/// BuiltinFailParamsRef reads a BuiltinFailParams through its fields.
pub struct BuiltinFailParamsRef(pub Ref<BuiltinFailParams>);

impl From<Ref<BuiltinFailParams>> for BuiltinFailParamsRef {
    fn from(r: Ref<BuiltinFailParams>) -> Self {
        BuiltinFailParamsRef(r)
    }
}

impl BuiltinFailParamsRef {
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// BuiltinFailReturns is what BuiltinFail returns.
#[derive(Default)]
pub struct BuiltinFailReturns {
}

impl IntoValue for BuiltinFailReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<BuiltinFailReturns> for Val<BuiltinFailReturns> {
    fn from(x: BuiltinFailReturns) -> Self {
        as_val(x)
    }
}

/// BuiltinFailReturnsRef reads a BuiltinFailReturns through its fields.
pub struct BuiltinFailReturnsRef(pub Ref<BuiltinFailReturns>);

impl From<Ref<BuiltinFailReturns>> for BuiltinFailReturnsRef {
    fn from(r: Ref<BuiltinFailReturns>) -> Self {
        BuiltinFailReturnsRef(r)
    }
}

/// The action builtin.#Fail of vela/builtin.
pub const BUILTIN_FAIL: Action<BuiltinFailParams, BuiltinFailReturns, BuiltinFailReturnsRef> = Action::new("vela/builtin", "builtin.#Fail", BuiltinFailReturnsRef);

/// BuiltinMessageParams is what BuiltinMessage takes.
#[derive(Default)]
pub struct BuiltinMessageParams {
    /// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
    pub message: Val<String>,
}

impl IntoValue for BuiltinMessageParams {
    fn into_value(self) -> Value {
        fields(vec![("message", self.message.into_value())])
    }
}

impl From<BuiltinMessageParams> for Val<BuiltinMessageParams> {
    fn from(x: BuiltinMessageParams) -> Self {
        as_val(x)
    }
}

/// BuiltinMessageParamsRef reads a BuiltinMessageParams through its fields.
pub struct BuiltinMessageParamsRef(pub Ref<BuiltinMessageParams>);

impl From<Ref<BuiltinMessageParams>> for BuiltinMessageParamsRef {
    fn from(r: Ref<BuiltinMessageParams>) -> Self {
        BuiltinMessageParamsRef(r)
    }
}

impl BuiltinMessageParamsRef {
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// BuiltinMessageReturns is what BuiltinMessage returns.
#[derive(Default)]
pub struct BuiltinMessageReturns {
}

impl IntoValue for BuiltinMessageReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<BuiltinMessageReturns> for Val<BuiltinMessageReturns> {
    fn from(x: BuiltinMessageReturns) -> Self {
        as_val(x)
    }
}

/// BuiltinMessageReturnsRef reads a BuiltinMessageReturns through its fields.
pub struct BuiltinMessageReturnsRef(pub Ref<BuiltinMessageReturns>);

impl From<Ref<BuiltinMessageReturns>> for BuiltinMessageReturnsRef {
    fn from(r: Ref<BuiltinMessageReturns>) -> Self {
        BuiltinMessageReturnsRef(r)
    }
}

/// The action builtin.#Message of vela/builtin.
pub const BUILTIN_MESSAGE: Action<BuiltinMessageParams, BuiltinMessageReturns, BuiltinMessageReturnsRef> = Action::new("vela/builtin", "builtin.#Message", BuiltinMessageReturnsRef);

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

/// CompositionDiffParams is what CompositionDiff takes.
#[derive(Default)]
pub struct CompositionDiffParams {
    pub desired: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub live: Val<Value>,
    /// sets are dotted paths of lists whose order means nothing.
    pub sets: Val<Vec<Val<String>>>,
}

impl IntoValue for CompositionDiffParams {
    fn into_value(self) -> Value {
        fields(vec![("desired", self.desired.into_value()), ("live", self.live.into_value()), ("sets", self.sets.into_value())])
    }
}

impl From<CompositionDiffParams> for Val<CompositionDiffParams> {
    fn from(x: CompositionDiffParams) -> Self {
        as_val(x)
    }
}

/// CompositionDiffParamsRef reads a CompositionDiffParams through its fields.
pub struct CompositionDiffParamsRef(pub Ref<CompositionDiffParams>);

impl From<Ref<CompositionDiffParams>> for CompositionDiffParamsRef {
    fn from(r: Ref<CompositionDiffParams>) -> Self {
        CompositionDiffParamsRef(r)
    }
}

impl CompositionDiffParamsRef {
    pub fn desired(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("desired")
    }
    pub fn live(&self) -> Ref<Value> {
        self.0.child("live")
    }
    pub fn sets(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("sets")
    }
}

/// CompositionDiffReturns is what CompositionDiff returns.
#[derive(Default)]
pub struct CompositionDiffReturns {
    pub fields: Val<Vec<Val<String>>>,
}

impl IntoValue for CompositionDiffReturns {
    fn into_value(self) -> Value {
        fields(vec![("fields", self.fields.into_value())])
    }
}

impl From<CompositionDiffReturns> for Val<CompositionDiffReturns> {
    fn from(x: CompositionDiffReturns) -> Self {
        as_val(x)
    }
}

/// CompositionDiffReturnsRef reads a CompositionDiffReturns through its fields.
pub struct CompositionDiffReturnsRef(pub Ref<CompositionDiffReturns>);

impl From<Ref<CompositionDiffReturns>> for CompositionDiffReturnsRef {
    fn from(r: Ref<CompositionDiffReturns>) -> Self {
        CompositionDiffReturnsRef(r)
    }
}

impl CompositionDiffReturnsRef {
    pub fn fields(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("fields")
    }
}

/// The action composition.#Diff of vela/composition.
pub const COMPOSITION_DIFF: Action<CompositionDiffParams, CompositionDiffReturns, CompositionDiffReturnsRef> = Action::new("vela/composition", "composition.#Diff", CompositionDiffReturnsRef);

/// CompositionRecordParamsReplaces is generated.
#[derive(Default)]
pub struct CompositionRecordParamsReplaces {
    pub kind: Val<String>,
    pub id: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for CompositionRecordParamsReplaces {
    fn into_value(self) -> Value {
        fields(vec![("kind", self.kind.into_value()), ("id", self.id.into_value())])
    }
}

impl From<CompositionRecordParamsReplaces> for Val<CompositionRecordParamsReplaces> {
    fn from(x: CompositionRecordParamsReplaces) -> Self {
        as_val(x)
    }
}

/// CompositionRecordParamsReplacesRef reads a CompositionRecordParamsReplaces through its fields.
pub struct CompositionRecordParamsReplacesRef(pub Ref<CompositionRecordParamsReplaces>);

impl From<Ref<CompositionRecordParamsReplaces>> for CompositionRecordParamsReplacesRef {
    fn from(r: Ref<CompositionRecordParamsReplaces>) -> Self {
        CompositionRecordParamsReplacesRef(r)
    }
}

impl CompositionRecordParamsReplacesRef {
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn id(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("id")
    }
}

/// CompositionRecordParams is what CompositionRecord takes.
#[derive(Default)]
pub struct CompositionRecordParams {
    pub kind: Val<String>,
    pub id: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub fields: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// at is where the object is read from, and desired what this placement asked it to be: placements recording one object with different desired values conflict.
    pub at: Val<String>,
    pub desired: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// secret is written before the record is kept, and its values may then appear in no record, output or dispatched object.
    pub secret: Val<Value>,
    /// replaces is a record dropped as this one is kept, such as the operation that made the object.
    pub replaces: Val<CompositionRecordParamsReplaces>,
}

impl IntoValue for CompositionRecordParams {
    fn into_value(self) -> Value {
        fields(vec![("kind", self.kind.into_value()), ("id", self.id.into_value()), ("fields", self.fields.into_value()), ("at", self.at.into_value()), ("desired", self.desired.into_value()), ("secret", self.secret.into_value()), ("replaces", self.replaces.into_value())])
    }
}

impl From<CompositionRecordParams> for Val<CompositionRecordParams> {
    fn from(x: CompositionRecordParams) -> Self {
        as_val(x)
    }
}

/// CompositionRecordParamsRef reads a CompositionRecordParams through its fields.
pub struct CompositionRecordParamsRef(pub Ref<CompositionRecordParams>);

impl From<Ref<CompositionRecordParams>> for CompositionRecordParamsRef {
    fn from(r: Ref<CompositionRecordParams>) -> Self {
        CompositionRecordParamsRef(r)
    }
}

impl CompositionRecordParamsRef {
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn id(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("id")
    }
    pub fn fields(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("fields")
    }
    pub fn at(&self) -> Ref<String> {
        self.0.child("at")
    }
    pub fn desired(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("desired")
    }
    pub fn secret(&self) -> Ref<Value> {
        self.0.child("secret")
    }
    pub fn replaces(&self) -> CompositionRecordParamsReplacesRef {
        CompositionRecordParamsReplacesRef(self.0.child("replaces"))
    }
}

/// CompositionRecordReturns is what CompositionRecord returns.
#[derive(Default)]
pub struct CompositionRecordReturns {
}

impl IntoValue for CompositionRecordReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<CompositionRecordReturns> for Val<CompositionRecordReturns> {
    fn from(x: CompositionRecordReturns) -> Self {
        as_val(x)
    }
}

/// CompositionRecordReturnsRef reads a CompositionRecordReturns through its fields.
pub struct CompositionRecordReturnsRef(pub Ref<CompositionRecordReturns>);

impl From<Ref<CompositionRecordReturns>> for CompositionRecordReturnsRef {
    fn from(r: Ref<CompositionRecordReturns>) -> Self {
        CompositionRecordReturnsRef(r)
    }
}

/// The action composition.#Record of vela/composition.
pub const COMPOSITION_RECORD: Action<CompositionRecordParams, CompositionRecordReturns, CompositionRecordReturnsRef> = Action::new("vela/composition", "composition.#Record", CompositionRecordReturnsRef);

/// CompositionForgetParams is what CompositionForget takes.
#[derive(Default)]
pub struct CompositionForgetParams {
    pub kind: Val<String>,
    pub id: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for CompositionForgetParams {
    fn into_value(self) -> Value {
        fields(vec![("kind", self.kind.into_value()), ("id", self.id.into_value())])
    }
}

impl From<CompositionForgetParams> for Val<CompositionForgetParams> {
    fn from(x: CompositionForgetParams) -> Self {
        as_val(x)
    }
}

/// CompositionForgetParamsRef reads a CompositionForgetParams through its fields.
pub struct CompositionForgetParamsRef(pub Ref<CompositionForgetParams>);

impl From<Ref<CompositionForgetParams>> for CompositionForgetParamsRef {
    fn from(r: Ref<CompositionForgetParams>) -> Self {
        CompositionForgetParamsRef(r)
    }
}

impl CompositionForgetParamsRef {
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn id(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("id")
    }
}

/// CompositionForgetReturns is what CompositionForget returns.
#[derive(Default)]
pub struct CompositionForgetReturns {
}

impl IntoValue for CompositionForgetReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<CompositionForgetReturns> for Val<CompositionForgetReturns> {
    fn from(x: CompositionForgetReturns) -> Self {
        as_val(x)
    }
}

/// CompositionForgetReturnsRef reads a CompositionForgetReturns through its fields.
pub struct CompositionForgetReturnsRef(pub Ref<CompositionForgetReturns>);

impl From<Ref<CompositionForgetReturns>> for CompositionForgetReturnsRef {
    fn from(r: Ref<CompositionForgetReturns>) -> Self {
        CompositionForgetReturnsRef(r)
    }
}

/// The action composition.#Forget of vela/composition.
pub const COMPOSITION_FORGET: Action<CompositionForgetParams, CompositionForgetReturns, CompositionForgetReturnsRef> = Action::new("vela/composition", "composition.#Forget", CompositionForgetReturnsRef);

/// CompositionWriteSecretParams is what CompositionWriteSecret takes.
#[derive(Default)]
pub struct CompositionWriteSecretParams {
}

impl IntoValue for CompositionWriteSecretParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<CompositionWriteSecretParams> for Val<CompositionWriteSecretParams> {
    fn from(x: CompositionWriteSecretParams) -> Self {
        as_val(x)
    }
}

/// CompositionWriteSecretParamsRef reads a CompositionWriteSecretParams through its fields.
pub struct CompositionWriteSecretParamsRef(pub Ref<CompositionWriteSecretParams>);

impl From<Ref<CompositionWriteSecretParams>> for CompositionWriteSecretParamsRef {
    fn from(r: Ref<CompositionWriteSecretParams>) -> Self {
        CompositionWriteSecretParamsRef(r)
    }
}

/// CompositionWriteSecretReturns is what CompositionWriteSecret returns.
#[derive(Default)]
pub struct CompositionWriteSecretReturns {
}

impl IntoValue for CompositionWriteSecretReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<CompositionWriteSecretReturns> for Val<CompositionWriteSecretReturns> {
    fn from(x: CompositionWriteSecretReturns) -> Self {
        as_val(x)
    }
}

/// CompositionWriteSecretReturnsRef reads a CompositionWriteSecretReturns through its fields.
pub struct CompositionWriteSecretReturnsRef(pub Ref<CompositionWriteSecretReturns>);

impl From<Ref<CompositionWriteSecretReturns>> for CompositionWriteSecretReturnsRef {
    fn from(r: Ref<CompositionWriteSecretReturns>) -> Self {
        CompositionWriteSecretReturnsRef(r)
    }
}

/// The action composition.#WriteSecret of vela/composition.
pub const COMPOSITION_WRITE_SECRET: Action<CompositionWriteSecretParams, CompositionWriteSecretReturns, CompositionWriteSecretReturnsRef> = Action::new("vela/composition", "composition.#WriteSecret", CompositionWriteSecretReturnsRef);

/// CompositionClaimParams is what CompositionClaim takes.
#[derive(Default)]
pub struct CompositionClaimParams {
    pub kind: Val<String>,
    pub at: Val<String>,
    pub desired: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for CompositionClaimParams {
    fn into_value(self) -> Value {
        fields(vec![("kind", self.kind.into_value()), ("at", self.at.into_value()), ("desired", self.desired.into_value())])
    }
}

impl From<CompositionClaimParams> for Val<CompositionClaimParams> {
    fn from(x: CompositionClaimParams) -> Self {
        as_val(x)
    }
}

/// CompositionClaimParamsRef reads a CompositionClaimParams through its fields.
pub struct CompositionClaimParamsRef(pub Ref<CompositionClaimParams>);

impl From<Ref<CompositionClaimParams>> for CompositionClaimParamsRef {
    fn from(r: Ref<CompositionClaimParams>) -> Self {
        CompositionClaimParamsRef(r)
    }
}

impl CompositionClaimParamsRef {
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn at(&self) -> Ref<String> {
        self.0.child("at")
    }
    pub fn desired(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("desired")
    }
}

/// CompositionClaimReturns is what CompositionClaim returns.
#[derive(Default)]
pub struct CompositionClaimReturns {
    pub ok: Val<bool>,
}

impl IntoValue for CompositionClaimReturns {
    fn into_value(self) -> Value {
        fields(vec![("ok", self.ok.into_value())])
    }
}

impl From<CompositionClaimReturns> for Val<CompositionClaimReturns> {
    fn from(x: CompositionClaimReturns) -> Self {
        as_val(x)
    }
}

/// CompositionClaimReturnsRef reads a CompositionClaimReturns through its fields.
pub struct CompositionClaimReturnsRef(pub Ref<CompositionClaimReturns>);

impl From<Ref<CompositionClaimReturns>> for CompositionClaimReturnsRef {
    fn from(r: Ref<CompositionClaimReturns>) -> Self {
        CompositionClaimReturnsRef(r)
    }
}

impl CompositionClaimReturnsRef {
    pub fn ok(&self) -> Ref<bool> {
        self.0.child("ok")
    }
}

/// The action composition.#Claim of vela/composition.
pub const COMPOSITION_CLAIM: Action<CompositionClaimParams, CompositionClaimReturns, CompositionClaimReturnsRef> = Action::new("vela/composition", "composition.#Claim", CompositionClaimReturnsRef);

/// CompositionComponentParamsOutputs is generated.
#[derive(Default)]
pub struct CompositionComponentParamsOutputs {
    pub name: Val<String>,
    pub value_from: Val<String>,
}

impl IntoValue for CompositionComponentParamsOutputs {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("valueFrom", self.value_from.into_value())])
    }
}

impl From<CompositionComponentParamsOutputs> for Val<CompositionComponentParamsOutputs> {
    fn from(x: CompositionComponentParamsOutputs) -> Self {
        as_val(x)
    }
}

/// CompositionComponentParamsOutputsRef reads a CompositionComponentParamsOutputs through its fields.
pub struct CompositionComponentParamsOutputsRef(pub Ref<CompositionComponentParamsOutputs>);

impl From<Ref<CompositionComponentParamsOutputs>> for CompositionComponentParamsOutputsRef {
    fn from(r: Ref<CompositionComponentParamsOutputs>) -> Self {
        CompositionComponentParamsOutputsRef(r)
    }
}

impl CompositionComponentParamsOutputsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn value_from(&self) -> Ref<String> {
        self.0.child("valueFrom")
    }
}

/// CompositionComponentParams is what CompositionComponent takes.
#[derive(Default)]
pub struct CompositionComponentParams {
    pub name: Val<String>,
    pub r#type: Val<String>,
    pub properties: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// outputs names what a plain component passes on, each read from its live objects as an Application component's outputs are.
    pub outputs: Val<Vec<Val<CompositionComponentParamsOutputs>>>,
}

impl IntoValue for CompositionComponentParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("type", self.r#type.into_value()), ("properties", self.properties.into_value()), ("outputs", self.outputs.into_value())])
    }
}

impl From<CompositionComponentParams> for Val<CompositionComponentParams> {
    fn from(x: CompositionComponentParams) -> Self {
        as_val(x)
    }
}

/// CompositionComponentParamsRef reads a CompositionComponentParams through its fields.
pub struct CompositionComponentParamsRef(pub Ref<CompositionComponentParams>);

impl From<Ref<CompositionComponentParams>> for CompositionComponentParamsRef {
    fn from(r: Ref<CompositionComponentParams>) -> Self {
        CompositionComponentParamsRef(r)
    }
}

impl CompositionComponentParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn properties(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("properties")
    }
    pub fn outputs(&self) -> Ref<Vec<Val<CompositionComponentParamsOutputs>>> {
        self.0.child("outputs")
    }
}

/// CompositionComponentReturns is what CompositionComponent returns.
#[derive(Default)]
pub struct CompositionComponentReturns {
    pub settled: Val<bool>,
    pub healthy: Val<bool>,
    pub failed: Val<bool>,
    pub outputs: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub errs: Val<Vec<Val<String>>>,
}

impl IntoValue for CompositionComponentReturns {
    fn into_value(self) -> Value {
        fields(vec![("settled", self.settled.into_value()), ("healthy", self.healthy.into_value()), ("failed", self.failed.into_value()), ("outputs", self.outputs.into_value()), ("errs", self.errs.into_value())])
    }
}

impl From<CompositionComponentReturns> for Val<CompositionComponentReturns> {
    fn from(x: CompositionComponentReturns) -> Self {
        as_val(x)
    }
}

/// CompositionComponentReturnsRef reads a CompositionComponentReturns through its fields.
pub struct CompositionComponentReturnsRef(pub Ref<CompositionComponentReturns>);

impl From<Ref<CompositionComponentReturns>> for CompositionComponentReturnsRef {
    fn from(r: Ref<CompositionComponentReturns>) -> Self {
        CompositionComponentReturnsRef(r)
    }
}

impl CompositionComponentReturnsRef {
    pub fn settled(&self) -> Ref<bool> {
        self.0.child("settled")
    }
    pub fn healthy(&self) -> Ref<bool> {
        self.0.child("healthy")
    }
    pub fn failed(&self) -> Ref<bool> {
        self.0.child("failed")
    }
    pub fn outputs(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("outputs")
    }
    pub fn errs(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("errs")
    }
}

/// The action composition.#Component of vela/composition.
pub const COMPOSITION_COMPONENT: Action<CompositionComponentParams, CompositionComponentReturns, CompositionComponentReturnsRef> = Action::new("vela/composition", "composition.#Component", CompositionComponentReturnsRef);

/// CompositionWaitParams is what CompositionWait takes.
#[derive(Default)]
pub struct CompositionWaitParams {
    pub r#continue: Val<bool>,
    pub message: Val<String>,
}

impl IntoValue for CompositionWaitParams {
    fn into_value(self) -> Value {
        fields(vec![("continue", self.r#continue.into_value()), ("message", self.message.into_value())])
    }
}

impl From<CompositionWaitParams> for Val<CompositionWaitParams> {
    fn from(x: CompositionWaitParams) -> Self {
        as_val(x)
    }
}

/// CompositionWaitParamsRef reads a CompositionWaitParams through its fields.
pub struct CompositionWaitParamsRef(pub Ref<CompositionWaitParams>);

impl From<Ref<CompositionWaitParams>> for CompositionWaitParamsRef {
    fn from(r: Ref<CompositionWaitParams>) -> Self {
        CompositionWaitParamsRef(r)
    }
}

impl CompositionWaitParamsRef {
    pub fn r#continue(&self) -> Ref<bool> {
        self.0.child("continue")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// CompositionWaitReturns is what CompositionWait returns.
#[derive(Default)]
pub struct CompositionWaitReturns {
}

impl IntoValue for CompositionWaitReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<CompositionWaitReturns> for Val<CompositionWaitReturns> {
    fn from(x: CompositionWaitReturns) -> Self {
        as_val(x)
    }
}

/// CompositionWaitReturnsRef reads a CompositionWaitReturns through its fields.
pub struct CompositionWaitReturnsRef(pub Ref<CompositionWaitReturns>);

impl From<Ref<CompositionWaitReturns>> for CompositionWaitReturnsRef {
    fn from(r: Ref<CompositionWaitReturns>) -> Self {
        CompositionWaitReturnsRef(r)
    }
}

/// The action composition.#Wait of vela/composition.
pub const COMPOSITION_WAIT: Action<CompositionWaitParams, CompositionWaitReturns, CompositionWaitReturnsRef> = Action::new("vela/composition", "composition.#Wait", CompositionWaitReturnsRef);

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

/// ConfigCreateConfigParams is what ConfigCreateConfig takes.
#[derive(Default)]
pub struct ConfigCreateConfigParams {
    pub name: Val<String>,
    pub namespace: Val<String>,
    pub template: Val<String>,
    pub config: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for ConfigCreateConfigParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("template", self.template.into_value()), ("config", self.config.into_value())])
    }
}

impl From<ConfigCreateConfigParams> for Val<ConfigCreateConfigParams> {
    fn from(x: ConfigCreateConfigParams) -> Self {
        as_val(x)
    }
}

/// ConfigCreateConfigParamsRef reads a ConfigCreateConfigParams through its fields.
pub struct ConfigCreateConfigParamsRef(pub Ref<ConfigCreateConfigParams>);

impl From<Ref<ConfigCreateConfigParams>> for ConfigCreateConfigParamsRef {
    fn from(r: Ref<ConfigCreateConfigParams>) -> Self {
        ConfigCreateConfigParamsRef(r)
    }
}

impl ConfigCreateConfigParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn template(&self) -> Ref<String> {
        self.0.child("template")
    }
    pub fn config(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("config")
    }
}

/// ConfigCreateConfigReturns is what ConfigCreateConfig returns.
#[derive(Default)]
pub struct ConfigCreateConfigReturns {
}

impl IntoValue for ConfigCreateConfigReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ConfigCreateConfigReturns> for Val<ConfigCreateConfigReturns> {
    fn from(x: ConfigCreateConfigReturns) -> Self {
        as_val(x)
    }
}

/// ConfigCreateConfigReturnsRef reads a ConfigCreateConfigReturns through its fields.
pub struct ConfigCreateConfigReturnsRef(pub Ref<ConfigCreateConfigReturns>);

impl From<Ref<ConfigCreateConfigReturns>> for ConfigCreateConfigReturnsRef {
    fn from(r: Ref<ConfigCreateConfigReturns>) -> Self {
        ConfigCreateConfigReturnsRef(r)
    }
}

/// The action config.#CreateConfig of vela/config.
pub const CONFIG_CREATE_CONFIG: Action<ConfigCreateConfigParams, ConfigCreateConfigReturns, ConfigCreateConfigReturnsRef> = Action::new("vela/config", "config.#CreateConfig", ConfigCreateConfigReturnsRef);

/// ConfigDeleteConfigParams is what ConfigDeleteConfig takes.
#[derive(Default)]
pub struct ConfigDeleteConfigParams {
    pub name: Val<String>,
    pub namespace: Val<String>,
}

impl IntoValue for ConfigDeleteConfigParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<ConfigDeleteConfigParams> for Val<ConfigDeleteConfigParams> {
    fn from(x: ConfigDeleteConfigParams) -> Self {
        as_val(x)
    }
}

/// ConfigDeleteConfigParamsRef reads a ConfigDeleteConfigParams through its fields.
pub struct ConfigDeleteConfigParamsRef(pub Ref<ConfigDeleteConfigParams>);

impl From<Ref<ConfigDeleteConfigParams>> for ConfigDeleteConfigParamsRef {
    fn from(r: Ref<ConfigDeleteConfigParams>) -> Self {
        ConfigDeleteConfigParamsRef(r)
    }
}

impl ConfigDeleteConfigParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// ConfigDeleteConfigReturns is what ConfigDeleteConfig returns.
#[derive(Default)]
pub struct ConfigDeleteConfigReturns {
}

impl IntoValue for ConfigDeleteConfigReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ConfigDeleteConfigReturns> for Val<ConfigDeleteConfigReturns> {
    fn from(x: ConfigDeleteConfigReturns) -> Self {
        as_val(x)
    }
}

/// ConfigDeleteConfigReturnsRef reads a ConfigDeleteConfigReturns through its fields.
pub struct ConfigDeleteConfigReturnsRef(pub Ref<ConfigDeleteConfigReturns>);

impl From<Ref<ConfigDeleteConfigReturns>> for ConfigDeleteConfigReturnsRef {
    fn from(r: Ref<ConfigDeleteConfigReturns>) -> Self {
        ConfigDeleteConfigReturnsRef(r)
    }
}

/// The action config.#DeleteConfig of vela/config.
pub const CONFIG_DELETE_CONFIG: Action<ConfigDeleteConfigParams, ConfigDeleteConfigReturns, ConfigDeleteConfigReturnsRef> = Action::new("vela/config", "config.#DeleteConfig", ConfigDeleteConfigReturnsRef);

/// ConfigReadConfigParams is what ConfigReadConfig takes.
#[derive(Default)]
pub struct ConfigReadConfigParams {
    pub name: Val<String>,
    pub namespace: Val<String>,
}

impl IntoValue for ConfigReadConfigParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<ConfigReadConfigParams> for Val<ConfigReadConfigParams> {
    fn from(x: ConfigReadConfigParams) -> Self {
        as_val(x)
    }
}

/// ConfigReadConfigParamsRef reads a ConfigReadConfigParams through its fields.
pub struct ConfigReadConfigParamsRef(pub Ref<ConfigReadConfigParams>);

impl From<Ref<ConfigReadConfigParams>> for ConfigReadConfigParamsRef {
    fn from(r: Ref<ConfigReadConfigParams>) -> Self {
        ConfigReadConfigParamsRef(r)
    }
}

impl ConfigReadConfigParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// ConfigReadConfigReturns is what ConfigReadConfig returns.
#[derive(Default)]
pub struct ConfigReadConfigReturns {
    pub config: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for ConfigReadConfigReturns {
    fn into_value(self) -> Value {
        fields(vec![("config", self.config.into_value())])
    }
}

impl From<ConfigReadConfigReturns> for Val<ConfigReadConfigReturns> {
    fn from(x: ConfigReadConfigReturns) -> Self {
        as_val(x)
    }
}

/// ConfigReadConfigReturnsRef reads a ConfigReadConfigReturns through its fields.
pub struct ConfigReadConfigReturnsRef(pub Ref<ConfigReadConfigReturns>);

impl From<Ref<ConfigReadConfigReturns>> for ConfigReadConfigReturnsRef {
    fn from(r: Ref<ConfigReadConfigReturns>) -> Self {
        ConfigReadConfigReturnsRef(r)
    }
}

impl ConfigReadConfigReturnsRef {
    pub fn config(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("config")
    }
}

/// The action config.#ReadConfig of vela/config.
pub const CONFIG_READ_CONFIG: Action<ConfigReadConfigParams, ConfigReadConfigReturns, ConfigReadConfigReturnsRef> = Action::new("vela/config", "config.#ReadConfig", ConfigReadConfigReturnsRef);

/// ConfigListConfigParams is what ConfigListConfig takes.
#[derive(Default)]
pub struct ConfigListConfigParams {
    /// Must query with the template
    pub template: Val<String>,
    pub namespace: Val<String>,
}

impl IntoValue for ConfigListConfigParams {
    fn into_value(self) -> Value {
        fields(vec![("template", self.template.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<ConfigListConfigParams> for Val<ConfigListConfigParams> {
    fn from(x: ConfigListConfigParams) -> Self {
        as_val(x)
    }
}

/// ConfigListConfigParamsRef reads a ConfigListConfigParams through its fields.
pub struct ConfigListConfigParamsRef(pub Ref<ConfigListConfigParams>);

impl From<Ref<ConfigListConfigParams>> for ConfigListConfigParamsRef {
    fn from(r: Ref<ConfigListConfigParams>) -> Self {
        ConfigListConfigParamsRef(r)
    }
}

impl ConfigListConfigParamsRef {
    pub fn template(&self) -> Ref<String> {
        self.0.child("template")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// ConfigListConfigReturns is what ConfigListConfig returns.
#[derive(Default)]
pub struct ConfigListConfigReturns {
    pub configs: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
}

impl IntoValue for ConfigListConfigReturns {
    fn into_value(self) -> Value {
        fields(vec![("configs", self.configs.into_value())])
    }
}

impl From<ConfigListConfigReturns> for Val<ConfigListConfigReturns> {
    fn from(x: ConfigListConfigReturns) -> Self {
        as_val(x)
    }
}

/// ConfigListConfigReturnsRef reads a ConfigListConfigReturns through its fields.
pub struct ConfigListConfigReturnsRef(pub Ref<ConfigListConfigReturns>);

impl From<Ref<ConfigListConfigReturns>> for ConfigListConfigReturnsRef {
    fn from(r: Ref<ConfigListConfigReturns>) -> Self {
        ConfigListConfigReturnsRef(r)
    }
}

impl ConfigListConfigReturnsRef {
    pub fn configs(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("configs")
    }
}

/// The action config.#ListConfig of vela/config.
pub const CONFIG_LIST_CONFIG: Action<ConfigListConfigParams, ConfigListConfigReturns, ConfigListConfigReturnsRef> = Action::new("vela/config", "config.#ListConfig", ConfigListConfigReturnsRef);

/// CrateRenderParamsRuntimeClusters is generated.
#[derive(Default)]
pub struct CrateRenderParamsRuntimeClusters {
    pub clusters: Val<Vec<Val<String>>>,
    pub cluster_label_selector: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub allow_empty: Val<bool>,
}

impl IntoValue for CrateRenderParamsRuntimeClusters {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value()), ("clusterLabelSelector", self.cluster_label_selector.into_value()), ("allowEmpty", self.allow_empty.into_value())])
    }
}

impl From<CrateRenderParamsRuntimeClusters> for Val<CrateRenderParamsRuntimeClusters> {
    fn from(x: CrateRenderParamsRuntimeClusters) -> Self {
        as_val(x)
    }
}

/// CrateRenderParamsRuntimeClustersRef reads a CrateRenderParamsRuntimeClusters through its fields.
pub struct CrateRenderParamsRuntimeClustersRef(pub Ref<CrateRenderParamsRuntimeClusters>);

impl From<Ref<CrateRenderParamsRuntimeClusters>> for CrateRenderParamsRuntimeClustersRef {
    fn from(r: Ref<CrateRenderParamsRuntimeClusters>) -> Self {
        CrateRenderParamsRuntimeClustersRef(r)
    }
}

impl CrateRenderParamsRuntimeClustersRef {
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
    pub runtime_clusters: Val<CrateRenderParamsRuntimeClusters>,
    /// placement is 1.12.0-alpha.3's spelling of runtimeClusters, read until v1.13.
    pub placement: Val<CrateRenderParamsPlacement>,
    pub parameters: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub only_lines: Val<Vec<Val<String>>>,
    pub skip_lines: Val<Vec<Val<String>>>,
    /// lines is refused, naming onlyLines and skipLines.
    pub lines: Val<std::collections::BTreeMap<String, Val<bool>>>,
    pub deprecated_lines: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub auxiliary: Val<bool>,
}

impl IntoValue for CrateRenderParams {
    fn into_value(self) -> Value {
        fields(vec![("crate", self.crate_.into_value()), ("registry", self.registry.into_value()), ("namespace", self.namespace.into_value()), ("version", self.version.into_value()), ("runtimeClusters", self.runtime_clusters.into_value()), ("placement", self.placement.into_value()), ("parameters", self.parameters.into_value()), ("onlyLines", self.only_lines.into_value()), ("skipLines", self.skip_lines.into_value()), ("lines", self.lines.into_value()), ("deprecatedLines", self.deprecated_lines.into_value()), ("auxiliary", self.auxiliary.into_value())])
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
    pub fn runtime_clusters(&self) -> CrateRenderParamsRuntimeClustersRef {
        CrateRenderParamsRuntimeClustersRef(self.0.child("runtimeClusters"))
    }
    pub fn placement(&self) -> CrateRenderParamsPlacementRef {
        CrateRenderParamsPlacementRef(self.0.child("placement"))
    }
    pub fn parameters(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("parameters")
    }
    pub fn only_lines(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("onlyLines")
    }
    pub fn skip_lines(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("skipLines")
    }
    pub fn lines(&self) -> Ref<std::collections::BTreeMap<String, Val<bool>>> {
        self.0.child("lines")
    }
    pub fn deprecated_lines(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("deprecatedLines")
    }
    pub fn auxiliary(&self) -> Ref<bool> {
        self.0.child("auxiliary")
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

/// EmailSendEmailParamsFrom is generated.
#[derive(Default)]
pub struct EmailSendEmailParamsFrom {
    /// The address of the sender
    pub address: Val<String>,
    /// The alias of the sender
    pub alias: Val<String>,
    /// The password of the sender
    pub password: Val<String>,
    /// The host of the sender server
    pub host: Val<String>,
    /// The port of the sender server
    pub port: Val<i64>,
}

impl IntoValue for EmailSendEmailParamsFrom {
    fn into_value(self) -> Value {
        fields(vec![("address", self.address.into_value()), ("alias", self.alias.into_value()), ("password", self.password.into_value()), ("host", self.host.into_value()), ("port", self.port.into_value())])
    }
}

impl From<EmailSendEmailParamsFrom> for Val<EmailSendEmailParamsFrom> {
    fn from(x: EmailSendEmailParamsFrom) -> Self {
        as_val(x)
    }
}

/// EmailSendEmailParamsFromRef reads a EmailSendEmailParamsFrom through its fields.
pub struct EmailSendEmailParamsFromRef(pub Ref<EmailSendEmailParamsFrom>);

impl From<Ref<EmailSendEmailParamsFrom>> for EmailSendEmailParamsFromRef {
    fn from(r: Ref<EmailSendEmailParamsFrom>) -> Self {
        EmailSendEmailParamsFromRef(r)
    }
}

impl EmailSendEmailParamsFromRef {
    pub fn address(&self) -> Ref<String> {
        self.0.child("address")
    }
    pub fn alias(&self) -> Ref<String> {
        self.0.child("alias")
    }
    pub fn password(&self) -> Ref<String> {
        self.0.child("password")
    }
    pub fn host(&self) -> Ref<String> {
        self.0.child("host")
    }
    pub fn port(&self) -> Ref<i64> {
        self.0.child("port")
    }
}

/// EmailSendEmailParamsContent is generated.
#[derive(Default)]
pub struct EmailSendEmailParamsContent {
    /// The subject of the email
    pub subject: Val<String>,
    /// The body of the email
    pub body: Val<String>,
}

impl IntoValue for EmailSendEmailParamsContent {
    fn into_value(self) -> Value {
        fields(vec![("subject", self.subject.into_value()), ("body", self.body.into_value())])
    }
}

impl From<EmailSendEmailParamsContent> for Val<EmailSendEmailParamsContent> {
    fn from(x: EmailSendEmailParamsContent) -> Self {
        as_val(x)
    }
}

/// EmailSendEmailParamsContentRef reads a EmailSendEmailParamsContent through its fields.
pub struct EmailSendEmailParamsContentRef(pub Ref<EmailSendEmailParamsContent>);

impl From<Ref<EmailSendEmailParamsContent>> for EmailSendEmailParamsContentRef {
    fn from(r: Ref<EmailSendEmailParamsContent>) -> Self {
        EmailSendEmailParamsContentRef(r)
    }
}

impl EmailSendEmailParamsContentRef {
    pub fn subject(&self) -> Ref<String> {
        self.0.child("subject")
    }
    pub fn body(&self) -> Ref<String> {
        self.0.child("body")
    }
}

/// EmailSendEmailParams is what EmailSendEmail takes.
#[derive(Default)]
pub struct EmailSendEmailParams {
    /// The info of the sender
    pub from: Val<EmailSendEmailParamsFrom>,
    pub to: Val<Vec<Val<String>>>,
    /// The content of the email
    pub content: Val<EmailSendEmailParamsContent>,
}

impl IntoValue for EmailSendEmailParams {
    fn into_value(self) -> Value {
        fields(vec![("from", self.from.into_value()), ("to", self.to.into_value()), ("content", self.content.into_value())])
    }
}

impl From<EmailSendEmailParams> for Val<EmailSendEmailParams> {
    fn from(x: EmailSendEmailParams) -> Self {
        as_val(x)
    }
}

/// EmailSendEmailParamsRef reads a EmailSendEmailParams through its fields.
pub struct EmailSendEmailParamsRef(pub Ref<EmailSendEmailParams>);

impl From<Ref<EmailSendEmailParams>> for EmailSendEmailParamsRef {
    fn from(r: Ref<EmailSendEmailParams>) -> Self {
        EmailSendEmailParamsRef(r)
    }
}

impl EmailSendEmailParamsRef {
    pub fn from(&self) -> EmailSendEmailParamsFromRef {
        EmailSendEmailParamsFromRef(self.0.child("from"))
    }
    pub fn to(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("to")
    }
    pub fn content(&self) -> EmailSendEmailParamsContentRef {
        EmailSendEmailParamsContentRef(self.0.child("content"))
    }
}

/// EmailSendEmailReturns is what EmailSendEmail returns.
#[derive(Default)]
pub struct EmailSendEmailReturns {
}

impl IntoValue for EmailSendEmailReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<EmailSendEmailReturns> for Val<EmailSendEmailReturns> {
    fn from(x: EmailSendEmailReturns) -> Self {
        as_val(x)
    }
}

/// EmailSendEmailReturnsRef reads a EmailSendEmailReturns through its fields.
pub struct EmailSendEmailReturnsRef(pub Ref<EmailSendEmailReturns>);

impl From<Ref<EmailSendEmailReturns>> for EmailSendEmailReturnsRef {
    fn from(r: Ref<EmailSendEmailReturns>) -> Self {
        EmailSendEmailReturnsRef(r)
    }
}

/// The action email.#SendEmail of vela/email.
pub const EMAIL_SEND_EMAIL: Action<EmailSendEmailParams, EmailSendEmailReturns, EmailSendEmailReturnsRef> = Action::new("vela/email", "email.#SendEmail", EmailSendEmailReturnsRef);

/// FleetGetClusterParams is what FleetGetCluster takes.
#[derive(Default)]
pub struct FleetGetClusterParams {
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
}

impl IntoValue for FleetGetClusterParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<FleetGetClusterParams> for Val<FleetGetClusterParams> {
    fn from(x: FleetGetClusterParams) -> Self {
        as_val(x)
    }
}

/// FleetGetClusterParamsRef reads a FleetGetClusterParams through its fields.
pub struct FleetGetClusterParamsRef(pub Ref<FleetGetClusterParams>);

impl From<Ref<FleetGetClusterParams>> for FleetGetClusterParamsRef {
    fn from(r: Ref<FleetGetClusterParams>) -> Self {
        FleetGetClusterParamsRef(r)
    }
}

impl FleetGetClusterParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// FleetGetClusterReturns is what FleetGetCluster returns.
#[derive(Default)]
pub struct FleetGetClusterReturns {
    /// The rest is empty where this is false.
    pub found: Val<bool>,
}

impl IntoValue for FleetGetClusterReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value())])
    }
}

impl From<FleetGetClusterReturns> for Val<FleetGetClusterReturns> {
    fn from(x: FleetGetClusterReturns) -> Self {
        as_val(x)
    }
}

/// FleetGetClusterReturnsRef reads a FleetGetClusterReturns through its fields.
pub struct FleetGetClusterReturnsRef(pub Ref<FleetGetClusterReturns>);

impl From<Ref<FleetGetClusterReturns>> for FleetGetClusterReturnsRef {
    fn from(r: Ref<FleetGetClusterReturns>) -> Self {
        FleetGetClusterReturnsRef(r)
    }
}

impl FleetGetClusterReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action fleet.#GetCluster of vela/fleet.
pub const FLEET_GET_CLUSTER: Action<FleetGetClusterParams, FleetGetClusterReturns, FleetGetClusterReturnsRef> = Action::new("vela/fleet", "fleet.#GetCluster", FleetGetClusterReturnsRef);

/// FleetListClustersParams is what FleetListClusters takes.
#[derive(Default)]
pub struct FleetListClustersParams {
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
    /// All of them, if left out.
    pub labels: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for FleetListClustersParams {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("labels", self.labels.into_value())])
    }
}

impl From<FleetListClustersParams> for Val<FleetListClustersParams> {
    fn from(x: FleetListClustersParams) -> Self {
        as_val(x)
    }
}

/// FleetListClustersParamsRef reads a FleetListClustersParams through its fields.
pub struct FleetListClustersParamsRef(pub Ref<FleetListClustersParams>);

impl From<Ref<FleetListClustersParams>> for FleetListClustersParamsRef {
    fn from(r: Ref<FleetListClustersParams>) -> Self {
        FleetListClustersParamsRef(r)
    }
}

impl FleetListClustersParamsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("labels")
    }
}

/// FleetListClustersReturns is what FleetListClusters returns.
#[derive(Default)]
pub struct FleetListClustersReturns {
    pub clusters: Val<Vec<Val<Value>>>,
}

impl IntoValue for FleetListClustersReturns {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value())])
    }
}

impl From<FleetListClustersReturns> for Val<FleetListClustersReturns> {
    fn from(x: FleetListClustersReturns) -> Self {
        as_val(x)
    }
}

/// FleetListClustersReturnsRef reads a FleetListClustersReturns through its fields.
pub struct FleetListClustersReturnsRef(pub Ref<FleetListClustersReturns>);

impl From<Ref<FleetListClustersReturns>> for FleetListClustersReturnsRef {
    fn from(r: Ref<FleetListClustersReturns>) -> Self {
        FleetListClustersReturnsRef(r)
    }
}

impl FleetListClustersReturnsRef {
    pub fn clusters(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("clusters")
    }
}

/// The action fleet.#ListClusters of vela/fleet.
pub const FLEET_LIST_CLUSTERS: Action<FleetListClustersParams, FleetListClustersReturns, FleetListClustersReturnsRef> = Action::new("vela/fleet", "fleet.#ListClusters", FleetListClustersReturnsRef);

/// FleetGetBlueprintParams is what FleetGetBlueprint takes.
#[derive(Default)]
pub struct FleetGetBlueprintParams {
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
}

impl IntoValue for FleetGetBlueprintParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<FleetGetBlueprintParams> for Val<FleetGetBlueprintParams> {
    fn from(x: FleetGetBlueprintParams) -> Self {
        as_val(x)
    }
}

/// FleetGetBlueprintParamsRef reads a FleetGetBlueprintParams through its fields.
pub struct FleetGetBlueprintParamsRef(pub Ref<FleetGetBlueprintParams>);

impl From<Ref<FleetGetBlueprintParams>> for FleetGetBlueprintParamsRef {
    fn from(r: Ref<FleetGetBlueprintParams>) -> Self {
        FleetGetBlueprintParamsRef(r)
    }
}

impl FleetGetBlueprintParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// FleetGetBlueprintReturnsRevisions is generated.
#[derive(Default)]
pub struct FleetGetBlueprintReturnsRevisions {
    pub name: Val<String>,
    pub version: Val<String>,
}

impl IntoValue for FleetGetBlueprintReturnsRevisions {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("version", self.version.into_value())])
    }
}

impl From<FleetGetBlueprintReturnsRevisions> for Val<FleetGetBlueprintReturnsRevisions> {
    fn from(x: FleetGetBlueprintReturnsRevisions) -> Self {
        as_val(x)
    }
}

/// FleetGetBlueprintReturnsRevisionsRef reads a FleetGetBlueprintReturnsRevisions through its fields.
pub struct FleetGetBlueprintReturnsRevisionsRef(pub Ref<FleetGetBlueprintReturnsRevisions>);

impl From<Ref<FleetGetBlueprintReturnsRevisions>> for FleetGetBlueprintReturnsRevisionsRef {
    fn from(r: Ref<FleetGetBlueprintReturnsRevisions>) -> Self {
        FleetGetBlueprintReturnsRevisionsRef(r)
    }
}

impl FleetGetBlueprintReturnsRevisionsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn version(&self) -> Ref<String> {
        self.0.child("version")
    }
}

/// FleetGetBlueprintReturns is what FleetGetBlueprint returns.
#[derive(Default)]
pub struct FleetGetBlueprintReturns {
    /// The rest is empty where this is false.
    pub found: Val<bool>,
    pub name: Val<String>,
    pub namespace: Val<String>,
    /// The name of the ClusterBlueprintRevision that clusters are given when nothing names another.
    pub latest_revision: Val<String>,
    /// The highest version first.
    pub revisions: Val<Vec<Val<FleetGetBlueprintReturnsRevisions>>>,
}

impl IntoValue for FleetGetBlueprintReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("latestRevision", self.latest_revision.into_value()), ("revisions", self.revisions.into_value())])
    }
}

impl From<FleetGetBlueprintReturns> for Val<FleetGetBlueprintReturns> {
    fn from(x: FleetGetBlueprintReturns) -> Self {
        as_val(x)
    }
}

/// FleetGetBlueprintReturnsRef reads a FleetGetBlueprintReturns through its fields.
pub struct FleetGetBlueprintReturnsRef(pub Ref<FleetGetBlueprintReturns>);

impl From<Ref<FleetGetBlueprintReturns>> for FleetGetBlueprintReturnsRef {
    fn from(r: Ref<FleetGetBlueprintReturns>) -> Self {
        FleetGetBlueprintReturnsRef(r)
    }
}

impl FleetGetBlueprintReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn latest_revision(&self) -> Ref<String> {
        self.0.child("latestRevision")
    }
    pub fn revisions(&self) -> Ref<Vec<Val<FleetGetBlueprintReturnsRevisions>>> {
        self.0.child("revisions")
    }
}

/// The action fleet.#GetBlueprint of vela/fleet.
pub const FLEET_GET_BLUEPRINT: Action<FleetGetBlueprintParams, FleetGetBlueprintReturns, FleetGetBlueprintReturnsRef> = Action::new("vela/fleet", "fleet.#GetBlueprint", FleetGetBlueprintReturnsRef);

/// FleetCurrentRolloutParams is what FleetCurrentRollout takes.
#[derive(Default)]
pub struct FleetCurrentRolloutParams {
}

impl IntoValue for FleetCurrentRolloutParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<FleetCurrentRolloutParams> for Val<FleetCurrentRolloutParams> {
    fn from(x: FleetCurrentRolloutParams) -> Self {
        as_val(x)
    }
}

/// FleetCurrentRolloutParamsRef reads a FleetCurrentRolloutParams through its fields.
pub struct FleetCurrentRolloutParamsRef(pub Ref<FleetCurrentRolloutParams>);

impl From<Ref<FleetCurrentRolloutParams>> for FleetCurrentRolloutParamsRef {
    fn from(r: Ref<FleetCurrentRolloutParams>) -> Self {
        FleetCurrentRolloutParamsRef(r)
    }
}

/// FleetCurrentRolloutReturns is what FleetCurrentRollout returns.
#[derive(Default)]
pub struct FleetCurrentRolloutReturns {
}

impl IntoValue for FleetCurrentRolloutReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<FleetCurrentRolloutReturns> for Val<FleetCurrentRolloutReturns> {
    fn from(x: FleetCurrentRolloutReturns) -> Self {
        as_val(x)
    }
}

/// FleetCurrentRolloutReturnsRef reads a FleetCurrentRolloutReturns through its fields.
pub struct FleetCurrentRolloutReturnsRef(pub Ref<FleetCurrentRolloutReturns>);

impl From<Ref<FleetCurrentRolloutReturns>> for FleetCurrentRolloutReturnsRef {
    fn from(r: Ref<FleetCurrentRolloutReturns>) -> Self {
        FleetCurrentRolloutReturnsRef(r)
    }
}

/// The action fleet.#CurrentRollout of vela/fleet.
pub const FLEET_CURRENT_ROLLOUT: Action<FleetCurrentRolloutParams, FleetCurrentRolloutReturns, FleetCurrentRolloutReturnsRef> = Action::new("vela/fleet", "fleet.#CurrentRollout", FleetCurrentRolloutReturnsRef);

/// FleetSelectClustersParams is what FleetSelectClusters takes.
#[derive(Default)]
pub struct FleetSelectClustersParams {
    /// The labels of the clusters to take. Every cluster no step before it has, if left out.
    pub match_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// How many to take at most.
    pub max_clusters: Val<i64>,
}

impl IntoValue for FleetSelectClustersParams {
    fn into_value(self) -> Value {
        fields(vec![("matchLabels", self.match_labels.into_value()), ("maxClusters", self.max_clusters.into_value())])
    }
}

impl From<FleetSelectClustersParams> for Val<FleetSelectClustersParams> {
    fn from(x: FleetSelectClustersParams) -> Self {
        as_val(x)
    }
}

/// FleetSelectClustersParamsRef reads a FleetSelectClustersParams through its fields.
pub struct FleetSelectClustersParamsRef(pub Ref<FleetSelectClustersParams>);

impl From<Ref<FleetSelectClustersParams>> for FleetSelectClustersParamsRef {
    fn from(r: Ref<FleetSelectClustersParams>) -> Self {
        FleetSelectClustersParamsRef(r)
    }
}

impl FleetSelectClustersParamsRef {
    pub fn match_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("matchLabels")
    }
    pub fn max_clusters(&self) -> Ref<i64> {
        self.0.child("maxClusters")
    }
}

/// FleetSelectClustersReturns is what FleetSelectClusters returns.
#[derive(Default)]
pub struct FleetSelectClustersReturns {
}

impl IntoValue for FleetSelectClustersReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<FleetSelectClustersReturns> for Val<FleetSelectClustersReturns> {
    fn from(x: FleetSelectClustersReturns) -> Self {
        as_val(x)
    }
}

/// FleetSelectClustersReturnsRef reads a FleetSelectClustersReturns through its fields.
pub struct FleetSelectClustersReturnsRef(pub Ref<FleetSelectClustersReturns>);

impl From<Ref<FleetSelectClustersReturns>> for FleetSelectClustersReturnsRef {
    fn from(r: Ref<FleetSelectClustersReturns>) -> Self {
        FleetSelectClustersReturnsRef(r)
    }
}

/// The action fleet.#SelectClusters of vela/fleet.
pub const FLEET_SELECT_CLUSTERS: Action<FleetSelectClustersParams, FleetSelectClustersReturns, FleetSelectClustersReturnsRef> = Action::new("vela/fleet", "fleet.#SelectClusters", FleetSelectClustersReturnsRef);

/// FleetMoveClustersParams is what FleetMoveClusters takes.
#[derive(Default)]
pub struct FleetMoveClustersParams {
    /// Their names, such as #SelectClusters returns.
    pub clusters: Val<Vec<Val<String>>>,
    /// How long each may wait for the clusters it requires. 10m, if left out.
    pub timeout: Val<String>,
}

impl IntoValue for FleetMoveClustersParams {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value()), ("timeout", self.timeout.into_value())])
    }
}

impl From<FleetMoveClustersParams> for Val<FleetMoveClustersParams> {
    fn from(x: FleetMoveClustersParams) -> Self {
        as_val(x)
    }
}

/// FleetMoveClustersParamsRef reads a FleetMoveClustersParams through its fields.
pub struct FleetMoveClustersParamsRef(pub Ref<FleetMoveClustersParams>);

impl From<Ref<FleetMoveClustersParams>> for FleetMoveClustersParamsRef {
    fn from(r: Ref<FleetMoveClustersParams>) -> Self {
        FleetMoveClustersParamsRef(r)
    }
}

impl FleetMoveClustersParamsRef {
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
    pub fn timeout(&self) -> Ref<String> {
        self.0.child("timeout")
    }
}

/// FleetMoveClustersReturns is what FleetMoveClusters returns.
#[derive(Default)]
pub struct FleetMoveClustersReturns {
}

impl IntoValue for FleetMoveClustersReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<FleetMoveClustersReturns> for Val<FleetMoveClustersReturns> {
    fn from(x: FleetMoveClustersReturns) -> Self {
        as_val(x)
    }
}

/// FleetMoveClustersReturnsRef reads a FleetMoveClustersReturns through its fields.
pub struct FleetMoveClustersReturnsRef(pub Ref<FleetMoveClustersReturns>);

impl From<Ref<FleetMoveClustersReturns>> for FleetMoveClustersReturnsRef {
    fn from(r: Ref<FleetMoveClustersReturns>) -> Self {
        FleetMoveClustersReturnsRef(r)
    }
}

/// The action fleet.#MoveClusters of vela/fleet.
pub const FLEET_MOVE_CLUSTERS: Action<FleetMoveClustersParams, FleetMoveClustersReturns, FleetMoveClustersReturnsRef> = Action::new("vela/fleet", "fleet.#MoveClusters", FleetMoveClustersReturnsRef);

/// FleetWaitClustersParams is what FleetWaitClusters takes.
#[derive(Default)]
pub struct FleetWaitClustersParams {
    /// Their names. Every cluster the rollout moved, if left out.
    pub clusters: Val<Vec<Val<String>>>,
    /// How long each has to be healthy, such as 10m, from when it was moved.
    pub timeout: Val<String>,
    /// How long each has to stay healthy, such as 5m.
    pub healthy_for: Val<String>,
}

impl IntoValue for FleetWaitClustersParams {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value()), ("timeout", self.timeout.into_value()), ("healthyFor", self.healthy_for.into_value())])
    }
}

impl From<FleetWaitClustersParams> for Val<FleetWaitClustersParams> {
    fn from(x: FleetWaitClustersParams) -> Self {
        as_val(x)
    }
}

/// FleetWaitClustersParamsRef reads a FleetWaitClustersParams through its fields.
pub struct FleetWaitClustersParamsRef(pub Ref<FleetWaitClustersParams>);

impl From<Ref<FleetWaitClustersParams>> for FleetWaitClustersParamsRef {
    fn from(r: Ref<FleetWaitClustersParams>) -> Self {
        FleetWaitClustersParamsRef(r)
    }
}

impl FleetWaitClustersParamsRef {
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
    pub fn timeout(&self) -> Ref<String> {
        self.0.child("timeout")
    }
    pub fn healthy_for(&self) -> Ref<String> {
        self.0.child("healthyFor")
    }
}

/// FleetWaitClustersReturns is what FleetWaitClusters returns.
#[derive(Default)]
pub struct FleetWaitClustersReturns {
}

impl IntoValue for FleetWaitClustersReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<FleetWaitClustersReturns> for Val<FleetWaitClustersReturns> {
    fn from(x: FleetWaitClustersReturns) -> Self {
        as_val(x)
    }
}

/// FleetWaitClustersReturnsRef reads a FleetWaitClustersReturns through its fields.
pub struct FleetWaitClustersReturnsRef(pub Ref<FleetWaitClustersReturns>);

impl From<Ref<FleetWaitClustersReturns>> for FleetWaitClustersReturnsRef {
    fn from(r: Ref<FleetWaitClustersReturns>) -> Self {
        FleetWaitClustersReturnsRef(r)
    }
}

/// The action fleet.#WaitClusters of vela/fleet.
pub const FLEET_WAIT_CLUSTERS: Action<FleetWaitClustersParams, FleetWaitClustersReturns, FleetWaitClustersReturnsRef> = Action::new("vela/fleet", "fleet.#WaitClusters", FleetWaitClustersReturnsRef);

/// FleetRollClustersParams is what FleetRollClusters takes.
#[derive(Default)]
pub struct FleetRollClustersParams {
    /// The labels of the clusters to move. Every cluster no step before it has, if left out.
    pub match_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// How many to move at most.
    pub max_clusters: Val<i64>,
    /// How many are on their way at a time. All of them, if left out.
    pub batch_size: Val<i64>,
    /// How long each has to be healthy, such as 10m, from when it was moved.
    pub timeout: Val<String>,
    /// How long each has to stay healthy, such as 5m.
    pub healthy_for: Val<String>,
}

impl IntoValue for FleetRollClustersParams {
    fn into_value(self) -> Value {
        fields(vec![("matchLabels", self.match_labels.into_value()), ("maxClusters", self.max_clusters.into_value()), ("batchSize", self.batch_size.into_value()), ("timeout", self.timeout.into_value()), ("healthyFor", self.healthy_for.into_value())])
    }
}

impl From<FleetRollClustersParams> for Val<FleetRollClustersParams> {
    fn from(x: FleetRollClustersParams) -> Self {
        as_val(x)
    }
}

/// FleetRollClustersParamsRef reads a FleetRollClustersParams through its fields.
pub struct FleetRollClustersParamsRef(pub Ref<FleetRollClustersParams>);

impl From<Ref<FleetRollClustersParams>> for FleetRollClustersParamsRef {
    fn from(r: Ref<FleetRollClustersParams>) -> Self {
        FleetRollClustersParamsRef(r)
    }
}

impl FleetRollClustersParamsRef {
    pub fn match_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("matchLabels")
    }
    pub fn max_clusters(&self) -> Ref<i64> {
        self.0.child("maxClusters")
    }
    pub fn batch_size(&self) -> Ref<i64> {
        self.0.child("batchSize")
    }
    pub fn timeout(&self) -> Ref<String> {
        self.0.child("timeout")
    }
    pub fn healthy_for(&self) -> Ref<String> {
        self.0.child("healthyFor")
    }
}

/// FleetRollClustersReturns is what FleetRollClusters returns.
#[derive(Default)]
pub struct FleetRollClustersReturns {
}

impl IntoValue for FleetRollClustersReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<FleetRollClustersReturns> for Val<FleetRollClustersReturns> {
    fn from(x: FleetRollClustersReturns) -> Self {
        as_val(x)
    }
}

/// FleetRollClustersReturnsRef reads a FleetRollClustersReturns through its fields.
pub struct FleetRollClustersReturnsRef(pub Ref<FleetRollClustersReturns>);

impl From<Ref<FleetRollClustersReturns>> for FleetRollClustersReturnsRef {
    fn from(r: Ref<FleetRollClustersReturns>) -> Self {
        FleetRollClustersReturnsRef(r)
    }
}

/// The action fleet.#RollClusters of vela/fleet.
pub const FLEET_ROLL_CLUSTERS: Action<FleetRollClustersParams, FleetRollClustersReturns, FleetRollClustersReturnsRef> = Action::new("vela/fleet", "fleet.#RollClusters", FleetRollClustersReturnsRef);

/// FleetUndoRolloutParams is what FleetUndoRollout takes.
#[derive(Default)]
pub struct FleetUndoRolloutParams {
    /// Their names. Every cluster the rollout moved, if left out.
    pub clusters: Val<Vec<Val<String>>>,
    /// How long each has to be healthy again, such as 10m.
    pub timeout: Val<String>,
}

impl IntoValue for FleetUndoRolloutParams {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value()), ("timeout", self.timeout.into_value())])
    }
}

impl From<FleetUndoRolloutParams> for Val<FleetUndoRolloutParams> {
    fn from(x: FleetUndoRolloutParams) -> Self {
        as_val(x)
    }
}

/// FleetUndoRolloutParamsRef reads a FleetUndoRolloutParams through its fields.
pub struct FleetUndoRolloutParamsRef(pub Ref<FleetUndoRolloutParams>);

impl From<Ref<FleetUndoRolloutParams>> for FleetUndoRolloutParamsRef {
    fn from(r: Ref<FleetUndoRolloutParams>) -> Self {
        FleetUndoRolloutParamsRef(r)
    }
}

impl FleetUndoRolloutParamsRef {
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
    pub fn timeout(&self) -> Ref<String> {
        self.0.child("timeout")
    }
}

/// FleetUndoRolloutReturns is what FleetUndoRollout returns.
#[derive(Default)]
pub struct FleetUndoRolloutReturns {
}

impl IntoValue for FleetUndoRolloutReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<FleetUndoRolloutReturns> for Val<FleetUndoRolloutReturns> {
    fn from(x: FleetUndoRolloutReturns) -> Self {
        as_val(x)
    }
}

/// FleetUndoRolloutReturnsRef reads a FleetUndoRolloutReturns through its fields.
pub struct FleetUndoRolloutReturnsRef(pub Ref<FleetUndoRolloutReturns>);

impl From<Ref<FleetUndoRolloutReturns>> for FleetUndoRolloutReturnsRef {
    fn from(r: Ref<FleetUndoRolloutReturns>) -> Self {
        FleetUndoRolloutReturnsRef(r)
    }
}

/// The action fleet.#UndoRollout of vela/fleet.
pub const FLEET_UNDO_ROLLOUT: Action<FleetUndoRolloutParams, FleetUndoRolloutReturns, FleetUndoRolloutReturnsRef> = Action::new("vela/fleet", "fleet.#UndoRollout", FleetUndoRolloutReturnsRef);

/// FleetStartRolloutParams is what FleetStartRollout takes.
#[derive(Default)]
pub struct FleetStartRolloutParams {
    /// Of the ClusterRollout. If left out, it is made of the workflow's name and the run of the step, so a step that starts more than one has to name them. In a step of a ClusterRollout it is made of what is asked too, so none has to be named.
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
    /// The ClusterBlueprint whose clusters move.
    pub blueprint: Val<String>,
    /// The ClusterBlueprintRevision they move to. The newest published, if left out.
    pub revision: Val<String>,
    /// The ClusterRolloutStrategy it goes by. Every cluster at once, if left out.
    pub strategy: Val<String>,
    /// The labels of the clusters to move. All that follow the blueprint, if left out.
    pub match_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// Whether it may take a cluster out of the versions that other clusters require of it.
    pub break_requirements: Val<bool>,
}

impl IntoValue for FleetStartRolloutParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("blueprint", self.blueprint.into_value()), ("revision", self.revision.into_value()), ("strategy", self.strategy.into_value()), ("matchLabels", self.match_labels.into_value()), ("breakRequirements", self.break_requirements.into_value())])
    }
}

impl From<FleetStartRolloutParams> for Val<FleetStartRolloutParams> {
    fn from(x: FleetStartRolloutParams) -> Self {
        as_val(x)
    }
}

/// FleetStartRolloutParamsRef reads a FleetStartRolloutParams through its fields.
pub struct FleetStartRolloutParamsRef(pub Ref<FleetStartRolloutParams>);

impl From<Ref<FleetStartRolloutParams>> for FleetStartRolloutParamsRef {
    fn from(r: Ref<FleetStartRolloutParams>) -> Self {
        FleetStartRolloutParamsRef(r)
    }
}

impl FleetStartRolloutParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn blueprint(&self) -> Ref<String> {
        self.0.child("blueprint")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn strategy(&self) -> Ref<String> {
        self.0.child("strategy")
    }
    pub fn match_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("matchLabels")
    }
    pub fn break_requirements(&self) -> Ref<bool> {
        self.0.child("breakRequirements")
    }
}

/// FleetStartRolloutReturns is what FleetStartRollout returns.
#[derive(Default)]
pub struct FleetStartRolloutReturns {
    pub name: Val<String>,
    pub namespace: Val<String>,
}

impl IntoValue for FleetStartRolloutReturns {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<FleetStartRolloutReturns> for Val<FleetStartRolloutReturns> {
    fn from(x: FleetStartRolloutReturns) -> Self {
        as_val(x)
    }
}

/// FleetStartRolloutReturnsRef reads a FleetStartRolloutReturns through its fields.
pub struct FleetStartRolloutReturnsRef(pub Ref<FleetStartRolloutReturns>);

impl From<Ref<FleetStartRolloutReturns>> for FleetStartRolloutReturnsRef {
    fn from(r: Ref<FleetStartRolloutReturns>) -> Self {
        FleetStartRolloutReturnsRef(r)
    }
}

impl FleetStartRolloutReturnsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// The action fleet.#StartRollout of vela/fleet.
pub const FLEET_START_ROLLOUT: Action<FleetStartRolloutParams, FleetStartRolloutReturns, FleetStartRolloutReturnsRef> = Action::new("vela/fleet", "fleet.#StartRollout", FleetStartRolloutReturnsRef);

/// FleetGetRolloutParams is what FleetGetRollout takes.
#[derive(Default)]
pub struct FleetGetRolloutParams {
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
}

impl IntoValue for FleetGetRolloutParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<FleetGetRolloutParams> for Val<FleetGetRolloutParams> {
    fn from(x: FleetGetRolloutParams) -> Self {
        as_val(x)
    }
}

/// FleetGetRolloutParamsRef reads a FleetGetRolloutParams through its fields.
pub struct FleetGetRolloutParamsRef(pub Ref<FleetGetRolloutParams>);

impl From<Ref<FleetGetRolloutParams>> for FleetGetRolloutParamsRef {
    fn from(r: Ref<FleetGetRolloutParams>) -> Self {
        FleetGetRolloutParamsRef(r)
    }
}

impl FleetGetRolloutParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// FleetGetRolloutReturns is what FleetGetRollout returns.
#[derive(Default)]
pub struct FleetGetRolloutReturns {
    /// The rest is empty where this is false.
    pub found: Val<bool>,
    /// Whether it has ended.
    pub over: Val<bool>,
}

impl IntoValue for FleetGetRolloutReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("over", self.over.into_value())])
    }
}

impl From<FleetGetRolloutReturns> for Val<FleetGetRolloutReturns> {
    fn from(x: FleetGetRolloutReturns) -> Self {
        as_val(x)
    }
}

/// FleetGetRolloutReturnsRef reads a FleetGetRolloutReturns through its fields.
pub struct FleetGetRolloutReturnsRef(pub Ref<FleetGetRolloutReturns>);

impl From<Ref<FleetGetRolloutReturns>> for FleetGetRolloutReturnsRef {
    fn from(r: Ref<FleetGetRolloutReturns>) -> Self {
        FleetGetRolloutReturnsRef(r)
    }
}

impl FleetGetRolloutReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn over(&self) -> Ref<bool> {
        self.0.child("over")
    }
}

/// The action fleet.#GetRollout of vela/fleet.
pub const FLEET_GET_ROLLOUT: Action<FleetGetRolloutParams, FleetGetRolloutReturns, FleetGetRolloutReturnsRef> = Action::new("vela/fleet", "fleet.#GetRollout", FleetGetRolloutReturnsRef);

/// FleetWaitRolloutParams is what FleetWaitRollout takes.
#[derive(Default)]
pub struct FleetWaitRolloutParams {
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
}

impl IntoValue for FleetWaitRolloutParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<FleetWaitRolloutParams> for Val<FleetWaitRolloutParams> {
    fn from(x: FleetWaitRolloutParams) -> Self {
        as_val(x)
    }
}

/// FleetWaitRolloutParamsRef reads a FleetWaitRolloutParams through its fields.
pub struct FleetWaitRolloutParamsRef(pub Ref<FleetWaitRolloutParams>);

impl From<Ref<FleetWaitRolloutParams>> for FleetWaitRolloutParamsRef {
    fn from(r: Ref<FleetWaitRolloutParams>) -> Self {
        FleetWaitRolloutParamsRef(r)
    }
}

impl FleetWaitRolloutParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// FleetWaitRolloutReturns is what FleetWaitRollout returns.
#[derive(Default)]
pub struct FleetWaitRolloutReturns {
    pub found: Val<bool>,
    pub over: Val<bool>,
}

impl IntoValue for FleetWaitRolloutReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("over", self.over.into_value())])
    }
}

impl From<FleetWaitRolloutReturns> for Val<FleetWaitRolloutReturns> {
    fn from(x: FleetWaitRolloutReturns) -> Self {
        as_val(x)
    }
}

/// FleetWaitRolloutReturnsRef reads a FleetWaitRolloutReturns through its fields.
pub struct FleetWaitRolloutReturnsRef(pub Ref<FleetWaitRolloutReturns>);

impl From<Ref<FleetWaitRolloutReturns>> for FleetWaitRolloutReturnsRef {
    fn from(r: Ref<FleetWaitRolloutReturns>) -> Self {
        FleetWaitRolloutReturnsRef(r)
    }
}

impl FleetWaitRolloutReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn over(&self) -> Ref<bool> {
        self.0.child("over")
    }
}

/// The action fleet.#WaitRollout of vela/fleet.
pub const FLEET_WAIT_ROLLOUT: Action<FleetWaitRolloutParams, FleetWaitRolloutReturns, FleetWaitRolloutReturnsRef> = Action::new("vela/fleet", "fleet.#WaitRollout", FleetWaitRolloutReturnsRef);

/// FleetRunRolloutParams is what FleetRunRollout takes.
#[derive(Default)]
pub struct FleetRunRolloutParams {
    /// Of the ClusterRollout. If left out, it is made of the workflow's name and the run of the step, so a step that starts more than one has to name them. In a step of a ClusterRollout it is made of what is asked too, so none has to be named.
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
    /// The ClusterBlueprint whose clusters move.
    pub blueprint: Val<String>,
    /// The ClusterBlueprintRevision they move to. The newest published, if left out.
    pub revision: Val<String>,
    /// The ClusterRolloutStrategy it goes by. Every cluster at once, if left out.
    pub strategy: Val<String>,
    /// The labels of the clusters to move. All that follow the blueprint, if left out.
    pub match_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// Whether it may take a cluster out of the versions that other clusters require of it.
    pub break_requirements: Val<bool>,
}

impl IntoValue for FleetRunRolloutParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("blueprint", self.blueprint.into_value()), ("revision", self.revision.into_value()), ("strategy", self.strategy.into_value()), ("matchLabels", self.match_labels.into_value()), ("breakRequirements", self.break_requirements.into_value())])
    }
}

impl From<FleetRunRolloutParams> for Val<FleetRunRolloutParams> {
    fn from(x: FleetRunRolloutParams) -> Self {
        as_val(x)
    }
}

/// FleetRunRolloutParamsRef reads a FleetRunRolloutParams through its fields.
pub struct FleetRunRolloutParamsRef(pub Ref<FleetRunRolloutParams>);

impl From<Ref<FleetRunRolloutParams>> for FleetRunRolloutParamsRef {
    fn from(r: Ref<FleetRunRolloutParams>) -> Self {
        FleetRunRolloutParamsRef(r)
    }
}

impl FleetRunRolloutParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn blueprint(&self) -> Ref<String> {
        self.0.child("blueprint")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn strategy(&self) -> Ref<String> {
        self.0.child("strategy")
    }
    pub fn match_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("matchLabels")
    }
    pub fn break_requirements(&self) -> Ref<bool> {
        self.0.child("breakRequirements")
    }
}

/// FleetRunRolloutReturns is what FleetRunRollout returns.
#[derive(Default)]
pub struct FleetRunRolloutReturns {
    pub found: Val<bool>,
    pub over: Val<bool>,
}

impl IntoValue for FleetRunRolloutReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("over", self.over.into_value())])
    }
}

impl From<FleetRunRolloutReturns> for Val<FleetRunRolloutReturns> {
    fn from(x: FleetRunRolloutReturns) -> Self {
        as_val(x)
    }
}

/// FleetRunRolloutReturnsRef reads a FleetRunRolloutReturns through its fields.
pub struct FleetRunRolloutReturnsRef(pub Ref<FleetRunRolloutReturns>);

impl From<Ref<FleetRunRolloutReturns>> for FleetRunRolloutReturnsRef {
    fn from(r: Ref<FleetRunRolloutReturns>) -> Self {
        FleetRunRolloutReturnsRef(r)
    }
}

impl FleetRunRolloutReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn over(&self) -> Ref<bool> {
        self.0.child("over")
    }
}

/// The action fleet.#RunRollout of vela/fleet.
pub const FLEET_RUN_ROLLOUT: Action<FleetRunRolloutParams, FleetRunRolloutReturns, FleetRunRolloutReturnsRef> = Action::new("vela/fleet", "fleet.#RunRollout", FleetRunRolloutReturnsRef);

/// FleetGetPoolParams is what FleetGetPool takes.
#[derive(Default)]
pub struct FleetGetPoolParams {
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
}

impl IntoValue for FleetGetPoolParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<FleetGetPoolParams> for Val<FleetGetPoolParams> {
    fn from(x: FleetGetPoolParams) -> Self {
        as_val(x)
    }
}

/// FleetGetPoolParamsRef reads a FleetGetPoolParams through its fields.
pub struct FleetGetPoolParamsRef(pub Ref<FleetGetPoolParams>);

impl From<Ref<FleetGetPoolParams>> for FleetGetPoolParamsRef {
    fn from(r: Ref<FleetGetPoolParams>) -> Self {
        FleetGetPoolParamsRef(r)
    }
}

impl FleetGetPoolParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// FleetGetPoolReturns is what FleetGetPool returns.
#[derive(Default)]
pub struct FleetGetPoolReturns {
    /// The rest is empty where this is false.
    pub found: Val<bool>,
}

impl IntoValue for FleetGetPoolReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value())])
    }
}

impl From<FleetGetPoolReturns> for Val<FleetGetPoolReturns> {
    fn from(x: FleetGetPoolReturns) -> Self {
        as_val(x)
    }
}

/// FleetGetPoolReturnsRef reads a FleetGetPoolReturns through its fields.
pub struct FleetGetPoolReturnsRef(pub Ref<FleetGetPoolReturns>);

impl From<Ref<FleetGetPoolReturns>> for FleetGetPoolReturnsRef {
    fn from(r: Ref<FleetGetPoolReturns>) -> Self {
        FleetGetPoolReturnsRef(r)
    }
}

impl FleetGetPoolReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action fleet.#GetPool of vela/fleet.
pub const FLEET_GET_POOL: Action<FleetGetPoolParams, FleetGetPoolReturns, FleetGetPoolReturnsRef> = Action::new("vela/fleet", "fleet.#GetPool", FleetGetPoolReturnsRef);

/// FleetListPoolsParams is what FleetListPools takes.
#[derive(Default)]
pub struct FleetListPoolsParams {
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
    /// All of them, if left out.
    pub labels: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for FleetListPoolsParams {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("labels", self.labels.into_value())])
    }
}

impl From<FleetListPoolsParams> for Val<FleetListPoolsParams> {
    fn from(x: FleetListPoolsParams) -> Self {
        as_val(x)
    }
}

/// FleetListPoolsParamsRef reads a FleetListPoolsParams through its fields.
pub struct FleetListPoolsParamsRef(pub Ref<FleetListPoolsParams>);

impl From<Ref<FleetListPoolsParams>> for FleetListPoolsParamsRef {
    fn from(r: Ref<FleetListPoolsParams>) -> Self {
        FleetListPoolsParamsRef(r)
    }
}

impl FleetListPoolsParamsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("labels")
    }
}

/// FleetListPoolsReturns is what FleetListPools returns.
#[derive(Default)]
pub struct FleetListPoolsReturns {
    pub pools: Val<Vec<Val<Value>>>,
}

impl IntoValue for FleetListPoolsReturns {
    fn into_value(self) -> Value {
        fields(vec![("pools", self.pools.into_value())])
    }
}

impl From<FleetListPoolsReturns> for Val<FleetListPoolsReturns> {
    fn from(x: FleetListPoolsReturns) -> Self {
        as_val(x)
    }
}

/// FleetListPoolsReturnsRef reads a FleetListPoolsReturns through its fields.
pub struct FleetListPoolsReturnsRef(pub Ref<FleetListPoolsReturns>);

impl From<Ref<FleetListPoolsReturns>> for FleetListPoolsReturnsRef {
    fn from(r: Ref<FleetListPoolsReturns>) -> Self {
        FleetListPoolsReturnsRef(r)
    }
}

impl FleetListPoolsReturnsRef {
    pub fn pools(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("pools")
    }
}

/// The action fleet.#ListPools of vela/fleet.
pub const FLEET_LIST_POOLS: Action<FleetListPoolsParams, FleetListPoolsReturns, FleetListPoolsReturnsRef> = Action::new("vela/fleet", "fleet.#ListPools", FleetListPoolsReturnsRef);

/// FleetScalePoolParams is what FleetScalePool takes.
#[derive(Default)]
pub struct FleetScalePoolParams {
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
    pub replicas: Val<i64>,
}

impl IntoValue for FleetScalePoolParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("replicas", self.replicas.into_value())])
    }
}

impl From<FleetScalePoolParams> for Val<FleetScalePoolParams> {
    fn from(x: FleetScalePoolParams) -> Self {
        as_val(x)
    }
}

/// FleetScalePoolParamsRef reads a FleetScalePoolParams through its fields.
pub struct FleetScalePoolParamsRef(pub Ref<FleetScalePoolParams>);

impl From<Ref<FleetScalePoolParams>> for FleetScalePoolParamsRef {
    fn from(r: Ref<FleetScalePoolParams>) -> Self {
        FleetScalePoolParamsRef(r)
    }
}

impl FleetScalePoolParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn replicas(&self) -> Ref<i64> {
        self.0.child("replicas")
    }
}

/// FleetScalePoolReturns is what FleetScalePool returns.
#[derive(Default)]
pub struct FleetScalePoolReturns {
    pub found: Val<bool>,
}

impl IntoValue for FleetScalePoolReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value())])
    }
}

impl From<FleetScalePoolReturns> for Val<FleetScalePoolReturns> {
    fn from(x: FleetScalePoolReturns) -> Self {
        as_val(x)
    }
}

/// FleetScalePoolReturnsRef reads a FleetScalePoolReturns through its fields.
pub struct FleetScalePoolReturnsRef(pub Ref<FleetScalePoolReturns>);

impl From<Ref<FleetScalePoolReturns>> for FleetScalePoolReturnsRef {
    fn from(r: Ref<FleetScalePoolReturns>) -> Self {
        FleetScalePoolReturnsRef(r)
    }
}

impl FleetScalePoolReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action fleet.#ScalePool of vela/fleet.
pub const FLEET_SCALE_POOL: Action<FleetScalePoolParams, FleetScalePoolReturns, FleetScalePoolReturnsRef> = Action::new("vela/fleet", "fleet.#ScalePool", FleetScalePoolReturnsRef);

/// FleetWaitPoolParams is what FleetWaitPool takes.
#[derive(Default)]
pub struct FleetWaitPoolParams {
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
}

impl IntoValue for FleetWaitPoolParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<FleetWaitPoolParams> for Val<FleetWaitPoolParams> {
    fn from(x: FleetWaitPoolParams) -> Self {
        as_val(x)
    }
}

/// FleetWaitPoolParamsRef reads a FleetWaitPoolParams through its fields.
pub struct FleetWaitPoolParamsRef(pub Ref<FleetWaitPoolParams>);

impl From<Ref<FleetWaitPoolParams>> for FleetWaitPoolParamsRef {
    fn from(r: Ref<FleetWaitPoolParams>) -> Self {
        FleetWaitPoolParamsRef(r)
    }
}

impl FleetWaitPoolParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// FleetWaitPoolReturns is what FleetWaitPool returns.
#[derive(Default)]
pub struct FleetWaitPoolReturns {
    pub found: Val<bool>,
}

impl IntoValue for FleetWaitPoolReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value())])
    }
}

impl From<FleetWaitPoolReturns> for Val<FleetWaitPoolReturns> {
    fn from(x: FleetWaitPoolReturns) -> Self {
        as_val(x)
    }
}

/// FleetWaitPoolReturnsRef reads a FleetWaitPoolReturns through its fields.
pub struct FleetWaitPoolReturnsRef(pub Ref<FleetWaitPoolReturns>);

impl From<Ref<FleetWaitPoolReturns>> for FleetWaitPoolReturnsRef {
    fn from(r: Ref<FleetWaitPoolReturns>) -> Self {
        FleetWaitPoolReturnsRef(r)
    }
}

impl FleetWaitPoolReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action fleet.#WaitPool of vela/fleet.
pub const FLEET_WAIT_POOL: Action<FleetWaitPoolParams, FleetWaitPoolReturns, FleetWaitPoolReturnsRef> = Action::new("vela/fleet", "fleet.#WaitPool", FleetWaitPoolReturnsRef);

/// FleetScalePoolAndWaitParams is what FleetScalePoolAndWait takes.
#[derive(Default)]
pub struct FleetScalePoolAndWaitParams {
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
    pub replicas: Val<i64>,
}

impl IntoValue for FleetScalePoolAndWaitParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("replicas", self.replicas.into_value())])
    }
}

impl From<FleetScalePoolAndWaitParams> for Val<FleetScalePoolAndWaitParams> {
    fn from(x: FleetScalePoolAndWaitParams) -> Self {
        as_val(x)
    }
}

/// FleetScalePoolAndWaitParamsRef reads a FleetScalePoolAndWaitParams through its fields.
pub struct FleetScalePoolAndWaitParamsRef(pub Ref<FleetScalePoolAndWaitParams>);

impl From<Ref<FleetScalePoolAndWaitParams>> for FleetScalePoolAndWaitParamsRef {
    fn from(r: Ref<FleetScalePoolAndWaitParams>) -> Self {
        FleetScalePoolAndWaitParamsRef(r)
    }
}

impl FleetScalePoolAndWaitParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn replicas(&self) -> Ref<i64> {
        self.0.child("replicas")
    }
}

/// FleetScalePoolAndWaitReturns is what FleetScalePoolAndWait returns.
#[derive(Default)]
pub struct FleetScalePoolAndWaitReturns {
    pub found: Val<bool>,
}

impl IntoValue for FleetScalePoolAndWaitReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value())])
    }
}

impl From<FleetScalePoolAndWaitReturns> for Val<FleetScalePoolAndWaitReturns> {
    fn from(x: FleetScalePoolAndWaitReturns) -> Self {
        as_val(x)
    }
}

/// FleetScalePoolAndWaitReturnsRef reads a FleetScalePoolAndWaitReturns through its fields.
pub struct FleetScalePoolAndWaitReturnsRef(pub Ref<FleetScalePoolAndWaitReturns>);

impl From<Ref<FleetScalePoolAndWaitReturns>> for FleetScalePoolAndWaitReturnsRef {
    fn from(r: Ref<FleetScalePoolAndWaitReturns>) -> Self {
        FleetScalePoolAndWaitReturnsRef(r)
    }
}

impl FleetScalePoolAndWaitReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
}

/// The action fleet.#ScalePoolAndWait of vela/fleet.
pub const FLEET_SCALE_POOL_AND_WAIT: Action<FleetScalePoolAndWaitParams, FleetScalePoolAndWaitReturns, FleetScalePoolAndWaitReturnsRef> = Action::new("vela/fleet", "fleet.#ScalePoolAndWait", FleetScalePoolAndWaitReturnsRef);

/// FleetReplaceMemberParams is what FleetReplaceMember takes.
#[derive(Default)]
pub struct FleetReplaceMemberParams {
    /// Of the ClusterPool.
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
    /// The member by its name, or else by its number. Give one of the two.
    pub member: Val<String>,
    pub index: Val<i64>,
}

impl IntoValue for FleetReplaceMemberParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("member", self.member.into_value()), ("index", self.index.into_value())])
    }
}

impl From<FleetReplaceMemberParams> for Val<FleetReplaceMemberParams> {
    fn from(x: FleetReplaceMemberParams) -> Self {
        as_val(x)
    }
}

/// FleetReplaceMemberParamsRef reads a FleetReplaceMemberParams through its fields.
pub struct FleetReplaceMemberParamsRef(pub Ref<FleetReplaceMemberParams>);

impl From<Ref<FleetReplaceMemberParams>> for FleetReplaceMemberParamsRef {
    fn from(r: Ref<FleetReplaceMemberParams>) -> Self {
        FleetReplaceMemberParamsRef(r)
    }
}

impl FleetReplaceMemberParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn member(&self) -> Ref<String> {
        self.0.child("member")
    }
    pub fn index(&self) -> Ref<i64> {
        self.0.child("index")
    }
}

/// FleetReplaceMemberReturns is what FleetReplaceMember returns.
#[derive(Default)]
pub struct FleetReplaceMemberReturns {
    pub found: Val<bool>,
    /// The name of the member that goes.
    pub member: Val<String>,
    /// Whether nothing is left of it.
    pub gone: Val<bool>,
}

impl IntoValue for FleetReplaceMemberReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("member", self.member.into_value()), ("gone", self.gone.into_value())])
    }
}

impl From<FleetReplaceMemberReturns> for Val<FleetReplaceMemberReturns> {
    fn from(x: FleetReplaceMemberReturns) -> Self {
        as_val(x)
    }
}

/// FleetReplaceMemberReturnsRef reads a FleetReplaceMemberReturns through its fields.
pub struct FleetReplaceMemberReturnsRef(pub Ref<FleetReplaceMemberReturns>);

impl From<Ref<FleetReplaceMemberReturns>> for FleetReplaceMemberReturnsRef {
    fn from(r: Ref<FleetReplaceMemberReturns>) -> Self {
        FleetReplaceMemberReturnsRef(r)
    }
}

impl FleetReplaceMemberReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn member(&self) -> Ref<String> {
        self.0.child("member")
    }
    pub fn gone(&self) -> Ref<bool> {
        self.0.child("gone")
    }
}

/// The action fleet.#ReplaceMember of vela/fleet.
pub const FLEET_REPLACE_MEMBER: Action<FleetReplaceMemberParams, FleetReplaceMemberReturns, FleetReplaceMemberReturnsRef> = Action::new("vela/fleet", "fleet.#ReplaceMember", FleetReplaceMemberReturnsRef);

/// FleetReplaceMemberAndWaitParams is what FleetReplaceMemberAndWait takes.
#[derive(Default)]
pub struct FleetReplaceMemberAndWaitParams {
    /// Of the ClusterPool.
    pub name: Val<String>,
    /// The running workflow's, if left out.
    pub namespace: Val<String>,
    /// The member by its name, or else by its number. Give one of the two.
    pub member: Val<String>,
    pub index: Val<i64>,
}

impl IntoValue for FleetReplaceMemberAndWaitParams {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("member", self.member.into_value()), ("index", self.index.into_value())])
    }
}

impl From<FleetReplaceMemberAndWaitParams> for Val<FleetReplaceMemberAndWaitParams> {
    fn from(x: FleetReplaceMemberAndWaitParams) -> Self {
        as_val(x)
    }
}

/// FleetReplaceMemberAndWaitParamsRef reads a FleetReplaceMemberAndWaitParams through its fields.
pub struct FleetReplaceMemberAndWaitParamsRef(pub Ref<FleetReplaceMemberAndWaitParams>);

impl From<Ref<FleetReplaceMemberAndWaitParams>> for FleetReplaceMemberAndWaitParamsRef {
    fn from(r: Ref<FleetReplaceMemberAndWaitParams>) -> Self {
        FleetReplaceMemberAndWaitParamsRef(r)
    }
}

impl FleetReplaceMemberAndWaitParamsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn member(&self) -> Ref<String> {
        self.0.child("member")
    }
    pub fn index(&self) -> Ref<i64> {
        self.0.child("index")
    }
}

/// FleetReplaceMemberAndWaitReturns is what FleetReplaceMemberAndWait returns.
#[derive(Default)]
pub struct FleetReplaceMemberAndWaitReturns {
    pub found: Val<bool>,
    /// The name of the member that goes.
    pub member: Val<String>,
    /// Whether nothing is left of it.
    pub gone: Val<bool>,
}

impl IntoValue for FleetReplaceMemberAndWaitReturns {
    fn into_value(self) -> Value {
        fields(vec![("found", self.found.into_value()), ("member", self.member.into_value()), ("gone", self.gone.into_value())])
    }
}

impl From<FleetReplaceMemberAndWaitReturns> for Val<FleetReplaceMemberAndWaitReturns> {
    fn from(x: FleetReplaceMemberAndWaitReturns) -> Self {
        as_val(x)
    }
}

/// FleetReplaceMemberAndWaitReturnsRef reads a FleetReplaceMemberAndWaitReturns through its fields.
pub struct FleetReplaceMemberAndWaitReturnsRef(pub Ref<FleetReplaceMemberAndWaitReturns>);

impl From<Ref<FleetReplaceMemberAndWaitReturns>> for FleetReplaceMemberAndWaitReturnsRef {
    fn from(r: Ref<FleetReplaceMemberAndWaitReturns>) -> Self {
        FleetReplaceMemberAndWaitReturnsRef(r)
    }
}

impl FleetReplaceMemberAndWaitReturnsRef {
    pub fn found(&self) -> Ref<bool> {
        self.0.child("found")
    }
    pub fn member(&self) -> Ref<String> {
        self.0.child("member")
    }
    pub fn gone(&self) -> Ref<bool> {
        self.0.child("gone")
    }
}

/// The action fleet.#ReplaceMemberAndWait of vela/fleet.
pub const FLEET_REPLACE_MEMBER_AND_WAIT: Action<FleetReplaceMemberAndWaitParams, FleetReplaceMemberAndWaitReturns, FleetReplaceMemberAndWaitReturnsRef> = Action::new("vela/fleet", "fleet.#ReplaceMemberAndWait", FleetReplaceMemberAndWaitReturnsRef);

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

/// HelmRenderParamsOptionsPostRenderCue is generated.
#[derive(Default)]
pub struct HelmRenderParamsOptionsPostRenderCue {
    pub template: Val<String>,
}

impl IntoValue for HelmRenderParamsOptionsPostRenderCue {
    fn into_value(self) -> Value {
        fields(vec![("template", self.template.into_value())])
    }
}

impl From<HelmRenderParamsOptionsPostRenderCue> for Val<HelmRenderParamsOptionsPostRenderCue> {
    fn from(x: HelmRenderParamsOptionsPostRenderCue) -> Self {
        as_val(x)
    }
}

/// HelmRenderParamsOptionsPostRenderCueRef reads a HelmRenderParamsOptionsPostRenderCue through its fields.
pub struct HelmRenderParamsOptionsPostRenderCueRef(pub Ref<HelmRenderParamsOptionsPostRenderCue>);

impl From<Ref<HelmRenderParamsOptionsPostRenderCue>> for HelmRenderParamsOptionsPostRenderCueRef {
    fn from(r: Ref<HelmRenderParamsOptionsPostRenderCue>) -> Self {
        HelmRenderParamsOptionsPostRenderCueRef(r)
    }
}

impl HelmRenderParamsOptionsPostRenderCueRef {
    pub fn template(&self) -> Ref<String> {
        self.0.child("template")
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

/// HelmRenderParamsOptionsPostRender is generated.
#[derive(Default)]
pub struct HelmRenderParamsOptionsPostRender {
    /// CUE template evaluated once per rendered resource, with that resource bound to context.resource; its `patch` field is merged back into the resource. Producing no `patch` leaves the resource untouched.
    pub cue: Val<HelmRenderParamsOptionsPostRenderCue>,
    /// Kustomize patches
    pub kustomize: Val<HelmRenderParamsOptionsPostRenderKustomize>,
}

impl IntoValue for HelmRenderParamsOptionsPostRender {
    fn into_value(self) -> Value {
        fields(vec![("cue", self.cue.into_value()), ("kustomize", self.kustomize.into_value())])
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
    pub fn cue(&self) -> HelmRenderParamsOptionsPostRenderCueRef {
        HelmRenderParamsOptionsPostRenderCueRef(self.0.child("cue"))
    }
    pub fn kustomize(&self) -> HelmRenderParamsOptionsPostRenderKustomizeRef {
        HelmRenderParamsOptionsPostRenderKustomizeRef(self.0.child("kustomize"))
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

/// HttpHTTPDoParamsRequestRatelimiter is generated.
#[derive(Default)]
pub struct HttpHTTPDoParamsRequestRatelimiter {
    pub limit: Val<i64>,
    pub period: Val<String>,
}

impl IntoValue for HttpHTTPDoParamsRequestRatelimiter {
    fn into_value(self) -> Value {
        fields(vec![("limit", self.limit.into_value()), ("period", self.period.into_value())])
    }
}

impl From<HttpHTTPDoParamsRequestRatelimiter> for Val<HttpHTTPDoParamsRequestRatelimiter> {
    fn from(x: HttpHTTPDoParamsRequestRatelimiter) -> Self {
        as_val(x)
    }
}

/// HttpHTTPDoParamsRequestRatelimiterRef reads a HttpHTTPDoParamsRequestRatelimiter through its fields.
pub struct HttpHTTPDoParamsRequestRatelimiterRef(pub Ref<HttpHTTPDoParamsRequestRatelimiter>);

impl From<Ref<HttpHTTPDoParamsRequestRatelimiter>> for HttpHTTPDoParamsRequestRatelimiterRef {
    fn from(r: Ref<HttpHTTPDoParamsRequestRatelimiter>) -> Self {
        HttpHTTPDoParamsRequestRatelimiterRef(r)
    }
}

impl HttpHTTPDoParamsRequestRatelimiterRef {
    pub fn limit(&self) -> Ref<i64> {
        self.0.child("limit")
    }
    pub fn period(&self) -> Ref<String> {
        self.0.child("period")
    }
}

/// HttpHTTPDoParamsRequestHeadersFromSecret is generated.
#[derive(Default)]
pub struct HttpHTTPDoParamsRequestHeadersFromSecret {
    pub header: Val<String>,
    pub secret: Val<String>,
    pub key: Val<String>,
}

impl IntoValue for HttpHTTPDoParamsRequestHeadersFromSecret {
    fn into_value(self) -> Value {
        fields(vec![("header", self.header.into_value()), ("secret", self.secret.into_value()), ("key", self.key.into_value())])
    }
}

impl From<HttpHTTPDoParamsRequestHeadersFromSecret> for Val<HttpHTTPDoParamsRequestHeadersFromSecret> {
    fn from(x: HttpHTTPDoParamsRequestHeadersFromSecret) -> Self {
        as_val(x)
    }
}

/// HttpHTTPDoParamsRequestHeadersFromSecretRef reads a HttpHTTPDoParamsRequestHeadersFromSecret through its fields.
pub struct HttpHTTPDoParamsRequestHeadersFromSecretRef(pub Ref<HttpHTTPDoParamsRequestHeadersFromSecret>);

impl From<Ref<HttpHTTPDoParamsRequestHeadersFromSecret>> for HttpHTTPDoParamsRequestHeadersFromSecretRef {
    fn from(r: Ref<HttpHTTPDoParamsRequestHeadersFromSecret>) -> Self {
        HttpHTTPDoParamsRequestHeadersFromSecretRef(r)
    }
}

impl HttpHTTPDoParamsRequestHeadersFromSecretRef {
    pub fn header(&self) -> Ref<String> {
        self.0.child("header")
    }
    pub fn secret(&self) -> Ref<String> {
        self.0.child("secret")
    }
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
}

/// HttpHTTPDoParamsRequest is generated.
#[derive(Default)]
pub struct HttpHTTPDoParamsRequest {
    /// The timeout of this request, greater than 0 and at most the controller's maximum (60s by default); 3s when unset, or the maximum when that is lower
    pub timeout: Val<String>,
    /// The request body
    pub body: Val<String>,
    /// The header of the request
    pub header: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The trailer of the request
    pub trailer: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The rate limiter of the request
    pub ratelimiter: Val<HttpHTTPDoParamsRequestRatelimiter>,
    /// Headers whose values are resolved from Kubernetes Secrets
    pub headers_from_secret: Val<Vec<Val<HttpHTTPDoParamsRequestHeadersFromSecret>>>,
}

impl IntoValue for HttpHTTPDoParamsRequest {
    fn into_value(self) -> Value {
        fields(vec![("timeout", self.timeout.into_value()), ("body", self.body.into_value()), ("header", self.header.into_value()), ("trailer", self.trailer.into_value()), ("ratelimiter", self.ratelimiter.into_value()), ("headersFromSecret", self.headers_from_secret.into_value())])
    }
}

impl From<HttpHTTPDoParamsRequest> for Val<HttpHTTPDoParamsRequest> {
    fn from(x: HttpHTTPDoParamsRequest) -> Self {
        as_val(x)
    }
}

/// HttpHTTPDoParamsRequestRef reads a HttpHTTPDoParamsRequest through its fields.
pub struct HttpHTTPDoParamsRequestRef(pub Ref<HttpHTTPDoParamsRequest>);

impl From<Ref<HttpHTTPDoParamsRequest>> for HttpHTTPDoParamsRequestRef {
    fn from(r: Ref<HttpHTTPDoParamsRequest>) -> Self {
        HttpHTTPDoParamsRequestRef(r)
    }
}

impl HttpHTTPDoParamsRequestRef {
    pub fn timeout(&self) -> Ref<String> {
        self.0.child("timeout")
    }
    pub fn body(&self) -> Ref<String> {
        self.0.child("body")
    }
    pub fn header(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("header")
    }
    pub fn trailer(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("trailer")
    }
    pub fn ratelimiter(&self) -> HttpHTTPDoParamsRequestRatelimiterRef {
        HttpHTTPDoParamsRequestRatelimiterRef(self.0.child("ratelimiter"))
    }
    pub fn headers_from_secret(&self) -> Ref<Vec<Val<HttpHTTPDoParamsRequestHeadersFromSecret>>> {
        self.0.child("headersFromSecret")
    }
}

/// HttpHTTPDoParamsTls_config is generated.
#[derive(Default)]
pub struct HttpHTTPDoParamsTls_config {
    pub secret: Val<String>,
    pub namespace: Val<String>,
}

impl IntoValue for HttpHTTPDoParamsTls_config {
    fn into_value(self) -> Value {
        fields(vec![("secret", self.secret.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<HttpHTTPDoParamsTls_config> for Val<HttpHTTPDoParamsTls_config> {
    fn from(x: HttpHTTPDoParamsTls_config) -> Self {
        as_val(x)
    }
}

/// HttpHTTPDoParamsTls_configRef reads a HttpHTTPDoParamsTls_config through its fields.
pub struct HttpHTTPDoParamsTls_configRef(pub Ref<HttpHTTPDoParamsTls_config>);

impl From<Ref<HttpHTTPDoParamsTls_config>> for HttpHTTPDoParamsTls_configRef {
    fn from(r: Ref<HttpHTTPDoParamsTls_config>) -> Self {
        HttpHTTPDoParamsTls_configRef(r)
    }
}

impl HttpHTTPDoParamsTls_configRef {
    pub fn secret(&self) -> Ref<String> {
        self.0.child("secret")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// HttpHTTPDoParams is what HttpHTTPDo takes.
#[derive(Default)]
pub struct HttpHTTPDoParams {
    /// The method of HTTP request
    pub method: Val<String>,
    /// The url to request
    pub url: Val<String>,
    /// The request config
    pub request: Val<HttpHTTPDoParamsRequest>,
    pub tls_config: Val<HttpHTTPDoParamsTls_config>,
}

impl IntoValue for HttpHTTPDoParams {
    fn into_value(self) -> Value {
        fields(vec![("method", self.method.into_value()), ("url", self.url.into_value()), ("request", self.request.into_value()), ("tls_config", self.tls_config.into_value())])
    }
}

impl From<HttpHTTPDoParams> for Val<HttpHTTPDoParams> {
    fn from(x: HttpHTTPDoParams) -> Self {
        as_val(x)
    }
}

/// HttpHTTPDoParamsRef reads a HttpHTTPDoParams through its fields.
pub struct HttpHTTPDoParamsRef(pub Ref<HttpHTTPDoParams>);

impl From<Ref<HttpHTTPDoParams>> for HttpHTTPDoParamsRef {
    fn from(r: Ref<HttpHTTPDoParams>) -> Self {
        HttpHTTPDoParamsRef(r)
    }
}

impl HttpHTTPDoParamsRef {
    pub fn method(&self) -> Ref<String> {
        self.0.child("method")
    }
    pub fn url(&self) -> Ref<String> {
        self.0.child("url")
    }
    pub fn request(&self) -> HttpHTTPDoParamsRequestRef {
        HttpHTTPDoParamsRequestRef(self.0.child("request"))
    }
    pub fn tls_config(&self) -> HttpHTTPDoParamsTls_configRef {
        HttpHTTPDoParamsTls_configRef(self.0.child("tls_config"))
    }
}

/// HttpHTTPDoReturns is what HttpHTTPDo returns.
#[derive(Default)]
pub struct HttpHTTPDoReturns {
    /// The body of the response
    pub body: Val<String>,
    /// The header of the response
    pub header: Val<std::collections::BTreeMap<String, Val<Vec<Val<String>>>>>,
    /// The trailer of the response
    pub trailer: Val<std::collections::BTreeMap<String, Val<Vec<Val<String>>>>>,
    /// The status code of the response
    pub status_code: Val<i64>,
}

impl IntoValue for HttpHTTPDoReturns {
    fn into_value(self) -> Value {
        fields(vec![("body", self.body.into_value()), ("header", self.header.into_value()), ("trailer", self.trailer.into_value()), ("statusCode", self.status_code.into_value())])
    }
}

impl From<HttpHTTPDoReturns> for Val<HttpHTTPDoReturns> {
    fn from(x: HttpHTTPDoReturns) -> Self {
        as_val(x)
    }
}

/// HttpHTTPDoReturnsRef reads a HttpHTTPDoReturns through its fields.
pub struct HttpHTTPDoReturnsRef(pub Ref<HttpHTTPDoReturns>);

impl From<Ref<HttpHTTPDoReturns>> for HttpHTTPDoReturnsRef {
    fn from(r: Ref<HttpHTTPDoReturns>) -> Self {
        HttpHTTPDoReturnsRef(r)
    }
}

impl HttpHTTPDoReturnsRef {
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

/// The action http.#HTTPDo of vela/http.
pub const HTTP_HTTP_DO: Action<HttpHTTPDoParams, HttpHTTPDoReturns, HttpHTTPDoReturnsRef> = Action::new("vela/http", "http.#HTTPDo", HttpHTTPDoReturnsRef);

/// KubeApplyParams is what KubeApply takes.
#[derive(Default)]
pub struct KubeApplyParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The resource to apply
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
    pub patch: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for KubeApplyParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("value", self.value.into_value()), ("patch", self.patch.into_value())])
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
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn patch(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("patch")
    }
}

/// KubeApplyReturns is what KubeApply returns.
#[derive(Default)]
pub struct KubeApplyReturns {
    /// The resource after applied will be filled in this field after the action is executed
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The error message if the action failed
    pub err: Val<String>,
}

impl IntoValue for KubeApplyReturns {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value()), ("err", self.err.into_value())])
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

impl KubeApplyReturnsRef {
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action kube.#Apply of vela/kube.
pub const KUBE_APPLY: Action<KubeApplyParams, KubeApplyReturns, KubeApplyReturnsRef> = Action::new("vela/kube", "kube.#Apply", KubeApplyReturnsRef);

/// KubeApplyParamsOf is KubeApplyParams with its value a W.
pub struct KubeApplyParamsOf<W> {
    pub cluster: Val<String>,
    pub value: Val<W>,
    pub patch: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl<W> Default for KubeApplyParamsOf<W> {
    fn default() -> Self {
        KubeApplyParamsOf { cluster: Default::default(), value: Default::default(), patch: Default::default() }
    }
}

impl<W> IntoValue for KubeApplyParamsOf<W> {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("value", self.value.into_value()), ("patch", self.patch.into_value())])
    }
}

/// KubeApplyReturnsOf reads what KubeApply's of returns, its value as a WR.
pub struct KubeApplyReturnsOf<W, WR>(pub Ref<KubeApplyReturns>, std::marker::PhantomData<fn(Ref<W>) -> WR>);

impl<W, WR: From<Ref<W>>> KubeApplyReturnsOf<W, WR> {
    pub fn value(&self) -> WR {
        WR::from(self.0.child("value"))
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// KubeApplyOf gives KubeApply's of: the action taking and returning a W, read as a WR.
pub trait KubeApplyOf {
    fn of<W, WR: From<Ref<W>>>(&self, at: fn(Ref<W>) -> WR) -> Action<KubeApplyParamsOf<W>, KubeApplyReturns, KubeApplyReturnsOf<W, WR>>;
}

impl KubeApplyOf for Action<KubeApplyParams, KubeApplyReturns, KubeApplyReturnsRef> {
    fn of<W, WR: From<Ref<W>>>(&self, _at: fn(Ref<W>) -> WR) -> Action<KubeApplyParamsOf<W>, KubeApplyReturns, KubeApplyReturnsOf<W, WR>> {
        Action::new(self.pkg, self.action, |r| KubeApplyReturnsOf(r, std::marker::PhantomData))
    }
}

/// KubePatchParams is what KubePatch takes.
#[derive(Default)]
pub struct KubePatchParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The resource to patch, we'll first get the resource from the cluster, then apply the patcher to it
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
    pub patch: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for KubePatchParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("value", self.value.into_value()), ("patch", self.patch.into_value())])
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
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn patch(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("patch")
    }
}

/// KubePatchReturns is what KubePatch returns.
#[derive(Default)]
pub struct KubePatchReturns {
    /// The resource after patched will be filled in this field after the action is executed
    pub result: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for KubePatchReturns {
    fn into_value(self) -> Value {
        fields(vec![("result", self.result.into_value())])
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

impl KubePatchReturnsRef {
    pub fn result(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("result")
    }
}

/// The action kube.#Patch of vela/kube.
pub const KUBE_PATCH: Action<KubePatchParams, KubePatchReturns, KubePatchReturnsRef> = Action::new("vela/kube", "kube.#Patch", KubePatchReturnsRef);

/// KubeApplyInParallelParams is what KubeApplyInParallel takes.
#[derive(Default)]
pub struct KubeApplyInParallelParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The resources to apply in parallel
    pub value: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
}

impl IntoValue for KubeApplyInParallelParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("value", self.value.into_value())])
    }
}

impl From<KubeApplyInParallelParams> for Val<KubeApplyInParallelParams> {
    fn from(x: KubeApplyInParallelParams) -> Self {
        as_val(x)
    }
}

/// KubeApplyInParallelParamsRef reads a KubeApplyInParallelParams through its fields.
pub struct KubeApplyInParallelParamsRef(pub Ref<KubeApplyInParallelParams>);

impl From<Ref<KubeApplyInParallelParams>> for KubeApplyInParallelParamsRef {
    fn from(r: Ref<KubeApplyInParallelParams>) -> Self {
        KubeApplyInParallelParamsRef(r)
    }
}

impl KubeApplyInParallelParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn value(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("value")
    }
}

/// KubeApplyInParallelReturns is what KubeApplyInParallel returns.
#[derive(Default)]
pub struct KubeApplyInParallelReturns {
    /// The resource after applied will be filled in this field after the action is executed
    pub value: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
}

impl IntoValue for KubeApplyInParallelReturns {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value())])
    }
}

impl From<KubeApplyInParallelReturns> for Val<KubeApplyInParallelReturns> {
    fn from(x: KubeApplyInParallelReturns) -> Self {
        as_val(x)
    }
}

/// KubeApplyInParallelReturnsRef reads a KubeApplyInParallelReturns through its fields.
pub struct KubeApplyInParallelReturnsRef(pub Ref<KubeApplyInParallelReturns>);

impl From<Ref<KubeApplyInParallelReturns>> for KubeApplyInParallelReturnsRef {
    fn from(r: Ref<KubeApplyInParallelReturns>) -> Self {
        KubeApplyInParallelReturnsRef(r)
    }
}

impl KubeApplyInParallelReturnsRef {
    pub fn value(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("value")
    }
}

/// The action kube.#ApplyInParallel of vela/kube.
pub const KUBE_APPLY_IN_PARALLEL: Action<KubeApplyInParallelParams, KubeApplyInParallelReturns, KubeApplyInParallelReturnsRef> = Action::new("vela/kube", "kube.#ApplyInParallel", KubeApplyInParallelReturnsRef);

/// KubeReadParams is what KubeRead takes.
#[derive(Default)]
pub struct KubeReadParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The resource to read, this field will be filled with the resource read from the cluster after the action is executed
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for KubeReadParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("value", self.value.into_value())])
    }
}

impl From<KubeReadParams> for Val<KubeReadParams> {
    fn from(x: KubeReadParams) -> Self {
        as_val(x)
    }
}

/// KubeReadParamsRef reads a KubeReadParams through its fields.
pub struct KubeReadParamsRef(pub Ref<KubeReadParams>);

impl From<Ref<KubeReadParams>> for KubeReadParamsRef {
    fn from(r: Ref<KubeReadParams>) -> Self {
        KubeReadParamsRef(r)
    }
}

impl KubeReadParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
}

/// KubeReadReturns is what KubeRead returns.
#[derive(Default)]
pub struct KubeReadReturns {
    /// The read resource will be filled in this field after the action is executed
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The error message if the action failed
    pub err: Val<String>,
}

impl IntoValue for KubeReadReturns {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value()), ("err", self.err.into_value())])
    }
}

impl From<KubeReadReturns> for Val<KubeReadReturns> {
    fn from(x: KubeReadReturns) -> Self {
        as_val(x)
    }
}

/// KubeReadReturnsRef reads a KubeReadReturns through its fields.
pub struct KubeReadReturnsRef(pub Ref<KubeReadReturns>);

impl From<Ref<KubeReadReturns>> for KubeReadReturnsRef {
    fn from(r: Ref<KubeReadReturns>) -> Self {
        KubeReadReturnsRef(r)
    }
}

impl KubeReadReturnsRef {
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action kube.#Read of vela/kube.
pub const KUBE_READ: Action<KubeReadParams, KubeReadReturns, KubeReadReturnsRef> = Action::new("vela/kube", "kube.#Read", KubeReadReturnsRef);

/// KubeReadParamsOf is KubeReadParams with its value a W.
pub struct KubeReadParamsOf<W> {
    pub cluster: Val<String>,
    pub value: Val<W>,
}

impl<W> Default for KubeReadParamsOf<W> {
    fn default() -> Self {
        KubeReadParamsOf { cluster: Default::default(), value: Default::default() }
    }
}

impl<W> IntoValue for KubeReadParamsOf<W> {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("value", self.value.into_value())])
    }
}

/// KubeReadReturnsOf reads what KubeRead's of returns, its value as a WR.
pub struct KubeReadReturnsOf<W, WR>(pub Ref<KubeReadReturns>, std::marker::PhantomData<fn(Ref<W>) -> WR>);

impl<W, WR: From<Ref<W>>> KubeReadReturnsOf<W, WR> {
    pub fn value(&self) -> WR {
        WR::from(self.0.child("value"))
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// KubeReadOf gives KubeRead's of: the action taking and returning a W, read as a WR.
pub trait KubeReadOf {
    fn of<W, WR: From<Ref<W>>>(&self, at: fn(Ref<W>) -> WR) -> Action<KubeReadParamsOf<W>, KubeReadReturns, KubeReadReturnsOf<W, WR>>;
}

impl KubeReadOf for Action<KubeReadParams, KubeReadReturns, KubeReadReturnsRef> {
    fn of<W, WR: From<Ref<W>>>(&self, _at: fn(Ref<W>) -> WR) -> Action<KubeReadParamsOf<W>, KubeReadReturns, KubeReadReturnsOf<W, WR>> {
        Action::new(self.pkg, self.action, |r| KubeReadReturnsOf(r, std::marker::PhantomData))
    }
}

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
    /// The listed resources will be filled in this field after the action is executed
    pub values: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The error message if the action failed
    pub err: Val<String>,
}

impl IntoValue for KubeListReturns {
    fn into_value(self) -> Value {
        fields(vec![("values", self.values.into_value()), ("err", self.err.into_value())])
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

impl KubeListReturnsRef {
    pub fn values(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("values")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action kube.#List of vela/kube.
pub const KUBE_LIST: Action<KubeListParams, KubeListReturns, KubeListReturnsRef> = Action::new("vela/kube", "kube.#List", KubeListReturnsRef);

/// KubeDeleteParamsValueMetadata is generated.
#[derive(Default)]
pub struct KubeDeleteParamsValueMetadata {
    /// The name of the resource
    pub name: Val<String>,
    /// The namespace of the resource
    pub namespace: Val<String>,
}

impl IntoValue for KubeDeleteParamsValueMetadata {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<KubeDeleteParamsValueMetadata> for Val<KubeDeleteParamsValueMetadata> {
    fn from(x: KubeDeleteParamsValueMetadata) -> Self {
        as_val(x)
    }
}

/// KubeDeleteParamsValueMetadataRef reads a KubeDeleteParamsValueMetadata through its fields.
pub struct KubeDeleteParamsValueMetadataRef(pub Ref<KubeDeleteParamsValueMetadata>);

impl From<Ref<KubeDeleteParamsValueMetadata>> for KubeDeleteParamsValueMetadataRef {
    fn from(r: Ref<KubeDeleteParamsValueMetadata>) -> Self {
        KubeDeleteParamsValueMetadataRef(r)
    }
}

impl KubeDeleteParamsValueMetadataRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// KubeDeleteParamsValue is generated.
#[derive(Default)]
pub struct KubeDeleteParamsValue {
    /// The api version of the resource
    pub api_version: Val<String>,
    /// The kind of the resource
    pub kind: Val<String>,
    /// The metadata of the resource
    pub metadata: Val<KubeDeleteParamsValueMetadata>,
}

impl IntoValue for KubeDeleteParamsValue {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value())])
    }
}

impl From<KubeDeleteParamsValue> for Val<KubeDeleteParamsValue> {
    fn from(x: KubeDeleteParamsValue) -> Self {
        as_val(x)
    }
}

/// KubeDeleteParamsValueRef reads a KubeDeleteParamsValue through its fields.
pub struct KubeDeleteParamsValueRef(pub Ref<KubeDeleteParamsValue>);

impl From<Ref<KubeDeleteParamsValue>> for KubeDeleteParamsValueRef {
    fn from(r: Ref<KubeDeleteParamsValue>) -> Self {
        KubeDeleteParamsValueRef(r)
    }
}

impl KubeDeleteParamsValueRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> KubeDeleteParamsValueMetadataRef {
        KubeDeleteParamsValueMetadataRef(self.0.child("metadata"))
    }
}

/// KubeDeleteParamsFilter is generated.
#[derive(Default)]
pub struct KubeDeleteParamsFilter {
    /// The namespace to list the resources
    pub namespace: Val<String>,
    /// The label selector to filter the resources
    pub matching_labels: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for KubeDeleteParamsFilter {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("matchingLabels", self.matching_labels.into_value())])
    }
}

impl From<KubeDeleteParamsFilter> for Val<KubeDeleteParamsFilter> {
    fn from(x: KubeDeleteParamsFilter) -> Self {
        as_val(x)
    }
}

/// KubeDeleteParamsFilterRef reads a KubeDeleteParamsFilter through its fields.
pub struct KubeDeleteParamsFilterRef(pub Ref<KubeDeleteParamsFilter>);

impl From<Ref<KubeDeleteParamsFilter>> for KubeDeleteParamsFilterRef {
    fn from(r: Ref<KubeDeleteParamsFilter>) -> Self {
        KubeDeleteParamsFilterRef(r)
    }
}

impl KubeDeleteParamsFilterRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn matching_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("matchingLabels")
    }
}

/// KubeDeleteParams is what KubeDelete takes.
#[derive(Default)]
pub struct KubeDeleteParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The resource to delete
    pub value: Val<KubeDeleteParamsValue>,
    /// The filter to delete the resources
    pub filter: Val<KubeDeleteParamsFilter>,
}

impl IntoValue for KubeDeleteParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("value", self.value.into_value()), ("filter", self.filter.into_value())])
    }
}

impl From<KubeDeleteParams> for Val<KubeDeleteParams> {
    fn from(x: KubeDeleteParams) -> Self {
        as_val(x)
    }
}

/// KubeDeleteParamsRef reads a KubeDeleteParams through its fields.
pub struct KubeDeleteParamsRef(pub Ref<KubeDeleteParams>);

impl From<Ref<KubeDeleteParams>> for KubeDeleteParamsRef {
    fn from(r: Ref<KubeDeleteParams>) -> Self {
        KubeDeleteParamsRef(r)
    }
}

impl KubeDeleteParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn value(&self) -> KubeDeleteParamsValueRef {
        KubeDeleteParamsValueRef(self.0.child("value"))
    }
    pub fn filter(&self) -> KubeDeleteParamsFilterRef {
        KubeDeleteParamsFilterRef(self.0.child("filter"))
    }
}

/// KubeDeleteReturns is what KubeDelete returns.
#[derive(Default)]
pub struct KubeDeleteReturns {
    /// The deleted resource will be filled in this field after the action is executed
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The error message if the action failed
    pub err: Val<String>,
}

impl IntoValue for KubeDeleteReturns {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value()), ("err", self.err.into_value())])
    }
}

impl From<KubeDeleteReturns> for Val<KubeDeleteReturns> {
    fn from(x: KubeDeleteReturns) -> Self {
        as_val(x)
    }
}

/// KubeDeleteReturnsRef reads a KubeDeleteReturns through its fields.
pub struct KubeDeleteReturnsRef(pub Ref<KubeDeleteReturns>);

impl From<Ref<KubeDeleteReturns>> for KubeDeleteReturnsRef {
    fn from(r: Ref<KubeDeleteReturns>) -> Self {
        KubeDeleteReturnsRef(r)
    }
}

impl KubeDeleteReturnsRef {
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action kube.#Delete of vela/kube.
pub const KUBE_DELETE: Action<KubeDeleteParams, KubeDeleteReturns, KubeDeleteReturnsRef> = Action::new("vela/kube", "kube.#Delete", KubeDeleteReturnsRef);

/// MetricsPromCheckParams is what MetricsPromCheck takes.
#[derive(Default)]
pub struct MetricsPromCheckParams {
    pub query: Val<String>,
    pub metric_endpoint: Val<String>,
    pub condition: Val<String>,
    pub fail_duration: Val<String>,
    pub duration: Val<String>,
}

impl IntoValue for MetricsPromCheckParams {
    fn into_value(self) -> Value {
        fields(vec![("query", self.query.into_value()), ("metricEndpoint", self.metric_endpoint.into_value()), ("condition", self.condition.into_value()), ("failDuration", self.fail_duration.into_value()), ("duration", self.duration.into_value())])
    }
}

impl From<MetricsPromCheckParams> for Val<MetricsPromCheckParams> {
    fn from(x: MetricsPromCheckParams) -> Self {
        as_val(x)
    }
}

/// MetricsPromCheckParamsRef reads a MetricsPromCheckParams through its fields.
pub struct MetricsPromCheckParamsRef(pub Ref<MetricsPromCheckParams>);

impl From<Ref<MetricsPromCheckParams>> for MetricsPromCheckParamsRef {
    fn from(r: Ref<MetricsPromCheckParams>) -> Self {
        MetricsPromCheckParamsRef(r)
    }
}

impl MetricsPromCheckParamsRef {
    pub fn query(&self) -> Ref<String> {
        self.0.child("query")
    }
    pub fn metric_endpoint(&self) -> Ref<String> {
        self.0.child("metricEndpoint")
    }
    pub fn condition(&self) -> Ref<String> {
        self.0.child("condition")
    }
    pub fn fail_duration(&self) -> Ref<String> {
        self.0.child("failDuration")
    }
    pub fn duration(&self) -> Ref<String> {
        self.0.child("duration")
    }
}

/// MetricsPromCheckReturns is what MetricsPromCheck returns.
#[derive(Default)]
pub struct MetricsPromCheckReturns {
    pub message: Val<String>,
    pub failed: Val<bool>,
    pub result: Val<bool>,
}

impl IntoValue for MetricsPromCheckReturns {
    fn into_value(self) -> Value {
        fields(vec![("message", self.message.into_value()), ("failed", self.failed.into_value()), ("result", self.result.into_value())])
    }
}

impl From<MetricsPromCheckReturns> for Val<MetricsPromCheckReturns> {
    fn from(x: MetricsPromCheckReturns) -> Self {
        as_val(x)
    }
}

/// MetricsPromCheckReturnsRef reads a MetricsPromCheckReturns through its fields.
pub struct MetricsPromCheckReturnsRef(pub Ref<MetricsPromCheckReturns>);

impl From<Ref<MetricsPromCheckReturns>> for MetricsPromCheckReturnsRef {
    fn from(r: Ref<MetricsPromCheckReturns>) -> Self {
        MetricsPromCheckReturnsRef(r)
    }
}

impl MetricsPromCheckReturnsRef {
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
    pub fn failed(&self) -> Ref<bool> {
        self.0.child("failed")
    }
    pub fn result(&self) -> Ref<bool> {
        self.0.child("result")
    }
}

/// The action metrics.#PromCheck of vela/metrics.
pub const METRICS_PROM_CHECK: Action<MetricsPromCheckParams, MetricsPromCheckReturns, MetricsPromCheckReturnsRef> = Action::new("vela/metrics", "metrics.#PromCheck", MetricsPromCheckReturnsRef);

/// MulticlusterListClustersParams is what MulticlusterListClusters takes.
#[derive(Default)]
pub struct MulticlusterListClustersParams {
}

impl IntoValue for MulticlusterListClustersParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<MulticlusterListClustersParams> for Val<MulticlusterListClustersParams> {
    fn from(x: MulticlusterListClustersParams) -> Self {
        as_val(x)
    }
}

/// MulticlusterListClustersParamsRef reads a MulticlusterListClustersParams through its fields.
pub struct MulticlusterListClustersParamsRef(pub Ref<MulticlusterListClustersParams>);

impl From<Ref<MulticlusterListClustersParams>> for MulticlusterListClustersParamsRef {
    fn from(r: Ref<MulticlusterListClustersParams>) -> Self {
        MulticlusterListClustersParamsRef(r)
    }
}

/// MulticlusterListClustersReturnsOutputs is generated.
#[derive(Default)]
pub struct MulticlusterListClustersReturnsOutputs {
    pub clusters: Val<Vec<Val<String>>>,
}

impl IntoValue for MulticlusterListClustersReturnsOutputs {
    fn into_value(self) -> Value {
        fields(vec![("clusters", self.clusters.into_value())])
    }
}

impl From<MulticlusterListClustersReturnsOutputs> for Val<MulticlusterListClustersReturnsOutputs> {
    fn from(x: MulticlusterListClustersReturnsOutputs) -> Self {
        as_val(x)
    }
}

/// MulticlusterListClustersReturnsOutputsRef reads a MulticlusterListClustersReturnsOutputs through its fields.
pub struct MulticlusterListClustersReturnsOutputsRef(pub Ref<MulticlusterListClustersReturnsOutputs>);

impl From<Ref<MulticlusterListClustersReturnsOutputs>> for MulticlusterListClustersReturnsOutputsRef {
    fn from(r: Ref<MulticlusterListClustersReturnsOutputs>) -> Self {
        MulticlusterListClustersReturnsOutputsRef(r)
    }
}

impl MulticlusterListClustersReturnsOutputsRef {
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
}

/// MulticlusterListClustersReturns is what MulticlusterListClusters returns.
#[derive(Default)]
pub struct MulticlusterListClustersReturns {
    pub outputs: Val<MulticlusterListClustersReturnsOutputs>,
}

impl IntoValue for MulticlusterListClustersReturns {
    fn into_value(self) -> Value {
        fields(vec![("outputs", self.outputs.into_value())])
    }
}

impl From<MulticlusterListClustersReturns> for Val<MulticlusterListClustersReturns> {
    fn from(x: MulticlusterListClustersReturns) -> Self {
        as_val(x)
    }
}

/// MulticlusterListClustersReturnsRef reads a MulticlusterListClustersReturns through its fields.
pub struct MulticlusterListClustersReturnsRef(pub Ref<MulticlusterListClustersReturns>);

impl From<Ref<MulticlusterListClustersReturns>> for MulticlusterListClustersReturnsRef {
    fn from(r: Ref<MulticlusterListClustersReturns>) -> Self {
        MulticlusterListClustersReturnsRef(r)
    }
}

impl MulticlusterListClustersReturnsRef {
    pub fn outputs(&self) -> MulticlusterListClustersReturnsOutputsRef {
        MulticlusterListClustersReturnsOutputsRef(self.0.child("outputs"))
    }
}

/// The action multicluster.#ListClusters of vela/multicluster.
pub const MULTICLUSTER_LIST_CLUSTERS: Action<MulticlusterListClustersParams, MulticlusterListClustersReturns, MulticlusterListClustersReturnsRef> = Action::new("vela/multicluster", "multicluster.#ListClusters", MulticlusterListClustersReturnsRef);

/// MulticlusterGetPlacementsFromTopologyPoliciesParams is what MulticlusterGetPlacementsFromTopologyPolicies takes.
#[derive(Default)]
pub struct MulticlusterGetPlacementsFromTopologyPoliciesParams {
    pub policies: Val<Vec<Val<String>>>,
}

impl IntoValue for MulticlusterGetPlacementsFromTopologyPoliciesParams {
    fn into_value(self) -> Value {
        fields(vec![("policies", self.policies.into_value())])
    }
}

impl From<MulticlusterGetPlacementsFromTopologyPoliciesParams> for Val<MulticlusterGetPlacementsFromTopologyPoliciesParams> {
    fn from(x: MulticlusterGetPlacementsFromTopologyPoliciesParams) -> Self {
        as_val(x)
    }
}

/// MulticlusterGetPlacementsFromTopologyPoliciesParamsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesParams through its fields.
pub struct MulticlusterGetPlacementsFromTopologyPoliciesParamsRef(pub Ref<MulticlusterGetPlacementsFromTopologyPoliciesParams>);

impl From<Ref<MulticlusterGetPlacementsFromTopologyPoliciesParams>> for MulticlusterGetPlacementsFromTopologyPoliciesParamsRef {
    fn from(r: Ref<MulticlusterGetPlacementsFromTopologyPoliciesParams>) -> Self {
        MulticlusterGetPlacementsFromTopologyPoliciesParamsRef(r)
    }
}

impl MulticlusterGetPlacementsFromTopologyPoliciesParamsRef {
    pub fn policies(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("policies")
    }
}

/// MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements is generated.
#[derive(Default)]
pub struct MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements {
    pub cluster: Val<String>,
    pub namespace: Val<String>,
}

impl IntoValue for MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements> for Val<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements> {
    fn from(x: MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements) -> Self {
        as_val(x)
    }
}

/// MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements through its fields.
pub struct MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef(pub Ref<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements>);

impl From<Ref<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements>> for MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef {
    fn from(r: Ref<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements>) -> Self {
        MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef(r)
    }
}

impl MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// MulticlusterGetPlacementsFromTopologyPoliciesReturns is what MulticlusterGetPlacementsFromTopologyPolicies returns.
#[derive(Default)]
pub struct MulticlusterGetPlacementsFromTopologyPoliciesReturns {
    pub placements: Val<Vec<Val<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements>>>,
}

impl IntoValue for MulticlusterGetPlacementsFromTopologyPoliciesReturns {
    fn into_value(self) -> Value {
        fields(vec![("placements", self.placements.into_value())])
    }
}

impl From<MulticlusterGetPlacementsFromTopologyPoliciesReturns> for Val<MulticlusterGetPlacementsFromTopologyPoliciesReturns> {
    fn from(x: MulticlusterGetPlacementsFromTopologyPoliciesReturns) -> Self {
        as_val(x)
    }
}

/// MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesReturns through its fields.
pub struct MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef(pub Ref<MulticlusterGetPlacementsFromTopologyPoliciesReturns>);

impl From<Ref<MulticlusterGetPlacementsFromTopologyPoliciesReturns>> for MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef {
    fn from(r: Ref<MulticlusterGetPlacementsFromTopologyPoliciesReturns>) -> Self {
        MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef(r)
    }
}

impl MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef {
    pub fn placements(&self) -> Ref<Vec<Val<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements>>> {
        self.0.child("placements")
    }
}

/// The action multicluster.#GetPlacementsFromTopologyPolicies of vela/multicluster.
pub const MULTICLUSTER_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES: Action<MulticlusterGetPlacementsFromTopologyPoliciesParams, MulticlusterGetPlacementsFromTopologyPoliciesReturns, MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef> = Action::new("vela/multicluster", "multicluster.#GetPlacementsFromTopologyPolicies", MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef);

/// MulticlusterDeployParams is what MulticlusterDeploy takes.
#[derive(Default)]
pub struct MulticlusterDeployParams {
    pub policies: Val<Vec<Val<String>>>,
    pub parallelism: Val<i64>,
    pub ignore_terraform_component: Val<bool>,
    pub inline_policies: Val<Value>,
}

impl IntoValue for MulticlusterDeployParams {
    fn into_value(self) -> Value {
        fields(vec![("policies", self.policies.into_value()), ("parallelism", self.parallelism.into_value()), ("ignoreTerraformComponent", self.ignore_terraform_component.into_value()), ("inlinePolicies", self.inline_policies.into_value())])
    }
}

impl From<MulticlusterDeployParams> for Val<MulticlusterDeployParams> {
    fn from(x: MulticlusterDeployParams) -> Self {
        as_val(x)
    }
}

/// MulticlusterDeployParamsRef reads a MulticlusterDeployParams through its fields.
pub struct MulticlusterDeployParamsRef(pub Ref<MulticlusterDeployParams>);

impl From<Ref<MulticlusterDeployParams>> for MulticlusterDeployParamsRef {
    fn from(r: Ref<MulticlusterDeployParams>) -> Self {
        MulticlusterDeployParamsRef(r)
    }
}

impl MulticlusterDeployParamsRef {
    pub fn policies(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("policies")
    }
    pub fn parallelism(&self) -> Ref<i64> {
        self.0.child("parallelism")
    }
    pub fn ignore_terraform_component(&self) -> Ref<bool> {
        self.0.child("ignoreTerraformComponent")
    }
    pub fn inline_policies(&self) -> Ref<Value> {
        self.0.child("inlinePolicies")
    }
}

/// MulticlusterDeployReturns is what MulticlusterDeploy returns.
#[derive(Default)]
pub struct MulticlusterDeployReturns {
}

impl IntoValue for MulticlusterDeployReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<MulticlusterDeployReturns> for Val<MulticlusterDeployReturns> {
    fn from(x: MulticlusterDeployReturns) -> Self {
        as_val(x)
    }
}

/// MulticlusterDeployReturnsRef reads a MulticlusterDeployReturns through its fields.
pub struct MulticlusterDeployReturnsRef(pub Ref<MulticlusterDeployReturns>);

impl From<Ref<MulticlusterDeployReturns>> for MulticlusterDeployReturnsRef {
    fn from(r: Ref<MulticlusterDeployReturns>) -> Self {
        MulticlusterDeployReturnsRef(r)
    }
}

/// The action multicluster.#Deploy of vela/multicluster.
pub const MULTICLUSTER_DEPLOY: Action<MulticlusterDeployParams, MulticlusterDeployReturns, MulticlusterDeployReturnsRef> = Action::new("vela/multicluster", "multicluster.#Deploy", MulticlusterDeployReturnsRef);

/// OamApplyComponentParams is what OamApplyComponent takes.
#[derive(Default)]
pub struct OamApplyComponentParams {
    /// The cluster to use
    pub cluster: Val<String>,
    /// The env to use
    pub env: Val<String>,
    /// The namespace to apply
    pub namespace: Val<String>,
    /// Whether to wait healthy of the applied component
    pub wait_healthy: Val<bool>,
    /// The value of the component resource
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
    pub patch: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for OamApplyComponentParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("env", self.env.into_value()), ("namespace", self.namespace.into_value()), ("waitHealthy", self.wait_healthy.into_value()), ("value", self.value.into_value()), ("patch", self.patch.into_value())])
    }
}

impl From<OamApplyComponentParams> for Val<OamApplyComponentParams> {
    fn from(x: OamApplyComponentParams) -> Self {
        as_val(x)
    }
}

/// OamApplyComponentParamsRef reads a OamApplyComponentParams through its fields.
pub struct OamApplyComponentParamsRef(pub Ref<OamApplyComponentParams>);

impl From<Ref<OamApplyComponentParams>> for OamApplyComponentParamsRef {
    fn from(r: Ref<OamApplyComponentParams>) -> Self {
        OamApplyComponentParamsRef(r)
    }
}

impl OamApplyComponentParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn env(&self) -> Ref<String> {
        self.0.child("env")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn wait_healthy(&self) -> Ref<bool> {
        self.0.child("waitHealthy")
    }
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn patch(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("patch")
    }
}

/// OamApplyComponentReturns is what OamApplyComponent returns.
#[derive(Default)]
pub struct OamApplyComponentReturns {
    pub output: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub outputs: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for OamApplyComponentReturns {
    fn into_value(self) -> Value {
        fields(vec![("output", self.output.into_value()), ("outputs", self.outputs.into_value())])
    }
}

impl From<OamApplyComponentReturns> for Val<OamApplyComponentReturns> {
    fn from(x: OamApplyComponentReturns) -> Self {
        as_val(x)
    }
}

/// OamApplyComponentReturnsRef reads a OamApplyComponentReturns through its fields.
pub struct OamApplyComponentReturnsRef(pub Ref<OamApplyComponentReturns>);

impl From<Ref<OamApplyComponentReturns>> for OamApplyComponentReturnsRef {
    fn from(r: Ref<OamApplyComponentReturns>) -> Self {
        OamApplyComponentReturnsRef(r)
    }
}

impl OamApplyComponentReturnsRef {
    pub fn output(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("output")
    }
    pub fn outputs(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("outputs")
    }
}

/// The action oam.#ApplyComponent of vela/oam.
pub const OAM_APPLY_COMPONENT: Action<OamApplyComponentParams, OamApplyComponentReturns, OamApplyComponentReturnsRef> = Action::new("vela/oam", "oam.#ApplyComponent", OamApplyComponentReturnsRef);

/// OamRenderComponentParams is what OamRenderComponent takes.
#[derive(Default)]
pub struct OamRenderComponentParams {
    pub cluster: Val<String>,
    pub env: Val<String>,
    pub namespace: Val<String>,
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub patch: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for OamRenderComponentParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("env", self.env.into_value()), ("namespace", self.namespace.into_value()), ("value", self.value.into_value()), ("patch", self.patch.into_value())])
    }
}

impl From<OamRenderComponentParams> for Val<OamRenderComponentParams> {
    fn from(x: OamRenderComponentParams) -> Self {
        as_val(x)
    }
}

/// OamRenderComponentParamsRef reads a OamRenderComponentParams through its fields.
pub struct OamRenderComponentParamsRef(pub Ref<OamRenderComponentParams>);

impl From<Ref<OamRenderComponentParams>> for OamRenderComponentParamsRef {
    fn from(r: Ref<OamRenderComponentParams>) -> Self {
        OamRenderComponentParamsRef(r)
    }
}

impl OamRenderComponentParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn env(&self) -> Ref<String> {
        self.0.child("env")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn patch(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("patch")
    }
}

/// OamRenderComponentReturns is what OamRenderComponent returns.
#[derive(Default)]
pub struct OamRenderComponentReturns {
    pub output: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub outputs: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for OamRenderComponentReturns {
    fn into_value(self) -> Value {
        fields(vec![("output", self.output.into_value()), ("outputs", self.outputs.into_value())])
    }
}

impl From<OamRenderComponentReturns> for Val<OamRenderComponentReturns> {
    fn from(x: OamRenderComponentReturns) -> Self {
        as_val(x)
    }
}

/// OamRenderComponentReturnsRef reads a OamRenderComponentReturns through its fields.
pub struct OamRenderComponentReturnsRef(pub Ref<OamRenderComponentReturns>);

impl From<Ref<OamRenderComponentReturns>> for OamRenderComponentReturnsRef {
    fn from(r: Ref<OamRenderComponentReturns>) -> Self {
        OamRenderComponentReturnsRef(r)
    }
}

impl OamRenderComponentReturnsRef {
    pub fn output(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("output")
    }
    pub fn outputs(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("outputs")
    }
}

/// The action oam.#RenderComponent of vela/oam.
pub const OAM_RENDER_COMPONENT: Action<OamRenderComponentParams, OamRenderComponentReturns, OamRenderComponentReturnsRef> = Action::new("vela/oam", "oam.#RenderComponent", OamRenderComponentReturnsRef);

/// OamLoadComponetsParams is what OamLoadComponets takes.
#[derive(Default)]
pub struct OamLoadComponetsParams {
    /// If specify `app`, use specified application to load its component resources otherwise use current application
    pub app: Val<String>,
}

impl IntoValue for OamLoadComponetsParams {
    fn into_value(self) -> Value {
        fields(vec![("app", self.app.into_value())])
    }
}

impl From<OamLoadComponetsParams> for Val<OamLoadComponetsParams> {
    fn from(x: OamLoadComponetsParams) -> Self {
        as_val(x)
    }
}

/// OamLoadComponetsParamsRef reads a OamLoadComponetsParams through its fields.
pub struct OamLoadComponetsParamsRef(pub Ref<OamLoadComponetsParams>);

impl From<Ref<OamLoadComponetsParams>> for OamLoadComponetsParamsRef {
    fn from(r: Ref<OamLoadComponetsParams>) -> Self {
        OamLoadComponetsParamsRef(r)
    }
}

impl OamLoadComponetsParamsRef {
    pub fn app(&self) -> Ref<String> {
        self.0.child("app")
    }
}

/// OamLoadComponetsReturns is what OamLoadComponets returns.
#[derive(Default)]
pub struct OamLoadComponetsReturns {
    /// The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for OamLoadComponetsReturns {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value())])
    }
}

impl From<OamLoadComponetsReturns> for Val<OamLoadComponetsReturns> {
    fn from(x: OamLoadComponetsReturns) -> Self {
        as_val(x)
    }
}

/// OamLoadComponetsReturnsRef reads a OamLoadComponetsReturns through its fields.
pub struct OamLoadComponetsReturnsRef(pub Ref<OamLoadComponetsReturns>);

impl From<Ref<OamLoadComponetsReturns>> for OamLoadComponetsReturnsRef {
    fn from(r: Ref<OamLoadComponetsReturns>) -> Self {
        OamLoadComponetsReturnsRef(r)
    }
}

impl OamLoadComponetsReturnsRef {
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
}

/// The action oam.#LoadComponets of vela/oam.
pub const OAM_LOAD_COMPONETS: Action<OamLoadComponetsParams, OamLoadComponetsReturns, OamLoadComponetsReturnsRef> = Action::new("vela/oam", "oam.#LoadComponets", OamLoadComponetsReturnsRef);

/// OamLoadPoliciesParams is what OamLoadPolicies takes.
#[derive(Default)]
pub struct OamLoadPoliciesParams {
    /// If specify `app`, use specified application to load its component resources otherwise use current application
    pub app: Val<String>,
}

impl IntoValue for OamLoadPoliciesParams {
    fn into_value(self) -> Value {
        fields(vec![("app", self.app.into_value())])
    }
}

impl From<OamLoadPoliciesParams> for Val<OamLoadPoliciesParams> {
    fn from(x: OamLoadPoliciesParams) -> Self {
        as_val(x)
    }
}

/// OamLoadPoliciesParamsRef reads a OamLoadPoliciesParams through its fields.
pub struct OamLoadPoliciesParamsRef(pub Ref<OamLoadPoliciesParams>);

impl From<Ref<OamLoadPoliciesParams>> for OamLoadPoliciesParamsRef {
    fn from(r: Ref<OamLoadPoliciesParams>) -> Self {
        OamLoadPoliciesParamsRef(r)
    }
}

impl OamLoadPoliciesParamsRef {
    pub fn app(&self) -> Ref<String> {
        self.0.child("app")
    }
}

/// OamLoadPoliciesReturns is what OamLoadPolicies returns.
#[derive(Default)]
pub struct OamLoadPoliciesReturns {
    /// The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for OamLoadPoliciesReturns {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value())])
    }
}

impl From<OamLoadPoliciesReturns> for Val<OamLoadPoliciesReturns> {
    fn from(x: OamLoadPoliciesReturns) -> Self {
        as_val(x)
    }
}

/// OamLoadPoliciesReturnsRef reads a OamLoadPoliciesReturns through its fields.
pub struct OamLoadPoliciesReturnsRef(pub Ref<OamLoadPoliciesReturns>);

impl From<Ref<OamLoadPoliciesReturns>> for OamLoadPoliciesReturnsRef {
    fn from(r: Ref<OamLoadPoliciesReturns>) -> Self {
        OamLoadPoliciesReturnsRef(r)
    }
}

impl OamLoadPoliciesReturnsRef {
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
}

/// The action oam.#LoadPolicies of vela/oam.
pub const OAM_LOAD_POLICIES: Action<OamLoadPoliciesParams, OamLoadPoliciesReturns, OamLoadPoliciesReturnsRef> = Action::new("vela/oam", "oam.#LoadPolicies", OamLoadPoliciesReturnsRef);

/// OamLoadComponetsInOrderParams is what OamLoadComponetsInOrder takes.
#[derive(Default)]
pub struct OamLoadComponetsInOrderParams {
    /// If specify `app`, use specified application to load its component resources otherwise use current application
    pub app: Val<String>,
}

impl IntoValue for OamLoadComponetsInOrderParams {
    fn into_value(self) -> Value {
        fields(vec![("app", self.app.into_value())])
    }
}

impl From<OamLoadComponetsInOrderParams> for Val<OamLoadComponetsInOrderParams> {
    fn from(x: OamLoadComponetsInOrderParams) -> Self {
        as_val(x)
    }
}

/// OamLoadComponetsInOrderParamsRef reads a OamLoadComponetsInOrderParams through its fields.
pub struct OamLoadComponetsInOrderParamsRef(pub Ref<OamLoadComponetsInOrderParams>);

impl From<Ref<OamLoadComponetsInOrderParams>> for OamLoadComponetsInOrderParamsRef {
    fn from(r: Ref<OamLoadComponetsInOrderParams>) -> Self {
        OamLoadComponetsInOrderParamsRef(r)
    }
}

impl OamLoadComponetsInOrderParamsRef {
    pub fn app(&self) -> Ref<String> {
        self.0.child("app")
    }
}

/// OamLoadComponetsInOrderReturns is what OamLoadComponetsInOrder returns.
#[derive(Default)]
pub struct OamLoadComponetsInOrderReturns {
    /// The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component
    pub value: Val<Vec<Val<Value>>>,
}

impl IntoValue for OamLoadComponetsInOrderReturns {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value())])
    }
}

impl From<OamLoadComponetsInOrderReturns> for Val<OamLoadComponetsInOrderReturns> {
    fn from(x: OamLoadComponetsInOrderReturns) -> Self {
        as_val(x)
    }
}

/// OamLoadComponetsInOrderReturnsRef reads a OamLoadComponetsInOrderReturns through its fields.
pub struct OamLoadComponetsInOrderReturnsRef(pub Ref<OamLoadComponetsInOrderReturns>);

impl From<Ref<OamLoadComponetsInOrderReturns>> for OamLoadComponetsInOrderReturnsRef {
    fn from(r: Ref<OamLoadComponetsInOrderReturns>) -> Self {
        OamLoadComponetsInOrderReturnsRef(r)
    }
}

impl OamLoadComponetsInOrderReturnsRef {
    pub fn value(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("value")
    }
}

/// The action oam.#LoadComponetsInOrder of vela/oam.
pub const OAM_LOAD_COMPONETS_IN_ORDER: Action<OamLoadComponetsInOrderParams, OamLoadComponetsInOrderReturns, OamLoadComponetsInOrderReturnsRef> = Action::new("vela/oam", "oam.#LoadComponetsInOrder", OamLoadComponetsInOrderReturnsRef);

/// OpListClustersParams is what OpListClusters takes.
#[derive(Default)]
pub struct OpListClustersParams {
}

impl IntoValue for OpListClustersParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpListClustersParams> for Val<OpListClustersParams> {
    fn from(x: OpListClustersParams) -> Self {
        as_val(x)
    }
}

/// OpListClustersParamsRef reads a OpListClustersParams through its fields.
pub struct OpListClustersParamsRef(pub Ref<OpListClustersParams>);

impl From<Ref<OpListClustersParams>> for OpListClustersParamsRef {
    fn from(r: Ref<OpListClustersParams>) -> Self {
        OpListClustersParamsRef(r)
    }
}

/// OpListClustersReturns is what OpListClusters returns.
#[derive(Default)]
pub struct OpListClustersReturns {
}

impl IntoValue for OpListClustersReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpListClustersReturns> for Val<OpListClustersReturns> {
    fn from(x: OpListClustersReturns) -> Self {
        as_val(x)
    }
}

/// OpListClustersReturnsRef reads a OpListClustersReturns through its fields.
pub struct OpListClustersReturnsRef(pub Ref<OpListClustersReturns>);

impl From<Ref<OpListClustersReturns>> for OpListClustersReturnsRef {
    fn from(r: Ref<OpListClustersReturns>) -> Self {
        OpListClustersReturnsRef(r)
    }
}

/// The action op.#ListClusters of vela/op.
pub const OP_LIST_CLUSTERS: Action<OpListClustersParams, OpListClustersReturns, OpListClustersReturnsRef> = Action::new("vela/op", "op.#ListClusters", OpListClustersReturnsRef);

/// OpGetPlacementsFromTopologyPoliciesParams is what OpGetPlacementsFromTopologyPolicies takes.
#[derive(Default)]
pub struct OpGetPlacementsFromTopologyPoliciesParams {
}

impl IntoValue for OpGetPlacementsFromTopologyPoliciesParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpGetPlacementsFromTopologyPoliciesParams> for Val<OpGetPlacementsFromTopologyPoliciesParams> {
    fn from(x: OpGetPlacementsFromTopologyPoliciesParams) -> Self {
        as_val(x)
    }
}

/// OpGetPlacementsFromTopologyPoliciesParamsRef reads a OpGetPlacementsFromTopologyPoliciesParams through its fields.
pub struct OpGetPlacementsFromTopologyPoliciesParamsRef(pub Ref<OpGetPlacementsFromTopologyPoliciesParams>);

impl From<Ref<OpGetPlacementsFromTopologyPoliciesParams>> for OpGetPlacementsFromTopologyPoliciesParamsRef {
    fn from(r: Ref<OpGetPlacementsFromTopologyPoliciesParams>) -> Self {
        OpGetPlacementsFromTopologyPoliciesParamsRef(r)
    }
}

/// OpGetPlacementsFromTopologyPoliciesReturns is what OpGetPlacementsFromTopologyPolicies returns.
#[derive(Default)]
pub struct OpGetPlacementsFromTopologyPoliciesReturns {
}

impl IntoValue for OpGetPlacementsFromTopologyPoliciesReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpGetPlacementsFromTopologyPoliciesReturns> for Val<OpGetPlacementsFromTopologyPoliciesReturns> {
    fn from(x: OpGetPlacementsFromTopologyPoliciesReturns) -> Self {
        as_val(x)
    }
}

/// OpGetPlacementsFromTopologyPoliciesReturnsRef reads a OpGetPlacementsFromTopologyPoliciesReturns through its fields.
pub struct OpGetPlacementsFromTopologyPoliciesReturnsRef(pub Ref<OpGetPlacementsFromTopologyPoliciesReturns>);

impl From<Ref<OpGetPlacementsFromTopologyPoliciesReturns>> for OpGetPlacementsFromTopologyPoliciesReturnsRef {
    fn from(r: Ref<OpGetPlacementsFromTopologyPoliciesReturns>) -> Self {
        OpGetPlacementsFromTopologyPoliciesReturnsRef(r)
    }
}

/// The action op.#GetPlacementsFromTopologyPolicies of vela/op.
pub const OP_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES: Action<OpGetPlacementsFromTopologyPoliciesParams, OpGetPlacementsFromTopologyPoliciesReturns, OpGetPlacementsFromTopologyPoliciesReturnsRef> = Action::new("vela/op", "op.#GetPlacementsFromTopologyPolicies", OpGetPlacementsFromTopologyPoliciesReturnsRef);

/// OpDeployParams is what OpDeploy takes.
#[derive(Default)]
pub struct OpDeployParams {
}

impl IntoValue for OpDeployParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDeployParams> for Val<OpDeployParams> {
    fn from(x: OpDeployParams) -> Self {
        as_val(x)
    }
}

/// OpDeployParamsRef reads a OpDeployParams through its fields.
pub struct OpDeployParamsRef(pub Ref<OpDeployParams>);

impl From<Ref<OpDeployParams>> for OpDeployParamsRef {
    fn from(r: Ref<OpDeployParams>) -> Self {
        OpDeployParamsRef(r)
    }
}

/// OpDeployReturns is what OpDeploy returns.
#[derive(Default)]
pub struct OpDeployReturns {
}

impl IntoValue for OpDeployReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDeployReturns> for Val<OpDeployReturns> {
    fn from(x: OpDeployReturns) -> Self {
        as_val(x)
    }
}

/// OpDeployReturnsRef reads a OpDeployReturns through its fields.
pub struct OpDeployReturnsRef(pub Ref<OpDeployReturns>);

impl From<Ref<OpDeployReturns>> for OpDeployReturnsRef {
    fn from(r: Ref<OpDeployReturns>) -> Self {
        OpDeployReturnsRef(r)
    }
}

/// The action op.#Deploy of vela/op.
pub const OP_DEPLOY: Action<OpDeployParams, OpDeployReturns, OpDeployReturnsRef> = Action::new("vela/op", "op.#Deploy", OpDeployReturnsRef);

/// OpMakePlacementDecisionsParams is what OpMakePlacementDecisions takes.
#[derive(Default)]
pub struct OpMakePlacementDecisionsParams {
}

impl IntoValue for OpMakePlacementDecisionsParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpMakePlacementDecisionsParams> for Val<OpMakePlacementDecisionsParams> {
    fn from(x: OpMakePlacementDecisionsParams) -> Self {
        as_val(x)
    }
}

/// OpMakePlacementDecisionsParamsRef reads a OpMakePlacementDecisionsParams through its fields.
pub struct OpMakePlacementDecisionsParamsRef(pub Ref<OpMakePlacementDecisionsParams>);

impl From<Ref<OpMakePlacementDecisionsParams>> for OpMakePlacementDecisionsParamsRef {
    fn from(r: Ref<OpMakePlacementDecisionsParams>) -> Self {
        OpMakePlacementDecisionsParamsRef(r)
    }
}

/// OpMakePlacementDecisionsReturns is what OpMakePlacementDecisions returns.
#[derive(Default)]
pub struct OpMakePlacementDecisionsReturns {
}

impl IntoValue for OpMakePlacementDecisionsReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpMakePlacementDecisionsReturns> for Val<OpMakePlacementDecisionsReturns> {
    fn from(x: OpMakePlacementDecisionsReturns) -> Self {
        as_val(x)
    }
}

/// OpMakePlacementDecisionsReturnsRef reads a OpMakePlacementDecisionsReturns through its fields.
pub struct OpMakePlacementDecisionsReturnsRef(pub Ref<OpMakePlacementDecisionsReturns>);

impl From<Ref<OpMakePlacementDecisionsReturns>> for OpMakePlacementDecisionsReturnsRef {
    fn from(r: Ref<OpMakePlacementDecisionsReturns>) -> Self {
        OpMakePlacementDecisionsReturnsRef(r)
    }
}

/// The action op.#MakePlacementDecisions of vela/op.
pub const OP_MAKE_PLACEMENT_DECISIONS: Action<OpMakePlacementDecisionsParams, OpMakePlacementDecisionsReturns, OpMakePlacementDecisionsReturnsRef> = Action::new("vela/op", "op.#MakePlacementDecisions", OpMakePlacementDecisionsReturnsRef);

/// OpPatchApplicationParams is what OpPatchApplication takes.
#[derive(Default)]
pub struct OpPatchApplicationParams {
}

impl IntoValue for OpPatchApplicationParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpPatchApplicationParams> for Val<OpPatchApplicationParams> {
    fn from(x: OpPatchApplicationParams) -> Self {
        as_val(x)
    }
}

/// OpPatchApplicationParamsRef reads a OpPatchApplicationParams through its fields.
pub struct OpPatchApplicationParamsRef(pub Ref<OpPatchApplicationParams>);

impl From<Ref<OpPatchApplicationParams>> for OpPatchApplicationParamsRef {
    fn from(r: Ref<OpPatchApplicationParams>) -> Self {
        OpPatchApplicationParamsRef(r)
    }
}

/// OpPatchApplicationReturns is what OpPatchApplication returns.
#[derive(Default)]
pub struct OpPatchApplicationReturns {
}

impl IntoValue for OpPatchApplicationReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpPatchApplicationReturns> for Val<OpPatchApplicationReturns> {
    fn from(x: OpPatchApplicationReturns) -> Self {
        as_val(x)
    }
}

/// OpPatchApplicationReturnsRef reads a OpPatchApplicationReturns through its fields.
pub struct OpPatchApplicationReturnsRef(pub Ref<OpPatchApplicationReturns>);

impl From<Ref<OpPatchApplicationReturns>> for OpPatchApplicationReturnsRef {
    fn from(r: Ref<OpPatchApplicationReturns>) -> Self {
        OpPatchApplicationReturnsRef(r)
    }
}

/// The action op.#PatchApplication of vela/op.
pub const OP_PATCH_APPLICATION: Action<OpPatchApplicationParams, OpPatchApplicationReturns, OpPatchApplicationReturnsRef> = Action::new("vela/op", "op.#PatchApplication", OpPatchApplicationReturnsRef);

/// OpApplyComponentParams is what OpApplyComponent takes.
#[derive(Default)]
pub struct OpApplyComponentParams {
}

impl IntoValue for OpApplyComponentParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpApplyComponentParams> for Val<OpApplyComponentParams> {
    fn from(x: OpApplyComponentParams) -> Self {
        as_val(x)
    }
}

/// OpApplyComponentParamsRef reads a OpApplyComponentParams through its fields.
pub struct OpApplyComponentParamsRef(pub Ref<OpApplyComponentParams>);

impl From<Ref<OpApplyComponentParams>> for OpApplyComponentParamsRef {
    fn from(r: Ref<OpApplyComponentParams>) -> Self {
        OpApplyComponentParamsRef(r)
    }
}

/// OpApplyComponentReturns is what OpApplyComponent returns.
#[derive(Default)]
pub struct OpApplyComponentReturns {
}

impl IntoValue for OpApplyComponentReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpApplyComponentReturns> for Val<OpApplyComponentReturns> {
    fn from(x: OpApplyComponentReturns) -> Self {
        as_val(x)
    }
}

/// OpApplyComponentReturnsRef reads a OpApplyComponentReturns through its fields.
pub struct OpApplyComponentReturnsRef(pub Ref<OpApplyComponentReturns>);

impl From<Ref<OpApplyComponentReturns>> for OpApplyComponentReturnsRef {
    fn from(r: Ref<OpApplyComponentReturns>) -> Self {
        OpApplyComponentReturnsRef(r)
    }
}

/// The action op.#ApplyComponent of vela/op.
pub const OP_APPLY_COMPONENT: Action<OpApplyComponentParams, OpApplyComponentReturns, OpApplyComponentReturnsRef> = Action::new("vela/op", "op.#ApplyComponent", OpApplyComponentReturnsRef);

/// OpRenderComponentParams is what OpRenderComponent takes.
#[derive(Default)]
pub struct OpRenderComponentParams {
}

impl IntoValue for OpRenderComponentParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpRenderComponentParams> for Val<OpRenderComponentParams> {
    fn from(x: OpRenderComponentParams) -> Self {
        as_val(x)
    }
}

/// OpRenderComponentParamsRef reads a OpRenderComponentParams through its fields.
pub struct OpRenderComponentParamsRef(pub Ref<OpRenderComponentParams>);

impl From<Ref<OpRenderComponentParams>> for OpRenderComponentParamsRef {
    fn from(r: Ref<OpRenderComponentParams>) -> Self {
        OpRenderComponentParamsRef(r)
    }
}

/// OpRenderComponentReturns is what OpRenderComponent returns.
#[derive(Default)]
pub struct OpRenderComponentReturns {
}

impl IntoValue for OpRenderComponentReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpRenderComponentReturns> for Val<OpRenderComponentReturns> {
    fn from(x: OpRenderComponentReturns) -> Self {
        as_val(x)
    }
}

/// OpRenderComponentReturnsRef reads a OpRenderComponentReturns through its fields.
pub struct OpRenderComponentReturnsRef(pub Ref<OpRenderComponentReturns>);

impl From<Ref<OpRenderComponentReturns>> for OpRenderComponentReturnsRef {
    fn from(r: Ref<OpRenderComponentReturns>) -> Self {
        OpRenderComponentReturnsRef(r)
    }
}

/// The action op.#RenderComponent of vela/op.
pub const OP_RENDER_COMPONENT: Action<OpRenderComponentParams, OpRenderComponentReturns, OpRenderComponentReturnsRef> = Action::new("vela/op", "op.#RenderComponent", OpRenderComponentReturnsRef);

/// OpLoadComponetsParams is what OpLoadComponets takes.
#[derive(Default)]
pub struct OpLoadComponetsParams {
}

impl IntoValue for OpLoadComponetsParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLoadComponetsParams> for Val<OpLoadComponetsParams> {
    fn from(x: OpLoadComponetsParams) -> Self {
        as_val(x)
    }
}

/// OpLoadComponetsParamsRef reads a OpLoadComponetsParams through its fields.
pub struct OpLoadComponetsParamsRef(pub Ref<OpLoadComponetsParams>);

impl From<Ref<OpLoadComponetsParams>> for OpLoadComponetsParamsRef {
    fn from(r: Ref<OpLoadComponetsParams>) -> Self {
        OpLoadComponetsParamsRef(r)
    }
}

/// OpLoadComponetsReturns is what OpLoadComponets returns.
#[derive(Default)]
pub struct OpLoadComponetsReturns {
}

impl IntoValue for OpLoadComponetsReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLoadComponetsReturns> for Val<OpLoadComponetsReturns> {
    fn from(x: OpLoadComponetsReturns) -> Self {
        as_val(x)
    }
}

/// OpLoadComponetsReturnsRef reads a OpLoadComponetsReturns through its fields.
pub struct OpLoadComponetsReturnsRef(pub Ref<OpLoadComponetsReturns>);

impl From<Ref<OpLoadComponetsReturns>> for OpLoadComponetsReturnsRef {
    fn from(r: Ref<OpLoadComponetsReturns>) -> Self {
        OpLoadComponetsReturnsRef(r)
    }
}

/// The action op.#LoadComponets of vela/op.
pub const OP_LOAD_COMPONETS: Action<OpLoadComponetsParams, OpLoadComponetsReturns, OpLoadComponetsReturnsRef> = Action::new("vela/op", "op.#LoadComponets", OpLoadComponetsReturnsRef);

/// OpLoadPoliciesParams is what OpLoadPolicies takes.
#[derive(Default)]
pub struct OpLoadPoliciesParams {
}

impl IntoValue for OpLoadPoliciesParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLoadPoliciesParams> for Val<OpLoadPoliciesParams> {
    fn from(x: OpLoadPoliciesParams) -> Self {
        as_val(x)
    }
}

/// OpLoadPoliciesParamsRef reads a OpLoadPoliciesParams through its fields.
pub struct OpLoadPoliciesParamsRef(pub Ref<OpLoadPoliciesParams>);

impl From<Ref<OpLoadPoliciesParams>> for OpLoadPoliciesParamsRef {
    fn from(r: Ref<OpLoadPoliciesParams>) -> Self {
        OpLoadPoliciesParamsRef(r)
    }
}

/// OpLoadPoliciesReturns is what OpLoadPolicies returns.
#[derive(Default)]
pub struct OpLoadPoliciesReturns {
}

impl IntoValue for OpLoadPoliciesReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLoadPoliciesReturns> for Val<OpLoadPoliciesReturns> {
    fn from(x: OpLoadPoliciesReturns) -> Self {
        as_val(x)
    }
}

/// OpLoadPoliciesReturnsRef reads a OpLoadPoliciesReturns through its fields.
pub struct OpLoadPoliciesReturnsRef(pub Ref<OpLoadPoliciesReturns>);

impl From<Ref<OpLoadPoliciesReturns>> for OpLoadPoliciesReturnsRef {
    fn from(r: Ref<OpLoadPoliciesReturns>) -> Self {
        OpLoadPoliciesReturnsRef(r)
    }
}

/// The action op.#LoadPolicies of vela/op.
pub const OP_LOAD_POLICIES: Action<OpLoadPoliciesParams, OpLoadPoliciesReturns, OpLoadPoliciesReturnsRef> = Action::new("vela/op", "op.#LoadPolicies", OpLoadPoliciesReturnsRef);

/// OpLoadComponetsInOrderParams is what OpLoadComponetsInOrder takes.
#[derive(Default)]
pub struct OpLoadComponetsInOrderParams {
}

impl IntoValue for OpLoadComponetsInOrderParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLoadComponetsInOrderParams> for Val<OpLoadComponetsInOrderParams> {
    fn from(x: OpLoadComponetsInOrderParams) -> Self {
        as_val(x)
    }
}

/// OpLoadComponetsInOrderParamsRef reads a OpLoadComponetsInOrderParams through its fields.
pub struct OpLoadComponetsInOrderParamsRef(pub Ref<OpLoadComponetsInOrderParams>);

impl From<Ref<OpLoadComponetsInOrderParams>> for OpLoadComponetsInOrderParamsRef {
    fn from(r: Ref<OpLoadComponetsInOrderParams>) -> Self {
        OpLoadComponetsInOrderParamsRef(r)
    }
}

/// OpLoadComponetsInOrderReturns is what OpLoadComponetsInOrder returns.
#[derive(Default)]
pub struct OpLoadComponetsInOrderReturns {
}

impl IntoValue for OpLoadComponetsInOrderReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLoadComponetsInOrderReturns> for Val<OpLoadComponetsInOrderReturns> {
    fn from(x: OpLoadComponetsInOrderReturns) -> Self {
        as_val(x)
    }
}

/// OpLoadComponetsInOrderReturnsRef reads a OpLoadComponetsInOrderReturns through its fields.
pub struct OpLoadComponetsInOrderReturnsRef(pub Ref<OpLoadComponetsInOrderReturns>);

impl From<Ref<OpLoadComponetsInOrderReturns>> for OpLoadComponetsInOrderReturnsRef {
    fn from(r: Ref<OpLoadComponetsInOrderReturns>) -> Self {
        OpLoadComponetsInOrderReturnsRef(r)
    }
}

/// The action op.#LoadComponetsInOrder of vela/op.
pub const OP_LOAD_COMPONETS_IN_ORDER: Action<OpLoadComponetsInOrderParams, OpLoadComponetsInOrderReturns, OpLoadComponetsInOrderReturnsRef> = Action::new("vela/op", "op.#LoadComponetsInOrder", OpLoadComponetsInOrderReturnsRef);

/// OpLoadTerraformComponentsParams is what OpLoadTerraformComponents takes.
#[derive(Default)]
pub struct OpLoadTerraformComponentsParams {
}

impl IntoValue for OpLoadTerraformComponentsParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLoadTerraformComponentsParams> for Val<OpLoadTerraformComponentsParams> {
    fn from(x: OpLoadTerraformComponentsParams) -> Self {
        as_val(x)
    }
}

/// OpLoadTerraformComponentsParamsRef reads a OpLoadTerraformComponentsParams through its fields.
pub struct OpLoadTerraformComponentsParamsRef(pub Ref<OpLoadTerraformComponentsParams>);

impl From<Ref<OpLoadTerraformComponentsParams>> for OpLoadTerraformComponentsParamsRef {
    fn from(r: Ref<OpLoadTerraformComponentsParams>) -> Self {
        OpLoadTerraformComponentsParamsRef(r)
    }
}

/// OpLoadTerraformComponentsReturns is what OpLoadTerraformComponents returns.
#[derive(Default)]
pub struct OpLoadTerraformComponentsReturns {
}

impl IntoValue for OpLoadTerraformComponentsReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLoadTerraformComponentsReturns> for Val<OpLoadTerraformComponentsReturns> {
    fn from(x: OpLoadTerraformComponentsReturns) -> Self {
        as_val(x)
    }
}

/// OpLoadTerraformComponentsReturnsRef reads a OpLoadTerraformComponentsReturns through its fields.
pub struct OpLoadTerraformComponentsReturnsRef(pub Ref<OpLoadTerraformComponentsReturns>);

impl From<Ref<OpLoadTerraformComponentsReturns>> for OpLoadTerraformComponentsReturnsRef {
    fn from(r: Ref<OpLoadTerraformComponentsReturns>) -> Self {
        OpLoadTerraformComponentsReturnsRef(r)
    }
}

/// The action op.#LoadTerraformComponents of vela/op.
pub const OP_LOAD_TERRAFORM_COMPONENTS: Action<OpLoadTerraformComponentsParams, OpLoadTerraformComponentsReturns, OpLoadTerraformComponentsReturnsRef> = Action::new("vela/op", "op.#LoadTerraformComponents", OpLoadTerraformComponentsReturnsRef);

/// OpGetConnectionStatusParams is what OpGetConnectionStatus takes.
#[derive(Default)]
pub struct OpGetConnectionStatusParams {
}

impl IntoValue for OpGetConnectionStatusParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpGetConnectionStatusParams> for Val<OpGetConnectionStatusParams> {
    fn from(x: OpGetConnectionStatusParams) -> Self {
        as_val(x)
    }
}

/// OpGetConnectionStatusParamsRef reads a OpGetConnectionStatusParams through its fields.
pub struct OpGetConnectionStatusParamsRef(pub Ref<OpGetConnectionStatusParams>);

impl From<Ref<OpGetConnectionStatusParams>> for OpGetConnectionStatusParamsRef {
    fn from(r: Ref<OpGetConnectionStatusParams>) -> Self {
        OpGetConnectionStatusParamsRef(r)
    }
}

/// OpGetConnectionStatusReturns is what OpGetConnectionStatus returns.
#[derive(Default)]
pub struct OpGetConnectionStatusReturns {
}

impl IntoValue for OpGetConnectionStatusReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpGetConnectionStatusReturns> for Val<OpGetConnectionStatusReturns> {
    fn from(x: OpGetConnectionStatusReturns) -> Self {
        as_val(x)
    }
}

/// OpGetConnectionStatusReturnsRef reads a OpGetConnectionStatusReturns through its fields.
pub struct OpGetConnectionStatusReturnsRef(pub Ref<OpGetConnectionStatusReturns>);

impl From<Ref<OpGetConnectionStatusReturns>> for OpGetConnectionStatusReturnsRef {
    fn from(r: Ref<OpGetConnectionStatusReturns>) -> Self {
        OpGetConnectionStatusReturnsRef(r)
    }
}

/// The action op.#GetConnectionStatus of vela/op.
pub const OP_GET_CONNECTION_STATUS: Action<OpGetConnectionStatusParams, OpGetConnectionStatusReturns, OpGetConnectionStatusReturnsRef> = Action::new("vela/op", "op.#GetConnectionStatus", OpGetConnectionStatusReturnsRef);

/// OpCreateConfigParams is what OpCreateConfig takes.
#[derive(Default)]
pub struct OpCreateConfigParams {
}

impl IntoValue for OpCreateConfigParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpCreateConfigParams> for Val<OpCreateConfigParams> {
    fn from(x: OpCreateConfigParams) -> Self {
        as_val(x)
    }
}

/// OpCreateConfigParamsRef reads a OpCreateConfigParams through its fields.
pub struct OpCreateConfigParamsRef(pub Ref<OpCreateConfigParams>);

impl From<Ref<OpCreateConfigParams>> for OpCreateConfigParamsRef {
    fn from(r: Ref<OpCreateConfigParams>) -> Self {
        OpCreateConfigParamsRef(r)
    }
}

/// OpCreateConfigReturns is what OpCreateConfig returns.
#[derive(Default)]
pub struct OpCreateConfigReturns {
}

impl IntoValue for OpCreateConfigReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpCreateConfigReturns> for Val<OpCreateConfigReturns> {
    fn from(x: OpCreateConfigReturns) -> Self {
        as_val(x)
    }
}

/// OpCreateConfigReturnsRef reads a OpCreateConfigReturns through its fields.
pub struct OpCreateConfigReturnsRef(pub Ref<OpCreateConfigReturns>);

impl From<Ref<OpCreateConfigReturns>> for OpCreateConfigReturnsRef {
    fn from(r: Ref<OpCreateConfigReturns>) -> Self {
        OpCreateConfigReturnsRef(r)
    }
}

/// The action op.#CreateConfig of vela/op.
pub const OP_CREATE_CONFIG: Action<OpCreateConfigParams, OpCreateConfigReturns, OpCreateConfigReturnsRef> = Action::new("vela/op", "op.#CreateConfig", OpCreateConfigReturnsRef);

/// OpDeleteConfigParams is what OpDeleteConfig takes.
#[derive(Default)]
pub struct OpDeleteConfigParams {
}

impl IntoValue for OpDeleteConfigParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDeleteConfigParams> for Val<OpDeleteConfigParams> {
    fn from(x: OpDeleteConfigParams) -> Self {
        as_val(x)
    }
}

/// OpDeleteConfigParamsRef reads a OpDeleteConfigParams through its fields.
pub struct OpDeleteConfigParamsRef(pub Ref<OpDeleteConfigParams>);

impl From<Ref<OpDeleteConfigParams>> for OpDeleteConfigParamsRef {
    fn from(r: Ref<OpDeleteConfigParams>) -> Self {
        OpDeleteConfigParamsRef(r)
    }
}

/// OpDeleteConfigReturns is what OpDeleteConfig returns.
#[derive(Default)]
pub struct OpDeleteConfigReturns {
}

impl IntoValue for OpDeleteConfigReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDeleteConfigReturns> for Val<OpDeleteConfigReturns> {
    fn from(x: OpDeleteConfigReturns) -> Self {
        as_val(x)
    }
}

/// OpDeleteConfigReturnsRef reads a OpDeleteConfigReturns through its fields.
pub struct OpDeleteConfigReturnsRef(pub Ref<OpDeleteConfigReturns>);

impl From<Ref<OpDeleteConfigReturns>> for OpDeleteConfigReturnsRef {
    fn from(r: Ref<OpDeleteConfigReturns>) -> Self {
        OpDeleteConfigReturnsRef(r)
    }
}

/// The action op.#DeleteConfig of vela/op.
pub const OP_DELETE_CONFIG: Action<OpDeleteConfigParams, OpDeleteConfigReturns, OpDeleteConfigReturnsRef> = Action::new("vela/op", "op.#DeleteConfig", OpDeleteConfigReturnsRef);

/// OpReadConfigParams is what OpReadConfig takes.
#[derive(Default)]
pub struct OpReadConfigParams {
}

impl IntoValue for OpReadConfigParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpReadConfigParams> for Val<OpReadConfigParams> {
    fn from(x: OpReadConfigParams) -> Self {
        as_val(x)
    }
}

/// OpReadConfigParamsRef reads a OpReadConfigParams through its fields.
pub struct OpReadConfigParamsRef(pub Ref<OpReadConfigParams>);

impl From<Ref<OpReadConfigParams>> for OpReadConfigParamsRef {
    fn from(r: Ref<OpReadConfigParams>) -> Self {
        OpReadConfigParamsRef(r)
    }
}

/// OpReadConfigReturns is what OpReadConfig returns.
#[derive(Default)]
pub struct OpReadConfigReturns {
}

impl IntoValue for OpReadConfigReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpReadConfigReturns> for Val<OpReadConfigReturns> {
    fn from(x: OpReadConfigReturns) -> Self {
        as_val(x)
    }
}

/// OpReadConfigReturnsRef reads a OpReadConfigReturns through its fields.
pub struct OpReadConfigReturnsRef(pub Ref<OpReadConfigReturns>);

impl From<Ref<OpReadConfigReturns>> for OpReadConfigReturnsRef {
    fn from(r: Ref<OpReadConfigReturns>) -> Self {
        OpReadConfigReturnsRef(r)
    }
}

/// The action op.#ReadConfig of vela/op.
pub const OP_READ_CONFIG: Action<OpReadConfigParams, OpReadConfigReturns, OpReadConfigReturnsRef> = Action::new("vela/op", "op.#ReadConfig", OpReadConfigReturnsRef);

/// OpListConfigParams is what OpListConfig takes.
#[derive(Default)]
pub struct OpListConfigParams {
}

impl IntoValue for OpListConfigParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpListConfigParams> for Val<OpListConfigParams> {
    fn from(x: OpListConfigParams) -> Self {
        as_val(x)
    }
}

/// OpListConfigParamsRef reads a OpListConfigParams through its fields.
pub struct OpListConfigParamsRef(pub Ref<OpListConfigParams>);

impl From<Ref<OpListConfigParams>> for OpListConfigParamsRef {
    fn from(r: Ref<OpListConfigParams>) -> Self {
        OpListConfigParamsRef(r)
    }
}

/// OpListConfigReturns is what OpListConfig returns.
#[derive(Default)]
pub struct OpListConfigReturns {
}

impl IntoValue for OpListConfigReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpListConfigReturns> for Val<OpListConfigReturns> {
    fn from(x: OpListConfigReturns) -> Self {
        as_val(x)
    }
}

/// OpListConfigReturnsRef reads a OpListConfigReturns through its fields.
pub struct OpListConfigReturnsRef(pub Ref<OpListConfigReturns>);

impl From<Ref<OpListConfigReturns>> for OpListConfigReturnsRef {
    fn from(r: Ref<OpListConfigReturns>) -> Self {
        OpListConfigReturnsRef(r)
    }
}

/// The action op.#ListConfig of vela/op.
pub const OP_LIST_CONFIG: Action<OpListConfigParams, OpListConfigReturns, OpListConfigReturnsRef> = Action::new("vela/op", "op.#ListConfig", OpListConfigReturnsRef);

/// OpSendEmailParams is what OpSendEmail takes.
#[derive(Default)]
pub struct OpSendEmailParams {
}

impl IntoValue for OpSendEmailParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpSendEmailParams> for Val<OpSendEmailParams> {
    fn from(x: OpSendEmailParams) -> Self {
        as_val(x)
    }
}

/// OpSendEmailParamsRef reads a OpSendEmailParams through its fields.
pub struct OpSendEmailParamsRef(pub Ref<OpSendEmailParams>);

impl From<Ref<OpSendEmailParams>> for OpSendEmailParamsRef {
    fn from(r: Ref<OpSendEmailParams>) -> Self {
        OpSendEmailParamsRef(r)
    }
}

/// OpSendEmailReturns is what OpSendEmail returns.
#[derive(Default)]
pub struct OpSendEmailReturns {
}

impl IntoValue for OpSendEmailReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpSendEmailReturns> for Val<OpSendEmailReturns> {
    fn from(x: OpSendEmailReturns) -> Self {
        as_val(x)
    }
}

/// OpSendEmailReturnsRef reads a OpSendEmailReturns through its fields.
pub struct OpSendEmailReturnsRef(pub Ref<OpSendEmailReturns>);

impl From<Ref<OpSendEmailReturns>> for OpSendEmailReturnsRef {
    fn from(r: Ref<OpSendEmailReturns>) -> Self {
        OpSendEmailReturnsRef(r)
    }
}

/// The action op.#SendEmail of vela/op.
pub const OP_SEND_EMAIL: Action<OpSendEmailParams, OpSendEmailReturns, OpSendEmailReturnsRef> = Action::new("vela/op", "op.#SendEmail", OpSendEmailReturnsRef);

/// OpHTTPDoParams is what OpHTTPDo takes.
#[derive(Default)]
pub struct OpHTTPDoParams {
}

impl IntoValue for OpHTTPDoParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpHTTPDoParams> for Val<OpHTTPDoParams> {
    fn from(x: OpHTTPDoParams) -> Self {
        as_val(x)
    }
}

/// OpHTTPDoParamsRef reads a OpHTTPDoParams through its fields.
pub struct OpHTTPDoParamsRef(pub Ref<OpHTTPDoParams>);

impl From<Ref<OpHTTPDoParams>> for OpHTTPDoParamsRef {
    fn from(r: Ref<OpHTTPDoParams>) -> Self {
        OpHTTPDoParamsRef(r)
    }
}

/// OpHTTPDoReturns is what OpHTTPDo returns.
#[derive(Default)]
pub struct OpHTTPDoReturns {
}

impl IntoValue for OpHTTPDoReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpHTTPDoReturns> for Val<OpHTTPDoReturns> {
    fn from(x: OpHTTPDoReturns) -> Self {
        as_val(x)
    }
}

/// OpHTTPDoReturnsRef reads a OpHTTPDoReturns through its fields.
pub struct OpHTTPDoReturnsRef(pub Ref<OpHTTPDoReturns>);

impl From<Ref<OpHTTPDoReturns>> for OpHTTPDoReturnsRef {
    fn from(r: Ref<OpHTTPDoReturns>) -> Self {
        OpHTTPDoReturnsRef(r)
    }
}

/// The action op.#HTTPDo of vela/op.
pub const OP_HTTP_DO: Action<OpHTTPDoParams, OpHTTPDoReturns, OpHTTPDoReturnsRef> = Action::new("vela/op", "op.#HTTPDo", OpHTTPDoReturnsRef);

/// OpApplyParams is what OpApply takes.
#[derive(Default)]
pub struct OpApplyParams {
}

impl IntoValue for OpApplyParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpApplyParams> for Val<OpApplyParams> {
    fn from(x: OpApplyParams) -> Self {
        as_val(x)
    }
}

/// OpApplyParamsRef reads a OpApplyParams through its fields.
pub struct OpApplyParamsRef(pub Ref<OpApplyParams>);

impl From<Ref<OpApplyParams>> for OpApplyParamsRef {
    fn from(r: Ref<OpApplyParams>) -> Self {
        OpApplyParamsRef(r)
    }
}

/// OpApplyReturns is what OpApply returns.
#[derive(Default)]
pub struct OpApplyReturns {
}

impl IntoValue for OpApplyReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpApplyReturns> for Val<OpApplyReturns> {
    fn from(x: OpApplyReturns) -> Self {
        as_val(x)
    }
}

/// OpApplyReturnsRef reads a OpApplyReturns through its fields.
pub struct OpApplyReturnsRef(pub Ref<OpApplyReturns>);

impl From<Ref<OpApplyReturns>> for OpApplyReturnsRef {
    fn from(r: Ref<OpApplyReturns>) -> Self {
        OpApplyReturnsRef(r)
    }
}

/// The action op.#Apply of vela/op.
pub const OP_APPLY: Action<OpApplyParams, OpApplyReturns, OpApplyReturnsRef> = Action::new("vela/op", "op.#Apply", OpApplyReturnsRef);

/// OpPatchParams is what OpPatch takes.
#[derive(Default)]
pub struct OpPatchParams {
}

impl IntoValue for OpPatchParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpPatchParams> for Val<OpPatchParams> {
    fn from(x: OpPatchParams) -> Self {
        as_val(x)
    }
}

/// OpPatchParamsRef reads a OpPatchParams through its fields.
pub struct OpPatchParamsRef(pub Ref<OpPatchParams>);

impl From<Ref<OpPatchParams>> for OpPatchParamsRef {
    fn from(r: Ref<OpPatchParams>) -> Self {
        OpPatchParamsRef(r)
    }
}

/// OpPatchReturns is what OpPatch returns.
#[derive(Default)]
pub struct OpPatchReturns {
}

impl IntoValue for OpPatchReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpPatchReturns> for Val<OpPatchReturns> {
    fn from(x: OpPatchReturns) -> Self {
        as_val(x)
    }
}

/// OpPatchReturnsRef reads a OpPatchReturns through its fields.
pub struct OpPatchReturnsRef(pub Ref<OpPatchReturns>);

impl From<Ref<OpPatchReturns>> for OpPatchReturnsRef {
    fn from(r: Ref<OpPatchReturns>) -> Self {
        OpPatchReturnsRef(r)
    }
}

/// The action op.#Patch of vela/op.
pub const OP_PATCH: Action<OpPatchParams, OpPatchReturns, OpPatchReturnsRef> = Action::new("vela/op", "op.#Patch", OpPatchReturnsRef);

/// OpApplyInParallelParams is what OpApplyInParallel takes.
#[derive(Default)]
pub struct OpApplyInParallelParams {
}

impl IntoValue for OpApplyInParallelParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpApplyInParallelParams> for Val<OpApplyInParallelParams> {
    fn from(x: OpApplyInParallelParams) -> Self {
        as_val(x)
    }
}

/// OpApplyInParallelParamsRef reads a OpApplyInParallelParams through its fields.
pub struct OpApplyInParallelParamsRef(pub Ref<OpApplyInParallelParams>);

impl From<Ref<OpApplyInParallelParams>> for OpApplyInParallelParamsRef {
    fn from(r: Ref<OpApplyInParallelParams>) -> Self {
        OpApplyInParallelParamsRef(r)
    }
}

/// OpApplyInParallelReturns is what OpApplyInParallel returns.
#[derive(Default)]
pub struct OpApplyInParallelReturns {
}

impl IntoValue for OpApplyInParallelReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpApplyInParallelReturns> for Val<OpApplyInParallelReturns> {
    fn from(x: OpApplyInParallelReturns) -> Self {
        as_val(x)
    }
}

/// OpApplyInParallelReturnsRef reads a OpApplyInParallelReturns through its fields.
pub struct OpApplyInParallelReturnsRef(pub Ref<OpApplyInParallelReturns>);

impl From<Ref<OpApplyInParallelReturns>> for OpApplyInParallelReturnsRef {
    fn from(r: Ref<OpApplyInParallelReturns>) -> Self {
        OpApplyInParallelReturnsRef(r)
    }
}

/// The action op.#ApplyInParallel of vela/op.
pub const OP_APPLY_IN_PARALLEL: Action<OpApplyInParallelParams, OpApplyInParallelReturns, OpApplyInParallelReturnsRef> = Action::new("vela/op", "op.#ApplyInParallel", OpApplyInParallelReturnsRef);

/// OpReadParams is what OpRead takes.
#[derive(Default)]
pub struct OpReadParams {
}

impl IntoValue for OpReadParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpReadParams> for Val<OpReadParams> {
    fn from(x: OpReadParams) -> Self {
        as_val(x)
    }
}

/// OpReadParamsRef reads a OpReadParams through its fields.
pub struct OpReadParamsRef(pub Ref<OpReadParams>);

impl From<Ref<OpReadParams>> for OpReadParamsRef {
    fn from(r: Ref<OpReadParams>) -> Self {
        OpReadParamsRef(r)
    }
}

/// OpReadReturns is what OpRead returns.
#[derive(Default)]
pub struct OpReadReturns {
}

impl IntoValue for OpReadReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpReadReturns> for Val<OpReadReturns> {
    fn from(x: OpReadReturns) -> Self {
        as_val(x)
    }
}

/// OpReadReturnsRef reads a OpReadReturns through its fields.
pub struct OpReadReturnsRef(pub Ref<OpReadReturns>);

impl From<Ref<OpReadReturns>> for OpReadReturnsRef {
    fn from(r: Ref<OpReadReturns>) -> Self {
        OpReadReturnsRef(r)
    }
}

/// The action op.#Read of vela/op.
pub const OP_READ: Action<OpReadParams, OpReadReturns, OpReadReturnsRef> = Action::new("vela/op", "op.#Read", OpReadReturnsRef);

/// OpListParams is what OpList takes.
#[derive(Default)]
pub struct OpListParams {
}

impl IntoValue for OpListParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpListParams> for Val<OpListParams> {
    fn from(x: OpListParams) -> Self {
        as_val(x)
    }
}

/// OpListParamsRef reads a OpListParams through its fields.
pub struct OpListParamsRef(pub Ref<OpListParams>);

impl From<Ref<OpListParams>> for OpListParamsRef {
    fn from(r: Ref<OpListParams>) -> Self {
        OpListParamsRef(r)
    }
}

/// OpListReturns is what OpList returns.
#[derive(Default)]
pub struct OpListReturns {
}

impl IntoValue for OpListReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpListReturns> for Val<OpListReturns> {
    fn from(x: OpListReturns) -> Self {
        as_val(x)
    }
}

/// OpListReturnsRef reads a OpListReturns through its fields.
pub struct OpListReturnsRef(pub Ref<OpListReturns>);

impl From<Ref<OpListReturns>> for OpListReturnsRef {
    fn from(r: Ref<OpListReturns>) -> Self {
        OpListReturnsRef(r)
    }
}

/// The action op.#List of vela/op.
pub const OP_LIST: Action<OpListParams, OpListReturns, OpListReturnsRef> = Action::new("vela/op", "op.#List", OpListReturnsRef);

/// OpDeleteParams is what OpDelete takes.
#[derive(Default)]
pub struct OpDeleteParams {
}

impl IntoValue for OpDeleteParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDeleteParams> for Val<OpDeleteParams> {
    fn from(x: OpDeleteParams) -> Self {
        as_val(x)
    }
}

/// OpDeleteParamsRef reads a OpDeleteParams through its fields.
pub struct OpDeleteParamsRef(pub Ref<OpDeleteParams>);

impl From<Ref<OpDeleteParams>> for OpDeleteParamsRef {
    fn from(r: Ref<OpDeleteParams>) -> Self {
        OpDeleteParamsRef(r)
    }
}

/// OpDeleteReturns is what OpDelete returns.
#[derive(Default)]
pub struct OpDeleteReturns {
}

impl IntoValue for OpDeleteReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDeleteReturns> for Val<OpDeleteReturns> {
    fn from(x: OpDeleteReturns) -> Self {
        as_val(x)
    }
}

/// OpDeleteReturnsRef reads a OpDeleteReturns through its fields.
pub struct OpDeleteReturnsRef(pub Ref<OpDeleteReturns>);

impl From<Ref<OpDeleteReturns>> for OpDeleteReturnsRef {
    fn from(r: Ref<OpDeleteReturns>) -> Self {
        OpDeleteReturnsRef(r)
    }
}

/// The action op.#Delete of vela/op.
pub const OP_DELETE: Action<OpDeleteParams, OpDeleteReturns, OpDeleteReturnsRef> = Action::new("vela/op", "op.#Delete", OpDeleteReturnsRef);

/// OpPromCheckParams is what OpPromCheck takes.
#[derive(Default)]
pub struct OpPromCheckParams {
}

impl IntoValue for OpPromCheckParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpPromCheckParams> for Val<OpPromCheckParams> {
    fn from(x: OpPromCheckParams) -> Self {
        as_val(x)
    }
}

/// OpPromCheckParamsRef reads a OpPromCheckParams through its fields.
pub struct OpPromCheckParamsRef(pub Ref<OpPromCheckParams>);

impl From<Ref<OpPromCheckParams>> for OpPromCheckParamsRef {
    fn from(r: Ref<OpPromCheckParams>) -> Self {
        OpPromCheckParamsRef(r)
    }
}

/// OpPromCheckReturns is what OpPromCheck returns.
#[derive(Default)]
pub struct OpPromCheckReturns {
}

impl IntoValue for OpPromCheckReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpPromCheckReturns> for Val<OpPromCheckReturns> {
    fn from(x: OpPromCheckReturns) -> Self {
        as_val(x)
    }
}

/// OpPromCheckReturnsRef reads a OpPromCheckReturns through its fields.
pub struct OpPromCheckReturnsRef(pub Ref<OpPromCheckReturns>);

impl From<Ref<OpPromCheckReturns>> for OpPromCheckReturnsRef {
    fn from(r: Ref<OpPromCheckReturns>) -> Self {
        OpPromCheckReturnsRef(r)
    }
}

/// The action op.#PromCheck of vela/op.
pub const OP_PROM_CHECK: Action<OpPromCheckParams, OpPromCheckReturns, OpPromCheckReturnsRef> = Action::new("vela/op", "op.#PromCheck", OpPromCheckReturnsRef);

/// OpDateToTimestampParams is what OpDateToTimestamp takes.
#[derive(Default)]
pub struct OpDateToTimestampParams {
}

impl IntoValue for OpDateToTimestampParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDateToTimestampParams> for Val<OpDateToTimestampParams> {
    fn from(x: OpDateToTimestampParams) -> Self {
        as_val(x)
    }
}

/// OpDateToTimestampParamsRef reads a OpDateToTimestampParams through its fields.
pub struct OpDateToTimestampParamsRef(pub Ref<OpDateToTimestampParams>);

impl From<Ref<OpDateToTimestampParams>> for OpDateToTimestampParamsRef {
    fn from(r: Ref<OpDateToTimestampParams>) -> Self {
        OpDateToTimestampParamsRef(r)
    }
}

/// OpDateToTimestampReturns is what OpDateToTimestamp returns.
#[derive(Default)]
pub struct OpDateToTimestampReturns {
}

impl IntoValue for OpDateToTimestampReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDateToTimestampReturns> for Val<OpDateToTimestampReturns> {
    fn from(x: OpDateToTimestampReturns) -> Self {
        as_val(x)
    }
}

/// OpDateToTimestampReturnsRef reads a OpDateToTimestampReturns through its fields.
pub struct OpDateToTimestampReturnsRef(pub Ref<OpDateToTimestampReturns>);

impl From<Ref<OpDateToTimestampReturns>> for OpDateToTimestampReturnsRef {
    fn from(r: Ref<OpDateToTimestampReturns>) -> Self {
        OpDateToTimestampReturnsRef(r)
    }
}

/// The action op.#DateToTimestamp of vela/op.
pub const OP_DATE_TO_TIMESTAMP: Action<OpDateToTimestampParams, OpDateToTimestampReturns, OpDateToTimestampReturnsRef> = Action::new("vela/op", "op.#DateToTimestamp", OpDateToTimestampReturnsRef);

/// OpTimestampToDateParams is what OpTimestampToDate takes.
#[derive(Default)]
pub struct OpTimestampToDateParams {
}

impl IntoValue for OpTimestampToDateParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpTimestampToDateParams> for Val<OpTimestampToDateParams> {
    fn from(x: OpTimestampToDateParams) -> Self {
        as_val(x)
    }
}

/// OpTimestampToDateParamsRef reads a OpTimestampToDateParams through its fields.
pub struct OpTimestampToDateParamsRef(pub Ref<OpTimestampToDateParams>);

impl From<Ref<OpTimestampToDateParams>> for OpTimestampToDateParamsRef {
    fn from(r: Ref<OpTimestampToDateParams>) -> Self {
        OpTimestampToDateParamsRef(r)
    }
}

/// OpTimestampToDateReturns is what OpTimestampToDate returns.
#[derive(Default)]
pub struct OpTimestampToDateReturns {
}

impl IntoValue for OpTimestampToDateReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpTimestampToDateReturns> for Val<OpTimestampToDateReturns> {
    fn from(x: OpTimestampToDateReturns) -> Self {
        as_val(x)
    }
}

/// OpTimestampToDateReturnsRef reads a OpTimestampToDateReturns through its fields.
pub struct OpTimestampToDateReturnsRef(pub Ref<OpTimestampToDateReturns>);

impl From<Ref<OpTimestampToDateReturns>> for OpTimestampToDateReturnsRef {
    fn from(r: Ref<OpTimestampToDateReturns>) -> Self {
        OpTimestampToDateReturnsRef(r)
    }
}

/// The action op.#TimestampToDate of vela/op.
pub const OP_TIMESTAMP_TO_DATE: Action<OpTimestampToDateParams, OpTimestampToDateReturns, OpTimestampToDateReturnsRef> = Action::new("vela/op", "op.#TimestampToDate", OpTimestampToDateReturnsRef);

/// OpPatchK8sObjectParams is what OpPatchK8sObject takes.
#[derive(Default)]
pub struct OpPatchK8sObjectParams {
}

impl IntoValue for OpPatchK8sObjectParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpPatchK8sObjectParams> for Val<OpPatchK8sObjectParams> {
    fn from(x: OpPatchK8sObjectParams) -> Self {
        as_val(x)
    }
}

/// OpPatchK8sObjectParamsRef reads a OpPatchK8sObjectParams through its fields.
pub struct OpPatchK8sObjectParamsRef(pub Ref<OpPatchK8sObjectParams>);

impl From<Ref<OpPatchK8sObjectParams>> for OpPatchK8sObjectParamsRef {
    fn from(r: Ref<OpPatchK8sObjectParams>) -> Self {
        OpPatchK8sObjectParamsRef(r)
    }
}

/// OpPatchK8sObjectReturns is what OpPatchK8sObject returns.
#[derive(Default)]
pub struct OpPatchK8sObjectReturns {
}

impl IntoValue for OpPatchK8sObjectReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpPatchK8sObjectReturns> for Val<OpPatchK8sObjectReturns> {
    fn from(x: OpPatchK8sObjectReturns) -> Self {
        as_val(x)
    }
}

/// OpPatchK8sObjectReturnsRef reads a OpPatchK8sObjectReturns through its fields.
pub struct OpPatchK8sObjectReturnsRef(pub Ref<OpPatchK8sObjectReturns>);

impl From<Ref<OpPatchK8sObjectReturns>> for OpPatchK8sObjectReturnsRef {
    fn from(r: Ref<OpPatchK8sObjectReturns>) -> Self {
        OpPatchK8sObjectReturnsRef(r)
    }
}

/// The action op.#PatchK8sObject of vela/op.
pub const OP_PATCH_K8S_OBJECT: Action<OpPatchK8sObjectParams, OpPatchK8sObjectReturns, OpPatchK8sObjectReturnsRef> = Action::new("vela/op", "op.#PatchK8sObject", OpPatchK8sObjectReturnsRef);

/// OpConvertStringParams is what OpConvertString takes.
#[derive(Default)]
pub struct OpConvertStringParams {
}

impl IntoValue for OpConvertStringParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpConvertStringParams> for Val<OpConvertStringParams> {
    fn from(x: OpConvertStringParams) -> Self {
        as_val(x)
    }
}

/// OpConvertStringParamsRef reads a OpConvertStringParams through its fields.
pub struct OpConvertStringParamsRef(pub Ref<OpConvertStringParams>);

impl From<Ref<OpConvertStringParams>> for OpConvertStringParamsRef {
    fn from(r: Ref<OpConvertStringParams>) -> Self {
        OpConvertStringParamsRef(r)
    }
}

/// OpConvertStringReturns is what OpConvertString returns.
#[derive(Default)]
pub struct OpConvertStringReturns {
}

impl IntoValue for OpConvertStringReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpConvertStringReturns> for Val<OpConvertStringReturns> {
    fn from(x: OpConvertStringReturns) -> Self {
        as_val(x)
    }
}

/// OpConvertStringReturnsRef reads a OpConvertStringReturns through its fields.
pub struct OpConvertStringReturnsRef(pub Ref<OpConvertStringReturns>);

impl From<Ref<OpConvertStringReturns>> for OpConvertStringReturnsRef {
    fn from(r: Ref<OpConvertStringReturns>) -> Self {
        OpConvertStringReturnsRef(r)
    }
}

/// The action op.#ConvertString of vela/op.
pub const OP_CONVERT_STRING: Action<OpConvertStringParams, OpConvertStringReturns, OpConvertStringReturnsRef> = Action::new("vela/op", "op.#ConvertString", OpConvertStringReturnsRef);

/// OpLogParams is what OpLog takes.
#[derive(Default)]
pub struct OpLogParams {
}

impl IntoValue for OpLogParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLogParams> for Val<OpLogParams> {
    fn from(x: OpLogParams) -> Self {
        as_val(x)
    }
}

/// OpLogParamsRef reads a OpLogParams through its fields.
pub struct OpLogParamsRef(pub Ref<OpLogParams>);

impl From<Ref<OpLogParams>> for OpLogParamsRef {
    fn from(r: Ref<OpLogParams>) -> Self {
        OpLogParamsRef(r)
    }
}

/// OpLogReturns is what OpLog returns.
#[derive(Default)]
pub struct OpLogReturns {
}

impl IntoValue for OpLogReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpLogReturns> for Val<OpLogReturns> {
    fn from(x: OpLogReturns) -> Self {
        as_val(x)
    }
}

/// OpLogReturnsRef reads a OpLogReturns through its fields.
pub struct OpLogReturnsRef(pub Ref<OpLogReturns>);

impl From<Ref<OpLogReturns>> for OpLogReturnsRef {
    fn from(r: Ref<OpLogReturns>) -> Self {
        OpLogReturnsRef(r)
    }
}

/// The action op.#Log of vela/op.
pub const OP_LOG: Action<OpLogParams, OpLogReturns, OpLogReturnsRef> = Action::new("vela/op", "op.#Log", OpLogReturnsRef);

/// OpDoVarParams is what OpDoVar takes.
#[derive(Default)]
pub struct OpDoVarParams {
}

impl IntoValue for OpDoVarParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDoVarParams> for Val<OpDoVarParams> {
    fn from(x: OpDoVarParams) -> Self {
        as_val(x)
    }
}

/// OpDoVarParamsRef reads a OpDoVarParams through its fields.
pub struct OpDoVarParamsRef(pub Ref<OpDoVarParams>);

impl From<Ref<OpDoVarParams>> for OpDoVarParamsRef {
    fn from(r: Ref<OpDoVarParams>) -> Self {
        OpDoVarParamsRef(r)
    }
}

/// OpDoVarReturns is what OpDoVar returns.
#[derive(Default)]
pub struct OpDoVarReturns {
}

impl IntoValue for OpDoVarReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpDoVarReturns> for Val<OpDoVarReturns> {
    fn from(x: OpDoVarReturns) -> Self {
        as_val(x)
    }
}

/// OpDoVarReturnsRef reads a OpDoVarReturns through its fields.
pub struct OpDoVarReturnsRef(pub Ref<OpDoVarReturns>);

impl From<Ref<OpDoVarReturns>> for OpDoVarReturnsRef {
    fn from(r: Ref<OpDoVarReturns>) -> Self {
        OpDoVarReturnsRef(r)
    }
}

/// The action op.#DoVar of vela/op.
pub const OP_DO_VAR: Action<OpDoVarParams, OpDoVarReturns, OpDoVarReturnsRef> = Action::new("vela/op", "op.#DoVar", OpDoVarReturnsRef);

/// OpConditionalWaitParams is what OpConditionalWait takes.
#[derive(Default)]
pub struct OpConditionalWaitParams {
}

impl IntoValue for OpConditionalWaitParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpConditionalWaitParams> for Val<OpConditionalWaitParams> {
    fn from(x: OpConditionalWaitParams) -> Self {
        as_val(x)
    }
}

/// OpConditionalWaitParamsRef reads a OpConditionalWaitParams through its fields.
pub struct OpConditionalWaitParamsRef(pub Ref<OpConditionalWaitParams>);

impl From<Ref<OpConditionalWaitParams>> for OpConditionalWaitParamsRef {
    fn from(r: Ref<OpConditionalWaitParams>) -> Self {
        OpConditionalWaitParamsRef(r)
    }
}

/// OpConditionalWaitReturns is what OpConditionalWait returns.
#[derive(Default)]
pub struct OpConditionalWaitReturns {
}

impl IntoValue for OpConditionalWaitReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpConditionalWaitReturns> for Val<OpConditionalWaitReturns> {
    fn from(x: OpConditionalWaitReturns) -> Self {
        as_val(x)
    }
}

/// OpConditionalWaitReturnsRef reads a OpConditionalWaitReturns through its fields.
pub struct OpConditionalWaitReturnsRef(pub Ref<OpConditionalWaitReturns>);

impl From<Ref<OpConditionalWaitReturns>> for OpConditionalWaitReturnsRef {
    fn from(r: Ref<OpConditionalWaitReturns>) -> Self {
        OpConditionalWaitReturnsRef(r)
    }
}

/// The action op.#ConditionalWait of vela/op.
pub const OP_CONDITIONAL_WAIT: Action<OpConditionalWaitParams, OpConditionalWaitReturns, OpConditionalWaitReturnsRef> = Action::new("vela/op", "op.#ConditionalWait", OpConditionalWaitReturnsRef);

/// OpSuspendParams is what OpSuspend takes.
#[derive(Default)]
pub struct OpSuspendParams {
}

impl IntoValue for OpSuspendParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpSuspendParams> for Val<OpSuspendParams> {
    fn from(x: OpSuspendParams) -> Self {
        as_val(x)
    }
}

/// OpSuspendParamsRef reads a OpSuspendParams through its fields.
pub struct OpSuspendParamsRef(pub Ref<OpSuspendParams>);

impl From<Ref<OpSuspendParams>> for OpSuspendParamsRef {
    fn from(r: Ref<OpSuspendParams>) -> Self {
        OpSuspendParamsRef(r)
    }
}

/// OpSuspendReturns is what OpSuspend returns.
#[derive(Default)]
pub struct OpSuspendReturns {
}

impl IntoValue for OpSuspendReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpSuspendReturns> for Val<OpSuspendReturns> {
    fn from(x: OpSuspendReturns) -> Self {
        as_val(x)
    }
}

/// OpSuspendReturnsRef reads a OpSuspendReturns through its fields.
pub struct OpSuspendReturnsRef(pub Ref<OpSuspendReturns>);

impl From<Ref<OpSuspendReturns>> for OpSuspendReturnsRef {
    fn from(r: Ref<OpSuspendReturns>) -> Self {
        OpSuspendReturnsRef(r)
    }
}

/// The action op.#Suspend of vela/op.
pub const OP_SUSPEND: Action<OpSuspendParams, OpSuspendReturns, OpSuspendReturnsRef> = Action::new("vela/op", "op.#Suspend", OpSuspendReturnsRef);

/// OpBreakParams is what OpBreak takes.
#[derive(Default)]
pub struct OpBreakParams {
}

impl IntoValue for OpBreakParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpBreakParams> for Val<OpBreakParams> {
    fn from(x: OpBreakParams) -> Self {
        as_val(x)
    }
}

/// OpBreakParamsRef reads a OpBreakParams through its fields.
pub struct OpBreakParamsRef(pub Ref<OpBreakParams>);

impl From<Ref<OpBreakParams>> for OpBreakParamsRef {
    fn from(r: Ref<OpBreakParams>) -> Self {
        OpBreakParamsRef(r)
    }
}

/// OpBreakReturns is what OpBreak returns.
#[derive(Default)]
pub struct OpBreakReturns {
}

impl IntoValue for OpBreakReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpBreakReturns> for Val<OpBreakReturns> {
    fn from(x: OpBreakReturns) -> Self {
        as_val(x)
    }
}

/// OpBreakReturnsRef reads a OpBreakReturns through its fields.
pub struct OpBreakReturnsRef(pub Ref<OpBreakReturns>);

impl From<Ref<OpBreakReturns>> for OpBreakReturnsRef {
    fn from(r: Ref<OpBreakReturns>) -> Self {
        OpBreakReturnsRef(r)
    }
}

/// The action op.#Break of vela/op.
pub const OP_BREAK: Action<OpBreakParams, OpBreakReturns, OpBreakReturnsRef> = Action::new("vela/op", "op.#Break", OpBreakReturnsRef);

/// OpFailParams is what OpFail takes.
#[derive(Default)]
pub struct OpFailParams {
}

impl IntoValue for OpFailParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpFailParams> for Val<OpFailParams> {
    fn from(x: OpFailParams) -> Self {
        as_val(x)
    }
}

/// OpFailParamsRef reads a OpFailParams through its fields.
pub struct OpFailParamsRef(pub Ref<OpFailParams>);

impl From<Ref<OpFailParams>> for OpFailParamsRef {
    fn from(r: Ref<OpFailParams>) -> Self {
        OpFailParamsRef(r)
    }
}

/// OpFailReturns is what OpFail returns.
#[derive(Default)]
pub struct OpFailReturns {
}

impl IntoValue for OpFailReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpFailReturns> for Val<OpFailReturns> {
    fn from(x: OpFailReturns) -> Self {
        as_val(x)
    }
}

/// OpFailReturnsRef reads a OpFailReturns through its fields.
pub struct OpFailReturnsRef(pub Ref<OpFailReturns>);

impl From<Ref<OpFailReturns>> for OpFailReturnsRef {
    fn from(r: Ref<OpFailReturns>) -> Self {
        OpFailReturnsRef(r)
    }
}

/// The action op.#Fail of vela/op.
pub const OP_FAIL: Action<OpFailParams, OpFailReturns, OpFailReturnsRef> = Action::new("vela/op", "op.#Fail", OpFailReturnsRef);

/// OpMessageParams is what OpMessage takes.
#[derive(Default)]
pub struct OpMessageParams {
}

impl IntoValue for OpMessageParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpMessageParams> for Val<OpMessageParams> {
    fn from(x: OpMessageParams) -> Self {
        as_val(x)
    }
}

/// OpMessageParamsRef reads a OpMessageParams through its fields.
pub struct OpMessageParamsRef(pub Ref<OpMessageParams>);

impl From<Ref<OpMessageParams>> for OpMessageParamsRef {
    fn from(r: Ref<OpMessageParams>) -> Self {
        OpMessageParamsRef(r)
    }
}

/// OpMessageReturns is what OpMessage returns.
#[derive(Default)]
pub struct OpMessageReturns {
}

impl IntoValue for OpMessageReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OpMessageReturns> for Val<OpMessageReturns> {
    fn from(x: OpMessageReturns) -> Self {
        as_val(x)
    }
}

/// OpMessageReturnsRef reads a OpMessageReturns through its fields.
pub struct OpMessageReturnsRef(pub Ref<OpMessageReturns>);

impl From<Ref<OpMessageReturns>> for OpMessageReturnsRef {
    fn from(r: Ref<OpMessageReturns>) -> Self {
        OpMessageReturnsRef(r)
    }
}

/// The action op.#Message of vela/op.
pub const OP_MESSAGE: Action<OpMessageParams, OpMessageReturns, OpMessageReturnsRef> = Action::new("vela/op", "op.#Message", OpMessageReturnsRef);

/// OperationDispatchParamsSelector is generated.
#[derive(Default)]
pub struct OperationDispatchParamsSelector {
    pub component_type: Val<String>,
    pub match_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for OperationDispatchParamsSelector {
    fn into_value(self) -> Value {
        fields(vec![("componentType", self.component_type.into_value()), ("matchLabels", self.match_labels.into_value())])
    }
}

impl From<OperationDispatchParamsSelector> for Val<OperationDispatchParamsSelector> {
    fn from(x: OperationDispatchParamsSelector) -> Self {
        as_val(x)
    }
}

/// OperationDispatchParamsSelectorRef reads a OperationDispatchParamsSelector through its fields.
pub struct OperationDispatchParamsSelectorRef(pub Ref<OperationDispatchParamsSelector>);

impl From<Ref<OperationDispatchParamsSelector>> for OperationDispatchParamsSelectorRef {
    fn from(r: Ref<OperationDispatchParamsSelector>) -> Self {
        OperationDispatchParamsSelectorRef(r)
    }
}

impl OperationDispatchParamsSelectorRef {
    pub fn component_type(&self) -> Ref<String> {
        self.0.child("componentType")
    }
    pub fn match_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("matchLabels")
    }
}

/// OperationDispatchParams is what OperationDispatch takes.
#[derive(Default)]
pub struct OperationDispatchParams {
    /// Which components, by all that is given.
    pub selector: Val<OperationDispatchParamsSelector>,
    /// The OperationTemplate each child runs, which the template of this Operation must name in a step.
    pub template: Val<String>,
    /// The cluster the children act on. The step's own, if left out.
    pub cluster: Val<String>,
    pub parameters: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub inherit_parameters: Val<Vec<Val<String>>>,
    pub on_child_failure: Val<Value>,
    pub on_missing: Val<String>,
    pub retention: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for OperationDispatchParams {
    fn into_value(self) -> Value {
        fields(vec![("selector", self.selector.into_value()), ("template", self.template.into_value()), ("cluster", self.cluster.into_value()), ("parameters", self.parameters.into_value()), ("inheritParameters", self.inherit_parameters.into_value()), ("onChildFailure", self.on_child_failure.into_value()), ("onMissing", self.on_missing.into_value()), ("retention", self.retention.into_value())])
    }
}

impl From<OperationDispatchParams> for Val<OperationDispatchParams> {
    fn from(x: OperationDispatchParams) -> Self {
        as_val(x)
    }
}

/// OperationDispatchParamsRef reads a OperationDispatchParams through its fields.
pub struct OperationDispatchParamsRef(pub Ref<OperationDispatchParams>);

impl From<Ref<OperationDispatchParams>> for OperationDispatchParamsRef {
    fn from(r: Ref<OperationDispatchParams>) -> Self {
        OperationDispatchParamsRef(r)
    }
}

impl OperationDispatchParamsRef {
    pub fn selector(&self) -> OperationDispatchParamsSelectorRef {
        OperationDispatchParamsSelectorRef(self.0.child("selector"))
    }
    pub fn template(&self) -> Ref<String> {
        self.0.child("template")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn parameters(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("parameters")
    }
    pub fn inherit_parameters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("inheritParameters")
    }
    pub fn on_child_failure(&self) -> Ref<Value> {
        self.0.child("onChildFailure")
    }
    pub fn on_missing(&self) -> Ref<String> {
        self.0.child("onMissing")
    }
    pub fn retention(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("retention")
    }
}

/// OperationDispatchReturnsChildren is generated.
#[derive(Default)]
pub struct OperationDispatchReturnsChildren {
    pub name: Val<String>,
    pub step: Val<String>,
    pub template: Val<String>,
    pub component: Val<String>,
    pub cluster: Val<String>,
    pub phase: Val<String>,
    pub message: Val<String>,
}

impl IntoValue for OperationDispatchReturnsChildren {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("step", self.step.into_value()), ("template", self.template.into_value()), ("component", self.component.into_value()), ("cluster", self.cluster.into_value()), ("phase", self.phase.into_value()), ("message", self.message.into_value())])
    }
}

impl From<OperationDispatchReturnsChildren> for Val<OperationDispatchReturnsChildren> {
    fn from(x: OperationDispatchReturnsChildren) -> Self {
        as_val(x)
    }
}

/// OperationDispatchReturnsChildrenRef reads a OperationDispatchReturnsChildren through its fields.
pub struct OperationDispatchReturnsChildrenRef(pub Ref<OperationDispatchReturnsChildren>);

impl From<Ref<OperationDispatchReturnsChildren>> for OperationDispatchReturnsChildrenRef {
    fn from(r: Ref<OperationDispatchReturnsChildren>) -> Self {
        OperationDispatchReturnsChildrenRef(r)
    }
}

impl OperationDispatchReturnsChildrenRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn step(&self) -> Ref<String> {
        self.0.child("step")
    }
    pub fn template(&self) -> Ref<String> {
        self.0.child("template")
    }
    pub fn component(&self) -> Ref<String> {
        self.0.child("component")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn phase(&self) -> Ref<String> {
        self.0.child("phase")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// OperationDispatchReturns is what OperationDispatch returns.
#[derive(Default)]
pub struct OperationDispatchReturns {
    pub succeeded: Val<i64>,
    pub failed: Val<i64>,
    pub children: Val<Vec<Val<OperationDispatchReturnsChildren>>>,
}

impl IntoValue for OperationDispatchReturns {
    fn into_value(self) -> Value {
        fields(vec![("succeeded", self.succeeded.into_value()), ("failed", self.failed.into_value()), ("children", self.children.into_value())])
    }
}

impl From<OperationDispatchReturns> for Val<OperationDispatchReturns> {
    fn from(x: OperationDispatchReturns) -> Self {
        as_val(x)
    }
}

/// OperationDispatchReturnsRef reads a OperationDispatchReturns through its fields.
pub struct OperationDispatchReturnsRef(pub Ref<OperationDispatchReturns>);

impl From<Ref<OperationDispatchReturns>> for OperationDispatchReturnsRef {
    fn from(r: Ref<OperationDispatchReturns>) -> Self {
        OperationDispatchReturnsRef(r)
    }
}

impl OperationDispatchReturnsRef {
    pub fn succeeded(&self) -> Ref<i64> {
        self.0.child("succeeded")
    }
    pub fn failed(&self) -> Ref<i64> {
        self.0.child("failed")
    }
    pub fn children(&self) -> Ref<Vec<Val<OperationDispatchReturnsChildren>>> {
        self.0.child("children")
    }
}

/// The action operation.#Dispatch of vela/operation.
pub const OPERATION_DISPATCH: Action<OperationDispatchParams, OperationDispatchReturns, OperationDispatchReturnsRef> = Action::new("vela/operation", "operation.#Dispatch", OperationDispatchReturnsRef);

/// OperationControlWorkflowParams is what OperationControlWorkflow takes.
#[derive(Default)]
pub struct OperationControlWorkflowParams {
    pub action: Val<String>,
    /// The step to restart from. From the start, if left out or empty.
    pub step: Val<String>,
}

impl IntoValue for OperationControlWorkflowParams {
    fn into_value(self) -> Value {
        fields(vec![("action", self.action.into_value()), ("step", self.step.into_value())])
    }
}

impl From<OperationControlWorkflowParams> for Val<OperationControlWorkflowParams> {
    fn from(x: OperationControlWorkflowParams) -> Self {
        as_val(x)
    }
}

/// OperationControlWorkflowParamsRef reads a OperationControlWorkflowParams through its fields.
pub struct OperationControlWorkflowParamsRef(pub Ref<OperationControlWorkflowParams>);

impl From<Ref<OperationControlWorkflowParams>> for OperationControlWorkflowParamsRef {
    fn from(r: Ref<OperationControlWorkflowParams>) -> Self {
        OperationControlWorkflowParamsRef(r)
    }
}

impl OperationControlWorkflowParamsRef {
    pub fn action(&self) -> Ref<String> {
        self.0.child("action")
    }
    pub fn step(&self) -> Ref<String> {
        self.0.child("step")
    }
}

/// OperationControlWorkflowReturns is what OperationControlWorkflow returns.
#[derive(Default)]
pub struct OperationControlWorkflowReturns {
}

impl IntoValue for OperationControlWorkflowReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OperationControlWorkflowReturns> for Val<OperationControlWorkflowReturns> {
    fn from(x: OperationControlWorkflowReturns) -> Self {
        as_val(x)
    }
}

/// OperationControlWorkflowReturnsRef reads a OperationControlWorkflowReturns through its fields.
pub struct OperationControlWorkflowReturnsRef(pub Ref<OperationControlWorkflowReturns>);

impl From<Ref<OperationControlWorkflowReturns>> for OperationControlWorkflowReturnsRef {
    fn from(r: Ref<OperationControlWorkflowReturns>) -> Self {
        OperationControlWorkflowReturnsRef(r)
    }
}

/// The action operation.#ControlWorkflow of vela/operation.
pub const OPERATION_CONTROL_WORKFLOW: Action<OperationControlWorkflowParams, OperationControlWorkflowReturns, OperationControlWorkflowReturnsRef> = Action::new("vela/operation", "operation.#ControlWorkflow", OperationControlWorkflowReturnsRef);

/// OperationMigrateComponentParams is what OperationMigrateComponent takes.
#[derive(Default)]
pub struct OperationMigrateComponentParams {
}

impl IntoValue for OperationMigrateComponentParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OperationMigrateComponentParams> for Val<OperationMigrateComponentParams> {
    fn from(x: OperationMigrateComponentParams) -> Self {
        as_val(x)
    }
}

/// OperationMigrateComponentParamsRef reads a OperationMigrateComponentParams through its fields.
pub struct OperationMigrateComponentParamsRef(pub Ref<OperationMigrateComponentParams>);

impl From<Ref<OperationMigrateComponentParams>> for OperationMigrateComponentParamsRef {
    fn from(r: Ref<OperationMigrateComponentParams>) -> Self {
        OperationMigrateComponentParamsRef(r)
    }
}

/// OperationMigrateComponentReturns is what OperationMigrateComponent returns.
#[derive(Default)]
pub struct OperationMigrateComponentReturns {
}

impl IntoValue for OperationMigrateComponentReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OperationMigrateComponentReturns> for Val<OperationMigrateComponentReturns> {
    fn from(x: OperationMigrateComponentReturns) -> Self {
        as_val(x)
    }
}

/// OperationMigrateComponentReturnsRef reads a OperationMigrateComponentReturns through its fields.
pub struct OperationMigrateComponentReturnsRef(pub Ref<OperationMigrateComponentReturns>);

impl From<Ref<OperationMigrateComponentReturns>> for OperationMigrateComponentReturnsRef {
    fn from(r: Ref<OperationMigrateComponentReturns>) -> Self {
        OperationMigrateComponentReturnsRef(r)
    }
}

/// The action operation.#MigrateComponent of vela/operation.
pub const OPERATION_MIGRATE_COMPONENT: Action<OperationMigrateComponentParams, OperationMigrateComponentReturns, OperationMigrateComponentReturnsRef> = Action::new("vela/operation", "operation.#MigrateComponent", OperationMigrateComponentReturnsRef);

/// OperationRemoveTargetParams is what OperationRemoveTarget takes.
#[derive(Default)]
pub struct OperationRemoveTargetParams {
}

impl IntoValue for OperationRemoveTargetParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OperationRemoveTargetParams> for Val<OperationRemoveTargetParams> {
    fn from(x: OperationRemoveTargetParams) -> Self {
        as_val(x)
    }
}

/// OperationRemoveTargetParamsRef reads a OperationRemoveTargetParams through its fields.
pub struct OperationRemoveTargetParamsRef(pub Ref<OperationRemoveTargetParams>);

impl From<Ref<OperationRemoveTargetParams>> for OperationRemoveTargetParamsRef {
    fn from(r: Ref<OperationRemoveTargetParams>) -> Self {
        OperationRemoveTargetParamsRef(r)
    }
}

/// OperationRemoveTargetReturns is what OperationRemoveTarget returns.
#[derive(Default)]
pub struct OperationRemoveTargetReturns {
}

impl IntoValue for OperationRemoveTargetReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OperationRemoveTargetReturns> for Val<OperationRemoveTargetReturns> {
    fn from(x: OperationRemoveTargetReturns) -> Self {
        as_val(x)
    }
}

/// OperationRemoveTargetReturnsRef reads a OperationRemoveTargetReturns through its fields.
pub struct OperationRemoveTargetReturnsRef(pub Ref<OperationRemoveTargetReturns>);

impl From<Ref<OperationRemoveTargetReturns>> for OperationRemoveTargetReturnsRef {
    fn from(r: Ref<OperationRemoveTargetReturns>) -> Self {
        OperationRemoveTargetReturnsRef(r)
    }
}

/// The action operation.#RemoveTarget of vela/operation.
pub const OPERATION_REMOVE_TARGET: Action<OperationRemoveTargetParams, OperationRemoveTargetReturns, OperationRemoveTargetReturnsRef> = Action::new("vela/operation", "operation.#RemoveTarget", OperationRemoveTargetReturnsRef);

/// OperationUpgradeAddonParams is what OperationUpgradeAddon takes.
#[derive(Default)]
pub struct OperationUpgradeAddonParams {
}

impl IntoValue for OperationUpgradeAddonParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OperationUpgradeAddonParams> for Val<OperationUpgradeAddonParams> {
    fn from(x: OperationUpgradeAddonParams) -> Self {
        as_val(x)
    }
}

/// OperationUpgradeAddonParamsRef reads a OperationUpgradeAddonParams through its fields.
pub struct OperationUpgradeAddonParamsRef(pub Ref<OperationUpgradeAddonParams>);

impl From<Ref<OperationUpgradeAddonParams>> for OperationUpgradeAddonParamsRef {
    fn from(r: Ref<OperationUpgradeAddonParams>) -> Self {
        OperationUpgradeAddonParamsRef(r)
    }
}

/// OperationUpgradeAddonReturns is what OperationUpgradeAddon returns.
#[derive(Default)]
pub struct OperationUpgradeAddonReturns {
}

impl IntoValue for OperationUpgradeAddonReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OperationUpgradeAddonReturns> for Val<OperationUpgradeAddonReturns> {
    fn from(x: OperationUpgradeAddonReturns) -> Self {
        as_val(x)
    }
}

/// OperationUpgradeAddonReturnsRef reads a OperationUpgradeAddonReturns through its fields.
pub struct OperationUpgradeAddonReturnsRef(pub Ref<OperationUpgradeAddonReturns>);

impl From<Ref<OperationUpgradeAddonReturns>> for OperationUpgradeAddonReturnsRef {
    fn from(r: Ref<OperationUpgradeAddonReturns>) -> Self {
        OperationUpgradeAddonReturnsRef(r)
    }
}

/// The action operation.#UpgradeAddon of vela/operation.
pub const OPERATION_UPGRADE_ADDON: Action<OperationUpgradeAddonParams, OperationUpgradeAddonReturns, OperationUpgradeAddonReturnsRef> = Action::new("vela/operation", "operation.#UpgradeAddon", OperationUpgradeAddonReturnsRef);

/// OperationWriteStatusParams is what OperationWriteStatus takes.
#[derive(Default)]
pub struct OperationWriteStatusParams {
    /// What to record. Merged into what is there: a field set to null is taken out, and a list replaces the one before it.
    pub patch: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for OperationWriteStatusParams {
    fn into_value(self) -> Value {
        fields(vec![("patch", self.patch.into_value())])
    }
}

impl From<OperationWriteStatusParams> for Val<OperationWriteStatusParams> {
    fn from(x: OperationWriteStatusParams) -> Self {
        as_val(x)
    }
}

/// OperationWriteStatusParamsRef reads a OperationWriteStatusParams through its fields.
pub struct OperationWriteStatusParamsRef(pub Ref<OperationWriteStatusParams>);

impl From<Ref<OperationWriteStatusParams>> for OperationWriteStatusParamsRef {
    fn from(r: Ref<OperationWriteStatusParams>) -> Self {
        OperationWriteStatusParamsRef(r)
    }
}

impl OperationWriteStatusParamsRef {
    pub fn patch(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("patch")
    }
}

/// OperationWriteStatusReturns is what OperationWriteStatus returns.
#[derive(Default)]
pub struct OperationWriteStatusReturns {
}

impl IntoValue for OperationWriteStatusReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<OperationWriteStatusReturns> for Val<OperationWriteStatusReturns> {
    fn from(x: OperationWriteStatusReturns) -> Self {
        as_val(x)
    }
}

/// OperationWriteStatusReturnsRef reads a OperationWriteStatusReturns through its fields.
pub struct OperationWriteStatusReturnsRef(pub Ref<OperationWriteStatusReturns>);

impl From<Ref<OperationWriteStatusReturns>> for OperationWriteStatusReturnsRef {
    fn from(r: Ref<OperationWriteStatusReturns>) -> Self {
        OperationWriteStatusReturnsRef(r)
    }
}

/// The action operation.#WriteStatus of vela/operation.
pub const OPERATION_WRITE_STATUS: Action<OperationWriteStatusParams, OperationWriteStatusReturns, OperationWriteStatusReturnsRef> = Action::new("vela/operation", "operation.#WriteStatus", OperationWriteStatusReturnsRef);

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

/// QlListResourcesInAppParams is what QlListResourcesInApp takes.
#[derive(Default)]
pub struct QlListResourcesInAppParams {
}

impl IntoValue for QlListResourcesInAppParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlListResourcesInAppParams> for Val<QlListResourcesInAppParams> {
    fn from(x: QlListResourcesInAppParams) -> Self {
        as_val(x)
    }
}

/// QlListResourcesInAppParamsRef reads a QlListResourcesInAppParams through its fields.
pub struct QlListResourcesInAppParamsRef(pub Ref<QlListResourcesInAppParams>);

impl From<Ref<QlListResourcesInAppParams>> for QlListResourcesInAppParamsRef {
    fn from(r: Ref<QlListResourcesInAppParams>) -> Self {
        QlListResourcesInAppParamsRef(r)
    }
}

/// QlListResourcesInAppReturns is what QlListResourcesInApp returns.
#[derive(Default)]
pub struct QlListResourcesInAppReturns {
}

impl IntoValue for QlListResourcesInAppReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlListResourcesInAppReturns> for Val<QlListResourcesInAppReturns> {
    fn from(x: QlListResourcesInAppReturns) -> Self {
        as_val(x)
    }
}

/// QlListResourcesInAppReturnsRef reads a QlListResourcesInAppReturns through its fields.
pub struct QlListResourcesInAppReturnsRef(pub Ref<QlListResourcesInAppReturns>);

impl From<Ref<QlListResourcesInAppReturns>> for QlListResourcesInAppReturnsRef {
    fn from(r: Ref<QlListResourcesInAppReturns>) -> Self {
        QlListResourcesInAppReturnsRef(r)
    }
}

/// The action ql.#ListResourcesInApp of vela/ql.
pub const QL_LIST_RESOURCES_IN_APP: Action<QlListResourcesInAppParams, QlListResourcesInAppReturns, QlListResourcesInAppReturnsRef> = Action::new("vela/ql", "ql.#ListResourcesInApp", QlListResourcesInAppReturnsRef);

/// QlListAppliedResourcesParams is what QlListAppliedResources takes.
#[derive(Default)]
pub struct QlListAppliedResourcesParams {
}

impl IntoValue for QlListAppliedResourcesParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlListAppliedResourcesParams> for Val<QlListAppliedResourcesParams> {
    fn from(x: QlListAppliedResourcesParams) -> Self {
        as_val(x)
    }
}

/// QlListAppliedResourcesParamsRef reads a QlListAppliedResourcesParams through its fields.
pub struct QlListAppliedResourcesParamsRef(pub Ref<QlListAppliedResourcesParams>);

impl From<Ref<QlListAppliedResourcesParams>> for QlListAppliedResourcesParamsRef {
    fn from(r: Ref<QlListAppliedResourcesParams>) -> Self {
        QlListAppliedResourcesParamsRef(r)
    }
}

/// QlListAppliedResourcesReturns is what QlListAppliedResources returns.
#[derive(Default)]
pub struct QlListAppliedResourcesReturns {
}

impl IntoValue for QlListAppliedResourcesReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlListAppliedResourcesReturns> for Val<QlListAppliedResourcesReturns> {
    fn from(x: QlListAppliedResourcesReturns) -> Self {
        as_val(x)
    }
}

/// QlListAppliedResourcesReturnsRef reads a QlListAppliedResourcesReturns through its fields.
pub struct QlListAppliedResourcesReturnsRef(pub Ref<QlListAppliedResourcesReturns>);

impl From<Ref<QlListAppliedResourcesReturns>> for QlListAppliedResourcesReturnsRef {
    fn from(r: Ref<QlListAppliedResourcesReturns>) -> Self {
        QlListAppliedResourcesReturnsRef(r)
    }
}

/// The action ql.#ListAppliedResources of vela/ql.
pub const QL_LIST_APPLIED_RESOURCES: Action<QlListAppliedResourcesParams, QlListAppliedResourcesReturns, QlListAppliedResourcesReturnsRef> = Action::new("vela/ql", "ql.#ListAppliedResources", QlListAppliedResourcesReturnsRef);

/// QlCollectPodsParams is what QlCollectPods takes.
#[derive(Default)]
pub struct QlCollectPodsParams {
}

impl IntoValue for QlCollectPodsParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlCollectPodsParams> for Val<QlCollectPodsParams> {
    fn from(x: QlCollectPodsParams) -> Self {
        as_val(x)
    }
}

/// QlCollectPodsParamsRef reads a QlCollectPodsParams through its fields.
pub struct QlCollectPodsParamsRef(pub Ref<QlCollectPodsParams>);

impl From<Ref<QlCollectPodsParams>> for QlCollectPodsParamsRef {
    fn from(r: Ref<QlCollectPodsParams>) -> Self {
        QlCollectPodsParamsRef(r)
    }
}

/// QlCollectPodsReturns is what QlCollectPods returns.
#[derive(Default)]
pub struct QlCollectPodsReturns {
}

impl IntoValue for QlCollectPodsReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlCollectPodsReturns> for Val<QlCollectPodsReturns> {
    fn from(x: QlCollectPodsReturns) -> Self {
        as_val(x)
    }
}

/// QlCollectPodsReturnsRef reads a QlCollectPodsReturns through its fields.
pub struct QlCollectPodsReturnsRef(pub Ref<QlCollectPodsReturns>);

impl From<Ref<QlCollectPodsReturns>> for QlCollectPodsReturnsRef {
    fn from(r: Ref<QlCollectPodsReturns>) -> Self {
        QlCollectPodsReturnsRef(r)
    }
}

/// The action ql.#CollectPods of vela/ql.
pub const QL_COLLECT_PODS: Action<QlCollectPodsParams, QlCollectPodsReturns, QlCollectPodsReturnsRef> = Action::new("vela/ql", "ql.#CollectPods", QlCollectPodsReturnsRef);

/// QlCollectServicesParams is what QlCollectServices takes.
#[derive(Default)]
pub struct QlCollectServicesParams {
}

impl IntoValue for QlCollectServicesParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlCollectServicesParams> for Val<QlCollectServicesParams> {
    fn from(x: QlCollectServicesParams) -> Self {
        as_val(x)
    }
}

/// QlCollectServicesParamsRef reads a QlCollectServicesParams through its fields.
pub struct QlCollectServicesParamsRef(pub Ref<QlCollectServicesParams>);

impl From<Ref<QlCollectServicesParams>> for QlCollectServicesParamsRef {
    fn from(r: Ref<QlCollectServicesParams>) -> Self {
        QlCollectServicesParamsRef(r)
    }
}

/// QlCollectServicesReturns is what QlCollectServices returns.
#[derive(Default)]
pub struct QlCollectServicesReturns {
}

impl IntoValue for QlCollectServicesReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlCollectServicesReturns> for Val<QlCollectServicesReturns> {
    fn from(x: QlCollectServicesReturns) -> Self {
        as_val(x)
    }
}

/// QlCollectServicesReturnsRef reads a QlCollectServicesReturns through its fields.
pub struct QlCollectServicesReturnsRef(pub Ref<QlCollectServicesReturns>);

impl From<Ref<QlCollectServicesReturns>> for QlCollectServicesReturnsRef {
    fn from(r: Ref<QlCollectServicesReturns>) -> Self {
        QlCollectServicesReturnsRef(r)
    }
}

/// The action ql.#CollectServices of vela/ql.
pub const QL_COLLECT_SERVICES: Action<QlCollectServicesParams, QlCollectServicesReturns, QlCollectServicesReturnsRef> = Action::new("vela/ql", "ql.#CollectServices", QlCollectServicesReturnsRef);

/// QlSearchEventsParams is what QlSearchEvents takes.
#[derive(Default)]
pub struct QlSearchEventsParams {
}

impl IntoValue for QlSearchEventsParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlSearchEventsParams> for Val<QlSearchEventsParams> {
    fn from(x: QlSearchEventsParams) -> Self {
        as_val(x)
    }
}

/// QlSearchEventsParamsRef reads a QlSearchEventsParams through its fields.
pub struct QlSearchEventsParamsRef(pub Ref<QlSearchEventsParams>);

impl From<Ref<QlSearchEventsParams>> for QlSearchEventsParamsRef {
    fn from(r: Ref<QlSearchEventsParams>) -> Self {
        QlSearchEventsParamsRef(r)
    }
}

/// QlSearchEventsReturns is what QlSearchEvents returns.
#[derive(Default)]
pub struct QlSearchEventsReturns {
}

impl IntoValue for QlSearchEventsReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlSearchEventsReturns> for Val<QlSearchEventsReturns> {
    fn from(x: QlSearchEventsReturns) -> Self {
        as_val(x)
    }
}

/// QlSearchEventsReturnsRef reads a QlSearchEventsReturns through its fields.
pub struct QlSearchEventsReturnsRef(pub Ref<QlSearchEventsReturns>);

impl From<Ref<QlSearchEventsReturns>> for QlSearchEventsReturnsRef {
    fn from(r: Ref<QlSearchEventsReturns>) -> Self {
        QlSearchEventsReturnsRef(r)
    }
}

/// The action ql.#SearchEvents of vela/ql.
pub const QL_SEARCH_EVENTS: Action<QlSearchEventsParams, QlSearchEventsReturns, QlSearchEventsReturnsRef> = Action::new("vela/ql", "ql.#SearchEvents", QlSearchEventsReturnsRef);

/// QlCollectLogsInPodParams is what QlCollectLogsInPod takes.
#[derive(Default)]
pub struct QlCollectLogsInPodParams {
}

impl IntoValue for QlCollectLogsInPodParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlCollectLogsInPodParams> for Val<QlCollectLogsInPodParams> {
    fn from(x: QlCollectLogsInPodParams) -> Self {
        as_val(x)
    }
}

/// QlCollectLogsInPodParamsRef reads a QlCollectLogsInPodParams through its fields.
pub struct QlCollectLogsInPodParamsRef(pub Ref<QlCollectLogsInPodParams>);

impl From<Ref<QlCollectLogsInPodParams>> for QlCollectLogsInPodParamsRef {
    fn from(r: Ref<QlCollectLogsInPodParams>) -> Self {
        QlCollectLogsInPodParamsRef(r)
    }
}

/// QlCollectLogsInPodReturns is what QlCollectLogsInPod returns.
#[derive(Default)]
pub struct QlCollectLogsInPodReturns {
}

impl IntoValue for QlCollectLogsInPodReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlCollectLogsInPodReturns> for Val<QlCollectLogsInPodReturns> {
    fn from(x: QlCollectLogsInPodReturns) -> Self {
        as_val(x)
    }
}

/// QlCollectLogsInPodReturnsRef reads a QlCollectLogsInPodReturns through its fields.
pub struct QlCollectLogsInPodReturnsRef(pub Ref<QlCollectLogsInPodReturns>);

impl From<Ref<QlCollectLogsInPodReturns>> for QlCollectLogsInPodReturnsRef {
    fn from(r: Ref<QlCollectLogsInPodReturns>) -> Self {
        QlCollectLogsInPodReturnsRef(r)
    }
}

/// The action ql.#CollectLogsInPod of vela/ql.
pub const QL_COLLECT_LOGS_IN_POD: Action<QlCollectLogsInPodParams, QlCollectLogsInPodReturns, QlCollectLogsInPodReturnsRef> = Action::new("vela/ql", "ql.#CollectLogsInPod", QlCollectLogsInPodReturnsRef);

/// QlCollectServiceEndpointsParams is what QlCollectServiceEndpoints takes.
#[derive(Default)]
pub struct QlCollectServiceEndpointsParams {
}

impl IntoValue for QlCollectServiceEndpointsParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlCollectServiceEndpointsParams> for Val<QlCollectServiceEndpointsParams> {
    fn from(x: QlCollectServiceEndpointsParams) -> Self {
        as_val(x)
    }
}

/// QlCollectServiceEndpointsParamsRef reads a QlCollectServiceEndpointsParams through its fields.
pub struct QlCollectServiceEndpointsParamsRef(pub Ref<QlCollectServiceEndpointsParams>);

impl From<Ref<QlCollectServiceEndpointsParams>> for QlCollectServiceEndpointsParamsRef {
    fn from(r: Ref<QlCollectServiceEndpointsParams>) -> Self {
        QlCollectServiceEndpointsParamsRef(r)
    }
}

/// QlCollectServiceEndpointsReturns is what QlCollectServiceEndpoints returns.
#[derive(Default)]
pub struct QlCollectServiceEndpointsReturns {
}

impl IntoValue for QlCollectServiceEndpointsReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlCollectServiceEndpointsReturns> for Val<QlCollectServiceEndpointsReturns> {
    fn from(x: QlCollectServiceEndpointsReturns) -> Self {
        as_val(x)
    }
}

/// QlCollectServiceEndpointsReturnsRef reads a QlCollectServiceEndpointsReturns through its fields.
pub struct QlCollectServiceEndpointsReturnsRef(pub Ref<QlCollectServiceEndpointsReturns>);

impl From<Ref<QlCollectServiceEndpointsReturns>> for QlCollectServiceEndpointsReturnsRef {
    fn from(r: Ref<QlCollectServiceEndpointsReturns>) -> Self {
        QlCollectServiceEndpointsReturnsRef(r)
    }
}

/// The action ql.#CollectServiceEndpoints of vela/ql.
pub const QL_COLLECT_SERVICE_ENDPOINTS: Action<QlCollectServiceEndpointsParams, QlCollectServiceEndpointsReturns, QlCollectServiceEndpointsReturnsRef> = Action::new("vela/ql", "ql.#CollectServiceEndpoints", QlCollectServiceEndpointsReturnsRef);

/// QlGetApplicationTreeParams is what QlGetApplicationTree takes.
#[derive(Default)]
pub struct QlGetApplicationTreeParams {
}

impl IntoValue for QlGetApplicationTreeParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlGetApplicationTreeParams> for Val<QlGetApplicationTreeParams> {
    fn from(x: QlGetApplicationTreeParams) -> Self {
        as_val(x)
    }
}

/// QlGetApplicationTreeParamsRef reads a QlGetApplicationTreeParams through its fields.
pub struct QlGetApplicationTreeParamsRef(pub Ref<QlGetApplicationTreeParams>);

impl From<Ref<QlGetApplicationTreeParams>> for QlGetApplicationTreeParamsRef {
    fn from(r: Ref<QlGetApplicationTreeParams>) -> Self {
        QlGetApplicationTreeParamsRef(r)
    }
}

/// QlGetApplicationTreeReturns is what QlGetApplicationTree returns.
#[derive(Default)]
pub struct QlGetApplicationTreeReturns {
}

impl IntoValue for QlGetApplicationTreeReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlGetApplicationTreeReturns> for Val<QlGetApplicationTreeReturns> {
    fn from(x: QlGetApplicationTreeReturns) -> Self {
        as_val(x)
    }
}

/// QlGetApplicationTreeReturnsRef reads a QlGetApplicationTreeReturns through its fields.
pub struct QlGetApplicationTreeReturnsRef(pub Ref<QlGetApplicationTreeReturns>);

impl From<Ref<QlGetApplicationTreeReturns>> for QlGetApplicationTreeReturnsRef {
    fn from(r: Ref<QlGetApplicationTreeReturns>) -> Self {
        QlGetApplicationTreeReturnsRef(r)
    }
}

/// The action ql.#GetApplicationTree of vela/ql.
pub const QL_GET_APPLICATION_TREE: Action<QlGetApplicationTreeParams, QlGetApplicationTreeReturns, QlGetApplicationTreeReturnsRef> = Action::new("vela/ql", "ql.#GetApplicationTree", QlGetApplicationTreeReturnsRef);

/// QlApplyParams is what QlApply takes.
#[derive(Default)]
pub struct QlApplyParams {
}

impl IntoValue for QlApplyParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlApplyParams> for Val<QlApplyParams> {
    fn from(x: QlApplyParams) -> Self {
        as_val(x)
    }
}

/// QlApplyParamsRef reads a QlApplyParams through its fields.
pub struct QlApplyParamsRef(pub Ref<QlApplyParams>);

impl From<Ref<QlApplyParams>> for QlApplyParamsRef {
    fn from(r: Ref<QlApplyParams>) -> Self {
        QlApplyParamsRef(r)
    }
}

/// QlApplyReturns is what QlApply returns.
#[derive(Default)]
pub struct QlApplyReturns {
}

impl IntoValue for QlApplyReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlApplyReturns> for Val<QlApplyReturns> {
    fn from(x: QlApplyReturns) -> Self {
        as_val(x)
    }
}

/// QlApplyReturnsRef reads a QlApplyReturns through its fields.
pub struct QlApplyReturnsRef(pub Ref<QlApplyReturns>);

impl From<Ref<QlApplyReturns>> for QlApplyReturnsRef {
    fn from(r: Ref<QlApplyReturns>) -> Self {
        QlApplyReturnsRef(r)
    }
}

/// The action ql.#Apply of vela/ql.
pub const QL_APPLY: Action<QlApplyParams, QlApplyReturns, QlApplyReturnsRef> = Action::new("vela/ql", "ql.#Apply", QlApplyReturnsRef);

/// QlPatchParams is what QlPatch takes.
#[derive(Default)]
pub struct QlPatchParams {
}

impl IntoValue for QlPatchParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlPatchParams> for Val<QlPatchParams> {
    fn from(x: QlPatchParams) -> Self {
        as_val(x)
    }
}

/// QlPatchParamsRef reads a QlPatchParams through its fields.
pub struct QlPatchParamsRef(pub Ref<QlPatchParams>);

impl From<Ref<QlPatchParams>> for QlPatchParamsRef {
    fn from(r: Ref<QlPatchParams>) -> Self {
        QlPatchParamsRef(r)
    }
}

/// QlPatchReturns is what QlPatch returns.
#[derive(Default)]
pub struct QlPatchReturns {
}

impl IntoValue for QlPatchReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlPatchReturns> for Val<QlPatchReturns> {
    fn from(x: QlPatchReturns) -> Self {
        as_val(x)
    }
}

/// QlPatchReturnsRef reads a QlPatchReturns through its fields.
pub struct QlPatchReturnsRef(pub Ref<QlPatchReturns>);

impl From<Ref<QlPatchReturns>> for QlPatchReturnsRef {
    fn from(r: Ref<QlPatchReturns>) -> Self {
        QlPatchReturnsRef(r)
    }
}

/// The action ql.#Patch of vela/ql.
pub const QL_PATCH: Action<QlPatchParams, QlPatchReturns, QlPatchReturnsRef> = Action::new("vela/ql", "ql.#Patch", QlPatchReturnsRef);

/// QlApplyInParallelParams is what QlApplyInParallel takes.
#[derive(Default)]
pub struct QlApplyInParallelParams {
}

impl IntoValue for QlApplyInParallelParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlApplyInParallelParams> for Val<QlApplyInParallelParams> {
    fn from(x: QlApplyInParallelParams) -> Self {
        as_val(x)
    }
}

/// QlApplyInParallelParamsRef reads a QlApplyInParallelParams through its fields.
pub struct QlApplyInParallelParamsRef(pub Ref<QlApplyInParallelParams>);

impl From<Ref<QlApplyInParallelParams>> for QlApplyInParallelParamsRef {
    fn from(r: Ref<QlApplyInParallelParams>) -> Self {
        QlApplyInParallelParamsRef(r)
    }
}

/// QlApplyInParallelReturns is what QlApplyInParallel returns.
#[derive(Default)]
pub struct QlApplyInParallelReturns {
}

impl IntoValue for QlApplyInParallelReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlApplyInParallelReturns> for Val<QlApplyInParallelReturns> {
    fn from(x: QlApplyInParallelReturns) -> Self {
        as_val(x)
    }
}

/// QlApplyInParallelReturnsRef reads a QlApplyInParallelReturns through its fields.
pub struct QlApplyInParallelReturnsRef(pub Ref<QlApplyInParallelReturns>);

impl From<Ref<QlApplyInParallelReturns>> for QlApplyInParallelReturnsRef {
    fn from(r: Ref<QlApplyInParallelReturns>) -> Self {
        QlApplyInParallelReturnsRef(r)
    }
}

/// The action ql.#ApplyInParallel of vela/ql.
pub const QL_APPLY_IN_PARALLEL: Action<QlApplyInParallelParams, QlApplyInParallelReturns, QlApplyInParallelReturnsRef> = Action::new("vela/ql", "ql.#ApplyInParallel", QlApplyInParallelReturnsRef);

/// QlReadParams is what QlRead takes.
#[derive(Default)]
pub struct QlReadParams {
}

impl IntoValue for QlReadParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlReadParams> for Val<QlReadParams> {
    fn from(x: QlReadParams) -> Self {
        as_val(x)
    }
}

/// QlReadParamsRef reads a QlReadParams through its fields.
pub struct QlReadParamsRef(pub Ref<QlReadParams>);

impl From<Ref<QlReadParams>> for QlReadParamsRef {
    fn from(r: Ref<QlReadParams>) -> Self {
        QlReadParamsRef(r)
    }
}

/// QlReadReturns is what QlRead returns.
#[derive(Default)]
pub struct QlReadReturns {
}

impl IntoValue for QlReadReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlReadReturns> for Val<QlReadReturns> {
    fn from(x: QlReadReturns) -> Self {
        as_val(x)
    }
}

/// QlReadReturnsRef reads a QlReadReturns through its fields.
pub struct QlReadReturnsRef(pub Ref<QlReadReturns>);

impl From<Ref<QlReadReturns>> for QlReadReturnsRef {
    fn from(r: Ref<QlReadReturns>) -> Self {
        QlReadReturnsRef(r)
    }
}

/// The action ql.#Read of vela/ql.
pub const QL_READ: Action<QlReadParams, QlReadReturns, QlReadReturnsRef> = Action::new("vela/ql", "ql.#Read", QlReadReturnsRef);

/// QlListParams is what QlList takes.
#[derive(Default)]
pub struct QlListParams {
}

impl IntoValue for QlListParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlListParams> for Val<QlListParams> {
    fn from(x: QlListParams) -> Self {
        as_val(x)
    }
}

/// QlListParamsRef reads a QlListParams through its fields.
pub struct QlListParamsRef(pub Ref<QlListParams>);

impl From<Ref<QlListParams>> for QlListParamsRef {
    fn from(r: Ref<QlListParams>) -> Self {
        QlListParamsRef(r)
    }
}

/// QlListReturns is what QlList returns.
#[derive(Default)]
pub struct QlListReturns {
}

impl IntoValue for QlListReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlListReturns> for Val<QlListReturns> {
    fn from(x: QlListReturns) -> Self {
        as_val(x)
    }
}

/// QlListReturnsRef reads a QlListReturns through its fields.
pub struct QlListReturnsRef(pub Ref<QlListReturns>);

impl From<Ref<QlListReturns>> for QlListReturnsRef {
    fn from(r: Ref<QlListReturns>) -> Self {
        QlListReturnsRef(r)
    }
}

/// The action ql.#List of vela/ql.
pub const QL_LIST: Action<QlListParams, QlListReturns, QlListReturnsRef> = Action::new("vela/ql", "ql.#List", QlListReturnsRef);

/// QlDeleteParams is what QlDelete takes.
#[derive(Default)]
pub struct QlDeleteParams {
}

impl IntoValue for QlDeleteParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlDeleteParams> for Val<QlDeleteParams> {
    fn from(x: QlDeleteParams) -> Self {
        as_val(x)
    }
}

/// QlDeleteParamsRef reads a QlDeleteParams through its fields.
pub struct QlDeleteParamsRef(pub Ref<QlDeleteParams>);

impl From<Ref<QlDeleteParams>> for QlDeleteParamsRef {
    fn from(r: Ref<QlDeleteParams>) -> Self {
        QlDeleteParamsRef(r)
    }
}

/// QlDeleteReturns is what QlDelete returns.
#[derive(Default)]
pub struct QlDeleteReturns {
}

impl IntoValue for QlDeleteReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QlDeleteReturns> for Val<QlDeleteReturns> {
    fn from(x: QlDeleteReturns) -> Self {
        as_val(x)
    }
}

/// QlDeleteReturnsRef reads a QlDeleteReturns through its fields.
pub struct QlDeleteReturnsRef(pub Ref<QlDeleteReturns>);

impl From<Ref<QlDeleteReturns>> for QlDeleteReturnsRef {
    fn from(r: Ref<QlDeleteReturns>) -> Self {
        QlDeleteReturnsRef(r)
    }
}

/// The action ql.#Delete of vela/ql.
pub const QL_DELETE: Action<QlDeleteParams, QlDeleteReturns, QlDeleteReturnsRef> = Action::new("vela/ql", "ql.#Delete", QlDeleteReturnsRef);

/// QueryListResourcesInAppParamsAppFilter is generated.
#[derive(Default)]
pub struct QueryListResourcesInAppParamsAppFilter {
    pub cluster: Val<String>,
    pub cluster_namespace: Val<String>,
    pub components: Val<Vec<Val<String>>>,
    pub kind: Val<String>,
    pub api_version: Val<String>,
}

impl IntoValue for QueryListResourcesInAppParamsAppFilter {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("clusterNamespace", self.cluster_namespace.into_value()), ("components", self.components.into_value()), ("kind", self.kind.into_value()), ("apiVersion", self.api_version.into_value())])
    }
}

impl From<QueryListResourcesInAppParamsAppFilter> for Val<QueryListResourcesInAppParamsAppFilter> {
    fn from(x: QueryListResourcesInAppParamsAppFilter) -> Self {
        as_val(x)
    }
}

/// QueryListResourcesInAppParamsAppFilterRef reads a QueryListResourcesInAppParamsAppFilter through its fields.
pub struct QueryListResourcesInAppParamsAppFilterRef(pub Ref<QueryListResourcesInAppParamsAppFilter>);

impl From<Ref<QueryListResourcesInAppParamsAppFilter>> for QueryListResourcesInAppParamsAppFilterRef {
    fn from(r: Ref<QueryListResourcesInAppParamsAppFilter>) -> Self {
        QueryListResourcesInAppParamsAppFilterRef(r)
    }
}

impl QueryListResourcesInAppParamsAppFilterRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn cluster_namespace(&self) -> Ref<String> {
        self.0.child("clusterNamespace")
    }
    pub fn components(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("components")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
}

/// QueryListResourcesInAppParamsApp is generated.
#[derive(Default)]
pub struct QueryListResourcesInAppParamsApp {
    pub name: Val<String>,
    pub namespace: Val<String>,
    pub filter: Val<QueryListResourcesInAppParamsAppFilter>,
    pub with_status: Val<bool>,
}

impl IntoValue for QueryListResourcesInAppParamsApp {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("filter", self.filter.into_value()), ("withStatus", self.with_status.into_value())])
    }
}

impl From<QueryListResourcesInAppParamsApp> for Val<QueryListResourcesInAppParamsApp> {
    fn from(x: QueryListResourcesInAppParamsApp) -> Self {
        as_val(x)
    }
}

/// QueryListResourcesInAppParamsAppRef reads a QueryListResourcesInAppParamsApp through its fields.
pub struct QueryListResourcesInAppParamsAppRef(pub Ref<QueryListResourcesInAppParamsApp>);

impl From<Ref<QueryListResourcesInAppParamsApp>> for QueryListResourcesInAppParamsAppRef {
    fn from(r: Ref<QueryListResourcesInAppParamsApp>) -> Self {
        QueryListResourcesInAppParamsAppRef(r)
    }
}

impl QueryListResourcesInAppParamsAppRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn filter(&self) -> QueryListResourcesInAppParamsAppFilterRef {
        QueryListResourcesInAppParamsAppFilterRef(self.0.child("filter"))
    }
    pub fn with_status(&self) -> Ref<bool> {
        self.0.child("withStatus")
    }
}

/// QueryListResourcesInAppParams is what QueryListResourcesInApp takes.
#[derive(Default)]
pub struct QueryListResourcesInAppParams {
    pub app: Val<QueryListResourcesInAppParamsApp>,
}

impl IntoValue for QueryListResourcesInAppParams {
    fn into_value(self) -> Value {
        fields(vec![("app", self.app.into_value())])
    }
}

impl From<QueryListResourcesInAppParams> for Val<QueryListResourcesInAppParams> {
    fn from(x: QueryListResourcesInAppParams) -> Self {
        as_val(x)
    }
}

/// QueryListResourcesInAppParamsRef reads a QueryListResourcesInAppParams through its fields.
pub struct QueryListResourcesInAppParamsRef(pub Ref<QueryListResourcesInAppParams>);

impl From<Ref<QueryListResourcesInAppParams>> for QueryListResourcesInAppParamsRef {
    fn from(r: Ref<QueryListResourcesInAppParams>) -> Self {
        QueryListResourcesInAppParamsRef(r)
    }
}

impl QueryListResourcesInAppParamsRef {
    pub fn app(&self) -> QueryListResourcesInAppParamsAppRef {
        QueryListResourcesInAppParamsAppRef(self.0.child("app"))
    }
}

/// QueryListResourcesInAppReturnsList is generated.
#[derive(Default)]
pub struct QueryListResourcesInAppReturnsList {
    pub cluster: Val<String>,
    pub component: Val<String>,
    pub revision: Val<String>,
    pub object: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for QueryListResourcesInAppReturnsList {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("component", self.component.into_value()), ("revision", self.revision.into_value()), ("object", self.object.into_value())])
    }
}

impl From<QueryListResourcesInAppReturnsList> for Val<QueryListResourcesInAppReturnsList> {
    fn from(x: QueryListResourcesInAppReturnsList) -> Self {
        as_val(x)
    }
}

/// QueryListResourcesInAppReturnsListRef reads a QueryListResourcesInAppReturnsList through its fields.
pub struct QueryListResourcesInAppReturnsListRef(pub Ref<QueryListResourcesInAppReturnsList>);

impl From<Ref<QueryListResourcesInAppReturnsList>> for QueryListResourcesInAppReturnsListRef {
    fn from(r: Ref<QueryListResourcesInAppReturnsList>) -> Self {
        QueryListResourcesInAppReturnsListRef(r)
    }
}

impl QueryListResourcesInAppReturnsListRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn component(&self) -> Ref<String> {
        self.0.child("component")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn object(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("object")
    }
}

/// QueryListResourcesInAppReturns is what QueryListResourcesInApp returns.
#[derive(Default)]
pub struct QueryListResourcesInAppReturns {
    pub list: Val<Vec<Val<QueryListResourcesInAppReturnsList>>>,
    pub err: Val<String>,
}

impl IntoValue for QueryListResourcesInAppReturns {
    fn into_value(self) -> Value {
        fields(vec![("list", self.list.into_value()), ("err", self.err.into_value())])
    }
}

impl From<QueryListResourcesInAppReturns> for Val<QueryListResourcesInAppReturns> {
    fn from(x: QueryListResourcesInAppReturns) -> Self {
        as_val(x)
    }
}

/// QueryListResourcesInAppReturnsRef reads a QueryListResourcesInAppReturns through its fields.
pub struct QueryListResourcesInAppReturnsRef(pub Ref<QueryListResourcesInAppReturns>);

impl From<Ref<QueryListResourcesInAppReturns>> for QueryListResourcesInAppReturnsRef {
    fn from(r: Ref<QueryListResourcesInAppReturns>) -> Self {
        QueryListResourcesInAppReturnsRef(r)
    }
}

impl QueryListResourcesInAppReturnsRef {
    pub fn list(&self) -> Ref<Vec<Val<QueryListResourcesInAppReturnsList>>> {
        self.0.child("list")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action query.#ListResourcesInApp of vela/query.
pub const QUERY_LIST_RESOURCES_IN_APP: Action<QueryListResourcesInAppParams, QueryListResourcesInAppReturns, QueryListResourcesInAppReturnsRef> = Action::new("vela/query", "query.#ListResourcesInApp", QueryListResourcesInAppReturnsRef);

/// QueryListAppliedResourcesParamsAppFilter is generated.
#[derive(Default)]
pub struct QueryListAppliedResourcesParamsAppFilter {
    pub cluster: Val<String>,
    pub cluster_namespace: Val<String>,
    pub components: Val<Vec<Val<String>>>,
    pub kind: Val<String>,
    pub api_version: Val<String>,
}

impl IntoValue for QueryListAppliedResourcesParamsAppFilter {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("clusterNamespace", self.cluster_namespace.into_value()), ("components", self.components.into_value()), ("kind", self.kind.into_value()), ("apiVersion", self.api_version.into_value())])
    }
}

impl From<QueryListAppliedResourcesParamsAppFilter> for Val<QueryListAppliedResourcesParamsAppFilter> {
    fn from(x: QueryListAppliedResourcesParamsAppFilter) -> Self {
        as_val(x)
    }
}

/// QueryListAppliedResourcesParamsAppFilterRef reads a QueryListAppliedResourcesParamsAppFilter through its fields.
pub struct QueryListAppliedResourcesParamsAppFilterRef(pub Ref<QueryListAppliedResourcesParamsAppFilter>);

impl From<Ref<QueryListAppliedResourcesParamsAppFilter>> for QueryListAppliedResourcesParamsAppFilterRef {
    fn from(r: Ref<QueryListAppliedResourcesParamsAppFilter>) -> Self {
        QueryListAppliedResourcesParamsAppFilterRef(r)
    }
}

impl QueryListAppliedResourcesParamsAppFilterRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn cluster_namespace(&self) -> Ref<String> {
        self.0.child("clusterNamespace")
    }
    pub fn components(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("components")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
}

/// QueryListAppliedResourcesParamsApp is generated.
#[derive(Default)]
pub struct QueryListAppliedResourcesParamsApp {
    pub name: Val<String>,
    pub namespace: Val<String>,
    pub filter: Val<QueryListAppliedResourcesParamsAppFilter>,
}

impl IntoValue for QueryListAppliedResourcesParamsApp {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("filter", self.filter.into_value())])
    }
}

impl From<QueryListAppliedResourcesParamsApp> for Val<QueryListAppliedResourcesParamsApp> {
    fn from(x: QueryListAppliedResourcesParamsApp) -> Self {
        as_val(x)
    }
}

/// QueryListAppliedResourcesParamsAppRef reads a QueryListAppliedResourcesParamsApp through its fields.
pub struct QueryListAppliedResourcesParamsAppRef(pub Ref<QueryListAppliedResourcesParamsApp>);

impl From<Ref<QueryListAppliedResourcesParamsApp>> for QueryListAppliedResourcesParamsAppRef {
    fn from(r: Ref<QueryListAppliedResourcesParamsApp>) -> Self {
        QueryListAppliedResourcesParamsAppRef(r)
    }
}

impl QueryListAppliedResourcesParamsAppRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn filter(&self) -> QueryListAppliedResourcesParamsAppFilterRef {
        QueryListAppliedResourcesParamsAppFilterRef(self.0.child("filter"))
    }
}

/// QueryListAppliedResourcesParams is what QueryListAppliedResources takes.
#[derive(Default)]
pub struct QueryListAppliedResourcesParams {
    pub app: Val<QueryListAppliedResourcesParamsApp>,
}

impl IntoValue for QueryListAppliedResourcesParams {
    fn into_value(self) -> Value {
        fields(vec![("app", self.app.into_value())])
    }
}

impl From<QueryListAppliedResourcesParams> for Val<QueryListAppliedResourcesParams> {
    fn from(x: QueryListAppliedResourcesParams) -> Self {
        as_val(x)
    }
}

/// QueryListAppliedResourcesParamsRef reads a QueryListAppliedResourcesParams through its fields.
pub struct QueryListAppliedResourcesParamsRef(pub Ref<QueryListAppliedResourcesParams>);

impl From<Ref<QueryListAppliedResourcesParams>> for QueryListAppliedResourcesParamsRef {
    fn from(r: Ref<QueryListAppliedResourcesParams>) -> Self {
        QueryListAppliedResourcesParamsRef(r)
    }
}

impl QueryListAppliedResourcesParamsRef {
    pub fn app(&self) -> QueryListAppliedResourcesParamsAppRef {
        QueryListAppliedResourcesParamsAppRef(self.0.child("app"))
    }
}

/// QueryListAppliedResourcesReturnsList is generated.
#[derive(Default)]
pub struct QueryListAppliedResourcesReturnsList {
    pub name: Val<String>,
    pub namespace: Val<String>,
    pub cluster: Val<String>,
    pub component: Val<String>,
    pub r#trait: Val<String>,
    pub kind: Val<String>,
    pub uid: Val<String>,
    pub api_version: Val<String>,
    pub resource_version: Val<String>,
    pub publish_version: Val<String>,
    pub deploy_version: Val<String>,
    pub revision: Val<String>,
    pub latest: Val<bool>,
    pub resource_tree: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for QueryListAppliedResourcesReturnsList {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("cluster", self.cluster.into_value()), ("component", self.component.into_value()), ("trait", self.r#trait.into_value()), ("kind", self.kind.into_value()), ("uid", self.uid.into_value()), ("apiVersion", self.api_version.into_value()), ("resourceVersion", self.resource_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("deployVersion", self.deploy_version.into_value()), ("revision", self.revision.into_value()), ("latest", self.latest.into_value()), ("resourceTree", self.resource_tree.into_value())])
    }
}

impl From<QueryListAppliedResourcesReturnsList> for Val<QueryListAppliedResourcesReturnsList> {
    fn from(x: QueryListAppliedResourcesReturnsList) -> Self {
        as_val(x)
    }
}

/// QueryListAppliedResourcesReturnsListRef reads a QueryListAppliedResourcesReturnsList through its fields.
pub struct QueryListAppliedResourcesReturnsListRef(pub Ref<QueryListAppliedResourcesReturnsList>);

impl From<Ref<QueryListAppliedResourcesReturnsList>> for QueryListAppliedResourcesReturnsListRef {
    fn from(r: Ref<QueryListAppliedResourcesReturnsList>) -> Self {
        QueryListAppliedResourcesReturnsListRef(r)
    }
}

impl QueryListAppliedResourcesReturnsListRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn component(&self) -> Ref<String> {
        self.0.child("component")
    }
    pub fn r#trait(&self) -> Ref<String> {
        self.0.child("trait")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn uid(&self) -> Ref<String> {
        self.0.child("uid")
    }
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn resource_version(&self) -> Ref<String> {
        self.0.child("resourceVersion")
    }
    pub fn publish_version(&self) -> Ref<String> {
        self.0.child("publishVersion")
    }
    pub fn deploy_version(&self) -> Ref<String> {
        self.0.child("deployVersion")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn latest(&self) -> Ref<bool> {
        self.0.child("latest")
    }
    pub fn resource_tree(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("resourceTree")
    }
}

/// QueryListAppliedResourcesReturns is what QueryListAppliedResources returns.
#[derive(Default)]
pub struct QueryListAppliedResourcesReturns {
    pub list: Val<Vec<Val<QueryListAppliedResourcesReturnsList>>>,
    pub err: Val<String>,
}

impl IntoValue for QueryListAppliedResourcesReturns {
    fn into_value(self) -> Value {
        fields(vec![("list", self.list.into_value()), ("err", self.err.into_value())])
    }
}

impl From<QueryListAppliedResourcesReturns> for Val<QueryListAppliedResourcesReturns> {
    fn from(x: QueryListAppliedResourcesReturns) -> Self {
        as_val(x)
    }
}

/// QueryListAppliedResourcesReturnsRef reads a QueryListAppliedResourcesReturns through its fields.
pub struct QueryListAppliedResourcesReturnsRef(pub Ref<QueryListAppliedResourcesReturns>);

impl From<Ref<QueryListAppliedResourcesReturns>> for QueryListAppliedResourcesReturnsRef {
    fn from(r: Ref<QueryListAppliedResourcesReturns>) -> Self {
        QueryListAppliedResourcesReturnsRef(r)
    }
}

impl QueryListAppliedResourcesReturnsRef {
    pub fn list(&self) -> Ref<Vec<Val<QueryListAppliedResourcesReturnsList>>> {
        self.0.child("list")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action query.#ListAppliedResources of vela/query.
pub const QUERY_LIST_APPLIED_RESOURCES: Action<QueryListAppliedResourcesParams, QueryListAppliedResourcesReturns, QueryListAppliedResourcesReturnsRef> = Action::new("vela/query", "query.#ListAppliedResources", QueryListAppliedResourcesReturnsRef);

/// QueryCollectPodsParamsAppFilter is generated.
#[derive(Default)]
pub struct QueryCollectPodsParamsAppFilter {
    pub cluster: Val<String>,
    pub cluster_namespace: Val<String>,
    pub components: Val<Vec<Val<String>>>,
    pub kind: Val<String>,
    pub api_version: Val<String>,
}

impl IntoValue for QueryCollectPodsParamsAppFilter {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("clusterNamespace", self.cluster_namespace.into_value()), ("components", self.components.into_value()), ("kind", self.kind.into_value()), ("apiVersion", self.api_version.into_value())])
    }
}

impl From<QueryCollectPodsParamsAppFilter> for Val<QueryCollectPodsParamsAppFilter> {
    fn from(x: QueryCollectPodsParamsAppFilter) -> Self {
        as_val(x)
    }
}

/// QueryCollectPodsParamsAppFilterRef reads a QueryCollectPodsParamsAppFilter through its fields.
pub struct QueryCollectPodsParamsAppFilterRef(pub Ref<QueryCollectPodsParamsAppFilter>);

impl From<Ref<QueryCollectPodsParamsAppFilter>> for QueryCollectPodsParamsAppFilterRef {
    fn from(r: Ref<QueryCollectPodsParamsAppFilter>) -> Self {
        QueryCollectPodsParamsAppFilterRef(r)
    }
}

impl QueryCollectPodsParamsAppFilterRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn cluster_namespace(&self) -> Ref<String> {
        self.0.child("clusterNamespace")
    }
    pub fn components(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("components")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
}

/// QueryCollectPodsParamsApp is generated.
#[derive(Default)]
pub struct QueryCollectPodsParamsApp {
    pub name: Val<String>,
    pub namespace: Val<String>,
    pub filter: Val<QueryCollectPodsParamsAppFilter>,
    pub with_tree: Val<bool>,
}

impl IntoValue for QueryCollectPodsParamsApp {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("filter", self.filter.into_value()), ("withTree", self.with_tree.into_value())])
    }
}

impl From<QueryCollectPodsParamsApp> for Val<QueryCollectPodsParamsApp> {
    fn from(x: QueryCollectPodsParamsApp) -> Self {
        as_val(x)
    }
}

/// QueryCollectPodsParamsAppRef reads a QueryCollectPodsParamsApp through its fields.
pub struct QueryCollectPodsParamsAppRef(pub Ref<QueryCollectPodsParamsApp>);

impl From<Ref<QueryCollectPodsParamsApp>> for QueryCollectPodsParamsAppRef {
    fn from(r: Ref<QueryCollectPodsParamsApp>) -> Self {
        QueryCollectPodsParamsAppRef(r)
    }
}

impl QueryCollectPodsParamsAppRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn filter(&self) -> QueryCollectPodsParamsAppFilterRef {
        QueryCollectPodsParamsAppFilterRef(self.0.child("filter"))
    }
    pub fn with_tree(&self) -> Ref<bool> {
        self.0.child("withTree")
    }
}

/// QueryCollectPodsParams is what QueryCollectPods takes.
#[derive(Default)]
pub struct QueryCollectPodsParams {
    pub app: Val<QueryCollectPodsParamsApp>,
}

impl IntoValue for QueryCollectPodsParams {
    fn into_value(self) -> Value {
        fields(vec![("app", self.app.into_value())])
    }
}

impl From<QueryCollectPodsParams> for Val<QueryCollectPodsParams> {
    fn from(x: QueryCollectPodsParams) -> Self {
        as_val(x)
    }
}

/// QueryCollectPodsParamsRef reads a QueryCollectPodsParams through its fields.
pub struct QueryCollectPodsParamsRef(pub Ref<QueryCollectPodsParams>);

impl From<Ref<QueryCollectPodsParams>> for QueryCollectPodsParamsRef {
    fn from(r: Ref<QueryCollectPodsParams>) -> Self {
        QueryCollectPodsParamsRef(r)
    }
}

impl QueryCollectPodsParamsRef {
    pub fn app(&self) -> QueryCollectPodsParamsAppRef {
        QueryCollectPodsParamsAppRef(self.0.child("app"))
    }
}

/// QueryCollectPodsReturns is what QueryCollectPods returns.
#[derive(Default)]
pub struct QueryCollectPodsReturns {
    pub list: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
    pub err: Val<String>,
}

impl IntoValue for QueryCollectPodsReturns {
    fn into_value(self) -> Value {
        fields(vec![("list", self.list.into_value()), ("err", self.err.into_value())])
    }
}

impl From<QueryCollectPodsReturns> for Val<QueryCollectPodsReturns> {
    fn from(x: QueryCollectPodsReturns) -> Self {
        as_val(x)
    }
}

/// QueryCollectPodsReturnsRef reads a QueryCollectPodsReturns through its fields.
pub struct QueryCollectPodsReturnsRef(pub Ref<QueryCollectPodsReturns>);

impl From<Ref<QueryCollectPodsReturns>> for QueryCollectPodsReturnsRef {
    fn from(r: Ref<QueryCollectPodsReturns>) -> Self {
        QueryCollectPodsReturnsRef(r)
    }
}

impl QueryCollectPodsReturnsRef {
    pub fn list(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("list")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action query.#CollectPods of vela/query.
pub const QUERY_COLLECT_PODS: Action<QueryCollectPodsParams, QueryCollectPodsReturns, QueryCollectPodsReturnsRef> = Action::new("vela/query", "query.#CollectPods", QueryCollectPodsReturnsRef);

/// QueryCollectServicesParamsAppFilter is generated.
#[derive(Default)]
pub struct QueryCollectServicesParamsAppFilter {
    pub cluster: Val<String>,
    pub cluster_namespace: Val<String>,
    pub components: Val<Vec<Val<String>>>,
    pub kind: Val<String>,
    pub api_version: Val<String>,
}

impl IntoValue for QueryCollectServicesParamsAppFilter {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("clusterNamespace", self.cluster_namespace.into_value()), ("components", self.components.into_value()), ("kind", self.kind.into_value()), ("apiVersion", self.api_version.into_value())])
    }
}

impl From<QueryCollectServicesParamsAppFilter> for Val<QueryCollectServicesParamsAppFilter> {
    fn from(x: QueryCollectServicesParamsAppFilter) -> Self {
        as_val(x)
    }
}

/// QueryCollectServicesParamsAppFilterRef reads a QueryCollectServicesParamsAppFilter through its fields.
pub struct QueryCollectServicesParamsAppFilterRef(pub Ref<QueryCollectServicesParamsAppFilter>);

impl From<Ref<QueryCollectServicesParamsAppFilter>> for QueryCollectServicesParamsAppFilterRef {
    fn from(r: Ref<QueryCollectServicesParamsAppFilter>) -> Self {
        QueryCollectServicesParamsAppFilterRef(r)
    }
}

impl QueryCollectServicesParamsAppFilterRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn cluster_namespace(&self) -> Ref<String> {
        self.0.child("clusterNamespace")
    }
    pub fn components(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("components")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
}

/// QueryCollectServicesParamsApp is generated.
#[derive(Default)]
pub struct QueryCollectServicesParamsApp {
    pub name: Val<String>,
    pub namespace: Val<String>,
    pub filter: Val<QueryCollectServicesParamsAppFilter>,
    pub with_tree: Val<bool>,
}

impl IntoValue for QueryCollectServicesParamsApp {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("filter", self.filter.into_value()), ("withTree", self.with_tree.into_value())])
    }
}

impl From<QueryCollectServicesParamsApp> for Val<QueryCollectServicesParamsApp> {
    fn from(x: QueryCollectServicesParamsApp) -> Self {
        as_val(x)
    }
}

/// QueryCollectServicesParamsAppRef reads a QueryCollectServicesParamsApp through its fields.
pub struct QueryCollectServicesParamsAppRef(pub Ref<QueryCollectServicesParamsApp>);

impl From<Ref<QueryCollectServicesParamsApp>> for QueryCollectServicesParamsAppRef {
    fn from(r: Ref<QueryCollectServicesParamsApp>) -> Self {
        QueryCollectServicesParamsAppRef(r)
    }
}

impl QueryCollectServicesParamsAppRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn filter(&self) -> QueryCollectServicesParamsAppFilterRef {
        QueryCollectServicesParamsAppFilterRef(self.0.child("filter"))
    }
    pub fn with_tree(&self) -> Ref<bool> {
        self.0.child("withTree")
    }
}

/// QueryCollectServicesParams is what QueryCollectServices takes.
#[derive(Default)]
pub struct QueryCollectServicesParams {
    pub app: Val<QueryCollectServicesParamsApp>,
}

impl IntoValue for QueryCollectServicesParams {
    fn into_value(self) -> Value {
        fields(vec![("app", self.app.into_value())])
    }
}

impl From<QueryCollectServicesParams> for Val<QueryCollectServicesParams> {
    fn from(x: QueryCollectServicesParams) -> Self {
        as_val(x)
    }
}

/// QueryCollectServicesParamsRef reads a QueryCollectServicesParams through its fields.
pub struct QueryCollectServicesParamsRef(pub Ref<QueryCollectServicesParams>);

impl From<Ref<QueryCollectServicesParams>> for QueryCollectServicesParamsRef {
    fn from(r: Ref<QueryCollectServicesParams>) -> Self {
        QueryCollectServicesParamsRef(r)
    }
}

impl QueryCollectServicesParamsRef {
    pub fn app(&self) -> QueryCollectServicesParamsAppRef {
        QueryCollectServicesParamsAppRef(self.0.child("app"))
    }
}

/// QueryCollectServicesReturns is what QueryCollectServices returns.
#[derive(Default)]
pub struct QueryCollectServicesReturns {
    pub list: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
    pub err: Val<String>,
}

impl IntoValue for QueryCollectServicesReturns {
    fn into_value(self) -> Value {
        fields(vec![("list", self.list.into_value()), ("err", self.err.into_value())])
    }
}

impl From<QueryCollectServicesReturns> for Val<QueryCollectServicesReturns> {
    fn from(x: QueryCollectServicesReturns) -> Self {
        as_val(x)
    }
}

/// QueryCollectServicesReturnsRef reads a QueryCollectServicesReturns through its fields.
pub struct QueryCollectServicesReturnsRef(pub Ref<QueryCollectServicesReturns>);

impl From<Ref<QueryCollectServicesReturns>> for QueryCollectServicesReturnsRef {
    fn from(r: Ref<QueryCollectServicesReturns>) -> Self {
        QueryCollectServicesReturnsRef(r)
    }
}

impl QueryCollectServicesReturnsRef {
    pub fn list(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("list")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action query.#CollectServices of vela/query.
pub const QUERY_COLLECT_SERVICES: Action<QueryCollectServicesParams, QueryCollectServicesReturns, QueryCollectServicesReturnsRef> = Action::new("vela/query", "query.#CollectServices", QueryCollectServicesReturnsRef);

/// QuerySearchEventsParams is what QuerySearchEvents takes.
#[derive(Default)]
pub struct QuerySearchEventsParams {
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub cluster: Val<String>,
}

impl IntoValue for QuerySearchEventsParams {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value()), ("cluster", self.cluster.into_value())])
    }
}

impl From<QuerySearchEventsParams> for Val<QuerySearchEventsParams> {
    fn from(x: QuerySearchEventsParams) -> Self {
        as_val(x)
    }
}

/// QuerySearchEventsParamsRef reads a QuerySearchEventsParams through its fields.
pub struct QuerySearchEventsParamsRef(pub Ref<QuerySearchEventsParams>);

impl From<Ref<QuerySearchEventsParams>> for QuerySearchEventsParamsRef {
    fn from(r: Ref<QuerySearchEventsParams>) -> Self {
        QuerySearchEventsParamsRef(r)
    }
}

impl QuerySearchEventsParamsRef {
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
}

/// QuerySearchEventsReturns is what QuerySearchEvents returns.
#[derive(Default)]
pub struct QuerySearchEventsReturns {
    pub list: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
    pub err: Val<String>,
}

impl IntoValue for QuerySearchEventsReturns {
    fn into_value(self) -> Value {
        fields(vec![("list", self.list.into_value()), ("err", self.err.into_value())])
    }
}

impl From<QuerySearchEventsReturns> for Val<QuerySearchEventsReturns> {
    fn from(x: QuerySearchEventsReturns) -> Self {
        as_val(x)
    }
}

/// QuerySearchEventsReturnsRef reads a QuerySearchEventsReturns through its fields.
pub struct QuerySearchEventsReturnsRef(pub Ref<QuerySearchEventsReturns>);

impl From<Ref<QuerySearchEventsReturns>> for QuerySearchEventsReturnsRef {
    fn from(r: Ref<QuerySearchEventsReturns>) -> Self {
        QuerySearchEventsReturnsRef(r)
    }
}

impl QuerySearchEventsReturnsRef {
    pub fn list(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("list")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action query.#SearchEvents of vela/query.
pub const QUERY_SEARCH_EVENTS: Action<QuerySearchEventsParams, QuerySearchEventsReturns, QuerySearchEventsReturnsRef> = Action::new("vela/query", "query.#SearchEvents", QuerySearchEventsReturnsRef);

/// QueryCollectLogsInPodParamsOptions is generated.
#[derive(Default)]
pub struct QueryCollectLogsInPodParamsOptions {
    pub container: Val<String>,
    pub previous: Val<bool>,
    pub since_seconds: Val<Value>,
    pub since_time: Val<Value>,
    pub timestamps: Val<bool>,
    pub tail_lines: Val<Value>,
    pub limit_bytes: Val<Value>,
}

impl IntoValue for QueryCollectLogsInPodParamsOptions {
    fn into_value(self) -> Value {
        fields(vec![("container", self.container.into_value()), ("previous", self.previous.into_value()), ("sinceSeconds", self.since_seconds.into_value()), ("sinceTime", self.since_time.into_value()), ("timestamps", self.timestamps.into_value()), ("tailLines", self.tail_lines.into_value()), ("limitBytes", self.limit_bytes.into_value())])
    }
}

impl From<QueryCollectLogsInPodParamsOptions> for Val<QueryCollectLogsInPodParamsOptions> {
    fn from(x: QueryCollectLogsInPodParamsOptions) -> Self {
        as_val(x)
    }
}

/// QueryCollectLogsInPodParamsOptionsRef reads a QueryCollectLogsInPodParamsOptions through its fields.
pub struct QueryCollectLogsInPodParamsOptionsRef(pub Ref<QueryCollectLogsInPodParamsOptions>);

impl From<Ref<QueryCollectLogsInPodParamsOptions>> for QueryCollectLogsInPodParamsOptionsRef {
    fn from(r: Ref<QueryCollectLogsInPodParamsOptions>) -> Self {
        QueryCollectLogsInPodParamsOptionsRef(r)
    }
}

impl QueryCollectLogsInPodParamsOptionsRef {
    pub fn container(&self) -> Ref<String> {
        self.0.child("container")
    }
    pub fn previous(&self) -> Ref<bool> {
        self.0.child("previous")
    }
    pub fn since_seconds(&self) -> Ref<Value> {
        self.0.child("sinceSeconds")
    }
    pub fn since_time(&self) -> Ref<Value> {
        self.0.child("sinceTime")
    }
    pub fn timestamps(&self) -> Ref<bool> {
        self.0.child("timestamps")
    }
    pub fn tail_lines(&self) -> Ref<Value> {
        self.0.child("tailLines")
    }
    pub fn limit_bytes(&self) -> Ref<Value> {
        self.0.child("limitBytes")
    }
}

/// QueryCollectLogsInPodParams is what QueryCollectLogsInPod takes.
#[derive(Default)]
pub struct QueryCollectLogsInPodParams {
    pub cluster: Val<String>,
    pub namespace: Val<String>,
    pub pod: Val<String>,
    pub options: Val<QueryCollectLogsInPodParamsOptions>,
}

impl IntoValue for QueryCollectLogsInPodParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("namespace", self.namespace.into_value()), ("pod", self.pod.into_value()), ("options", self.options.into_value())])
    }
}

impl From<QueryCollectLogsInPodParams> for Val<QueryCollectLogsInPodParams> {
    fn from(x: QueryCollectLogsInPodParams) -> Self {
        as_val(x)
    }
}

/// QueryCollectLogsInPodParamsRef reads a QueryCollectLogsInPodParams through its fields.
pub struct QueryCollectLogsInPodParamsRef(pub Ref<QueryCollectLogsInPodParams>);

impl From<Ref<QueryCollectLogsInPodParams>> for QueryCollectLogsInPodParamsRef {
    fn from(r: Ref<QueryCollectLogsInPodParams>) -> Self {
        QueryCollectLogsInPodParamsRef(r)
    }
}

impl QueryCollectLogsInPodParamsRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn pod(&self) -> Ref<String> {
        self.0.child("pod")
    }
    pub fn options(&self) -> QueryCollectLogsInPodParamsOptionsRef {
        QueryCollectLogsInPodParamsOptionsRef(self.0.child("options"))
    }
}

/// QueryCollectLogsInPodReturnsOutputsInfo is generated.
#[derive(Default)]
pub struct QueryCollectLogsInPodReturnsOutputsInfo {
    pub from_date: Val<String>,
    pub to_date: Val<String>,
}

impl IntoValue for QueryCollectLogsInPodReturnsOutputsInfo {
    fn into_value(self) -> Value {
        fields(vec![("fromDate", self.from_date.into_value()), ("toDate", self.to_date.into_value())])
    }
}

impl From<QueryCollectLogsInPodReturnsOutputsInfo> for Val<QueryCollectLogsInPodReturnsOutputsInfo> {
    fn from(x: QueryCollectLogsInPodReturnsOutputsInfo) -> Self {
        as_val(x)
    }
}

/// QueryCollectLogsInPodReturnsOutputsInfoRef reads a QueryCollectLogsInPodReturnsOutputsInfo through its fields.
pub struct QueryCollectLogsInPodReturnsOutputsInfoRef(pub Ref<QueryCollectLogsInPodReturnsOutputsInfo>);

impl From<Ref<QueryCollectLogsInPodReturnsOutputsInfo>> for QueryCollectLogsInPodReturnsOutputsInfoRef {
    fn from(r: Ref<QueryCollectLogsInPodReturnsOutputsInfo>) -> Self {
        QueryCollectLogsInPodReturnsOutputsInfoRef(r)
    }
}

impl QueryCollectLogsInPodReturnsOutputsInfoRef {
    pub fn from_date(&self) -> Ref<String> {
        self.0.child("fromDate")
    }
    pub fn to_date(&self) -> Ref<String> {
        self.0.child("toDate")
    }
}

/// QueryCollectLogsInPodReturnsOutputs is generated.
#[derive(Default)]
pub struct QueryCollectLogsInPodReturnsOutputs {
    pub logs: Val<String>,
    pub err: Val<String>,
    pub info: Val<QueryCollectLogsInPodReturnsOutputsInfo>,
}

impl IntoValue for QueryCollectLogsInPodReturnsOutputs {
    fn into_value(self) -> Value {
        fields(vec![("logs", self.logs.into_value()), ("err", self.err.into_value()), ("info", self.info.into_value())])
    }
}

impl From<QueryCollectLogsInPodReturnsOutputs> for Val<QueryCollectLogsInPodReturnsOutputs> {
    fn from(x: QueryCollectLogsInPodReturnsOutputs) -> Self {
        as_val(x)
    }
}

/// QueryCollectLogsInPodReturnsOutputsRef reads a QueryCollectLogsInPodReturnsOutputs through its fields.
pub struct QueryCollectLogsInPodReturnsOutputsRef(pub Ref<QueryCollectLogsInPodReturnsOutputs>);

impl From<Ref<QueryCollectLogsInPodReturnsOutputs>> for QueryCollectLogsInPodReturnsOutputsRef {
    fn from(r: Ref<QueryCollectLogsInPodReturnsOutputs>) -> Self {
        QueryCollectLogsInPodReturnsOutputsRef(r)
    }
}

impl QueryCollectLogsInPodReturnsOutputsRef {
    pub fn logs(&self) -> Ref<String> {
        self.0.child("logs")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
    pub fn info(&self) -> QueryCollectLogsInPodReturnsOutputsInfoRef {
        QueryCollectLogsInPodReturnsOutputsInfoRef(self.0.child("info"))
    }
}

/// QueryCollectLogsInPodReturns is what QueryCollectLogsInPod returns.
#[derive(Default)]
pub struct QueryCollectLogsInPodReturns {
    pub outputs: Val<QueryCollectLogsInPodReturnsOutputs>,
}

impl IntoValue for QueryCollectLogsInPodReturns {
    fn into_value(self) -> Value {
        fields(vec![("outputs", self.outputs.into_value())])
    }
}

impl From<QueryCollectLogsInPodReturns> for Val<QueryCollectLogsInPodReturns> {
    fn from(x: QueryCollectLogsInPodReturns) -> Self {
        as_val(x)
    }
}

/// QueryCollectLogsInPodReturnsRef reads a QueryCollectLogsInPodReturns through its fields.
pub struct QueryCollectLogsInPodReturnsRef(pub Ref<QueryCollectLogsInPodReturns>);

impl From<Ref<QueryCollectLogsInPodReturns>> for QueryCollectLogsInPodReturnsRef {
    fn from(r: Ref<QueryCollectLogsInPodReturns>) -> Self {
        QueryCollectLogsInPodReturnsRef(r)
    }
}

impl QueryCollectLogsInPodReturnsRef {
    pub fn outputs(&self) -> QueryCollectLogsInPodReturnsOutputsRef {
        QueryCollectLogsInPodReturnsOutputsRef(self.0.child("outputs"))
    }
}

/// The action query.#CollectLogsInPod of vela/query.
pub const QUERY_COLLECT_LOGS_IN_POD: Action<QueryCollectLogsInPodParams, QueryCollectLogsInPodReturns, QueryCollectLogsInPodReturnsRef> = Action::new("vela/query", "query.#CollectLogsInPod", QueryCollectLogsInPodReturnsRef);

/// QueryCollectServiceEndpointsParamsAppFilter is generated.
#[derive(Default)]
pub struct QueryCollectServiceEndpointsParamsAppFilter {
    pub cluster: Val<String>,
    pub cluster_namespace: Val<String>,
    pub components: Val<Vec<Val<String>>>,
}

impl IntoValue for QueryCollectServiceEndpointsParamsAppFilter {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("clusterNamespace", self.cluster_namespace.into_value()), ("components", self.components.into_value())])
    }
}

impl From<QueryCollectServiceEndpointsParamsAppFilter> for Val<QueryCollectServiceEndpointsParamsAppFilter> {
    fn from(x: QueryCollectServiceEndpointsParamsAppFilter) -> Self {
        as_val(x)
    }
}

/// QueryCollectServiceEndpointsParamsAppFilterRef reads a QueryCollectServiceEndpointsParamsAppFilter through its fields.
pub struct QueryCollectServiceEndpointsParamsAppFilterRef(pub Ref<QueryCollectServiceEndpointsParamsAppFilter>);

impl From<Ref<QueryCollectServiceEndpointsParamsAppFilter>> for QueryCollectServiceEndpointsParamsAppFilterRef {
    fn from(r: Ref<QueryCollectServiceEndpointsParamsAppFilter>) -> Self {
        QueryCollectServiceEndpointsParamsAppFilterRef(r)
    }
}

impl QueryCollectServiceEndpointsParamsAppFilterRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn cluster_namespace(&self) -> Ref<String> {
        self.0.child("clusterNamespace")
    }
    pub fn components(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("components")
    }
}

/// QueryCollectServiceEndpointsParamsApp is generated.
#[derive(Default)]
pub struct QueryCollectServiceEndpointsParamsApp {
    pub name: Val<String>,
    pub namespace: Val<String>,
    pub filter: Val<QueryCollectServiceEndpointsParamsAppFilter>,
    pub with_tree: Val<bool>,
}

impl IntoValue for QueryCollectServiceEndpointsParamsApp {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("filter", self.filter.into_value()), ("withTree", self.with_tree.into_value())])
    }
}

impl From<QueryCollectServiceEndpointsParamsApp> for Val<QueryCollectServiceEndpointsParamsApp> {
    fn from(x: QueryCollectServiceEndpointsParamsApp) -> Self {
        as_val(x)
    }
}

/// QueryCollectServiceEndpointsParamsAppRef reads a QueryCollectServiceEndpointsParamsApp through its fields.
pub struct QueryCollectServiceEndpointsParamsAppRef(pub Ref<QueryCollectServiceEndpointsParamsApp>);

impl From<Ref<QueryCollectServiceEndpointsParamsApp>> for QueryCollectServiceEndpointsParamsAppRef {
    fn from(r: Ref<QueryCollectServiceEndpointsParamsApp>) -> Self {
        QueryCollectServiceEndpointsParamsAppRef(r)
    }
}

impl QueryCollectServiceEndpointsParamsAppRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn filter(&self) -> QueryCollectServiceEndpointsParamsAppFilterRef {
        QueryCollectServiceEndpointsParamsAppFilterRef(self.0.child("filter"))
    }
    pub fn with_tree(&self) -> Ref<bool> {
        self.0.child("withTree")
    }
}

/// QueryCollectServiceEndpointsParams is what QueryCollectServiceEndpoints takes.
#[derive(Default)]
pub struct QueryCollectServiceEndpointsParams {
    pub app: Val<QueryCollectServiceEndpointsParamsApp>,
}

impl IntoValue for QueryCollectServiceEndpointsParams {
    fn into_value(self) -> Value {
        fields(vec![("app", self.app.into_value())])
    }
}

impl From<QueryCollectServiceEndpointsParams> for Val<QueryCollectServiceEndpointsParams> {
    fn from(x: QueryCollectServiceEndpointsParams) -> Self {
        as_val(x)
    }
}

/// QueryCollectServiceEndpointsParamsRef reads a QueryCollectServiceEndpointsParams through its fields.
pub struct QueryCollectServiceEndpointsParamsRef(pub Ref<QueryCollectServiceEndpointsParams>);

impl From<Ref<QueryCollectServiceEndpointsParams>> for QueryCollectServiceEndpointsParamsRef {
    fn from(r: Ref<QueryCollectServiceEndpointsParams>) -> Self {
        QueryCollectServiceEndpointsParamsRef(r)
    }
}

impl QueryCollectServiceEndpointsParamsRef {
    pub fn app(&self) -> QueryCollectServiceEndpointsParamsAppRef {
        QueryCollectServiceEndpointsParamsAppRef(self.0.child("app"))
    }
}

/// QueryCollectServiceEndpointsReturnsListEndpoint is generated.
#[derive(Default)]
pub struct QueryCollectServiceEndpointsReturnsListEndpoint {
    pub protocol: Val<String>,
    pub app_protocol: Val<String>,
    pub host: Val<String>,
    pub port: Val<i64>,
    pub port_name: Val<String>,
    pub path: Val<String>,
    pub inner: Val<bool>,
}

impl IntoValue for QueryCollectServiceEndpointsReturnsListEndpoint {
    fn into_value(self) -> Value {
        fields(vec![("protocol", self.protocol.into_value()), ("appProtocol", self.app_protocol.into_value()), ("host", self.host.into_value()), ("port", self.port.into_value()), ("portName", self.port_name.into_value()), ("path", self.path.into_value()), ("inner", self.inner.into_value())])
    }
}

impl From<QueryCollectServiceEndpointsReturnsListEndpoint> for Val<QueryCollectServiceEndpointsReturnsListEndpoint> {
    fn from(x: QueryCollectServiceEndpointsReturnsListEndpoint) -> Self {
        as_val(x)
    }
}

/// QueryCollectServiceEndpointsReturnsListEndpointRef reads a QueryCollectServiceEndpointsReturnsListEndpoint through its fields.
pub struct QueryCollectServiceEndpointsReturnsListEndpointRef(pub Ref<QueryCollectServiceEndpointsReturnsListEndpoint>);

impl From<Ref<QueryCollectServiceEndpointsReturnsListEndpoint>> for QueryCollectServiceEndpointsReturnsListEndpointRef {
    fn from(r: Ref<QueryCollectServiceEndpointsReturnsListEndpoint>) -> Self {
        QueryCollectServiceEndpointsReturnsListEndpointRef(r)
    }
}

impl QueryCollectServiceEndpointsReturnsListEndpointRef {
    pub fn protocol(&self) -> Ref<String> {
        self.0.child("protocol")
    }
    pub fn app_protocol(&self) -> Ref<String> {
        self.0.child("appProtocol")
    }
    pub fn host(&self) -> Ref<String> {
        self.0.child("host")
    }
    pub fn port(&self) -> Ref<i64> {
        self.0.child("port")
    }
    pub fn port_name(&self) -> Ref<String> {
        self.0.child("portName")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn inner(&self) -> Ref<bool> {
        self.0.child("inner")
    }
}

/// QueryCollectServiceEndpointsReturnsList is generated.
#[derive(Default)]
pub struct QueryCollectServiceEndpointsReturnsList {
    pub endpoint: Val<QueryCollectServiceEndpointsReturnsListEndpoint>,
    pub r#ref: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub cluster: Val<String>,
    pub component: Val<String>,
}

impl IntoValue for QueryCollectServiceEndpointsReturnsList {
    fn into_value(self) -> Value {
        fields(vec![("endpoint", self.endpoint.into_value()), ("ref", self.r#ref.into_value()), ("cluster", self.cluster.into_value()), ("component", self.component.into_value())])
    }
}

impl From<QueryCollectServiceEndpointsReturnsList> for Val<QueryCollectServiceEndpointsReturnsList> {
    fn from(x: QueryCollectServiceEndpointsReturnsList) -> Self {
        as_val(x)
    }
}

/// QueryCollectServiceEndpointsReturnsListRef reads a QueryCollectServiceEndpointsReturnsList through its fields.
pub struct QueryCollectServiceEndpointsReturnsListRef(pub Ref<QueryCollectServiceEndpointsReturnsList>);

impl From<Ref<QueryCollectServiceEndpointsReturnsList>> for QueryCollectServiceEndpointsReturnsListRef {
    fn from(r: Ref<QueryCollectServiceEndpointsReturnsList>) -> Self {
        QueryCollectServiceEndpointsReturnsListRef(r)
    }
}

impl QueryCollectServiceEndpointsReturnsListRef {
    pub fn endpoint(&self) -> QueryCollectServiceEndpointsReturnsListEndpointRef {
        QueryCollectServiceEndpointsReturnsListEndpointRef(self.0.child("endpoint"))
    }
    pub fn r#ref(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("ref")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn component(&self) -> Ref<String> {
        self.0.child("component")
    }
}

/// QueryCollectServiceEndpointsReturns is what QueryCollectServiceEndpoints returns.
#[derive(Default)]
pub struct QueryCollectServiceEndpointsReturns {
    pub list: Val<Vec<Val<QueryCollectServiceEndpointsReturnsList>>>,
}

impl IntoValue for QueryCollectServiceEndpointsReturns {
    fn into_value(self) -> Value {
        fields(vec![("list", self.list.into_value())])
    }
}

impl From<QueryCollectServiceEndpointsReturns> for Val<QueryCollectServiceEndpointsReturns> {
    fn from(x: QueryCollectServiceEndpointsReturns) -> Self {
        as_val(x)
    }
}

/// QueryCollectServiceEndpointsReturnsRef reads a QueryCollectServiceEndpointsReturns through its fields.
pub struct QueryCollectServiceEndpointsReturnsRef(pub Ref<QueryCollectServiceEndpointsReturns>);

impl From<Ref<QueryCollectServiceEndpointsReturns>> for QueryCollectServiceEndpointsReturnsRef {
    fn from(r: Ref<QueryCollectServiceEndpointsReturns>) -> Self {
        QueryCollectServiceEndpointsReturnsRef(r)
    }
}

impl QueryCollectServiceEndpointsReturnsRef {
    pub fn list(&self) -> Ref<Vec<Val<QueryCollectServiceEndpointsReturnsList>>> {
        self.0.child("list")
    }
}

/// The action query.#CollectServiceEndpoints of vela/query.
pub const QUERY_COLLECT_SERVICE_ENDPOINTS: Action<QueryCollectServiceEndpointsParams, QueryCollectServiceEndpointsReturns, QueryCollectServiceEndpointsReturnsRef> = Action::new("vela/query", "query.#CollectServiceEndpoints", QueryCollectServiceEndpointsReturnsRef);

/// QueryGetApplicationTreeParamsAppFilter is generated.
#[derive(Default)]
pub struct QueryGetApplicationTreeParamsAppFilter {
    pub cluster: Val<String>,
    pub cluster_namespace: Val<String>,
    pub components: Val<Vec<Val<String>>>,
    pub query_newest: Val<bool>,
}

impl IntoValue for QueryGetApplicationTreeParamsAppFilter {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("clusterNamespace", self.cluster_namespace.into_value()), ("components", self.components.into_value()), ("queryNewest", self.query_newest.into_value())])
    }
}

impl From<QueryGetApplicationTreeParamsAppFilter> for Val<QueryGetApplicationTreeParamsAppFilter> {
    fn from(x: QueryGetApplicationTreeParamsAppFilter) -> Self {
        as_val(x)
    }
}

/// QueryGetApplicationTreeParamsAppFilterRef reads a QueryGetApplicationTreeParamsAppFilter through its fields.
pub struct QueryGetApplicationTreeParamsAppFilterRef(pub Ref<QueryGetApplicationTreeParamsAppFilter>);

impl From<Ref<QueryGetApplicationTreeParamsAppFilter>> for QueryGetApplicationTreeParamsAppFilterRef {
    fn from(r: Ref<QueryGetApplicationTreeParamsAppFilter>) -> Self {
        QueryGetApplicationTreeParamsAppFilterRef(r)
    }
}

impl QueryGetApplicationTreeParamsAppFilterRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn cluster_namespace(&self) -> Ref<String> {
        self.0.child("clusterNamespace")
    }
    pub fn components(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("components")
    }
    pub fn query_newest(&self) -> Ref<bool> {
        self.0.child("queryNewest")
    }
}

/// QueryGetApplicationTreeParamsApp is generated.
#[derive(Default)]
pub struct QueryGetApplicationTreeParamsApp {
    pub name: Val<String>,
    pub namespace: Val<String>,
    pub filter: Val<QueryGetApplicationTreeParamsAppFilter>,
    pub with_tree: Val<bool>,
}

impl IntoValue for QueryGetApplicationTreeParamsApp {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("filter", self.filter.into_value()), ("withTree", self.with_tree.into_value())])
    }
}

impl From<QueryGetApplicationTreeParamsApp> for Val<QueryGetApplicationTreeParamsApp> {
    fn from(x: QueryGetApplicationTreeParamsApp) -> Self {
        as_val(x)
    }
}

/// QueryGetApplicationTreeParamsAppRef reads a QueryGetApplicationTreeParamsApp through its fields.
pub struct QueryGetApplicationTreeParamsAppRef(pub Ref<QueryGetApplicationTreeParamsApp>);

impl From<Ref<QueryGetApplicationTreeParamsApp>> for QueryGetApplicationTreeParamsAppRef {
    fn from(r: Ref<QueryGetApplicationTreeParamsApp>) -> Self {
        QueryGetApplicationTreeParamsAppRef(r)
    }
}

impl QueryGetApplicationTreeParamsAppRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn filter(&self) -> QueryGetApplicationTreeParamsAppFilterRef {
        QueryGetApplicationTreeParamsAppFilterRef(self.0.child("filter"))
    }
    pub fn with_tree(&self) -> Ref<bool> {
        self.0.child("withTree")
    }
}

/// QueryGetApplicationTreeParams is what QueryGetApplicationTree takes.
#[derive(Default)]
pub struct QueryGetApplicationTreeParams {
    pub app: Val<QueryGetApplicationTreeParamsApp>,
}

impl IntoValue for QueryGetApplicationTreeParams {
    fn into_value(self) -> Value {
        fields(vec![("app", self.app.into_value())])
    }
}

impl From<QueryGetApplicationTreeParams> for Val<QueryGetApplicationTreeParams> {
    fn from(x: QueryGetApplicationTreeParams) -> Self {
        as_val(x)
    }
}

/// QueryGetApplicationTreeParamsRef reads a QueryGetApplicationTreeParams through its fields.
pub struct QueryGetApplicationTreeParamsRef(pub Ref<QueryGetApplicationTreeParams>);

impl From<Ref<QueryGetApplicationTreeParams>> for QueryGetApplicationTreeParamsRef {
    fn from(r: Ref<QueryGetApplicationTreeParams>) -> Self {
        QueryGetApplicationTreeParamsRef(r)
    }
}

impl QueryGetApplicationTreeParamsRef {
    pub fn app(&self) -> QueryGetApplicationTreeParamsAppRef {
        QueryGetApplicationTreeParamsAppRef(self.0.child("app"))
    }
}

/// QueryGetApplicationTreeReturnsList is generated.
#[derive(Default)]
pub struct QueryGetApplicationTreeReturnsList {
    pub name: Val<String>,
    pub namespace: Val<String>,
    pub cluster: Val<String>,
    pub component: Val<String>,
    pub r#trait: Val<String>,
    pub kind: Val<String>,
    pub uid: Val<String>,
    pub api_version: Val<String>,
    pub resource_version: Val<String>,
    pub publish_version: Val<String>,
    pub deploy_version: Val<String>,
    pub revision: Val<String>,
    pub latest: Val<bool>,
}

impl IntoValue for QueryGetApplicationTreeReturnsList {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("namespace", self.namespace.into_value()), ("cluster", self.cluster.into_value()), ("component", self.component.into_value()), ("trait", self.r#trait.into_value()), ("kind", self.kind.into_value()), ("uid", self.uid.into_value()), ("apiVersion", self.api_version.into_value()), ("resourceVersion", self.resource_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("deployVersion", self.deploy_version.into_value()), ("revision", self.revision.into_value()), ("latest", self.latest.into_value())])
    }
}

impl From<QueryGetApplicationTreeReturnsList> for Val<QueryGetApplicationTreeReturnsList> {
    fn from(x: QueryGetApplicationTreeReturnsList) -> Self {
        as_val(x)
    }
}

/// QueryGetApplicationTreeReturnsListRef reads a QueryGetApplicationTreeReturnsList through its fields.
pub struct QueryGetApplicationTreeReturnsListRef(pub Ref<QueryGetApplicationTreeReturnsList>);

impl From<Ref<QueryGetApplicationTreeReturnsList>> for QueryGetApplicationTreeReturnsListRef {
    fn from(r: Ref<QueryGetApplicationTreeReturnsList>) -> Self {
        QueryGetApplicationTreeReturnsListRef(r)
    }
}

impl QueryGetApplicationTreeReturnsListRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn component(&self) -> Ref<String> {
        self.0.child("component")
    }
    pub fn r#trait(&self) -> Ref<String> {
        self.0.child("trait")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn uid(&self) -> Ref<String> {
        self.0.child("uid")
    }
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn resource_version(&self) -> Ref<String> {
        self.0.child("resourceVersion")
    }
    pub fn publish_version(&self) -> Ref<String> {
        self.0.child("publishVersion")
    }
    pub fn deploy_version(&self) -> Ref<String> {
        self.0.child("deployVersion")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn latest(&self) -> Ref<bool> {
        self.0.child("latest")
    }
}

/// QueryGetApplicationTreeReturns is what QueryGetApplicationTree returns.
#[derive(Default)]
pub struct QueryGetApplicationTreeReturns {
    pub list: Val<Vec<Val<QueryGetApplicationTreeReturnsList>>>,
    pub err: Val<String>,
}

impl IntoValue for QueryGetApplicationTreeReturns {
    fn into_value(self) -> Value {
        fields(vec![("list", self.list.into_value()), ("err", self.err.into_value())])
    }
}

impl From<QueryGetApplicationTreeReturns> for Val<QueryGetApplicationTreeReturns> {
    fn from(x: QueryGetApplicationTreeReturns) -> Self {
        as_val(x)
    }
}

/// QueryGetApplicationTreeReturnsRef reads a QueryGetApplicationTreeReturns through its fields.
pub struct QueryGetApplicationTreeReturnsRef(pub Ref<QueryGetApplicationTreeReturns>);

impl From<Ref<QueryGetApplicationTreeReturns>> for QueryGetApplicationTreeReturnsRef {
    fn from(r: Ref<QueryGetApplicationTreeReturns>) -> Self {
        QueryGetApplicationTreeReturnsRef(r)
    }
}

impl QueryGetApplicationTreeReturnsRef {
    pub fn list(&self) -> Ref<Vec<Val<QueryGetApplicationTreeReturnsList>>> {
        self.0.child("list")
    }
    pub fn err(&self) -> Ref<String> {
        self.0.child("err")
    }
}

/// The action query.#GetApplicationTree of vela/query.
pub const QUERY_GET_APPLICATION_TREE: Action<QueryGetApplicationTreeParams, QueryGetApplicationTreeReturns, QueryGetApplicationTreeReturnsRef> = Action::new("vela/query", "query.#GetApplicationTree", QueryGetApplicationTreeReturnsRef);

/// QueryApplyParams is what QueryApply takes.
#[derive(Default)]
pub struct QueryApplyParams {
}

impl IntoValue for QueryApplyParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryApplyParams> for Val<QueryApplyParams> {
    fn from(x: QueryApplyParams) -> Self {
        as_val(x)
    }
}

/// QueryApplyParamsRef reads a QueryApplyParams through its fields.
pub struct QueryApplyParamsRef(pub Ref<QueryApplyParams>);

impl From<Ref<QueryApplyParams>> for QueryApplyParamsRef {
    fn from(r: Ref<QueryApplyParams>) -> Self {
        QueryApplyParamsRef(r)
    }
}

/// QueryApplyReturns is what QueryApply returns.
#[derive(Default)]
pub struct QueryApplyReturns {
}

impl IntoValue for QueryApplyReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryApplyReturns> for Val<QueryApplyReturns> {
    fn from(x: QueryApplyReturns) -> Self {
        as_val(x)
    }
}

/// QueryApplyReturnsRef reads a QueryApplyReturns through its fields.
pub struct QueryApplyReturnsRef(pub Ref<QueryApplyReturns>);

impl From<Ref<QueryApplyReturns>> for QueryApplyReturnsRef {
    fn from(r: Ref<QueryApplyReturns>) -> Self {
        QueryApplyReturnsRef(r)
    }
}

/// The action query.#Apply of vela/query.
pub const QUERY_APPLY: Action<QueryApplyParams, QueryApplyReturns, QueryApplyReturnsRef> = Action::new("vela/query", "query.#Apply", QueryApplyReturnsRef);

/// QueryPatchParams is what QueryPatch takes.
#[derive(Default)]
pub struct QueryPatchParams {
}

impl IntoValue for QueryPatchParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryPatchParams> for Val<QueryPatchParams> {
    fn from(x: QueryPatchParams) -> Self {
        as_val(x)
    }
}

/// QueryPatchParamsRef reads a QueryPatchParams through its fields.
pub struct QueryPatchParamsRef(pub Ref<QueryPatchParams>);

impl From<Ref<QueryPatchParams>> for QueryPatchParamsRef {
    fn from(r: Ref<QueryPatchParams>) -> Self {
        QueryPatchParamsRef(r)
    }
}

/// QueryPatchReturns is what QueryPatch returns.
#[derive(Default)]
pub struct QueryPatchReturns {
}

impl IntoValue for QueryPatchReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryPatchReturns> for Val<QueryPatchReturns> {
    fn from(x: QueryPatchReturns) -> Self {
        as_val(x)
    }
}

/// QueryPatchReturnsRef reads a QueryPatchReturns through its fields.
pub struct QueryPatchReturnsRef(pub Ref<QueryPatchReturns>);

impl From<Ref<QueryPatchReturns>> for QueryPatchReturnsRef {
    fn from(r: Ref<QueryPatchReturns>) -> Self {
        QueryPatchReturnsRef(r)
    }
}

/// The action query.#Patch of vela/query.
pub const QUERY_PATCH: Action<QueryPatchParams, QueryPatchReturns, QueryPatchReturnsRef> = Action::new("vela/query", "query.#Patch", QueryPatchReturnsRef);

/// QueryApplyInParallelParams is what QueryApplyInParallel takes.
#[derive(Default)]
pub struct QueryApplyInParallelParams {
}

impl IntoValue for QueryApplyInParallelParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryApplyInParallelParams> for Val<QueryApplyInParallelParams> {
    fn from(x: QueryApplyInParallelParams) -> Self {
        as_val(x)
    }
}

/// QueryApplyInParallelParamsRef reads a QueryApplyInParallelParams through its fields.
pub struct QueryApplyInParallelParamsRef(pub Ref<QueryApplyInParallelParams>);

impl From<Ref<QueryApplyInParallelParams>> for QueryApplyInParallelParamsRef {
    fn from(r: Ref<QueryApplyInParallelParams>) -> Self {
        QueryApplyInParallelParamsRef(r)
    }
}

/// QueryApplyInParallelReturns is what QueryApplyInParallel returns.
#[derive(Default)]
pub struct QueryApplyInParallelReturns {
}

impl IntoValue for QueryApplyInParallelReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryApplyInParallelReturns> for Val<QueryApplyInParallelReturns> {
    fn from(x: QueryApplyInParallelReturns) -> Self {
        as_val(x)
    }
}

/// QueryApplyInParallelReturnsRef reads a QueryApplyInParallelReturns through its fields.
pub struct QueryApplyInParallelReturnsRef(pub Ref<QueryApplyInParallelReturns>);

impl From<Ref<QueryApplyInParallelReturns>> for QueryApplyInParallelReturnsRef {
    fn from(r: Ref<QueryApplyInParallelReturns>) -> Self {
        QueryApplyInParallelReturnsRef(r)
    }
}

/// The action query.#ApplyInParallel of vela/query.
pub const QUERY_APPLY_IN_PARALLEL: Action<QueryApplyInParallelParams, QueryApplyInParallelReturns, QueryApplyInParallelReturnsRef> = Action::new("vela/query", "query.#ApplyInParallel", QueryApplyInParallelReturnsRef);

/// QueryReadParams is what QueryRead takes.
#[derive(Default)]
pub struct QueryReadParams {
}

impl IntoValue for QueryReadParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryReadParams> for Val<QueryReadParams> {
    fn from(x: QueryReadParams) -> Self {
        as_val(x)
    }
}

/// QueryReadParamsRef reads a QueryReadParams through its fields.
pub struct QueryReadParamsRef(pub Ref<QueryReadParams>);

impl From<Ref<QueryReadParams>> for QueryReadParamsRef {
    fn from(r: Ref<QueryReadParams>) -> Self {
        QueryReadParamsRef(r)
    }
}

/// QueryReadReturns is what QueryRead returns.
#[derive(Default)]
pub struct QueryReadReturns {
}

impl IntoValue for QueryReadReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryReadReturns> for Val<QueryReadReturns> {
    fn from(x: QueryReadReturns) -> Self {
        as_val(x)
    }
}

/// QueryReadReturnsRef reads a QueryReadReturns through its fields.
pub struct QueryReadReturnsRef(pub Ref<QueryReadReturns>);

impl From<Ref<QueryReadReturns>> for QueryReadReturnsRef {
    fn from(r: Ref<QueryReadReturns>) -> Self {
        QueryReadReturnsRef(r)
    }
}

/// The action query.#Read of vela/query.
pub const QUERY_READ: Action<QueryReadParams, QueryReadReturns, QueryReadReturnsRef> = Action::new("vela/query", "query.#Read", QueryReadReturnsRef);

/// QueryListParams is what QueryList takes.
#[derive(Default)]
pub struct QueryListParams {
}

impl IntoValue for QueryListParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryListParams> for Val<QueryListParams> {
    fn from(x: QueryListParams) -> Self {
        as_val(x)
    }
}

/// QueryListParamsRef reads a QueryListParams through its fields.
pub struct QueryListParamsRef(pub Ref<QueryListParams>);

impl From<Ref<QueryListParams>> for QueryListParamsRef {
    fn from(r: Ref<QueryListParams>) -> Self {
        QueryListParamsRef(r)
    }
}

/// QueryListReturns is what QueryList returns.
#[derive(Default)]
pub struct QueryListReturns {
}

impl IntoValue for QueryListReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryListReturns> for Val<QueryListReturns> {
    fn from(x: QueryListReturns) -> Self {
        as_val(x)
    }
}

/// QueryListReturnsRef reads a QueryListReturns through its fields.
pub struct QueryListReturnsRef(pub Ref<QueryListReturns>);

impl From<Ref<QueryListReturns>> for QueryListReturnsRef {
    fn from(r: Ref<QueryListReturns>) -> Self {
        QueryListReturnsRef(r)
    }
}

/// The action query.#List of vela/query.
pub const QUERY_LIST: Action<QueryListParams, QueryListReturns, QueryListReturnsRef> = Action::new("vela/query", "query.#List", QueryListReturnsRef);

/// QueryDeleteParams is what QueryDelete takes.
#[derive(Default)]
pub struct QueryDeleteParams {
}

impl IntoValue for QueryDeleteParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryDeleteParams> for Val<QueryDeleteParams> {
    fn from(x: QueryDeleteParams) -> Self {
        as_val(x)
    }
}

/// QueryDeleteParamsRef reads a QueryDeleteParams through its fields.
pub struct QueryDeleteParamsRef(pub Ref<QueryDeleteParams>);

impl From<Ref<QueryDeleteParams>> for QueryDeleteParamsRef {
    fn from(r: Ref<QueryDeleteParams>) -> Self {
        QueryDeleteParamsRef(r)
    }
}

/// QueryDeleteReturns is what QueryDelete returns.
#[derive(Default)]
pub struct QueryDeleteReturns {
}

impl IntoValue for QueryDeleteReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<QueryDeleteReturns> for Val<QueryDeleteReturns> {
    fn from(x: QueryDeleteReturns) -> Self {
        as_val(x)
    }
}

/// QueryDeleteReturnsRef reads a QueryDeleteReturns through its fields.
pub struct QueryDeleteReturnsRef(pub Ref<QueryDeleteReturns>);

impl From<Ref<QueryDeleteReturns>> for QueryDeleteReturnsRef {
    fn from(r: Ref<QueryDeleteReturns>) -> Self {
        QueryDeleteReturnsRef(r)
    }
}

/// The action query.#Delete of vela/query.
pub const QUERY_DELETE: Action<QueryDeleteParams, QueryDeleteReturns, QueryDeleteReturnsRef> = Action::new("vela/query", "query.#Delete", QueryDeleteReturnsRef);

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

/// TerraformLoadTerraformComponentsParams is what TerraformLoadTerraformComponents takes.
#[derive(Default)]
pub struct TerraformLoadTerraformComponentsParams {
}

impl IntoValue for TerraformLoadTerraformComponentsParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<TerraformLoadTerraformComponentsParams> for Val<TerraformLoadTerraformComponentsParams> {
    fn from(x: TerraformLoadTerraformComponentsParams) -> Self {
        as_val(x)
    }
}

/// TerraformLoadTerraformComponentsParamsRef reads a TerraformLoadTerraformComponentsParams through its fields.
pub struct TerraformLoadTerraformComponentsParamsRef(pub Ref<TerraformLoadTerraformComponentsParams>);

impl From<Ref<TerraformLoadTerraformComponentsParams>> for TerraformLoadTerraformComponentsParamsRef {
    fn from(r: Ref<TerraformLoadTerraformComponentsParams>) -> Self {
        TerraformLoadTerraformComponentsParamsRef(r)
    }
}

/// TerraformLoadTerraformComponentsReturnsOutputs is generated.
#[derive(Default)]
pub struct TerraformLoadTerraformComponentsReturnsOutputs {
    pub components: Val<Vec<Val<Value>>>,
}

impl IntoValue for TerraformLoadTerraformComponentsReturnsOutputs {
    fn into_value(self) -> Value {
        fields(vec![("components", self.components.into_value())])
    }
}

impl From<TerraformLoadTerraformComponentsReturnsOutputs> for Val<TerraformLoadTerraformComponentsReturnsOutputs> {
    fn from(x: TerraformLoadTerraformComponentsReturnsOutputs) -> Self {
        as_val(x)
    }
}

/// TerraformLoadTerraformComponentsReturnsOutputsRef reads a TerraformLoadTerraformComponentsReturnsOutputs through its fields.
pub struct TerraformLoadTerraformComponentsReturnsOutputsRef(pub Ref<TerraformLoadTerraformComponentsReturnsOutputs>);

impl From<Ref<TerraformLoadTerraformComponentsReturnsOutputs>> for TerraformLoadTerraformComponentsReturnsOutputsRef {
    fn from(r: Ref<TerraformLoadTerraformComponentsReturnsOutputs>) -> Self {
        TerraformLoadTerraformComponentsReturnsOutputsRef(r)
    }
}

impl TerraformLoadTerraformComponentsReturnsOutputsRef {
    pub fn components(&self) -> Ref<Vec<Val<Value>>> {
        self.0.child("components")
    }
}

/// TerraformLoadTerraformComponentsReturns is what TerraformLoadTerraformComponents returns.
#[derive(Default)]
pub struct TerraformLoadTerraformComponentsReturns {
    pub outputs: Val<TerraformLoadTerraformComponentsReturnsOutputs>,
}

impl IntoValue for TerraformLoadTerraformComponentsReturns {
    fn into_value(self) -> Value {
        fields(vec![("outputs", self.outputs.into_value())])
    }
}

impl From<TerraformLoadTerraformComponentsReturns> for Val<TerraformLoadTerraformComponentsReturns> {
    fn from(x: TerraformLoadTerraformComponentsReturns) -> Self {
        as_val(x)
    }
}

/// TerraformLoadTerraformComponentsReturnsRef reads a TerraformLoadTerraformComponentsReturns through its fields.
pub struct TerraformLoadTerraformComponentsReturnsRef(pub Ref<TerraformLoadTerraformComponentsReturns>);

impl From<Ref<TerraformLoadTerraformComponentsReturns>> for TerraformLoadTerraformComponentsReturnsRef {
    fn from(r: Ref<TerraformLoadTerraformComponentsReturns>) -> Self {
        TerraformLoadTerraformComponentsReturnsRef(r)
    }
}

impl TerraformLoadTerraformComponentsReturnsRef {
    pub fn outputs(&self) -> TerraformLoadTerraformComponentsReturnsOutputsRef {
        TerraformLoadTerraformComponentsReturnsOutputsRef(self.0.child("outputs"))
    }
}

/// The action terraform.#LoadTerraformComponents of vela/terraform.
pub const TERRAFORM_LOAD_TERRAFORM_COMPONENTS: Action<TerraformLoadTerraformComponentsParams, TerraformLoadTerraformComponentsReturns, TerraformLoadTerraformComponentsReturnsRef> = Action::new("vela/terraform", "terraform.#LoadTerraformComponents", TerraformLoadTerraformComponentsReturnsRef);

/// TerraformGetConnectionStatusParamsInputs is generated.
#[derive(Default)]
pub struct TerraformGetConnectionStatusParamsInputs {
    pub component_name: Val<String>,
}

impl IntoValue for TerraformGetConnectionStatusParamsInputs {
    fn into_value(self) -> Value {
        fields(vec![("componentName", self.component_name.into_value())])
    }
}

impl From<TerraformGetConnectionStatusParamsInputs> for Val<TerraformGetConnectionStatusParamsInputs> {
    fn from(x: TerraformGetConnectionStatusParamsInputs) -> Self {
        as_val(x)
    }
}

/// TerraformGetConnectionStatusParamsInputsRef reads a TerraformGetConnectionStatusParamsInputs through its fields.
pub struct TerraformGetConnectionStatusParamsInputsRef(pub Ref<TerraformGetConnectionStatusParamsInputs>);

impl From<Ref<TerraformGetConnectionStatusParamsInputs>> for TerraformGetConnectionStatusParamsInputsRef {
    fn from(r: Ref<TerraformGetConnectionStatusParamsInputs>) -> Self {
        TerraformGetConnectionStatusParamsInputsRef(r)
    }
}

impl TerraformGetConnectionStatusParamsInputsRef {
    pub fn component_name(&self) -> Ref<String> {
        self.0.child("componentName")
    }
}

/// TerraformGetConnectionStatusParams is what TerraformGetConnectionStatus takes.
#[derive(Default)]
pub struct TerraformGetConnectionStatusParams {
    pub inputs: Val<TerraformGetConnectionStatusParamsInputs>,
}

impl IntoValue for TerraformGetConnectionStatusParams {
    fn into_value(self) -> Value {
        fields(vec![("inputs", self.inputs.into_value())])
    }
}

impl From<TerraformGetConnectionStatusParams> for Val<TerraformGetConnectionStatusParams> {
    fn from(x: TerraformGetConnectionStatusParams) -> Self {
        as_val(x)
    }
}

/// TerraformGetConnectionStatusParamsRef reads a TerraformGetConnectionStatusParams through its fields.
pub struct TerraformGetConnectionStatusParamsRef(pub Ref<TerraformGetConnectionStatusParams>);

impl From<Ref<TerraformGetConnectionStatusParams>> for TerraformGetConnectionStatusParamsRef {
    fn from(r: Ref<TerraformGetConnectionStatusParams>) -> Self {
        TerraformGetConnectionStatusParamsRef(r)
    }
}

impl TerraformGetConnectionStatusParamsRef {
    pub fn inputs(&self) -> TerraformGetConnectionStatusParamsInputsRef {
        TerraformGetConnectionStatusParamsInputsRef(self.0.child("inputs"))
    }
}

/// TerraformGetConnectionStatusReturnsOutputs is generated.
#[derive(Default)]
pub struct TerraformGetConnectionStatusReturnsOutputs {
    pub healthy: Val<bool>,
}

impl IntoValue for TerraformGetConnectionStatusReturnsOutputs {
    fn into_value(self) -> Value {
        fields(vec![("healthy", self.healthy.into_value())])
    }
}

impl From<TerraformGetConnectionStatusReturnsOutputs> for Val<TerraformGetConnectionStatusReturnsOutputs> {
    fn from(x: TerraformGetConnectionStatusReturnsOutputs) -> Self {
        as_val(x)
    }
}

/// TerraformGetConnectionStatusReturnsOutputsRef reads a TerraformGetConnectionStatusReturnsOutputs through its fields.
pub struct TerraformGetConnectionStatusReturnsOutputsRef(pub Ref<TerraformGetConnectionStatusReturnsOutputs>);

impl From<Ref<TerraformGetConnectionStatusReturnsOutputs>> for TerraformGetConnectionStatusReturnsOutputsRef {
    fn from(r: Ref<TerraformGetConnectionStatusReturnsOutputs>) -> Self {
        TerraformGetConnectionStatusReturnsOutputsRef(r)
    }
}

impl TerraformGetConnectionStatusReturnsOutputsRef {
    pub fn healthy(&self) -> Ref<bool> {
        self.0.child("healthy")
    }
}

/// TerraformGetConnectionStatusReturns is what TerraformGetConnectionStatus returns.
#[derive(Default)]
pub struct TerraformGetConnectionStatusReturns {
    pub outputs: Val<TerraformGetConnectionStatusReturnsOutputs>,
}

impl IntoValue for TerraformGetConnectionStatusReturns {
    fn into_value(self) -> Value {
        fields(vec![("outputs", self.outputs.into_value())])
    }
}

impl From<TerraformGetConnectionStatusReturns> for Val<TerraformGetConnectionStatusReturns> {
    fn from(x: TerraformGetConnectionStatusReturns) -> Self {
        as_val(x)
    }
}

/// TerraformGetConnectionStatusReturnsRef reads a TerraformGetConnectionStatusReturns through its fields.
pub struct TerraformGetConnectionStatusReturnsRef(pub Ref<TerraformGetConnectionStatusReturns>);

impl From<Ref<TerraformGetConnectionStatusReturns>> for TerraformGetConnectionStatusReturnsRef {
    fn from(r: Ref<TerraformGetConnectionStatusReturns>) -> Self {
        TerraformGetConnectionStatusReturnsRef(r)
    }
}

impl TerraformGetConnectionStatusReturnsRef {
    pub fn outputs(&self) -> TerraformGetConnectionStatusReturnsOutputsRef {
        TerraformGetConnectionStatusReturnsOutputsRef(self.0.child("outputs"))
    }
}

/// The action terraform.#GetConnectionStatus of vela/terraform.
pub const TERRAFORM_GET_CONNECTION_STATUS: Action<TerraformGetConnectionStatusParams, TerraformGetConnectionStatusReturns, TerraformGetConnectionStatusReturnsRef> = Action::new("vela/terraform", "terraform.#GetConnectionStatus", TerraformGetConnectionStatusReturnsRef);

/// TimeDateToTimestampParams is what TimeDateToTimestamp takes.
#[derive(Default)]
pub struct TimeDateToTimestampParams {
    pub date: Val<String>,
    pub layout: Val<String>,
}

impl IntoValue for TimeDateToTimestampParams {
    fn into_value(self) -> Value {
        fields(vec![("date", self.date.into_value()), ("layout", self.layout.into_value())])
    }
}

impl From<TimeDateToTimestampParams> for Val<TimeDateToTimestampParams> {
    fn from(x: TimeDateToTimestampParams) -> Self {
        as_val(x)
    }
}

/// TimeDateToTimestampParamsRef reads a TimeDateToTimestampParams through its fields.
pub struct TimeDateToTimestampParamsRef(pub Ref<TimeDateToTimestampParams>);

impl From<Ref<TimeDateToTimestampParams>> for TimeDateToTimestampParamsRef {
    fn from(r: Ref<TimeDateToTimestampParams>) -> Self {
        TimeDateToTimestampParamsRef(r)
    }
}

impl TimeDateToTimestampParamsRef {
    pub fn date(&self) -> Ref<String> {
        self.0.child("date")
    }
    pub fn layout(&self) -> Ref<String> {
        self.0.child("layout")
    }
}

/// TimeDateToTimestampReturns is what TimeDateToTimestamp returns.
#[derive(Default)]
pub struct TimeDateToTimestampReturns {
    pub timestamp: Val<Value>,
}

impl IntoValue for TimeDateToTimestampReturns {
    fn into_value(self) -> Value {
        fields(vec![("timestamp", self.timestamp.into_value())])
    }
}

impl From<TimeDateToTimestampReturns> for Val<TimeDateToTimestampReturns> {
    fn from(x: TimeDateToTimestampReturns) -> Self {
        as_val(x)
    }
}

/// TimeDateToTimestampReturnsRef reads a TimeDateToTimestampReturns through its fields.
pub struct TimeDateToTimestampReturnsRef(pub Ref<TimeDateToTimestampReturns>);

impl From<Ref<TimeDateToTimestampReturns>> for TimeDateToTimestampReturnsRef {
    fn from(r: Ref<TimeDateToTimestampReturns>) -> Self {
        TimeDateToTimestampReturnsRef(r)
    }
}

impl TimeDateToTimestampReturnsRef {
    pub fn timestamp(&self) -> Ref<Value> {
        self.0.child("timestamp")
    }
}

/// The action time.#DateToTimestamp of vela/time.
pub const TIME_DATE_TO_TIMESTAMP: Action<TimeDateToTimestampParams, TimeDateToTimestampReturns, TimeDateToTimestampReturnsRef> = Action::new("vela/time", "time.#DateToTimestamp", TimeDateToTimestampReturnsRef);

/// TimeTimestampToDateParams is what TimeTimestampToDate takes.
#[derive(Default)]
pub struct TimeTimestampToDateParams {
    pub timestamp: Val<Value>,
    pub layout: Val<String>,
}

impl IntoValue for TimeTimestampToDateParams {
    fn into_value(self) -> Value {
        fields(vec![("timestamp", self.timestamp.into_value()), ("layout", self.layout.into_value())])
    }
}

impl From<TimeTimestampToDateParams> for Val<TimeTimestampToDateParams> {
    fn from(x: TimeTimestampToDateParams) -> Self {
        as_val(x)
    }
}

/// TimeTimestampToDateParamsRef reads a TimeTimestampToDateParams through its fields.
pub struct TimeTimestampToDateParamsRef(pub Ref<TimeTimestampToDateParams>);

impl From<Ref<TimeTimestampToDateParams>> for TimeTimestampToDateParamsRef {
    fn from(r: Ref<TimeTimestampToDateParams>) -> Self {
        TimeTimestampToDateParamsRef(r)
    }
}

impl TimeTimestampToDateParamsRef {
    pub fn timestamp(&self) -> Ref<Value> {
        self.0.child("timestamp")
    }
    pub fn layout(&self) -> Ref<String> {
        self.0.child("layout")
    }
}

/// TimeTimestampToDateReturns is what TimeTimestampToDate returns.
#[derive(Default)]
pub struct TimeTimestampToDateReturns {
    pub date: Val<String>,
}

impl IntoValue for TimeTimestampToDateReturns {
    fn into_value(self) -> Value {
        fields(vec![("date", self.date.into_value())])
    }
}

impl From<TimeTimestampToDateReturns> for Val<TimeTimestampToDateReturns> {
    fn from(x: TimeTimestampToDateReturns) -> Self {
        as_val(x)
    }
}

/// TimeTimestampToDateReturnsRef reads a TimeTimestampToDateReturns through its fields.
pub struct TimeTimestampToDateReturnsRef(pub Ref<TimeTimestampToDateReturns>);

impl From<Ref<TimeTimestampToDateReturns>> for TimeTimestampToDateReturnsRef {
    fn from(r: Ref<TimeTimestampToDateReturns>) -> Self {
        TimeTimestampToDateReturnsRef(r)
    }
}

impl TimeTimestampToDateReturnsRef {
    pub fn date(&self) -> Ref<String> {
        self.0.child("date")
    }
}

/// The action time.#TimestampToDate of vela/time.
pub const TIME_TIMESTAMP_TO_DATE: Action<TimeTimestampToDateParams, TimeTimestampToDateReturns, TimeTimestampToDateReturnsRef> = Action::new("vela/time", "time.#TimestampToDate", TimeTimestampToDateReturnsRef);

/// UtilPatchK8sObjectParams is what UtilPatchK8sObject takes.
#[derive(Default)]
pub struct UtilPatchK8sObjectParams {
    pub value: Val<std::collections::BTreeMap<String, Val<Value>>>,
    pub patch: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for UtilPatchK8sObjectParams {
    fn into_value(self) -> Value {
        fields(vec![("value", self.value.into_value()), ("patch", self.patch.into_value())])
    }
}

impl From<UtilPatchK8sObjectParams> for Val<UtilPatchK8sObjectParams> {
    fn from(x: UtilPatchK8sObjectParams) -> Self {
        as_val(x)
    }
}

/// UtilPatchK8sObjectParamsRef reads a UtilPatchK8sObjectParams through its fields.
pub struct UtilPatchK8sObjectParamsRef(pub Ref<UtilPatchK8sObjectParams>);

impl From<Ref<UtilPatchK8sObjectParams>> for UtilPatchK8sObjectParamsRef {
    fn from(r: Ref<UtilPatchK8sObjectParams>) -> Self {
        UtilPatchK8sObjectParamsRef(r)
    }
}

impl UtilPatchK8sObjectParamsRef {
    pub fn value(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("value")
    }
    pub fn patch(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("patch")
    }
}

/// UtilPatchK8sObjectReturns is what UtilPatchK8sObject returns.
#[derive(Default)]
pub struct UtilPatchK8sObjectReturns {
    pub result: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for UtilPatchK8sObjectReturns {
    fn into_value(self) -> Value {
        fields(vec![("result", self.result.into_value())])
    }
}

impl From<UtilPatchK8sObjectReturns> for Val<UtilPatchK8sObjectReturns> {
    fn from(x: UtilPatchK8sObjectReturns) -> Self {
        as_val(x)
    }
}

/// UtilPatchK8sObjectReturnsRef reads a UtilPatchK8sObjectReturns through its fields.
pub struct UtilPatchK8sObjectReturnsRef(pub Ref<UtilPatchK8sObjectReturns>);

impl From<Ref<UtilPatchK8sObjectReturns>> for UtilPatchK8sObjectReturnsRef {
    fn from(r: Ref<UtilPatchK8sObjectReturns>) -> Self {
        UtilPatchK8sObjectReturnsRef(r)
    }
}

impl UtilPatchK8sObjectReturnsRef {
    pub fn result(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("result")
    }
}

/// The action util.#PatchK8sObject of vela/util.
pub const UTIL_PATCH_K8S_OBJECT: Action<UtilPatchK8sObjectParams, UtilPatchK8sObjectReturns, UtilPatchK8sObjectReturnsRef> = Action::new("vela/util", "util.#PatchK8sObject", UtilPatchK8sObjectReturnsRef);

/// UtilConvertStringParams is what UtilConvertString takes.
#[derive(Default)]
pub struct UtilConvertStringParams {
    pub bt: Val<Value>,
}

impl IntoValue for UtilConvertStringParams {
    fn into_value(self) -> Value {
        fields(vec![("bt", self.bt.into_value())])
    }
}

impl From<UtilConvertStringParams> for Val<UtilConvertStringParams> {
    fn from(x: UtilConvertStringParams) -> Self {
        as_val(x)
    }
}

/// UtilConvertStringParamsRef reads a UtilConvertStringParams through its fields.
pub struct UtilConvertStringParamsRef(pub Ref<UtilConvertStringParams>);

impl From<Ref<UtilConvertStringParams>> for UtilConvertStringParamsRef {
    fn from(r: Ref<UtilConvertStringParams>) -> Self {
        UtilConvertStringParamsRef(r)
    }
}

impl UtilConvertStringParamsRef {
    pub fn bt(&self) -> Ref<Value> {
        self.0.child("bt")
    }
}

/// UtilConvertStringReturns is what UtilConvertString returns.
#[derive(Default)]
pub struct UtilConvertStringReturns {
    pub str: Val<String>,
}

impl IntoValue for UtilConvertStringReturns {
    fn into_value(self) -> Value {
        fields(vec![("str", self.str.into_value())])
    }
}

impl From<UtilConvertStringReturns> for Val<UtilConvertStringReturns> {
    fn from(x: UtilConvertStringReturns) -> Self {
        as_val(x)
    }
}

/// UtilConvertStringReturnsRef reads a UtilConvertStringReturns through its fields.
pub struct UtilConvertStringReturnsRef(pub Ref<UtilConvertStringReturns>);

impl From<Ref<UtilConvertStringReturns>> for UtilConvertStringReturnsRef {
    fn from(r: Ref<UtilConvertStringReturns>) -> Self {
        UtilConvertStringReturnsRef(r)
    }
}

impl UtilConvertStringReturnsRef {
    pub fn str(&self) -> Ref<String> {
        self.0.child("str")
    }
}

/// The action util.#ConvertString of vela/util.
pub const UTIL_CONVERT_STRING: Action<UtilConvertStringParams, UtilConvertStringReturns, UtilConvertStringReturnsRef> = Action::new("vela/util", "util.#ConvertString", UtilConvertStringReturnsRef);

/// UtilLogParams is what UtilLog takes.
#[derive(Default)]
pub struct UtilLogParams {
    /// The data to print in the controller logs
    pub data: Val<Value>,
    /// The log level of the data
    pub level: Val<i64>,
    /// The log source of this step. You can specify it from a url or resources. Note that if you set source in multiple util.#Log, only the latest one will work
    pub source: Val<Value>,
}

impl IntoValue for UtilLogParams {
    fn into_value(self) -> Value {
        fields(vec![("data", self.data.into_value()), ("level", self.level.into_value()), ("source", self.source.into_value())])
    }
}

impl From<UtilLogParams> for Val<UtilLogParams> {
    fn from(x: UtilLogParams) -> Self {
        as_val(x)
    }
}

/// UtilLogParamsRef reads a UtilLogParams through its fields.
pub struct UtilLogParamsRef(pub Ref<UtilLogParams>);

impl From<Ref<UtilLogParams>> for UtilLogParamsRef {
    fn from(r: Ref<UtilLogParams>) -> Self {
        UtilLogParamsRef(r)
    }
}

impl UtilLogParamsRef {
    pub fn data(&self) -> Ref<Value> {
        self.0.child("data")
    }
    pub fn level(&self) -> Ref<i64> {
        self.0.child("level")
    }
    pub fn source(&self) -> Ref<Value> {
        self.0.child("source")
    }
}

/// UtilLogReturns is what UtilLog returns.
#[derive(Default)]
pub struct UtilLogReturns {
}

impl IntoValue for UtilLogReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<UtilLogReturns> for Val<UtilLogReturns> {
    fn from(x: UtilLogReturns) -> Self {
        as_val(x)
    }
}

/// UtilLogReturnsRef reads a UtilLogReturns through its fields.
pub struct UtilLogReturnsRef(pub Ref<UtilLogReturns>);

impl From<Ref<UtilLogReturns>> for UtilLogReturnsRef {
    fn from(r: Ref<UtilLogReturns>) -> Self {
        UtilLogReturnsRef(r)
    }
}

/// The action util.#Log of vela/util.
pub const UTIL_LOG: Action<UtilLogParams, UtilLogReturns, UtilLogReturnsRef> = Action::new("vela/util", "util.#Log", UtilLogReturnsRef);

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

/// The definition builtin.#Steps of vela/builtin.
pub const BUILTIN_STEPS: PackageSchema = PackageSchema::new("vela/builtin", "builtin.#Steps");

/// The definition cluster.#Cluster of vela/cluster.
pub const CLUSTER_CLUSTER: PackageSchema = PackageSchema::new("vela/cluster", "cluster.#Cluster");

/// The definition composition.#SecretData of vela/composition.
pub const COMPOSITION_SECRET_DATA: PackageSchema = PackageSchema::new("vela/composition", "composition.#SecretData");

/// The definition composition.#Resource of vela/composition.
pub const COMPOSITION_RESOURCE: PackageSchema = PackageSchema::new("vela/composition", "composition.#Resource");

/// The definition composition.#Observe of vela/composition.
pub const COMPOSITION_OBSERVE: PackageSchema = PackageSchema::new("vela/composition", "composition.#Observe");

/// The definition composition.#Remove of vela/composition.
pub const COMPOSITION_REMOVE: PackageSchema = PackageSchema::new("vela/composition", "composition.#Remove");

/// The definition config.#Summary of vela/config.
pub const CONFIG_SUMMARY: PackageSchema = PackageSchema::new("vela/config", "config.#Summary");

/// The definition config.#TemplateSummary of vela/config.
pub const CONFIG_TEMPLATE_SUMMARY: PackageSchema = PackageSchema::new("vela/config", "config.#TemplateSummary");

/// The definition config.#ObjectRef of vela/config.
pub const CONFIG_OBJECT_REF: PackageSchema = PackageSchema::new("vela/config", "config.#ObjectRef");

/// The definition definition.#Parameter of vela/definition.
pub const DEFINITION_PARAMETER: PackageSchema = PackageSchema::new("vela/definition", "definition.#Parameter");

/// The definition definition.#HTTPGet of vela/definition.
pub const DEFINITION_HTTP_GET: PackageSchema = PackageSchema::new("vela/definition", "definition.#HTTPGet");

/// The definition definition.#WholeParameter of vela/definition.
pub const DEFINITION_WHOLE_PARAMETER: PackageSchema = PackageSchema::new("vela/definition", "definition.#WholeParameter");

/// The definition definition.#Params of vela/definition.
pub const DEFINITION_PARAMS: PackageSchema = PackageSchema::new("vela/definition", "definition.#Params");

/// The definition definition.#Resource of vela/definition.
pub const DEFINITION_RESOURCE: PackageSchema = PackageSchema::new("vela/definition", "definition.#Resource");

/// The definition definition.#Output of vela/definition.
pub const DEFINITION_OUTPUT: PackageSchema = PackageSchema::new("vela/definition", "definition.#Output");

/// The definition definition.#Outputs of vela/definition.
pub const DEFINITION_OUTPUTS: PackageSchema = PackageSchema::new("vela/definition", "definition.#Outputs");

/// The definition definition.#Workload of vela/definition.
pub const DEFINITION_WORKLOAD: PackageSchema = PackageSchema::new("vela/definition", "definition.#Workload");

/// The definition definition.#Requirements of vela/definition.
pub const DEFINITION_REQUIREMENTS: PackageSchema = PackageSchema::new("vela/definition", "definition.#Requirements");

/// The definition definition.#Status of vela/definition.
pub const DEFINITION_STATUS: PackageSchema = PackageSchema::new("vela/definition", "definition.#Status");

/// The definition definition.#Program of vela/definition.
pub const DEFINITION_PROGRAM: PackageSchema = PackageSchema::new("vela/definition", "definition.#Program");

/// The definition definition.#Context of vela/definition.
pub const DEFINITION_CONTEXT: PackageSchema = PackageSchema::new("vela/definition", "definition.#Context");

/// The definition definition.#Base of vela/definition.
pub const DEFINITION_BASE: PackageSchema = PackageSchema::new("vela/definition", "definition.#Base");

/// The definition definition.#Common of vela/definition.
pub const DEFINITION_COMMON: PackageSchema = PackageSchema::new("vela/definition", "definition.#Common");

/// The definition definition.#Component of vela/definition.
pub const DEFINITION_COMPONENT: PackageSchema = PackageSchema::new("vela/definition", "definition.#Component");

/// The definition definition.#Trait of vela/definition.
pub const DEFINITION_TRAIT: PackageSchema = PackageSchema::new("vela/definition", "definition.#Trait");

/// The definition definition.#Policy of vela/definition.
pub const DEFINITION_POLICY: PackageSchema = PackageSchema::new("vela/definition", "definition.#Policy");

/// The definition definition.#WorkflowStep of vela/definition.
pub const DEFINITION_WORKFLOW_STEP: PackageSchema = PackageSchema::new("vela/definition", "definition.#WorkflowStep");

/// The definition definition.#Storage of vela/definition.
pub const DEFINITION_STORAGE: PackageSchema = PackageSchema::new("vela/definition", "definition.#Storage");

/// The definition definition.#Trigger of vela/definition.
pub const DEFINITION_TRIGGER: PackageSchema = PackageSchema::new("vela/definition", "definition.#Trigger");

/// The definition definition.#TriggerAction of vela/definition.
pub const DEFINITION_TRIGGER_ACTION: PackageSchema = PackageSchema::new("vela/definition", "definition.#TriggerAction");

/// The definition definition.#Source of vela/definition.
pub const DEFINITION_SOURCE: PackageSchema = PackageSchema::new("vela/definition", "definition.#Source");

/// The definition fleet.#Cluster of vela/fleet.
pub const FLEET_CLUSTER: PackageSchema = PackageSchema::new("vela/fleet", "fleet.#Cluster");

/// The definition fleet.#RolloutClusters of vela/fleet.
pub const FLEET_ROLLOUT_CLUSTERS: PackageSchema = PackageSchema::new("vela/fleet", "fleet.#RolloutClusters");

/// The definition fleet.#Rollout of vela/fleet.
pub const FLEET_ROLLOUT: PackageSchema = PackageSchema::new("vela/fleet", "fleet.#Rollout");

/// The definition fleet.#Pool of vela/fleet.
pub const FLEET_POOL: PackageSchema = PackageSchema::new("vela/fleet", "fleet.#Pool");

/// The definition http.#HTTPGet of vela/http.
pub const HTTP_HTTP_GET: PackageSchema = PackageSchema::new("vela/http", "http.#HTTPGet");

/// The definition http.#HTTPPost of vela/http.
pub const HTTP_HTTP_POST: PackageSchema = PackageSchema::new("vela/http", "http.#HTTPPost");

/// The definition http.#HTTPPut of vela/http.
pub const HTTP_HTTP_PUT: PackageSchema = PackageSchema::new("vela/http", "http.#HTTPPut");

/// The definition http.#HTTPDelete of vela/http.
pub const HTTP_HTTP_DELETE: PackageSchema = PackageSchema::new("vela/http", "http.#HTTPDelete");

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

/// The definition oam.#ApplyApplicationInParallel of vela/oam.
pub const OAM_APPLY_APPLICATION_IN_PARALLEL: PackageSchema = PackageSchema::new("vela/oam", "oam.#ApplyApplicationInParallel");

/// The definition op.#Placement of vela/op.
pub const OP_PLACEMENT: PackageSchema = PackageSchema::new("vela/op", "op.#Placement");

/// The definition op.#PlacementDecision of vela/op.
pub const OP_PLACEMENT_DECISION: PackageSchema = PackageSchema::new("vela/op", "op.#PlacementDecision");

/// The definition op.#Component of vela/op.
pub const OP_COMPONENT: PackageSchema = PackageSchema::new("vela/op", "op.#Component");

/// The definition op.#LoadEnvBindingEnv of vela/op.
pub const OP_LOAD_ENV_BINDING_ENV: PackageSchema = PackageSchema::new("vela/op", "op.#LoadEnvBindingEnv");

/// The definition op.#PrepareEnvBinding of vela/op.
pub const OP_PREPARE_ENV_BINDING: PackageSchema = PackageSchema::new("vela/op", "op.#PrepareEnvBinding");

/// The definition op.#ApplyComponentsToEnv of vela/op.
pub const OP_APPLY_COMPONENTS_TO_ENV: PackageSchema = PackageSchema::new("vela/op", "op.#ApplyComponentsToEnv");

/// The definition op.#ApplyEnvBindApp of vela/op.
pub const OP_APPLY_ENV_BIND_APP: PackageSchema = PackageSchema::new("vela/op", "op.#ApplyEnvBindApp");

/// The definition op.#Load of vela/op.
pub const OP_LOAD: PackageSchema = PackageSchema::new("vela/op", "op.#Load");

/// The definition op.#LoadInOrder of vela/op.
pub const OP_LOAD_IN_ORDER: PackageSchema = PackageSchema::new("vela/op", "op.#LoadInOrder");

/// The definition op.#ApplyApplication of vela/op.
pub const OP_APPLY_APPLICATION: PackageSchema = PackageSchema::new("vela/op", "op.#ApplyApplication");

/// The definition op.#ApplyApplicationInParallel of vela/op.
pub const OP_APPLY_APPLICATION_IN_PARALLEL: PackageSchema = PackageSchema::new("vela/op", "op.#ApplyApplicationInParallel");

/// The definition op.#ApplyComponentRemaining of vela/op.
pub const OP_APPLY_COMPONENT_REMAINING: PackageSchema = PackageSchema::new("vela/op", "op.#ApplyComponentRemaining");

/// The definition op.#ApplyRemaining of vela/op.
pub const OP_APPLY_REMAINING: PackageSchema = PackageSchema::new("vela/op", "op.#ApplyRemaining");

/// The definition op.#PrepareTerraformEnvBinding of vela/op.
pub const OP_PREPARE_TERRAFORM_ENV_BINDING: PackageSchema = PackageSchema::new("vela/op", "op.#PrepareTerraformEnvBinding");

/// The definition op.#loadSecretInfo of vela/op.
pub const OPLOAD_SECRET_INFO: PackageSchema = PackageSchema::new("vela/op", "op.#loadSecretInfo");

/// The definition op.#bindTerraformComponentToCluster of vela/op.
pub const OPBIND_TERRAFORM_COMPONENT_TO_CLUSTER: PackageSchema = PackageSchema::new("vela/op", "op.#bindTerraformComponentToCluster");

/// The definition op.#DeployCloudResource of vela/op.
pub const OP_DEPLOY_CLOUD_RESOURCE: PackageSchema = PackageSchema::new("vela/op", "op.#DeployCloudResource");

/// The definition op.#ShareCloudResource of vela/op.
pub const OP_SHARE_CLOUD_RESOURCE: PackageSchema = PackageSchema::new("vela/op", "op.#ShareCloudResource");

/// The definition op.#HTTPGet of vela/op.
pub const OP_HTTP_GET: PackageSchema = PackageSchema::new("vela/op", "op.#HTTPGet");

/// The definition op.#HTTPPost of vela/op.
pub const OP_HTTP_POST: PackageSchema = PackageSchema::new("vela/op", "op.#HTTPPost");

/// The definition op.#HTTPPut of vela/op.
pub const OP_HTTP_PUT: PackageSchema = PackageSchema::new("vela/op", "op.#HTTPPut");

/// The definition op.#HTTPDelete of vela/op.
pub const OP_HTTP_DELETE: PackageSchema = PackageSchema::new("vela/op", "op.#HTTPDelete");

/// The definition op.#Steps of vela/op.
pub const OP_STEPS: PackageSchema = PackageSchema::new("vela/op", "op.#Steps");

/// The definition platform.#InstalledDefinition of vela/platform.
pub const PLATFORM_INSTALLED_DEFINITION: PackageSchema = PackageSchema::new("vela/platform", "platform.#InstalledDefinition");

/// The definition platform.#EnabledAddon of vela/platform.
pub const PLATFORM_ENABLED_ADDON: PackageSchema = PackageSchema::new("vela/platform", "platform.#EnabledAddon");

/// The definition velaconfig.#ObjectRef of vela/velaconfig.
pub const VELACONFIG_OBJECT_REF: PackageSchema = PackageSchema::new("vela/velaconfig", "velaconfig.#ObjectRef");
