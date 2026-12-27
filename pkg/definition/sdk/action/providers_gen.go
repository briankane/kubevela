// Code generated from the provider packages; DO NOT EDIT.

package action

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

// ApplicationRestartWorkflowParams is what ApplicationRestartWorkflow takes.
type ApplicationRestartWorkflowParams struct {
	sdk.ValOf[ApplicationRestartWorkflowParams] `json:"-"`
}

// ApplicationRestartWorkflowParamsRef reads a ApplicationRestartWorkflowParams through its fields.
type ApplicationRestartWorkflowParamsRef struct {
	sdk.Ref[ApplicationRestartWorkflowParams]
}

// ApplicationRestartWorkflowParamsAt reads r through its fields.
func ApplicationRestartWorkflowParamsAt(r sdk.Ref[ApplicationRestartWorkflowParams]) ApplicationRestartWorkflowParamsRef {
	return ApplicationRestartWorkflowParamsRef{r}
}

// ApplicationRestartWorkflowReturns is what ApplicationRestartWorkflow returns.
type ApplicationRestartWorkflowReturns struct {
	sdk.ValOf[ApplicationRestartWorkflowReturns] `json:"-"`
}

// ApplicationRestartWorkflowReturnsRef reads a ApplicationRestartWorkflowReturns through its fields.
type ApplicationRestartWorkflowReturnsRef struct {
	sdk.Ref[ApplicationRestartWorkflowReturns]
}

// ApplicationRestartWorkflowReturnsAt reads r through its fields.
func ApplicationRestartWorkflowReturnsAt(r sdk.Ref[ApplicationRestartWorkflowReturns]) ApplicationRestartWorkflowReturnsRef {
	return ApplicationRestartWorkflowReturnsRef{r}
}

// ApplicationRestartWorkflow is the action application.#RestartWorkflow of vela/application.
var ApplicationRestartWorkflow = sdk.NewAction[ApplicationRestartWorkflowParams, ApplicationRestartWorkflowReturns, ApplicationRestartWorkflowReturnsRef]("vela/application", "application.#RestartWorkflow", ApplicationRestartWorkflowReturnsAt)

// ApplicationUpdateRevisionParams is what ApplicationUpdateRevision takes.
type ApplicationUpdateRevisionParams struct {
	sdk.ValOf[ApplicationUpdateRevisionParams] `json:"-"`
	// The publishVersion to set. Left out, an integer one goes up by one; the current one writes nothing
	Version sdk.Val[string] `json:"version,omitzero"`
}

// ApplicationUpdateRevisionParamsRef reads a ApplicationUpdateRevisionParams through its fields.
type ApplicationUpdateRevisionParamsRef struct {
	sdk.Ref[ApplicationUpdateRevisionParams]
}

// ApplicationUpdateRevisionParamsAt reads r through its fields.
func ApplicationUpdateRevisionParamsAt(r sdk.Ref[ApplicationUpdateRevisionParams]) ApplicationUpdateRevisionParamsRef {
	return ApplicationUpdateRevisionParamsRef{r}
}

func (r ApplicationUpdateRevisionParamsRef) Version() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "version")
}

// ApplicationUpdateRevisionReturns is what ApplicationUpdateRevision returns.
type ApplicationUpdateRevisionReturns struct {
	sdk.ValOf[ApplicationUpdateRevisionReturns] `json:"-"`
}

// ApplicationUpdateRevisionReturnsRef reads a ApplicationUpdateRevisionReturns through its fields.
type ApplicationUpdateRevisionReturnsRef struct {
	sdk.Ref[ApplicationUpdateRevisionReturns]
}

// ApplicationUpdateRevisionReturnsAt reads r through its fields.
func ApplicationUpdateRevisionReturnsAt(r sdk.Ref[ApplicationUpdateRevisionReturns]) ApplicationUpdateRevisionReturnsRef {
	return ApplicationUpdateRevisionReturnsRef{r}
}

// ApplicationUpdateRevision is the action application.#UpdateRevision of vela/application.
var ApplicationUpdateRevision = sdk.NewAction[ApplicationUpdateRevisionParams, ApplicationUpdateRevisionReturns, ApplicationUpdateRevisionReturnsRef]("vela/application", "application.#UpdateRevision", ApplicationUpdateRevisionReturnsAt)

// ApplicationSuspendParams is what ApplicationSuspend takes.
type ApplicationSuspendParams struct {
	sdk.ValOf[ApplicationSuspendParams] `json:"-"`
	// The step to suspend. Left out, the whole workflow
	Step sdk.Val[string] `json:"step,omitzero"`
}

// ApplicationSuspendParamsRef reads a ApplicationSuspendParams through its fields.
type ApplicationSuspendParamsRef struct {
	sdk.Ref[ApplicationSuspendParams]
}

// ApplicationSuspendParamsAt reads r through its fields.
func ApplicationSuspendParamsAt(r sdk.Ref[ApplicationSuspendParams]) ApplicationSuspendParamsRef {
	return ApplicationSuspendParamsRef{r}
}

func (r ApplicationSuspendParamsRef) Step() sdk.Ref[string] { return sdk.Child[string](r.Ref, "step") }

// ApplicationSuspendReturns is what ApplicationSuspend returns.
type ApplicationSuspendReturns struct {
	sdk.ValOf[ApplicationSuspendReturns] `json:"-"`
}

// ApplicationSuspendReturnsRef reads a ApplicationSuspendReturns through its fields.
type ApplicationSuspendReturnsRef struct {
	sdk.Ref[ApplicationSuspendReturns]
}

// ApplicationSuspendReturnsAt reads r through its fields.
func ApplicationSuspendReturnsAt(r sdk.Ref[ApplicationSuspendReturns]) ApplicationSuspendReturnsRef {
	return ApplicationSuspendReturnsRef{r}
}

