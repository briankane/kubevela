//! Code generated from the Kubernetes API types; DO NOT EDIT.
#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]

use crate::{IntoValue, IntOrString, Ref, Val, Value, Action, PackageSchema, as_val, fields};

/// AWSElasticBlockStoreVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct AWSElasticBlockStoreVolumeSource {
    pub volume_id: Val<String>,
    pub fs_type: Val<String>,
    pub partition: Val<i64>,
    pub read_only: Val<bool>,
}

impl IntoValue for AWSElasticBlockStoreVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("volumeID", self.volume_id.into_value()), ("fsType", self.fs_type.into_value()), ("partition", self.partition.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<AWSElasticBlockStoreVolumeSource> for Val<AWSElasticBlockStoreVolumeSource> {
    fn from(x: AWSElasticBlockStoreVolumeSource) -> Self {
        as_val(x)
    }
}

/// AWSElasticBlockStoreVolumeSourceRef reads a AWSElasticBlockStoreVolumeSource through its fields.
pub struct AWSElasticBlockStoreVolumeSourceRef(pub Ref<AWSElasticBlockStoreVolumeSource>);

impl From<Ref<AWSElasticBlockStoreVolumeSource>> for AWSElasticBlockStoreVolumeSourceRef {
    fn from(r: Ref<AWSElasticBlockStoreVolumeSource>) -> Self {
        AWSElasticBlockStoreVolumeSourceRef(r)
    }
}

impl AWSElasticBlockStoreVolumeSourceRef {
    pub fn volume_id(&self) -> Ref<String> {
        self.0.child("volumeID")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn partition(&self) -> Ref<i64> {
        self.0.child("partition")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// Affinity is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Affinity {
    pub node_affinity: Val<NodeAffinity>,
    pub pod_affinity: Val<PodAffinity>,
    pub pod_anti_affinity: Val<PodAntiAffinity>,
}

impl IntoValue for Affinity {
    fn into_value(self) -> Value {
        fields(vec![("nodeAffinity", self.node_affinity.into_value()), ("podAffinity", self.pod_affinity.into_value()), ("podAntiAffinity", self.pod_anti_affinity.into_value())])
    }
}

impl From<Affinity> for Val<Affinity> {
    fn from(x: Affinity) -> Self {
        as_val(x)
    }
}

/// AffinityRef reads a Affinity through its fields.
pub struct AffinityRef(pub Ref<Affinity>);

impl From<Ref<Affinity>> for AffinityRef {
    fn from(r: Ref<Affinity>) -> Self {
        AffinityRef(r)
    }
}

impl AffinityRef {
    pub fn node_affinity(&self) -> NodeAffinityRef {
        NodeAffinityRef(self.0.child("nodeAffinity"))
    }
    pub fn pod_affinity(&self) -> PodAffinityRef {
        PodAffinityRef(self.0.child("podAffinity"))
    }
    pub fn pod_anti_affinity(&self) -> PodAntiAffinityRef {
        PodAntiAffinityRef(self.0.child("podAntiAffinity"))
    }
}

/// AppArmorProfile is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct AppArmorProfile {
    pub r#type: Val<String>,
    pub localhost_profile: Val<String>,
}

impl IntoValue for AppArmorProfile {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("localhostProfile", self.localhost_profile.into_value())])
    }
}

impl From<AppArmorProfile> for Val<AppArmorProfile> {
    fn from(x: AppArmorProfile) -> Self {
        as_val(x)
    }
}

/// AppArmorProfileRef reads a AppArmorProfile through its fields.
pub struct AppArmorProfileRef(pub Ref<AppArmorProfile>);

impl From<Ref<AppArmorProfile>> for AppArmorProfileRef {
    fn from(r: Ref<AppArmorProfile>) -> Self {
        AppArmorProfileRef(r)
    }
}

impl AppArmorProfileRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn localhost_profile(&self) -> Ref<String> {
        self.0.child("localhostProfile")
    }
}

/// AzureDiskVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct AzureDiskVolumeSource {
    pub disk_name: Val<String>,
    pub disk_uri: Val<String>,
    pub caching_mode: Val<String>,
    pub fs_type: Val<String>,
    pub read_only: Val<bool>,
    pub kind: Val<String>,
}

impl IntoValue for AzureDiskVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("diskName", self.disk_name.into_value()), ("diskURI", self.disk_uri.into_value()), ("cachingMode", self.caching_mode.into_value()), ("fsType", self.fs_type.into_value()), ("readOnly", self.read_only.into_value()), ("kind", self.kind.into_value())])
    }
}

impl From<AzureDiskVolumeSource> for Val<AzureDiskVolumeSource> {
    fn from(x: AzureDiskVolumeSource) -> Self {
        as_val(x)
    }
}

/// AzureDiskVolumeSourceRef reads a AzureDiskVolumeSource through its fields.
pub struct AzureDiskVolumeSourceRef(pub Ref<AzureDiskVolumeSource>);

impl From<Ref<AzureDiskVolumeSource>> for AzureDiskVolumeSourceRef {
    fn from(r: Ref<AzureDiskVolumeSource>) -> Self {
        AzureDiskVolumeSourceRef(r)
    }
}

impl AzureDiskVolumeSourceRef {
    pub fn disk_name(&self) -> Ref<String> {
        self.0.child("diskName")
    }
    pub fn disk_uri(&self) -> Ref<String> {
        self.0.child("diskURI")
    }
    pub fn caching_mode(&self) -> Ref<String> {
        self.0.child("cachingMode")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
}

/// AzureFileVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct AzureFileVolumeSource {
    pub secret_name: Val<String>,
    pub share_name: Val<String>,
    pub read_only: Val<bool>,
}

impl IntoValue for AzureFileVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("secretName", self.secret_name.into_value()), ("shareName", self.share_name.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<AzureFileVolumeSource> for Val<AzureFileVolumeSource> {
    fn from(x: AzureFileVolumeSource) -> Self {
        as_val(x)
    }
}

/// AzureFileVolumeSourceRef reads a AzureFileVolumeSource through its fields.
pub struct AzureFileVolumeSourceRef(pub Ref<AzureFileVolumeSource>);

impl From<Ref<AzureFileVolumeSource>> for AzureFileVolumeSourceRef {
    fn from(r: Ref<AzureFileVolumeSource>) -> Self {
        AzureFileVolumeSourceRef(r)
    }
}

impl AzureFileVolumeSourceRef {
    pub fn secret_name(&self) -> Ref<String> {
        self.0.child("secretName")
    }
    pub fn share_name(&self) -> Ref<String> {
        self.0.child("shareName")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// CSIVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct CSIVolumeSource {
    pub driver: Val<String>,
    pub read_only: Val<bool>,
    pub fs_type: Val<String>,
    pub volume_attributes: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub node_publish_secret_ref: Val<LocalObjectReference>,
}

impl IntoValue for CSIVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("driver", self.driver.into_value()), ("readOnly", self.read_only.into_value()), ("fsType", self.fs_type.into_value()), ("volumeAttributes", self.volume_attributes.into_value()), ("nodePublishSecretRef", self.node_publish_secret_ref.into_value())])
    }
}

impl From<CSIVolumeSource> for Val<CSIVolumeSource> {
    fn from(x: CSIVolumeSource) -> Self {
        as_val(x)
    }
}

/// CSIVolumeSourceRef reads a CSIVolumeSource through its fields.
pub struct CSIVolumeSourceRef(pub Ref<CSIVolumeSource>);

impl From<Ref<CSIVolumeSource>> for CSIVolumeSourceRef {
    fn from(r: Ref<CSIVolumeSource>) -> Self {
        CSIVolumeSourceRef(r)
    }
}

impl CSIVolumeSourceRef {
    pub fn driver(&self) -> Ref<String> {
        self.0.child("driver")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn volume_attributes(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("volumeAttributes")
    }
    pub fn node_publish_secret_ref(&self) -> LocalObjectReferenceRef {
        LocalObjectReferenceRef(self.0.child("nodePublishSecretRef"))
    }
}

/// Capabilities is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Capabilities {
    pub add: Val<Vec<Val<String>>>,
    pub drop: Val<Vec<Val<String>>>,
}

impl IntoValue for Capabilities {
    fn into_value(self) -> Value {
        fields(vec![("add", self.add.into_value()), ("drop", self.drop.into_value())])
    }
}

impl From<Capabilities> for Val<Capabilities> {
    fn from(x: Capabilities) -> Self {
        as_val(x)
    }
}

/// CapabilitiesRef reads a Capabilities through its fields.
pub struct CapabilitiesRef(pub Ref<Capabilities>);

impl From<Ref<Capabilities>> for CapabilitiesRef {
    fn from(r: Ref<Capabilities>) -> Self {
        CapabilitiesRef(r)
    }
}

impl CapabilitiesRef {
    pub fn add(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("add")
    }
    pub fn drop(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("drop")
    }
}

/// CephFSVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct CephFSVolumeSource {
    pub monitors: Val<Vec<Val<String>>>,
    pub path: Val<String>,
    pub user: Val<String>,
    pub secret_file: Val<String>,
    pub secret_ref: Val<LocalObjectReference>,
    pub read_only: Val<bool>,
}

impl IntoValue for CephFSVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("monitors", self.monitors.into_value()), ("path", self.path.into_value()), ("user", self.user.into_value()), ("secretFile", self.secret_file.into_value()), ("secretRef", self.secret_ref.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<CephFSVolumeSource> for Val<CephFSVolumeSource> {
    fn from(x: CephFSVolumeSource) -> Self {
        as_val(x)
    }
}

/// CephFSVolumeSourceRef reads a CephFSVolumeSource through its fields.
pub struct CephFSVolumeSourceRef(pub Ref<CephFSVolumeSource>);

impl From<Ref<CephFSVolumeSource>> for CephFSVolumeSourceRef {
    fn from(r: Ref<CephFSVolumeSource>) -> Self {
        CephFSVolumeSourceRef(r)
    }
}

impl CephFSVolumeSourceRef {
    pub fn monitors(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("monitors")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn user(&self) -> Ref<String> {
        self.0.child("user")
    }
    pub fn secret_file(&self) -> Ref<String> {
        self.0.child("secretFile")
    }
    pub fn secret_ref(&self) -> LocalObjectReferenceRef {
        LocalObjectReferenceRef(self.0.child("secretRef"))
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// CinderVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct CinderVolumeSource {
    pub volume_id: Val<String>,
    pub fs_type: Val<String>,
    pub read_only: Val<bool>,
    pub secret_ref: Val<LocalObjectReference>,
}

impl IntoValue for CinderVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("volumeID", self.volume_id.into_value()), ("fsType", self.fs_type.into_value()), ("readOnly", self.read_only.into_value()), ("secretRef", self.secret_ref.into_value())])
    }
}

impl From<CinderVolumeSource> for Val<CinderVolumeSource> {
    fn from(x: CinderVolumeSource) -> Self {
        as_val(x)
    }
}

/// CinderVolumeSourceRef reads a CinderVolumeSource through its fields.
pub struct CinderVolumeSourceRef(pub Ref<CinderVolumeSource>);

impl From<Ref<CinderVolumeSource>> for CinderVolumeSourceRef {
    fn from(r: Ref<CinderVolumeSource>) -> Self {
        CinderVolumeSourceRef(r)
    }
}

impl CinderVolumeSourceRef {
    pub fn volume_id(&self) -> Ref<String> {
        self.0.child("volumeID")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn secret_ref(&self) -> LocalObjectReferenceRef {
        LocalObjectReferenceRef(self.0.child("secretRef"))
    }
}

/// ClientIPConfig is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ClientIPConfig {
    pub timeout_seconds: Val<i64>,
}

impl IntoValue for ClientIPConfig {
    fn into_value(self) -> Value {
        fields(vec![("timeoutSeconds", self.timeout_seconds.into_value())])
    }
}

impl From<ClientIPConfig> for Val<ClientIPConfig> {
    fn from(x: ClientIPConfig) -> Self {
        as_val(x)
    }
}

/// ClientIPConfigRef reads a ClientIPConfig through its fields.
pub struct ClientIPConfigRef(pub Ref<ClientIPConfig>);

impl From<Ref<ClientIPConfig>> for ClientIPConfigRef {
    fn from(r: Ref<ClientIPConfig>) -> Self {
        ClientIPConfigRef(r)
    }
}

impl ClientIPConfigRef {
    pub fn timeout_seconds(&self) -> Ref<i64> {
        self.0.child("timeoutSeconds")
    }
}

/// ClusterTrustBundleProjection is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ClusterTrustBundleProjection {
    pub name: Val<String>,
    pub signer_name: Val<String>,
    pub label_selector: Val<LabelSelector>,
    pub optional: Val<bool>,
    pub path: Val<String>,
    pub user: Val<i64>,
}

impl IntoValue for ClusterTrustBundleProjection {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("signerName", self.signer_name.into_value()), ("labelSelector", self.label_selector.into_value()), ("optional", self.optional.into_value()), ("path", self.path.into_value()), ("user", self.user.into_value())])
    }
}

impl From<ClusterTrustBundleProjection> for Val<ClusterTrustBundleProjection> {
    fn from(x: ClusterTrustBundleProjection) -> Self {
        as_val(x)
    }
}

/// ClusterTrustBundleProjectionRef reads a ClusterTrustBundleProjection through its fields.
pub struct ClusterTrustBundleProjectionRef(pub Ref<ClusterTrustBundleProjection>);

impl From<Ref<ClusterTrustBundleProjection>> for ClusterTrustBundleProjectionRef {
    fn from(r: Ref<ClusterTrustBundleProjection>) -> Self {
        ClusterTrustBundleProjectionRef(r)
    }
}

impl ClusterTrustBundleProjectionRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn signer_name(&self) -> Ref<String> {
        self.0.child("signerName")
    }
    pub fn label_selector(&self) -> LabelSelectorRef {
        LabelSelectorRef(self.0.child("labelSelector"))
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn user(&self) -> Ref<i64> {
        self.0.child("user")
    }
}

/// Condition is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Condition {
    pub r#type: Val<String>,
    pub status: Val<String>,
    pub observed_generation: Val<i64>,
    pub last_transition_time: Val<String>,
    pub reason: Val<String>,
    pub message: Val<String>,
}

impl IntoValue for Condition {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("status", self.status.into_value()), ("observedGeneration", self.observed_generation.into_value()), ("lastTransitionTime", self.last_transition_time.into_value()), ("reason", self.reason.into_value()), ("message", self.message.into_value())])
    }
}

impl From<Condition> for Val<Condition> {
    fn from(x: Condition) -> Self {
        as_val(x)
    }
}

/// ConditionRef reads a Condition through its fields.
pub struct ConditionRef(pub Ref<Condition>);

impl From<Ref<Condition>> for ConditionRef {
    fn from(r: Ref<Condition>) -> Self {
        ConditionRef(r)
    }
}

impl ConditionRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn status(&self) -> Ref<String> {
        self.0.child("status")
    }
    pub fn observed_generation(&self) -> Ref<i64> {
        self.0.child("observedGeneration")
    }
    pub fn last_transition_time(&self) -> Ref<String> {
        self.0.child("lastTransitionTime")
    }
    pub fn reason(&self) -> Ref<String> {
        self.0.child("reason")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// ConfigMap is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ConfigMap {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub metadata: Val<ObjectMeta>,
    pub immutable: Val<bool>,
    pub data: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub binary_data: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for ConfigMap {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value()), ("immutable", self.immutable.into_value()), ("data", self.data.into_value()), ("binaryData", self.binary_data.into_value())])
    }
}

impl From<ConfigMap> for Val<ConfigMap> {
    fn from(x: ConfigMap) -> Self {
        as_val(x)
    }
}

/// ConfigMapRef reads a ConfigMap through its fields.
pub struct ConfigMapRef(pub Ref<ConfigMap>);

impl From<Ref<ConfigMap>> for ConfigMapRef {
    fn from(r: Ref<ConfigMap>) -> Self {
        ConfigMapRef(r)
    }
}

impl ConfigMapRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn immutable(&self) -> Ref<bool> {
        self.0.child("immutable")
    }
    pub fn data(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("data")
    }
    pub fn binary_data(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("binaryData")
    }
}

/// ConfigMapEnvSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ConfigMapEnvSource {
    pub name: Val<String>,
    pub optional: Val<bool>,
}

impl IntoValue for ConfigMapEnvSource {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("optional", self.optional.into_value())])
    }
}

impl From<ConfigMapEnvSource> for Val<ConfigMapEnvSource> {
    fn from(x: ConfigMapEnvSource) -> Self {
        as_val(x)
    }
}

/// ConfigMapEnvSourceRef reads a ConfigMapEnvSource through its fields.
pub struct ConfigMapEnvSourceRef(pub Ref<ConfigMapEnvSource>);

impl From<Ref<ConfigMapEnvSource>> for ConfigMapEnvSourceRef {
    fn from(r: Ref<ConfigMapEnvSource>) -> Self {
        ConfigMapEnvSourceRef(r)
    }
}

impl ConfigMapEnvSourceRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
}

/// ConfigMapKeySelector is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ConfigMapKeySelector {
    pub name: Val<String>,
    pub key: Val<String>,
    pub optional: Val<bool>,
}

impl IntoValue for ConfigMapKeySelector {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("key", self.key.into_value()), ("optional", self.optional.into_value())])
    }
}

impl From<ConfigMapKeySelector> for Val<ConfigMapKeySelector> {
    fn from(x: ConfigMapKeySelector) -> Self {
        as_val(x)
    }
}

/// ConfigMapKeySelectorRef reads a ConfigMapKeySelector through its fields.
pub struct ConfigMapKeySelectorRef(pub Ref<ConfigMapKeySelector>);

impl From<Ref<ConfigMapKeySelector>> for ConfigMapKeySelectorRef {
    fn from(r: Ref<ConfigMapKeySelector>) -> Self {
        ConfigMapKeySelectorRef(r)
    }
}

impl ConfigMapKeySelectorRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
}

/// ConfigMapProjection is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ConfigMapProjection {
    pub name: Val<String>,
    pub items: Val<Vec<Val<KeyToPath>>>,
    pub optional: Val<bool>,
}

impl IntoValue for ConfigMapProjection {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("items", self.items.into_value()), ("optional", self.optional.into_value())])
    }
}

impl From<ConfigMapProjection> for Val<ConfigMapProjection> {
    fn from(x: ConfigMapProjection) -> Self {
        as_val(x)
    }
}

/// ConfigMapProjectionRef reads a ConfigMapProjection through its fields.
pub struct ConfigMapProjectionRef(pub Ref<ConfigMapProjection>);

impl From<Ref<ConfigMapProjection>> for ConfigMapProjectionRef {
    fn from(r: Ref<ConfigMapProjection>) -> Self {
        ConfigMapProjectionRef(r)
    }
}

impl ConfigMapProjectionRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn items(&self) -> Ref<Vec<Val<KeyToPath>>> {
        self.0.child("items")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
}

/// ConfigMapVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ConfigMapVolumeSource {
    pub name: Val<String>,
    pub items: Val<Vec<Val<KeyToPath>>>,
    pub default_mode: Val<i64>,
    pub optional: Val<bool>,
    pub default_user: Val<i64>,
}

impl IntoValue for ConfigMapVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("items", self.items.into_value()), ("defaultMode", self.default_mode.into_value()), ("optional", self.optional.into_value()), ("defaultUser", self.default_user.into_value())])
    }
}

impl From<ConfigMapVolumeSource> for Val<ConfigMapVolumeSource> {
    fn from(x: ConfigMapVolumeSource) -> Self {
        as_val(x)
    }
}

/// ConfigMapVolumeSourceRef reads a ConfigMapVolumeSource through its fields.
pub struct ConfigMapVolumeSourceRef(pub Ref<ConfigMapVolumeSource>);

impl From<Ref<ConfigMapVolumeSource>> for ConfigMapVolumeSourceRef {
    fn from(r: Ref<ConfigMapVolumeSource>) -> Self {
        ConfigMapVolumeSourceRef(r)
    }
}

impl ConfigMapVolumeSourceRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn items(&self) -> Ref<Vec<Val<KeyToPath>>> {
        self.0.child("items")
    }
    pub fn default_mode(&self) -> Ref<i64> {
        self.0.child("defaultMode")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
    pub fn default_user(&self) -> Ref<i64> {
        self.0.child("defaultUser")
    }
}

/// Container is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Container {
    pub name: Val<String>,
    pub image: Val<String>,
    pub command: Val<Vec<Val<String>>>,
    pub args: Val<Vec<Val<String>>>,
    pub working_dir: Val<String>,
    pub ports: Val<Vec<Val<ContainerPort>>>,
    pub env_from: Val<Vec<Val<EnvFromSource>>>,
    pub env: Val<Vec<Val<EnvVar>>>,
    pub resources: Val<ResourceRequirements>,
    pub resize_policy: Val<Vec<Val<ContainerResizePolicy>>>,
    pub restart_policy: Val<String>,
    pub restart_policy_rules: Val<Vec<Val<ContainerRestartRule>>>,
    pub volume_mounts: Val<Vec<Val<VolumeMount>>>,
    pub volume_devices: Val<Vec<Val<VolumeDevice>>>,
    pub liveness_probe: Val<Probe>,
    pub readiness_probe: Val<Probe>,
    pub startup_probe: Val<Probe>,
    pub lifecycle: Val<Lifecycle>,
    pub termination_message_path: Val<String>,
    pub termination_message_policy: Val<String>,
    pub image_pull_policy: Val<String>,
    pub security_context: Val<SecurityContext>,
    pub stdin: Val<bool>,
    pub stdin_once: Val<bool>,
    pub tty: Val<bool>,
}

impl IntoValue for Container {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("image", self.image.into_value()), ("command", self.command.into_value()), ("args", self.args.into_value()), ("workingDir", self.working_dir.into_value()), ("ports", self.ports.into_value()), ("envFrom", self.env_from.into_value()), ("env", self.env.into_value()), ("resources", self.resources.into_value()), ("resizePolicy", self.resize_policy.into_value()), ("restartPolicy", self.restart_policy.into_value()), ("restartPolicyRules", self.restart_policy_rules.into_value()), ("volumeMounts", self.volume_mounts.into_value()), ("volumeDevices", self.volume_devices.into_value()), ("livenessProbe", self.liveness_probe.into_value()), ("readinessProbe", self.readiness_probe.into_value()), ("startupProbe", self.startup_probe.into_value()), ("lifecycle", self.lifecycle.into_value()), ("terminationMessagePath", self.termination_message_path.into_value()), ("terminationMessagePolicy", self.termination_message_policy.into_value()), ("imagePullPolicy", self.image_pull_policy.into_value()), ("securityContext", self.security_context.into_value()), ("stdin", self.stdin.into_value()), ("stdinOnce", self.stdin_once.into_value()), ("tty", self.tty.into_value())])
    }
}

impl From<Container> for Val<Container> {
    fn from(x: Container) -> Self {
        as_val(x)
    }
}

/// ContainerRef reads a Container through its fields.
pub struct ContainerRef(pub Ref<Container>);

impl From<Ref<Container>> for ContainerRef {
    fn from(r: Ref<Container>) -> Self {
        ContainerRef(r)
    }
}

impl ContainerRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn image(&self) -> Ref<String> {
        self.0.child("image")
    }
    pub fn command(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("command")
    }
    pub fn args(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("args")
    }
    pub fn working_dir(&self) -> Ref<String> {
        self.0.child("workingDir")
    }
    pub fn ports(&self) -> Ref<Vec<Val<ContainerPort>>> {
        self.0.child("ports")
    }
    pub fn env_from(&self) -> Ref<Vec<Val<EnvFromSource>>> {
        self.0.child("envFrom")
    }
    pub fn env(&self) -> Ref<Vec<Val<EnvVar>>> {
        self.0.child("env")
    }
    pub fn resources(&self) -> ResourceRequirementsRef {
        ResourceRequirementsRef(self.0.child("resources"))
    }
    pub fn resize_policy(&self) -> Ref<Vec<Val<ContainerResizePolicy>>> {
        self.0.child("resizePolicy")
    }
    pub fn restart_policy(&self) -> Ref<String> {
        self.0.child("restartPolicy")
    }
    pub fn restart_policy_rules(&self) -> Ref<Vec<Val<ContainerRestartRule>>> {
        self.0.child("restartPolicyRules")
    }
    pub fn volume_mounts(&self) -> Ref<Vec<Val<VolumeMount>>> {
        self.0.child("volumeMounts")
    }
    pub fn volume_devices(&self) -> Ref<Vec<Val<VolumeDevice>>> {
        self.0.child("volumeDevices")
    }
    pub fn liveness_probe(&self) -> ProbeRef {
        ProbeRef(self.0.child("livenessProbe"))
    }
    pub fn readiness_probe(&self) -> ProbeRef {
        ProbeRef(self.0.child("readinessProbe"))
    }
    pub fn startup_probe(&self) -> ProbeRef {
        ProbeRef(self.0.child("startupProbe"))
    }
    pub fn lifecycle(&self) -> LifecycleRef {
        LifecycleRef(self.0.child("lifecycle"))
    }
    pub fn termination_message_path(&self) -> Ref<String> {
        self.0.child("terminationMessagePath")
    }
    pub fn termination_message_policy(&self) -> Ref<String> {
        self.0.child("terminationMessagePolicy")
    }
    pub fn image_pull_policy(&self) -> Ref<String> {
        self.0.child("imagePullPolicy")
    }
    pub fn security_context(&self) -> SecurityContextRef {
        SecurityContextRef(self.0.child("securityContext"))
    }
    pub fn stdin(&self) -> Ref<bool> {
        self.0.child("stdin")
    }
    pub fn stdin_once(&self) -> Ref<bool> {
        self.0.child("stdinOnce")
    }
    pub fn tty(&self) -> Ref<bool> {
        self.0.child("tty")
    }
}

/// ContainerExtendedResourceRequest is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerExtendedResourceRequest {
    pub container_name: Val<String>,
    pub resource_name: Val<String>,
    pub request_name: Val<String>,
}

impl IntoValue for ContainerExtendedResourceRequest {
    fn into_value(self) -> Value {
        fields(vec![("containerName", self.container_name.into_value()), ("resourceName", self.resource_name.into_value()), ("requestName", self.request_name.into_value())])
    }
}

impl From<ContainerExtendedResourceRequest> for Val<ContainerExtendedResourceRequest> {
    fn from(x: ContainerExtendedResourceRequest) -> Self {
        as_val(x)
    }
}

/// ContainerExtendedResourceRequestRef reads a ContainerExtendedResourceRequest through its fields.
pub struct ContainerExtendedResourceRequestRef(pub Ref<ContainerExtendedResourceRequest>);

impl From<Ref<ContainerExtendedResourceRequest>> for ContainerExtendedResourceRequestRef {
    fn from(r: Ref<ContainerExtendedResourceRequest>) -> Self {
        ContainerExtendedResourceRequestRef(r)
    }
}

impl ContainerExtendedResourceRequestRef {
    pub fn container_name(&self) -> Ref<String> {
        self.0.child("containerName")
    }
    pub fn resource_name(&self) -> Ref<String> {
        self.0.child("resourceName")
    }
    pub fn request_name(&self) -> Ref<String> {
        self.0.child("requestName")
    }
}

/// ContainerPort is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerPort {
    pub name: Val<String>,
    pub host_port: Val<i64>,
    pub container_port: Val<i64>,
    pub protocol: Val<String>,
    pub host_ip: Val<String>,
}

impl IntoValue for ContainerPort {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("hostPort", self.host_port.into_value()), ("containerPort", self.container_port.into_value()), ("protocol", self.protocol.into_value()), ("hostIP", self.host_ip.into_value())])
    }
}

impl From<ContainerPort> for Val<ContainerPort> {
    fn from(x: ContainerPort) -> Self {
        as_val(x)
    }
}

/// ContainerPortRef reads a ContainerPort through its fields.
pub struct ContainerPortRef(pub Ref<ContainerPort>);

impl From<Ref<ContainerPort>> for ContainerPortRef {
    fn from(r: Ref<ContainerPort>) -> Self {
        ContainerPortRef(r)
    }
}

impl ContainerPortRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn host_port(&self) -> Ref<i64> {
        self.0.child("hostPort")
    }
    pub fn container_port(&self) -> Ref<i64> {
        self.0.child("containerPort")
    }
    pub fn protocol(&self) -> Ref<String> {
        self.0.child("protocol")
    }
    pub fn host_ip(&self) -> Ref<String> {
        self.0.child("hostIP")
    }
}

/// ContainerResizePolicy is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerResizePolicy {
    pub resource_name: Val<String>,
    pub restart_policy: Val<String>,
}

impl IntoValue for ContainerResizePolicy {
    fn into_value(self) -> Value {
        fields(vec![("resourceName", self.resource_name.into_value()), ("restartPolicy", self.restart_policy.into_value())])
    }
}

impl From<ContainerResizePolicy> for Val<ContainerResizePolicy> {
    fn from(x: ContainerResizePolicy) -> Self {
        as_val(x)
    }
}

/// ContainerResizePolicyRef reads a ContainerResizePolicy through its fields.
pub struct ContainerResizePolicyRef(pub Ref<ContainerResizePolicy>);

impl From<Ref<ContainerResizePolicy>> for ContainerResizePolicyRef {
    fn from(r: Ref<ContainerResizePolicy>) -> Self {
        ContainerResizePolicyRef(r)
    }
}

impl ContainerResizePolicyRef {
    pub fn resource_name(&self) -> Ref<String> {
        self.0.child("resourceName")
    }
    pub fn restart_policy(&self) -> Ref<String> {
        self.0.child("restartPolicy")
    }
}

/// ContainerRestartRule is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerRestartRule {
    pub action: Val<String>,
    pub exit_codes: Val<ContainerRestartRuleOnExitCodes>,
}

impl IntoValue for ContainerRestartRule {
    fn into_value(self) -> Value {
        fields(vec![("action", self.action.into_value()), ("exitCodes", self.exit_codes.into_value())])
    }
}

impl From<ContainerRestartRule> for Val<ContainerRestartRule> {
    fn from(x: ContainerRestartRule) -> Self {
        as_val(x)
    }
}

/// ContainerRestartRuleRef reads a ContainerRestartRule through its fields.
pub struct ContainerRestartRuleRef(pub Ref<ContainerRestartRule>);

impl From<Ref<ContainerRestartRule>> for ContainerRestartRuleRef {
    fn from(r: Ref<ContainerRestartRule>) -> Self {
        ContainerRestartRuleRef(r)
    }
}

impl ContainerRestartRuleRef {
    pub fn action(&self) -> Ref<String> {
        self.0.child("action")
    }
    pub fn exit_codes(&self) -> ContainerRestartRuleOnExitCodesRef {
        ContainerRestartRuleOnExitCodesRef(self.0.child("exitCodes"))
    }
}

/// ContainerRestartRuleOnExitCodes is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerRestartRuleOnExitCodes {
    pub operator: Val<String>,
    pub values: Val<Vec<Val<i64>>>,
}

impl IntoValue for ContainerRestartRuleOnExitCodes {
    fn into_value(self) -> Value {
        fields(vec![("operator", self.operator.into_value()), ("values", self.values.into_value())])
    }
}

impl From<ContainerRestartRuleOnExitCodes> for Val<ContainerRestartRuleOnExitCodes> {
    fn from(x: ContainerRestartRuleOnExitCodes) -> Self {
        as_val(x)
    }
}

/// ContainerRestartRuleOnExitCodesRef reads a ContainerRestartRuleOnExitCodes through its fields.
pub struct ContainerRestartRuleOnExitCodesRef(pub Ref<ContainerRestartRuleOnExitCodes>);

impl From<Ref<ContainerRestartRuleOnExitCodes>> for ContainerRestartRuleOnExitCodesRef {
    fn from(r: Ref<ContainerRestartRuleOnExitCodes>) -> Self {
        ContainerRestartRuleOnExitCodesRef(r)
    }
}

impl ContainerRestartRuleOnExitCodesRef {
    pub fn operator(&self) -> Ref<String> {
        self.0.child("operator")
    }
    pub fn values(&self) -> Ref<Vec<Val<i64>>> {
        self.0.child("values")
    }
}

/// ContainerState is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerState {
    pub waiting: Val<ContainerStateWaiting>,
    pub running: Val<ContainerStateRunning>,
    pub terminated: Val<ContainerStateTerminated>,
}

impl IntoValue for ContainerState {
    fn into_value(self) -> Value {
        fields(vec![("waiting", self.waiting.into_value()), ("running", self.running.into_value()), ("terminated", self.terminated.into_value())])
    }
}

impl From<ContainerState> for Val<ContainerState> {
    fn from(x: ContainerState) -> Self {
        as_val(x)
    }
}

/// ContainerStateRef reads a ContainerState through its fields.
pub struct ContainerStateRef(pub Ref<ContainerState>);

impl From<Ref<ContainerState>> for ContainerStateRef {
    fn from(r: Ref<ContainerState>) -> Self {
        ContainerStateRef(r)
    }
}

impl ContainerStateRef {
    pub fn waiting(&self) -> ContainerStateWaitingRef {
        ContainerStateWaitingRef(self.0.child("waiting"))
    }
    pub fn running(&self) -> ContainerStateRunningRef {
        ContainerStateRunningRef(self.0.child("running"))
    }
    pub fn terminated(&self) -> ContainerStateTerminatedRef {
        ContainerStateTerminatedRef(self.0.child("terminated"))
    }
}

/// ContainerStateRunning is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerStateRunning {
    pub started_at: Val<String>,
}

impl IntoValue for ContainerStateRunning {
    fn into_value(self) -> Value {
        fields(vec![("startedAt", self.started_at.into_value())])
    }
}

impl From<ContainerStateRunning> for Val<ContainerStateRunning> {
    fn from(x: ContainerStateRunning) -> Self {
        as_val(x)
    }
}

/// ContainerStateRunningRef reads a ContainerStateRunning through its fields.
pub struct ContainerStateRunningRef(pub Ref<ContainerStateRunning>);

impl From<Ref<ContainerStateRunning>> for ContainerStateRunningRef {
    fn from(r: Ref<ContainerStateRunning>) -> Self {
        ContainerStateRunningRef(r)
    }
}

impl ContainerStateRunningRef {
    pub fn started_at(&self) -> Ref<String> {
        self.0.child("startedAt")
    }
}

/// ContainerStateTerminated is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerStateTerminated {
    pub exit_code: Val<i64>,
    pub signal: Val<i64>,
    pub reason: Val<String>,
    pub message: Val<String>,
    pub started_at: Val<String>,
    pub finished_at: Val<String>,
    pub container_id: Val<String>,
}

impl IntoValue for ContainerStateTerminated {
    fn into_value(self) -> Value {
        fields(vec![("exitCode", self.exit_code.into_value()), ("signal", self.signal.into_value()), ("reason", self.reason.into_value()), ("message", self.message.into_value()), ("startedAt", self.started_at.into_value()), ("finishedAt", self.finished_at.into_value()), ("containerID", self.container_id.into_value())])
    }
}

impl From<ContainerStateTerminated> for Val<ContainerStateTerminated> {
    fn from(x: ContainerStateTerminated) -> Self {
        as_val(x)
    }
}

/// ContainerStateTerminatedRef reads a ContainerStateTerminated through its fields.
pub struct ContainerStateTerminatedRef(pub Ref<ContainerStateTerminated>);

impl From<Ref<ContainerStateTerminated>> for ContainerStateTerminatedRef {
    fn from(r: Ref<ContainerStateTerminated>) -> Self {
        ContainerStateTerminatedRef(r)
    }
}

impl ContainerStateTerminatedRef {
    pub fn exit_code(&self) -> Ref<i64> {
        self.0.child("exitCode")
    }
    pub fn signal(&self) -> Ref<i64> {
        self.0.child("signal")
    }
    pub fn reason(&self) -> Ref<String> {
        self.0.child("reason")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
    pub fn started_at(&self) -> Ref<String> {
        self.0.child("startedAt")
    }
    pub fn finished_at(&self) -> Ref<String> {
        self.0.child("finishedAt")
    }
    pub fn container_id(&self) -> Ref<String> {
        self.0.child("containerID")
    }
}

/// ContainerStateWaiting is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerStateWaiting {
    pub reason: Val<String>,
    pub message: Val<String>,
}

impl IntoValue for ContainerStateWaiting {
    fn into_value(self) -> Value {
        fields(vec![("reason", self.reason.into_value()), ("message", self.message.into_value())])
    }
}

impl From<ContainerStateWaiting> for Val<ContainerStateWaiting> {
    fn from(x: ContainerStateWaiting) -> Self {
        as_val(x)
    }
}

