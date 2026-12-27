// Code generated from the provider packages; DO NOT EDIT.

package source

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

// ApplicationGetParams is what ApplicationGet takes.
type ApplicationGetParams struct {
	sdk.ValOf[ApplicationGetParams] `json:"-"`
	// Name of the Application
	Name sdk.Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to the namespace of the Application this is called for
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// ApplicationGetParamsRef reads a ApplicationGetParams through its fields.
type ApplicationGetParamsRef struct{ sdk.Ref[ApplicationGetParams] }

// ApplicationGetParamsAt reads r through its fields.
func ApplicationGetParamsAt(r sdk.Ref[ApplicationGetParams]) ApplicationGetParamsRef {
	return ApplicationGetParamsRef{r}
}

func (r ApplicationGetParamsRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

func (r ApplicationGetParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// ApplicationGetReturnsComponents is generated.
type ApplicationGetReturnsComponents struct {
	sdk.ValOf[ApplicationGetReturnsComponents] `json:"-"`
	Name                                       sdk.Val[string] `json:"name,omitzero"`
	Type                                       sdk.Val[string] `json:"type,omitzero"`
}

// ApplicationGetReturnsComponentsRef reads a ApplicationGetReturnsComponents through its fields.
type ApplicationGetReturnsComponentsRef struct {
	sdk.Ref[ApplicationGetReturnsComponents]
}

// ApplicationGetReturnsComponentsAt reads r through its fields.
func ApplicationGetReturnsComponentsAt(r sdk.Ref[ApplicationGetReturnsComponents]) ApplicationGetReturnsComponentsRef {
	return ApplicationGetReturnsComponentsRef{r}
}

func (r ApplicationGetReturnsComponentsRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r ApplicationGetReturnsComponentsRef) Type() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "type")
}

// ApplicationGetReturnsServicesTraits is generated.
type ApplicationGetReturnsServicesTraits struct {
	sdk.ValOf[ApplicationGetReturnsServicesTraits] `json:"-"`
	Type                                           sdk.Val[string] `json:"type,omitzero"`
	Healthy                                        sdk.Val[bool]   `json:"healthy,omitzero"`
	// The trait is waiting to be applied, so healthy says nothing yet
	Pending sdk.Val[bool]   `json:"pending,omitzero"`
	Message sdk.Val[string] `json:"message,omitzero"`
}

// ApplicationGetReturnsServicesTraitsRef reads a ApplicationGetReturnsServicesTraits through its fields.
type ApplicationGetReturnsServicesTraitsRef struct {
	sdk.Ref[ApplicationGetReturnsServicesTraits]
}

// ApplicationGetReturnsServicesTraitsAt reads r through its fields.
func ApplicationGetReturnsServicesTraitsAt(r sdk.Ref[ApplicationGetReturnsServicesTraits]) ApplicationGetReturnsServicesTraitsRef {
	return ApplicationGetReturnsServicesTraitsRef{r}
}

func (r ApplicationGetReturnsServicesTraitsRef) Type() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "type")
}

func (r ApplicationGetReturnsServicesTraitsRef) Healthy() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "healthy")
}

func (r ApplicationGetReturnsServicesTraitsRef) Pending() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "pending")
}

func (r ApplicationGetReturnsServicesTraitsRef) Message() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "message")
}

// ApplicationGetReturnsServices is generated.
type ApplicationGetReturnsServices struct {
	sdk.ValOf[ApplicationGetReturnsServices] `json:"-"`
	Name                                     sdk.Val[string]                                `json:"name,omitzero"`
	Cluster                                  sdk.Val[string]                                `json:"cluster,omitzero"`
	Namespace                                sdk.Val[string]                                `json:"namespace,omitzero"`
	Healthy                                  sdk.Val[bool]                                  `json:"healthy,omitzero"`
	Message                                  sdk.Val[string]                                `json:"message,omitzero"`
	Traits                                   sdk.Val[[]ApplicationGetReturnsServicesTraits] `json:"traits,omitzero"`
}

// ApplicationGetReturnsServicesRef reads a ApplicationGetReturnsServices through its fields.
type ApplicationGetReturnsServicesRef struct {
	sdk.Ref[ApplicationGetReturnsServices]
}

// ApplicationGetReturnsServicesAt reads r through its fields.
func ApplicationGetReturnsServicesAt(r sdk.Ref[ApplicationGetReturnsServices]) ApplicationGetReturnsServicesRef {
	return ApplicationGetReturnsServicesRef{r}
}

func (r ApplicationGetReturnsServicesRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r ApplicationGetReturnsServicesRef) Cluster() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "cluster")
}

func (r ApplicationGetReturnsServicesRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r ApplicationGetReturnsServicesRef) Healthy() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "healthy")
}

func (r ApplicationGetReturnsServicesRef) Message() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "message")
}

func (r ApplicationGetReturnsServicesRef) Traits() sdk.Ref[[]ApplicationGetReturnsServicesTraits] {
	return sdk.Child[[]ApplicationGetReturnsServicesTraits](r.Ref, "traits")
}

// ApplicationGetReturnsWorkflowSteps is generated.
type ApplicationGetReturnsWorkflowSteps struct {
	sdk.ValOf[ApplicationGetReturnsWorkflowSteps] `json:"-"`
	SubSteps                                      sdk.Val[[]any] `json:"subSteps,omitzero"`
}

// ApplicationGetReturnsWorkflowStepsRef reads a ApplicationGetReturnsWorkflowSteps through its fields.
type ApplicationGetReturnsWorkflowStepsRef struct {
	sdk.Ref[ApplicationGetReturnsWorkflowSteps]
}

// ApplicationGetReturnsWorkflowStepsAt reads r through its fields.
func ApplicationGetReturnsWorkflowStepsAt(r sdk.Ref[ApplicationGetReturnsWorkflowSteps]) ApplicationGetReturnsWorkflowStepsRef {
	return ApplicationGetReturnsWorkflowStepsRef{r}
}

func (r ApplicationGetReturnsWorkflowStepsRef) SubSteps() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "subSteps")
}

// ApplicationGetReturnsWorkflow is generated.
type ApplicationGetReturnsWorkflow struct {
	sdk.ValOf[ApplicationGetReturnsWorkflow] `json:"-"`
	Mode                                     sdk.Val[string]                               `json:"mode,omitzero"`
	Phase                                    sdk.Val[string]                               `json:"phase,omitzero"`
	Suspended                                sdk.Val[bool]                                 `json:"suspended,omitzero"`
	Terminated                               sdk.Val[bool]                                 `json:"terminated,omitzero"`
	Finished                                 sdk.Val[bool]                                 `json:"finished,omitzero"`
	Message                                  sdk.Val[string]                               `json:"message,omitzero"`
	Steps                                    sdk.Val[[]ApplicationGetReturnsWorkflowSteps] `json:"steps,omitzero"`
}

// ApplicationGetReturnsWorkflowRef reads a ApplicationGetReturnsWorkflow through its fields.
type ApplicationGetReturnsWorkflowRef struct {
	sdk.Ref[ApplicationGetReturnsWorkflow]
}

// ApplicationGetReturnsWorkflowAt reads r through its fields.
func ApplicationGetReturnsWorkflowAt(r sdk.Ref[ApplicationGetReturnsWorkflow]) ApplicationGetReturnsWorkflowRef {
	return ApplicationGetReturnsWorkflowRef{r}
}

func (r ApplicationGetReturnsWorkflowRef) Mode() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "mode")
}

func (r ApplicationGetReturnsWorkflowRef) Phase() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "phase")
}

func (r ApplicationGetReturnsWorkflowRef) Suspended() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "suspended")
}

func (r ApplicationGetReturnsWorkflowRef) Terminated() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "terminated")
}

func (r ApplicationGetReturnsWorkflowRef) Finished() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "finished")
}

func (r ApplicationGetReturnsWorkflowRef) Message() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "message")
}

func (r ApplicationGetReturnsWorkflowRef) Steps() sdk.Ref[[]ApplicationGetReturnsWorkflowSteps] {
	return sdk.Child[[]ApplicationGetReturnsWorkflowSteps](r.Ref, "steps")
}

// ApplicationGetReturns is what ApplicationGet returns.
type ApplicationGetReturns struct {
	sdk.ValOf[ApplicationGetReturns] `json:"-"`
	// Whether the Application exists. Every other field is empty when it does not
	Found sdk.Val[bool] `json:"found,omitzero"`
	// The components of its spec, in order
	Components sdk.Val[[]ApplicationGetReturnsComponents] `json:"components,omitzero"`
	// The health of each component in each place it is deployed
	Services sdk.Val[[]ApplicationGetReturnsServices] `json:"services,omitzero"`
	// The workflow of the last run. Absent before the first
	Workflow sdk.Val[ApplicationGetReturnsWorkflow] `json:"workflow,omitzero"`
}