// ApplicationSuspend is the action application.#Suspend of vela/application.
var ApplicationSuspend = sdk.NewAction[ApplicationSuspendParams, ApplicationSuspendReturns, ApplicationSuspendReturnsRef]("vela/application", "application.#Suspend", ApplicationSuspendReturnsAt)

// ApplicationResumeParams is what ApplicationResume takes.
type ApplicationResumeParams struct {
	sdk.ValOf[ApplicationResumeParams] `json:"-"`
	// The step to resume. Left out, the whole workflow
	Step sdk.Val[string] `json:"step,omitzero"`
}

// ApplicationResumeParamsRef reads a ApplicationResumeParams through its fields.
type ApplicationResumeParamsRef struct {
	sdk.Ref[ApplicationResumeParams]
}

// ApplicationResumeParamsAt reads r through its fields.
func ApplicationResumeParamsAt(r sdk.Ref[ApplicationResumeParams]) ApplicationResumeParamsRef {
	return ApplicationResumeParamsRef{r}
}

func (r ApplicationResumeParamsRef) Step() sdk.Ref[string] { return sdk.Child[string](r.Ref, "step") }

// ApplicationResumeReturns is what ApplicationResume returns.
type ApplicationResumeReturns struct {
	sdk.ValOf[ApplicationResumeReturns] `json:"-"`
}

// ApplicationResumeReturnsRef reads a ApplicationResumeReturns through its fields.
type ApplicationResumeReturnsRef struct {
	sdk.Ref[ApplicationResumeReturns]
}

// ApplicationResumeReturnsAt reads r through its fields.
func ApplicationResumeReturnsAt(r sdk.Ref[ApplicationResumeReturns]) ApplicationResumeReturnsRef {
	return ApplicationResumeReturnsRef{r}
}

// ApplicationResume is the action application.#Resume of vela/application.
var ApplicationResume = sdk.NewAction[ApplicationResumeParams, ApplicationResumeReturns, ApplicationResumeReturnsRef]("vela/application", "application.#Resume", ApplicationResumeReturnsAt)

// ApplicationTerminateParams is what ApplicationTerminate takes.
type ApplicationTerminateParams struct {
	sdk.ValOf[ApplicationTerminateParams] `json:"-"`
}

// ApplicationTerminateParamsRef reads a ApplicationTerminateParams through its fields.
type ApplicationTerminateParamsRef struct {
	sdk.Ref[ApplicationTerminateParams]
}

// ApplicationTerminateParamsAt reads r through its fields.
func ApplicationTerminateParamsAt(r sdk.Ref[ApplicationTerminateParams]) ApplicationTerminateParamsRef {
	return ApplicationTerminateParamsRef{r}
}

// ApplicationTerminateReturns is what ApplicationTerminate returns.
type ApplicationTerminateReturns struct {
	sdk.ValOf[ApplicationTerminateReturns] `json:"-"`
}

// ApplicationTerminateReturnsRef reads a ApplicationTerminateReturns through its fields.
type ApplicationTerminateReturnsRef struct {
	sdk.Ref[ApplicationTerminateReturns]
}

// ApplicationTerminateReturnsAt reads r through its fields.
func ApplicationTerminateReturnsAt(r sdk.Ref[ApplicationTerminateReturns]) ApplicationTerminateReturnsRef {
	return ApplicationTerminateReturnsRef{r}
}

// ApplicationTerminate is the action application.#Terminate of vela/application.
var ApplicationTerminate = sdk.NewAction[ApplicationTerminateParams, ApplicationTerminateReturns, ApplicationTerminateReturnsRef]("vela/application", "application.#Terminate", ApplicationTerminateReturnsAt)

// ApplicationRestartStepParams is what ApplicationRestartStep takes.
type ApplicationRestartStepParams struct {
	sdk.ValOf[ApplicationRestartStepParams] `json:"-"`
	// The step to run again, with the steps after it
	Step sdk.Val[string] `json:"step,omitzero"`
}

// ApplicationRestartStepParamsRef reads a ApplicationRestartStepParams through its fields.
type ApplicationRestartStepParamsRef struct {
	sdk.Ref[ApplicationRestartStepParams]
}

// ApplicationRestartStepParamsAt reads r through its fields.
func ApplicationRestartStepParamsAt(r sdk.Ref[ApplicationRestartStepParams]) ApplicationRestartStepParamsRef {
	return ApplicationRestartStepParamsRef{r}
}

func (r ApplicationRestartStepParamsRef) Step() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "step")
}

// ApplicationRestartStepReturns is what ApplicationRestartStep returns.
type ApplicationRestartStepReturns struct {
	sdk.ValOf[ApplicationRestartStepReturns] `json:"-"`
}

// ApplicationRestartStepReturnsRef reads a ApplicationRestartStepReturns through its fields.
type ApplicationRestartStepReturnsRef struct {
	sdk.Ref[ApplicationRestartStepReturns]
}

// ApplicationRestartStepReturnsAt reads r through its fields.
func ApplicationRestartStepReturnsAt(r sdk.Ref[ApplicationRestartStepReturns]) ApplicationRestartStepReturnsRef {
	return ApplicationRestartStepReturnsRef{r}
}

// ApplicationRestartStep is the action application.#RestartStep of vela/application.
var ApplicationRestartStep = sdk.NewAction[ApplicationRestartStepParams, ApplicationRestartStepReturns, ApplicationRestartStepReturnsRef]("vela/application", "application.#RestartStep", ApplicationRestartStepReturnsAt)

// ApplicationRollbackParams is what ApplicationRollback takes.
type ApplicationRollbackParams struct {
	sdk.ValOf[ApplicationRollbackParams] `json:"-"`
}

// ApplicationRollbackParamsRef reads a ApplicationRollbackParams through its fields.
type ApplicationRollbackParamsRef struct {
	sdk.Ref[ApplicationRollbackParams]
}

