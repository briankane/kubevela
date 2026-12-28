//! Code generated from the vela/definition schema and the context registry; DO NOT EDIT.
#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]

use crate::{IntoValue, IntOrString, Ref, Val, Value, Action, PackageSchema, as_val, fields};
use crate::TypeOf;

/// ActionTemplateContext is generated.
#[derive(Default)]
pub struct ActionTemplateContext {
    /// The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind
    pub source_type: Val<String>,
    /// What happened: the watch's type and cluster, a poll's changed key, or the cron's firing
    pub event: Val<Value>,
    /// The object or value the event is about
    pub data: Val<Value>,
    /// When the event happened, RFC 3339
    pub timestamp: Val<String>,
    /// For a watch, the fields that changed since the object was last seen
    pub changed: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// For a watch, the object as it was before
    pub old: Val<Value>,
    /// For a poll, the value it read the time before
    pub previous: Val<Value>,
    /// The Application the action acts on
    pub app_name: Val<String>,
    /// The Application's namespace
    pub namespace: Val<String>,
}

impl IntoValue for ActionTemplateContext {
    fn into_value(self) -> Value {
        fields(vec![("sourceType", self.source_type.into_value()), ("event", self.event.into_value()), ("data", self.data.into_value()), ("timestamp", self.timestamp.into_value()), ("changed", self.changed.into_value()), ("old", self.old.into_value()), ("previous", self.previous.into_value()), ("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<ActionTemplateContext> for Val<ActionTemplateContext> {
    fn from(x: ActionTemplateContext) -> Self {
        as_val(x)
    }
}

/// ActionTemplateContextRef reads a ActionTemplateContext through its fields.
pub struct ActionTemplateContextRef(pub Ref<ActionTemplateContext>);

impl From<Ref<ActionTemplateContext>> for ActionTemplateContextRef {
    fn from(r: Ref<ActionTemplateContext>) -> Self {
        ActionTemplateContextRef(r)
    }
}

impl ActionTemplateContextRef {
    pub fn source_type(&self) -> Ref<String> {
        self.0.child("sourceType")
    }
    pub fn event(&self) -> Ref<Value> {
        self.0.child("event")
    }
    pub fn data(&self) -> Ref<Value> {
        self.0.child("data")
    }
    pub fn timestamp(&self) -> Ref<String> {
        self.0.child("timestamp")
    }
    pub fn changed(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("changed")
    }
    pub fn old(&self) -> Ref<Value> {
        self.0.child("old")
    }
    pub fn previous(&self) -> Ref<Value> {
        self.0.child("previous")
    }
    pub fn app_name(&self) -> Ref<String> {
        self.0.child("appName")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// AppIdentity is generated.
#[derive(Default)]
pub struct AppIdentity {
    /// The Application's name
    pub app_name: Val<String>,
    /// The namespace being rendered for: the Application's, or the one a topology policy places the component in
    pub namespace: Val<String>,
    /// The Application's own namespace, wherever the component is placed
    pub app_namespace: Val<String>,
    /// Name of the current ApplicationRevision; empty before the first exists
    pub app_revision: Val<String>,
    /// Revision ordinal; 0 before the first revision exists
    pub app_revision_num: Val<i64>,
    /// Labels on the Application, read by key
    pub app_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// Annotations on the Application, read by key
    pub app_annotations: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for AppIdentity {
    fn into_value(self) -> Value {
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value())])
    }
}

impl From<AppIdentity> for Val<AppIdentity> {
    fn from(x: AppIdentity) -> Self {
        as_val(x)
    }
}

/// AppIdentityRef reads a AppIdentity through its fields.
pub struct AppIdentityRef(pub Ref<AppIdentity>);

impl From<Ref<AppIdentity>> for AppIdentityRef {
    fn from(r: Ref<AppIdentity>) -> Self {
        AppIdentityRef(r)
    }
}

impl AppIdentityRef {
    pub fn app_name(&self) -> Ref<String> {
        self.0.child("appName")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn app_namespace(&self) -> Ref<String> {
        self.0.child("appNamespace")
    }
    pub fn app_revision(&self) -> Ref<String> {
        self.0.child("appRevision")
    }
    pub fn app_revision_num(&self) -> Ref<i64> {
        self.0.child("appRevisionNum")
    }
    pub fn app_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appLabels")
    }
    pub fn app_annotations(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appAnnotations")
    }
}

/// ClusterIdentity is generated.
#[derive(Default)]
pub struct ClusterIdentity {
    /// The cluster being rendered for
    pub cluster: Val<String>,
}

impl IntoValue for ClusterIdentity {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value())])
    }
}

impl From<ClusterIdentity> for Val<ClusterIdentity> {
    fn from(x: ClusterIdentity) -> Self {
        as_val(x)
    }
}

/// ClusterIdentityRef reads a ClusterIdentity through its fields.
pub struct ClusterIdentityRef(pub Ref<ClusterIdentity>);

impl From<Ref<ClusterIdentity>> for ClusterIdentityRef {
    fn from(r: Ref<ClusterIdentity>) -> Self {
        ClusterIdentityRef(r)
    }
}

impl ClusterIdentityRef {
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
}

/// ComponentContextTenant is generated.
#[derive(Default)]
pub struct ComponentContextTenant {
    pub name: Val<String>,
    /// The Tenants above it, outermost first, and itself
    pub path: Val<Vec<Val<String>>>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for ComponentContextTenant {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("path", self.path.into_value()), ("attributes", self.attributes.into_value())])
    }
}

impl From<ComponentContextTenant> for Val<ComponentContextTenant> {
    fn from(x: ComponentContextTenant) -> Self {
        as_val(x)
    }
}

/// ComponentContextTenantRef reads a ComponentContextTenant through its fields.
pub struct ComponentContextTenantRef(pub Ref<ComponentContextTenant>);

impl From<Ref<ComponentContextTenant>> for ComponentContextTenantRef {
    fn from(r: Ref<ComponentContextTenant>) -> Self {
        ComponentContextTenantRef(r)
    }
}

impl ComponentContextTenantRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn path(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("path")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
}

/// ComponentContextProjectEnvironments is generated.
#[derive(Default)]
pub struct ComponentContextProjectEnvironments {
    pub namespace: Val<String>,
    pub clusters: Val<Vec<Val<String>>>,
}

impl IntoValue for ComponentContextProjectEnvironments {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("clusters", self.clusters.into_value())])
    }
}

impl From<ComponentContextProjectEnvironments> for Val<ComponentContextProjectEnvironments> {
    fn from(x: ComponentContextProjectEnvironments) -> Self {
        as_val(x)
    }
}

/// ComponentContextProjectEnvironmentsRef reads a ComponentContextProjectEnvironments through its fields.
pub struct ComponentContextProjectEnvironmentsRef(pub Ref<ComponentContextProjectEnvironments>);

impl From<Ref<ComponentContextProjectEnvironments>> for ComponentContextProjectEnvironmentsRef {
    fn from(r: Ref<ComponentContextProjectEnvironments>) -> Self {
        ComponentContextProjectEnvironmentsRef(r)
    }
}

impl ComponentContextProjectEnvironmentsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
}

/// ComponentContextProject is generated.
#[derive(Default)]
pub struct ComponentContextProject {
    pub name: Val<String>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub environments: Val<std::collections::BTreeMap<String, Val<ComponentContextProjectEnvironments>>>,
}

impl IntoValue for ComponentContextProject {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("attributes", self.attributes.into_value()), ("environments", self.environments.into_value())])
    }
}

impl From<ComponentContextProject> for Val<ComponentContextProject> {
    fn from(x: ComponentContextProject) -> Self {
        as_val(x)
    }
}

/// ComponentContextProjectRef reads a ComponentContextProject through its fields.
pub struct ComponentContextProjectRef(pub Ref<ComponentContextProject>);

impl From<Ref<ComponentContextProject>> for ComponentContextProjectRef {
    fn from(r: Ref<ComponentContextProject>) -> Self {
        ComponentContextProjectRef(r)
    }
}

impl ComponentContextProjectRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
    pub fn environments(&self) -> Ref<std::collections::BTreeMap<String, Val<ComponentContextProjectEnvironments>>> {
        self.0.child("environments")
    }
}

/// ComponentContextClusterVersion is generated.
#[derive(Default)]
pub struct ComponentContextClusterVersion {
    pub major: Val<String>,
    pub minor: Val<i64>,
    pub git_version: Val<String>,
    pub platform: Val<String>,
}

impl IntoValue for ComponentContextClusterVersion {
    fn into_value(self) -> Value {
        fields(vec![("major", self.major.into_value()), ("minor", self.minor.into_value()), ("gitVersion", self.git_version.into_value()), ("platform", self.platform.into_value())])
    }
}

impl From<ComponentContextClusterVersion> for Val<ComponentContextClusterVersion> {
    fn from(x: ComponentContextClusterVersion) -> Self {
        as_val(x)
    }
}

/// ComponentContextClusterVersionRef reads a ComponentContextClusterVersion through its fields.
pub struct ComponentContextClusterVersionRef(pub Ref<ComponentContextClusterVersion>);

impl From<Ref<ComponentContextClusterVersion>> for ComponentContextClusterVersionRef {
    fn from(r: Ref<ComponentContextClusterVersion>) -> Self {
        ComponentContextClusterVersionRef(r)
    }
}

impl ComponentContextClusterVersionRef {
    pub fn major(&self) -> Ref<String> {
        self.0.child("major")
    }
    pub fn minor(&self) -> Ref<i64> {
        self.0.child("minor")
    }
    pub fn git_version(&self) -> Ref<String> {
        self.0.child("gitVersion")
    }
    pub fn platform(&self) -> Ref<String> {
        self.0.child("platform")
    }
}