// ApplicationGetReturnsRef reads a ApplicationGetReturns through its fields.
type ApplicationGetReturnsRef struct{ sdk.Ref[ApplicationGetReturns] }

// ApplicationGetReturnsAt reads r through its fields.
func ApplicationGetReturnsAt(r sdk.Ref[ApplicationGetReturns]) ApplicationGetReturnsRef {
	return ApplicationGetReturnsRef{r}
}

func (r ApplicationGetReturnsRef) Found() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "found") }

func (r ApplicationGetReturnsRef) Components() sdk.Ref[[]ApplicationGetReturnsComponents] {
	return sdk.Child[[]ApplicationGetReturnsComponents](r.Ref, "components")
}

func (r ApplicationGetReturnsRef) Services() sdk.Ref[[]ApplicationGetReturnsServices] {
	return sdk.Child[[]ApplicationGetReturnsServices](r.Ref, "services")
}

func (r ApplicationGetReturnsRef) Workflow() ApplicationGetReturnsWorkflowRef {
	return ApplicationGetReturnsWorkflowAt(sdk.Child[ApplicationGetReturnsWorkflow](r.Ref, "workflow"))
}

// ApplicationGet is the action application.#Get of vela/application.
var ApplicationGet = sdk.NewAction[ApplicationGetParams, ApplicationGetReturns, ApplicationGetReturnsRef]("vela/application", "application.#Get", ApplicationGetReturnsAt)

// ApplicationListParams is what ApplicationList takes.
type ApplicationListParams struct {
	sdk.ValOf[ApplicationListParams] `json:"-"`
	// Namespace to list. Defaults to the namespace of the Application this is called for
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
	// Labels an Application must carry
	Labels sdk.Val[map[string]string] `json:"labels,omitzero"`
}

// ApplicationListParamsRef reads a ApplicationListParams through its fields.
type ApplicationListParamsRef struct{ sdk.Ref[ApplicationListParams] }

// ApplicationListParamsAt reads r through its fields.
func ApplicationListParamsAt(r sdk.Ref[ApplicationListParams]) ApplicationListParamsRef {
	return ApplicationListParamsRef{r}
}

func (r ApplicationListParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r ApplicationListParamsRef) Labels() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "labels")
}

// ApplicationListReturns is what ApplicationList returns.
type ApplicationListReturns struct {
	sdk.ValOf[ApplicationListReturns] `json:"-"`
	Applications                      sdk.Val[[]any] `json:"applications,omitzero"`
}

// ApplicationListReturnsRef reads a ApplicationListReturns through its fields.
type ApplicationListReturnsRef struct {
	sdk.Ref[ApplicationListReturns]
}

// ApplicationListReturnsAt reads r through its fields.
func ApplicationListReturnsAt(r sdk.Ref[ApplicationListReturns]) ApplicationListReturnsRef {
	return ApplicationListReturnsRef{r}
}

func (r ApplicationListReturnsRef) Applications() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "applications")
}

// ApplicationList is the action application.#List of vela/application.
var ApplicationList = sdk.NewAction[ApplicationListParams, ApplicationListReturns, ApplicationListReturnsRef]("vela/application", "application.#List", ApplicationListReturnsAt)

// ApplicationRevisionsParams is what ApplicationRevisions takes.
type ApplicationRevisionsParams struct {
	sdk.ValOf[ApplicationRevisionsParams] `json:"-"`
	// Name of the Application
	Name sdk.Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to the namespace of the Application this is called for
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// ApplicationRevisionsParamsRef reads a ApplicationRevisionsParams through its fields.
type ApplicationRevisionsParamsRef struct {
	sdk.Ref[ApplicationRevisionsParams]
}

// ApplicationRevisionsParamsAt reads r through its fields.
func ApplicationRevisionsParamsAt(r sdk.Ref[ApplicationRevisionsParams]) ApplicationRevisionsParamsRef {
	return ApplicationRevisionsParamsRef{r}
}

func (r ApplicationRevisionsParamsRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r ApplicationRevisionsParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// ApplicationRevisionsReturnsRevisions is generated.
type ApplicationRevisionsReturnsRevisions struct {
	sdk.ValOf[ApplicationRevisionsReturnsRevisions] `json:"-"`
	// Name of the ApplicationRevision
	Name sdk.Val[string] `json:"name,omitzero"`
	// The number it ends in
	Revision sdk.Val[int] `json:"revision,omitzero"`
	// The publishVersion it was made with, empty when none was set
	PublishVersion sdk.Val[string] `json:"publishVersion,omitzero"`
	// Whether its workflow finished successfully
	Succeeded sdk.Val[bool] `json:"succeeded,omitzero"`
	// When it was made, RFC 3339 in UTC
	CreatedAt sdk.Val[string] `json:"createdAt,omitzero"`
}

// ApplicationRevisionsReturnsRevisionsRef reads a ApplicationRevisionsReturnsRevisions through its fields.
type ApplicationRevisionsReturnsRevisionsRef struct {
	sdk.Ref[ApplicationRevisionsReturnsRevisions]
}

// ApplicationRevisionsReturnsRevisionsAt reads r through its fields.
func ApplicationRevisionsReturnsRevisionsAt(r sdk.Ref[ApplicationRevisionsReturnsRevisions]) ApplicationRevisionsReturnsRevisionsRef {
	return ApplicationRevisionsReturnsRevisionsRef{r}
}

func (r ApplicationRevisionsReturnsRevisionsRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r ApplicationRevisionsReturnsRevisionsRef) Revision() sdk.Ref[int] {
	return sdk.Child[int](r.Ref, "revision")
}

func (r ApplicationRevisionsReturnsRevisionsRef) PublishVersion() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "publishVersion")
}

func (r ApplicationRevisionsReturnsRevisionsRef) Succeeded() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "succeeded")
}

func (r ApplicationRevisionsReturnsRevisionsRef) CreatedAt() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "createdAt")
}

// ApplicationRevisionsReturns is what ApplicationRevisions returns.
type ApplicationRevisionsReturns struct {
	sdk.ValOf[ApplicationRevisionsReturns] `json:"-"`
	Revisions                              sdk.Val[[]ApplicationRevisionsReturnsRevisions] `json:"revisions,omitzero"`
}

// ApplicationRevisionsReturnsRef reads a ApplicationRevisionsReturns through its fields.
type ApplicationRevisionsReturnsRef struct {
	sdk.Ref[ApplicationRevisionsReturns]
}

// ApplicationRevisionsReturnsAt reads r through its fields.
func ApplicationRevisionsReturnsAt(r sdk.Ref[ApplicationRevisionsReturns]) ApplicationRevisionsReturnsRef {
	return ApplicationRevisionsReturnsRef{r}
}

func (r ApplicationRevisionsReturnsRef) Revisions() sdk.Ref[[]ApplicationRevisionsReturnsRevisions] {
	return sdk.Child[[]ApplicationRevisionsReturnsRevisions](r.Ref, "revisions")
}

// ApplicationRevisions is the action application.#Revisions of vela/application.
var ApplicationRevisions = sdk.NewAction[ApplicationRevisionsParams, ApplicationRevisionsReturns, ApplicationRevisionsReturnsRef]("vela/application", "application.#Revisions", ApplicationRevisionsReturnsAt)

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

// ClusterGetParams is what ClusterGet takes.
type ClusterGetParams struct {
	sdk.ValOf[ClusterGetParams] `json:"-"`
	// Name of the cluster. The one KubeVela runs on is "local"
	Name sdk.Val[string] `json:"name,omitzero"`
}

// ClusterGetParamsRef reads a ClusterGetParams through its fields.
type ClusterGetParamsRef struct{ sdk.Ref[ClusterGetParams] }

// ClusterGetParamsAt reads r through its fields.
func ClusterGetParamsAt(r sdk.Ref[ClusterGetParams]) ClusterGetParamsRef {
	return ClusterGetParamsRef{r}
}

func (r ClusterGetParamsRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

// ClusterGetReturns is what ClusterGet returns.
type ClusterGetReturns struct {
	sdk.ValOf[ClusterGetReturns] `json:"-"`
	// Whether the cluster is joined. Every other field is empty when it is not
	Found sdk.Val[bool] `json:"found,omitzero"`
}

// ClusterGetReturnsRef reads a ClusterGetReturns through its fields.
type ClusterGetReturnsRef struct{ sdk.Ref[ClusterGetReturns] }

// ClusterGetReturnsAt reads r through its fields.
func ClusterGetReturnsAt(r sdk.Ref[ClusterGetReturns]) ClusterGetReturnsRef {
	return ClusterGetReturnsRef{r}
}

func (r ClusterGetReturnsRef) Found() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "found") }

