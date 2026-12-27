//! Code generated from the provider packages; DO NOT EDIT.
#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]

use crate::{IntoValue, IntOrString, Ref, Val, Value, Action, PackageSchema, as_val, fields};

/// ApplicationRestartWorkflowParams is what ApplicationRestartWorkflow takes.
#[derive(Default)]
pub struct ApplicationRestartWorkflowParams {
}

impl IntoValue for ApplicationRestartWorkflowParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationRestartWorkflowParams> for Val<ApplicationRestartWorkflowParams> {
    fn from(x: ApplicationRestartWorkflowParams) -> Self {
        as_val(x)
    }
}

/// ApplicationRestartWorkflowParamsRef reads a ApplicationRestartWorkflowParams through its fields.
pub struct ApplicationRestartWorkflowParamsRef(pub Ref<ApplicationRestartWorkflowParams>);

impl From<Ref<ApplicationRestartWorkflowParams>> for ApplicationRestartWorkflowParamsRef {
    fn from(r: Ref<ApplicationRestartWorkflowParams>) -> Self {
        ApplicationRestartWorkflowParamsRef(r)
    }
}

/// ApplicationRestartWorkflowReturns is what ApplicationRestartWorkflow returns.
#[derive(Default)]
pub struct ApplicationRestartWorkflowReturns {
}

impl IntoValue for ApplicationRestartWorkflowReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationRestartWorkflowReturns> for Val<ApplicationRestartWorkflowReturns> {
    fn from(x: ApplicationRestartWorkflowReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationRestartWorkflowReturnsRef reads a ApplicationRestartWorkflowReturns through its fields.
pub struct ApplicationRestartWorkflowReturnsRef(pub Ref<ApplicationRestartWorkflowReturns>);

impl From<Ref<ApplicationRestartWorkflowReturns>> for ApplicationRestartWorkflowReturnsRef {
    fn from(r: Ref<ApplicationRestartWorkflowReturns>) -> Self {
        ApplicationRestartWorkflowReturnsRef(r)
    }
}

/// The action application.#RestartWorkflow of vela/application.
pub const APPLICATION_RESTART_WORKFLOW: Action<ApplicationRestartWorkflowParams, ApplicationRestartWorkflowReturns, ApplicationRestartWorkflowReturnsRef> = Action::new("vela/application", "application.#RestartWorkflow", ApplicationRestartWorkflowReturnsRef);

/// ApplicationUpdateRevisionParams is what ApplicationUpdateRevision takes.
#[derive(Default)]
pub struct ApplicationUpdateRevisionParams {
    /// The publishVersion to set. Left out, an integer one goes up by one; the current one writes nothing
    pub version: Val<String>,
}

impl IntoValue for ApplicationUpdateRevisionParams {
    fn into_value(self) -> Value {
        fields(vec![("version", self.version.into_value())])
    }
}

impl From<ApplicationUpdateRevisionParams> for Val<ApplicationUpdateRevisionParams> {
    fn from(x: ApplicationUpdateRevisionParams) -> Self {
        as_val(x)
    }
}

/// ApplicationUpdateRevisionParamsRef reads a ApplicationUpdateRevisionParams through its fields.
pub struct ApplicationUpdateRevisionParamsRef(pub Ref<ApplicationUpdateRevisionParams>);

impl From<Ref<ApplicationUpdateRevisionParams>> for ApplicationUpdateRevisionParamsRef {
    fn from(r: Ref<ApplicationUpdateRevisionParams>) -> Self {
        ApplicationUpdateRevisionParamsRef(r)
    }
}

impl ApplicationUpdateRevisionParamsRef {
    pub fn version(&self) -> Ref<String> {
        self.0.child("version")
    }
}

/// ApplicationUpdateRevisionReturns is what ApplicationUpdateRevision returns.
#[derive(Default)]
pub struct ApplicationUpdateRevisionReturns {
}

impl IntoValue for ApplicationUpdateRevisionReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationUpdateRevisionReturns> for Val<ApplicationUpdateRevisionReturns> {
    fn from(x: ApplicationUpdateRevisionReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationUpdateRevisionReturnsRef reads a ApplicationUpdateRevisionReturns through its fields.
pub struct ApplicationUpdateRevisionReturnsRef(pub Ref<ApplicationUpdateRevisionReturns>);

impl From<Ref<ApplicationUpdateRevisionReturns>> for ApplicationUpdateRevisionReturnsRef {
    fn from(r: Ref<ApplicationUpdateRevisionReturns>) -> Self {
        ApplicationUpdateRevisionReturnsRef(r)
    }
}

/// The action application.#UpdateRevision of vela/application.
pub const APPLICATION_UPDATE_REVISION: Action<ApplicationUpdateRevisionParams, ApplicationUpdateRevisionReturns, ApplicationUpdateRevisionReturnsRef> = Action::new("vela/application", "application.#UpdateRevision", ApplicationUpdateRevisionReturnsRef);

/// ApplicationSuspendParams is what ApplicationSuspend takes.
#[derive(Default)]
pub struct ApplicationSuspendParams {
    /// The step to suspend. Left out, the whole workflow
    pub step: Val<String>,
}

impl IntoValue for ApplicationSuspendParams {
    fn into_value(self) -> Value {
        fields(vec![("step", self.step.into_value())])
    }
}

impl From<ApplicationSuspendParams> for Val<ApplicationSuspendParams> {
    fn from(x: ApplicationSuspendParams) -> Self {
        as_val(x)
    }
}

/// ApplicationSuspendParamsRef reads a ApplicationSuspendParams through its fields.
pub struct ApplicationSuspendParamsRef(pub Ref<ApplicationSuspendParams>);

impl From<Ref<ApplicationSuspendParams>> for ApplicationSuspendParamsRef {
    fn from(r: Ref<ApplicationSuspendParams>) -> Self {
        ApplicationSuspendParamsRef(r)
    }
}

impl ApplicationSuspendParamsRef {
    pub fn step(&self) -> Ref<String> {
        self.0.child("step")
    }
}

/// ApplicationSuspendReturns is what ApplicationSuspend returns.
#[derive(Default)]
pub struct ApplicationSuspendReturns {
}

impl IntoValue for ApplicationSuspendReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationSuspendReturns> for Val<ApplicationSuspendReturns> {
    fn from(x: ApplicationSuspendReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationSuspendReturnsRef reads a ApplicationSuspendReturns through its fields.
pub struct ApplicationSuspendReturnsRef(pub Ref<ApplicationSuspendReturns>);

impl From<Ref<ApplicationSuspendReturns>> for ApplicationSuspendReturnsRef {
    fn from(r: Ref<ApplicationSuspendReturns>) -> Self {
        ApplicationSuspendReturnsRef(r)
    }
}

/// The action application.#Suspend of vela/application.
pub const APPLICATION_SUSPEND: Action<ApplicationSuspendParams, ApplicationSuspendReturns, ApplicationSuspendReturnsRef> = Action::new("vela/application", "application.#Suspend", ApplicationSuspendReturnsRef);

/// ApplicationResumeParams is what ApplicationResume takes.
#[derive(Default)]
pub struct ApplicationResumeParams {
    /// The step to resume. Left out, the whole workflow
    pub step: Val<String>,
}

impl IntoValue for ApplicationResumeParams {
    fn into_value(self) -> Value {
        fields(vec![("step", self.step.into_value())])
    }
}

impl From<ApplicationResumeParams> for Val<ApplicationResumeParams> {
    fn from(x: ApplicationResumeParams) -> Self {
        as_val(x)
    }
}

/// ApplicationResumeParamsRef reads a ApplicationResumeParams through its fields.
pub struct ApplicationResumeParamsRef(pub Ref<ApplicationResumeParams>);

impl From<Ref<ApplicationResumeParams>> for ApplicationResumeParamsRef {
    fn from(r: Ref<ApplicationResumeParams>) -> Self {
        ApplicationResumeParamsRef(r)
    }
}

impl ApplicationResumeParamsRef {
    pub fn step(&self) -> Ref<String> {
        self.0.child("step")
    }
}

/// ApplicationResumeReturns is what ApplicationResume returns.
#[derive(Default)]
pub struct ApplicationResumeReturns {
}

impl IntoValue for ApplicationResumeReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationResumeReturns> for Val<ApplicationResumeReturns> {
    fn from(x: ApplicationResumeReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationResumeReturnsRef reads a ApplicationResumeReturns through its fields.
pub struct ApplicationResumeReturnsRef(pub Ref<ApplicationResumeReturns>);

impl From<Ref<ApplicationResumeReturns>> for ApplicationResumeReturnsRef {
    fn from(r: Ref<ApplicationResumeReturns>) -> Self {
        ApplicationResumeReturnsRef(r)
    }
}

/// The action application.#Resume of vela/application.
pub const APPLICATION_RESUME: Action<ApplicationResumeParams, ApplicationResumeReturns, ApplicationResumeReturnsRef> = Action::new("vela/application", "application.#Resume", ApplicationResumeReturnsRef);

/// ApplicationTerminateParams is what ApplicationTerminate takes.
#[derive(Default)]
pub struct ApplicationTerminateParams {
}

impl IntoValue for ApplicationTerminateParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationTerminateParams> for Val<ApplicationTerminateParams> {
    fn from(x: ApplicationTerminateParams) -> Self {
        as_val(x)
    }
}

/// ApplicationTerminateParamsRef reads a ApplicationTerminateParams through its fields.
pub struct ApplicationTerminateParamsRef(pub Ref<ApplicationTerminateParams>);

impl From<Ref<ApplicationTerminateParams>> for ApplicationTerminateParamsRef {
    fn from(r: Ref<ApplicationTerminateParams>) -> Self {
        ApplicationTerminateParamsRef(r)
    }
}

/// ApplicationTerminateReturns is what ApplicationTerminate returns.
#[derive(Default)]
pub struct ApplicationTerminateReturns {
}

impl IntoValue for ApplicationTerminateReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationTerminateReturns> for Val<ApplicationTerminateReturns> {
    fn from(x: ApplicationTerminateReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationTerminateReturnsRef reads a ApplicationTerminateReturns through its fields.
pub struct ApplicationTerminateReturnsRef(pub Ref<ApplicationTerminateReturns>);

impl From<Ref<ApplicationTerminateReturns>> for ApplicationTerminateReturnsRef {
    fn from(r: Ref<ApplicationTerminateReturns>) -> Self {
        ApplicationTerminateReturnsRef(r)
    }
}

/// The action application.#Terminate of vela/application.
pub const APPLICATION_TERMINATE: Action<ApplicationTerminateParams, ApplicationTerminateReturns, ApplicationTerminateReturnsRef> = Action::new("vela/application", "application.#Terminate", ApplicationTerminateReturnsRef);

/// ApplicationRestartStepParams is what ApplicationRestartStep takes.
#[derive(Default)]
pub struct ApplicationRestartStepParams {
    /// The step to run again, with the steps after it
    pub step: Val<String>,
}

impl IntoValue for ApplicationRestartStepParams {
    fn into_value(self) -> Value {
        fields(vec![("step", self.step.into_value())])
    }
}

impl From<ApplicationRestartStepParams> for Val<ApplicationRestartStepParams> {
    fn from(x: ApplicationRestartStepParams) -> Self {
        as_val(x)
    }
}

/// ApplicationRestartStepParamsRef reads a ApplicationRestartStepParams through its fields.
pub struct ApplicationRestartStepParamsRef(pub Ref<ApplicationRestartStepParams>);

impl From<Ref<ApplicationRestartStepParams>> for ApplicationRestartStepParamsRef {
    fn from(r: Ref<ApplicationRestartStepParams>) -> Self {
        ApplicationRestartStepParamsRef(r)
    }
}

impl ApplicationRestartStepParamsRef {
    pub fn step(&self) -> Ref<String> {
        self.0.child("step")
    }
}

/// ApplicationRestartStepReturns is what ApplicationRestartStep returns.
#[derive(Default)]
pub struct ApplicationRestartStepReturns {
}

impl IntoValue for ApplicationRestartStepReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationRestartStepReturns> for Val<ApplicationRestartStepReturns> {
    fn from(x: ApplicationRestartStepReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationRestartStepReturnsRef reads a ApplicationRestartStepReturns through its fields.
pub struct ApplicationRestartStepReturnsRef(pub Ref<ApplicationRestartStepReturns>);

impl From<Ref<ApplicationRestartStepReturns>> for ApplicationRestartStepReturnsRef {
    fn from(r: Ref<ApplicationRestartStepReturns>) -> Self {
        ApplicationRestartStepReturnsRef(r)
    }
}

/// The action application.#RestartStep of vela/application.
pub const APPLICATION_RESTART_STEP: Action<ApplicationRestartStepParams, ApplicationRestartStepReturns, ApplicationRestartStepReturnsRef> = Action::new("vela/application", "application.#RestartStep", ApplicationRestartStepReturnsRef);

/// ApplicationRollbackParams is what ApplicationRollback takes.
#[derive(Default)]
pub struct ApplicationRollbackParams {
}

impl IntoValue for ApplicationRollbackParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationRollbackParams> for Val<ApplicationRollbackParams> {
    fn from(x: ApplicationRollbackParams) -> Self {
        as_val(x)
    }
}

/// ApplicationRollbackParamsRef reads a ApplicationRollbackParams through its fields.
pub struct ApplicationRollbackParamsRef(pub Ref<ApplicationRollbackParams>);

impl From<Ref<ApplicationRollbackParams>> for ApplicationRollbackParamsRef {
    fn from(r: Ref<ApplicationRollbackParams>) -> Self {
        ApplicationRollbackParamsRef(r)
    }
}

/// ApplicationRollbackReturns is what ApplicationRollback returns.
#[derive(Default)]
pub struct ApplicationRollbackReturns {
}

impl IntoValue for ApplicationRollbackReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationRollbackReturns> for Val<ApplicationRollbackReturns> {
    fn from(x: ApplicationRollbackReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationRollbackReturnsRef reads a ApplicationRollbackReturns through its fields.
pub struct ApplicationRollbackReturnsRef(pub Ref<ApplicationRollbackReturns>);

impl From<Ref<ApplicationRollbackReturns>> for ApplicationRollbackReturnsRef {
    fn from(r: Ref<ApplicationRollbackReturns>) -> Self {
        ApplicationRollbackReturnsRef(r)
    }
}

/// The action application.#Rollback of vela/application.
pub const APPLICATION_ROLLBACK: Action<ApplicationRollbackParams, ApplicationRollbackReturns, ApplicationRollbackReturnsRef> = Action::new("vela/application", "application.#Rollback", ApplicationRollbackReturnsRef);

/// ApplicationPauseReconciliationParams is what ApplicationPauseReconciliation takes.
#[derive(Default)]
pub struct ApplicationPauseReconciliationParams {
}

impl IntoValue for ApplicationPauseReconciliationParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationPauseReconciliationParams> for Val<ApplicationPauseReconciliationParams> {
    fn from(x: ApplicationPauseReconciliationParams) -> Self {
        as_val(x)
    }
}

/// ApplicationPauseReconciliationParamsRef reads a ApplicationPauseReconciliationParams through its fields.
pub struct ApplicationPauseReconciliationParamsRef(pub Ref<ApplicationPauseReconciliationParams>);

impl From<Ref<ApplicationPauseReconciliationParams>> for ApplicationPauseReconciliationParamsRef {
    fn from(r: Ref<ApplicationPauseReconciliationParams>) -> Self {
        ApplicationPauseReconciliationParamsRef(r)
    }
}

/// ApplicationPauseReconciliationReturns is what ApplicationPauseReconciliation returns.
#[derive(Default)]
pub struct ApplicationPauseReconciliationReturns {
}

impl IntoValue for ApplicationPauseReconciliationReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationPauseReconciliationReturns> for Val<ApplicationPauseReconciliationReturns> {
    fn from(x: ApplicationPauseReconciliationReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationPauseReconciliationReturnsRef reads a ApplicationPauseReconciliationReturns through its fields.
pub struct ApplicationPauseReconciliationReturnsRef(pub Ref<ApplicationPauseReconciliationReturns>);

impl From<Ref<ApplicationPauseReconciliationReturns>> for ApplicationPauseReconciliationReturnsRef {
    fn from(r: Ref<ApplicationPauseReconciliationReturns>) -> Self {
        ApplicationPauseReconciliationReturnsRef(r)
    }
}

/// The action application.#PauseReconciliation of vela/application.
pub const APPLICATION_PAUSE_RECONCILIATION: Action<ApplicationPauseReconciliationParams, ApplicationPauseReconciliationReturns, ApplicationPauseReconciliationReturnsRef> = Action::new("vela/application", "application.#PauseReconciliation", ApplicationPauseReconciliationReturnsRef);

/// ApplicationResumeReconciliationParams is what ApplicationResumeReconciliation takes.
#[derive(Default)]
pub struct ApplicationResumeReconciliationParams {
}

impl IntoValue for ApplicationResumeReconciliationParams {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationResumeReconciliationParams> for Val<ApplicationResumeReconciliationParams> {
    fn from(x: ApplicationResumeReconciliationParams) -> Self {
        as_val(x)
    }
}

/// ApplicationResumeReconciliationParamsRef reads a ApplicationResumeReconciliationParams through its fields.
pub struct ApplicationResumeReconciliationParamsRef(pub Ref<ApplicationResumeReconciliationParams>);

impl From<Ref<ApplicationResumeReconciliationParams>> for ApplicationResumeReconciliationParamsRef {
    fn from(r: Ref<ApplicationResumeReconciliationParams>) -> Self {
        ApplicationResumeReconciliationParamsRef(r)
    }
}

/// ApplicationResumeReconciliationReturns is what ApplicationResumeReconciliation returns.
#[derive(Default)]
pub struct ApplicationResumeReconciliationReturns {
}

impl IntoValue for ApplicationResumeReconciliationReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationResumeReconciliationReturns> for Val<ApplicationResumeReconciliationReturns> {
    fn from(x: ApplicationResumeReconciliationReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationResumeReconciliationReturnsRef reads a ApplicationResumeReconciliationReturns through its fields.
pub struct ApplicationResumeReconciliationReturnsRef(pub Ref<ApplicationResumeReconciliationReturns>);

impl From<Ref<ApplicationResumeReconciliationReturns>> for ApplicationResumeReconciliationReturnsRef {
    fn from(r: Ref<ApplicationResumeReconciliationReturns>) -> Self {
        ApplicationResumeReconciliationReturnsRef(r)
    }
}

/// The action application.#ResumeReconciliation of vela/application.
pub const APPLICATION_RESUME_RECONCILIATION: Action<ApplicationResumeReconciliationParams, ApplicationResumeReconciliationReturns, ApplicationResumeReconciliationReturnsRef> = Action::new("vela/application", "application.#ResumeReconciliation", ApplicationResumeReconciliationReturnsRef);

/// ApplicationRestartComponentParams is what ApplicationRestartComponent takes.
#[derive(Default)]
pub struct ApplicationRestartComponentParams {
    /// The component whose Deployments, StatefulSets and DaemonSets roll their pods
    pub component: Val<String>,
}

impl IntoValue for ApplicationRestartComponentParams {
    fn into_value(self) -> Value {
        fields(vec![("component", self.component.into_value())])
    }
}

impl From<ApplicationRestartComponentParams> for Val<ApplicationRestartComponentParams> {
    fn from(x: ApplicationRestartComponentParams) -> Self {
        as_val(x)
    }
}

/// ApplicationRestartComponentParamsRef reads a ApplicationRestartComponentParams through its fields.
pub struct ApplicationRestartComponentParamsRef(pub Ref<ApplicationRestartComponentParams>);

impl From<Ref<ApplicationRestartComponentParams>> for ApplicationRestartComponentParamsRef {
    fn from(r: Ref<ApplicationRestartComponentParams>) -> Self {
        ApplicationRestartComponentParamsRef(r)
    }
}

impl ApplicationRestartComponentParamsRef {
    pub fn component(&self) -> Ref<String> {
        self.0.child("component")
    }
}

/// ApplicationRestartComponentReturns is what ApplicationRestartComponent returns.
#[derive(Default)]
pub struct ApplicationRestartComponentReturns {
}

impl IntoValue for ApplicationRestartComponentReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<ApplicationRestartComponentReturns> for Val<ApplicationRestartComponentReturns> {
    fn from(x: ApplicationRestartComponentReturns) -> Self {
        as_val(x)
    }
}

/// ApplicationRestartComponentReturnsRef reads a ApplicationRestartComponentReturns through its fields.
pub struct ApplicationRestartComponentReturnsRef(pub Ref<ApplicationRestartComponentReturns>);

impl From<Ref<ApplicationRestartComponentReturns>> for ApplicationRestartComponentReturnsRef {
    fn from(r: Ref<ApplicationRestartComponentReturns>) -> Self {
        ApplicationRestartComponentReturnsRef(r)
    }
}

/// The action application.#RestartComponent of vela/application.
pub const APPLICATION_RESTART_COMPONENT: Action<ApplicationRestartComponentParams, ApplicationRestartComponentReturns, ApplicationRestartComponentReturnsRef> = Action::new("vela/application", "application.#RestartComponent", ApplicationRestartComponentReturnsRef);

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

/// KubeApplyParams is what KubeApply takes.
#[derive(Default)]
pub struct KubeApplyParams {
    /// The hub only: leave it out
    pub cluster: Val<String>,
    /// The resource to apply, with server-side apply
    pub resource: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for KubeApplyParams {
    fn into_value(self) -> Value {
        fields(vec![("cluster", self.cluster.into_value()), ("resource", self.resource.into_value())])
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

/// KubePatchParams is what KubePatch takes.
#[derive(Default)]
pub struct KubePatchParams {
    /// The hub only: leave it out
    pub cluster: Val<String>,
    /// The resource to patch
    pub resource: Val<Value>,
    /// The Kubernetes patch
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
    pub fn resource(&self) -> Ref<Value> {
        self.0.child("resource")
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

/// NotifySlackParams is what NotifySlack takes.
#[derive(Default)]
pub struct NotifySlackParams {
    /// A Config whose url property is a Slack incoming webhook
    pub config: Val<String>,
    /// The message, in Slack's mrkdwn
    pub text: Val<String>,
    /// Slack Block Kit blocks, shown in place of text where Slack can
    pub blocks: Val<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>>,
}

impl IntoValue for NotifySlackParams {
    fn into_value(self) -> Value {
        fields(vec![("config", self.config.into_value()), ("text", self.text.into_value()), ("blocks", self.blocks.into_value())])
    }
}

impl From<NotifySlackParams> for Val<NotifySlackParams> {
    fn from(x: NotifySlackParams) -> Self {
        as_val(x)
    }
}

/// NotifySlackParamsRef reads a NotifySlackParams through its fields.
pub struct NotifySlackParamsRef(pub Ref<NotifySlackParams>);

impl From<Ref<NotifySlackParams>> for NotifySlackParamsRef {
    fn from(r: Ref<NotifySlackParams>) -> Self {
        NotifySlackParamsRef(r)
    }
}

impl NotifySlackParamsRef {
    pub fn config(&self) -> Ref<String> {
        self.0.child("config")
    }
    pub fn text(&self) -> Ref<String> {
        self.0.child("text")
    }
    pub fn blocks(&self) -> Ref<Vec<Val<std::collections::BTreeMap<String, Val<Value>>>>> {
        self.0.child("blocks")
    }
}

/// NotifySlackReturns is what NotifySlack returns.
#[derive(Default)]
pub struct NotifySlackReturns {
}

impl IntoValue for NotifySlackReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<NotifySlackReturns> for Val<NotifySlackReturns> {
    fn from(x: NotifySlackReturns) -> Self {
        as_val(x)
    }
}

/// NotifySlackReturnsRef reads a NotifySlackReturns through its fields.
pub struct NotifySlackReturnsRef(pub Ref<NotifySlackReturns>);

impl From<Ref<NotifySlackReturns>> for NotifySlackReturnsRef {
    fn from(r: Ref<NotifySlackReturns>) -> Self {
        NotifySlackReturnsRef(r)
    }
}

/// The action notify.#Slack of vela/notify.
pub const NOTIFY_SLACK: Action<NotifySlackParams, NotifySlackReturns, NotifySlackReturnsRef> = Action::new("vela/notify", "notify.#Slack", NotifySlackReturnsRef);

/// NotifyWebhookParams is what NotifyWebhook takes.
#[derive(Default)]
pub struct NotifyWebhookParams {
    /// A Config whose url property is the endpoint, with optional headers
    pub config: Val<String>,
    /// The JSON object to POST
    pub body: Val<std::collections::BTreeMap<String, Val<Value>>>,
}

impl IntoValue for NotifyWebhookParams {
    fn into_value(self) -> Value {
        fields(vec![("config", self.config.into_value()), ("body", self.body.into_value())])
    }
}

impl From<NotifyWebhookParams> for Val<NotifyWebhookParams> {
    fn from(x: NotifyWebhookParams) -> Self {
        as_val(x)
    }
}

/// NotifyWebhookParamsRef reads a NotifyWebhookParams through its fields.
pub struct NotifyWebhookParamsRef(pub Ref<NotifyWebhookParams>);

impl From<Ref<NotifyWebhookParams>> for NotifyWebhookParamsRef {
    fn from(r: Ref<NotifyWebhookParams>) -> Self {
        NotifyWebhookParamsRef(r)
    }
}

impl NotifyWebhookParamsRef {
    pub fn config(&self) -> Ref<String> {
        self.0.child("config")
    }
    pub fn body(&self) -> Ref<std::collections::BTreeMap<String, Val<Value>>> {
        self.0.child("body")
    }
}

/// NotifyWebhookReturns is what NotifyWebhook returns.
#[derive(Default)]
pub struct NotifyWebhookReturns {
}

impl IntoValue for NotifyWebhookReturns {
    fn into_value(self) -> Value {
        fields(vec![])
    }
}

impl From<NotifyWebhookReturns> for Val<NotifyWebhookReturns> {
    fn from(x: NotifyWebhookReturns) -> Self {
        as_val(x)
    }
}

/// NotifyWebhookReturnsRef reads a NotifyWebhookReturns through its fields.
pub struct NotifyWebhookReturnsRef(pub Ref<NotifyWebhookReturns>);

impl From<Ref<NotifyWebhookReturns>> for NotifyWebhookReturnsRef {
    fn from(r: Ref<NotifyWebhookReturns>) -> Self {
        NotifyWebhookReturnsRef(r)
    }
}

/// The action notify.#Webhook of vela/notify.
pub const NOTIFY_WEBHOOK: Action<NotifyWebhookParams, NotifyWebhookReturns, NotifyWebhookReturnsRef> = Action::new("vela/notify", "notify.#Webhook", NotifyWebhookReturnsRef);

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