// ApplicationRollbackParamsAt reads r through its fields.
func ApplicationRollbackParamsAt(r sdk.Ref[ApplicationRollbackParams]) ApplicationRollbackParamsRef {
	return ApplicationRollbackParamsRef{r}
}

// ApplicationRollbackReturns is what ApplicationRollback returns.
type ApplicationRollbackReturns struct {
	sdk.ValOf[ApplicationRollbackReturns] `json:"-"`
}

// ApplicationRollbackReturnsRef reads a ApplicationRollbackReturns through its fields.
type ApplicationRollbackReturnsRef struct {
	sdk.Ref[ApplicationRollbackReturns]
}

// ApplicationRollbackReturnsAt reads r through its fields.
func ApplicationRollbackReturnsAt(r sdk.Ref[ApplicationRollbackReturns]) ApplicationRollbackReturnsRef {
	return ApplicationRollbackReturnsRef{r}
}

// ApplicationRollback is the action application.#Rollback of vela/application.
var ApplicationRollback = sdk.NewAction[ApplicationRollbackParams, ApplicationRollbackReturns, ApplicationRollbackReturnsRef]("vela/application", "application.#Rollback", ApplicationRollbackReturnsAt)

// ApplicationPauseReconciliationParams is what ApplicationPauseReconciliation takes.
type ApplicationPauseReconciliationParams struct {
	sdk.ValOf[ApplicationPauseReconciliationParams] `json:"-"`
}

// ApplicationPauseReconciliationParamsRef reads a ApplicationPauseReconciliationParams through its fields.
type ApplicationPauseReconciliationParamsRef struct {
	sdk.Ref[ApplicationPauseReconciliationParams]
}

// ApplicationPauseReconciliationParamsAt reads r through its fields.
func ApplicationPauseReconciliationParamsAt(r sdk.Ref[ApplicationPauseReconciliationParams]) ApplicationPauseReconciliationParamsRef {
	return ApplicationPauseReconciliationParamsRef{r}
}

// ApplicationPauseReconciliationReturns is what ApplicationPauseReconciliation returns.
type ApplicationPauseReconciliationReturns struct {
	sdk.ValOf[ApplicationPauseReconciliationReturns] `json:"-"`
}

// ApplicationPauseReconciliationReturnsRef reads a ApplicationPauseReconciliationReturns through its fields.
type ApplicationPauseReconciliationReturnsRef struct {
	sdk.Ref[ApplicationPauseReconciliationReturns]
}

// ApplicationPauseReconciliationReturnsAt reads r through its fields.
func ApplicationPauseReconciliationReturnsAt(r sdk.Ref[ApplicationPauseReconciliationReturns]) ApplicationPauseReconciliationReturnsRef {
	return ApplicationPauseReconciliationReturnsRef{r}
}

// ApplicationPauseReconciliation is the action application.#PauseReconciliation of vela/application.
var ApplicationPauseReconciliation = sdk.NewAction[ApplicationPauseReconciliationParams, ApplicationPauseReconciliationReturns, ApplicationPauseReconciliationReturnsRef]("vela/application", "application.#PauseReconciliation", ApplicationPauseReconciliationReturnsAt)

// ApplicationResumeReconciliationParams is what ApplicationResumeReconciliation takes.
type ApplicationResumeReconciliationParams struct {
	sdk.ValOf[ApplicationResumeReconciliationParams] `json:"-"`
}

// ApplicationResumeReconciliationParamsRef reads a ApplicationResumeReconciliationParams through its fields.
type ApplicationResumeReconciliationParamsRef struct {
	sdk.Ref[ApplicationResumeReconciliationParams]
}

// ApplicationResumeReconciliationParamsAt reads r through its fields.
func ApplicationResumeReconciliationParamsAt(r sdk.Ref[ApplicationResumeReconciliationParams]) ApplicationResumeReconciliationParamsRef {
	return ApplicationResumeReconciliationParamsRef{r}
}

// ApplicationResumeReconciliationReturns is what ApplicationResumeReconciliation returns.
type ApplicationResumeReconciliationReturns struct {
	sdk.ValOf[ApplicationResumeReconciliationReturns] `json:"-"`
}

// ApplicationResumeReconciliationReturnsRef reads a ApplicationResumeReconciliationReturns through its fields.
type ApplicationResumeReconciliationReturnsRef struct {
	sdk.Ref[ApplicationResumeReconciliationReturns]
}

// ApplicationResumeReconciliationReturnsAt reads r through its fields.
func ApplicationResumeReconciliationReturnsAt(r sdk.Ref[ApplicationResumeReconciliationReturns]) ApplicationResumeReconciliationReturnsRef {
	return ApplicationResumeReconciliationReturnsRef{r}
}

// ApplicationResumeReconciliation is the action application.#ResumeReconciliation of vela/application.
var ApplicationResumeReconciliation = sdk.NewAction[ApplicationResumeReconciliationParams, ApplicationResumeReconciliationReturns, ApplicationResumeReconciliationReturnsRef]("vela/application", "application.#ResumeReconciliation", ApplicationResumeReconciliationReturnsAt)

// ApplicationRestartComponentParams is what ApplicationRestartComponent takes.
type ApplicationRestartComponentParams struct {
	sdk.ValOf[ApplicationRestartComponentParams] `json:"-"`
	// The component whose Deployments, StatefulSets and DaemonSets roll their pods
	Component sdk.Val[string] `json:"component,omitzero"`
}

// ApplicationRestartComponentParamsRef reads a ApplicationRestartComponentParams through its fields.
type ApplicationRestartComponentParamsRef struct {
	sdk.Ref[ApplicationRestartComponentParams]
}

// ApplicationRestartComponentParamsAt reads r through its fields.
func ApplicationRestartComponentParamsAt(r sdk.Ref[ApplicationRestartComponentParams]) ApplicationRestartComponentParamsRef {
	return ApplicationRestartComponentParamsRef{r}
}