// ClusterGet is the action cluster.#Get of vela/cluster.
var ClusterGet = sdk.NewAction[ClusterGetParams, ClusterGetReturns, ClusterGetReturnsRef]("vela/cluster", "cluster.#Get", ClusterGetReturnsAt)

// ClusterListParams is what ClusterList takes.
type ClusterListParams struct {
	sdk.ValOf[ClusterListParams] `json:"-"`
	// Labels a cluster must carry. "local" carries none, so any label leaves it out
	Labels sdk.Val[map[string]string] `json:"labels,omitzero"`
}

// ClusterListParamsRef reads a ClusterListParams through its fields.
type ClusterListParamsRef struct{ sdk.Ref[ClusterListParams] }

// ClusterListParamsAt reads r through its fields.
func ClusterListParamsAt(r sdk.Ref[ClusterListParams]) ClusterListParamsRef {
	return ClusterListParamsRef{r}
}

func (r ClusterListParamsRef) Labels() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "labels")
}

// ClusterListReturns is what ClusterList returns.
type ClusterListReturns struct {
	sdk.ValOf[ClusterListReturns] `json:"-"`
	Clusters                      sdk.Val[[]any] `json:"clusters,omitzero"`
}

// ClusterListReturnsRef reads a ClusterListReturns through its fields.
type ClusterListReturnsRef struct{ sdk.Ref[ClusterListReturns] }

// ClusterListReturnsAt reads r through its fields.
func ClusterListReturnsAt(r sdk.Ref[ClusterListReturns]) ClusterListReturnsRef {
	return ClusterListReturnsRef{r}
}

func (r ClusterListReturnsRef) Clusters() sdk.Ref[[]any] { return sdk.Child[[]any](r.Ref, "clusters") }

// ClusterList is the action cluster.#List of vela/cluster.
var ClusterList = sdk.NewAction[ClusterListParams, ClusterListReturns, ClusterListReturnsRef]("vela/cluster", "cluster.#List", ClusterListReturnsAt)

// ConfigGetParams is what ConfigGet takes.
type ConfigGetParams struct {
	sdk.ValOf[ConfigGetParams] `json:"-"`
	// Name of the Config
	Name sdk.Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to the namespace of the Application this is called for
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// ConfigGetParamsRef reads a ConfigGetParams through its fields.
type ConfigGetParamsRef struct{ sdk.Ref[ConfigGetParams] }

// ConfigGetParamsAt reads r through its fields.
func ConfigGetParamsAt(r sdk.Ref[ConfigGetParams]) ConfigGetParamsRef { return ConfigGetParamsRef{r} }

func (r ConfigGetParamsRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

func (r ConfigGetParamsRef) Namespace() sdk.Ref[string] { return sdk.Child[string](r.Ref, "namespace") }

// ConfigGetReturns is what ConfigGet returns.
type ConfigGetReturns struct {
	sdk.ValOf[ConfigGetReturns] `json:"-"`
	// Whether the Config exists. Every other field is empty when it does not
	Found sdk.Val[bool] `json:"found,omitzero"`
	// Why the controller could not render it, when the phase is Error
	Message sdk.Val[string] `json:"message,omitzero"`
	// Reference to the Secret that holds it. Absent until the phase is Available
	Output sdk.Val[any] `json:"output,omitzero"`
	// References to the other objects its template rendered, by the names the template gave them
	Outputs sdk.Val[map[string]any] `json:"outputs,omitzero"`
}

// ConfigGetReturnsRef reads a ConfigGetReturns through its fields.
type ConfigGetReturnsRef struct{ sdk.Ref[ConfigGetReturns] }

// ConfigGetReturnsAt reads r through its fields.
func ConfigGetReturnsAt(r sdk.Ref[ConfigGetReturns]) ConfigGetReturnsRef {
	return ConfigGetReturnsRef{r}
}

func (r ConfigGetReturnsRef) Found() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "found") }

func (r ConfigGetReturnsRef) Message() sdk.Ref[string] { return sdk.Child[string](r.Ref, "message") }

func (r ConfigGetReturnsRef) Output() sdk.Ref[any] { return sdk.Child[any](r.Ref, "output") }

func (r ConfigGetReturnsRef) Outputs() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "outputs")
}

// ConfigGet is the action config.#Get of vela/config.
var ConfigGet = sdk.NewAction[ConfigGetParams, ConfigGetReturns, ConfigGetReturnsRef]("vela/config", "config.#Get", ConfigGetReturnsAt)

// ConfigListParams is what ConfigList takes.
type ConfigListParams struct {
	sdk.ValOf[ConfigListParams] `json:"-"`
	// Namespace to list. Defaults to the namespace of the Application this is called for
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
	// Only the Configs of this template, as name or namespace/name. The namespace defaults to vela-system
	Template sdk.Val[string] `json:"template,omitzero"`
}

// ConfigListParamsRef reads a ConfigListParams through its fields.
type ConfigListParamsRef struct{ sdk.Ref[ConfigListParams] }

// ConfigListParamsAt reads r through its fields.
func ConfigListParamsAt(r sdk.Ref[ConfigListParams]) ConfigListParamsRef {
	return ConfigListParamsRef{r}
}

func (r ConfigListParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r ConfigListParamsRef) Template() sdk.Ref[string] { return sdk.Child[string](r.Ref, "template") }

// ConfigListReturnsConfigs is generated.
type ConfigListReturnsConfigs struct {
	sdk.ValOf[ConfigListReturnsConfigs] `json:"-"`
	// The Config is sensitive, so its properties are left out
	Sensitive sdk.Val[bool] `json:"sensitive,omitzero"`
}

// ConfigListReturnsConfigsRef reads a ConfigListReturnsConfigs through its fields.
type ConfigListReturnsConfigsRef struct {
	sdk.Ref[ConfigListReturnsConfigs]
}

// ConfigListReturnsConfigsAt reads r through its fields.
func ConfigListReturnsConfigsAt(r sdk.Ref[ConfigListReturnsConfigs]) ConfigListReturnsConfigsRef {
	return ConfigListReturnsConfigsRef{r}
}

func (r ConfigListReturnsConfigsRef) Sensitive() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "sensitive")
}

// ConfigListReturns is what ConfigList returns.
type ConfigListReturns struct {
	sdk.ValOf[ConfigListReturns] `json:"-"`
	Configs                      sdk.Val[[]ConfigListReturnsConfigs] `json:"configs,omitzero"`
}

// ConfigListReturnsRef reads a ConfigListReturns through its fields.
type ConfigListReturnsRef struct{ sdk.Ref[ConfigListReturns] }

// ConfigListReturnsAt reads r through its fields.
func ConfigListReturnsAt(r sdk.Ref[ConfigListReturns]) ConfigListReturnsRef {
	return ConfigListReturnsRef{r}
}

func (r ConfigListReturnsRef) Configs() sdk.Ref[[]ConfigListReturnsConfigs] {
	return sdk.Child[[]ConfigListReturnsConfigs](r.Ref, "configs")
}

// ConfigList is the action config.#List of vela/config.
var ConfigList = sdk.NewAction[ConfigListParams, ConfigListReturns, ConfigListReturnsRef]("vela/config", "config.#List", ConfigListReturnsAt)

// ConfigTemplateParams is what ConfigTemplate takes.
type ConfigTemplateParams struct {
	sdk.ValOf[ConfigTemplateParams] `json:"-"`
	// Name of the ConfigTemplate
	Name sdk.Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to vela-system
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// ConfigTemplateParamsRef reads a ConfigTemplateParams through its fields.
type ConfigTemplateParamsRef struct{ sdk.Ref[ConfigTemplateParams] }

// ConfigTemplateParamsAt reads r through its fields.
func ConfigTemplateParamsAt(r sdk.Ref[ConfigTemplateParams]) ConfigTemplateParamsRef {
	return ConfigTemplateParamsRef{r}
}

func (r ConfigTemplateParamsRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

func (r ConfigTemplateParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// ConfigTemplateReturns is what ConfigTemplate returns.
type ConfigTemplateReturns struct {
	sdk.ValOf[ConfigTemplateReturns] `json:"-"`
	// Whether the template exists. Every other field is empty when it does not
	Found sdk.Val[bool] `json:"found,omitzero"`
	// Why the controller could not read it, when the phase is Error
	Message sdk.Val[string] `json:"message,omitzero"`
	// OpenAPI schema of the properties. Absent until the phase is Available
	Schema sdk.Val[map[string]any] `json:"schema,omitzero"`
}

// ConfigTemplateReturnsRef reads a ConfigTemplateReturns through its fields.
type ConfigTemplateReturnsRef struct{ sdk.Ref[ConfigTemplateReturns] }

// ConfigTemplateReturnsAt reads r through its fields.
func ConfigTemplateReturnsAt(r sdk.Ref[ConfigTemplateReturns]) ConfigTemplateReturnsRef {
	return ConfigTemplateReturnsRef{r}
}

func (r ConfigTemplateReturnsRef) Found() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "found") }

func (r ConfigTemplateReturnsRef) Message() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "message")
}

