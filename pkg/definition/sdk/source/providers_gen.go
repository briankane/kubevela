// Code generated from the provider packages; DO NOT EDIT.

package source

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

// HttpDoParamsRequest is generated.
type HttpDoParamsRequest struct {
	sdk.ValOf[HttpDoParamsRequest] `json:"-"`
	// The request body
	Body sdk.Val[string] `json:"body,omitzero"`
	// The header of the request
	Header sdk.Val[map[string]string] `json:"header,omitzero"`
	// The trailer of the request
	Trailer sdk.Val[map[string]string] `json:"trailer,omitzero"`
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

// VelaconfigObjectRef is the definition velaconfig.#ObjectRef of vela/velaconfig.
var VelaconfigObjectRef = sdk.NewPackageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