/// ContainerStateWaitingRef reads a ContainerStateWaiting through its fields.
pub struct ContainerStateWaitingRef(pub Ref<ContainerStateWaiting>);

impl From<Ref<ContainerStateWaiting>> for ContainerStateWaitingRef {
    fn from(r: Ref<ContainerStateWaiting>) -> Self {
        ContainerStateWaitingRef(r)
    }
}

impl ContainerStateWaitingRef {
    pub fn reason(&self) -> Ref<String> {
        self.0.child("reason")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// ContainerStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerStatus {
    pub name: Val<String>,
    pub state: Val<ContainerState>,
    pub last_state: Val<ContainerState>,
    pub ready: Val<bool>,
    pub restart_count: Val<i64>,
    pub image: Val<String>,
    pub image_id: Val<String>,
    pub container_id: Val<String>,
    pub started: Val<bool>,
    pub allocated_resources: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub resources: Val<ResourceRequirements>,
    pub volume_mounts: Val<Vec<Val<VolumeMountStatus>>>,
    pub user: Val<ContainerUser>,
    pub allocated_resources_status: Val<Vec<Val<ResourceStatus>>>,
    pub stop_signal: Val<String>,
}

impl IntoValue for ContainerStatus {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("state", self.state.into_value()), ("lastState", self.last_state.into_value()), ("ready", self.ready.into_value()), ("restartCount", self.restart_count.into_value()), ("image", self.image.into_value()), ("imageID", self.image_id.into_value()), ("containerID", self.container_id.into_value()), ("started", self.started.into_value()), ("allocatedResources", self.allocated_resources.into_value()), ("resources", self.resources.into_value()), ("volumeMounts", self.volume_mounts.into_value()), ("user", self.user.into_value()), ("allocatedResourcesStatus", self.allocated_resources_status.into_value()), ("stopSignal", self.stop_signal.into_value())])
    }
}

impl From<ContainerStatus> for Val<ContainerStatus> {
    fn from(x: ContainerStatus) -> Self {
        as_val(x)
    }
}

/// ContainerStatusRef reads a ContainerStatus through its fields.
pub struct ContainerStatusRef(pub Ref<ContainerStatus>);

impl From<Ref<ContainerStatus>> for ContainerStatusRef {
    fn from(r: Ref<ContainerStatus>) -> Self {
        ContainerStatusRef(r)
    }
}

impl ContainerStatusRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn state(&self) -> ContainerStateRef {
        ContainerStateRef(self.0.child("state"))
    }
    pub fn last_state(&self) -> ContainerStateRef {
        ContainerStateRef(self.0.child("lastState"))
    }
    pub fn ready(&self) -> Ref<bool> {
        self.0.child("ready")
    }
    pub fn restart_count(&self) -> Ref<i64> {
        self.0.child("restartCount")
    }
    pub fn image(&self) -> Ref<String> {
        self.0.child("image")
    }
    pub fn image_id(&self) -> Ref<String> {
        self.0.child("imageID")
    }
    pub fn container_id(&self) -> Ref<String> {
        self.0.child("containerID")
    }
    pub fn started(&self) -> Ref<bool> {
        self.0.child("started")
    }
    pub fn allocated_resources(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("allocatedResources")
    }
    pub fn resources(&self) -> ResourceRequirementsRef {
        ResourceRequirementsRef(self.0.child("resources"))
    }
    pub fn volume_mounts(&self) -> Ref<Vec<Val<VolumeMountStatus>>> {
        self.0.child("volumeMounts")
    }
    pub fn user(&self) -> ContainerUserRef {
        ContainerUserRef(self.0.child("user"))
    }
    pub fn allocated_resources_status(&self) -> Ref<Vec<Val<ResourceStatus>>> {
        self.0.child("allocatedResourcesStatus")
    }
    pub fn stop_signal(&self) -> Ref<String> {
        self.0.child("stopSignal")
    }
}

/// ContainerUser is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ContainerUser {
    pub linux: Val<LinuxContainerUser>,
}

impl IntoValue for ContainerUser {
    fn into_value(self) -> Value {
        fields(vec![("linux", self.linux.into_value())])
    }
}

impl From<ContainerUser> for Val<ContainerUser> {
    fn from(x: ContainerUser) -> Self {
        as_val(x)
    }
}

/// ContainerUserRef reads a ContainerUser through its fields.
pub struct ContainerUserRef(pub Ref<ContainerUser>);

impl From<Ref<ContainerUser>> for ContainerUserRef {
    fn from(r: Ref<ContainerUser>) -> Self {
        ContainerUserRef(r)
    }
}

impl ContainerUserRef {
    pub fn linux(&self) -> LinuxContainerUserRef {
        LinuxContainerUserRef(self.0.child("linux"))
    }
}

/// Deployment is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Deployment {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub metadata: Val<ObjectMeta>,
    pub spec: Val<DeploymentSpec>,
    pub status: Val<DeploymentStatus>,
}

impl IntoValue for Deployment {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value()), ("spec", self.spec.into_value()), ("status", self.status.into_value())])
    }
}

impl From<Deployment> for Val<Deployment> {
    fn from(x: Deployment) -> Self {
        as_val(x)
    }
}

/// DeploymentRef reads a Deployment through its fields.
pub struct DeploymentRef(pub Ref<Deployment>);

impl From<Ref<Deployment>> for DeploymentRef {
    fn from(r: Ref<Deployment>) -> Self {
        DeploymentRef(r)
    }
}

impl DeploymentRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn spec(&self) -> DeploymentSpecRef {
        DeploymentSpecRef(self.0.child("spec"))
    }
    pub fn status(&self) -> DeploymentStatusRef {
        DeploymentStatusRef(self.0.child("status"))
    }
}

/// DeploymentCondition is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct DeploymentCondition {
    pub r#type: Val<String>,
    pub status: Val<String>,
    pub last_update_time: Val<String>,
    pub last_transition_time: Val<String>,
    pub reason: Val<String>,
    pub message: Val<String>,
}

impl IntoValue for DeploymentCondition {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("status", self.status.into_value()), ("lastUpdateTime", self.last_update_time.into_value()), ("lastTransitionTime", self.last_transition_time.into_value()), ("reason", self.reason.into_value()), ("message", self.message.into_value())])
    }
}

impl From<DeploymentCondition> for Val<DeploymentCondition> {
    fn from(x: DeploymentCondition) -> Self {
        as_val(x)
    }
}

/// DeploymentConditionRef reads a DeploymentCondition through its fields.
pub struct DeploymentConditionRef(pub Ref<DeploymentCondition>);

impl From<Ref<DeploymentCondition>> for DeploymentConditionRef {
    fn from(r: Ref<DeploymentCondition>) -> Self {
        DeploymentConditionRef(r)
    }
}

impl DeploymentConditionRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn status(&self) -> Ref<String> {
        self.0.child("status")
    }
    pub fn last_update_time(&self) -> Ref<String> {
        self.0.child("lastUpdateTime")
    }
    pub fn last_transition_time(&self) -> Ref<String> {
        self.0.child("lastTransitionTime")
    }
    pub fn reason(&self) -> Ref<String> {
        self.0.child("reason")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// DeploymentSpec is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct DeploymentSpec {
    pub replicas: Val<i64>,
    pub selector: Val<LabelSelector>,
    pub template: Val<PodTemplateSpec>,
    pub strategy: Val<DeploymentStrategy>,
    pub min_ready_seconds: Val<i64>,
    pub revision_history_limit: Val<i64>,
    pub paused: Val<bool>,
    pub progress_deadline_seconds: Val<i64>,
}

impl IntoValue for DeploymentSpec {
    fn into_value(self) -> Value {
        fields(vec![("replicas", self.replicas.into_value()), ("selector", self.selector.into_value()), ("template", self.template.into_value()), ("strategy", self.strategy.into_value()), ("minReadySeconds", self.min_ready_seconds.into_value()), ("revisionHistoryLimit", self.revision_history_limit.into_value()), ("paused", self.paused.into_value()), ("progressDeadlineSeconds", self.progress_deadline_seconds.into_value())])
    }
}

impl From<DeploymentSpec> for Val<DeploymentSpec> {
    fn from(x: DeploymentSpec) -> Self {
        as_val(x)
    }
}

/// DeploymentSpecRef reads a DeploymentSpec through its fields.
pub struct DeploymentSpecRef(pub Ref<DeploymentSpec>);

impl From<Ref<DeploymentSpec>> for DeploymentSpecRef {
    fn from(r: Ref<DeploymentSpec>) -> Self {
        DeploymentSpecRef(r)
    }
}

impl DeploymentSpecRef {
    pub fn replicas(&self) -> Ref<i64> {
        self.0.child("replicas")
    }
    pub fn selector(&self) -> LabelSelectorRef {
        LabelSelectorRef(self.0.child("selector"))
    }
    pub fn template(&self) -> PodTemplateSpecRef {
        PodTemplateSpecRef(self.0.child("template"))
    }
    pub fn strategy(&self) -> DeploymentStrategyRef {
        DeploymentStrategyRef(self.0.child("strategy"))
    }
    pub fn min_ready_seconds(&self) -> Ref<i64> {
        self.0.child("minReadySeconds")
    }
    pub fn revision_history_limit(&self) -> Ref<i64> {
        self.0.child("revisionHistoryLimit")
    }
    pub fn paused(&self) -> Ref<bool> {
        self.0.child("paused")
    }
    pub fn progress_deadline_seconds(&self) -> Ref<i64> {
        self.0.child("progressDeadlineSeconds")
    }
}

/// DeploymentStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct DeploymentStatus {
    pub observed_generation: Val<i64>,
    pub replicas: Val<i64>,
    pub updated_replicas: Val<i64>,
    pub ready_replicas: Val<i64>,
    pub available_replicas: Val<i64>,
    pub unavailable_replicas: Val<i64>,
    pub terminating_replicas: Val<i64>,
    pub conditions: Val<Vec<Val<DeploymentCondition>>>,
    pub collision_count: Val<i64>,
}

impl IntoValue for DeploymentStatus {
    fn into_value(self) -> Value {
        fields(vec![("observedGeneration", self.observed_generation.into_value()), ("replicas", self.replicas.into_value()), ("updatedReplicas", self.updated_replicas.into_value()), ("readyReplicas", self.ready_replicas.into_value()), ("availableReplicas", self.available_replicas.into_value()), ("unavailableReplicas", self.unavailable_replicas.into_value()), ("terminatingReplicas", self.terminating_replicas.into_value()), ("conditions", self.conditions.into_value()), ("collisionCount", self.collision_count.into_value())])
    }
}

impl From<DeploymentStatus> for Val<DeploymentStatus> {
    fn from(x: DeploymentStatus) -> Self {
        as_val(x)
    }
}

/// DeploymentStatusRef reads a DeploymentStatus through its fields.
pub struct DeploymentStatusRef(pub Ref<DeploymentStatus>);

impl From<Ref<DeploymentStatus>> for DeploymentStatusRef {
    fn from(r: Ref<DeploymentStatus>) -> Self {
        DeploymentStatusRef(r)
    }
}

impl DeploymentStatusRef {
    pub fn observed_generation(&self) -> Ref<i64> {
        self.0.child("observedGeneration")
    }
    pub fn replicas(&self) -> Ref<i64> {
        self.0.child("replicas")
    }
    pub fn updated_replicas(&self) -> Ref<i64> {
        self.0.child("updatedReplicas")
    }
    pub fn ready_replicas(&self) -> Ref<i64> {
        self.0.child("readyReplicas")
    }
    pub fn available_replicas(&self) -> Ref<i64> {
        self.0.child("availableReplicas")
    }
    pub fn unavailable_replicas(&self) -> Ref<i64> {
        self.0.child("unavailableReplicas")
    }
    pub fn terminating_replicas(&self) -> Ref<i64> {
        self.0.child("terminatingReplicas")
    }
    pub fn conditions(&self) -> Ref<Vec<Val<DeploymentCondition>>> {
        self.0.child("conditions")
    }
    pub fn collision_count(&self) -> Ref<i64> {
        self.0.child("collisionCount")
    }
}

/// DeploymentStrategy is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct DeploymentStrategy {
    pub r#type: Val<String>,
    pub rolling_update: Val<RollingUpdateDeployment>,
}

impl IntoValue for DeploymentStrategy {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("rollingUpdate", self.rolling_update.into_value())])
    }
}

impl From<DeploymentStrategy> for Val<DeploymentStrategy> {
    fn from(x: DeploymentStrategy) -> Self {
        as_val(x)
    }
}

/// DeploymentStrategyRef reads a DeploymentStrategy through its fields.
pub struct DeploymentStrategyRef(pub Ref<DeploymentStrategy>);

impl From<Ref<DeploymentStrategy>> for DeploymentStrategyRef {
    fn from(r: Ref<DeploymentStrategy>) -> Self {
        DeploymentStrategyRef(r)
    }
}

impl DeploymentStrategyRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn rolling_update(&self) -> RollingUpdateDeploymentRef {
        RollingUpdateDeploymentRef(self.0.child("rollingUpdate"))
    }
}

/// DownwardAPIProjection is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct DownwardAPIProjection {
    pub items: Val<Vec<Val<DownwardAPIVolumeFile>>>,
}

impl IntoValue for DownwardAPIProjection {
    fn into_value(self) -> Value {
        fields(vec![("items", self.items.into_value())])
    }
}

impl From<DownwardAPIProjection> for Val<DownwardAPIProjection> {
    fn from(x: DownwardAPIProjection) -> Self {
        as_val(x)
    }
}

/// DownwardAPIProjectionRef reads a DownwardAPIProjection through its fields.
pub struct DownwardAPIProjectionRef(pub Ref<DownwardAPIProjection>);

impl From<Ref<DownwardAPIProjection>> for DownwardAPIProjectionRef {
    fn from(r: Ref<DownwardAPIProjection>) -> Self {
        DownwardAPIProjectionRef(r)
    }
}

impl DownwardAPIProjectionRef {
    pub fn items(&self) -> Ref<Vec<Val<DownwardAPIVolumeFile>>> {
        self.0.child("items")
    }
}

/// DownwardAPIVolumeFile is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct DownwardAPIVolumeFile {
    pub path: Val<String>,
    pub field_ref: Val<ObjectFieldSelector>,
    pub resource_field_ref: Val<ResourceFieldSelector>,
    pub mode: Val<i64>,
    pub user: Val<i64>,
}

impl IntoValue for DownwardAPIVolumeFile {
    fn into_value(self) -> Value {
        fields(vec![("path", self.path.into_value()), ("fieldRef", self.field_ref.into_value()), ("resourceFieldRef", self.resource_field_ref.into_value()), ("mode", self.mode.into_value()), ("user", self.user.into_value())])
    }
}

impl From<DownwardAPIVolumeFile> for Val<DownwardAPIVolumeFile> {
    fn from(x: DownwardAPIVolumeFile) -> Self {
        as_val(x)
    }
}

/// DownwardAPIVolumeFileRef reads a DownwardAPIVolumeFile through its fields.
pub struct DownwardAPIVolumeFileRef(pub Ref<DownwardAPIVolumeFile>);

impl From<Ref<DownwardAPIVolumeFile>> for DownwardAPIVolumeFileRef {
    fn from(r: Ref<DownwardAPIVolumeFile>) -> Self {
        DownwardAPIVolumeFileRef(r)
    }
}

impl DownwardAPIVolumeFileRef {
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn field_ref(&self) -> ObjectFieldSelectorRef {
        ObjectFieldSelectorRef(self.0.child("fieldRef"))
    }
    pub fn resource_field_ref(&self) -> ResourceFieldSelectorRef {
        ResourceFieldSelectorRef(self.0.child("resourceFieldRef"))
    }
    pub fn mode(&self) -> Ref<i64> {
        self.0.child("mode")
    }
    pub fn user(&self) -> Ref<i64> {
        self.0.child("user")
    }
}

/// DownwardAPIVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct DownwardAPIVolumeSource {
    pub items: Val<Vec<Val<DownwardAPIVolumeFile>>>,
    pub default_mode: Val<i64>,
    pub default_user: Val<i64>,
}

impl IntoValue for DownwardAPIVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("items", self.items.into_value()), ("defaultMode", self.default_mode.into_value()), ("defaultUser", self.default_user.into_value())])
    }
}

impl From<DownwardAPIVolumeSource> for Val<DownwardAPIVolumeSource> {
    fn from(x: DownwardAPIVolumeSource) -> Self {
        as_val(x)
    }
}

/// DownwardAPIVolumeSourceRef reads a DownwardAPIVolumeSource through its fields.
pub struct DownwardAPIVolumeSourceRef(pub Ref<DownwardAPIVolumeSource>);

impl From<Ref<DownwardAPIVolumeSource>> for DownwardAPIVolumeSourceRef {
    fn from(r: Ref<DownwardAPIVolumeSource>) -> Self {
        DownwardAPIVolumeSourceRef(r)
    }
}

impl DownwardAPIVolumeSourceRef {
    pub fn items(&self) -> Ref<Vec<Val<DownwardAPIVolumeFile>>> {
        self.0.child("items")
    }
    pub fn default_mode(&self) -> Ref<i64> {
        self.0.child("defaultMode")
    }
    pub fn default_user(&self) -> Ref<i64> {
        self.0.child("defaultUser")
    }
}

/// EmptyDirVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EmptyDirVolumeSource {
    pub medium: Val<String>,
    pub size_limit: Val<String>,
    pub mode: Val<i64>,
}

impl IntoValue for EmptyDirVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("medium", self.medium.into_value()), ("sizeLimit", self.size_limit.into_value()), ("mode", self.mode.into_value())])
    }
}

impl From<EmptyDirVolumeSource> for Val<EmptyDirVolumeSource> {
    fn from(x: EmptyDirVolumeSource) -> Self {
        as_val(x)
    }
}

/// EmptyDirVolumeSourceRef reads a EmptyDirVolumeSource through its fields.
pub struct EmptyDirVolumeSourceRef(pub Ref<EmptyDirVolumeSource>);

impl From<Ref<EmptyDirVolumeSource>> for EmptyDirVolumeSourceRef {
    fn from(r: Ref<EmptyDirVolumeSource>) -> Self {
        EmptyDirVolumeSourceRef(r)
    }
}

impl EmptyDirVolumeSourceRef {
    pub fn medium(&self) -> Ref<String> {
        self.0.child("medium")
    }
    pub fn size_limit(&self) -> Ref<String> {
        self.0.child("sizeLimit")
    }
    pub fn mode(&self) -> Ref<i64> {
        self.0.child("mode")
    }
}

/// EndpointAddress is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EndpointAddress {
    pub ip: Val<String>,
    pub hostname: Val<String>,
    pub node_name: Val<String>,
    pub target_ref: Val<ObjectReference>,
}

impl IntoValue for EndpointAddress {
    fn into_value(self) -> Value {
        fields(vec![("ip", self.ip.into_value()), ("hostname", self.hostname.into_value()), ("nodeName", self.node_name.into_value()), ("targetRef", self.target_ref.into_value())])
    }
}

impl From<EndpointAddress> for Val<EndpointAddress> {
    fn from(x: EndpointAddress) -> Self {
        as_val(x)
    }
}

/// EndpointAddressRef reads a EndpointAddress through its fields.
pub struct EndpointAddressRef(pub Ref<EndpointAddress>);

impl From<Ref<EndpointAddress>> for EndpointAddressRef {
    fn from(r: Ref<EndpointAddress>) -> Self {
        EndpointAddressRef(r)
    }
}

impl EndpointAddressRef {
    pub fn ip(&self) -> Ref<String> {
        self.0.child("ip")
    }
    pub fn hostname(&self) -> Ref<String> {
        self.0.child("hostname")
    }
    pub fn node_name(&self) -> Ref<String> {
        self.0.child("nodeName")
    }
    pub fn target_ref(&self) -> ObjectReferenceRef {
        ObjectReferenceRef(self.0.child("targetRef"))
    }
}

/// EndpointPort is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EndpointPort {
    pub name: Val<String>,
    pub port: Val<i64>,
    pub protocol: Val<String>,
    pub app_protocol: Val<String>,
}

impl IntoValue for EndpointPort {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("port", self.port.into_value()), ("protocol", self.protocol.into_value()), ("appProtocol", self.app_protocol.into_value())])
    }
}

impl From<EndpointPort> for Val<EndpointPort> {
    fn from(x: EndpointPort) -> Self {
        as_val(x)
    }
}

/// EndpointPortRef reads a EndpointPort through its fields.
pub struct EndpointPortRef(pub Ref<EndpointPort>);

impl From<Ref<EndpointPort>> for EndpointPortRef {
    fn from(r: Ref<EndpointPort>) -> Self {
        EndpointPortRef(r)
    }
}

impl EndpointPortRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn port(&self) -> Ref<i64> {
        self.0.child("port")
    }
    pub fn protocol(&self) -> Ref<String> {
        self.0.child("protocol")
    }
    pub fn app_protocol(&self) -> Ref<String> {
        self.0.child("appProtocol")
    }
}

/// EndpointSubset is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EndpointSubset {
    pub addresses: Val<Vec<Val<EndpointAddress>>>,
    pub not_ready_addresses: Val<Vec<Val<EndpointAddress>>>,
    pub ports: Val<Vec<Val<EndpointPort>>>,
}

impl IntoValue for EndpointSubset {
    fn into_value(self) -> Value {
        fields(vec![("addresses", self.addresses.into_value()), ("notReadyAddresses", self.not_ready_addresses.into_value()), ("ports", self.ports.into_value())])
    }
}

impl From<EndpointSubset> for Val<EndpointSubset> {
    fn from(x: EndpointSubset) -> Self {
        as_val(x)
    }
}

/// EndpointSubsetRef reads a EndpointSubset through its fields.
pub struct EndpointSubsetRef(pub Ref<EndpointSubset>);

impl From<Ref<EndpointSubset>> for EndpointSubsetRef {
    fn from(r: Ref<EndpointSubset>) -> Self {
        EndpointSubsetRef(r)
    }
}

impl EndpointSubsetRef {
    pub fn addresses(&self) -> Ref<Vec<Val<EndpointAddress>>> {
        self.0.child("addresses")
    }
    pub fn not_ready_addresses(&self) -> Ref<Vec<Val<EndpointAddress>>> {
        self.0.child("notReadyAddresses")
    }
    pub fn ports(&self) -> Ref<Vec<Val<EndpointPort>>> {
        self.0.child("ports")
    }
}

/// Endpoints is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Endpoints {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub metadata: Val<ObjectMeta>,
    pub subsets: Val<Vec<Val<EndpointSubset>>>,
}

impl IntoValue for Endpoints {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value()), ("subsets", self.subsets.into_value())])
    }
}

impl From<Endpoints> for Val<Endpoints> {
    fn from(x: Endpoints) -> Self {
        as_val(x)
    }
}

/// EndpointsRef reads a Endpoints through its fields.
pub struct EndpointsRef(pub Ref<Endpoints>);

impl From<Ref<Endpoints>> for EndpointsRef {
    fn from(r: Ref<Endpoints>) -> Self {
        EndpointsRef(r)
    }
}

impl EndpointsRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn subsets(&self) -> Ref<Vec<Val<EndpointSubset>>> {
        self.0.child("subsets")
    }
}

/// EnvFromSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EnvFromSource {
    pub prefix: Val<String>,
    pub config_map_ref: Val<ConfigMapEnvSource>,
    pub secret_ref: Val<SecretEnvSource>,
}

impl IntoValue for EnvFromSource {
    fn into_value(self) -> Value {
        fields(vec![("prefix", self.prefix.into_value()), ("configMapRef", self.config_map_ref.into_value()), ("secretRef", self.secret_ref.into_value())])
    }
}

impl From<EnvFromSource> for Val<EnvFromSource> {
    fn from(x: EnvFromSource) -> Self {
        as_val(x)
    }
}

/// EnvFromSourceRef reads a EnvFromSource through its fields.
pub struct EnvFromSourceRef(pub Ref<EnvFromSource>);

impl From<Ref<EnvFromSource>> for EnvFromSourceRef {
    fn from(r: Ref<EnvFromSource>) -> Self {
        EnvFromSourceRef(r)
    }
}

impl EnvFromSourceRef {
    pub fn prefix(&self) -> Ref<String> {
        self.0.child("prefix")
    }
    pub fn config_map_ref(&self) -> ConfigMapEnvSourceRef {
        ConfigMapEnvSourceRef(self.0.child("configMapRef"))
    }
    pub fn secret_ref(&self) -> SecretEnvSourceRef {
        SecretEnvSourceRef(self.0.child("secretRef"))
    }
}

/// EnvVar is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EnvVar {
    pub name: Val<String>,
    pub value: Val<String>,
    pub value_from: Val<EnvVarSource>,
}

impl IntoValue for EnvVar {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("value", self.value.into_value()), ("valueFrom", self.value_from.into_value())])
    }
}

impl From<EnvVar> for Val<EnvVar> {
    fn from(x: EnvVar) -> Self {
        as_val(x)
    }
}

/// EnvVarRef reads a EnvVar through its fields.
pub struct EnvVarRef(pub Ref<EnvVar>);

impl From<Ref<EnvVar>> for EnvVarRef {
    fn from(r: Ref<EnvVar>) -> Self {
        EnvVarRef(r)
    }
}

impl EnvVarRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn value(&self) -> Ref<String> {
        self.0.child("value")
    }
    pub fn value_from(&self) -> EnvVarSourceRef {
        EnvVarSourceRef(self.0.child("valueFrom"))
    }
}

/// EnvVarSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EnvVarSource {
    pub field_ref: Val<ObjectFieldSelector>,
    pub resource_field_ref: Val<ResourceFieldSelector>,
    pub config_map_key_ref: Val<ConfigMapKeySelector>,
    pub secret_key_ref: Val<SecretKeySelector>,
    pub file_key_ref: Val<FileKeySelector>,
}

impl IntoValue for EnvVarSource {
    fn into_value(self) -> Value {
        fields(vec![("fieldRef", self.field_ref.into_value()), ("resourceFieldRef", self.resource_field_ref.into_value()), ("configMapKeyRef", self.config_map_key_ref.into_value()), ("secretKeyRef", self.secret_key_ref.into_value()), ("fileKeyRef", self.file_key_ref.into_value())])
    }
}

impl From<EnvVarSource> for Val<EnvVarSource> {
    fn from(x: EnvVarSource) -> Self {
        as_val(x)
    }
}

/// EnvVarSourceRef reads a EnvVarSource through its fields.
pub struct EnvVarSourceRef(pub Ref<EnvVarSource>);

impl From<Ref<EnvVarSource>> for EnvVarSourceRef {
    fn from(r: Ref<EnvVarSource>) -> Self {
        EnvVarSourceRef(r)
    }
}

impl EnvVarSourceRef {
    pub fn field_ref(&self) -> ObjectFieldSelectorRef {
        ObjectFieldSelectorRef(self.0.child("fieldRef"))
    }
    pub fn resource_field_ref(&self) -> ResourceFieldSelectorRef {
        ResourceFieldSelectorRef(self.0.child("resourceFieldRef"))
    }
    pub fn config_map_key_ref(&self) -> ConfigMapKeySelectorRef {
        ConfigMapKeySelectorRef(self.0.child("configMapKeyRef"))
    }
    pub fn secret_key_ref(&self) -> SecretKeySelectorRef {
        SecretKeySelectorRef(self.0.child("secretKeyRef"))
    }
    pub fn file_key_ref(&self) -> FileKeySelectorRef {
        FileKeySelectorRef(self.0.child("fileKeyRef"))
    }
}

/// EphemeralContainer is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EphemeralContainer {
    pub name: Val<String>,
    pub image: Val<String>,
    pub command: Val<Vec<Val<String>>>,
    pub args: Val<Vec<Val<String>>>,
    pub working_dir: Val<String>,
    pub ports: Val<Vec<Val<ContainerPort>>>,
    pub env_from: Val<Vec<Val<EnvFromSource>>>,
    pub env: Val<Vec<Val<EnvVar>>>,
    pub resources: Val<ResourceRequirements>,
    pub resize_policy: Val<Vec<Val<ContainerResizePolicy>>>,
    pub restart_policy: Val<String>,
    pub restart_policy_rules: Val<Vec<Val<ContainerRestartRule>>>,
    pub volume_mounts: Val<Vec<Val<VolumeMount>>>,
    pub volume_devices: Val<Vec<Val<VolumeDevice>>>,
    pub liveness_probe: Val<Probe>,
    pub readiness_probe: Val<Probe>,
    pub startup_probe: Val<Probe>,
    pub lifecycle: Val<Lifecycle>,
    pub termination_message_path: Val<String>,
    pub termination_message_policy: Val<String>,
    pub image_pull_policy: Val<String>,
    pub security_context: Val<SecurityContext>,
    pub stdin: Val<bool>,
    pub stdin_once: Val<bool>,
    pub tty: Val<bool>,
    pub target_container_name: Val<String>,
}

impl IntoValue for EphemeralContainer {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("image", self.image.into_value()), ("command", self.command.into_value()), ("args", self.args.into_value()), ("workingDir", self.working_dir.into_value()), ("ports", self.ports.into_value()), ("envFrom", self.env_from.into_value()), ("env", self.env.into_value()), ("resources", self.resources.into_value()), ("resizePolicy", self.resize_policy.into_value()), ("restartPolicy", self.restart_policy.into_value()), ("restartPolicyRules", self.restart_policy_rules.into_value()), ("volumeMounts", self.volume_mounts.into_value()), ("volumeDevices", self.volume_devices.into_value()), ("livenessProbe", self.liveness_probe.into_value()), ("readinessProbe", self.readiness_probe.into_value()), ("startupProbe", self.startup_probe.into_value()), ("lifecycle", self.lifecycle.into_value()), ("terminationMessagePath", self.termination_message_path.into_value()), ("terminationMessagePolicy", self.termination_message_policy.into_value()), ("imagePullPolicy", self.image_pull_policy.into_value()), ("securityContext", self.security_context.into_value()), ("stdin", self.stdin.into_value()), ("stdinOnce", self.stdin_once.into_value()), ("tty", self.tty.into_value()), ("targetContainerName", self.target_container_name.into_value())])
    }
}

impl From<EphemeralContainer> for Val<EphemeralContainer> {
    fn from(x: EphemeralContainer) -> Self {
        as_val(x)
    }
}

/// EphemeralContainerRef reads a EphemeralContainer through its fields.
pub struct EphemeralContainerRef(pub Ref<EphemeralContainer>);

impl From<Ref<EphemeralContainer>> for EphemeralContainerRef {
    fn from(r: Ref<EphemeralContainer>) -> Self {
        EphemeralContainerRef(r)
    }
}

impl EphemeralContainerRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn image(&self) -> Ref<String> {
        self.0.child("image")
    }
    pub fn command(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("command")
    }
    pub fn args(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("args")
    }
    pub fn working_dir(&self) -> Ref<String> {
        self.0.child("workingDir")
    }
    pub fn ports(&self) -> Ref<Vec<Val<ContainerPort>>> {
        self.0.child("ports")
    }
    pub fn env_from(&self) -> Ref<Vec<Val<EnvFromSource>>> {
        self.0.child("envFrom")
    }
    pub fn env(&self) -> Ref<Vec<Val<EnvVar>>> {
        self.0.child("env")
    }
    pub fn resources(&self) -> ResourceRequirementsRef {
        ResourceRequirementsRef(self.0.child("resources"))
    }
    pub fn resize_policy(&self) -> Ref<Vec<Val<ContainerResizePolicy>>> {
        self.0.child("resizePolicy")
    }
    pub fn restart_policy(&self) -> Ref<String> {
        self.0.child("restartPolicy")
    }
    pub fn restart_policy_rules(&self) -> Ref<Vec<Val<ContainerRestartRule>>> {
        self.0.child("restartPolicyRules")
    }
    pub fn volume_mounts(&self) -> Ref<Vec<Val<VolumeMount>>> {
        self.0.child("volumeMounts")
    }
    pub fn volume_devices(&self) -> Ref<Vec<Val<VolumeDevice>>> {
        self.0.child("volumeDevices")
    }
    pub fn liveness_probe(&self) -> ProbeRef {
        ProbeRef(self.0.child("livenessProbe"))
    }
    pub fn readiness_probe(&self) -> ProbeRef {
        ProbeRef(self.0.child("readinessProbe"))
    }
    pub fn startup_probe(&self) -> ProbeRef {
        ProbeRef(self.0.child("startupProbe"))
    }
    pub fn lifecycle(&self) -> LifecycleRef {
        LifecycleRef(self.0.child("lifecycle"))
    }
    pub fn termination_message_path(&self) -> Ref<String> {
        self.0.child("terminationMessagePath")
    }
    pub fn termination_message_policy(&self) -> Ref<String> {
        self.0.child("terminationMessagePolicy")
    }
    pub fn image_pull_policy(&self) -> Ref<String> {
        self.0.child("imagePullPolicy")
    }
    pub fn security_context(&self) -> SecurityContextRef {
        SecurityContextRef(self.0.child("securityContext"))
    }
    pub fn stdin(&self) -> Ref<bool> {
        self.0.child("stdin")
    }
    pub fn stdin_once(&self) -> Ref<bool> {
        self.0.child("stdinOnce")
    }
    pub fn tty(&self) -> Ref<bool> {
        self.0.child("tty")
    }
    pub fn target_container_name(&self) -> Ref<String> {
        self.0.child("targetContainerName")
    }
}

/// EphemeralContainerCommon is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EphemeralContainerCommon {
    pub name: Val<String>,
    pub image: Val<String>,
    pub command: Val<Vec<Val<String>>>,
    pub args: Val<Vec<Val<String>>>,
    pub working_dir: Val<String>,
    pub ports: Val<Vec<Val<ContainerPort>>>,
    pub env_from: Val<Vec<Val<EnvFromSource>>>,
    pub env: Val<Vec<Val<EnvVar>>>,
    pub resources: Val<ResourceRequirements>,
    pub resize_policy: Val<Vec<Val<ContainerResizePolicy>>>,
    pub restart_policy: Val<String>,
    pub restart_policy_rules: Val<Vec<Val<ContainerRestartRule>>>,
    pub volume_mounts: Val<Vec<Val<VolumeMount>>>,
    pub volume_devices: Val<Vec<Val<VolumeDevice>>>,
    pub liveness_probe: Val<Probe>,
    pub readiness_probe: Val<Probe>,
    pub startup_probe: Val<Probe>,
    pub lifecycle: Val<Lifecycle>,
    pub termination_message_path: Val<String>,
    pub termination_message_policy: Val<String>,
    pub image_pull_policy: Val<String>,
    pub security_context: Val<SecurityContext>,
    pub stdin: Val<bool>,
    pub stdin_once: Val<bool>,
    pub tty: Val<bool>,
}

impl IntoValue for EphemeralContainerCommon {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("image", self.image.into_value()), ("command", self.command.into_value()), ("args", self.args.into_value()), ("workingDir", self.working_dir.into_value()), ("ports", self.ports.into_value()), ("envFrom", self.env_from.into_value()), ("env", self.env.into_value()), ("resources", self.resources.into_value()), ("resizePolicy", self.resize_policy.into_value()), ("restartPolicy", self.restart_policy.into_value()), ("restartPolicyRules", self.restart_policy_rules.into_value()), ("volumeMounts", self.volume_mounts.into_value()), ("volumeDevices", self.volume_devices.into_value()), ("livenessProbe", self.liveness_probe.into_value()), ("readinessProbe", self.readiness_probe.into_value()), ("startupProbe", self.startup_probe.into_value()), ("lifecycle", self.lifecycle.into_value()), ("terminationMessagePath", self.termination_message_path.into_value()), ("terminationMessagePolicy", self.termination_message_policy.into_value()), ("imagePullPolicy", self.image_pull_policy.into_value()), ("securityContext", self.security_context.into_value()), ("stdin", self.stdin.into_value()), ("stdinOnce", self.stdin_once.into_value()), ("tty", self.tty.into_value())])
    }
}

impl From<EphemeralContainerCommon> for Val<EphemeralContainerCommon> {
    fn from(x: EphemeralContainerCommon) -> Self {
        as_val(x)
    }
}

/// EphemeralContainerCommonRef reads a EphemeralContainerCommon through its fields.
pub struct EphemeralContainerCommonRef(pub Ref<EphemeralContainerCommon>);

impl From<Ref<EphemeralContainerCommon>> for EphemeralContainerCommonRef {
    fn from(r: Ref<EphemeralContainerCommon>) -> Self {
        EphemeralContainerCommonRef(r)
    }
}