func (r ApplicationRestartComponentParamsRef) Component() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "component")
}

// ApplicationRestartComponentReturns is what ApplicationRestartComponent returns.
type ApplicationRestartComponentReturns struct {
	sdk.ValOf[ApplicationRestartComponentReturns] `json:"-"`
}

// ApplicationRestartComponentReturnsRef reads a ApplicationRestartComponentReturns through its fields.
type ApplicationRestartComponentReturnsRef struct {
	sdk.Ref[ApplicationRestartComponentReturns]
}

// ApplicationRestartComponentReturnsAt reads r through its fields.
func ApplicationRestartComponentReturnsAt(r sdk.Ref[ApplicationRestartComponentReturns]) ApplicationRestartComponentReturnsRef {
	return ApplicationRestartComponentReturnsRef{r}
}

// ApplicationRestartComponent is the action application.#RestartComponent of vela/application.
var ApplicationRestartComponent = sdk.NewAction[ApplicationRestartComponentParams, ApplicationRestartComponentReturns, ApplicationRestartComponentReturnsRef]("vela/application", "application.#RestartComponent", ApplicationRestartComponentReturnsAt)

// Base64EncodeParams is what Base64Encode takes.
type Base64EncodeParams struct {
	sdk.ValOf[Base64EncodeParams] `json:"-"`
}

// Base64EncodeParamsRef reads a Base64EncodeParams through its fields.
type Base64EncodeParamsRef struct{ sdk.Ref[Base64EncodeParams] }

// Base64EncodeParamsAt reads r through its fields.
func Base64EncodeParamsAt(r sdk.Ref[Base64EncodeParams]) Base64EncodeParamsRef {
	return Base64EncodeParamsRef{r}
}

// Base64EncodeReturns is what Base64Encode returns.
type Base64EncodeReturns struct {
	sdk.ValOf[Base64EncodeReturns] `json:"-"`
}

// Base64EncodeReturnsRef reads a Base64EncodeReturns through its fields.
type Base64EncodeReturnsRef struct{ sdk.Ref[Base64EncodeReturns] }

// Base64EncodeReturnsAt reads r through its fields.
func Base64EncodeReturnsAt(r sdk.Ref[Base64EncodeReturns]) Base64EncodeReturnsRef {
	return Base64EncodeReturnsRef{r}
}

// Base64Encode is the action base64.#Encode of vela/base64.
var Base64Encode = sdk.NewAction[Base64EncodeParams, Base64EncodeReturns, Base64EncodeReturnsRef]("vela/base64", "base64.#Encode", Base64EncodeReturnsAt)

// Base64DecodeParams is what Base64Decode takes.
type Base64DecodeParams struct {
	sdk.ValOf[Base64DecodeParams] `json:"-"`
}

// Base64DecodeParamsRef reads a Base64DecodeParams through its fields.
type Base64DecodeParamsRef struct{ sdk.Ref[Base64DecodeParams] }

// Base64DecodeParamsAt reads r through its fields.
func Base64DecodeParamsAt(r sdk.Ref[Base64DecodeParams]) Base64DecodeParamsRef {
	return Base64DecodeParamsRef{r}
}

// Base64DecodeReturns is what Base64Decode returns.
type Base64DecodeReturns struct {
	sdk.ValOf[Base64DecodeReturns] `json:"-"`
}

// Base64DecodeReturnsRef reads a Base64DecodeReturns through its fields.
type Base64DecodeReturnsRef struct{ sdk.Ref[Base64DecodeReturns] }

// Base64DecodeReturnsAt reads r through its fields.
func Base64DecodeReturnsAt(r sdk.Ref[Base64DecodeReturns]) Base64DecodeReturnsRef {
	return Base64DecodeReturnsRef{r}
}

// Base64Decode is the action base64.#Decode of vela/base64.
var Base64Decode = sdk.NewAction[Base64DecodeParams, Base64DecodeReturns, Base64DecodeReturnsRef]("vela/base64", "base64.#Decode", Base64DecodeReturnsAt)

// CueStrategyUnifyParams is what CueStrategyUnify takes.
type CueStrategyUnifyParams struct {
	sdk.ValOf[CueStrategyUnifyParams] `json:"-"`
	Value                             sdk.Val[map[string]any] `json:"value,omitzero"`
	Patch                             sdk.Val[map[string]any] `json:"patch,omitzero"`
}

// CueStrategyUnifyParamsRef reads a CueStrategyUnifyParams through its fields.
type CueStrategyUnifyParamsRef struct {
	sdk.Ref[CueStrategyUnifyParams]
}

// CueStrategyUnifyParamsAt reads r through its fields.
func CueStrategyUnifyParamsAt(r sdk.Ref[CueStrategyUnifyParams]) CueStrategyUnifyParamsRef {
	return CueStrategyUnifyParamsRef{r}
}

func (r CueStrategyUnifyParamsRef) Value() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "value")
}

func (r CueStrategyUnifyParamsRef) Patch() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "patch")
}

// CueStrategyUnifyReturns is what CueStrategyUnify returns.
type CueStrategyUnifyReturns struct {
	sdk.ValOf[CueStrategyUnifyReturns] `json:"-"`
}

// CueStrategyUnifyReturnsRef reads a CueStrategyUnifyReturns through its fields.
type CueStrategyUnifyReturnsRef struct {
	sdk.Ref[CueStrategyUnifyReturns]
}

// CueStrategyUnifyReturnsAt reads r through its fields.
func CueStrategyUnifyReturnsAt(r sdk.Ref[CueStrategyUnifyReturns]) CueStrategyUnifyReturnsRef {
	return CueStrategyUnifyReturnsRef{r}
}

// CueStrategyUnify is the action cue.#StrategyUnify of vela/cue.
var CueStrategyUnify = sdk.NewAction[CueStrategyUnifyParams, CueStrategyUnifyReturns, CueStrategyUnifyReturnsRef]("vela/cue", "cue.#StrategyUnify", CueStrategyUnifyReturnsAt)