func (r ConfigTemplateReturnsRef) Schema() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "schema")
}

// ConfigTemplate is the action config.#Template of vela/config.
var ConfigTemplate = sdk.NewAction[ConfigTemplateParams, ConfigTemplateReturns, ConfigTemplateReturnsRef]("vela/config", "config.#Template", ConfigTemplateReturnsAt)

// ConfigTemplatesParams is what ConfigTemplates takes.
type ConfigTemplatesParams struct {
	sdk.ValOf[ConfigTemplatesParams] `json:"-"`
	// Namespace to list. Defaults to vela-system
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// ConfigTemplatesParamsRef reads a ConfigTemplatesParams through its fields.
type ConfigTemplatesParamsRef struct{ sdk.Ref[ConfigTemplatesParams] }

// ConfigTemplatesParamsAt reads r through its fields.
func ConfigTemplatesParamsAt(r sdk.Ref[ConfigTemplatesParams]) ConfigTemplatesParamsRef {
	return ConfigTemplatesParamsRef{r}
}

func (r ConfigTemplatesParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// ConfigTemplatesReturns is what ConfigTemplates returns.
type ConfigTemplatesReturns struct {
	sdk.ValOf[ConfigTemplatesReturns] `json:"-"`
	Templates                         sdk.Val[[]any] `json:"templates,omitzero"`
}

// ConfigTemplatesReturnsRef reads a ConfigTemplatesReturns through its fields.
type ConfigTemplatesReturnsRef struct {
	sdk.Ref[ConfigTemplatesReturns]
}

// ConfigTemplatesReturnsAt reads r through its fields.
func ConfigTemplatesReturnsAt(r sdk.Ref[ConfigTemplatesReturns]) ConfigTemplatesReturnsRef {
	return ConfigTemplatesReturnsRef{r}
}

func (r ConfigTemplatesReturnsRef) Templates() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "templates")
}

// ConfigTemplates is the action config.#Templates of vela/config.
var ConfigTemplates = sdk.NewAction[ConfigTemplatesParams, ConfigTemplatesReturns, ConfigTemplatesReturnsRef]("vela/config", "config.#Templates", ConfigTemplatesReturnsAt)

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

// PlatformInfoParams is what PlatformInfo takes.
type PlatformInfoParams struct {
	sdk.ValOf[PlatformInfoParams] `json:"-"`
}

// PlatformInfoParamsRef reads a PlatformInfoParams through its fields.
type PlatformInfoParamsRef struct{ sdk.Ref[PlatformInfoParams] }

// PlatformInfoParamsAt reads r through its fields.
func PlatformInfoParamsAt(r sdk.Ref[PlatformInfoParams]) PlatformInfoParamsRef {
	return PlatformInfoParamsRef{r}
}

// PlatformInfoReturns is what PlatformInfo returns.
type PlatformInfoReturns struct {
	sdk.ValOf[PlatformInfoReturns] `json:"-"`
	// The KubeVela version, such as v1.13.0
	Version sdk.Val[string] `json:"version,omitzero"`
	// The commit it was built from
	Revision sdk.Val[string] `json:"revision,omitzero"`
	// The namespace KubeVela's own definitions are installed in
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
	// Whether each of KubeVela's feature gates is on
	FeatureGates sdk.Val[map[string]bool] `json:"featureGates,omitzero"`
}

// PlatformInfoReturnsRef reads a PlatformInfoReturns through its fields.
type PlatformInfoReturnsRef struct{ sdk.Ref[PlatformInfoReturns] }

// PlatformInfoReturnsAt reads r through its fields.
func PlatformInfoReturnsAt(r sdk.Ref[PlatformInfoReturns]) PlatformInfoReturnsRef {
	return PlatformInfoReturnsRef{r}
}

func (r PlatformInfoReturnsRef) Version() sdk.Ref[string] { return sdk.Child[string](r.Ref, "version") }

func (r PlatformInfoReturnsRef) Revision() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "revision")
}

func (r PlatformInfoReturnsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r PlatformInfoReturnsRef) FeatureGates() sdk.Ref[map[string]bool] {
	return sdk.Child[map[string]bool](r.Ref, "featureGates")
}

// PlatformInfo is the action platform.#Info of vela/platform.
var PlatformInfo = sdk.NewAction[PlatformInfoParams, PlatformInfoReturns, PlatformInfoReturnsRef]("vela/platform", "platform.#Info", PlatformInfoReturnsAt)

// PlatformDefinitionsParams is what PlatformDefinitions takes.
type PlatformDefinitionsParams struct {
	sdk.ValOf[PlatformDefinitionsParams] `json:"-"`
	// Which definitions to read
	Type sdk.Val[string] `json:"type,omitzero"`
	// Namespace they are installed in. Defaults to vela-system
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
	// Labels a definition must carry
	Labels sdk.Val[map[string]string] `json:"labels,omitzero"`
}

// PlatformDefinitionsParamsRef reads a PlatformDefinitionsParams through its fields.
type PlatformDefinitionsParamsRef struct {
	sdk.Ref[PlatformDefinitionsParams]
}

// PlatformDefinitionsParamsAt reads r through its fields.
func PlatformDefinitionsParamsAt(r sdk.Ref[PlatformDefinitionsParams]) PlatformDefinitionsParamsRef {
	return PlatformDefinitionsParamsRef{r}
}

func (r PlatformDefinitionsParamsRef) Type() sdk.Ref[string] { return sdk.Child[string](r.Ref, "type") }

func (r PlatformDefinitionsParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r PlatformDefinitionsParamsRef) Labels() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "labels")
}

// PlatformDefinitionsReturns is what PlatformDefinitions returns.
type PlatformDefinitionsReturns struct {
	sdk.ValOf[PlatformDefinitionsReturns] `json:"-"`
	Definitions                           sdk.Val[[]any] `json:"definitions,omitzero"`
}

// PlatformDefinitionsReturnsRef reads a PlatformDefinitionsReturns through its fields.
type PlatformDefinitionsReturnsRef struct {
	sdk.Ref[PlatformDefinitionsReturns]
}

// PlatformDefinitionsReturnsAt reads r through its fields.
func PlatformDefinitionsReturnsAt(r sdk.Ref[PlatformDefinitionsReturns]) PlatformDefinitionsReturnsRef {
	return PlatformDefinitionsReturnsRef{r}
}

func (r PlatformDefinitionsReturnsRef) Definitions() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "definitions")
}

// PlatformDefinitions is the action platform.#Definitions of vela/platform.
var PlatformDefinitions = sdk.NewAction[PlatformDefinitionsParams, PlatformDefinitionsReturns, PlatformDefinitionsReturnsRef]("vela/platform", "platform.#Definitions", PlatformDefinitionsReturnsAt)

// PlatformDefinitionParams is what PlatformDefinition takes.
type PlatformDefinitionParams struct {
	sdk.ValOf[PlatformDefinitionParams] `json:"-"`
	// The type of the definition
	Type sdk.Val[string] `json:"type,omitzero"`
	// Its name, as an Application writes it and without a version
	Name sdk.Val[string] `json:"name,omitzero"`
	// Namespace it is installed in. Defaults to vela-system
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// PlatformDefinitionParamsRef reads a PlatformDefinitionParams through its fields.
type PlatformDefinitionParamsRef struct {
	sdk.Ref[PlatformDefinitionParams]
}

// PlatformDefinitionParamsAt reads r through its fields.
func PlatformDefinitionParamsAt(r sdk.Ref[PlatformDefinitionParams]) PlatformDefinitionParamsRef {
	return PlatformDefinitionParamsRef{r}
}

func (r PlatformDefinitionParamsRef) Type() sdk.Ref[string] { return sdk.Child[string](r.Ref, "type") }

func (r PlatformDefinitionParamsRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

func (r PlatformDefinitionParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// PlatformDefinitionReturns is what PlatformDefinition returns.
type PlatformDefinitionReturns struct {
	sdk.ValOf[PlatformDefinitionReturns] `json:"-"`
	// Whether the definition is installed. Every other field is empty when it is not
	Found sdk.Val[bool] `json:"found,omitzero"`
	// The JSON Schema of its parameters. Absent when it could not be read, and message says why
	Parameters sdk.Val[map[string]any] `json:"parameters,omitzero"`
	// The parameters that must be given, being required and without a default
	Required sdk.Val[[]string] `json:"required,omitzero"`
	// Why parameters is absent, or what it may lack. Empty otherwise
	Message sdk.Val[string] `json:"message,omitzero"`
}

// PlatformDefinitionReturnsRef reads a PlatformDefinitionReturns through its fields.
type PlatformDefinitionReturnsRef struct {
	sdk.Ref[PlatformDefinitionReturns]
}

// PlatformDefinitionReturnsAt reads r through its fields.
func PlatformDefinitionReturnsAt(r sdk.Ref[PlatformDefinitionReturns]) PlatformDefinitionReturnsRef {
	return PlatformDefinitionReturnsRef{r}
}

func (r PlatformDefinitionReturnsRef) Found() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "found") }

func (r PlatformDefinitionReturnsRef) Parameters() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "parameters")
}