impl EphemeralContainerCommonRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn image(&self) -> Ref<String> {
        self.0.child("image")
    }
    pub fn command(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("command")
    }
    pub fn args(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("args")
    }
    pub fn working_dir(&self) -> Ref<String> {
        self.0.child("workingDir")
    }
    pub fn ports(&self) -> Ref<Vec<Val<ContainerPort>>> {
        self.0.child("ports")
    }
    pub fn env_from(&self) -> Ref<Vec<Val<EnvFromSource>>> {
        self.0.child("envFrom")
    }
    pub fn env(&self) -> Ref<Vec<Val<EnvVar>>> {
        self.0.child("env")
    }
    pub fn resources(&self) -> ResourceRequirementsRef {
        ResourceRequirementsRef(self.0.child("resources"))
    }
    pub fn resize_policy(&self) -> Ref<Vec<Val<ContainerResizePolicy>>> {
        self.0.child("resizePolicy")
    }
    pub fn restart_policy(&self) -> Ref<String> {
        self.0.child("restartPolicy")
    }
    pub fn restart_policy_rules(&self) -> Ref<Vec<Val<ContainerRestartRule>>> {
        self.0.child("restartPolicyRules")
    }
    pub fn volume_mounts(&self) -> Ref<Vec<Val<VolumeMount>>> {
        self.0.child("volumeMounts")
    }
    pub fn volume_devices(&self) -> Ref<Vec<Val<VolumeDevice>>> {
        self.0.child("volumeDevices")
    }
    pub fn liveness_probe(&self) -> ProbeRef {
        ProbeRef(self.0.child("livenessProbe"))
    }
    pub fn readiness_probe(&self) -> ProbeRef {
        ProbeRef(self.0.child("readinessProbe"))
    }
    pub fn startup_probe(&self) -> ProbeRef {
        ProbeRef(self.0.child("startupProbe"))
    }
    pub fn lifecycle(&self) -> LifecycleRef {
        LifecycleRef(self.0.child("lifecycle"))
    }
    pub fn termination_message_path(&self) -> Ref<String> {
        self.0.child("terminationMessagePath")
    }
    pub fn termination_message_policy(&self) -> Ref<String> {
        self.0.child("terminationMessagePolicy")
    }
    pub fn image_pull_policy(&self) -> Ref<String> {
        self.0.child("imagePullPolicy")
    }
    pub fn security_context(&self) -> SecurityContextRef {
        SecurityContextRef(self.0.child("securityContext"))
    }
    pub fn stdin(&self) -> Ref<bool> {
        self.0.child("stdin")
    }
    pub fn stdin_once(&self) -> Ref<bool> {
        self.0.child("stdinOnce")
    }
    pub fn tty(&self) -> Ref<bool> {
        self.0.child("tty")
    }
}

/// EphemeralVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EphemeralVolumeSource {
    pub volume_claim_template: Val<PersistentVolumeClaimTemplate>,
}

impl IntoValue for EphemeralVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("volumeClaimTemplate", self.volume_claim_template.into_value())])
    }
}

impl From<EphemeralVolumeSource> for Val<EphemeralVolumeSource> {
    fn from(x: EphemeralVolumeSource) -> Self {
        as_val(x)
    }
}

/// EphemeralVolumeSourceRef reads a EphemeralVolumeSource through its fields.
pub struct EphemeralVolumeSourceRef(pub Ref<EphemeralVolumeSource>);

impl From<Ref<EphemeralVolumeSource>> for EphemeralVolumeSourceRef {
    fn from(r: Ref<EphemeralVolumeSource>) -> Self {
        EphemeralVolumeSourceRef(r)
    }
}

impl EphemeralVolumeSourceRef {
    pub fn volume_claim_template(&self) -> PersistentVolumeClaimTemplateRef {
        PersistentVolumeClaimTemplateRef(self.0.child("volumeClaimTemplate"))
    }
}

/// EvictionResponder is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct EvictionResponder {
    pub name: Val<String>,
    pub priority: Val<i64>,
}

impl IntoValue for EvictionResponder {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("priority", self.priority.into_value())])
    }
}

impl From<EvictionResponder> for Val<EvictionResponder> {
    fn from(x: EvictionResponder) -> Self {
        as_val(x)
    }
}

/// EvictionResponderRef reads a EvictionResponder through its fields.
pub struct EvictionResponderRef(pub Ref<EvictionResponder>);

impl From<Ref<EvictionResponder>> for EvictionResponderRef {
    fn from(r: Ref<EvictionResponder>) -> Self {
        EvictionResponderRef(r)
    }
}

impl EvictionResponderRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn priority(&self) -> Ref<i64> {
        self.0.child("priority")
    }
}

/// ExecAction is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ExecAction {
    pub command: Val<Vec<Val<String>>>,
}

impl IntoValue for ExecAction {
    fn into_value(self) -> Value {
        fields(vec![("command", self.command.into_value())])
    }
}

impl From<ExecAction> for Val<ExecAction> {
    fn from(x: ExecAction) -> Self {
        as_val(x)
    }
}

/// ExecActionRef reads a ExecAction through its fields.
pub struct ExecActionRef(pub Ref<ExecAction>);

impl From<Ref<ExecAction>> for ExecActionRef {
    fn from(r: Ref<ExecAction>) -> Self {
        ExecActionRef(r)
    }
}

impl ExecActionRef {
    pub fn command(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("command")
    }
}

/// FCVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct FCVolumeSource {
    pub target_ww_ns: Val<Vec<Val<String>>>,
    pub lun: Val<i64>,
    pub fs_type: Val<String>,
    pub read_only: Val<bool>,
    pub wwids: Val<Vec<Val<String>>>,
}

impl IntoValue for FCVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("targetWWNs", self.target_ww_ns.into_value()), ("lun", self.lun.into_value()), ("fsType", self.fs_type.into_value()), ("readOnly", self.read_only.into_value()), ("wwids", self.wwids.into_value())])
    }
}

impl From<FCVolumeSource> for Val<FCVolumeSource> {
    fn from(x: FCVolumeSource) -> Self {
        as_val(x)
    }
}

/// FCVolumeSourceRef reads a FCVolumeSource through its fields.
pub struct FCVolumeSourceRef(pub Ref<FCVolumeSource>);

impl From<Ref<FCVolumeSource>> for FCVolumeSourceRef {
    fn from(r: Ref<FCVolumeSource>) -> Self {
        FCVolumeSourceRef(r)
    }
}

impl FCVolumeSourceRef {
    pub fn target_ww_ns(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("targetWWNs")
    }
    pub fn lun(&self) -> Ref<i64> {
        self.0.child("lun")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn wwids(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("wwids")
    }
}

/// FieldsV1 is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct FieldsV1 {
}

impl IntoValue for FieldsV1 {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<FieldsV1> for Val<FieldsV1> {
    fn from(x: FieldsV1) -> Self {
        as_val(x)
    }
}

/// FieldsV1Ref reads a FieldsV1 through its fields.
pub struct FieldsV1Ref(pub Ref<FieldsV1>);

impl From<Ref<FieldsV1>> for FieldsV1Ref {
    fn from(r: Ref<FieldsV1>) -> Self {
        FieldsV1Ref(r)
    }
}

/// FileKeySelector is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct FileKeySelector {
    pub volume_name: Val<String>,
    pub path: Val<String>,
    pub key: Val<String>,
    pub optional: Val<bool>,
}

impl IntoValue for FileKeySelector {
    fn into_value(self) -> Value {
        fields(vec![("volumeName", self.volume_name.into_value()), ("path", self.path.into_value()), ("key", self.key.into_value()), ("optional", self.optional.into_value())])
    }
}

impl From<FileKeySelector> for Val<FileKeySelector> {
    fn from(x: FileKeySelector) -> Self {
        as_val(x)
    }
}

/// FileKeySelectorRef reads a FileKeySelector through its fields.
pub struct FileKeySelectorRef(pub Ref<FileKeySelector>);

impl From<Ref<FileKeySelector>> for FileKeySelectorRef {
    fn from(r: Ref<FileKeySelector>) -> Self {
        FileKeySelectorRef(r)
    }
}

impl FileKeySelectorRef {
    pub fn volume_name(&self) -> Ref<String> {
        self.0.child("volumeName")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
}

/// FlexVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct FlexVolumeSource {
    pub driver: Val<String>,
    pub fs_type: Val<String>,
    pub secret_ref: Val<LocalObjectReference>,
    pub read_only: Val<bool>,
    pub options: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for FlexVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("driver", self.driver.into_value()), ("fsType", self.fs_type.into_value()), ("secretRef", self.secret_ref.into_value()), ("readOnly", self.read_only.into_value()), ("options", self.options.into_value())])
    }
}

impl From<FlexVolumeSource> for Val<FlexVolumeSource> {
    fn from(x: FlexVolumeSource) -> Self {
        as_val(x)
    }
}

/// FlexVolumeSourceRef reads a FlexVolumeSource through its fields.
pub struct FlexVolumeSourceRef(pub Ref<FlexVolumeSource>);

impl From<Ref<FlexVolumeSource>> for FlexVolumeSourceRef {
    fn from(r: Ref<FlexVolumeSource>) -> Self {
        FlexVolumeSourceRef(r)
    }
}

impl FlexVolumeSourceRef {
    pub fn driver(&self) -> Ref<String> {
        self.0.child("driver")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn secret_ref(&self) -> LocalObjectReferenceRef {
        LocalObjectReferenceRef(self.0.child("secretRef"))
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn options(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("options")
    }
}

/// FlockerVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct FlockerVolumeSource {
    pub dataset_name: Val<String>,
    pub dataset_uuid: Val<String>,
}

impl IntoValue for FlockerVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("datasetName", self.dataset_name.into_value()), ("datasetUUID", self.dataset_uuid.into_value())])
    }
}

impl From<FlockerVolumeSource> for Val<FlockerVolumeSource> {
    fn from(x: FlockerVolumeSource) -> Self {
        as_val(x)
    }
}

/// FlockerVolumeSourceRef reads a FlockerVolumeSource through its fields.
pub struct FlockerVolumeSourceRef(pub Ref<FlockerVolumeSource>);

impl From<Ref<FlockerVolumeSource>> for FlockerVolumeSourceRef {
    fn from(r: Ref<FlockerVolumeSource>) -> Self {
        FlockerVolumeSourceRef(r)
    }
}

impl FlockerVolumeSourceRef {
    pub fn dataset_name(&self) -> Ref<String> {
        self.0.child("datasetName")
    }
    pub fn dataset_uuid(&self) -> Ref<String> {
        self.0.child("datasetUUID")
    }
}

/// GCEPersistentDiskVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct GCEPersistentDiskVolumeSource {
    pub pd_name: Val<String>,
    pub fs_type: Val<String>,
    pub partition: Val<i64>,
    pub read_only: Val<bool>,
}

impl IntoValue for GCEPersistentDiskVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("pdName", self.pd_name.into_value()), ("fsType", self.fs_type.into_value()), ("partition", self.partition.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<GCEPersistentDiskVolumeSource> for Val<GCEPersistentDiskVolumeSource> {
    fn from(x: GCEPersistentDiskVolumeSource) -> Self {
        as_val(x)
    }
}

/// GCEPersistentDiskVolumeSourceRef reads a GCEPersistentDiskVolumeSource through its fields.
pub struct GCEPersistentDiskVolumeSourceRef(pub Ref<GCEPersistentDiskVolumeSource>);

impl From<Ref<GCEPersistentDiskVolumeSource>> for GCEPersistentDiskVolumeSourceRef {
    fn from(r: Ref<GCEPersistentDiskVolumeSource>) -> Self {
        GCEPersistentDiskVolumeSourceRef(r)
    }
}

impl GCEPersistentDiskVolumeSourceRef {
    pub fn pd_name(&self) -> Ref<String> {
        self.0.child("pdName")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn partition(&self) -> Ref<i64> {
        self.0.child("partition")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// GRPCAction is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct GRPCAction {
    pub port: Val<i64>,
    pub service: Val<String>,
    pub mode: Val<String>,
}

impl IntoValue for GRPCAction {
    fn into_value(self) -> Value {
        fields(vec![("port", self.port.into_value()), ("service", self.service.into_value()), ("mode", self.mode.into_value())])
    }
}

impl From<GRPCAction> for Val<GRPCAction> {
    fn from(x: GRPCAction) -> Self {
        as_val(x)
    }
}

/// GRPCActionRef reads a GRPCAction through its fields.
pub struct GRPCActionRef(pub Ref<GRPCAction>);

impl From<Ref<GRPCAction>> for GRPCActionRef {
    fn from(r: Ref<GRPCAction>) -> Self {
        GRPCActionRef(r)
    }
}

impl GRPCActionRef {
    pub fn port(&self) -> Ref<i64> {
        self.0.child("port")
    }
    pub fn service(&self) -> Ref<String> {
        self.0.child("service")
    }
    pub fn mode(&self) -> Ref<String> {
        self.0.child("mode")
    }
}

/// GitRepoVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct GitRepoVolumeSource {
    pub repository: Val<String>,
    pub revision: Val<String>,
    pub directory: Val<String>,
}

impl IntoValue for GitRepoVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("repository", self.repository.into_value()), ("revision", self.revision.into_value()), ("directory", self.directory.into_value())])
    }
}

impl From<GitRepoVolumeSource> for Val<GitRepoVolumeSource> {
    fn from(x: GitRepoVolumeSource) -> Self {
        as_val(x)
    }
}

/// GitRepoVolumeSourceRef reads a GitRepoVolumeSource through its fields.
pub struct GitRepoVolumeSourceRef(pub Ref<GitRepoVolumeSource>);

impl From<Ref<GitRepoVolumeSource>> for GitRepoVolumeSourceRef {
    fn from(r: Ref<GitRepoVolumeSource>) -> Self {
        GitRepoVolumeSourceRef(r)
    }
}

impl GitRepoVolumeSourceRef {
    pub fn repository(&self) -> Ref<String> {
        self.0.child("repository")
    }
    pub fn revision(&self) -> Ref<String> {
        self.0.child("revision")
    }
    pub fn directory(&self) -> Ref<String> {
        self.0.child("directory")
    }
}

/// GlusterfsVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct GlusterfsVolumeSource {
    pub endpoints: Val<String>,
    pub path: Val<String>,
    pub read_only: Val<bool>,
}

impl IntoValue for GlusterfsVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("endpoints", self.endpoints.into_value()), ("path", self.path.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<GlusterfsVolumeSource> for Val<GlusterfsVolumeSource> {
    fn from(x: GlusterfsVolumeSource) -> Self {
        as_val(x)
    }
}

/// GlusterfsVolumeSourceRef reads a GlusterfsVolumeSource through its fields.
pub struct GlusterfsVolumeSourceRef(pub Ref<GlusterfsVolumeSource>);

impl From<Ref<GlusterfsVolumeSource>> for GlusterfsVolumeSourceRef {
    fn from(r: Ref<GlusterfsVolumeSource>) -> Self {
        GlusterfsVolumeSourceRef(r)
    }
}

impl GlusterfsVolumeSourceRef {
    pub fn endpoints(&self) -> Ref<String> {
        self.0.child("endpoints")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// HTTPGetAction is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct HTTPGetAction {
    pub path: Val<String>,
    pub port: Val<IntOrString>,
    pub host: Val<String>,
    pub scheme: Val<String>,
    pub http_headers: Val<Vec<Val<HTTPHeader>>>,
    pub protocol: Val<String>,
}

impl IntoValue for HTTPGetAction {
    fn into_value(self) -> Value {
        fields(vec![("path", self.path.into_value()), ("port", self.port.into_value()), ("host", self.host.into_value()), ("scheme", self.scheme.into_value()), ("httpHeaders", self.http_headers.into_value()), ("protocol", self.protocol.into_value())])
    }
}

impl From<HTTPGetAction> for Val<HTTPGetAction> {
    fn from(x: HTTPGetAction) -> Self {
        as_val(x)
    }
}

/// HTTPGetActionRef reads a HTTPGetAction through its fields.
pub struct HTTPGetActionRef(pub Ref<HTTPGetAction>);

impl From<Ref<HTTPGetAction>> for HTTPGetActionRef {
    fn from(r: Ref<HTTPGetAction>) -> Self {
        HTTPGetActionRef(r)
    }
}

impl HTTPGetActionRef {
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn port(&self) -> Ref<IntOrString> {
        self.0.child("port")
    }
    pub fn host(&self) -> Ref<String> {
        self.0.child("host")
    }
    pub fn scheme(&self) -> Ref<String> {
        self.0.child("scheme")
    }
    pub fn http_headers(&self) -> Ref<Vec<Val<HTTPHeader>>> {
        self.0.child("httpHeaders")
    }
    pub fn protocol(&self) -> Ref<String> {
        self.0.child("protocol")
    }
}

/// HTTPHeader is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct HTTPHeader {
    pub name: Val<String>,
    pub value: Val<String>,
}

impl IntoValue for HTTPHeader {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("value", self.value.into_value())])
    }
}

impl From<HTTPHeader> for Val<HTTPHeader> {
    fn from(x: HTTPHeader) -> Self {
        as_val(x)
    }
}

/// HTTPHeaderRef reads a HTTPHeader through its fields.
pub struct HTTPHeaderRef(pub Ref<HTTPHeader>);

impl From<Ref<HTTPHeader>> for HTTPHeaderRef {
    fn from(r: Ref<HTTPHeader>) -> Self {
        HTTPHeaderRef(r)
    }
}

impl HTTPHeaderRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn value(&self) -> Ref<String> {
        self.0.child("value")
    }
}

/// HostAlias is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct HostAlias {
    pub ip: Val<String>,
    pub hostnames: Val<Vec<Val<String>>>,
}

impl IntoValue for HostAlias {
    fn into_value(self) -> Value {
        fields(vec![("ip", self.ip.into_value()), ("hostnames", self.hostnames.into_value())])
    }
}

impl From<HostAlias> for Val<HostAlias> {
    fn from(x: HostAlias) -> Self {
        as_val(x)
    }
}

/// HostAliasRef reads a HostAlias through its fields.
pub struct HostAliasRef(pub Ref<HostAlias>);

impl From<Ref<HostAlias>> for HostAliasRef {
    fn from(r: Ref<HostAlias>) -> Self {
        HostAliasRef(r)
    }
}

impl HostAliasRef {
    pub fn ip(&self) -> Ref<String> {
        self.0.child("ip")
    }
    pub fn hostnames(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("hostnames")
    }
}

/// HostIP is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct HostIP {
    pub ip: Val<String>,
}

impl IntoValue for HostIP {
    fn into_value(self) -> Value {
        fields(vec![("ip", self.ip.into_value())])
    }
}

impl From<HostIP> for Val<HostIP> {
    fn from(x: HostIP) -> Self {
        as_val(x)
    }
}

/// HostIPRef reads a HostIP through its fields.
pub struct HostIPRef(pub Ref<HostIP>);

impl From<Ref<HostIP>> for HostIPRef {
    fn from(r: Ref<HostIP>) -> Self {
        HostIPRef(r)
    }
}

impl HostIPRef {
    pub fn ip(&self) -> Ref<String> {
        self.0.child("ip")
    }
}

/// HostPathVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct HostPathVolumeSource {
    pub path: Val<String>,
    pub r#type: Val<String>,
}

impl IntoValue for HostPathVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("path", self.path.into_value()), ("type", self.r#type.into_value())])
    }
}

impl From<HostPathVolumeSource> for Val<HostPathVolumeSource> {
    fn from(x: HostPathVolumeSource) -> Self {
        as_val(x)
    }
}

/// HostPathVolumeSourceRef reads a HostPathVolumeSource through its fields.
pub struct HostPathVolumeSourceRef(pub Ref<HostPathVolumeSource>);

impl From<Ref<HostPathVolumeSource>> for HostPathVolumeSourceRef {
    fn from(r: Ref<HostPathVolumeSource>) -> Self {
        HostPathVolumeSourceRef(r)
    }
}

impl HostPathVolumeSourceRef {
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
}

/// ISCSIVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ISCSIVolumeSource {
    pub target_portal: Val<String>,
    pub iqn: Val<String>,
    pub lun: Val<i64>,
    pub iscsi_interface: Val<String>,
    pub fs_type: Val<String>,
    pub read_only: Val<bool>,
    pub portals: Val<Vec<Val<String>>>,
    pub chap_auth_discovery: Val<bool>,
    pub chap_auth_session: Val<bool>,
    pub secret_ref: Val<LocalObjectReference>,
    pub initiator_name: Val<String>,
}

impl IntoValue for ISCSIVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("targetPortal", self.target_portal.into_value()), ("iqn", self.iqn.into_value()), ("lun", self.lun.into_value()), ("iscsiInterface", self.iscsi_interface.into_value()), ("fsType", self.fs_type.into_value()), ("readOnly", self.read_only.into_value()), ("portals", self.portals.into_value()), ("chapAuthDiscovery", self.chap_auth_discovery.into_value()), ("chapAuthSession", self.chap_auth_session.into_value()), ("secretRef", self.secret_ref.into_value()), ("initiatorName", self.initiator_name.into_value())])
    }
}

impl From<ISCSIVolumeSource> for Val<ISCSIVolumeSource> {
    fn from(x: ISCSIVolumeSource) -> Self {
        as_val(x)
    }
}

/// ISCSIVolumeSourceRef reads a ISCSIVolumeSource through its fields.
pub struct ISCSIVolumeSourceRef(pub Ref<ISCSIVolumeSource>);

impl From<Ref<ISCSIVolumeSource>> for ISCSIVolumeSourceRef {
    fn from(r: Ref<ISCSIVolumeSource>) -> Self {
        ISCSIVolumeSourceRef(r)
    }
}

impl ISCSIVolumeSourceRef {
    pub fn target_portal(&self) -> Ref<String> {
        self.0.child("targetPortal")
    }
    pub fn iqn(&self) -> Ref<String> {
        self.0.child("iqn")
    }
    pub fn lun(&self) -> Ref<i64> {
        self.0.child("lun")
    }
    pub fn iscsi_interface(&self) -> Ref<String> {
        self.0.child("iscsiInterface")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn portals(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("portals")
    }
    pub fn chap_auth_discovery(&self) -> Ref<bool> {
        self.0.child("chapAuthDiscovery")
    }
    pub fn chap_auth_session(&self) -> Ref<bool> {
        self.0.child("chapAuthSession")
    }
    pub fn secret_ref(&self) -> LocalObjectReferenceRef {
        LocalObjectReferenceRef(self.0.child("secretRef"))
    }
    pub fn initiator_name(&self) -> Ref<String> {
        self.0.child("initiatorName")
    }
}

/// ImageVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ImageVolumeSource {
    pub reference: Val<String>,
    pub pull_policy: Val<String>,
}

impl IntoValue for ImageVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("reference", self.reference.into_value()), ("pullPolicy", self.pull_policy.into_value())])
    }
}

impl From<ImageVolumeSource> for Val<ImageVolumeSource> {
    fn from(x: ImageVolumeSource) -> Self {
        as_val(x)
    }
}

/// ImageVolumeSourceRef reads a ImageVolumeSource through its fields.
pub struct ImageVolumeSourceRef(pub Ref<ImageVolumeSource>);

impl From<Ref<ImageVolumeSource>> for ImageVolumeSourceRef {
    fn from(r: Ref<ImageVolumeSource>) -> Self {
        ImageVolumeSourceRef(r)
    }
}

impl ImageVolumeSourceRef {
    pub fn reference(&self) -> Ref<String> {
        self.0.child("reference")
    }
    pub fn pull_policy(&self) -> Ref<String> {
        self.0.child("pullPolicy")
    }
}

/// ImageVolumeStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ImageVolumeStatus {
    pub image_ref: Val<String>,
}

impl IntoValue for ImageVolumeStatus {
    fn into_value(self) -> Value {
        fields(vec![("imageRef", self.image_ref.into_value())])
    }
}

impl From<ImageVolumeStatus> for Val<ImageVolumeStatus> {
    fn from(x: ImageVolumeStatus) -> Self {
        as_val(x)
    }
}

/// ImageVolumeStatusRef reads a ImageVolumeStatus through its fields.
pub struct ImageVolumeStatusRef(pub Ref<ImageVolumeStatus>);

impl From<Ref<ImageVolumeStatus>> for ImageVolumeStatusRef {
    fn from(r: Ref<ImageVolumeStatus>) -> Self {
        ImageVolumeStatusRef(r)
    }
}

impl ImageVolumeStatusRef {
    pub fn image_ref(&self) -> Ref<String> {
        self.0.child("imageRef")
    }
}

/// Job is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Job {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub metadata: Val<ObjectMeta>,
    pub spec: Val<JobSpec>,
    pub status: Val<JobStatus>,
}

impl IntoValue for Job {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value()), ("spec", self.spec.into_value()), ("status", self.status.into_value())])
    }
}

impl From<Job> for Val<Job> {
    fn from(x: Job) -> Self {
        as_val(x)
    }
}

/// JobRef reads a Job through its fields.
pub struct JobRef(pub Ref<Job>);

impl From<Ref<Job>> for JobRef {
    fn from(r: Ref<Job>) -> Self {
        JobRef(r)
    }
}

impl JobRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn spec(&self) -> JobSpecRef {
        JobSpecRef(self.0.child("spec"))
    }
    pub fn status(&self) -> JobStatusRef {
        JobStatusRef(self.0.child("status"))
    }
}

/// JobCondition is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct JobCondition {
    pub r#type: Val<String>,
    pub status: Val<String>,
    pub last_probe_time: Val<String>,
    pub last_transition_time: Val<String>,
    pub reason: Val<String>,
    pub message: Val<String>,
}

impl IntoValue for JobCondition {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("status", self.status.into_value()), ("lastProbeTime", self.last_probe_time.into_value()), ("lastTransitionTime", self.last_transition_time.into_value()), ("reason", self.reason.into_value()), ("message", self.message.into_value())])
    }
}

impl From<JobCondition> for Val<JobCondition> {
    fn from(x: JobCondition) -> Self {
        as_val(x)
    }
}

/// JobConditionRef reads a JobCondition through its fields.
pub struct JobConditionRef(pub Ref<JobCondition>);

impl From<Ref<JobCondition>> for JobConditionRef {
    fn from(r: Ref<JobCondition>) -> Self {
        JobConditionRef(r)
    }
}

impl JobConditionRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn status(&self) -> Ref<String> {
        self.0.child("status")
    }
    pub fn last_probe_time(&self) -> Ref<String> {
        self.0.child("lastProbeTime")
    }
    pub fn last_transition_time(&self) -> Ref<String> {
        self.0.child("lastTransitionTime")
    }
    pub fn reason(&self) -> Ref<String> {
        self.0.child("reason")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// JobSchedulingConfiguration is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct JobSchedulingConfiguration {
    pub scheduling_policy: Val<WorkloadPodGroupSchedulingPolicy>,
    pub scheduling_constraints: Val<WorkloadPodGroupSchedulingConstraints>,
    pub disruption_mode: Val<WorkloadPodGroupDisruptionMode>,
    pub resource_claims: Val<Vec<Val<WorkloadPodGroupResourceClaim>>>,
}

impl IntoValue for JobSchedulingConfiguration {
    fn into_value(self) -> Value {
        fields(vec![("schedulingPolicy", self.scheduling_policy.into_value()), ("schedulingConstraints", self.scheduling_constraints.into_value()), ("disruptionMode", self.disruption_mode.into_value()), ("resourceClaims", self.resource_claims.into_value())])
    }
}

impl From<JobSchedulingConfiguration> for Val<JobSchedulingConfiguration> {
    fn from(x: JobSchedulingConfiguration) -> Self {
        as_val(x)
    }
}

/// JobSchedulingConfigurationRef reads a JobSchedulingConfiguration through its fields.
pub struct JobSchedulingConfigurationRef(pub Ref<JobSchedulingConfiguration>);

impl From<Ref<JobSchedulingConfiguration>> for JobSchedulingConfigurationRef {
    fn from(r: Ref<JobSchedulingConfiguration>) -> Self {
        JobSchedulingConfigurationRef(r)
    }
}

impl JobSchedulingConfigurationRef {
    pub fn scheduling_policy(&self) -> WorkloadPodGroupSchedulingPolicyRef {
        WorkloadPodGroupSchedulingPolicyRef(self.0.child("schedulingPolicy"))
    }
    pub fn scheduling_constraints(&self) -> WorkloadPodGroupSchedulingConstraintsRef {
        WorkloadPodGroupSchedulingConstraintsRef(self.0.child("schedulingConstraints"))
    }
    pub fn disruption_mode(&self) -> WorkloadPodGroupDisruptionModeRef {
        WorkloadPodGroupDisruptionModeRef(self.0.child("disruptionMode"))
    }
    pub fn resource_claims(&self) -> Ref<Vec<Val<WorkloadPodGroupResourceClaim>>> {
        self.0.child("resourceClaims")
    }
}

/// JobSpec is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct JobSpec {
    pub parallelism: Val<i64>,
    pub completions: Val<i64>,
    pub active_deadline_seconds: Val<i64>,
    pub pod_failure_policy: Val<PodFailurePolicy>,
    pub success_policy: Val<SuccessPolicy>,
    pub backoff_limit: Val<i64>,
    pub backoff_limit_per_index: Val<i64>,
    pub max_failed_indexes: Val<i64>,
    pub selector: Val<LabelSelector>,
    pub manual_selector: Val<bool>,
    pub template: Val<PodTemplateSpec>,
    pub ttl_seconds_after_finished: Val<i64>,
    pub completion_mode: Val<String>,
    pub suspend: Val<bool>,
    pub pod_replacement_policy: Val<String>,
    pub managed_by: Val<String>,
    pub scheduling: Val<JobSchedulingConfiguration>,
}

impl IntoValue for JobSpec {
    fn into_value(self) -> Value {
        fields(vec![("parallelism", self.parallelism.into_value()), ("completions", self.completions.into_value()), ("activeDeadlineSeconds", self.active_deadline_seconds.into_value()), ("podFailurePolicy", self.pod_failure_policy.into_value()), ("successPolicy", self.success_policy.into_value()), ("backoffLimit", self.backoff_limit.into_value()), ("backoffLimitPerIndex", self.backoff_limit_per_index.into_value()), ("maxFailedIndexes", self.max_failed_indexes.into_value()), ("selector", self.selector.into_value()), ("manualSelector", self.manual_selector.into_value()), ("template", self.template.into_value()), ("ttlSecondsAfterFinished", self.ttl_seconds_after_finished.into_value()), ("completionMode", self.completion_mode.into_value()), ("suspend", self.suspend.into_value()), ("podReplacementPolicy", self.pod_replacement_policy.into_value()), ("managedBy", self.managed_by.into_value()), ("scheduling", self.scheduling.into_value())])
    }
}

impl From<JobSpec> for Val<JobSpec> {
    fn from(x: JobSpec) -> Self {
        as_val(x)
    }
}

/// JobSpecRef reads a JobSpec through its fields.
pub struct JobSpecRef(pub Ref<JobSpec>);

impl From<Ref<JobSpec>> for JobSpecRef {
    fn from(r: Ref<JobSpec>) -> Self {
        JobSpecRef(r)
    }
}

impl JobSpecRef {
    pub fn parallelism(&self) -> Ref<i64> {
        self.0.child("parallelism")
    }
    pub fn completions(&self) -> Ref<i64> {
        self.0.child("completions")
    }
    pub fn active_deadline_seconds(&self) -> Ref<i64> {
        self.0.child("activeDeadlineSeconds")
    }
    pub fn pod_failure_policy(&self) -> PodFailurePolicyRef {
        PodFailurePolicyRef(self.0.child("podFailurePolicy"))
    }
    pub fn success_policy(&self) -> SuccessPolicyRef {
        SuccessPolicyRef(self.0.child("successPolicy"))
    }
    pub fn backoff_limit(&self) -> Ref<i64> {
        self.0.child("backoffLimit")
    }
    pub fn backoff_limit_per_index(&self) -> Ref<i64> {
        self.0.child("backoffLimitPerIndex")
    }
    pub fn max_failed_indexes(&self) -> Ref<i64> {
        self.0.child("maxFailedIndexes")
    }
    pub fn selector(&self) -> LabelSelectorRef {
        LabelSelectorRef(self.0.child("selector"))
    }
    pub fn manual_selector(&self) -> Ref<bool> {
        self.0.child("manualSelector")
    }
    pub fn template(&self) -> PodTemplateSpecRef {
        PodTemplateSpecRef(self.0.child("template"))
    }
    pub fn ttl_seconds_after_finished(&self) -> Ref<i64> {
        self.0.child("ttlSecondsAfterFinished")
    }
    pub fn completion_mode(&self) -> Ref<String> {
        self.0.child("completionMode")
    }
    pub fn suspend(&self) -> Ref<bool> {
        self.0.child("suspend")
    }
    pub fn pod_replacement_policy(&self) -> Ref<String> {
        self.0.child("podReplacementPolicy")
    }
    pub fn managed_by(&self) -> Ref<String> {
        self.0.child("managedBy")
    }
    pub fn scheduling(&self) -> JobSchedulingConfigurationRef {
        JobSchedulingConfigurationRef(self.0.child("scheduling"))
    }
}

/// JobStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct JobStatus {
    pub conditions: Val<Vec<Val<JobCondition>>>,
    pub start_time: Val<String>,
    pub completion_time: Val<String>,
    pub active: Val<i64>,
    pub succeeded: Val<i64>,
    pub failed: Val<i64>,
    pub terminating: Val<i64>,
    pub completed_indexes: Val<String>,
    pub failed_indexes: Val<String>,
    pub uncounted_terminated_pods: Val<UncountedTerminatedPods>,
    pub ready: Val<i64>,
}

impl IntoValue for JobStatus {
    fn into_value(self) -> Value {
        fields(vec![("conditions", self.conditions.into_value()), ("startTime", self.start_time.into_value()), ("completionTime", self.completion_time.into_value()), ("active", self.active.into_value()), ("succeeded", self.succeeded.into_value()), ("failed", self.failed.into_value()), ("terminating", self.terminating.into_value()), ("completedIndexes", self.completed_indexes.into_value()), ("failedIndexes", self.failed_indexes.into_value()), ("uncountedTerminatedPods", self.uncounted_terminated_pods.into_value()), ("ready", self.ready.into_value())])
    }
}

impl From<JobStatus> for Val<JobStatus> {
    fn from(x: JobStatus) -> Self {
        as_val(x)
    }
}

/// JobStatusRef reads a JobStatus through its fields.
pub struct JobStatusRef(pub Ref<JobStatus>);

impl From<Ref<JobStatus>> for JobStatusRef {
    fn from(r: Ref<JobStatus>) -> Self {
        JobStatusRef(r)
    }
}

impl JobStatusRef {
    pub fn conditions(&self) -> Ref<Vec<Val<JobCondition>>> {
        self.0.child("conditions")
    }
    pub fn start_time(&self) -> Ref<String> {
        self.0.child("startTime")
    }
    pub fn completion_time(&self) -> Ref<String> {
        self.0.child("completionTime")
    }
    pub fn active(&self) -> Ref<i64> {
        self.0.child("active")
    }
    pub fn succeeded(&self) -> Ref<i64> {
        self.0.child("succeeded")
    }
    pub fn failed(&self) -> Ref<i64> {
        self.0.child("failed")
    }
    pub fn terminating(&self) -> Ref<i64> {
        self.0.child("terminating")
    }
    pub fn completed_indexes(&self) -> Ref<String> {
        self.0.child("completedIndexes")
    }
    pub fn failed_indexes(&self) -> Ref<String> {
        self.0.child("failedIndexes")
    }
    pub fn uncounted_terminated_pods(&self) -> UncountedTerminatedPodsRef {
        UncountedTerminatedPodsRef(self.0.child("uncountedTerminatedPods"))
    }
    pub fn ready(&self) -> Ref<i64> {
        self.0.child("ready")
    }
}

/// KeyToPath is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct KeyToPath {
    pub key: Val<String>,
    pub path: Val<String>,
    pub mode: Val<i64>,
    pub user: Val<i64>,
}

impl IntoValue for KeyToPath {
    fn into_value(self) -> Value {
        fields(vec![("key", self.key.into_value()), ("path", self.path.into_value()), ("mode", self.mode.into_value()), ("user", self.user.into_value())])
    }
}

impl From<KeyToPath> for Val<KeyToPath> {
    fn from(x: KeyToPath) -> Self {
        as_val(x)
    }
}

/// KeyToPathRef reads a KeyToPath through its fields.
pub struct KeyToPathRef(pub Ref<KeyToPath>);