/// ComponentContext is generated.
#[derive(Default)]
pub struct ComponentContext {
    /// The Application's name
    pub app_name: Val<String>,
    /// The namespace being rendered for: the Application's, or the one a topology policy places the component in
    pub namespace: Val<String>,
    /// The Application's own namespace, wherever the component is placed
    pub app_namespace: Val<String>,
    /// Name of the current ApplicationRevision; empty before the first exists
    pub app_revision: Val<String>,
    /// Revision ordinal; 0 before the first revision exists
    pub app_revision_num: Val<i64>,
    /// Labels on the Application, read by key
    pub app_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// Annotations on the Application, read by key
    pub app_annotations: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The Tenant the Application's project belongs to
    pub tenant: Val<ComponentContextTenant>,
    /// The project the Application is in
    pub project: Val<ComponentContextProject>,
    /// Version of the target cluster. A struct, so never a cache-key segment
    pub cluster_version: Val<ComponentContextClusterVersion>,
    /// The publish version, when set
    pub publish_version: Val<String>,
    /// The workflow being executed, when set
    pub workflow_name: Val<String>,
    /// The cluster being rendered for
    pub cluster: Val<String>,
    /// The component being rendered
    pub component_name: Val<String>,
    /// The component's definition type
    pub component_type: Val<String>,
    /// Name of the component revision
    pub revision: Val<String>,
    /// Replica key, set by the replication policy
    pub replica_key: Val<String>,
    /// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
    pub custom: Val<Value>,
    /// The component being rendered
    pub name: Val<String>,
}

impl IntoValue for ComponentContext {
    fn into_value(self) -> Value {
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value()), ("tenant", self.tenant.into_value()), ("project", self.project.into_value()), ("clusterVersion", self.cluster_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("workflowName", self.workflow_name.into_value()), ("cluster", self.cluster.into_value()), ("componentName", self.component_name.into_value()), ("componentType", self.component_type.into_value()), ("revision", self.revision.into_value()), ("replicaKey", self.replica_key.into_value()), ("custom", self.custom.into_value()), ("name", self.name.into_value())])
    }
}

impl From<ComponentContext> for Val<ComponentContext> {
    fn from(x: ComponentContext) -> Self {
        as_val(x)
    }
}

/// ComponentContextRef reads a ComponentContext through its fields.
pub struct ComponentContextRef(pub Ref<ComponentContext>);

impl From<Ref<ComponentContext>> for ComponentContextRef {
    fn from(r: Ref<ComponentContext>) -> Self {
        ComponentContextRef(r)
    }
}

