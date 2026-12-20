//! Code generated from the vela/definition schema and the context registry; DO NOT EDIT.
#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]

use crate::{IntoValue, IntOrString, Ref, Val, Value, Action, PackageSchema, as_val, fields};
use crate::TypeOf;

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
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value()), ("clusterVersion", self.cluster_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("workflowName", self.workflow_name.into_value()), ("cluster", self.cluster.into_value()), ("componentName", self.component_name.into_value()), ("componentType", self.component_type.into_value()), ("revision", self.revision.into_value()), ("replicaKey", self.replica_key.into_value()), ("custom", self.custom.into_value()), ("name", self.name.into_value())])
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

/// PolicyRenderedContextClusterVersion is generated.
#[derive(Default)]
pub struct PolicyRenderedContextClusterVersion {
    pub major: Val<String>,
    pub minor: Val<i64>,
    pub git_version: Val<String>,
    pub platform: Val<String>,
}

impl IntoValue for PolicyRenderedContextClusterVersion {
    fn into_value(self) -> Value {
        fields(vec![("major", self.major.into_value()), ("minor", self.minor.into_value()), ("gitVersion", self.git_version.into_value()), ("platform", self.platform.into_value())])
    }
}

impl From<PolicyRenderedContextClusterVersion> for Val<PolicyRenderedContextClusterVersion> {
    fn from(x: PolicyRenderedContextClusterVersion) -> Self {
        as_val(x)
    }
}

/// PolicyRenderedContextClusterVersionRef reads a PolicyRenderedContextClusterVersion through its fields.
pub struct PolicyRenderedContextClusterVersionRef(pub Ref<PolicyRenderedContextClusterVersion>);

impl From<Ref<PolicyRenderedContextClusterVersion>> for PolicyRenderedContextClusterVersionRef {
    fn from(r: Ref<PolicyRenderedContextClusterVersion>) -> Self {
        PolicyRenderedContextClusterVersionRef(r)
    }
}

impl PolicyRenderedContextClusterVersionRef {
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

/// PolicyRenderedContext is generated.
#[derive(Default)]
pub struct PolicyRenderedContext {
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
    /// Version of the target cluster. A struct, so never a cache-key segment
    pub cluster_version: Val<PolicyRenderedContextClusterVersion>,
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
    /// The policy being rendered
    pub name: Val<String>,
}

impl IntoValue for PolicyRenderedContext {
    fn into_value(self) -> Value {
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value()), ("clusterVersion", self.cluster_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("workflowName", self.workflow_name.into_value()), ("cluster", self.cluster.into_value()), ("custom", self.custom.into_value()), ("policyName", self.policy_name.into_value()), ("policyType", self.policy_type.into_value()), ("name", self.name.into_value())])
    }
}

impl From<PolicyRenderedContext> for Val<PolicyRenderedContext> {
    fn from(x: PolicyRenderedContext) -> Self {
        as_val(x)
    }
}

/// PolicyRenderedContextRef reads a PolicyRenderedContext through its fields.
pub struct PolicyRenderedContextRef(pub Ref<PolicyRenderedContext>);

impl From<Ref<PolicyRenderedContext>> for PolicyRenderedContextRef {
    fn from(r: Ref<PolicyRenderedContext>) -> Self {
        PolicyRenderedContextRef(r)
    }
}

impl PolicyRenderedContextRef {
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
    pub fn cluster_version(&self) -> PolicyRenderedContextClusterVersionRef {
        PolicyRenderedContextClusterVersionRef(self.0.child("clusterVersion"))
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
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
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
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value()), ("clusterVersion", self.cluster_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("workflowName", self.workflow_name.into_value()), ("cluster", self.cluster.into_value()), ("componentName", self.component_name.into_value()), ("componentType", self.component_type.into_value()), ("revision", self.revision.into_value()), ("replicaKey", self.replica_key.into_value()), ("custom", self.custom.into_value()), ("name", self.name.into_value()), ("traitType", self.trait_type.into_value())])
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
        fields(vec![("appName", self.app_name.into_value()), ("namespace", self.namespace.into_value()), ("appNamespace", self.app_namespace.into_value()), ("appRevision", self.app_revision.into_value()), ("appRevisionNum", self.app_revision_num.into_value()), ("appLabels", self.app_labels.into_value()), ("appAnnotations", self.app_annotations.into_value()), ("clusterVersion", self.cluster_version.into_value()), ("publishVersion", self.publish_version.into_value()), ("workflowName", self.workflow_name.into_value()), ("custom", self.custom.into_value()), ("stepName", self.step_name.into_value()), ("stepSessionID", self.step_session_id.into_value()), ("name", self.name.into_value()), ("each", self.each.into_value())])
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