impl From<Ref<KeyToPath>> for KeyToPathRef {
    fn from(r: Ref<KeyToPath>) -> Self {
        KeyToPathRef(r)
    }
}

impl KeyToPathRef {
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn mode(&self) -> Ref<i64> {
        self.0.child("mode")
    }
    pub fn user(&self) -> Ref<i64> {
        self.0.child("user")
    }
}

/// LabelSelector is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct LabelSelector {
    pub match_labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub match_expressions: Val<Vec<Val<LabelSelectorRequirement>>>,
}

impl IntoValue for LabelSelector {
    fn into_value(self) -> Value {
        fields(vec![("matchLabels", self.match_labels.into_value()), ("matchExpressions", self.match_expressions.into_value())])
    }
}

impl From<LabelSelector> for Val<LabelSelector> {
    fn from(x: LabelSelector) -> Self {
        as_val(x)
    }
}

/// LabelSelectorRef reads a LabelSelector through its fields.
pub struct LabelSelectorRef(pub Ref<LabelSelector>);

impl From<Ref<LabelSelector>> for LabelSelectorRef {
    fn from(r: Ref<LabelSelector>) -> Self {
        LabelSelectorRef(r)
    }
}

impl LabelSelectorRef {
    pub fn match_labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("matchLabels")
    }
    pub fn match_expressions(&self) -> Ref<Vec<Val<LabelSelectorRequirement>>> {
        self.0.child("matchExpressions")
    }
}

/// LabelSelectorRequirement is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct LabelSelectorRequirement {
    pub key: Val<String>,
    pub operator: Val<String>,
    pub values: Val<Vec<Val<String>>>,
}

impl IntoValue for LabelSelectorRequirement {
    fn into_value(self) -> Value {
        fields(vec![("key", self.key.into_value()), ("operator", self.operator.into_value()), ("values", self.values.into_value())])
    }
}

impl From<LabelSelectorRequirement> for Val<LabelSelectorRequirement> {
    fn from(x: LabelSelectorRequirement) -> Self {
        as_val(x)
    }
}

/// LabelSelectorRequirementRef reads a LabelSelectorRequirement through its fields.
pub struct LabelSelectorRequirementRef(pub Ref<LabelSelectorRequirement>);

impl From<Ref<LabelSelectorRequirement>> for LabelSelectorRequirementRef {
    fn from(r: Ref<LabelSelectorRequirement>) -> Self {
        LabelSelectorRequirementRef(r)
    }
}

impl LabelSelectorRequirementRef {
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
    pub fn operator(&self) -> Ref<String> {
        self.0.child("operator")
    }
    pub fn values(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("values")
    }
}

/// Lifecycle is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Lifecycle {
    pub post_start: Val<LifecycleHandler>,
    pub pre_stop: Val<LifecycleHandler>,
    pub stop_signal: Val<String>,
}

impl IntoValue for Lifecycle {
    fn into_value(self) -> Value {
        fields(vec![("postStart", self.post_start.into_value()), ("preStop", self.pre_stop.into_value()), ("stopSignal", self.stop_signal.into_value())])
    }
}

impl From<Lifecycle> for Val<Lifecycle> {
    fn from(x: Lifecycle) -> Self {
        as_val(x)
    }
}

/// LifecycleRef reads a Lifecycle through its fields.
pub struct LifecycleRef(pub Ref<Lifecycle>);

impl From<Ref<Lifecycle>> for LifecycleRef {
    fn from(r: Ref<Lifecycle>) -> Self {
        LifecycleRef(r)
    }
}

impl LifecycleRef {
    pub fn post_start(&self) -> LifecycleHandlerRef {
        LifecycleHandlerRef(self.0.child("postStart"))
    }
    pub fn pre_stop(&self) -> LifecycleHandlerRef {
        LifecycleHandlerRef(self.0.child("preStop"))
    }
    pub fn stop_signal(&self) -> Ref<String> {
        self.0.child("stopSignal")
    }
}

/// LifecycleHandler is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct LifecycleHandler {
    pub exec: Val<ExecAction>,
    pub http_get: Val<HTTPGetAction>,
    pub tcp_socket: Val<TCPSocketAction>,
    pub sleep: Val<SleepAction>,
}

impl IntoValue for LifecycleHandler {
    fn into_value(self) -> Value {
        fields(vec![("exec", self.exec.into_value()), ("httpGet", self.http_get.into_value()), ("tcpSocket", self.tcp_socket.into_value()), ("sleep", self.sleep.into_value())])
    }
}

impl From<LifecycleHandler> for Val<LifecycleHandler> {
    fn from(x: LifecycleHandler) -> Self {
        as_val(x)
    }
}

/// LifecycleHandlerRef reads a LifecycleHandler through its fields.
pub struct LifecycleHandlerRef(pub Ref<LifecycleHandler>);

impl From<Ref<LifecycleHandler>> for LifecycleHandlerRef {
    fn from(r: Ref<LifecycleHandler>) -> Self {
        LifecycleHandlerRef(r)
    }
}

impl LifecycleHandlerRef {
    pub fn exec(&self) -> ExecActionRef {
        ExecActionRef(self.0.child("exec"))
    }
    pub fn http_get(&self) -> HTTPGetActionRef {
        HTTPGetActionRef(self.0.child("httpGet"))
    }
    pub fn tcp_socket(&self) -> TCPSocketActionRef {
        TCPSocketActionRef(self.0.child("tcpSocket"))
    }
    pub fn sleep(&self) -> SleepActionRef {
        SleepActionRef(self.0.child("sleep"))
    }
}

/// LinuxContainerUser is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct LinuxContainerUser {
    pub uid: Val<i64>,
    pub gid: Val<i64>,
    pub supplemental_groups: Val<Vec<Val<i64>>>,
}

impl IntoValue for LinuxContainerUser {
    fn into_value(self) -> Value {
        fields(vec![("uid", self.uid.into_value()), ("gid", self.gid.into_value()), ("supplementalGroups", self.supplemental_groups.into_value())])
    }
}

impl From<LinuxContainerUser> for Val<LinuxContainerUser> {
    fn from(x: LinuxContainerUser) -> Self {
        as_val(x)
    }
}

/// LinuxContainerUserRef reads a LinuxContainerUser through its fields.
pub struct LinuxContainerUserRef(pub Ref<LinuxContainerUser>);

impl From<Ref<LinuxContainerUser>> for LinuxContainerUserRef {
    fn from(r: Ref<LinuxContainerUser>) -> Self {
        LinuxContainerUserRef(r)
    }
}

impl LinuxContainerUserRef {
    pub fn uid(&self) -> Ref<i64> {
        self.0.child("uid")
    }
    pub fn gid(&self) -> Ref<i64> {
        self.0.child("gid")
    }
    pub fn supplemental_groups(&self) -> Ref<Vec<Val<i64>>> {
        self.0.child("supplementalGroups")
    }
}

/// LoadBalancerIngress is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct LoadBalancerIngress {
    pub ip: Val<String>,
    pub hostname: Val<String>,
    pub ip_mode: Val<String>,
    pub ports: Val<Vec<Val<PortStatus>>>,
}

impl IntoValue for LoadBalancerIngress {
    fn into_value(self) -> Value {
        fields(vec![("ip", self.ip.into_value()), ("hostname", self.hostname.into_value()), ("ipMode", self.ip_mode.into_value()), ("ports", self.ports.into_value())])
    }
}

impl From<LoadBalancerIngress> for Val<LoadBalancerIngress> {
    fn from(x: LoadBalancerIngress) -> Self {
        as_val(x)
    }
}

/// LoadBalancerIngressRef reads a LoadBalancerIngress through its fields.
pub struct LoadBalancerIngressRef(pub Ref<LoadBalancerIngress>);

impl From<Ref<LoadBalancerIngress>> for LoadBalancerIngressRef {
    fn from(r: Ref<LoadBalancerIngress>) -> Self {
        LoadBalancerIngressRef(r)
    }
}

impl LoadBalancerIngressRef {
    pub fn ip(&self) -> Ref<String> {
        self.0.child("ip")
    }
    pub fn hostname(&self) -> Ref<String> {
        self.0.child("hostname")
    }
    pub fn ip_mode(&self) -> Ref<String> {
        self.0.child("ipMode")
    }
    pub fn ports(&self) -> Ref<Vec<Val<PortStatus>>> {
        self.0.child("ports")
    }
}

/// LoadBalancerStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct LoadBalancerStatus {
    pub ingress: Val<Vec<Val<LoadBalancerIngress>>>,
}

impl IntoValue for LoadBalancerStatus {
    fn into_value(self) -> Value {
        fields(vec![("ingress", self.ingress.into_value())])
    }
}

impl From<LoadBalancerStatus> for Val<LoadBalancerStatus> {
    fn from(x: LoadBalancerStatus) -> Self {
        as_val(x)
    }
}

/// LoadBalancerStatusRef reads a LoadBalancerStatus through its fields.
pub struct LoadBalancerStatusRef(pub Ref<LoadBalancerStatus>);

impl From<Ref<LoadBalancerStatus>> for LoadBalancerStatusRef {
    fn from(r: Ref<LoadBalancerStatus>) -> Self {
        LoadBalancerStatusRef(r)
    }
}

impl LoadBalancerStatusRef {
    pub fn ingress(&self) -> Ref<Vec<Val<LoadBalancerIngress>>> {
        self.0.child("ingress")
    }
}

/// LocalObjectReference is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct LocalObjectReference {
    pub name: Val<String>,
}

impl IntoValue for LocalObjectReference {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value())])
    }
}

impl From<LocalObjectReference> for Val<LocalObjectReference> {
    fn from(x: LocalObjectReference) -> Self {
        as_val(x)
    }
}

/// LocalObjectReferenceRef reads a LocalObjectReference through its fields.
pub struct LocalObjectReferenceRef(pub Ref<LocalObjectReference>);

impl From<Ref<LocalObjectReference>> for LocalObjectReferenceRef {
    fn from(r: Ref<LocalObjectReference>) -> Self {
        LocalObjectReferenceRef(r)
    }
}

impl LocalObjectReferenceRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// ManagedFieldsEntry is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ManagedFieldsEntry {
    pub manager: Val<String>,
    pub operation: Val<String>,
    pub api_version: Val<String>,
    pub time: Val<String>,
    pub fields_type: Val<String>,
    pub fields_v1: Val<FieldsV1>,
    pub subresource: Val<String>,
}

impl IntoValue for ManagedFieldsEntry {
    fn into_value(self) -> Value {
        fields(vec![("manager", self.manager.into_value()), ("operation", self.operation.into_value()), ("apiVersion", self.api_version.into_value()), ("time", self.time.into_value()), ("fieldsType", self.fields_type.into_value()), ("fieldsV1", self.fields_v1.into_value()), ("subresource", self.subresource.into_value())])
    }
}

impl From<ManagedFieldsEntry> for Val<ManagedFieldsEntry> {
    fn from(x: ManagedFieldsEntry) -> Self {
        as_val(x)
    }
}

/// ManagedFieldsEntryRef reads a ManagedFieldsEntry through its fields.
pub struct ManagedFieldsEntryRef(pub Ref<ManagedFieldsEntry>);

impl From<Ref<ManagedFieldsEntry>> for ManagedFieldsEntryRef {
    fn from(r: Ref<ManagedFieldsEntry>) -> Self {
        ManagedFieldsEntryRef(r)
    }
}

impl ManagedFieldsEntryRef {
    pub fn manager(&self) -> Ref<String> {
        self.0.child("manager")
    }
    pub fn operation(&self) -> Ref<String> {
        self.0.child("operation")
    }
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn time(&self) -> Ref<String> {
        self.0.child("time")
    }
    pub fn fields_type(&self) -> Ref<String> {
        self.0.child("fieldsType")
    }
    pub fn fields_v1(&self) -> FieldsV1Ref {
        FieldsV1Ref(self.0.child("fieldsV1"))
    }
    pub fn subresource(&self) -> Ref<String> {
        self.0.child("subresource")
    }
}

/// NFSVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct NFSVolumeSource {
    pub server: Val<String>,
    pub path: Val<String>,
    pub read_only: Val<bool>,
}

impl IntoValue for NFSVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("server", self.server.into_value()), ("path", self.path.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<NFSVolumeSource> for Val<NFSVolumeSource> {
    fn from(x: NFSVolumeSource) -> Self {
        as_val(x)
    }
}

/// NFSVolumeSourceRef reads a NFSVolumeSource through its fields.
pub struct NFSVolumeSourceRef(pub Ref<NFSVolumeSource>);

impl From<Ref<NFSVolumeSource>> for NFSVolumeSourceRef {
    fn from(r: Ref<NFSVolumeSource>) -> Self {
        NFSVolumeSourceRef(r)
    }
}

impl NFSVolumeSourceRef {
    pub fn server(&self) -> Ref<String> {
        self.0.child("server")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// NodeAffinity is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct NodeAffinity {
    pub required_during_scheduling_ignored_during_execution: Val<NodeSelector>,
    pub preferred_during_scheduling_ignored_during_execution: Val<Vec<Val<PreferredSchedulingTerm>>>,
}

impl IntoValue for NodeAffinity {
    fn into_value(self) -> Value {
        fields(vec![("requiredDuringSchedulingIgnoredDuringExecution", self.required_during_scheduling_ignored_during_execution.into_value()), ("preferredDuringSchedulingIgnoredDuringExecution", self.preferred_during_scheduling_ignored_during_execution.into_value())])
    }
}

impl From<NodeAffinity> for Val<NodeAffinity> {
    fn from(x: NodeAffinity) -> Self {
        as_val(x)
    }
}

/// NodeAffinityRef reads a NodeAffinity through its fields.
pub struct NodeAffinityRef(pub Ref<NodeAffinity>);

impl From<Ref<NodeAffinity>> for NodeAffinityRef {
    fn from(r: Ref<NodeAffinity>) -> Self {
        NodeAffinityRef(r)
    }
}

impl NodeAffinityRef {
    pub fn required_during_scheduling_ignored_during_execution(&self) -> NodeSelectorRef {
        NodeSelectorRef(self.0.child("requiredDuringSchedulingIgnoredDuringExecution"))
    }
    pub fn preferred_during_scheduling_ignored_during_execution(&self) -> Ref<Vec<Val<PreferredSchedulingTerm>>> {
        self.0.child("preferredDuringSchedulingIgnoredDuringExecution")
    }
}

/// NodeAllocatableMappedResources is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct NodeAllocatableMappedResources {
    pub name: Val<String>,
    pub quantity: Val<String>,
}

impl IntoValue for NodeAllocatableMappedResources {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("quantity", self.quantity.into_value())])
    }
}

impl From<NodeAllocatableMappedResources> for Val<NodeAllocatableMappedResources> {
    fn from(x: NodeAllocatableMappedResources) -> Self {
        as_val(x)
    }
}

/// NodeAllocatableMappedResourcesRef reads a NodeAllocatableMappedResources through its fields.
pub struct NodeAllocatableMappedResourcesRef(pub Ref<NodeAllocatableMappedResources>);

impl From<Ref<NodeAllocatableMappedResources>> for NodeAllocatableMappedResourcesRef {
    fn from(r: Ref<NodeAllocatableMappedResources>) -> Self {
        NodeAllocatableMappedResourcesRef(r)
    }
}

impl NodeAllocatableMappedResourcesRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn quantity(&self) -> Ref<String> {
        self.0.child("quantity")
    }
}

/// NodeAllocatableOverheadResources is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct NodeAllocatableOverheadResources {
    pub name: Val<String>,
    pub per_pod: Val<String>,
    pub per_container: Val<String>,
}

impl IntoValue for NodeAllocatableOverheadResources {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("perPod", self.per_pod.into_value()), ("perContainer", self.per_container.into_value())])
    }
}

impl From<NodeAllocatableOverheadResources> for Val<NodeAllocatableOverheadResources> {
    fn from(x: NodeAllocatableOverheadResources) -> Self {
        as_val(x)
    }
}

/// NodeAllocatableOverheadResourcesRef reads a NodeAllocatableOverheadResources through its fields.
pub struct NodeAllocatableOverheadResourcesRef(pub Ref<NodeAllocatableOverheadResources>);

impl From<Ref<NodeAllocatableOverheadResources>> for NodeAllocatableOverheadResourcesRef {
    fn from(r: Ref<NodeAllocatableOverheadResources>) -> Self {
        NodeAllocatableOverheadResourcesRef(r)
    }
}

impl NodeAllocatableOverheadResourcesRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn per_pod(&self) -> Ref<String> {
        self.0.child("perPod")
    }
    pub fn per_container(&self) -> Ref<String> {
        self.0.child("perContainer")
    }
}

/// NodeAllocatableResourceClaimStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct NodeAllocatableResourceClaimStatus {
    pub resource_claim_name: Val<String>,
    pub containers: Val<Vec<Val<String>>>,
    pub mapping: Val<Vec<Val<NodeAllocatableMappedResources>>>,
    pub overhead: Val<Vec<Val<NodeAllocatableOverheadResources>>>,
}

impl IntoValue for NodeAllocatableResourceClaimStatus {
    fn into_value(self) -> Value {
        fields(vec![("resourceClaimName", self.resource_claim_name.into_value()), ("containers", self.containers.into_value()), ("mapping", self.mapping.into_value()), ("overhead", self.overhead.into_value())])
    }
}

impl From<NodeAllocatableResourceClaimStatus> for Val<NodeAllocatableResourceClaimStatus> {
    fn from(x: NodeAllocatableResourceClaimStatus) -> Self {
        as_val(x)
    }
}

/// NodeAllocatableResourceClaimStatusRef reads a NodeAllocatableResourceClaimStatus through its fields.
pub struct NodeAllocatableResourceClaimStatusRef(pub Ref<NodeAllocatableResourceClaimStatus>);

impl From<Ref<NodeAllocatableResourceClaimStatus>> for NodeAllocatableResourceClaimStatusRef {
    fn from(r: Ref<NodeAllocatableResourceClaimStatus>) -> Self {
        NodeAllocatableResourceClaimStatusRef(r)
    }
}

impl NodeAllocatableResourceClaimStatusRef {
    pub fn resource_claim_name(&self) -> Ref<String> {
        self.0.child("resourceClaimName")
    }
    pub fn containers(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("containers")
    }
    pub fn mapping(&self) -> Ref<Vec<Val<NodeAllocatableMappedResources>>> {
        self.0.child("mapping")
    }
    pub fn overhead(&self) -> Ref<Vec<Val<NodeAllocatableOverheadResources>>> {
        self.0.child("overhead")
    }
}

/// NodeSelector is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct NodeSelector {
    pub node_selector_terms: Val<Vec<Val<NodeSelectorTerm>>>,
}

impl IntoValue for NodeSelector {
    fn into_value(self) -> Value {
        fields(vec![("nodeSelectorTerms", self.node_selector_terms.into_value())])
    }
}

impl From<NodeSelector> for Val<NodeSelector> {
    fn from(x: NodeSelector) -> Self {
        as_val(x)
    }
}

/// NodeSelectorRef reads a NodeSelector through its fields.
pub struct NodeSelectorRef(pub Ref<NodeSelector>);

impl From<Ref<NodeSelector>> for NodeSelectorRef {
    fn from(r: Ref<NodeSelector>) -> Self {
        NodeSelectorRef(r)
    }
}

impl NodeSelectorRef {
    pub fn node_selector_terms(&self) -> Ref<Vec<Val<NodeSelectorTerm>>> {
        self.0.child("nodeSelectorTerms")
    }
}

/// NodeSelectorRequirement is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct NodeSelectorRequirement {
    pub key: Val<String>,
    pub operator: Val<String>,
    pub values: Val<Vec<Val<String>>>,
}

impl IntoValue for NodeSelectorRequirement {
    fn into_value(self) -> Value {
        fields(vec![("key", self.key.into_value()), ("operator", self.operator.into_value()), ("values", self.values.into_value())])
    }
}

impl From<NodeSelectorRequirement> for Val<NodeSelectorRequirement> {
    fn from(x: NodeSelectorRequirement) -> Self {
        as_val(x)
    }
}

/// NodeSelectorRequirementRef reads a NodeSelectorRequirement through its fields.
pub struct NodeSelectorRequirementRef(pub Ref<NodeSelectorRequirement>);

impl From<Ref<NodeSelectorRequirement>> for NodeSelectorRequirementRef {
    fn from(r: Ref<NodeSelectorRequirement>) -> Self {
        NodeSelectorRequirementRef(r)
    }
}

impl NodeSelectorRequirementRef {
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
    pub fn operator(&self) -> Ref<String> {
        self.0.child("operator")
    }
    pub fn values(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("values")
    }
}

/// NodeSelectorTerm is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct NodeSelectorTerm {
    pub match_expressions: Val<Vec<Val<NodeSelectorRequirement>>>,
    pub match_fields: Val<Vec<Val<NodeSelectorRequirement>>>,
}

impl IntoValue for NodeSelectorTerm {
    fn into_value(self) -> Value {
        fields(vec![("matchExpressions", self.match_expressions.into_value()), ("matchFields", self.match_fields.into_value())])
    }
}

impl From<NodeSelectorTerm> for Val<NodeSelectorTerm> {
    fn from(x: NodeSelectorTerm) -> Self {
        as_val(x)
    }
}

/// NodeSelectorTermRef reads a NodeSelectorTerm through its fields.
pub struct NodeSelectorTermRef(pub Ref<NodeSelectorTerm>);

impl From<Ref<NodeSelectorTerm>> for NodeSelectorTermRef {
    fn from(r: Ref<NodeSelectorTerm>) -> Self {
        NodeSelectorTermRef(r)
    }
}

impl NodeSelectorTermRef {
    pub fn match_expressions(&self) -> Ref<Vec<Val<NodeSelectorRequirement>>> {
        self.0.child("matchExpressions")
    }
    pub fn match_fields(&self) -> Ref<Vec<Val<NodeSelectorRequirement>>> {
        self.0.child("matchFields")
    }
}

/// ObjectFieldSelector is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ObjectFieldSelector {
    pub api_version: Val<String>,
    pub field_path: Val<String>,
}

impl IntoValue for ObjectFieldSelector {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("fieldPath", self.field_path.into_value())])
    }
}

impl From<ObjectFieldSelector> for Val<ObjectFieldSelector> {
    fn from(x: ObjectFieldSelector) -> Self {
        as_val(x)
    }
}

/// ObjectFieldSelectorRef reads a ObjectFieldSelector through its fields.
pub struct ObjectFieldSelectorRef(pub Ref<ObjectFieldSelector>);

impl From<Ref<ObjectFieldSelector>> for ObjectFieldSelectorRef {
    fn from(r: Ref<ObjectFieldSelector>) -> Self {
        ObjectFieldSelectorRef(r)
    }
}

impl ObjectFieldSelectorRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn field_path(&self) -> Ref<String> {
        self.0.child("fieldPath")
    }
}

/// ObjectMeta is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ObjectMeta {
    pub name: Val<String>,
    pub generate_name: Val<String>,
    pub namespace: Val<String>,
    pub self_link: Val<String>,
    pub uid: Val<String>,
    pub resource_version: Val<String>,
    pub generation: Val<i64>,
    pub creation_timestamp: Val<String>,
    pub deletion_timestamp: Val<String>,
    pub deletion_grace_period_seconds: Val<i64>,
    pub labels: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub annotations: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub owner_references: Val<Vec<Val<OwnerReference>>>,
    pub finalizers: Val<Vec<Val<String>>>,
    pub managed_fields: Val<Vec<Val<ManagedFieldsEntry>>>,
}

impl IntoValue for ObjectMeta {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("generateName", self.generate_name.into_value()), ("namespace", self.namespace.into_value()), ("selfLink", self.self_link.into_value()), ("uid", self.uid.into_value()), ("resourceVersion", self.resource_version.into_value()), ("generation", self.generation.into_value()), ("creationTimestamp", self.creation_timestamp.into_value()), ("deletionTimestamp", self.deletion_timestamp.into_value()), ("deletionGracePeriodSeconds", self.deletion_grace_period_seconds.into_value()), ("labels", self.labels.into_value()), ("annotations", self.annotations.into_value()), ("ownerReferences", self.owner_references.into_value()), ("finalizers", self.finalizers.into_value()), ("managedFields", self.managed_fields.into_value())])
    }
}

impl From<ObjectMeta> for Val<ObjectMeta> {
    fn from(x: ObjectMeta) -> Self {
        as_val(x)
    }
}

/// ObjectMetaRef reads a ObjectMeta through its fields.
pub struct ObjectMetaRef(pub Ref<ObjectMeta>);

impl From<Ref<ObjectMeta>> for ObjectMetaRef {
    fn from(r: Ref<ObjectMeta>) -> Self {
        ObjectMetaRef(r)
    }
}

impl ObjectMetaRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn generate_name(&self) -> Ref<String> {
        self.0.child("generateName")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn self_link(&self) -> Ref<String> {
        self.0.child("selfLink")
    }
    pub fn uid(&self) -> Ref<String> {
        self.0.child("uid")
    }
    pub fn resource_version(&self) -> Ref<String> {
        self.0.child("resourceVersion")
    }
    pub fn generation(&self) -> Ref<i64> {
        self.0.child("generation")
    }
    pub fn creation_timestamp(&self) -> Ref<String> {
        self.0.child("creationTimestamp")
    }
    pub fn deletion_timestamp(&self) -> Ref<String> {
        self.0.child("deletionTimestamp")
    }
    pub fn deletion_grace_period_seconds(&self) -> Ref<i64> {
        self.0.child("deletionGracePeriodSeconds")
    }
    pub fn labels(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("labels")
    }
    pub fn annotations(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("annotations")
    }
    pub fn owner_references(&self) -> Ref<Vec<Val<OwnerReference>>> {
        self.0.child("ownerReferences")
    }
    pub fn finalizers(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("finalizers")
    }
    pub fn managed_fields(&self) -> Ref<Vec<Val<ManagedFieldsEntry>>> {
        self.0.child("managedFields")
    }
}

/// ObjectReference is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ObjectReference {
    pub kind: Val<String>,
    pub namespace: Val<String>,
    pub name: Val<String>,
    pub uid: Val<String>,
    pub api_version: Val<String>,
    pub resource_version: Val<String>,
    pub field_path: Val<String>,
}

impl IntoValue for ObjectReference {
    fn into_value(self) -> Value {
        fields(vec![("kind", self.kind.into_value()), ("namespace", self.namespace.into_value()), ("name", self.name.into_value()), ("uid", self.uid.into_value()), ("apiVersion", self.api_version.into_value()), ("resourceVersion", self.resource_version.into_value()), ("fieldPath", self.field_path.into_value())])
    }
}

impl From<ObjectReference> for Val<ObjectReference> {
    fn from(x: ObjectReference) -> Self {
        as_val(x)
    }
}

/// ObjectReferenceRef reads a ObjectReference through its fields.
pub struct ObjectReferenceRef(pub Ref<ObjectReference>);

impl From<Ref<ObjectReference>> for ObjectReferenceRef {
    fn from(r: Ref<ObjectReference>) -> Self {
        ObjectReferenceRef(r)
    }
}

impl ObjectReferenceRef {
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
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
    pub fn field_path(&self) -> Ref<String> {
        self.0.child("fieldPath")
    }
}

/// OwnerReference is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct OwnerReference {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub name: Val<String>,
    pub uid: Val<String>,
    pub controller: Val<bool>,
    pub block_owner_deletion: Val<bool>,
}

impl IntoValue for OwnerReference {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("name", self.name.into_value()), ("uid", self.uid.into_value()), ("controller", self.controller.into_value()), ("blockOwnerDeletion", self.block_owner_deletion.into_value())])
    }
}

impl From<OwnerReference> for Val<OwnerReference> {
    fn from(x: OwnerReference) -> Self {
        as_val(x)
    }
}

/// OwnerReferenceRef reads a OwnerReference through its fields.
pub struct OwnerReferenceRef(pub Ref<OwnerReference>);

impl From<Ref<OwnerReference>> for OwnerReferenceRef {
    fn from(r: Ref<OwnerReference>) -> Self {
        OwnerReferenceRef(r)
    }
}

impl OwnerReferenceRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn uid(&self) -> Ref<String> {
        self.0.child("uid")
    }
    pub fn controller(&self) -> Ref<bool> {
        self.0.child("controller")
    }
    pub fn block_owner_deletion(&self) -> Ref<bool> {
        self.0.child("blockOwnerDeletion")
    }
}

/// PersistentVolumeClaimSpec is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PersistentVolumeClaimSpec {
    pub access_modes: Val<Vec<Val<String>>>,
    pub selector: Val<LabelSelector>,
    pub resources: Val<VolumeResourceRequirements>,
    pub volume_name: Val<String>,
    pub storage_class_name: Val<String>,
    pub volume_mode: Val<String>,
    pub data_source: Val<TypedLocalObjectReference>,
    pub data_source_ref: Val<TypedObjectReference>,
    pub volume_attributes_class_name: Val<String>,
}

impl IntoValue for PersistentVolumeClaimSpec {
    fn into_value(self) -> Value {
        fields(vec![("accessModes", self.access_modes.into_value()), ("selector", self.selector.into_value()), ("resources", self.resources.into_value()), ("volumeName", self.volume_name.into_value()), ("storageClassName", self.storage_class_name.into_value()), ("volumeMode", self.volume_mode.into_value()), ("dataSource", self.data_source.into_value()), ("dataSourceRef", self.data_source_ref.into_value()), ("volumeAttributesClassName", self.volume_attributes_class_name.into_value())])
    }
}

impl From<PersistentVolumeClaimSpec> for Val<PersistentVolumeClaimSpec> {
    fn from(x: PersistentVolumeClaimSpec) -> Self {
        as_val(x)
    }
}

/// PersistentVolumeClaimSpecRef reads a PersistentVolumeClaimSpec through its fields.
pub struct PersistentVolumeClaimSpecRef(pub Ref<PersistentVolumeClaimSpec>);

impl From<Ref<PersistentVolumeClaimSpec>> for PersistentVolumeClaimSpecRef {
    fn from(r: Ref<PersistentVolumeClaimSpec>) -> Self {
        PersistentVolumeClaimSpecRef(r)
    }
}

impl PersistentVolumeClaimSpecRef {
    pub fn access_modes(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("accessModes")
    }
    pub fn selector(&self) -> LabelSelectorRef {
        LabelSelectorRef(self.0.child("selector"))
    }
    pub fn resources(&self) -> VolumeResourceRequirementsRef {
        VolumeResourceRequirementsRef(self.0.child("resources"))
    }
    pub fn volume_name(&self) -> Ref<String> {
        self.0.child("volumeName")
    }
    pub fn storage_class_name(&self) -> Ref<String> {
        self.0.child("storageClassName")
    }
    pub fn volume_mode(&self) -> Ref<String> {
        self.0.child("volumeMode")
    }
    pub fn data_source(&self) -> TypedLocalObjectReferenceRef {
        TypedLocalObjectReferenceRef(self.0.child("dataSource"))
    }
    pub fn data_source_ref(&self) -> TypedObjectReferenceRef {
        TypedObjectReferenceRef(self.0.child("dataSourceRef"))
    }
    pub fn volume_attributes_class_name(&self) -> Ref<String> {
        self.0.child("volumeAttributesClassName")
    }
}

/// PersistentVolumeClaimTemplate is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PersistentVolumeClaimTemplate {
    pub metadata: Val<ObjectMeta>,
    pub spec: Val<PersistentVolumeClaimSpec>,
}

impl IntoValue for PersistentVolumeClaimTemplate {
    fn into_value(self) -> Value {
        fields(vec![("metadata", self.metadata.into_value()), ("spec", self.spec.into_value())])
    }
}

impl From<PersistentVolumeClaimTemplate> for Val<PersistentVolumeClaimTemplate> {
    fn from(x: PersistentVolumeClaimTemplate) -> Self {
        as_val(x)
    }
}

/// PersistentVolumeClaimTemplateRef reads a PersistentVolumeClaimTemplate through its fields.
pub struct PersistentVolumeClaimTemplateRef(pub Ref<PersistentVolumeClaimTemplate>);

impl From<Ref<PersistentVolumeClaimTemplate>> for PersistentVolumeClaimTemplateRef {
    fn from(r: Ref<PersistentVolumeClaimTemplate>) -> Self {
        PersistentVolumeClaimTemplateRef(r)
    }
}

impl PersistentVolumeClaimTemplateRef {
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn spec(&self) -> PersistentVolumeClaimSpecRef {
        PersistentVolumeClaimSpecRef(self.0.child("spec"))
    }
}

/// PersistentVolumeClaimVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PersistentVolumeClaimVolumeSource {
    pub claim_name: Val<String>,
    pub read_only: Val<bool>,
}

impl IntoValue for PersistentVolumeClaimVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("claimName", self.claim_name.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<PersistentVolumeClaimVolumeSource> for Val<PersistentVolumeClaimVolumeSource> {
    fn from(x: PersistentVolumeClaimVolumeSource) -> Self {
        as_val(x)
    }
}

/// PersistentVolumeClaimVolumeSourceRef reads a PersistentVolumeClaimVolumeSource through its fields.
pub struct PersistentVolumeClaimVolumeSourceRef(pub Ref<PersistentVolumeClaimVolumeSource>);

impl From<Ref<PersistentVolumeClaimVolumeSource>> for PersistentVolumeClaimVolumeSourceRef {
    fn from(r: Ref<PersistentVolumeClaimVolumeSource>) -> Self {
        PersistentVolumeClaimVolumeSourceRef(r)
    }
}

impl PersistentVolumeClaimVolumeSourceRef {
    pub fn claim_name(&self) -> Ref<String> {
        self.0.child("claimName")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// PhotonPersistentDiskVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PhotonPersistentDiskVolumeSource {
    pub pd_id: Val<String>,
    pub fs_type: Val<String>,
}

impl IntoValue for PhotonPersistentDiskVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("pdID", self.pd_id.into_value()), ("fsType", self.fs_type.into_value())])
    }
}

impl From<PhotonPersistentDiskVolumeSource> for Val<PhotonPersistentDiskVolumeSource> {
    fn from(x: PhotonPersistentDiskVolumeSource) -> Self {
        as_val(x)
    }
}

/// PhotonPersistentDiskVolumeSourceRef reads a PhotonPersistentDiskVolumeSource through its fields.
pub struct PhotonPersistentDiskVolumeSourceRef(pub Ref<PhotonPersistentDiskVolumeSource>);

impl From<Ref<PhotonPersistentDiskVolumeSource>> for PhotonPersistentDiskVolumeSourceRef {
    fn from(r: Ref<PhotonPersistentDiskVolumeSource>) -> Self {
        PhotonPersistentDiskVolumeSourceRef(r)
    }
}

impl PhotonPersistentDiskVolumeSourceRef {
    pub fn pd_id(&self) -> Ref<String> {
        self.0.child("pdID")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
}

/// Pod is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Pod {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub metadata: Val<ObjectMeta>,
    pub spec: Val<PodSpec>,
    pub status: Val<PodStatus>,
}

impl IntoValue for Pod {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value()), ("spec", self.spec.into_value()), ("status", self.status.into_value())])
    }
}

impl From<Pod> for Val<Pod> {
    fn from(x: Pod) -> Self {
        as_val(x)
    }
}

/// PodRef reads a Pod through its fields.
pub struct PodRef(pub Ref<Pod>);

impl From<Ref<Pod>> for PodRef {
    fn from(r: Ref<Pod>) -> Self {
        PodRef(r)
    }
}

impl PodRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn spec(&self) -> PodSpecRef {
        PodSpecRef(self.0.child("spec"))
    }
    pub fn status(&self) -> PodStatusRef {
        PodStatusRef(self.0.child("status"))
    }
}

/// PodAffinity is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodAffinity {
    pub required_during_scheduling_ignored_during_execution: Val<Vec<Val<PodAffinityTerm>>>,
    pub preferred_during_scheduling_ignored_during_execution: Val<Vec<Val<WeightedPodAffinityTerm>>>,
}

impl IntoValue for PodAffinity {
    fn into_value(self) -> Value {
        fields(vec![("requiredDuringSchedulingIgnoredDuringExecution", self.required_during_scheduling_ignored_during_execution.into_value()), ("preferredDuringSchedulingIgnoredDuringExecution", self.preferred_during_scheduling_ignored_during_execution.into_value())])
    }
}

impl From<PodAffinity> for Val<PodAffinity> {
    fn from(x: PodAffinity) -> Self {
        as_val(x)
    }
}

/// PodAffinityRef reads a PodAffinity through its fields.
pub struct PodAffinityRef(pub Ref<PodAffinity>);

