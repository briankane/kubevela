// Code generated from the provider packages; DO NOT EDIT.

package composition

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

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

// CompositionDiffParams is what CompositionDiff takes.
type CompositionDiffParams struct {
	sdk.ValOf[CompositionDiffParams] `json:"-"`
	Desired                          sdk.Val[map[string]any] `json:"desired,omitzero"`
	Live                             sdk.Val[any]            `json:"live,omitzero"`
	// sets are dotted paths of lists whose order means nothing.
	Sets sdk.Val[[]string] `json:"sets,omitzero"`
}

// CompositionDiffParamsRef reads a CompositionDiffParams through its fields.
type CompositionDiffParamsRef struct{ sdk.Ref[CompositionDiffParams] }

// CompositionDiffParamsAt reads r through its fields.
func CompositionDiffParamsAt(r sdk.Ref[CompositionDiffParams]) CompositionDiffParamsRef {
	return CompositionDiffParamsRef{r}
}

func (r CompositionDiffParamsRef) Desired() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "desired")
}

func (r CompositionDiffParamsRef) Live() sdk.Ref[any] { return sdk.Child[any](r.Ref, "live") }

func (r CompositionDiffParamsRef) Sets() sdk.Ref[[]string] { return sdk.Child[[]string](r.Ref, "sets") }

// CompositionDiffReturns is what CompositionDiff returns.
type CompositionDiffReturns struct {
	sdk.ValOf[CompositionDiffReturns] `json:"-"`
	Fields                            sdk.Val[[]string] `json:"fields,omitzero"`
}

// CompositionDiffReturnsRef reads a CompositionDiffReturns through its fields.
type CompositionDiffReturnsRef struct {
	sdk.Ref[CompositionDiffReturns]
}

// CompositionDiffReturnsAt reads r through its fields.
func CompositionDiffReturnsAt(r sdk.Ref[CompositionDiffReturns]) CompositionDiffReturnsRef {
	return CompositionDiffReturnsRef{r}
}

func (r CompositionDiffReturnsRef) Fields() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "fields")
}

// CompositionDiff is the action composition.#Diff of vela/composition.
var CompositionDiff = sdk.NewAction[CompositionDiffParams, CompositionDiffReturns, CompositionDiffReturnsRef]("vela/composition", "composition.#Diff", CompositionDiffReturnsAt)

// CompositionRecordParamsReplaces is generated.
type CompositionRecordParamsReplaces struct {
	sdk.ValOf[CompositionRecordParamsReplaces] `json:"-"`
	Kind                                       sdk.Val[string]         `json:"kind,omitzero"`
	Id                                         sdk.Val[map[string]any] `json:"id,omitzero"`
}

// CompositionRecordParamsReplacesRef reads a CompositionRecordParamsReplaces through its fields.
type CompositionRecordParamsReplacesRef struct {
	sdk.Ref[CompositionRecordParamsReplaces]
}

// CompositionRecordParamsReplacesAt reads r through its fields.
func CompositionRecordParamsReplacesAt(r sdk.Ref[CompositionRecordParamsReplaces]) CompositionRecordParamsReplacesRef {
	return CompositionRecordParamsReplacesRef{r}
}

func (r CompositionRecordParamsReplacesRef) Kind() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "kind")
}

func (r CompositionRecordParamsReplacesRef) Id() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "id")
}

// CompositionRecordParams is what CompositionRecord takes.
type CompositionRecordParams struct {
	sdk.ValOf[CompositionRecordParams] `json:"-"`
	Kind                               sdk.Val[string]         `json:"kind,omitzero"`
	Id                                 sdk.Val[map[string]any] `json:"id,omitzero"`
	Fields                             sdk.Val[map[string]any] `json:"fields,omitzero"`
	// at is where the object is read from, and desired what this placement asked it to be: placements recording one object with different desired values conflict.
	At      sdk.Val[string]         `json:"at,omitzero"`
	Desired sdk.Val[map[string]any] `json:"desired,omitzero"`
	// secret is written before the record is kept, and its values may then appear in no record, output or dispatched object.
	Secret sdk.Val[any] `json:"secret,omitzero"`
	// replaces is a record dropped as this one is kept, such as the operation that made the object.
	Replaces sdk.Val[CompositionRecordParamsReplaces] `json:"replaces,omitzero"`
}