impl ComponentContextRef {
    pub fn app_name(&self) -> Ref<String> {
        self.0.child("appName")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn app_namespace(&self) -> Ref<String> {
        self.0.child("appNamespace")
    }
    pub fn app_revision(&self) -> Ref<String> {
        self.0.child("appRevision")
    }
    pub fn app_revision_num(&self) -> Ref<i64> {
        self.0.child("appRevisionNum")
    }
    pub fn app_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appLabels")
    }
    pub fn app_annotations(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appAnnotations")
    }
    pub fn tenant(&self) -> ComponentContextTenantRef {
        ComponentContextTenantRef(self.0.child("tenant"))
    }
    pub fn project(&self) -> ComponentContextProjectRef {
        ComponentContextProjectRef(self.0.child("project"))
    }
    pub fn cluster_version(&self) -> ComponentContextClusterVersionRef {
        ComponentContextClusterVersionRef(self.0.child("clusterVersion"))
    }
    pub fn publish_version(&self) -> Ref<String> {
        self.0.child("publishVersion")
    }
    pub fn workflow_name(&self) -> Ref<String> {
        self.0.child("workflowName")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn component_name(&self) -> Ref<String> {
        self.0.child("componentName")
    }
    pub fn component_type(&self) -> Ref<String> {
        self.0.child("componentType")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn replica_key(&self) -> Ref<String> {
        self.0.child("replicaKey")
    }
    pub fn custom(&self) -> Ref<Value> {
        self.0.child("custom")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// ComponentIdentity is generated.
#[derive(Default)]
pub struct ComponentIdentity {
    /// The component being rendered
    pub component_name: Val<String>,
    /// The component's definition type
    pub component_type: Val<String>,
    /// Name of the component revision
    pub revision: Val<String>,
    /// Replica key, set by the replication policy
    pub replica_key: Val<String>,
}

impl IntoValue for ComponentIdentity {
    fn into_value(self) -> Value {
        fields(vec![("componentName", self.component_name.into_value()), ("componentType", self.component_type.into_value()), ("revision", self.revision.into_value()), ("replicaKey", self.replica_key.into_value())])
    }
}

impl From<ComponentIdentity> for Val<ComponentIdentity> {
    fn from(x: ComponentIdentity) -> Self {
        as_val(x)
    }
}

/// ComponentIdentityRef reads a ComponentIdentity through its fields.
pub struct ComponentIdentityRef(pub Ref<ComponentIdentity>);

impl From<Ref<ComponentIdentity>> for ComponentIdentityRef {
    fn from(r: Ref<ComponentIdentity>) -> Self {
        ComponentIdentityRef(r)
    }
}

impl ComponentIdentityRef {
    pub fn component_name(&self) -> Ref<String> {
        self.0.child("componentName")
    }
    pub fn component_type(&self) -> Ref<String> {
        self.0.child("componentType")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn replica_key(&self) -> Ref<String> {
        self.0.child("replicaKey")
    }
}

/// DeliveryIdentityClusterVersion is generated.
#[derive(Default)]
pub struct DeliveryIdentityClusterVersion {
    pub major: Val<String>,
    pub minor: Val<i64>,
    pub git_version: Val<String>,
    pub platform: Val<String>,
}

impl IntoValue for DeliveryIdentityClusterVersion {
    fn into_value(self) -> Value {
        fields(vec![("major", self.major.into_value()), ("minor", self.minor.into_value()), ("gitVersion", self.git_version.into_value()), ("platform", self.platform.into_value())])
    }
}

impl From<DeliveryIdentityClusterVersion> for Val<DeliveryIdentityClusterVersion> {
    fn from(x: DeliveryIdentityClusterVersion) -> Self {
        as_val(x)
    }
}

/// DeliveryIdentityClusterVersionRef reads a DeliveryIdentityClusterVersion through its fields.
pub struct DeliveryIdentityClusterVersionRef(pub Ref<DeliveryIdentityClusterVersion>);

impl From<Ref<DeliveryIdentityClusterVersion>> for DeliveryIdentityClusterVersionRef {
    fn from(r: Ref<DeliveryIdentityClusterVersion>) -> Self {
        DeliveryIdentityClusterVersionRef(r)
    }
}

impl DeliveryIdentityClusterVersionRef {
    pub fn major(&self) -> Ref<String> {
        self.0.child("major")
    }
    pub fn minor(&self) -> Ref<i64> {
        self.0.child("minor")
    }
    pub fn git_version(&self) -> Ref<String> {
        self.0.child("gitVersion")
    }
    pub fn platform(&self) -> Ref<String> {
        self.0.child("platform")
    }
}

/// DeliveryIdentity is generated.
#[derive(Default)]
pub struct DeliveryIdentity {
    /// Version of the target cluster. A struct, so never a cache-key segment
    pub cluster_version: Val<DeliveryIdentityClusterVersion>,
    /// The publish version, when set
    pub publish_version: Val<String>,
    /// The workflow being executed, when set
    pub workflow_name: Val<String>,
}

impl IntoValue for DeliveryIdentity {
    fn into_value(self) -> Value {
        fields(vec![("clusterVersion", self.cluster_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("workflowName", self.workflow_name.into_value())])
    }
}

impl From<DeliveryIdentity> for Val<DeliveryIdentity> {
    fn from(x: DeliveryIdentity) -> Self {
        as_val(x)
    }
}

/// DeliveryIdentityRef reads a DeliveryIdentity through its fields.
pub struct DeliveryIdentityRef(pub Ref<DeliveryIdentity>);

impl From<Ref<DeliveryIdentity>> for DeliveryIdentityRef {
    fn from(r: Ref<DeliveryIdentity>) -> Self {
        DeliveryIdentityRef(r)
    }
}

impl DeliveryIdentityRef {
    pub fn cluster_version(&self) -> DeliveryIdentityClusterVersionRef {
        DeliveryIdentityClusterVersionRef(self.0.child("clusterVersion"))
    }
    pub fn publish_version(&self) -> Ref<String> {
        self.0.child("publishVersion")
    }
    pub fn workflow_name(&self) -> Ref<String> {
        self.0.child("workflowName")
    }
}

/// Event is generated.
#[derive(Default)]
pub struct Event {
    /// The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind
    pub source_type: Val<String>,
    /// What happened: the watch's type and cluster, a poll's changed key, or the cron's firing
    pub event: Val<Value>,
    /// The object or value the event is about
    pub data: Val<Value>,
    /// When the event happened, RFC 3339
    pub timestamp: Val<String>,
    /// For a watch, the fields that changed since the object was last seen
    pub changed: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// For a watch, the object as it was before
    pub old: Val<Value>,
    /// For a poll, the value it read the time before
    pub previous: Val<Value>,
}

impl IntoValue for Event {
    fn into_value(self) -> Value {
        fields(vec![("sourceType", self.source_type.into_value()), ("event", self.event.into_value()), ("data", self.data.into_value()), ("timestamp", self.timestamp.into_value()), ("changed", self.changed.into_value()), ("old", self.old.into_value()), ("previous", self.previous.into_value())])
    }
}

impl From<Event> for Val<Event> {
    fn from(x: Event) -> Self {
        as_val(x)
    }
}

/// EventRef reads a Event through its fields.
pub struct EventRef(pub Ref<Event>);

impl From<Ref<Event>> for EventRef {
    fn from(r: Ref<Event>) -> Self {
        EventRef(r)
    }
}

impl EventRef {
    pub fn source_type(&self) -> Ref<String> {
        self.0.child("sourceType")
    }
    pub fn event(&self) -> Ref<Value> {
        self.0.child("event")
    }
    pub fn data(&self) -> Ref<Value> {
        self.0.child("data")
    }
    pub fn timestamp(&self) -> Ref<String> {
        self.0.child("timestamp")
    }
    pub fn changed(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("changed")
    }
    pub fn old(&self) -> Ref<Value> {
        self.0.child("old")
    }
    pub fn previous(&self) -> Ref<Value> {
        self.0.child("previous")
    }
}

/// HTTPGet is generated.
#[derive(Default)]
pub struct HTTPGet {
    /// Path to request
    pub path: Val<String>,
    /// Port to request on
    pub port: Val<i64>,
    /// Host to connect to; the pod IP when unset
    pub host: Val<String>,
    /// Scheme to connect with
    pub scheme: Val<String>,
}

impl IntoValue for HTTPGet {
    fn into_value(self) -> Value {
        fields(vec![("path", self.path.into_value()), ("port", self.port.into_value()), ("host", self.host.into_value()), ("scheme", self.scheme.into_value())])
    }
}

impl From<HTTPGet> for Val<HTTPGet> {
    fn from(x: HTTPGet) -> Self {
        as_val(x)
    }
}

/// HTTPGetRef reads a HTTPGet through its fields.
pub struct HTTPGetRef(pub Ref<HTTPGet>);

impl From<Ref<HTTPGet>> for HTTPGetRef {
    fn from(r: Ref<HTTPGet>) -> Self {
        HTTPGetRef(r)
    }
}

impl HTTPGetRef {
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn port(&self) -> Ref<i64> {
        self.0.child("port")
    }
    pub fn host(&self) -> Ref<String> {
        self.0.child("host")
    }
    pub fn scheme(&self) -> Ref<String> {
        self.0.child("scheme")
    }
}

/// OperationIdentity is generated.
#[derive(Default)]
pub struct OperationIdentity {
    /// The Operation's name
    pub operation_name: Val<String>,
    /// What the Operation acts on: Component, Application or None
    pub operation_scope: Val<String>,
    /// The Operation's parameters, with their defaults filled in. Typed at admission by the template's own schema
    pub operation_params: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// When the Operation started, in RFC 3339
    pub start_time: Val<String>,
    /// The namespace the Operation is in
    pub namespace: Val<String>,
}

impl IntoValue for OperationIdentity {
    fn into_value(self) -> Value {
        fields(vec![("operationName", self.operation_name.into_value()), ("operationScope", self.operation_scope.into_value()), ("operationParams", self.operation_params.into_value()), ("startTime", self.start_time.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<OperationIdentity> for Val<OperationIdentity> {
    fn from(x: OperationIdentity) -> Self {
        as_val(x)
    }
}

/// OperationIdentityRef reads a OperationIdentity through its fields.
pub struct OperationIdentityRef(pub Ref<OperationIdentity>);

impl From<Ref<OperationIdentity>> for OperationIdentityRef {
    fn from(r: Ref<OperationIdentity>) -> Self {
        OperationIdentityRef(r)
    }
}

impl OperationIdentityRef {
    pub fn operation_name(&self) -> Ref<String> {
        self.0.child("operationName")
    }
    pub fn operation_scope(&self) -> Ref<String> {
        self.0.child("operationScope")
    }
    pub fn operation_params(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("operationParams")
    }
    pub fn start_time(&self) -> Ref<String> {
        self.0.child("startTime")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// OperationTargetStatus is generated.
#[derive(Default)]
pub struct OperationTargetStatus {
    pub healthy: Val<bool>,
    pub message: Val<String>,
    pub details: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for OperationTargetStatus {
    fn into_value(self) -> Value {
        fields(vec![("healthy", self.healthy.into_value()), ("message", self.message.into_value()), ("details", self.details.into_value())])
    }
}

impl From<OperationTargetStatus> for Val<OperationTargetStatus> {
    fn from(x: OperationTargetStatus) -> Self {
        as_val(x)
    }
}

/// OperationTargetStatusRef reads a OperationTargetStatus through its fields.
pub struct OperationTargetStatusRef(pub Ref<OperationTargetStatus>);

impl From<Ref<OperationTargetStatus>> for OperationTargetStatusRef {
    fn from(r: Ref<OperationTargetStatus>) -> Self {
        OperationTargetStatusRef(r)
    }
}

impl OperationTargetStatusRef {
    pub fn healthy(&self) -> Ref<bool> {
        self.0.child("healthy")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
    pub fn details(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("details")
    }
}

/// OperationTarget is generated.
#[derive(Default)]
pub struct OperationTarget {
    /// The component acted on
    pub component_name: Val<String>,
    /// The component's definition type
    pub component_type: Val<String>,
    /// The component's properties
    pub component_params: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// The component's health in this cluster
    pub status: Val<OperationTargetStatus>,
    /// The component's main object as it is now
    pub output: Val<Value>,
    /// The component's other objects as they are now, by the name its template or trait gives them
    pub outputs: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// Replica key, set by the replication policy
    pub replica_key: Val<String>,
}

impl IntoValue for OperationTarget {
    fn into_value(self) -> Value {
        fields(vec![("componentName", self.component_name.into_value()), ("componentType", self.component_type.into_value()), ("componentParams", self.component_params.into_value()), ("status", self.status.into_value()), ("output", self.output.into_value()), ("outputs", self.outputs.into_value()), ("replicaKey", self.replica_key.into_value())])
    }
}

impl From<OperationTarget> for Val<OperationTarget> {
    fn from(x: OperationTarget) -> Self {
        as_val(x)
    }
}

/// OperationTargetRef reads a OperationTarget through its fields.
pub struct OperationTargetRef(pub Ref<OperationTarget>);

impl From<Ref<OperationTarget>> for OperationTargetRef {
    fn from(r: Ref<OperationTarget>) -> Self {
        OperationTargetRef(r)
    }
}

impl OperationTargetRef {
    pub fn component_name(&self) -> Ref<String> {
        self.0.child("componentName")
    }
    pub fn component_type(&self) -> Ref<String> {
        self.0.child("componentType")
    }
    pub fn component_params(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("componentParams")
    }
    pub fn status(&self) -> OperationTargetStatusRef {
        OperationTargetStatusRef(self.0.child("status"))
    }
    pub fn output(&self) -> Ref<Value> {
        self.0.child("output")
    }
    pub fn outputs(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("outputs")
    }
    pub fn replica_key(&self) -> Ref<String> {
        self.0.child("replicaKey")
    }
}

/// PolicyIdentity is generated.
#[derive(Default)]
pub struct PolicyIdentity {
    /// The policy's name, from its spec.policies[] entry
    pub policy_name: Val<String>,
    /// The policy's type
    pub policy_type: Val<String>,
}

impl IntoValue for PolicyIdentity {
    fn into_value(self) -> Value {
        fields(vec![("policyName", self.policy_name.into_value()), ("policyType", self.policy_type.into_value())])
    }
}

impl From<PolicyIdentity> for Val<PolicyIdentity> {
    fn from(x: PolicyIdentity) -> Self {
        as_val(x)
    }
}

/// PolicyIdentityRef reads a PolicyIdentity through its fields.
pub struct PolicyIdentityRef(pub Ref<PolicyIdentity>);

impl From<Ref<PolicyIdentity>> for PolicyIdentityRef {
    fn from(r: Ref<PolicyIdentity>) -> Self {
        PolicyIdentityRef(r)
    }
}

impl PolicyIdentityRef {
    pub fn policy_name(&self) -> Ref<String> {
        self.0.child("policyName")
    }
    pub fn policy_type(&self) -> Ref<String> {
        self.0.child("policyType")
    }
}

/// PolicyRevisionIdentity is generated.
#[derive(Default)]
pub struct PolicyRevisionIdentity {
    pub policy_revision_name: Val<String>,
    pub policy_revision_hash: Val<String>,
    pub policy_revision: Val<i64>,
}

impl IntoValue for PolicyRevisionIdentity {
    fn into_value(self) -> Value {
        fields(vec![("policyRevisionName", self.policy_revision_name.into_value()), ("policyRevisionHash", self.policy_revision_hash.into_value()), ("policyRevision", self.policy_revision.into_value())])
    }
}

impl From<PolicyRevisionIdentity> for Val<PolicyRevisionIdentity> {
    fn from(x: PolicyRevisionIdentity) -> Self {
        as_val(x)
    }
}

/// PolicyRevisionIdentityRef reads a PolicyRevisionIdentity through its fields.
pub struct PolicyRevisionIdentityRef(pub Ref<PolicyRevisionIdentity>);

impl From<Ref<PolicyRevisionIdentity>> for PolicyRevisionIdentityRef {
    fn from(r: Ref<PolicyRevisionIdentity>) -> Self {
        PolicyRevisionIdentityRef(r)
    }
}

impl PolicyRevisionIdentityRef {
    pub fn policy_revision_name(&self) -> Ref<String> {
        self.0.child("policyRevisionName")
    }
    pub fn policy_revision_hash(&self) -> Ref<String> {
        self.0.child("policyRevisionHash")
    }
    pub fn policy_revision(&self) -> Ref<i64> {
        self.0.child("policyRevision")
    }
}

/// PolicyTemplateContextTenant is generated.
#[derive(Default)]
pub struct PolicyTemplateContextTenant {
    pub name: Val<String>,
    /// The Tenants above it, outermost first, and itself
    pub path: Val<Vec<Val<String>>>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for PolicyTemplateContextTenant {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("path", self.path.into_value()), ("attributes", self.attributes.into_value())])
    }
}

impl From<PolicyTemplateContextTenant> for Val<PolicyTemplateContextTenant> {
    fn from(x: PolicyTemplateContextTenant) -> Self {
        as_val(x)
    }
}

/// PolicyTemplateContextTenantRef reads a PolicyTemplateContextTenant through its fields.
pub struct PolicyTemplateContextTenantRef(pub Ref<PolicyTemplateContextTenant>);

impl From<Ref<PolicyTemplateContextTenant>> for PolicyTemplateContextTenantRef {
    fn from(r: Ref<PolicyTemplateContextTenant>) -> Self {
        PolicyTemplateContextTenantRef(r)
    }
}

impl PolicyTemplateContextTenantRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn path(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("path")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
}

/// PolicyTemplateContextProjectEnvironments is generated.
#[derive(Default)]
pub struct PolicyTemplateContextProjectEnvironments {
    pub namespace: Val<String>,
    pub clusters: Val<Vec<Val<String>>>,
}

impl IntoValue for PolicyTemplateContextProjectEnvironments {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("clusters", self.clusters.into_value())])
    }
}

impl From<PolicyTemplateContextProjectEnvironments> for Val<PolicyTemplateContextProjectEnvironments> {
    fn from(x: PolicyTemplateContextProjectEnvironments) -> Self {
        as_val(x)
    }
}

/// PolicyTemplateContextProjectEnvironmentsRef reads a PolicyTemplateContextProjectEnvironments through its fields.
pub struct PolicyTemplateContextProjectEnvironmentsRef(pub Ref<PolicyTemplateContextProjectEnvironments>);

impl From<Ref<PolicyTemplateContextProjectEnvironments>> for PolicyTemplateContextProjectEnvironmentsRef {
    fn from(r: Ref<PolicyTemplateContextProjectEnvironments>) -> Self {
        PolicyTemplateContextProjectEnvironmentsRef(r)
    }
}

impl PolicyTemplateContextProjectEnvironmentsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
}

/// PolicyTemplateContextProject is generated.
#[derive(Default)]
pub struct PolicyTemplateContextProject {
    pub name: Val<String>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub environments: Val<std::collections::BTreeMap<String, Val<PolicyTemplateContextProjectEnvironments>>>,
}

impl IntoValue for PolicyTemplateContextProject {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("attributes", self.attributes.into_value()), ("environments", self.environments.into_value())])
    }
}

impl From<PolicyTemplateContextProject> for Val<PolicyTemplateContextProject> {
    fn from(x: PolicyTemplateContextProject) -> Self {
        as_val(x)
    }
}

/// PolicyTemplateContextProjectRef reads a PolicyTemplateContextProject through its fields.
pub struct PolicyTemplateContextProjectRef(pub Ref<PolicyTemplateContextProject>);

impl From<Ref<PolicyTemplateContextProject>> for PolicyTemplateContextProjectRef {
    fn from(r: Ref<PolicyTemplateContextProject>) -> Self {
        PolicyTemplateContextProjectRef(r)
    }
}

impl PolicyTemplateContextProjectRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
    pub fn environments(&self) -> Ref<std::collections::BTreeMap<String, Val<PolicyTemplateContextProjectEnvironments>>> {
        self.0.child("environments")
    }
}

/// PolicyTemplateContextClusterVersion is generated.
#[derive(Default)]
pub struct PolicyTemplateContextClusterVersion {
    pub major: Val<String>,
    pub minor: Val<i64>,
    pub git_version: Val<String>,
    pub platform: Val<String>,
}

impl IntoValue for PolicyTemplateContextClusterVersion {
    fn into_value(self) -> Value {
        fields(vec![("major", self.major.into_value()), ("minor", self.minor.into_value()), ("gitVersion", self.git_version.into_value()), ("platform", self.platform.into_value())])
    }
}

impl From<PolicyTemplateContextClusterVersion> for Val<PolicyTemplateContextClusterVersion> {
    fn from(x: PolicyTemplateContextClusterVersion) -> Self {
        as_val(x)
    }
}

/// PolicyTemplateContextClusterVersionRef reads a PolicyTemplateContextClusterVersion through its fields.
pub struct PolicyTemplateContextClusterVersionRef(pub Ref<PolicyTemplateContextClusterVersion>);

impl From<Ref<PolicyTemplateContextClusterVersion>> for PolicyTemplateContextClusterVersionRef {
    fn from(r: Ref<PolicyTemplateContextClusterVersion>) -> Self {
        PolicyTemplateContextClusterVersionRef(r)
    }
}

impl PolicyTemplateContextClusterVersionRef {
    pub fn major(&self) -> Ref<String> {
        self.0.child("major")
    }
    pub fn minor(&self) -> Ref<i64> {
        self.0.child("minor")
    }
    pub fn git_version(&self) -> Ref<String> {
        self.0.child("gitVersion")
    }
    pub fn platform(&self) -> Ref<String> {
        self.0.child("platform")
    }
}

/// PolicyTemplateContext is generated.
#[derive(Default)]
pub struct PolicyTemplateContext {
    /// The Application's name
    pub app_name: Val<String>,
    /// The namespace being rendered for: the Application's, or the one a topology policy places the component in
    pub namespace: Val<String>,
    /// The Application's own namespace, wherever the component is placed
    pub app_namespace: Val<String>,
    /// Name of the current ApplicationRevision; empty before the first exists
    pub app_revision: Val<String>,
    /// Revision ordinal; 0 before the first revision exists
    pub app_revision_num: Val<i64>,
    /// Labels on the Application, read by key
    pub app_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// Annotations on the Application, read by key
    pub app_annotations: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The Tenant the Application's project belongs to
    pub tenant: Val<PolicyTemplateContextTenant>,
    /// The project the Application is in
    pub project: Val<PolicyTemplateContextProject>,
    /// Version of the target cluster. A struct, so never a cache-key segment
    pub cluster_version: Val<PolicyTemplateContextClusterVersion>,
    /// The publish version, when set
    pub publish_version: Val<String>,
    /// The workflow being executed, when set
    pub workflow_name: Val<String>,
    /// The cluster being rendered for
    pub cluster: Val<String>,
    /// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
    pub custom: Val<Value>,
    /// The policy's name, from its spec.policies[] entry
    pub policy_name: Val<String>,
    /// The policy's type
    pub policy_type: Val<String>,
    pub policy_revision_name: Val<String>,
    pub policy_revision_hash: Val<String>,
    pub policy_revision: Val<i64>,
    /// The policy being rendered
    pub name: Val<String>,
    /// Each component's rendered resources, by component name: ready, workload, and traits by type and resource
    pub artifacts: Val<std::collections::BTreeMap<String, Val<std::collections::BTreeMap<String, Val<Value>>>>>,
    /// The Application's components, as its spec writes them; for an Application-scoped policy
    pub app_components: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
    /// The Application's workflow, as its spec writes it; for an Application-scoped policy
    pub app_workflow: Val<Value>,
    /// The Application's policies, as its spec writes them; for an Application-scoped policy
    pub app_policies: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
}

impl IntoValue for PolicyTemplateContext {
    fn into_value(self) -> Value {
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value()), ("tenant", self.tenant.into_value()), ("project", self.project.into_value()), ("clusterVersion", self.cluster_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("workflowName", self.workflow_name.into_value()), ("cluster", self.cluster.into_value()), ("custom", self.custom.into_value()), ("policyName", self.policy_name.into_value()), ("policyType", self.policy_type.into_value()), ("policyRevisionName", self.policy_revision_name.into_value()), ("policyRevisionHash", self.policy_revision_hash.into_value()), ("policyRevision", self.policy_revision.into_value()), ("name", self.name.into_value()), ("artifacts", self.artifacts.into_value()), ("appComponents", self.app_components.into_value()), ("appWorkflow", self.app_workflow.into_value()), ("appPolicies", self.app_policies.into_value())])
    }
}

impl From<PolicyTemplateContext> for Val<PolicyTemplateContext> {
    fn from(x: PolicyTemplateContext) -> Self {
        as_val(x)
    }
}

/// PolicyTemplateContextRef reads a PolicyTemplateContext through its fields.
pub struct PolicyTemplateContextRef(pub Ref<PolicyTemplateContext>);

impl From<Ref<PolicyTemplateContext>> for PolicyTemplateContextRef {
    fn from(r: Ref<PolicyTemplateContext>) -> Self {
        PolicyTemplateContextRef(r)
    }
}

impl PolicyTemplateContextRef {
    pub fn app_name(&self) -> Ref<String> {
        self.0.child("appName")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn app_namespace(&self) -> Ref<String> {
        self.0.child("appNamespace")
    }
    pub fn app_revision(&self) -> Ref<String> {
        self.0.child("appRevision")
    }
    pub fn app_revision_num(&self) -> Ref<i64> {
        self.0.child("appRevisionNum")
    }
    pub fn app_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appLabels")
    }
    pub fn app_annotations(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appAnnotations")
    }
    pub fn tenant(&self) -> PolicyTemplateContextTenantRef {
        PolicyTemplateContextTenantRef(self.0.child("tenant"))
    }
    pub fn project(&self) -> PolicyTemplateContextProjectRef {
        PolicyTemplateContextProjectRef(self.0.child("project"))
    }
    pub fn cluster_version(&self) -> PolicyTemplateContextClusterVersionRef {
        PolicyTemplateContextClusterVersionRef(self.0.child("clusterVersion"))
    }
    pub fn publish_version(&self) -> Ref<String> {
        self.0.child("publishVersion")
    }
    pub fn workflow_name(&self) -> Ref<String> {
        self.0.child("workflowName")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn custom(&self) -> Ref<Value> {
        self.0.child("custom")
    }
    pub fn policy_name(&self) -> Ref<String> {
        self.0.child("policyName")
    }
    pub fn policy_type(&self) -> Ref<String> {
        self.0.child("policyType")
    }
    pub fn policy_revision_name(&self) -> Ref<String> {
        self.0.child("policyRevisionName")
    }
    pub fn policy_revision_hash(&self) -> Ref<String> {
        self.0.child("policyRevisionHash")
    }
    pub fn policy_revision(&self) -> Ref<i64> {
        self.0.child("policyRevision")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn artifacts(&self) -> Ref<std::collections::BTreeMap<String, Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("artifacts")
    }
    pub fn app_components(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("appComponents")
    }
    pub fn app_workflow(&self) -> Ref<Value> {
        self.0.child("appWorkflow")
    }
    pub fn app_policies(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("appPolicies")
    }
}

/// PublishedContext is generated.
#[derive(Default)]
pub struct PublishedContext {
    /// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
    pub custom: Val<Value>,
}

impl IntoValue for PublishedContext {
    fn into_value(self) -> Value {
        fields(vec![("custom", self.custom.into_value())])
    }
}

impl From<PublishedContext> for Val<PublishedContext> {
    fn from(x: PublishedContext) -> Self {
        as_val(x)
    }
}

/// PublishedContextRef reads a PublishedContext through its fields.
pub struct PublishedContextRef(pub Ref<PublishedContext>);

impl From<Ref<PublishedContext>> for PublishedContextRef {
    fn from(r: Ref<PublishedContext>) -> Self {
        PublishedContextRef(r)
    }
}

impl PublishedContextRef {
    pub fn custom(&self) -> Ref<Value> {
        self.0.child("custom")
    }
}

/// SourceTemplateContext is generated.
#[derive(Default)]
pub struct SourceTemplateContext {
    /// The Application's name
    pub app_name: Val<String>,
    /// The namespace being rendered for: the Application's, or the one a topology policy places the component in
    pub namespace: Val<String>,
    /// The Application's own namespace, wherever the component is placed
    pub app_namespace: Val<String>,
    /// Name of the current ApplicationRevision; empty before the first exists
    pub app_revision: Val<String>,
    /// Revision ordinal; 0 before the first revision exists
    pub app_revision_num: Val<i64>,
    /// Labels on the Application, read by key
    pub app_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// Annotations on the Application, read by key
    pub app_annotations: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The cluster being rendered for
    pub cluster: Val<String>,
    /// The source's name in the Application
    pub name: Val<String>,
}

impl IntoValue for SourceTemplateContext {
    fn into_value(self) -> Value {
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value()), ("cluster", self.cluster.into_value()), ("name", self.name.into_value())])
    }
}

impl From<SourceTemplateContext> for Val<SourceTemplateContext> {
    fn from(x: SourceTemplateContext) -> Self {
        as_val(x)
    }
}

/// SourceTemplateContextRef reads a SourceTemplateContext through its fields.
pub struct SourceTemplateContextRef(pub Ref<SourceTemplateContext>);

impl From<Ref<SourceTemplateContext>> for SourceTemplateContextRef {
    fn from(r: Ref<SourceTemplateContext>) -> Self {
        SourceTemplateContextRef(r)
    }
}

impl SourceTemplateContextRef {
    pub fn app_name(&self) -> Ref<String> {
        self.0.child("appName")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn app_namespace(&self) -> Ref<String> {
        self.0.child("appNamespace")
    }
    pub fn app_revision(&self) -> Ref<String> {
        self.0.child("appRevision")
    }
    pub fn app_revision_num(&self) -> Ref<i64> {
        self.0.child("appRevisionNum")
    }
    pub fn app_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appLabels")
    }
    pub fn app_annotations(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appAnnotations")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// StatusKstatusExclude is generated.
#[derive(Default)]
pub struct StatusKstatusExclude {
    pub output: Val<String>,
    pub group: Val<String>,
    pub kind: Val<String>,
    pub name: Val<String>,
}

impl IntoValue for StatusKstatusExclude {
    fn into_value(self) -> Value {
        fields(vec![("output", self.output.into_value()), ("group", self.group.into_value()), ("kind", self.kind.into_value()), ("name", self.name.into_value())])
    }
}

impl From<StatusKstatusExclude> for Val<StatusKstatusExclude> {
    fn from(x: StatusKstatusExclude) -> Self {
        as_val(x)
    }
}

/// StatusKstatusExcludeRef reads a StatusKstatusExclude through its fields.
pub struct StatusKstatusExcludeRef(pub Ref<StatusKstatusExclude>);

impl From<Ref<StatusKstatusExclude>> for StatusKstatusExcludeRef {
    fn from(r: Ref<StatusKstatusExclude>) -> Self {
        StatusKstatusExcludeRef(r)
    }
}

impl StatusKstatusExcludeRef {
    pub fn output(&self) -> Ref<String> {
        self.0.child("output")
    }
    pub fn group(&self) -> Ref<String> {
        self.0.child("group")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// StatusKstatus is generated.
#[derive(Default)]
pub struct StatusKstatus {
    pub enabled: Val<bool>,
    pub strict: Val<bool>,
    pub exclude: Val<Vec<Val<StatusKstatusExclude>>>,
}

impl IntoValue for StatusKstatus {
    fn into_value(self) -> Value {
        fields(vec![("enabled", self.enabled.into_value()), ("strict", self.strict.into_value()), ("exclude", self.exclude.into_value())])
    }
}

impl From<StatusKstatus> for Val<StatusKstatus> {
    fn from(x: StatusKstatus) -> Self {
        as_val(x)
    }
}

/// StatusKstatusRef reads a StatusKstatus through its fields.
pub struct StatusKstatusRef(pub Ref<StatusKstatus>);

impl From<Ref<StatusKstatus>> for StatusKstatusRef {
    fn from(r: Ref<StatusKstatus>) -> Self {
        StatusKstatusRef(r)
    }
}

impl StatusKstatusRef {
    pub fn enabled(&self) -> Ref<bool> {
        self.0.child("enabled")
    }
    pub fn strict(&self) -> Ref<bool> {
        self.0.child("strict")
    }
    pub fn exclude(&self) -> Ref<Vec<Val<StatusKstatusExclude>>> {
        self.0.child("exclude")
    }
}

/// Status is generated.
#[derive(Default)]
pub struct Status {
    pub healthy: Val<bool>,
    pub message: Val<String>,
    pub details: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// kstatus, when enabled, also judges the outputs with kstatus, the readiness rules kubectl and Flux use.
    pub kstatus: Val<StatusKstatus>,
}

impl IntoValue for Status {
    fn into_value(self) -> Value {
        fields(vec![("healthy", self.healthy.into_value()), ("message", self.message.into_value()), ("details", self.details.into_value()), ("kstatus", self.kstatus.into_value())])
    }
}

impl From<Status> for Val<Status> {
    fn from(x: Status) -> Self {
        as_val(x)
    }
}

/// StatusRef reads a Status through its fields.
pub struct StatusRef(pub Ref<Status>);

impl From<Ref<Status>> for StatusRef {
    fn from(r: Ref<Status>) -> Self {
        StatusRef(r)
    }
}

impl StatusRef {
    pub fn healthy(&self) -> Ref<bool> {
        self.0.child("healthy")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
    pub fn details(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("details")
    }
    pub fn kstatus(&self) -> StatusKstatusRef {
        StatusKstatusRef(self.0.child("kstatus"))
    }
}

/// StepIdentity is generated.
#[derive(Default)]
pub struct StepIdentity {
    /// The step being rendered
    pub step_name: Val<String>,
    /// The step's definition type
    pub step_type: Val<String>,
}

impl IntoValue for StepIdentity {
    fn into_value(self) -> Value {
        fields(vec![("stepName", self.step_name.into_value()), ("stepType", self.step_type.into_value())])
    }
}

impl From<StepIdentity> for Val<StepIdentity> {
    fn from(x: StepIdentity) -> Self {
        as_val(x)
    }
}

/// StepIdentityRef reads a StepIdentity through its fields.
pub struct StepIdentityRef(pub Ref<StepIdentity>);

impl From<Ref<StepIdentity>> for StepIdentityRef {
    fn from(r: Ref<StepIdentity>) -> Self {
        StepIdentityRef(r)
    }
}

impl StepIdentityRef {
    pub fn step_name(&self) -> Ref<String> {
        self.0.child("stepName")
    }
    pub fn step_type(&self) -> Ref<String> {
        self.0.child("stepType")
    }
}

/// StepRun is generated.
#[derive(Default)]
pub struct StepRun {
    /// The step being run
    pub step_name: Val<String>,
    /// The step's ID in the workflow status
    pub step_session_id: Val<String>,
}

impl IntoValue for StepRun {
    fn into_value(self) -> Value {
        fields(vec![("stepName", self.step_name.into_value()), ("stepSessionID", self.step_session_id.into_value())])
    }
}

impl From<StepRun> for Val<StepRun> {
    fn from(x: StepRun) -> Self {
        as_val(x)
    }
}

/// StepRunRef reads a StepRun through its fields.
pub struct StepRunRef(pub Ref<StepRun>);

impl From<Ref<StepRun>> for StepRunRef {
    fn from(r: Ref<StepRun>) -> Self {
        StepRunRef(r)
    }
}

impl StepRunRef {
    pub fn step_name(&self) -> Ref<String> {
        self.0.child("stepName")
    }
    pub fn step_session_id(&self) -> Ref<String> {
        self.0.child("stepSessionID")
    }
}

/// TenancyIdentityTenant is generated.
#[derive(Default)]
pub struct TenancyIdentityTenant {
    pub name: Val<String>,
    /// The Tenants above it, outermost first, and itself
    pub path: Val<Vec<Val<String>>>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for TenancyIdentityTenant {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("path", self.path.into_value()), ("attributes", self.attributes.into_value())])
    }
}

impl From<TenancyIdentityTenant> for Val<TenancyIdentityTenant> {
    fn from(x: TenancyIdentityTenant) -> Self {
        as_val(x)
    }
}

/// TenancyIdentityTenantRef reads a TenancyIdentityTenant through its fields.
pub struct TenancyIdentityTenantRef(pub Ref<TenancyIdentityTenant>);

impl From<Ref<TenancyIdentityTenant>> for TenancyIdentityTenantRef {
    fn from(r: Ref<TenancyIdentityTenant>) -> Self {
        TenancyIdentityTenantRef(r)
    }
}

impl TenancyIdentityTenantRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn path(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("path")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
}

/// TenancyIdentityProjectEnvironments is generated.
#[derive(Default)]
pub struct TenancyIdentityProjectEnvironments {
    pub namespace: Val<String>,
    pub clusters: Val<Vec<Val<String>>>,
}

impl IntoValue for TenancyIdentityProjectEnvironments {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("clusters", self.clusters.into_value())])
    }
}

impl From<TenancyIdentityProjectEnvironments> for Val<TenancyIdentityProjectEnvironments> {
    fn from(x: TenancyIdentityProjectEnvironments) -> Self {
        as_val(x)
    }
}

/// TenancyIdentityProjectEnvironmentsRef reads a TenancyIdentityProjectEnvironments through its fields.
pub struct TenancyIdentityProjectEnvironmentsRef(pub Ref<TenancyIdentityProjectEnvironments>);

impl From<Ref<TenancyIdentityProjectEnvironments>> for TenancyIdentityProjectEnvironmentsRef {
    fn from(r: Ref<TenancyIdentityProjectEnvironments>) -> Self {
        TenancyIdentityProjectEnvironmentsRef(r)
    }
}

impl TenancyIdentityProjectEnvironmentsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
}