impl From<Ref<PodAffinity>> for PodAffinityRef {
    fn from(r: Ref<PodAffinity>) -> Self {
        PodAffinityRef(r)
    }
}

impl PodAffinityRef {
    pub fn required_during_scheduling_ignored_during_execution(&self) -> Ref<Vec<Val<PodAffinityTerm>>> {
        self.0.child("requiredDuringSchedulingIgnoredDuringExecution")
    }
    pub fn preferred_during_scheduling_ignored_during_execution(&self) -> Ref<Vec<Val<WeightedPodAffinityTerm>>> {
        self.0.child("preferredDuringSchedulingIgnoredDuringExecution")
    }
}

/// PodAffinityTerm is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodAffinityTerm {
    pub label_selector: Val<LabelSelector>,
    pub namespaces: Val<Vec<Val<String>>>,
    pub topology_key: Val<String>,
    pub namespace_selector: Val<LabelSelector>,
    pub match_label_keys: Val<Vec<Val<String>>>,
    pub mismatch_label_keys: Val<Vec<Val<String>>>,
}

impl IntoValue for PodAffinityTerm {
    fn into_value(self) -> Value {
        fields(vec![("labelSelector", self.label_selector.into_value()), ("namespaces", self.namespaces.into_value()), ("topologyKey", self.topology_key.into_value()), ("namespaceSelector", self.namespace_selector.into_value()), ("matchLabelKeys", self.match_label_keys.into_value()), ("mismatchLabelKeys", self.mismatch_label_keys.into_value())])
    }
}

impl From<PodAffinityTerm> for Val<PodAffinityTerm> {
    fn from(x: PodAffinityTerm) -> Self {
        as_val(x)
    }
}

/// PodAffinityTermRef reads a PodAffinityTerm through its fields.
pub struct PodAffinityTermRef(pub Ref<PodAffinityTerm>);

impl From<Ref<PodAffinityTerm>> for PodAffinityTermRef {
    fn from(r: Ref<PodAffinityTerm>) -> Self {
        PodAffinityTermRef(r)
    }
}

impl PodAffinityTermRef {
    pub fn label_selector(&self) -> LabelSelectorRef {
        LabelSelectorRef(self.0.child("labelSelector"))
    }
    pub fn namespaces(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("namespaces")
    }
    pub fn topology_key(&self) -> Ref<String> {
        self.0.child("topologyKey")
    }
    pub fn namespace_selector(&self) -> LabelSelectorRef {
        LabelSelectorRef(self.0.child("namespaceSelector"))
    }
    pub fn match_label_keys(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("matchLabelKeys")
    }
    pub fn mismatch_label_keys(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("mismatchLabelKeys")
    }
}

/// PodAntiAffinity is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodAntiAffinity {
    pub required_during_scheduling_ignored_during_execution: Val<Vec<Val<PodAffinityTerm>>>,
    pub preferred_during_scheduling_ignored_during_execution: Val<Vec<Val<WeightedPodAffinityTerm>>>,
}

impl IntoValue for PodAntiAffinity {
    fn into_value(self) -> Value {
        fields(vec![("requiredDuringSchedulingIgnoredDuringExecution", self.required_during_scheduling_ignored_during_execution.into_value()), ("preferredDuringSchedulingIgnoredDuringExecution", self.preferred_during_scheduling_ignored_during_execution.into_value())])
    }
}

impl From<PodAntiAffinity> for Val<PodAntiAffinity> {
    fn from(x: PodAntiAffinity) -> Self {
        as_val(x)
    }
}

/// PodAntiAffinityRef reads a PodAntiAffinity through its fields.
pub struct PodAntiAffinityRef(pub Ref<PodAntiAffinity>);

impl From<Ref<PodAntiAffinity>> for PodAntiAffinityRef {
    fn from(r: Ref<PodAntiAffinity>) -> Self {
        PodAntiAffinityRef(r)
    }
}

impl PodAntiAffinityRef {
    pub fn required_during_scheduling_ignored_during_execution(&self) -> Ref<Vec<Val<PodAffinityTerm>>> {
        self.0.child("requiredDuringSchedulingIgnoredDuringExecution")
    }
    pub fn preferred_during_scheduling_ignored_during_execution(&self) -> Ref<Vec<Val<WeightedPodAffinityTerm>>> {
        self.0.child("preferredDuringSchedulingIgnoredDuringExecution")
    }
}

/// PodCertificateProjection is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodCertificateProjection {
    pub signer_name: Val<String>,
    pub key_type: Val<String>,
    pub max_expiration_seconds: Val<i64>,
    pub credential_bundle_path: Val<String>,
    pub key_path: Val<String>,
    pub certificate_chain_path: Val<String>,
    pub user_annotations: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub user: Val<i64>,
}

impl IntoValue for PodCertificateProjection {
    fn into_value(self) -> Value {
        fields(vec![("signerName", self.signer_name.into_value()), ("keyType", self.key_type.into_value()), ("maxExpirationSeconds", self.max_expiration_seconds.into_value()), ("credentialBundlePath", self.credential_bundle_path.into_value()), ("keyPath", self.key_path.into_value()), ("certificateChainPath", self.certificate_chain_path.into_value()), ("userAnnotations", self.user_annotations.into_value()), ("user", self.user.into_value())])
    }
}

impl From<PodCertificateProjection> for Val<PodCertificateProjection> {
    fn from(x: PodCertificateProjection) -> Self {
        as_val(x)
    }
}

/// PodCertificateProjectionRef reads a PodCertificateProjection through its fields.
pub struct PodCertificateProjectionRef(pub Ref<PodCertificateProjection>);

impl From<Ref<PodCertificateProjection>> for PodCertificateProjectionRef {
    fn from(r: Ref<PodCertificateProjection>) -> Self {
        PodCertificateProjectionRef(r)
    }
}

impl PodCertificateProjectionRef {
    pub fn signer_name(&self) -> Ref<String> {
        self.0.child("signerName")
    }
    pub fn key_type(&self) -> Ref<String> {
        self.0.child("keyType")
    }
    pub fn max_expiration_seconds(&self) -> Ref<i64> {
        self.0.child("maxExpirationSeconds")
    }
    pub fn credential_bundle_path(&self) -> Ref<String> {
        self.0.child("credentialBundlePath")
    }
    pub fn key_path(&self) -> Ref<String> {
        self.0.child("keyPath")
    }
    pub fn certificate_chain_path(&self) -> Ref<String> {
        self.0.child("certificateChainPath")
    }
    pub fn user_annotations(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("userAnnotations")
    }
    pub fn user(&self) -> Ref<i64> {
        self.0.child("user")
    }
}

/// PodCondition is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodCondition {
    pub r#type: Val<String>,
    pub observed_generation: Val<i64>,
    pub status: Val<String>,
    pub last_probe_time: Val<String>,
    pub last_transition_time: Val<String>,
    pub reason: Val<String>,
    pub message: Val<String>,
}

impl IntoValue for PodCondition {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("observedGeneration", self.observed_generation.into_value()), ("status", self.status.into_value()), ("lastProbeTime", self.last_probe_time.into_value()), ("lastTransitionTime", self.last_transition_time.into_value()), ("reason", self.reason.into_value()), ("message", self.message.into_value())])
    }
}

impl From<PodCondition> for Val<PodCondition> {
    fn from(x: PodCondition) -> Self {
        as_val(x)
    }
}

/// PodConditionRef reads a PodCondition through its fields.
pub struct PodConditionRef(pub Ref<PodCondition>);

impl From<Ref<PodCondition>> for PodConditionRef {
    fn from(r: Ref<PodCondition>) -> Self {
        PodConditionRef(r)
    }
}

impl PodConditionRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn observed_generation(&self) -> Ref<i64> {
        self.0.child("observedGeneration")
    }
    pub fn status(&self) -> Ref<String> {
        self.0.child("status")
    }
    pub fn last_probe_time(&self) -> Ref<String> {
        self.0.child("lastProbeTime")
    }
    pub fn last_transition_time(&self) -> Ref<String> {
        self.0.child("lastTransitionTime")
    }
    pub fn reason(&self) -> Ref<String> {
        self.0.child("reason")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// PodDNSConfig is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodDNSConfig {
    pub nameservers: Val<Vec<Val<String>>>,
    pub searches: Val<Vec<Val<String>>>,
    pub options: Val<Vec<Val<PodDNSConfigOption>>>,
}

impl IntoValue for PodDNSConfig {
    fn into_value(self) -> Value {
        fields(vec![("nameservers", self.nameservers.into_value()), ("searches", self.searches.into_value()), ("options", self.options.into_value())])
    }
}

impl From<PodDNSConfig> for Val<PodDNSConfig> {
    fn from(x: PodDNSConfig) -> Self {
        as_val(x)
    }
}

/// PodDNSConfigRef reads a PodDNSConfig through its fields.
pub struct PodDNSConfigRef(pub Ref<PodDNSConfig>);

impl From<Ref<PodDNSConfig>> for PodDNSConfigRef {
    fn from(r: Ref<PodDNSConfig>) -> Self {
        PodDNSConfigRef(r)
    }
}

impl PodDNSConfigRef {
    pub fn nameservers(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("nameservers")
    }
    pub fn searches(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("searches")
    }
    pub fn options(&self) -> Ref<Vec<Val<PodDNSConfigOption>>> {
        self.0.child("options")
    }
}

/// PodDNSConfigOption is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodDNSConfigOption {
    pub name: Val<String>,
    pub value: Val<String>,
}

impl IntoValue for PodDNSConfigOption {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("value", self.value.into_value())])
    }
}

impl From<PodDNSConfigOption> for Val<PodDNSConfigOption> {
    fn from(x: PodDNSConfigOption) -> Self {
        as_val(x)
    }
}

/// PodDNSConfigOptionRef reads a PodDNSConfigOption through its fields.
pub struct PodDNSConfigOptionRef(pub Ref<PodDNSConfigOption>);

impl From<Ref<PodDNSConfigOption>> for PodDNSConfigOptionRef {
    fn from(r: Ref<PodDNSConfigOption>) -> Self {
        PodDNSConfigOptionRef(r)
    }
}

impl PodDNSConfigOptionRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn value(&self) -> Ref<String> {
        self.0.child("value")
    }
}

/// PodExtendedResourceClaimStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodExtendedResourceClaimStatus {
    pub request_mappings: Val<Vec<Val<ContainerExtendedResourceRequest>>>,
    pub resource_claim_name: Val<String>,
}

impl IntoValue for PodExtendedResourceClaimStatus {
    fn into_value(self) -> Value {
        fields(vec![("requestMappings", self.request_mappings.into_value()), ("resourceClaimName", self.resource_claim_name.into_value())])
    }
}

impl From<PodExtendedResourceClaimStatus> for Val<PodExtendedResourceClaimStatus> {
    fn from(x: PodExtendedResourceClaimStatus) -> Self {
        as_val(x)
    }
}

/// PodExtendedResourceClaimStatusRef reads a PodExtendedResourceClaimStatus through its fields.
pub struct PodExtendedResourceClaimStatusRef(pub Ref<PodExtendedResourceClaimStatus>);

impl From<Ref<PodExtendedResourceClaimStatus>> for PodExtendedResourceClaimStatusRef {
    fn from(r: Ref<PodExtendedResourceClaimStatus>) -> Self {
        PodExtendedResourceClaimStatusRef(r)
    }
}

impl PodExtendedResourceClaimStatusRef {
    pub fn request_mappings(&self) -> Ref<Vec<Val<ContainerExtendedResourceRequest>>> {
        self.0.child("requestMappings")
    }
    pub fn resource_claim_name(&self) -> Ref<String> {
        self.0.child("resourceClaimName")
    }
}

/// PodFailurePolicy is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodFailurePolicy {
    pub rules: Val<Vec<Val<PodFailurePolicyRule>>>,
}

impl IntoValue for PodFailurePolicy {
    fn into_value(self) -> Value {
        fields(vec![("rules", self.rules.into_value())])
    }
}

impl From<PodFailurePolicy> for Val<PodFailurePolicy> {
    fn from(x: PodFailurePolicy) -> Self {
        as_val(x)
    }
}

/// PodFailurePolicyRef reads a PodFailurePolicy through its fields.
pub struct PodFailurePolicyRef(pub Ref<PodFailurePolicy>);

impl From<Ref<PodFailurePolicy>> for PodFailurePolicyRef {
    fn from(r: Ref<PodFailurePolicy>) -> Self {
        PodFailurePolicyRef(r)
    }
}

impl PodFailurePolicyRef {
    pub fn rules(&self) -> Ref<Vec<Val<PodFailurePolicyRule>>> {
        self.0.child("rules")
    }
}

/// PodFailurePolicyOnExitCodesRequirement is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodFailurePolicyOnExitCodesRequirement {
    pub container_name: Val<String>,
    pub operator: Val<String>,
    pub values: Val<Vec<Val<i64>>>,
}

impl IntoValue for PodFailurePolicyOnExitCodesRequirement {
    fn into_value(self) -> Value {
        fields(vec![("containerName", self.container_name.into_value()), ("operator", self.operator.into_value()), ("values", self.values.into_value())])
    }
}

impl From<PodFailurePolicyOnExitCodesRequirement> for Val<PodFailurePolicyOnExitCodesRequirement> {
    fn from(x: PodFailurePolicyOnExitCodesRequirement) -> Self {
        as_val(x)
    }
}

/// PodFailurePolicyOnExitCodesRequirementRef reads a PodFailurePolicyOnExitCodesRequirement through its fields.
pub struct PodFailurePolicyOnExitCodesRequirementRef(pub Ref<PodFailurePolicyOnExitCodesRequirement>);

impl From<Ref<PodFailurePolicyOnExitCodesRequirement>> for PodFailurePolicyOnExitCodesRequirementRef {
    fn from(r: Ref<PodFailurePolicyOnExitCodesRequirement>) -> Self {
        PodFailurePolicyOnExitCodesRequirementRef(r)
    }
}

impl PodFailurePolicyOnExitCodesRequirementRef {
    pub fn container_name(&self) -> Ref<String> {
        self.0.child("containerName")
    }
    pub fn operator(&self) -> Ref<String> {
        self.0.child("operator")
    }
    pub fn values(&self) -> Ref<Vec<Val<i64>>> {
        self.0.child("values")
    }
}

/// PodFailurePolicyOnPodConditionsPattern is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodFailurePolicyOnPodConditionsPattern {
    pub r#type: Val<String>,
    pub status: Val<String>,
}

impl IntoValue for PodFailurePolicyOnPodConditionsPattern {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("status", self.status.into_value())])
    }
}

impl From<PodFailurePolicyOnPodConditionsPattern> for Val<PodFailurePolicyOnPodConditionsPattern> {
    fn from(x: PodFailurePolicyOnPodConditionsPattern) -> Self {
        as_val(x)
    }
}

/// PodFailurePolicyOnPodConditionsPatternRef reads a PodFailurePolicyOnPodConditionsPattern through its fields.
pub struct PodFailurePolicyOnPodConditionsPatternRef(pub Ref<PodFailurePolicyOnPodConditionsPattern>);

impl From<Ref<PodFailurePolicyOnPodConditionsPattern>> for PodFailurePolicyOnPodConditionsPatternRef {
    fn from(r: Ref<PodFailurePolicyOnPodConditionsPattern>) -> Self {
        PodFailurePolicyOnPodConditionsPatternRef(r)
    }
}

impl PodFailurePolicyOnPodConditionsPatternRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn status(&self) -> Ref<String> {
        self.0.child("status")
    }
}

/// PodFailurePolicyRule is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodFailurePolicyRule {
    pub action: Val<String>,
    pub on_exit_codes: Val<PodFailurePolicyOnExitCodesRequirement>,
    pub on_pod_conditions: Val<Vec<Val<PodFailurePolicyOnPodConditionsPattern>>>,
}

impl IntoValue for PodFailurePolicyRule {
    fn into_value(self) -> Value {
        fields(vec![("action", self.action.into_value()), ("onExitCodes", self.on_exit_codes.into_value()), ("onPodConditions", self.on_pod_conditions.into_value())])
    }
}

impl From<PodFailurePolicyRule> for Val<PodFailurePolicyRule> {
    fn from(x: PodFailurePolicyRule) -> Self {
        as_val(x)
    }
}

/// PodFailurePolicyRuleRef reads a PodFailurePolicyRule through its fields.
pub struct PodFailurePolicyRuleRef(pub Ref<PodFailurePolicyRule>);

impl From<Ref<PodFailurePolicyRule>> for PodFailurePolicyRuleRef {
    fn from(r: Ref<PodFailurePolicyRule>) -> Self {
        PodFailurePolicyRuleRef(r)
    }
}

impl PodFailurePolicyRuleRef {
    pub fn action(&self) -> Ref<String> {
        self.0.child("action")
    }
    pub fn on_exit_codes(&self) -> PodFailurePolicyOnExitCodesRequirementRef {
        PodFailurePolicyOnExitCodesRequirementRef(self.0.child("onExitCodes"))
    }
    pub fn on_pod_conditions(&self) -> Ref<Vec<Val<PodFailurePolicyOnPodConditionsPattern>>> {
        self.0.child("onPodConditions")
    }
}

/// PodIP is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodIP {
    pub ip: Val<String>,
}

impl IntoValue for PodIP {
    fn into_value(self) -> Value {
        fields(vec![("ip", self.ip.into_value())])
    }
}

impl From<PodIP> for Val<PodIP> {
    fn from(x: PodIP) -> Self {
        as_val(x)
    }
}

/// PodIPRef reads a PodIP through its fields.
pub struct PodIPRef(pub Ref<PodIP>);

impl From<Ref<PodIP>> for PodIPRef {
    fn from(r: Ref<PodIP>) -> Self {
        PodIPRef(r)
    }
}

impl PodIPRef {
    pub fn ip(&self) -> Ref<String> {
        self.0.child("ip")
    }
}

/// PodOS is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodOS {
    pub name: Val<String>,
}

impl IntoValue for PodOS {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value())])
    }
}

impl From<PodOS> for Val<PodOS> {
    fn from(x: PodOS) -> Self {
        as_val(x)
    }
}

/// PodOSRef reads a PodOS through its fields.
pub struct PodOSRef(pub Ref<PodOS>);

impl From<Ref<PodOS>> for PodOSRef {
    fn from(r: Ref<PodOS>) -> Self {
        PodOSRef(r)
    }
}

impl PodOSRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// PodReadinessGate is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodReadinessGate {
    pub condition_type: Val<String>,
}

impl IntoValue for PodReadinessGate {
    fn into_value(self) -> Value {
        fields(vec![("conditionType", self.condition_type.into_value())])
    }
}

impl From<PodReadinessGate> for Val<PodReadinessGate> {
    fn from(x: PodReadinessGate) -> Self {
        as_val(x)
    }
}

/// PodReadinessGateRef reads a PodReadinessGate through its fields.
pub struct PodReadinessGateRef(pub Ref<PodReadinessGate>);

impl From<Ref<PodReadinessGate>> for PodReadinessGateRef {
    fn from(r: Ref<PodReadinessGate>) -> Self {
        PodReadinessGateRef(r)
    }
}

impl PodReadinessGateRef {
    pub fn condition_type(&self) -> Ref<String> {
        self.0.child("conditionType")
    }
}

/// PodResourceClaim is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodResourceClaim {
    pub name: Val<String>,
    pub resource_claim_name: Val<String>,
    pub resource_claim_template_name: Val<String>,
}

impl IntoValue for PodResourceClaim {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("resourceClaimName", self.resource_claim_name.into_value()), ("resourceClaimTemplateName", self.resource_claim_template_name.into_value())])
    }
}

impl From<PodResourceClaim> for Val<PodResourceClaim> {
    fn from(x: PodResourceClaim) -> Self {
        as_val(x)
    }
}

/// PodResourceClaimRef reads a PodResourceClaim through its fields.
pub struct PodResourceClaimRef(pub Ref<PodResourceClaim>);

impl From<Ref<PodResourceClaim>> for PodResourceClaimRef {
    fn from(r: Ref<PodResourceClaim>) -> Self {
        PodResourceClaimRef(r)
    }
}

impl PodResourceClaimRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn resource_claim_name(&self) -> Ref<String> {
        self.0.child("resourceClaimName")
    }
    pub fn resource_claim_template_name(&self) -> Ref<String> {
        self.0.child("resourceClaimTemplateName")
    }
}

/// PodResourceClaimStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodResourceClaimStatus {
    pub name: Val<String>,
    pub resource_claim_name: Val<String>,
}

impl IntoValue for PodResourceClaimStatus {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("resourceClaimName", self.resource_claim_name.into_value())])
    }
}

impl From<PodResourceClaimStatus> for Val<PodResourceClaimStatus> {
    fn from(x: PodResourceClaimStatus) -> Self {
        as_val(x)
    }
}

/// PodResourceClaimStatusRef reads a PodResourceClaimStatus through its fields.
pub struct PodResourceClaimStatusRef(pub Ref<PodResourceClaimStatus>);

impl From<Ref<PodResourceClaimStatus>> for PodResourceClaimStatusRef {
    fn from(r: Ref<PodResourceClaimStatus>) -> Self {
        PodResourceClaimStatusRef(r)
    }
}

impl PodResourceClaimStatusRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn resource_claim_name(&self) -> Ref<String> {
        self.0.child("resourceClaimName")
    }
}

/// PodSchedulingGate is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodSchedulingGate {
    pub name: Val<String>,
}

impl IntoValue for PodSchedulingGate {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value())])
    }
}

impl From<PodSchedulingGate> for Val<PodSchedulingGate> {
    fn from(x: PodSchedulingGate) -> Self {
        as_val(x)
    }
}

/// PodSchedulingGateRef reads a PodSchedulingGate through its fields.
pub struct PodSchedulingGateRef(pub Ref<PodSchedulingGate>);

impl From<Ref<PodSchedulingGate>> for PodSchedulingGateRef {
    fn from(r: Ref<PodSchedulingGate>) -> Self {
        PodSchedulingGateRef(r)
    }
}

impl PodSchedulingGateRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// PodSchedulingGroup is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodSchedulingGroup {
    pub pod_group_name: Val<String>,
}

impl IntoValue for PodSchedulingGroup {
    fn into_value(self) -> Value {
        fields(vec![("podGroupName", self.pod_group_name.into_value())])
    }
}

impl From<PodSchedulingGroup> for Val<PodSchedulingGroup> {
    fn from(x: PodSchedulingGroup) -> Self {
        as_val(x)
    }
}

/// PodSchedulingGroupRef reads a PodSchedulingGroup through its fields.
pub struct PodSchedulingGroupRef(pub Ref<PodSchedulingGroup>);

impl From<Ref<PodSchedulingGroup>> for PodSchedulingGroupRef {
    fn from(r: Ref<PodSchedulingGroup>) -> Self {
        PodSchedulingGroupRef(r)
    }
}

impl PodSchedulingGroupRef {
    pub fn pod_group_name(&self) -> Ref<String> {
        self.0.child("podGroupName")
    }
}

/// PodSecurityContext is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodSecurityContext {
    pub se_linux_options: Val<SELinuxOptions>,
    pub windows_options: Val<WindowsSecurityContextOptions>,
    pub run_as_user: Val<i64>,
    pub run_as_group: Val<i64>,
    pub run_as_non_root: Val<bool>,
    pub supplemental_groups: Val<Vec<Val<i64>>>,
    pub supplemental_groups_policy: Val<String>,
    pub fs_group: Val<i64>,
    pub sysctls: Val<Vec<Val<Sysctl>>>,
    pub fs_group_change_policy: Val<String>,
    pub seccomp_profile: Val<SeccompProfile>,
    pub app_armor_profile: Val<AppArmorProfile>,
    pub se_linux_change_policy: Val<String>,
}

impl IntoValue for PodSecurityContext {
    fn into_value(self) -> Value {
        fields(vec![("seLinuxOptions", self.se_linux_options.into_value()), ("windowsOptions", self.windows_options.into_value()), ("runAsUser", self.run_as_user.into_value()), ("runAsGroup", self.run_as_group.into_value()), ("runAsNonRoot", self.run_as_non_root.into_value()), ("supplementalGroups", self.supplemental_groups.into_value()), ("supplementalGroupsPolicy", self.supplemental_groups_policy.into_value()), ("fsGroup", self.fs_group.into_value()), ("sysctls", self.sysctls.into_value()), ("fsGroupChangePolicy", self.fs_group_change_policy.into_value()), ("seccompProfile", self.seccomp_profile.into_value()), ("appArmorProfile", self.app_armor_profile.into_value()), ("seLinuxChangePolicy", self.se_linux_change_policy.into_value())])
    }
}

impl From<PodSecurityContext> for Val<PodSecurityContext> {
    fn from(x: PodSecurityContext) -> Self {
        as_val(x)
    }
}

/// PodSecurityContextRef reads a PodSecurityContext through its fields.
pub struct PodSecurityContextRef(pub Ref<PodSecurityContext>);

impl From<Ref<PodSecurityContext>> for PodSecurityContextRef {
    fn from(r: Ref<PodSecurityContext>) -> Self {
        PodSecurityContextRef(r)
    }
}

impl PodSecurityContextRef {
    pub fn se_linux_options(&self) -> SELinuxOptionsRef {
        SELinuxOptionsRef(self.0.child("seLinuxOptions"))
    }
    pub fn windows_options(&self) -> WindowsSecurityContextOptionsRef {
        WindowsSecurityContextOptionsRef(self.0.child("windowsOptions"))
    }
    pub fn run_as_user(&self) -> Ref<i64> {
        self.0.child("runAsUser")
    }
    pub fn run_as_group(&self) -> Ref<i64> {
        self.0.child("runAsGroup")
    }
    pub fn run_as_non_root(&self) -> Ref<bool> {
        self.0.child("runAsNonRoot")
    }
    pub fn supplemental_groups(&self) -> Ref<Vec<Val<i64>>> {
        self.0.child("supplementalGroups")
    }
    pub fn supplemental_groups_policy(&self) -> Ref<String> {
        self.0.child("supplementalGroupsPolicy")
    }
    pub fn fs_group(&self) -> Ref<i64> {
        self.0.child("fsGroup")
    }
    pub fn sysctls(&self) -> Ref<Vec<Val<Sysctl>>> {
        self.0.child("sysctls")
    }
    pub fn fs_group_change_policy(&self) -> Ref<String> {
        self.0.child("fsGroupChangePolicy")
    }
    pub fn seccomp_profile(&self) -> SeccompProfileRef {
        SeccompProfileRef(self.0.child("seccompProfile"))
    }
    pub fn app_armor_profile(&self) -> AppArmorProfileRef {
        AppArmorProfileRef(self.0.child("appArmorProfile"))
    }
    pub fn se_linux_change_policy(&self) -> Ref<String> {
        self.0.child("seLinuxChangePolicy")
    }
}

/// PodSpec is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodSpec {
    pub volumes: Val<Vec<Val<Volume>>>,
    pub init_containers: Val<Vec<Val<Container>>>,
    pub containers: Val<Vec<Val<Container>>>,
    pub ephemeral_containers: Val<Vec<Val<EphemeralContainer>>>,
    pub restart_policy: Val<String>,
    pub termination_grace_period_seconds: Val<i64>,
    pub active_deadline_seconds: Val<i64>,
    pub dns_policy: Val<String>,
    pub node_selector: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub service_account_name: Val<String>,
    pub service_account: Val<String>,
    pub automount_service_account_token: Val<bool>,
    pub node_name: Val<String>,
    pub host_network: Val<bool>,
    pub host_pid: Val<bool>,
    pub host_ipc: Val<bool>,
    pub share_process_namespace: Val<bool>,
    pub security_context: Val<PodSecurityContext>,
    pub image_pull_secrets: Val<Vec<Val<LocalObjectReference>>>,
    pub hostname: Val<String>,
    pub subdomain: Val<String>,
    pub affinity: Val<Affinity>,
    pub scheduler_name: Val<String>,
    pub tolerations: Val<Vec<Val<Toleration>>>,
    pub host_aliases: Val<Vec<Val<HostAlias>>>,
    pub priority_class_name: Val<String>,
    pub priority: Val<i64>,
    pub dns_config: Val<PodDNSConfig>,
    pub readiness_gates: Val<Vec<Val<PodReadinessGate>>>,
    pub runtime_class_name: Val<String>,
    pub enable_service_links: Val<bool>,
    pub preemption_policy: Val<String>,
    pub overhead: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub topology_spread_constraints: Val<Vec<Val<TopologySpreadConstraint>>>,
    pub set_hostname_as_fqdn: Val<bool>,
    pub os: Val<PodOS>,
    pub host_users: Val<bool>,
    pub scheduling_gates: Val<Vec<Val<PodSchedulingGate>>>,
    pub resource_claims: Val<Vec<Val<PodResourceClaim>>>,
    pub resources: Val<ResourceRequirements>,
    pub hostname_override: Val<String>,
    pub scheduling_group: Val<PodSchedulingGroup>,
    pub eviction_responders: Val<Vec<Val<EvictionResponder>>>,
}

impl IntoValue for PodSpec {
    fn into_value(self) -> Value {
        fields(vec![("volumes", self.volumes.into_value()), ("initContainers", self.init_containers.into_value()), ("containers", self.containers.into_value()), ("ephemeralContainers", self.ephemeral_containers.into_value()), ("restartPolicy", self.restart_policy.into_value()), ("terminationGracePeriodSeconds", self.termination_grace_period_seconds.into_value()), ("activeDeadlineSeconds", self.active_deadline_seconds.into_value()), ("dnsPolicy", self.dns_policy.into_value()), ("nodeSelector", self.node_selector.into_value()), ("serviceAccountName", self.service_account_name.into_value()), ("serviceAccount", self.service_account.into_value()), ("automountServiceAccountToken", self.automount_service_account_token.into_value()), ("nodeName", self.node_name.into_value()), ("hostNetwork", self.host_network.into_value()), ("hostPID", self.host_pid.into_value()), ("hostIPC", self.host_ipc.into_value()), ("shareProcessNamespace", self.share_process_namespace.into_value()), ("securityContext", self.security_context.into_value()), ("imagePullSecrets", self.image_pull_secrets.into_value()), ("hostname", self.hostname.into_value()), ("subdomain", self.subdomain.into_value()), ("affinity", self.affinity.into_value()), ("schedulerName", self.scheduler_name.into_value()), ("tolerations", self.tolerations.into_value()), ("hostAliases", self.host_aliases.into_value()), ("priorityClassName", self.priority_class_name.into_value()), ("priority", self.priority.into_value()), ("dnsConfig", self.dns_config.into_value()), ("readinessGates", self.readiness_gates.into_value()), ("runtimeClassName", self.runtime_class_name.into_value()), ("enableServiceLinks", self.enable_service_links.into_value()), ("preemptionPolicy", self.preemption_policy.into_value()), ("overhead", self.overhead.into_value()), ("topologySpreadConstraints", self.topology_spread_constraints.into_value()), ("setHostnameAsFQDN", self.set_hostname_as_fqdn.into_value()), ("os", self.os.into_value()), ("hostUsers", self.host_users.into_value()), ("schedulingGates", self.scheduling_gates.into_value()), ("resourceClaims", self.resource_claims.into_value()), ("resources", self.resources.into_value()), ("hostnameOverride", self.hostname_override.into_value()), ("schedulingGroup", self.scheduling_group.into_value()), ("evictionResponders", self.eviction_responders.into_value())])
    }
}

impl From<PodSpec> for Val<PodSpec> {
    fn from(x: PodSpec) -> Self {
        as_val(x)
    }
}

/// PodSpecRef reads a PodSpec through its fields.
pub struct PodSpecRef(pub Ref<PodSpec>);

impl From<Ref<PodSpec>> for PodSpecRef {
    fn from(r: Ref<PodSpec>) -> Self {
        PodSpecRef(r)
    }
}

impl PodSpecRef {
    pub fn volumes(&self) -> Ref<Vec<Val<Volume>>> {
        self.0.child("volumes")
    }
    pub fn init_containers(&self) -> Ref<Vec<Val<Container>>> {
        self.0.child("initContainers")
    }
    pub fn containers(&self) -> Ref<Vec<Val<Container>>> {
        self.0.child("containers")
    }
    pub fn ephemeral_containers(&self) -> Ref<Vec<Val<EphemeralContainer>>> {
        self.0.child("ephemeralContainers")
    }
    pub fn restart_policy(&self) -> Ref<String> {
        self.0.child("restartPolicy")
    }
    pub fn termination_grace_period_seconds(&self) -> Ref<i64> {
        self.0.child("terminationGracePeriodSeconds")
    }
    pub fn active_deadline_seconds(&self) -> Ref<i64> {
        self.0.child("activeDeadlineSeconds")
    }
    pub fn dns_policy(&self) -> Ref<String> {
        self.0.child("dnsPolicy")
    }
    pub fn node_selector(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("nodeSelector")
    }
    pub fn service_account_name(&self) -> Ref<String> {
        self.0.child("serviceAccountName")
    }
    pub fn service_account(&self) -> Ref<String> {
        self.0.child("serviceAccount")
    }
    pub fn automount_service_account_token(&self) -> Ref<bool> {
        self.0.child("automountServiceAccountToken")
    }
    pub fn node_name(&self) -> Ref<String> {
        self.0.child("nodeName")
    }
    pub fn host_network(&self) -> Ref<bool> {
        self.0.child("hostNetwork")
    }
    pub fn host_pid(&self) -> Ref<bool> {
        self.0.child("hostPID")
    }
    pub fn host_ipc(&self) -> Ref<bool> {
        self.0.child("hostIPC")
    }
    pub fn share_process_namespace(&self) -> Ref<bool> {
        self.0.child("shareProcessNamespace")
    }
    pub fn security_context(&self) -> PodSecurityContextRef {
        PodSecurityContextRef(self.0.child("securityContext"))
    }
    pub fn image_pull_secrets(&self) -> Ref<Vec<Val<LocalObjectReference>>> {
        self.0.child("imagePullSecrets")
    }
    pub fn hostname(&self) -> Ref<String> {
        self.0.child("hostname")
    }
    pub fn subdomain(&self) -> Ref<String> {
        self.0.child("subdomain")
    }
    pub fn affinity(&self) -> AffinityRef {
        AffinityRef(self.0.child("affinity"))
    }
    pub fn scheduler_name(&self) -> Ref<String> {
        self.0.child("schedulerName")
    }
    pub fn tolerations(&self) -> Ref<Vec<Val<Toleration>>> {
        self.0.child("tolerations")
    }
    pub fn host_aliases(&self) -> Ref<Vec<Val<HostAlias>>> {
        self.0.child("hostAliases")
    }
    pub fn priority_class_name(&self) -> Ref<String> {
        self.0.child("priorityClassName")
    }
    pub fn priority(&self) -> Ref<i64> {
        self.0.child("priority")
    }
    pub fn dns_config(&self) -> PodDNSConfigRef {
        PodDNSConfigRef(self.0.child("dnsConfig"))
    }
    pub fn readiness_gates(&self) -> Ref<Vec<Val<PodReadinessGate>>> {
        self.0.child("readinessGates")
    }
    pub fn runtime_class_name(&self) -> Ref<String> {
        self.0.child("runtimeClassName")
    }
    pub fn enable_service_links(&self) -> Ref<bool> {
        self.0.child("enableServiceLinks")
    }
    pub fn preemption_policy(&self) -> Ref<String> {
        self.0.child("preemptionPolicy")
    }
    pub fn overhead(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("overhead")
    }
    pub fn topology_spread_constraints(&self) -> Ref<Vec<Val<TopologySpreadConstraint>>> {
        self.0.child("topologySpreadConstraints")
    }
    pub fn set_hostname_as_fqdn(&self) -> Ref<bool> {
        self.0.child("setHostnameAsFQDN")
    }
    pub fn os(&self) -> PodOSRef {
        PodOSRef(self.0.child("os"))
    }
    pub fn host_users(&self) -> Ref<bool> {
        self.0.child("hostUsers")
    }
    pub fn scheduling_gates(&self) -> Ref<Vec<Val<PodSchedulingGate>>> {
        self.0.child("schedulingGates")
    }
    pub fn resource_claims(&self) -> Ref<Vec<Val<PodResourceClaim>>> {
        self.0.child("resourceClaims")
    }
    pub fn resources(&self) -> ResourceRequirementsRef {
        ResourceRequirementsRef(self.0.child("resources"))
    }
    pub fn hostname_override(&self) -> Ref<String> {
        self.0.child("hostnameOverride")
    }
    pub fn scheduling_group(&self) -> PodSchedulingGroupRef {
        PodSchedulingGroupRef(self.0.child("schedulingGroup"))
    }
    pub fn eviction_responders(&self) -> Ref<Vec<Val<EvictionResponder>>> {
        self.0.child("evictionResponders")
    }
}

/// PodStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodStatus {
    pub observed_generation: Val<i64>,
    pub phase: Val<String>,
    pub conditions: Val<Vec<Val<PodCondition>>>,
    pub message: Val<String>,
    pub reason: Val<String>,
    pub nominated_node_name: Val<String>,
    pub host_ip: Val<String>,
    pub host_i_ps: Val<Vec<Val<HostIP>>>,
    pub pod_ip: Val<String>,
    pub pod_i_ps: Val<Vec<Val<PodIP>>>,
    pub start_time: Val<String>,
    pub init_container_statuses: Val<Vec<Val<ContainerStatus>>>,
    pub container_statuses: Val<Vec<Val<ContainerStatus>>>,
    pub qos_class: Val<String>,
    pub ephemeral_container_statuses: Val<Vec<Val<ContainerStatus>>>,
    pub resize: Val<String>,
    pub resource_claim_statuses: Val<Vec<Val<PodResourceClaimStatus>>>,
    pub extended_resource_claim_status: Val<PodExtendedResourceClaimStatus>,
    pub allocated_resources: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub resources: Val<ResourceRequirements>,
    pub node_allocatable_resource_claim_statuses: Val<Vec<Val<NodeAllocatableResourceClaimStatus>>>,
    pub volume_health: Val<Vec<Val<PodVolumeHealth>>>,
}

impl IntoValue for PodStatus {
    fn into_value(self) -> Value {
        fields(vec![("observedGeneration", self.observed_generation.into_value()), ("phase", self.phase.into_value()), ("conditions", self.conditions.into_value()), ("message", self.message.into_value()), ("reason", self.reason.into_value()), ("nominatedNodeName", self.nominated_node_name.into_value()), ("hostIP", self.host_ip.into_value()), ("hostIPs", self.host_i_ps.into_value()), ("podIP", self.pod_ip.into_value()), ("podIPs", self.pod_i_ps.into_value()), ("startTime", self.start_time.into_value()), ("initContainerStatuses", self.init_container_statuses.into_value()), ("containerStatuses", self.container_statuses.into_value()), ("qosClass", self.qos_class.into_value()), ("ephemeralContainerStatuses", self.ephemeral_container_statuses.into_value()), ("resize", self.resize.into_value()), ("resourceClaimStatuses", self.resource_claim_statuses.into_value()), ("extendedResourceClaimStatus", self.extended_resource_claim_status.into_value()), ("allocatedResources", self.allocated_resources.into_value()), ("resources", self.resources.into_value()), ("nodeAllocatableResourceClaimStatuses", self.node_allocatable_resource_claim_statuses.into_value()), ("volumeHealth", self.volume_health.into_value())])
    }
}

impl From<PodStatus> for Val<PodStatus> {
    fn from(x: PodStatus) -> Self {
        as_val(x)
    }
}

/// PodStatusRef reads a PodStatus through its fields.
pub struct PodStatusRef(pub Ref<PodStatus>);

impl From<Ref<PodStatus>> for PodStatusRef {
    fn from(r: Ref<PodStatus>) -> Self {
        PodStatusRef(r)
    }
}

impl PodStatusRef {
    pub fn observed_generation(&self) -> Ref<i64> {
        self.0.child("observedGeneration")
    }
    pub fn phase(&self) -> Ref<String> {
        self.0.child("phase")
    }
    pub fn conditions(&self) -> Ref<Vec<Val<PodCondition>>> {
        self.0.child("conditions")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
    pub fn reason(&self) -> Ref<String> {
        self.0.child("reason")
    }
    pub fn nominated_node_name(&self) -> Ref<String> {
        self.0.child("nominatedNodeName")
    }
    pub fn host_ip(&self) -> Ref<String> {
        self.0.child("hostIP")
    }
    pub fn host_i_ps(&self) -> Ref<Vec<Val<HostIP>>> {
        self.0.child("hostIPs")
    }
    pub fn pod_ip(&self) -> Ref<String> {
        self.0.child("podIP")
    }
    pub fn pod_i_ps(&self) -> Ref<Vec<Val<PodIP>>> {
        self.0.child("podIPs")
    }
    pub fn start_time(&self) -> Ref<String> {
        self.0.child("startTime")
    }
    pub fn init_container_statuses(&self) -> Ref<Vec<Val<ContainerStatus>>> {
        self.0.child("initContainerStatuses")
    }
    pub fn container_statuses(&self) -> Ref<Vec<Val<ContainerStatus>>> {
        self.0.child("containerStatuses")
    }
    pub fn qos_class(&self) -> Ref<String> {
        self.0.child("qosClass")
    }
    pub fn ephemeral_container_statuses(&self) -> Ref<Vec<Val<ContainerStatus>>> {
        self.0.child("ephemeralContainerStatuses")
    }
    pub fn resize(&self) -> Ref<String> {
        self.0.child("resize")
    }
    pub fn resource_claim_statuses(&self) -> Ref<Vec<Val<PodResourceClaimStatus>>> {
        self.0.child("resourceClaimStatuses")
    }
    pub fn extended_resource_claim_status(&self) -> PodExtendedResourceClaimStatusRef {
        PodExtendedResourceClaimStatusRef(self.0.child("extendedResourceClaimStatus"))
    }
    pub fn allocated_resources(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("allocatedResources")
    }
    pub fn resources(&self) -> ResourceRequirementsRef {
        ResourceRequirementsRef(self.0.child("resources"))
    }
    pub fn node_allocatable_resource_claim_statuses(&self) -> Ref<Vec<Val<NodeAllocatableResourceClaimStatus>>> {
        self.0.child("nodeAllocatableResourceClaimStatuses")
    }
    pub fn volume_health(&self) -> Ref<Vec<Val<PodVolumeHealth>>> {
        self.0.child("volumeHealth")
    }
}

/// PodTemplateSpec is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodTemplateSpec {
    pub metadata: Val<ObjectMeta>,
    pub spec: Val<PodSpec>,
}

impl IntoValue for PodTemplateSpec {
    fn into_value(self) -> Value {
        fields(vec![("metadata", self.metadata.into_value()), ("spec", self.spec.into_value())])
    }
}

impl From<PodTemplateSpec> for Val<PodTemplateSpec> {
    fn from(x: PodTemplateSpec) -> Self {
        as_val(x)
    }
}

/// PodTemplateSpecRef reads a PodTemplateSpec through its fields.
pub struct PodTemplateSpecRef(pub Ref<PodTemplateSpec>);

impl From<Ref<PodTemplateSpec>> for PodTemplateSpecRef {
    fn from(r: Ref<PodTemplateSpec>) -> Self {
        PodTemplateSpecRef(r)
    }
}

impl PodTemplateSpecRef {
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn spec(&self) -> PodSpecRef {
        PodSpecRef(self.0.child("spec"))
    }
}

/// PodVolumeHealth is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PodVolumeHealth {
    pub name: Val<String>,
    pub health_conditions: Val<Vec<Val<VolumeHealthCondition>>>,
    pub last_transition_time: Val<String>,
}

impl IntoValue for PodVolumeHealth {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("healthConditions", self.health_conditions.into_value()), ("lastTransitionTime", self.last_transition_time.into_value())])
    }
}

impl From<PodVolumeHealth> for Val<PodVolumeHealth> {
    fn from(x: PodVolumeHealth) -> Self {
        as_val(x)
    }
}

/// PodVolumeHealthRef reads a PodVolumeHealth through its fields.
pub struct PodVolumeHealthRef(pub Ref<PodVolumeHealth>);

impl From<Ref<PodVolumeHealth>> for PodVolumeHealthRef {
    fn from(r: Ref<PodVolumeHealth>) -> Self {
        PodVolumeHealthRef(r)
    }
}

impl PodVolumeHealthRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn health_conditions(&self) -> Ref<Vec<Val<VolumeHealthCondition>>> {
        self.0.child("healthConditions")
    }
    pub fn last_transition_time(&self) -> Ref<String> {
        self.0.child("lastTransitionTime")
    }
}

/// PortStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PortStatus {
    pub port: Val<i64>,
    pub protocol: Val<String>,
    pub error: Val<String>,
}

impl IntoValue for PortStatus {
    fn into_value(self) -> Value {
        fields(vec![("port", self.port.into_value()), ("protocol", self.protocol.into_value()), ("error", self.error.into_value())])
    }
}

impl From<PortStatus> for Val<PortStatus> {
    fn from(x: PortStatus) -> Self {
        as_val(x)
    }
}

/// PortStatusRef reads a PortStatus through its fields.
pub struct PortStatusRef(pub Ref<PortStatus>);

impl From<Ref<PortStatus>> for PortStatusRef {
    fn from(r: Ref<PortStatus>) -> Self {
        PortStatusRef(r)
    }
}

impl PortStatusRef {
    pub fn port(&self) -> Ref<i64> {
        self.0.child("port")
    }
    pub fn protocol(&self) -> Ref<String> {
        self.0.child("protocol")
    }
    pub fn error(&self) -> Ref<String> {
        self.0.child("error")
    }
}

/// PortworxVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PortworxVolumeSource {
    pub volume_id: Val<String>,
    pub fs_type: Val<String>,
    pub read_only: Val<bool>,
}

impl IntoValue for PortworxVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("volumeID", self.volume_id.into_value()), ("fsType", self.fs_type.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<PortworxVolumeSource> for Val<PortworxVolumeSource> {
    fn from(x: PortworxVolumeSource) -> Self {
        as_val(x)
    }
}

/// PortworxVolumeSourceRef reads a PortworxVolumeSource through its fields.
pub struct PortworxVolumeSourceRef(pub Ref<PortworxVolumeSource>);

impl From<Ref<PortworxVolumeSource>> for PortworxVolumeSourceRef {
    fn from(r: Ref<PortworxVolumeSource>) -> Self {
        PortworxVolumeSourceRef(r)
    }
}

impl PortworxVolumeSourceRef {
    pub fn volume_id(&self) -> Ref<String> {
        self.0.child("volumeID")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// PreferredSchedulingTerm is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct PreferredSchedulingTerm {
    pub weight: Val<i64>,
    pub preference: Val<NodeSelectorTerm>,
}

impl IntoValue for PreferredSchedulingTerm {
    fn into_value(self) -> Value {
        fields(vec![("weight", self.weight.into_value()), ("preference", self.preference.into_value())])
    }
}

impl From<PreferredSchedulingTerm> for Val<PreferredSchedulingTerm> {
    fn from(x: PreferredSchedulingTerm) -> Self {
        as_val(x)
    }
}

/// PreferredSchedulingTermRef reads a PreferredSchedulingTerm through its fields.
pub struct PreferredSchedulingTermRef(pub Ref<PreferredSchedulingTerm>);

impl From<Ref<PreferredSchedulingTerm>> for PreferredSchedulingTermRef {
    fn from(r: Ref<PreferredSchedulingTerm>) -> Self {
        PreferredSchedulingTermRef(r)
    }
}

impl PreferredSchedulingTermRef {
    pub fn weight(&self) -> Ref<i64> {
        self.0.child("weight")
    }
    pub fn preference(&self) -> NodeSelectorTermRef {
        NodeSelectorTermRef(self.0.child("preference"))
    }
}

/// Probe is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Probe {
    pub exec: Val<ExecAction>,
    pub http_get: Val<HTTPGetAction>,
    pub tcp_socket: Val<TCPSocketAction>,
    pub grpc: Val<GRPCAction>,
    pub initial_delay_seconds: Val<i64>,
    pub timeout_seconds: Val<i64>,
    pub period_seconds: Val<i64>,
    pub success_threshold: Val<i64>,
    pub failure_threshold: Val<i64>,
    pub termination_grace_period_seconds: Val<i64>,
}

impl IntoValue for Probe {
    fn into_value(self) -> Value {
        fields(vec![("exec", self.exec.into_value()), ("httpGet", self.http_get.into_value()), ("tcpSocket", self.tcp_socket.into_value()), ("grpc", self.grpc.into_value()), ("initialDelaySeconds", self.initial_delay_seconds.into_value()), ("timeoutSeconds", self.timeout_seconds.into_value()), ("periodSeconds", self.period_seconds.into_value()), ("successThreshold", self.success_threshold.into_value()), ("failureThreshold", self.failure_threshold.into_value()), ("terminationGracePeriodSeconds", self.termination_grace_period_seconds.into_value())])
    }
}

impl From<Probe> for Val<Probe> {
    fn from(x: Probe) -> Self {
        as_val(x)
    }
}

/// ProbeRef reads a Probe through its fields.
pub struct ProbeRef(pub Ref<Probe>);

impl From<Ref<Probe>> for ProbeRef {
    fn from(r: Ref<Probe>) -> Self {
        ProbeRef(r)
    }
}

impl ProbeRef {
    pub fn exec(&self) -> ExecActionRef {
        ExecActionRef(self.0.child("exec"))
    }
    pub fn http_get(&self) -> HTTPGetActionRef {
        HTTPGetActionRef(self.0.child("httpGet"))
    }
    pub fn tcp_socket(&self) -> TCPSocketActionRef {
        TCPSocketActionRef(self.0.child("tcpSocket"))
    }
    pub fn grpc(&self) -> GRPCActionRef {
        GRPCActionRef(self.0.child("grpc"))
    }
    pub fn initial_delay_seconds(&self) -> Ref<i64> {
        self.0.child("initialDelaySeconds")
    }
    pub fn timeout_seconds(&self) -> Ref<i64> {
        self.0.child("timeoutSeconds")
    }
    pub fn period_seconds(&self) -> Ref<i64> {
        self.0.child("periodSeconds")
    }
    pub fn success_threshold(&self) -> Ref<i64> {
        self.0.child("successThreshold")
    }
    pub fn failure_threshold(&self) -> Ref<i64> {
        self.0.child("failureThreshold")
    }
    pub fn termination_grace_period_seconds(&self) -> Ref<i64> {
        self.0.child("terminationGracePeriodSeconds")
    }
}

/// ProbeHandler is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ProbeHandler {
    pub exec: Val<ExecAction>,
    pub http_get: Val<HTTPGetAction>,
    pub tcp_socket: Val<TCPSocketAction>,
    pub grpc: Val<GRPCAction>,
}

impl IntoValue for ProbeHandler {
    fn into_value(self) -> Value {
        fields(vec![("exec", self.exec.into_value()), ("httpGet", self.http_get.into_value()), ("tcpSocket", self.tcp_socket.into_value()), ("grpc", self.grpc.into_value())])
    }
}

impl From<ProbeHandler> for Val<ProbeHandler> {
    fn from(x: ProbeHandler) -> Self {
        as_val(x)
    }
}

/// ProbeHandlerRef reads a ProbeHandler through its fields.
pub struct ProbeHandlerRef(pub Ref<ProbeHandler>);

impl From<Ref<ProbeHandler>> for ProbeHandlerRef {
    fn from(r: Ref<ProbeHandler>) -> Self {
        ProbeHandlerRef(r)
    }
}

impl ProbeHandlerRef {
    pub fn exec(&self) -> ExecActionRef {
        ExecActionRef(self.0.child("exec"))
    }
    pub fn http_get(&self) -> HTTPGetActionRef {
        HTTPGetActionRef(self.0.child("httpGet"))
    }
    pub fn tcp_socket(&self) -> TCPSocketActionRef {
        TCPSocketActionRef(self.0.child("tcpSocket"))
    }
    pub fn grpc(&self) -> GRPCActionRef {
        GRPCActionRef(self.0.child("grpc"))
    }
}

/// ProjectedVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ProjectedVolumeSource {
    pub sources: Val<Vec<Val<VolumeProjection>>>,
    pub default_mode: Val<i64>,
    pub default_user: Val<i64>,
}

impl IntoValue for ProjectedVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("sources", self.sources.into_value()), ("defaultMode", self.default_mode.into_value()), ("defaultUser", self.default_user.into_value())])
    }
}

impl From<ProjectedVolumeSource> for Val<ProjectedVolumeSource> {
    fn from(x: ProjectedVolumeSource) -> Self {
        as_val(x)
    }
}

/// ProjectedVolumeSourceRef reads a ProjectedVolumeSource through its fields.
pub struct ProjectedVolumeSourceRef(pub Ref<ProjectedVolumeSource>);

impl From<Ref<ProjectedVolumeSource>> for ProjectedVolumeSourceRef {
    fn from(r: Ref<ProjectedVolumeSource>) -> Self {
        ProjectedVolumeSourceRef(r)
    }
}

impl ProjectedVolumeSourceRef {
    pub fn sources(&self) -> Ref<Vec<Val<VolumeProjection>>> {
        self.0.child("sources")
    }
    pub fn default_mode(&self) -> Ref<i64> {
        self.0.child("defaultMode")
    }
    pub fn default_user(&self) -> Ref<i64> {
        self.0.child("defaultUser")
    }
}

/// QuobyteVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct QuobyteVolumeSource {
    pub registry: Val<String>,
    pub volume: Val<String>,
    pub read_only: Val<bool>,
    pub user: Val<String>,
    pub group: Val<String>,
    pub tenant: Val<String>,
}

impl IntoValue for QuobyteVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("registry", self.registry.into_value()), ("volume", self.volume.into_value()), ("readOnly", self.read_only.into_value()), ("user", self.user.into_value()), ("group", self.group.into_value()), ("tenant", self.tenant.into_value())])
    }
}

impl From<QuobyteVolumeSource> for Val<QuobyteVolumeSource> {
    fn from(x: QuobyteVolumeSource) -> Self {
        as_val(x)
    }
}

/// QuobyteVolumeSourceRef reads a QuobyteVolumeSource through its fields.
pub struct QuobyteVolumeSourceRef(pub Ref<QuobyteVolumeSource>);

impl From<Ref<QuobyteVolumeSource>> for QuobyteVolumeSourceRef {
    fn from(r: Ref<QuobyteVolumeSource>) -> Self {
        QuobyteVolumeSourceRef(r)
    }
}

impl QuobyteVolumeSourceRef {
    pub fn registry(&self) -> Ref<String> {
        self.0.child("registry")
    }
    pub fn volume(&self) -> Ref<String> {
        self.0.child("volume")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn user(&self) -> Ref<String> {
        self.0.child("user")
    }
    pub fn group(&self) -> Ref<String> {
        self.0.child("group")
    }
    pub fn tenant(&self) -> Ref<String> {
        self.0.child("tenant")
    }
}

/// RBDVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct RBDVolumeSource {
    pub monitors: Val<Vec<Val<String>>>,
    pub image: Val<String>,
    pub fs_type: Val<String>,
    pub pool: Val<String>,
    pub user: Val<String>,
    pub keyring: Val<String>,
    pub secret_ref: Val<LocalObjectReference>,
    pub read_only: Val<bool>,
}

impl IntoValue for RBDVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("monitors", self.monitors.into_value()), ("image", self.image.into_value()), ("fsType", self.fs_type.into_value()), ("pool", self.pool.into_value()), ("user", self.user.into_value()), ("keyring", self.keyring.into_value()), ("secretRef", self.secret_ref.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<RBDVolumeSource> for Val<RBDVolumeSource> {
    fn from(x: RBDVolumeSource) -> Self {
        as_val(x)
    }
}

/// RBDVolumeSourceRef reads a RBDVolumeSource through its fields.
pub struct RBDVolumeSourceRef(pub Ref<RBDVolumeSource>);

impl From<Ref<RBDVolumeSource>> for RBDVolumeSourceRef {
    fn from(r: Ref<RBDVolumeSource>) -> Self {
        RBDVolumeSourceRef(r)
    }
}

impl RBDVolumeSourceRef {
    pub fn monitors(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("monitors")
    }
    pub fn image(&self) -> Ref<String> {
        self.0.child("image")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn pool(&self) -> Ref<String> {
        self.0.child("pool")
    }
    pub fn user(&self) -> Ref<String> {
        self.0.child("user")
    }
    pub fn keyring(&self) -> Ref<String> {
        self.0.child("keyring")
    }
    pub fn secret_ref(&self) -> LocalObjectReferenceRef {
        LocalObjectReferenceRef(self.0.child("secretRef"))
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// ResourceClaim is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ResourceClaim {
    pub name: Val<String>,
    pub request: Val<String>,
}

impl IntoValue for ResourceClaim {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("request", self.request.into_value())])
    }
}

impl From<ResourceClaim> for Val<ResourceClaim> {
    fn from(x: ResourceClaim) -> Self {
        as_val(x)
    }
}

/// ResourceClaimRef reads a ResourceClaim through its fields.
pub struct ResourceClaimRef(pub Ref<ResourceClaim>);

impl From<Ref<ResourceClaim>> for ResourceClaimRef {
    fn from(r: Ref<ResourceClaim>) -> Self {
        ResourceClaimRef(r)
    }
}

impl ResourceClaimRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn request(&self) -> Ref<String> {
        self.0.child("request")
    }
}

/// ResourceFieldSelector is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ResourceFieldSelector {
    pub container_name: Val<String>,
    pub resource: Val<String>,
    pub divisor: Val<String>,
}

impl IntoValue for ResourceFieldSelector {
    fn into_value(self) -> Value {
        fields(vec![("containerName", self.container_name.into_value()), ("resource", self.resource.into_value()), ("divisor", self.divisor.into_value())])
    }
}

impl From<ResourceFieldSelector> for Val<ResourceFieldSelector> {
    fn from(x: ResourceFieldSelector) -> Self {
        as_val(x)
    }
}

/// ResourceFieldSelectorRef reads a ResourceFieldSelector through its fields.
pub struct ResourceFieldSelectorRef(pub Ref<ResourceFieldSelector>);

impl From<Ref<ResourceFieldSelector>> for ResourceFieldSelectorRef {
    fn from(r: Ref<ResourceFieldSelector>) -> Self {
        ResourceFieldSelectorRef(r)
    }
}

impl ResourceFieldSelectorRef {
    pub fn container_name(&self) -> Ref<String> {
        self.0.child("containerName")
    }
    pub fn resource(&self) -> Ref<String> {
        self.0.child("resource")
    }
    pub fn divisor(&self) -> Ref<String> {
        self.0.child("divisor")
    }
}

/// ResourceHealth is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ResourceHealth {
    pub resource_id: Val<String>,
    pub health: Val<String>,
    pub message: Val<String>,
}

impl IntoValue for ResourceHealth {
    fn into_value(self) -> Value {
        fields(vec![("resourceID", self.resource_id.into_value()), ("health", self.health.into_value()), ("message", self.message.into_value())])
    }
}

impl From<ResourceHealth> for Val<ResourceHealth> {
    fn from(x: ResourceHealth) -> Self {
        as_val(x)
    }
}

/// ResourceHealthRef reads a ResourceHealth through its fields.
pub struct ResourceHealthRef(pub Ref<ResourceHealth>);

impl From<Ref<ResourceHealth>> for ResourceHealthRef {
    fn from(r: Ref<ResourceHealth>) -> Self {
        ResourceHealthRef(r)
    }
}

impl ResourceHealthRef {
    pub fn resource_id(&self) -> Ref<String> {
        self.0.child("resourceID")
    }
    pub fn health(&self) -> Ref<String> {
        self.0.child("health")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// ResourceRequirements is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ResourceRequirements {
    pub limits: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub requests: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub claims: Val<Vec<Val<ResourceClaim>>>,
}

impl IntoValue for ResourceRequirements {
    fn into_value(self) -> Value {
        fields(vec![("limits", self.limits.into_value()), ("requests", self.requests.into_value()), ("claims", self.claims.into_value())])
    }
}

impl From<ResourceRequirements> for Val<ResourceRequirements> {
    fn from(x: ResourceRequirements) -> Self {
        as_val(x)
    }
}

/// ResourceRequirementsRef reads a ResourceRequirements through its fields.
pub struct ResourceRequirementsRef(pub Ref<ResourceRequirements>);

impl From<Ref<ResourceRequirements>> for ResourceRequirementsRef {
    fn from(r: Ref<ResourceRequirements>) -> Self {
        ResourceRequirementsRef(r)
    }
}

impl ResourceRequirementsRef {
    pub fn limits(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("limits")
    }
    pub fn requests(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("requests")
    }
    pub fn claims(&self) -> Ref<Vec<Val<ResourceClaim>>> {
        self.0.child("claims")
    }
}

/// ResourceStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ResourceStatus {
    pub name: Val<String>,
    pub resources: Val<Vec<Val<ResourceHealth>>>,
}

impl IntoValue for ResourceStatus {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("resources", self.resources.into_value())])
    }
}

impl From<ResourceStatus> for Val<ResourceStatus> {
    fn from(x: ResourceStatus) -> Self {
        as_val(x)
    }
}

/// ResourceStatusRef reads a ResourceStatus through its fields.
pub struct ResourceStatusRef(pub Ref<ResourceStatus>);

impl From<Ref<ResourceStatus>> for ResourceStatusRef {
    fn from(r: Ref<ResourceStatus>) -> Self {
        ResourceStatusRef(r)
    }
}

impl ResourceStatusRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn resources(&self) -> Ref<Vec<Val<ResourceHealth>>> {
        self.0.child("resources")
    }
}

/// RollingUpdateDeployment is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct RollingUpdateDeployment {
    pub max_unavailable: Val<IntOrString>,
    pub max_surge: Val<IntOrString>,
}

impl IntoValue for RollingUpdateDeployment {
    fn into_value(self) -> Value {
        fields(vec![("maxUnavailable", self.max_unavailable.into_value()), ("maxSurge", self.max_surge.into_value())])
    }
}

impl From<RollingUpdateDeployment> for Val<RollingUpdateDeployment> {
    fn from(x: RollingUpdateDeployment) -> Self {
        as_val(x)
    }
}

/// RollingUpdateDeploymentRef reads a RollingUpdateDeployment through its fields.
pub struct RollingUpdateDeploymentRef(pub Ref<RollingUpdateDeployment>);

impl From<Ref<RollingUpdateDeployment>> for RollingUpdateDeploymentRef {
    fn from(r: Ref<RollingUpdateDeployment>) -> Self {
        RollingUpdateDeploymentRef(r)
    }
}

impl RollingUpdateDeploymentRef {
    pub fn max_unavailable(&self) -> Ref<IntOrString> {
        self.0.child("maxUnavailable")
    }
    pub fn max_surge(&self) -> Ref<IntOrString> {
        self.0.child("maxSurge")
    }
}

/// SELinuxOptions is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SELinuxOptions {
    pub user: Val<String>,
    pub role: Val<String>,
    pub r#type: Val<String>,
    pub level: Val<String>,
}

impl IntoValue for SELinuxOptions {
    fn into_value(self) -> Value {
        fields(vec![("user", self.user.into_value()), ("role", self.role.into_value()), ("type", self.r#type.into_value()), ("level", self.level.into_value())])
    }
}

impl From<SELinuxOptions> for Val<SELinuxOptions> {
    fn from(x: SELinuxOptions) -> Self {
        as_val(x)
    }
}

/// SELinuxOptionsRef reads a SELinuxOptions through its fields.
pub struct SELinuxOptionsRef(pub Ref<SELinuxOptions>);

impl From<Ref<SELinuxOptions>> for SELinuxOptionsRef {
    fn from(r: Ref<SELinuxOptions>) -> Self {
        SELinuxOptionsRef(r)
    }
}

impl SELinuxOptionsRef {
    pub fn user(&self) -> Ref<String> {
        self.0.child("user")
    }
    pub fn role(&self) -> Ref<String> {
        self.0.child("role")
    }
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn level(&self) -> Ref<String> {
        self.0.child("level")
    }
}

/// ScaleIOVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ScaleIOVolumeSource {
    pub gateway: Val<String>,
    pub system: Val<String>,
    pub secret_ref: Val<LocalObjectReference>,
    pub ssl_enabled: Val<bool>,
    pub protection_domain: Val<String>,
    pub storage_pool: Val<String>,
    pub storage_mode: Val<String>,
    pub volume_name: Val<String>,
    pub fs_type: Val<String>,
    pub read_only: Val<bool>,
}

impl IntoValue for ScaleIOVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("gateway", self.gateway.into_value()), ("system", self.system.into_value()), ("secretRef", self.secret_ref.into_value()), ("sslEnabled", self.ssl_enabled.into_value()), ("protectionDomain", self.protection_domain.into_value()), ("storagePool", self.storage_pool.into_value()), ("storageMode", self.storage_mode.into_value()), ("volumeName", self.volume_name.into_value()), ("fsType", self.fs_type.into_value()), ("readOnly", self.read_only.into_value())])
    }
}

impl From<ScaleIOVolumeSource> for Val<ScaleIOVolumeSource> {
    fn from(x: ScaleIOVolumeSource) -> Self {
        as_val(x)
    }
}

/// ScaleIOVolumeSourceRef reads a ScaleIOVolumeSource through its fields.
pub struct ScaleIOVolumeSourceRef(pub Ref<ScaleIOVolumeSource>);

impl From<Ref<ScaleIOVolumeSource>> for ScaleIOVolumeSourceRef {
    fn from(r: Ref<ScaleIOVolumeSource>) -> Self {
        ScaleIOVolumeSourceRef(r)
    }
}

impl ScaleIOVolumeSourceRef {
    pub fn gateway(&self) -> Ref<String> {
        self.0.child("gateway")
    }
    pub fn system(&self) -> Ref<String> {
        self.0.child("system")
    }
    pub fn secret_ref(&self) -> LocalObjectReferenceRef {
        LocalObjectReferenceRef(self.0.child("secretRef"))
    }
    pub fn ssl_enabled(&self) -> Ref<bool> {
        self.0.child("sslEnabled")
    }
    pub fn protection_domain(&self) -> Ref<String> {
        self.0.child("protectionDomain")
    }
    pub fn storage_pool(&self) -> Ref<String> {
        self.0.child("storagePool")
    }
    pub fn storage_mode(&self) -> Ref<String> {
        self.0.child("storageMode")
    }
    pub fn volume_name(&self) -> Ref<String> {
        self.0.child("volumeName")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
}

/// SeccompProfile is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SeccompProfile {
    pub r#type: Val<String>,
    pub localhost_profile: Val<String>,
}

impl IntoValue for SeccompProfile {
    fn into_value(self) -> Value {
        fields(vec![("type", self.r#type.into_value()), ("localhostProfile", self.localhost_profile.into_value())])
    }
}

impl From<SeccompProfile> for Val<SeccompProfile> {
    fn from(x: SeccompProfile) -> Self {
        as_val(x)
    }
}

/// SeccompProfileRef reads a SeccompProfile through its fields.
pub struct SeccompProfileRef(pub Ref<SeccompProfile>);

impl From<Ref<SeccompProfile>> for SeccompProfileRef {
    fn from(r: Ref<SeccompProfile>) -> Self {
        SeccompProfileRef(r)
    }
}

impl SeccompProfileRef {
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn localhost_profile(&self) -> Ref<String> {
        self.0.child("localhostProfile")
    }
}

/// Secret is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Secret {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub metadata: Val<ObjectMeta>,
    pub immutable: Val<bool>,
    pub data: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub string_data: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub r#type: Val<String>,
}

impl IntoValue for Secret {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value()), ("immutable", self.immutable.into_value()), ("data", self.data.into_value()), ("stringData", self.string_data.into_value()), ("type", self.r#type.into_value())])
    }
}

impl From<Secret> for Val<Secret> {
    fn from(x: Secret) -> Self {
        as_val(x)
    }
}

/// SecretRef reads a Secret through its fields.
pub struct SecretRef(pub Ref<Secret>);

impl From<Ref<Secret>> for SecretRef {
    fn from(r: Ref<Secret>) -> Self {
        SecretRef(r)
    }
}

impl SecretRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn immutable(&self) -> Ref<bool> {
        self.0.child("immutable")
    }
    pub fn data(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("data")
    }
    pub fn string_data(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("stringData")
    }
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
}

/// SecretEnvSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SecretEnvSource {
    pub name: Val<String>,
    pub optional: Val<bool>,
}

impl IntoValue for SecretEnvSource {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("optional", self.optional.into_value())])
    }
}

impl From<SecretEnvSource> for Val<SecretEnvSource> {
    fn from(x: SecretEnvSource) -> Self {
        as_val(x)
    }
}

/// SecretEnvSourceRef reads a SecretEnvSource through its fields.
pub struct SecretEnvSourceRef(pub Ref<SecretEnvSource>);

impl From<Ref<SecretEnvSource>> for SecretEnvSourceRef {
    fn from(r: Ref<SecretEnvSource>) -> Self {
        SecretEnvSourceRef(r)
    }
}

impl SecretEnvSourceRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
}

/// SecretKeySelector is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SecretKeySelector {
    pub name: Val<String>,
    pub key: Val<String>,
    pub optional: Val<bool>,
}

impl IntoValue for SecretKeySelector {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("key", self.key.into_value()), ("optional", self.optional.into_value())])
    }
}

impl From<SecretKeySelector> for Val<SecretKeySelector> {
    fn from(x: SecretKeySelector) -> Self {
        as_val(x)
    }
}

/// SecretKeySelectorRef reads a SecretKeySelector through its fields.
pub struct SecretKeySelectorRef(pub Ref<SecretKeySelector>);

impl From<Ref<SecretKeySelector>> for SecretKeySelectorRef {
    fn from(r: Ref<SecretKeySelector>) -> Self {
        SecretKeySelectorRef(r)
    }
}

impl SecretKeySelectorRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
}

/// SecretProjection is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SecretProjection {
    pub name: Val<String>,
    pub items: Val<Vec<Val<KeyToPath>>>,
    pub optional: Val<bool>,
}

impl IntoValue for SecretProjection {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("items", self.items.into_value()), ("optional", self.optional.into_value())])
    }
}

impl From<SecretProjection> for Val<SecretProjection> {
    fn from(x: SecretProjection) -> Self {
        as_val(x)
    }
}

/// SecretProjectionRef reads a SecretProjection through its fields.
pub struct SecretProjectionRef(pub Ref<SecretProjection>);

impl From<Ref<SecretProjection>> for SecretProjectionRef {
    fn from(r: Ref<SecretProjection>) -> Self {
        SecretProjectionRef(r)
    }
}

impl SecretProjectionRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn items(&self) -> Ref<Vec<Val<KeyToPath>>> {
        self.0.child("items")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
}

/// SecretVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SecretVolumeSource {
    pub secret_name: Val<String>,
    pub items: Val<Vec<Val<KeyToPath>>>,
    pub default_mode: Val<i64>,
    pub optional: Val<bool>,
    pub default_user: Val<i64>,
}

impl IntoValue for SecretVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("secretName", self.secret_name.into_value()), ("items", self.items.into_value()), ("defaultMode", self.default_mode.into_value()), ("optional", self.optional.into_value()), ("defaultUser", self.default_user.into_value())])
    }
}

impl From<SecretVolumeSource> for Val<SecretVolumeSource> {
    fn from(x: SecretVolumeSource) -> Self {
        as_val(x)
    }
}

/// SecretVolumeSourceRef reads a SecretVolumeSource through its fields.
pub struct SecretVolumeSourceRef(pub Ref<SecretVolumeSource>);

impl From<Ref<SecretVolumeSource>> for SecretVolumeSourceRef {
    fn from(r: Ref<SecretVolumeSource>) -> Self {
        SecretVolumeSourceRef(r)
    }
}

impl SecretVolumeSourceRef {
    pub fn secret_name(&self) -> Ref<String> {
        self.0.child("secretName")
    }
    pub fn items(&self) -> Ref<Vec<Val<KeyToPath>>> {
        self.0.child("items")
    }
    pub fn default_mode(&self) -> Ref<i64> {
        self.0.child("defaultMode")
    }
    pub fn optional(&self) -> Ref<bool> {
        self.0.child("optional")
    }
    pub fn default_user(&self) -> Ref<i64> {
        self.0.child("defaultUser")
    }
}

/// SecurityContext is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SecurityContext {
    pub capabilities: Val<Capabilities>,
    pub privileged: Val<bool>,
    pub se_linux_options: Val<SELinuxOptions>,
    pub windows_options: Val<WindowsSecurityContextOptions>,
    pub run_as_user: Val<i64>,
    pub run_as_group: Val<i64>,
    pub run_as_non_root: Val<bool>,
    pub read_only_root_filesystem: Val<bool>,
    pub allow_privilege_escalation: Val<bool>,
    pub proc_mount: Val<String>,
    pub seccomp_profile: Val<SeccompProfile>,
    pub app_armor_profile: Val<AppArmorProfile>,
}