// CompositionRecordParamsRef reads a CompositionRecordParams through its fields.
type CompositionRecordParamsRef struct {
	sdk.Ref[CompositionRecordParams]
}

// CompositionRecordParamsAt reads r through its fields.
func CompositionRecordParamsAt(r sdk.Ref[CompositionRecordParams]) CompositionRecordParamsRef {
	return CompositionRecordParamsRef{r}
}

func (r CompositionRecordParamsRef) Kind() sdk.Ref[string] { return sdk.Child[string](r.Ref, "kind") }

func (r CompositionRecordParamsRef) Id() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "id")
}

func (r CompositionRecordParamsRef) Fields() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "fields")
}

func (r CompositionRecordParamsRef) At() sdk.Ref[string] { return sdk.Child[string](r.Ref, "at") }

func (r CompositionRecordParamsRef) Desired() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "desired")
}

func (r CompositionRecordParamsRef) Secret() sdk.Ref[any] { return sdk.Child[any](r.Ref, "secret") }

func (r CompositionRecordParamsRef) Replaces() CompositionRecordParamsReplacesRef {
	return CompositionRecordParamsReplacesAt(sdk.Child[CompositionRecordParamsReplaces](r.Ref, "replaces"))
}

// CompositionRecordReturns is what CompositionRecord returns.
type CompositionRecordReturns struct {
	sdk.ValOf[CompositionRecordReturns] `json:"-"`
}

// CompositionRecordReturnsRef reads a CompositionRecordReturns through its fields.
type CompositionRecordReturnsRef struct {
	sdk.Ref[CompositionRecordReturns]
}

// CompositionRecordReturnsAt reads r through its fields.
func CompositionRecordReturnsAt(r sdk.Ref[CompositionRecordReturns]) CompositionRecordReturnsRef {
	return CompositionRecordReturnsRef{r}
}

// CompositionRecord is the action composition.#Record of vela/composition.
var CompositionRecord = sdk.NewAction[CompositionRecordParams, CompositionRecordReturns, CompositionRecordReturnsRef]("vela/composition", "composition.#Record", CompositionRecordReturnsAt)

// CompositionForgetParams is what CompositionForget takes.
type CompositionForgetParams struct {
	sdk.ValOf[CompositionForgetParams] `json:"-"`
	Kind                               sdk.Val[string]         `json:"kind,omitzero"`
	Id                                 sdk.Val[map[string]any] `json:"id,omitzero"`
}

// CompositionForgetParamsRef reads a CompositionForgetParams through its fields.
type CompositionForgetParamsRef struct {
	sdk.Ref[CompositionForgetParams]
}

// CompositionForgetParamsAt reads r through its fields.
func CompositionForgetParamsAt(r sdk.Ref[CompositionForgetParams]) CompositionForgetParamsRef {
	return CompositionForgetParamsRef{r}
}

func (r CompositionForgetParamsRef) Kind() sdk.Ref[string] { return sdk.Child[string](r.Ref, "kind") }

func (r CompositionForgetParamsRef) Id() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "id")
}

// CompositionForgetReturns is what CompositionForget returns.
type CompositionForgetReturns struct {
	sdk.ValOf[CompositionForgetReturns] `json:"-"`
}

// CompositionForgetReturnsRef reads a CompositionForgetReturns through its fields.
type CompositionForgetReturnsRef struct {
	sdk.Ref[CompositionForgetReturns]
}

// CompositionForgetReturnsAt reads r through its fields.
func CompositionForgetReturnsAt(r sdk.Ref[CompositionForgetReturns]) CompositionForgetReturnsRef {
	return CompositionForgetReturnsRef{r}
}