func (r PlatformDefinitionReturnsRef) Required() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "required")
}

func (r PlatformDefinitionReturnsRef) Message() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "message")
}

// PlatformDefinition is the action platform.#Definition of vela/platform.
var PlatformDefinition = sdk.NewAction[PlatformDefinitionParams, PlatformDefinitionReturns, PlatformDefinitionReturnsRef]("vela/platform", "platform.#Definition", PlatformDefinitionReturnsAt)

// PlatformAddonsParams is what PlatformAddons takes.
type PlatformAddonsParams struct {
	sdk.ValOf[PlatformAddonsParams] `json:"-"`
}

// PlatformAddonsParamsRef reads a PlatformAddonsParams through its fields.
type PlatformAddonsParamsRef struct{ sdk.Ref[PlatformAddonsParams] }

// PlatformAddonsParamsAt reads r through its fields.
func PlatformAddonsParamsAt(r sdk.Ref[PlatformAddonsParams]) PlatformAddonsParamsRef {
	return PlatformAddonsParamsRef{r}
}

// PlatformAddonsReturns is what PlatformAddons returns.
type PlatformAddonsReturns struct {
	sdk.ValOf[PlatformAddonsReturns] `json:"-"`
	Addons                           sdk.Val[[]any] `json:"addons,omitzero"`
}

// PlatformAddonsReturnsRef reads a PlatformAddonsReturns through its fields.
type PlatformAddonsReturnsRef struct{ sdk.Ref[PlatformAddonsReturns] }

// PlatformAddonsReturnsAt reads r through its fields.
func PlatformAddonsReturnsAt(r sdk.Ref[PlatformAddonsReturns]) PlatformAddonsReturnsRef {
	return PlatformAddonsReturnsRef{r}
}

func (r PlatformAddonsReturnsRef) Addons() sdk.Ref[[]any] { return sdk.Child[[]any](r.Ref, "addons") }

// PlatformAddons is the action platform.#Addons of vela/platform.
var PlatformAddons = sdk.NewAction[PlatformAddonsParams, PlatformAddonsReturns, PlatformAddonsReturnsRef]("vela/platform", "platform.#Addons", PlatformAddonsReturnsAt)

// PlatformAddonParams is what PlatformAddon takes.
type PlatformAddonParams struct {
	sdk.ValOf[PlatformAddonParams] `json:"-"`
	// Name of the addon
	Name sdk.Val[string] `json:"name,omitzero"`
}

// PlatformAddonParamsRef reads a PlatformAddonParams through its fields.
type PlatformAddonParamsRef struct{ sdk.Ref[PlatformAddonParams] }

// PlatformAddonParamsAt reads r through its fields.
func PlatformAddonParamsAt(r sdk.Ref[PlatformAddonParams]) PlatformAddonParamsRef {
	return PlatformAddonParamsRef{r}
}

func (r PlatformAddonParamsRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

// PlatformAddonReturns is what PlatformAddon returns.
type PlatformAddonReturns struct {
	sdk.ValOf[PlatformAddonReturns] `json:"-"`
	// Whether the addon is enabled. Every other field is empty when it is not
	Found sdk.Val[bool] `json:"found,omitzero"`
}

// PlatformAddonReturnsRef reads a PlatformAddonReturns through its fields.
type PlatformAddonReturnsRef struct{ sdk.Ref[PlatformAddonReturns] }

// PlatformAddonReturnsAt reads r through its fields.
func PlatformAddonReturnsAt(r sdk.Ref[PlatformAddonReturns]) PlatformAddonReturnsRef {
	return PlatformAddonReturnsRef{r}
}

func (r PlatformAddonReturnsRef) Found() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "found") }

// PlatformAddon is the action platform.#Addon of vela/platform.
var PlatformAddon = sdk.NewAction[PlatformAddonParams, PlatformAddonReturns, PlatformAddonReturnsRef]("vela/platform", "platform.#Addon", PlatformAddonReturnsAt)

// PlatformCratesParams is what PlatformCrates takes.
type PlatformCratesParams struct {
	sdk.ValOf[PlatformCratesParams] `json:"-"`
}

// PlatformCratesParamsRef reads a PlatformCratesParams through its fields.
type PlatformCratesParamsRef struct{ sdk.Ref[PlatformCratesParams] }

// PlatformCratesParamsAt reads r through its fields.
func PlatformCratesParamsAt(r sdk.Ref[PlatformCratesParams]) PlatformCratesParamsRef {
	return PlatformCratesParamsRef{r}
}

// PlatformCratesReturnsCratesLines is generated.
type PlatformCratesReturnsCratesLines struct {
	sdk.ValOf[PlatformCratesReturnsCratesLines] `json:"-"`
	// The line, such as v1alpha1
	ApiVersion sdk.Val[string] `json:"apiVersion,omitzero"`
	// installed, pending, deprecated, retired or off
	State sdk.Val[string] `json:"state,omitzero"`
	// The definitions installed, as an Application names them
	Definitions sdk.Val[[]string] `json:"definitions,omitzero"`
}

// PlatformCratesReturnsCratesLinesRef reads a PlatformCratesReturnsCratesLines through its fields.
type PlatformCratesReturnsCratesLinesRef struct {
	sdk.Ref[PlatformCratesReturnsCratesLines]
}

// PlatformCratesReturnsCratesLinesAt reads r through its fields.
func PlatformCratesReturnsCratesLinesAt(r sdk.Ref[PlatformCratesReturnsCratesLines]) PlatformCratesReturnsCratesLinesRef {
	return PlatformCratesReturnsCratesLinesRef{r}
}

func (r PlatformCratesReturnsCratesLinesRef) ApiVersion() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "apiVersion")
}

func (r PlatformCratesReturnsCratesLinesRef) State() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "state")
}

func (r PlatformCratesReturnsCratesLinesRef) Definitions() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "definitions")
}

// PlatformCratesReturnsCrates is generated.
type PlatformCratesReturnsCrates struct {
	sdk.ValOf[PlatformCratesReturnsCrates] `json:"-"`
	Name                                   sdk.Val[string] `json:"name,omitzero"`
	// The version installed. Empty when its definitions were applied by hand
	Version sdk.Val[string] `json:"version,omitzero"`
	// The crate registry it came from
	Registry sdk.Val[string] `json:"registry,omitzero"`
	// The addon that installed it, empty when none did
	Addon sdk.Val[string]                             `json:"addon,omitzero"`
	Lines sdk.Val[[]PlatformCratesReturnsCratesLines] `json:"lines,omitzero"`
}

// PlatformCratesReturnsCratesRef reads a PlatformCratesReturnsCrates through its fields.
type PlatformCratesReturnsCratesRef struct {
	sdk.Ref[PlatformCratesReturnsCrates]
}

// PlatformCratesReturnsCratesAt reads r through its fields.
func PlatformCratesReturnsCratesAt(r sdk.Ref[PlatformCratesReturnsCrates]) PlatformCratesReturnsCratesRef {
	return PlatformCratesReturnsCratesRef{r}
}

func (r PlatformCratesReturnsCratesRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r PlatformCratesReturnsCratesRef) Version() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "version")
}

func (r PlatformCratesReturnsCratesRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r PlatformCratesReturnsCratesRef) Addon() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "addon")
}

func (r PlatformCratesReturnsCratesRef) Lines() sdk.Ref[[]PlatformCratesReturnsCratesLines] {
	return sdk.Child[[]PlatformCratesReturnsCratesLines](r.Ref, "lines")
}

// PlatformCratesReturns is what PlatformCrates returns.
type PlatformCratesReturns struct {
	sdk.ValOf[PlatformCratesReturns] `json:"-"`
	Crates                           sdk.Val[[]PlatformCratesReturnsCrates] `json:"crates,omitzero"`
}

// PlatformCratesReturnsRef reads a PlatformCratesReturns through its fields.
type PlatformCratesReturnsRef struct{ sdk.Ref[PlatformCratesReturns] }

// PlatformCratesReturnsAt reads r through its fields.
func PlatformCratesReturnsAt(r sdk.Ref[PlatformCratesReturns]) PlatformCratesReturnsRef {
	return PlatformCratesReturnsRef{r}
}