/// TenancyIdentityProject is generated.
#[derive(Default)]
pub struct TenancyIdentityProject {
    pub name: Val<String>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub environments: Val<std::collections::BTreeMap<String, Val<TenancyIdentityProjectEnvironments>>>,
}

impl IntoValue for TenancyIdentityProject {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("attributes", self.attributes.into_value()), ("environments", self.environments.into_value())])
    }
}

impl From<TenancyIdentityProject> for Val<TenancyIdentityProject> {
    fn from(x: TenancyIdentityProject) -> Self {
        as_val(x)
    }
}

/// TenancyIdentityProjectRef reads a TenancyIdentityProject through its fields.
pub struct TenancyIdentityProjectRef(pub Ref<TenancyIdentityProject>);

impl From<Ref<TenancyIdentityProject>> for TenancyIdentityProjectRef {
    fn from(r: Ref<TenancyIdentityProject>) -> Self {
        TenancyIdentityProjectRef(r)
    }
}

impl TenancyIdentityProjectRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
    pub fn environments(&self) -> Ref<std::collections::BTreeMap<String, Val<TenancyIdentityProjectEnvironments>>> {
        self.0.child("environments")
    }
}

/// TenancyIdentity is generated.
#[derive(Default)]
pub struct TenancyIdentity {
    /// The Tenant the Application's project belongs to
    pub tenant: Val<TenancyIdentityTenant>,
    /// The project the Application is in
    pub project: Val<TenancyIdentityProject>,
}