// HttpDoParamsRequestAuth is generated.
type HttpDoParamsRequestAuth struct {
	sdk.ValOf[HttpDoParamsRequestAuth] `json:"-"`
	// The name of the Config holding them; its template names the scheme
	Config sdk.Val[string] `json:"config,omitzero"`
}

// HttpDoParamsRequestAuthRef reads a HttpDoParamsRequestAuth through its fields.
type HttpDoParamsRequestAuthRef struct {
	sdk.Ref[HttpDoParamsRequestAuth]
}

// HttpDoParamsRequestAuthAt reads r through its fields.
func HttpDoParamsRequestAuthAt(r sdk.Ref[HttpDoParamsRequestAuth]) HttpDoParamsRequestAuthRef {
	return HttpDoParamsRequestAuthRef{r}
}

func (r HttpDoParamsRequestAuthRef) Config() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "config")
}

// HttpDoParamsRequest is generated.
type HttpDoParamsRequest struct {
	sdk.ValOf[HttpDoParamsRequest] `json:"-"`
	// The request body
	Body sdk.Val[string] `json:"body,omitzero"`
	// The header of the request
	Header sdk.Val[map[string]string] `json:"header,omitzero"`
	// The trailer of the request
	Trailer sdk.Val[map[string]string] `json:"trailer,omitzero"`
	// The credentials to send, applied by the provider so the secret never enters CUE
	Auth sdk.Val[HttpDoParamsRequestAuth] `json:"auth,omitzero"`
}

// HttpDoParamsRequestRef reads a HttpDoParamsRequest through its fields.
type HttpDoParamsRequestRef struct{ sdk.Ref[HttpDoParamsRequest] }

// HttpDoParamsRequestAt reads r through its fields.
func HttpDoParamsRequestAt(r sdk.Ref[HttpDoParamsRequest]) HttpDoParamsRequestRef {
	return HttpDoParamsRequestRef{r}
}

func (r HttpDoParamsRequestRef) Body() sdk.Ref[string] { return sdk.Child[string](r.Ref, "body") }

func (r HttpDoParamsRequestRef) Header() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "header")
}

func (r HttpDoParamsRequestRef) Trailer() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "trailer")
}

func (r HttpDoParamsRequestRef) Auth() HttpDoParamsRequestAuthRef {
	return HttpDoParamsRequestAuthAt(sdk.Child[HttpDoParamsRequestAuth](r.Ref, "auth"))
}

// HttpDoParams is what HttpDo takes.
type HttpDoParams struct {
	sdk.ValOf[HttpDoParams] `json:"-"`
	// The method of HTTP request
	Method sdk.Val[string] `json:"method,omitzero"`
	// The url to request
	Url sdk.Val[string] `json:"url,omitzero"`
	// The request config
	Request sdk.Val[HttpDoParamsRequest] `json:"request,omitzero"`
}

// HttpDoParamsRef reads a HttpDoParams through its fields.
type HttpDoParamsRef struct{ sdk.Ref[HttpDoParams] }

// HttpDoParamsAt reads r through its fields.
func HttpDoParamsAt(r sdk.Ref[HttpDoParams]) HttpDoParamsRef { return HttpDoParamsRef{r} }

func (r HttpDoParamsRef) Method() sdk.Ref[string] { return sdk.Child[string](r.Ref, "method") }

func (r HttpDoParamsRef) Url() sdk.Ref[string] { return sdk.Child[string](r.Ref, "url") }

func (r HttpDoParamsRef) Request() HttpDoParamsRequestRef {
	return HttpDoParamsRequestAt(sdk.Child[HttpDoParamsRequest](r.Ref, "request"))
}

// HttpDoReturns is what HttpDo returns.
type HttpDoReturns struct {
	sdk.ValOf[HttpDoReturns] `json:"-"`
	// The body of the response
	Body sdk.Val[string] `json:"body,omitzero"`
	// The header of the response
	Header sdk.Val[map[string][]string] `json:"header,omitzero"`
	// The trailer of the response
	Trailer sdk.Val[map[string][]string] `json:"trailer,omitzero"`
	// The status code of the response
	StatusCode sdk.Val[int] `json:"statusCode,omitzero"`
}

// HttpDoReturnsRef reads a HttpDoReturns through its fields.
type HttpDoReturnsRef struct{ sdk.Ref[HttpDoReturns] }

// HttpDoReturnsAt reads r through its fields.
func HttpDoReturnsAt(r sdk.Ref[HttpDoReturns]) HttpDoReturnsRef { return HttpDoReturnsRef{r} }

func (r HttpDoReturnsRef) Body() sdk.Ref[string] { return sdk.Child[string](r.Ref, "body") }

func (r HttpDoReturnsRef) Header() sdk.Ref[map[string][]string] {
	return sdk.Child[map[string][]string](r.Ref, "header")
}

func (r HttpDoReturnsRef) Trailer() sdk.Ref[map[string][]string] {
	return sdk.Child[map[string][]string](r.Ref, "trailer")
}

func (r HttpDoReturnsRef) StatusCode() sdk.Ref[int] { return sdk.Child[int](r.Ref, "statusCode") }

// HttpDo is the action http.#Do of vela/http.
var HttpDo = sdk.NewAction[HttpDoParams, HttpDoReturns, HttpDoReturnsRef]("vela/http", "http.#Do", HttpDoReturnsAt)

// KubeApplyParams is what KubeApply takes.
type KubeApplyParams struct {
	sdk.ValOf[KubeApplyParams] `json:"-"`
	// The hub only: leave it out
	Cluster sdk.Val[string] `json:"cluster,omitzero"`
	// The resource to apply, with server-side apply
	Resource sdk.Val[map[string]any] `json:"resource,omitzero"`
}