// CompositionForget is the action composition.#Forget of vela/composition.
var CompositionForget = sdk.NewAction[CompositionForgetParams, CompositionForgetReturns, CompositionForgetReturnsRef]("vela/composition", "composition.#Forget", CompositionForgetReturnsAt)

// CompositionWriteSecretParams is what CompositionWriteSecret takes.
type CompositionWriteSecretParams struct {
	sdk.ValOf[CompositionWriteSecretParams] `json:"-"`
}

// CompositionWriteSecretParamsRef reads a CompositionWriteSecretParams through its fields.
type CompositionWriteSecretParamsRef struct {
	sdk.Ref[CompositionWriteSecretParams]
}

// CompositionWriteSecretParamsAt reads r through its fields.
func CompositionWriteSecretParamsAt(r sdk.Ref[CompositionWriteSecretParams]) CompositionWriteSecretParamsRef {
	return CompositionWriteSecretParamsRef{r}
}

// CompositionWriteSecretReturns is what CompositionWriteSecret returns.
type CompositionWriteSecretReturns struct {
	sdk.ValOf[CompositionWriteSecretReturns] `json:"-"`
}

// CompositionWriteSecretReturnsRef reads a CompositionWriteSecretReturns through its fields.
type CompositionWriteSecretReturnsRef struct {
	sdk.Ref[CompositionWriteSecretReturns]
}

// CompositionWriteSecretReturnsAt reads r through its fields.
func CompositionWriteSecretReturnsAt(r sdk.Ref[CompositionWriteSecretReturns]) CompositionWriteSecretReturnsRef {
	return CompositionWriteSecretReturnsRef{r}
}

// CompositionWriteSecret is the action composition.#WriteSecret of vela/composition.
var CompositionWriteSecret = sdk.NewAction[CompositionWriteSecretParams, CompositionWriteSecretReturns, CompositionWriteSecretReturnsRef]("vela/composition", "composition.#WriteSecret", CompositionWriteSecretReturnsAt)

// CompositionClaimParams is what CompositionClaim takes.
type CompositionClaimParams struct {
	sdk.ValOf[CompositionClaimParams] `json:"-"`
	Kind                              sdk.Val[string]         `json:"kind,omitzero"`
	At                                sdk.Val[string]         `json:"at,omitzero"`
	Desired                           sdk.Val[map[string]any] `json:"desired,omitzero"`
}

// CompositionClaimParamsRef reads a CompositionClaimParams through its fields.
type CompositionClaimParamsRef struct {
	sdk.Ref[CompositionClaimParams]
}

// CompositionClaimParamsAt reads r through its fields.
func CompositionClaimParamsAt(r sdk.Ref[CompositionClaimParams]) CompositionClaimParamsRef {
	return CompositionClaimParamsRef{r}
}

func (r CompositionClaimParamsRef) Kind() sdk.Ref[string] { return sdk.Child[string](r.Ref, "kind") }

func (r CompositionClaimParamsRef) At() sdk.Ref[string] { return sdk.Child[string](r.Ref, "at") }

func (r CompositionClaimParamsRef) Desired() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "desired")
}

// CompositionClaimReturns is what CompositionClaim returns.
type CompositionClaimReturns struct {
	sdk.ValOf[CompositionClaimReturns] `json:"-"`
	Ok                                 sdk.Val[bool] `json:"ok,omitzero"`
}

// CompositionClaimReturnsRef reads a CompositionClaimReturns through its fields.
type CompositionClaimReturnsRef struct {
	sdk.Ref[CompositionClaimReturns]
}

// CompositionClaimReturnsAt reads r through its fields.
func CompositionClaimReturnsAt(r sdk.Ref[CompositionClaimReturns]) CompositionClaimReturnsRef {
	return CompositionClaimReturnsRef{r}
}

func (r CompositionClaimReturnsRef) Ok() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "ok") }

