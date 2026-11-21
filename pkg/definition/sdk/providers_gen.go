// Code generated from the provider packages; DO NOT EDIT.

package sdk

// BuiltinDoVarParams is what BuiltinDoVar takes.
type BuiltinDoVarParams struct {
	// The method to call on the variable
	Method Val[string] `json:"method,omitzero"`
	// The path to the variable
	Path Val[string] `json:"path,omitzero"`
	// The value of the variable
	Value Val[any] `json:"value,omitzero"`
}

func (BuiltinDoVarParams) val(BuiltinDoVarParams) {}

// BuiltinDoVarParamsRef reads a BuiltinDoVarParams through its fields.
type BuiltinDoVarParamsRef struct{ Ref[BuiltinDoVarParams] }

// BuiltinDoVarParamsAt reads r through its fields.
func BuiltinDoVarParamsAt(r Ref[BuiltinDoVarParams]) BuiltinDoVarParamsRef {
	return BuiltinDoVarParamsRef{r}
}

func (r BuiltinDoVarParamsRef) Method() Ref[string] { return Child[string](r.Ref, "method") }

func (r BuiltinDoVarParamsRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r BuiltinDoVarParamsRef) Value() Ref[any] { return Child[any](r.Ref, "value") }

// BuiltinDoVarReturns is what BuiltinDoVar returns.
type BuiltinDoVarReturns struct {
	// The value of the variable
	Value Val[any] `json:"value,omitzero"`
}

func (BuiltinDoVarReturns) val(BuiltinDoVarReturns) {}

// BuiltinDoVarReturnsRef reads a BuiltinDoVarReturns through its fields.
type BuiltinDoVarReturnsRef struct{ Ref[BuiltinDoVarReturns] }

// BuiltinDoVarReturnsAt reads r through its fields.
func BuiltinDoVarReturnsAt(r Ref[BuiltinDoVarReturns]) BuiltinDoVarReturnsRef {
	return BuiltinDoVarReturnsRef{r}
}

func (r BuiltinDoVarReturnsRef) Value() Ref[any] { return Child[any](r.Ref, "value") }

// BuiltinDoVar is the action builtin.#DoVar of vela/builtin.
var BuiltinDoVar = Action[BuiltinDoVarParams, BuiltinDoVarReturns]{pkg: "vela/builtin", action: "builtin.#DoVar"}

