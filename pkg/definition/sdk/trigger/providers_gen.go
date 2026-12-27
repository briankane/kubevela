// Code generated from the provider packages; DO NOT EDIT.

package trigger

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

// ClusterHealthParams is what ClusterHealth takes.
type ClusterHealthParams struct {
	sdk.ValOf[ClusterHealthParams] `json:"-"`
}

// ClusterHealthParamsRef reads a ClusterHealthParams through its fields.
type ClusterHealthParamsRef struct{ sdk.Ref[ClusterHealthParams] }

// ClusterHealthParamsAt reads r through its fields.
func ClusterHealthParamsAt(r sdk.Ref[ClusterHealthParams]) ClusterHealthParamsRef {
	return ClusterHealthParamsRef{r}
}

// ClusterHealthReturnsClusters is generated.
type ClusterHealthReturnsClusters struct {
	sdk.ValOf[ClusterHealthReturnsClusters] `json:"-"`
	// The cluster's name
	Name sdk.Val[string] `json:"name,omitzero"`
	// Whether it answered the latest probe
	Healthy sdk.Val[bool] `json:"healthy,omitzero"`
	// When it last turned healthy or unhealthy, RFC 3339
	Since sdk.Val[string] `json:"since,omitzero"`
	// How many seconds it has been so
	Seconds sdk.Val[int] `json:"seconds,omitzero"`
	// The cluster's labels
	Labels sdk.Val[map[string]string] `json:"labels,omitzero"`
}

// ClusterHealthReturnsClustersRef reads a ClusterHealthReturnsClusters through its fields.
type ClusterHealthReturnsClustersRef struct {
	sdk.Ref[ClusterHealthReturnsClusters]
}

// ClusterHealthReturnsClustersAt reads r through its fields.
func ClusterHealthReturnsClustersAt(r sdk.Ref[ClusterHealthReturnsClusters]) ClusterHealthReturnsClustersRef {
	return ClusterHealthReturnsClustersRef{r}
}

func (r ClusterHealthReturnsClustersRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r ClusterHealthReturnsClustersRef) Healthy() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "healthy")
}

func (r ClusterHealthReturnsClustersRef) Since() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "since")
}

func (r ClusterHealthReturnsClustersRef) Seconds() sdk.Ref[int] {
	return sdk.Child[int](r.Ref, "seconds")
}

func (r ClusterHealthReturnsClustersRef) Labels() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "labels")
}

// ClusterHealthReturns is what ClusterHealth returns.
type ClusterHealthReturns struct {
	sdk.ValOf[ClusterHealthReturns] `json:"-"`
	// Whether vela-core is probing the clusters
	Probing  sdk.Val[bool]                           `json:"probing,omitzero"`
	Clusters sdk.Val[[]ClusterHealthReturnsClusters] `json:"clusters,omitzero"`
}

// ClusterHealthReturnsRef reads a ClusterHealthReturns through its fields.
type ClusterHealthReturnsRef struct{ sdk.Ref[ClusterHealthReturns] }

// ClusterHealthReturnsAt reads r through its fields.
func ClusterHealthReturnsAt(r sdk.Ref[ClusterHealthReturns]) ClusterHealthReturnsRef {
	return ClusterHealthReturnsRef{r}
}

func (r ClusterHealthReturnsRef) Probing() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "probing") }

func (r ClusterHealthReturnsRef) Clusters() sdk.Ref[[]ClusterHealthReturnsClusters] {
	return sdk.Child[[]ClusterHealthReturnsClusters](r.Ref, "clusters")
}

// ClusterHealth is the action cluster.#Health of vela/cluster.
var ClusterHealth = sdk.NewAction[ClusterHealthParams, ClusterHealthReturns, ClusterHealthReturnsRef]("vela/cluster", "cluster.#Health", ClusterHealthReturnsAt)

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

// PrometheusQueryParams is what PrometheusQuery takes.
type PrometheusQueryParams struct {
	sdk.ValOf[PrometheusQueryParams] `json:"-"`
	// A Config in vela-system whose url property is the Prometheus
	Config sdk.Val[string] `json:"config,omitzero"`
	// The PromQL query
	Query sdk.Val[string] `json:"query,omitzero"`
}

// PrometheusQueryParamsRef reads a PrometheusQueryParams through its fields.
type PrometheusQueryParamsRef struct{ sdk.Ref[PrometheusQueryParams] }

// PrometheusQueryParamsAt reads r through its fields.
func PrometheusQueryParamsAt(r sdk.Ref[PrometheusQueryParams]) PrometheusQueryParamsRef {
	return PrometheusQueryParamsRef{r}
}

func (r PrometheusQueryParamsRef) Config() sdk.Ref[string] { return sdk.Child[string](r.Ref, "config") }

func (r PrometheusQueryParamsRef) Query() sdk.Ref[string] { return sdk.Child[string](r.Ref, "query") }

// PrometheusQueryReturns is what PrometheusQuery returns.
type PrometheusQueryReturns struct {
	sdk.ValOf[PrometheusQueryReturns] `json:"-"`
	// scalar or vector
	ResultType sdk.Val[string] `json:"resultType,omitzero"`
	// The first sample's value, as Prometheus writes it; empty with no samples
	Value sdk.Val[string] `json:"value,omitzero"`
	// How many samples the result has
	Samples sdk.Val[int] `json:"samples,omitzero"`
}