// CompositionClaim is the action composition.#Claim of vela/composition.
var CompositionClaim = sdk.NewAction[CompositionClaimParams, CompositionClaimReturns, CompositionClaimReturnsRef]("vela/composition", "composition.#Claim", CompositionClaimReturnsAt)

// CompositionComponentParamsOutputs is generated.
type CompositionComponentParamsOutputs struct {
	sdk.ValOf[CompositionComponentParamsOutputs] `json:"-"`
	Name                                         sdk.Val[string] `json:"name,omitzero"`
	ValueFrom                                    sdk.Val[string] `json:"valueFrom,omitzero"`
}

// CompositionComponentParamsOutputsRef reads a CompositionComponentParamsOutputs through its fields.
type CompositionComponentParamsOutputsRef struct {
	sdk.Ref[CompositionComponentParamsOutputs]
}

// CompositionComponentParamsOutputsAt reads r through its fields.
func CompositionComponentParamsOutputsAt(r sdk.Ref[CompositionComponentParamsOutputs]) CompositionComponentParamsOutputsRef {
	return CompositionComponentParamsOutputsRef{r}
}

func (r CompositionComponentParamsOutputsRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r CompositionComponentParamsOutputsRef) ValueFrom() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "valueFrom")
}

// CompositionComponentParams is what CompositionComponent takes.
type CompositionComponentParams struct {
	sdk.ValOf[CompositionComponentParams] `json:"-"`
	Name                                  sdk.Val[string]         `json:"name,omitzero"`
	Type                                  sdk.Val[string]         `json:"type,omitzero"`
	Properties                            sdk.Val[map[string]any] `json:"properties,omitzero"`
	// outputs names what a plain component passes on, each read from its live objects as an Application component's outputs are.
	Outputs sdk.Val[[]CompositionComponentParamsOutputs] `json:"outputs,omitzero"`
}

// CompositionComponentParamsRef reads a CompositionComponentParams through its fields.
type CompositionComponentParamsRef struct {
	sdk.Ref[CompositionComponentParams]
}

// CompositionComponentParamsAt reads r through its fields.
func CompositionComponentParamsAt(r sdk.Ref[CompositionComponentParams]) CompositionComponentParamsRef {
	return CompositionComponentParamsRef{r}
}

func (r CompositionComponentParamsRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r CompositionComponentParamsRef) Type() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "type")
}

func (r CompositionComponentParamsRef) Properties() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "properties")
}

func (r CompositionComponentParamsRef) Outputs() sdk.Ref[[]CompositionComponentParamsOutputs] {
	return sdk.Child[[]CompositionComponentParamsOutputs](r.Ref, "outputs")
}

// CompositionComponentReturns is what CompositionComponent returns.
type CompositionComponentReturns struct {
	sdk.ValOf[CompositionComponentReturns] `json:"-"`
	Settled                                sdk.Val[bool]           `json:"settled,omitzero"`
	Healthy                                sdk.Val[bool]           `json:"healthy,omitzero"`
	Failed                                 sdk.Val[bool]           `json:"failed,omitzero"`
	Outputs                                sdk.Val[map[string]any] `json:"outputs,omitzero"`
	Errs                                   sdk.Val[[]string]       `json:"errs,omitzero"`
}

// CompositionComponentReturnsRef reads a CompositionComponentReturns through its fields.
type CompositionComponentReturnsRef struct {
	sdk.Ref[CompositionComponentReturns]
}

// CompositionComponentReturnsAt reads r through its fields.
func CompositionComponentReturnsAt(r sdk.Ref[CompositionComponentReturns]) CompositionComponentReturnsRef {
	return CompositionComponentReturnsRef{r}
}

func (r CompositionComponentReturnsRef) Settled() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "settled")
}

func (r CompositionComponentReturnsRef) Healthy() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "healthy")
}

func (r CompositionComponentReturnsRef) Failed() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "failed")
}

func (r CompositionComponentReturnsRef) Outputs() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "outputs")
}

func (r CompositionComponentReturnsRef) Errs() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "errs")
}