impl IntoValue for TenancyIdentity {
    fn into_value(self) -> Value {
        fields(vec![("tenant", self.tenant.into_value()), ("project", self.project.into_value())])
    }
}

impl From<TenancyIdentity> for Val<TenancyIdentity> {
    fn from(x: TenancyIdentity) -> Self {
        as_val(x)
    }
}

/// TenancyIdentityRef reads a TenancyIdentity through its fields.
pub struct TenancyIdentityRef(pub Ref<TenancyIdentity>);

impl From<Ref<TenancyIdentity>> for TenancyIdentityRef {
    fn from(r: Ref<TenancyIdentity>) -> Self {
        TenancyIdentityRef(r)
    }
}

impl TenancyIdentityRef {
    pub fn tenant(&self) -> TenancyIdentityTenantRef {
        TenancyIdentityTenantRef(self.0.child("tenant"))
    }
    pub fn project(&self) -> TenancyIdentityProjectRef {
        TenancyIdentityProjectRef(self.0.child("project"))
    }
}

/// TraitContextTenant is generated.
#[derive(Default)]
pub struct TraitContextTenant {
    pub name: Val<String>,
    /// The Tenants above it, outermost first, and itself
    pub path: Val<Vec<Val<String>>>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for TraitContextTenant {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("path", self.path.into_value()), ("attributes", self.attributes.into_value())])
    }
}

