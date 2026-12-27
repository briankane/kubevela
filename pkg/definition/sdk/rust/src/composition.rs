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

/// The definition composition.#SecretData of vela/composition.
pub const COMPOSITION_SECRET_DATA: PackageSchema = PackageSchema::new("vela/composition", "composition.#SecretData");

/// The definition composition.#Resource of vela/composition.
pub const COMPOSITION_RESOURCE: PackageSchema = PackageSchema::new("vela/composition", "composition.#Resource");

/// The definition composition.#Observe of vela/composition.
pub const COMPOSITION_OBSERVE: PackageSchema = PackageSchema::new("vela/composition", "composition.#Observe");

/// The definition composition.#Remove of vela/composition.
pub const COMPOSITION_REMOVE: PackageSchema = PackageSchema::new("vela/composition", "composition.#Remove");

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