// CompositionComponent is the action composition.#Component of vela/composition.
var CompositionComponent = sdk.NewAction[CompositionComponentParams, CompositionComponentReturns, CompositionComponentReturnsRef]("vela/composition", "composition.#Component", CompositionComponentReturnsAt)

// CompositionWaitParams is what CompositionWait takes.
type CompositionWaitParams struct {
	sdk.ValOf[CompositionWaitParams] `json:"-"`
	Continue                         sdk.Val[bool]   `json:"continue,omitzero"`
	Message                          sdk.Val[string] `json:"message,omitzero"`
}

// CompositionWaitParamsRef reads a CompositionWaitParams through its fields.
type CompositionWaitParamsRef struct{ sdk.Ref[CompositionWaitParams] }

// CompositionWaitParamsAt reads r through its fields.
func CompositionWaitParamsAt(r sdk.Ref[CompositionWaitParams]) CompositionWaitParamsRef {
	return CompositionWaitParamsRef{r}
}

func (r CompositionWaitParamsRef) Continue() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "continue") }

func (r CompositionWaitParamsRef) Message() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "message")
}

// CompositionWaitReturns is what CompositionWait returns.
type CompositionWaitReturns struct {
	sdk.ValOf[CompositionWaitReturns] `json:"-"`
}

// CompositionWaitReturnsRef reads a CompositionWaitReturns through its fields.
type CompositionWaitReturnsRef struct {
	sdk.Ref[CompositionWaitReturns]
}

// CompositionWaitReturnsAt reads r through its fields.
func CompositionWaitReturnsAt(r sdk.Ref[CompositionWaitReturns]) CompositionWaitReturnsRef {
	return CompositionWaitReturnsRef{r}
}

// CompositionWait is the action composition.#Wait of vela/composition.
var CompositionWait = sdk.NewAction[CompositionWaitParams, CompositionWaitReturns, CompositionWaitReturnsRef]("vela/composition", "composition.#Wait", CompositionWaitReturnsAt)

// ConfigReadConfigParams is what ConfigReadConfig takes.
type ConfigReadConfigParams struct {
	sdk.ValOf[ConfigReadConfigParams] `json:"-"`
	Name                              sdk.Val[string] `json:"name,omitzero"`
	Namespace                         sdk.Val[string] `json:"namespace,omitzero"`
}

// ConfigReadConfigParamsRef reads a ConfigReadConfigParams through its fields.
type ConfigReadConfigParamsRef struct {
	sdk.Ref[ConfigReadConfigParams]
}

// ConfigReadConfigParamsAt reads r through its fields.
func ConfigReadConfigParamsAt(r sdk.Ref[ConfigReadConfigParams]) ConfigReadConfigParamsRef {
	return ConfigReadConfigParamsRef{r}
}

func (r ConfigReadConfigParamsRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

func (r ConfigReadConfigParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// ConfigReadConfigReturns is what ConfigReadConfig returns.
type ConfigReadConfigReturns struct {
	sdk.ValOf[ConfigReadConfigReturns] `json:"-"`
	Config                             sdk.Val[map[string]any] `json:"config,omitzero"`
}

// ConfigReadConfigReturnsRef reads a ConfigReadConfigReturns through its fields.
type ConfigReadConfigReturnsRef struct {
	sdk.Ref[ConfigReadConfigReturns]
}

// ConfigReadConfigReturnsAt reads r through its fields.
func ConfigReadConfigReturnsAt(r sdk.Ref[ConfigReadConfigReturns]) ConfigReadConfigReturnsRef {
	return ConfigReadConfigReturnsRef{r}
}

func (r ConfigReadConfigReturnsRef) Config() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "config")
}

// ConfigReadConfig is the action config.#ReadConfig of vela/config.
var ConfigReadConfig = sdk.NewAction[ConfigReadConfigParams, ConfigReadConfigReturns, ConfigReadConfigReturnsRef]("vela/config", "config.#ReadConfig", ConfigReadConfigReturnsAt)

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