impl IntoValue for SecurityContext {
    fn into_value(self) -> Value {
        fields(vec![("capabilities", self.capabilities.into_value()), ("privileged", self.privileged.into_value()), ("seLinuxOptions", self.se_linux_options.into_value()), ("windowsOptions", self.windows_options.into_value()), ("runAsUser", self.run_as_user.into_value()), ("runAsGroup", self.run_as_group.into_value()), ("runAsNonRoot", self.run_as_non_root.into_value()), ("readOnlyRootFilesystem", self.read_only_root_filesystem.into_value()), ("allowPrivilegeEscalation", self.allow_privilege_escalation.into_value()), ("procMount", self.proc_mount.into_value()), ("seccompProfile", self.seccomp_profile.into_value()), ("appArmorProfile", self.app_armor_profile.into_value())])
    }
}

impl From<SecurityContext> for Val<SecurityContext> {
    fn from(x: SecurityContext) -> Self {
        as_val(x)
    }
}

/// SecurityContextRef reads a SecurityContext through its fields.
pub struct SecurityContextRef(pub Ref<SecurityContext>);

impl From<Ref<SecurityContext>> for SecurityContextRef {
    fn from(r: Ref<SecurityContext>) -> Self {
        SecurityContextRef(r)
    }
}

impl SecurityContextRef {
    pub fn capabilities(&self) -> CapabilitiesRef {
        CapabilitiesRef(self.0.child("capabilities"))
    }
    pub fn privileged(&self) -> Ref<bool> {
        self.0.child("privileged")
    }
    pub fn se_linux_options(&self) -> SELinuxOptionsRef {
        SELinuxOptionsRef(self.0.child("seLinuxOptions"))
    }
    pub fn windows_options(&self) -> WindowsSecurityContextOptionsRef {
        WindowsSecurityContextOptionsRef(self.0.child("windowsOptions"))
    }
    pub fn run_as_user(&self) -> Ref<i64> {
        self.0.child("runAsUser")
    }
    pub fn run_as_group(&self) -> Ref<i64> {
        self.0.child("runAsGroup")
    }
    pub fn run_as_non_root(&self) -> Ref<bool> {
        self.0.child("runAsNonRoot")
    }
    pub fn read_only_root_filesystem(&self) -> Ref<bool> {
        self.0.child("readOnlyRootFilesystem")
    }
    pub fn allow_privilege_escalation(&self) -> Ref<bool> {
        self.0.child("allowPrivilegeEscalation")
    }
    pub fn proc_mount(&self) -> Ref<String> {
        self.0.child("procMount")
    }
    pub fn seccomp_profile(&self) -> SeccompProfileRef {
        SeccompProfileRef(self.0.child("seccompProfile"))
    }
    pub fn app_armor_profile(&self) -> AppArmorProfileRef {
        AppArmorProfileRef(self.0.child("appArmorProfile"))
    }
}

/// Service is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Service {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub metadata: Val<ObjectMeta>,
    pub spec: Val<ServiceSpec>,
    pub status: Val<ServiceStatus>,
}

impl IntoValue for Service {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value()), ("spec", self.spec.into_value()), ("status", self.status.into_value())])
    }
}

impl From<Service> for Val<Service> {
    fn from(x: Service) -> Self {
        as_val(x)
    }
}

/// ServiceRef reads a Service through its fields.
pub struct ServiceRef(pub Ref<Service>);

impl From<Ref<Service>> for ServiceRef {
    fn from(r: Ref<Service>) -> Self {
        ServiceRef(r)
    }
}

impl ServiceRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn spec(&self) -> ServiceSpecRef {
        ServiceSpecRef(self.0.child("spec"))
    }
    pub fn status(&self) -> ServiceStatusRef {
        ServiceStatusRef(self.0.child("status"))
    }
}

/// ServiceAccount is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ServiceAccount {
    pub api_version: Val<String>,
    pub kind: Val<String>,
    pub metadata: Val<ObjectMeta>,
    pub secrets: Val<Vec<Val<ObjectReference>>>,
    pub image_pull_secrets: Val<Vec<Val<LocalObjectReference>>>,
    pub automount_service_account_token: Val<bool>,
}

impl IntoValue for ServiceAccount {
    fn into_value(self) -> Value {
        fields(vec![("apiVersion", self.api_version.into_value()), ("kind", self.kind.into_value()), ("metadata", self.metadata.into_value()), ("secrets", self.secrets.into_value()), ("imagePullSecrets", self.image_pull_secrets.into_value()), ("automountServiceAccountToken", self.automount_service_account_token.into_value())])
    }
}

impl From<ServiceAccount> for Val<ServiceAccount> {
    fn from(x: ServiceAccount) -> Self {
        as_val(x)
    }
}

/// ServiceAccountRef reads a ServiceAccount through its fields.
pub struct ServiceAccountRef(pub Ref<ServiceAccount>);

impl From<Ref<ServiceAccount>> for ServiceAccountRef {
    fn from(r: Ref<ServiceAccount>) -> Self {
        ServiceAccountRef(r)
    }
}

impl ServiceAccountRef {
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn metadata(&self) -> ObjectMetaRef {
        ObjectMetaRef(self.0.child("metadata"))
    }
    pub fn secrets(&self) -> Ref<Vec<Val<ObjectReference>>> {
        self.0.child("secrets")
    }
    pub fn image_pull_secrets(&self) -> Ref<Vec<Val<LocalObjectReference>>> {
        self.0.child("imagePullSecrets")
    }
    pub fn automount_service_account_token(&self) -> Ref<bool> {
        self.0.child("automountServiceAccountToken")
    }
}

/// ServiceAccountTokenProjection is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ServiceAccountTokenProjection {
    pub audience: Val<String>,
    pub expiration_seconds: Val<i64>,
    pub path: Val<String>,
    pub user: Val<i64>,
}

impl IntoValue for ServiceAccountTokenProjection {
    fn into_value(self) -> Value {
        fields(vec![("audience", self.audience.into_value()), ("expirationSeconds", self.expiration_seconds.into_value()), ("path", self.path.into_value()), ("user", self.user.into_value())])
    }
}

impl From<ServiceAccountTokenProjection> for Val<ServiceAccountTokenProjection> {
    fn from(x: ServiceAccountTokenProjection) -> Self {
        as_val(x)
    }
}

/// ServiceAccountTokenProjectionRef reads a ServiceAccountTokenProjection through its fields.
pub struct ServiceAccountTokenProjectionRef(pub Ref<ServiceAccountTokenProjection>);

impl From<Ref<ServiceAccountTokenProjection>> for ServiceAccountTokenProjectionRef {
    fn from(r: Ref<ServiceAccountTokenProjection>) -> Self {
        ServiceAccountTokenProjectionRef(r)
    }
}

impl ServiceAccountTokenProjectionRef {
    pub fn audience(&self) -> Ref<String> {
        self.0.child("audience")
    }
    pub fn expiration_seconds(&self) -> Ref<i64> {
        self.0.child("expirationSeconds")
    }
    pub fn path(&self) -> Ref<String> {
        self.0.child("path")
    }
    pub fn user(&self) -> Ref<i64> {
        self.0.child("user")
    }
}

/// ServicePort is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ServicePort {
    pub name: Val<String>,
    pub protocol: Val<String>,
    pub app_protocol: Val<String>,
    pub port: Val<i64>,
    pub target_port: Val<IntOrString>,
    pub node_port: Val<i64>,
}

impl IntoValue for ServicePort {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("protocol", self.protocol.into_value()), ("appProtocol", self.app_protocol.into_value()), ("port", self.port.into_value()), ("targetPort", self.target_port.into_value()), ("nodePort", self.node_port.into_value())])
    }
}

impl From<ServicePort> for Val<ServicePort> {
    fn from(x: ServicePort) -> Self {
        as_val(x)
    }
}

/// ServicePortRef reads a ServicePort through its fields.
pub struct ServicePortRef(pub Ref<ServicePort>);

impl From<Ref<ServicePort>> for ServicePortRef {
    fn from(r: Ref<ServicePort>) -> Self {
        ServicePortRef(r)
    }
}

impl ServicePortRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn protocol(&self) -> Ref<String> {
        self.0.child("protocol")
    }
    pub fn app_protocol(&self) -> Ref<String> {
        self.0.child("appProtocol")
    }
    pub fn port(&self) -> Ref<i64> {
        self.0.child("port")
    }
    pub fn target_port(&self) -> Ref<IntOrString> {
        self.0.child("targetPort")
    }
    pub fn node_port(&self) -> Ref<i64> {
        self.0.child("nodePort")
    }
}

/// ServiceSpec is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ServiceSpec {
    pub ports: Val<Vec<Val<ServicePort>>>,
    pub selector: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub cluster_ip: Val<String>,
    pub cluster_i_ps: Val<Vec<Val<String>>>,
    pub r#type: Val<String>,
    pub external_i_ps: Val<Vec<Val<String>>>,
    pub session_affinity: Val<String>,
    pub load_balancer_ip: Val<String>,
    pub load_balancer_source_ranges: Val<Vec<Val<String>>>,
    pub external_name: Val<String>,
    pub external_traffic_policy: Val<String>,
    pub health_check_node_port: Val<i64>,
    pub publish_not_ready_addresses: Val<bool>,
    pub session_affinity_config: Val<SessionAffinityConfig>,
    pub ip_families: Val<Vec<Val<String>>>,
    pub ip_family_policy: Val<String>,
    pub allocate_load_balancer_node_ports: Val<bool>,
    pub load_balancer_class: Val<String>,
    pub internal_traffic_policy: Val<String>,
    pub traffic_distribution: Val<String>,
}

impl IntoValue for ServiceSpec {
    fn into_value(self) -> Value {
        fields(vec![("ports", self.ports.into_value()), ("selector", self.selector.into_value()), ("clusterIP", self.cluster_ip.into_value()), ("clusterIPs", self.cluster_i_ps.into_value()), ("type", self.r#type.into_value()), ("externalIPs", self.external_i_ps.into_value()), ("sessionAffinity", self.session_affinity.into_value()), ("loadBalancerIP", self.load_balancer_ip.into_value()), ("loadBalancerSourceRanges", self.load_balancer_source_ranges.into_value()), ("externalName", self.external_name.into_value()), ("externalTrafficPolicy", self.external_traffic_policy.into_value()), ("healthCheckNodePort", self.health_check_node_port.into_value()), ("publishNotReadyAddresses", self.publish_not_ready_addresses.into_value()), ("sessionAffinityConfig", self.session_affinity_config.into_value()), ("ipFamilies", self.ip_families.into_value()), ("ipFamilyPolicy", self.ip_family_policy.into_value()), ("allocateLoadBalancerNodePorts", self.allocate_load_balancer_node_ports.into_value()), ("loadBalancerClass", self.load_balancer_class.into_value()), ("internalTrafficPolicy", self.internal_traffic_policy.into_value()), ("trafficDistribution", self.traffic_distribution.into_value())])
    }
}

impl From<ServiceSpec> for Val<ServiceSpec> {
    fn from(x: ServiceSpec) -> Self {
        as_val(x)
    }
}

/// ServiceSpecRef reads a ServiceSpec through its fields.
pub struct ServiceSpecRef(pub Ref<ServiceSpec>);

impl From<Ref<ServiceSpec>> for ServiceSpecRef {
    fn from(r: Ref<ServiceSpec>) -> Self {
        ServiceSpecRef(r)
    }
}

impl ServiceSpecRef {
    pub fn ports(&self) -> Ref<Vec<Val<ServicePort>>> {
        self.0.child("ports")
    }
    pub fn selector(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("selector")
    }
    pub fn cluster_ip(&self) -> Ref<String> {
        self.0.child("clusterIP")
    }
    pub fn cluster_i_ps(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("clusterIPs")
    }
    pub fn r#type(&self) -> Ref<String> {
        self.0.child("type")
    }
    pub fn external_i_ps(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("externalIPs")
    }
    pub fn session_affinity(&self) -> Ref<String> {
        self.0.child("sessionAffinity")
    }
    pub fn load_balancer_ip(&self) -> Ref<String> {
        self.0.child("loadBalancerIP")
    }
    pub fn load_balancer_source_ranges(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("loadBalancerSourceRanges")
    }
    pub fn external_name(&self) -> Ref<String> {
        self.0.child("externalName")
    }
    pub fn external_traffic_policy(&self) -> Ref<String> {
        self.0.child("externalTrafficPolicy")
    }
    pub fn health_check_node_port(&self) -> Ref<i64> {
        self.0.child("healthCheckNodePort")
    }
    pub fn publish_not_ready_addresses(&self) -> Ref<bool> {
        self.0.child("publishNotReadyAddresses")
    }
    pub fn session_affinity_config(&self) -> SessionAffinityConfigRef {
        SessionAffinityConfigRef(self.0.child("sessionAffinityConfig"))
    }
    pub fn ip_families(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("ipFamilies")
    }
    pub fn ip_family_policy(&self) -> Ref<String> {
        self.0.child("ipFamilyPolicy")
    }
    pub fn allocate_load_balancer_node_ports(&self) -> Ref<bool> {
        self.0.child("allocateLoadBalancerNodePorts")
    }
    pub fn load_balancer_class(&self) -> Ref<String> {
        self.0.child("loadBalancerClass")
    }
    pub fn internal_traffic_policy(&self) -> Ref<String> {
        self.0.child("internalTrafficPolicy")
    }
    pub fn traffic_distribution(&self) -> Ref<String> {
        self.0.child("trafficDistribution")
    }
}

/// ServiceStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct ServiceStatus {
    pub load_balancer: Val<LoadBalancerStatus>,
    pub conditions: Val<Vec<Val<Condition>>>,
}

impl IntoValue for ServiceStatus {
    fn into_value(self) -> Value {
        fields(vec![("loadBalancer", self.load_balancer.into_value()), ("conditions", self.conditions.into_value())])
    }
}

impl From<ServiceStatus> for Val<ServiceStatus> {
    fn from(x: ServiceStatus) -> Self {
        as_val(x)
    }
}

/// ServiceStatusRef reads a ServiceStatus through its fields.
pub struct ServiceStatusRef(pub Ref<ServiceStatus>);

impl From<Ref<ServiceStatus>> for ServiceStatusRef {
    fn from(r: Ref<ServiceStatus>) -> Self {
        ServiceStatusRef(r)
    }
}

impl ServiceStatusRef {
    pub fn load_balancer(&self) -> LoadBalancerStatusRef {
        LoadBalancerStatusRef(self.0.child("loadBalancer"))
    }
    pub fn conditions(&self) -> Ref<Vec<Val<Condition>>> {
        self.0.child("conditions")
    }
}

/// SessionAffinityConfig is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SessionAffinityConfig {
    pub client_ip: Val<ClientIPConfig>,
}

impl IntoValue for SessionAffinityConfig {
    fn into_value(self) -> Value {
        fields(vec![("clientIP", self.client_ip.into_value())])
    }
}

impl From<SessionAffinityConfig> for Val<SessionAffinityConfig> {
    fn from(x: SessionAffinityConfig) -> Self {
        as_val(x)
    }
}

/// SessionAffinityConfigRef reads a SessionAffinityConfig through its fields.
pub struct SessionAffinityConfigRef(pub Ref<SessionAffinityConfig>);

impl From<Ref<SessionAffinityConfig>> for SessionAffinityConfigRef {
    fn from(r: Ref<SessionAffinityConfig>) -> Self {
        SessionAffinityConfigRef(r)
    }
}

impl SessionAffinityConfigRef {
    pub fn client_ip(&self) -> ClientIPConfigRef {
        ClientIPConfigRef(self.0.child("clientIP"))
    }
}

/// SleepAction is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SleepAction {
    pub seconds: Val<i64>,
}

impl IntoValue for SleepAction {
    fn into_value(self) -> Value {
        fields(vec![("seconds", self.seconds.into_value())])
    }
}

impl From<SleepAction> for Val<SleepAction> {
    fn from(x: SleepAction) -> Self {
        as_val(x)
    }
}

/// SleepActionRef reads a SleepAction through its fields.
pub struct SleepActionRef(pub Ref<SleepAction>);

impl From<Ref<SleepAction>> for SleepActionRef {
    fn from(r: Ref<SleepAction>) -> Self {
        SleepActionRef(r)
    }
}

impl SleepActionRef {
    pub fn seconds(&self) -> Ref<i64> {
        self.0.child("seconds")
    }
}

/// StorageOSVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct StorageOSVolumeSource {
    pub volume_name: Val<String>,
    pub volume_namespace: Val<String>,
    pub fs_type: Val<String>,
    pub read_only: Val<bool>,
    pub secret_ref: Val<LocalObjectReference>,
}

impl IntoValue for StorageOSVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("volumeName", self.volume_name.into_value()), ("volumeNamespace", self.volume_namespace.into_value()), ("fsType", self.fs_type.into_value()), ("readOnly", self.read_only.into_value()), ("secretRef", self.secret_ref.into_value())])
    }
}

impl From<StorageOSVolumeSource> for Val<StorageOSVolumeSource> {
    fn from(x: StorageOSVolumeSource) -> Self {
        as_val(x)
    }
}

/// StorageOSVolumeSourceRef reads a StorageOSVolumeSource through its fields.
pub struct StorageOSVolumeSourceRef(pub Ref<StorageOSVolumeSource>);

impl From<Ref<StorageOSVolumeSource>> for StorageOSVolumeSourceRef {
    fn from(r: Ref<StorageOSVolumeSource>) -> Self {
        StorageOSVolumeSourceRef(r)
    }
}

impl StorageOSVolumeSourceRef {
    pub fn volume_name(&self) -> Ref<String> {
        self.0.child("volumeName")
    }
    pub fn volume_namespace(&self) -> Ref<String> {
        self.0.child("volumeNamespace")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn secret_ref(&self) -> LocalObjectReferenceRef {
        LocalObjectReferenceRef(self.0.child("secretRef"))
    }
}

/// SuccessPolicy is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SuccessPolicy {
    pub rules: Val<Vec<Val<SuccessPolicyRule>>>,
}

impl IntoValue for SuccessPolicy {
    fn into_value(self) -> Value {
        fields(vec![("rules", self.rules.into_value())])
    }
}

impl From<SuccessPolicy> for Val<SuccessPolicy> {
    fn from(x: SuccessPolicy) -> Self {
        as_val(x)
    }
}

/// SuccessPolicyRef reads a SuccessPolicy through its fields.
pub struct SuccessPolicyRef(pub Ref<SuccessPolicy>);

impl From<Ref<SuccessPolicy>> for SuccessPolicyRef {
    fn from(r: Ref<SuccessPolicy>) -> Self {
        SuccessPolicyRef(r)
    }
}

impl SuccessPolicyRef {
    pub fn rules(&self) -> Ref<Vec<Val<SuccessPolicyRule>>> {
        self.0.child("rules")
    }
}

/// SuccessPolicyRule is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct SuccessPolicyRule {
    pub succeeded_indexes: Val<String>,
    pub succeeded_count: Val<i64>,
}

impl IntoValue for SuccessPolicyRule {
    fn into_value(self) -> Value {
        fields(vec![("succeededIndexes", self.succeeded_indexes.into_value()), ("succeededCount", self.succeeded_count.into_value())])
    }
}

impl From<SuccessPolicyRule> for Val<SuccessPolicyRule> {
    fn from(x: SuccessPolicyRule) -> Self {
        as_val(x)
    }
}

/// SuccessPolicyRuleRef reads a SuccessPolicyRule through its fields.
pub struct SuccessPolicyRuleRef(pub Ref<SuccessPolicyRule>);

impl From<Ref<SuccessPolicyRule>> for SuccessPolicyRuleRef {
    fn from(r: Ref<SuccessPolicyRule>) -> Self {
        SuccessPolicyRuleRef(r)
    }
}

impl SuccessPolicyRuleRef {
    pub fn succeeded_indexes(&self) -> Ref<String> {
        self.0.child("succeededIndexes")
    }
    pub fn succeeded_count(&self) -> Ref<i64> {
        self.0.child("succeededCount")
    }
}

/// Sysctl is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Sysctl {
    pub name: Val<String>,
    pub value: Val<String>,
}

impl IntoValue for Sysctl {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("value", self.value.into_value())])
    }
}

impl From<Sysctl> for Val<Sysctl> {
    fn from(x: Sysctl) -> Self {
        as_val(x)
    }
}

/// SysctlRef reads a Sysctl through its fields.
pub struct SysctlRef(pub Ref<Sysctl>);

impl From<Ref<Sysctl>> for SysctlRef {
    fn from(r: Ref<Sysctl>) -> Self {
        SysctlRef(r)
    }
}

impl SysctlRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn value(&self) -> Ref<String> {
        self.0.child("value")
    }
}

/// TCPSocketAction is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct TCPSocketAction {
    pub port: Val<IntOrString>,
    pub host: Val<String>,
}

impl IntoValue for TCPSocketAction {
    fn into_value(self) -> Value {
        fields(vec![("port", self.port.into_value()), ("host", self.host.into_value())])
    }
}

impl From<TCPSocketAction> for Val<TCPSocketAction> {
    fn from(x: TCPSocketAction) -> Self {
        as_val(x)
    }
}

/// TCPSocketActionRef reads a TCPSocketAction through its fields.
pub struct TCPSocketActionRef(pub Ref<TCPSocketAction>);

impl From<Ref<TCPSocketAction>> for TCPSocketActionRef {
    fn from(r: Ref<TCPSocketAction>) -> Self {
        TCPSocketActionRef(r)
    }
}

impl TCPSocketActionRef {
    pub fn port(&self) -> Ref<IntOrString> {
        self.0.child("port")
    }
    pub fn host(&self) -> Ref<String> {
        self.0.child("host")
    }
}

/// Toleration is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Toleration {
    pub key: Val<String>,
    pub operator: Val<String>,
    pub value: Val<String>,
    pub effect: Val<String>,
    pub toleration_seconds: Val<i64>,
}

impl IntoValue for Toleration {
    fn into_value(self) -> Value {
        fields(vec![("key", self.key.into_value()), ("operator", self.operator.into_value()), ("value", self.value.into_value()), ("effect", self.effect.into_value()), ("tolerationSeconds", self.toleration_seconds.into_value())])
    }
}

impl From<Toleration> for Val<Toleration> {
    fn from(x: Toleration) -> Self {
        as_val(x)
    }
}

/// TolerationRef reads a Toleration through its fields.
pub struct TolerationRef(pub Ref<Toleration>);

impl From<Ref<Toleration>> for TolerationRef {
    fn from(r: Ref<Toleration>) -> Self {
        TolerationRef(r)
    }
}

impl TolerationRef {
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
    pub fn operator(&self) -> Ref<String> {
        self.0.child("operator")
    }
    pub fn value(&self) -> Ref<String> {
        self.0.child("value")
    }
    pub fn effect(&self) -> Ref<String> {
        self.0.child("effect")
    }
    pub fn toleration_seconds(&self) -> Ref<i64> {
        self.0.child("tolerationSeconds")
    }
}

/// TopologyConstraint is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct TopologyConstraint {
    pub key: Val<String>,
}

impl IntoValue for TopologyConstraint {
    fn into_value(self) -> Value {
        fields(vec![("key", self.key.into_value())])
    }
}

impl From<TopologyConstraint> for Val<TopologyConstraint> {
    fn from(x: TopologyConstraint) -> Self {
        as_val(x)
    }
}

/// TopologyConstraintRef reads a TopologyConstraint through its fields.
pub struct TopologyConstraintRef(pub Ref<TopologyConstraint>);

impl From<Ref<TopologyConstraint>> for TopologyConstraintRef {
    fn from(r: Ref<TopologyConstraint>) -> Self {
        TopologyConstraintRef(r)
    }
}

impl TopologyConstraintRef {
    pub fn key(&self) -> Ref<String> {
        self.0.child("key")
    }
}

/// TopologySpreadConstraint is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct TopologySpreadConstraint {
    pub max_skew: Val<i64>,
    pub topology_key: Val<String>,
    pub when_unsatisfiable: Val<String>,
    pub label_selector: Val<LabelSelector>,
    pub min_domains: Val<i64>,
    pub node_affinity_policy: Val<String>,
    pub node_taints_policy: Val<String>,
    pub match_label_keys: Val<Vec<Val<String>>>,
}

impl IntoValue for TopologySpreadConstraint {
    fn into_value(self) -> Value {
        fields(vec![("maxSkew", self.max_skew.into_value()), ("topologyKey", self.topology_key.into_value()), ("whenUnsatisfiable", self.when_unsatisfiable.into_value()), ("labelSelector", self.label_selector.into_value()), ("minDomains", self.min_domains.into_value()), ("nodeAffinityPolicy", self.node_affinity_policy.into_value()), ("nodeTaintsPolicy", self.node_taints_policy.into_value()), ("matchLabelKeys", self.match_label_keys.into_value())])
    }
}

impl From<TopologySpreadConstraint> for Val<TopologySpreadConstraint> {
    fn from(x: TopologySpreadConstraint) -> Self {
        as_val(x)
    }
}

/// TopologySpreadConstraintRef reads a TopologySpreadConstraint through its fields.
pub struct TopologySpreadConstraintRef(pub Ref<TopologySpreadConstraint>);

impl From<Ref<TopologySpreadConstraint>> for TopologySpreadConstraintRef {
    fn from(r: Ref<TopologySpreadConstraint>) -> Self {
        TopologySpreadConstraintRef(r)
    }
}

impl TopologySpreadConstraintRef {
    pub fn max_skew(&self) -> Ref<i64> {
        self.0.child("maxSkew")
    }
    pub fn topology_key(&self) -> Ref<String> {
        self.0.child("topologyKey")
    }
    pub fn when_unsatisfiable(&self) -> Ref<String> {
        self.0.child("whenUnsatisfiable")
    }
    pub fn label_selector(&self) -> LabelSelectorRef {
        LabelSelectorRef(self.0.child("labelSelector"))
    }
    pub fn min_domains(&self) -> Ref<i64> {
        self.0.child("minDomains")
    }
    pub fn node_affinity_policy(&self) -> Ref<String> {
        self.0.child("nodeAffinityPolicy")
    }
    pub fn node_taints_policy(&self) -> Ref<String> {
        self.0.child("nodeTaintsPolicy")
    }
    pub fn match_label_keys(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("matchLabelKeys")
    }
}

/// TypeMeta is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct TypeMeta {
    pub kind: Val<String>,
    pub api_version: Val<String>,
}

impl IntoValue for TypeMeta {
    fn into_value(self) -> Value {
        fields(vec![("kind", self.kind.into_value()), ("apiVersion", self.api_version.into_value())])
    }
}

impl From<TypeMeta> for Val<TypeMeta> {
    fn from(x: TypeMeta) -> Self {
        as_val(x)
    }
}

/// TypeMetaRef reads a TypeMeta through its fields.
pub struct TypeMetaRef(pub Ref<TypeMeta>);

impl From<Ref<TypeMeta>> for TypeMetaRef {
    fn from(r: Ref<TypeMeta>) -> Self {
        TypeMetaRef(r)
    }
}

impl TypeMetaRef {
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn api_version(&self) -> Ref<String> {
        self.0.child("apiVersion")
    }
}

/// TypedLocalObjectReference is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct TypedLocalObjectReference {
    pub api_group: Val<String>,
    pub kind: Val<String>,
    pub name: Val<String>,
}

impl IntoValue for TypedLocalObjectReference {
    fn into_value(self) -> Value {
        fields(vec![("apiGroup", self.api_group.into_value()), ("kind", self.kind.into_value()), ("name", self.name.into_value())])
    }
}

impl From<TypedLocalObjectReference> for Val<TypedLocalObjectReference> {
    fn from(x: TypedLocalObjectReference) -> Self {
        as_val(x)
    }
}

/// TypedLocalObjectReferenceRef reads a TypedLocalObjectReference through its fields.
pub struct TypedLocalObjectReferenceRef(pub Ref<TypedLocalObjectReference>);

impl From<Ref<TypedLocalObjectReference>> for TypedLocalObjectReferenceRef {
    fn from(r: Ref<TypedLocalObjectReference>) -> Self {
        TypedLocalObjectReferenceRef(r)
    }
}

impl TypedLocalObjectReferenceRef {
    pub fn api_group(&self) -> Ref<String> {
        self.0.child("apiGroup")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// TypedObjectReference is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct TypedObjectReference {
    pub api_group: Val<String>,
    pub kind: Val<String>,
    pub name: Val<String>,
    pub namespace: Val<String>,
}

impl IntoValue for TypedObjectReference {
    fn into_value(self) -> Value {
        fields(vec![("apiGroup", self.api_group.into_value()), ("kind", self.kind.into_value()), ("name", self.name.into_value()), ("namespace", self.namespace.into_value())])
    }
}

impl From<TypedObjectReference> for Val<TypedObjectReference> {
    fn from(x: TypedObjectReference) -> Self {
        as_val(x)
    }
}

/// TypedObjectReferenceRef reads a TypedObjectReference through its fields.
pub struct TypedObjectReferenceRef(pub Ref<TypedObjectReference>);

impl From<Ref<TypedObjectReference>> for TypedObjectReferenceRef {
    fn from(r: Ref<TypedObjectReference>) -> Self {
        TypedObjectReferenceRef(r)
    }
}

impl TypedObjectReferenceRef {
    pub fn api_group(&self) -> Ref<String> {
        self.0.child("apiGroup")
    }
    pub fn kind(&self) -> Ref<String> {
        self.0.child("kind")
    }
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn namespace(&self) -> Ref<String> {
        self.0.child("namespace")
    }
}

/// UncountedTerminatedPods is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct UncountedTerminatedPods {
    pub succeeded: Val<Vec<Val<String>>>,
    pub failed: Val<Vec<Val<String>>>,
}

impl IntoValue for UncountedTerminatedPods {
    fn into_value(self) -> Value {
        fields(vec![("succeeded", self.succeeded.into_value()), ("failed", self.failed.into_value())])
    }
}

impl From<UncountedTerminatedPods> for Val<UncountedTerminatedPods> {
    fn from(x: UncountedTerminatedPods) -> Self {
        as_val(x)
    }
}

/// UncountedTerminatedPodsRef reads a UncountedTerminatedPods through its fields.
pub struct UncountedTerminatedPodsRef(pub Ref<UncountedTerminatedPods>);

impl From<Ref<UncountedTerminatedPods>> for UncountedTerminatedPodsRef {
    fn from(r: Ref<UncountedTerminatedPods>) -> Self {
        UncountedTerminatedPodsRef(r)
    }
}

impl UncountedTerminatedPodsRef {
    pub fn succeeded(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("succeeded")
    }
    pub fn failed(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("failed")
    }
}

/// Volume is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct Volume {
    pub name: Val<String>,
    pub host_path: Val<HostPathVolumeSource>,
    pub empty_dir: Val<EmptyDirVolumeSource>,
    pub gce_persistent_disk: Val<GCEPersistentDiskVolumeSource>,
    pub aws_elastic_block_store: Val<AWSElasticBlockStoreVolumeSource>,
    pub git_repo: Val<GitRepoVolumeSource>,
    pub secret: Val<SecretVolumeSource>,
    pub nfs: Val<NFSVolumeSource>,
    pub iscsi: Val<ISCSIVolumeSource>,
    pub glusterfs: Val<GlusterfsVolumeSource>,
    pub persistent_volume_claim: Val<PersistentVolumeClaimVolumeSource>,
    pub rbd: Val<RBDVolumeSource>,
    pub flex_volume: Val<FlexVolumeSource>,
    pub cinder: Val<CinderVolumeSource>,
    pub cephfs: Val<CephFSVolumeSource>,
    pub flocker: Val<FlockerVolumeSource>,
    pub downward_api: Val<DownwardAPIVolumeSource>,
    pub fc: Val<FCVolumeSource>,
    pub azure_file: Val<AzureFileVolumeSource>,
    pub config_map: Val<ConfigMapVolumeSource>,
    pub vsphere_volume: Val<VsphereVirtualDiskVolumeSource>,
    pub quobyte: Val<QuobyteVolumeSource>,
    pub azure_disk: Val<AzureDiskVolumeSource>,
    pub photon_persistent_disk: Val<PhotonPersistentDiskVolumeSource>,
    pub projected: Val<ProjectedVolumeSource>,
    pub portworx_volume: Val<PortworxVolumeSource>,
    pub scale_io: Val<ScaleIOVolumeSource>,
    pub storageos: Val<StorageOSVolumeSource>,
    pub csi: Val<CSIVolumeSource>,
    pub ephemeral: Val<EphemeralVolumeSource>,
    pub image: Val<ImageVolumeSource>,
}

impl IntoValue for Volume {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("hostPath", self.host_path.into_value()), ("emptyDir", self.empty_dir.into_value()), ("gcePersistentDisk", self.gce_persistent_disk.into_value()), ("awsElasticBlockStore", self.aws_elastic_block_store.into_value()), ("gitRepo", self.git_repo.into_value()), ("secret", self.secret.into_value()), ("nfs", self.nfs.into_value()), ("iscsi", self.iscsi.into_value()), ("glusterfs", self.glusterfs.into_value()), ("persistentVolumeClaim", self.persistent_volume_claim.into_value()), ("rbd", self.rbd.into_value()), ("flexVolume", self.flex_volume.into_value()), ("cinder", self.cinder.into_value()), ("cephfs", self.cephfs.into_value()), ("flocker", self.flocker.into_value()), ("downwardAPI", self.downward_api.into_value()), ("fc", self.fc.into_value()), ("azureFile", self.azure_file.into_value()), ("configMap", self.config_map.into_value()), ("vsphereVolume", self.vsphere_volume.into_value()), ("quobyte", self.quobyte.into_value()), ("azureDisk", self.azure_disk.into_value()), ("photonPersistentDisk", self.photon_persistent_disk.into_value()), ("projected", self.projected.into_value()), ("portworxVolume", self.portworx_volume.into_value()), ("scaleIO", self.scale_io.into_value()), ("storageos", self.storageos.into_value()), ("csi", self.csi.into_value()), ("ephemeral", self.ephemeral.into_value()), ("image", self.image.into_value())])
    }
}

impl From<Volume> for Val<Volume> {
    fn from(x: Volume) -> Self {
        as_val(x)
    }
}

/// VolumeRef reads a Volume through its fields.
pub struct VolumeRef(pub Ref<Volume>);

impl From<Ref<Volume>> for VolumeRef {
    fn from(r: Ref<Volume>) -> Self {
        VolumeRef(r)
    }
}