// KubeApplyParamsRef reads a KubeApplyParams through its fields.
type KubeApplyParamsRef struct{ sdk.Ref[KubeApplyParams] }

// KubeApplyParamsAt reads r through its fields.
func KubeApplyParamsAt(r sdk.Ref[KubeApplyParams]) KubeApplyParamsRef { return KubeApplyParamsRef{r} }

func (r KubeApplyParamsRef) Cluster() sdk.Ref[string] { return sdk.Child[string](r.Ref, "cluster") }

func (r KubeApplyParamsRef) Resource() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "resource")
}

// KubeApplyReturns is what KubeApply returns.
type KubeApplyReturns struct {
	sdk.ValOf[KubeApplyReturns] `json:"-"`
}

// KubeApplyReturnsRef reads a KubeApplyReturns through its fields.
type KubeApplyReturnsRef struct{ sdk.Ref[KubeApplyReturns] }

// KubeApplyReturnsAt reads r through its fields.
func KubeApplyReturnsAt(r sdk.Ref[KubeApplyReturns]) KubeApplyReturnsRef {
	return KubeApplyReturnsRef{r}
}

// KubeApply is the action kube.#Apply of vela/kube.
var KubeApply = sdk.NewAction[KubeApplyParams, KubeApplyReturns, KubeApplyReturnsRef]("vela/kube", "kube.#Apply", KubeApplyReturnsAt)

// KubeGetParams is what KubeGet takes.
type KubeGetParams struct {
	sdk.ValOf[KubeGetParams] `json:"-"`
	// The hub only: leave it out
	Cluster sdk.Val[string] `json:"cluster,omitzero"`
	// The resource to get
	Resource sdk.Val[any] `json:"resource,omitzero"`
}

// KubeGetParamsRef reads a KubeGetParams through its fields.
type KubeGetParamsRef struct{ sdk.Ref[KubeGetParams] }

// KubeGetParamsAt reads r through its fields.
func KubeGetParamsAt(r sdk.Ref[KubeGetParams]) KubeGetParamsRef { return KubeGetParamsRef{r} }

func (r KubeGetParamsRef) Cluster() sdk.Ref[string] { return sdk.Child[string](r.Ref, "cluster") }

func (r KubeGetParamsRef) Resource() sdk.Ref[any] { return sdk.Child[any](r.Ref, "resource") }

// KubeGetReturns is what KubeGet returns.
type KubeGetReturns struct {
	sdk.ValOf[KubeGetReturns] `json:"-"`
}

// KubeGetReturnsRef reads a KubeGetReturns through its fields.
type KubeGetReturnsRef struct{ sdk.Ref[KubeGetReturns] }

// KubeGetReturnsAt reads r through its fields.
func KubeGetReturnsAt(r sdk.Ref[KubeGetReturns]) KubeGetReturnsRef { return KubeGetReturnsRef{r} }

// KubeGet is the action kube.#Get of vela/kube.
var KubeGet = sdk.NewAction[KubeGetParams, KubeGetReturns, KubeGetReturnsRef]("vela/kube", "kube.#Get", KubeGetReturnsAt)

// KubeListParamsResource is generated.
type KubeListParamsResource struct {
	sdk.ValOf[KubeListParamsResource] `json:"-"`
	ApiVersion                        sdk.Val[string] `json:"apiVersion,omitzero"`
	Kind                              sdk.Val[string] `json:"kind,omitzero"`
}

// KubeListParamsResourceRef reads a KubeListParamsResource through its fields.
type KubeListParamsResourceRef struct {
	sdk.Ref[KubeListParamsResource]
}

// KubeListParamsResourceAt reads r through its fields.
func KubeListParamsResourceAt(r sdk.Ref[KubeListParamsResource]) KubeListParamsResourceRef {
	return KubeListParamsResourceRef{r}
}

func (r KubeListParamsResourceRef) ApiVersion() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "apiVersion")
}

func (r KubeListParamsResourceRef) Kind() sdk.Ref[string] { return sdk.Child[string](r.Ref, "kind") }

// KubeListParamsFilter is generated.
type KubeListParamsFilter struct {
	sdk.ValOf[KubeListParamsFilter] `json:"-"`
	// The Application's namespace, or left out
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
	// The labels to match
	MatchingLabels sdk.Val[map[string]any] `json:"matchingLabels,omitzero"`
}

// KubeListParamsFilterRef reads a KubeListParamsFilter through its fields.
type KubeListParamsFilterRef struct{ sdk.Ref[KubeListParamsFilter] }

// KubeListParamsFilterAt reads r through its fields.
func KubeListParamsFilterAt(r sdk.Ref[KubeListParamsFilter]) KubeListParamsFilterRef {
	return KubeListParamsFilterRef{r}
}

func (r KubeListParamsFilterRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r KubeListParamsFilterRef) MatchingLabels() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "matchingLabels")
}

// KubeListParams is what KubeList takes.
type KubeListParams struct {
	sdk.ValOf[KubeListParams] `json:"-"`
	// The hub only: leave it out
	Cluster sdk.Val[string] `json:"cluster,omitzero"`
	// The kind to list
	Resource sdk.Val[KubeListParamsResource] `json:"resource,omitzero"`
	Filter   sdk.Val[KubeListParamsFilter]   `json:"filter,omitzero"`
}

// KubeListParamsRef reads a KubeListParams through its fields.
type KubeListParamsRef struct{ sdk.Ref[KubeListParams] }

// KubeListParamsAt reads r through its fields.
func KubeListParamsAt(r sdk.Ref[KubeListParams]) KubeListParamsRef { return KubeListParamsRef{r} }

func (r KubeListParamsRef) Cluster() sdk.Ref[string] { return sdk.Child[string](r.Ref, "cluster") }