func (r PlatformCratesReturnsRef) Crates() sdk.Ref[[]PlatformCratesReturnsCrates] {
	return sdk.Child[[]PlatformCratesReturnsCrates](r.Ref, "crates")
}

// PlatformCrates is the action platform.#Crates of vela/platform.
var PlatformCrates = sdk.NewAction[PlatformCratesParams, PlatformCratesReturns, PlatformCratesReturnsRef]("vela/platform", "platform.#Crates", PlatformCratesReturnsAt)

// RegistryReadFileParams is what RegistryReadFile takes.
type RegistryReadFileParams struct {
	sdk.ValOf[RegistryReadFileParams] `json:"-"`
	// Name of a registry configured in this cluster, as listed by `vela registry ls`
	Registry sdk.Val[string] `json:"registry,omitzero"`
	// Path of the file within the registry, relative to the registry's own root path
	Path sdk.Val[string] `json:"path,omitzero"`
	// Branch, tag or commit to read at. Defaults to whatever the registry's URL pinned.
	Ref sdk.Val[string] `json:"ref,omitzero"`
}

// RegistryReadFileParamsRef reads a RegistryReadFileParams through its fields.
type RegistryReadFileParamsRef struct {
	sdk.Ref[RegistryReadFileParams]
}

// RegistryReadFileParamsAt reads r through its fields.
func RegistryReadFileParamsAt(r sdk.Ref[RegistryReadFileParams]) RegistryReadFileParamsRef {
	return RegistryReadFileParamsRef{r}
}

func (r RegistryReadFileParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r RegistryReadFileParamsRef) Path() sdk.Ref[string] { return sdk.Child[string](r.Ref, "path") }

func (r RegistryReadFileParamsRef) Ref_() sdk.Ref[string] { return sdk.Child[string](r.Ref, "ref") }

// RegistryReadFileReturns is what RegistryReadFile returns.
type RegistryReadFileReturns struct {
	sdk.ValOf[RegistryReadFileReturns] `json:"-"`
	// The file contents, verbatim. Empty when found is false.
	Content sdk.Val[string] `json:"content,omitzero"`
	// Whether the registry had the file. A missing file is reported here rather than as an error, so an optional file can be read and fallen back on.
	Found sdk.Val[bool] `json:"found,omitzero"`
}

// RegistryReadFileReturnsRef reads a RegistryReadFileReturns through its fields.
type RegistryReadFileReturnsRef struct {
	sdk.Ref[RegistryReadFileReturns]
}

// RegistryReadFileReturnsAt reads r through its fields.
func RegistryReadFileReturnsAt(r sdk.Ref[RegistryReadFileReturns]) RegistryReadFileReturnsRef {
	return RegistryReadFileReturnsRef{r}
}

func (r RegistryReadFileReturnsRef) Content() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "content")
}

func (r RegistryReadFileReturnsRef) Found() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "found") }

// RegistryReadFile is the action registry.#ReadFile of vela/registry.
var RegistryReadFile = sdk.NewAction[RegistryReadFileParams, RegistryReadFileReturns, RegistryReadFileReturnsRef]("vela/registry", "registry.#ReadFile", RegistryReadFileReturnsAt)

// RegistryMustReadFileParams is what RegistryMustReadFile takes.
type RegistryMustReadFileParams struct {
	sdk.ValOf[RegistryMustReadFileParams] `json:"-"`
	Registry                              sdk.Val[string] `json:"registry,omitzero"`
	Path                                  sdk.Val[string] `json:"path,omitzero"`
	Ref                                   sdk.Val[string] `json:"ref,omitzero"`
}

// RegistryMustReadFileParamsRef reads a RegistryMustReadFileParams through its fields.
type RegistryMustReadFileParamsRef struct {
	sdk.Ref[RegistryMustReadFileParams]
}

// RegistryMustReadFileParamsAt reads r through its fields.
func RegistryMustReadFileParamsAt(r sdk.Ref[RegistryMustReadFileParams]) RegistryMustReadFileParamsRef {
	return RegistryMustReadFileParamsRef{r}
}

func (r RegistryMustReadFileParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r RegistryMustReadFileParamsRef) Path() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "path")
}

func (r RegistryMustReadFileParamsRef) Ref_() sdk.Ref[string] { return sdk.Child[string](r.Ref, "ref") }

// RegistryMustReadFileReturns is what RegistryMustReadFile returns.
type RegistryMustReadFileReturns struct {
	sdk.ValOf[RegistryMustReadFileReturns] `json:"-"`
	Content                                sdk.Val[any]  `json:"content,omitzero"`
	Found                                  sdk.Val[bool] `json:"found,omitzero"`
}

// RegistryMustReadFileReturnsRef reads a RegistryMustReadFileReturns through its fields.
type RegistryMustReadFileReturnsRef struct {
	sdk.Ref[RegistryMustReadFileReturns]
}

// RegistryMustReadFileReturnsAt reads r through its fields.
func RegistryMustReadFileReturnsAt(r sdk.Ref[RegistryMustReadFileReturns]) RegistryMustReadFileReturnsRef {
	return RegistryMustReadFileReturnsRef{r}
}

func (r RegistryMustReadFileReturnsRef) Content() sdk.Ref[any] {
	return sdk.Child[any](r.Ref, "content")
}

func (r RegistryMustReadFileReturnsRef) Found() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "found") }

// RegistryMustReadFile is the action registry.#MustReadFile of vela/registry.
var RegistryMustReadFile = sdk.NewAction[RegistryMustReadFileParams, RegistryMustReadFileReturns, RegistryMustReadFileReturnsRef]("vela/registry", "registry.#MustReadFile", RegistryMustReadFileReturnsAt)

// RegistryChartVersionsParams is what RegistryChartVersions takes.
type RegistryChartVersionsParams struct {
	sdk.ValOf[RegistryChartVersionsParams] `json:"-"`
	// Name of a Helm repository registry
	Registry sdk.Val[string] `json:"registry,omitzero"`
	// The chart
	Chart sdk.Val[string] `json:"chart,omitzero"`
}

// RegistryChartVersionsParamsRef reads a RegistryChartVersionsParams through its fields.
type RegistryChartVersionsParamsRef struct {
	sdk.Ref[RegistryChartVersionsParams]
}

// RegistryChartVersionsParamsAt reads r through its fields.
func RegistryChartVersionsParamsAt(r sdk.Ref[RegistryChartVersionsParams]) RegistryChartVersionsParamsRef {
	return RegistryChartVersionsParamsRef{r}
}

func (r RegistryChartVersionsParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r RegistryChartVersionsParamsRef) Chart() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "chart")
}

// RegistryChartVersionsReturns is what RegistryChartVersions returns.
type RegistryChartVersionsReturns struct {
	sdk.ValOf[RegistryChartVersionsReturns] `json:"-"`
	Versions                                sdk.Val[[]string] `json:"versions,omitzero"`
}

// RegistryChartVersionsReturnsRef reads a RegistryChartVersionsReturns through its fields.
type RegistryChartVersionsReturnsRef struct {
	sdk.Ref[RegistryChartVersionsReturns]
}

// RegistryChartVersionsReturnsAt reads r through its fields.
func RegistryChartVersionsReturnsAt(r sdk.Ref[RegistryChartVersionsReturns]) RegistryChartVersionsReturnsRef {
	return RegistryChartVersionsReturnsRef{r}
}

func (r RegistryChartVersionsReturnsRef) Versions() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "versions")
}

// RegistryChartVersions is the action registry.#ChartVersions of vela/registry.
var RegistryChartVersions = sdk.NewAction[RegistryChartVersionsParams, RegistryChartVersionsReturns, RegistryChartVersionsReturnsRef]("vela/registry", "registry.#ChartVersions", RegistryChartVersionsReturnsAt)

// RegistryTagsParams is what RegistryTags takes.
type RegistryTagsParams struct {
	sdk.ValOf[RegistryTagsParams] `json:"-"`
	// Name of an OCI registry
	Registry sdk.Val[string] `json:"registry,omitzero"`
	// The repository within it
	Repository sdk.Val[string] `json:"repository,omitzero"`
}

// RegistryTagsParamsRef reads a RegistryTagsParams through its fields.
type RegistryTagsParamsRef struct{ sdk.Ref[RegistryTagsParams] }

// RegistryTagsParamsAt reads r through its fields.
func RegistryTagsParamsAt(r sdk.Ref[RegistryTagsParams]) RegistryTagsParamsRef {
	return RegistryTagsParamsRef{r}
}

func (r RegistryTagsParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r RegistryTagsParamsRef) Repository() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "repository")
}

// RegistryTagsReturns is what RegistryTags returns.
type RegistryTagsReturns struct {
	sdk.ValOf[RegistryTagsReturns] `json:"-"`
	Tags                           sdk.Val[[]string] `json:"tags,omitzero"`
}