// BuiltinConditionalWaitParams is what BuiltinConditionalWait takes.
type BuiltinConditionalWaitParams struct {
	// If continue is false, the step will wait for continue to be true.
	Continue Val[bool] `json:"continue,omitzero"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

func (BuiltinConditionalWaitParams) val(BuiltinConditionalWaitParams) {}

// BuiltinConditionalWaitParamsRef reads a BuiltinConditionalWaitParams through its fields.
type BuiltinConditionalWaitParamsRef struct {
	Ref[BuiltinConditionalWaitParams]
}

// BuiltinConditionalWaitParamsAt reads r through its fields.
func BuiltinConditionalWaitParamsAt(r Ref[BuiltinConditionalWaitParams]) BuiltinConditionalWaitParamsRef {
	return BuiltinConditionalWaitParamsRef{r}
}

func (r BuiltinConditionalWaitParamsRef) Continue() Ref[bool] { return Child[bool](r.Ref, "continue") }

func (r BuiltinConditionalWaitParamsRef) Message() Ref[string] {
	return Child[string](r.Ref, "message")
}

// BuiltinConditionalWaitReturns is what BuiltinConditionalWait returns.
type BuiltinConditionalWaitReturns struct {
}

func (BuiltinConditionalWaitReturns) val(BuiltinConditionalWaitReturns) {}

// BuiltinConditionalWaitReturnsRef reads a BuiltinConditionalWaitReturns through its fields.
type BuiltinConditionalWaitReturnsRef struct {
	Ref[BuiltinConditionalWaitReturns]
}

// BuiltinConditionalWaitReturnsAt reads r through its fields.
func BuiltinConditionalWaitReturnsAt(r Ref[BuiltinConditionalWaitReturns]) BuiltinConditionalWaitReturnsRef {
	return BuiltinConditionalWaitReturnsRef{r}
}

// BuiltinConditionalWait is the action builtin.#ConditionalWait of vela/builtin.
var BuiltinConditionalWait = Action[BuiltinConditionalWaitParams, BuiltinConditionalWaitReturns]{pkg: "vela/builtin", action: "builtin.#ConditionalWait"}

// BuiltinSuspendParams is what BuiltinSuspend takes.
type BuiltinSuspendParams struct {
	// Specify the wait duration time to resume automaticlly such as "30s", "1min" or "2m15s"
	Duration Val[string] `json:"duration,omitzero"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

func (BuiltinSuspendParams) val(BuiltinSuspendParams) {}

// BuiltinSuspendParamsRef reads a BuiltinSuspendParams through its fields.
type BuiltinSuspendParamsRef struct{ Ref[BuiltinSuspendParams] }

// BuiltinSuspendParamsAt reads r through its fields.
func BuiltinSuspendParamsAt(r Ref[BuiltinSuspendParams]) BuiltinSuspendParamsRef {
	return BuiltinSuspendParamsRef{r}
}

func (r BuiltinSuspendParamsRef) Duration() Ref[string] { return Child[string](r.Ref, "duration") }

func (r BuiltinSuspendParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinSuspendReturns is what BuiltinSuspend returns.
type BuiltinSuspendReturns struct {
}

func (BuiltinSuspendReturns) val(BuiltinSuspendReturns) {}

// BuiltinSuspendReturnsRef reads a BuiltinSuspendReturns through its fields.
type BuiltinSuspendReturnsRef struct{ Ref[BuiltinSuspendReturns] }

// BuiltinSuspendReturnsAt reads r through its fields.
func BuiltinSuspendReturnsAt(r Ref[BuiltinSuspendReturns]) BuiltinSuspendReturnsRef {
	return BuiltinSuspendReturnsRef{r}
}

// BuiltinSuspend is the action builtin.#Suspend of vela/builtin.
var BuiltinSuspend = Action[BuiltinSuspendParams, BuiltinSuspendReturns]{pkg: "vela/builtin", action: "builtin.#Suspend"}

// BuiltinBreakParams is what BuiltinBreak takes.
type BuiltinBreakParams struct {
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

func (BuiltinBreakParams) val(BuiltinBreakParams) {}

// BuiltinBreakParamsRef reads a BuiltinBreakParams through its fields.
type BuiltinBreakParamsRef struct{ Ref[BuiltinBreakParams] }

// BuiltinBreakParamsAt reads r through its fields.
func BuiltinBreakParamsAt(r Ref[BuiltinBreakParams]) BuiltinBreakParamsRef {
	return BuiltinBreakParamsRef{r}
}

func (r BuiltinBreakParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinBreakReturns is what BuiltinBreak returns.
type BuiltinBreakReturns struct {
}

func (BuiltinBreakReturns) val(BuiltinBreakReturns) {}

// BuiltinBreakReturnsRef reads a BuiltinBreakReturns through its fields.
type BuiltinBreakReturnsRef struct{ Ref[BuiltinBreakReturns] }

// BuiltinBreakReturnsAt reads r through its fields.
func BuiltinBreakReturnsAt(r Ref[BuiltinBreakReturns]) BuiltinBreakReturnsRef {
	return BuiltinBreakReturnsRef{r}
}

// BuiltinBreak is the action builtin.#Break of vela/builtin.
var BuiltinBreak = Action[BuiltinBreakParams, BuiltinBreakReturns]{pkg: "vela/builtin", action: "builtin.#Break"}

// BuiltinFailParams is what BuiltinFail takes.
type BuiltinFailParams struct {
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

func (BuiltinFailParams) val(BuiltinFailParams) {}

// BuiltinFailParamsRef reads a BuiltinFailParams through its fields.
type BuiltinFailParamsRef struct{ Ref[BuiltinFailParams] }

// BuiltinFailParamsAt reads r through its fields.
func BuiltinFailParamsAt(r Ref[BuiltinFailParams]) BuiltinFailParamsRef {
	return BuiltinFailParamsRef{r}
}

func (r BuiltinFailParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinFailReturns is what BuiltinFail returns.
type BuiltinFailReturns struct {
}

func (BuiltinFailReturns) val(BuiltinFailReturns) {}

// BuiltinFailReturnsRef reads a BuiltinFailReturns through its fields.
type BuiltinFailReturnsRef struct{ Ref[BuiltinFailReturns] }

// BuiltinFailReturnsAt reads r through its fields.
func BuiltinFailReturnsAt(r Ref[BuiltinFailReturns]) BuiltinFailReturnsRef {
	return BuiltinFailReturnsRef{r}
}

// BuiltinFail is the action builtin.#Fail of vela/builtin.
var BuiltinFail = Action[BuiltinFailParams, BuiltinFailReturns]{pkg: "vela/builtin", action: "builtin.#Fail"}

// BuiltinMessageParams is what BuiltinMessage takes.
type BuiltinMessageParams struct {
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

func (BuiltinMessageParams) val(BuiltinMessageParams) {}

// BuiltinMessageParamsRef reads a BuiltinMessageParams through its fields.
type BuiltinMessageParamsRef struct{ Ref[BuiltinMessageParams] }

// BuiltinMessageParamsAt reads r through its fields.
func BuiltinMessageParamsAt(r Ref[BuiltinMessageParams]) BuiltinMessageParamsRef {
	return BuiltinMessageParamsRef{r}
}

func (r BuiltinMessageParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinMessageReturns is what BuiltinMessage returns.
type BuiltinMessageReturns struct {
}

func (BuiltinMessageReturns) val(BuiltinMessageReturns) {}

// BuiltinMessageReturnsRef reads a BuiltinMessageReturns through its fields.
type BuiltinMessageReturnsRef struct{ Ref[BuiltinMessageReturns] }

// BuiltinMessageReturnsAt reads r through its fields.
func BuiltinMessageReturnsAt(r Ref[BuiltinMessageReturns]) BuiltinMessageReturnsRef {
	return BuiltinMessageReturnsRef{r}
}

// BuiltinMessage is the action builtin.#Message of vela/builtin.
var BuiltinMessage = Action[BuiltinMessageParams, BuiltinMessageReturns]{pkg: "vela/builtin", action: "builtin.#Message"}

// KubeApplyParams is what KubeApply takes.
type KubeApplyParams struct {
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to apply
	Value Val[map[string]any] `json:"value,omitzero"`
	// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

func (KubeApplyParams) val(KubeApplyParams) {}

// KubeApplyParamsRef reads a KubeApplyParams through its fields.
type KubeApplyParamsRef struct{ Ref[KubeApplyParams] }

// KubeApplyParamsAt reads r through its fields.
func KubeApplyParamsAt(r Ref[KubeApplyParams]) KubeApplyParamsRef { return KubeApplyParamsRef{r} }

func (r KubeApplyParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeApplyParamsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

func (r KubeApplyParamsRef) Patch() Ref[map[string]any] { return Child[map[string]any](r.Ref, "patch") }

// KubeApplyReturns is what KubeApply returns.
type KubeApplyReturns struct {
	// The resource after applied will be filled in this field after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

func (KubeApplyReturns) val(KubeApplyReturns) {}

// KubeApplyReturnsRef reads a KubeApplyReturns through its fields.
type KubeApplyReturnsRef struct{ Ref[KubeApplyReturns] }

// KubeApplyReturnsAt reads r through its fields.
func KubeApplyReturnsAt(r Ref[KubeApplyReturns]) KubeApplyReturnsRef { return KubeApplyReturnsRef{r} }

func (r KubeApplyReturnsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r KubeApplyReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeApply is the action kube.#Apply of vela/kube.
var KubeApply = Action[KubeApplyParams, KubeApplyReturns]{pkg: "vela/kube", action: "kube.#Apply"}

// KubePatchParams is what KubePatch takes.
type KubePatchParams struct {
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to patch, we'll first get the resource from the cluster, then apply the patcher to it
	Value Val[map[string]any] `json:"value,omitzero"`
	// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

func (KubePatchParams) val(KubePatchParams) {}

// KubePatchParamsRef reads a KubePatchParams through its fields.
type KubePatchParamsRef struct{ Ref[KubePatchParams] }

// KubePatchParamsAt reads r through its fields.
func KubePatchParamsAt(r Ref[KubePatchParams]) KubePatchParamsRef { return KubePatchParamsRef{r} }

func (r KubePatchParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubePatchParamsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

func (r KubePatchParamsRef) Patch() Ref[map[string]any] { return Child[map[string]any](r.Ref, "patch") }

// KubePatchReturns is what KubePatch returns.
type KubePatchReturns struct {
	// The resource after patched will be filled in this field after the action is executed
	Result Val[map[string]any] `json:"result,omitzero"`
}

func (KubePatchReturns) val(KubePatchReturns) {}

// KubePatchReturnsRef reads a KubePatchReturns through its fields.
type KubePatchReturnsRef struct{ Ref[KubePatchReturns] }

// KubePatchReturnsAt reads r through its fields.
func KubePatchReturnsAt(r Ref[KubePatchReturns]) KubePatchReturnsRef { return KubePatchReturnsRef{r} }

func (r KubePatchReturnsRef) Result() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "result")
}

// KubePatch is the action kube.#Patch of vela/kube.
var KubePatch = Action[KubePatchParams, KubePatchReturns]{pkg: "vela/kube", action: "kube.#Patch"}

// KubeApplyInParallelParams is what KubeApplyInParallel takes.
type KubeApplyInParallelParams struct {
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resources to apply in parallel
	Value Val[[]map[string]any] `json:"value,omitzero"`
}

func (KubeApplyInParallelParams) val(KubeApplyInParallelParams) {}

// KubeApplyInParallelParamsRef reads a KubeApplyInParallelParams through its fields.
type KubeApplyInParallelParamsRef struct{ Ref[KubeApplyInParallelParams] }

// KubeApplyInParallelParamsAt reads r through its fields.
func KubeApplyInParallelParamsAt(r Ref[KubeApplyInParallelParams]) KubeApplyInParallelParamsRef {
	return KubeApplyInParallelParamsRef{r}
}

func (r KubeApplyInParallelParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeApplyInParallelParamsRef) Value() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "value")
}

// KubeApplyInParallelReturns is what KubeApplyInParallel returns.
type KubeApplyInParallelReturns struct {
	// The resource after applied will be filled in this field after the action is executed
	Value Val[[]map[string]any] `json:"value,omitzero"`
}

func (KubeApplyInParallelReturns) val(KubeApplyInParallelReturns) {}

// KubeApplyInParallelReturnsRef reads a KubeApplyInParallelReturns through its fields.
type KubeApplyInParallelReturnsRef struct {
	Ref[KubeApplyInParallelReturns]
}

// KubeApplyInParallelReturnsAt reads r through its fields.
func KubeApplyInParallelReturnsAt(r Ref[KubeApplyInParallelReturns]) KubeApplyInParallelReturnsRef {
	return KubeApplyInParallelReturnsRef{r}
}

func (r KubeApplyInParallelReturnsRef) Value() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "value")
}

// KubeApplyInParallel is the action kube.#ApplyInParallel of vela/kube.
var KubeApplyInParallel = Action[KubeApplyInParallelParams, KubeApplyInParallelReturns]{pkg: "vela/kube", action: "kube.#ApplyInParallel"}

// KubeReadParams is what KubeRead takes.
type KubeReadParams struct {
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to read, this field will be filled with the resource read from the cluster after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
}

func (KubeReadParams) val(KubeReadParams) {}

// KubeReadParamsRef reads a KubeReadParams through its fields.
type KubeReadParamsRef struct{ Ref[KubeReadParams] }

// KubeReadParamsAt reads r through its fields.
func KubeReadParamsAt(r Ref[KubeReadParams]) KubeReadParamsRef { return KubeReadParamsRef{r} }

func (r KubeReadParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeReadParamsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

// KubeReadReturns is what KubeRead returns.
type KubeReadReturns struct {
	// The read resource will be filled in this field after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

func (KubeReadReturns) val(KubeReadReturns) {}

// KubeReadReturnsRef reads a KubeReadReturns through its fields.
type KubeReadReturnsRef struct{ Ref[KubeReadReturns] }

// KubeReadReturnsAt reads r through its fields.
func KubeReadReturnsAt(r Ref[KubeReadReturns]) KubeReadReturnsRef { return KubeReadReturnsRef{r} }

func (r KubeReadReturnsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

func (r KubeReadReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeRead is the action kube.#Read of vela/kube.
var KubeRead = Action[KubeReadParams, KubeReadReturns]{pkg: "vela/kube", action: "kube.#Read"}

// KubeListParamsResource is generated.
type KubeListParamsResource struct {
	// The api version of the resource
	ApiVersion Val[string] `json:"apiVersion,omitzero"`
	// The kind of the resource
	Kind Val[string] `json:"kind,omitzero"`
}

func (KubeListParamsResource) val(KubeListParamsResource) {}

// KubeListParamsResourceRef reads a KubeListParamsResource through its fields.
type KubeListParamsResourceRef struct{ Ref[KubeListParamsResource] }

// KubeListParamsResourceAt reads r through its fields.
func KubeListParamsResourceAt(r Ref[KubeListParamsResource]) KubeListParamsResourceRef {
	return KubeListParamsResourceRef{r}
}

func (r KubeListParamsResourceRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

func (r KubeListParamsResourceRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

// KubeListParamsFilter is generated.
type KubeListParamsFilter struct {
	// The namespace to list the resources
	Namespace Val[string] `json:"namespace,omitzero"`
	// The label selector to filter the resources
	MatchingLabels Val[map[string]any] `json:"matchingLabels,omitzero"`
}

func (KubeListParamsFilter) val(KubeListParamsFilter) {}

// KubeListParamsFilterRef reads a KubeListParamsFilter through its fields.
type KubeListParamsFilterRef struct{ Ref[KubeListParamsFilter] }

// KubeListParamsFilterAt reads r through its fields.
func KubeListParamsFilterAt(r Ref[KubeListParamsFilter]) KubeListParamsFilterRef {
	return KubeListParamsFilterRef{r}
}

func (r KubeListParamsFilterRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r KubeListParamsFilterRef) MatchingLabels() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "matchingLabels")
}

// KubeListParams is what KubeList takes.
type KubeListParams struct {
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to list
	Resource Val[KubeListParamsResource] `json:"resource,omitzero"`
	// The filter to list the resources
	Filter Val[KubeListParamsFilter] `json:"filter,omitzero"`
}

func (KubeListParams) val(KubeListParams) {}

// KubeListParamsRef reads a KubeListParams through its fields.
type KubeListParamsRef struct{ Ref[KubeListParams] }

// KubeListParamsAt reads r through its fields.
func KubeListParamsAt(r Ref[KubeListParams]) KubeListParamsRef { return KubeListParamsRef{r} }

func (r KubeListParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeListParamsRef) Resource() KubeListParamsResourceRef {
	return KubeListParamsResourceAt(Child[KubeListParamsResource](r.Ref, "resource"))
}

func (r KubeListParamsRef) Filter() KubeListParamsFilterRef {
	return KubeListParamsFilterAt(Child[KubeListParamsFilter](r.Ref, "filter"))
}

// KubeListReturns is what KubeList returns.
type KubeListReturns struct {
	// The listed resources will be filled in this field after the action is executed
	Values Val[map[string]any] `json:"values,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

func (KubeListReturns) val(KubeListReturns) {}

// KubeListReturnsRef reads a KubeListReturns through its fields.
type KubeListReturnsRef struct{ Ref[KubeListReturns] }

// KubeListReturnsAt reads r through its fields.
func KubeListReturnsAt(r Ref[KubeListReturns]) KubeListReturnsRef { return KubeListReturnsRef{r} }

func (r KubeListReturnsRef) Values() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "values")
}

func (r KubeListReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeList is the action kube.#List of vela/kube.
var KubeList = Action[KubeListParams, KubeListReturns]{pkg: "vela/kube", action: "kube.#List"}

// KubeDeleteParamsValueMetadata is generated.
type KubeDeleteParamsValueMetadata struct {
	// The name of the resource
	Name Val[string] `json:"name,omitzero"`
	// The namespace of the resource
	Namespace Val[string] `json:"namespace,omitzero"`
}

func (KubeDeleteParamsValueMetadata) val(KubeDeleteParamsValueMetadata) {}

// KubeDeleteParamsValueMetadataRef reads a KubeDeleteParamsValueMetadata through its fields.
type KubeDeleteParamsValueMetadataRef struct {
	Ref[KubeDeleteParamsValueMetadata]
}

// KubeDeleteParamsValueMetadataAt reads r through its fields.
func KubeDeleteParamsValueMetadataAt(r Ref[KubeDeleteParamsValueMetadata]) KubeDeleteParamsValueMetadataRef {
	return KubeDeleteParamsValueMetadataRef{r}
}

func (r KubeDeleteParamsValueMetadataRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r KubeDeleteParamsValueMetadataRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// KubeDeleteParamsValue is generated.
type KubeDeleteParamsValue struct {
	// The api version of the resource
	ApiVersion Val[string] `json:"apiVersion,omitzero"`
	// The kind of the resource
	Kind Val[string] `json:"kind,omitzero"`
	// The metadata of the resource
	Metadata Val[KubeDeleteParamsValueMetadata] `json:"metadata,omitzero"`
}

func (KubeDeleteParamsValue) val(KubeDeleteParamsValue) {}

// KubeDeleteParamsValueRef reads a KubeDeleteParamsValue through its fields.
type KubeDeleteParamsValueRef struct{ Ref[KubeDeleteParamsValue] }

// KubeDeleteParamsValueAt reads r through its fields.
func KubeDeleteParamsValueAt(r Ref[KubeDeleteParamsValue]) KubeDeleteParamsValueRef {
	return KubeDeleteParamsValueRef{r}
}

func (r KubeDeleteParamsValueRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r KubeDeleteParamsValueRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r KubeDeleteParamsValueRef) Metadata() KubeDeleteParamsValueMetadataRef {
	return KubeDeleteParamsValueMetadataAt(Child[KubeDeleteParamsValueMetadata](r.Ref, "metadata"))
}

// KubeDeleteParamsFilter is generated.
type KubeDeleteParamsFilter struct {
	// The namespace to list the resources
	Namespace Val[string] `json:"namespace,omitzero"`
	// The label selector to filter the resources
	MatchingLabels Val[map[string]any] `json:"matchingLabels,omitzero"`
}

func (KubeDeleteParamsFilter) val(KubeDeleteParamsFilter) {}

// KubeDeleteParamsFilterRef reads a KubeDeleteParamsFilter through its fields.
type KubeDeleteParamsFilterRef struct{ Ref[KubeDeleteParamsFilter] }

// KubeDeleteParamsFilterAt reads r through its fields.
func KubeDeleteParamsFilterAt(r Ref[KubeDeleteParamsFilter]) KubeDeleteParamsFilterRef {
	return KubeDeleteParamsFilterRef{r}
}

func (r KubeDeleteParamsFilterRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r KubeDeleteParamsFilterRef) MatchingLabels() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "matchingLabels")
}

// KubeDeleteParams is what KubeDelete takes.
type KubeDeleteParams struct {
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to delete
	Value Val[KubeDeleteParamsValue] `json:"value,omitzero"`
	// The filter to delete the resources
	Filter Val[KubeDeleteParamsFilter] `json:"filter,omitzero"`
}

func (KubeDeleteParams) val(KubeDeleteParams) {}

// KubeDeleteParamsRef reads a KubeDeleteParams through its fields.
type KubeDeleteParamsRef struct{ Ref[KubeDeleteParams] }

// KubeDeleteParamsAt reads r through its fields.
func KubeDeleteParamsAt(r Ref[KubeDeleteParams]) KubeDeleteParamsRef { return KubeDeleteParamsRef{r} }

func (r KubeDeleteParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeDeleteParamsRef) Value() KubeDeleteParamsValueRef {
	return KubeDeleteParamsValueAt(Child[KubeDeleteParamsValue](r.Ref, "value"))
}

func (r KubeDeleteParamsRef) Filter() KubeDeleteParamsFilterRef {
	return KubeDeleteParamsFilterAt(Child[KubeDeleteParamsFilter](r.Ref, "filter"))
}

// KubeDeleteReturns is what KubeDelete returns.
type KubeDeleteReturns struct {
	// The deleted resource will be filled in this field after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

func (KubeDeleteReturns) val(KubeDeleteReturns) {}

// KubeDeleteReturnsRef reads a KubeDeleteReturns through its fields.
type KubeDeleteReturnsRef struct{ Ref[KubeDeleteReturns] }

// KubeDeleteReturnsAt reads r through its fields.
func KubeDeleteReturnsAt(r Ref[KubeDeleteReturns]) KubeDeleteReturnsRef {
	return KubeDeleteReturnsRef{r}
}

func (r KubeDeleteReturnsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r KubeDeleteReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeDelete is the action kube.#Delete of vela/kube.
var KubeDelete = Action[KubeDeleteParams, KubeDeleteReturns]{pkg: "vela/kube", action: "kube.#Delete"}