impl From<TraitContextTenant> for Val<TraitContextTenant> {
    fn from(x: TraitContextTenant) -> Self {
        as_val(x)
    }
}

/// TraitContextTenantRef reads a TraitContextTenant through its fields.
pub struct TraitContextTenantRef(pub Ref<TraitContextTenant>);

impl From<Ref<TraitContextTenant>> for TraitContextTenantRef {
    fn from(r: Ref<TraitContextTenant>) -> Self {
        TraitContextTenantRef(r)
    }
}

impl TraitContextTenantRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn path(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("path")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
}

/// TraitContextProjectEnvironments is generated.
#[derive(Default)]
pub struct TraitContextProjectEnvironments {
    pub namespace: Val<String>,
    pub clusters: Val<Vec<Val<String>>>,
}

impl IntoValue for TraitContextProjectEnvironments {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("clusters", self.clusters.into_value())])
    }
}

impl From<TraitContextProjectEnvironments> for Val<TraitContextProjectEnvironments> {
    fn from(x: TraitContextProjectEnvironments) -> Self {
        as_val(x)
    }
}

/// TraitContextProjectEnvironmentsRef reads a TraitContextProjectEnvironments through its fields.
pub struct TraitContextProjectEnvironmentsRef(pub Ref<TraitContextProjectEnvironments>);

impl From<Ref<TraitContextProjectEnvironments>> for TraitContextProjectEnvironmentsRef {
    fn from(r: Ref<TraitContextProjectEnvironments>) -> Self {
        TraitContextProjectEnvironmentsRef(r)
    }
}

impl TraitContextProjectEnvironmentsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
}

/// TraitContextProject is generated.
#[derive(Default)]
pub struct TraitContextProject {
    pub name: Val<String>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub environments: Val<std::collections::BTreeMap<String, Val<TraitContextProjectEnvironments>>>,
}

impl IntoValue for TraitContextProject {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("attributes", self.attributes.into_value()), ("environments", self.environments.into_value())])
    }
}

impl From<TraitContextProject> for Val<TraitContextProject> {
    fn from(x: TraitContextProject) -> Self {
        as_val(x)
    }
}

/// TraitContextProjectRef reads a TraitContextProject through its fields.
pub struct TraitContextProjectRef(pub Ref<TraitContextProject>);

impl From<Ref<TraitContextProject>> for TraitContextProjectRef {
    fn from(r: Ref<TraitContextProject>) -> Self {
        TraitContextProjectRef(r)
    }
}

impl TraitContextProjectRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
    pub fn environments(&self) -> Ref<std::collections::BTreeMap<String, Val<TraitContextProjectEnvironments>>> {
        self.0.child("environments")
    }
}

/// TraitContextClusterVersion is generated.
#[derive(Default)]
pub struct TraitContextClusterVersion {
    pub major: Val<String>,
    pub minor: Val<i64>,
    pub git_version: Val<String>,
    pub platform: Val<String>,
}

impl IntoValue for TraitContextClusterVersion {
    fn into_value(self) -> Value {
        fields(vec![("major", self.major.into_value()), ("minor", self.minor.into_value()), ("gitVersion", self.git_version.into_value()), ("platform", self.platform.into_value())])
    }
}

impl From<TraitContextClusterVersion> for Val<TraitContextClusterVersion> {
    fn from(x: TraitContextClusterVersion) -> Self {
        as_val(x)
    }
}

/// TraitContextClusterVersionRef reads a TraitContextClusterVersion through its fields.
pub struct TraitContextClusterVersionRef(pub Ref<TraitContextClusterVersion>);

impl From<Ref<TraitContextClusterVersion>> for TraitContextClusterVersionRef {
    fn from(r: Ref<TraitContextClusterVersion>) -> Self {
        TraitContextClusterVersionRef(r)
    }
}

impl TraitContextClusterVersionRef {
    pub fn major(&self) -> Ref<String> {
        self.0.child("major")
    }
    pub fn minor(&self) -> Ref<i64> {
        self.0.child("minor")
    }
    pub fn git_version(&self) -> Ref<String> {
        self.0.child("gitVersion")
    }
    pub fn platform(&self) -> Ref<String> {
        self.0.child("platform")
    }
}