// KubeApplyParamsOptionsThreeWayMergePatch is generated.
type KubeApplyParamsOptionsThreeWayMergePatch struct {
	sdk.ValOf[KubeApplyParamsOptionsThreeWayMergePatch] `json:"-"`
	// The strategy to apply the resource
	Enabled sdk.Val[bool] `json:"enabled,omitzero"`
	// The annotation prefix to use for the three way merge patch
	AnnotationPrefix sdk.Val[string] `json:"annotationPrefix,omitzero"`
}

// KubeApplyParamsOptionsThreeWayMergePatchRef reads a KubeApplyParamsOptionsThreeWayMergePatch through its fields.
type KubeApplyParamsOptionsThreeWayMergePatchRef struct {
	sdk.Ref[KubeApplyParamsOptionsThreeWayMergePatch]
}

// KubeApplyParamsOptionsThreeWayMergePatchAt reads r through its fields.
func KubeApplyParamsOptionsThreeWayMergePatchAt(r sdk.Ref[KubeApplyParamsOptionsThreeWayMergePatch]) KubeApplyParamsOptionsThreeWayMergePatchRef {
	return KubeApplyParamsOptionsThreeWayMergePatchRef{r}
}

func (r KubeApplyParamsOptionsThreeWayMergePatchRef) Enabled() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "enabled")
}

func (r KubeApplyParamsOptionsThreeWayMergePatchRef) AnnotationPrefix() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "annotationPrefix")
}

// KubeApplyParamsOptions is generated.
type KubeApplyParamsOptions struct {
	sdk.ValOf[KubeApplyParamsOptions] `json:"-"`
	// The strategy to apply the resource
	ThreeWayMergePatch sdk.Val[KubeApplyParamsOptionsThreeWayMergePatch] `json:"threeWayMergePatch,omitzero"`
}

// KubeApplyParamsOptionsRef reads a KubeApplyParamsOptions through its fields.
type KubeApplyParamsOptionsRef struct {
	sdk.Ref[KubeApplyParamsOptions]
}

// KubeApplyParamsOptionsAt reads r through its fields.
func KubeApplyParamsOptionsAt(r sdk.Ref[KubeApplyParamsOptions]) KubeApplyParamsOptionsRef {
	return KubeApplyParamsOptionsRef{r}
}

func (r KubeApplyParamsOptionsRef) ThreeWayMergePatch() KubeApplyParamsOptionsThreeWayMergePatchRef {
	return KubeApplyParamsOptionsThreeWayMergePatchAt(sdk.Child[KubeApplyParamsOptionsThreeWayMergePatch](r.Ref, "threeWayMergePatch"))
}

// KubeApplyParams is what KubeApply takes.
type KubeApplyParams struct {
	sdk.ValOf[KubeApplyParams] `json:"-"`
	// The cluster to use
	Cluster sdk.Val[string] `json:"cluster,omitzero"`
	// The resource to apply
	Resource sdk.Val[map[string]any] `json:"resource,omitzero"`
	// The options to apply
	Options sdk.Val[KubeApplyParamsOptions] `json:"options,omitzero"`
}

// KubeApplyParamsRef reads a KubeApplyParams through its fields.
type KubeApplyParamsRef struct{ sdk.Ref[KubeApplyParams] }

// KubeApplyParamsAt reads r through its fields.
func KubeApplyParamsAt(r sdk.Ref[KubeApplyParams]) KubeApplyParamsRef { return KubeApplyParamsRef{r} }

func (r KubeApplyParamsRef) Cluster() sdk.Ref[string] { return sdk.Child[string](r.Ref, "cluster") }

func (r KubeApplyParamsRef) Resource() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "resource")
}