func (r KubeListParamsRef) Resource() KubeListParamsResourceRef {
	return KubeListParamsResourceAt(sdk.Child[KubeListParamsResource](r.Ref, "resource"))
}

func (r KubeListParamsRef) Filter() KubeListParamsFilterRef {
	return KubeListParamsFilterAt(sdk.Child[KubeListParamsFilter](r.Ref, "filter"))
}

// KubeListReturns is what KubeList returns.
type KubeListReturns struct {
	sdk.ValOf[KubeListReturns] `json:"-"`
}

// KubeListReturnsRef reads a KubeListReturns through its fields.
type KubeListReturnsRef struct{ sdk.Ref[KubeListReturns] }

// KubeListReturnsAt reads r through its fields.
func KubeListReturnsAt(r sdk.Ref[KubeListReturns]) KubeListReturnsRef { return KubeListReturnsRef{r} }

// KubeList is the action kube.#List of vela/kube.
var KubeList = sdk.NewAction[KubeListParams, KubeListReturns, KubeListReturnsRef]("vela/kube", "kube.#List", KubeListReturnsAt)

// KubePatchParams is what KubePatch takes.
type KubePatchParams struct {
	sdk.ValOf[KubePatchParams] `json:"-"`
	// The hub only: leave it out
	Cluster sdk.Val[string] `json:"cluster,omitzero"`
	// The resource to patch
	Resource sdk.Val[any] `json:"resource,omitzero"`
	// The Kubernetes patch
	Patch sdk.Val[any] `json:"patch,omitzero"`
}

// KubePatchParamsRef reads a KubePatchParams through its fields.
type KubePatchParamsRef struct{ sdk.Ref[KubePatchParams] }

// KubePatchParamsAt reads r through its fields.
func KubePatchParamsAt(r sdk.Ref[KubePatchParams]) KubePatchParamsRef { return KubePatchParamsRef{r} }

func (r KubePatchParamsRef) Cluster() sdk.Ref[string] { return sdk.Child[string](r.Ref, "cluster") }

func (r KubePatchParamsRef) Resource() sdk.Ref[any] { return sdk.Child[any](r.Ref, "resource") }

func (r KubePatchParamsRef) Patch() sdk.Ref[any] { return sdk.Child[any](r.Ref, "patch") }

// KubePatchReturns is what KubePatch returns.
type KubePatchReturns struct {
	sdk.ValOf[KubePatchReturns] `json:"-"`
}

// KubePatchReturnsRef reads a KubePatchReturns through its fields.
type KubePatchReturnsRef struct{ sdk.Ref[KubePatchReturns] }

// KubePatchReturnsAt reads r through its fields.
func KubePatchReturnsAt(r sdk.Ref[KubePatchReturns]) KubePatchReturnsRef {
	return KubePatchReturnsRef{r}
}

// KubePatch is the action kube.#Patch of vela/kube.
var KubePatch = sdk.NewAction[KubePatchParams, KubePatchReturns, KubePatchReturnsRef]("vela/kube", "kube.#Patch", KubePatchReturnsAt)

// NotifySlackParams is what NotifySlack takes.
type NotifySlackParams struct {
	sdk.ValOf[NotifySlackParams] `json:"-"`
	// A Config whose url property is a Slack incoming webhook
	Config sdk.Val[string] `json:"config,omitzero"`
	// The message, in Slack's mrkdwn
	Text sdk.Val[string] `json:"text,omitzero"`
	// Slack Block Kit blocks, shown in place of text where Slack can
	Blocks sdk.Val[[]map[string]any] `json:"blocks,omitzero"`
}

// NotifySlackParamsRef reads a NotifySlackParams through its fields.
type NotifySlackParamsRef struct{ sdk.Ref[NotifySlackParams] }

// NotifySlackParamsAt reads r through its fields.
func NotifySlackParamsAt(r sdk.Ref[NotifySlackParams]) NotifySlackParamsRef {
	return NotifySlackParamsRef{r}
}

func (r NotifySlackParamsRef) Config() sdk.Ref[string] { return sdk.Child[string](r.Ref, "config") }

func (r NotifySlackParamsRef) Text() sdk.Ref[string] { return sdk.Child[string](r.Ref, "text") }

func (r NotifySlackParamsRef) Blocks() sdk.Ref[[]map[string]any] {
	return sdk.Child[[]map[string]any](r.Ref, "blocks")
}

// NotifySlackReturns is what NotifySlack returns.
type NotifySlackReturns struct {
	sdk.ValOf[NotifySlackReturns] `json:"-"`
}

// NotifySlackReturnsRef reads a NotifySlackReturns through its fields.
type NotifySlackReturnsRef struct{ sdk.Ref[NotifySlackReturns] }

// NotifySlackReturnsAt reads r through its fields.
func NotifySlackReturnsAt(r sdk.Ref[NotifySlackReturns]) NotifySlackReturnsRef {
	return NotifySlackReturnsRef{r}
}

// NotifySlack is the action notify.#Slack of vela/notify.
var NotifySlack = sdk.NewAction[NotifySlackParams, NotifySlackReturns, NotifySlackReturnsRef]("vela/notify", "notify.#Slack", NotifySlackReturnsAt)

// NotifyWebhookParams is what NotifyWebhook takes.
type NotifyWebhookParams struct {
	sdk.ValOf[NotifyWebhookParams] `json:"-"`
	// A Config whose url property is the endpoint, with optional headers
	Config sdk.Val[string] `json:"config,omitzero"`
	// The JSON object to POST
	Body sdk.Val[map[string]any] `json:"body,omitzero"`
}

// NotifyWebhookParamsRef reads a NotifyWebhookParams through its fields.
type NotifyWebhookParamsRef struct{ sdk.Ref[NotifyWebhookParams] }

// NotifyWebhookParamsAt reads r through its fields.
func NotifyWebhookParamsAt(r sdk.Ref[NotifyWebhookParams]) NotifyWebhookParamsRef {
	return NotifyWebhookParamsRef{r}
}