impl VolumeRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn host_path(&self) -> HostPathVolumeSourceRef {
        HostPathVolumeSourceRef(self.0.child("hostPath"))
    }
    pub fn empty_dir(&self) -> EmptyDirVolumeSourceRef {
        EmptyDirVolumeSourceRef(self.0.child("emptyDir"))
    }
    pub fn gce_persistent_disk(&self) -> GCEPersistentDiskVolumeSourceRef {
        GCEPersistentDiskVolumeSourceRef(self.0.child("gcePersistentDisk"))
    }
    pub fn aws_elastic_block_store(&self) -> AWSElasticBlockStoreVolumeSourceRef {
        AWSElasticBlockStoreVolumeSourceRef(self.0.child("awsElasticBlockStore"))
    }
    pub fn git_repo(&self) -> GitRepoVolumeSourceRef {
        GitRepoVolumeSourceRef(self.0.child("gitRepo"))
    }
    pub fn secret(&self) -> SecretVolumeSourceRef {
        SecretVolumeSourceRef(self.0.child("secret"))
    }
    pub fn nfs(&self) -> NFSVolumeSourceRef {
        NFSVolumeSourceRef(self.0.child("nfs"))
    }
    pub fn iscsi(&self) -> ISCSIVolumeSourceRef {
        ISCSIVolumeSourceRef(self.0.child("iscsi"))
    }
    pub fn glusterfs(&self) -> GlusterfsVolumeSourceRef {
        GlusterfsVolumeSourceRef(self.0.child("glusterfs"))
    }
    pub fn persistent_volume_claim(&self) -> PersistentVolumeClaimVolumeSourceRef {
        PersistentVolumeClaimVolumeSourceRef(self.0.child("persistentVolumeClaim"))
    }
    pub fn rbd(&self) -> RBDVolumeSourceRef {
        RBDVolumeSourceRef(self.0.child("rbd"))
    }
    pub fn flex_volume(&self) -> FlexVolumeSourceRef {
        FlexVolumeSourceRef(self.0.child("flexVolume"))
    }
    pub fn cinder(&self) -> CinderVolumeSourceRef {
        CinderVolumeSourceRef(self.0.child("cinder"))
    }
    pub fn cephfs(&self) -> CephFSVolumeSourceRef {
        CephFSVolumeSourceRef(self.0.child("cephfs"))
    }
    pub fn flocker(&self) -> FlockerVolumeSourceRef {
        FlockerVolumeSourceRef(self.0.child("flocker"))
    }
    pub fn downward_api(&self) -> DownwardAPIVolumeSourceRef {
        DownwardAPIVolumeSourceRef(self.0.child("downwardAPI"))
    }
    pub fn fc(&self) -> FCVolumeSourceRef {
        FCVolumeSourceRef(self.0.child("fc"))
    }
    pub fn azure_file(&self) -> AzureFileVolumeSourceRef {
        AzureFileVolumeSourceRef(self.0.child("azureFile"))
    }
    pub fn config_map(&self) -> ConfigMapVolumeSourceRef {
        ConfigMapVolumeSourceRef(self.0.child("configMap"))
    }
    pub fn vsphere_volume(&self) -> VsphereVirtualDiskVolumeSourceRef {
        VsphereVirtualDiskVolumeSourceRef(self.0.child("vsphereVolume"))
    }
    pub fn quobyte(&self) -> QuobyteVolumeSourceRef {
        QuobyteVolumeSourceRef(self.0.child("quobyte"))
    }
    pub fn azure_disk(&self) -> AzureDiskVolumeSourceRef {
        AzureDiskVolumeSourceRef(self.0.child("azureDisk"))
    }
    pub fn photon_persistent_disk(&self) -> PhotonPersistentDiskVolumeSourceRef {
        PhotonPersistentDiskVolumeSourceRef(self.0.child("photonPersistentDisk"))
    }
    pub fn projected(&self) -> ProjectedVolumeSourceRef {
        ProjectedVolumeSourceRef(self.0.child("projected"))
    }
    pub fn portworx_volume(&self) -> PortworxVolumeSourceRef {
        PortworxVolumeSourceRef(self.0.child("portworxVolume"))
    }
    pub fn scale_io(&self) -> ScaleIOVolumeSourceRef {
        ScaleIOVolumeSourceRef(self.0.child("scaleIO"))
    }
    pub fn storageos(&self) -> StorageOSVolumeSourceRef {
        StorageOSVolumeSourceRef(self.0.child("storageos"))
    }
    pub fn csi(&self) -> CSIVolumeSourceRef {
        CSIVolumeSourceRef(self.0.child("csi"))
    }
    pub fn ephemeral(&self) -> EphemeralVolumeSourceRef {
        EphemeralVolumeSourceRef(self.0.child("ephemeral"))
    }
    pub fn image(&self) -> ImageVolumeSourceRef {
        ImageVolumeSourceRef(self.0.child("image"))
    }
}

/// VolumeDevice is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct VolumeDevice {
    pub name: Val<String>,
    pub device_path: Val<String>,
}

impl IntoValue for VolumeDevice {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("devicePath", self.device_path.into_value())])
    }
}

impl From<VolumeDevice> for Val<VolumeDevice> {
    fn from(x: VolumeDevice) -> Self {
        as_val(x)
    }
}

/// VolumeDeviceRef reads a VolumeDevice through its fields.
pub struct VolumeDeviceRef(pub Ref<VolumeDevice>);

impl From<Ref<VolumeDevice>> for VolumeDeviceRef {
    fn from(r: Ref<VolumeDevice>) -> Self {
        VolumeDeviceRef(r)
    }
}

impl VolumeDeviceRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn device_path(&self) -> Ref<String> {
        self.0.child("devicePath")
    }
}

/// VolumeHealthCondition is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct VolumeHealthCondition {
    pub status: Val<String>,
    pub reason: Val<String>,
    pub message: Val<String>,
}

impl IntoValue for VolumeHealthCondition {
    fn into_value(self) -> Value {
        fields(vec![("status", self.status.into_value()), ("reason", self.reason.into_value()), ("message", self.message.into_value())])
    }
}

impl From<VolumeHealthCondition> for Val<VolumeHealthCondition> {
    fn from(x: VolumeHealthCondition) -> Self {
        as_val(x)
    }
}

/// VolumeHealthConditionRef reads a VolumeHealthCondition through its fields.
pub struct VolumeHealthConditionRef(pub Ref<VolumeHealthCondition>);

impl From<Ref<VolumeHealthCondition>> for VolumeHealthConditionRef {
    fn from(r: Ref<VolumeHealthCondition>) -> Self {
        VolumeHealthConditionRef(r)
    }
}

impl VolumeHealthConditionRef {
    pub fn status(&self) -> Ref<String> {
        self.0.child("status")
    }
    pub fn reason(&self) -> Ref<String> {
        self.0.child("reason")
    }
    pub fn message(&self) -> Ref<String> {
        self.0.child("message")
    }
}

/// VolumeMount is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct VolumeMount {
    pub name: Val<String>,
    pub read_only: Val<bool>,
    pub recursive_read_only: Val<String>,
    pub mount_path: Val<String>,
    pub sub_path: Val<String>,
    pub mount_propagation: Val<String>,
    pub sub_path_expr: Val<String>,
    pub bind_mount_options: Val<Vec<Val<String>>>,
}

impl IntoValue for VolumeMount {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("readOnly", self.read_only.into_value()), ("recursiveReadOnly", self.recursive_read_only.into_value()), ("mountPath", self.mount_path.into_value()), ("subPath", self.sub_path.into_value()), ("mountPropagation", self.mount_propagation.into_value()), ("subPathExpr", self.sub_path_expr.into_value()), ("bindMountOptions", self.bind_mount_options.into_value())])
    }
}

impl From<VolumeMount> for Val<VolumeMount> {
    fn from(x: VolumeMount) -> Self {
        as_val(x)
    }
}

/// VolumeMountRef reads a VolumeMount through its fields.
pub struct VolumeMountRef(pub Ref<VolumeMount>);

impl From<Ref<VolumeMount>> for VolumeMountRef {
    fn from(r: Ref<VolumeMount>) -> Self {
        VolumeMountRef(r)
    }
}

impl VolumeMountRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn recursive_read_only(&self) -> Ref<String> {
        self.0.child("recursiveReadOnly")
    }
    pub fn mount_path(&self) -> Ref<String> {
        self.0.child("mountPath")
    }
    pub fn sub_path(&self) -> Ref<String> {
        self.0.child("subPath")
    }
    pub fn mount_propagation(&self) -> Ref<String> {
        self.0.child("mountPropagation")
    }
    pub fn sub_path_expr(&self) -> Ref<String> {
        self.0.child("subPathExpr")
    }
    pub fn bind_mount_options(&self) -> Ref<Vec<Val<String>>> {
        self.0.child("bindMountOptions")
    }
}

/// VolumeMountStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct VolumeMountStatus {
    pub name: Val<String>,
    pub mount_path: Val<String>,
    pub read_only: Val<bool>,
    pub recursive_read_only: Val<String>,
    pub volume_status: Val<VolumeStatus>,
}

impl IntoValue for VolumeMountStatus {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("mountPath", self.mount_path.into_value()), ("readOnly", self.read_only.into_value()), ("recursiveReadOnly", self.recursive_read_only.into_value()), ("volumeStatus", self.volume_status.into_value())])
    }
}

impl From<VolumeMountStatus> for Val<VolumeMountStatus> {
    fn from(x: VolumeMountStatus) -> Self {
        as_val(x)
    }
}

/// VolumeMountStatusRef reads a VolumeMountStatus through its fields.
pub struct VolumeMountStatusRef(pub Ref<VolumeMountStatus>);

impl From<Ref<VolumeMountStatus>> for VolumeMountStatusRef {
    fn from(r: Ref<VolumeMountStatus>) -> Self {
        VolumeMountStatusRef(r)
    }
}

impl VolumeMountStatusRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn mount_path(&self) -> Ref<String> {
        self.0.child("mountPath")
    }
    pub fn read_only(&self) -> Ref<bool> {
        self.0.child("readOnly")
    }
    pub fn recursive_read_only(&self) -> Ref<String> {
        self.0.child("recursiveReadOnly")
    }
    pub fn volume_status(&self) -> VolumeStatusRef {
        VolumeStatusRef(self.0.child("volumeStatus"))
    }
}

/// VolumeProjection is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct VolumeProjection {
    pub secret: Val<SecretProjection>,
    pub downward_api: Val<DownwardAPIProjection>,
    pub config_map: Val<ConfigMapProjection>,
    pub service_account_token: Val<ServiceAccountTokenProjection>,
    pub cluster_trust_bundle: Val<ClusterTrustBundleProjection>,
    pub pod_certificate: Val<PodCertificateProjection>,
}

impl IntoValue for VolumeProjection {
    fn into_value(self) -> Value {
        fields(vec![("secret", self.secret.into_value()), ("downwardAPI", self.downward_api.into_value()), ("configMap", self.config_map.into_value()), ("serviceAccountToken", self.service_account_token.into_value()), ("clusterTrustBundle", self.cluster_trust_bundle.into_value()), ("podCertificate", self.pod_certificate.into_value())])
    }
}

impl From<VolumeProjection> for Val<VolumeProjection> {
    fn from(x: VolumeProjection) -> Self {
        as_val(x)
    }
}

/// VolumeProjectionRef reads a VolumeProjection through its fields.
pub struct VolumeProjectionRef(pub Ref<VolumeProjection>);

impl From<Ref<VolumeProjection>> for VolumeProjectionRef {
    fn from(r: Ref<VolumeProjection>) -> Self {
        VolumeProjectionRef(r)
    }
}

impl VolumeProjectionRef {
    pub fn secret(&self) -> SecretProjectionRef {
        SecretProjectionRef(self.0.child("secret"))
    }
    pub fn downward_api(&self) -> DownwardAPIProjectionRef {
        DownwardAPIProjectionRef(self.0.child("downwardAPI"))
    }
    pub fn config_map(&self) -> ConfigMapProjectionRef {
        ConfigMapProjectionRef(self.0.child("configMap"))
    }
    pub fn service_account_token(&self) -> ServiceAccountTokenProjectionRef {
        ServiceAccountTokenProjectionRef(self.0.child("serviceAccountToken"))
    }
    pub fn cluster_trust_bundle(&self) -> ClusterTrustBundleProjectionRef {
        ClusterTrustBundleProjectionRef(self.0.child("clusterTrustBundle"))
    }
    pub fn pod_certificate(&self) -> PodCertificateProjectionRef {
        PodCertificateProjectionRef(self.0.child("podCertificate"))
    }
}

/// VolumeResourceRequirements is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct VolumeResourceRequirements {
    pub limits: Val<std::collections::BTreeMap<String, Val<String>>>,
    pub requests: Val<std::collections::BTreeMap<String, Val<String>>>,
}

impl IntoValue for VolumeResourceRequirements {
    fn into_value(self) -> Value {
        fields(vec![("limits", self.limits.into_value()), ("requests", self.requests.into_value())])
    }
}

impl From<VolumeResourceRequirements> for Val<VolumeResourceRequirements> {
    fn from(x: VolumeResourceRequirements) -> Self {
        as_val(x)
    }
}

/// VolumeResourceRequirementsRef reads a VolumeResourceRequirements through its fields.
pub struct VolumeResourceRequirementsRef(pub Ref<VolumeResourceRequirements>);

impl From<Ref<VolumeResourceRequirements>> for VolumeResourceRequirementsRef {
    fn from(r: Ref<VolumeResourceRequirements>) -> Self {
        VolumeResourceRequirementsRef(r)
    }
}

impl VolumeResourceRequirementsRef {
    pub fn limits(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("limits")
    }
    pub fn requests(&self) -> Ref<std::collections::BTreeMap<String, Val<String>>> {
        self.0.child("requests")
    }
}

/// VolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct VolumeSource {
    pub host_path: Val<HostPathVolumeSource>,
    pub empty_dir: Val<EmptyDirVolumeSource>,
    pub gce_persistent_disk: Val<GCEPersistentDiskVolumeSource>,
    pub aws_elastic_block_store: Val<AWSElasticBlockStoreVolumeSource>,
    pub git_repo: Val<GitRepoVolumeSource>,
    pub secret: Val<SecretVolumeSource>,
    pub nfs: Val<NFSVolumeSource>,
    pub iscsi: Val<ISCSIVolumeSource>,
    pub glusterfs: Val<GlusterfsVolumeSource>,
    pub persistent_volume_claim: Val<PersistentVolumeClaimVolumeSource>,
    pub rbd: Val<RBDVolumeSource>,
    pub flex_volume: Val<FlexVolumeSource>,
    pub cinder: Val<CinderVolumeSource>,
    pub cephfs: Val<CephFSVolumeSource>,
    pub flocker: Val<FlockerVolumeSource>,
    pub downward_api: Val<DownwardAPIVolumeSource>,
    pub fc: Val<FCVolumeSource>,
    pub azure_file: Val<AzureFileVolumeSource>,
    pub config_map: Val<ConfigMapVolumeSource>,
    pub vsphere_volume: Val<VsphereVirtualDiskVolumeSource>,
    pub quobyte: Val<QuobyteVolumeSource>,
    pub azure_disk: Val<AzureDiskVolumeSource>,
    pub photon_persistent_disk: Val<PhotonPersistentDiskVolumeSource>,
    pub projected: Val<ProjectedVolumeSource>,
    pub portworx_volume: Val<PortworxVolumeSource>,
    pub scale_io: Val<ScaleIOVolumeSource>,
    pub storageos: Val<StorageOSVolumeSource>,
    pub csi: Val<CSIVolumeSource>,
    pub ephemeral: Val<EphemeralVolumeSource>,
    pub image: Val<ImageVolumeSource>,
}

impl IntoValue for VolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("hostPath", self.host_path.into_value()), ("emptyDir", self.empty_dir.into_value()), ("gcePersistentDisk", self.gce_persistent_disk.into_value()), ("awsElasticBlockStore", self.aws_elastic_block_store.into_value()), ("gitRepo", self.git_repo.into_value()), ("secret", self.secret.into_value()), ("nfs", self.nfs.into_value()), ("iscsi", self.iscsi.into_value()), ("glusterfs", self.glusterfs.into_value()), ("persistentVolumeClaim", self.persistent_volume_claim.into_value()), ("rbd", self.rbd.into_value()), ("flexVolume", self.flex_volume.into_value()), ("cinder", self.cinder.into_value()), ("cephfs", self.cephfs.into_value()), ("flocker", self.flocker.into_value()), ("downwardAPI", self.downward_api.into_value()), ("fc", self.fc.into_value()), ("azureFile", self.azure_file.into_value()), ("configMap", self.config_map.into_value()), ("vsphereVolume", self.vsphere_volume.into_value()), ("quobyte", self.quobyte.into_value()), ("azureDisk", self.azure_disk.into_value()), ("photonPersistentDisk", self.photon_persistent_disk.into_value()), ("projected", self.projected.into_value()), ("portworxVolume", self.portworx_volume.into_value()), ("scaleIO", self.scale_io.into_value()), ("storageos", self.storageos.into_value()), ("csi", self.csi.into_value()), ("ephemeral", self.ephemeral.into_value()), ("image", self.image.into_value())])
    }
}

impl From<VolumeSource> for Val<VolumeSource> {
    fn from(x: VolumeSource) -> Self {
        as_val(x)
    }
}

/// VolumeSourceRef reads a VolumeSource through its fields.
pub struct VolumeSourceRef(pub Ref<VolumeSource>);

impl From<Ref<VolumeSource>> for VolumeSourceRef {
    fn from(r: Ref<VolumeSource>) -> Self {
        VolumeSourceRef(r)
    }
}

impl VolumeSourceRef {
    pub fn host_path(&self) -> HostPathVolumeSourceRef {
        HostPathVolumeSourceRef(self.0.child("hostPath"))
    }
    pub fn empty_dir(&self) -> EmptyDirVolumeSourceRef {
        EmptyDirVolumeSourceRef(self.0.child("emptyDir"))
    }
    pub fn gce_persistent_disk(&self) -> GCEPersistentDiskVolumeSourceRef {
        GCEPersistentDiskVolumeSourceRef(self.0.child("gcePersistentDisk"))
    }
    pub fn aws_elastic_block_store(&self) -> AWSElasticBlockStoreVolumeSourceRef {
        AWSElasticBlockStoreVolumeSourceRef(self.0.child("awsElasticBlockStore"))
    }
    pub fn git_repo(&self) -> GitRepoVolumeSourceRef {
        GitRepoVolumeSourceRef(self.0.child("gitRepo"))
    }
    pub fn secret(&self) -> SecretVolumeSourceRef {
        SecretVolumeSourceRef(self.0.child("secret"))
    }
    pub fn nfs(&self) -> NFSVolumeSourceRef {
        NFSVolumeSourceRef(self.0.child("nfs"))
    }
    pub fn iscsi(&self) -> ISCSIVolumeSourceRef {
        ISCSIVolumeSourceRef(self.0.child("iscsi"))
    }
    pub fn glusterfs(&self) -> GlusterfsVolumeSourceRef {
        GlusterfsVolumeSourceRef(self.0.child("glusterfs"))
    }
    pub fn persistent_volume_claim(&self) -> PersistentVolumeClaimVolumeSourceRef {
        PersistentVolumeClaimVolumeSourceRef(self.0.child("persistentVolumeClaim"))
    }
    pub fn rbd(&self) -> RBDVolumeSourceRef {
        RBDVolumeSourceRef(self.0.child("rbd"))
    }
    pub fn flex_volume(&self) -> FlexVolumeSourceRef {
        FlexVolumeSourceRef(self.0.child("flexVolume"))
    }
    pub fn cinder(&self) -> CinderVolumeSourceRef {
        CinderVolumeSourceRef(self.0.child("cinder"))
    }
    pub fn cephfs(&self) -> CephFSVolumeSourceRef {
        CephFSVolumeSourceRef(self.0.child("cephfs"))
    }
    pub fn flocker(&self) -> FlockerVolumeSourceRef {
        FlockerVolumeSourceRef(self.0.child("flocker"))
    }
    pub fn downward_api(&self) -> DownwardAPIVolumeSourceRef {
        DownwardAPIVolumeSourceRef(self.0.child("downwardAPI"))
    }
    pub fn fc(&self) -> FCVolumeSourceRef {
        FCVolumeSourceRef(self.0.child("fc"))
    }
    pub fn azure_file(&self) -> AzureFileVolumeSourceRef {
        AzureFileVolumeSourceRef(self.0.child("azureFile"))
    }
    pub fn config_map(&self) -> ConfigMapVolumeSourceRef {
        ConfigMapVolumeSourceRef(self.0.child("configMap"))
    }
    pub fn vsphere_volume(&self) -> VsphereVirtualDiskVolumeSourceRef {
        VsphereVirtualDiskVolumeSourceRef(self.0.child("vsphereVolume"))
    }
    pub fn quobyte(&self) -> QuobyteVolumeSourceRef {
        QuobyteVolumeSourceRef(self.0.child("quobyte"))
    }
    pub fn azure_disk(&self) -> AzureDiskVolumeSourceRef {
        AzureDiskVolumeSourceRef(self.0.child("azureDisk"))
    }
    pub fn photon_persistent_disk(&self) -> PhotonPersistentDiskVolumeSourceRef {
        PhotonPersistentDiskVolumeSourceRef(self.0.child("photonPersistentDisk"))
    }
    pub fn projected(&self) -> ProjectedVolumeSourceRef {
        ProjectedVolumeSourceRef(self.0.child("projected"))
    }
    pub fn portworx_volume(&self) -> PortworxVolumeSourceRef {
        PortworxVolumeSourceRef(self.0.child("portworxVolume"))
    }
    pub fn scale_io(&self) -> ScaleIOVolumeSourceRef {
        ScaleIOVolumeSourceRef(self.0.child("scaleIO"))
    }
    pub fn storageos(&self) -> StorageOSVolumeSourceRef {
        StorageOSVolumeSourceRef(self.0.child("storageos"))
    }
    pub fn csi(&self) -> CSIVolumeSourceRef {
        CSIVolumeSourceRef(self.0.child("csi"))
    }
    pub fn ephemeral(&self) -> EphemeralVolumeSourceRef {
        EphemeralVolumeSourceRef(self.0.child("ephemeral"))
    }
    pub fn image(&self) -> ImageVolumeSourceRef {
        ImageVolumeSourceRef(self.0.child("image"))
    }
}

/// VolumeStatus is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct VolumeStatus {
    pub image: Val<ImageVolumeStatus>,
}

impl IntoValue for VolumeStatus {
    fn into_value(self) -> Value {
        fields(vec![("image", self.image.into_value())])
    }
}

impl From<VolumeStatus> for Val<VolumeStatus> {
    fn from(x: VolumeStatus) -> Self {
        as_val(x)
    }
}

/// VolumeStatusRef reads a VolumeStatus through its fields.
pub struct VolumeStatusRef(pub Ref<VolumeStatus>);

impl From<Ref<VolumeStatus>> for VolumeStatusRef {
    fn from(r: Ref<VolumeStatus>) -> Self {
        VolumeStatusRef(r)
    }
}

impl VolumeStatusRef {
    pub fn image(&self) -> ImageVolumeStatusRef {
        ImageVolumeStatusRef(self.0.child("image"))
    }
}

/// VsphereVirtualDiskVolumeSource is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct VsphereVirtualDiskVolumeSource {
    pub volume_path: Val<String>,
    pub fs_type: Val<String>,
    pub storage_policy_name: Val<String>,
    pub storage_policy_id: Val<String>,
}

impl IntoValue for VsphereVirtualDiskVolumeSource {
    fn into_value(self) -> Value {
        fields(vec![("volumePath", self.volume_path.into_value()), ("fsType", self.fs_type.into_value()), ("storagePolicyName", self.storage_policy_name.into_value()), ("storagePolicyID", self.storage_policy_id.into_value())])
    }
}

impl From<VsphereVirtualDiskVolumeSource> for Val<VsphereVirtualDiskVolumeSource> {
    fn from(x: VsphereVirtualDiskVolumeSource) -> Self {
        as_val(x)
    }
}

/// VsphereVirtualDiskVolumeSourceRef reads a VsphereVirtualDiskVolumeSource through its fields.
pub struct VsphereVirtualDiskVolumeSourceRef(pub Ref<VsphereVirtualDiskVolumeSource>);

impl From<Ref<VsphereVirtualDiskVolumeSource>> for VsphereVirtualDiskVolumeSourceRef {
    fn from(r: Ref<VsphereVirtualDiskVolumeSource>) -> Self {
        VsphereVirtualDiskVolumeSourceRef(r)
    }
}

impl VsphereVirtualDiskVolumeSourceRef {
    pub fn volume_path(&self) -> Ref<String> {
        self.0.child("volumePath")
    }
    pub fn fs_type(&self) -> Ref<String> {
        self.0.child("fsType")
    }
    pub fn storage_policy_name(&self) -> Ref<String> {
        self.0.child("storagePolicyName")
    }
    pub fn storage_policy_id(&self) -> Ref<String> {
        self.0.child("storagePolicyID")
    }
}

/// WeightedPodAffinityTerm is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WeightedPodAffinityTerm {
    pub weight: Val<i64>,
    pub pod_affinity_term: Val<PodAffinityTerm>,
}

impl IntoValue for WeightedPodAffinityTerm {
    fn into_value(self) -> Value {
        fields(vec![("weight", self.weight.into_value()), ("podAffinityTerm", self.pod_affinity_term.into_value())])
    }
}

impl From<WeightedPodAffinityTerm> for Val<WeightedPodAffinityTerm> {
    fn from(x: WeightedPodAffinityTerm) -> Self {
        as_val(x)
    }
}

/// WeightedPodAffinityTermRef reads a WeightedPodAffinityTerm through its fields.
pub struct WeightedPodAffinityTermRef(pub Ref<WeightedPodAffinityTerm>);

impl From<Ref<WeightedPodAffinityTerm>> for WeightedPodAffinityTermRef {
    fn from(r: Ref<WeightedPodAffinityTerm>) -> Self {
        WeightedPodAffinityTermRef(r)
    }
}

impl WeightedPodAffinityTermRef {
    pub fn weight(&self) -> Ref<i64> {
        self.0.child("weight")
    }
    pub fn pod_affinity_term(&self) -> PodAffinityTermRef {
        PodAffinityTermRef(self.0.child("podAffinityTerm"))
    }
}

/// WindowsSecurityContextOptions is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WindowsSecurityContextOptions {
    pub gmsa_credential_spec_name: Val<String>,
    pub gmsa_credential_spec: Val<String>,
    pub run_as_user_name: Val<String>,
    pub host_process: Val<bool>,
}

impl IntoValue for WindowsSecurityContextOptions {
    fn into_value(self) -> Value {
        fields(vec![("gmsaCredentialSpecName", self.gmsa_credential_spec_name.into_value()), ("gmsaCredentialSpec", self.gmsa_credential_spec.into_value()), ("runAsUserName", self.run_as_user_name.into_value()), ("hostProcess", self.host_process.into_value())])
    }
}

impl From<WindowsSecurityContextOptions> for Val<WindowsSecurityContextOptions> {
    fn from(x: WindowsSecurityContextOptions) -> Self {
        as_val(x)
    }
}

/// WindowsSecurityContextOptionsRef reads a WindowsSecurityContextOptions through its fields.
pub struct WindowsSecurityContextOptionsRef(pub Ref<WindowsSecurityContextOptions>);

impl From<Ref<WindowsSecurityContextOptions>> for WindowsSecurityContextOptionsRef {
    fn from(r: Ref<WindowsSecurityContextOptions>) -> Self {
        WindowsSecurityContextOptionsRef(r)
    }
}

impl WindowsSecurityContextOptionsRef {
    pub fn gmsa_credential_spec_name(&self) -> Ref<String> {
        self.0.child("gmsaCredentialSpecName")
    }
    pub fn gmsa_credential_spec(&self) -> Ref<String> {
        self.0.child("gmsaCredentialSpec")
    }
    pub fn run_as_user_name(&self) -> Ref<String> {
        self.0.child("runAsUserName")
    }
    pub fn host_process(&self) -> Ref<bool> {
        self.0.child("hostProcess")
    }
}

/// WorkloadPodGroupAllDisruptionMode is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WorkloadPodGroupAllDisruptionMode {
}

impl IntoValue for WorkloadPodGroupAllDisruptionMode {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<WorkloadPodGroupAllDisruptionMode> for Val<WorkloadPodGroupAllDisruptionMode> {
    fn from(x: WorkloadPodGroupAllDisruptionMode) -> Self {
        as_val(x)
    }
}

/// WorkloadPodGroupAllDisruptionModeRef reads a WorkloadPodGroupAllDisruptionMode through its fields.
pub struct WorkloadPodGroupAllDisruptionModeRef(pub Ref<WorkloadPodGroupAllDisruptionMode>);

impl From<Ref<WorkloadPodGroupAllDisruptionMode>> for WorkloadPodGroupAllDisruptionModeRef {
    fn from(r: Ref<WorkloadPodGroupAllDisruptionMode>) -> Self {
        WorkloadPodGroupAllDisruptionModeRef(r)
    }
}

/// WorkloadPodGroupBasicSchedulingPolicy is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WorkloadPodGroupBasicSchedulingPolicy {
}

impl IntoValue for WorkloadPodGroupBasicSchedulingPolicy {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<WorkloadPodGroupBasicSchedulingPolicy> for Val<WorkloadPodGroupBasicSchedulingPolicy> {
    fn from(x: WorkloadPodGroupBasicSchedulingPolicy) -> Self {
        as_val(x)
    }
}

/// WorkloadPodGroupBasicSchedulingPolicyRef reads a WorkloadPodGroupBasicSchedulingPolicy through its fields.
pub struct WorkloadPodGroupBasicSchedulingPolicyRef(pub Ref<WorkloadPodGroupBasicSchedulingPolicy>);

impl From<Ref<WorkloadPodGroupBasicSchedulingPolicy>> for WorkloadPodGroupBasicSchedulingPolicyRef {
    fn from(r: Ref<WorkloadPodGroupBasicSchedulingPolicy>) -> Self {
        WorkloadPodGroupBasicSchedulingPolicyRef(r)
    }
}

/// WorkloadPodGroupDisruptionMode is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WorkloadPodGroupDisruptionMode {
    pub single: Val<WorkloadPodGroupSingleDisruptionMode>,
    pub all: Val<WorkloadPodGroupAllDisruptionMode>,
}

impl IntoValue for WorkloadPodGroupDisruptionMode {
    fn into_value(self) -> Value {
        fields(vec![("single", self.single.into_value()), ("all", self.all.into_value())])
    }
}

impl From<WorkloadPodGroupDisruptionMode> for Val<WorkloadPodGroupDisruptionMode> {
    fn from(x: WorkloadPodGroupDisruptionMode) -> Self {
        as_val(x)
    }
}

/// WorkloadPodGroupDisruptionModeRef reads a WorkloadPodGroupDisruptionMode through its fields.
pub struct WorkloadPodGroupDisruptionModeRef(pub Ref<WorkloadPodGroupDisruptionMode>);

impl From<Ref<WorkloadPodGroupDisruptionMode>> for WorkloadPodGroupDisruptionModeRef {
    fn from(r: Ref<WorkloadPodGroupDisruptionMode>) -> Self {
        WorkloadPodGroupDisruptionModeRef(r)
    }
}

impl WorkloadPodGroupDisruptionModeRef {
    pub fn single(&self) -> WorkloadPodGroupSingleDisruptionModeRef {
        WorkloadPodGroupSingleDisruptionModeRef(self.0.child("single"))
    }
    pub fn all(&self) -> WorkloadPodGroupAllDisruptionModeRef {
        WorkloadPodGroupAllDisruptionModeRef(self.0.child("all"))
    }
}

/// WorkloadPodGroupGangSchedulingPolicy is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WorkloadPodGroupGangSchedulingPolicy {
    pub min_count: Val<i64>,
}

impl IntoValue for WorkloadPodGroupGangSchedulingPolicy {
    fn into_value(self) -> Value {
        fields(vec![("minCount", self.min_count.into_value())])
    }
}

impl From<WorkloadPodGroupGangSchedulingPolicy> for Val<WorkloadPodGroupGangSchedulingPolicy> {
    fn from(x: WorkloadPodGroupGangSchedulingPolicy) -> Self {
        as_val(x)
    }
}

/// WorkloadPodGroupGangSchedulingPolicyRef reads a WorkloadPodGroupGangSchedulingPolicy through its fields.
pub struct WorkloadPodGroupGangSchedulingPolicyRef(pub Ref<WorkloadPodGroupGangSchedulingPolicy>);

impl From<Ref<WorkloadPodGroupGangSchedulingPolicy>> for WorkloadPodGroupGangSchedulingPolicyRef {
    fn from(r: Ref<WorkloadPodGroupGangSchedulingPolicy>) -> Self {
        WorkloadPodGroupGangSchedulingPolicyRef(r)
    }
}

impl WorkloadPodGroupGangSchedulingPolicyRef {
    pub fn min_count(&self) -> Ref<i64> {
        self.0.child("minCount")
    }
}

/// WorkloadPodGroupResourceClaim is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WorkloadPodGroupResourceClaim {
    pub name: Val<String>,
    pub resource_claim_name: Val<String>,
    pub resource_claim_template_name: Val<String>,
}

impl IntoValue for WorkloadPodGroupResourceClaim {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value()), ("resourceClaimName", self.resource_claim_name.into_value()), ("resourceClaimTemplateName", self.resource_claim_template_name.into_value())])
    }
}

impl From<WorkloadPodGroupResourceClaim> for Val<WorkloadPodGroupResourceClaim> {
    fn from(x: WorkloadPodGroupResourceClaim) -> Self {
        as_val(x)
    }
}

/// WorkloadPodGroupResourceClaimRef reads a WorkloadPodGroupResourceClaim through its fields.
pub struct WorkloadPodGroupResourceClaimRef(pub Ref<WorkloadPodGroupResourceClaim>);

impl From<Ref<WorkloadPodGroupResourceClaim>> for WorkloadPodGroupResourceClaimRef {
    fn from(r: Ref<WorkloadPodGroupResourceClaim>) -> Self {
        WorkloadPodGroupResourceClaimRef(r)
    }
}

impl WorkloadPodGroupResourceClaimRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
    pub fn resource_claim_name(&self) -> Ref<String> {
        self.0.child("resourceClaimName")
    }
    pub fn resource_claim_template_name(&self) -> Ref<String> {
        self.0.child("resourceClaimTemplateName")
    }
}

/// WorkloadPodGroupSchedulingConstraints is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WorkloadPodGroupSchedulingConstraints {
    pub topology: Val<Vec<Val<TopologyConstraint>>>,
}

impl IntoValue for WorkloadPodGroupSchedulingConstraints {
    fn into_value(self) -> Value {
        fields(vec![("topology", self.topology.into_value())])
    }
}

impl From<WorkloadPodGroupSchedulingConstraints> for Val<WorkloadPodGroupSchedulingConstraints> {
    fn from(x: WorkloadPodGroupSchedulingConstraints) -> Self {
        as_val(x)
    }
}

/// WorkloadPodGroupSchedulingConstraintsRef reads a WorkloadPodGroupSchedulingConstraints through its fields.
pub struct WorkloadPodGroupSchedulingConstraintsRef(pub Ref<WorkloadPodGroupSchedulingConstraints>);

impl From<Ref<WorkloadPodGroupSchedulingConstraints>> for WorkloadPodGroupSchedulingConstraintsRef {
    fn from(r: Ref<WorkloadPodGroupSchedulingConstraints>) -> Self {
        WorkloadPodGroupSchedulingConstraintsRef(r)
    }
}

impl WorkloadPodGroupSchedulingConstraintsRef {
    pub fn topology(&self) -> Ref<Vec<Val<TopologyConstraint>>> {
        self.0.child("topology")
    }
}

/// WorkloadPodGroupSchedulingPolicy is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WorkloadPodGroupSchedulingPolicy {
    pub basic: Val<WorkloadPodGroupBasicSchedulingPolicy>,
    pub gang: Val<WorkloadPodGroupGangSchedulingPolicy>,
}

impl IntoValue for WorkloadPodGroupSchedulingPolicy {
    fn into_value(self) -> Value {
        fields(vec![("basic", self.basic.into_value()), ("gang", self.gang.into_value())])
    }
}

impl From<WorkloadPodGroupSchedulingPolicy> for Val<WorkloadPodGroupSchedulingPolicy> {
    fn from(x: WorkloadPodGroupSchedulingPolicy) -> Self {
        as_val(x)
    }
}

/// WorkloadPodGroupSchedulingPolicyRef reads a WorkloadPodGroupSchedulingPolicy through its fields.
pub struct WorkloadPodGroupSchedulingPolicyRef(pub Ref<WorkloadPodGroupSchedulingPolicy>);

impl From<Ref<WorkloadPodGroupSchedulingPolicy>> for WorkloadPodGroupSchedulingPolicyRef {
    fn from(r: Ref<WorkloadPodGroupSchedulingPolicy>) -> Self {
        WorkloadPodGroupSchedulingPolicyRef(r)
    }
}

impl WorkloadPodGroupSchedulingPolicyRef {
    pub fn basic(&self) -> WorkloadPodGroupBasicSchedulingPolicyRef {
        WorkloadPodGroupBasicSchedulingPolicyRef(self.0.child("basic"))
    }
    pub fn gang(&self) -> WorkloadPodGroupGangSchedulingPolicyRef {
        WorkloadPodGroupGangSchedulingPolicyRef(self.0.child("gang"))
    }
}

/// WorkloadPodGroupSingleDisruptionMode is the Kubernetes API type, every field taking a Val.
#[derive(Default)]
pub struct WorkloadPodGroupSingleDisruptionMode {
}

impl IntoValue for WorkloadPodGroupSingleDisruptionMode {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<WorkloadPodGroupSingleDisruptionMode> for Val<WorkloadPodGroupSingleDisruptionMode> {
    fn from(x: WorkloadPodGroupSingleDisruptionMode) -> Self {
        as_val(x)
    }
}

/// WorkloadPodGroupSingleDisruptionModeRef reads a WorkloadPodGroupSingleDisruptionMode through its fields.
pub struct WorkloadPodGroupSingleDisruptionModeRef(pub Ref<WorkloadPodGroupSingleDisruptionMode>);

impl From<Ref<WorkloadPodGroupSingleDisruptionMode>> for WorkloadPodGroupSingleDisruptionModeRef {
    fn from(r: Ref<WorkloadPodGroupSingleDisruptionMode>) -> Self {
        WorkloadPodGroupSingleDisruptionModeRef(r)
    }
}