// RegistryTagsReturnsRef reads a RegistryTagsReturns through its fields.
type RegistryTagsReturnsRef struct{ sdk.Ref[RegistryTagsReturns] }

// RegistryTagsReturnsAt reads r through its fields.
func RegistryTagsReturnsAt(r sdk.Ref[RegistryTagsReturns]) RegistryTagsReturnsRef {
	return RegistryTagsReturnsRef{r}
}

func (r RegistryTagsReturnsRef) Tags() sdk.Ref[[]string] { return sdk.Child[[]string](r.Ref, "tags") }

// RegistryTags is the action registry.#Tags of vela/registry.
var RegistryTags = sdk.NewAction[RegistryTagsParams, RegistryTagsReturns, RegistryTagsReturnsRef]("vela/registry", "registry.#Tags", RegistryTagsReturnsAt)

// RegistryDigestParams is what RegistryDigest takes.
type RegistryDigestParams struct {
	sdk.ValOf[RegistryDigestParams] `json:"-"`
	// Name of an OCI registry
	Registry sdk.Val[string] `json:"registry,omitzero"`
	// The repository within it
	Repository sdk.Val[string] `json:"repository,omitzero"`
	// The tag
	Tag sdk.Val[string] `json:"tag,omitzero"`
}

// RegistryDigestParamsRef reads a RegistryDigestParams through its fields.
type RegistryDigestParamsRef struct{ sdk.Ref[RegistryDigestParams] }

// RegistryDigestParamsAt reads r through its fields.
func RegistryDigestParamsAt(r sdk.Ref[RegistryDigestParams]) RegistryDigestParamsRef {
	return RegistryDigestParamsRef{r}
}

func (r RegistryDigestParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r RegistryDigestParamsRef) Repository() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "repository")
}

func (r RegistryDigestParamsRef) Tag() sdk.Ref[string] { return sdk.Child[string](r.Ref, "tag") }

// RegistryDigestReturns is what RegistryDigest returns.
type RegistryDigestReturns struct {
	sdk.ValOf[RegistryDigestReturns] `json:"-"`
	Digest                           sdk.Val[string] `json:"digest,omitzero"`
}

// RegistryDigestReturnsRef reads a RegistryDigestReturns through its fields.
type RegistryDigestReturnsRef struct{ sdk.Ref[RegistryDigestReturns] }

// RegistryDigestReturnsAt reads r through its fields.
func RegistryDigestReturnsAt(r sdk.Ref[RegistryDigestReturns]) RegistryDigestReturnsRef {
	return RegistryDigestReturnsRef{r}
}

func (r RegistryDigestReturnsRef) Digest() sdk.Ref[string] { return sdk.Child[string](r.Ref, "digest") }

// RegistryDigest is the action registry.#Digest of vela/registry.
var RegistryDigest = sdk.NewAction[RegistryDigestParams, RegistryDigestReturns, RegistryDigestReturnsRef]("vela/registry", "registry.#Digest", RegistryDigestReturnsAt)

// RegistryRefsParams is what RegistryRefs takes.
type RegistryRefsParams struct {
	sdk.ValOf[RegistryRefsParams] `json:"-"`
	// Name of a git registry
	Registry sdk.Val[string] `json:"registry,omitzero"`
}

// RegistryRefsParamsRef reads a RegistryRefsParams through its fields.
type RegistryRefsParamsRef struct{ sdk.Ref[RegistryRefsParams] }

// RegistryRefsParamsAt reads r through its fields.
func RegistryRefsParamsAt(r sdk.Ref[RegistryRefsParams]) RegistryRefsParamsRef {
	return RegistryRefsParamsRef{r}
}

func (r RegistryRefsParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

// RegistryRefsReturns is what RegistryRefs returns.
type RegistryRefsReturns struct {
	sdk.ValOf[RegistryRefsReturns] `json:"-"`
	// The branch the registry's URL names, or else the remote's default
	Branch   sdk.Val[string]            `json:"branch,omitzero"`
	Branches sdk.Val[map[string]string] `json:"branches,omitzero"`
	Tags     sdk.Val[map[string]string] `json:"tags,omitzero"`
}

// RegistryRefsReturnsRef reads a RegistryRefsReturns through its fields.
type RegistryRefsReturnsRef struct{ sdk.Ref[RegistryRefsReturns] }

// RegistryRefsReturnsAt reads r through its fields.
func RegistryRefsReturnsAt(r sdk.Ref[RegistryRefsReturns]) RegistryRefsReturnsRef {
	return RegistryRefsReturnsRef{r}
}

func (r RegistryRefsReturnsRef) Branch() sdk.Ref[string] { return sdk.Child[string](r.Ref, "branch") }

func (r RegistryRefsReturnsRef) Branches() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "branches")
}

func (r RegistryRefsReturnsRef) Tags() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "tags")
}

// RegistryRefs is the action registry.#Refs of vela/registry.
var RegistryRefs = sdk.NewAction[RegistryRefsParams, RegistryRefsReturns, RegistryRefsReturnsRef]("vela/registry", "registry.#Refs", RegistryRefsReturnsAt)

// RegistryCrateVersionsParams is what RegistryCrateVersions takes.
type RegistryCrateVersionsParams struct {
	sdk.ValOf[RegistryCrateVersionsParams] `json:"-"`
	// Name of the registry
	Registry sdk.Val[string] `json:"registry,omitzero"`
	// The crate
	Crate sdk.Val[string] `json:"crate,omitzero"`
}

// RegistryCrateVersionsParamsRef reads a RegistryCrateVersionsParams through its fields.
type RegistryCrateVersionsParamsRef struct {
	sdk.Ref[RegistryCrateVersionsParams]
}

// RegistryCrateVersionsParamsAt reads r through its fields.
func RegistryCrateVersionsParamsAt(r sdk.Ref[RegistryCrateVersionsParams]) RegistryCrateVersionsParamsRef {
	return RegistryCrateVersionsParamsRef{r}
}

func (r RegistryCrateVersionsParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r RegistryCrateVersionsParamsRef) Crate() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "crate")
}

// RegistryCrateVersionsReturns is what RegistryCrateVersions returns.
type RegistryCrateVersionsReturns struct {
	sdk.ValOf[RegistryCrateVersionsReturns] `json:"-"`
	Versions                                sdk.Val[[]string] `json:"versions,omitzero"`
}

// RegistryCrateVersionsReturnsRef reads a RegistryCrateVersionsReturns through its fields.
type RegistryCrateVersionsReturnsRef struct {
	sdk.Ref[RegistryCrateVersionsReturns]
}

// RegistryCrateVersionsReturnsAt reads r through its fields.
func RegistryCrateVersionsReturnsAt(r sdk.Ref[RegistryCrateVersionsReturns]) RegistryCrateVersionsReturnsRef {
	return RegistryCrateVersionsReturnsRef{r}
}

func (r RegistryCrateVersionsReturnsRef) Versions() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "versions")
}

// RegistryCrateVersions is the action registry.#CrateVersions of vela/registry.
var RegistryCrateVersions = sdk.NewAction[RegistryCrateVersionsParams, RegistryCrateVersionsReturns, RegistryCrateVersionsReturnsRef]("vela/registry", "registry.#CrateVersions", RegistryCrateVersionsReturnsAt)

// RegistryAddonVersionsParams is what RegistryAddonVersions takes.
type RegistryAddonVersionsParams struct {
	sdk.ValOf[RegistryAddonVersionsParams] `json:"-"`
	// Name of the addon registry
	Registry sdk.Val[string] `json:"registry,omitzero"`
	// The addon
	Addon sdk.Val[string] `json:"addon,omitzero"`
}

// RegistryAddonVersionsParamsRef reads a RegistryAddonVersionsParams through its fields.
type RegistryAddonVersionsParamsRef struct {
	sdk.Ref[RegistryAddonVersionsParams]
}

// RegistryAddonVersionsParamsAt reads r through its fields.
func RegistryAddonVersionsParamsAt(r sdk.Ref[RegistryAddonVersionsParams]) RegistryAddonVersionsParamsRef {
	return RegistryAddonVersionsParamsRef{r}
}

func (r RegistryAddonVersionsParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r RegistryAddonVersionsParamsRef) Addon() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "addon")
}

// RegistryAddonVersionsReturns is what RegistryAddonVersions returns.
type RegistryAddonVersionsReturns struct {
	sdk.ValOf[RegistryAddonVersionsReturns] `json:"-"`
	Versions                                sdk.Val[[]string] `json:"versions,omitzero"`
}

// RegistryAddonVersionsReturnsRef reads a RegistryAddonVersionsReturns through its fields.
type RegistryAddonVersionsReturnsRef struct {
	sdk.Ref[RegistryAddonVersionsReturns]
}