// PrometheusQueryReturnsRef reads a PrometheusQueryReturns through its fields.
type PrometheusQueryReturnsRef struct {
	sdk.Ref[PrometheusQueryReturns]
}

// PrometheusQueryReturnsAt reads r through its fields.
func PrometheusQueryReturnsAt(r sdk.Ref[PrometheusQueryReturns]) PrometheusQueryReturnsRef {
	return PrometheusQueryReturnsRef{r}
}

func (r PrometheusQueryReturnsRef) ResultType() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "resultType")
}

func (r PrometheusQueryReturnsRef) Value() sdk.Ref[string] { return sdk.Child[string](r.Ref, "value") }

func (r PrometheusQueryReturnsRef) Samples() sdk.Ref[int] { return sdk.Child[int](r.Ref, "samples") }

// PrometheusQuery is the action prometheus.#Query of vela/prometheus.
var PrometheusQuery = sdk.NewAction[PrometheusQueryParams, PrometheusQueryReturns, PrometheusQueryReturnsRef]("vela/prometheus", "prometheus.#Query", PrometheusQueryReturnsAt)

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

// SemverHighestParams is what SemverHighest takes.
type SemverHighestParams struct {
	sdk.ValOf[SemverHighestParams] `json:"-"`
	// The versions to choose from, such as a registry's tags
	Versions sdk.Val[[]string] `json:"versions,omitzero"`
	// A semver range, such as ^1.2 or >=1.0 <2.0; unset takes any release, not a prerelease
	Range sdk.Val[string] `json:"range,omitzero"`
}

// SemverHighestParamsRef reads a SemverHighestParams through its fields.
type SemverHighestParamsRef struct{ sdk.Ref[SemverHighestParams] }

// SemverHighestParamsAt reads r through its fields.
func SemverHighestParamsAt(r sdk.Ref[SemverHighestParams]) SemverHighestParamsRef {
	return SemverHighestParamsRef{r}
}

func (r SemverHighestParamsRef) Versions() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "versions")
}

func (r SemverHighestParamsRef) Range() sdk.Ref[string] { return sdk.Child[string](r.Ref, "range") }

// SemverHighestReturns is what SemverHighest returns.
type SemverHighestReturns struct {
	sdk.ValOf[SemverHighestReturns] `json:"-"`
	// The version chosen, as written in versions
	Version sdk.Val[string] `json:"version,omitzero"`
}

// SemverHighestReturnsRef reads a SemverHighestReturns through its fields.
type SemverHighestReturnsRef struct{ sdk.Ref[SemverHighestReturns] }

// SemverHighestReturnsAt reads r through its fields.
func SemverHighestReturnsAt(r sdk.Ref[SemverHighestReturns]) SemverHighestReturnsRef {
	return SemverHighestReturnsRef{r}
}

func (r SemverHighestReturnsRef) Version() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "version")
}

// SemverHighest is the action semver.#Highest of vela/semver.
var SemverHighest = sdk.NewAction[SemverHighestParams, SemverHighestReturns, SemverHighestReturnsRef]("vela/semver", "semver.#Highest", SemverHighestReturnsAt)

// SemverSatisfiesParams is what SemverSatisfies takes.
type SemverSatisfiesParams struct {
	sdk.ValOf[SemverSatisfiesParams] `json:"-"`
	Version                          sdk.Val[string] `json:"version,omitzero"`
	Range                            sdk.Val[string] `json:"range,omitzero"`
}

// SemverSatisfiesParamsRef reads a SemverSatisfiesParams through its fields.
type SemverSatisfiesParamsRef struct{ sdk.Ref[SemverSatisfiesParams] }

// SemverSatisfiesParamsAt reads r through its fields.
func SemverSatisfiesParamsAt(r sdk.Ref[SemverSatisfiesParams]) SemverSatisfiesParamsRef {
	return SemverSatisfiesParamsRef{r}
}

func (r SemverSatisfiesParamsRef) Version() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "version")
}

func (r SemverSatisfiesParamsRef) Range() sdk.Ref[string] { return sdk.Child[string](r.Ref, "range") }

// SemverSatisfiesReturns is what SemverSatisfies returns.
type SemverSatisfiesReturns struct {
	sdk.ValOf[SemverSatisfiesReturns] `json:"-"`
	Ok                                sdk.Val[bool] `json:"ok,omitzero"`
}

// SemverSatisfiesReturnsRef reads a SemverSatisfiesReturns through its fields.
type SemverSatisfiesReturnsRef struct {
	sdk.Ref[SemverSatisfiesReturns]
}

// SemverSatisfiesReturnsAt reads r through its fields.
func SemverSatisfiesReturnsAt(r sdk.Ref[SemverSatisfiesReturns]) SemverSatisfiesReturnsRef {
	return SemverSatisfiesReturnsRef{r}
}

func (r SemverSatisfiesReturnsRef) Ok() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "ok") }

// SemverSatisfies is the action semver.#Satisfies of vela/semver.
var SemverSatisfies = sdk.NewAction[SemverSatisfiesParams, SemverSatisfiesReturns, SemverSatisfiesReturnsRef]("vela/semver", "semver.#Satisfies", SemverSatisfiesReturnsAt)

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

// Kubereference is the definition kube.#reference of vela/kube.
var Kubereference = sdk.NewPackageSchema("vela/kube", "kube.#reference")

// VelaconfigObjectRef is the definition velaconfig.#ObjectRef of vela/velaconfig.
var VelaconfigObjectRef = sdk.NewPackageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
