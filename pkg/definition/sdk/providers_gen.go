// Code generated from the provider packages; DO NOT EDIT.

package sdk

// AddonRenderParamsPlacement is generated.
type AddonRenderParamsPlacement struct {
	ValOf[AddonRenderParamsPlacement] `json:"-"`
	Clusters                          Val[[]string]          `json:"clusters,omitzero"`
	ClusterLabelSelector              Val[map[string]string] `json:"clusterLabelSelector,omitzero"`
	AllowEmpty                        Val[bool]              `json:"allowEmpty,omitzero"`
}

// AddonRenderParamsPlacementRef reads a AddonRenderParamsPlacement through its fields.
type AddonRenderParamsPlacementRef struct {
	Ref[AddonRenderParamsPlacement]
}

// AddonRenderParamsPlacementAt reads r through its fields.
func AddonRenderParamsPlacementAt(r Ref[AddonRenderParamsPlacement]) AddonRenderParamsPlacementRef {
	return AddonRenderParamsPlacementRef{r}
}

func (r AddonRenderParamsPlacementRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

func (r AddonRenderParamsPlacementRef) ClusterLabelSelector() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "clusterLabelSelector")
}

func (r AddonRenderParamsPlacementRef) AllowEmpty() Ref[bool] {
	return Child[bool](r.Ref, "allowEmpty")
}

// AddonRenderParams is what AddonRender takes.
type AddonRenderParams struct {
	ValOf[AddonRenderParams] `json:"-"`
	Addon                    Val[string]         `json:"addon,omitzero"`
	Version                  Val[string]         `json:"version,omitzero"`
	Registry                 Val[string]         `json:"registry,omitzero"`
	Properties               Val[map[string]any] `json:"properties,omitzero"`
	SkipVersionValidate      Val[bool]           `json:"skipVersionValidate,omitzero"`
	// Namespace of the Application that installs the addon; the addon's crates install their definitions into it.
	Namespace Val[string] `json:"namespace,omitzero"`
	// Where the installer wants the addon. Absent means the addon places itself, if at all.
	Placement Val[AddonRenderParamsPlacement] `json:"placement,omitzero"`
	// Breaking upgrade boundaries, named by the addon, that the installer accepts crossing.
	Acknowledge Val[[]string] `json:"acknowledge,omitzero"`
}

// AddonRenderParamsRef reads a AddonRenderParams through its fields.
type AddonRenderParamsRef struct{ Ref[AddonRenderParams] }

// AddonRenderParamsAt reads r through its fields.
func AddonRenderParamsAt(r Ref[AddonRenderParams]) AddonRenderParamsRef {
	return AddonRenderParamsRef{r}
}

func (r AddonRenderParamsRef) Addon() Ref[string] { return Child[string](r.Ref, "addon") }

func (r AddonRenderParamsRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

func (r AddonRenderParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r AddonRenderParamsRef) Properties() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "properties")
}

func (r AddonRenderParamsRef) SkipVersionValidate() Ref[bool] {
	return Child[bool](r.Ref, "skipVersionValidate")
}

func (r AddonRenderParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r AddonRenderParamsRef) Placement() AddonRenderParamsPlacementRef {
	return AddonRenderParamsPlacementAt(Child[AddonRenderParamsPlacement](r.Ref, "placement"))
}

func (r AddonRenderParamsRef) Acknowledge() Ref[[]string] {
	return Child[[]string](r.Ref, "acknowledge")
}

// AddonRenderReturns is what AddonRender returns.
type AddonRenderReturns struct {
	ValOf[AddonRenderReturns] `json:"-"`
	ResolvedVersion           Val[string]         `json:"resolvedVersion,omitzero"`
	Registry                  Val[string]         `json:"registry,omitzero"`
	Application               Val[map[string]any] `json:"application,omitzero"`
}

// AddonRenderReturnsRef reads a AddonRenderReturns through its fields.
type AddonRenderReturnsRef struct{ Ref[AddonRenderReturns] }

// AddonRenderReturnsAt reads r through its fields.
func AddonRenderReturnsAt(r Ref[AddonRenderReturns]) AddonRenderReturnsRef {
	return AddonRenderReturnsRef{r}
}

func (r AddonRenderReturnsRef) ResolvedVersion() Ref[string] {
	return Child[string](r.Ref, "resolvedVersion")
}

func (r AddonRenderReturnsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r AddonRenderReturnsRef) Application() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "application")
}

// AddonRender is the action addon.#Render of vela/addon.
var AddonRender = NewAction[AddonRenderParams, AddonRenderReturns, AddonRenderReturnsRef]("vela/addon", "addon.#Render", AddonRenderReturnsAt)

// ApplicationGetParams is what ApplicationGet takes.
type ApplicationGetParams struct {
	ValOf[ApplicationGetParams] `json:"-"`
	// Name of the Application
	Name Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to the namespace of the Application this is called for
	Namespace Val[string] `json:"namespace,omitzero"`
}

// ApplicationGetParamsRef reads a ApplicationGetParams through its fields.
type ApplicationGetParamsRef struct{ Ref[ApplicationGetParams] }

// ApplicationGetParamsAt reads r through its fields.
func ApplicationGetParamsAt(r Ref[ApplicationGetParams]) ApplicationGetParamsRef {
	return ApplicationGetParamsRef{r}
}

func (r ApplicationGetParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ApplicationGetParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// ApplicationGetReturnsComponents is generated.
type ApplicationGetReturnsComponents struct {
	ValOf[ApplicationGetReturnsComponents] `json:"-"`
	Name                                   Val[string] `json:"name,omitzero"`
	Type                                   Val[string] `json:"type,omitzero"`
}

// ApplicationGetReturnsComponentsRef reads a ApplicationGetReturnsComponents through its fields.
type ApplicationGetReturnsComponentsRef struct {
	Ref[ApplicationGetReturnsComponents]
}

// ApplicationGetReturnsComponentsAt reads r through its fields.
func ApplicationGetReturnsComponentsAt(r Ref[ApplicationGetReturnsComponents]) ApplicationGetReturnsComponentsRef {
	return ApplicationGetReturnsComponentsRef{r}
}

func (r ApplicationGetReturnsComponentsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ApplicationGetReturnsComponentsRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

// ApplicationGetReturnsServicesTraits is generated.
type ApplicationGetReturnsServicesTraits struct {
	ValOf[ApplicationGetReturnsServicesTraits] `json:"-"`
	Type                                       Val[string] `json:"type,omitzero"`
	Healthy                                    Val[bool]   `json:"healthy,omitzero"`
	// The trait is waiting to be applied, so healthy says nothing yet
	Pending Val[bool]   `json:"pending,omitzero"`
	Message Val[string] `json:"message,omitzero"`
}

// ApplicationGetReturnsServicesTraitsRef reads a ApplicationGetReturnsServicesTraits through its fields.
type ApplicationGetReturnsServicesTraitsRef struct {
	Ref[ApplicationGetReturnsServicesTraits]
}

// ApplicationGetReturnsServicesTraitsAt reads r through its fields.
func ApplicationGetReturnsServicesTraitsAt(r Ref[ApplicationGetReturnsServicesTraits]) ApplicationGetReturnsServicesTraitsRef {
	return ApplicationGetReturnsServicesTraitsRef{r}
}

func (r ApplicationGetReturnsServicesTraitsRef) Type() Ref[string] {
	return Child[string](r.Ref, "type")
}

func (r ApplicationGetReturnsServicesTraitsRef) Healthy() Ref[bool] {
	return Child[bool](r.Ref, "healthy")
}

func (r ApplicationGetReturnsServicesTraitsRef) Pending() Ref[bool] {
	return Child[bool](r.Ref, "pending")
}

func (r ApplicationGetReturnsServicesTraitsRef) Message() Ref[string] {
	return Child[string](r.Ref, "message")
}

// ApplicationGetReturnsServices is generated.
type ApplicationGetReturnsServices struct {
	ValOf[ApplicationGetReturnsServices] `json:"-"`
	Name                                 Val[string]                                `json:"name,omitzero"`
	Cluster                              Val[string]                                `json:"cluster,omitzero"`
	Namespace                            Val[string]                                `json:"namespace,omitzero"`
	Healthy                              Val[bool]                                  `json:"healthy,omitzero"`
	Message                              Val[string]                                `json:"message,omitzero"`
	Traits                               Val[[]ApplicationGetReturnsServicesTraits] `json:"traits,omitzero"`
}

// ApplicationGetReturnsServicesRef reads a ApplicationGetReturnsServices through its fields.
type ApplicationGetReturnsServicesRef struct {
	Ref[ApplicationGetReturnsServices]
}

// ApplicationGetReturnsServicesAt reads r through its fields.
func ApplicationGetReturnsServicesAt(r Ref[ApplicationGetReturnsServices]) ApplicationGetReturnsServicesRef {
	return ApplicationGetReturnsServicesRef{r}
}

func (r ApplicationGetReturnsServicesRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ApplicationGetReturnsServicesRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r ApplicationGetReturnsServicesRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r ApplicationGetReturnsServicesRef) Healthy() Ref[bool] { return Child[bool](r.Ref, "healthy") }

func (r ApplicationGetReturnsServicesRef) Message() Ref[string] {
	return Child[string](r.Ref, "message")
}

func (r ApplicationGetReturnsServicesRef) Traits() Ref[[]ApplicationGetReturnsServicesTraits] {
	return Child[[]ApplicationGetReturnsServicesTraits](r.Ref, "traits")
}

// ApplicationGetReturnsWorkflowSteps is generated.
type ApplicationGetReturnsWorkflowSteps struct {
	ValOf[ApplicationGetReturnsWorkflowSteps] `json:"-"`
	SubSteps                                  Val[[]any] `json:"subSteps,omitzero"`
}

// ApplicationGetReturnsWorkflowStepsRef reads a ApplicationGetReturnsWorkflowSteps through its fields.
type ApplicationGetReturnsWorkflowStepsRef struct {
	Ref[ApplicationGetReturnsWorkflowSteps]
}

// ApplicationGetReturnsWorkflowStepsAt reads r through its fields.
func ApplicationGetReturnsWorkflowStepsAt(r Ref[ApplicationGetReturnsWorkflowSteps]) ApplicationGetReturnsWorkflowStepsRef {
	return ApplicationGetReturnsWorkflowStepsRef{r}
}

func (r ApplicationGetReturnsWorkflowStepsRef) SubSteps() Ref[[]any] {
	return Child[[]any](r.Ref, "subSteps")
}

// ApplicationGetReturnsWorkflow is generated.
type ApplicationGetReturnsWorkflow struct {
	ValOf[ApplicationGetReturnsWorkflow] `json:"-"`
	Mode                                 Val[string]                               `json:"mode,omitzero"`
	Phase                                Val[string]                               `json:"phase,omitzero"`
	Suspended                            Val[bool]                                 `json:"suspended,omitzero"`
	Terminated                           Val[bool]                                 `json:"terminated,omitzero"`
	Finished                             Val[bool]                                 `json:"finished,omitzero"`
	Message                              Val[string]                               `json:"message,omitzero"`
	Steps                                Val[[]ApplicationGetReturnsWorkflowSteps] `json:"steps,omitzero"`
}

// ApplicationGetReturnsWorkflowRef reads a ApplicationGetReturnsWorkflow through its fields.
type ApplicationGetReturnsWorkflowRef struct {
	Ref[ApplicationGetReturnsWorkflow]
}

// ApplicationGetReturnsWorkflowAt reads r through its fields.
func ApplicationGetReturnsWorkflowAt(r Ref[ApplicationGetReturnsWorkflow]) ApplicationGetReturnsWorkflowRef {
	return ApplicationGetReturnsWorkflowRef{r}
}

func (r ApplicationGetReturnsWorkflowRef) Mode() Ref[string] { return Child[string](r.Ref, "mode") }

func (r ApplicationGetReturnsWorkflowRef) Phase() Ref[string] { return Child[string](r.Ref, "phase") }

func (r ApplicationGetReturnsWorkflowRef) Suspended() Ref[bool] {
	return Child[bool](r.Ref, "suspended")
}

func (r ApplicationGetReturnsWorkflowRef) Terminated() Ref[bool] {
	return Child[bool](r.Ref, "terminated")
}

func (r ApplicationGetReturnsWorkflowRef) Finished() Ref[bool] { return Child[bool](r.Ref, "finished") }

func (r ApplicationGetReturnsWorkflowRef) Message() Ref[string] {
	return Child[string](r.Ref, "message")
}

func (r ApplicationGetReturnsWorkflowRef) Steps() Ref[[]ApplicationGetReturnsWorkflowSteps] {
	return Child[[]ApplicationGetReturnsWorkflowSteps](r.Ref, "steps")
}

// ApplicationGetReturns is what ApplicationGet returns.
type ApplicationGetReturns struct {
	ValOf[ApplicationGetReturns] `json:"-"`
	// Whether the Application exists. Every other field is empty when it does not
	Found Val[bool] `json:"found,omitzero"`
	// The components of its spec, in order
	Components Val[[]ApplicationGetReturnsComponents] `json:"components,omitzero"`
	// The health of each component in each place it is deployed
	Services Val[[]ApplicationGetReturnsServices] `json:"services,omitzero"`
	// The workflow of the last run. Absent before the first
	Workflow Val[ApplicationGetReturnsWorkflow] `json:"workflow,omitzero"`
}

// ApplicationGetReturnsRef reads a ApplicationGetReturns through its fields.
type ApplicationGetReturnsRef struct{ Ref[ApplicationGetReturns] }

// ApplicationGetReturnsAt reads r through its fields.
func ApplicationGetReturnsAt(r Ref[ApplicationGetReturns]) ApplicationGetReturnsRef {
	return ApplicationGetReturnsRef{r}
}

func (r ApplicationGetReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r ApplicationGetReturnsRef) Components() Ref[[]ApplicationGetReturnsComponents] {
	return Child[[]ApplicationGetReturnsComponents](r.Ref, "components")
}

func (r ApplicationGetReturnsRef) Services() Ref[[]ApplicationGetReturnsServices] {
	return Child[[]ApplicationGetReturnsServices](r.Ref, "services")
}

func (r ApplicationGetReturnsRef) Workflow() ApplicationGetReturnsWorkflowRef {
	return ApplicationGetReturnsWorkflowAt(Child[ApplicationGetReturnsWorkflow](r.Ref, "workflow"))
}

// ApplicationGet is the action application.#Get of vela/application.
var ApplicationGet = NewAction[ApplicationGetParams, ApplicationGetReturns, ApplicationGetReturnsRef]("vela/application", "application.#Get", ApplicationGetReturnsAt)

// ApplicationListParams is what ApplicationList takes.
type ApplicationListParams struct {
	ValOf[ApplicationListParams] `json:"-"`
	// Namespace to list. Defaults to the namespace of the Application this is called for
	Namespace Val[string] `json:"namespace,omitzero"`
	// Labels an Application must carry
	Labels Val[map[string]string] `json:"labels,omitzero"`
}

// ApplicationListParamsRef reads a ApplicationListParams through its fields.
type ApplicationListParamsRef struct{ Ref[ApplicationListParams] }

// ApplicationListParamsAt reads r through its fields.
func ApplicationListParamsAt(r Ref[ApplicationListParams]) ApplicationListParamsRef {
	return ApplicationListParamsRef{r}
}

func (r ApplicationListParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r ApplicationListParamsRef) Labels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "labels")
}

// ApplicationListReturns is what ApplicationList returns.
type ApplicationListReturns struct {
	ValOf[ApplicationListReturns] `json:"-"`
	Applications                  Val[[]any] `json:"applications,omitzero"`
}

// ApplicationListReturnsRef reads a ApplicationListReturns through its fields.
type ApplicationListReturnsRef struct{ Ref[ApplicationListReturns] }

// ApplicationListReturnsAt reads r through its fields.
func ApplicationListReturnsAt(r Ref[ApplicationListReturns]) ApplicationListReturnsRef {
	return ApplicationListReturnsRef{r}
}

func (r ApplicationListReturnsRef) Applications() Ref[[]any] {
	return Child[[]any](r.Ref, "applications")
}

// ApplicationList is the action application.#List of vela/application.
var ApplicationList = NewAction[ApplicationListParams, ApplicationListReturns, ApplicationListReturnsRef]("vela/application", "application.#List", ApplicationListReturnsAt)

// ApplicationRevisionsParams is what ApplicationRevisions takes.
type ApplicationRevisionsParams struct {
	ValOf[ApplicationRevisionsParams] `json:"-"`
	// Name of the Application
	Name Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to the namespace of the Application this is called for
	Namespace Val[string] `json:"namespace,omitzero"`
}

// ApplicationRevisionsParamsRef reads a ApplicationRevisionsParams through its fields.
type ApplicationRevisionsParamsRef struct {
	Ref[ApplicationRevisionsParams]
}

// ApplicationRevisionsParamsAt reads r through its fields.
func ApplicationRevisionsParamsAt(r Ref[ApplicationRevisionsParams]) ApplicationRevisionsParamsRef {
	return ApplicationRevisionsParamsRef{r}
}

func (r ApplicationRevisionsParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ApplicationRevisionsParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// ApplicationRevisionsReturnsRevisions is generated.
type ApplicationRevisionsReturnsRevisions struct {
	ValOf[ApplicationRevisionsReturnsRevisions] `json:"-"`
	// Name of the ApplicationRevision
	Name Val[string] `json:"name,omitzero"`
	// The number it ends in
	Revision Val[int] `json:"revision,omitzero"`
	// The publishVersion it was made with, empty when none was set
	PublishVersion Val[string] `json:"publishVersion,omitzero"`
	// Whether its workflow finished successfully
	Succeeded Val[bool] `json:"succeeded,omitzero"`
	// When it was made, RFC 3339 in UTC
	CreatedAt Val[string] `json:"createdAt,omitzero"`
}

// ApplicationRevisionsReturnsRevisionsRef reads a ApplicationRevisionsReturnsRevisions through its fields.
type ApplicationRevisionsReturnsRevisionsRef struct {
	Ref[ApplicationRevisionsReturnsRevisions]
}

// ApplicationRevisionsReturnsRevisionsAt reads r through its fields.
func ApplicationRevisionsReturnsRevisionsAt(r Ref[ApplicationRevisionsReturnsRevisions]) ApplicationRevisionsReturnsRevisionsRef {
	return ApplicationRevisionsReturnsRevisionsRef{r}
}

func (r ApplicationRevisionsReturnsRevisionsRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r ApplicationRevisionsReturnsRevisionsRef) Revision() Ref[int] {
	return Child[int](r.Ref, "revision")
}

func (r ApplicationRevisionsReturnsRevisionsRef) PublishVersion() Ref[string] {
	return Child[string](r.Ref, "publishVersion")
}

func (r ApplicationRevisionsReturnsRevisionsRef) Succeeded() Ref[bool] {
	return Child[bool](r.Ref, "succeeded")
}

func (r ApplicationRevisionsReturnsRevisionsRef) CreatedAt() Ref[string] {
	return Child[string](r.Ref, "createdAt")
}

// ApplicationRevisionsReturns is what ApplicationRevisions returns.
type ApplicationRevisionsReturns struct {
	ValOf[ApplicationRevisionsReturns] `json:"-"`
	Revisions                          Val[[]ApplicationRevisionsReturnsRevisions] `json:"revisions,omitzero"`
}

// ApplicationRevisionsReturnsRef reads a ApplicationRevisionsReturns through its fields.
type ApplicationRevisionsReturnsRef struct {
	Ref[ApplicationRevisionsReturns]
}

// ApplicationRevisionsReturnsAt reads r through its fields.
func ApplicationRevisionsReturnsAt(r Ref[ApplicationRevisionsReturns]) ApplicationRevisionsReturnsRef {
	return ApplicationRevisionsReturnsRef{r}
}

func (r ApplicationRevisionsReturnsRef) Revisions() Ref[[]ApplicationRevisionsReturnsRevisions] {
	return Child[[]ApplicationRevisionsReturnsRevisions](r.Ref, "revisions")
}

// ApplicationRevisions is the action application.#Revisions of vela/application.
var ApplicationRevisions = NewAction[ApplicationRevisionsParams, ApplicationRevisionsReturns, ApplicationRevisionsReturnsRef]("vela/application", "application.#Revisions", ApplicationRevisionsReturnsAt)

// BuiltinDoVarParams is what BuiltinDoVar takes.
type BuiltinDoVarParams struct {
	ValOf[BuiltinDoVarParams] `json:"-"`
	// The method to call on the variable
	Method Val[string] `json:"method,omitzero"`
	// The path to the variable
	Path Val[string] `json:"path,omitzero"`
	// The value of the variable
	Value Val[any] `json:"value,omitzero"`
}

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
	ValOf[BuiltinDoVarReturns] `json:"-"`
	// The value of the variable
	Value Val[any] `json:"value,omitzero"`
}

// BuiltinDoVarReturnsRef reads a BuiltinDoVarReturns through its fields.
type BuiltinDoVarReturnsRef struct{ Ref[BuiltinDoVarReturns] }

// BuiltinDoVarReturnsAt reads r through its fields.
func BuiltinDoVarReturnsAt(r Ref[BuiltinDoVarReturns]) BuiltinDoVarReturnsRef {
	return BuiltinDoVarReturnsRef{r}
}

func (r BuiltinDoVarReturnsRef) Value() Ref[any] { return Child[any](r.Ref, "value") }

// BuiltinDoVar is the action builtin.#DoVar of vela/builtin.
var BuiltinDoVar = NewAction[BuiltinDoVarParams, BuiltinDoVarReturns, BuiltinDoVarReturnsRef]("vela/builtin", "builtin.#DoVar", BuiltinDoVarReturnsAt)

// BuiltinConditionalWaitParams is what BuiltinConditionalWait takes.
type BuiltinConditionalWaitParams struct {
	ValOf[BuiltinConditionalWaitParams] `json:"-"`
	// If continue is false, the step will wait for continue to be true.
	Continue Val[bool] `json:"continue,omitzero"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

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
	ValOf[BuiltinConditionalWaitReturns] `json:"-"`
}

// BuiltinConditionalWaitReturnsRef reads a BuiltinConditionalWaitReturns through its fields.
type BuiltinConditionalWaitReturnsRef struct {
	Ref[BuiltinConditionalWaitReturns]
}

// BuiltinConditionalWaitReturnsAt reads r through its fields.
func BuiltinConditionalWaitReturnsAt(r Ref[BuiltinConditionalWaitReturns]) BuiltinConditionalWaitReturnsRef {
	return BuiltinConditionalWaitReturnsRef{r}
}

// BuiltinConditionalWait is the action builtin.#ConditionalWait of vela/builtin.
var BuiltinConditionalWait = NewAction[BuiltinConditionalWaitParams, BuiltinConditionalWaitReturns, BuiltinConditionalWaitReturnsRef]("vela/builtin", "builtin.#ConditionalWait", BuiltinConditionalWaitReturnsAt)

// BuiltinSuspendParams is what BuiltinSuspend takes.
type BuiltinSuspendParams struct {
	ValOf[BuiltinSuspendParams] `json:"-"`
	// Specify the wait duration time to resume automaticlly such as "30s", "1min" or "2m15s"
	Duration Val[string] `json:"duration,omitzero"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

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
	ValOf[BuiltinSuspendReturns] `json:"-"`
}

// BuiltinSuspendReturnsRef reads a BuiltinSuspendReturns through its fields.
type BuiltinSuspendReturnsRef struct{ Ref[BuiltinSuspendReturns] }

// BuiltinSuspendReturnsAt reads r through its fields.
func BuiltinSuspendReturnsAt(r Ref[BuiltinSuspendReturns]) BuiltinSuspendReturnsRef {
	return BuiltinSuspendReturnsRef{r}
}

// BuiltinSuspend is the action builtin.#Suspend of vela/builtin.
var BuiltinSuspend = NewAction[BuiltinSuspendParams, BuiltinSuspendReturns, BuiltinSuspendReturnsRef]("vela/builtin", "builtin.#Suspend", BuiltinSuspendReturnsAt)

// BuiltinBreakParams is what BuiltinBreak takes.
type BuiltinBreakParams struct {
	ValOf[BuiltinBreakParams] `json:"-"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

// BuiltinBreakParamsRef reads a BuiltinBreakParams through its fields.
type BuiltinBreakParamsRef struct{ Ref[BuiltinBreakParams] }

// BuiltinBreakParamsAt reads r through its fields.
func BuiltinBreakParamsAt(r Ref[BuiltinBreakParams]) BuiltinBreakParamsRef {
	return BuiltinBreakParamsRef{r}
}

func (r BuiltinBreakParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinBreakReturns is what BuiltinBreak returns.
type BuiltinBreakReturns struct {
	ValOf[BuiltinBreakReturns] `json:"-"`
}

// BuiltinBreakReturnsRef reads a BuiltinBreakReturns through its fields.
type BuiltinBreakReturnsRef struct{ Ref[BuiltinBreakReturns] }

// BuiltinBreakReturnsAt reads r through its fields.
func BuiltinBreakReturnsAt(r Ref[BuiltinBreakReturns]) BuiltinBreakReturnsRef {
	return BuiltinBreakReturnsRef{r}
}

// BuiltinBreak is the action builtin.#Break of vela/builtin.
var BuiltinBreak = NewAction[BuiltinBreakParams, BuiltinBreakReturns, BuiltinBreakReturnsRef]("vela/builtin", "builtin.#Break", BuiltinBreakReturnsAt)

// BuiltinFailParams is what BuiltinFail takes.
type BuiltinFailParams struct {
	ValOf[BuiltinFailParams] `json:"-"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

// BuiltinFailParamsRef reads a BuiltinFailParams through its fields.
type BuiltinFailParamsRef struct{ Ref[BuiltinFailParams] }

// BuiltinFailParamsAt reads r through its fields.
func BuiltinFailParamsAt(r Ref[BuiltinFailParams]) BuiltinFailParamsRef {
	return BuiltinFailParamsRef{r}
}

func (r BuiltinFailParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinFailReturns is what BuiltinFail returns.
type BuiltinFailReturns struct {
	ValOf[BuiltinFailReturns] `json:"-"`
}

// BuiltinFailReturnsRef reads a BuiltinFailReturns through its fields.
type BuiltinFailReturnsRef struct{ Ref[BuiltinFailReturns] }

// BuiltinFailReturnsAt reads r through its fields.
func BuiltinFailReturnsAt(r Ref[BuiltinFailReturns]) BuiltinFailReturnsRef {
	return BuiltinFailReturnsRef{r}
}

// BuiltinFail is the action builtin.#Fail of vela/builtin.
var BuiltinFail = NewAction[BuiltinFailParams, BuiltinFailReturns, BuiltinFailReturnsRef]("vela/builtin", "builtin.#Fail", BuiltinFailReturnsAt)

// BuiltinMessageParams is what BuiltinMessage takes.
type BuiltinMessageParams struct {
	ValOf[BuiltinMessageParams] `json:"-"`
	// Optional message that will be shown in workflow step status, note that the message might be override by other actions.
	Message Val[string] `json:"message,omitzero"`
}

// BuiltinMessageParamsRef reads a BuiltinMessageParams through its fields.
type BuiltinMessageParamsRef struct{ Ref[BuiltinMessageParams] }

// BuiltinMessageParamsAt reads r through its fields.
func BuiltinMessageParamsAt(r Ref[BuiltinMessageParams]) BuiltinMessageParamsRef {
	return BuiltinMessageParamsRef{r}
}

func (r BuiltinMessageParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// BuiltinMessageReturns is what BuiltinMessage returns.
type BuiltinMessageReturns struct {
	ValOf[BuiltinMessageReturns] `json:"-"`
}

// BuiltinMessageReturnsRef reads a BuiltinMessageReturns through its fields.
type BuiltinMessageReturnsRef struct{ Ref[BuiltinMessageReturns] }

// BuiltinMessageReturnsAt reads r through its fields.
func BuiltinMessageReturnsAt(r Ref[BuiltinMessageReturns]) BuiltinMessageReturnsRef {
	return BuiltinMessageReturnsRef{r}
}

// BuiltinMessage is the action builtin.#Message of vela/builtin.
var BuiltinMessage = NewAction[BuiltinMessageParams, BuiltinMessageReturns, BuiltinMessageReturnsRef]("vela/builtin", "builtin.#Message", BuiltinMessageReturnsAt)

// ClusterGetParams is what ClusterGet takes.
type ClusterGetParams struct {
	ValOf[ClusterGetParams] `json:"-"`
	// Name of the cluster. The one KubeVela runs on is "local"
	Name Val[string] `json:"name,omitzero"`
}

// ClusterGetParamsRef reads a ClusterGetParams through its fields.
type ClusterGetParamsRef struct{ Ref[ClusterGetParams] }

// ClusterGetParamsAt reads r through its fields.
func ClusterGetParamsAt(r Ref[ClusterGetParams]) ClusterGetParamsRef { return ClusterGetParamsRef{r} }

func (r ClusterGetParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

// ClusterGetReturns is what ClusterGet returns.
type ClusterGetReturns struct {
	ValOf[ClusterGetReturns] `json:"-"`
	// Whether the cluster is joined. Every other field is empty when it is not
	Found Val[bool] `json:"found,omitzero"`
}

// ClusterGetReturnsRef reads a ClusterGetReturns through its fields.
type ClusterGetReturnsRef struct{ Ref[ClusterGetReturns] }

// ClusterGetReturnsAt reads r through its fields.
func ClusterGetReturnsAt(r Ref[ClusterGetReturns]) ClusterGetReturnsRef {
	return ClusterGetReturnsRef{r}
}

func (r ClusterGetReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// ClusterGet is the action cluster.#Get of vela/cluster.
var ClusterGet = NewAction[ClusterGetParams, ClusterGetReturns, ClusterGetReturnsRef]("vela/cluster", "cluster.#Get", ClusterGetReturnsAt)

// ClusterListParams is what ClusterList takes.
type ClusterListParams struct {
	ValOf[ClusterListParams] `json:"-"`
	// Labels a cluster must carry. "local" carries none, so any label leaves it out
	Labels Val[map[string]string] `json:"labels,omitzero"`
}

// ClusterListParamsRef reads a ClusterListParams through its fields.
type ClusterListParamsRef struct{ Ref[ClusterListParams] }

// ClusterListParamsAt reads r through its fields.
func ClusterListParamsAt(r Ref[ClusterListParams]) ClusterListParamsRef {
	return ClusterListParamsRef{r}
}

func (r ClusterListParamsRef) Labels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "labels")
}

// ClusterListReturns is what ClusterList returns.
type ClusterListReturns struct {
	ValOf[ClusterListReturns] `json:"-"`
	Clusters                  Val[[]any] `json:"clusters,omitzero"`
}

// ClusterListReturnsRef reads a ClusterListReturns through its fields.
type ClusterListReturnsRef struct{ Ref[ClusterListReturns] }

// ClusterListReturnsAt reads r through its fields.
func ClusterListReturnsAt(r Ref[ClusterListReturns]) ClusterListReturnsRef {
	return ClusterListReturnsRef{r}
}

func (r ClusterListReturnsRef) Clusters() Ref[[]any] { return Child[[]any](r.Ref, "clusters") }

// ClusterList is the action cluster.#List of vela/cluster.
var ClusterList = NewAction[ClusterListParams, ClusterListReturns, ClusterListReturnsRef]("vela/cluster", "cluster.#List", ClusterListReturnsAt)

// CompositionDiffParams is what CompositionDiff takes.
type CompositionDiffParams struct {
	ValOf[CompositionDiffParams] `json:"-"`
	Desired                      Val[map[string]any] `json:"desired,omitzero"`
	Live                         Val[any]            `json:"live,omitzero"`
	// sets are dotted paths of lists whose order means nothing.
	Sets Val[[]string] `json:"sets,omitzero"`
}

// CompositionDiffParamsRef reads a CompositionDiffParams through its fields.
type CompositionDiffParamsRef struct{ Ref[CompositionDiffParams] }

// CompositionDiffParamsAt reads r through its fields.
func CompositionDiffParamsAt(r Ref[CompositionDiffParams]) CompositionDiffParamsRef {
	return CompositionDiffParamsRef{r}
}

func (r CompositionDiffParamsRef) Desired() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "desired")
}

func (r CompositionDiffParamsRef) Live() Ref[any] { return Child[any](r.Ref, "live") }

func (r CompositionDiffParamsRef) Sets() Ref[[]string] { return Child[[]string](r.Ref, "sets") }

// CompositionDiffReturns is what CompositionDiff returns.
type CompositionDiffReturns struct {
	ValOf[CompositionDiffReturns] `json:"-"`
	Fields                        Val[[]string] `json:"fields,omitzero"`
}

// CompositionDiffReturnsRef reads a CompositionDiffReturns through its fields.
type CompositionDiffReturnsRef struct{ Ref[CompositionDiffReturns] }

// CompositionDiffReturnsAt reads r through its fields.
func CompositionDiffReturnsAt(r Ref[CompositionDiffReturns]) CompositionDiffReturnsRef {
	return CompositionDiffReturnsRef{r}
}

func (r CompositionDiffReturnsRef) Fields() Ref[[]string] { return Child[[]string](r.Ref, "fields") }

// CompositionDiff is the action composition.#Diff of vela/composition.
var CompositionDiff = NewAction[CompositionDiffParams, CompositionDiffReturns, CompositionDiffReturnsRef]("vela/composition", "composition.#Diff", CompositionDiffReturnsAt)

// CompositionRecordParamsReplaces is generated.
type CompositionRecordParamsReplaces struct {
	ValOf[CompositionRecordParamsReplaces] `json:"-"`
	Kind                                   Val[string]         `json:"kind,omitzero"`
	Id                                     Val[map[string]any] `json:"id,omitzero"`
}

// CompositionRecordParamsReplacesRef reads a CompositionRecordParamsReplaces through its fields.
type CompositionRecordParamsReplacesRef struct {
	Ref[CompositionRecordParamsReplaces]
}

// CompositionRecordParamsReplacesAt reads r through its fields.
func CompositionRecordParamsReplacesAt(r Ref[CompositionRecordParamsReplaces]) CompositionRecordParamsReplacesRef {
	return CompositionRecordParamsReplacesRef{r}
}

func (r CompositionRecordParamsReplacesRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r CompositionRecordParamsReplacesRef) Id() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "id")
}

// CompositionRecordParams is what CompositionRecord takes.
type CompositionRecordParams struct {
	ValOf[CompositionRecordParams] `json:"-"`
	Kind                           Val[string]         `json:"kind,omitzero"`
	Id                             Val[map[string]any] `json:"id,omitzero"`
	Fields                         Val[map[string]any] `json:"fields,omitzero"`
	// at is where the object is read from, and desired what this placement asked it to be: placements recording one object with different desired values conflict.
	At      Val[string]         `json:"at,omitzero"`
	Desired Val[map[string]any] `json:"desired,omitzero"`
	// secret is written before the record is kept, and its values may then appear in no record, output or dispatched object.
	Secret Val[any] `json:"secret,omitzero"`
	// replaces is a record dropped as this one is kept, such as the operation that made the object.
	Replaces Val[CompositionRecordParamsReplaces] `json:"replaces,omitzero"`
}

// CompositionRecordParamsRef reads a CompositionRecordParams through its fields.
type CompositionRecordParamsRef struct{ Ref[CompositionRecordParams] }

// CompositionRecordParamsAt reads r through its fields.
func CompositionRecordParamsAt(r Ref[CompositionRecordParams]) CompositionRecordParamsRef {
	return CompositionRecordParamsRef{r}
}

func (r CompositionRecordParamsRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r CompositionRecordParamsRef) Id() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "id")
}

func (r CompositionRecordParamsRef) Fields() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "fields")
}

func (r CompositionRecordParamsRef) At() Ref[string] { return Child[string](r.Ref, "at") }

func (r CompositionRecordParamsRef) Desired() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "desired")
}

func (r CompositionRecordParamsRef) Secret() Ref[any] { return Child[any](r.Ref, "secret") }

func (r CompositionRecordParamsRef) Replaces() CompositionRecordParamsReplacesRef {
	return CompositionRecordParamsReplacesAt(Child[CompositionRecordParamsReplaces](r.Ref, "replaces"))
}

// CompositionRecordReturns is what CompositionRecord returns.
type CompositionRecordReturns struct {
	ValOf[CompositionRecordReturns] `json:"-"`
}

// CompositionRecordReturnsRef reads a CompositionRecordReturns through its fields.
type CompositionRecordReturnsRef struct{ Ref[CompositionRecordReturns] }

// CompositionRecordReturnsAt reads r through its fields.
func CompositionRecordReturnsAt(r Ref[CompositionRecordReturns]) CompositionRecordReturnsRef {
	return CompositionRecordReturnsRef{r}
}

// CompositionRecord is the action composition.#Record of vela/composition.
var CompositionRecord = NewAction[CompositionRecordParams, CompositionRecordReturns, CompositionRecordReturnsRef]("vela/composition", "composition.#Record", CompositionRecordReturnsAt)

// CompositionForgetParams is what CompositionForget takes.
type CompositionForgetParams struct {
	ValOf[CompositionForgetParams] `json:"-"`
	Kind                           Val[string]         `json:"kind,omitzero"`
	Id                             Val[map[string]any] `json:"id,omitzero"`
}

// CompositionForgetParamsRef reads a CompositionForgetParams through its fields.
type CompositionForgetParamsRef struct{ Ref[CompositionForgetParams] }

// CompositionForgetParamsAt reads r through its fields.
func CompositionForgetParamsAt(r Ref[CompositionForgetParams]) CompositionForgetParamsRef {
	return CompositionForgetParamsRef{r}
}

func (r CompositionForgetParamsRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r CompositionForgetParamsRef) Id() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "id")
}

// CompositionForgetReturns is what CompositionForget returns.
type CompositionForgetReturns struct {
	ValOf[CompositionForgetReturns] `json:"-"`
}

// CompositionForgetReturnsRef reads a CompositionForgetReturns through its fields.
type CompositionForgetReturnsRef struct{ Ref[CompositionForgetReturns] }

// CompositionForgetReturnsAt reads r through its fields.
func CompositionForgetReturnsAt(r Ref[CompositionForgetReturns]) CompositionForgetReturnsRef {
	return CompositionForgetReturnsRef{r}
}

// CompositionForget is the action composition.#Forget of vela/composition.
var CompositionForget = NewAction[CompositionForgetParams, CompositionForgetReturns, CompositionForgetReturnsRef]("vela/composition", "composition.#Forget", CompositionForgetReturnsAt)

// CompositionWriteSecretParams is what CompositionWriteSecret takes.
type CompositionWriteSecretParams struct {
	ValOf[CompositionWriteSecretParams] `json:"-"`
}

// CompositionWriteSecretParamsRef reads a CompositionWriteSecretParams through its fields.
type CompositionWriteSecretParamsRef struct {
	Ref[CompositionWriteSecretParams]
}

// CompositionWriteSecretParamsAt reads r through its fields.
func CompositionWriteSecretParamsAt(r Ref[CompositionWriteSecretParams]) CompositionWriteSecretParamsRef {
	return CompositionWriteSecretParamsRef{r}
}

// CompositionWriteSecretReturns is what CompositionWriteSecret returns.
type CompositionWriteSecretReturns struct {
	ValOf[CompositionWriteSecretReturns] `json:"-"`
}

// CompositionWriteSecretReturnsRef reads a CompositionWriteSecretReturns through its fields.
type CompositionWriteSecretReturnsRef struct {
	Ref[CompositionWriteSecretReturns]
}

// CompositionWriteSecretReturnsAt reads r through its fields.
func CompositionWriteSecretReturnsAt(r Ref[CompositionWriteSecretReturns]) CompositionWriteSecretReturnsRef {
	return CompositionWriteSecretReturnsRef{r}
}

// CompositionWriteSecret is the action composition.#WriteSecret of vela/composition.
var CompositionWriteSecret = NewAction[CompositionWriteSecretParams, CompositionWriteSecretReturns, CompositionWriteSecretReturnsRef]("vela/composition", "composition.#WriteSecret", CompositionWriteSecretReturnsAt)

// CompositionClaimParams is what CompositionClaim takes.
type CompositionClaimParams struct {
	ValOf[CompositionClaimParams] `json:"-"`
	Kind                          Val[string]         `json:"kind,omitzero"`
	At                            Val[string]         `json:"at,omitzero"`
	Desired                       Val[map[string]any] `json:"desired,omitzero"`
}

// CompositionClaimParamsRef reads a CompositionClaimParams through its fields.
type CompositionClaimParamsRef struct{ Ref[CompositionClaimParams] }

// CompositionClaimParamsAt reads r through its fields.
func CompositionClaimParamsAt(r Ref[CompositionClaimParams]) CompositionClaimParamsRef {
	return CompositionClaimParamsRef{r}
}

func (r CompositionClaimParamsRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r CompositionClaimParamsRef) At() Ref[string] { return Child[string](r.Ref, "at") }

func (r CompositionClaimParamsRef) Desired() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "desired")
}

// CompositionClaimReturns is what CompositionClaim returns.
type CompositionClaimReturns struct {
	ValOf[CompositionClaimReturns] `json:"-"`
	Ok                             Val[bool] `json:"ok,omitzero"`
}

// CompositionClaimReturnsRef reads a CompositionClaimReturns through its fields.
type CompositionClaimReturnsRef struct{ Ref[CompositionClaimReturns] }

// CompositionClaimReturnsAt reads r through its fields.
func CompositionClaimReturnsAt(r Ref[CompositionClaimReturns]) CompositionClaimReturnsRef {
	return CompositionClaimReturnsRef{r}
}

func (r CompositionClaimReturnsRef) Ok() Ref[bool] { return Child[bool](r.Ref, "ok") }

// CompositionClaim is the action composition.#Claim of vela/composition.
var CompositionClaim = NewAction[CompositionClaimParams, CompositionClaimReturns, CompositionClaimReturnsRef]("vela/composition", "composition.#Claim", CompositionClaimReturnsAt)

// CompositionComponentParamsOutputs is generated.
type CompositionComponentParamsOutputs struct {
	ValOf[CompositionComponentParamsOutputs] `json:"-"`
	Name                                     Val[string] `json:"name,omitzero"`
	ValueFrom                                Val[string] `json:"valueFrom,omitzero"`
}

// CompositionComponentParamsOutputsRef reads a CompositionComponentParamsOutputs through its fields.
type CompositionComponentParamsOutputsRef struct {
	Ref[CompositionComponentParamsOutputs]
}

// CompositionComponentParamsOutputsAt reads r through its fields.
func CompositionComponentParamsOutputsAt(r Ref[CompositionComponentParamsOutputs]) CompositionComponentParamsOutputsRef {
	return CompositionComponentParamsOutputsRef{r}
}

func (r CompositionComponentParamsOutputsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r CompositionComponentParamsOutputsRef) ValueFrom() Ref[string] {
	return Child[string](r.Ref, "valueFrom")
}

// CompositionComponentParams is what CompositionComponent takes.
type CompositionComponentParams struct {
	ValOf[CompositionComponentParams] `json:"-"`
	Name                              Val[string]         `json:"name,omitzero"`
	Type                              Val[string]         `json:"type,omitzero"`
	Properties                        Val[map[string]any] `json:"properties,omitzero"`
	// outputs names what a plain component passes on, each read from its live objects as an Application component's outputs are.
	Outputs Val[[]CompositionComponentParamsOutputs] `json:"outputs,omitzero"`
}

// CompositionComponentParamsRef reads a CompositionComponentParams through its fields.
type CompositionComponentParamsRef struct {
	Ref[CompositionComponentParams]
}

// CompositionComponentParamsAt reads r through its fields.
func CompositionComponentParamsAt(r Ref[CompositionComponentParams]) CompositionComponentParamsRef {
	return CompositionComponentParamsRef{r}
}

func (r CompositionComponentParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r CompositionComponentParamsRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r CompositionComponentParamsRef) Properties() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "properties")
}

func (r CompositionComponentParamsRef) Outputs() Ref[[]CompositionComponentParamsOutputs] {
	return Child[[]CompositionComponentParamsOutputs](r.Ref, "outputs")
}

// CompositionComponentReturns is what CompositionComponent returns.
type CompositionComponentReturns struct {
	ValOf[CompositionComponentReturns] `json:"-"`
	Settled                            Val[bool]           `json:"settled,omitzero"`
	Healthy                            Val[bool]           `json:"healthy,omitzero"`
	Failed                             Val[bool]           `json:"failed,omitzero"`
	Outputs                            Val[map[string]any] `json:"outputs,omitzero"`
	Errs                               Val[[]string]       `json:"errs,omitzero"`
}

// CompositionComponentReturnsRef reads a CompositionComponentReturns through its fields.
type CompositionComponentReturnsRef struct {
	Ref[CompositionComponentReturns]
}

// CompositionComponentReturnsAt reads r through its fields.
func CompositionComponentReturnsAt(r Ref[CompositionComponentReturns]) CompositionComponentReturnsRef {
	return CompositionComponentReturnsRef{r}
}

func (r CompositionComponentReturnsRef) Settled() Ref[bool] { return Child[bool](r.Ref, "settled") }

func (r CompositionComponentReturnsRef) Healthy() Ref[bool] { return Child[bool](r.Ref, "healthy") }

func (r CompositionComponentReturnsRef) Failed() Ref[bool] { return Child[bool](r.Ref, "failed") }

func (r CompositionComponentReturnsRef) Outputs() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "outputs")
}

func (r CompositionComponentReturnsRef) Errs() Ref[[]string] { return Child[[]string](r.Ref, "errs") }

// CompositionComponent is the action composition.#Component of vela/composition.
var CompositionComponent = NewAction[CompositionComponentParams, CompositionComponentReturns, CompositionComponentReturnsRef]("vela/composition", "composition.#Component", CompositionComponentReturnsAt)

// CompositionWaitParams is what CompositionWait takes.
type CompositionWaitParams struct {
	ValOf[CompositionWaitParams] `json:"-"`
	Continue                     Val[bool]   `json:"continue,omitzero"`
	Message                      Val[string] `json:"message,omitzero"`
}

// CompositionWaitParamsRef reads a CompositionWaitParams through its fields.
type CompositionWaitParamsRef struct{ Ref[CompositionWaitParams] }

// CompositionWaitParamsAt reads r through its fields.
func CompositionWaitParamsAt(r Ref[CompositionWaitParams]) CompositionWaitParamsRef {
	return CompositionWaitParamsRef{r}
}

func (r CompositionWaitParamsRef) Continue() Ref[bool] { return Child[bool](r.Ref, "continue") }

func (r CompositionWaitParamsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// CompositionWaitReturns is what CompositionWait returns.
type CompositionWaitReturns struct {
	ValOf[CompositionWaitReturns] `json:"-"`
}

// CompositionWaitReturnsRef reads a CompositionWaitReturns through its fields.
type CompositionWaitReturnsRef struct{ Ref[CompositionWaitReturns] }

// CompositionWaitReturnsAt reads r through its fields.
func CompositionWaitReturnsAt(r Ref[CompositionWaitReturns]) CompositionWaitReturnsRef {
	return CompositionWaitReturnsRef{r}
}

// CompositionWait is the action composition.#Wait of vela/composition.
var CompositionWait = NewAction[CompositionWaitParams, CompositionWaitReturns, CompositionWaitReturnsRef]("vela/composition", "composition.#Wait", CompositionWaitReturnsAt)

// ConfigGetParams is what ConfigGet takes.
type ConfigGetParams struct {
	ValOf[ConfigGetParams] `json:"-"`
	// Name of the Config
	Name Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to the namespace of the Application this is called for
	Namespace Val[string] `json:"namespace,omitzero"`
}

// ConfigGetParamsRef reads a ConfigGetParams through its fields.
type ConfigGetParamsRef struct{ Ref[ConfigGetParams] }

// ConfigGetParamsAt reads r through its fields.
func ConfigGetParamsAt(r Ref[ConfigGetParams]) ConfigGetParamsRef { return ConfigGetParamsRef{r} }

func (r ConfigGetParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigGetParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// ConfigGetReturns is what ConfigGet returns.
type ConfigGetReturns struct {
	ValOf[ConfigGetReturns] `json:"-"`
	// Whether the Config exists. Every other field is empty when it does not
	Found Val[bool] `json:"found,omitzero"`
	// Why the controller could not render it, when the phase is Error
	Message Val[string] `json:"message,omitzero"`
	// Reference to the Secret that holds it. Absent until the phase is Available
	Output Val[any] `json:"output,omitzero"`
	// References to the other objects its template rendered, by the names the template gave them
	Outputs Val[map[string]any] `json:"outputs,omitzero"`
}

// ConfigGetReturnsRef reads a ConfigGetReturns through its fields.
type ConfigGetReturnsRef struct{ Ref[ConfigGetReturns] }

// ConfigGetReturnsAt reads r through its fields.
func ConfigGetReturnsAt(r Ref[ConfigGetReturns]) ConfigGetReturnsRef { return ConfigGetReturnsRef{r} }

func (r ConfigGetReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r ConfigGetReturnsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

func (r ConfigGetReturnsRef) Output() Ref[any] { return Child[any](r.Ref, "output") }

func (r ConfigGetReturnsRef) Outputs() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "outputs")
}

// ConfigGet is the action config.#Get of vela/config.
var ConfigGet = NewAction[ConfigGetParams, ConfigGetReturns, ConfigGetReturnsRef]("vela/config", "config.#Get", ConfigGetReturnsAt)

// ConfigListParams is what ConfigList takes.
type ConfigListParams struct {
	ValOf[ConfigListParams] `json:"-"`
	// Namespace to list. Defaults to the namespace of the Application this is called for
	Namespace Val[string] `json:"namespace,omitzero"`
	// Only the Configs of this template, as name or namespace/name. The namespace defaults to vela-system
	Template Val[string] `json:"template,omitzero"`
}

// ConfigListParamsRef reads a ConfigListParams through its fields.
type ConfigListParamsRef struct{ Ref[ConfigListParams] }

// ConfigListParamsAt reads r through its fields.
func ConfigListParamsAt(r Ref[ConfigListParams]) ConfigListParamsRef { return ConfigListParamsRef{r} }

func (r ConfigListParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r ConfigListParamsRef) Template() Ref[string] { return Child[string](r.Ref, "template") }

// ConfigListReturnsConfigs is generated.
type ConfigListReturnsConfigs struct {
	ValOf[ConfigListReturnsConfigs] `json:"-"`
	// The Config is sensitive, so its properties are left out
	Sensitive Val[bool] `json:"sensitive,omitzero"`
}

// ConfigListReturnsConfigsRef reads a ConfigListReturnsConfigs through its fields.
type ConfigListReturnsConfigsRef struct{ Ref[ConfigListReturnsConfigs] }

// ConfigListReturnsConfigsAt reads r through its fields.
func ConfigListReturnsConfigsAt(r Ref[ConfigListReturnsConfigs]) ConfigListReturnsConfigsRef {
	return ConfigListReturnsConfigsRef{r}
}

func (r ConfigListReturnsConfigsRef) Sensitive() Ref[bool] { return Child[bool](r.Ref, "sensitive") }

// ConfigListReturns is what ConfigList returns.
type ConfigListReturns struct {
	ValOf[ConfigListReturns] `json:"-"`
	Configs                  Val[[]ConfigListReturnsConfigs] `json:"configs,omitzero"`
}

// ConfigListReturnsRef reads a ConfigListReturns through its fields.
type ConfigListReturnsRef struct{ Ref[ConfigListReturns] }

// ConfigListReturnsAt reads r through its fields.
func ConfigListReturnsAt(r Ref[ConfigListReturns]) ConfigListReturnsRef {
	return ConfigListReturnsRef{r}
}

func (r ConfigListReturnsRef) Configs() Ref[[]ConfigListReturnsConfigs] {
	return Child[[]ConfigListReturnsConfigs](r.Ref, "configs")
}

// ConfigList is the action config.#List of vela/config.
var ConfigList = NewAction[ConfigListParams, ConfigListReturns, ConfigListReturnsRef]("vela/config", "config.#List", ConfigListReturnsAt)

// ConfigTemplateParams is what ConfigTemplate takes.
type ConfigTemplateParams struct {
	ValOf[ConfigTemplateParams] `json:"-"`
	// Name of the ConfigTemplate
	Name Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to vela-system
	Namespace Val[string] `json:"namespace,omitzero"`
}

// ConfigTemplateParamsRef reads a ConfigTemplateParams through its fields.
type ConfigTemplateParamsRef struct{ Ref[ConfigTemplateParams] }

// ConfigTemplateParamsAt reads r through its fields.
func ConfigTemplateParamsAt(r Ref[ConfigTemplateParams]) ConfigTemplateParamsRef {
	return ConfigTemplateParamsRef{r}
}

func (r ConfigTemplateParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigTemplateParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// ConfigTemplateReturns is what ConfigTemplate returns.
type ConfigTemplateReturns struct {
	ValOf[ConfigTemplateReturns] `json:"-"`
	// Whether the template exists. Every other field is empty when it does not
	Found Val[bool] `json:"found,omitzero"`
	// Why the controller could not read it, when the phase is Error
	Message Val[string] `json:"message,omitzero"`
	// OpenAPI schema of the properties. Absent until the phase is Available
	Schema Val[map[string]any] `json:"schema,omitzero"`
}

// ConfigTemplateReturnsRef reads a ConfigTemplateReturns through its fields.
type ConfigTemplateReturnsRef struct{ Ref[ConfigTemplateReturns] }

// ConfigTemplateReturnsAt reads r through its fields.
func ConfigTemplateReturnsAt(r Ref[ConfigTemplateReturns]) ConfigTemplateReturnsRef {
	return ConfigTemplateReturnsRef{r}
}

func (r ConfigTemplateReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r ConfigTemplateReturnsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

func (r ConfigTemplateReturnsRef) Schema() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "schema")
}

// ConfigTemplate is the action config.#Template of vela/config.
var ConfigTemplate = NewAction[ConfigTemplateParams, ConfigTemplateReturns, ConfigTemplateReturnsRef]("vela/config", "config.#Template", ConfigTemplateReturnsAt)

// ConfigTemplatesParams is what ConfigTemplates takes.
type ConfigTemplatesParams struct {
	ValOf[ConfigTemplatesParams] `json:"-"`
	// Namespace to list. Defaults to vela-system
	Namespace Val[string] `json:"namespace,omitzero"`
}

// ConfigTemplatesParamsRef reads a ConfigTemplatesParams through its fields.
type ConfigTemplatesParamsRef struct{ Ref[ConfigTemplatesParams] }

// ConfigTemplatesParamsAt reads r through its fields.
func ConfigTemplatesParamsAt(r Ref[ConfigTemplatesParams]) ConfigTemplatesParamsRef {
	return ConfigTemplatesParamsRef{r}
}

func (r ConfigTemplatesParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// ConfigTemplatesReturns is what ConfigTemplates returns.
type ConfigTemplatesReturns struct {
	ValOf[ConfigTemplatesReturns] `json:"-"`
	Templates                     Val[[]any] `json:"templates,omitzero"`
}

// ConfigTemplatesReturnsRef reads a ConfigTemplatesReturns through its fields.
type ConfigTemplatesReturnsRef struct{ Ref[ConfigTemplatesReturns] }

// ConfigTemplatesReturnsAt reads r through its fields.
func ConfigTemplatesReturnsAt(r Ref[ConfigTemplatesReturns]) ConfigTemplatesReturnsRef {
	return ConfigTemplatesReturnsRef{r}
}

func (r ConfigTemplatesReturnsRef) Templates() Ref[[]any] { return Child[[]any](r.Ref, "templates") }

// ConfigTemplates is the action config.#Templates of vela/config.
var ConfigTemplates = NewAction[ConfigTemplatesParams, ConfigTemplatesReturns, ConfigTemplatesReturnsRef]("vela/config", "config.#Templates", ConfigTemplatesReturnsAt)

// ConfigCreateConfigParams is what ConfigCreateConfig takes.
type ConfigCreateConfigParams struct {
	ValOf[ConfigCreateConfigParams] `json:"-"`
	Name                            Val[string]         `json:"name,omitzero"`
	Namespace                       Val[string]         `json:"namespace,omitzero"`
	Template                        Val[string]         `json:"template,omitzero"`
	Config                          Val[map[string]any] `json:"config,omitzero"`
}

// ConfigCreateConfigParamsRef reads a ConfigCreateConfigParams through its fields.
type ConfigCreateConfigParamsRef struct{ Ref[ConfigCreateConfigParams] }

// ConfigCreateConfigParamsAt reads r through its fields.
func ConfigCreateConfigParamsAt(r Ref[ConfigCreateConfigParams]) ConfigCreateConfigParamsRef {
	return ConfigCreateConfigParamsRef{r}
}

func (r ConfigCreateConfigParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigCreateConfigParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r ConfigCreateConfigParamsRef) Template() Ref[string] { return Child[string](r.Ref, "template") }

func (r ConfigCreateConfigParamsRef) Config() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "config")
}

// ConfigCreateConfigReturns is what ConfigCreateConfig returns.
type ConfigCreateConfigReturns struct {
	ValOf[ConfigCreateConfigReturns] `json:"-"`
}

// ConfigCreateConfigReturnsRef reads a ConfigCreateConfigReturns through its fields.
type ConfigCreateConfigReturnsRef struct{ Ref[ConfigCreateConfigReturns] }

// ConfigCreateConfigReturnsAt reads r through its fields.
func ConfigCreateConfigReturnsAt(r Ref[ConfigCreateConfigReturns]) ConfigCreateConfigReturnsRef {
	return ConfigCreateConfigReturnsRef{r}
}

// ConfigCreateConfig is the action config.#CreateConfig of vela/config.
var ConfigCreateConfig = NewAction[ConfigCreateConfigParams, ConfigCreateConfigReturns, ConfigCreateConfigReturnsRef]("vela/config", "config.#CreateConfig", ConfigCreateConfigReturnsAt)

// ConfigDeleteConfigParams is what ConfigDeleteConfig takes.
type ConfigDeleteConfigParams struct {
	ValOf[ConfigDeleteConfigParams] `json:"-"`
	Name                            Val[string] `json:"name,omitzero"`
	Namespace                       Val[string] `json:"namespace,omitzero"`
}

// ConfigDeleteConfigParamsRef reads a ConfigDeleteConfigParams through its fields.
type ConfigDeleteConfigParamsRef struct{ Ref[ConfigDeleteConfigParams] }

// ConfigDeleteConfigParamsAt reads r through its fields.
func ConfigDeleteConfigParamsAt(r Ref[ConfigDeleteConfigParams]) ConfigDeleteConfigParamsRef {
	return ConfigDeleteConfigParamsRef{r}
}

func (r ConfigDeleteConfigParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigDeleteConfigParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// ConfigDeleteConfigReturns is what ConfigDeleteConfig returns.
type ConfigDeleteConfigReturns struct {
	ValOf[ConfigDeleteConfigReturns] `json:"-"`
}

// ConfigDeleteConfigReturnsRef reads a ConfigDeleteConfigReturns through its fields.
type ConfigDeleteConfigReturnsRef struct{ Ref[ConfigDeleteConfigReturns] }

// ConfigDeleteConfigReturnsAt reads r through its fields.
func ConfigDeleteConfigReturnsAt(r Ref[ConfigDeleteConfigReturns]) ConfigDeleteConfigReturnsRef {
	return ConfigDeleteConfigReturnsRef{r}
}

// ConfigDeleteConfig is the action config.#DeleteConfig of vela/config.
var ConfigDeleteConfig = NewAction[ConfigDeleteConfigParams, ConfigDeleteConfigReturns, ConfigDeleteConfigReturnsRef]("vela/config", "config.#DeleteConfig", ConfigDeleteConfigReturnsAt)

// ConfigReadConfigParams is what ConfigReadConfig takes.
type ConfigReadConfigParams struct {
	ValOf[ConfigReadConfigParams] `json:"-"`
	Name                          Val[string] `json:"name,omitzero"`
	Namespace                     Val[string] `json:"namespace,omitzero"`
}

// ConfigReadConfigParamsRef reads a ConfigReadConfigParams through its fields.
type ConfigReadConfigParamsRef struct{ Ref[ConfigReadConfigParams] }

// ConfigReadConfigParamsAt reads r through its fields.
func ConfigReadConfigParamsAt(r Ref[ConfigReadConfigParams]) ConfigReadConfigParamsRef {
	return ConfigReadConfigParamsRef{r}
}

func (r ConfigReadConfigParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigReadConfigParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// ConfigReadConfigReturns is what ConfigReadConfig returns.
type ConfigReadConfigReturns struct {
	ValOf[ConfigReadConfigReturns] `json:"-"`
	Config                         Val[map[string]any] `json:"config,omitzero"`
}

// ConfigReadConfigReturnsRef reads a ConfigReadConfigReturns through its fields.
type ConfigReadConfigReturnsRef struct{ Ref[ConfigReadConfigReturns] }

// ConfigReadConfigReturnsAt reads r through its fields.
func ConfigReadConfigReturnsAt(r Ref[ConfigReadConfigReturns]) ConfigReadConfigReturnsRef {
	return ConfigReadConfigReturnsRef{r}
}

func (r ConfigReadConfigReturnsRef) Config() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "config")
}

// ConfigReadConfig is the action config.#ReadConfig of vela/config.
var ConfigReadConfig = NewAction[ConfigReadConfigParams, ConfigReadConfigReturns, ConfigReadConfigReturnsRef]("vela/config", "config.#ReadConfig", ConfigReadConfigReturnsAt)

// ConfigListConfigParams is what ConfigListConfig takes.
type ConfigListConfigParams struct {
	ValOf[ConfigListConfigParams] `json:"-"`
	// Must query with the template
	Template  Val[string] `json:"template,omitzero"`
	Namespace Val[string] `json:"namespace,omitzero"`
}

// ConfigListConfigParamsRef reads a ConfigListConfigParams through its fields.
type ConfigListConfigParamsRef struct{ Ref[ConfigListConfigParams] }

// ConfigListConfigParamsAt reads r through its fields.
func ConfigListConfigParamsAt(r Ref[ConfigListConfigParams]) ConfigListConfigParamsRef {
	return ConfigListConfigParamsRef{r}
}

func (r ConfigListConfigParamsRef) Template() Ref[string] { return Child[string](r.Ref, "template") }

func (r ConfigListConfigParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// ConfigListConfigReturns is what ConfigListConfig returns.
type ConfigListConfigReturns struct {
	ValOf[ConfigListConfigReturns] `json:"-"`
	Configs                        Val[[]map[string]any] `json:"configs,omitzero"`
}

// ConfigListConfigReturnsRef reads a ConfigListConfigReturns through its fields.
type ConfigListConfigReturnsRef struct{ Ref[ConfigListConfigReturns] }

// ConfigListConfigReturnsAt reads r through its fields.
func ConfigListConfigReturnsAt(r Ref[ConfigListConfigReturns]) ConfigListConfigReturnsRef {
	return ConfigListConfigReturnsRef{r}
}

func (r ConfigListConfigReturnsRef) Configs() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "configs")
}

// ConfigListConfig is the action config.#ListConfig of vela/config.
var ConfigListConfig = NewAction[ConfigListConfigParams, ConfigListConfigReturns, ConfigListConfigReturnsRef]("vela/config", "config.#ListConfig", ConfigListConfigReturnsAt)

// CrateRenderParamsRuntimeClusters is generated.
type CrateRenderParamsRuntimeClusters struct {
	ValOf[CrateRenderParamsRuntimeClusters] `json:"-"`
	Clusters                                Val[[]string]          `json:"clusters,omitzero"`
	ClusterLabelSelector                    Val[map[string]string] `json:"clusterLabelSelector,omitzero"`
	AllowEmpty                              Val[bool]              `json:"allowEmpty,omitzero"`
}

// CrateRenderParamsRuntimeClustersRef reads a CrateRenderParamsRuntimeClusters through its fields.
type CrateRenderParamsRuntimeClustersRef struct {
	Ref[CrateRenderParamsRuntimeClusters]
}

// CrateRenderParamsRuntimeClustersAt reads r through its fields.
func CrateRenderParamsRuntimeClustersAt(r Ref[CrateRenderParamsRuntimeClusters]) CrateRenderParamsRuntimeClustersRef {
	return CrateRenderParamsRuntimeClustersRef{r}
}

func (r CrateRenderParamsRuntimeClustersRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

func (r CrateRenderParamsRuntimeClustersRef) ClusterLabelSelector() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "clusterLabelSelector")
}

func (r CrateRenderParamsRuntimeClustersRef) AllowEmpty() Ref[bool] {
	return Child[bool](r.Ref, "allowEmpty")
}

// CrateRenderParamsPlacement is generated.
type CrateRenderParamsPlacement struct {
	ValOf[CrateRenderParamsPlacement] `json:"-"`
	Clusters                          Val[[]string]          `json:"clusters,omitzero"`
	ClusterLabelSelector              Val[map[string]string] `json:"clusterLabelSelector,omitzero"`
	AllowEmpty                        Val[bool]              `json:"allowEmpty,omitzero"`
}

// CrateRenderParamsPlacementRef reads a CrateRenderParamsPlacement through its fields.
type CrateRenderParamsPlacementRef struct {
	Ref[CrateRenderParamsPlacement]
}

// CrateRenderParamsPlacementAt reads r through its fields.
func CrateRenderParamsPlacementAt(r Ref[CrateRenderParamsPlacement]) CrateRenderParamsPlacementRef {
	return CrateRenderParamsPlacementRef{r}
}

func (r CrateRenderParamsPlacementRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

func (r CrateRenderParamsPlacementRef) ClusterLabelSelector() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "clusterLabelSelector")
}

func (r CrateRenderParamsPlacementRef) AllowEmpty() Ref[bool] {
	return Child[bool](r.Ref, "allowEmpty")
}

// CrateRenderParams is what CrateRender takes.
type CrateRenderParams struct {
	ValOf[CrateRenderParams] `json:"-"`
	Crate                    Val[string]                           `json:"crate,omitzero"`
	Registry                 Val[string]                           `json:"registry,omitzero"`
	Namespace                Val[string]                           `json:"namespace,omitzero"`
	Version                  Val[string]                           `json:"version,omitzero"`
	RuntimeClusters          Val[CrateRenderParamsRuntimeClusters] `json:"runtimeClusters,omitzero"`
	// placement is 1.12.0-alpha.3's spelling of runtimeClusters, read until v1.13.
	Placement  Val[CrateRenderParamsPlacement] `json:"placement,omitzero"`
	Parameters Val[map[string]any]             `json:"parameters,omitzero"`
	OnlyLines  Val[[]string]                   `json:"onlyLines,omitzero"`
	SkipLines  Val[[]string]                   `json:"skipLines,omitzero"`
	// lines is refused, naming onlyLines and skipLines.
	Lines           Val[map[string]bool]   `json:"lines,omitzero"`
	DeprecatedLines Val[map[string]string] `json:"deprecatedLines,omitzero"`
	Auxiliary       Val[bool]              `json:"auxiliary,omitzero"`
}

// CrateRenderParamsRef reads a CrateRenderParams through its fields.
type CrateRenderParamsRef struct{ Ref[CrateRenderParams] }

// CrateRenderParamsAt reads r through its fields.
func CrateRenderParamsAt(r Ref[CrateRenderParams]) CrateRenderParamsRef {
	return CrateRenderParamsRef{r}
}

func (r CrateRenderParamsRef) Crate() Ref[string] { return Child[string](r.Ref, "crate") }

func (r CrateRenderParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r CrateRenderParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r CrateRenderParamsRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

func (r CrateRenderParamsRef) RuntimeClusters() CrateRenderParamsRuntimeClustersRef {
	return CrateRenderParamsRuntimeClustersAt(Child[CrateRenderParamsRuntimeClusters](r.Ref, "runtimeClusters"))
}

func (r CrateRenderParamsRef) Placement() CrateRenderParamsPlacementRef {
	return CrateRenderParamsPlacementAt(Child[CrateRenderParamsPlacement](r.Ref, "placement"))
}

func (r CrateRenderParamsRef) Parameters() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "parameters")
}

func (r CrateRenderParamsRef) OnlyLines() Ref[[]string] { return Child[[]string](r.Ref, "onlyLines") }

func (r CrateRenderParamsRef) SkipLines() Ref[[]string] { return Child[[]string](r.Ref, "skipLines") }

func (r CrateRenderParamsRef) Lines() Ref[map[string]bool] {
	return Child[map[string]bool](r.Ref, "lines")
}

func (r CrateRenderParamsRef) DeprecatedLines() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "deprecatedLines")
}

func (r CrateRenderParamsRef) Auxiliary() Ref[bool] { return Child[bool](r.Ref, "auxiliary") }

// CrateRenderReturns is what CrateRender returns.
type CrateRenderReturns struct {
	ValOf[CrateRenderReturns] `json:"-"`
	Application               Val[map[string]any]   `json:"application,omitzero"`
	Bootstrap                 Val[[]map[string]any] `json:"bootstrap,omitzero"`
}

// CrateRenderReturnsRef reads a CrateRenderReturns through its fields.
type CrateRenderReturnsRef struct{ Ref[CrateRenderReturns] }

// CrateRenderReturnsAt reads r through its fields.
func CrateRenderReturnsAt(r Ref[CrateRenderReturns]) CrateRenderReturnsRef {
	return CrateRenderReturnsRef{r}
}

func (r CrateRenderReturnsRef) Application() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "application")
}

func (r CrateRenderReturnsRef) Bootstrap() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "bootstrap")
}

// CrateRender is the action crate.#Render of vela/crate.
var CrateRender = NewAction[CrateRenderParams, CrateRenderReturns, CrateRenderReturnsRef]("vela/crate", "crate.#Render", CrateRenderReturnsAt)

// EmailSendEmailParamsFrom is generated.
type EmailSendEmailParamsFrom struct {
	ValOf[EmailSendEmailParamsFrom] `json:"-"`
	// The address of the sender
	Address Val[string] `json:"address,omitzero"`
	// The alias of the sender
	Alias Val[string] `json:"alias,omitzero"`
	// The password of the sender
	Password Val[string] `json:"password,omitzero"`
	// The host of the sender server
	Host Val[string] `json:"host,omitzero"`
	// The port of the sender server
	Port Val[int] `json:"port,omitzero"`
}

// EmailSendEmailParamsFromRef reads a EmailSendEmailParamsFrom through its fields.
type EmailSendEmailParamsFromRef struct{ Ref[EmailSendEmailParamsFrom] }

// EmailSendEmailParamsFromAt reads r through its fields.
func EmailSendEmailParamsFromAt(r Ref[EmailSendEmailParamsFrom]) EmailSendEmailParamsFromRef {
	return EmailSendEmailParamsFromRef{r}
}

func (r EmailSendEmailParamsFromRef) Address() Ref[string] { return Child[string](r.Ref, "address") }

func (r EmailSendEmailParamsFromRef) Alias() Ref[string] { return Child[string](r.Ref, "alias") }

func (r EmailSendEmailParamsFromRef) Password() Ref[string] { return Child[string](r.Ref, "password") }

func (r EmailSendEmailParamsFromRef) Host() Ref[string] { return Child[string](r.Ref, "host") }

func (r EmailSendEmailParamsFromRef) Port() Ref[int] { return Child[int](r.Ref, "port") }

// EmailSendEmailParamsContent is generated.
type EmailSendEmailParamsContent struct {
	ValOf[EmailSendEmailParamsContent] `json:"-"`
	// The subject of the email
	Subject Val[string] `json:"subject,omitzero"`
	// The body of the email
	Body Val[string] `json:"body,omitzero"`
}

// EmailSendEmailParamsContentRef reads a EmailSendEmailParamsContent through its fields.
type EmailSendEmailParamsContentRef struct {
	Ref[EmailSendEmailParamsContent]
}

// EmailSendEmailParamsContentAt reads r through its fields.
func EmailSendEmailParamsContentAt(r Ref[EmailSendEmailParamsContent]) EmailSendEmailParamsContentRef {
	return EmailSendEmailParamsContentRef{r}
}

func (r EmailSendEmailParamsContentRef) Subject() Ref[string] { return Child[string](r.Ref, "subject") }

func (r EmailSendEmailParamsContentRef) Body() Ref[string] { return Child[string](r.Ref, "body") }

// EmailSendEmailParams is what EmailSendEmail takes.
type EmailSendEmailParams struct {
	ValOf[EmailSendEmailParams] `json:"-"`
	// The info of the sender
	From Val[EmailSendEmailParamsFrom] `json:"from,omitzero"`
	To   Val[[]string]                 `json:"to,omitzero"`
	// The content of the email
	Content Val[EmailSendEmailParamsContent] `json:"content,omitzero"`
}

// EmailSendEmailParamsRef reads a EmailSendEmailParams through its fields.
type EmailSendEmailParamsRef struct{ Ref[EmailSendEmailParams] }

// EmailSendEmailParamsAt reads r through its fields.
func EmailSendEmailParamsAt(r Ref[EmailSendEmailParams]) EmailSendEmailParamsRef {
	return EmailSendEmailParamsRef{r}
}

func (r EmailSendEmailParamsRef) From() EmailSendEmailParamsFromRef {
	return EmailSendEmailParamsFromAt(Child[EmailSendEmailParamsFrom](r.Ref, "from"))
}

func (r EmailSendEmailParamsRef) To() Ref[[]string] { return Child[[]string](r.Ref, "to") }

func (r EmailSendEmailParamsRef) Content() EmailSendEmailParamsContentRef {
	return EmailSendEmailParamsContentAt(Child[EmailSendEmailParamsContent](r.Ref, "content"))
}

// EmailSendEmailReturns is what EmailSendEmail returns.
type EmailSendEmailReturns struct {
	ValOf[EmailSendEmailReturns] `json:"-"`
}

// EmailSendEmailReturnsRef reads a EmailSendEmailReturns through its fields.
type EmailSendEmailReturnsRef struct{ Ref[EmailSendEmailReturns] }

// EmailSendEmailReturnsAt reads r through its fields.
func EmailSendEmailReturnsAt(r Ref[EmailSendEmailReturns]) EmailSendEmailReturnsRef {
	return EmailSendEmailReturnsRef{r}
}

// EmailSendEmail is the action email.#SendEmail of vela/email.
var EmailSendEmail = NewAction[EmailSendEmailParams, EmailSendEmailReturns, EmailSendEmailReturnsRef]("vela/email", "email.#SendEmail", EmailSendEmailReturnsAt)

// FleetGetClusterParams is what FleetGetCluster takes.
type FleetGetClusterParams struct {
	ValOf[FleetGetClusterParams] `json:"-"`
	Name                         Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// FleetGetClusterParamsRef reads a FleetGetClusterParams through its fields.
type FleetGetClusterParamsRef struct{ Ref[FleetGetClusterParams] }

// FleetGetClusterParamsAt reads r through its fields.
func FleetGetClusterParamsAt(r Ref[FleetGetClusterParams]) FleetGetClusterParamsRef {
	return FleetGetClusterParamsRef{r}
}

func (r FleetGetClusterParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetGetClusterParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// FleetGetClusterReturns is what FleetGetCluster returns.
type FleetGetClusterReturns struct {
	ValOf[FleetGetClusterReturns] `json:"-"`
	// The rest is empty where this is false.
	Found Val[bool] `json:"found,omitzero"`
}

// FleetGetClusterReturnsRef reads a FleetGetClusterReturns through its fields.
type FleetGetClusterReturnsRef struct{ Ref[FleetGetClusterReturns] }

// FleetGetClusterReturnsAt reads r through its fields.
func FleetGetClusterReturnsAt(r Ref[FleetGetClusterReturns]) FleetGetClusterReturnsRef {
	return FleetGetClusterReturnsRef{r}
}

func (r FleetGetClusterReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// FleetGetCluster is the action fleet.#GetCluster of vela/fleet.
var FleetGetCluster = NewAction[FleetGetClusterParams, FleetGetClusterReturns, FleetGetClusterReturnsRef]("vela/fleet", "fleet.#GetCluster", FleetGetClusterReturnsAt)

// FleetListClustersParams is what FleetListClusters takes.
type FleetListClustersParams struct {
	ValOf[FleetListClustersParams] `json:"-"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
	// All of them, if left out.
	Labels Val[map[string]string] `json:"labels,omitzero"`
}

// FleetListClustersParamsRef reads a FleetListClustersParams through its fields.
type FleetListClustersParamsRef struct{ Ref[FleetListClustersParams] }

// FleetListClustersParamsAt reads r through its fields.
func FleetListClustersParamsAt(r Ref[FleetListClustersParams]) FleetListClustersParamsRef {
	return FleetListClustersParamsRef{r}
}

func (r FleetListClustersParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r FleetListClustersParamsRef) Labels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "labels")
}

// FleetListClustersReturns is what FleetListClusters returns.
type FleetListClustersReturns struct {
	ValOf[FleetListClustersReturns] `json:"-"`
	Clusters                        Val[[]any] `json:"clusters,omitzero"`
}

// FleetListClustersReturnsRef reads a FleetListClustersReturns through its fields.
type FleetListClustersReturnsRef struct{ Ref[FleetListClustersReturns] }

// FleetListClustersReturnsAt reads r through its fields.
func FleetListClustersReturnsAt(r Ref[FleetListClustersReturns]) FleetListClustersReturnsRef {
	return FleetListClustersReturnsRef{r}
}

func (r FleetListClustersReturnsRef) Clusters() Ref[[]any] { return Child[[]any](r.Ref, "clusters") }

// FleetListClusters is the action fleet.#ListClusters of vela/fleet.
var FleetListClusters = NewAction[FleetListClustersParams, FleetListClustersReturns, FleetListClustersReturnsRef]("vela/fleet", "fleet.#ListClusters", FleetListClustersReturnsAt)

// FleetGetBlueprintParams is what FleetGetBlueprint takes.
type FleetGetBlueprintParams struct {
	ValOf[FleetGetBlueprintParams] `json:"-"`
	Name                           Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// FleetGetBlueprintParamsRef reads a FleetGetBlueprintParams through its fields.
type FleetGetBlueprintParamsRef struct{ Ref[FleetGetBlueprintParams] }

// FleetGetBlueprintParamsAt reads r through its fields.
func FleetGetBlueprintParamsAt(r Ref[FleetGetBlueprintParams]) FleetGetBlueprintParamsRef {
	return FleetGetBlueprintParamsRef{r}
}

func (r FleetGetBlueprintParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetGetBlueprintParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// FleetGetBlueprintReturnsRevisions is generated.
type FleetGetBlueprintReturnsRevisions struct {
	ValOf[FleetGetBlueprintReturnsRevisions] `json:"-"`
	Name                                     Val[string] `json:"name,omitzero"`
	Version                                  Val[string] `json:"version,omitzero"`
}

// FleetGetBlueprintReturnsRevisionsRef reads a FleetGetBlueprintReturnsRevisions through its fields.
type FleetGetBlueprintReturnsRevisionsRef struct {
	Ref[FleetGetBlueprintReturnsRevisions]
}

// FleetGetBlueprintReturnsRevisionsAt reads r through its fields.
func FleetGetBlueprintReturnsRevisionsAt(r Ref[FleetGetBlueprintReturnsRevisions]) FleetGetBlueprintReturnsRevisionsRef {
	return FleetGetBlueprintReturnsRevisionsRef{r}
}

func (r FleetGetBlueprintReturnsRevisionsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetGetBlueprintReturnsRevisionsRef) Version() Ref[string] {
	return Child[string](r.Ref, "version")
}

// FleetGetBlueprintReturns is what FleetGetBlueprint returns.
type FleetGetBlueprintReturns struct {
	ValOf[FleetGetBlueprintReturns] `json:"-"`
	// The rest is empty where this is false.
	Found     Val[bool]   `json:"found,omitzero"`
	Name      Val[string] `json:"name,omitzero"`
	Namespace Val[string] `json:"namespace,omitzero"`
	// The name of the ClusterBlueprintRevision that clusters are given when nothing names another.
	LatestRevision Val[string] `json:"latestRevision,omitzero"`
	// The highest version first.
	Revisions Val[[]FleetGetBlueprintReturnsRevisions] `json:"revisions,omitzero"`
}

// FleetGetBlueprintReturnsRef reads a FleetGetBlueprintReturns through its fields.
type FleetGetBlueprintReturnsRef struct{ Ref[FleetGetBlueprintReturns] }

// FleetGetBlueprintReturnsAt reads r through its fields.
func FleetGetBlueprintReturnsAt(r Ref[FleetGetBlueprintReturns]) FleetGetBlueprintReturnsRef {
	return FleetGetBlueprintReturnsRef{r}
}

func (r FleetGetBlueprintReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r FleetGetBlueprintReturnsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetGetBlueprintReturnsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r FleetGetBlueprintReturnsRef) LatestRevision() Ref[string] {
	return Child[string](r.Ref, "latestRevision")
}

func (r FleetGetBlueprintReturnsRef) Revisions() Ref[[]FleetGetBlueprintReturnsRevisions] {
	return Child[[]FleetGetBlueprintReturnsRevisions](r.Ref, "revisions")
}

// FleetGetBlueprint is the action fleet.#GetBlueprint of vela/fleet.
var FleetGetBlueprint = NewAction[FleetGetBlueprintParams, FleetGetBlueprintReturns, FleetGetBlueprintReturnsRef]("vela/fleet", "fleet.#GetBlueprint", FleetGetBlueprintReturnsAt)

// FleetCurrentRolloutParams is what FleetCurrentRollout takes.
type FleetCurrentRolloutParams struct {
	ValOf[FleetCurrentRolloutParams] `json:"-"`
}

// FleetCurrentRolloutParamsRef reads a FleetCurrentRolloutParams through its fields.
type FleetCurrentRolloutParamsRef struct{ Ref[FleetCurrentRolloutParams] }

// FleetCurrentRolloutParamsAt reads r through its fields.
func FleetCurrentRolloutParamsAt(r Ref[FleetCurrentRolloutParams]) FleetCurrentRolloutParamsRef {
	return FleetCurrentRolloutParamsRef{r}
}

// FleetCurrentRolloutReturns is what FleetCurrentRollout returns.
type FleetCurrentRolloutReturns struct {
	ValOf[FleetCurrentRolloutReturns] `json:"-"`
}

// FleetCurrentRolloutReturnsRef reads a FleetCurrentRolloutReturns through its fields.
type FleetCurrentRolloutReturnsRef struct {
	Ref[FleetCurrentRolloutReturns]
}

// FleetCurrentRolloutReturnsAt reads r through its fields.
func FleetCurrentRolloutReturnsAt(r Ref[FleetCurrentRolloutReturns]) FleetCurrentRolloutReturnsRef {
	return FleetCurrentRolloutReturnsRef{r}
}

// FleetCurrentRollout is the action fleet.#CurrentRollout of vela/fleet.
var FleetCurrentRollout = NewAction[FleetCurrentRolloutParams, FleetCurrentRolloutReturns, FleetCurrentRolloutReturnsRef]("vela/fleet", "fleet.#CurrentRollout", FleetCurrentRolloutReturnsAt)

// FleetSelectClustersParams is what FleetSelectClusters takes.
type FleetSelectClustersParams struct {
	ValOf[FleetSelectClustersParams] `json:"-"`
	// The labels of the clusters to take. Every cluster no step before it has, if left out.
	MatchLabels Val[map[string]string] `json:"matchLabels,omitzero"`
	// How many to take at most.
	MaxClusters Val[int] `json:"maxClusters,omitzero"`
}

// FleetSelectClustersParamsRef reads a FleetSelectClustersParams through its fields.
type FleetSelectClustersParamsRef struct{ Ref[FleetSelectClustersParams] }

// FleetSelectClustersParamsAt reads r through its fields.
func FleetSelectClustersParamsAt(r Ref[FleetSelectClustersParams]) FleetSelectClustersParamsRef {
	return FleetSelectClustersParamsRef{r}
}

func (r FleetSelectClustersParamsRef) MatchLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "matchLabels")
}

func (r FleetSelectClustersParamsRef) MaxClusters() Ref[int] { return Child[int](r.Ref, "maxClusters") }

// FleetSelectClustersReturns is what FleetSelectClusters returns.
type FleetSelectClustersReturns struct {
	ValOf[FleetSelectClustersReturns] `json:"-"`
}

// FleetSelectClustersReturnsRef reads a FleetSelectClustersReturns through its fields.
type FleetSelectClustersReturnsRef struct {
	Ref[FleetSelectClustersReturns]
}

// FleetSelectClustersReturnsAt reads r through its fields.
func FleetSelectClustersReturnsAt(r Ref[FleetSelectClustersReturns]) FleetSelectClustersReturnsRef {
	return FleetSelectClustersReturnsRef{r}
}

// FleetSelectClusters is the action fleet.#SelectClusters of vela/fleet.
var FleetSelectClusters = NewAction[FleetSelectClustersParams, FleetSelectClustersReturns, FleetSelectClustersReturnsRef]("vela/fleet", "fleet.#SelectClusters", FleetSelectClustersReturnsAt)

// FleetMoveClustersParams is what FleetMoveClusters takes.
type FleetMoveClustersParams struct {
	ValOf[FleetMoveClustersParams] `json:"-"`
	// Their names, such as #SelectClusters returns.
	Clusters Val[[]string] `json:"clusters,omitzero"`
	// How long each may wait for the clusters it requires. 10m, if left out.
	Timeout Val[string] `json:"timeout,omitzero"`
}

// FleetMoveClustersParamsRef reads a FleetMoveClustersParams through its fields.
type FleetMoveClustersParamsRef struct{ Ref[FleetMoveClustersParams] }

// FleetMoveClustersParamsAt reads r through its fields.
func FleetMoveClustersParamsAt(r Ref[FleetMoveClustersParams]) FleetMoveClustersParamsRef {
	return FleetMoveClustersParamsRef{r}
}

func (r FleetMoveClustersParamsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

func (r FleetMoveClustersParamsRef) Timeout() Ref[string] { return Child[string](r.Ref, "timeout") }

// FleetMoveClustersReturns is what FleetMoveClusters returns.
type FleetMoveClustersReturns struct {
	ValOf[FleetMoveClustersReturns] `json:"-"`
}

// FleetMoveClustersReturnsRef reads a FleetMoveClustersReturns through its fields.
type FleetMoveClustersReturnsRef struct{ Ref[FleetMoveClustersReturns] }

// FleetMoveClustersReturnsAt reads r through its fields.
func FleetMoveClustersReturnsAt(r Ref[FleetMoveClustersReturns]) FleetMoveClustersReturnsRef {
	return FleetMoveClustersReturnsRef{r}
}

// FleetMoveClusters is the action fleet.#MoveClusters of vela/fleet.
var FleetMoveClusters = NewAction[FleetMoveClustersParams, FleetMoveClustersReturns, FleetMoveClustersReturnsRef]("vela/fleet", "fleet.#MoveClusters", FleetMoveClustersReturnsAt)

// FleetWaitClustersParams is what FleetWaitClusters takes.
type FleetWaitClustersParams struct {
	ValOf[FleetWaitClustersParams] `json:"-"`
	// Their names. Every cluster the rollout moved, if left out.
	Clusters Val[[]string] `json:"clusters,omitzero"`
	// How long each has to be healthy, such as 10m, from when it was moved.
	Timeout Val[string] `json:"timeout,omitzero"`
	// How long each has to stay healthy, such as 5m.
	HealthyFor Val[string] `json:"healthyFor,omitzero"`
}

// FleetWaitClustersParamsRef reads a FleetWaitClustersParams through its fields.
type FleetWaitClustersParamsRef struct{ Ref[FleetWaitClustersParams] }

// FleetWaitClustersParamsAt reads r through its fields.
func FleetWaitClustersParamsAt(r Ref[FleetWaitClustersParams]) FleetWaitClustersParamsRef {
	return FleetWaitClustersParamsRef{r}
}

func (r FleetWaitClustersParamsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

func (r FleetWaitClustersParamsRef) Timeout() Ref[string] { return Child[string](r.Ref, "timeout") }

func (r FleetWaitClustersParamsRef) HealthyFor() Ref[string] {
	return Child[string](r.Ref, "healthyFor")
}

// FleetWaitClustersReturns is what FleetWaitClusters returns.
type FleetWaitClustersReturns struct {
	ValOf[FleetWaitClustersReturns] `json:"-"`
}

// FleetWaitClustersReturnsRef reads a FleetWaitClustersReturns through its fields.
type FleetWaitClustersReturnsRef struct{ Ref[FleetWaitClustersReturns] }

// FleetWaitClustersReturnsAt reads r through its fields.
func FleetWaitClustersReturnsAt(r Ref[FleetWaitClustersReturns]) FleetWaitClustersReturnsRef {
	return FleetWaitClustersReturnsRef{r}
}

// FleetWaitClusters is the action fleet.#WaitClusters of vela/fleet.
var FleetWaitClusters = NewAction[FleetWaitClustersParams, FleetWaitClustersReturns, FleetWaitClustersReturnsRef]("vela/fleet", "fleet.#WaitClusters", FleetWaitClustersReturnsAt)

// FleetRollClustersParams is what FleetRollClusters takes.
type FleetRollClustersParams struct {
	ValOf[FleetRollClustersParams] `json:"-"`
	// The labels of the clusters to move. Every cluster no step before it has, if left out.
	MatchLabels Val[map[string]string] `json:"matchLabels,omitzero"`
	// How many to move at most.
	MaxClusters Val[int] `json:"maxClusters,omitzero"`
	// How many are on their way at a time. All of them, if left out.
	BatchSize Val[int] `json:"batchSize,omitzero"`
	// How long each has to be healthy, such as 10m, from when it was moved.
	Timeout Val[string] `json:"timeout,omitzero"`
	// How long each has to stay healthy, such as 5m.
	HealthyFor Val[string] `json:"healthyFor,omitzero"`
}

// FleetRollClustersParamsRef reads a FleetRollClustersParams through its fields.
type FleetRollClustersParamsRef struct{ Ref[FleetRollClustersParams] }

// FleetRollClustersParamsAt reads r through its fields.
func FleetRollClustersParamsAt(r Ref[FleetRollClustersParams]) FleetRollClustersParamsRef {
	return FleetRollClustersParamsRef{r}
}

func (r FleetRollClustersParamsRef) MatchLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "matchLabels")
}

func (r FleetRollClustersParamsRef) MaxClusters() Ref[int] { return Child[int](r.Ref, "maxClusters") }

func (r FleetRollClustersParamsRef) BatchSize() Ref[int] { return Child[int](r.Ref, "batchSize") }

func (r FleetRollClustersParamsRef) Timeout() Ref[string] { return Child[string](r.Ref, "timeout") }

func (r FleetRollClustersParamsRef) HealthyFor() Ref[string] {
	return Child[string](r.Ref, "healthyFor")
}

// FleetRollClustersReturns is what FleetRollClusters returns.
type FleetRollClustersReturns struct {
	ValOf[FleetRollClustersReturns] `json:"-"`
}

// FleetRollClustersReturnsRef reads a FleetRollClustersReturns through its fields.
type FleetRollClustersReturnsRef struct{ Ref[FleetRollClustersReturns] }

// FleetRollClustersReturnsAt reads r through its fields.
func FleetRollClustersReturnsAt(r Ref[FleetRollClustersReturns]) FleetRollClustersReturnsRef {
	return FleetRollClustersReturnsRef{r}
}

// FleetRollClusters is the action fleet.#RollClusters of vela/fleet.
var FleetRollClusters = NewAction[FleetRollClustersParams, FleetRollClustersReturns, FleetRollClustersReturnsRef]("vela/fleet", "fleet.#RollClusters", FleetRollClustersReturnsAt)

// FleetUndoRolloutParams is what FleetUndoRollout takes.
type FleetUndoRolloutParams struct {
	ValOf[FleetUndoRolloutParams] `json:"-"`
	// Their names. Every cluster the rollout moved, if left out.
	Clusters Val[[]string] `json:"clusters,omitzero"`
	// How long each has to be healthy again, such as 10m.
	Timeout Val[string] `json:"timeout,omitzero"`
}

// FleetUndoRolloutParamsRef reads a FleetUndoRolloutParams through its fields.
type FleetUndoRolloutParamsRef struct{ Ref[FleetUndoRolloutParams] }

// FleetUndoRolloutParamsAt reads r through its fields.
func FleetUndoRolloutParamsAt(r Ref[FleetUndoRolloutParams]) FleetUndoRolloutParamsRef {
	return FleetUndoRolloutParamsRef{r}
}

func (r FleetUndoRolloutParamsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

func (r FleetUndoRolloutParamsRef) Timeout() Ref[string] { return Child[string](r.Ref, "timeout") }

// FleetUndoRolloutReturns is what FleetUndoRollout returns.
type FleetUndoRolloutReturns struct {
	ValOf[FleetUndoRolloutReturns] `json:"-"`
}

// FleetUndoRolloutReturnsRef reads a FleetUndoRolloutReturns through its fields.
type FleetUndoRolloutReturnsRef struct{ Ref[FleetUndoRolloutReturns] }

// FleetUndoRolloutReturnsAt reads r through its fields.
func FleetUndoRolloutReturnsAt(r Ref[FleetUndoRolloutReturns]) FleetUndoRolloutReturnsRef {
	return FleetUndoRolloutReturnsRef{r}
}

// FleetUndoRollout is the action fleet.#UndoRollout of vela/fleet.
var FleetUndoRollout = NewAction[FleetUndoRolloutParams, FleetUndoRolloutReturns, FleetUndoRolloutReturnsRef]("vela/fleet", "fleet.#UndoRollout", FleetUndoRolloutReturnsAt)

// FleetStartRolloutParams is what FleetStartRollout takes.
type FleetStartRolloutParams struct {
	ValOf[FleetStartRolloutParams] `json:"-"`
	// Of the ClusterRollout. If left out, it is made of the workflow's name and the run of the step, so a step that starts more than one has to name them. In a step of a ClusterRollout it is made of what is asked too, so none has to be named.
	Name Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
	// The ClusterBlueprint whose clusters move.
	Blueprint Val[string] `json:"blueprint,omitzero"`
	// The ClusterBlueprintRevision they move to. The newest published, if left out.
	Revision Val[string] `json:"revision,omitzero"`
	// The ClusterRolloutStrategy it goes by. Every cluster at once, if left out.
	Strategy Val[string] `json:"strategy,omitzero"`
	// The labels of the clusters to move. All that follow the blueprint, if left out.
	MatchLabels Val[map[string]string] `json:"matchLabels,omitzero"`
	// Whether it may take a cluster out of the versions that other clusters require of it.
	BreakRequirements Val[bool] `json:"breakRequirements,omitzero"`
}

// FleetStartRolloutParamsRef reads a FleetStartRolloutParams through its fields.
type FleetStartRolloutParamsRef struct{ Ref[FleetStartRolloutParams] }

// FleetStartRolloutParamsAt reads r through its fields.
func FleetStartRolloutParamsAt(r Ref[FleetStartRolloutParams]) FleetStartRolloutParamsRef {
	return FleetStartRolloutParamsRef{r}
}

func (r FleetStartRolloutParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetStartRolloutParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r FleetStartRolloutParamsRef) Blueprint() Ref[string] { return Child[string](r.Ref, "blueprint") }

func (r FleetStartRolloutParamsRef) Revision() Ref[string] { return Child[string](r.Ref, "revision") }

func (r FleetStartRolloutParamsRef) Strategy() Ref[string] { return Child[string](r.Ref, "strategy") }

func (r FleetStartRolloutParamsRef) MatchLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "matchLabels")
}

func (r FleetStartRolloutParamsRef) BreakRequirements() Ref[bool] {
	return Child[bool](r.Ref, "breakRequirements")
}

// FleetStartRolloutReturns is what FleetStartRollout returns.
type FleetStartRolloutReturns struct {
	ValOf[FleetStartRolloutReturns] `json:"-"`
	Name                            Val[string] `json:"name,omitzero"`
	Namespace                       Val[string] `json:"namespace,omitzero"`
}

// FleetStartRolloutReturnsRef reads a FleetStartRolloutReturns through its fields.
type FleetStartRolloutReturnsRef struct{ Ref[FleetStartRolloutReturns] }

// FleetStartRolloutReturnsAt reads r through its fields.
func FleetStartRolloutReturnsAt(r Ref[FleetStartRolloutReturns]) FleetStartRolloutReturnsRef {
	return FleetStartRolloutReturnsRef{r}
}

func (r FleetStartRolloutReturnsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetStartRolloutReturnsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// FleetStartRollout is the action fleet.#StartRollout of vela/fleet.
var FleetStartRollout = NewAction[FleetStartRolloutParams, FleetStartRolloutReturns, FleetStartRolloutReturnsRef]("vela/fleet", "fleet.#StartRollout", FleetStartRolloutReturnsAt)

// FleetGetRolloutParams is what FleetGetRollout takes.
type FleetGetRolloutParams struct {
	ValOf[FleetGetRolloutParams] `json:"-"`
	Name                         Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// FleetGetRolloutParamsRef reads a FleetGetRolloutParams through its fields.
type FleetGetRolloutParamsRef struct{ Ref[FleetGetRolloutParams] }

// FleetGetRolloutParamsAt reads r through its fields.
func FleetGetRolloutParamsAt(r Ref[FleetGetRolloutParams]) FleetGetRolloutParamsRef {
	return FleetGetRolloutParamsRef{r}
}

func (r FleetGetRolloutParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetGetRolloutParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// FleetGetRolloutReturns is what FleetGetRollout returns.
type FleetGetRolloutReturns struct {
	ValOf[FleetGetRolloutReturns] `json:"-"`
	// The rest is empty where this is false.
	Found Val[bool] `json:"found,omitzero"`
	// Whether it has ended.
	Over Val[bool] `json:"over,omitzero"`
}

// FleetGetRolloutReturnsRef reads a FleetGetRolloutReturns through its fields.
type FleetGetRolloutReturnsRef struct{ Ref[FleetGetRolloutReturns] }

// FleetGetRolloutReturnsAt reads r through its fields.
func FleetGetRolloutReturnsAt(r Ref[FleetGetRolloutReturns]) FleetGetRolloutReturnsRef {
	return FleetGetRolloutReturnsRef{r}
}

func (r FleetGetRolloutReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r FleetGetRolloutReturnsRef) Over() Ref[bool] { return Child[bool](r.Ref, "over") }

// FleetGetRollout is the action fleet.#GetRollout of vela/fleet.
var FleetGetRollout = NewAction[FleetGetRolloutParams, FleetGetRolloutReturns, FleetGetRolloutReturnsRef]("vela/fleet", "fleet.#GetRollout", FleetGetRolloutReturnsAt)

// FleetWaitRolloutParams is what FleetWaitRollout takes.
type FleetWaitRolloutParams struct {
	ValOf[FleetWaitRolloutParams] `json:"-"`
	Name                          Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// FleetWaitRolloutParamsRef reads a FleetWaitRolloutParams through its fields.
type FleetWaitRolloutParamsRef struct{ Ref[FleetWaitRolloutParams] }

// FleetWaitRolloutParamsAt reads r through its fields.
func FleetWaitRolloutParamsAt(r Ref[FleetWaitRolloutParams]) FleetWaitRolloutParamsRef {
	return FleetWaitRolloutParamsRef{r}
}

func (r FleetWaitRolloutParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetWaitRolloutParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// FleetWaitRolloutReturns is what FleetWaitRollout returns.
type FleetWaitRolloutReturns struct {
	ValOf[FleetWaitRolloutReturns] `json:"-"`
	Found                          Val[bool] `json:"found,omitzero"`
	Over                           Val[bool] `json:"over,omitzero"`
}

// FleetWaitRolloutReturnsRef reads a FleetWaitRolloutReturns through its fields.
type FleetWaitRolloutReturnsRef struct{ Ref[FleetWaitRolloutReturns] }

// FleetWaitRolloutReturnsAt reads r through its fields.
func FleetWaitRolloutReturnsAt(r Ref[FleetWaitRolloutReturns]) FleetWaitRolloutReturnsRef {
	return FleetWaitRolloutReturnsRef{r}
}

func (r FleetWaitRolloutReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r FleetWaitRolloutReturnsRef) Over() Ref[bool] { return Child[bool](r.Ref, "over") }

// FleetWaitRollout is the action fleet.#WaitRollout of vela/fleet.
var FleetWaitRollout = NewAction[FleetWaitRolloutParams, FleetWaitRolloutReturns, FleetWaitRolloutReturnsRef]("vela/fleet", "fleet.#WaitRollout", FleetWaitRolloutReturnsAt)

// FleetRunRolloutParams is what FleetRunRollout takes.
type FleetRunRolloutParams struct {
	ValOf[FleetRunRolloutParams] `json:"-"`
	// Of the ClusterRollout. If left out, it is made of the workflow's name and the run of the step, so a step that starts more than one has to name them. In a step of a ClusterRollout it is made of what is asked too, so none has to be named.
	Name Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
	// The ClusterBlueprint whose clusters move.
	Blueprint Val[string] `json:"blueprint,omitzero"`
	// The ClusterBlueprintRevision they move to. The newest published, if left out.
	Revision Val[string] `json:"revision,omitzero"`
	// The ClusterRolloutStrategy it goes by. Every cluster at once, if left out.
	Strategy Val[string] `json:"strategy,omitzero"`
	// The labels of the clusters to move. All that follow the blueprint, if left out.
	MatchLabels Val[map[string]string] `json:"matchLabels,omitzero"`
	// Whether it may take a cluster out of the versions that other clusters require of it.
	BreakRequirements Val[bool] `json:"breakRequirements,omitzero"`
}

// FleetRunRolloutParamsRef reads a FleetRunRolloutParams through its fields.
type FleetRunRolloutParamsRef struct{ Ref[FleetRunRolloutParams] }

// FleetRunRolloutParamsAt reads r through its fields.
func FleetRunRolloutParamsAt(r Ref[FleetRunRolloutParams]) FleetRunRolloutParamsRef {
	return FleetRunRolloutParamsRef{r}
}

func (r FleetRunRolloutParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetRunRolloutParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r FleetRunRolloutParamsRef) Blueprint() Ref[string] { return Child[string](r.Ref, "blueprint") }

func (r FleetRunRolloutParamsRef) Revision() Ref[string] { return Child[string](r.Ref, "revision") }

func (r FleetRunRolloutParamsRef) Strategy() Ref[string] { return Child[string](r.Ref, "strategy") }

func (r FleetRunRolloutParamsRef) MatchLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "matchLabels")
}

func (r FleetRunRolloutParamsRef) BreakRequirements() Ref[bool] {
	return Child[bool](r.Ref, "breakRequirements")
}

// FleetRunRolloutReturns is what FleetRunRollout returns.
type FleetRunRolloutReturns struct {
	ValOf[FleetRunRolloutReturns] `json:"-"`
	Found                         Val[bool] `json:"found,omitzero"`
	Over                          Val[bool] `json:"over,omitzero"`
}

// FleetRunRolloutReturnsRef reads a FleetRunRolloutReturns through its fields.
type FleetRunRolloutReturnsRef struct{ Ref[FleetRunRolloutReturns] }

// FleetRunRolloutReturnsAt reads r through its fields.
func FleetRunRolloutReturnsAt(r Ref[FleetRunRolloutReturns]) FleetRunRolloutReturnsRef {
	return FleetRunRolloutReturnsRef{r}
}

func (r FleetRunRolloutReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r FleetRunRolloutReturnsRef) Over() Ref[bool] { return Child[bool](r.Ref, "over") }

// FleetRunRollout is the action fleet.#RunRollout of vela/fleet.
var FleetRunRollout = NewAction[FleetRunRolloutParams, FleetRunRolloutReturns, FleetRunRolloutReturnsRef]("vela/fleet", "fleet.#RunRollout", FleetRunRolloutReturnsAt)

// FleetGetPoolParams is what FleetGetPool takes.
type FleetGetPoolParams struct {
	ValOf[FleetGetPoolParams] `json:"-"`
	Name                      Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// FleetGetPoolParamsRef reads a FleetGetPoolParams through its fields.
type FleetGetPoolParamsRef struct{ Ref[FleetGetPoolParams] }

// FleetGetPoolParamsAt reads r through its fields.
func FleetGetPoolParamsAt(r Ref[FleetGetPoolParams]) FleetGetPoolParamsRef {
	return FleetGetPoolParamsRef{r}
}

func (r FleetGetPoolParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetGetPoolParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// FleetGetPoolReturns is what FleetGetPool returns.
type FleetGetPoolReturns struct {
	ValOf[FleetGetPoolReturns] `json:"-"`
	// The rest is empty where this is false.
	Found Val[bool] `json:"found,omitzero"`
}

// FleetGetPoolReturnsRef reads a FleetGetPoolReturns through its fields.
type FleetGetPoolReturnsRef struct{ Ref[FleetGetPoolReturns] }

// FleetGetPoolReturnsAt reads r through its fields.
func FleetGetPoolReturnsAt(r Ref[FleetGetPoolReturns]) FleetGetPoolReturnsRef {
	return FleetGetPoolReturnsRef{r}
}

func (r FleetGetPoolReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// FleetGetPool is the action fleet.#GetPool of vela/fleet.
var FleetGetPool = NewAction[FleetGetPoolParams, FleetGetPoolReturns, FleetGetPoolReturnsRef]("vela/fleet", "fleet.#GetPool", FleetGetPoolReturnsAt)

// FleetListPoolsParams is what FleetListPools takes.
type FleetListPoolsParams struct {
	ValOf[FleetListPoolsParams] `json:"-"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
	// All of them, if left out.
	Labels Val[map[string]string] `json:"labels,omitzero"`
}

// FleetListPoolsParamsRef reads a FleetListPoolsParams through its fields.
type FleetListPoolsParamsRef struct{ Ref[FleetListPoolsParams] }

// FleetListPoolsParamsAt reads r through its fields.
func FleetListPoolsParamsAt(r Ref[FleetListPoolsParams]) FleetListPoolsParamsRef {
	return FleetListPoolsParamsRef{r}
}

func (r FleetListPoolsParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r FleetListPoolsParamsRef) Labels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "labels")
}

// FleetListPoolsReturns is what FleetListPools returns.
type FleetListPoolsReturns struct {
	ValOf[FleetListPoolsReturns] `json:"-"`
	Pools                        Val[[]any] `json:"pools,omitzero"`
}

// FleetListPoolsReturnsRef reads a FleetListPoolsReturns through its fields.
type FleetListPoolsReturnsRef struct{ Ref[FleetListPoolsReturns] }

// FleetListPoolsReturnsAt reads r through its fields.
func FleetListPoolsReturnsAt(r Ref[FleetListPoolsReturns]) FleetListPoolsReturnsRef {
	return FleetListPoolsReturnsRef{r}
}

func (r FleetListPoolsReturnsRef) Pools() Ref[[]any] { return Child[[]any](r.Ref, "pools") }

// FleetListPools is the action fleet.#ListPools of vela/fleet.
var FleetListPools = NewAction[FleetListPoolsParams, FleetListPoolsReturns, FleetListPoolsReturnsRef]("vela/fleet", "fleet.#ListPools", FleetListPoolsReturnsAt)

// FleetScalePoolParams is what FleetScalePool takes.
type FleetScalePoolParams struct {
	ValOf[FleetScalePoolParams] `json:"-"`
	Name                        Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
	Replicas  Val[int]    `json:"replicas,omitzero"`
}

// FleetScalePoolParamsRef reads a FleetScalePoolParams through its fields.
type FleetScalePoolParamsRef struct{ Ref[FleetScalePoolParams] }

// FleetScalePoolParamsAt reads r through its fields.
func FleetScalePoolParamsAt(r Ref[FleetScalePoolParams]) FleetScalePoolParamsRef {
	return FleetScalePoolParamsRef{r}
}

func (r FleetScalePoolParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetScalePoolParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r FleetScalePoolParamsRef) Replicas() Ref[int] { return Child[int](r.Ref, "replicas") }

// FleetScalePoolReturns is what FleetScalePool returns.
type FleetScalePoolReturns struct {
	ValOf[FleetScalePoolReturns] `json:"-"`
	Found                        Val[bool] `json:"found,omitzero"`
}

// FleetScalePoolReturnsRef reads a FleetScalePoolReturns through its fields.
type FleetScalePoolReturnsRef struct{ Ref[FleetScalePoolReturns] }

// FleetScalePoolReturnsAt reads r through its fields.
func FleetScalePoolReturnsAt(r Ref[FleetScalePoolReturns]) FleetScalePoolReturnsRef {
	return FleetScalePoolReturnsRef{r}
}

func (r FleetScalePoolReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// FleetScalePool is the action fleet.#ScalePool of vela/fleet.
var FleetScalePool = NewAction[FleetScalePoolParams, FleetScalePoolReturns, FleetScalePoolReturnsRef]("vela/fleet", "fleet.#ScalePool", FleetScalePoolReturnsAt)

// FleetWaitPoolParams is what FleetWaitPool takes.
type FleetWaitPoolParams struct {
	ValOf[FleetWaitPoolParams] `json:"-"`
	Name                       Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// FleetWaitPoolParamsRef reads a FleetWaitPoolParams through its fields.
type FleetWaitPoolParamsRef struct{ Ref[FleetWaitPoolParams] }

// FleetWaitPoolParamsAt reads r through its fields.
func FleetWaitPoolParamsAt(r Ref[FleetWaitPoolParams]) FleetWaitPoolParamsRef {
	return FleetWaitPoolParamsRef{r}
}

func (r FleetWaitPoolParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetWaitPoolParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// FleetWaitPoolReturns is what FleetWaitPool returns.
type FleetWaitPoolReturns struct {
	ValOf[FleetWaitPoolReturns] `json:"-"`
	Found                       Val[bool] `json:"found,omitzero"`
}

// FleetWaitPoolReturnsRef reads a FleetWaitPoolReturns through its fields.
type FleetWaitPoolReturnsRef struct{ Ref[FleetWaitPoolReturns] }

// FleetWaitPoolReturnsAt reads r through its fields.
func FleetWaitPoolReturnsAt(r Ref[FleetWaitPoolReturns]) FleetWaitPoolReturnsRef {
	return FleetWaitPoolReturnsRef{r}
}

func (r FleetWaitPoolReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// FleetWaitPool is the action fleet.#WaitPool of vela/fleet.
var FleetWaitPool = NewAction[FleetWaitPoolParams, FleetWaitPoolReturns, FleetWaitPoolReturnsRef]("vela/fleet", "fleet.#WaitPool", FleetWaitPoolReturnsAt)

// FleetScalePoolAndWaitParams is what FleetScalePoolAndWait takes.
type FleetScalePoolAndWaitParams struct {
	ValOf[FleetScalePoolAndWaitParams] `json:"-"`
	Name                               Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
	Replicas  Val[int]    `json:"replicas,omitzero"`
}

// FleetScalePoolAndWaitParamsRef reads a FleetScalePoolAndWaitParams through its fields.
type FleetScalePoolAndWaitParamsRef struct {
	Ref[FleetScalePoolAndWaitParams]
}

// FleetScalePoolAndWaitParamsAt reads r through its fields.
func FleetScalePoolAndWaitParamsAt(r Ref[FleetScalePoolAndWaitParams]) FleetScalePoolAndWaitParamsRef {
	return FleetScalePoolAndWaitParamsRef{r}
}

func (r FleetScalePoolAndWaitParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetScalePoolAndWaitParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r FleetScalePoolAndWaitParamsRef) Replicas() Ref[int] { return Child[int](r.Ref, "replicas") }

// FleetScalePoolAndWaitReturns is what FleetScalePoolAndWait returns.
type FleetScalePoolAndWaitReturns struct {
	ValOf[FleetScalePoolAndWaitReturns] `json:"-"`
	Found                               Val[bool] `json:"found,omitzero"`
}

// FleetScalePoolAndWaitReturnsRef reads a FleetScalePoolAndWaitReturns through its fields.
type FleetScalePoolAndWaitReturnsRef struct {
	Ref[FleetScalePoolAndWaitReturns]
}

// FleetScalePoolAndWaitReturnsAt reads r through its fields.
func FleetScalePoolAndWaitReturnsAt(r Ref[FleetScalePoolAndWaitReturns]) FleetScalePoolAndWaitReturnsRef {
	return FleetScalePoolAndWaitReturnsRef{r}
}

func (r FleetScalePoolAndWaitReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// FleetScalePoolAndWait is the action fleet.#ScalePoolAndWait of vela/fleet.
var FleetScalePoolAndWait = NewAction[FleetScalePoolAndWaitParams, FleetScalePoolAndWaitReturns, FleetScalePoolAndWaitReturnsRef]("vela/fleet", "fleet.#ScalePoolAndWait", FleetScalePoolAndWaitReturnsAt)

// FleetReplaceMemberParams is what FleetReplaceMember takes.
type FleetReplaceMemberParams struct {
	ValOf[FleetReplaceMemberParams] `json:"-"`
	// Of the ClusterPool.
	Name Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
	// The member by its name, or else by its number. Give one of the two.
	Member Val[string] `json:"member,omitzero"`
	Index  Val[int]    `json:"index,omitzero"`
}

// FleetReplaceMemberParamsRef reads a FleetReplaceMemberParams through its fields.
type FleetReplaceMemberParamsRef struct{ Ref[FleetReplaceMemberParams] }

// FleetReplaceMemberParamsAt reads r through its fields.
func FleetReplaceMemberParamsAt(r Ref[FleetReplaceMemberParams]) FleetReplaceMemberParamsRef {
	return FleetReplaceMemberParamsRef{r}
}

func (r FleetReplaceMemberParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetReplaceMemberParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r FleetReplaceMemberParamsRef) Member() Ref[string] { return Child[string](r.Ref, "member") }

func (r FleetReplaceMemberParamsRef) Index() Ref[int] { return Child[int](r.Ref, "index") }

// FleetReplaceMemberReturns is what FleetReplaceMember returns.
type FleetReplaceMemberReturns struct {
	ValOf[FleetReplaceMemberReturns] `json:"-"`
	Found                            Val[bool] `json:"found,omitzero"`
	// The name of the member that goes.
	Member Val[string] `json:"member,omitzero"`
	// Whether nothing is left of it.
	Gone Val[bool] `json:"gone,omitzero"`
}

// FleetReplaceMemberReturnsRef reads a FleetReplaceMemberReturns through its fields.
type FleetReplaceMemberReturnsRef struct{ Ref[FleetReplaceMemberReturns] }

// FleetReplaceMemberReturnsAt reads r through its fields.
func FleetReplaceMemberReturnsAt(r Ref[FleetReplaceMemberReturns]) FleetReplaceMemberReturnsRef {
	return FleetReplaceMemberReturnsRef{r}
}

func (r FleetReplaceMemberReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r FleetReplaceMemberReturnsRef) Member() Ref[string] { return Child[string](r.Ref, "member") }

func (r FleetReplaceMemberReturnsRef) Gone() Ref[bool] { return Child[bool](r.Ref, "gone") }

// FleetReplaceMember is the action fleet.#ReplaceMember of vela/fleet.
var FleetReplaceMember = NewAction[FleetReplaceMemberParams, FleetReplaceMemberReturns, FleetReplaceMemberReturnsRef]("vela/fleet", "fleet.#ReplaceMember", FleetReplaceMemberReturnsAt)

// FleetReplaceMemberAndWaitParams is what FleetReplaceMemberAndWait takes.
type FleetReplaceMemberAndWaitParams struct {
	ValOf[FleetReplaceMemberAndWaitParams] `json:"-"`
	// Of the ClusterPool.
	Name Val[string] `json:"name,omitzero"`
	// The running workflow's, if left out.
	Namespace Val[string] `json:"namespace,omitzero"`
	// The member by its name, or else by its number. Give one of the two.
	Member Val[string] `json:"member,omitzero"`
	Index  Val[int]    `json:"index,omitzero"`
}

// FleetReplaceMemberAndWaitParamsRef reads a FleetReplaceMemberAndWaitParams through its fields.
type FleetReplaceMemberAndWaitParamsRef struct {
	Ref[FleetReplaceMemberAndWaitParams]
}

// FleetReplaceMemberAndWaitParamsAt reads r through its fields.
func FleetReplaceMemberAndWaitParamsAt(r Ref[FleetReplaceMemberAndWaitParams]) FleetReplaceMemberAndWaitParamsRef {
	return FleetReplaceMemberAndWaitParamsRef{r}
}

func (r FleetReplaceMemberAndWaitParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r FleetReplaceMemberAndWaitParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r FleetReplaceMemberAndWaitParamsRef) Member() Ref[string] {
	return Child[string](r.Ref, "member")
}

func (r FleetReplaceMemberAndWaitParamsRef) Index() Ref[int] { return Child[int](r.Ref, "index") }

// FleetReplaceMemberAndWaitReturns is what FleetReplaceMemberAndWait returns.
type FleetReplaceMemberAndWaitReturns struct {
	ValOf[FleetReplaceMemberAndWaitReturns] `json:"-"`
	Found                                   Val[bool] `json:"found,omitzero"`
	// The name of the member that goes.
	Member Val[string] `json:"member,omitzero"`
	// Whether nothing is left of it.
	Gone Val[bool] `json:"gone,omitzero"`
}

// FleetReplaceMemberAndWaitReturnsRef reads a FleetReplaceMemberAndWaitReturns through its fields.
type FleetReplaceMemberAndWaitReturnsRef struct {
	Ref[FleetReplaceMemberAndWaitReturns]
}

// FleetReplaceMemberAndWaitReturnsAt reads r through its fields.
func FleetReplaceMemberAndWaitReturnsAt(r Ref[FleetReplaceMemberAndWaitReturns]) FleetReplaceMemberAndWaitReturnsRef {
	return FleetReplaceMemberAndWaitReturnsRef{r}
}

func (r FleetReplaceMemberAndWaitReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r FleetReplaceMemberAndWaitReturnsRef) Member() Ref[string] {
	return Child[string](r.Ref, "member")
}

func (r FleetReplaceMemberAndWaitReturnsRef) Gone() Ref[bool] { return Child[bool](r.Ref, "gone") }

// FleetReplaceMemberAndWait is the action fleet.#ReplaceMemberAndWait of vela/fleet.
var FleetReplaceMemberAndWait = NewAction[FleetReplaceMemberAndWaitParams, FleetReplaceMemberAndWaitReturns, FleetReplaceMemberAndWaitReturnsRef]("vela/fleet", "fleet.#ReplaceMemberAndWait", FleetReplaceMemberAndWaitReturnsAt)

// HelmRenderParamsChartAuthSecretRef is generated.
type HelmRenderParamsChartAuthSecretRef struct {
	ValOf[HelmRenderParamsChartAuthSecretRef] `json:"-"`
	// Secret name.
	Name Val[string] `json:"name,omitzero"`
	// Secret namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace; the release namespace is refused.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// HelmRenderParamsChartAuthSecretRefRef reads a HelmRenderParamsChartAuthSecretRef through its fields.
type HelmRenderParamsChartAuthSecretRefRef struct {
	Ref[HelmRenderParamsChartAuthSecretRef]
}

// HelmRenderParamsChartAuthSecretRefAt reads r through its fields.
func HelmRenderParamsChartAuthSecretRefAt(r Ref[HelmRenderParamsChartAuthSecretRef]) HelmRenderParamsChartAuthSecretRefRef {
	return HelmRenderParamsChartAuthSecretRefRef{r}
}

func (r HelmRenderParamsChartAuthSecretRefRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r HelmRenderParamsChartAuthSecretRefRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// HelmRenderParamsChartAuth is generated.
type HelmRenderParamsChartAuth struct {
	ValOf[HelmRenderParamsChartAuth] `json:"-"`
	// Reference to a Kubernetes Secret containing credentials.
	SecretRef Val[HelmRenderParamsChartAuthSecretRef] `json:"secretRef,omitzero"`
}

// HelmRenderParamsChartAuthRef reads a HelmRenderParamsChartAuth through its fields.
type HelmRenderParamsChartAuthRef struct{ Ref[HelmRenderParamsChartAuth] }

// HelmRenderParamsChartAuthAt reads r through its fields.
func HelmRenderParamsChartAuthAt(r Ref[HelmRenderParamsChartAuth]) HelmRenderParamsChartAuthRef {
	return HelmRenderParamsChartAuthRef{r}
}

func (r HelmRenderParamsChartAuthRef) SecretRef() HelmRenderParamsChartAuthSecretRefRef {
	return HelmRenderParamsChartAuthSecretRefAt(Child[HelmRenderParamsChartAuthSecretRef](r.Ref, "secretRef"))
}

// HelmRenderParamsChart is generated.
type HelmRenderParamsChart struct {
	ValOf[HelmRenderParamsChart] `json:"-"`
	// Chart location (OCI: "oci://...", URL: "https://.../*.tgz", Repo: "chartname")
	Source Val[string] `json:"source,omitzero"`
	// Repository URL for repository-based charts
	RepoURL Val[string] `json:"repoURL,omitzero"`
	// Version/tag for repository and OCI charts
	Version Val[string] `json:"version,omitzero"`
	// Authentication for private chart repositories. The referenced Secret MUST be one of: kubernetes.io/basic-auth, kubernetes.io/dockerconfigjson, kubernetes.io/tls, or Opaque. User-supplied bearer tokens MUST NOT be used with OCI sources; the registry performs its own Basic->Bearer exchange per the OCI Distribution Spec. Tokens are treated as opaque per RFC 7519.
	Auth Val[HelmRenderParamsChartAuth] `json:"auth,omitzero"`
}

// HelmRenderParamsChartRef reads a HelmRenderParamsChart through its fields.
type HelmRenderParamsChartRef struct{ Ref[HelmRenderParamsChart] }

// HelmRenderParamsChartAt reads r through its fields.
func HelmRenderParamsChartAt(r Ref[HelmRenderParamsChart]) HelmRenderParamsChartRef {
	return HelmRenderParamsChartRef{r}
}

func (r HelmRenderParamsChartRef) Source() Ref[string] { return Child[string](r.Ref, "source") }

func (r HelmRenderParamsChartRef) RepoURL() Ref[string] { return Child[string](r.Ref, "repoURL") }

func (r HelmRenderParamsChartRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

func (r HelmRenderParamsChartRef) Auth() HelmRenderParamsChartAuthRef {
	return HelmRenderParamsChartAuthAt(Child[HelmRenderParamsChartAuth](r.Ref, "auth"))
}

// HelmRenderParamsRelease is generated.
type HelmRenderParamsRelease struct {
	ValOf[HelmRenderParamsRelease] `json:"-"`
	// Release name
	Name Val[string] `json:"name,omitzero"`
	// Target namespace
	Namespace Val[string] `json:"namespace,omitzero"`
}

// HelmRenderParamsReleaseRef reads a HelmRenderParamsRelease through its fields.
type HelmRenderParamsReleaseRef struct{ Ref[HelmRenderParamsRelease] }

// HelmRenderParamsReleaseAt reads r through its fields.
func HelmRenderParamsReleaseAt(r Ref[HelmRenderParamsRelease]) HelmRenderParamsReleaseRef {
	return HelmRenderParamsReleaseRef{r}
}

func (r HelmRenderParamsReleaseRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r HelmRenderParamsReleaseRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// HelmRenderParamsValuesFrom is generated.
type HelmRenderParamsValuesFrom struct {
	ValOf[HelmRenderParamsValuesFrom] `json:"-"`
	// Source kind. Only Secret and ConfigMap are supported.
	Kind Val[string] `json:"kind,omitzero"`
	// Resource name
	Name Val[string] `json:"name,omitzero"`
	// Resource namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace.
	Namespace Val[string] `json:"namespace,omitzero"`
	// Specific key in ConfigMap/Secret
	Key Val[string] `json:"key,omitzero"`
	// Don't fail if source doesn't exist
	Optional Val[bool] `json:"optional,omitzero"`
}

// HelmRenderParamsValuesFromRef reads a HelmRenderParamsValuesFrom through its fields.
type HelmRenderParamsValuesFromRef struct {
	Ref[HelmRenderParamsValuesFrom]
}

// HelmRenderParamsValuesFromAt reads r through its fields.
func HelmRenderParamsValuesFromAt(r Ref[HelmRenderParamsValuesFrom]) HelmRenderParamsValuesFromRef {
	return HelmRenderParamsValuesFromRef{r}
}

func (r HelmRenderParamsValuesFromRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r HelmRenderParamsValuesFromRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r HelmRenderParamsValuesFromRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r HelmRenderParamsValuesFromRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r HelmRenderParamsValuesFromRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

// HelmRenderParamsContext is generated.
type HelmRenderParamsContext struct {
	ValOf[HelmRenderParamsContext] `json:"-"`
	// Application name
	AppName Val[string] `json:"appName,omitzero"`
	// Application namespace
	AppNamespace Val[string] `json:"appNamespace,omitzero"`
	// Component name
	Name Val[string] `json:"name,omitzero"`
	// Component namespace
	Namespace Val[string] `json:"namespace,omitzero"`
	// Cluster the component is rendered for, the local cluster when unset
	Cluster Val[string] `json:"cluster,omitzero"`
}

// HelmRenderParamsContextRef reads a HelmRenderParamsContext through its fields.
type HelmRenderParamsContextRef struct{ Ref[HelmRenderParamsContext] }

// HelmRenderParamsContextAt reads r through its fields.
func HelmRenderParamsContextAt(r Ref[HelmRenderParamsContext]) HelmRenderParamsContextRef {
	return HelmRenderParamsContextRef{r}
}

func (r HelmRenderParamsContextRef) AppName() Ref[string] { return Child[string](r.Ref, "appName") }

func (r HelmRenderParamsContextRef) AppNamespace() Ref[string] {
	return Child[string](r.Ref, "appNamespace")
}

func (r HelmRenderParamsContextRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r HelmRenderParamsContextRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r HelmRenderParamsContextRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

// HelmRenderParamsOptionsCache is generated.
type HelmRenderParamsOptionsCache struct {
	ValOf[HelmRenderParamsOptionsCache] `json:"-"`
	// Cache key prefix
	Key Val[string] `json:"key,omitzero"`
	// TTL for all versions
	Ttl Val[string] `json:"ttl,omitzero"`
	// TTL for immutable versions
	ImmutableTTL Val[string] `json:"immutableTTL,omitzero"`
	// TTL for mutable versions
	MutableTTL Val[string] `json:"mutableTTL,omitzero"`
}

// HelmRenderParamsOptionsCacheRef reads a HelmRenderParamsOptionsCache through its fields.
type HelmRenderParamsOptionsCacheRef struct {
	Ref[HelmRenderParamsOptionsCache]
}

// HelmRenderParamsOptionsCacheAt reads r through its fields.
func HelmRenderParamsOptionsCacheAt(r Ref[HelmRenderParamsOptionsCache]) HelmRenderParamsOptionsCacheRef {
	return HelmRenderParamsOptionsCacheRef{r}
}

func (r HelmRenderParamsOptionsCacheRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r HelmRenderParamsOptionsCacheRef) Ttl() Ref[string] { return Child[string](r.Ref, "ttl") }

func (r HelmRenderParamsOptionsCacheRef) ImmutableTTL() Ref[string] {
	return Child[string](r.Ref, "immutableTTL")
}

func (r HelmRenderParamsOptionsCacheRef) MutableTTL() Ref[string] {
	return Child[string](r.Ref, "mutableTTL")
}

// HelmRenderParamsOptionsPostRenderCue is generated.
type HelmRenderParamsOptionsPostRenderCue struct {
	ValOf[HelmRenderParamsOptionsPostRenderCue] `json:"-"`
	Template                                    Val[string] `json:"template,omitzero"`
}

// HelmRenderParamsOptionsPostRenderCueRef reads a HelmRenderParamsOptionsPostRenderCue through its fields.
type HelmRenderParamsOptionsPostRenderCueRef struct {
	Ref[HelmRenderParamsOptionsPostRenderCue]
}

// HelmRenderParamsOptionsPostRenderCueAt reads r through its fields.
func HelmRenderParamsOptionsPostRenderCueAt(r Ref[HelmRenderParamsOptionsPostRenderCue]) HelmRenderParamsOptionsPostRenderCueRef {
	return HelmRenderParamsOptionsPostRenderCueRef{r}
}

func (r HelmRenderParamsOptionsPostRenderCueRef) Template() Ref[string] {
	return Child[string](r.Ref, "template")
}

// HelmRenderParamsOptionsPostRenderKustomize is generated.
type HelmRenderParamsOptionsPostRenderKustomize struct {
	ValOf[HelmRenderParamsOptionsPostRenderKustomize] `json:"-"`
	Patches                                           Val[[]any] `json:"patches,omitzero"`
	PatchesJson6902                                   Val[[]any] `json:"patchesJson6902,omitzero"`
	PatchesStrategicMerge                             Val[[]any] `json:"patchesStrategicMerge,omitzero"`
	Images                                            Val[[]any] `json:"images,omitzero"`
	Replicas                                          Val[[]any] `json:"replicas,omitzero"`
}

// HelmRenderParamsOptionsPostRenderKustomizeRef reads a HelmRenderParamsOptionsPostRenderKustomize through its fields.
type HelmRenderParamsOptionsPostRenderKustomizeRef struct {
	Ref[HelmRenderParamsOptionsPostRenderKustomize]
}

// HelmRenderParamsOptionsPostRenderKustomizeAt reads r through its fields.
func HelmRenderParamsOptionsPostRenderKustomizeAt(r Ref[HelmRenderParamsOptionsPostRenderKustomize]) HelmRenderParamsOptionsPostRenderKustomizeRef {
	return HelmRenderParamsOptionsPostRenderKustomizeRef{r}
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) Patches() Ref[[]any] {
	return Child[[]any](r.Ref, "patches")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) PatchesJson6902() Ref[[]any] {
	return Child[[]any](r.Ref, "patchesJson6902")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) PatchesStrategicMerge() Ref[[]any] {
	return Child[[]any](r.Ref, "patchesStrategicMerge")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) Images() Ref[[]any] {
	return Child[[]any](r.Ref, "images")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) Replicas() Ref[[]any] {
	return Child[[]any](r.Ref, "replicas")
}

// HelmRenderParamsOptionsPostRender is generated.
type HelmRenderParamsOptionsPostRender struct {
	ValOf[HelmRenderParamsOptionsPostRender] `json:"-"`
	// CUE template evaluated once per rendered resource, with that resource bound to context.resource; its `patch` field is merged back into the resource. Producing no `patch` leaves the resource untouched.
	Cue Val[HelmRenderParamsOptionsPostRenderCue] `json:"cue,omitzero"`
	// Kustomize patches
	Kustomize Val[HelmRenderParamsOptionsPostRenderKustomize] `json:"kustomize,omitzero"`
}

// HelmRenderParamsOptionsPostRenderRef reads a HelmRenderParamsOptionsPostRender through its fields.
type HelmRenderParamsOptionsPostRenderRef struct {
	Ref[HelmRenderParamsOptionsPostRender]
}

// HelmRenderParamsOptionsPostRenderAt reads r through its fields.
func HelmRenderParamsOptionsPostRenderAt(r Ref[HelmRenderParamsOptionsPostRender]) HelmRenderParamsOptionsPostRenderRef {
	return HelmRenderParamsOptionsPostRenderRef{r}
}

func (r HelmRenderParamsOptionsPostRenderRef) Cue_() HelmRenderParamsOptionsPostRenderCueRef {
	return HelmRenderParamsOptionsPostRenderCueAt(Child[HelmRenderParamsOptionsPostRenderCue](r.Ref, "cue"))
}

func (r HelmRenderParamsOptionsPostRenderRef) Kustomize() HelmRenderParamsOptionsPostRenderKustomizeRef {
	return HelmRenderParamsOptionsPostRenderKustomizeAt(Child[HelmRenderParamsOptionsPostRenderKustomize](r.Ref, "kustomize"))
}

// HelmRenderParamsOptions is generated.
type HelmRenderParamsOptions struct {
	ValOf[HelmRenderParamsOptions] `json:"-"`
	// Install CRDs from the chart's crds/ directory
	IncludeCRDs Val[bool] `json:"includeCRDs,omitzero"`
	// Skip test resources
	SkipTests Val[bool] `json:"skipTests,omitzero"`
	// Skip hook resources
	SkipHooks Val[bool] `json:"skipHooks,omitzero"`
	// Create namespace if it doesn't exist
	CreateNamespace Val[bool] `json:"createNamespace,omitzero"`
	// Rendering and wait timeout (Helm SDK uses one value for both)
	Timeout Val[string] `json:"timeout,omitzero"`
	// Revisions to keep (upgrade-only; ignored on first install)
	MaxHistory Val[int] `json:"maxHistory,omitzero"`
	// Rollback on failure
	Atomic Val[bool] `json:"atomic,omitzero"`
	// Wait for resources to become ready
	Wait Val[bool] `json:"wait,omitzero"`
	// Force resource updates
	Force Val[bool] `json:"force,omitzero"`
	// Recreate pods (upgrade-only; ignored on first install)
	RecreatePods Val[bool] `json:"recreatePods,omitzero"`
	// Cleanup on failure (upgrade-only; ignored on first install)
	CleanupOnFail Val[bool] `json:"cleanupOnFail,omitzero"`
	// Cache configuration
	Cache Val[HelmRenderParamsOptionsCache] `json:"cache,omitzero"`
	// Post-rendering configuration
	PostRender Val[HelmRenderParamsOptionsPostRender] `json:"postRender,omitzero"`
}

// HelmRenderParamsOptionsRef reads a HelmRenderParamsOptions through its fields.
type HelmRenderParamsOptionsRef struct{ Ref[HelmRenderParamsOptions] }

// HelmRenderParamsOptionsAt reads r through its fields.
func HelmRenderParamsOptionsAt(r Ref[HelmRenderParamsOptions]) HelmRenderParamsOptionsRef {
	return HelmRenderParamsOptionsRef{r}
}

func (r HelmRenderParamsOptionsRef) IncludeCRDs() Ref[bool] { return Child[bool](r.Ref, "includeCRDs") }

func (r HelmRenderParamsOptionsRef) SkipTests() Ref[bool] { return Child[bool](r.Ref, "skipTests") }

func (r HelmRenderParamsOptionsRef) SkipHooks() Ref[bool] { return Child[bool](r.Ref, "skipHooks") }

func (r HelmRenderParamsOptionsRef) CreateNamespace() Ref[bool] {
	return Child[bool](r.Ref, "createNamespace")
}

func (r HelmRenderParamsOptionsRef) Timeout() Ref[string] { return Child[string](r.Ref, "timeout") }

func (r HelmRenderParamsOptionsRef) MaxHistory() Ref[int] { return Child[int](r.Ref, "maxHistory") }

func (r HelmRenderParamsOptionsRef) Atomic() Ref[bool] { return Child[bool](r.Ref, "atomic") }

func (r HelmRenderParamsOptionsRef) Wait() Ref[bool] { return Child[bool](r.Ref, "wait") }

func (r HelmRenderParamsOptionsRef) Force() Ref[bool] { return Child[bool](r.Ref, "force") }

func (r HelmRenderParamsOptionsRef) RecreatePods() Ref[bool] {
	return Child[bool](r.Ref, "recreatePods")
}

func (r HelmRenderParamsOptionsRef) CleanupOnFail() Ref[bool] {
	return Child[bool](r.Ref, "cleanupOnFail")
}

func (r HelmRenderParamsOptionsRef) Cache() HelmRenderParamsOptionsCacheRef {
	return HelmRenderParamsOptionsCacheAt(Child[HelmRenderParamsOptionsCache](r.Ref, "cache"))
}

func (r HelmRenderParamsOptionsRef) PostRender() HelmRenderParamsOptionsPostRenderRef {
	return HelmRenderParamsOptionsPostRenderAt(Child[HelmRenderParamsOptionsPostRender](r.Ref, "postRender"))
}

// HelmRenderParams is what HelmRender takes.
type HelmRenderParams struct {
	ValOf[HelmRenderParams] `json:"-"`
	// Chart source configuration
	Chart Val[HelmRenderParamsChart] `json:"chart,omitzero"`
	// Release configuration
	Release Val[HelmRenderParamsRelease] `json:"release,omitzero"`
	// Inline values for the chart
	Values Val[map[string]any] `json:"values,omitzero"`
	// Value sources to merge
	ValuesFrom Val[[]HelmRenderParamsValuesFrom] `json:"valuesFrom,omitzero"`
	// KubeVela ownership context — injected as labels on every deployed resource
	Context Val[HelmRenderParamsContext] `json:"context,omitzero"`
	// Rendering options
	Options Val[HelmRenderParamsOptions] `json:"options,omitzero"`
}

// HelmRenderParamsRef reads a HelmRenderParams through its fields.
type HelmRenderParamsRef struct{ Ref[HelmRenderParams] }

// HelmRenderParamsAt reads r through its fields.
func HelmRenderParamsAt(r Ref[HelmRenderParams]) HelmRenderParamsRef { return HelmRenderParamsRef{r} }

func (r HelmRenderParamsRef) Chart() HelmRenderParamsChartRef {
	return HelmRenderParamsChartAt(Child[HelmRenderParamsChart](r.Ref, "chart"))
}

func (r HelmRenderParamsRef) Release() HelmRenderParamsReleaseRef {
	return HelmRenderParamsReleaseAt(Child[HelmRenderParamsRelease](r.Ref, "release"))
}

func (r HelmRenderParamsRef) Values() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "values")
}

func (r HelmRenderParamsRef) ValuesFrom() Ref[[]HelmRenderParamsValuesFrom] {
	return Child[[]HelmRenderParamsValuesFrom](r.Ref, "valuesFrom")
}

func (r HelmRenderParamsRef) Context() HelmRenderParamsContextRef {
	return HelmRenderParamsContextAt(Child[HelmRenderParamsContext](r.Ref, "context"))
}

func (r HelmRenderParamsRef) Options() HelmRenderParamsOptionsRef {
	return HelmRenderParamsOptionsAt(Child[HelmRenderParamsOptions](r.Ref, "options"))
}

// HelmRenderReturnsResources is generated.
type HelmRenderReturnsResources struct {
	ValOf[HelmRenderReturnsResources] `json:"-"`
	ApiVersion                        Val[string]         `json:"apiVersion,omitzero"`
	Kind                              Val[string]         `json:"kind,omitzero"`
	Metadata                          Val[map[string]any] `json:"metadata,omitzero"`
}

// HelmRenderReturnsResourcesRef reads a HelmRenderReturnsResources through its fields.
type HelmRenderReturnsResourcesRef struct {
	Ref[HelmRenderReturnsResources]
}

// HelmRenderReturnsResourcesAt reads r through its fields.
func HelmRenderReturnsResourcesAt(r Ref[HelmRenderReturnsResources]) HelmRenderReturnsResourcesRef {
	return HelmRenderReturnsResourcesRef{r}
}

func (r HelmRenderReturnsResourcesRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

func (r HelmRenderReturnsResourcesRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r HelmRenderReturnsResourcesRef) Metadata() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "metadata")
}

// HelmRenderReturns is what HelmRender returns.
type HelmRenderReturns struct {
	ValOf[HelmRenderReturns] `json:"-"`
	// Rendered Kubernetes resources
	Resources Val[[]HelmRenderReturnsResources] `json:"resources,omitzero"`
	// Chart notes
	Notes Val[string] `json:"notes,omitzero"`
}

// HelmRenderReturnsRef reads a HelmRenderReturns through its fields.
type HelmRenderReturnsRef struct{ Ref[HelmRenderReturns] }

// HelmRenderReturnsAt reads r through its fields.
func HelmRenderReturnsAt(r Ref[HelmRenderReturns]) HelmRenderReturnsRef {
	return HelmRenderReturnsRef{r}
}

func (r HelmRenderReturnsRef) Resources() Ref[[]HelmRenderReturnsResources] {
	return Child[[]HelmRenderReturnsResources](r.Ref, "resources")
}

func (r HelmRenderReturnsRef) Notes() Ref[string] { return Child[string](r.Ref, "notes") }

// HelmRender is the action helm.#Render of vela/helm.
var HelmRender = NewAction[HelmRenderParams, HelmRenderReturns, HelmRenderReturnsRef]("vela/helm", "helm.#Render", HelmRenderReturnsAt)

// HttpHTTPDoParamsRequestRatelimiter is generated.
type HttpHTTPDoParamsRequestRatelimiter struct {
	ValOf[HttpHTTPDoParamsRequestRatelimiter] `json:"-"`
	Limit                                     Val[int]    `json:"limit,omitzero"`
	Period                                    Val[string] `json:"period,omitzero"`
}

// HttpHTTPDoParamsRequestRatelimiterRef reads a HttpHTTPDoParamsRequestRatelimiter through its fields.
type HttpHTTPDoParamsRequestRatelimiterRef struct {
	Ref[HttpHTTPDoParamsRequestRatelimiter]
}

// HttpHTTPDoParamsRequestRatelimiterAt reads r through its fields.
func HttpHTTPDoParamsRequestRatelimiterAt(r Ref[HttpHTTPDoParamsRequestRatelimiter]) HttpHTTPDoParamsRequestRatelimiterRef {
	return HttpHTTPDoParamsRequestRatelimiterRef{r}
}

func (r HttpHTTPDoParamsRequestRatelimiterRef) Limit() Ref[int] { return Child[int](r.Ref, "limit") }

func (r HttpHTTPDoParamsRequestRatelimiterRef) Period() Ref[string] {
	return Child[string](r.Ref, "period")
}

// HttpHTTPDoParamsRequestHeadersFromSecret is generated.
type HttpHTTPDoParamsRequestHeadersFromSecret struct {
	ValOf[HttpHTTPDoParamsRequestHeadersFromSecret] `json:"-"`
	Header                                          Val[string] `json:"header,omitzero"`
	Secret                                          Val[string] `json:"secret,omitzero"`
	Key                                             Val[string] `json:"key,omitzero"`
}

// HttpHTTPDoParamsRequestHeadersFromSecretRef reads a HttpHTTPDoParamsRequestHeadersFromSecret through its fields.
type HttpHTTPDoParamsRequestHeadersFromSecretRef struct {
	Ref[HttpHTTPDoParamsRequestHeadersFromSecret]
}

// HttpHTTPDoParamsRequestHeadersFromSecretAt reads r through its fields.
func HttpHTTPDoParamsRequestHeadersFromSecretAt(r Ref[HttpHTTPDoParamsRequestHeadersFromSecret]) HttpHTTPDoParamsRequestHeadersFromSecretRef {
	return HttpHTTPDoParamsRequestHeadersFromSecretRef{r}
}

func (r HttpHTTPDoParamsRequestHeadersFromSecretRef) Header() Ref[string] {
	return Child[string](r.Ref, "header")
}

func (r HttpHTTPDoParamsRequestHeadersFromSecretRef) Secret() Ref[string] {
	return Child[string](r.Ref, "secret")
}

func (r HttpHTTPDoParamsRequestHeadersFromSecretRef) Key() Ref[string] {
	return Child[string](r.Ref, "key")
}

// HttpHTTPDoParamsRequest is generated.
type HttpHTTPDoParamsRequest struct {
	ValOf[HttpHTTPDoParamsRequest] `json:"-"`
	// The timeout of this request, greater than 0 and at most the controller's maximum (60s by default); 3s when unset, or the maximum when that is lower
	Timeout Val[string] `json:"timeout,omitzero"`
	// The request body
	Body Val[string] `json:"body,omitzero"`
	// The header of the request
	Header Val[map[string]string] `json:"header,omitzero"`
	// The trailer of the request
	Trailer Val[map[string]string] `json:"trailer,omitzero"`
	// The rate limiter of the request
	Ratelimiter Val[HttpHTTPDoParamsRequestRatelimiter] `json:"ratelimiter,omitzero"`
	// Headers whose values are resolved from Kubernetes Secrets
	HeadersFromSecret Val[[]HttpHTTPDoParamsRequestHeadersFromSecret] `json:"headersFromSecret,omitzero"`
}

// HttpHTTPDoParamsRequestRef reads a HttpHTTPDoParamsRequest through its fields.
type HttpHTTPDoParamsRequestRef struct{ Ref[HttpHTTPDoParamsRequest] }

// HttpHTTPDoParamsRequestAt reads r through its fields.
func HttpHTTPDoParamsRequestAt(r Ref[HttpHTTPDoParamsRequest]) HttpHTTPDoParamsRequestRef {
	return HttpHTTPDoParamsRequestRef{r}
}

func (r HttpHTTPDoParamsRequestRef) Timeout() Ref[string] { return Child[string](r.Ref, "timeout") }

func (r HttpHTTPDoParamsRequestRef) Body() Ref[string] { return Child[string](r.Ref, "body") }

func (r HttpHTTPDoParamsRequestRef) Header() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "header")
}

func (r HttpHTTPDoParamsRequestRef) Trailer() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "trailer")
}

func (r HttpHTTPDoParamsRequestRef) Ratelimiter() HttpHTTPDoParamsRequestRatelimiterRef {
	return HttpHTTPDoParamsRequestRatelimiterAt(Child[HttpHTTPDoParamsRequestRatelimiter](r.Ref, "ratelimiter"))
}

func (r HttpHTTPDoParamsRequestRef) HeadersFromSecret() Ref[[]HttpHTTPDoParamsRequestHeadersFromSecret] {
	return Child[[]HttpHTTPDoParamsRequestHeadersFromSecret](r.Ref, "headersFromSecret")
}

// HttpHTTPDoParamsTls_config is generated.
type HttpHTTPDoParamsTls_config struct {
	ValOf[HttpHTTPDoParamsTls_config] `json:"-"`
	Secret                            Val[string] `json:"secret,omitzero"`
	Namespace                         Val[string] `json:"namespace,omitzero"`
}

// HttpHTTPDoParamsTls_configRef reads a HttpHTTPDoParamsTls_config through its fields.
type HttpHTTPDoParamsTls_configRef struct {
	Ref[HttpHTTPDoParamsTls_config]
}

// HttpHTTPDoParamsTls_configAt reads r through its fields.
func HttpHTTPDoParamsTls_configAt(r Ref[HttpHTTPDoParamsTls_config]) HttpHTTPDoParamsTls_configRef {
	return HttpHTTPDoParamsTls_configRef{r}
}

func (r HttpHTTPDoParamsTls_configRef) Secret() Ref[string] { return Child[string](r.Ref, "secret") }

func (r HttpHTTPDoParamsTls_configRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// HttpHTTPDoParams is what HttpHTTPDo takes.
type HttpHTTPDoParams struct {
	ValOf[HttpHTTPDoParams] `json:"-"`
	// The method of HTTP request
	Method Val[string] `json:"method,omitzero"`
	// The url to request
	Url Val[string] `json:"url,omitzero"`
	// The request config
	Request    Val[HttpHTTPDoParamsRequest]    `json:"request,omitzero"`
	Tls_config Val[HttpHTTPDoParamsTls_config] `json:"tls_config,omitzero"`
}

// HttpHTTPDoParamsRef reads a HttpHTTPDoParams through its fields.
type HttpHTTPDoParamsRef struct{ Ref[HttpHTTPDoParams] }

// HttpHTTPDoParamsAt reads r through its fields.
func HttpHTTPDoParamsAt(r Ref[HttpHTTPDoParams]) HttpHTTPDoParamsRef { return HttpHTTPDoParamsRef{r} }

func (r HttpHTTPDoParamsRef) Method() Ref[string] { return Child[string](r.Ref, "method") }

func (r HttpHTTPDoParamsRef) Url() Ref[string] { return Child[string](r.Ref, "url") }

func (r HttpHTTPDoParamsRef) Request() HttpHTTPDoParamsRequestRef {
	return HttpHTTPDoParamsRequestAt(Child[HttpHTTPDoParamsRequest](r.Ref, "request"))
}

func (r HttpHTTPDoParamsRef) Tls_config() HttpHTTPDoParamsTls_configRef {
	return HttpHTTPDoParamsTls_configAt(Child[HttpHTTPDoParamsTls_config](r.Ref, "tls_config"))
}

// HttpHTTPDoReturns is what HttpHTTPDo returns.
type HttpHTTPDoReturns struct {
	ValOf[HttpHTTPDoReturns] `json:"-"`
	// The body of the response
	Body Val[string] `json:"body,omitzero"`
	// The header of the response
	Header Val[map[string][]string] `json:"header,omitzero"`
	// The trailer of the response
	Trailer Val[map[string][]string] `json:"trailer,omitzero"`
	// The status code of the response
	StatusCode Val[int] `json:"statusCode,omitzero"`
}

// HttpHTTPDoReturnsRef reads a HttpHTTPDoReturns through its fields.
type HttpHTTPDoReturnsRef struct{ Ref[HttpHTTPDoReturns] }

// HttpHTTPDoReturnsAt reads r through its fields.
func HttpHTTPDoReturnsAt(r Ref[HttpHTTPDoReturns]) HttpHTTPDoReturnsRef {
	return HttpHTTPDoReturnsRef{r}
}

func (r HttpHTTPDoReturnsRef) Body() Ref[string] { return Child[string](r.Ref, "body") }

func (r HttpHTTPDoReturnsRef) Header() Ref[map[string][]string] {
	return Child[map[string][]string](r.Ref, "header")
}

func (r HttpHTTPDoReturnsRef) Trailer() Ref[map[string][]string] {
	return Child[map[string][]string](r.Ref, "trailer")
}

func (r HttpHTTPDoReturnsRef) StatusCode() Ref[int] { return Child[int](r.Ref, "statusCode") }

// HttpHTTPDo is the action http.#HTTPDo of vela/http.
var HttpHTTPDo = NewAction[HttpHTTPDoParams, HttpHTTPDoReturns, HttpHTTPDoReturnsRef]("vela/http", "http.#HTTPDo", HttpHTTPDoReturnsAt)

// KubeApplyParams is what KubeApply takes.
type KubeApplyParams struct {
	ValOf[KubeApplyParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to apply
	Value Val[map[string]any] `json:"value,omitzero"`
	// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

// KubeApplyParamsRef reads a KubeApplyParams through its fields.
type KubeApplyParamsRef struct{ Ref[KubeApplyParams] }

// KubeApplyParamsAt reads r through its fields.
func KubeApplyParamsAt(r Ref[KubeApplyParams]) KubeApplyParamsRef { return KubeApplyParamsRef{r} }

func (r KubeApplyParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeApplyParamsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

func (r KubeApplyParamsRef) Patch() Ref[map[string]any] { return Child[map[string]any](r.Ref, "patch") }

// KubeApplyReturns is what KubeApply returns.
type KubeApplyReturns struct {
	ValOf[KubeApplyReturns] `json:"-"`
	// The resource after applied will be filled in this field after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

// KubeApplyReturnsRef reads a KubeApplyReturns through its fields.
type KubeApplyReturnsRef struct{ Ref[KubeApplyReturns] }

// KubeApplyReturnsAt reads r through its fields.
func KubeApplyReturnsAt(r Ref[KubeApplyReturns]) KubeApplyReturnsRef { return KubeApplyReturnsRef{r} }

func (r KubeApplyReturnsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r KubeApplyReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeApply is the action kube.#Apply of vela/kube.
var KubeApply = NewAction[KubeApplyParams, KubeApplyReturns, KubeApplyReturnsRef]("vela/kube", "kube.#Apply", KubeApplyReturnsAt)

// KubeApplyParamsOf is KubeApplyParams with its value a W.
type KubeApplyParamsOf[W any] struct {
	ValOf[KubeApplyParamsOf[W]] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to apply
	Value Val[W] `json:"value,omitzero"`
	// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

// KubeApplyReturnsOf reads what KubeApplyOf returns, its value through WR.
type KubeApplyReturnsOf[W, WR any] struct {
	Ref[KubeApplyReturns]
	at func(Ref[W]) WR
}

func (r KubeApplyReturnsOf[W, WR]) Value() WR { return r.at(Child[W](r.Ref, "value")) }

func (r KubeApplyReturnsOf[W, WR]) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeApplyOf is KubeApply taking and returning a W, read through at: KubeApplyOf(DeploymentAt).
func KubeApplyOf[W, WR any](at func(Ref[W]) WR) Action[KubeApplyParamsOf[W], KubeApplyReturns, KubeApplyReturnsOf[W, WR]] {
	return NewAction[KubeApplyParamsOf[W]]("vela/kube", "kube.#Apply", func(r Ref[KubeApplyReturns]) KubeApplyReturnsOf[W, WR] { return KubeApplyReturnsOf[W, WR]{r, at} })
}

// KubePatchParams is what KubePatch takes.
type KubePatchParams struct {
	ValOf[KubePatchParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to patch, we'll first get the resource from the cluster, then apply the patcher to it
	Value Val[map[string]any] `json:"value,omitzero"`
	// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

// KubePatchParamsRef reads a KubePatchParams through its fields.
type KubePatchParamsRef struct{ Ref[KubePatchParams] }

// KubePatchParamsAt reads r through its fields.
func KubePatchParamsAt(r Ref[KubePatchParams]) KubePatchParamsRef { return KubePatchParamsRef{r} }

func (r KubePatchParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubePatchParamsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

func (r KubePatchParamsRef) Patch() Ref[map[string]any] { return Child[map[string]any](r.Ref, "patch") }

// KubePatchReturns is what KubePatch returns.
type KubePatchReturns struct {
	ValOf[KubePatchReturns] `json:"-"`
	// The resource after patched will be filled in this field after the action is executed
	Result Val[map[string]any] `json:"result,omitzero"`
}

// KubePatchReturnsRef reads a KubePatchReturns through its fields.
type KubePatchReturnsRef struct{ Ref[KubePatchReturns] }

// KubePatchReturnsAt reads r through its fields.
func KubePatchReturnsAt(r Ref[KubePatchReturns]) KubePatchReturnsRef { return KubePatchReturnsRef{r} }

func (r KubePatchReturnsRef) Result() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "result")
}

// KubePatch is the action kube.#Patch of vela/kube.
var KubePatch = NewAction[KubePatchParams, KubePatchReturns, KubePatchReturnsRef]("vela/kube", "kube.#Patch", KubePatchReturnsAt)

// KubeApplyInParallelParams is what KubeApplyInParallel takes.
type KubeApplyInParallelParams struct {
	ValOf[KubeApplyInParallelParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resources to apply in parallel
	Value Val[[]map[string]any] `json:"value,omitzero"`
}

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
	ValOf[KubeApplyInParallelReturns] `json:"-"`
	// The resource after applied will be filled in this field after the action is executed
	Value Val[[]map[string]any] `json:"value,omitzero"`
}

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
var KubeApplyInParallel = NewAction[KubeApplyInParallelParams, KubeApplyInParallelReturns, KubeApplyInParallelReturnsRef]("vela/kube", "kube.#ApplyInParallel", KubeApplyInParallelReturnsAt)

// KubeReadParams is what KubeRead takes.
type KubeReadParams struct {
	ValOf[KubeReadParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to read, this field will be filled with the resource read from the cluster after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
}

// KubeReadParamsRef reads a KubeReadParams through its fields.
type KubeReadParamsRef struct{ Ref[KubeReadParams] }

// KubeReadParamsAt reads r through its fields.
func KubeReadParamsAt(r Ref[KubeReadParams]) KubeReadParamsRef { return KubeReadParamsRef{r} }

func (r KubeReadParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r KubeReadParamsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

// KubeReadReturns is what KubeRead returns.
type KubeReadReturns struct {
	ValOf[KubeReadReturns] `json:"-"`
	// The read resource will be filled in this field after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

// KubeReadReturnsRef reads a KubeReadReturns through its fields.
type KubeReadReturnsRef struct{ Ref[KubeReadReturns] }

// KubeReadReturnsAt reads r through its fields.
func KubeReadReturnsAt(r Ref[KubeReadReturns]) KubeReadReturnsRef { return KubeReadReturnsRef{r} }

func (r KubeReadReturnsRef) Value() Ref[map[string]any] { return Child[map[string]any](r.Ref, "value") }

func (r KubeReadReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeRead is the action kube.#Read of vela/kube.
var KubeRead = NewAction[KubeReadParams, KubeReadReturns, KubeReadReturnsRef]("vela/kube", "kube.#Read", KubeReadReturnsAt)

// KubeReadParamsOf is KubeReadParams with its value a W.
type KubeReadParamsOf[W any] struct {
	ValOf[KubeReadParamsOf[W]] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to read, this field will be filled with the resource read from the cluster after the action is executed
	Value Val[W] `json:"value,omitzero"`
}

// KubeReadReturnsOf reads what KubeReadOf returns, its value through WR.
type KubeReadReturnsOf[W, WR any] struct {
	Ref[KubeReadReturns]
	at func(Ref[W]) WR
}

func (r KubeReadReturnsOf[W, WR]) Value() WR { return r.at(Child[W](r.Ref, "value")) }

func (r KubeReadReturnsOf[W, WR]) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeReadOf is KubeRead taking and returning a W, read through at: KubeReadOf(DeploymentAt).
func KubeReadOf[W, WR any](at func(Ref[W]) WR) Action[KubeReadParamsOf[W], KubeReadReturns, KubeReadReturnsOf[W, WR]] {
	return NewAction[KubeReadParamsOf[W]]("vela/kube", "kube.#Read", func(r Ref[KubeReadReturns]) KubeReadReturnsOf[W, WR] { return KubeReadReturnsOf[W, WR]{r, at} })
}

// KubeListParamsResource is generated.
type KubeListParamsResource struct {
	ValOf[KubeListParamsResource] `json:"-"`
	// The api version of the resource
	ApiVersion Val[string] `json:"apiVersion,omitzero"`
	// The kind of the resource
	Kind Val[string] `json:"kind,omitzero"`
}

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
	ValOf[KubeListParamsFilter] `json:"-"`
	// The namespace to list the resources
	Namespace Val[string] `json:"namespace,omitzero"`
	// The label selector to filter the resources
	MatchingLabels Val[map[string]any] `json:"matchingLabels,omitzero"`
}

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
	ValOf[KubeListParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to list
	Resource Val[KubeListParamsResource] `json:"resource,omitzero"`
	// The filter to list the resources
	Filter Val[KubeListParamsFilter] `json:"filter,omitzero"`
}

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
	ValOf[KubeListReturns] `json:"-"`
	// The listed resources will be filled in this field after the action is executed
	Values Val[map[string]any] `json:"values,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

// KubeListReturnsRef reads a KubeListReturns through its fields.
type KubeListReturnsRef struct{ Ref[KubeListReturns] }

// KubeListReturnsAt reads r through its fields.
func KubeListReturnsAt(r Ref[KubeListReturns]) KubeListReturnsRef { return KubeListReturnsRef{r} }

func (r KubeListReturnsRef) Values() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "values")
}

func (r KubeListReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// KubeList is the action kube.#List of vela/kube.
var KubeList = NewAction[KubeListParams, KubeListReturns, KubeListReturnsRef]("vela/kube", "kube.#List", KubeListReturnsAt)

// KubeDeleteParamsValueMetadata is generated.
type KubeDeleteParamsValueMetadata struct {
	ValOf[KubeDeleteParamsValueMetadata] `json:"-"`
	// The name of the resource
	Name Val[string] `json:"name,omitzero"`
	// The namespace of the resource
	Namespace Val[string] `json:"namespace,omitzero"`
}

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
	ValOf[KubeDeleteParamsValue] `json:"-"`
	// The api version of the resource
	ApiVersion Val[string] `json:"apiVersion,omitzero"`
	// The kind of the resource
	Kind Val[string] `json:"kind,omitzero"`
	// The metadata of the resource
	Metadata Val[KubeDeleteParamsValueMetadata] `json:"metadata,omitzero"`
}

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
	ValOf[KubeDeleteParamsFilter] `json:"-"`
	// The namespace to list the resources
	Namespace Val[string] `json:"namespace,omitzero"`
	// The label selector to filter the resources
	MatchingLabels Val[map[string]any] `json:"matchingLabels,omitzero"`
}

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
	ValOf[KubeDeleteParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The resource to delete
	Value Val[KubeDeleteParamsValue] `json:"value,omitzero"`
	// The filter to delete the resources
	Filter Val[KubeDeleteParamsFilter] `json:"filter,omitzero"`
}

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
	ValOf[KubeDeleteReturns] `json:"-"`
	// The deleted resource will be filled in this field after the action is executed
	Value Val[map[string]any] `json:"value,omitzero"`
	// The error message if the action failed
	Err Val[string] `json:"err,omitzero"`
}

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
var KubeDelete = NewAction[KubeDeleteParams, KubeDeleteReturns, KubeDeleteReturnsRef]("vela/kube", "kube.#Delete", KubeDeleteReturnsAt)

// MetricsPromCheckParams is what MetricsPromCheck takes.
type MetricsPromCheckParams struct {
	ValOf[MetricsPromCheckParams] `json:"-"`
	Query                         Val[string] `json:"query,omitzero"`
	MetricEndpoint                Val[string] `json:"metricEndpoint,omitzero"`
	Condition                     Val[string] `json:"condition,omitzero"`
	FailDuration                  Val[string] `json:"failDuration,omitzero"`
	Duration                      Val[string] `json:"duration,omitzero"`
}

// MetricsPromCheckParamsRef reads a MetricsPromCheckParams through its fields.
type MetricsPromCheckParamsRef struct{ Ref[MetricsPromCheckParams] }

// MetricsPromCheckParamsAt reads r through its fields.
func MetricsPromCheckParamsAt(r Ref[MetricsPromCheckParams]) MetricsPromCheckParamsRef {
	return MetricsPromCheckParamsRef{r}
}

func (r MetricsPromCheckParamsRef) Query() Ref[string] { return Child[string](r.Ref, "query") }

func (r MetricsPromCheckParamsRef) MetricEndpoint() Ref[string] {
	return Child[string](r.Ref, "metricEndpoint")
}

func (r MetricsPromCheckParamsRef) Condition() Ref[string] { return Child[string](r.Ref, "condition") }

func (r MetricsPromCheckParamsRef) FailDuration() Ref[string] {
	return Child[string](r.Ref, "failDuration")
}

func (r MetricsPromCheckParamsRef) Duration() Ref[string] { return Child[string](r.Ref, "duration") }

// MetricsPromCheckReturns is what MetricsPromCheck returns.
type MetricsPromCheckReturns struct {
	ValOf[MetricsPromCheckReturns] `json:"-"`
	Message                        Val[string] `json:"message,omitzero"`
	Failed                         Val[bool]   `json:"failed,omitzero"`
	Result                         Val[bool]   `json:"result,omitzero"`
}

// MetricsPromCheckReturnsRef reads a MetricsPromCheckReturns through its fields.
type MetricsPromCheckReturnsRef struct{ Ref[MetricsPromCheckReturns] }

// MetricsPromCheckReturnsAt reads r through its fields.
func MetricsPromCheckReturnsAt(r Ref[MetricsPromCheckReturns]) MetricsPromCheckReturnsRef {
	return MetricsPromCheckReturnsRef{r}
}

func (r MetricsPromCheckReturnsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

func (r MetricsPromCheckReturnsRef) Failed() Ref[bool] { return Child[bool](r.Ref, "failed") }

func (r MetricsPromCheckReturnsRef) Result() Ref[bool] { return Child[bool](r.Ref, "result") }

// MetricsPromCheck is the action metrics.#PromCheck of vela/metrics.
var MetricsPromCheck = NewAction[MetricsPromCheckParams, MetricsPromCheckReturns, MetricsPromCheckReturnsRef]("vela/metrics", "metrics.#PromCheck", MetricsPromCheckReturnsAt)

// MulticlusterListClustersParams is what MulticlusterListClusters takes.
type MulticlusterListClustersParams struct {
	ValOf[MulticlusterListClustersParams] `json:"-"`
}

// MulticlusterListClustersParamsRef reads a MulticlusterListClustersParams through its fields.
type MulticlusterListClustersParamsRef struct {
	Ref[MulticlusterListClustersParams]
}

// MulticlusterListClustersParamsAt reads r through its fields.
func MulticlusterListClustersParamsAt(r Ref[MulticlusterListClustersParams]) MulticlusterListClustersParamsRef {
	return MulticlusterListClustersParamsRef{r}
}

// MulticlusterListClustersReturnsOutputs is generated.
type MulticlusterListClustersReturnsOutputs struct {
	ValOf[MulticlusterListClustersReturnsOutputs] `json:"-"`
	Clusters                                      Val[[]string] `json:"clusters,omitzero"`
}

// MulticlusterListClustersReturnsOutputsRef reads a MulticlusterListClustersReturnsOutputs through its fields.
type MulticlusterListClustersReturnsOutputsRef struct {
	Ref[MulticlusterListClustersReturnsOutputs]
}

// MulticlusterListClustersReturnsOutputsAt reads r through its fields.
func MulticlusterListClustersReturnsOutputsAt(r Ref[MulticlusterListClustersReturnsOutputs]) MulticlusterListClustersReturnsOutputsRef {
	return MulticlusterListClustersReturnsOutputsRef{r}
}

func (r MulticlusterListClustersReturnsOutputsRef) Clusters() Ref[[]string] {
	return Child[[]string](r.Ref, "clusters")
}

// MulticlusterListClustersReturns is what MulticlusterListClusters returns.
type MulticlusterListClustersReturns struct {
	ValOf[MulticlusterListClustersReturns] `json:"-"`
	Outputs                                Val[MulticlusterListClustersReturnsOutputs] `json:"outputs,omitzero"`
}

// MulticlusterListClustersReturnsRef reads a MulticlusterListClustersReturns through its fields.
type MulticlusterListClustersReturnsRef struct {
	Ref[MulticlusterListClustersReturns]
}

// MulticlusterListClustersReturnsAt reads r through its fields.
func MulticlusterListClustersReturnsAt(r Ref[MulticlusterListClustersReturns]) MulticlusterListClustersReturnsRef {
	return MulticlusterListClustersReturnsRef{r}
}

func (r MulticlusterListClustersReturnsRef) Outputs() MulticlusterListClustersReturnsOutputsRef {
	return MulticlusterListClustersReturnsOutputsAt(Child[MulticlusterListClustersReturnsOutputs](r.Ref, "outputs"))
}

// MulticlusterListClusters is the action multicluster.#ListClusters of vela/multicluster.
var MulticlusterListClusters = NewAction[MulticlusterListClustersParams, MulticlusterListClustersReturns, MulticlusterListClustersReturnsRef]("vela/multicluster", "multicluster.#ListClusters", MulticlusterListClustersReturnsAt)

// MulticlusterGetPlacementsFromTopologyPoliciesParams is what MulticlusterGetPlacementsFromTopologyPolicies takes.
type MulticlusterGetPlacementsFromTopologyPoliciesParams struct {
	ValOf[MulticlusterGetPlacementsFromTopologyPoliciesParams] `json:"-"`
	Policies                                                   Val[[]string] `json:"policies,omitzero"`
}

// MulticlusterGetPlacementsFromTopologyPoliciesParamsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesParams through its fields.
type MulticlusterGetPlacementsFromTopologyPoliciesParamsRef struct {
	Ref[MulticlusterGetPlacementsFromTopologyPoliciesParams]
}

// MulticlusterGetPlacementsFromTopologyPoliciesParamsAt reads r through its fields.
func MulticlusterGetPlacementsFromTopologyPoliciesParamsAt(r Ref[MulticlusterGetPlacementsFromTopologyPoliciesParams]) MulticlusterGetPlacementsFromTopologyPoliciesParamsRef {
	return MulticlusterGetPlacementsFromTopologyPoliciesParamsRef{r}
}

func (r MulticlusterGetPlacementsFromTopologyPoliciesParamsRef) Policies() Ref[[]string] {
	return Child[[]string](r.Ref, "policies")
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements is generated.
type MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements struct {
	ValOf[MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements] `json:"-"`
	Cluster                                                               Val[string] `json:"cluster,omitzero"`
	Namespace                                                             Val[string] `json:"namespace,omitzero"`
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements through its fields.
type MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef struct {
	Ref[MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements]
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsAt reads r through its fields.
func MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsAt(r Ref[MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements]) MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef {
	return MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef{r}
}

func (r MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturns is what MulticlusterGetPlacementsFromTopologyPolicies returns.
type MulticlusterGetPlacementsFromTopologyPoliciesReturns struct {
	ValOf[MulticlusterGetPlacementsFromTopologyPoliciesReturns] `json:"-"`
	Placements                                                  Val[[]MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements] `json:"placements,omitzero"`
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesReturns through its fields.
type MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef struct {
	Ref[MulticlusterGetPlacementsFromTopologyPoliciesReturns]
}

// MulticlusterGetPlacementsFromTopologyPoliciesReturnsAt reads r through its fields.
func MulticlusterGetPlacementsFromTopologyPoliciesReturnsAt(r Ref[MulticlusterGetPlacementsFromTopologyPoliciesReturns]) MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef {
	return MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef{r}
}

func (r MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef) Placements() Ref[[]MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements] {
	return Child[[]MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements](r.Ref, "placements")
}

// MulticlusterGetPlacementsFromTopologyPolicies is the action multicluster.#GetPlacementsFromTopologyPolicies of vela/multicluster.
var MulticlusterGetPlacementsFromTopologyPolicies = NewAction[MulticlusterGetPlacementsFromTopologyPoliciesParams, MulticlusterGetPlacementsFromTopologyPoliciesReturns, MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef]("vela/multicluster", "multicluster.#GetPlacementsFromTopologyPolicies", MulticlusterGetPlacementsFromTopologyPoliciesReturnsAt)

// MulticlusterDeployParams is what MulticlusterDeploy takes.
type MulticlusterDeployParams struct {
	ValOf[MulticlusterDeployParams] `json:"-"`
	Policies                        Val[[]string] `json:"policies,omitzero"`
	Parallelism                     Val[int]      `json:"parallelism,omitzero"`
	IgnoreTerraformComponent        Val[bool]     `json:"ignoreTerraformComponent,omitzero"`
	InlinePolicies                  Val[any]      `json:"inlinePolicies,omitzero"`
}

// MulticlusterDeployParamsRef reads a MulticlusterDeployParams through its fields.
type MulticlusterDeployParamsRef struct{ Ref[MulticlusterDeployParams] }

// MulticlusterDeployParamsAt reads r through its fields.
func MulticlusterDeployParamsAt(r Ref[MulticlusterDeployParams]) MulticlusterDeployParamsRef {
	return MulticlusterDeployParamsRef{r}
}

func (r MulticlusterDeployParamsRef) Policies() Ref[[]string] {
	return Child[[]string](r.Ref, "policies")
}

func (r MulticlusterDeployParamsRef) Parallelism() Ref[int] { return Child[int](r.Ref, "parallelism") }

func (r MulticlusterDeployParamsRef) IgnoreTerraformComponent() Ref[bool] {
	return Child[bool](r.Ref, "ignoreTerraformComponent")
}

func (r MulticlusterDeployParamsRef) InlinePolicies() Ref[any] {
	return Child[any](r.Ref, "inlinePolicies")
}

// MulticlusterDeployReturns is what MulticlusterDeploy returns.
type MulticlusterDeployReturns struct {
	ValOf[MulticlusterDeployReturns] `json:"-"`
}

// MulticlusterDeployReturnsRef reads a MulticlusterDeployReturns through its fields.
type MulticlusterDeployReturnsRef struct{ Ref[MulticlusterDeployReturns] }

// MulticlusterDeployReturnsAt reads r through its fields.
func MulticlusterDeployReturnsAt(r Ref[MulticlusterDeployReturns]) MulticlusterDeployReturnsRef {
	return MulticlusterDeployReturnsRef{r}
}

// MulticlusterDeploy is the action multicluster.#Deploy of vela/multicluster.
var MulticlusterDeploy = NewAction[MulticlusterDeployParams, MulticlusterDeployReturns, MulticlusterDeployReturnsRef]("vela/multicluster", "multicluster.#Deploy", MulticlusterDeployReturnsAt)

// OamApplyComponentParams is what OamApplyComponent takes.
type OamApplyComponentParams struct {
	ValOf[OamApplyComponentParams] `json:"-"`
	// The cluster to use
	Cluster Val[string] `json:"cluster,omitzero"`
	// The env to use
	Env Val[string] `json:"env,omitzero"`
	// The namespace to apply
	Namespace Val[string] `json:"namespace,omitzero"`
	// Whether to wait healthy of the applied component
	WaitHealthy Val[bool] `json:"waitHealthy,omitzero"`
	// The value of the component resource
	Value Val[map[string]any] `json:"value,omitzero"`
	// The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

// OamApplyComponentParamsRef reads a OamApplyComponentParams through its fields.
type OamApplyComponentParamsRef struct{ Ref[OamApplyComponentParams] }

// OamApplyComponentParamsAt reads r through its fields.
func OamApplyComponentParamsAt(r Ref[OamApplyComponentParams]) OamApplyComponentParamsRef {
	return OamApplyComponentParamsRef{r}
}

func (r OamApplyComponentParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r OamApplyComponentParamsRef) Env() Ref[string] { return Child[string](r.Ref, "env") }

func (r OamApplyComponentParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r OamApplyComponentParamsRef) WaitHealthy() Ref[bool] { return Child[bool](r.Ref, "waitHealthy") }

func (r OamApplyComponentParamsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r OamApplyComponentParamsRef) Patch() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "patch")
}

// OamApplyComponentReturns is what OamApplyComponent returns.
type OamApplyComponentReturns struct {
	ValOf[OamApplyComponentReturns] `json:"-"`
	Output                          Val[map[string]any] `json:"output,omitzero"`
	Outputs                         Val[map[string]any] `json:"outputs,omitzero"`
}

// OamApplyComponentReturnsRef reads a OamApplyComponentReturns through its fields.
type OamApplyComponentReturnsRef struct{ Ref[OamApplyComponentReturns] }

// OamApplyComponentReturnsAt reads r through its fields.
func OamApplyComponentReturnsAt(r Ref[OamApplyComponentReturns]) OamApplyComponentReturnsRef {
	return OamApplyComponentReturnsRef{r}
}

func (r OamApplyComponentReturnsRef) Output() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "output")
}

func (r OamApplyComponentReturnsRef) Outputs() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "outputs")
}

// OamApplyComponent is the action oam.#ApplyComponent of vela/oam.
var OamApplyComponent = NewAction[OamApplyComponentParams, OamApplyComponentReturns, OamApplyComponentReturnsRef]("vela/oam", "oam.#ApplyComponent", OamApplyComponentReturnsAt)

// OamRenderComponentParams is what OamRenderComponent takes.
type OamRenderComponentParams struct {
	ValOf[OamRenderComponentParams] `json:"-"`
	Cluster                         Val[string]         `json:"cluster,omitzero"`
	Env                             Val[string]         `json:"env,omitzero"`
	Namespace                       Val[string]         `json:"namespace,omitzero"`
	Value                           Val[map[string]any] `json:"value,omitzero"`
	Patch                           Val[map[string]any] `json:"patch,omitzero"`
}

// OamRenderComponentParamsRef reads a OamRenderComponentParams through its fields.
type OamRenderComponentParamsRef struct{ Ref[OamRenderComponentParams] }

// OamRenderComponentParamsAt reads r through its fields.
func OamRenderComponentParamsAt(r Ref[OamRenderComponentParams]) OamRenderComponentParamsRef {
	return OamRenderComponentParamsRef{r}
}

func (r OamRenderComponentParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r OamRenderComponentParamsRef) Env() Ref[string] { return Child[string](r.Ref, "env") }

func (r OamRenderComponentParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r OamRenderComponentParamsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r OamRenderComponentParamsRef) Patch() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "patch")
}

// OamRenderComponentReturns is what OamRenderComponent returns.
type OamRenderComponentReturns struct {
	ValOf[OamRenderComponentReturns] `json:"-"`
	Output                           Val[map[string]any] `json:"output,omitzero"`
	Outputs                          Val[map[string]any] `json:"outputs,omitzero"`
}

// OamRenderComponentReturnsRef reads a OamRenderComponentReturns through its fields.
type OamRenderComponentReturnsRef struct{ Ref[OamRenderComponentReturns] }

// OamRenderComponentReturnsAt reads r through its fields.
func OamRenderComponentReturnsAt(r Ref[OamRenderComponentReturns]) OamRenderComponentReturnsRef {
	return OamRenderComponentReturnsRef{r}
}

func (r OamRenderComponentReturnsRef) Output() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "output")
}

func (r OamRenderComponentReturnsRef) Outputs() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "outputs")
}

// OamRenderComponent is the action oam.#RenderComponent of vela/oam.
var OamRenderComponent = NewAction[OamRenderComponentParams, OamRenderComponentReturns, OamRenderComponentReturnsRef]("vela/oam", "oam.#RenderComponent", OamRenderComponentReturnsAt)

// OamLoadComponetsParams is what OamLoadComponets takes.
type OamLoadComponetsParams struct {
	ValOf[OamLoadComponetsParams] `json:"-"`
	// If specify `app`, use specified application to load its component resources otherwise use current application
	App Val[string] `json:"app,omitzero"`
}

// OamLoadComponetsParamsRef reads a OamLoadComponetsParams through its fields.
type OamLoadComponetsParamsRef struct{ Ref[OamLoadComponetsParams] }

// OamLoadComponetsParamsAt reads r through its fields.
func OamLoadComponetsParamsAt(r Ref[OamLoadComponetsParams]) OamLoadComponetsParamsRef {
	return OamLoadComponetsParamsRef{r}
}

func (r OamLoadComponetsParamsRef) App() Ref[string] { return Child[string](r.Ref, "app") }

// OamLoadComponetsReturns is what OamLoadComponets returns.
type OamLoadComponetsReturns struct {
	ValOf[OamLoadComponetsReturns] `json:"-"`
	// The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component
	Value Val[map[string]any] `json:"value,omitzero"`
}

// OamLoadComponetsReturnsRef reads a OamLoadComponetsReturns through its fields.
type OamLoadComponetsReturnsRef struct{ Ref[OamLoadComponetsReturns] }

// OamLoadComponetsReturnsAt reads r through its fields.
func OamLoadComponetsReturnsAt(r Ref[OamLoadComponetsReturns]) OamLoadComponetsReturnsRef {
	return OamLoadComponetsReturnsRef{r}
}

func (r OamLoadComponetsReturnsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

// OamLoadComponets is the action oam.#LoadComponets of vela/oam.
var OamLoadComponets = NewAction[OamLoadComponetsParams, OamLoadComponetsReturns, OamLoadComponetsReturnsRef]("vela/oam", "oam.#LoadComponets", OamLoadComponetsReturnsAt)

// OamLoadPoliciesParams is what OamLoadPolicies takes.
type OamLoadPoliciesParams struct {
	ValOf[OamLoadPoliciesParams] `json:"-"`
	// If specify `app`, use specified application to load its component resources otherwise use current application
	App Val[string] `json:"app,omitzero"`
}

// OamLoadPoliciesParamsRef reads a OamLoadPoliciesParams through its fields.
type OamLoadPoliciesParamsRef struct{ Ref[OamLoadPoliciesParams] }

// OamLoadPoliciesParamsAt reads r through its fields.
func OamLoadPoliciesParamsAt(r Ref[OamLoadPoliciesParams]) OamLoadPoliciesParamsRef {
	return OamLoadPoliciesParamsRef{r}
}

func (r OamLoadPoliciesParamsRef) App() Ref[string] { return Child[string](r.Ref, "app") }

// OamLoadPoliciesReturns is what OamLoadPolicies returns.
type OamLoadPoliciesReturns struct {
	ValOf[OamLoadPoliciesReturns] `json:"-"`
	// The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component
	Value Val[map[string]any] `json:"value,omitzero"`
}

// OamLoadPoliciesReturnsRef reads a OamLoadPoliciesReturns through its fields.
type OamLoadPoliciesReturnsRef struct{ Ref[OamLoadPoliciesReturns] }

// OamLoadPoliciesReturnsAt reads r through its fields.
func OamLoadPoliciesReturnsAt(r Ref[OamLoadPoliciesReturns]) OamLoadPoliciesReturnsRef {
	return OamLoadPoliciesReturnsRef{r}
}

func (r OamLoadPoliciesReturnsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

// OamLoadPolicies is the action oam.#LoadPolicies of vela/oam.
var OamLoadPolicies = NewAction[OamLoadPoliciesParams, OamLoadPoliciesReturns, OamLoadPoliciesReturnsRef]("vela/oam", "oam.#LoadPolicies", OamLoadPoliciesReturnsAt)

// OamLoadComponetsInOrderParams is what OamLoadComponetsInOrder takes.
type OamLoadComponetsInOrderParams struct {
	ValOf[OamLoadComponetsInOrderParams] `json:"-"`
	// If specify `app`, use specified application to load its component resources otherwise use current application
	App Val[string] `json:"app,omitzero"`
}

// OamLoadComponetsInOrderParamsRef reads a OamLoadComponetsInOrderParams through its fields.
type OamLoadComponetsInOrderParamsRef struct {
	Ref[OamLoadComponetsInOrderParams]
}

// OamLoadComponetsInOrderParamsAt reads r through its fields.
func OamLoadComponetsInOrderParamsAt(r Ref[OamLoadComponetsInOrderParams]) OamLoadComponetsInOrderParamsRef {
	return OamLoadComponetsInOrderParamsRef{r}
}

func (r OamLoadComponetsInOrderParamsRef) App() Ref[string] { return Child[string](r.Ref, "app") }

// OamLoadComponetsInOrderReturns is what OamLoadComponetsInOrder returns.
type OamLoadComponetsInOrderReturns struct {
	ValOf[OamLoadComponetsInOrderReturns] `json:"-"`
	// The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component
	Value Val[[]any] `json:"value,omitzero"`
}

// OamLoadComponetsInOrderReturnsRef reads a OamLoadComponetsInOrderReturns through its fields.
type OamLoadComponetsInOrderReturnsRef struct {
	Ref[OamLoadComponetsInOrderReturns]
}

// OamLoadComponetsInOrderReturnsAt reads r through its fields.
func OamLoadComponetsInOrderReturnsAt(r Ref[OamLoadComponetsInOrderReturns]) OamLoadComponetsInOrderReturnsRef {
	return OamLoadComponetsInOrderReturnsRef{r}
}

func (r OamLoadComponetsInOrderReturnsRef) Value() Ref[[]any] { return Child[[]any](r.Ref, "value") }

// OamLoadComponetsInOrder is the action oam.#LoadComponetsInOrder of vela/oam.
var OamLoadComponetsInOrder = NewAction[OamLoadComponetsInOrderParams, OamLoadComponetsInOrderReturns, OamLoadComponetsInOrderReturnsRef]("vela/oam", "oam.#LoadComponetsInOrder", OamLoadComponetsInOrderReturnsAt)

// OpListClustersParams is what OpListClusters takes.
type OpListClustersParams struct {
	ValOf[OpListClustersParams] `json:"-"`
}

// OpListClustersParamsRef reads a OpListClustersParams through its fields.
type OpListClustersParamsRef struct{ Ref[OpListClustersParams] }

// OpListClustersParamsAt reads r through its fields.
func OpListClustersParamsAt(r Ref[OpListClustersParams]) OpListClustersParamsRef {
	return OpListClustersParamsRef{r}
}

// OpListClustersReturns is what OpListClusters returns.
type OpListClustersReturns struct {
	ValOf[OpListClustersReturns] `json:"-"`
}

// OpListClustersReturnsRef reads a OpListClustersReturns through its fields.
type OpListClustersReturnsRef struct{ Ref[OpListClustersReturns] }

// OpListClustersReturnsAt reads r through its fields.
func OpListClustersReturnsAt(r Ref[OpListClustersReturns]) OpListClustersReturnsRef {
	return OpListClustersReturnsRef{r}
}

// OpListClusters is the action op.#ListClusters of vela/op.
var OpListClusters = NewAction[OpListClustersParams, OpListClustersReturns, OpListClustersReturnsRef]("vela/op", "op.#ListClusters", OpListClustersReturnsAt)

// OpGetPlacementsFromTopologyPoliciesParams is what OpGetPlacementsFromTopologyPolicies takes.
type OpGetPlacementsFromTopologyPoliciesParams struct {
	ValOf[OpGetPlacementsFromTopologyPoliciesParams] `json:"-"`
}

// OpGetPlacementsFromTopologyPoliciesParamsRef reads a OpGetPlacementsFromTopologyPoliciesParams through its fields.
type OpGetPlacementsFromTopologyPoliciesParamsRef struct {
	Ref[OpGetPlacementsFromTopologyPoliciesParams]
}

// OpGetPlacementsFromTopologyPoliciesParamsAt reads r through its fields.
func OpGetPlacementsFromTopologyPoliciesParamsAt(r Ref[OpGetPlacementsFromTopologyPoliciesParams]) OpGetPlacementsFromTopologyPoliciesParamsRef {
	return OpGetPlacementsFromTopologyPoliciesParamsRef{r}
}

// OpGetPlacementsFromTopologyPoliciesReturns is what OpGetPlacementsFromTopologyPolicies returns.
type OpGetPlacementsFromTopologyPoliciesReturns struct {
	ValOf[OpGetPlacementsFromTopologyPoliciesReturns] `json:"-"`
}

// OpGetPlacementsFromTopologyPoliciesReturnsRef reads a OpGetPlacementsFromTopologyPoliciesReturns through its fields.
type OpGetPlacementsFromTopologyPoliciesReturnsRef struct {
	Ref[OpGetPlacementsFromTopologyPoliciesReturns]
}

// OpGetPlacementsFromTopologyPoliciesReturnsAt reads r through its fields.
func OpGetPlacementsFromTopologyPoliciesReturnsAt(r Ref[OpGetPlacementsFromTopologyPoliciesReturns]) OpGetPlacementsFromTopologyPoliciesReturnsRef {
	return OpGetPlacementsFromTopologyPoliciesReturnsRef{r}
}

// OpGetPlacementsFromTopologyPolicies is the action op.#GetPlacementsFromTopologyPolicies of vela/op.
var OpGetPlacementsFromTopologyPolicies = NewAction[OpGetPlacementsFromTopologyPoliciesParams, OpGetPlacementsFromTopologyPoliciesReturns, OpGetPlacementsFromTopologyPoliciesReturnsRef]("vela/op", "op.#GetPlacementsFromTopologyPolicies", OpGetPlacementsFromTopologyPoliciesReturnsAt)

// OpDeployParams is what OpDeploy takes.
type OpDeployParams struct {
	ValOf[OpDeployParams] `json:"-"`
}

// OpDeployParamsRef reads a OpDeployParams through its fields.
type OpDeployParamsRef struct{ Ref[OpDeployParams] }

// OpDeployParamsAt reads r through its fields.
func OpDeployParamsAt(r Ref[OpDeployParams]) OpDeployParamsRef { return OpDeployParamsRef{r} }

// OpDeployReturns is what OpDeploy returns.
type OpDeployReturns struct {
	ValOf[OpDeployReturns] `json:"-"`
}

// OpDeployReturnsRef reads a OpDeployReturns through its fields.
type OpDeployReturnsRef struct{ Ref[OpDeployReturns] }

// OpDeployReturnsAt reads r through its fields.
func OpDeployReturnsAt(r Ref[OpDeployReturns]) OpDeployReturnsRef { return OpDeployReturnsRef{r} }

// OpDeploy is the action op.#Deploy of vela/op.
var OpDeploy = NewAction[OpDeployParams, OpDeployReturns, OpDeployReturnsRef]("vela/op", "op.#Deploy", OpDeployReturnsAt)

// OpMakePlacementDecisionsParams is what OpMakePlacementDecisions takes.
type OpMakePlacementDecisionsParams struct {
	ValOf[OpMakePlacementDecisionsParams] `json:"-"`
}

// OpMakePlacementDecisionsParamsRef reads a OpMakePlacementDecisionsParams through its fields.
type OpMakePlacementDecisionsParamsRef struct {
	Ref[OpMakePlacementDecisionsParams]
}

// OpMakePlacementDecisionsParamsAt reads r through its fields.
func OpMakePlacementDecisionsParamsAt(r Ref[OpMakePlacementDecisionsParams]) OpMakePlacementDecisionsParamsRef {
	return OpMakePlacementDecisionsParamsRef{r}
}

// OpMakePlacementDecisionsReturns is what OpMakePlacementDecisions returns.
type OpMakePlacementDecisionsReturns struct {
	ValOf[OpMakePlacementDecisionsReturns] `json:"-"`
}

// OpMakePlacementDecisionsReturnsRef reads a OpMakePlacementDecisionsReturns through its fields.
type OpMakePlacementDecisionsReturnsRef struct {
	Ref[OpMakePlacementDecisionsReturns]
}

// OpMakePlacementDecisionsReturnsAt reads r through its fields.
func OpMakePlacementDecisionsReturnsAt(r Ref[OpMakePlacementDecisionsReturns]) OpMakePlacementDecisionsReturnsRef {
	return OpMakePlacementDecisionsReturnsRef{r}
}

// OpMakePlacementDecisions is the action op.#MakePlacementDecisions of vela/op.
var OpMakePlacementDecisions = NewAction[OpMakePlacementDecisionsParams, OpMakePlacementDecisionsReturns, OpMakePlacementDecisionsReturnsRef]("vela/op", "op.#MakePlacementDecisions", OpMakePlacementDecisionsReturnsAt)

// OpPatchApplicationParams is what OpPatchApplication takes.
type OpPatchApplicationParams struct {
	ValOf[OpPatchApplicationParams] `json:"-"`
}

// OpPatchApplicationParamsRef reads a OpPatchApplicationParams through its fields.
type OpPatchApplicationParamsRef struct{ Ref[OpPatchApplicationParams] }

// OpPatchApplicationParamsAt reads r through its fields.
func OpPatchApplicationParamsAt(r Ref[OpPatchApplicationParams]) OpPatchApplicationParamsRef {
	return OpPatchApplicationParamsRef{r}
}

// OpPatchApplicationReturns is what OpPatchApplication returns.
type OpPatchApplicationReturns struct {
	ValOf[OpPatchApplicationReturns] `json:"-"`
}

// OpPatchApplicationReturnsRef reads a OpPatchApplicationReturns through its fields.
type OpPatchApplicationReturnsRef struct{ Ref[OpPatchApplicationReturns] }

// OpPatchApplicationReturnsAt reads r through its fields.
func OpPatchApplicationReturnsAt(r Ref[OpPatchApplicationReturns]) OpPatchApplicationReturnsRef {
	return OpPatchApplicationReturnsRef{r}
}

// OpPatchApplication is the action op.#PatchApplication of vela/op.
var OpPatchApplication = NewAction[OpPatchApplicationParams, OpPatchApplicationReturns, OpPatchApplicationReturnsRef]("vela/op", "op.#PatchApplication", OpPatchApplicationReturnsAt)

// OpApplyComponentParams is what OpApplyComponent takes.
type OpApplyComponentParams struct {
	ValOf[OpApplyComponentParams] `json:"-"`
}

// OpApplyComponentParamsRef reads a OpApplyComponentParams through its fields.
type OpApplyComponentParamsRef struct{ Ref[OpApplyComponentParams] }

// OpApplyComponentParamsAt reads r through its fields.
func OpApplyComponentParamsAt(r Ref[OpApplyComponentParams]) OpApplyComponentParamsRef {
	return OpApplyComponentParamsRef{r}
}

// OpApplyComponentReturns is what OpApplyComponent returns.
type OpApplyComponentReturns struct {
	ValOf[OpApplyComponentReturns] `json:"-"`
}

// OpApplyComponentReturnsRef reads a OpApplyComponentReturns through its fields.
type OpApplyComponentReturnsRef struct{ Ref[OpApplyComponentReturns] }

// OpApplyComponentReturnsAt reads r through its fields.
func OpApplyComponentReturnsAt(r Ref[OpApplyComponentReturns]) OpApplyComponentReturnsRef {
	return OpApplyComponentReturnsRef{r}
}

// OpApplyComponent is the action op.#ApplyComponent of vela/op.
var OpApplyComponent = NewAction[OpApplyComponentParams, OpApplyComponentReturns, OpApplyComponentReturnsRef]("vela/op", "op.#ApplyComponent", OpApplyComponentReturnsAt)

// OpRenderComponentParams is what OpRenderComponent takes.
type OpRenderComponentParams struct {
	ValOf[OpRenderComponentParams] `json:"-"`
}

// OpRenderComponentParamsRef reads a OpRenderComponentParams through its fields.
type OpRenderComponentParamsRef struct{ Ref[OpRenderComponentParams] }

// OpRenderComponentParamsAt reads r through its fields.
func OpRenderComponentParamsAt(r Ref[OpRenderComponentParams]) OpRenderComponentParamsRef {
	return OpRenderComponentParamsRef{r}
}

// OpRenderComponentReturns is what OpRenderComponent returns.
type OpRenderComponentReturns struct {
	ValOf[OpRenderComponentReturns] `json:"-"`
}

// OpRenderComponentReturnsRef reads a OpRenderComponentReturns through its fields.
type OpRenderComponentReturnsRef struct{ Ref[OpRenderComponentReturns] }

// OpRenderComponentReturnsAt reads r through its fields.
func OpRenderComponentReturnsAt(r Ref[OpRenderComponentReturns]) OpRenderComponentReturnsRef {
	return OpRenderComponentReturnsRef{r}
}

// OpRenderComponent is the action op.#RenderComponent of vela/op.
var OpRenderComponent = NewAction[OpRenderComponentParams, OpRenderComponentReturns, OpRenderComponentReturnsRef]("vela/op", "op.#RenderComponent", OpRenderComponentReturnsAt)

// OpLoadComponetsParams is what OpLoadComponets takes.
type OpLoadComponetsParams struct {
	ValOf[OpLoadComponetsParams] `json:"-"`
}

// OpLoadComponetsParamsRef reads a OpLoadComponetsParams through its fields.
type OpLoadComponetsParamsRef struct{ Ref[OpLoadComponetsParams] }

// OpLoadComponetsParamsAt reads r through its fields.
func OpLoadComponetsParamsAt(r Ref[OpLoadComponetsParams]) OpLoadComponetsParamsRef {
	return OpLoadComponetsParamsRef{r}
}

// OpLoadComponetsReturns is what OpLoadComponets returns.
type OpLoadComponetsReturns struct {
	ValOf[OpLoadComponetsReturns] `json:"-"`
}

// OpLoadComponetsReturnsRef reads a OpLoadComponetsReturns through its fields.
type OpLoadComponetsReturnsRef struct{ Ref[OpLoadComponetsReturns] }

// OpLoadComponetsReturnsAt reads r through its fields.
func OpLoadComponetsReturnsAt(r Ref[OpLoadComponetsReturns]) OpLoadComponetsReturnsRef {
	return OpLoadComponetsReturnsRef{r}
}

// OpLoadComponets is the action op.#LoadComponets of vela/op.
var OpLoadComponets = NewAction[OpLoadComponetsParams, OpLoadComponetsReturns, OpLoadComponetsReturnsRef]("vela/op", "op.#LoadComponets", OpLoadComponetsReturnsAt)

// OpLoadPoliciesParams is what OpLoadPolicies takes.
type OpLoadPoliciesParams struct {
	ValOf[OpLoadPoliciesParams] `json:"-"`
}

// OpLoadPoliciesParamsRef reads a OpLoadPoliciesParams through its fields.
type OpLoadPoliciesParamsRef struct{ Ref[OpLoadPoliciesParams] }

// OpLoadPoliciesParamsAt reads r through its fields.
func OpLoadPoliciesParamsAt(r Ref[OpLoadPoliciesParams]) OpLoadPoliciesParamsRef {
	return OpLoadPoliciesParamsRef{r}
}

// OpLoadPoliciesReturns is what OpLoadPolicies returns.
type OpLoadPoliciesReturns struct {
	ValOf[OpLoadPoliciesReturns] `json:"-"`
}

// OpLoadPoliciesReturnsRef reads a OpLoadPoliciesReturns through its fields.
type OpLoadPoliciesReturnsRef struct{ Ref[OpLoadPoliciesReturns] }

// OpLoadPoliciesReturnsAt reads r through its fields.
func OpLoadPoliciesReturnsAt(r Ref[OpLoadPoliciesReturns]) OpLoadPoliciesReturnsRef {
	return OpLoadPoliciesReturnsRef{r}
}

// OpLoadPolicies is the action op.#LoadPolicies of vela/op.
var OpLoadPolicies = NewAction[OpLoadPoliciesParams, OpLoadPoliciesReturns, OpLoadPoliciesReturnsRef]("vela/op", "op.#LoadPolicies", OpLoadPoliciesReturnsAt)

// OpLoadComponetsInOrderParams is what OpLoadComponetsInOrder takes.
type OpLoadComponetsInOrderParams struct {
	ValOf[OpLoadComponetsInOrderParams] `json:"-"`
}

// OpLoadComponetsInOrderParamsRef reads a OpLoadComponetsInOrderParams through its fields.
type OpLoadComponetsInOrderParamsRef struct {
	Ref[OpLoadComponetsInOrderParams]
}

// OpLoadComponetsInOrderParamsAt reads r through its fields.
func OpLoadComponetsInOrderParamsAt(r Ref[OpLoadComponetsInOrderParams]) OpLoadComponetsInOrderParamsRef {
	return OpLoadComponetsInOrderParamsRef{r}
}

// OpLoadComponetsInOrderReturns is what OpLoadComponetsInOrder returns.
type OpLoadComponetsInOrderReturns struct {
	ValOf[OpLoadComponetsInOrderReturns] `json:"-"`
}

// OpLoadComponetsInOrderReturnsRef reads a OpLoadComponetsInOrderReturns through its fields.
type OpLoadComponetsInOrderReturnsRef struct {
	Ref[OpLoadComponetsInOrderReturns]
}

// OpLoadComponetsInOrderReturnsAt reads r through its fields.
func OpLoadComponetsInOrderReturnsAt(r Ref[OpLoadComponetsInOrderReturns]) OpLoadComponetsInOrderReturnsRef {
	return OpLoadComponetsInOrderReturnsRef{r}
}

// OpLoadComponetsInOrder is the action op.#LoadComponetsInOrder of vela/op.
var OpLoadComponetsInOrder = NewAction[OpLoadComponetsInOrderParams, OpLoadComponetsInOrderReturns, OpLoadComponetsInOrderReturnsRef]("vela/op", "op.#LoadComponetsInOrder", OpLoadComponetsInOrderReturnsAt)

// OpLoadTerraformComponentsParams is what OpLoadTerraformComponents takes.
type OpLoadTerraformComponentsParams struct {
	ValOf[OpLoadTerraformComponentsParams] `json:"-"`
}

// OpLoadTerraformComponentsParamsRef reads a OpLoadTerraformComponentsParams through its fields.
type OpLoadTerraformComponentsParamsRef struct {
	Ref[OpLoadTerraformComponentsParams]
}

// OpLoadTerraformComponentsParamsAt reads r through its fields.
func OpLoadTerraformComponentsParamsAt(r Ref[OpLoadTerraformComponentsParams]) OpLoadTerraformComponentsParamsRef {
	return OpLoadTerraformComponentsParamsRef{r}
}

// OpLoadTerraformComponentsReturns is what OpLoadTerraformComponents returns.
type OpLoadTerraformComponentsReturns struct {
	ValOf[OpLoadTerraformComponentsReturns] `json:"-"`
}

// OpLoadTerraformComponentsReturnsRef reads a OpLoadTerraformComponentsReturns through its fields.
type OpLoadTerraformComponentsReturnsRef struct {
	Ref[OpLoadTerraformComponentsReturns]
}

// OpLoadTerraformComponentsReturnsAt reads r through its fields.
func OpLoadTerraformComponentsReturnsAt(r Ref[OpLoadTerraformComponentsReturns]) OpLoadTerraformComponentsReturnsRef {
	return OpLoadTerraformComponentsReturnsRef{r}
}

// OpLoadTerraformComponents is the action op.#LoadTerraformComponents of vela/op.
var OpLoadTerraformComponents = NewAction[OpLoadTerraformComponentsParams, OpLoadTerraformComponentsReturns, OpLoadTerraformComponentsReturnsRef]("vela/op", "op.#LoadTerraformComponents", OpLoadTerraformComponentsReturnsAt)

// OpGetConnectionStatusParams is what OpGetConnectionStatus takes.
type OpGetConnectionStatusParams struct {
	ValOf[OpGetConnectionStatusParams] `json:"-"`
}

// OpGetConnectionStatusParamsRef reads a OpGetConnectionStatusParams through its fields.
type OpGetConnectionStatusParamsRef struct {
	Ref[OpGetConnectionStatusParams]
}

// OpGetConnectionStatusParamsAt reads r through its fields.
func OpGetConnectionStatusParamsAt(r Ref[OpGetConnectionStatusParams]) OpGetConnectionStatusParamsRef {
	return OpGetConnectionStatusParamsRef{r}
}

// OpGetConnectionStatusReturns is what OpGetConnectionStatus returns.
type OpGetConnectionStatusReturns struct {
	ValOf[OpGetConnectionStatusReturns] `json:"-"`
}

// OpGetConnectionStatusReturnsRef reads a OpGetConnectionStatusReturns through its fields.
type OpGetConnectionStatusReturnsRef struct {
	Ref[OpGetConnectionStatusReturns]
}

// OpGetConnectionStatusReturnsAt reads r through its fields.
func OpGetConnectionStatusReturnsAt(r Ref[OpGetConnectionStatusReturns]) OpGetConnectionStatusReturnsRef {
	return OpGetConnectionStatusReturnsRef{r}
}

// OpGetConnectionStatus is the action op.#GetConnectionStatus of vela/op.
var OpGetConnectionStatus = NewAction[OpGetConnectionStatusParams, OpGetConnectionStatusReturns, OpGetConnectionStatusReturnsRef]("vela/op", "op.#GetConnectionStatus", OpGetConnectionStatusReturnsAt)

// OpCreateConfigParams is what OpCreateConfig takes.
type OpCreateConfigParams struct {
	ValOf[OpCreateConfigParams] `json:"-"`
}

// OpCreateConfigParamsRef reads a OpCreateConfigParams through its fields.
type OpCreateConfigParamsRef struct{ Ref[OpCreateConfigParams] }

// OpCreateConfigParamsAt reads r through its fields.
func OpCreateConfigParamsAt(r Ref[OpCreateConfigParams]) OpCreateConfigParamsRef {
	return OpCreateConfigParamsRef{r}
}

// OpCreateConfigReturns is what OpCreateConfig returns.
type OpCreateConfigReturns struct {
	ValOf[OpCreateConfigReturns] `json:"-"`
}

// OpCreateConfigReturnsRef reads a OpCreateConfigReturns through its fields.
type OpCreateConfigReturnsRef struct{ Ref[OpCreateConfigReturns] }

// OpCreateConfigReturnsAt reads r through its fields.
func OpCreateConfigReturnsAt(r Ref[OpCreateConfigReturns]) OpCreateConfigReturnsRef {
	return OpCreateConfigReturnsRef{r}
}

// OpCreateConfig is the action op.#CreateConfig of vela/op.
var OpCreateConfig = NewAction[OpCreateConfigParams, OpCreateConfigReturns, OpCreateConfigReturnsRef]("vela/op", "op.#CreateConfig", OpCreateConfigReturnsAt)

// OpDeleteConfigParams is what OpDeleteConfig takes.
type OpDeleteConfigParams struct {
	ValOf[OpDeleteConfigParams] `json:"-"`
}

// OpDeleteConfigParamsRef reads a OpDeleteConfigParams through its fields.
type OpDeleteConfigParamsRef struct{ Ref[OpDeleteConfigParams] }

// OpDeleteConfigParamsAt reads r through its fields.
func OpDeleteConfigParamsAt(r Ref[OpDeleteConfigParams]) OpDeleteConfigParamsRef {
	return OpDeleteConfigParamsRef{r}
}

// OpDeleteConfigReturns is what OpDeleteConfig returns.
type OpDeleteConfigReturns struct {
	ValOf[OpDeleteConfigReturns] `json:"-"`
}

// OpDeleteConfigReturnsRef reads a OpDeleteConfigReturns through its fields.
type OpDeleteConfigReturnsRef struct{ Ref[OpDeleteConfigReturns] }

// OpDeleteConfigReturnsAt reads r through its fields.
func OpDeleteConfigReturnsAt(r Ref[OpDeleteConfigReturns]) OpDeleteConfigReturnsRef {
	return OpDeleteConfigReturnsRef{r}
}

// OpDeleteConfig is the action op.#DeleteConfig of vela/op.
var OpDeleteConfig = NewAction[OpDeleteConfigParams, OpDeleteConfigReturns, OpDeleteConfigReturnsRef]("vela/op", "op.#DeleteConfig", OpDeleteConfigReturnsAt)

// OpReadConfigParams is what OpReadConfig takes.
type OpReadConfigParams struct {
	ValOf[OpReadConfigParams] `json:"-"`
}

// OpReadConfigParamsRef reads a OpReadConfigParams through its fields.
type OpReadConfigParamsRef struct{ Ref[OpReadConfigParams] }

// OpReadConfigParamsAt reads r through its fields.
func OpReadConfigParamsAt(r Ref[OpReadConfigParams]) OpReadConfigParamsRef {
	return OpReadConfigParamsRef{r}
}

// OpReadConfigReturns is what OpReadConfig returns.
type OpReadConfigReturns struct {
	ValOf[OpReadConfigReturns] `json:"-"`
}

// OpReadConfigReturnsRef reads a OpReadConfigReturns through its fields.
type OpReadConfigReturnsRef struct{ Ref[OpReadConfigReturns] }

// OpReadConfigReturnsAt reads r through its fields.
func OpReadConfigReturnsAt(r Ref[OpReadConfigReturns]) OpReadConfigReturnsRef {
	return OpReadConfigReturnsRef{r}
}

// OpReadConfig is the action op.#ReadConfig of vela/op.
var OpReadConfig = NewAction[OpReadConfigParams, OpReadConfigReturns, OpReadConfigReturnsRef]("vela/op", "op.#ReadConfig", OpReadConfigReturnsAt)

// OpListConfigParams is what OpListConfig takes.
type OpListConfigParams struct {
	ValOf[OpListConfigParams] `json:"-"`
}

// OpListConfigParamsRef reads a OpListConfigParams through its fields.
type OpListConfigParamsRef struct{ Ref[OpListConfigParams] }

// OpListConfigParamsAt reads r through its fields.
func OpListConfigParamsAt(r Ref[OpListConfigParams]) OpListConfigParamsRef {
	return OpListConfigParamsRef{r}
}

// OpListConfigReturns is what OpListConfig returns.
type OpListConfigReturns struct {
	ValOf[OpListConfigReturns] `json:"-"`
}

// OpListConfigReturnsRef reads a OpListConfigReturns through its fields.
type OpListConfigReturnsRef struct{ Ref[OpListConfigReturns] }

// OpListConfigReturnsAt reads r through its fields.
func OpListConfigReturnsAt(r Ref[OpListConfigReturns]) OpListConfigReturnsRef {
	return OpListConfigReturnsRef{r}
}

// OpListConfig is the action op.#ListConfig of vela/op.
var OpListConfig = NewAction[OpListConfigParams, OpListConfigReturns, OpListConfigReturnsRef]("vela/op", "op.#ListConfig", OpListConfigReturnsAt)

// OpSendEmailParams is what OpSendEmail takes.
type OpSendEmailParams struct {
	ValOf[OpSendEmailParams] `json:"-"`
}

// OpSendEmailParamsRef reads a OpSendEmailParams through its fields.
type OpSendEmailParamsRef struct{ Ref[OpSendEmailParams] }

// OpSendEmailParamsAt reads r through its fields.
func OpSendEmailParamsAt(r Ref[OpSendEmailParams]) OpSendEmailParamsRef {
	return OpSendEmailParamsRef{r}
}

// OpSendEmailReturns is what OpSendEmail returns.
type OpSendEmailReturns struct {
	ValOf[OpSendEmailReturns] `json:"-"`
}

// OpSendEmailReturnsRef reads a OpSendEmailReturns through its fields.
type OpSendEmailReturnsRef struct{ Ref[OpSendEmailReturns] }

// OpSendEmailReturnsAt reads r through its fields.
func OpSendEmailReturnsAt(r Ref[OpSendEmailReturns]) OpSendEmailReturnsRef {
	return OpSendEmailReturnsRef{r}
}

// OpSendEmail is the action op.#SendEmail of vela/op.
var OpSendEmail = NewAction[OpSendEmailParams, OpSendEmailReturns, OpSendEmailReturnsRef]("vela/op", "op.#SendEmail", OpSendEmailReturnsAt)

// OpHTTPDoParams is what OpHTTPDo takes.
type OpHTTPDoParams struct {
	ValOf[OpHTTPDoParams] `json:"-"`
}

// OpHTTPDoParamsRef reads a OpHTTPDoParams through its fields.
type OpHTTPDoParamsRef struct{ Ref[OpHTTPDoParams] }

// OpHTTPDoParamsAt reads r through its fields.
func OpHTTPDoParamsAt(r Ref[OpHTTPDoParams]) OpHTTPDoParamsRef { return OpHTTPDoParamsRef{r} }

// OpHTTPDoReturns is what OpHTTPDo returns.
type OpHTTPDoReturns struct {
	ValOf[OpHTTPDoReturns] `json:"-"`
}

// OpHTTPDoReturnsRef reads a OpHTTPDoReturns through its fields.
type OpHTTPDoReturnsRef struct{ Ref[OpHTTPDoReturns] }

// OpHTTPDoReturnsAt reads r through its fields.
func OpHTTPDoReturnsAt(r Ref[OpHTTPDoReturns]) OpHTTPDoReturnsRef { return OpHTTPDoReturnsRef{r} }

// OpHTTPDo is the action op.#HTTPDo of vela/op.
var OpHTTPDo = NewAction[OpHTTPDoParams, OpHTTPDoReturns, OpHTTPDoReturnsRef]("vela/op", "op.#HTTPDo", OpHTTPDoReturnsAt)

// OpApplyParams is what OpApply takes.
type OpApplyParams struct {
	ValOf[OpApplyParams] `json:"-"`
}

// OpApplyParamsRef reads a OpApplyParams through its fields.
type OpApplyParamsRef struct{ Ref[OpApplyParams] }

// OpApplyParamsAt reads r through its fields.
func OpApplyParamsAt(r Ref[OpApplyParams]) OpApplyParamsRef { return OpApplyParamsRef{r} }

// OpApplyReturns is what OpApply returns.
type OpApplyReturns struct {
	ValOf[OpApplyReturns] `json:"-"`
}

// OpApplyReturnsRef reads a OpApplyReturns through its fields.
type OpApplyReturnsRef struct{ Ref[OpApplyReturns] }

// OpApplyReturnsAt reads r through its fields.
func OpApplyReturnsAt(r Ref[OpApplyReturns]) OpApplyReturnsRef { return OpApplyReturnsRef{r} }

// OpApply is the action op.#Apply of vela/op.
var OpApply = NewAction[OpApplyParams, OpApplyReturns, OpApplyReturnsRef]("vela/op", "op.#Apply", OpApplyReturnsAt)

// OpPatchParams is what OpPatch takes.
type OpPatchParams struct {
	ValOf[OpPatchParams] `json:"-"`
}

// OpPatchParamsRef reads a OpPatchParams through its fields.
type OpPatchParamsRef struct{ Ref[OpPatchParams] }

// OpPatchParamsAt reads r through its fields.
func OpPatchParamsAt(r Ref[OpPatchParams]) OpPatchParamsRef { return OpPatchParamsRef{r} }

// OpPatchReturns is what OpPatch returns.
type OpPatchReturns struct {
	ValOf[OpPatchReturns] `json:"-"`
}

// OpPatchReturnsRef reads a OpPatchReturns through its fields.
type OpPatchReturnsRef struct{ Ref[OpPatchReturns] }

// OpPatchReturnsAt reads r through its fields.
func OpPatchReturnsAt(r Ref[OpPatchReturns]) OpPatchReturnsRef { return OpPatchReturnsRef{r} }

// OpPatch is the action op.#Patch of vela/op.
var OpPatch = NewAction[OpPatchParams, OpPatchReturns, OpPatchReturnsRef]("vela/op", "op.#Patch", OpPatchReturnsAt)

// OpApplyInParallelParams is what OpApplyInParallel takes.
type OpApplyInParallelParams struct {
	ValOf[OpApplyInParallelParams] `json:"-"`
}

// OpApplyInParallelParamsRef reads a OpApplyInParallelParams through its fields.
type OpApplyInParallelParamsRef struct{ Ref[OpApplyInParallelParams] }

// OpApplyInParallelParamsAt reads r through its fields.
func OpApplyInParallelParamsAt(r Ref[OpApplyInParallelParams]) OpApplyInParallelParamsRef {
	return OpApplyInParallelParamsRef{r}
}

// OpApplyInParallelReturns is what OpApplyInParallel returns.
type OpApplyInParallelReturns struct {
	ValOf[OpApplyInParallelReturns] `json:"-"`
}

// OpApplyInParallelReturnsRef reads a OpApplyInParallelReturns through its fields.
type OpApplyInParallelReturnsRef struct{ Ref[OpApplyInParallelReturns] }

// OpApplyInParallelReturnsAt reads r through its fields.
func OpApplyInParallelReturnsAt(r Ref[OpApplyInParallelReturns]) OpApplyInParallelReturnsRef {
	return OpApplyInParallelReturnsRef{r}
}

// OpApplyInParallel is the action op.#ApplyInParallel of vela/op.
var OpApplyInParallel = NewAction[OpApplyInParallelParams, OpApplyInParallelReturns, OpApplyInParallelReturnsRef]("vela/op", "op.#ApplyInParallel", OpApplyInParallelReturnsAt)

// OpReadParams is what OpRead takes.
type OpReadParams struct {
	ValOf[OpReadParams] `json:"-"`
}

// OpReadParamsRef reads a OpReadParams through its fields.
type OpReadParamsRef struct{ Ref[OpReadParams] }

// OpReadParamsAt reads r through its fields.
func OpReadParamsAt(r Ref[OpReadParams]) OpReadParamsRef { return OpReadParamsRef{r} }

// OpReadReturns is what OpRead returns.
type OpReadReturns struct {
	ValOf[OpReadReturns] `json:"-"`
}

// OpReadReturnsRef reads a OpReadReturns through its fields.
type OpReadReturnsRef struct{ Ref[OpReadReturns] }

// OpReadReturnsAt reads r through its fields.
func OpReadReturnsAt(r Ref[OpReadReturns]) OpReadReturnsRef { return OpReadReturnsRef{r} }

// OpRead is the action op.#Read of vela/op.
var OpRead = NewAction[OpReadParams, OpReadReturns, OpReadReturnsRef]("vela/op", "op.#Read", OpReadReturnsAt)

// OpListParams is what OpList takes.
type OpListParams struct {
	ValOf[OpListParams] `json:"-"`
}

// OpListParamsRef reads a OpListParams through its fields.
type OpListParamsRef struct{ Ref[OpListParams] }

// OpListParamsAt reads r through its fields.
func OpListParamsAt(r Ref[OpListParams]) OpListParamsRef { return OpListParamsRef{r} }

// OpListReturns is what OpList returns.
type OpListReturns struct {
	ValOf[OpListReturns] `json:"-"`
}

// OpListReturnsRef reads a OpListReturns through its fields.
type OpListReturnsRef struct{ Ref[OpListReturns] }

// OpListReturnsAt reads r through its fields.
func OpListReturnsAt(r Ref[OpListReturns]) OpListReturnsRef { return OpListReturnsRef{r} }

// OpList is the action op.#List of vela/op.
var OpList = NewAction[OpListParams, OpListReturns, OpListReturnsRef]("vela/op", "op.#List", OpListReturnsAt)

// OpDeleteParams is what OpDelete takes.
type OpDeleteParams struct {
	ValOf[OpDeleteParams] `json:"-"`
}

// OpDeleteParamsRef reads a OpDeleteParams through its fields.
type OpDeleteParamsRef struct{ Ref[OpDeleteParams] }

// OpDeleteParamsAt reads r through its fields.
func OpDeleteParamsAt(r Ref[OpDeleteParams]) OpDeleteParamsRef { return OpDeleteParamsRef{r} }

// OpDeleteReturns is what OpDelete returns.
type OpDeleteReturns struct {
	ValOf[OpDeleteReturns] `json:"-"`
}

// OpDeleteReturnsRef reads a OpDeleteReturns through its fields.
type OpDeleteReturnsRef struct{ Ref[OpDeleteReturns] }

// OpDeleteReturnsAt reads r through its fields.
func OpDeleteReturnsAt(r Ref[OpDeleteReturns]) OpDeleteReturnsRef { return OpDeleteReturnsRef{r} }

// OpDelete is the action op.#Delete of vela/op.
var OpDelete = NewAction[OpDeleteParams, OpDeleteReturns, OpDeleteReturnsRef]("vela/op", "op.#Delete", OpDeleteReturnsAt)

// OpPromCheckParams is what OpPromCheck takes.
type OpPromCheckParams struct {
	ValOf[OpPromCheckParams] `json:"-"`
}

// OpPromCheckParamsRef reads a OpPromCheckParams through its fields.
type OpPromCheckParamsRef struct{ Ref[OpPromCheckParams] }

// OpPromCheckParamsAt reads r through its fields.
func OpPromCheckParamsAt(r Ref[OpPromCheckParams]) OpPromCheckParamsRef {
	return OpPromCheckParamsRef{r}
}

// OpPromCheckReturns is what OpPromCheck returns.
type OpPromCheckReturns struct {
	ValOf[OpPromCheckReturns] `json:"-"`
}

// OpPromCheckReturnsRef reads a OpPromCheckReturns through its fields.
type OpPromCheckReturnsRef struct{ Ref[OpPromCheckReturns] }

// OpPromCheckReturnsAt reads r through its fields.
func OpPromCheckReturnsAt(r Ref[OpPromCheckReturns]) OpPromCheckReturnsRef {
	return OpPromCheckReturnsRef{r}
}

// OpPromCheck is the action op.#PromCheck of vela/op.
var OpPromCheck = NewAction[OpPromCheckParams, OpPromCheckReturns, OpPromCheckReturnsRef]("vela/op", "op.#PromCheck", OpPromCheckReturnsAt)

// OpDateToTimestampParams is what OpDateToTimestamp takes.
type OpDateToTimestampParams struct {
	ValOf[OpDateToTimestampParams] `json:"-"`
}

// OpDateToTimestampParamsRef reads a OpDateToTimestampParams through its fields.
type OpDateToTimestampParamsRef struct{ Ref[OpDateToTimestampParams] }

// OpDateToTimestampParamsAt reads r through its fields.
func OpDateToTimestampParamsAt(r Ref[OpDateToTimestampParams]) OpDateToTimestampParamsRef {
	return OpDateToTimestampParamsRef{r}
}

// OpDateToTimestampReturns is what OpDateToTimestamp returns.
type OpDateToTimestampReturns struct {
	ValOf[OpDateToTimestampReturns] `json:"-"`
}

// OpDateToTimestampReturnsRef reads a OpDateToTimestampReturns through its fields.
type OpDateToTimestampReturnsRef struct{ Ref[OpDateToTimestampReturns] }

// OpDateToTimestampReturnsAt reads r through its fields.
func OpDateToTimestampReturnsAt(r Ref[OpDateToTimestampReturns]) OpDateToTimestampReturnsRef {
	return OpDateToTimestampReturnsRef{r}
}

// OpDateToTimestamp is the action op.#DateToTimestamp of vela/op.
var OpDateToTimestamp = NewAction[OpDateToTimestampParams, OpDateToTimestampReturns, OpDateToTimestampReturnsRef]("vela/op", "op.#DateToTimestamp", OpDateToTimestampReturnsAt)

// OpTimestampToDateParams is what OpTimestampToDate takes.
type OpTimestampToDateParams struct {
	ValOf[OpTimestampToDateParams] `json:"-"`
}

// OpTimestampToDateParamsRef reads a OpTimestampToDateParams through its fields.
type OpTimestampToDateParamsRef struct{ Ref[OpTimestampToDateParams] }

// OpTimestampToDateParamsAt reads r through its fields.
func OpTimestampToDateParamsAt(r Ref[OpTimestampToDateParams]) OpTimestampToDateParamsRef {
	return OpTimestampToDateParamsRef{r}
}

// OpTimestampToDateReturns is what OpTimestampToDate returns.
type OpTimestampToDateReturns struct {
	ValOf[OpTimestampToDateReturns] `json:"-"`
}

// OpTimestampToDateReturnsRef reads a OpTimestampToDateReturns through its fields.
type OpTimestampToDateReturnsRef struct{ Ref[OpTimestampToDateReturns] }

// OpTimestampToDateReturnsAt reads r through its fields.
func OpTimestampToDateReturnsAt(r Ref[OpTimestampToDateReturns]) OpTimestampToDateReturnsRef {
	return OpTimestampToDateReturnsRef{r}
}

// OpTimestampToDate is the action op.#TimestampToDate of vela/op.
var OpTimestampToDate = NewAction[OpTimestampToDateParams, OpTimestampToDateReturns, OpTimestampToDateReturnsRef]("vela/op", "op.#TimestampToDate", OpTimestampToDateReturnsAt)

// OpPatchK8sObjectParams is what OpPatchK8sObject takes.
type OpPatchK8sObjectParams struct {
	ValOf[OpPatchK8sObjectParams] `json:"-"`
}

// OpPatchK8sObjectParamsRef reads a OpPatchK8sObjectParams through its fields.
type OpPatchK8sObjectParamsRef struct{ Ref[OpPatchK8sObjectParams] }

// OpPatchK8sObjectParamsAt reads r through its fields.
func OpPatchK8sObjectParamsAt(r Ref[OpPatchK8sObjectParams]) OpPatchK8sObjectParamsRef {
	return OpPatchK8sObjectParamsRef{r}
}

// OpPatchK8sObjectReturns is what OpPatchK8sObject returns.
type OpPatchK8sObjectReturns struct {
	ValOf[OpPatchK8sObjectReturns] `json:"-"`
}

// OpPatchK8sObjectReturnsRef reads a OpPatchK8sObjectReturns through its fields.
type OpPatchK8sObjectReturnsRef struct{ Ref[OpPatchK8sObjectReturns] }

// OpPatchK8sObjectReturnsAt reads r through its fields.
func OpPatchK8sObjectReturnsAt(r Ref[OpPatchK8sObjectReturns]) OpPatchK8sObjectReturnsRef {
	return OpPatchK8sObjectReturnsRef{r}
}

// OpPatchK8sObject is the action op.#PatchK8sObject of vela/op.
var OpPatchK8sObject = NewAction[OpPatchK8sObjectParams, OpPatchK8sObjectReturns, OpPatchK8sObjectReturnsRef]("vela/op", "op.#PatchK8sObject", OpPatchK8sObjectReturnsAt)

// OpConvertStringParams is what OpConvertString takes.
type OpConvertStringParams struct {
	ValOf[OpConvertStringParams] `json:"-"`
}

// OpConvertStringParamsRef reads a OpConvertStringParams through its fields.
type OpConvertStringParamsRef struct{ Ref[OpConvertStringParams] }

// OpConvertStringParamsAt reads r through its fields.
func OpConvertStringParamsAt(r Ref[OpConvertStringParams]) OpConvertStringParamsRef {
	return OpConvertStringParamsRef{r}
}

// OpConvertStringReturns is what OpConvertString returns.
type OpConvertStringReturns struct {
	ValOf[OpConvertStringReturns] `json:"-"`
}

// OpConvertStringReturnsRef reads a OpConvertStringReturns through its fields.
type OpConvertStringReturnsRef struct{ Ref[OpConvertStringReturns] }

// OpConvertStringReturnsAt reads r through its fields.
func OpConvertStringReturnsAt(r Ref[OpConvertStringReturns]) OpConvertStringReturnsRef {
	return OpConvertStringReturnsRef{r}
}

// OpConvertString is the action op.#ConvertString of vela/op.
var OpConvertString = NewAction[OpConvertStringParams, OpConvertStringReturns, OpConvertStringReturnsRef]("vela/op", "op.#ConvertString", OpConvertStringReturnsAt)

// OpLogParams is what OpLog takes.
type OpLogParams struct {
	ValOf[OpLogParams] `json:"-"`
}

// OpLogParamsRef reads a OpLogParams through its fields.
type OpLogParamsRef struct{ Ref[OpLogParams] }

// OpLogParamsAt reads r through its fields.
func OpLogParamsAt(r Ref[OpLogParams]) OpLogParamsRef { return OpLogParamsRef{r} }

// OpLogReturns is what OpLog returns.
type OpLogReturns struct {
	ValOf[OpLogReturns] `json:"-"`
}

// OpLogReturnsRef reads a OpLogReturns through its fields.
type OpLogReturnsRef struct{ Ref[OpLogReturns] }

// OpLogReturnsAt reads r through its fields.
func OpLogReturnsAt(r Ref[OpLogReturns]) OpLogReturnsRef { return OpLogReturnsRef{r} }

// OpLog is the action op.#Log of vela/op.
var OpLog = NewAction[OpLogParams, OpLogReturns, OpLogReturnsRef]("vela/op", "op.#Log", OpLogReturnsAt)

// OpDoVarParams is what OpDoVar takes.
type OpDoVarParams struct {
	ValOf[OpDoVarParams] `json:"-"`
}

// OpDoVarParamsRef reads a OpDoVarParams through its fields.
type OpDoVarParamsRef struct{ Ref[OpDoVarParams] }

// OpDoVarParamsAt reads r through its fields.
func OpDoVarParamsAt(r Ref[OpDoVarParams]) OpDoVarParamsRef { return OpDoVarParamsRef{r} }

// OpDoVarReturns is what OpDoVar returns.
type OpDoVarReturns struct {
	ValOf[OpDoVarReturns] `json:"-"`
}

// OpDoVarReturnsRef reads a OpDoVarReturns through its fields.
type OpDoVarReturnsRef struct{ Ref[OpDoVarReturns] }

// OpDoVarReturnsAt reads r through its fields.
func OpDoVarReturnsAt(r Ref[OpDoVarReturns]) OpDoVarReturnsRef { return OpDoVarReturnsRef{r} }

// OpDoVar is the action op.#DoVar of vela/op.
var OpDoVar = NewAction[OpDoVarParams, OpDoVarReturns, OpDoVarReturnsRef]("vela/op", "op.#DoVar", OpDoVarReturnsAt)

// OpConditionalWaitParams is what OpConditionalWait takes.
type OpConditionalWaitParams struct {
	ValOf[OpConditionalWaitParams] `json:"-"`
}

// OpConditionalWaitParamsRef reads a OpConditionalWaitParams through its fields.
type OpConditionalWaitParamsRef struct{ Ref[OpConditionalWaitParams] }

// OpConditionalWaitParamsAt reads r through its fields.
func OpConditionalWaitParamsAt(r Ref[OpConditionalWaitParams]) OpConditionalWaitParamsRef {
	return OpConditionalWaitParamsRef{r}
}

// OpConditionalWaitReturns is what OpConditionalWait returns.
type OpConditionalWaitReturns struct {
	ValOf[OpConditionalWaitReturns] `json:"-"`
}

// OpConditionalWaitReturnsRef reads a OpConditionalWaitReturns through its fields.
type OpConditionalWaitReturnsRef struct{ Ref[OpConditionalWaitReturns] }

// OpConditionalWaitReturnsAt reads r through its fields.
func OpConditionalWaitReturnsAt(r Ref[OpConditionalWaitReturns]) OpConditionalWaitReturnsRef {
	return OpConditionalWaitReturnsRef{r}
}

// OpConditionalWait is the action op.#ConditionalWait of vela/op.
var OpConditionalWait = NewAction[OpConditionalWaitParams, OpConditionalWaitReturns, OpConditionalWaitReturnsRef]("vela/op", "op.#ConditionalWait", OpConditionalWaitReturnsAt)

// OpSuspendParams is what OpSuspend takes.
type OpSuspendParams struct {
	ValOf[OpSuspendParams] `json:"-"`
}

// OpSuspendParamsRef reads a OpSuspendParams through its fields.
type OpSuspendParamsRef struct{ Ref[OpSuspendParams] }

// OpSuspendParamsAt reads r through its fields.
func OpSuspendParamsAt(r Ref[OpSuspendParams]) OpSuspendParamsRef { return OpSuspendParamsRef{r} }

// OpSuspendReturns is what OpSuspend returns.
type OpSuspendReturns struct {
	ValOf[OpSuspendReturns] `json:"-"`
}

// OpSuspendReturnsRef reads a OpSuspendReturns through its fields.
type OpSuspendReturnsRef struct{ Ref[OpSuspendReturns] }

// OpSuspendReturnsAt reads r through its fields.
func OpSuspendReturnsAt(r Ref[OpSuspendReturns]) OpSuspendReturnsRef { return OpSuspendReturnsRef{r} }

// OpSuspend is the action op.#Suspend of vela/op.
var OpSuspend = NewAction[OpSuspendParams, OpSuspendReturns, OpSuspendReturnsRef]("vela/op", "op.#Suspend", OpSuspendReturnsAt)

// OpBreakParams is what OpBreak takes.
type OpBreakParams struct {
	ValOf[OpBreakParams] `json:"-"`
}

// OpBreakParamsRef reads a OpBreakParams through its fields.
type OpBreakParamsRef struct{ Ref[OpBreakParams] }

// OpBreakParamsAt reads r through its fields.
func OpBreakParamsAt(r Ref[OpBreakParams]) OpBreakParamsRef { return OpBreakParamsRef{r} }

// OpBreakReturns is what OpBreak returns.
type OpBreakReturns struct {
	ValOf[OpBreakReturns] `json:"-"`
}

// OpBreakReturnsRef reads a OpBreakReturns through its fields.
type OpBreakReturnsRef struct{ Ref[OpBreakReturns] }

// OpBreakReturnsAt reads r through its fields.
func OpBreakReturnsAt(r Ref[OpBreakReturns]) OpBreakReturnsRef { return OpBreakReturnsRef{r} }

// OpBreak is the action op.#Break of vela/op.
var OpBreak = NewAction[OpBreakParams, OpBreakReturns, OpBreakReturnsRef]("vela/op", "op.#Break", OpBreakReturnsAt)

// OpFailParams is what OpFail takes.
type OpFailParams struct {
	ValOf[OpFailParams] `json:"-"`
}

// OpFailParamsRef reads a OpFailParams through its fields.
type OpFailParamsRef struct{ Ref[OpFailParams] }

// OpFailParamsAt reads r through its fields.
func OpFailParamsAt(r Ref[OpFailParams]) OpFailParamsRef { return OpFailParamsRef{r} }

// OpFailReturns is what OpFail returns.
type OpFailReturns struct {
	ValOf[OpFailReturns] `json:"-"`
}

// OpFailReturnsRef reads a OpFailReturns through its fields.
type OpFailReturnsRef struct{ Ref[OpFailReturns] }

// OpFailReturnsAt reads r through its fields.
func OpFailReturnsAt(r Ref[OpFailReturns]) OpFailReturnsRef { return OpFailReturnsRef{r} }

// OpFail is the action op.#Fail of vela/op.
var OpFail = NewAction[OpFailParams, OpFailReturns, OpFailReturnsRef]("vela/op", "op.#Fail", OpFailReturnsAt)

// OpMessageParams is what OpMessage takes.
type OpMessageParams struct {
	ValOf[OpMessageParams] `json:"-"`
}

// OpMessageParamsRef reads a OpMessageParams through its fields.
type OpMessageParamsRef struct{ Ref[OpMessageParams] }

// OpMessageParamsAt reads r through its fields.
func OpMessageParamsAt(r Ref[OpMessageParams]) OpMessageParamsRef { return OpMessageParamsRef{r} }

// OpMessageReturns is what OpMessage returns.
type OpMessageReturns struct {
	ValOf[OpMessageReturns] `json:"-"`
}

// OpMessageReturnsRef reads a OpMessageReturns through its fields.
type OpMessageReturnsRef struct{ Ref[OpMessageReturns] }

// OpMessageReturnsAt reads r through its fields.
func OpMessageReturnsAt(r Ref[OpMessageReturns]) OpMessageReturnsRef { return OpMessageReturnsRef{r} }

// OpMessage is the action op.#Message of vela/op.
var OpMessage = NewAction[OpMessageParams, OpMessageReturns, OpMessageReturnsRef]("vela/op", "op.#Message", OpMessageReturnsAt)

// OperationDispatchParamsSelector is generated.
type OperationDispatchParamsSelector struct {
	ValOf[OperationDispatchParamsSelector] `json:"-"`
	ComponentType                          Val[string]            `json:"componentType,omitzero"`
	MatchLabels                            Val[map[string]string] `json:"matchLabels,omitzero"`
}

// OperationDispatchParamsSelectorRef reads a OperationDispatchParamsSelector through its fields.
type OperationDispatchParamsSelectorRef struct {
	Ref[OperationDispatchParamsSelector]
}

// OperationDispatchParamsSelectorAt reads r through its fields.
func OperationDispatchParamsSelectorAt(r Ref[OperationDispatchParamsSelector]) OperationDispatchParamsSelectorRef {
	return OperationDispatchParamsSelectorRef{r}
}

func (r OperationDispatchParamsSelectorRef) ComponentType() Ref[string] {
	return Child[string](r.Ref, "componentType")
}

func (r OperationDispatchParamsSelectorRef) MatchLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "matchLabels")
}

// OperationDispatchParams is what OperationDispatch takes.
type OperationDispatchParams struct {
	ValOf[OperationDispatchParams] `json:"-"`
	// Which components, by all that is given.
	Selector Val[OperationDispatchParamsSelector] `json:"selector,omitzero"`
	// The OperationTemplate each child runs, which the template of this Operation must name in a step.
	Template Val[string] `json:"template,omitzero"`
	// The cluster the children act on. The step's own, if left out.
	Cluster           Val[string]         `json:"cluster,omitzero"`
	Parameters        Val[map[string]any] `json:"parameters,omitzero"`
	InheritParameters Val[[]string]       `json:"inheritParameters,omitzero"`
	OnChildFailure    Val[any]            `json:"onChildFailure,omitzero"`
	OnMissing         Val[string]         `json:"onMissing,omitzero"`
	Retention         Val[map[string]any] `json:"retention,omitzero"`
}

// OperationDispatchParamsRef reads a OperationDispatchParams through its fields.
type OperationDispatchParamsRef struct{ Ref[OperationDispatchParams] }

// OperationDispatchParamsAt reads r through its fields.
func OperationDispatchParamsAt(r Ref[OperationDispatchParams]) OperationDispatchParamsRef {
	return OperationDispatchParamsRef{r}
}

func (r OperationDispatchParamsRef) Selector() OperationDispatchParamsSelectorRef {
	return OperationDispatchParamsSelectorAt(Child[OperationDispatchParamsSelector](r.Ref, "selector"))
}

func (r OperationDispatchParamsRef) Template() Ref[string] { return Child[string](r.Ref, "template") }

func (r OperationDispatchParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r OperationDispatchParamsRef) Parameters() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "parameters")
}

func (r OperationDispatchParamsRef) InheritParameters() Ref[[]string] {
	return Child[[]string](r.Ref, "inheritParameters")
}

func (r OperationDispatchParamsRef) OnChildFailure() Ref[any] {
	return Child[any](r.Ref, "onChildFailure")
}

func (r OperationDispatchParamsRef) OnMissing() Ref[string] { return Child[string](r.Ref, "onMissing") }

func (r OperationDispatchParamsRef) Retention() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "retention")
}

// OperationDispatchReturnsChildren is generated.
type OperationDispatchReturnsChildren struct {
	ValOf[OperationDispatchReturnsChildren] `json:"-"`
	Name                                    Val[string] `json:"name,omitzero"`
	Step                                    Val[string] `json:"step,omitzero"`
	Template                                Val[string] `json:"template,omitzero"`
	Component                               Val[string] `json:"component,omitzero"`
	Cluster                                 Val[string] `json:"cluster,omitzero"`
	Phase                                   Val[string] `json:"phase,omitzero"`
	Message                                 Val[string] `json:"message,omitzero"`
}

// OperationDispatchReturnsChildrenRef reads a OperationDispatchReturnsChildren through its fields.
type OperationDispatchReturnsChildrenRef struct {
	Ref[OperationDispatchReturnsChildren]
}

// OperationDispatchReturnsChildrenAt reads r through its fields.
func OperationDispatchReturnsChildrenAt(r Ref[OperationDispatchReturnsChildren]) OperationDispatchReturnsChildrenRef {
	return OperationDispatchReturnsChildrenRef{r}
}

func (r OperationDispatchReturnsChildrenRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r OperationDispatchReturnsChildrenRef) Step() Ref[string] { return Child[string](r.Ref, "step") }

func (r OperationDispatchReturnsChildrenRef) Template() Ref[string] {
	return Child[string](r.Ref, "template")
}

func (r OperationDispatchReturnsChildrenRef) Component() Ref[string] {
	return Child[string](r.Ref, "component")
}

func (r OperationDispatchReturnsChildrenRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r OperationDispatchReturnsChildrenRef) Phase() Ref[string] {
	return Child[string](r.Ref, "phase")
}

func (r OperationDispatchReturnsChildrenRef) Message() Ref[string] {
	return Child[string](r.Ref, "message")
}

// OperationDispatchReturns is what OperationDispatch returns.
type OperationDispatchReturns struct {
	ValOf[OperationDispatchReturns] `json:"-"`
	Succeeded                       Val[int]                                `json:"succeeded,omitzero"`
	Failed                          Val[int]                                `json:"failed,omitzero"`
	Children                        Val[[]OperationDispatchReturnsChildren] `json:"children,omitzero"`
}

// OperationDispatchReturnsRef reads a OperationDispatchReturns through its fields.
type OperationDispatchReturnsRef struct{ Ref[OperationDispatchReturns] }

// OperationDispatchReturnsAt reads r through its fields.
func OperationDispatchReturnsAt(r Ref[OperationDispatchReturns]) OperationDispatchReturnsRef {
	return OperationDispatchReturnsRef{r}
}

func (r OperationDispatchReturnsRef) Succeeded() Ref[int] { return Child[int](r.Ref, "succeeded") }

func (r OperationDispatchReturnsRef) Failed() Ref[int] { return Child[int](r.Ref, "failed") }

func (r OperationDispatchReturnsRef) Children() Ref[[]OperationDispatchReturnsChildren] {
	return Child[[]OperationDispatchReturnsChildren](r.Ref, "children")
}

// OperationDispatch is the action operation.#Dispatch of vela/operation.
var OperationDispatch = NewAction[OperationDispatchParams, OperationDispatchReturns, OperationDispatchReturnsRef]("vela/operation", "operation.#Dispatch", OperationDispatchReturnsAt)

// OperationControlWorkflowParams is what OperationControlWorkflow takes.
type OperationControlWorkflowParams struct {
	ValOf[OperationControlWorkflowParams] `json:"-"`
	Action                                Val[string] `json:"action,omitzero"`
	// The step to restart from. From the start, if left out or empty.
	Step Val[string] `json:"step,omitzero"`
}

// OperationControlWorkflowParamsRef reads a OperationControlWorkflowParams through its fields.
type OperationControlWorkflowParamsRef struct {
	Ref[OperationControlWorkflowParams]
}

// OperationControlWorkflowParamsAt reads r through its fields.
func OperationControlWorkflowParamsAt(r Ref[OperationControlWorkflowParams]) OperationControlWorkflowParamsRef {
	return OperationControlWorkflowParamsRef{r}
}

func (r OperationControlWorkflowParamsRef) Action() Ref[string] {
	return Child[string](r.Ref, "action")
}

func (r OperationControlWorkflowParamsRef) Step() Ref[string] { return Child[string](r.Ref, "step") }

// OperationControlWorkflowReturns is what OperationControlWorkflow returns.
type OperationControlWorkflowReturns struct {
	ValOf[OperationControlWorkflowReturns] `json:"-"`
}

// OperationControlWorkflowReturnsRef reads a OperationControlWorkflowReturns through its fields.
type OperationControlWorkflowReturnsRef struct {
	Ref[OperationControlWorkflowReturns]
}

// OperationControlWorkflowReturnsAt reads r through its fields.
func OperationControlWorkflowReturnsAt(r Ref[OperationControlWorkflowReturns]) OperationControlWorkflowReturnsRef {
	return OperationControlWorkflowReturnsRef{r}
}

// OperationControlWorkflow is the action operation.#ControlWorkflow of vela/operation.
var OperationControlWorkflow = NewAction[OperationControlWorkflowParams, OperationControlWorkflowReturns, OperationControlWorkflowReturnsRef]("vela/operation", "operation.#ControlWorkflow", OperationControlWorkflowReturnsAt)

// OperationMigrateComponentParams is what OperationMigrateComponent takes.
type OperationMigrateComponentParams struct {
	ValOf[OperationMigrateComponentParams] `json:"-"`
}

// OperationMigrateComponentParamsRef reads a OperationMigrateComponentParams through its fields.
type OperationMigrateComponentParamsRef struct {
	Ref[OperationMigrateComponentParams]
}

// OperationMigrateComponentParamsAt reads r through its fields.
func OperationMigrateComponentParamsAt(r Ref[OperationMigrateComponentParams]) OperationMigrateComponentParamsRef {
	return OperationMigrateComponentParamsRef{r}
}

// OperationMigrateComponentReturns is what OperationMigrateComponent returns.
type OperationMigrateComponentReturns struct {
	ValOf[OperationMigrateComponentReturns] `json:"-"`
}

// OperationMigrateComponentReturnsRef reads a OperationMigrateComponentReturns through its fields.
type OperationMigrateComponentReturnsRef struct {
	Ref[OperationMigrateComponentReturns]
}

// OperationMigrateComponentReturnsAt reads r through its fields.
func OperationMigrateComponentReturnsAt(r Ref[OperationMigrateComponentReturns]) OperationMigrateComponentReturnsRef {
	return OperationMigrateComponentReturnsRef{r}
}

// OperationMigrateComponent is the action operation.#MigrateComponent of vela/operation.
var OperationMigrateComponent = NewAction[OperationMigrateComponentParams, OperationMigrateComponentReturns, OperationMigrateComponentReturnsRef]("vela/operation", "operation.#MigrateComponent", OperationMigrateComponentReturnsAt)

// OperationRemoveTargetParams is what OperationRemoveTarget takes.
type OperationRemoveTargetParams struct {
	ValOf[OperationRemoveTargetParams] `json:"-"`
}

// OperationRemoveTargetParamsRef reads a OperationRemoveTargetParams through its fields.
type OperationRemoveTargetParamsRef struct {
	Ref[OperationRemoveTargetParams]
}

// OperationRemoveTargetParamsAt reads r through its fields.
func OperationRemoveTargetParamsAt(r Ref[OperationRemoveTargetParams]) OperationRemoveTargetParamsRef {
	return OperationRemoveTargetParamsRef{r}
}

// OperationRemoveTargetReturns is what OperationRemoveTarget returns.
type OperationRemoveTargetReturns struct {
	ValOf[OperationRemoveTargetReturns] `json:"-"`
}

// OperationRemoveTargetReturnsRef reads a OperationRemoveTargetReturns through its fields.
type OperationRemoveTargetReturnsRef struct {
	Ref[OperationRemoveTargetReturns]
}

// OperationRemoveTargetReturnsAt reads r through its fields.
func OperationRemoveTargetReturnsAt(r Ref[OperationRemoveTargetReturns]) OperationRemoveTargetReturnsRef {
	return OperationRemoveTargetReturnsRef{r}
}

// OperationRemoveTarget is the action operation.#RemoveTarget of vela/operation.
var OperationRemoveTarget = NewAction[OperationRemoveTargetParams, OperationRemoveTargetReturns, OperationRemoveTargetReturnsRef]("vela/operation", "operation.#RemoveTarget", OperationRemoveTargetReturnsAt)

// OperationUpgradeAddonParams is what OperationUpgradeAddon takes.
type OperationUpgradeAddonParams struct {
	ValOf[OperationUpgradeAddonParams] `json:"-"`
}

// OperationUpgradeAddonParamsRef reads a OperationUpgradeAddonParams through its fields.
type OperationUpgradeAddonParamsRef struct {
	Ref[OperationUpgradeAddonParams]
}

// OperationUpgradeAddonParamsAt reads r through its fields.
func OperationUpgradeAddonParamsAt(r Ref[OperationUpgradeAddonParams]) OperationUpgradeAddonParamsRef {
	return OperationUpgradeAddonParamsRef{r}
}

// OperationUpgradeAddonReturns is what OperationUpgradeAddon returns.
type OperationUpgradeAddonReturns struct {
	ValOf[OperationUpgradeAddonReturns] `json:"-"`
}

// OperationUpgradeAddonReturnsRef reads a OperationUpgradeAddonReturns through its fields.
type OperationUpgradeAddonReturnsRef struct {
	Ref[OperationUpgradeAddonReturns]
}

// OperationUpgradeAddonReturnsAt reads r through its fields.
func OperationUpgradeAddonReturnsAt(r Ref[OperationUpgradeAddonReturns]) OperationUpgradeAddonReturnsRef {
	return OperationUpgradeAddonReturnsRef{r}
}

// OperationUpgradeAddon is the action operation.#UpgradeAddon of vela/operation.
var OperationUpgradeAddon = NewAction[OperationUpgradeAddonParams, OperationUpgradeAddonReturns, OperationUpgradeAddonReturnsRef]("vela/operation", "operation.#UpgradeAddon", OperationUpgradeAddonReturnsAt)

// OperationWriteStatusParams is what OperationWriteStatus takes.
type OperationWriteStatusParams struct {
	ValOf[OperationWriteStatusParams] `json:"-"`
	// What to record. Merged into what is there: a field set to null is taken out, and a list replaces the one before it.
	Patch Val[map[string]any] `json:"patch,omitzero"`
}

// OperationWriteStatusParamsRef reads a OperationWriteStatusParams through its fields.
type OperationWriteStatusParamsRef struct {
	Ref[OperationWriteStatusParams]
}

// OperationWriteStatusParamsAt reads r through its fields.
func OperationWriteStatusParamsAt(r Ref[OperationWriteStatusParams]) OperationWriteStatusParamsRef {
	return OperationWriteStatusParamsRef{r}
}

func (r OperationWriteStatusParamsRef) Patch() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "patch")
}

// OperationWriteStatusReturns is what OperationWriteStatus returns.
type OperationWriteStatusReturns struct {
	ValOf[OperationWriteStatusReturns] `json:"-"`
}

// OperationWriteStatusReturnsRef reads a OperationWriteStatusReturns through its fields.
type OperationWriteStatusReturnsRef struct {
	Ref[OperationWriteStatusReturns]
}

// OperationWriteStatusReturnsAt reads r through its fields.
func OperationWriteStatusReturnsAt(r Ref[OperationWriteStatusReturns]) OperationWriteStatusReturnsRef {
	return OperationWriteStatusReturnsRef{r}
}

// OperationWriteStatus is the action operation.#WriteStatus of vela/operation.
var OperationWriteStatus = NewAction[OperationWriteStatusParams, OperationWriteStatusReturns, OperationWriteStatusReturnsRef]("vela/operation", "operation.#WriteStatus", OperationWriteStatusReturnsAt)

// PlatformInfoParams is what PlatformInfo takes.
type PlatformInfoParams struct {
	ValOf[PlatformInfoParams] `json:"-"`
}

// PlatformInfoParamsRef reads a PlatformInfoParams through its fields.
type PlatformInfoParamsRef struct{ Ref[PlatformInfoParams] }

// PlatformInfoParamsAt reads r through its fields.
func PlatformInfoParamsAt(r Ref[PlatformInfoParams]) PlatformInfoParamsRef {
	return PlatformInfoParamsRef{r}
}

// PlatformInfoReturns is what PlatformInfo returns.
type PlatformInfoReturns struct {
	ValOf[PlatformInfoReturns] `json:"-"`
	// The KubeVela version, such as v1.13.0
	Version Val[string] `json:"version,omitzero"`
	// The commit it was built from
	Revision Val[string] `json:"revision,omitzero"`
	// The namespace KubeVela's own definitions are installed in
	Namespace Val[string] `json:"namespace,omitzero"`
	// Whether each of KubeVela's feature gates is on
	FeatureGates Val[map[string]bool] `json:"featureGates,omitzero"`
}

// PlatformInfoReturnsRef reads a PlatformInfoReturns through its fields.
type PlatformInfoReturnsRef struct{ Ref[PlatformInfoReturns] }

// PlatformInfoReturnsAt reads r through its fields.
func PlatformInfoReturnsAt(r Ref[PlatformInfoReturns]) PlatformInfoReturnsRef {
	return PlatformInfoReturnsRef{r}
}

func (r PlatformInfoReturnsRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

func (r PlatformInfoReturnsRef) Revision() Ref[string] { return Child[string](r.Ref, "revision") }

func (r PlatformInfoReturnsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r PlatformInfoReturnsRef) FeatureGates() Ref[map[string]bool] {
	return Child[map[string]bool](r.Ref, "featureGates")
}

// PlatformInfo is the action platform.#Info of vela/platform.
var PlatformInfo = NewAction[PlatformInfoParams, PlatformInfoReturns, PlatformInfoReturnsRef]("vela/platform", "platform.#Info", PlatformInfoReturnsAt)

// PlatformDefinitionsParams is what PlatformDefinitions takes.
type PlatformDefinitionsParams struct {
	ValOf[PlatformDefinitionsParams] `json:"-"`
	// Which definitions to read
	Type Val[string] `json:"type,omitzero"`
	// Namespace they are installed in. Defaults to vela-system
	Namespace Val[string] `json:"namespace,omitzero"`
	// Labels a definition must carry
	Labels Val[map[string]string] `json:"labels,omitzero"`
}

// PlatformDefinitionsParamsRef reads a PlatformDefinitionsParams through its fields.
type PlatformDefinitionsParamsRef struct{ Ref[PlatformDefinitionsParams] }

// PlatformDefinitionsParamsAt reads r through its fields.
func PlatformDefinitionsParamsAt(r Ref[PlatformDefinitionsParams]) PlatformDefinitionsParamsRef {
	return PlatformDefinitionsParamsRef{r}
}

func (r PlatformDefinitionsParamsRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r PlatformDefinitionsParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r PlatformDefinitionsParamsRef) Labels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "labels")
}

// PlatformDefinitionsReturns is what PlatformDefinitions returns.
type PlatformDefinitionsReturns struct {
	ValOf[PlatformDefinitionsReturns] `json:"-"`
	Definitions                       Val[[]any] `json:"definitions,omitzero"`
}

// PlatformDefinitionsReturnsRef reads a PlatformDefinitionsReturns through its fields.
type PlatformDefinitionsReturnsRef struct {
	Ref[PlatformDefinitionsReturns]
}

// PlatformDefinitionsReturnsAt reads r through its fields.
func PlatformDefinitionsReturnsAt(r Ref[PlatformDefinitionsReturns]) PlatformDefinitionsReturnsRef {
	return PlatformDefinitionsReturnsRef{r}
}

func (r PlatformDefinitionsReturnsRef) Definitions() Ref[[]any] {
	return Child[[]any](r.Ref, "definitions")
}

// PlatformDefinitions is the action platform.#Definitions of vela/platform.
var PlatformDefinitions = NewAction[PlatformDefinitionsParams, PlatformDefinitionsReturns, PlatformDefinitionsReturnsRef]("vela/platform", "platform.#Definitions", PlatformDefinitionsReturnsAt)

// PlatformDefinitionParams is what PlatformDefinition takes.
type PlatformDefinitionParams struct {
	ValOf[PlatformDefinitionParams] `json:"-"`
	// The type of the definition
	Type Val[string] `json:"type,omitzero"`
	// Its name, as an Application writes it and without a version
	Name Val[string] `json:"name,omitzero"`
	// Namespace it is installed in. Defaults to vela-system
	Namespace Val[string] `json:"namespace,omitzero"`
}

// PlatformDefinitionParamsRef reads a PlatformDefinitionParams through its fields.
type PlatformDefinitionParamsRef struct{ Ref[PlatformDefinitionParams] }

// PlatformDefinitionParamsAt reads r through its fields.
func PlatformDefinitionParamsAt(r Ref[PlatformDefinitionParams]) PlatformDefinitionParamsRef {
	return PlatformDefinitionParamsRef{r}
}

func (r PlatformDefinitionParamsRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r PlatformDefinitionParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r PlatformDefinitionParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// PlatformDefinitionReturns is what PlatformDefinition returns.
type PlatformDefinitionReturns struct {
	ValOf[PlatformDefinitionReturns] `json:"-"`
	// Whether the definition is installed. Every other field is empty when it is not
	Found Val[bool] `json:"found,omitzero"`
	// The JSON Schema of its parameters. Absent when it could not be read, and message says why
	Parameters Val[map[string]any] `json:"parameters,omitzero"`
	// The parameters that must be given, being required and without a default
	Required Val[[]string] `json:"required,omitzero"`
	// Why parameters is absent, or what it may lack. Empty otherwise
	Message Val[string] `json:"message,omitzero"`
}

// PlatformDefinitionReturnsRef reads a PlatformDefinitionReturns through its fields.
type PlatformDefinitionReturnsRef struct{ Ref[PlatformDefinitionReturns] }

// PlatformDefinitionReturnsAt reads r through its fields.
func PlatformDefinitionReturnsAt(r Ref[PlatformDefinitionReturns]) PlatformDefinitionReturnsRef {
	return PlatformDefinitionReturnsRef{r}
}

func (r PlatformDefinitionReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

func (r PlatformDefinitionReturnsRef) Parameters() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "parameters")
}

func (r PlatformDefinitionReturnsRef) Required() Ref[[]string] {
	return Child[[]string](r.Ref, "required")
}

func (r PlatformDefinitionReturnsRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// PlatformDefinition is the action platform.#Definition of vela/platform.
var PlatformDefinition = NewAction[PlatformDefinitionParams, PlatformDefinitionReturns, PlatformDefinitionReturnsRef]("vela/platform", "platform.#Definition", PlatformDefinitionReturnsAt)

// PlatformAddonsParams is what PlatformAddons takes.
type PlatformAddonsParams struct {
	ValOf[PlatformAddonsParams] `json:"-"`
}

// PlatformAddonsParamsRef reads a PlatformAddonsParams through its fields.
type PlatformAddonsParamsRef struct{ Ref[PlatformAddonsParams] }

// PlatformAddonsParamsAt reads r through its fields.
func PlatformAddonsParamsAt(r Ref[PlatformAddonsParams]) PlatformAddonsParamsRef {
	return PlatformAddonsParamsRef{r}
}

// PlatformAddonsReturns is what PlatformAddons returns.
type PlatformAddonsReturns struct {
	ValOf[PlatformAddonsReturns] `json:"-"`
	Addons                       Val[[]any] `json:"addons,omitzero"`
}

// PlatformAddonsReturnsRef reads a PlatformAddonsReturns through its fields.
type PlatformAddonsReturnsRef struct{ Ref[PlatformAddonsReturns] }

// PlatformAddonsReturnsAt reads r through its fields.
func PlatformAddonsReturnsAt(r Ref[PlatformAddonsReturns]) PlatformAddonsReturnsRef {
	return PlatformAddonsReturnsRef{r}
}

func (r PlatformAddonsReturnsRef) Addons() Ref[[]any] { return Child[[]any](r.Ref, "addons") }

// PlatformAddons is the action platform.#Addons of vela/platform.
var PlatformAddons = NewAction[PlatformAddonsParams, PlatformAddonsReturns, PlatformAddonsReturnsRef]("vela/platform", "platform.#Addons", PlatformAddonsReturnsAt)

// PlatformAddonParams is what PlatformAddon takes.
type PlatformAddonParams struct {
	ValOf[PlatformAddonParams] `json:"-"`
	// Name of the addon
	Name Val[string] `json:"name,omitzero"`
}

// PlatformAddonParamsRef reads a PlatformAddonParams through its fields.
type PlatformAddonParamsRef struct{ Ref[PlatformAddonParams] }

// PlatformAddonParamsAt reads r through its fields.
func PlatformAddonParamsAt(r Ref[PlatformAddonParams]) PlatformAddonParamsRef {
	return PlatformAddonParamsRef{r}
}

func (r PlatformAddonParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

// PlatformAddonReturns is what PlatformAddon returns.
type PlatformAddonReturns struct {
	ValOf[PlatformAddonReturns] `json:"-"`
	// Whether the addon is enabled. Every other field is empty when it is not
	Found Val[bool] `json:"found,omitzero"`
}

// PlatformAddonReturnsRef reads a PlatformAddonReturns through its fields.
type PlatformAddonReturnsRef struct{ Ref[PlatformAddonReturns] }

// PlatformAddonReturnsAt reads r through its fields.
func PlatformAddonReturnsAt(r Ref[PlatformAddonReturns]) PlatformAddonReturnsRef {
	return PlatformAddonReturnsRef{r}
}

func (r PlatformAddonReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// PlatformAddon is the action platform.#Addon of vela/platform.
var PlatformAddon = NewAction[PlatformAddonParams, PlatformAddonReturns, PlatformAddonReturnsRef]("vela/platform", "platform.#Addon", PlatformAddonReturnsAt)

// PlatformCratesParams is what PlatformCrates takes.
type PlatformCratesParams struct {
	ValOf[PlatformCratesParams] `json:"-"`
}

// PlatformCratesParamsRef reads a PlatformCratesParams through its fields.
type PlatformCratesParamsRef struct{ Ref[PlatformCratesParams] }

// PlatformCratesParamsAt reads r through its fields.
func PlatformCratesParamsAt(r Ref[PlatformCratesParams]) PlatformCratesParamsRef {
	return PlatformCratesParamsRef{r}
}

// PlatformCratesReturnsCratesLines is generated.
type PlatformCratesReturnsCratesLines struct {
	ValOf[PlatformCratesReturnsCratesLines] `json:"-"`
	// The line, such as v1alpha1
	ApiVersion Val[string] `json:"apiVersion,omitzero"`
	// installed, pending, deprecated, retired or off
	State Val[string] `json:"state,omitzero"`
	// The definitions installed, as an Application names them
	Definitions Val[[]string] `json:"definitions,omitzero"`
}

// PlatformCratesReturnsCratesLinesRef reads a PlatformCratesReturnsCratesLines through its fields.
type PlatformCratesReturnsCratesLinesRef struct {
	Ref[PlatformCratesReturnsCratesLines]
}

// PlatformCratesReturnsCratesLinesAt reads r through its fields.
func PlatformCratesReturnsCratesLinesAt(r Ref[PlatformCratesReturnsCratesLines]) PlatformCratesReturnsCratesLinesRef {
	return PlatformCratesReturnsCratesLinesRef{r}
}

func (r PlatformCratesReturnsCratesLinesRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

func (r PlatformCratesReturnsCratesLinesRef) State() Ref[string] {
	return Child[string](r.Ref, "state")
}

func (r PlatformCratesReturnsCratesLinesRef) Definitions() Ref[[]string] {
	return Child[[]string](r.Ref, "definitions")
}

// PlatformCratesReturnsCrates is generated.
type PlatformCratesReturnsCrates struct {
	ValOf[PlatformCratesReturnsCrates] `json:"-"`
	Name                               Val[string] `json:"name,omitzero"`
	// The version installed. Empty when its definitions were applied by hand
	Version Val[string] `json:"version,omitzero"`
	// The crate registry it came from
	Registry Val[string] `json:"registry,omitzero"`
	// The addon that installed it, empty when none did
	Addon Val[string]                             `json:"addon,omitzero"`
	Lines Val[[]PlatformCratesReturnsCratesLines] `json:"lines,omitzero"`
}

// PlatformCratesReturnsCratesRef reads a PlatformCratesReturnsCrates through its fields.
type PlatformCratesReturnsCratesRef struct {
	Ref[PlatformCratesReturnsCrates]
}

// PlatformCratesReturnsCratesAt reads r through its fields.
func PlatformCratesReturnsCratesAt(r Ref[PlatformCratesReturnsCrates]) PlatformCratesReturnsCratesRef {
	return PlatformCratesReturnsCratesRef{r}
}

func (r PlatformCratesReturnsCratesRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r PlatformCratesReturnsCratesRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

func (r PlatformCratesReturnsCratesRef) Registry() Ref[string] {
	return Child[string](r.Ref, "registry")
}

func (r PlatformCratesReturnsCratesRef) Addon() Ref[string] { return Child[string](r.Ref, "addon") }

func (r PlatformCratesReturnsCratesRef) Lines() Ref[[]PlatformCratesReturnsCratesLines] {
	return Child[[]PlatformCratesReturnsCratesLines](r.Ref, "lines")
}

// PlatformCratesReturns is what PlatformCrates returns.
type PlatformCratesReturns struct {
	ValOf[PlatformCratesReturns] `json:"-"`
	Crates                       Val[[]PlatformCratesReturnsCrates] `json:"crates,omitzero"`
}

// PlatformCratesReturnsRef reads a PlatformCratesReturns through its fields.
type PlatformCratesReturnsRef struct{ Ref[PlatformCratesReturns] }

// PlatformCratesReturnsAt reads r through its fields.
func PlatformCratesReturnsAt(r Ref[PlatformCratesReturns]) PlatformCratesReturnsRef {
	return PlatformCratesReturnsRef{r}
}

func (r PlatformCratesReturnsRef) Crates() Ref[[]PlatformCratesReturnsCrates] {
	return Child[[]PlatformCratesReturnsCrates](r.Ref, "crates")
}

// PlatformCrates is the action platform.#Crates of vela/platform.
var PlatformCrates = NewAction[PlatformCratesParams, PlatformCratesReturns, PlatformCratesReturnsRef]("vela/platform", "platform.#Crates", PlatformCratesReturnsAt)

// QlListResourcesInAppParams is what QlListResourcesInApp takes.
type QlListResourcesInAppParams struct {
	ValOf[QlListResourcesInAppParams] `json:"-"`
}

// QlListResourcesInAppParamsRef reads a QlListResourcesInAppParams through its fields.
type QlListResourcesInAppParamsRef struct {
	Ref[QlListResourcesInAppParams]
}

// QlListResourcesInAppParamsAt reads r through its fields.
func QlListResourcesInAppParamsAt(r Ref[QlListResourcesInAppParams]) QlListResourcesInAppParamsRef {
	return QlListResourcesInAppParamsRef{r}
}

// QlListResourcesInAppReturns is what QlListResourcesInApp returns.
type QlListResourcesInAppReturns struct {
	ValOf[QlListResourcesInAppReturns] `json:"-"`
}

// QlListResourcesInAppReturnsRef reads a QlListResourcesInAppReturns through its fields.
type QlListResourcesInAppReturnsRef struct {
	Ref[QlListResourcesInAppReturns]
}

// QlListResourcesInAppReturnsAt reads r through its fields.
func QlListResourcesInAppReturnsAt(r Ref[QlListResourcesInAppReturns]) QlListResourcesInAppReturnsRef {
	return QlListResourcesInAppReturnsRef{r}
}

// QlListResourcesInApp is the action ql.#ListResourcesInApp of vela/ql.
var QlListResourcesInApp = NewAction[QlListResourcesInAppParams, QlListResourcesInAppReturns, QlListResourcesInAppReturnsRef]("vela/ql", "ql.#ListResourcesInApp", QlListResourcesInAppReturnsAt)

// QlListAppliedResourcesParams is what QlListAppliedResources takes.
type QlListAppliedResourcesParams struct {
	ValOf[QlListAppliedResourcesParams] `json:"-"`
}

// QlListAppliedResourcesParamsRef reads a QlListAppliedResourcesParams through its fields.
type QlListAppliedResourcesParamsRef struct {
	Ref[QlListAppliedResourcesParams]
}

// QlListAppliedResourcesParamsAt reads r through its fields.
func QlListAppliedResourcesParamsAt(r Ref[QlListAppliedResourcesParams]) QlListAppliedResourcesParamsRef {
	return QlListAppliedResourcesParamsRef{r}
}

// QlListAppliedResourcesReturns is what QlListAppliedResources returns.
type QlListAppliedResourcesReturns struct {
	ValOf[QlListAppliedResourcesReturns] `json:"-"`
}

// QlListAppliedResourcesReturnsRef reads a QlListAppliedResourcesReturns through its fields.
type QlListAppliedResourcesReturnsRef struct {
	Ref[QlListAppliedResourcesReturns]
}

// QlListAppliedResourcesReturnsAt reads r through its fields.
func QlListAppliedResourcesReturnsAt(r Ref[QlListAppliedResourcesReturns]) QlListAppliedResourcesReturnsRef {
	return QlListAppliedResourcesReturnsRef{r}
}

// QlListAppliedResources is the action ql.#ListAppliedResources of vela/ql.
var QlListAppliedResources = NewAction[QlListAppliedResourcesParams, QlListAppliedResourcesReturns, QlListAppliedResourcesReturnsRef]("vela/ql", "ql.#ListAppliedResources", QlListAppliedResourcesReturnsAt)

// QlCollectPodsParams is what QlCollectPods takes.
type QlCollectPodsParams struct {
	ValOf[QlCollectPodsParams] `json:"-"`
}

// QlCollectPodsParamsRef reads a QlCollectPodsParams through its fields.
type QlCollectPodsParamsRef struct{ Ref[QlCollectPodsParams] }

// QlCollectPodsParamsAt reads r through its fields.
func QlCollectPodsParamsAt(r Ref[QlCollectPodsParams]) QlCollectPodsParamsRef {
	return QlCollectPodsParamsRef{r}
}

// QlCollectPodsReturns is what QlCollectPods returns.
type QlCollectPodsReturns struct {
	ValOf[QlCollectPodsReturns] `json:"-"`
}

// QlCollectPodsReturnsRef reads a QlCollectPodsReturns through its fields.
type QlCollectPodsReturnsRef struct{ Ref[QlCollectPodsReturns] }

// QlCollectPodsReturnsAt reads r through its fields.
func QlCollectPodsReturnsAt(r Ref[QlCollectPodsReturns]) QlCollectPodsReturnsRef {
	return QlCollectPodsReturnsRef{r}
}

// QlCollectPods is the action ql.#CollectPods of vela/ql.
var QlCollectPods = NewAction[QlCollectPodsParams, QlCollectPodsReturns, QlCollectPodsReturnsRef]("vela/ql", "ql.#CollectPods", QlCollectPodsReturnsAt)

// QlCollectServicesParams is what QlCollectServices takes.
type QlCollectServicesParams struct {
	ValOf[QlCollectServicesParams] `json:"-"`
}

// QlCollectServicesParamsRef reads a QlCollectServicesParams through its fields.
type QlCollectServicesParamsRef struct{ Ref[QlCollectServicesParams] }

// QlCollectServicesParamsAt reads r through its fields.
func QlCollectServicesParamsAt(r Ref[QlCollectServicesParams]) QlCollectServicesParamsRef {
	return QlCollectServicesParamsRef{r}
}

// QlCollectServicesReturns is what QlCollectServices returns.
type QlCollectServicesReturns struct {
	ValOf[QlCollectServicesReturns] `json:"-"`
}

// QlCollectServicesReturnsRef reads a QlCollectServicesReturns through its fields.
type QlCollectServicesReturnsRef struct{ Ref[QlCollectServicesReturns] }

// QlCollectServicesReturnsAt reads r through its fields.
func QlCollectServicesReturnsAt(r Ref[QlCollectServicesReturns]) QlCollectServicesReturnsRef {
	return QlCollectServicesReturnsRef{r}
}

// QlCollectServices is the action ql.#CollectServices of vela/ql.
var QlCollectServices = NewAction[QlCollectServicesParams, QlCollectServicesReturns, QlCollectServicesReturnsRef]("vela/ql", "ql.#CollectServices", QlCollectServicesReturnsAt)

// QlSearchEventsParams is what QlSearchEvents takes.
type QlSearchEventsParams struct {
	ValOf[QlSearchEventsParams] `json:"-"`
}

// QlSearchEventsParamsRef reads a QlSearchEventsParams through its fields.
type QlSearchEventsParamsRef struct{ Ref[QlSearchEventsParams] }

// QlSearchEventsParamsAt reads r through its fields.
func QlSearchEventsParamsAt(r Ref[QlSearchEventsParams]) QlSearchEventsParamsRef {
	return QlSearchEventsParamsRef{r}
}

// QlSearchEventsReturns is what QlSearchEvents returns.
type QlSearchEventsReturns struct {
	ValOf[QlSearchEventsReturns] `json:"-"`
}

// QlSearchEventsReturnsRef reads a QlSearchEventsReturns through its fields.
type QlSearchEventsReturnsRef struct{ Ref[QlSearchEventsReturns] }

// QlSearchEventsReturnsAt reads r through its fields.
func QlSearchEventsReturnsAt(r Ref[QlSearchEventsReturns]) QlSearchEventsReturnsRef {
	return QlSearchEventsReturnsRef{r}
}

// QlSearchEvents is the action ql.#SearchEvents of vela/ql.
var QlSearchEvents = NewAction[QlSearchEventsParams, QlSearchEventsReturns, QlSearchEventsReturnsRef]("vela/ql", "ql.#SearchEvents", QlSearchEventsReturnsAt)

// QlCollectLogsInPodParams is what QlCollectLogsInPod takes.
type QlCollectLogsInPodParams struct {
	ValOf[QlCollectLogsInPodParams] `json:"-"`
}

// QlCollectLogsInPodParamsRef reads a QlCollectLogsInPodParams through its fields.
type QlCollectLogsInPodParamsRef struct{ Ref[QlCollectLogsInPodParams] }

// QlCollectLogsInPodParamsAt reads r through its fields.
func QlCollectLogsInPodParamsAt(r Ref[QlCollectLogsInPodParams]) QlCollectLogsInPodParamsRef {
	return QlCollectLogsInPodParamsRef{r}
}

// QlCollectLogsInPodReturns is what QlCollectLogsInPod returns.
type QlCollectLogsInPodReturns struct {
	ValOf[QlCollectLogsInPodReturns] `json:"-"`
}

// QlCollectLogsInPodReturnsRef reads a QlCollectLogsInPodReturns through its fields.
type QlCollectLogsInPodReturnsRef struct{ Ref[QlCollectLogsInPodReturns] }

// QlCollectLogsInPodReturnsAt reads r through its fields.
func QlCollectLogsInPodReturnsAt(r Ref[QlCollectLogsInPodReturns]) QlCollectLogsInPodReturnsRef {
	return QlCollectLogsInPodReturnsRef{r}
}

// QlCollectLogsInPod is the action ql.#CollectLogsInPod of vela/ql.
var QlCollectLogsInPod = NewAction[QlCollectLogsInPodParams, QlCollectLogsInPodReturns, QlCollectLogsInPodReturnsRef]("vela/ql", "ql.#CollectLogsInPod", QlCollectLogsInPodReturnsAt)

// QlCollectServiceEndpointsParams is what QlCollectServiceEndpoints takes.
type QlCollectServiceEndpointsParams struct {
	ValOf[QlCollectServiceEndpointsParams] `json:"-"`
}

// QlCollectServiceEndpointsParamsRef reads a QlCollectServiceEndpointsParams through its fields.
type QlCollectServiceEndpointsParamsRef struct {
	Ref[QlCollectServiceEndpointsParams]
}

// QlCollectServiceEndpointsParamsAt reads r through its fields.
func QlCollectServiceEndpointsParamsAt(r Ref[QlCollectServiceEndpointsParams]) QlCollectServiceEndpointsParamsRef {
	return QlCollectServiceEndpointsParamsRef{r}
}

// QlCollectServiceEndpointsReturns is what QlCollectServiceEndpoints returns.
type QlCollectServiceEndpointsReturns struct {
	ValOf[QlCollectServiceEndpointsReturns] `json:"-"`
}

// QlCollectServiceEndpointsReturnsRef reads a QlCollectServiceEndpointsReturns through its fields.
type QlCollectServiceEndpointsReturnsRef struct {
	Ref[QlCollectServiceEndpointsReturns]
}

// QlCollectServiceEndpointsReturnsAt reads r through its fields.
func QlCollectServiceEndpointsReturnsAt(r Ref[QlCollectServiceEndpointsReturns]) QlCollectServiceEndpointsReturnsRef {
	return QlCollectServiceEndpointsReturnsRef{r}
}

// QlCollectServiceEndpoints is the action ql.#CollectServiceEndpoints of vela/ql.
var QlCollectServiceEndpoints = NewAction[QlCollectServiceEndpointsParams, QlCollectServiceEndpointsReturns, QlCollectServiceEndpointsReturnsRef]("vela/ql", "ql.#CollectServiceEndpoints", QlCollectServiceEndpointsReturnsAt)

// QlGetApplicationTreeParams is what QlGetApplicationTree takes.
type QlGetApplicationTreeParams struct {
	ValOf[QlGetApplicationTreeParams] `json:"-"`
}

// QlGetApplicationTreeParamsRef reads a QlGetApplicationTreeParams through its fields.
type QlGetApplicationTreeParamsRef struct {
	Ref[QlGetApplicationTreeParams]
}

// QlGetApplicationTreeParamsAt reads r through its fields.
func QlGetApplicationTreeParamsAt(r Ref[QlGetApplicationTreeParams]) QlGetApplicationTreeParamsRef {
	return QlGetApplicationTreeParamsRef{r}
}

// QlGetApplicationTreeReturns is what QlGetApplicationTree returns.
type QlGetApplicationTreeReturns struct {
	ValOf[QlGetApplicationTreeReturns] `json:"-"`
}

// QlGetApplicationTreeReturnsRef reads a QlGetApplicationTreeReturns through its fields.
type QlGetApplicationTreeReturnsRef struct {
	Ref[QlGetApplicationTreeReturns]
}

// QlGetApplicationTreeReturnsAt reads r through its fields.
func QlGetApplicationTreeReturnsAt(r Ref[QlGetApplicationTreeReturns]) QlGetApplicationTreeReturnsRef {
	return QlGetApplicationTreeReturnsRef{r}
}

// QlGetApplicationTree is the action ql.#GetApplicationTree of vela/ql.
var QlGetApplicationTree = NewAction[QlGetApplicationTreeParams, QlGetApplicationTreeReturns, QlGetApplicationTreeReturnsRef]("vela/ql", "ql.#GetApplicationTree", QlGetApplicationTreeReturnsAt)

// QlApplyParams is what QlApply takes.
type QlApplyParams struct {
	ValOf[QlApplyParams] `json:"-"`
}

// QlApplyParamsRef reads a QlApplyParams through its fields.
type QlApplyParamsRef struct{ Ref[QlApplyParams] }

// QlApplyParamsAt reads r through its fields.
func QlApplyParamsAt(r Ref[QlApplyParams]) QlApplyParamsRef { return QlApplyParamsRef{r} }

// QlApplyReturns is what QlApply returns.
type QlApplyReturns struct {
	ValOf[QlApplyReturns] `json:"-"`
}

// QlApplyReturnsRef reads a QlApplyReturns through its fields.
type QlApplyReturnsRef struct{ Ref[QlApplyReturns] }

// QlApplyReturnsAt reads r through its fields.
func QlApplyReturnsAt(r Ref[QlApplyReturns]) QlApplyReturnsRef { return QlApplyReturnsRef{r} }

// QlApply is the action ql.#Apply of vela/ql.
var QlApply = NewAction[QlApplyParams, QlApplyReturns, QlApplyReturnsRef]("vela/ql", "ql.#Apply", QlApplyReturnsAt)

// QlPatchParams is what QlPatch takes.
type QlPatchParams struct {
	ValOf[QlPatchParams] `json:"-"`
}

// QlPatchParamsRef reads a QlPatchParams through its fields.
type QlPatchParamsRef struct{ Ref[QlPatchParams] }

// QlPatchParamsAt reads r through its fields.
func QlPatchParamsAt(r Ref[QlPatchParams]) QlPatchParamsRef { return QlPatchParamsRef{r} }

// QlPatchReturns is what QlPatch returns.
type QlPatchReturns struct {
	ValOf[QlPatchReturns] `json:"-"`
}

// QlPatchReturnsRef reads a QlPatchReturns through its fields.
type QlPatchReturnsRef struct{ Ref[QlPatchReturns] }

// QlPatchReturnsAt reads r through its fields.
func QlPatchReturnsAt(r Ref[QlPatchReturns]) QlPatchReturnsRef { return QlPatchReturnsRef{r} }

// QlPatch is the action ql.#Patch of vela/ql.
var QlPatch = NewAction[QlPatchParams, QlPatchReturns, QlPatchReturnsRef]("vela/ql", "ql.#Patch", QlPatchReturnsAt)

// QlApplyInParallelParams is what QlApplyInParallel takes.
type QlApplyInParallelParams struct {
	ValOf[QlApplyInParallelParams] `json:"-"`
}

// QlApplyInParallelParamsRef reads a QlApplyInParallelParams through its fields.
type QlApplyInParallelParamsRef struct{ Ref[QlApplyInParallelParams] }

// QlApplyInParallelParamsAt reads r through its fields.
func QlApplyInParallelParamsAt(r Ref[QlApplyInParallelParams]) QlApplyInParallelParamsRef {
	return QlApplyInParallelParamsRef{r}
}

// QlApplyInParallelReturns is what QlApplyInParallel returns.
type QlApplyInParallelReturns struct {
	ValOf[QlApplyInParallelReturns] `json:"-"`
}

// QlApplyInParallelReturnsRef reads a QlApplyInParallelReturns through its fields.
type QlApplyInParallelReturnsRef struct{ Ref[QlApplyInParallelReturns] }

// QlApplyInParallelReturnsAt reads r through its fields.
func QlApplyInParallelReturnsAt(r Ref[QlApplyInParallelReturns]) QlApplyInParallelReturnsRef {
	return QlApplyInParallelReturnsRef{r}
}

// QlApplyInParallel is the action ql.#ApplyInParallel of vela/ql.
var QlApplyInParallel = NewAction[QlApplyInParallelParams, QlApplyInParallelReturns, QlApplyInParallelReturnsRef]("vela/ql", "ql.#ApplyInParallel", QlApplyInParallelReturnsAt)

// QlReadParams is what QlRead takes.
type QlReadParams struct {
	ValOf[QlReadParams] `json:"-"`
}

// QlReadParamsRef reads a QlReadParams through its fields.
type QlReadParamsRef struct{ Ref[QlReadParams] }

// QlReadParamsAt reads r through its fields.
func QlReadParamsAt(r Ref[QlReadParams]) QlReadParamsRef { return QlReadParamsRef{r} }

// QlReadReturns is what QlRead returns.
type QlReadReturns struct {
	ValOf[QlReadReturns] `json:"-"`
}

// QlReadReturnsRef reads a QlReadReturns through its fields.
type QlReadReturnsRef struct{ Ref[QlReadReturns] }

// QlReadReturnsAt reads r through its fields.
func QlReadReturnsAt(r Ref[QlReadReturns]) QlReadReturnsRef { return QlReadReturnsRef{r} }

// QlRead is the action ql.#Read of vela/ql.
var QlRead = NewAction[QlReadParams, QlReadReturns, QlReadReturnsRef]("vela/ql", "ql.#Read", QlReadReturnsAt)

// QlListParams is what QlList takes.
type QlListParams struct {
	ValOf[QlListParams] `json:"-"`
}

// QlListParamsRef reads a QlListParams through its fields.
type QlListParamsRef struct{ Ref[QlListParams] }

// QlListParamsAt reads r through its fields.
func QlListParamsAt(r Ref[QlListParams]) QlListParamsRef { return QlListParamsRef{r} }

// QlListReturns is what QlList returns.
type QlListReturns struct {
	ValOf[QlListReturns] `json:"-"`
}

// QlListReturnsRef reads a QlListReturns through its fields.
type QlListReturnsRef struct{ Ref[QlListReturns] }

// QlListReturnsAt reads r through its fields.
func QlListReturnsAt(r Ref[QlListReturns]) QlListReturnsRef { return QlListReturnsRef{r} }

// QlList is the action ql.#List of vela/ql.
var QlList = NewAction[QlListParams, QlListReturns, QlListReturnsRef]("vela/ql", "ql.#List", QlListReturnsAt)

// QlDeleteParams is what QlDelete takes.
type QlDeleteParams struct {
	ValOf[QlDeleteParams] `json:"-"`
}

// QlDeleteParamsRef reads a QlDeleteParams through its fields.
type QlDeleteParamsRef struct{ Ref[QlDeleteParams] }

// QlDeleteParamsAt reads r through its fields.
func QlDeleteParamsAt(r Ref[QlDeleteParams]) QlDeleteParamsRef { return QlDeleteParamsRef{r} }

// QlDeleteReturns is what QlDelete returns.
type QlDeleteReturns struct {
	ValOf[QlDeleteReturns] `json:"-"`
}

// QlDeleteReturnsRef reads a QlDeleteReturns through its fields.
type QlDeleteReturnsRef struct{ Ref[QlDeleteReturns] }

// QlDeleteReturnsAt reads r through its fields.
func QlDeleteReturnsAt(r Ref[QlDeleteReturns]) QlDeleteReturnsRef { return QlDeleteReturnsRef{r} }

// QlDelete is the action ql.#Delete of vela/ql.
var QlDelete = NewAction[QlDeleteParams, QlDeleteReturns, QlDeleteReturnsRef]("vela/ql", "ql.#Delete", QlDeleteReturnsAt)

// QueryListResourcesInAppParamsAppFilter is generated.
type QueryListResourcesInAppParamsAppFilter struct {
	ValOf[QueryListResourcesInAppParamsAppFilter] `json:"-"`
	Cluster                                       Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                              Val[string]   `json:"clusterNamespace,omitzero"`
	Components                                    Val[[]string] `json:"components,omitzero"`
	Kind                                          Val[string]   `json:"kind,omitzero"`
	ApiVersion                                    Val[string]   `json:"apiVersion,omitzero"`
}

// QueryListResourcesInAppParamsAppFilterRef reads a QueryListResourcesInAppParamsAppFilter through its fields.
type QueryListResourcesInAppParamsAppFilterRef struct {
	Ref[QueryListResourcesInAppParamsAppFilter]
}

// QueryListResourcesInAppParamsAppFilterAt reads r through its fields.
func QueryListResourcesInAppParamsAppFilterAt(r Ref[QueryListResourcesInAppParamsAppFilter]) QueryListResourcesInAppParamsAppFilterRef {
	return QueryListResourcesInAppParamsAppFilterRef{r}
}

func (r QueryListResourcesInAppParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryListResourcesInAppParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryListResourcesInAppParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

func (r QueryListResourcesInAppParamsAppFilterRef) Kind() Ref[string] {
	return Child[string](r.Ref, "kind")
}

func (r QueryListResourcesInAppParamsAppFilterRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

// QueryListResourcesInAppParamsApp is generated.
type QueryListResourcesInAppParamsApp struct {
	ValOf[QueryListResourcesInAppParamsApp] `json:"-"`
	Name                                    Val[string]                                 `json:"name,omitzero"`
	Namespace                               Val[string]                                 `json:"namespace,omitzero"`
	Filter                                  Val[QueryListResourcesInAppParamsAppFilter] `json:"filter,omitzero"`
	WithStatus                              Val[bool]                                   `json:"withStatus,omitzero"`
}

// QueryListResourcesInAppParamsAppRef reads a QueryListResourcesInAppParamsApp through its fields.
type QueryListResourcesInAppParamsAppRef struct {
	Ref[QueryListResourcesInAppParamsApp]
}

// QueryListResourcesInAppParamsAppAt reads r through its fields.
func QueryListResourcesInAppParamsAppAt(r Ref[QueryListResourcesInAppParamsApp]) QueryListResourcesInAppParamsAppRef {
	return QueryListResourcesInAppParamsAppRef{r}
}

func (r QueryListResourcesInAppParamsAppRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r QueryListResourcesInAppParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryListResourcesInAppParamsAppRef) Filter() QueryListResourcesInAppParamsAppFilterRef {
	return QueryListResourcesInAppParamsAppFilterAt(Child[QueryListResourcesInAppParamsAppFilter](r.Ref, "filter"))
}

func (r QueryListResourcesInAppParamsAppRef) WithStatus() Ref[bool] {
	return Child[bool](r.Ref, "withStatus")
}

// QueryListResourcesInAppParams is what QueryListResourcesInApp takes.
type QueryListResourcesInAppParams struct {
	ValOf[QueryListResourcesInAppParams] `json:"-"`
	App                                  Val[QueryListResourcesInAppParamsApp] `json:"app,omitzero"`
}

// QueryListResourcesInAppParamsRef reads a QueryListResourcesInAppParams through its fields.
type QueryListResourcesInAppParamsRef struct {
	Ref[QueryListResourcesInAppParams]
}

// QueryListResourcesInAppParamsAt reads r through its fields.
func QueryListResourcesInAppParamsAt(r Ref[QueryListResourcesInAppParams]) QueryListResourcesInAppParamsRef {
	return QueryListResourcesInAppParamsRef{r}
}

func (r QueryListResourcesInAppParamsRef) App() QueryListResourcesInAppParamsAppRef {
	return QueryListResourcesInAppParamsAppAt(Child[QueryListResourcesInAppParamsApp](r.Ref, "app"))
}

// QueryListResourcesInAppReturnsList is generated.
type QueryListResourcesInAppReturnsList struct {
	ValOf[QueryListResourcesInAppReturnsList] `json:"-"`
	Cluster                                   Val[string]         `json:"cluster,omitzero"`
	Component                                 Val[string]         `json:"component,omitzero"`
	Revision                                  Val[string]         `json:"revision,omitzero"`
	Object                                    Val[map[string]any] `json:"object,omitzero"`
}

// QueryListResourcesInAppReturnsListRef reads a QueryListResourcesInAppReturnsList through its fields.
type QueryListResourcesInAppReturnsListRef struct {
	Ref[QueryListResourcesInAppReturnsList]
}

// QueryListResourcesInAppReturnsListAt reads r through its fields.
func QueryListResourcesInAppReturnsListAt(r Ref[QueryListResourcesInAppReturnsList]) QueryListResourcesInAppReturnsListRef {
	return QueryListResourcesInAppReturnsListRef{r}
}

func (r QueryListResourcesInAppReturnsListRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryListResourcesInAppReturnsListRef) Component() Ref[string] {
	return Child[string](r.Ref, "component")
}

func (r QueryListResourcesInAppReturnsListRef) Revision() Ref[string] {
	return Child[string](r.Ref, "revision")
}

func (r QueryListResourcesInAppReturnsListRef) Object() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "object")
}

// QueryListResourcesInAppReturns is what QueryListResourcesInApp returns.
type QueryListResourcesInAppReturns struct {
	ValOf[QueryListResourcesInAppReturns] `json:"-"`
	List                                  Val[[]QueryListResourcesInAppReturnsList] `json:"list,omitzero"`
	Err                                   Val[string]                               `json:"err,omitzero"`
}

// QueryListResourcesInAppReturnsRef reads a QueryListResourcesInAppReturns through its fields.
type QueryListResourcesInAppReturnsRef struct {
	Ref[QueryListResourcesInAppReturns]
}

// QueryListResourcesInAppReturnsAt reads r through its fields.
func QueryListResourcesInAppReturnsAt(r Ref[QueryListResourcesInAppReturns]) QueryListResourcesInAppReturnsRef {
	return QueryListResourcesInAppReturnsRef{r}
}

func (r QueryListResourcesInAppReturnsRef) List() Ref[[]QueryListResourcesInAppReturnsList] {
	return Child[[]QueryListResourcesInAppReturnsList](r.Ref, "list")
}

func (r QueryListResourcesInAppReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// QueryListResourcesInApp is the action query.#ListResourcesInApp of vela/query.
var QueryListResourcesInApp = NewAction[QueryListResourcesInAppParams, QueryListResourcesInAppReturns, QueryListResourcesInAppReturnsRef]("vela/query", "query.#ListResourcesInApp", QueryListResourcesInAppReturnsAt)

// QueryListAppliedResourcesParamsAppFilter is generated.
type QueryListAppliedResourcesParamsAppFilter struct {
	ValOf[QueryListAppliedResourcesParamsAppFilter] `json:"-"`
	Cluster                                         Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                                Val[string]   `json:"clusterNamespace,omitzero"`
	Components                                      Val[[]string] `json:"components,omitzero"`
	Kind                                            Val[string]   `json:"kind,omitzero"`
	ApiVersion                                      Val[string]   `json:"apiVersion,omitzero"`
}

// QueryListAppliedResourcesParamsAppFilterRef reads a QueryListAppliedResourcesParamsAppFilter through its fields.
type QueryListAppliedResourcesParamsAppFilterRef struct {
	Ref[QueryListAppliedResourcesParamsAppFilter]
}

// QueryListAppliedResourcesParamsAppFilterAt reads r through its fields.
func QueryListAppliedResourcesParamsAppFilterAt(r Ref[QueryListAppliedResourcesParamsAppFilter]) QueryListAppliedResourcesParamsAppFilterRef {
	return QueryListAppliedResourcesParamsAppFilterRef{r}
}

func (r QueryListAppliedResourcesParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryListAppliedResourcesParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryListAppliedResourcesParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

func (r QueryListAppliedResourcesParamsAppFilterRef) Kind() Ref[string] {
	return Child[string](r.Ref, "kind")
}

func (r QueryListAppliedResourcesParamsAppFilterRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

// QueryListAppliedResourcesParamsApp is generated.
type QueryListAppliedResourcesParamsApp struct {
	ValOf[QueryListAppliedResourcesParamsApp] `json:"-"`
	Name                                      Val[string]                                   `json:"name,omitzero"`
	Namespace                                 Val[string]                                   `json:"namespace,omitzero"`
	Filter                                    Val[QueryListAppliedResourcesParamsAppFilter] `json:"filter,omitzero"`
}

// QueryListAppliedResourcesParamsAppRef reads a QueryListAppliedResourcesParamsApp through its fields.
type QueryListAppliedResourcesParamsAppRef struct {
	Ref[QueryListAppliedResourcesParamsApp]
}

// QueryListAppliedResourcesParamsAppAt reads r through its fields.
func QueryListAppliedResourcesParamsAppAt(r Ref[QueryListAppliedResourcesParamsApp]) QueryListAppliedResourcesParamsAppRef {
	return QueryListAppliedResourcesParamsAppRef{r}
}

func (r QueryListAppliedResourcesParamsAppRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r QueryListAppliedResourcesParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryListAppliedResourcesParamsAppRef) Filter() QueryListAppliedResourcesParamsAppFilterRef {
	return QueryListAppliedResourcesParamsAppFilterAt(Child[QueryListAppliedResourcesParamsAppFilter](r.Ref, "filter"))
}

// QueryListAppliedResourcesParams is what QueryListAppliedResources takes.
type QueryListAppliedResourcesParams struct {
	ValOf[QueryListAppliedResourcesParams] `json:"-"`
	App                                    Val[QueryListAppliedResourcesParamsApp] `json:"app,omitzero"`
}

// QueryListAppliedResourcesParamsRef reads a QueryListAppliedResourcesParams through its fields.
type QueryListAppliedResourcesParamsRef struct {
	Ref[QueryListAppliedResourcesParams]
}

// QueryListAppliedResourcesParamsAt reads r through its fields.
func QueryListAppliedResourcesParamsAt(r Ref[QueryListAppliedResourcesParams]) QueryListAppliedResourcesParamsRef {
	return QueryListAppliedResourcesParamsRef{r}
}

func (r QueryListAppliedResourcesParamsRef) App() QueryListAppliedResourcesParamsAppRef {
	return QueryListAppliedResourcesParamsAppAt(Child[QueryListAppliedResourcesParamsApp](r.Ref, "app"))
}

// QueryListAppliedResourcesReturnsList is generated.
type QueryListAppliedResourcesReturnsList struct {
	ValOf[QueryListAppliedResourcesReturnsList] `json:"-"`
	Name                                        Val[string]         `json:"name,omitzero"`
	Namespace                                   Val[string]         `json:"namespace,omitzero"`
	Cluster                                     Val[string]         `json:"cluster,omitzero"`
	Component                                   Val[string]         `json:"component,omitzero"`
	Trait                                       Val[string]         `json:"trait,omitzero"`
	Kind                                        Val[string]         `json:"kind,omitzero"`
	Uid                                         Val[string]         `json:"uid,omitzero"`
	ApiVersion                                  Val[string]         `json:"apiVersion,omitzero"`
	ResourceVersion                             Val[string]         `json:"resourceVersion,omitzero"`
	PublishVersion                              Val[string]         `json:"publishVersion,omitzero"`
	DeployVersion                               Val[string]         `json:"deployVersion,omitzero"`
	Revision                                    Val[string]         `json:"revision,omitzero"`
	Latest                                      Val[bool]           `json:"latest,omitzero"`
	ResourceTree                                Val[map[string]any] `json:"resourceTree,omitzero"`
}

// QueryListAppliedResourcesReturnsListRef reads a QueryListAppliedResourcesReturnsList through its fields.
type QueryListAppliedResourcesReturnsListRef struct {
	Ref[QueryListAppliedResourcesReturnsList]
}

// QueryListAppliedResourcesReturnsListAt reads r through its fields.
func QueryListAppliedResourcesReturnsListAt(r Ref[QueryListAppliedResourcesReturnsList]) QueryListAppliedResourcesReturnsListRef {
	return QueryListAppliedResourcesReturnsListRef{r}
}

func (r QueryListAppliedResourcesReturnsListRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r QueryListAppliedResourcesReturnsListRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryListAppliedResourcesReturnsListRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryListAppliedResourcesReturnsListRef) Component() Ref[string] {
	return Child[string](r.Ref, "component")
}

func (r QueryListAppliedResourcesReturnsListRef) Trait() Ref[string] {
	return Child[string](r.Ref, "trait")
}

func (r QueryListAppliedResourcesReturnsListRef) Kind() Ref[string] {
	return Child[string](r.Ref, "kind")
}

func (r QueryListAppliedResourcesReturnsListRef) Uid() Ref[string] {
	return Child[string](r.Ref, "uid")
}

func (r QueryListAppliedResourcesReturnsListRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

func (r QueryListAppliedResourcesReturnsListRef) ResourceVersion() Ref[string] {
	return Child[string](r.Ref, "resourceVersion")
}

func (r QueryListAppliedResourcesReturnsListRef) PublishVersion() Ref[string] {
	return Child[string](r.Ref, "publishVersion")
}

func (r QueryListAppliedResourcesReturnsListRef) DeployVersion() Ref[string] {
	return Child[string](r.Ref, "deployVersion")
}

func (r QueryListAppliedResourcesReturnsListRef) Revision() Ref[string] {
	return Child[string](r.Ref, "revision")
}

func (r QueryListAppliedResourcesReturnsListRef) Latest() Ref[bool] {
	return Child[bool](r.Ref, "latest")
}

func (r QueryListAppliedResourcesReturnsListRef) ResourceTree() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "resourceTree")
}

// QueryListAppliedResourcesReturns is what QueryListAppliedResources returns.
type QueryListAppliedResourcesReturns struct {
	ValOf[QueryListAppliedResourcesReturns] `json:"-"`
	List                                    Val[[]QueryListAppliedResourcesReturnsList] `json:"list,omitzero"`
	Err                                     Val[string]                                 `json:"err,omitzero"`
}

// QueryListAppliedResourcesReturnsRef reads a QueryListAppliedResourcesReturns through its fields.
type QueryListAppliedResourcesReturnsRef struct {
	Ref[QueryListAppliedResourcesReturns]
}

// QueryListAppliedResourcesReturnsAt reads r through its fields.
func QueryListAppliedResourcesReturnsAt(r Ref[QueryListAppliedResourcesReturns]) QueryListAppliedResourcesReturnsRef {
	return QueryListAppliedResourcesReturnsRef{r}
}

func (r QueryListAppliedResourcesReturnsRef) List() Ref[[]QueryListAppliedResourcesReturnsList] {
	return Child[[]QueryListAppliedResourcesReturnsList](r.Ref, "list")
}

func (r QueryListAppliedResourcesReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// QueryListAppliedResources is the action query.#ListAppliedResources of vela/query.
var QueryListAppliedResources = NewAction[QueryListAppliedResourcesParams, QueryListAppliedResourcesReturns, QueryListAppliedResourcesReturnsRef]("vela/query", "query.#ListAppliedResources", QueryListAppliedResourcesReturnsAt)

// QueryCollectPodsParamsAppFilter is generated.
type QueryCollectPodsParamsAppFilter struct {
	ValOf[QueryCollectPodsParamsAppFilter] `json:"-"`
	Cluster                                Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                       Val[string]   `json:"clusterNamespace,omitzero"`
	Components                             Val[[]string] `json:"components,omitzero"`
	Kind                                   Val[string]   `json:"kind,omitzero"`
	ApiVersion                             Val[string]   `json:"apiVersion,omitzero"`
}

// QueryCollectPodsParamsAppFilterRef reads a QueryCollectPodsParamsAppFilter through its fields.
type QueryCollectPodsParamsAppFilterRef struct {
	Ref[QueryCollectPodsParamsAppFilter]
}

// QueryCollectPodsParamsAppFilterAt reads r through its fields.
func QueryCollectPodsParamsAppFilterAt(r Ref[QueryCollectPodsParamsAppFilter]) QueryCollectPodsParamsAppFilterRef {
	return QueryCollectPodsParamsAppFilterRef{r}
}

func (r QueryCollectPodsParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryCollectPodsParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryCollectPodsParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

func (r QueryCollectPodsParamsAppFilterRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r QueryCollectPodsParamsAppFilterRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

// QueryCollectPodsParamsApp is generated.
type QueryCollectPodsParamsApp struct {
	ValOf[QueryCollectPodsParamsApp] `json:"-"`
	Name                             Val[string]                          `json:"name,omitzero"`
	Namespace                        Val[string]                          `json:"namespace,omitzero"`
	Filter                           Val[QueryCollectPodsParamsAppFilter] `json:"filter,omitzero"`
	WithTree                         Val[bool]                            `json:"withTree,omitzero"`
}

// QueryCollectPodsParamsAppRef reads a QueryCollectPodsParamsApp through its fields.
type QueryCollectPodsParamsAppRef struct{ Ref[QueryCollectPodsParamsApp] }

// QueryCollectPodsParamsAppAt reads r through its fields.
func QueryCollectPodsParamsAppAt(r Ref[QueryCollectPodsParamsApp]) QueryCollectPodsParamsAppRef {
	return QueryCollectPodsParamsAppRef{r}
}

func (r QueryCollectPodsParamsAppRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r QueryCollectPodsParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryCollectPodsParamsAppRef) Filter() QueryCollectPodsParamsAppFilterRef {
	return QueryCollectPodsParamsAppFilterAt(Child[QueryCollectPodsParamsAppFilter](r.Ref, "filter"))
}

func (r QueryCollectPodsParamsAppRef) WithTree() Ref[bool] { return Child[bool](r.Ref, "withTree") }

// QueryCollectPodsParams is what QueryCollectPods takes.
type QueryCollectPodsParams struct {
	ValOf[QueryCollectPodsParams] `json:"-"`
	App                           Val[QueryCollectPodsParamsApp] `json:"app,omitzero"`
}

// QueryCollectPodsParamsRef reads a QueryCollectPodsParams through its fields.
type QueryCollectPodsParamsRef struct{ Ref[QueryCollectPodsParams] }

// QueryCollectPodsParamsAt reads r through its fields.
func QueryCollectPodsParamsAt(r Ref[QueryCollectPodsParams]) QueryCollectPodsParamsRef {
	return QueryCollectPodsParamsRef{r}
}

func (r QueryCollectPodsParamsRef) App() QueryCollectPodsParamsAppRef {
	return QueryCollectPodsParamsAppAt(Child[QueryCollectPodsParamsApp](r.Ref, "app"))
}

// QueryCollectPodsReturns is what QueryCollectPods returns.
type QueryCollectPodsReturns struct {
	ValOf[QueryCollectPodsReturns] `json:"-"`
	List                           Val[[]map[string]any] `json:"list,omitzero"`
	Err                            Val[string]           `json:"err,omitzero"`
}

// QueryCollectPodsReturnsRef reads a QueryCollectPodsReturns through its fields.
type QueryCollectPodsReturnsRef struct{ Ref[QueryCollectPodsReturns] }

// QueryCollectPodsReturnsAt reads r through its fields.
func QueryCollectPodsReturnsAt(r Ref[QueryCollectPodsReturns]) QueryCollectPodsReturnsRef {
	return QueryCollectPodsReturnsRef{r}
}

func (r QueryCollectPodsReturnsRef) List() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "list")
}

func (r QueryCollectPodsReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// QueryCollectPods is the action query.#CollectPods of vela/query.
var QueryCollectPods = NewAction[QueryCollectPodsParams, QueryCollectPodsReturns, QueryCollectPodsReturnsRef]("vela/query", "query.#CollectPods", QueryCollectPodsReturnsAt)

// QueryCollectServicesParamsAppFilter is generated.
type QueryCollectServicesParamsAppFilter struct {
	ValOf[QueryCollectServicesParamsAppFilter] `json:"-"`
	Cluster                                    Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                           Val[string]   `json:"clusterNamespace,omitzero"`
	Components                                 Val[[]string] `json:"components,omitzero"`
	Kind                                       Val[string]   `json:"kind,omitzero"`
	ApiVersion                                 Val[string]   `json:"apiVersion,omitzero"`
}

// QueryCollectServicesParamsAppFilterRef reads a QueryCollectServicesParamsAppFilter through its fields.
type QueryCollectServicesParamsAppFilterRef struct {
	Ref[QueryCollectServicesParamsAppFilter]
}

// QueryCollectServicesParamsAppFilterAt reads r through its fields.
func QueryCollectServicesParamsAppFilterAt(r Ref[QueryCollectServicesParamsAppFilter]) QueryCollectServicesParamsAppFilterRef {
	return QueryCollectServicesParamsAppFilterRef{r}
}

func (r QueryCollectServicesParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryCollectServicesParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryCollectServicesParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

func (r QueryCollectServicesParamsAppFilterRef) Kind() Ref[string] {
	return Child[string](r.Ref, "kind")
}

func (r QueryCollectServicesParamsAppFilterRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

// QueryCollectServicesParamsApp is generated.
type QueryCollectServicesParamsApp struct {
	ValOf[QueryCollectServicesParamsApp] `json:"-"`
	Name                                 Val[string]                              `json:"name,omitzero"`
	Namespace                            Val[string]                              `json:"namespace,omitzero"`
	Filter                               Val[QueryCollectServicesParamsAppFilter] `json:"filter,omitzero"`
	WithTree                             Val[bool]                                `json:"withTree,omitzero"`
}

// QueryCollectServicesParamsAppRef reads a QueryCollectServicesParamsApp through its fields.
type QueryCollectServicesParamsAppRef struct {
	Ref[QueryCollectServicesParamsApp]
}

// QueryCollectServicesParamsAppAt reads r through its fields.
func QueryCollectServicesParamsAppAt(r Ref[QueryCollectServicesParamsApp]) QueryCollectServicesParamsAppRef {
	return QueryCollectServicesParamsAppRef{r}
}

func (r QueryCollectServicesParamsAppRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r QueryCollectServicesParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryCollectServicesParamsAppRef) Filter() QueryCollectServicesParamsAppFilterRef {
	return QueryCollectServicesParamsAppFilterAt(Child[QueryCollectServicesParamsAppFilter](r.Ref, "filter"))
}

func (r QueryCollectServicesParamsAppRef) WithTree() Ref[bool] { return Child[bool](r.Ref, "withTree") }

// QueryCollectServicesParams is what QueryCollectServices takes.
type QueryCollectServicesParams struct {
	ValOf[QueryCollectServicesParams] `json:"-"`
	App                               Val[QueryCollectServicesParamsApp] `json:"app,omitzero"`
}

// QueryCollectServicesParamsRef reads a QueryCollectServicesParams through its fields.
type QueryCollectServicesParamsRef struct {
	Ref[QueryCollectServicesParams]
}

// QueryCollectServicesParamsAt reads r through its fields.
func QueryCollectServicesParamsAt(r Ref[QueryCollectServicesParams]) QueryCollectServicesParamsRef {
	return QueryCollectServicesParamsRef{r}
}

func (r QueryCollectServicesParamsRef) App() QueryCollectServicesParamsAppRef {
	return QueryCollectServicesParamsAppAt(Child[QueryCollectServicesParamsApp](r.Ref, "app"))
}

// QueryCollectServicesReturns is what QueryCollectServices returns.
type QueryCollectServicesReturns struct {
	ValOf[QueryCollectServicesReturns] `json:"-"`
	List                               Val[[]map[string]any] `json:"list,omitzero"`
	Err                                Val[string]           `json:"err,omitzero"`
}

// QueryCollectServicesReturnsRef reads a QueryCollectServicesReturns through its fields.
type QueryCollectServicesReturnsRef struct {
	Ref[QueryCollectServicesReturns]
}

// QueryCollectServicesReturnsAt reads r through its fields.
func QueryCollectServicesReturnsAt(r Ref[QueryCollectServicesReturns]) QueryCollectServicesReturnsRef {
	return QueryCollectServicesReturnsRef{r}
}

func (r QueryCollectServicesReturnsRef) List() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "list")
}

func (r QueryCollectServicesReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// QueryCollectServices is the action query.#CollectServices of vela/query.
var QueryCollectServices = NewAction[QueryCollectServicesParams, QueryCollectServicesReturns, QueryCollectServicesReturnsRef]("vela/query", "query.#CollectServices", QueryCollectServicesReturnsAt)

// QuerySearchEventsParams is what QuerySearchEvents takes.
type QuerySearchEventsParams struct {
	ValOf[QuerySearchEventsParams] `json:"-"`
	Value                          Val[map[string]any] `json:"value,omitzero"`
	Cluster                        Val[string]         `json:"cluster,omitzero"`
}

// QuerySearchEventsParamsRef reads a QuerySearchEventsParams through its fields.
type QuerySearchEventsParamsRef struct{ Ref[QuerySearchEventsParams] }

// QuerySearchEventsParamsAt reads r through its fields.
func QuerySearchEventsParamsAt(r Ref[QuerySearchEventsParams]) QuerySearchEventsParamsRef {
	return QuerySearchEventsParamsRef{r}
}

func (r QuerySearchEventsParamsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r QuerySearchEventsParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

// QuerySearchEventsReturns is what QuerySearchEvents returns.
type QuerySearchEventsReturns struct {
	ValOf[QuerySearchEventsReturns] `json:"-"`
	List                            Val[[]map[string]any] `json:"list,omitzero"`
	Err                             Val[string]           `json:"err,omitzero"`
}

// QuerySearchEventsReturnsRef reads a QuerySearchEventsReturns through its fields.
type QuerySearchEventsReturnsRef struct{ Ref[QuerySearchEventsReturns] }

// QuerySearchEventsReturnsAt reads r through its fields.
func QuerySearchEventsReturnsAt(r Ref[QuerySearchEventsReturns]) QuerySearchEventsReturnsRef {
	return QuerySearchEventsReturnsRef{r}
}

func (r QuerySearchEventsReturnsRef) List() Ref[[]map[string]any] {
	return Child[[]map[string]any](r.Ref, "list")
}

func (r QuerySearchEventsReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// QuerySearchEvents is the action query.#SearchEvents of vela/query.
var QuerySearchEvents = NewAction[QuerySearchEventsParams, QuerySearchEventsReturns, QuerySearchEventsReturnsRef]("vela/query", "query.#SearchEvents", QuerySearchEventsReturnsAt)

// QueryCollectLogsInPodParamsOptions is generated.
type QueryCollectLogsInPodParamsOptions struct {
	ValOf[QueryCollectLogsInPodParamsOptions] `json:"-"`
	Container                                 Val[string] `json:"container,omitzero"`
	Previous                                  Val[bool]   `json:"previous,omitzero"`
	SinceSeconds                              Val[any]    `json:"sinceSeconds,omitzero"`
	SinceTime                                 Val[any]    `json:"sinceTime,omitzero"`
	Timestamps                                Val[bool]   `json:"timestamps,omitzero"`
	TailLines                                 Val[any]    `json:"tailLines,omitzero"`
	LimitBytes                                Val[any]    `json:"limitBytes,omitzero"`
}

// QueryCollectLogsInPodParamsOptionsRef reads a QueryCollectLogsInPodParamsOptions through its fields.
type QueryCollectLogsInPodParamsOptionsRef struct {
	Ref[QueryCollectLogsInPodParamsOptions]
}

// QueryCollectLogsInPodParamsOptionsAt reads r through its fields.
func QueryCollectLogsInPodParamsOptionsAt(r Ref[QueryCollectLogsInPodParamsOptions]) QueryCollectLogsInPodParamsOptionsRef {
	return QueryCollectLogsInPodParamsOptionsRef{r}
}

func (r QueryCollectLogsInPodParamsOptionsRef) Container() Ref[string] {
	return Child[string](r.Ref, "container")
}

func (r QueryCollectLogsInPodParamsOptionsRef) Previous() Ref[bool] {
	return Child[bool](r.Ref, "previous")
}

func (r QueryCollectLogsInPodParamsOptionsRef) SinceSeconds() Ref[any] {
	return Child[any](r.Ref, "sinceSeconds")
}

func (r QueryCollectLogsInPodParamsOptionsRef) SinceTime() Ref[any] {
	return Child[any](r.Ref, "sinceTime")
}

func (r QueryCollectLogsInPodParamsOptionsRef) Timestamps() Ref[bool] {
	return Child[bool](r.Ref, "timestamps")
}

func (r QueryCollectLogsInPodParamsOptionsRef) TailLines() Ref[any] {
	return Child[any](r.Ref, "tailLines")
}

func (r QueryCollectLogsInPodParamsOptionsRef) LimitBytes() Ref[any] {
	return Child[any](r.Ref, "limitBytes")
}

// QueryCollectLogsInPodParams is what QueryCollectLogsInPod takes.
type QueryCollectLogsInPodParams struct {
	ValOf[QueryCollectLogsInPodParams] `json:"-"`
	Cluster                            Val[string]                             `json:"cluster,omitzero"`
	Namespace                          Val[string]                             `json:"namespace,omitzero"`
	Pod                                Val[string]                             `json:"pod,omitzero"`
	Options                            Val[QueryCollectLogsInPodParamsOptions] `json:"options,omitzero"`
}

// QueryCollectLogsInPodParamsRef reads a QueryCollectLogsInPodParams through its fields.
type QueryCollectLogsInPodParamsRef struct {
	Ref[QueryCollectLogsInPodParams]
}

// QueryCollectLogsInPodParamsAt reads r through its fields.
func QueryCollectLogsInPodParamsAt(r Ref[QueryCollectLogsInPodParams]) QueryCollectLogsInPodParamsRef {
	return QueryCollectLogsInPodParamsRef{r}
}

func (r QueryCollectLogsInPodParamsRef) Cluster() Ref[string] { return Child[string](r.Ref, "cluster") }

func (r QueryCollectLogsInPodParamsRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryCollectLogsInPodParamsRef) Pod() Ref[string] { return Child[string](r.Ref, "pod") }

func (r QueryCollectLogsInPodParamsRef) Options() QueryCollectLogsInPodParamsOptionsRef {
	return QueryCollectLogsInPodParamsOptionsAt(Child[QueryCollectLogsInPodParamsOptions](r.Ref, "options"))
}

// QueryCollectLogsInPodReturnsOutputsInfo is generated.
type QueryCollectLogsInPodReturnsOutputsInfo struct {
	ValOf[QueryCollectLogsInPodReturnsOutputsInfo] `json:"-"`
	FromDate                                       Val[string] `json:"fromDate,omitzero"`
	ToDate                                         Val[string] `json:"toDate,omitzero"`
}

// QueryCollectLogsInPodReturnsOutputsInfoRef reads a QueryCollectLogsInPodReturnsOutputsInfo through its fields.
type QueryCollectLogsInPodReturnsOutputsInfoRef struct {
	Ref[QueryCollectLogsInPodReturnsOutputsInfo]
}

// QueryCollectLogsInPodReturnsOutputsInfoAt reads r through its fields.
func QueryCollectLogsInPodReturnsOutputsInfoAt(r Ref[QueryCollectLogsInPodReturnsOutputsInfo]) QueryCollectLogsInPodReturnsOutputsInfoRef {
	return QueryCollectLogsInPodReturnsOutputsInfoRef{r}
}

func (r QueryCollectLogsInPodReturnsOutputsInfoRef) FromDate() Ref[string] {
	return Child[string](r.Ref, "fromDate")
}

func (r QueryCollectLogsInPodReturnsOutputsInfoRef) ToDate() Ref[string] {
	return Child[string](r.Ref, "toDate")
}

// QueryCollectLogsInPodReturnsOutputs is generated.
type QueryCollectLogsInPodReturnsOutputs struct {
	ValOf[QueryCollectLogsInPodReturnsOutputs] `json:"-"`
	Logs                                       Val[string]                                  `json:"logs,omitzero"`
	Err                                        Val[string]                                  `json:"err,omitzero"`
	Info                                       Val[QueryCollectLogsInPodReturnsOutputsInfo] `json:"info,omitzero"`
}

// QueryCollectLogsInPodReturnsOutputsRef reads a QueryCollectLogsInPodReturnsOutputs through its fields.
type QueryCollectLogsInPodReturnsOutputsRef struct {
	Ref[QueryCollectLogsInPodReturnsOutputs]
}

// QueryCollectLogsInPodReturnsOutputsAt reads r through its fields.
func QueryCollectLogsInPodReturnsOutputsAt(r Ref[QueryCollectLogsInPodReturnsOutputs]) QueryCollectLogsInPodReturnsOutputsRef {
	return QueryCollectLogsInPodReturnsOutputsRef{r}
}

func (r QueryCollectLogsInPodReturnsOutputsRef) Logs() Ref[string] {
	return Child[string](r.Ref, "logs")
}

func (r QueryCollectLogsInPodReturnsOutputsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

func (r QueryCollectLogsInPodReturnsOutputsRef) Info() QueryCollectLogsInPodReturnsOutputsInfoRef {
	return QueryCollectLogsInPodReturnsOutputsInfoAt(Child[QueryCollectLogsInPodReturnsOutputsInfo](r.Ref, "info"))
}

// QueryCollectLogsInPodReturns is what QueryCollectLogsInPod returns.
type QueryCollectLogsInPodReturns struct {
	ValOf[QueryCollectLogsInPodReturns] `json:"-"`
	Outputs                             Val[QueryCollectLogsInPodReturnsOutputs] `json:"outputs,omitzero"`
}

// QueryCollectLogsInPodReturnsRef reads a QueryCollectLogsInPodReturns through its fields.
type QueryCollectLogsInPodReturnsRef struct {
	Ref[QueryCollectLogsInPodReturns]
}

// QueryCollectLogsInPodReturnsAt reads r through its fields.
func QueryCollectLogsInPodReturnsAt(r Ref[QueryCollectLogsInPodReturns]) QueryCollectLogsInPodReturnsRef {
	return QueryCollectLogsInPodReturnsRef{r}
}

func (r QueryCollectLogsInPodReturnsRef) Outputs() QueryCollectLogsInPodReturnsOutputsRef {
	return QueryCollectLogsInPodReturnsOutputsAt(Child[QueryCollectLogsInPodReturnsOutputs](r.Ref, "outputs"))
}

// QueryCollectLogsInPod is the action query.#CollectLogsInPod of vela/query.
var QueryCollectLogsInPod = NewAction[QueryCollectLogsInPodParams, QueryCollectLogsInPodReturns, QueryCollectLogsInPodReturnsRef]("vela/query", "query.#CollectLogsInPod", QueryCollectLogsInPodReturnsAt)

// QueryCollectServiceEndpointsParamsAppFilter is generated.
type QueryCollectServiceEndpointsParamsAppFilter struct {
	ValOf[QueryCollectServiceEndpointsParamsAppFilter] `json:"-"`
	Cluster                                            Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                                   Val[string]   `json:"clusterNamespace,omitzero"`
	Components                                         Val[[]string] `json:"components,omitzero"`
}

// QueryCollectServiceEndpointsParamsAppFilterRef reads a QueryCollectServiceEndpointsParamsAppFilter through its fields.
type QueryCollectServiceEndpointsParamsAppFilterRef struct {
	Ref[QueryCollectServiceEndpointsParamsAppFilter]
}

// QueryCollectServiceEndpointsParamsAppFilterAt reads r through its fields.
func QueryCollectServiceEndpointsParamsAppFilterAt(r Ref[QueryCollectServiceEndpointsParamsAppFilter]) QueryCollectServiceEndpointsParamsAppFilterRef {
	return QueryCollectServiceEndpointsParamsAppFilterRef{r}
}

func (r QueryCollectServiceEndpointsParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryCollectServiceEndpointsParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryCollectServiceEndpointsParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

// QueryCollectServiceEndpointsParamsApp is generated.
type QueryCollectServiceEndpointsParamsApp struct {
	ValOf[QueryCollectServiceEndpointsParamsApp] `json:"-"`
	Name                                         Val[string]                                      `json:"name,omitzero"`
	Namespace                                    Val[string]                                      `json:"namespace,omitzero"`
	Filter                                       Val[QueryCollectServiceEndpointsParamsAppFilter] `json:"filter,omitzero"`
	WithTree                                     Val[bool]                                        `json:"withTree,omitzero"`
}

// QueryCollectServiceEndpointsParamsAppRef reads a QueryCollectServiceEndpointsParamsApp through its fields.
type QueryCollectServiceEndpointsParamsAppRef struct {
	Ref[QueryCollectServiceEndpointsParamsApp]
}

// QueryCollectServiceEndpointsParamsAppAt reads r through its fields.
func QueryCollectServiceEndpointsParamsAppAt(r Ref[QueryCollectServiceEndpointsParamsApp]) QueryCollectServiceEndpointsParamsAppRef {
	return QueryCollectServiceEndpointsParamsAppRef{r}
}

func (r QueryCollectServiceEndpointsParamsAppRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r QueryCollectServiceEndpointsParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryCollectServiceEndpointsParamsAppRef) Filter() QueryCollectServiceEndpointsParamsAppFilterRef {
	return QueryCollectServiceEndpointsParamsAppFilterAt(Child[QueryCollectServiceEndpointsParamsAppFilter](r.Ref, "filter"))
}

func (r QueryCollectServiceEndpointsParamsAppRef) WithTree() Ref[bool] {
	return Child[bool](r.Ref, "withTree")
}

// QueryCollectServiceEndpointsParams is what QueryCollectServiceEndpoints takes.
type QueryCollectServiceEndpointsParams struct {
	ValOf[QueryCollectServiceEndpointsParams] `json:"-"`
	App                                       Val[QueryCollectServiceEndpointsParamsApp] `json:"app,omitzero"`
}

// QueryCollectServiceEndpointsParamsRef reads a QueryCollectServiceEndpointsParams through its fields.
type QueryCollectServiceEndpointsParamsRef struct {
	Ref[QueryCollectServiceEndpointsParams]
}

// QueryCollectServiceEndpointsParamsAt reads r through its fields.
func QueryCollectServiceEndpointsParamsAt(r Ref[QueryCollectServiceEndpointsParams]) QueryCollectServiceEndpointsParamsRef {
	return QueryCollectServiceEndpointsParamsRef{r}
}

func (r QueryCollectServiceEndpointsParamsRef) App() QueryCollectServiceEndpointsParamsAppRef {
	return QueryCollectServiceEndpointsParamsAppAt(Child[QueryCollectServiceEndpointsParamsApp](r.Ref, "app"))
}

// QueryCollectServiceEndpointsReturnsListEndpoint is generated.
type QueryCollectServiceEndpointsReturnsListEndpoint struct {
	ValOf[QueryCollectServiceEndpointsReturnsListEndpoint] `json:"-"`
	Protocol                                               Val[string] `json:"protocol,omitzero"`
	AppProtocol                                            Val[string] `json:"appProtocol,omitzero"`
	Host                                                   Val[string] `json:"host,omitzero"`
	Port                                                   Val[int]    `json:"port,omitzero"`
	PortName                                               Val[string] `json:"portName,omitzero"`
	Path                                                   Val[string] `json:"path,omitzero"`
	Inner                                                  Val[bool]   `json:"inner,omitzero"`
}

// QueryCollectServiceEndpointsReturnsListEndpointRef reads a QueryCollectServiceEndpointsReturnsListEndpoint through its fields.
type QueryCollectServiceEndpointsReturnsListEndpointRef struct {
	Ref[QueryCollectServiceEndpointsReturnsListEndpoint]
}

// QueryCollectServiceEndpointsReturnsListEndpointAt reads r through its fields.
func QueryCollectServiceEndpointsReturnsListEndpointAt(r Ref[QueryCollectServiceEndpointsReturnsListEndpoint]) QueryCollectServiceEndpointsReturnsListEndpointRef {
	return QueryCollectServiceEndpointsReturnsListEndpointRef{r}
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Protocol() Ref[string] {
	return Child[string](r.Ref, "protocol")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) AppProtocol() Ref[string] {
	return Child[string](r.Ref, "appProtocol")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Host() Ref[string] {
	return Child[string](r.Ref, "host")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Port() Ref[int] {
	return Child[int](r.Ref, "port")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) PortName() Ref[string] {
	return Child[string](r.Ref, "portName")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Path() Ref[string] {
	return Child[string](r.Ref, "path")
}

func (r QueryCollectServiceEndpointsReturnsListEndpointRef) Inner() Ref[bool] {
	return Child[bool](r.Ref, "inner")
}

// QueryCollectServiceEndpointsReturnsList is generated.
type QueryCollectServiceEndpointsReturnsList struct {
	ValOf[QueryCollectServiceEndpointsReturnsList] `json:"-"`
	Endpoint                                       Val[QueryCollectServiceEndpointsReturnsListEndpoint] `json:"endpoint,omitzero"`
	Ref                                            Val[map[string]any]                                  `json:"ref,omitzero"`
	Cluster                                        Val[string]                                          `json:"cluster,omitzero"`
	Component                                      Val[string]                                          `json:"component,omitzero"`
}

// QueryCollectServiceEndpointsReturnsListRef reads a QueryCollectServiceEndpointsReturnsList through its fields.
type QueryCollectServiceEndpointsReturnsListRef struct {
	Ref[QueryCollectServiceEndpointsReturnsList]
}

// QueryCollectServiceEndpointsReturnsListAt reads r through its fields.
func QueryCollectServiceEndpointsReturnsListAt(r Ref[QueryCollectServiceEndpointsReturnsList]) QueryCollectServiceEndpointsReturnsListRef {
	return QueryCollectServiceEndpointsReturnsListRef{r}
}

func (r QueryCollectServiceEndpointsReturnsListRef) Endpoint() QueryCollectServiceEndpointsReturnsListEndpointRef {
	return QueryCollectServiceEndpointsReturnsListEndpointAt(Child[QueryCollectServiceEndpointsReturnsListEndpoint](r.Ref, "endpoint"))
}

func (r QueryCollectServiceEndpointsReturnsListRef) Ref_() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "ref")
}

func (r QueryCollectServiceEndpointsReturnsListRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryCollectServiceEndpointsReturnsListRef) Component() Ref[string] {
	return Child[string](r.Ref, "component")
}

// QueryCollectServiceEndpointsReturns is what QueryCollectServiceEndpoints returns.
type QueryCollectServiceEndpointsReturns struct {
	ValOf[QueryCollectServiceEndpointsReturns] `json:"-"`
	List                                       Val[[]QueryCollectServiceEndpointsReturnsList] `json:"list,omitzero"`
}

// QueryCollectServiceEndpointsReturnsRef reads a QueryCollectServiceEndpointsReturns through its fields.
type QueryCollectServiceEndpointsReturnsRef struct {
	Ref[QueryCollectServiceEndpointsReturns]
}

// QueryCollectServiceEndpointsReturnsAt reads r through its fields.
func QueryCollectServiceEndpointsReturnsAt(r Ref[QueryCollectServiceEndpointsReturns]) QueryCollectServiceEndpointsReturnsRef {
	return QueryCollectServiceEndpointsReturnsRef{r}
}

func (r QueryCollectServiceEndpointsReturnsRef) List() Ref[[]QueryCollectServiceEndpointsReturnsList] {
	return Child[[]QueryCollectServiceEndpointsReturnsList](r.Ref, "list")
}

// QueryCollectServiceEndpoints is the action query.#CollectServiceEndpoints of vela/query.
var QueryCollectServiceEndpoints = NewAction[QueryCollectServiceEndpointsParams, QueryCollectServiceEndpointsReturns, QueryCollectServiceEndpointsReturnsRef]("vela/query", "query.#CollectServiceEndpoints", QueryCollectServiceEndpointsReturnsAt)

// QueryGetApplicationTreeParamsAppFilter is generated.
type QueryGetApplicationTreeParamsAppFilter struct {
	ValOf[QueryGetApplicationTreeParamsAppFilter] `json:"-"`
	Cluster                                       Val[string]   `json:"cluster,omitzero"`
	ClusterNamespace                              Val[string]   `json:"clusterNamespace,omitzero"`
	Components                                    Val[[]string] `json:"components,omitzero"`
	QueryNewest                                   Val[bool]     `json:"queryNewest,omitzero"`
}

// QueryGetApplicationTreeParamsAppFilterRef reads a QueryGetApplicationTreeParamsAppFilter through its fields.
type QueryGetApplicationTreeParamsAppFilterRef struct {
	Ref[QueryGetApplicationTreeParamsAppFilter]
}

// QueryGetApplicationTreeParamsAppFilterAt reads r through its fields.
func QueryGetApplicationTreeParamsAppFilterAt(r Ref[QueryGetApplicationTreeParamsAppFilter]) QueryGetApplicationTreeParamsAppFilterRef {
	return QueryGetApplicationTreeParamsAppFilterRef{r}
}

func (r QueryGetApplicationTreeParamsAppFilterRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryGetApplicationTreeParamsAppFilterRef) ClusterNamespace() Ref[string] {
	return Child[string](r.Ref, "clusterNamespace")
}

func (r QueryGetApplicationTreeParamsAppFilterRef) Components() Ref[[]string] {
	return Child[[]string](r.Ref, "components")
}

func (r QueryGetApplicationTreeParamsAppFilterRef) QueryNewest() Ref[bool] {
	return Child[bool](r.Ref, "queryNewest")
}

// QueryGetApplicationTreeParamsApp is generated.
type QueryGetApplicationTreeParamsApp struct {
	ValOf[QueryGetApplicationTreeParamsApp] `json:"-"`
	Name                                    Val[string]                                 `json:"name,omitzero"`
	Namespace                               Val[string]                                 `json:"namespace,omitzero"`
	Filter                                  Val[QueryGetApplicationTreeParamsAppFilter] `json:"filter,omitzero"`
	WithTree                                Val[bool]                                   `json:"withTree,omitzero"`
}

// QueryGetApplicationTreeParamsAppRef reads a QueryGetApplicationTreeParamsApp through its fields.
type QueryGetApplicationTreeParamsAppRef struct {
	Ref[QueryGetApplicationTreeParamsApp]
}

// QueryGetApplicationTreeParamsAppAt reads r through its fields.
func QueryGetApplicationTreeParamsAppAt(r Ref[QueryGetApplicationTreeParamsApp]) QueryGetApplicationTreeParamsAppRef {
	return QueryGetApplicationTreeParamsAppRef{r}
}

func (r QueryGetApplicationTreeParamsAppRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r QueryGetApplicationTreeParamsAppRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryGetApplicationTreeParamsAppRef) Filter() QueryGetApplicationTreeParamsAppFilterRef {
	return QueryGetApplicationTreeParamsAppFilterAt(Child[QueryGetApplicationTreeParamsAppFilter](r.Ref, "filter"))
}

func (r QueryGetApplicationTreeParamsAppRef) WithTree() Ref[bool] {
	return Child[bool](r.Ref, "withTree")
}

// QueryGetApplicationTreeParams is what QueryGetApplicationTree takes.
type QueryGetApplicationTreeParams struct {
	ValOf[QueryGetApplicationTreeParams] `json:"-"`
	App                                  Val[QueryGetApplicationTreeParamsApp] `json:"app,omitzero"`
}

// QueryGetApplicationTreeParamsRef reads a QueryGetApplicationTreeParams through its fields.
type QueryGetApplicationTreeParamsRef struct {
	Ref[QueryGetApplicationTreeParams]
}

// QueryGetApplicationTreeParamsAt reads r through its fields.
func QueryGetApplicationTreeParamsAt(r Ref[QueryGetApplicationTreeParams]) QueryGetApplicationTreeParamsRef {
	return QueryGetApplicationTreeParamsRef{r}
}

func (r QueryGetApplicationTreeParamsRef) App() QueryGetApplicationTreeParamsAppRef {
	return QueryGetApplicationTreeParamsAppAt(Child[QueryGetApplicationTreeParamsApp](r.Ref, "app"))
}

// QueryGetApplicationTreeReturnsList is generated.
type QueryGetApplicationTreeReturnsList struct {
	ValOf[QueryGetApplicationTreeReturnsList] `json:"-"`
	Name                                      Val[string] `json:"name,omitzero"`
	Namespace                                 Val[string] `json:"namespace,omitzero"`
	Cluster                                   Val[string] `json:"cluster,omitzero"`
	Component                                 Val[string] `json:"component,omitzero"`
	Trait                                     Val[string] `json:"trait,omitzero"`
	Kind                                      Val[string] `json:"kind,omitzero"`
	Uid                                       Val[string] `json:"uid,omitzero"`
	ApiVersion                                Val[string] `json:"apiVersion,omitzero"`
	ResourceVersion                           Val[string] `json:"resourceVersion,omitzero"`
	PublishVersion                            Val[string] `json:"publishVersion,omitzero"`
	DeployVersion                             Val[string] `json:"deployVersion,omitzero"`
	Revision                                  Val[string] `json:"revision,omitzero"`
	Latest                                    Val[bool]   `json:"latest,omitzero"`
}

// QueryGetApplicationTreeReturnsListRef reads a QueryGetApplicationTreeReturnsList through its fields.
type QueryGetApplicationTreeReturnsListRef struct {
	Ref[QueryGetApplicationTreeReturnsList]
}

// QueryGetApplicationTreeReturnsListAt reads r through its fields.
func QueryGetApplicationTreeReturnsListAt(r Ref[QueryGetApplicationTreeReturnsList]) QueryGetApplicationTreeReturnsListRef {
	return QueryGetApplicationTreeReturnsListRef{r}
}

func (r QueryGetApplicationTreeReturnsListRef) Name() Ref[string] {
	return Child[string](r.Ref, "name")
}

func (r QueryGetApplicationTreeReturnsListRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

func (r QueryGetApplicationTreeReturnsListRef) Cluster() Ref[string] {
	return Child[string](r.Ref, "cluster")
}

func (r QueryGetApplicationTreeReturnsListRef) Component() Ref[string] {
	return Child[string](r.Ref, "component")
}

func (r QueryGetApplicationTreeReturnsListRef) Trait() Ref[string] {
	return Child[string](r.Ref, "trait")
}

func (r QueryGetApplicationTreeReturnsListRef) Kind() Ref[string] {
	return Child[string](r.Ref, "kind")
}

func (r QueryGetApplicationTreeReturnsListRef) Uid() Ref[string] { return Child[string](r.Ref, "uid") }

func (r QueryGetApplicationTreeReturnsListRef) ApiVersion() Ref[string] {
	return Child[string](r.Ref, "apiVersion")
}

func (r QueryGetApplicationTreeReturnsListRef) ResourceVersion() Ref[string] {
	return Child[string](r.Ref, "resourceVersion")
}

func (r QueryGetApplicationTreeReturnsListRef) PublishVersion() Ref[string] {
	return Child[string](r.Ref, "publishVersion")
}

func (r QueryGetApplicationTreeReturnsListRef) DeployVersion() Ref[string] {
	return Child[string](r.Ref, "deployVersion")
}

func (r QueryGetApplicationTreeReturnsListRef) Revision() Ref[string] {
	return Child[string](r.Ref, "revision")
}

func (r QueryGetApplicationTreeReturnsListRef) Latest() Ref[bool] {
	return Child[bool](r.Ref, "latest")
}

// QueryGetApplicationTreeReturns is what QueryGetApplicationTree returns.
type QueryGetApplicationTreeReturns struct {
	ValOf[QueryGetApplicationTreeReturns] `json:"-"`
	List                                  Val[[]QueryGetApplicationTreeReturnsList] `json:"list,omitzero"`
	Err                                   Val[string]                               `json:"err,omitzero"`
}

// QueryGetApplicationTreeReturnsRef reads a QueryGetApplicationTreeReturns through its fields.
type QueryGetApplicationTreeReturnsRef struct {
	Ref[QueryGetApplicationTreeReturns]
}

// QueryGetApplicationTreeReturnsAt reads r through its fields.
func QueryGetApplicationTreeReturnsAt(r Ref[QueryGetApplicationTreeReturns]) QueryGetApplicationTreeReturnsRef {
	return QueryGetApplicationTreeReturnsRef{r}
}

func (r QueryGetApplicationTreeReturnsRef) List() Ref[[]QueryGetApplicationTreeReturnsList] {
	return Child[[]QueryGetApplicationTreeReturnsList](r.Ref, "list")
}

func (r QueryGetApplicationTreeReturnsRef) Err() Ref[string] { return Child[string](r.Ref, "err") }

// QueryGetApplicationTree is the action query.#GetApplicationTree of vela/query.
var QueryGetApplicationTree = NewAction[QueryGetApplicationTreeParams, QueryGetApplicationTreeReturns, QueryGetApplicationTreeReturnsRef]("vela/query", "query.#GetApplicationTree", QueryGetApplicationTreeReturnsAt)

// QueryApplyParams is what QueryApply takes.
type QueryApplyParams struct {
	ValOf[QueryApplyParams] `json:"-"`
}

// QueryApplyParamsRef reads a QueryApplyParams through its fields.
type QueryApplyParamsRef struct{ Ref[QueryApplyParams] }

// QueryApplyParamsAt reads r through its fields.
func QueryApplyParamsAt(r Ref[QueryApplyParams]) QueryApplyParamsRef { return QueryApplyParamsRef{r} }

// QueryApplyReturns is what QueryApply returns.
type QueryApplyReturns struct {
	ValOf[QueryApplyReturns] `json:"-"`
}

// QueryApplyReturnsRef reads a QueryApplyReturns through its fields.
type QueryApplyReturnsRef struct{ Ref[QueryApplyReturns] }

// QueryApplyReturnsAt reads r through its fields.
func QueryApplyReturnsAt(r Ref[QueryApplyReturns]) QueryApplyReturnsRef {
	return QueryApplyReturnsRef{r}
}

// QueryApply is the action query.#Apply of vela/query.
var QueryApply = NewAction[QueryApplyParams, QueryApplyReturns, QueryApplyReturnsRef]("vela/query", "query.#Apply", QueryApplyReturnsAt)

// QueryPatchParams is what QueryPatch takes.
type QueryPatchParams struct {
	ValOf[QueryPatchParams] `json:"-"`
}

// QueryPatchParamsRef reads a QueryPatchParams through its fields.
type QueryPatchParamsRef struct{ Ref[QueryPatchParams] }

// QueryPatchParamsAt reads r through its fields.
func QueryPatchParamsAt(r Ref[QueryPatchParams]) QueryPatchParamsRef { return QueryPatchParamsRef{r} }

// QueryPatchReturns is what QueryPatch returns.
type QueryPatchReturns struct {
	ValOf[QueryPatchReturns] `json:"-"`
}

// QueryPatchReturnsRef reads a QueryPatchReturns through its fields.
type QueryPatchReturnsRef struct{ Ref[QueryPatchReturns] }

// QueryPatchReturnsAt reads r through its fields.
func QueryPatchReturnsAt(r Ref[QueryPatchReturns]) QueryPatchReturnsRef {
	return QueryPatchReturnsRef{r}
}

// QueryPatch is the action query.#Patch of vela/query.
var QueryPatch = NewAction[QueryPatchParams, QueryPatchReturns, QueryPatchReturnsRef]("vela/query", "query.#Patch", QueryPatchReturnsAt)

// QueryApplyInParallelParams is what QueryApplyInParallel takes.
type QueryApplyInParallelParams struct {
	ValOf[QueryApplyInParallelParams] `json:"-"`
}

// QueryApplyInParallelParamsRef reads a QueryApplyInParallelParams through its fields.
type QueryApplyInParallelParamsRef struct {
	Ref[QueryApplyInParallelParams]
}

// QueryApplyInParallelParamsAt reads r through its fields.
func QueryApplyInParallelParamsAt(r Ref[QueryApplyInParallelParams]) QueryApplyInParallelParamsRef {
	return QueryApplyInParallelParamsRef{r}
}

// QueryApplyInParallelReturns is what QueryApplyInParallel returns.
type QueryApplyInParallelReturns struct {
	ValOf[QueryApplyInParallelReturns] `json:"-"`
}

// QueryApplyInParallelReturnsRef reads a QueryApplyInParallelReturns through its fields.
type QueryApplyInParallelReturnsRef struct {
	Ref[QueryApplyInParallelReturns]
}

// QueryApplyInParallelReturnsAt reads r through its fields.
func QueryApplyInParallelReturnsAt(r Ref[QueryApplyInParallelReturns]) QueryApplyInParallelReturnsRef {
	return QueryApplyInParallelReturnsRef{r}
}

// QueryApplyInParallel is the action query.#ApplyInParallel of vela/query.
var QueryApplyInParallel = NewAction[QueryApplyInParallelParams, QueryApplyInParallelReturns, QueryApplyInParallelReturnsRef]("vela/query", "query.#ApplyInParallel", QueryApplyInParallelReturnsAt)

// QueryReadParams is what QueryRead takes.
type QueryReadParams struct {
	ValOf[QueryReadParams] `json:"-"`
}

// QueryReadParamsRef reads a QueryReadParams through its fields.
type QueryReadParamsRef struct{ Ref[QueryReadParams] }

// QueryReadParamsAt reads r through its fields.
func QueryReadParamsAt(r Ref[QueryReadParams]) QueryReadParamsRef { return QueryReadParamsRef{r} }

// QueryReadReturns is what QueryRead returns.
type QueryReadReturns struct {
	ValOf[QueryReadReturns] `json:"-"`
}

// QueryReadReturnsRef reads a QueryReadReturns through its fields.
type QueryReadReturnsRef struct{ Ref[QueryReadReturns] }

// QueryReadReturnsAt reads r through its fields.
func QueryReadReturnsAt(r Ref[QueryReadReturns]) QueryReadReturnsRef { return QueryReadReturnsRef{r} }

// QueryRead is the action query.#Read of vela/query.
var QueryRead = NewAction[QueryReadParams, QueryReadReturns, QueryReadReturnsRef]("vela/query", "query.#Read", QueryReadReturnsAt)

// QueryListParams is what QueryList takes.
type QueryListParams struct {
	ValOf[QueryListParams] `json:"-"`
}

// QueryListParamsRef reads a QueryListParams through its fields.
type QueryListParamsRef struct{ Ref[QueryListParams] }

// QueryListParamsAt reads r through its fields.
func QueryListParamsAt(r Ref[QueryListParams]) QueryListParamsRef { return QueryListParamsRef{r} }

// QueryListReturns is what QueryList returns.
type QueryListReturns struct {
	ValOf[QueryListReturns] `json:"-"`
}

// QueryListReturnsRef reads a QueryListReturns through its fields.
type QueryListReturnsRef struct{ Ref[QueryListReturns] }

// QueryListReturnsAt reads r through its fields.
func QueryListReturnsAt(r Ref[QueryListReturns]) QueryListReturnsRef { return QueryListReturnsRef{r} }

// QueryList is the action query.#List of vela/query.
var QueryList = NewAction[QueryListParams, QueryListReturns, QueryListReturnsRef]("vela/query", "query.#List", QueryListReturnsAt)

// QueryDeleteParams is what QueryDelete takes.
type QueryDeleteParams struct {
	ValOf[QueryDeleteParams] `json:"-"`
}

// QueryDeleteParamsRef reads a QueryDeleteParams through its fields.
type QueryDeleteParamsRef struct{ Ref[QueryDeleteParams] }

// QueryDeleteParamsAt reads r through its fields.
func QueryDeleteParamsAt(r Ref[QueryDeleteParams]) QueryDeleteParamsRef {
	return QueryDeleteParamsRef{r}
}

// QueryDeleteReturns is what QueryDelete returns.
type QueryDeleteReturns struct {
	ValOf[QueryDeleteReturns] `json:"-"`
}

// QueryDeleteReturnsRef reads a QueryDeleteReturns through its fields.
type QueryDeleteReturnsRef struct{ Ref[QueryDeleteReturns] }

// QueryDeleteReturnsAt reads r through its fields.
func QueryDeleteReturnsAt(r Ref[QueryDeleteReturns]) QueryDeleteReturnsRef {
	return QueryDeleteReturnsRef{r}
}

// QueryDelete is the action query.#Delete of vela/query.
var QueryDelete = NewAction[QueryDeleteParams, QueryDeleteReturns, QueryDeleteReturnsRef]("vela/query", "query.#Delete", QueryDeleteReturnsAt)

// RegistryReadFileParams is what RegistryReadFile takes.
type RegistryReadFileParams struct {
	ValOf[RegistryReadFileParams] `json:"-"`
	// Name of a registry configured in this cluster, as listed by `vela registry ls`
	Registry Val[string] `json:"registry,omitzero"`
	// Path of the file within the registry, relative to the registry's own root path
	Path Val[string] `json:"path,omitzero"`
	// Branch, tag or commit to read at. Defaults to whatever the registry's URL pinned.
	Ref Val[string] `json:"ref,omitzero"`
}

// RegistryReadFileParamsRef reads a RegistryReadFileParams through its fields.
type RegistryReadFileParamsRef struct{ Ref[RegistryReadFileParams] }

// RegistryReadFileParamsAt reads r through its fields.
func RegistryReadFileParamsAt(r Ref[RegistryReadFileParams]) RegistryReadFileParamsRef {
	return RegistryReadFileParamsRef{r}
}

func (r RegistryReadFileParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r RegistryReadFileParamsRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r RegistryReadFileParamsRef) Ref_() Ref[string] { return Child[string](r.Ref, "ref") }

// RegistryReadFileReturns is what RegistryReadFile returns.
type RegistryReadFileReturns struct {
	ValOf[RegistryReadFileReturns] `json:"-"`
	// The file contents, verbatim. Empty when found is false.
	Content Val[string] `json:"content,omitzero"`
	// Whether the registry had the file. A missing file is reported here rather than as an error, so an optional file can be read and fallen back on.
	Found Val[bool] `json:"found,omitzero"`
}

// RegistryReadFileReturnsRef reads a RegistryReadFileReturns through its fields.
type RegistryReadFileReturnsRef struct{ Ref[RegistryReadFileReturns] }

// RegistryReadFileReturnsAt reads r through its fields.
func RegistryReadFileReturnsAt(r Ref[RegistryReadFileReturns]) RegistryReadFileReturnsRef {
	return RegistryReadFileReturnsRef{r}
}

func (r RegistryReadFileReturnsRef) Content() Ref[string] { return Child[string](r.Ref, "content") }

func (r RegistryReadFileReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// RegistryReadFile is the action registry.#ReadFile of vela/registry.
var RegistryReadFile = NewAction[RegistryReadFileParams, RegistryReadFileReturns, RegistryReadFileReturnsRef]("vela/registry", "registry.#ReadFile", RegistryReadFileReturnsAt)

// RegistryMustReadFileParams is what RegistryMustReadFile takes.
type RegistryMustReadFileParams struct {
	ValOf[RegistryMustReadFileParams] `json:"-"`
	Registry                          Val[string] `json:"registry,omitzero"`
	Path                              Val[string] `json:"path,omitzero"`
	Ref                               Val[string] `json:"ref,omitzero"`
}

// RegistryMustReadFileParamsRef reads a RegistryMustReadFileParams through its fields.
type RegistryMustReadFileParamsRef struct {
	Ref[RegistryMustReadFileParams]
}

// RegistryMustReadFileParamsAt reads r through its fields.
func RegistryMustReadFileParamsAt(r Ref[RegistryMustReadFileParams]) RegistryMustReadFileParamsRef {
	return RegistryMustReadFileParamsRef{r}
}

func (r RegistryMustReadFileParamsRef) Registry() Ref[string] {
	return Child[string](r.Ref, "registry")
}

func (r RegistryMustReadFileParamsRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r RegistryMustReadFileParamsRef) Ref_() Ref[string] { return Child[string](r.Ref, "ref") }

// RegistryMustReadFileReturns is what RegistryMustReadFile returns.
type RegistryMustReadFileReturns struct {
	ValOf[RegistryMustReadFileReturns] `json:"-"`
	Content                            Val[any]  `json:"content,omitzero"`
	Found                              Val[bool] `json:"found,omitzero"`
}

// RegistryMustReadFileReturnsRef reads a RegistryMustReadFileReturns through its fields.
type RegistryMustReadFileReturnsRef struct {
	Ref[RegistryMustReadFileReturns]
}

// RegistryMustReadFileReturnsAt reads r through its fields.
func RegistryMustReadFileReturnsAt(r Ref[RegistryMustReadFileReturns]) RegistryMustReadFileReturnsRef {
	return RegistryMustReadFileReturnsRef{r}
}

func (r RegistryMustReadFileReturnsRef) Content() Ref[any] { return Child[any](r.Ref, "content") }

func (r RegistryMustReadFileReturnsRef) Found() Ref[bool] { return Child[bool](r.Ref, "found") }

// RegistryMustReadFile is the action registry.#MustReadFile of vela/registry.
var RegistryMustReadFile = NewAction[RegistryMustReadFileParams, RegistryMustReadFileReturns, RegistryMustReadFileReturnsRef]("vela/registry", "registry.#MustReadFile", RegistryMustReadFileReturnsAt)

// RegistryChartVersionsParams is what RegistryChartVersions takes.
type RegistryChartVersionsParams struct {
	ValOf[RegistryChartVersionsParams] `json:"-"`
	// Name of a Helm repository registry
	Registry Val[string] `json:"registry,omitzero"`
	// The chart
	Chart Val[string] `json:"chart,omitzero"`
}

// RegistryChartVersionsParamsRef reads a RegistryChartVersionsParams through its fields.
type RegistryChartVersionsParamsRef struct {
	Ref[RegistryChartVersionsParams]
}

// RegistryChartVersionsParamsAt reads r through its fields.
func RegistryChartVersionsParamsAt(r Ref[RegistryChartVersionsParams]) RegistryChartVersionsParamsRef {
	return RegistryChartVersionsParamsRef{r}
}

func (r RegistryChartVersionsParamsRef) Registry() Ref[string] {
	return Child[string](r.Ref, "registry")
}

func (r RegistryChartVersionsParamsRef) Chart() Ref[string] { return Child[string](r.Ref, "chart") }

// RegistryChartVersionsReturns is what RegistryChartVersions returns.
type RegistryChartVersionsReturns struct {
	ValOf[RegistryChartVersionsReturns] `json:"-"`
	Versions                            Val[[]string] `json:"versions,omitzero"`
}

// RegistryChartVersionsReturnsRef reads a RegistryChartVersionsReturns through its fields.
type RegistryChartVersionsReturnsRef struct {
	Ref[RegistryChartVersionsReturns]
}

// RegistryChartVersionsReturnsAt reads r through its fields.
func RegistryChartVersionsReturnsAt(r Ref[RegistryChartVersionsReturns]) RegistryChartVersionsReturnsRef {
	return RegistryChartVersionsReturnsRef{r}
}

func (r RegistryChartVersionsReturnsRef) Versions() Ref[[]string] {
	return Child[[]string](r.Ref, "versions")
}

// RegistryChartVersions is the action registry.#ChartVersions of vela/registry.
var RegistryChartVersions = NewAction[RegistryChartVersionsParams, RegistryChartVersionsReturns, RegistryChartVersionsReturnsRef]("vela/registry", "registry.#ChartVersions", RegistryChartVersionsReturnsAt)

// RegistryTagsParams is what RegistryTags takes.
type RegistryTagsParams struct {
	ValOf[RegistryTagsParams] `json:"-"`
	// Name of an OCI registry
	Registry Val[string] `json:"registry,omitzero"`
	// The repository within it
	Repository Val[string] `json:"repository,omitzero"`
}

// RegistryTagsParamsRef reads a RegistryTagsParams through its fields.
type RegistryTagsParamsRef struct{ Ref[RegistryTagsParams] }

// RegistryTagsParamsAt reads r through its fields.
func RegistryTagsParamsAt(r Ref[RegistryTagsParams]) RegistryTagsParamsRef {
	return RegistryTagsParamsRef{r}
}

func (r RegistryTagsParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r RegistryTagsParamsRef) Repository() Ref[string] { return Child[string](r.Ref, "repository") }

// RegistryTagsReturns is what RegistryTags returns.
type RegistryTagsReturns struct {
	ValOf[RegistryTagsReturns] `json:"-"`
	Tags                       Val[[]string] `json:"tags,omitzero"`
}

// RegistryTagsReturnsRef reads a RegistryTagsReturns through its fields.
type RegistryTagsReturnsRef struct{ Ref[RegistryTagsReturns] }

// RegistryTagsReturnsAt reads r through its fields.
func RegistryTagsReturnsAt(r Ref[RegistryTagsReturns]) RegistryTagsReturnsRef {
	return RegistryTagsReturnsRef{r}
}

func (r RegistryTagsReturnsRef) Tags() Ref[[]string] { return Child[[]string](r.Ref, "tags") }

// RegistryTags is the action registry.#Tags of vela/registry.
var RegistryTags = NewAction[RegistryTagsParams, RegistryTagsReturns, RegistryTagsReturnsRef]("vela/registry", "registry.#Tags", RegistryTagsReturnsAt)

// RegistryDigestParams is what RegistryDigest takes.
type RegistryDigestParams struct {
	ValOf[RegistryDigestParams] `json:"-"`
	// Name of an OCI registry
	Registry Val[string] `json:"registry,omitzero"`
	// The repository within it
	Repository Val[string] `json:"repository,omitzero"`
	// The tag
	Tag Val[string] `json:"tag,omitzero"`
}

// RegistryDigestParamsRef reads a RegistryDigestParams through its fields.
type RegistryDigestParamsRef struct{ Ref[RegistryDigestParams] }

// RegistryDigestParamsAt reads r through its fields.
func RegistryDigestParamsAt(r Ref[RegistryDigestParams]) RegistryDigestParamsRef {
	return RegistryDigestParamsRef{r}
}

func (r RegistryDigestParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r RegistryDigestParamsRef) Repository() Ref[string] { return Child[string](r.Ref, "repository") }

func (r RegistryDigestParamsRef) Tag() Ref[string] { return Child[string](r.Ref, "tag") }

// RegistryDigestReturns is what RegistryDigest returns.
type RegistryDigestReturns struct {
	ValOf[RegistryDigestReturns] `json:"-"`
	Digest                       Val[string] `json:"digest,omitzero"`
}

// RegistryDigestReturnsRef reads a RegistryDigestReturns through its fields.
type RegistryDigestReturnsRef struct{ Ref[RegistryDigestReturns] }

// RegistryDigestReturnsAt reads r through its fields.
func RegistryDigestReturnsAt(r Ref[RegistryDigestReturns]) RegistryDigestReturnsRef {
	return RegistryDigestReturnsRef{r}
}

func (r RegistryDigestReturnsRef) Digest() Ref[string] { return Child[string](r.Ref, "digest") }

// RegistryDigest is the action registry.#Digest of vela/registry.
var RegistryDigest = NewAction[RegistryDigestParams, RegistryDigestReturns, RegistryDigestReturnsRef]("vela/registry", "registry.#Digest", RegistryDigestReturnsAt)

// RegistryRefsParams is what RegistryRefs takes.
type RegistryRefsParams struct {
	ValOf[RegistryRefsParams] `json:"-"`
	// Name of a git registry
	Registry Val[string] `json:"registry,omitzero"`
}

// RegistryRefsParamsRef reads a RegistryRefsParams through its fields.
type RegistryRefsParamsRef struct{ Ref[RegistryRefsParams] }

// RegistryRefsParamsAt reads r through its fields.
func RegistryRefsParamsAt(r Ref[RegistryRefsParams]) RegistryRefsParamsRef {
	return RegistryRefsParamsRef{r}
}

func (r RegistryRefsParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

// RegistryRefsReturns is what RegistryRefs returns.
type RegistryRefsReturns struct {
	ValOf[RegistryRefsReturns] `json:"-"`
	// The branch the registry's URL names, or else the remote's default
	Branch   Val[string]            `json:"branch,omitzero"`
	Branches Val[map[string]string] `json:"branches,omitzero"`
	Tags     Val[map[string]string] `json:"tags,omitzero"`
}

// RegistryRefsReturnsRef reads a RegistryRefsReturns through its fields.
type RegistryRefsReturnsRef struct{ Ref[RegistryRefsReturns] }

// RegistryRefsReturnsAt reads r through its fields.
func RegistryRefsReturnsAt(r Ref[RegistryRefsReturns]) RegistryRefsReturnsRef {
	return RegistryRefsReturnsRef{r}
}

func (r RegistryRefsReturnsRef) Branch() Ref[string] { return Child[string](r.Ref, "branch") }

func (r RegistryRefsReturnsRef) Branches() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "branches")
}

func (r RegistryRefsReturnsRef) Tags() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "tags")
}

// RegistryRefs is the action registry.#Refs of vela/registry.
var RegistryRefs = NewAction[RegistryRefsParams, RegistryRefsReturns, RegistryRefsReturnsRef]("vela/registry", "registry.#Refs", RegistryRefsReturnsAt)

// RegistryCrateVersionsParams is what RegistryCrateVersions takes.
type RegistryCrateVersionsParams struct {
	ValOf[RegistryCrateVersionsParams] `json:"-"`
	// Name of the registry
	Registry Val[string] `json:"registry,omitzero"`
	// The crate
	Crate Val[string] `json:"crate,omitzero"`
}

// RegistryCrateVersionsParamsRef reads a RegistryCrateVersionsParams through its fields.
type RegistryCrateVersionsParamsRef struct {
	Ref[RegistryCrateVersionsParams]
}

// RegistryCrateVersionsParamsAt reads r through its fields.
func RegistryCrateVersionsParamsAt(r Ref[RegistryCrateVersionsParams]) RegistryCrateVersionsParamsRef {
	return RegistryCrateVersionsParamsRef{r}
}

func (r RegistryCrateVersionsParamsRef) Registry() Ref[string] {
	return Child[string](r.Ref, "registry")
}

func (r RegistryCrateVersionsParamsRef) Crate() Ref[string] { return Child[string](r.Ref, "crate") }

// RegistryCrateVersionsReturns is what RegistryCrateVersions returns.
type RegistryCrateVersionsReturns struct {
	ValOf[RegistryCrateVersionsReturns] `json:"-"`
	Versions                            Val[[]string] `json:"versions,omitzero"`
}

// RegistryCrateVersionsReturnsRef reads a RegistryCrateVersionsReturns through its fields.
type RegistryCrateVersionsReturnsRef struct {
	Ref[RegistryCrateVersionsReturns]
}

// RegistryCrateVersionsReturnsAt reads r through its fields.
func RegistryCrateVersionsReturnsAt(r Ref[RegistryCrateVersionsReturns]) RegistryCrateVersionsReturnsRef {
	return RegistryCrateVersionsReturnsRef{r}
}

func (r RegistryCrateVersionsReturnsRef) Versions() Ref[[]string] {
	return Child[[]string](r.Ref, "versions")
}

// RegistryCrateVersions is the action registry.#CrateVersions of vela/registry.
var RegistryCrateVersions = NewAction[RegistryCrateVersionsParams, RegistryCrateVersionsReturns, RegistryCrateVersionsReturnsRef]("vela/registry", "registry.#CrateVersions", RegistryCrateVersionsReturnsAt)

// RegistryAddonVersionsParams is what RegistryAddonVersions takes.
type RegistryAddonVersionsParams struct {
	ValOf[RegistryAddonVersionsParams] `json:"-"`
	// Name of the addon registry
	Registry Val[string] `json:"registry,omitzero"`
	// The addon
	Addon Val[string] `json:"addon,omitzero"`
}

// RegistryAddonVersionsParamsRef reads a RegistryAddonVersionsParams through its fields.
type RegistryAddonVersionsParamsRef struct {
	Ref[RegistryAddonVersionsParams]
}

// RegistryAddonVersionsParamsAt reads r through its fields.
func RegistryAddonVersionsParamsAt(r Ref[RegistryAddonVersionsParams]) RegistryAddonVersionsParamsRef {
	return RegistryAddonVersionsParamsRef{r}
}

func (r RegistryAddonVersionsParamsRef) Registry() Ref[string] {
	return Child[string](r.Ref, "registry")
}

func (r RegistryAddonVersionsParamsRef) Addon() Ref[string] { return Child[string](r.Ref, "addon") }

// RegistryAddonVersionsReturns is what RegistryAddonVersions returns.
type RegistryAddonVersionsReturns struct {
	ValOf[RegistryAddonVersionsReturns] `json:"-"`
	Versions                            Val[[]string] `json:"versions,omitzero"`
}

// RegistryAddonVersionsReturnsRef reads a RegistryAddonVersionsReturns through its fields.
type RegistryAddonVersionsReturnsRef struct {
	Ref[RegistryAddonVersionsReturns]
}

// RegistryAddonVersionsReturnsAt reads r through its fields.
func RegistryAddonVersionsReturnsAt(r Ref[RegistryAddonVersionsReturns]) RegistryAddonVersionsReturnsRef {
	return RegistryAddonVersionsReturnsRef{r}
}

func (r RegistryAddonVersionsReturnsRef) Versions() Ref[[]string] {
	return Child[[]string](r.Ref, "versions")
}

// RegistryAddonVersions is the action registry.#AddonVersions of vela/registry.
var RegistryAddonVersions = NewAction[RegistryAddonVersionsParams, RegistryAddonVersionsReturns, RegistryAddonVersionsReturnsRef]("vela/registry", "registry.#AddonVersions", RegistryAddonVersionsReturnsAt)

// RegistryPathCommitParams is what RegistryPathCommit takes.
type RegistryPathCommitParams struct {
	ValOf[RegistryPathCommitParams] `json:"-"`
	// Name of a git registry
	Registry Val[string] `json:"registry,omitzero"`
	// The branch
	Ref Val[string] `json:"ref,omitzero"`
	// A file or directory in the repository, such as deploy/prod
	Path Val[string] `json:"path,omitzero"`
}

// RegistryPathCommitParamsRef reads a RegistryPathCommitParams through its fields.
type RegistryPathCommitParamsRef struct{ Ref[RegistryPathCommitParams] }

// RegistryPathCommitParamsAt reads r through its fields.
func RegistryPathCommitParamsAt(r Ref[RegistryPathCommitParams]) RegistryPathCommitParamsRef {
	return RegistryPathCommitParamsRef{r}
}

func (r RegistryPathCommitParamsRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r RegistryPathCommitParamsRef) Ref_() Ref[string] { return Child[string](r.Ref, "ref") }

func (r RegistryPathCommitParamsRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

// RegistryPathCommitReturns is what RegistryPathCommit returns.
type RegistryPathCommitReturns struct {
	ValOf[RegistryPathCommitReturns] `json:"-"`
	// The newest commit that changed the path; empty if none within the commits read
	Commit Val[string] `json:"commit,omitzero"`
	// The path's git object at the branch's tip
	Tree Val[string] `json:"tree,omitzero"`
}

// RegistryPathCommitReturnsRef reads a RegistryPathCommitReturns through its fields.
type RegistryPathCommitReturnsRef struct{ Ref[RegistryPathCommitReturns] }

// RegistryPathCommitReturnsAt reads r through its fields.
func RegistryPathCommitReturnsAt(r Ref[RegistryPathCommitReturns]) RegistryPathCommitReturnsRef {
	return RegistryPathCommitReturnsRef{r}
}

func (r RegistryPathCommitReturnsRef) Commit() Ref[string] { return Child[string](r.Ref, "commit") }

func (r RegistryPathCommitReturnsRef) Tree() Ref[string] { return Child[string](r.Ref, "tree") }

// RegistryPathCommit is the action registry.#PathCommit of vela/registry.
var RegistryPathCommit = NewAction[RegistryPathCommitParams, RegistryPathCommitReturns, RegistryPathCommitReturnsRef]("vela/registry", "registry.#PathCommit", RegistryPathCommitReturnsAt)

// SemverHighestParams is what SemverHighest takes.
type SemverHighestParams struct {
	ValOf[SemverHighestParams] `json:"-"`
	// The versions to choose from, such as a registry's tags
	Versions Val[[]string] `json:"versions,omitzero"`
	// A semver range, such as ^1.2 or >=1.0 <2.0; unset takes any release, not a prerelease
	Range Val[string] `json:"range,omitzero"`
}

// SemverHighestParamsRef reads a SemverHighestParams through its fields.
type SemverHighestParamsRef struct{ Ref[SemverHighestParams] }

// SemverHighestParamsAt reads r through its fields.
func SemverHighestParamsAt(r Ref[SemverHighestParams]) SemverHighestParamsRef {
	return SemverHighestParamsRef{r}
}

func (r SemverHighestParamsRef) Versions() Ref[[]string] { return Child[[]string](r.Ref, "versions") }

func (r SemverHighestParamsRef) Range() Ref[string] { return Child[string](r.Ref, "range") }

// SemverHighestReturns is what SemverHighest returns.
type SemverHighestReturns struct {
	ValOf[SemverHighestReturns] `json:"-"`
	// The version chosen, as written in versions
	Version Val[string] `json:"version,omitzero"`
}

// SemverHighestReturnsRef reads a SemverHighestReturns through its fields.
type SemverHighestReturnsRef struct{ Ref[SemverHighestReturns] }

// SemverHighestReturnsAt reads r through its fields.
func SemverHighestReturnsAt(r Ref[SemverHighestReturns]) SemverHighestReturnsRef {
	return SemverHighestReturnsRef{r}
}

func (r SemverHighestReturnsRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

// SemverHighest is the action semver.#Highest of vela/semver.
var SemverHighest = NewAction[SemverHighestParams, SemverHighestReturns, SemverHighestReturnsRef]("vela/semver", "semver.#Highest", SemverHighestReturnsAt)

// SemverSatisfiesParams is what SemverSatisfies takes.
type SemverSatisfiesParams struct {
	ValOf[SemverSatisfiesParams] `json:"-"`
	Version                      Val[string] `json:"version,omitzero"`
	Range                        Val[string] `json:"range,omitzero"`
}

// SemverSatisfiesParamsRef reads a SemverSatisfiesParams through its fields.
type SemverSatisfiesParamsRef struct{ Ref[SemverSatisfiesParams] }

// SemverSatisfiesParamsAt reads r through its fields.
func SemverSatisfiesParamsAt(r Ref[SemverSatisfiesParams]) SemverSatisfiesParamsRef {
	return SemverSatisfiesParamsRef{r}
}

func (r SemverSatisfiesParamsRef) Version() Ref[string] { return Child[string](r.Ref, "version") }

func (r SemverSatisfiesParamsRef) Range() Ref[string] { return Child[string](r.Ref, "range") }

// SemverSatisfiesReturns is what SemverSatisfies returns.
type SemverSatisfiesReturns struct {
	ValOf[SemverSatisfiesReturns] `json:"-"`
	Ok                            Val[bool] `json:"ok,omitzero"`
}

// SemverSatisfiesReturnsRef reads a SemverSatisfiesReturns through its fields.
type SemverSatisfiesReturnsRef struct{ Ref[SemverSatisfiesReturns] }

// SemverSatisfiesReturnsAt reads r through its fields.
func SemverSatisfiesReturnsAt(r Ref[SemverSatisfiesReturns]) SemverSatisfiesReturnsRef {
	return SemverSatisfiesReturnsRef{r}
}

func (r SemverSatisfiesReturnsRef) Ok() Ref[bool] { return Child[bool](r.Ref, "ok") }

// SemverSatisfies is the action semver.#Satisfies of vela/semver.
var SemverSatisfies = NewAction[SemverSatisfiesParams, SemverSatisfiesReturns, SemverSatisfiesReturnsRef]("vela/semver", "semver.#Satisfies", SemverSatisfiesReturnsAt)

// TerraformLoadTerraformComponentsParams is what TerraformLoadTerraformComponents takes.
type TerraformLoadTerraformComponentsParams struct {
	ValOf[TerraformLoadTerraformComponentsParams] `json:"-"`
}

// TerraformLoadTerraformComponentsParamsRef reads a TerraformLoadTerraformComponentsParams through its fields.
type TerraformLoadTerraformComponentsParamsRef struct {
	Ref[TerraformLoadTerraformComponentsParams]
}

// TerraformLoadTerraformComponentsParamsAt reads r through its fields.
func TerraformLoadTerraformComponentsParamsAt(r Ref[TerraformLoadTerraformComponentsParams]) TerraformLoadTerraformComponentsParamsRef {
	return TerraformLoadTerraformComponentsParamsRef{r}
}

// TerraformLoadTerraformComponentsReturnsOutputs is generated.
type TerraformLoadTerraformComponentsReturnsOutputs struct {
	ValOf[TerraformLoadTerraformComponentsReturnsOutputs] `json:"-"`
	Components                                            Val[[]any] `json:"components,omitzero"`
}

// TerraformLoadTerraformComponentsReturnsOutputsRef reads a TerraformLoadTerraformComponentsReturnsOutputs through its fields.
type TerraformLoadTerraformComponentsReturnsOutputsRef struct {
	Ref[TerraformLoadTerraformComponentsReturnsOutputs]
}

// TerraformLoadTerraformComponentsReturnsOutputsAt reads r through its fields.
func TerraformLoadTerraformComponentsReturnsOutputsAt(r Ref[TerraformLoadTerraformComponentsReturnsOutputs]) TerraformLoadTerraformComponentsReturnsOutputsRef {
	return TerraformLoadTerraformComponentsReturnsOutputsRef{r}
}

func (r TerraformLoadTerraformComponentsReturnsOutputsRef) Components() Ref[[]any] {
	return Child[[]any](r.Ref, "components")
}

// TerraformLoadTerraformComponentsReturns is what TerraformLoadTerraformComponents returns.
type TerraformLoadTerraformComponentsReturns struct {
	ValOf[TerraformLoadTerraformComponentsReturns] `json:"-"`
	Outputs                                        Val[TerraformLoadTerraformComponentsReturnsOutputs] `json:"outputs,omitzero"`
}

// TerraformLoadTerraformComponentsReturnsRef reads a TerraformLoadTerraformComponentsReturns through its fields.
type TerraformLoadTerraformComponentsReturnsRef struct {
	Ref[TerraformLoadTerraformComponentsReturns]
}

// TerraformLoadTerraformComponentsReturnsAt reads r through its fields.
func TerraformLoadTerraformComponentsReturnsAt(r Ref[TerraformLoadTerraformComponentsReturns]) TerraformLoadTerraformComponentsReturnsRef {
	return TerraformLoadTerraformComponentsReturnsRef{r}
}

func (r TerraformLoadTerraformComponentsReturnsRef) Outputs() TerraformLoadTerraformComponentsReturnsOutputsRef {
	return TerraformLoadTerraformComponentsReturnsOutputsAt(Child[TerraformLoadTerraformComponentsReturnsOutputs](r.Ref, "outputs"))
}

// TerraformLoadTerraformComponents is the action terraform.#LoadTerraformComponents of vela/terraform.
var TerraformLoadTerraformComponents = NewAction[TerraformLoadTerraformComponentsParams, TerraformLoadTerraformComponentsReturns, TerraformLoadTerraformComponentsReturnsRef]("vela/terraform", "terraform.#LoadTerraformComponents", TerraformLoadTerraformComponentsReturnsAt)

// TerraformGetConnectionStatusParamsInputs is generated.
type TerraformGetConnectionStatusParamsInputs struct {
	ValOf[TerraformGetConnectionStatusParamsInputs] `json:"-"`
	ComponentName                                   Val[string] `json:"componentName,omitzero"`
}

// TerraformGetConnectionStatusParamsInputsRef reads a TerraformGetConnectionStatusParamsInputs through its fields.
type TerraformGetConnectionStatusParamsInputsRef struct {
	Ref[TerraformGetConnectionStatusParamsInputs]
}

// TerraformGetConnectionStatusParamsInputsAt reads r through its fields.
func TerraformGetConnectionStatusParamsInputsAt(r Ref[TerraformGetConnectionStatusParamsInputs]) TerraformGetConnectionStatusParamsInputsRef {
	return TerraformGetConnectionStatusParamsInputsRef{r}
}

func (r TerraformGetConnectionStatusParamsInputsRef) ComponentName() Ref[string] {
	return Child[string](r.Ref, "componentName")
}

// TerraformGetConnectionStatusParams is what TerraformGetConnectionStatus takes.
type TerraformGetConnectionStatusParams struct {
	ValOf[TerraformGetConnectionStatusParams] `json:"-"`
	Inputs                                    Val[TerraformGetConnectionStatusParamsInputs] `json:"inputs,omitzero"`
}

// TerraformGetConnectionStatusParamsRef reads a TerraformGetConnectionStatusParams through its fields.
type TerraformGetConnectionStatusParamsRef struct {
	Ref[TerraformGetConnectionStatusParams]
}

// TerraformGetConnectionStatusParamsAt reads r through its fields.
func TerraformGetConnectionStatusParamsAt(r Ref[TerraformGetConnectionStatusParams]) TerraformGetConnectionStatusParamsRef {
	return TerraformGetConnectionStatusParamsRef{r}
}

func (r TerraformGetConnectionStatusParamsRef) Inputs() TerraformGetConnectionStatusParamsInputsRef {
	return TerraformGetConnectionStatusParamsInputsAt(Child[TerraformGetConnectionStatusParamsInputs](r.Ref, "inputs"))
}

// TerraformGetConnectionStatusReturnsOutputs is generated.
type TerraformGetConnectionStatusReturnsOutputs struct {
	ValOf[TerraformGetConnectionStatusReturnsOutputs] `json:"-"`
	Healthy                                           Val[bool] `json:"healthy,omitzero"`
}

// TerraformGetConnectionStatusReturnsOutputsRef reads a TerraformGetConnectionStatusReturnsOutputs through its fields.
type TerraformGetConnectionStatusReturnsOutputsRef struct {
	Ref[TerraformGetConnectionStatusReturnsOutputs]
}

// TerraformGetConnectionStatusReturnsOutputsAt reads r through its fields.
func TerraformGetConnectionStatusReturnsOutputsAt(r Ref[TerraformGetConnectionStatusReturnsOutputs]) TerraformGetConnectionStatusReturnsOutputsRef {
	return TerraformGetConnectionStatusReturnsOutputsRef{r}
}

func (r TerraformGetConnectionStatusReturnsOutputsRef) Healthy() Ref[bool] {
	return Child[bool](r.Ref, "healthy")
}

// TerraformGetConnectionStatusReturns is what TerraformGetConnectionStatus returns.
type TerraformGetConnectionStatusReturns struct {
	ValOf[TerraformGetConnectionStatusReturns] `json:"-"`
	Outputs                                    Val[TerraformGetConnectionStatusReturnsOutputs] `json:"outputs,omitzero"`
}

// TerraformGetConnectionStatusReturnsRef reads a TerraformGetConnectionStatusReturns through its fields.
type TerraformGetConnectionStatusReturnsRef struct {
	Ref[TerraformGetConnectionStatusReturns]
}

// TerraformGetConnectionStatusReturnsAt reads r through its fields.
func TerraformGetConnectionStatusReturnsAt(r Ref[TerraformGetConnectionStatusReturns]) TerraformGetConnectionStatusReturnsRef {
	return TerraformGetConnectionStatusReturnsRef{r}
}

func (r TerraformGetConnectionStatusReturnsRef) Outputs() TerraformGetConnectionStatusReturnsOutputsRef {
	return TerraformGetConnectionStatusReturnsOutputsAt(Child[TerraformGetConnectionStatusReturnsOutputs](r.Ref, "outputs"))
}

// TerraformGetConnectionStatus is the action terraform.#GetConnectionStatus of vela/terraform.
var TerraformGetConnectionStatus = NewAction[TerraformGetConnectionStatusParams, TerraformGetConnectionStatusReturns, TerraformGetConnectionStatusReturnsRef]("vela/terraform", "terraform.#GetConnectionStatus", TerraformGetConnectionStatusReturnsAt)

// TimeDateToTimestampParams is what TimeDateToTimestamp takes.
type TimeDateToTimestampParams struct {
	ValOf[TimeDateToTimestampParams] `json:"-"`
	Date                             Val[string] `json:"date,omitzero"`
	Layout                           Val[string] `json:"layout,omitzero"`
}

// TimeDateToTimestampParamsRef reads a TimeDateToTimestampParams through its fields.
type TimeDateToTimestampParamsRef struct{ Ref[TimeDateToTimestampParams] }

// TimeDateToTimestampParamsAt reads r through its fields.
func TimeDateToTimestampParamsAt(r Ref[TimeDateToTimestampParams]) TimeDateToTimestampParamsRef {
	return TimeDateToTimestampParamsRef{r}
}

func (r TimeDateToTimestampParamsRef) Date() Ref[string] { return Child[string](r.Ref, "date") }

func (r TimeDateToTimestampParamsRef) Layout() Ref[string] { return Child[string](r.Ref, "layout") }

// TimeDateToTimestampReturns is what TimeDateToTimestamp returns.
type TimeDateToTimestampReturns struct {
	ValOf[TimeDateToTimestampReturns] `json:"-"`
	Timestamp                         Val[any] `json:"timestamp,omitzero"`
}

// TimeDateToTimestampReturnsRef reads a TimeDateToTimestampReturns through its fields.
type TimeDateToTimestampReturnsRef struct {
	Ref[TimeDateToTimestampReturns]
}

// TimeDateToTimestampReturnsAt reads r through its fields.
func TimeDateToTimestampReturnsAt(r Ref[TimeDateToTimestampReturns]) TimeDateToTimestampReturnsRef {
	return TimeDateToTimestampReturnsRef{r}
}

func (r TimeDateToTimestampReturnsRef) Timestamp() Ref[any] { return Child[any](r.Ref, "timestamp") }

// TimeDateToTimestamp is the action time.#DateToTimestamp of vela/time.
var TimeDateToTimestamp = NewAction[TimeDateToTimestampParams, TimeDateToTimestampReturns, TimeDateToTimestampReturnsRef]("vela/time", "time.#DateToTimestamp", TimeDateToTimestampReturnsAt)

// TimeTimestampToDateParams is what TimeTimestampToDate takes.
type TimeTimestampToDateParams struct {
	ValOf[TimeTimestampToDateParams] `json:"-"`
	Timestamp                        Val[any]    `json:"timestamp,omitzero"`
	Layout                           Val[string] `json:"layout,omitzero"`
}

// TimeTimestampToDateParamsRef reads a TimeTimestampToDateParams through its fields.
type TimeTimestampToDateParamsRef struct{ Ref[TimeTimestampToDateParams] }

// TimeTimestampToDateParamsAt reads r through its fields.
func TimeTimestampToDateParamsAt(r Ref[TimeTimestampToDateParams]) TimeTimestampToDateParamsRef {
	return TimeTimestampToDateParamsRef{r}
}

func (r TimeTimestampToDateParamsRef) Timestamp() Ref[any] { return Child[any](r.Ref, "timestamp") }

func (r TimeTimestampToDateParamsRef) Layout() Ref[string] { return Child[string](r.Ref, "layout") }

// TimeTimestampToDateReturns is what TimeTimestampToDate returns.
type TimeTimestampToDateReturns struct {
	ValOf[TimeTimestampToDateReturns] `json:"-"`
	Date                              Val[string] `json:"date,omitzero"`
}

// TimeTimestampToDateReturnsRef reads a TimeTimestampToDateReturns through its fields.
type TimeTimestampToDateReturnsRef struct {
	Ref[TimeTimestampToDateReturns]
}

// TimeTimestampToDateReturnsAt reads r through its fields.
func TimeTimestampToDateReturnsAt(r Ref[TimeTimestampToDateReturns]) TimeTimestampToDateReturnsRef {
	return TimeTimestampToDateReturnsRef{r}
}

func (r TimeTimestampToDateReturnsRef) Date() Ref[string] { return Child[string](r.Ref, "date") }

// TimeTimestampToDate is the action time.#TimestampToDate of vela/time.
var TimeTimestampToDate = NewAction[TimeTimestampToDateParams, TimeTimestampToDateReturns, TimeTimestampToDateReturnsRef]("vela/time", "time.#TimestampToDate", TimeTimestampToDateReturnsAt)

// UtilPatchK8sObjectParams is what UtilPatchK8sObject takes.
type UtilPatchK8sObjectParams struct {
	ValOf[UtilPatchK8sObjectParams] `json:"-"`
	Value                           Val[map[string]any] `json:"value,omitzero"`
	Patch                           Val[map[string]any] `json:"patch,omitzero"`
}

// UtilPatchK8sObjectParamsRef reads a UtilPatchK8sObjectParams through its fields.
type UtilPatchK8sObjectParamsRef struct{ Ref[UtilPatchK8sObjectParams] }

// UtilPatchK8sObjectParamsAt reads r through its fields.
func UtilPatchK8sObjectParamsAt(r Ref[UtilPatchK8sObjectParams]) UtilPatchK8sObjectParamsRef {
	return UtilPatchK8sObjectParamsRef{r}
}

func (r UtilPatchK8sObjectParamsRef) Value() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "value")
}

func (r UtilPatchK8sObjectParamsRef) Patch() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "patch")
}

// UtilPatchK8sObjectReturns is what UtilPatchK8sObject returns.
type UtilPatchK8sObjectReturns struct {
	ValOf[UtilPatchK8sObjectReturns] `json:"-"`
	Result                           Val[map[string]any] `json:"result,omitzero"`
}

// UtilPatchK8sObjectReturnsRef reads a UtilPatchK8sObjectReturns through its fields.
type UtilPatchK8sObjectReturnsRef struct{ Ref[UtilPatchK8sObjectReturns] }

// UtilPatchK8sObjectReturnsAt reads r through its fields.
func UtilPatchK8sObjectReturnsAt(r Ref[UtilPatchK8sObjectReturns]) UtilPatchK8sObjectReturnsRef {
	return UtilPatchK8sObjectReturnsRef{r}
}

func (r UtilPatchK8sObjectReturnsRef) Result() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "result")
}

// UtilPatchK8sObject is the action util.#PatchK8sObject of vela/util.
var UtilPatchK8sObject = NewAction[UtilPatchK8sObjectParams, UtilPatchK8sObjectReturns, UtilPatchK8sObjectReturnsRef]("vela/util", "util.#PatchK8sObject", UtilPatchK8sObjectReturnsAt)

// UtilConvertStringParams is what UtilConvertString takes.
type UtilConvertStringParams struct {
	ValOf[UtilConvertStringParams] `json:"-"`
	Bt                             Val[any] `json:"bt,omitzero"`
}

// UtilConvertStringParamsRef reads a UtilConvertStringParams through its fields.
type UtilConvertStringParamsRef struct{ Ref[UtilConvertStringParams] }

// UtilConvertStringParamsAt reads r through its fields.
func UtilConvertStringParamsAt(r Ref[UtilConvertStringParams]) UtilConvertStringParamsRef {
	return UtilConvertStringParamsRef{r}
}

func (r UtilConvertStringParamsRef) Bt() Ref[any] { return Child[any](r.Ref, "bt") }

// UtilConvertStringReturns is what UtilConvertString returns.
type UtilConvertStringReturns struct {
	ValOf[UtilConvertStringReturns] `json:"-"`
	Str                             Val[string] `json:"str,omitzero"`
}

// UtilConvertStringReturnsRef reads a UtilConvertStringReturns through its fields.
type UtilConvertStringReturnsRef struct{ Ref[UtilConvertStringReturns] }

// UtilConvertStringReturnsAt reads r through its fields.
func UtilConvertStringReturnsAt(r Ref[UtilConvertStringReturns]) UtilConvertStringReturnsRef {
	return UtilConvertStringReturnsRef{r}
}

func (r UtilConvertStringReturnsRef) Str() Ref[string] { return Child[string](r.Ref, "str") }

// UtilConvertString is the action util.#ConvertString of vela/util.
var UtilConvertString = NewAction[UtilConvertStringParams, UtilConvertStringReturns, UtilConvertStringReturnsRef]("vela/util", "util.#ConvertString", UtilConvertStringReturnsAt)

// UtilLogParams is what UtilLog takes.
type UtilLogParams struct {
	ValOf[UtilLogParams] `json:"-"`
	// The data to print in the controller logs
	Data Val[any] `json:"data,omitzero"`
	// The log level of the data
	Level Val[int] `json:"level,omitzero"`
	// The log source of this step. You can specify it from a url or resources. Note that if you set source in multiple util.#Log, only the latest one will work
	Source Val[any] `json:"source,omitzero"`
}

// UtilLogParamsRef reads a UtilLogParams through its fields.
type UtilLogParamsRef struct{ Ref[UtilLogParams] }

// UtilLogParamsAt reads r through its fields.
func UtilLogParamsAt(r Ref[UtilLogParams]) UtilLogParamsRef { return UtilLogParamsRef{r} }

func (r UtilLogParamsRef) Data() Ref[any] { return Child[any](r.Ref, "data") }

func (r UtilLogParamsRef) Level() Ref[int] { return Child[int](r.Ref, "level") }

func (r UtilLogParamsRef) Source() Ref[any] { return Child[any](r.Ref, "source") }

// UtilLogReturns is what UtilLog returns.
type UtilLogReturns struct {
	ValOf[UtilLogReturns] `json:"-"`
}

// UtilLogReturnsRef reads a UtilLogReturns through its fields.
type UtilLogReturnsRef struct{ Ref[UtilLogReturns] }

// UtilLogReturnsAt reads r through its fields.
func UtilLogReturnsAt(r Ref[UtilLogReturns]) UtilLogReturnsRef { return UtilLogReturnsRef{r} }

// UtilLog is the action util.#Log of vela/util.
var UtilLog = NewAction[UtilLogParams, UtilLogReturns, UtilLogReturnsRef]("vela/util", "util.#Log", UtilLogReturnsAt)

// VelaconfigReadParams is what VelaconfigRead takes.
type VelaconfigReadParams struct {
	ValOf[VelaconfigReadParams] `json:"-"`
	// Name of the Config
	Name Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to vela-system.
	Namespace Val[string] `json:"namespace,omitzero"`
}

// VelaconfigReadParamsRef reads a VelaconfigReadParams through its fields.
type VelaconfigReadParamsRef struct{ Ref[VelaconfigReadParams] }

// VelaconfigReadParamsAt reads r through its fields.
func VelaconfigReadParamsAt(r Ref[VelaconfigReadParams]) VelaconfigReadParamsRef {
	return VelaconfigReadParamsRef{r}
}

func (r VelaconfigReadParamsRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r VelaconfigReadParamsRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// VelaconfigReadReturnsTemplate is generated.
type VelaconfigReadReturnsTemplate struct {
	ValOf[VelaconfigReadReturnsTemplate] `json:"-"`
	Name                                 Val[string] `json:"name,omitzero"`
	Namespace                            Val[string] `json:"namespace,omitzero"`
}

// VelaconfigReadReturnsTemplateRef reads a VelaconfigReadReturnsTemplate through its fields.
type VelaconfigReadReturnsTemplateRef struct {
	Ref[VelaconfigReadReturnsTemplate]
}

// VelaconfigReadReturnsTemplateAt reads r through its fields.
func VelaconfigReadReturnsTemplateAt(r Ref[VelaconfigReadReturnsTemplate]) VelaconfigReadReturnsTemplateRef {
	return VelaconfigReadReturnsTemplateRef{r}
}

func (r VelaconfigReadReturnsTemplateRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r VelaconfigReadReturnsTemplateRef) Namespace() Ref[string] {
	return Child[string](r.Ref, "namespace")
}

// VelaconfigReadReturns is what VelaconfigRead returns.
type VelaconfigReadReturns struct {
	ValOf[VelaconfigReadReturns] `json:"-"`
	// The properties the Config was created with
	Properties Val[map[string]any] `json:"properties,omitzero"`
	// The ConfigTemplate it was rendered from
	Template Val[VelaconfigReadReturnsTemplate] `json:"template,omitzero"`
	// Reference to the Secret the template's `output` rendered into
	Output Val[any] `json:"output,omitzero"`
	// References to the template's `outputs`, under the names it gave them
	Outputs Val[map[string]any] `json:"outputs,omitzero"`
}

// VelaconfigReadReturnsRef reads a VelaconfigReadReturns through its fields.
type VelaconfigReadReturnsRef struct{ Ref[VelaconfigReadReturns] }

// VelaconfigReadReturnsAt reads r through its fields.
func VelaconfigReadReturnsAt(r Ref[VelaconfigReadReturns]) VelaconfigReadReturnsRef {
	return VelaconfigReadReturnsRef{r}
}

func (r VelaconfigReadReturnsRef) Properties() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "properties")
}

func (r VelaconfigReadReturnsRef) Template() VelaconfigReadReturnsTemplateRef {
	return VelaconfigReadReturnsTemplateAt(Child[VelaconfigReadReturnsTemplate](r.Ref, "template"))
}

func (r VelaconfigReadReturnsRef) Output() Ref[any] { return Child[any](r.Ref, "output") }

func (r VelaconfigReadReturnsRef) Outputs() Ref[map[string]any] {
	return Child[map[string]any](r.Ref, "outputs")
}

// VelaconfigRead is the action velaconfig.#Read of vela/velaconfig.
var VelaconfigRead = NewAction[VelaconfigReadParams, VelaconfigReadReturns, VelaconfigReadReturnsRef]("vela/velaconfig", "velaconfig.#Read", VelaconfigReadReturnsAt)

// ApplicationSummary is the definition application.#Summary of vela/application.
var ApplicationSummary = NewPackageSchema("vela/application", "application.#Summary")

// ApplicationStep is the definition application.#Step of vela/application.
var ApplicationStep = NewPackageSchema("vela/application", "application.#Step")

// BuiltinSteps is the definition builtin.#Steps of vela/builtin.
var BuiltinSteps = NewPackageSchema("vela/builtin", "builtin.#Steps")

// ClusterCluster is the definition cluster.#Cluster of vela/cluster.
var ClusterCluster = NewPackageSchema("vela/cluster", "cluster.#Cluster")

// CompositionSecretData is the definition composition.#SecretData of vela/composition.
var CompositionSecretData = NewPackageSchema("vela/composition", "composition.#SecretData")

// CompositionResource is the definition composition.#Resource of vela/composition.
var CompositionResource = NewPackageSchema("vela/composition", "composition.#Resource")

// CompositionObserve is the definition composition.#Observe of vela/composition.
var CompositionObserve = NewPackageSchema("vela/composition", "composition.#Observe")

// CompositionRemove is the definition composition.#Remove of vela/composition.
var CompositionRemove = NewPackageSchema("vela/composition", "composition.#Remove")

// ConfigSummary is the definition config.#Summary of vela/config.
var ConfigSummary = NewPackageSchema("vela/config", "config.#Summary")

// ConfigTemplateSummary is the definition config.#TemplateSummary of vela/config.
var ConfigTemplateSummary = NewPackageSchema("vela/config", "config.#TemplateSummary")

// ConfigObjectRef is the definition config.#ObjectRef of vela/config.
var ConfigObjectRef = NewPackageSchema("vela/config", "config.#ObjectRef")

// DefinitionParameter is the definition definition.#Parameter of vela/definition.
var DefinitionParameter = NewPackageSchema("vela/definition", "definition.#Parameter")

// DefinitionHTTPGet is the definition definition.#HTTPGet of vela/definition.
var DefinitionHTTPGet = NewPackageSchema("vela/definition", "definition.#HTTPGet")

// DefinitionWholeParameter is the definition definition.#WholeParameter of vela/definition.
var DefinitionWholeParameter = NewPackageSchema("vela/definition", "definition.#WholeParameter")

// DefinitionParams is the definition definition.#Params of vela/definition.
var DefinitionParams = NewPackageSchema("vela/definition", "definition.#Params")

// DefinitionResource is the definition definition.#Resource of vela/definition.
var DefinitionResource = NewPackageSchema("vela/definition", "definition.#Resource")

// DefinitionOutput is the definition definition.#Output of vela/definition.
var DefinitionOutput = NewPackageSchema("vela/definition", "definition.#Output")

// DefinitionOutputs is the definition definition.#Outputs of vela/definition.
var DefinitionOutputs = NewPackageSchema("vela/definition", "definition.#Outputs")

// DefinitionWorkload is the definition definition.#Workload of vela/definition.
var DefinitionWorkload = NewPackageSchema("vela/definition", "definition.#Workload")

// DefinitionRequirements is the definition definition.#Requirements of vela/definition.
var DefinitionRequirements = NewPackageSchema("vela/definition", "definition.#Requirements")

// DefinitionStatus is the definition definition.#Status of vela/definition.
var DefinitionStatus = NewPackageSchema("vela/definition", "definition.#Status")

// DefinitionProgram is the definition definition.#Program of vela/definition.
var DefinitionProgram = NewPackageSchema("vela/definition", "definition.#Program")

// DefinitionContext is the definition definition.#Context of vela/definition.
var DefinitionContext = NewPackageSchema("vela/definition", "definition.#Context")

// DefinitionBase is the definition definition.#Base of vela/definition.
var DefinitionBase = NewPackageSchema("vela/definition", "definition.#Base")

// DefinitionCommon is the definition definition.#Common of vela/definition.
var DefinitionCommon = NewPackageSchema("vela/definition", "definition.#Common")

// DefinitionComponent is the definition definition.#Component of vela/definition.
var DefinitionComponent = NewPackageSchema("vela/definition", "definition.#Component")

// DefinitionTrait is the definition definition.#Trait of vela/definition.
var DefinitionTrait = NewPackageSchema("vela/definition", "definition.#Trait")

// DefinitionPolicy is the definition definition.#Policy of vela/definition.
var DefinitionPolicy = NewPackageSchema("vela/definition", "definition.#Policy")

// DefinitionWorkflowStep is the definition definition.#WorkflowStep of vela/definition.
var DefinitionWorkflowStep = NewPackageSchema("vela/definition", "definition.#WorkflowStep")

// DefinitionStorage is the definition definition.#Storage of vela/definition.
var DefinitionStorage = NewPackageSchema("vela/definition", "definition.#Storage")

// DefinitionTrigger is the definition definition.#Trigger of vela/definition.
var DefinitionTrigger = NewPackageSchema("vela/definition", "definition.#Trigger")

// DefinitionTriggerAction is the definition definition.#TriggerAction of vela/definition.
var DefinitionTriggerAction = NewPackageSchema("vela/definition", "definition.#TriggerAction")

// DefinitionSource is the definition definition.#Source of vela/definition.
var DefinitionSource = NewPackageSchema("vela/definition", "definition.#Source")

// FleetCluster is the definition fleet.#Cluster of vela/fleet.
var FleetCluster = NewPackageSchema("vela/fleet", "fleet.#Cluster")

// FleetRolloutClusters is the definition fleet.#RolloutClusters of vela/fleet.
var FleetRolloutClusters = NewPackageSchema("vela/fleet", "fleet.#RolloutClusters")

// FleetRollout is the definition fleet.#Rollout of vela/fleet.
var FleetRollout = NewPackageSchema("vela/fleet", "fleet.#Rollout")

// FleetPool is the definition fleet.#Pool of vela/fleet.
var FleetPool = NewPackageSchema("vela/fleet", "fleet.#Pool")

// HttpHTTPGet is the definition http.#HTTPGet of vela/http.
var HttpHTTPGet = NewPackageSchema("vela/http", "http.#HTTPGet")

// HttpHTTPPost is the definition http.#HTTPPost of vela/http.
var HttpHTTPPost = NewPackageSchema("vela/http", "http.#HTTPPost")

// HttpHTTPPut is the definition http.#HTTPPut of vela/http.
var HttpHTTPPut = NewPackageSchema("vela/http", "http.#HTTPPut")

// HttpHTTPDelete is the definition http.#HTTPDelete of vela/http.
var HttpHTTPDelete = NewPackageSchema("vela/http", "http.#HTTPDelete")

// K8sAWSElasticBlockStoreVolumeSource is the definition k8s.#AWSElasticBlockStoreVolumeSource of vela/k8s.
var K8sAWSElasticBlockStoreVolumeSource = NewPackageSchema("vela/k8s", "k8s.#AWSElasticBlockStoreVolumeSource")

// K8sAffinity is the definition k8s.#Affinity of vela/k8s.
var K8sAffinity = NewPackageSchema("vela/k8s", "k8s.#Affinity")

// K8sAppArmorProfile is the definition k8s.#AppArmorProfile of vela/k8s.
var K8sAppArmorProfile = NewPackageSchema("vela/k8s", "k8s.#AppArmorProfile")

// K8sAzureDiskVolumeSource is the definition k8s.#AzureDiskVolumeSource of vela/k8s.
var K8sAzureDiskVolumeSource = NewPackageSchema("vela/k8s", "k8s.#AzureDiskVolumeSource")

// K8sAzureFileVolumeSource is the definition k8s.#AzureFileVolumeSource of vela/k8s.
var K8sAzureFileVolumeSource = NewPackageSchema("vela/k8s", "k8s.#AzureFileVolumeSource")

// K8sCSIVolumeSource is the definition k8s.#CSIVolumeSource of vela/k8s.
var K8sCSIVolumeSource = NewPackageSchema("vela/k8s", "k8s.#CSIVolumeSource")

// K8sCapabilities is the definition k8s.#Capabilities of vela/k8s.
var K8sCapabilities = NewPackageSchema("vela/k8s", "k8s.#Capabilities")

// K8sCephFSVolumeSource is the definition k8s.#CephFSVolumeSource of vela/k8s.
var K8sCephFSVolumeSource = NewPackageSchema("vela/k8s", "k8s.#CephFSVolumeSource")

// K8sCinderVolumeSource is the definition k8s.#CinderVolumeSource of vela/k8s.
var K8sCinderVolumeSource = NewPackageSchema("vela/k8s", "k8s.#CinderVolumeSource")

// K8sClientIPConfig is the definition k8s.#ClientIPConfig of vela/k8s.
var K8sClientIPConfig = NewPackageSchema("vela/k8s", "k8s.#ClientIPConfig")

// K8sClusterTrustBundleProjection is the definition k8s.#ClusterTrustBundleProjection of vela/k8s.
var K8sClusterTrustBundleProjection = NewPackageSchema("vela/k8s", "k8s.#ClusterTrustBundleProjection")

// K8sCondition is the definition k8s.#Condition of vela/k8s.
var K8sCondition = NewPackageSchema("vela/k8s", "k8s.#Condition")

// K8sConfigMap is the definition k8s.#ConfigMap of vela/k8s.
var K8sConfigMap = NewPackageSchema("vela/k8s", "k8s.#ConfigMap")

// K8sConfigMapEnvSource is the definition k8s.#ConfigMapEnvSource of vela/k8s.
var K8sConfigMapEnvSource = NewPackageSchema("vela/k8s", "k8s.#ConfigMapEnvSource")

// K8sConfigMapKeySelector is the definition k8s.#ConfigMapKeySelector of vela/k8s.
var K8sConfigMapKeySelector = NewPackageSchema("vela/k8s", "k8s.#ConfigMapKeySelector")

// K8sConfigMapProjection is the definition k8s.#ConfigMapProjection of vela/k8s.
var K8sConfigMapProjection = NewPackageSchema("vela/k8s", "k8s.#ConfigMapProjection")

// K8sConfigMapVolumeSource is the definition k8s.#ConfigMapVolumeSource of vela/k8s.
var K8sConfigMapVolumeSource = NewPackageSchema("vela/k8s", "k8s.#ConfigMapVolumeSource")

// K8sContainer is the definition k8s.#Container of vela/k8s.
var K8sContainer = NewPackageSchema("vela/k8s", "k8s.#Container")

// K8sContainerExtendedResourceRequest is the definition k8s.#ContainerExtendedResourceRequest of vela/k8s.
var K8sContainerExtendedResourceRequest = NewPackageSchema("vela/k8s", "k8s.#ContainerExtendedResourceRequest")

// K8sContainerPort is the definition k8s.#ContainerPort of vela/k8s.
var K8sContainerPort = NewPackageSchema("vela/k8s", "k8s.#ContainerPort")

// K8sContainerResizePolicy is the definition k8s.#ContainerResizePolicy of vela/k8s.
var K8sContainerResizePolicy = NewPackageSchema("vela/k8s", "k8s.#ContainerResizePolicy")

// K8sContainerResourceMetricSource is the definition k8s.#ContainerResourceMetricSource of vela/k8s.
var K8sContainerResourceMetricSource = NewPackageSchema("vela/k8s", "k8s.#ContainerResourceMetricSource")

// K8sContainerResourceMetricStatus is the definition k8s.#ContainerResourceMetricStatus of vela/k8s.
var K8sContainerResourceMetricStatus = NewPackageSchema("vela/k8s", "k8s.#ContainerResourceMetricStatus")

// K8sContainerRestartRule is the definition k8s.#ContainerRestartRule of vela/k8s.
var K8sContainerRestartRule = NewPackageSchema("vela/k8s", "k8s.#ContainerRestartRule")

// K8sContainerRestartRuleOnExitCodes is the definition k8s.#ContainerRestartRuleOnExitCodes of vela/k8s.
var K8sContainerRestartRuleOnExitCodes = NewPackageSchema("vela/k8s", "k8s.#ContainerRestartRuleOnExitCodes")

// K8sContainerState is the definition k8s.#ContainerState of vela/k8s.
var K8sContainerState = NewPackageSchema("vela/k8s", "k8s.#ContainerState")

// K8sContainerStateRunning is the definition k8s.#ContainerStateRunning of vela/k8s.
var K8sContainerStateRunning = NewPackageSchema("vela/k8s", "k8s.#ContainerStateRunning")

// K8sContainerStateTerminated is the definition k8s.#ContainerStateTerminated of vela/k8s.
var K8sContainerStateTerminated = NewPackageSchema("vela/k8s", "k8s.#ContainerStateTerminated")

// K8sContainerStateWaiting is the definition k8s.#ContainerStateWaiting of vela/k8s.
var K8sContainerStateWaiting = NewPackageSchema("vela/k8s", "k8s.#ContainerStateWaiting")

// K8sContainerStatus is the definition k8s.#ContainerStatus of vela/k8s.
var K8sContainerStatus = NewPackageSchema("vela/k8s", "k8s.#ContainerStatus")

// K8sContainerUser is the definition k8s.#ContainerUser of vela/k8s.
var K8sContainerUser = NewPackageSchema("vela/k8s", "k8s.#ContainerUser")

// K8sCronJob is the definition k8s.#CronJob of vela/k8s.
var K8sCronJob = NewPackageSchema("vela/k8s", "k8s.#CronJob")

// K8sCronJobSpec is the definition k8s.#CronJobSpec of vela/k8s.
var K8sCronJobSpec = NewPackageSchema("vela/k8s", "k8s.#CronJobSpec")

// K8sCronJobStatus is the definition k8s.#CronJobStatus of vela/k8s.
var K8sCronJobStatus = NewPackageSchema("vela/k8s", "k8s.#CronJobStatus")

// K8sCrossVersionObjectReference is the definition k8s.#CrossVersionObjectReference of vela/k8s.
var K8sCrossVersionObjectReference = NewPackageSchema("vela/k8s", "k8s.#CrossVersionObjectReference")

// K8sDaemonSet is the definition k8s.#DaemonSet of vela/k8s.
var K8sDaemonSet = NewPackageSchema("vela/k8s", "k8s.#DaemonSet")

// K8sDaemonSetCondition is the definition k8s.#DaemonSetCondition of vela/k8s.
var K8sDaemonSetCondition = NewPackageSchema("vela/k8s", "k8s.#DaemonSetCondition")

// K8sDaemonSetSpec is the definition k8s.#DaemonSetSpec of vela/k8s.
var K8sDaemonSetSpec = NewPackageSchema("vela/k8s", "k8s.#DaemonSetSpec")

// K8sDaemonSetStatus is the definition k8s.#DaemonSetStatus of vela/k8s.
var K8sDaemonSetStatus = NewPackageSchema("vela/k8s", "k8s.#DaemonSetStatus")

// K8sDaemonSetUpdateStrategy is the definition k8s.#DaemonSetUpdateStrategy of vela/k8s.
var K8sDaemonSetUpdateStrategy = NewPackageSchema("vela/k8s", "k8s.#DaemonSetUpdateStrategy")

// K8sDeployment is the definition k8s.#Deployment of vela/k8s.
var K8sDeployment = NewPackageSchema("vela/k8s", "k8s.#Deployment")

// K8sDeploymentCondition is the definition k8s.#DeploymentCondition of vela/k8s.
var K8sDeploymentCondition = NewPackageSchema("vela/k8s", "k8s.#DeploymentCondition")

// K8sDeploymentSpec is the definition k8s.#DeploymentSpec of vela/k8s.
var K8sDeploymentSpec = NewPackageSchema("vela/k8s", "k8s.#DeploymentSpec")

// K8sDeploymentStatus is the definition k8s.#DeploymentStatus of vela/k8s.
var K8sDeploymentStatus = NewPackageSchema("vela/k8s", "k8s.#DeploymentStatus")

// K8sDeploymentStrategy is the definition k8s.#DeploymentStrategy of vela/k8s.
var K8sDeploymentStrategy = NewPackageSchema("vela/k8s", "k8s.#DeploymentStrategy")

// K8sDownwardAPIProjection is the definition k8s.#DownwardAPIProjection of vela/k8s.
var K8sDownwardAPIProjection = NewPackageSchema("vela/k8s", "k8s.#DownwardAPIProjection")

// K8sDownwardAPIVolumeFile is the definition k8s.#DownwardAPIVolumeFile of vela/k8s.
var K8sDownwardAPIVolumeFile = NewPackageSchema("vela/k8s", "k8s.#DownwardAPIVolumeFile")

// K8sDownwardAPIVolumeSource is the definition k8s.#DownwardAPIVolumeSource of vela/k8s.
var K8sDownwardAPIVolumeSource = NewPackageSchema("vela/k8s", "k8s.#DownwardAPIVolumeSource")

// K8sEmptyDirVolumeSource is the definition k8s.#EmptyDirVolumeSource of vela/k8s.
var K8sEmptyDirVolumeSource = NewPackageSchema("vela/k8s", "k8s.#EmptyDirVolumeSource")

// K8sEnvFromSource is the definition k8s.#EnvFromSource of vela/k8s.
var K8sEnvFromSource = NewPackageSchema("vela/k8s", "k8s.#EnvFromSource")

// K8sEnvVar is the definition k8s.#EnvVar of vela/k8s.
var K8sEnvVar = NewPackageSchema("vela/k8s", "k8s.#EnvVar")

// K8sEnvVarSource is the definition k8s.#EnvVarSource of vela/k8s.
var K8sEnvVarSource = NewPackageSchema("vela/k8s", "k8s.#EnvVarSource")

// K8sEphemeralContainer is the definition k8s.#EphemeralContainer of vela/k8s.
var K8sEphemeralContainer = NewPackageSchema("vela/k8s", "k8s.#EphemeralContainer")

// K8sEphemeralContainerCommon is the definition k8s.#EphemeralContainerCommon of vela/k8s.
var K8sEphemeralContainerCommon = NewPackageSchema("vela/k8s", "k8s.#EphemeralContainerCommon")

// K8sEphemeralVolumeSource is the definition k8s.#EphemeralVolumeSource of vela/k8s.
var K8sEphemeralVolumeSource = NewPackageSchema("vela/k8s", "k8s.#EphemeralVolumeSource")

// K8sEvictionResponder is the definition k8s.#EvictionResponder of vela/k8s.
var K8sEvictionResponder = NewPackageSchema("vela/k8s", "k8s.#EvictionResponder")

// K8sExecAction is the definition k8s.#ExecAction of vela/k8s.
var K8sExecAction = NewPackageSchema("vela/k8s", "k8s.#ExecAction")

// K8sExternalMetricSource is the definition k8s.#ExternalMetricSource of vela/k8s.
var K8sExternalMetricSource = NewPackageSchema("vela/k8s", "k8s.#ExternalMetricSource")

// K8sExternalMetricStatus is the definition k8s.#ExternalMetricStatus of vela/k8s.
var K8sExternalMetricStatus = NewPackageSchema("vela/k8s", "k8s.#ExternalMetricStatus")

// K8sFCVolumeSource is the definition k8s.#FCVolumeSource of vela/k8s.
var K8sFCVolumeSource = NewPackageSchema("vela/k8s", "k8s.#FCVolumeSource")

// K8sFieldsV1 is the definition k8s.#FieldsV1 of vela/k8s.
var K8sFieldsV1 = NewPackageSchema("vela/k8s", "k8s.#FieldsV1")

// K8sFileKeySelector is the definition k8s.#FileKeySelector of vela/k8s.
var K8sFileKeySelector = NewPackageSchema("vela/k8s", "k8s.#FileKeySelector")

// K8sFlexVolumeSource is the definition k8s.#FlexVolumeSource of vela/k8s.
var K8sFlexVolumeSource = NewPackageSchema("vela/k8s", "k8s.#FlexVolumeSource")

// K8sFlockerVolumeSource is the definition k8s.#FlockerVolumeSource of vela/k8s.
var K8sFlockerVolumeSource = NewPackageSchema("vela/k8s", "k8s.#FlockerVolumeSource")

// K8sGCEPersistentDiskVolumeSource is the definition k8s.#GCEPersistentDiskVolumeSource of vela/k8s.
var K8sGCEPersistentDiskVolumeSource = NewPackageSchema("vela/k8s", "k8s.#GCEPersistentDiskVolumeSource")

// K8sGRPCAction is the definition k8s.#GRPCAction of vela/k8s.
var K8sGRPCAction = NewPackageSchema("vela/k8s", "k8s.#GRPCAction")

// K8sGitRepoVolumeSource is the definition k8s.#GitRepoVolumeSource of vela/k8s.
var K8sGitRepoVolumeSource = NewPackageSchema("vela/k8s", "k8s.#GitRepoVolumeSource")

// K8sGlusterfsVolumeSource is the definition k8s.#GlusterfsVolumeSource of vela/k8s.
var K8sGlusterfsVolumeSource = NewPackageSchema("vela/k8s", "k8s.#GlusterfsVolumeSource")

// K8sHPAScalingPolicy is the definition k8s.#HPAScalingPolicy of vela/k8s.
var K8sHPAScalingPolicy = NewPackageSchema("vela/k8s", "k8s.#HPAScalingPolicy")

// K8sHPAScalingRules is the definition k8s.#HPAScalingRules of vela/k8s.
var K8sHPAScalingRules = NewPackageSchema("vela/k8s", "k8s.#HPAScalingRules")

// K8sHTTPGetAction is the definition k8s.#HTTPGetAction of vela/k8s.
var K8sHTTPGetAction = NewPackageSchema("vela/k8s", "k8s.#HTTPGetAction")

// K8sHTTPHeader is the definition k8s.#HTTPHeader of vela/k8s.
var K8sHTTPHeader = NewPackageSchema("vela/k8s", "k8s.#HTTPHeader")

// K8sHTTPIngressPath is the definition k8s.#HTTPIngressPath of vela/k8s.
var K8sHTTPIngressPath = NewPackageSchema("vela/k8s", "k8s.#HTTPIngressPath")

// K8sHTTPIngressRuleValue is the definition k8s.#HTTPIngressRuleValue of vela/k8s.
var K8sHTTPIngressRuleValue = NewPackageSchema("vela/k8s", "k8s.#HTTPIngressRuleValue")

// K8sHorizontalPodAutoscaler is the definition k8s.#HorizontalPodAutoscaler of vela/k8s.
var K8sHorizontalPodAutoscaler = NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscaler")

// K8sHorizontalPodAutoscalerBehavior is the definition k8s.#HorizontalPodAutoscalerBehavior of vela/k8s.
var K8sHorizontalPodAutoscalerBehavior = NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerBehavior")

// K8sHorizontalPodAutoscalerCondition is the definition k8s.#HorizontalPodAutoscalerCondition of vela/k8s.
var K8sHorizontalPodAutoscalerCondition = NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerCondition")

// K8sHorizontalPodAutoscalerSpec is the definition k8s.#HorizontalPodAutoscalerSpec of vela/k8s.
var K8sHorizontalPodAutoscalerSpec = NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerSpec")

// K8sHorizontalPodAutoscalerStatus is the definition k8s.#HorizontalPodAutoscalerStatus of vela/k8s.
var K8sHorizontalPodAutoscalerStatus = NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerStatus")

// K8sHostAlias is the definition k8s.#HostAlias of vela/k8s.
var K8sHostAlias = NewPackageSchema("vela/k8s", "k8s.#HostAlias")

// K8sHostIP is the definition k8s.#HostIP of vela/k8s.
var K8sHostIP = NewPackageSchema("vela/k8s", "k8s.#HostIP")

// K8sHostPathVolumeSource is the definition k8s.#HostPathVolumeSource of vela/k8s.
var K8sHostPathVolumeSource = NewPackageSchema("vela/k8s", "k8s.#HostPathVolumeSource")

// K8sISCSIVolumeSource is the definition k8s.#ISCSIVolumeSource of vela/k8s.
var K8sISCSIVolumeSource = NewPackageSchema("vela/k8s", "k8s.#ISCSIVolumeSource")

// K8sImageVolumeSource is the definition k8s.#ImageVolumeSource of vela/k8s.
var K8sImageVolumeSource = NewPackageSchema("vela/k8s", "k8s.#ImageVolumeSource")

// K8sImageVolumeStatus is the definition k8s.#ImageVolumeStatus of vela/k8s.
var K8sImageVolumeStatus = NewPackageSchema("vela/k8s", "k8s.#ImageVolumeStatus")

// K8sIngress is the definition k8s.#Ingress of vela/k8s.
var K8sIngress = NewPackageSchema("vela/k8s", "k8s.#Ingress")

// K8sIngressBackend is the definition k8s.#IngressBackend of vela/k8s.
var K8sIngressBackend = NewPackageSchema("vela/k8s", "k8s.#IngressBackend")

// K8sIngressLoadBalancerIngress is the definition k8s.#IngressLoadBalancerIngress of vela/k8s.
var K8sIngressLoadBalancerIngress = NewPackageSchema("vela/k8s", "k8s.#IngressLoadBalancerIngress")

// K8sIngressLoadBalancerStatus is the definition k8s.#IngressLoadBalancerStatus of vela/k8s.
var K8sIngressLoadBalancerStatus = NewPackageSchema("vela/k8s", "k8s.#IngressLoadBalancerStatus")

// K8sIngressPortStatus is the definition k8s.#IngressPortStatus of vela/k8s.
var K8sIngressPortStatus = NewPackageSchema("vela/k8s", "k8s.#IngressPortStatus")

// K8sIngressRule is the definition k8s.#IngressRule of vela/k8s.
var K8sIngressRule = NewPackageSchema("vela/k8s", "k8s.#IngressRule")

// K8sIngressRuleValue is the definition k8s.#IngressRuleValue of vela/k8s.
var K8sIngressRuleValue = NewPackageSchema("vela/k8s", "k8s.#IngressRuleValue")

// K8sIngressServiceBackend is the definition k8s.#IngressServiceBackend of vela/k8s.
var K8sIngressServiceBackend = NewPackageSchema("vela/k8s", "k8s.#IngressServiceBackend")

// K8sIngressSpec is the definition k8s.#IngressSpec of vela/k8s.
var K8sIngressSpec = NewPackageSchema("vela/k8s", "k8s.#IngressSpec")

// K8sIngressStatus is the definition k8s.#IngressStatus of vela/k8s.
var K8sIngressStatus = NewPackageSchema("vela/k8s", "k8s.#IngressStatus")

// K8sIngressTLS is the definition k8s.#IngressTLS of vela/k8s.
var K8sIngressTLS = NewPackageSchema("vela/k8s", "k8s.#IngressTLS")

// K8sJob is the definition k8s.#Job of vela/k8s.
var K8sJob = NewPackageSchema("vela/k8s", "k8s.#Job")

// K8sJobCondition is the definition k8s.#JobCondition of vela/k8s.
var K8sJobCondition = NewPackageSchema("vela/k8s", "k8s.#JobCondition")

// K8sJobSchedulingConfiguration is the definition k8s.#JobSchedulingConfiguration of vela/k8s.
var K8sJobSchedulingConfiguration = NewPackageSchema("vela/k8s", "k8s.#JobSchedulingConfiguration")

// K8sJobSpec is the definition k8s.#JobSpec of vela/k8s.
var K8sJobSpec = NewPackageSchema("vela/k8s", "k8s.#JobSpec")

// K8sJobStatus is the definition k8s.#JobStatus of vela/k8s.
var K8sJobStatus = NewPackageSchema("vela/k8s", "k8s.#JobStatus")

// K8sJobTemplateSpec is the definition k8s.#JobTemplateSpec of vela/k8s.
var K8sJobTemplateSpec = NewPackageSchema("vela/k8s", "k8s.#JobTemplateSpec")

// K8sKeyToPath is the definition k8s.#KeyToPath of vela/k8s.
var K8sKeyToPath = NewPackageSchema("vela/k8s", "k8s.#KeyToPath")

// K8sLabelSelector is the definition k8s.#LabelSelector of vela/k8s.
var K8sLabelSelector = NewPackageSchema("vela/k8s", "k8s.#LabelSelector")

// K8sLabelSelectorRequirement is the definition k8s.#LabelSelectorRequirement of vela/k8s.
var K8sLabelSelectorRequirement = NewPackageSchema("vela/k8s", "k8s.#LabelSelectorRequirement")

// K8sLifecycle is the definition k8s.#Lifecycle of vela/k8s.
var K8sLifecycle = NewPackageSchema("vela/k8s", "k8s.#Lifecycle")

// K8sLifecycleHandler is the definition k8s.#LifecycleHandler of vela/k8s.
var K8sLifecycleHandler = NewPackageSchema("vela/k8s", "k8s.#LifecycleHandler")

// K8sLinuxContainerUser is the definition k8s.#LinuxContainerUser of vela/k8s.
var K8sLinuxContainerUser = NewPackageSchema("vela/k8s", "k8s.#LinuxContainerUser")

// K8sLoadBalancerIngress is the definition k8s.#LoadBalancerIngress of vela/k8s.
var K8sLoadBalancerIngress = NewPackageSchema("vela/k8s", "k8s.#LoadBalancerIngress")

// K8sLoadBalancerStatus is the definition k8s.#LoadBalancerStatus of vela/k8s.
var K8sLoadBalancerStatus = NewPackageSchema("vela/k8s", "k8s.#LoadBalancerStatus")

// K8sLocalObjectReference is the definition k8s.#LocalObjectReference of vela/k8s.
var K8sLocalObjectReference = NewPackageSchema("vela/k8s", "k8s.#LocalObjectReference")

// K8sManagedFieldsEntry is the definition k8s.#ManagedFieldsEntry of vela/k8s.
var K8sManagedFieldsEntry = NewPackageSchema("vela/k8s", "k8s.#ManagedFieldsEntry")

// K8sMetricIdentifier is the definition k8s.#MetricIdentifier of vela/k8s.
var K8sMetricIdentifier = NewPackageSchema("vela/k8s", "k8s.#MetricIdentifier")

// K8sMetricSpec is the definition k8s.#MetricSpec of vela/k8s.
var K8sMetricSpec = NewPackageSchema("vela/k8s", "k8s.#MetricSpec")

// K8sMetricStatus is the definition k8s.#MetricStatus of vela/k8s.
var K8sMetricStatus = NewPackageSchema("vela/k8s", "k8s.#MetricStatus")

// K8sMetricTarget is the definition k8s.#MetricTarget of vela/k8s.
var K8sMetricTarget = NewPackageSchema("vela/k8s", "k8s.#MetricTarget")

// K8sMetricValueStatus is the definition k8s.#MetricValueStatus of vela/k8s.
var K8sMetricValueStatus = NewPackageSchema("vela/k8s", "k8s.#MetricValueStatus")

// K8sModifyVolumeStatus is the definition k8s.#ModifyVolumeStatus of vela/k8s.
var K8sModifyVolumeStatus = NewPackageSchema("vela/k8s", "k8s.#ModifyVolumeStatus")

// K8sNFSVolumeSource is the definition k8s.#NFSVolumeSource of vela/k8s.
var K8sNFSVolumeSource = NewPackageSchema("vela/k8s", "k8s.#NFSVolumeSource")

// K8sNodeAffinity is the definition k8s.#NodeAffinity of vela/k8s.
var K8sNodeAffinity = NewPackageSchema("vela/k8s", "k8s.#NodeAffinity")

// K8sNodeAllocatableMappedResources is the definition k8s.#NodeAllocatableMappedResources of vela/k8s.
var K8sNodeAllocatableMappedResources = NewPackageSchema("vela/k8s", "k8s.#NodeAllocatableMappedResources")

// K8sNodeAllocatableOverheadResources is the definition k8s.#NodeAllocatableOverheadResources of vela/k8s.
var K8sNodeAllocatableOverheadResources = NewPackageSchema("vela/k8s", "k8s.#NodeAllocatableOverheadResources")

// K8sNodeAllocatableResourceClaimStatus is the definition k8s.#NodeAllocatableResourceClaimStatus of vela/k8s.
var K8sNodeAllocatableResourceClaimStatus = NewPackageSchema("vela/k8s", "k8s.#NodeAllocatableResourceClaimStatus")

// K8sNodeSelector is the definition k8s.#NodeSelector of vela/k8s.
var K8sNodeSelector = NewPackageSchema("vela/k8s", "k8s.#NodeSelector")

// K8sNodeSelectorRequirement is the definition k8s.#NodeSelectorRequirement of vela/k8s.
var K8sNodeSelectorRequirement = NewPackageSchema("vela/k8s", "k8s.#NodeSelectorRequirement")

// K8sNodeSelectorTerm is the definition k8s.#NodeSelectorTerm of vela/k8s.
var K8sNodeSelectorTerm = NewPackageSchema("vela/k8s", "k8s.#NodeSelectorTerm")

// K8sObjectFieldSelector is the definition k8s.#ObjectFieldSelector of vela/k8s.
var K8sObjectFieldSelector = NewPackageSchema("vela/k8s", "k8s.#ObjectFieldSelector")

// K8sObjectMeta is the definition k8s.#ObjectMeta of vela/k8s.
var K8sObjectMeta = NewPackageSchema("vela/k8s", "k8s.#ObjectMeta")

// K8sObjectMetricSource is the definition k8s.#ObjectMetricSource of vela/k8s.
var K8sObjectMetricSource = NewPackageSchema("vela/k8s", "k8s.#ObjectMetricSource")

// K8sObjectMetricStatus is the definition k8s.#ObjectMetricStatus of vela/k8s.
var K8sObjectMetricStatus = NewPackageSchema("vela/k8s", "k8s.#ObjectMetricStatus")

// K8sObjectReference is the definition k8s.#ObjectReference of vela/k8s.
var K8sObjectReference = NewPackageSchema("vela/k8s", "k8s.#ObjectReference")

// K8sOwnerReference is the definition k8s.#OwnerReference of vela/k8s.
var K8sOwnerReference = NewPackageSchema("vela/k8s", "k8s.#OwnerReference")

// K8sPersistentVolumeClaim is the definition k8s.#PersistentVolumeClaim of vela/k8s.
var K8sPersistentVolumeClaim = NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaim")

// K8sPersistentVolumeClaimCondition is the definition k8s.#PersistentVolumeClaimCondition of vela/k8s.
var K8sPersistentVolumeClaimCondition = NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimCondition")

// K8sPersistentVolumeClaimSpec is the definition k8s.#PersistentVolumeClaimSpec of vela/k8s.
var K8sPersistentVolumeClaimSpec = NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimSpec")

// K8sPersistentVolumeClaimStatus is the definition k8s.#PersistentVolumeClaimStatus of vela/k8s.
var K8sPersistentVolumeClaimStatus = NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimStatus")

// K8sPersistentVolumeClaimTemplate is the definition k8s.#PersistentVolumeClaimTemplate of vela/k8s.
var K8sPersistentVolumeClaimTemplate = NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimTemplate")

// K8sPersistentVolumeClaimVolumeSource is the definition k8s.#PersistentVolumeClaimVolumeSource of vela/k8s.
var K8sPersistentVolumeClaimVolumeSource = NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimVolumeSource")

// K8sPhotonPersistentDiskVolumeSource is the definition k8s.#PhotonPersistentDiskVolumeSource of vela/k8s.
var K8sPhotonPersistentDiskVolumeSource = NewPackageSchema("vela/k8s", "k8s.#PhotonPersistentDiskVolumeSource")

// K8sPod is the definition k8s.#Pod of vela/k8s.
var K8sPod = NewPackageSchema("vela/k8s", "k8s.#Pod")

// K8sPodAffinity is the definition k8s.#PodAffinity of vela/k8s.
var K8sPodAffinity = NewPackageSchema("vela/k8s", "k8s.#PodAffinity")

// K8sPodAffinityTerm is the definition k8s.#PodAffinityTerm of vela/k8s.
var K8sPodAffinityTerm = NewPackageSchema("vela/k8s", "k8s.#PodAffinityTerm")

// K8sPodAntiAffinity is the definition k8s.#PodAntiAffinity of vela/k8s.
var K8sPodAntiAffinity = NewPackageSchema("vela/k8s", "k8s.#PodAntiAffinity")

// K8sPodCertificateProjection is the definition k8s.#PodCertificateProjection of vela/k8s.
var K8sPodCertificateProjection = NewPackageSchema("vela/k8s", "k8s.#PodCertificateProjection")

// K8sPodCondition is the definition k8s.#PodCondition of vela/k8s.
var K8sPodCondition = NewPackageSchema("vela/k8s", "k8s.#PodCondition")

// K8sPodDNSConfig is the definition k8s.#PodDNSConfig of vela/k8s.
var K8sPodDNSConfig = NewPackageSchema("vela/k8s", "k8s.#PodDNSConfig")

// K8sPodDNSConfigOption is the definition k8s.#PodDNSConfigOption of vela/k8s.
var K8sPodDNSConfigOption = NewPackageSchema("vela/k8s", "k8s.#PodDNSConfigOption")

// K8sPodExtendedResourceClaimStatus is the definition k8s.#PodExtendedResourceClaimStatus of vela/k8s.
var K8sPodExtendedResourceClaimStatus = NewPackageSchema("vela/k8s", "k8s.#PodExtendedResourceClaimStatus")

// K8sPodFailurePolicy is the definition k8s.#PodFailurePolicy of vela/k8s.
var K8sPodFailurePolicy = NewPackageSchema("vela/k8s", "k8s.#PodFailurePolicy")

// K8sPodFailurePolicyOnExitCodesRequirement is the definition k8s.#PodFailurePolicyOnExitCodesRequirement of vela/k8s.
var K8sPodFailurePolicyOnExitCodesRequirement = NewPackageSchema("vela/k8s", "k8s.#PodFailurePolicyOnExitCodesRequirement")

// K8sPodFailurePolicyOnPodConditionsPattern is the definition k8s.#PodFailurePolicyOnPodConditionsPattern of vela/k8s.
var K8sPodFailurePolicyOnPodConditionsPattern = NewPackageSchema("vela/k8s", "k8s.#PodFailurePolicyOnPodConditionsPattern")

// K8sPodFailurePolicyRule is the definition k8s.#PodFailurePolicyRule of vela/k8s.
var K8sPodFailurePolicyRule = NewPackageSchema("vela/k8s", "k8s.#PodFailurePolicyRule")

// K8sPodIP is the definition k8s.#PodIP of vela/k8s.
var K8sPodIP = NewPackageSchema("vela/k8s", "k8s.#PodIP")

// K8sPodOS is the definition k8s.#PodOS of vela/k8s.
var K8sPodOS = NewPackageSchema("vela/k8s", "k8s.#PodOS")

// K8sPodReadinessGate is the definition k8s.#PodReadinessGate of vela/k8s.
var K8sPodReadinessGate = NewPackageSchema("vela/k8s", "k8s.#PodReadinessGate")

// K8sPodResourceClaim is the definition k8s.#PodResourceClaim of vela/k8s.
var K8sPodResourceClaim = NewPackageSchema("vela/k8s", "k8s.#PodResourceClaim")

// K8sPodResourceClaimStatus is the definition k8s.#PodResourceClaimStatus of vela/k8s.
var K8sPodResourceClaimStatus = NewPackageSchema("vela/k8s", "k8s.#PodResourceClaimStatus")

// K8sPodSchedulingGate is the definition k8s.#PodSchedulingGate of vela/k8s.
var K8sPodSchedulingGate = NewPackageSchema("vela/k8s", "k8s.#PodSchedulingGate")

// K8sPodSchedulingGroup is the definition k8s.#PodSchedulingGroup of vela/k8s.
var K8sPodSchedulingGroup = NewPackageSchema("vela/k8s", "k8s.#PodSchedulingGroup")

// K8sPodSecurityContext is the definition k8s.#PodSecurityContext of vela/k8s.
var K8sPodSecurityContext = NewPackageSchema("vela/k8s", "k8s.#PodSecurityContext")

// K8sPodSpec is the definition k8s.#PodSpec of vela/k8s.
var K8sPodSpec = NewPackageSchema("vela/k8s", "k8s.#PodSpec")

// K8sPodStatus is the definition k8s.#PodStatus of vela/k8s.
var K8sPodStatus = NewPackageSchema("vela/k8s", "k8s.#PodStatus")

// K8sPodTemplateSpec is the definition k8s.#PodTemplateSpec of vela/k8s.
var K8sPodTemplateSpec = NewPackageSchema("vela/k8s", "k8s.#PodTemplateSpec")

// K8sPodVolumeHealth is the definition k8s.#PodVolumeHealth of vela/k8s.
var K8sPodVolumeHealth = NewPackageSchema("vela/k8s", "k8s.#PodVolumeHealth")

// K8sPodsMetricSource is the definition k8s.#PodsMetricSource of vela/k8s.
var K8sPodsMetricSource = NewPackageSchema("vela/k8s", "k8s.#PodsMetricSource")

// K8sPodsMetricStatus is the definition k8s.#PodsMetricStatus of vela/k8s.
var K8sPodsMetricStatus = NewPackageSchema("vela/k8s", "k8s.#PodsMetricStatus")

// K8sPortStatus is the definition k8s.#PortStatus of vela/k8s.
var K8sPortStatus = NewPackageSchema("vela/k8s", "k8s.#PortStatus")

// K8sPortworxVolumeSource is the definition k8s.#PortworxVolumeSource of vela/k8s.
var K8sPortworxVolumeSource = NewPackageSchema("vela/k8s", "k8s.#PortworxVolumeSource")

// K8sPreferredSchedulingTerm is the definition k8s.#PreferredSchedulingTerm of vela/k8s.
var K8sPreferredSchedulingTerm = NewPackageSchema("vela/k8s", "k8s.#PreferredSchedulingTerm")

// K8sProbe is the definition k8s.#Probe of vela/k8s.
var K8sProbe = NewPackageSchema("vela/k8s", "k8s.#Probe")

// K8sProbeHandler is the definition k8s.#ProbeHandler of vela/k8s.
var K8sProbeHandler = NewPackageSchema("vela/k8s", "k8s.#ProbeHandler")

// K8sProjectedVolumeSource is the definition k8s.#ProjectedVolumeSource of vela/k8s.
var K8sProjectedVolumeSource = NewPackageSchema("vela/k8s", "k8s.#ProjectedVolumeSource")

// K8sQuobyteVolumeSource is the definition k8s.#QuobyteVolumeSource of vela/k8s.
var K8sQuobyteVolumeSource = NewPackageSchema("vela/k8s", "k8s.#QuobyteVolumeSource")

// K8sRBDVolumeSource is the definition k8s.#RBDVolumeSource of vela/k8s.
var K8sRBDVolumeSource = NewPackageSchema("vela/k8s", "k8s.#RBDVolumeSource")

// K8sResourceClaim is the definition k8s.#ResourceClaim of vela/k8s.
var K8sResourceClaim = NewPackageSchema("vela/k8s", "k8s.#ResourceClaim")

// K8sResourceFieldSelector is the definition k8s.#ResourceFieldSelector of vela/k8s.
var K8sResourceFieldSelector = NewPackageSchema("vela/k8s", "k8s.#ResourceFieldSelector")

// K8sResourceHealth is the definition k8s.#ResourceHealth of vela/k8s.
var K8sResourceHealth = NewPackageSchema("vela/k8s", "k8s.#ResourceHealth")

// K8sResourceMetricSource is the definition k8s.#ResourceMetricSource of vela/k8s.
var K8sResourceMetricSource = NewPackageSchema("vela/k8s", "k8s.#ResourceMetricSource")

// K8sResourceMetricStatus is the definition k8s.#ResourceMetricStatus of vela/k8s.
var K8sResourceMetricStatus = NewPackageSchema("vela/k8s", "k8s.#ResourceMetricStatus")

// K8sResourceRequirements is the definition k8s.#ResourceRequirements of vela/k8s.
var K8sResourceRequirements = NewPackageSchema("vela/k8s", "k8s.#ResourceRequirements")

// K8sResourceStatus is the definition k8s.#ResourceStatus of vela/k8s.
var K8sResourceStatus = NewPackageSchema("vela/k8s", "k8s.#ResourceStatus")

// K8sRollingUpdateDaemonSet is the definition k8s.#RollingUpdateDaemonSet of vela/k8s.
var K8sRollingUpdateDaemonSet = NewPackageSchema("vela/k8s", "k8s.#RollingUpdateDaemonSet")

// K8sRollingUpdateDeployment is the definition k8s.#RollingUpdateDeployment of vela/k8s.
var K8sRollingUpdateDeployment = NewPackageSchema("vela/k8s", "k8s.#RollingUpdateDeployment")

// K8sRollingUpdateStatefulSetStrategy is the definition k8s.#RollingUpdateStatefulSetStrategy of vela/k8s.
var K8sRollingUpdateStatefulSetStrategy = NewPackageSchema("vela/k8s", "k8s.#RollingUpdateStatefulSetStrategy")

// K8sSELinuxOptions is the definition k8s.#SELinuxOptions of vela/k8s.
var K8sSELinuxOptions = NewPackageSchema("vela/k8s", "k8s.#SELinuxOptions")

// K8sScaleIOVolumeSource is the definition k8s.#ScaleIOVolumeSource of vela/k8s.
var K8sScaleIOVolumeSource = NewPackageSchema("vela/k8s", "k8s.#ScaleIOVolumeSource")

// K8sSeccompProfile is the definition k8s.#SeccompProfile of vela/k8s.
var K8sSeccompProfile = NewPackageSchema("vela/k8s", "k8s.#SeccompProfile")

// K8sSecret is the definition k8s.#Secret of vela/k8s.
var K8sSecret = NewPackageSchema("vela/k8s", "k8s.#Secret")

// K8sSecretEnvSource is the definition k8s.#SecretEnvSource of vela/k8s.
var K8sSecretEnvSource = NewPackageSchema("vela/k8s", "k8s.#SecretEnvSource")

// K8sSecretKeySelector is the definition k8s.#SecretKeySelector of vela/k8s.
var K8sSecretKeySelector = NewPackageSchema("vela/k8s", "k8s.#SecretKeySelector")

// K8sSecretProjection is the definition k8s.#SecretProjection of vela/k8s.
var K8sSecretProjection = NewPackageSchema("vela/k8s", "k8s.#SecretProjection")

// K8sSecretVolumeSource is the definition k8s.#SecretVolumeSource of vela/k8s.
var K8sSecretVolumeSource = NewPackageSchema("vela/k8s", "k8s.#SecretVolumeSource")

// K8sSecurityContext is the definition k8s.#SecurityContext of vela/k8s.
var K8sSecurityContext = NewPackageSchema("vela/k8s", "k8s.#SecurityContext")

// K8sService is the definition k8s.#Service of vela/k8s.
var K8sService = NewPackageSchema("vela/k8s", "k8s.#Service")

// K8sServiceAccountTokenProjection is the definition k8s.#ServiceAccountTokenProjection of vela/k8s.
var K8sServiceAccountTokenProjection = NewPackageSchema("vela/k8s", "k8s.#ServiceAccountTokenProjection")

// K8sServiceBackendPort is the definition k8s.#ServiceBackendPort of vela/k8s.
var K8sServiceBackendPort = NewPackageSchema("vela/k8s", "k8s.#ServiceBackendPort")

// K8sServicePort is the definition k8s.#ServicePort of vela/k8s.
var K8sServicePort = NewPackageSchema("vela/k8s", "k8s.#ServicePort")

// K8sServiceSpec is the definition k8s.#ServiceSpec of vela/k8s.
var K8sServiceSpec = NewPackageSchema("vela/k8s", "k8s.#ServiceSpec")

// K8sServiceStatus is the definition k8s.#ServiceStatus of vela/k8s.
var K8sServiceStatus = NewPackageSchema("vela/k8s", "k8s.#ServiceStatus")

// K8sSessionAffinityConfig is the definition k8s.#SessionAffinityConfig of vela/k8s.
var K8sSessionAffinityConfig = NewPackageSchema("vela/k8s", "k8s.#SessionAffinityConfig")

// K8sSleepAction is the definition k8s.#SleepAction of vela/k8s.
var K8sSleepAction = NewPackageSchema("vela/k8s", "k8s.#SleepAction")

// K8sStatefulSet is the definition k8s.#StatefulSet of vela/k8s.
var K8sStatefulSet = NewPackageSchema("vela/k8s", "k8s.#StatefulSet")

// K8sStatefulSetCondition is the definition k8s.#StatefulSetCondition of vela/k8s.
var K8sStatefulSetCondition = NewPackageSchema("vela/k8s", "k8s.#StatefulSetCondition")

// K8sStatefulSetOrdinals is the definition k8s.#StatefulSetOrdinals of vela/k8s.
var K8sStatefulSetOrdinals = NewPackageSchema("vela/k8s", "k8s.#StatefulSetOrdinals")

// K8sStatefulSetPersistentVolumeClaimRetentionPolicy is the definition k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy of vela/k8s.
var K8sStatefulSetPersistentVolumeClaimRetentionPolicy = NewPackageSchema("vela/k8s", "k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy")

// K8sStatefulSetSpec is the definition k8s.#StatefulSetSpec of vela/k8s.
var K8sStatefulSetSpec = NewPackageSchema("vela/k8s", "k8s.#StatefulSetSpec")

// K8sStatefulSetStatus is the definition k8s.#StatefulSetStatus of vela/k8s.
var K8sStatefulSetStatus = NewPackageSchema("vela/k8s", "k8s.#StatefulSetStatus")

// K8sStatefulSetUpdateStrategy is the definition k8s.#StatefulSetUpdateStrategy of vela/k8s.
var K8sStatefulSetUpdateStrategy = NewPackageSchema("vela/k8s", "k8s.#StatefulSetUpdateStrategy")

// K8sStorageOSVolumeSource is the definition k8s.#StorageOSVolumeSource of vela/k8s.
var K8sStorageOSVolumeSource = NewPackageSchema("vela/k8s", "k8s.#StorageOSVolumeSource")

// K8sSuccessPolicy is the definition k8s.#SuccessPolicy of vela/k8s.
var K8sSuccessPolicy = NewPackageSchema("vela/k8s", "k8s.#SuccessPolicy")

// K8sSuccessPolicyRule is the definition k8s.#SuccessPolicyRule of vela/k8s.
var K8sSuccessPolicyRule = NewPackageSchema("vela/k8s", "k8s.#SuccessPolicyRule")

// K8sSysctl is the definition k8s.#Sysctl of vela/k8s.
var K8sSysctl = NewPackageSchema("vela/k8s", "k8s.#Sysctl")

// K8sTCPSocketAction is the definition k8s.#TCPSocketAction of vela/k8s.
var K8sTCPSocketAction = NewPackageSchema("vela/k8s", "k8s.#TCPSocketAction")

// K8sToleration is the definition k8s.#Toleration of vela/k8s.
var K8sToleration = NewPackageSchema("vela/k8s", "k8s.#Toleration")

// K8sTopologyConstraint is the definition k8s.#TopologyConstraint of vela/k8s.
var K8sTopologyConstraint = NewPackageSchema("vela/k8s", "k8s.#TopologyConstraint")

// K8sTopologySpreadConstraint is the definition k8s.#TopologySpreadConstraint of vela/k8s.
var K8sTopologySpreadConstraint = NewPackageSchema("vela/k8s", "k8s.#TopologySpreadConstraint")

// K8sTypeMeta is the definition k8s.#TypeMeta of vela/k8s.
var K8sTypeMeta = NewPackageSchema("vela/k8s", "k8s.#TypeMeta")

// K8sTypedLocalObjectReference is the definition k8s.#TypedLocalObjectReference of vela/k8s.
var K8sTypedLocalObjectReference = NewPackageSchema("vela/k8s", "k8s.#TypedLocalObjectReference")

// K8sTypedObjectReference is the definition k8s.#TypedObjectReference of vela/k8s.
var K8sTypedObjectReference = NewPackageSchema("vela/k8s", "k8s.#TypedObjectReference")

// K8sUncountedTerminatedPods is the definition k8s.#UncountedTerminatedPods of vela/k8s.
var K8sUncountedTerminatedPods = NewPackageSchema("vela/k8s", "k8s.#UncountedTerminatedPods")

// K8sVolume is the definition k8s.#Volume of vela/k8s.
var K8sVolume = NewPackageSchema("vela/k8s", "k8s.#Volume")

// K8sVolumeDevice is the definition k8s.#VolumeDevice of vela/k8s.
var K8sVolumeDevice = NewPackageSchema("vela/k8s", "k8s.#VolumeDevice")

// K8sVolumeHealthCondition is the definition k8s.#VolumeHealthCondition of vela/k8s.
var K8sVolumeHealthCondition = NewPackageSchema("vela/k8s", "k8s.#VolumeHealthCondition")

// K8sVolumeHealthStatus is the definition k8s.#VolumeHealthStatus of vela/k8s.
var K8sVolumeHealthStatus = NewPackageSchema("vela/k8s", "k8s.#VolumeHealthStatus")

// K8sVolumeMount is the definition k8s.#VolumeMount of vela/k8s.
var K8sVolumeMount = NewPackageSchema("vela/k8s", "k8s.#VolumeMount")

// K8sVolumeMountStatus is the definition k8s.#VolumeMountStatus of vela/k8s.
var K8sVolumeMountStatus = NewPackageSchema("vela/k8s", "k8s.#VolumeMountStatus")

// K8sVolumeProjection is the definition k8s.#VolumeProjection of vela/k8s.
var K8sVolumeProjection = NewPackageSchema("vela/k8s", "k8s.#VolumeProjection")

// K8sVolumeResourceRequirements is the definition k8s.#VolumeResourceRequirements of vela/k8s.
var K8sVolumeResourceRequirements = NewPackageSchema("vela/k8s", "k8s.#VolumeResourceRequirements")

// K8sVolumeSource is the definition k8s.#VolumeSource of vela/k8s.
var K8sVolumeSource = NewPackageSchema("vela/k8s", "k8s.#VolumeSource")

// K8sVolumeStatus is the definition k8s.#VolumeStatus of vela/k8s.
var K8sVolumeStatus = NewPackageSchema("vela/k8s", "k8s.#VolumeStatus")

// K8sVsphereVirtualDiskVolumeSource is the definition k8s.#VsphereVirtualDiskVolumeSource of vela/k8s.
var K8sVsphereVirtualDiskVolumeSource = NewPackageSchema("vela/k8s", "k8s.#VsphereVirtualDiskVolumeSource")

// K8sWeightedPodAffinityTerm is the definition k8s.#WeightedPodAffinityTerm of vela/k8s.
var K8sWeightedPodAffinityTerm = NewPackageSchema("vela/k8s", "k8s.#WeightedPodAffinityTerm")

// K8sWindowsSecurityContextOptions is the definition k8s.#WindowsSecurityContextOptions of vela/k8s.
var K8sWindowsSecurityContextOptions = NewPackageSchema("vela/k8s", "k8s.#WindowsSecurityContextOptions")

// K8sWorkloadPodGroupAllDisruptionMode is the definition k8s.#WorkloadPodGroupAllDisruptionMode of vela/k8s.
var K8sWorkloadPodGroupAllDisruptionMode = NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupAllDisruptionMode")

// K8sWorkloadPodGroupBasicSchedulingPolicy is the definition k8s.#WorkloadPodGroupBasicSchedulingPolicy of vela/k8s.
var K8sWorkloadPodGroupBasicSchedulingPolicy = NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupBasicSchedulingPolicy")

// K8sWorkloadPodGroupDisruptionMode is the definition k8s.#WorkloadPodGroupDisruptionMode of vela/k8s.
var K8sWorkloadPodGroupDisruptionMode = NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupDisruptionMode")

// K8sWorkloadPodGroupGangSchedulingPolicy is the definition k8s.#WorkloadPodGroupGangSchedulingPolicy of vela/k8s.
var K8sWorkloadPodGroupGangSchedulingPolicy = NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupGangSchedulingPolicy")

// K8sWorkloadPodGroupResourceClaim is the definition k8s.#WorkloadPodGroupResourceClaim of vela/k8s.
var K8sWorkloadPodGroupResourceClaim = NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupResourceClaim")

// K8sWorkloadPodGroupSchedulingConstraints is the definition k8s.#WorkloadPodGroupSchedulingConstraints of vela/k8s.
var K8sWorkloadPodGroupSchedulingConstraints = NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingConstraints")

// K8sWorkloadPodGroupSchedulingPolicy is the definition k8s.#WorkloadPodGroupSchedulingPolicy of vela/k8s.
var K8sWorkloadPodGroupSchedulingPolicy = NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingPolicy")

// K8sWorkloadPodGroupSingleDisruptionMode is the definition k8s.#WorkloadPodGroupSingleDisruptionMode of vela/k8s.
var K8sWorkloadPodGroupSingleDisruptionMode = NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupSingleDisruptionMode")

// OamApplyApplicationInParallel is the definition oam.#ApplyApplicationInParallel of vela/oam.
var OamApplyApplicationInParallel = NewPackageSchema("vela/oam", "oam.#ApplyApplicationInParallel")

// OpPlacement is the definition op.#Placement of vela/op.
var OpPlacement = NewPackageSchema("vela/op", "op.#Placement")

// OpPlacementDecision is the definition op.#PlacementDecision of vela/op.
var OpPlacementDecision = NewPackageSchema("vela/op", "op.#PlacementDecision")

// OpComponent is the definition op.#Component of vela/op.
var OpComponent = NewPackageSchema("vela/op", "op.#Component")

// OpLoadEnvBindingEnv is the definition op.#LoadEnvBindingEnv of vela/op.
var OpLoadEnvBindingEnv = NewPackageSchema("vela/op", "op.#LoadEnvBindingEnv")

// OpPrepareEnvBinding is the definition op.#PrepareEnvBinding of vela/op.
var OpPrepareEnvBinding = NewPackageSchema("vela/op", "op.#PrepareEnvBinding")

// OpApplyComponentsToEnv is the definition op.#ApplyComponentsToEnv of vela/op.
var OpApplyComponentsToEnv = NewPackageSchema("vela/op", "op.#ApplyComponentsToEnv")

// OpApplyEnvBindApp is the definition op.#ApplyEnvBindApp of vela/op.
var OpApplyEnvBindApp = NewPackageSchema("vela/op", "op.#ApplyEnvBindApp")

// OpLoad is the definition op.#Load of vela/op.
var OpLoad = NewPackageSchema("vela/op", "op.#Load")

// OpLoadInOrder is the definition op.#LoadInOrder of vela/op.
var OpLoadInOrder = NewPackageSchema("vela/op", "op.#LoadInOrder")

// OpApplyApplication is the definition op.#ApplyApplication of vela/op.
var OpApplyApplication = NewPackageSchema("vela/op", "op.#ApplyApplication")

// OpApplyApplicationInParallel is the definition op.#ApplyApplicationInParallel of vela/op.
var OpApplyApplicationInParallel = NewPackageSchema("vela/op", "op.#ApplyApplicationInParallel")

// OpApplyComponentRemaining is the definition op.#ApplyComponentRemaining of vela/op.
var OpApplyComponentRemaining = NewPackageSchema("vela/op", "op.#ApplyComponentRemaining")

// OpApplyRemaining is the definition op.#ApplyRemaining of vela/op.
var OpApplyRemaining = NewPackageSchema("vela/op", "op.#ApplyRemaining")

// OpPrepareTerraformEnvBinding is the definition op.#PrepareTerraformEnvBinding of vela/op.
var OpPrepareTerraformEnvBinding = NewPackageSchema("vela/op", "op.#PrepareTerraformEnvBinding")

// OploadSecretInfo is the definition op.#loadSecretInfo of vela/op.
var OploadSecretInfo = NewPackageSchema("vela/op", "op.#loadSecretInfo")

// OpbindTerraformComponentToCluster is the definition op.#bindTerraformComponentToCluster of vela/op.
var OpbindTerraformComponentToCluster = NewPackageSchema("vela/op", "op.#bindTerraformComponentToCluster")

// OpDeployCloudResource is the definition op.#DeployCloudResource of vela/op.
var OpDeployCloudResource = NewPackageSchema("vela/op", "op.#DeployCloudResource")

// OpShareCloudResource is the definition op.#ShareCloudResource of vela/op.
var OpShareCloudResource = NewPackageSchema("vela/op", "op.#ShareCloudResource")

// OpHTTPGet is the definition op.#HTTPGet of vela/op.
var OpHTTPGet = NewPackageSchema("vela/op", "op.#HTTPGet")

// OpHTTPPost is the definition op.#HTTPPost of vela/op.
var OpHTTPPost = NewPackageSchema("vela/op", "op.#HTTPPost")

// OpHTTPPut is the definition op.#HTTPPut of vela/op.
var OpHTTPPut = NewPackageSchema("vela/op", "op.#HTTPPut")

// OpHTTPDelete is the definition op.#HTTPDelete of vela/op.
var OpHTTPDelete = NewPackageSchema("vela/op", "op.#HTTPDelete")

// OpSteps is the definition op.#Steps of vela/op.
var OpSteps = NewPackageSchema("vela/op", "op.#Steps")

// PlatformInstalledDefinition is the definition platform.#InstalledDefinition of vela/platform.
var PlatformInstalledDefinition = NewPackageSchema("vela/platform", "platform.#InstalledDefinition")

// PlatformEnabledAddon is the definition platform.#EnabledAddon of vela/platform.
var PlatformEnabledAddon = NewPackageSchema("vela/platform", "platform.#EnabledAddon")

// VelaconfigObjectRef is the definition velaconfig.#ObjectRef of vela/velaconfig.
var VelaconfigObjectRef = NewPackageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