func (r NotifyWebhookParamsRef) Config() sdk.Ref[string] { return sdk.Child[string](r.Ref, "config") }

func (r NotifyWebhookParamsRef) Body() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "body")
}

// NotifyWebhookReturns is what NotifyWebhook returns.
type NotifyWebhookReturns struct {
	sdk.ValOf[NotifyWebhookReturns] `json:"-"`
}

// NotifyWebhookReturnsRef reads a NotifyWebhookReturns through its fields.
type NotifyWebhookReturnsRef struct{ sdk.Ref[NotifyWebhookReturns] }

// NotifyWebhookReturnsAt reads r through its fields.
func NotifyWebhookReturnsAt(r sdk.Ref[NotifyWebhookReturns]) NotifyWebhookReturnsRef {
	return NotifyWebhookReturnsRef{r}
}

// NotifyWebhook is the action notify.#Webhook of vela/notify.
var NotifyWebhook = sdk.NewAction[NotifyWebhookParams, NotifyWebhookReturns, NotifyWebhookReturnsRef]("vela/notify", "notify.#Webhook", NotifyWebhookReturnsAt)

// UtilTruncateParams is what UtilTruncate takes.
type UtilTruncateParams struct {
	sdk.ValOf[UtilTruncateParams] `json:"-"`
	// The raw desired value
	Value sdk.Val[string] `json:"value,omitzero"`
	// The hard length cap (counted in runes), applied to the whole result
	MaxLength sdk.Val[int] `json:"maxLength,omitzero"`
	// Delimiter joining the prefix, truncated base, and hash suffix
	Delimiter sdk.Val[string] `json:"delimiter,omitzero"`
	// Number of hex chars in the uniqueness suffix, at most 64 (the width of a sha256 digest)
	HashLength sdk.Val[int] `json:"hashLength,omitzero"`
	// Prefix always preserved verbatim and counted against maxLength
	Prefix sdk.Val[string] `json:"prefix,omitzero"`
	// Trim the base back to the last delimiter so it never ends in a partial segment
	PreserveSegments sdk.Val[bool] `json:"preserveSegments,omitzero"`
}

// UtilTruncateParamsRef reads a UtilTruncateParams through its fields.
type UtilTruncateParamsRef struct{ sdk.Ref[UtilTruncateParams] }

// UtilTruncateParamsAt reads r through its fields.
func UtilTruncateParamsAt(r sdk.Ref[UtilTruncateParams]) UtilTruncateParamsRef {
	return UtilTruncateParamsRef{r}
}

func (r UtilTruncateParamsRef) Value() sdk.Ref[string] { return sdk.Child[string](r.Ref, "value") }

func (r UtilTruncateParamsRef) MaxLength() sdk.Ref[int] { return sdk.Child[int](r.Ref, "maxLength") }

func (r UtilTruncateParamsRef) Delimiter() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "delimiter")
}

func (r UtilTruncateParamsRef) HashLength() sdk.Ref[int] { return sdk.Child[int](r.Ref, "hashLength") }

func (r UtilTruncateParamsRef) Prefix() sdk.Ref[string] { return sdk.Child[string](r.Ref, "prefix") }

func (r UtilTruncateParamsRef) PreserveSegments() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "preserveSegments")
}

// UtilTruncateReturns is what UtilTruncate returns.
type UtilTruncateReturns struct {
	sdk.ValOf[UtilTruncateReturns] `json:"-"`
	// The value, guaranteed <= maxLength runes
	Value sdk.Val[string] `json:"value,omitzero"`
}

// UtilTruncateReturnsRef reads a UtilTruncateReturns through its fields.
type UtilTruncateReturnsRef struct{ sdk.Ref[UtilTruncateReturns] }

// UtilTruncateReturnsAt reads r through its fields.
func UtilTruncateReturnsAt(r sdk.Ref[UtilTruncateReturns]) UtilTruncateReturnsRef {
	return UtilTruncateReturnsRef{r}
}

func (r UtilTruncateReturnsRef) Value() sdk.Ref[string] { return sdk.Child[string](r.Ref, "value") }

// UtilTruncate is the action util.#Truncate of vela/util.
var UtilTruncate = sdk.NewAction[UtilTruncateParams, UtilTruncateReturns, UtilTruncateReturnsRef]("vela/util", "util.#Truncate", UtilTruncateReturnsAt)

// HttpGet is the definition http.#Get of vela/http.
var HttpGet = sdk.NewPackageSchema("vela/http", "http.#Get")

// HttpPost is the definition http.#Post of vela/http.
var HttpPost = sdk.NewPackageSchema("vela/http", "http.#Post")

// HttpPut is the definition http.#Put of vela/http.
var HttpPut = sdk.NewPackageSchema("vela/http", "http.#Put")

// HttpPatch is the definition http.#Patch of vela/http.
var HttpPatch = sdk.NewPackageSchema("vela/http", "http.#Patch")

// HttpDelete is the definition http.#Delete of vela/http.
var HttpDelete = sdk.NewPackageSchema("vela/http", "http.#Delete")

// HttpConnect is the definition http.#Connect of vela/http.
var HttpConnect = sdk.NewPackageSchema("vela/http", "http.#Connect")

// HttpOPTIONS is the definition http.#OPTIONS of vela/http.
var HttpOPTIONS = sdk.NewPackageSchema("vela/http", "http.#OPTIONS")

// HttpTRACE is the definition http.#TRACE of vela/http.
var HttpTRACE = sdk.NewPackageSchema("vela/http", "http.#TRACE")

// HttpHead is the definition http.#Head of vela/http.
var HttpHead = sdk.NewPackageSchema("vela/http", "http.#Head")

// Kubereference is the definition kube.#reference of vela/kube.
var Kubereference = sdk.NewPackageSchema("vela/kube", "kube.#reference")