/// TraitContext is generated.
#[derive(Default)]
pub struct TraitContext {
    /// The Application's name
    pub app_name: Val<String>,
    /// The namespace being rendered for: the Application's, or the one a topology policy places the component in
    pub namespace: Val<String>,
    /// The Application's own namespace, wherever the component is placed
    pub app_namespace: Val<String>,
    /// Name of the current ApplicationRevision; empty before the first exists
    pub app_revision: Val<String>,
    /// Revision ordinal; 0 before the first revision exists
    pub app_revision_num: Val<i64>,
    /// Labels on the Application, read by key
    pub app_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// Annotations on the Application, read by key
    pub app_annotations: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The Tenant the Application's project belongs to
    pub tenant: Val<TraitContextTenant>,
    /// The project the Application is in
    pub project: Val<TraitContextProject>,
    /// Version of the target cluster. A struct, so never a cache-key segment
    pub cluster_version: Val<TraitContextClusterVersion>,
    /// The publish version, when set
    pub publish_version: Val<String>,
    /// The workflow being executed, when set
    pub workflow_name: Val<String>,
    /// The cluster being rendered for
    pub cluster: Val<String>,
    /// The component being rendered
    pub component_name: Val<String>,
    /// The component's definition type
    pub component_type: Val<String>,
    /// Name of the component revision
    pub revision: Val<String>,
    /// Replica key, set by the replication policy
    pub replica_key: Val<String>,
    /// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
    pub custom: Val<Value>,
    /// The component being rendered
    pub name: Val<String>,
    /// The trait's definition type
    pub trait_type: Val<String>,
}

impl IntoValue for TraitContext {
    fn into_value(self) -> Value {
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value()), ("tenant", self.tenant.into_value()), ("project", self.project.into_value()), ("clusterVersion", self.cluster_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("workflowName", self.workflow_name.into_value()), ("cluster", self.cluster.into_value()), ("componentName", self.component_name.into_value()), ("componentType", self.component_type.into_value()), ("revision", self.revision.into_value()), ("replicaKey", self.replica_key.into_value()), ("custom", self.custom.into_value()), ("name", self.name.into_value()), ("traitType", self.trait_type.into_value())])
    }
}

impl From<TraitContext> for Val<TraitContext> {
    fn from(x: TraitContext) -> Self {
        as_val(x)
    }
}

/// TraitContextRef reads a TraitContext through its fields.
pub struct TraitContextRef(pub Ref<TraitContext>);

impl From<Ref<TraitContext>> for TraitContextRef {
    fn from(r: Ref<TraitContext>) -> Self {
        TraitContextRef(r)
    }
}

impl TraitContextRef {
    pub fn app_name(&self) -> Ref<String> {
        self.0.child("appName")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn app_namespace(&self) -> Ref<String> {
        self.0.child("appNamespace")
    }
    pub fn app_revision(&self) -> Ref<String> {
        self.0.child("appRevision")
    }
    pub fn app_revision_num(&self) -> Ref<i64> {
        self.0.child("appRevisionNum")
    }
    pub fn app_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appLabels")
    }
    pub fn app_annotations(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appAnnotations")
    }
    pub fn tenant(&self) -> TraitContextTenantRef {
        TraitContextTenantRef(self.0.child("tenant"))
    }
    pub fn project(&self) -> TraitContextProjectRef {
        TraitContextProjectRef(self.0.child("project"))
    }
    pub fn cluster_version(&self) -> TraitContextClusterVersionRef {
        TraitContextClusterVersionRef(self.0.child("clusterVersion"))
    }
    pub fn publish_version(&self) -> Ref<String> {
        self.0.child("publishVersion")
    }
    pub fn workflow_name(&self) -> Ref<String> {
        self.0.child("workflowName")
    }
    pub fn cluster(&self) -> Ref<String> {
        self.0.child("cluster")
    }
    pub fn component_name(&self) -> Ref<String> {
        self.0.child("componentName")
    }
    pub fn component_type(&self) -> Ref<String> {
        self.0.child("componentType")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn replica_key(&self) -> Ref<String> {
        self.0.child("replicaKey")
    }
    pub fn custom(&self) -> Ref<Value> {
        self.0.child("custom")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn trait_type(&self) -> Ref<String> {
        self.0.child("traitType")
    }
}

/// TraitIdentity is generated.
#[derive(Default)]
pub struct TraitIdentity {
    /// The trait's definition type
    pub trait_type: Val<String>,
}

impl IntoValue for TraitIdentity {
    fn into_value(self) -> Value {
        fields(vec![("traitType", self.trait_type.into_value())])
    }
}

impl From<TraitIdentity> for Val<TraitIdentity> {
    fn from(x: TraitIdentity) -> Self {
        as_val(x)
    }
}

/// TraitIdentityRef reads a TraitIdentity through its fields.
pub struct TraitIdentityRef(pub Ref<TraitIdentity>);

impl From<Ref<TraitIdentity>> for TraitIdentityRef {
    fn from(r: Ref<TraitIdentity>) -> Self {
        TraitIdentityRef(r)
    }
}

impl TraitIdentityRef {
    pub fn trait_type(&self) -> Ref<String> {
        self.0.child("traitType")
    }
}

/// TriggerTemplateContext is generated.
#[derive(Default)]
pub struct TriggerTemplateContext {
    /// The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind
    pub source_type: Val<String>,
    /// What happened: the watch's type and cluster, a poll's changed key, or the cron's firing
    pub event: Val<Value>,
    /// The object or value the event is about
    pub data: Val<Value>,
    /// When the event happened, RFC 3339
    pub timestamp: Val<String>,
    /// For a watch, the fields that changed since the object was last seen
    pub changed: Val<std::collections::BTreeMap<String, Val<Value>>>,
    /// For a watch, the object as it was before
    pub old: Val<Value>,
    /// For a poll, the value it read the time before
    pub previous: Val<Value>,
    /// The Application whose trigger this is
    pub app_name: Val<String>,
    /// The Application's namespace
    pub namespace: Val<String>,
}

impl IntoValue for TriggerTemplateContext {
    fn into_value(self) -> Value {
        fields(vec![("sourceType", self.source_type.into_value()), ("event", self.event.into_value()), ("data", self.data.into_value()), ("timestamp", self.timestamp.into_value()), ("changed", self.changed.into_value()), ("old", self.old.into_value()), ("previous", self.previous.into_value()), ("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<TriggerTemplateContext> for Val<TriggerTemplateContext> {
    fn from(x: TriggerTemplateContext) -> Self {
        as_val(x)
    }
}

/// TriggerTemplateContextRef reads a TriggerTemplateContext through its fields.
pub struct TriggerTemplateContextRef(pub Ref<TriggerTemplateContext>);

impl From<Ref<TriggerTemplateContext>> for TriggerTemplateContextRef {
    fn from(r: Ref<TriggerTemplateContext>) -> Self {
        TriggerTemplateContextRef(r)
    }
}

impl TriggerTemplateContextRef {
    pub fn source_type(&self) -> Ref<String> {
        self.0.child("sourceType")
    }
    pub fn event(&self) -> Ref<Value> {
        self.0.child("event")
    }
    pub fn data(&self) -> Ref<Value> {
        self.0.child("data")
    }
    pub fn timestamp(&self) -> Ref<String> {
        self.0.child("timestamp")
    }
    pub fn changed(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("changed")
    }
    pub fn old(&self) -> Ref<Value> {
        self.0.child("old")
    }
    pub fn previous(&self) -> Ref<Value> {
        self.0.child("previous")
    }
    pub fn app_name(&self) -> Ref<String> {
        self.0.child("appName")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// WorkflowstepTemplateContextTenant is generated.
#[derive(Default)]
pub struct WorkflowstepTemplateContextTenant {
    pub name: Val<String>,
    /// The Tenants above it, outermost first, and itself
    pub path: Val<Vec<Val<String>>>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for WorkflowstepTemplateContextTenant {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("path", self.path.into_value()), ("attributes", self.attributes.into_value())])
    }
}

impl From<WorkflowstepTemplateContextTenant> for Val<WorkflowstepTemplateContextTenant> {
    fn from(x: WorkflowstepTemplateContextTenant) -> Self {
        as_val(x)
    }
}

/// WorkflowstepTemplateContextTenantRef reads a WorkflowstepTemplateContextTenant through its fields.
pub struct WorkflowstepTemplateContextTenantRef(pub Ref<WorkflowstepTemplateContextTenant>);

impl From<Ref<WorkflowstepTemplateContextTenant>> for WorkflowstepTemplateContextTenantRef {
    fn from(r: Ref<WorkflowstepTemplateContextTenant>) -> Self {
        WorkflowstepTemplateContextTenantRef(r)
    }
}

impl WorkflowstepTemplateContextTenantRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn path(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("path")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
}

/// WorkflowstepTemplateContextProjectEnvironments is generated.
#[derive(Default)]
pub struct WorkflowstepTemplateContextProjectEnvironments {
    pub namespace: Val<String>,
    pub clusters: Val<Vec<Val<String>>>,
}

impl IntoValue for WorkflowstepTemplateContextProjectEnvironments {
    fn into_value(self) -> Value {
        fields(vec![("namespace", self.namespace.into_value()), ("clusters", self.clusters.into_value())])
    }
}

impl From<WorkflowstepTemplateContextProjectEnvironments> for Val<WorkflowstepTemplateContextProjectEnvironments> {
    fn from(x: WorkflowstepTemplateContextProjectEnvironments) -> Self {
        as_val(x)
    }
}

/// WorkflowstepTemplateContextProjectEnvironmentsRef reads a WorkflowstepTemplateContextProjectEnvironments through its fields.
pub struct WorkflowstepTemplateContextProjectEnvironmentsRef(pub Ref<WorkflowstepTemplateContextProjectEnvironments>);

impl From<Ref<WorkflowstepTemplateContextProjectEnvironments>> for WorkflowstepTemplateContextProjectEnvironmentsRef {
    fn from(r: Ref<WorkflowstepTemplateContextProjectEnvironments>) -> Self {
        WorkflowstepTemplateContextProjectEnvironmentsRef(r)
    }
}

impl WorkflowstepTemplateContextProjectEnvironmentsRef {
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn clusters(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusters")
    }
}

/// WorkflowstepTemplateContextProject is generated.
#[derive(Default)]
pub struct WorkflowstepTemplateContextProject {
    pub name: Val<String>,
    pub attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub environments: Val<std::collections::BTreeMap<String, Val<WorkflowstepTemplateContextProjectEnvironments>>>,
}

impl IntoValue for WorkflowstepTemplateContextProject {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("attributes", self.attributes.into_value()), ("environments", self.environments.into_value())])
    }
}

impl From<WorkflowstepTemplateContextProject> for Val<WorkflowstepTemplateContextProject> {
    fn from(x: WorkflowstepTemplateContextProject) -> Self {
        as_val(x)
    }
}

/// WorkflowstepTemplateContextProjectRef reads a WorkflowstepTemplateContextProject through its fields.
pub struct WorkflowstepTemplateContextProjectRef(pub Ref<WorkflowstepTemplateContextProject>);

impl From<Ref<WorkflowstepTemplateContextProject>> for WorkflowstepTemplateContextProjectRef {
    fn from(r: Ref<WorkflowstepTemplateContextProject>) -> Self {
        WorkflowstepTemplateContextProjectRef(r)
    }
}

impl WorkflowstepTemplateContextProjectRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("attributes")
    }
    pub fn environments(&self) -> Ref<std::collections::BTreeMap<String, Val<WorkflowstepTemplateContextProjectEnvironments>>> {
        self.0.child("environments")
    }
}

/// WorkflowstepTemplateContextClusterVersion is generated.
#[derive(Default)]
pub struct WorkflowstepTemplateContextClusterVersion {
    pub major: Val<String>,
    pub minor: Val<i64>,
    pub git_version: Val<String>,
    pub platform: Val<String>,
}

impl IntoValue for WorkflowstepTemplateContextClusterVersion {
    fn into_value(self) -> Value {
        fields(vec![("major", self.major.into_value()), ("minor", self.minor.into_value()), ("gitVersion", self.git_version.into_value()), ("platform", self.platform.into_value())])
    }
}

impl From<WorkflowstepTemplateContextClusterVersion> for Val<WorkflowstepTemplateContextClusterVersion> {
    fn from(x: WorkflowstepTemplateContextClusterVersion) -> Self {
        as_val(x)
    }
}

/// WorkflowstepTemplateContextClusterVersionRef reads a WorkflowstepTemplateContextClusterVersion through its fields.
pub struct WorkflowstepTemplateContextClusterVersionRef(pub Ref<WorkflowstepTemplateContextClusterVersion>);

impl From<Ref<WorkflowstepTemplateContextClusterVersion>> for WorkflowstepTemplateContextClusterVersionRef {
    fn from(r: Ref<WorkflowstepTemplateContextClusterVersion>) -> Self {
        WorkflowstepTemplateContextClusterVersionRef(r)
    }
}

impl WorkflowstepTemplateContextClusterVersionRef {
    pub fn major(&self) -> Ref<String> {
        self.0.child("major")
    }
    pub fn minor(&self) -> Ref<i64> {
        self.0.child("minor")
    }
    pub fn git_version(&self) -> Ref<String> {
        self.0.child("gitVersion")
    }
    pub fn platform(&self) -> Ref<String> {
        self.0.child("platform")
    }
}

/// WorkflowstepTemplateContextEach is generated.
#[derive(Default)]
pub struct WorkflowstepTemplateContextEach {
    pub item: Val<Value>,
    pub index: Val<i64>,
    /// The item's forEach.key, or its index when the loop has none.
    pub key: Val<String>,
}

impl IntoValue for WorkflowstepTemplateContextEach {
    fn into_value(self) -> Value {
        fields(vec![("item", self.item.into_value()), ("index", self.index.into_value()), ("key", self.key.into_value())])
    }
}

impl From<WorkflowstepTemplateContextEach> for Val<WorkflowstepTemplateContextEach> {
    fn from(x: WorkflowstepTemplateContextEach) -> Self {
        as_val(x)
    }
}

/// WorkflowstepTemplateContextEachRef reads a WorkflowstepTemplateContextEach through its fields.
pub struct WorkflowstepTemplateContextEachRef(pub Ref<WorkflowstepTemplateContextEach>);

impl From<Ref<WorkflowstepTemplateContextEach>> for WorkflowstepTemplateContextEachRef {
    fn from(r: Ref<WorkflowstepTemplateContextEach>) -> Self {
        WorkflowstepTemplateContextEachRef(r)
    }
}

impl WorkflowstepTemplateContextEachRef {
    pub fn item(&self) -> Ref<Value> {
        self.0.child("item")
    }
    pub fn index(&self) -> Ref<i64> {
        self.0.child("index")
    }
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
}

/// WorkflowstepTemplateContext is generated.
#[derive(Default)]
pub struct WorkflowstepTemplateContext {
    /// The Application's name
    pub app_name: Val<String>,
    /// The namespace being rendered for: the Application's, or the one a topology policy places the component in
    pub namespace: Val<String>,
    /// The Application's own namespace, wherever the component is placed
    pub app_namespace: Val<String>,
    /// Name of the current ApplicationRevision; empty before the first exists
    pub app_revision: Val<String>,
    /// Revision ordinal; 0 before the first revision exists
    pub app_revision_num: Val<i64>,
    /// Labels on the Application, read by key
    pub app_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// Annotations on the Application, read by key
    pub app_annotations: Val<std::collections::BTreeMap<String, Val<String>>>,
    /// The Tenant the Application's project belongs to
    pub tenant: Val<WorkflowstepTemplateContextTenant>,
    /// The project the Application is in
    pub project: Val<WorkflowstepTemplateContextProject>,
    /// Version of the target cluster. A struct, so never a cache-key segment
    pub cluster_version: Val<WorkflowstepTemplateContextClusterVersion>,
    /// The publish version, when set
    pub publish_version: Val<String>,
    /// The workflow being executed, when set
    pub workflow_name: Val<String>,
    /// Data published by an Application-scoped policy's output.ctx. Absent unless a policy set it, and unshaped - a read needs a type assertion and a default
    pub custom: Val<Value>,
    /// The step being run
    pub step_name: Val<String>,
    /// The step's ID in the workflow status
    pub step_session_id: Val<String>,
    /// The Application; read stepName for the step
    pub name: Val<String>,
    /// The pass of a forEach running the step: the item and its index. Set only inside a forEach
    pub each: Val<WorkflowstepTemplateContextEach>,
}

impl IntoValue for WorkflowstepTemplateContext {
    fn into_value(self) -> Value {
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value()), ("tenant", self.tenant.into_value()), ("project", self.project.into_value()), ("clusterVersion", self.cluster_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("workflowName", self.workflow_name.into_value()), ("custom", self.custom.into_value()), ("stepName", self.step_name.into_value()), ("stepSessionID", self.step_session_id.into_value()), ("name", self.name.into_value()), ("each", self.each.into_value())])
    }
}