func (r KubeApplyParamsRef) Options() KubeApplyParamsOptionsRef {
	return KubeApplyParamsOptionsAt(sdk.Child[KubeApplyParamsOptions](r.Ref, "options"))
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

// KubeGetParamsResourceMetadata is generated.
type KubeGetParamsResourceMetadata struct {
	sdk.ValOf[KubeGetParamsResourceMetadata] `json:"-"`
	// The name of the resource
	Name sdk.Val[string] `json:"name,omitzero"`
	// The namespace of the resource
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// KubeGetParamsResourceMetadataRef reads a KubeGetParamsResourceMetadata through its fields.
type KubeGetParamsResourceMetadataRef struct {
	sdk.Ref[KubeGetParamsResourceMetadata]
}

// KubeGetParamsResourceMetadataAt reads r through its fields.
func KubeGetParamsResourceMetadataAt(r sdk.Ref[KubeGetParamsResourceMetadata]) KubeGetParamsResourceMetadataRef {
	return KubeGetParamsResourceMetadataRef{r}
}

func (r KubeGetParamsResourceMetadataRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r KubeGetParamsResourceMetadataRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// KubeGetParamsResource is generated.
type KubeGetParamsResource struct {
	sdk.ValOf[KubeGetParamsResource] `json:"-"`
	// The api version of the resource
	ApiVersion sdk.Val[string] `json:"apiVersion,omitzero"`
	// The kind of the resource
	Kind sdk.Val[string] `json:"kind,omitzero"`
	// The metadata of the resource
	Metadata sdk.Val[KubeGetParamsResourceMetadata] `json:"metadata,omitzero"`
}

// KubeGetParamsResourceRef reads a KubeGetParamsResource through its fields.
type KubeGetParamsResourceRef struct{ sdk.Ref[KubeGetParamsResource] }

// KubeGetParamsResourceAt reads r through its fields.
func KubeGetParamsResourceAt(r sdk.Ref[KubeGetParamsResource]) KubeGetParamsResourceRef {
	return KubeGetParamsResourceRef{r}
}

func (r KubeGetParamsResourceRef) ApiVersion() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "apiVersion")
}

func (r KubeGetParamsResourceRef) Kind() sdk.Ref[string] { return sdk.Child[string](r.Ref, "kind") }

func (r KubeGetParamsResourceRef) Metadata() KubeGetParamsResourceMetadataRef {
	return KubeGetParamsResourceMetadataAt(sdk.Child[KubeGetParamsResourceMetadata](r.Ref, "metadata"))
}

// KubeGetParams is what KubeGet takes.
type KubeGetParams struct {
	sdk.ValOf[KubeGetParams] `json:"-"`
	// The cluster to use
	Cluster sdk.Val[string] `json:"cluster,omitzero"`
	// The resource to get
	Resource sdk.Val[KubeGetParamsResource] `json:"resource,omitzero"`
}

// KubeGetParamsRef reads a KubeGetParams through its fields.
type KubeGetParamsRef struct{ sdk.Ref[KubeGetParams] }

// KubeGetParamsAt reads r through its fields.
func KubeGetParamsAt(r sdk.Ref[KubeGetParams]) KubeGetParamsRef { return KubeGetParamsRef{r} }

func (r KubeGetParamsRef) Cluster() sdk.Ref[string] { return sdk.Child[string](r.Ref, "cluster") }

func (r KubeGetParamsRef) Resource() KubeGetParamsResourceRef {
	return KubeGetParamsResourceAt(sdk.Child[KubeGetParamsResource](r.Ref, "resource"))
}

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
	// The api version of the resource
	ApiVersion sdk.Val[string] `json:"apiVersion,omitzero"`
	// The kind of the resource
	Kind sdk.Val[string] `json:"kind,omitzero"`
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
	// The namespace to list the resources
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
	// The label selector to filter the resources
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
	// The cluster to use
	Cluster sdk.Val[string] `json:"cluster,omitzero"`
	// The resource to list
	Resource sdk.Val[KubeListParamsResource] `json:"resource,omitzero"`
	// The filter to list the resources
	Filter sdk.Val[KubeListParamsFilter] `json:"filter,omitzero"`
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

// KubePatchParamsResourceMetadata is generated.
type KubePatchParamsResourceMetadata struct {
	sdk.ValOf[KubePatchParamsResourceMetadata] `json:"-"`
	// The name of the resource
	Name sdk.Val[string] `json:"name,omitzero"`
	// The namespace of the resource
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// KubePatchParamsResourceMetadataRef reads a KubePatchParamsResourceMetadata through its fields.
type KubePatchParamsResourceMetadataRef struct {
	sdk.Ref[KubePatchParamsResourceMetadata]
}

// KubePatchParamsResourceMetadataAt reads r through its fields.
func KubePatchParamsResourceMetadataAt(r sdk.Ref[KubePatchParamsResourceMetadata]) KubePatchParamsResourceMetadataRef {
	return KubePatchParamsResourceMetadataRef{r}
}

func (r KubePatchParamsResourceMetadataRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r KubePatchParamsResourceMetadataRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// KubePatchParamsResource is generated.
type KubePatchParamsResource struct {
	sdk.ValOf[KubePatchParamsResource] `json:"-"`
	// The api version of the resource
	ApiVersion sdk.Val[string] `json:"apiVersion,omitzero"`
	// The kind of the resource
	Kind sdk.Val[string] `json:"kind,omitzero"`
	// The metadata of the resource
	Metadata sdk.Val[KubePatchParamsResourceMetadata] `json:"metadata,omitzero"`
}

// KubePatchParamsResourceRef reads a KubePatchParamsResource through its fields.
type KubePatchParamsResourceRef struct {
	sdk.Ref[KubePatchParamsResource]
}

// KubePatchParamsResourceAt reads r through its fields.
func KubePatchParamsResourceAt(r sdk.Ref[KubePatchParamsResource]) KubePatchParamsResourceRef {
	return KubePatchParamsResourceRef{r}
}

func (r KubePatchParamsResourceRef) ApiVersion() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "apiVersion")
}

func (r KubePatchParamsResourceRef) Kind() sdk.Ref[string] { return sdk.Child[string](r.Ref, "kind") }

func (r KubePatchParamsResourceRef) Metadata() KubePatchParamsResourceMetadataRef {
	return KubePatchParamsResourceMetadataAt(sdk.Child[KubePatchParamsResourceMetadata](r.Ref, "metadata"))
}

// KubePatchParams is what KubePatch takes.
type KubePatchParams struct {
	sdk.ValOf[KubePatchParams] `json:"-"`
	// The cluster to use
	Cluster sdk.Val[string] `json:"cluster,omitzero"`
	// The resource to patch
	Resource sdk.Val[KubePatchParamsResource] `json:"resource,omitzero"`
	// The patch to be applied to the resource with kubernetes patch
	Patch sdk.Val[any] `json:"patch,omitzero"`
}

// KubePatchParamsRef reads a KubePatchParams through its fields.
type KubePatchParamsRef struct{ sdk.Ref[KubePatchParams] }

// KubePatchParamsAt reads r through its fields.
func KubePatchParamsAt(r sdk.Ref[KubePatchParams]) KubePatchParamsRef { return KubePatchParamsRef{r} }

func (r KubePatchParamsRef) Cluster() sdk.Ref[string] { return sdk.Child[string](r.Ref, "cluster") }

func (r KubePatchParamsRef) Resource() KubePatchParamsResourceRef {
	return KubePatchParamsResourceAt(sdk.Child[KubePatchParamsResource](r.Ref, "resource"))
}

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

// CompositionSecretData is the definition composition.#SecretData of vela/composition.
var CompositionSecretData = sdk.NewPackageSchema("vela/composition", "composition.#SecretData")

// CompositionResource is the definition composition.#Resource of vela/composition.
var CompositionResource = sdk.NewPackageSchema("vela/composition", "composition.#Resource")

// CompositionObserve is the definition composition.#Observe of vela/composition.
var CompositionObserve = sdk.NewPackageSchema("vela/composition", "composition.#Observe")

// CompositionRemove is the definition composition.#Remove of vela/composition.
var CompositionRemove = sdk.NewPackageSchema("vela/composition", "composition.#Remove")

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