// RegistryAddonVersionsReturnsAt reads r through its fields.
func RegistryAddonVersionsReturnsAt(r sdk.Ref[RegistryAddonVersionsReturns]) RegistryAddonVersionsReturnsRef {
	return RegistryAddonVersionsReturnsRef{r}
}

func (r RegistryAddonVersionsReturnsRef) Versions() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "versions")
}

// RegistryAddonVersions is the action registry.#AddonVersions of vela/registry.
var RegistryAddonVersions = sdk.NewAction[RegistryAddonVersionsParams, RegistryAddonVersionsReturns, RegistryAddonVersionsReturnsRef]("vela/registry", "registry.#AddonVersions", RegistryAddonVersionsReturnsAt)

// RegistryPathCommitParams is what RegistryPathCommit takes.
type RegistryPathCommitParams struct {
	sdk.ValOf[RegistryPathCommitParams] `json:"-"`
	// Name of a git registry
	Registry sdk.Val[string] `json:"registry,omitzero"`
	// The branch
	Ref sdk.Val[string] `json:"ref,omitzero"`
	// A file or directory in the repository, such as deploy/prod
	Path sdk.Val[string] `json:"path,omitzero"`
}

// RegistryPathCommitParamsRef reads a RegistryPathCommitParams through its fields.
type RegistryPathCommitParamsRef struct {
	sdk.Ref[RegistryPathCommitParams]
}

// RegistryPathCommitParamsAt reads r through its fields.
func RegistryPathCommitParamsAt(r sdk.Ref[RegistryPathCommitParams]) RegistryPathCommitParamsRef {
	return RegistryPathCommitParamsRef{r}
}

func (r RegistryPathCommitParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r RegistryPathCommitParamsRef) Ref_() sdk.Ref[string] { return sdk.Child[string](r.Ref, "ref") }

func (r RegistryPathCommitParamsRef) Path() sdk.Ref[string] { return sdk.Child[string](r.Ref, "path") }

// RegistryPathCommitReturns is what RegistryPathCommit returns.
type RegistryPathCommitReturns struct {
	sdk.ValOf[RegistryPathCommitReturns] `json:"-"`
	// The newest commit that changed the path; empty if none within the commits read
	Commit sdk.Val[string] `json:"commit,omitzero"`
	// The path's git object at the branch's tip
	Tree sdk.Val[string] `json:"tree,omitzero"`
}

// RegistryPathCommitReturnsRef reads a RegistryPathCommitReturns through its fields.
type RegistryPathCommitReturnsRef struct {
	sdk.Ref[RegistryPathCommitReturns]
}

// RegistryPathCommitReturnsAt reads r through its fields.
func RegistryPathCommitReturnsAt(r sdk.Ref[RegistryPathCommitReturns]) RegistryPathCommitReturnsRef {
	return RegistryPathCommitReturnsRef{r}
}

func (r RegistryPathCommitReturnsRef) Commit() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "commit")
}

func (r RegistryPathCommitReturnsRef) Tree() sdk.Ref[string] { return sdk.Child[string](r.Ref, "tree") }

// RegistryPathCommit is the action registry.#PathCommit of vela/registry.
var RegistryPathCommit = sdk.NewAction[RegistryPathCommitParams, RegistryPathCommitReturns, RegistryPathCommitReturnsRef]("vela/registry", "registry.#PathCommit", RegistryPathCommitReturnsAt)

// VelaconfigReadParams is what VelaconfigRead takes.
type VelaconfigReadParams struct {
	sdk.ValOf[VelaconfigReadParams] `json:"-"`
	// Name of the Config
	Name sdk.Val[string] `json:"name,omitzero"`
	// Namespace it lives in. Defaults to vela-system.
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// VelaconfigReadParamsRef reads a VelaconfigReadParams through its fields.
type VelaconfigReadParamsRef struct{ sdk.Ref[VelaconfigReadParams] }

// VelaconfigReadParamsAt reads r through its fields.
func VelaconfigReadParamsAt(r sdk.Ref[VelaconfigReadParams]) VelaconfigReadParamsRef {
	return VelaconfigReadParamsRef{r}
}

func (r VelaconfigReadParamsRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

func (r VelaconfigReadParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// VelaconfigReadReturnsTemplate is generated.
type VelaconfigReadReturnsTemplate struct {
	sdk.ValOf[VelaconfigReadReturnsTemplate] `json:"-"`
	Name                                     sdk.Val[string] `json:"name,omitzero"`
	Namespace                                sdk.Val[string] `json:"namespace,omitzero"`
}

// VelaconfigReadReturnsTemplateRef reads a VelaconfigReadReturnsTemplate through its fields.
type VelaconfigReadReturnsTemplateRef struct {
	sdk.Ref[VelaconfigReadReturnsTemplate]
}

// VelaconfigReadReturnsTemplateAt reads r through its fields.
func VelaconfigReadReturnsTemplateAt(r sdk.Ref[VelaconfigReadReturnsTemplate]) VelaconfigReadReturnsTemplateRef {
	return VelaconfigReadReturnsTemplateRef{r}
}

func (r VelaconfigReadReturnsTemplateRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r VelaconfigReadReturnsTemplateRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// VelaconfigReadReturns is what VelaconfigRead returns.
type VelaconfigReadReturns struct {
	sdk.ValOf[VelaconfigReadReturns] `json:"-"`
	// The properties the Config was created with
	Properties sdk.Val[map[string]any] `json:"properties,omitzero"`
	// The ConfigTemplate it was rendered from
	Template sdk.Val[VelaconfigReadReturnsTemplate] `json:"template,omitzero"`
	// Reference to the Secret the template's `output` rendered into
	Output sdk.Val[any] `json:"output,omitzero"`
	// References to the template's `outputs`, under the names it gave them
	Outputs sdk.Val[map[string]any] `json:"outputs,omitzero"`
}

// VelaconfigReadReturnsRef reads a VelaconfigReadReturns through its fields.
type VelaconfigReadReturnsRef struct{ sdk.Ref[VelaconfigReadReturns] }

// VelaconfigReadReturnsAt reads r through its fields.
func VelaconfigReadReturnsAt(r sdk.Ref[VelaconfigReadReturns]) VelaconfigReadReturnsRef {
	return VelaconfigReadReturnsRef{r}
}

func (r VelaconfigReadReturnsRef) Properties() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "properties")
}

func (r VelaconfigReadReturnsRef) Template() VelaconfigReadReturnsTemplateRef {
	return VelaconfigReadReturnsTemplateAt(sdk.Child[VelaconfigReadReturnsTemplate](r.Ref, "template"))
}

func (r VelaconfigReadReturnsRef) Output() sdk.Ref[any] { return sdk.Child[any](r.Ref, "output") }

func (r VelaconfigReadReturnsRef) Outputs() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "outputs")
}

// VelaconfigRead is the action velaconfig.#Read of vela/velaconfig.
var VelaconfigRead = sdk.NewAction[VelaconfigReadParams, VelaconfigReadReturns, VelaconfigReadReturnsRef]("vela/velaconfig", "velaconfig.#Read", VelaconfigReadReturnsAt)

// ApplicationSummary is the definition application.#Summary of vela/application.
var ApplicationSummary = sdk.NewPackageSchema("vela/application", "application.#Summary")

// ApplicationStep is the definition application.#Step of vela/application.
var ApplicationStep = sdk.NewPackageSchema("vela/application", "application.#Step")

// ClusterCluster is the definition cluster.#Cluster of vela/cluster.
var ClusterCluster = sdk.NewPackageSchema("vela/cluster", "cluster.#Cluster")

// ConfigSummary is the definition config.#Summary of vela/config.
var ConfigSummary = sdk.NewPackageSchema("vela/config", "config.#Summary")

// ConfigTemplateSummary is the definition config.#TemplateSummary of vela/config.
var ConfigTemplateSummary = sdk.NewPackageSchema("vela/config", "config.#TemplateSummary")

// ConfigObjectRef is the definition config.#ObjectRef of vela/config.
var ConfigObjectRef = sdk.NewPackageSchema("vela/config", "config.#ObjectRef")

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

// PlatformInstalledDefinition is the definition platform.#InstalledDefinition of vela/platform.
var PlatformInstalledDefinition = sdk.NewPackageSchema("vela/platform", "platform.#InstalledDefinition")

// PlatformEnabledAddon is the definition platform.#EnabledAddon of vela/platform.
var PlatformEnabledAddon = sdk.NewPackageSchema("vela/platform", "platform.#EnabledAddon")

// VelaconfigObjectRef is the definition velaconfig.#ObjectRef of vela/velaconfig.
var VelaconfigObjectRef = sdk.NewPackageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