impl From<WorkflowstepTemplateContext> for Val<WorkflowstepTemplateContext> {
    fn from(x: WorkflowstepTemplateContext) -> Self {
        as_val(x)
    }
}

/// WorkflowstepTemplateContextRef reads a WorkflowstepTemplateContext through its fields.
pub struct WorkflowstepTemplateContextRef(pub Ref<WorkflowstepTemplateContext>);

impl From<Ref<WorkflowstepTemplateContext>> for WorkflowstepTemplateContextRef {
    fn from(r: Ref<WorkflowstepTemplateContext>) -> Self {
        WorkflowstepTemplateContextRef(r)
    }
}

impl WorkflowstepTemplateContextRef {
    pub fn app_name(&self) -> Ref<String> {
        self.0.child("appName")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn app_namespace(&self) -> Ref<String> {
        self.0.child("appNamespace")
    }
    pub fn app_revision(&self) -> Ref<String> {
        self.0.child("appRevision")
    }
    pub fn app_revision_num(&self) -> Ref<i64> {
        self.0.child("appRevisionNum")
    }
    pub fn app_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appLabels")
    }
    pub fn app_annotations(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("appAnnotations")
    }
    pub fn tenant(&self) -> WorkflowstepTemplateContextTenantRef {
        WorkflowstepTemplateContextTenantRef(self.0.child("tenant"))
    }
    pub fn project(&self) -> WorkflowstepTemplateContextProjectRef {
        WorkflowstepTemplateContextProjectRef(self.0.child("project"))
    }
    pub fn cluster_version(&self) -> WorkflowstepTemplateContextClusterVersionRef {
        WorkflowstepTemplateContextClusterVersionRef(self.0.child("clusterVersion"))
    }
    pub fn publish_version(&self) -> Ref<String> {
        self.0.child("publishVersion")
    }
    pub fn workflow_name(&self) -> Ref<String> {
        self.0.child("workflowName")
    }
    pub fn custom(&self) -> Ref<Value> {
        self.0.child("custom")
    }
    pub fn step_name(&self) -> Ref<String> {
        self.0.child("stepName")
    }
    pub fn step_session_id(&self) -> Ref<String> {
        self.0.child("stepSessionID")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn each(&self) -> WorkflowstepTemplateContextEachRef {
        WorkflowstepTemplateContextEachRef(self.0.child("each"))
    }
}

/// The built-in type HTTPGet, for a parameter.
pub const HTTP_GET_TYPE: TypeOf<HTTPGet> = TypeOf::new("definition.#HTTPGet");
