// Code generated from the provider packages; DO NOT EDIT.

package workload

import

// AddonRenderParamsPlacement is generated.
"github.com/oam-dev/kubevela/pkg/definition/sdk"

type AddonRenderParamsPlacement struct {
	sdk.ValOf[AddonRenderParamsPlacement] `json:"-"`
	Clusters                              sdk.Val[[]string]          `json:"clusters,omitzero"`
	ClusterLabelSelector                  sdk.Val[map[string]string] `json:"clusterLabelSelector,omitzero"`
	AllowEmpty                            sdk.Val[bool]              `json:"allowEmpty,omitzero"`
}

// AddonRenderParamsPlacementRef reads a AddonRenderParamsPlacement through its fields.
type AddonRenderParamsPlacementRef struct {
	sdk.Ref[AddonRenderParamsPlacement]
}

// AddonRenderParamsPlacementAt reads r through its fields.
func AddonRenderParamsPlacementAt(r sdk.Ref[AddonRenderParamsPlacement]) AddonRenderParamsPlacementRef {
	return AddonRenderParamsPlacementRef{r}
}

func (r AddonRenderParamsPlacementRef) Clusters() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "clusters")
}

func (r AddonRenderParamsPlacementRef) ClusterLabelSelector() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "clusterLabelSelector")
}

func (r AddonRenderParamsPlacementRef) AllowEmpty() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "allowEmpty")
}

// AddonRenderParams is what AddonRender takes.
type AddonRenderParams struct {
	sdk.ValOf[AddonRenderParams] `json:"-"`
	Addon                        sdk.Val[string]         `json:"addon,omitzero"`
	Version                      sdk.Val[string]         `json:"version,omitzero"`
	Registry                     sdk.Val[string]         `json:"registry,omitzero"`
	Properties                   sdk.Val[map[string]any] `json:"properties,omitzero"`
	SkipVersionValidate          sdk.Val[bool]           `json:"skipVersionValidate,omitzero"`
	// Namespace of the Application that installs the addon; the addon's modules install their definitions into it.
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
	// Where the installer wants the addon. Absent means the addon places itself, if at all.
	Placement sdk.Val[AddonRenderParamsPlacement] `json:"placement,omitzero"`
}

// AddonRenderParamsRef reads a AddonRenderParams through its fields.
type AddonRenderParamsRef struct{ sdk.Ref[AddonRenderParams] }

// AddonRenderParamsAt reads r through its fields.
func AddonRenderParamsAt(r sdk.Ref[AddonRenderParams]) AddonRenderParamsRef {
	return AddonRenderParamsRef{r}
}

func (r AddonRenderParamsRef) Addon() sdk.Ref[string] { return sdk.Child[string](r.Ref, "addon") }

func (r AddonRenderParamsRef) Version() sdk.Ref[string] { return sdk.Child[string](r.Ref, "version") }

func (r AddonRenderParamsRef) Registry() sdk.Ref[string] { return sdk.Child[string](r.Ref, "registry") }

func (r AddonRenderParamsRef) Properties() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "properties")
}

func (r AddonRenderParamsRef) SkipVersionValidate() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "skipVersionValidate")
}

func (r AddonRenderParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r AddonRenderParamsRef) Placement() AddonRenderParamsPlacementRef {
	return AddonRenderParamsPlacementAt(sdk.Child[AddonRenderParamsPlacement](r.Ref, "placement"))
}

// AddonRenderReturns is what AddonRender returns.
type AddonRenderReturns struct {
	sdk.ValOf[AddonRenderReturns] `json:"-"`
	ResolvedVersion               sdk.Val[string]         `json:"resolvedVersion,omitzero"`
	Registry                      sdk.Val[string]         `json:"registry,omitzero"`
	Application                   sdk.Val[map[string]any] `json:"application,omitzero"`
}

// AddonRenderReturnsRef reads a AddonRenderReturns through its fields.
type AddonRenderReturnsRef struct{ sdk.Ref[AddonRenderReturns] }

// AddonRenderReturnsAt reads r through its fields.
func AddonRenderReturnsAt(r sdk.Ref[AddonRenderReturns]) AddonRenderReturnsRef {
	return AddonRenderReturnsRef{r}
}

func (r AddonRenderReturnsRef) ResolvedVersion() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "resolvedVersion")
}

func (r AddonRenderReturnsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r AddonRenderReturnsRef) Application() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "application")
}

// AddonRender is the action addon.#Render of vela/addon.
var AddonRender = sdk.NewAction[AddonRenderParams, AddonRenderReturns]("vela/addon", "addon.#Render")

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
var Base64Encode = sdk.NewAction[Base64EncodeParams, Base64EncodeReturns]("vela/base64", "base64.#Encode")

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
var Base64Decode = sdk.NewAction[Base64DecodeParams, Base64DecodeReturns]("vela/base64", "base64.#Decode")

// ConfigImageRegistryParamsAuth is generated.
type ConfigImageRegistryParamsAuth struct {
	sdk.ValOf[ConfigImageRegistryParamsAuth] `json:"-"`
	// Private Image registry username
	Username sdk.Val[string] `json:"username,omitzero"`
	// Private Image registry password
	Password sdk.Val[string] `json:"password,omitzero"`
	// Private Image registry email
	Email sdk.Val[string] `json:"email,omitzero"`
}

// ConfigImageRegistryParamsAuthRef reads a ConfigImageRegistryParamsAuth through its fields.
type ConfigImageRegistryParamsAuthRef struct {
	sdk.Ref[ConfigImageRegistryParamsAuth]
}

// ConfigImageRegistryParamsAuthAt reads r through its fields.
func ConfigImageRegistryParamsAuthAt(r sdk.Ref[ConfigImageRegistryParamsAuth]) ConfigImageRegistryParamsAuthRef {
	return ConfigImageRegistryParamsAuthRef{r}
}

func (r ConfigImageRegistryParamsAuthRef) Username() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "username")
}

func (r ConfigImageRegistryParamsAuthRef) Password() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "password")
}

func (r ConfigImageRegistryParamsAuthRef) Email() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "email")
}

// ConfigImageRegistryParams is what ConfigImageRegistry takes.
type ConfigImageRegistryParams struct {
	sdk.ValOf[ConfigImageRegistryParams] `json:"-"`
	// Image registry FQDN, such as: index.docker.io
	Registry sdk.Val[string] `json:"registry,omitzero"`
	// Authenticate the image registry
	Auth sdk.Val[ConfigImageRegistryParamsAuth] `json:"auth,omitzero"`
	// For the registry server that uses the self-signed certificate
	Insecure sdk.Val[bool] `json:"insecure,omitzero"`
	// For the registry server that uses the HTTP protocol
	UseHTTP sdk.Val[bool] `json:"useHTTP,omitzero"`
}

// ConfigImageRegistryParamsRef reads a ConfigImageRegistryParams through its fields.
type ConfigImageRegistryParamsRef struct {
	sdk.Ref[ConfigImageRegistryParams]
}

// ConfigImageRegistryParamsAt reads r through its fields.
func ConfigImageRegistryParamsAt(r sdk.Ref[ConfigImageRegistryParams]) ConfigImageRegistryParamsRef {
	return ConfigImageRegistryParamsRef{r}
}

func (r ConfigImageRegistryParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r ConfigImageRegistryParamsRef) Auth() ConfigImageRegistryParamsAuthRef {
	return ConfigImageRegistryParamsAuthAt(sdk.Child[ConfigImageRegistryParamsAuth](r.Ref, "auth"))
}

func (r ConfigImageRegistryParamsRef) Insecure() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "insecure")
}

func (r ConfigImageRegistryParamsRef) UseHTTP() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "useHTTP")
}

// ConfigImageRegistryReturns is what ConfigImageRegistry returns.
type ConfigImageRegistryReturns struct {
	sdk.ValOf[ConfigImageRegistryReturns] `json:"-"`
	// The result of the response
	Result sdk.Val[bool] `json:"result,omitzero"`
	// The message of the response
	Message sdk.Val[string] `json:"message,omitzero"`
}

// ConfigImageRegistryReturnsRef reads a ConfigImageRegistryReturns through its fields.
type ConfigImageRegistryReturnsRef struct {
	sdk.Ref[ConfigImageRegistryReturns]
}

// ConfigImageRegistryReturnsAt reads r through its fields.
func ConfigImageRegistryReturnsAt(r sdk.Ref[ConfigImageRegistryReturns]) ConfigImageRegistryReturnsRef {
	return ConfigImageRegistryReturnsRef{r}
}

func (r ConfigImageRegistryReturnsRef) Result() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "result")
}

func (r ConfigImageRegistryReturnsRef) Message() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "message")
}

// ConfigImageRegistry is the action config.#ImageRegistry of vela/config.
var ConfigImageRegistry = sdk.NewAction[ConfigImageRegistryParams, ConfigImageRegistryReturns]("vela/config", "config.#ImageRegistry")

// ConfigHelmRepositoryParams is what ConfigHelmRepository takes.
type ConfigHelmRepositoryParams struct {
	sdk.ValOf[ConfigHelmRepositoryParams] `json:"-"`
	// The public url of the helm chart repository.
	Url sdk.Val[string] `json:"url,omitzero"`
	// The username of basic auth repo.
	Username sdk.Val[string] `json:"username,omitzero"`
	// The password of basic auth repo.
	Password sdk.Val[string] `json:"password,omitzero"`
	// The ca certificate of helm repository. Please encode this data with base64.
	CaFile sdk.Val[string] `json:"caFile,omitzero"`
}

// ConfigHelmRepositoryParamsRef reads a ConfigHelmRepositoryParams through its fields.
type ConfigHelmRepositoryParamsRef struct {
	sdk.Ref[ConfigHelmRepositoryParams]
}

// ConfigHelmRepositoryParamsAt reads r through its fields.
func ConfigHelmRepositoryParamsAt(r sdk.Ref[ConfigHelmRepositoryParams]) ConfigHelmRepositoryParamsRef {
	return ConfigHelmRepositoryParamsRef{r}
}

func (r ConfigHelmRepositoryParamsRef) Url() sdk.Ref[string] { return sdk.Child[string](r.Ref, "url") }

func (r ConfigHelmRepositoryParamsRef) Username() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "username")
}

func (r ConfigHelmRepositoryParamsRef) Password() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "password")
}

func (r ConfigHelmRepositoryParamsRef) CaFile() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "caFile")
}

// ConfigHelmRepositoryReturns is what ConfigHelmRepository returns.
type ConfigHelmRepositoryReturns struct {
	sdk.ValOf[ConfigHelmRepositoryReturns] `json:"-"`
	// The result of the response
	Result sdk.Val[bool] `json:"result,omitzero"`
	// The message of the response
	Message sdk.Val[string] `json:"message,omitzero"`
}

// ConfigHelmRepositoryReturnsRef reads a ConfigHelmRepositoryReturns through its fields.
type ConfigHelmRepositoryReturnsRef struct {
	sdk.Ref[ConfigHelmRepositoryReturns]
}

// ConfigHelmRepositoryReturnsAt reads r through its fields.
func ConfigHelmRepositoryReturnsAt(r sdk.Ref[ConfigHelmRepositoryReturns]) ConfigHelmRepositoryReturnsRef {
	return ConfigHelmRepositoryReturnsRef{r}
}

func (r ConfigHelmRepositoryReturnsRef) Result() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "result")
}

func (r ConfigHelmRepositoryReturnsRef) Message() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "message")
}

// ConfigHelmRepository is the action config.#HelmRepository of vela/config.
var ConfigHelmRepository = sdk.NewAction[ConfigHelmRepositoryParams, ConfigHelmRepositoryReturns]("vela/config", "config.#HelmRepository")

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
var CueStrategyUnify = sdk.NewAction[CueStrategyUnifyParams, CueStrategyUnifyReturns]("vela/cue", "cue.#StrategyUnify")

// HelmRenderParamsChartAuthSecretRef is generated.
type HelmRenderParamsChartAuthSecretRef struct {
	sdk.ValOf[HelmRenderParamsChartAuthSecretRef] `json:"-"`
	// Secret name.
	Name sdk.Val[string] `json:"name,omitzero"`
	// Secret namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace; the release namespace is refused.
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// HelmRenderParamsChartAuthSecretRefRef reads a HelmRenderParamsChartAuthSecretRef through its fields.
type HelmRenderParamsChartAuthSecretRefRef struct {
	sdk.Ref[HelmRenderParamsChartAuthSecretRef]
}

// HelmRenderParamsChartAuthSecretRefAt reads r through its fields.
func HelmRenderParamsChartAuthSecretRefAt(r sdk.Ref[HelmRenderParamsChartAuthSecretRef]) HelmRenderParamsChartAuthSecretRefRef {
	return HelmRenderParamsChartAuthSecretRefRef{r}
}

func (r HelmRenderParamsChartAuthSecretRefRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r HelmRenderParamsChartAuthSecretRefRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// HelmRenderParamsChartAuth is generated.
type HelmRenderParamsChartAuth struct {
	sdk.ValOf[HelmRenderParamsChartAuth] `json:"-"`
	// Reference to a Kubernetes Secret containing credentials.
	SecretRef sdk.Val[HelmRenderParamsChartAuthSecretRef] `json:"secretRef,omitzero"`
}

// HelmRenderParamsChartAuthRef reads a HelmRenderParamsChartAuth through its fields.
type HelmRenderParamsChartAuthRef struct {
	sdk.Ref[HelmRenderParamsChartAuth]
}

// HelmRenderParamsChartAuthAt reads r through its fields.
func HelmRenderParamsChartAuthAt(r sdk.Ref[HelmRenderParamsChartAuth]) HelmRenderParamsChartAuthRef {
	return HelmRenderParamsChartAuthRef{r}
}

func (r HelmRenderParamsChartAuthRef) SecretRef() HelmRenderParamsChartAuthSecretRefRef {
	return HelmRenderParamsChartAuthSecretRefAt(sdk.Child[HelmRenderParamsChartAuthSecretRef](r.Ref, "secretRef"))
}

// HelmRenderParamsChart is generated.
type HelmRenderParamsChart struct {
	sdk.ValOf[HelmRenderParamsChart] `json:"-"`
	// Chart location (OCI: "oci://...", URL: "https://.../*.tgz", Repo: "chartname")
	Source sdk.Val[string] `json:"source,omitzero"`
	// Repository URL for repository-based charts
	RepoURL sdk.Val[string] `json:"repoURL,omitzero"`
	// Version/tag for repository and OCI charts
	Version sdk.Val[string] `json:"version,omitzero"`
	// Authentication for private chart repositories. The referenced Secret MUST be one of: kubernetes.io/basic-auth, kubernetes.io/dockerconfigjson, kubernetes.io/tls, or Opaque. User-supplied bearer tokens MUST NOT be used with OCI sources; the registry performs its own Basic->Bearer exchange per the OCI Distribution Spec. Tokens are treated as opaque per RFC 7519.
	Auth sdk.Val[HelmRenderParamsChartAuth] `json:"auth,omitzero"`
}

// HelmRenderParamsChartRef reads a HelmRenderParamsChart through its fields.
type HelmRenderParamsChartRef struct{ sdk.Ref[HelmRenderParamsChart] }

// HelmRenderParamsChartAt reads r through its fields.
func HelmRenderParamsChartAt(r sdk.Ref[HelmRenderParamsChart]) HelmRenderParamsChartRef {
	return HelmRenderParamsChartRef{r}
}

func (r HelmRenderParamsChartRef) Source() sdk.Ref[string] { return sdk.Child[string](r.Ref, "source") }

func (r HelmRenderParamsChartRef) RepoURL() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "repoURL")
}

func (r HelmRenderParamsChartRef) Version() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "version")
}

func (r HelmRenderParamsChartRef) Auth() HelmRenderParamsChartAuthRef {
	return HelmRenderParamsChartAuthAt(sdk.Child[HelmRenderParamsChartAuth](r.Ref, "auth"))
}

// HelmRenderParamsRelease is generated.
type HelmRenderParamsRelease struct {
	sdk.ValOf[HelmRenderParamsRelease] `json:"-"`
	// Release name
	Name sdk.Val[string] `json:"name,omitzero"`
	// Target namespace
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
}

// HelmRenderParamsReleaseRef reads a HelmRenderParamsRelease through its fields.
type HelmRenderParamsReleaseRef struct {
	sdk.Ref[HelmRenderParamsRelease]
}

// HelmRenderParamsReleaseAt reads r through its fields.
func HelmRenderParamsReleaseAt(r sdk.Ref[HelmRenderParamsRelease]) HelmRenderParamsReleaseRef {
	return HelmRenderParamsReleaseRef{r}
}

func (r HelmRenderParamsReleaseRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

func (r HelmRenderParamsReleaseRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

// HelmRenderParamsValuesFrom is generated.
type HelmRenderParamsValuesFrom struct {
	sdk.ValOf[HelmRenderParamsValuesFrom] `json:"-"`
	// Source kind. Only Secret and ConfigMap are supported.
	Kind sdk.Val[string] `json:"kind,omitzero"`
	// Resource name
	Name sdk.Val[string] `json:"name,omitzero"`
	// Resource namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace.
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
	// Specific key in ConfigMap/Secret
	Key sdk.Val[string] `json:"key,omitzero"`
	// Don't fail if source doesn't exist
	Optional sdk.Val[bool] `json:"optional,omitzero"`
}

// HelmRenderParamsValuesFromRef reads a HelmRenderParamsValuesFrom through its fields.
type HelmRenderParamsValuesFromRef struct {
	sdk.Ref[HelmRenderParamsValuesFrom]
}

// HelmRenderParamsValuesFromAt reads r through its fields.
func HelmRenderParamsValuesFromAt(r sdk.Ref[HelmRenderParamsValuesFrom]) HelmRenderParamsValuesFromRef {
	return HelmRenderParamsValuesFromRef{r}
}

func (r HelmRenderParamsValuesFromRef) Kind() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "kind")
}

func (r HelmRenderParamsValuesFromRef) Name() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "name")
}

func (r HelmRenderParamsValuesFromRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r HelmRenderParamsValuesFromRef) Key() sdk.Ref[string] { return sdk.Child[string](r.Ref, "key") }

func (r HelmRenderParamsValuesFromRef) Optional() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "optional")
}

// HelmRenderParamsContext is generated.
type HelmRenderParamsContext struct {
	sdk.ValOf[HelmRenderParamsContext] `json:"-"`
	// Application name
	AppName sdk.Val[string] `json:"appName,omitzero"`
	// Application namespace
	AppNamespace sdk.Val[string] `json:"appNamespace,omitzero"`
	// Component name
	Name sdk.Val[string] `json:"name,omitzero"`
	// Component namespace
	Namespace sdk.Val[string] `json:"namespace,omitzero"`
	// Cluster the component is rendered for, the local cluster when unset
	Cluster sdk.Val[string] `json:"cluster,omitzero"`
}

// HelmRenderParamsContextRef reads a HelmRenderParamsContext through its fields.
type HelmRenderParamsContextRef struct {
	sdk.Ref[HelmRenderParamsContext]
}

// HelmRenderParamsContextAt reads r through its fields.
func HelmRenderParamsContextAt(r sdk.Ref[HelmRenderParamsContext]) HelmRenderParamsContextRef {
	return HelmRenderParamsContextRef{r}
}

func (r HelmRenderParamsContextRef) AppName() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "appName")
}

func (r HelmRenderParamsContextRef) AppNamespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "appNamespace")
}

func (r HelmRenderParamsContextRef) Name() sdk.Ref[string] { return sdk.Child[string](r.Ref, "name") }

func (r HelmRenderParamsContextRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r HelmRenderParamsContextRef) Cluster() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "cluster")
}

// HelmRenderParamsOptionsCache is generated.
type HelmRenderParamsOptionsCache struct {
	sdk.ValOf[HelmRenderParamsOptionsCache] `json:"-"`
	// Cache key prefix
	Key sdk.Val[string] `json:"key,omitzero"`
	// TTL for all versions
	Ttl sdk.Val[string] `json:"ttl,omitzero"`
	// TTL for immutable versions
	ImmutableTTL sdk.Val[string] `json:"immutableTTL,omitzero"`
	// TTL for mutable versions
	MutableTTL sdk.Val[string] `json:"mutableTTL,omitzero"`
}

// HelmRenderParamsOptionsCacheRef reads a HelmRenderParamsOptionsCache through its fields.
type HelmRenderParamsOptionsCacheRef struct {
	sdk.Ref[HelmRenderParamsOptionsCache]
}

// HelmRenderParamsOptionsCacheAt reads r through its fields.
func HelmRenderParamsOptionsCacheAt(r sdk.Ref[HelmRenderParamsOptionsCache]) HelmRenderParamsOptionsCacheRef {
	return HelmRenderParamsOptionsCacheRef{r}
}

func (r HelmRenderParamsOptionsCacheRef) Key() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "key")
}

func (r HelmRenderParamsOptionsCacheRef) Ttl() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "ttl")
}

func (r HelmRenderParamsOptionsCacheRef) ImmutableTTL() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "immutableTTL")
}

func (r HelmRenderParamsOptionsCacheRef) MutableTTL() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "mutableTTL")
}

// HelmRenderParamsOptionsPostRenderKustomize is generated.
type HelmRenderParamsOptionsPostRenderKustomize struct {
	sdk.ValOf[HelmRenderParamsOptionsPostRenderKustomize] `json:"-"`
	Patches                                               sdk.Val[[]any] `json:"patches,omitzero"`
	PatchesJson6902                                       sdk.Val[[]any] `json:"patchesJson6902,omitzero"`
	PatchesStrategicMerge                                 sdk.Val[[]any] `json:"patchesStrategicMerge,omitzero"`
	Images                                                sdk.Val[[]any] `json:"images,omitzero"`
	Replicas                                              sdk.Val[[]any] `json:"replicas,omitzero"`
}

// HelmRenderParamsOptionsPostRenderKustomizeRef reads a HelmRenderParamsOptionsPostRenderKustomize through its fields.
type HelmRenderParamsOptionsPostRenderKustomizeRef struct {
	sdk.Ref[HelmRenderParamsOptionsPostRenderKustomize]
}

// HelmRenderParamsOptionsPostRenderKustomizeAt reads r through its fields.
func HelmRenderParamsOptionsPostRenderKustomizeAt(r sdk.Ref[HelmRenderParamsOptionsPostRenderKustomize]) HelmRenderParamsOptionsPostRenderKustomizeRef {
	return HelmRenderParamsOptionsPostRenderKustomizeRef{r}
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) Patches() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "patches")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) PatchesJson6902() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "patchesJson6902")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) PatchesStrategicMerge() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "patchesStrategicMerge")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) Images() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "images")
}

func (r HelmRenderParamsOptionsPostRenderKustomizeRef) Replicas() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "replicas")
}

// HelmRenderParamsOptionsPostRenderExec is generated.
type HelmRenderParamsOptionsPostRenderExec struct {
	sdk.ValOf[HelmRenderParamsOptionsPostRenderExec] `json:"-"`
	Command                                          sdk.Val[string] `json:"command,omitzero"`
	Args                                             sdk.Val[[]any]  `json:"args,omitzero"`
	Env                                              sdk.Val[[]any]  `json:"env,omitzero"`
}

// HelmRenderParamsOptionsPostRenderExecRef reads a HelmRenderParamsOptionsPostRenderExec through its fields.
type HelmRenderParamsOptionsPostRenderExecRef struct {
	sdk.Ref[HelmRenderParamsOptionsPostRenderExec]
}

// HelmRenderParamsOptionsPostRenderExecAt reads r through its fields.
func HelmRenderParamsOptionsPostRenderExecAt(r sdk.Ref[HelmRenderParamsOptionsPostRenderExec]) HelmRenderParamsOptionsPostRenderExecRef {
	return HelmRenderParamsOptionsPostRenderExecRef{r}
}

func (r HelmRenderParamsOptionsPostRenderExecRef) Command() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "command")
}

func (r HelmRenderParamsOptionsPostRenderExecRef) Args() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "args")
}

func (r HelmRenderParamsOptionsPostRenderExecRef) Env() sdk.Ref[[]any] {
	return sdk.Child[[]any](r.Ref, "env")
}

// HelmRenderParamsOptionsPostRender is generated.
type HelmRenderParamsOptionsPostRender struct {
	sdk.ValOf[HelmRenderParamsOptionsPostRender] `json:"-"`
	// Kustomize patches
	Kustomize sdk.Val[HelmRenderParamsOptionsPostRenderKustomize] `json:"kustomize,omitzero"`
	// External binary
	Exec sdk.Val[HelmRenderParamsOptionsPostRenderExec] `json:"exec,omitzero"`
}

// HelmRenderParamsOptionsPostRenderRef reads a HelmRenderParamsOptionsPostRender through its fields.
type HelmRenderParamsOptionsPostRenderRef struct {
	sdk.Ref[HelmRenderParamsOptionsPostRender]
}

// HelmRenderParamsOptionsPostRenderAt reads r through its fields.
func HelmRenderParamsOptionsPostRenderAt(r sdk.Ref[HelmRenderParamsOptionsPostRender]) HelmRenderParamsOptionsPostRenderRef {
	return HelmRenderParamsOptionsPostRenderRef{r}
}

func (r HelmRenderParamsOptionsPostRenderRef) Kustomize() HelmRenderParamsOptionsPostRenderKustomizeRef {
	return HelmRenderParamsOptionsPostRenderKustomizeAt(sdk.Child[HelmRenderParamsOptionsPostRenderKustomize](r.Ref, "kustomize"))
}

func (r HelmRenderParamsOptionsPostRenderRef) Exec() HelmRenderParamsOptionsPostRenderExecRef {
	return HelmRenderParamsOptionsPostRenderExecAt(sdk.Child[HelmRenderParamsOptionsPostRenderExec](r.Ref, "exec"))
}

// HelmRenderParamsOptions is generated.
type HelmRenderParamsOptions struct {
	sdk.ValOf[HelmRenderParamsOptions] `json:"-"`
	// Install CRDs from the chart's crds/ directory
	IncludeCRDs sdk.Val[bool] `json:"includeCRDs,omitzero"`
	// Skip test resources
	SkipTests sdk.Val[bool] `json:"skipTests,omitzero"`
	// Skip hook resources
	SkipHooks sdk.Val[bool] `json:"skipHooks,omitzero"`
	// Create namespace if it doesn't exist
	CreateNamespace sdk.Val[bool] `json:"createNamespace,omitzero"`
	// Rendering and wait timeout (Helm SDK uses one value for both)
	Timeout sdk.Val[string] `json:"timeout,omitzero"`
	// Revisions to keep (upgrade-only; ignored on first install)
	MaxHistory sdk.Val[int] `json:"maxHistory,omitzero"`
	// Rollback on failure
	Atomic sdk.Val[bool] `json:"atomic,omitzero"`
	// Wait for resources to become ready
	Wait sdk.Val[bool] `json:"wait,omitzero"`
	// Force resource updates
	Force sdk.Val[bool] `json:"force,omitzero"`
	// Recreate pods (upgrade-only; ignored on first install)
	RecreatePods sdk.Val[bool] `json:"recreatePods,omitzero"`
	// Cleanup on failure (upgrade-only; ignored on first install)
	CleanupOnFail sdk.Val[bool] `json:"cleanupOnFail,omitzero"`
	// Cache configuration
	Cache sdk.Val[HelmRenderParamsOptionsCache] `json:"cache,omitzero"`
	// Post-rendering configuration
	PostRender sdk.Val[HelmRenderParamsOptionsPostRender] `json:"postRender,omitzero"`
}

// HelmRenderParamsOptionsRef reads a HelmRenderParamsOptions through its fields.
type HelmRenderParamsOptionsRef struct {
	sdk.Ref[HelmRenderParamsOptions]
}

// HelmRenderParamsOptionsAt reads r through its fields.
func HelmRenderParamsOptionsAt(r sdk.Ref[HelmRenderParamsOptions]) HelmRenderParamsOptionsRef {
	return HelmRenderParamsOptionsRef{r}
}

func (r HelmRenderParamsOptionsRef) IncludeCRDs() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "includeCRDs")
}

func (r HelmRenderParamsOptionsRef) SkipTests() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "skipTests")
}

func (r HelmRenderParamsOptionsRef) SkipHooks() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "skipHooks")
}

func (r HelmRenderParamsOptionsRef) CreateNamespace() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "createNamespace")
}

func (r HelmRenderParamsOptionsRef) Timeout() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "timeout")
}

func (r HelmRenderParamsOptionsRef) MaxHistory() sdk.Ref[int] {
	return sdk.Child[int](r.Ref, "maxHistory")
}

func (r HelmRenderParamsOptionsRef) Atomic() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "atomic") }

func (r HelmRenderParamsOptionsRef) Wait() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "wait") }

func (r HelmRenderParamsOptionsRef) Force() sdk.Ref[bool] { return sdk.Child[bool](r.Ref, "force") }

func (r HelmRenderParamsOptionsRef) RecreatePods() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "recreatePods")
}

func (r HelmRenderParamsOptionsRef) CleanupOnFail() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "cleanupOnFail")
}

func (r HelmRenderParamsOptionsRef) Cache() HelmRenderParamsOptionsCacheRef {
	return HelmRenderParamsOptionsCacheAt(sdk.Child[HelmRenderParamsOptionsCache](r.Ref, "cache"))
}

func (r HelmRenderParamsOptionsRef) PostRender() HelmRenderParamsOptionsPostRenderRef {
	return HelmRenderParamsOptionsPostRenderAt(sdk.Child[HelmRenderParamsOptionsPostRender](r.Ref, "postRender"))
}

// HelmRenderParams is what HelmRender takes.
type HelmRenderParams struct {
	sdk.ValOf[HelmRenderParams] `json:"-"`
	// Chart source configuration
	Chart sdk.Val[HelmRenderParamsChart] `json:"chart,omitzero"`
	// Release configuration
	Release sdk.Val[HelmRenderParamsRelease] `json:"release,omitzero"`
	// Inline values for the chart
	Values sdk.Val[map[string]any] `json:"values,omitzero"`
	// Value sources to merge
	ValuesFrom sdk.Val[[]HelmRenderParamsValuesFrom] `json:"valuesFrom,omitzero"`
	// KubeVela ownership context — injected as labels on every deployed resource
	Context sdk.Val[HelmRenderParamsContext] `json:"context,omitzero"`
	// Rendering options
	Options sdk.Val[HelmRenderParamsOptions] `json:"options,omitzero"`
}

// HelmRenderParamsRef reads a HelmRenderParams through its fields.
type HelmRenderParamsRef struct{ sdk.Ref[HelmRenderParams] }

// HelmRenderParamsAt reads r through its fields.
func HelmRenderParamsAt(r sdk.Ref[HelmRenderParams]) HelmRenderParamsRef {
	return HelmRenderParamsRef{r}
}

func (r HelmRenderParamsRef) Chart() HelmRenderParamsChartRef {
	return HelmRenderParamsChartAt(sdk.Child[HelmRenderParamsChart](r.Ref, "chart"))
}

func (r HelmRenderParamsRef) Release() HelmRenderParamsReleaseRef {
	return HelmRenderParamsReleaseAt(sdk.Child[HelmRenderParamsRelease](r.Ref, "release"))
}

func (r HelmRenderParamsRef) Values() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "values")
}

func (r HelmRenderParamsRef) ValuesFrom() sdk.Ref[[]HelmRenderParamsValuesFrom] {
	return sdk.Child[[]HelmRenderParamsValuesFrom](r.Ref, "valuesFrom")
}

func (r HelmRenderParamsRef) Context() HelmRenderParamsContextRef {
	return HelmRenderParamsContextAt(sdk.Child[HelmRenderParamsContext](r.Ref, "context"))
}

func (r HelmRenderParamsRef) Options() HelmRenderParamsOptionsRef {
	return HelmRenderParamsOptionsAt(sdk.Child[HelmRenderParamsOptions](r.Ref, "options"))
}

// HelmRenderReturnsResources is generated.
type HelmRenderReturnsResources struct {
	sdk.ValOf[HelmRenderReturnsResources] `json:"-"`
	ApiVersion                            sdk.Val[string]         `json:"apiVersion,omitzero"`
	Kind                                  sdk.Val[string]         `json:"kind,omitzero"`
	Metadata                              sdk.Val[map[string]any] `json:"metadata,omitzero"`
}

// HelmRenderReturnsResourcesRef reads a HelmRenderReturnsResources through its fields.
type HelmRenderReturnsResourcesRef struct {
	sdk.Ref[HelmRenderReturnsResources]
}

// HelmRenderReturnsResourcesAt reads r through its fields.
func HelmRenderReturnsResourcesAt(r sdk.Ref[HelmRenderReturnsResources]) HelmRenderReturnsResourcesRef {
	return HelmRenderReturnsResourcesRef{r}
}

func (r HelmRenderReturnsResourcesRef) ApiVersion() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "apiVersion")
}

func (r HelmRenderReturnsResourcesRef) Kind() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "kind")
}

func (r HelmRenderReturnsResourcesRef) Metadata() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "metadata")
}

// HelmRenderReturns is what HelmRender returns.
type HelmRenderReturns struct {
	sdk.ValOf[HelmRenderReturns] `json:"-"`
	// Rendered Kubernetes resources
	Resources sdk.Val[[]HelmRenderReturnsResources] `json:"resources,omitzero"`
	// Chart notes
	Notes sdk.Val[string] `json:"notes,omitzero"`
}

// HelmRenderReturnsRef reads a HelmRenderReturns through its fields.
type HelmRenderReturnsRef struct{ sdk.Ref[HelmRenderReturns] }

// HelmRenderReturnsAt reads r through its fields.
func HelmRenderReturnsAt(r sdk.Ref[HelmRenderReturns]) HelmRenderReturnsRef {
	return HelmRenderReturnsRef{r}
}

func (r HelmRenderReturnsRef) Resources() sdk.Ref[[]HelmRenderReturnsResources] {
	return sdk.Child[[]HelmRenderReturnsResources](r.Ref, "resources")
}

func (r HelmRenderReturnsRef) Notes() sdk.Ref[string] { return sdk.Child[string](r.Ref, "notes") }

// HelmRender is the action helm.#Render of vela/helm.
var HelmRender = sdk.NewAction[HelmRenderParams, HelmRenderReturns]("vela/helm", "helm.#Render")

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
var HttpDo = sdk.NewAction[HttpDoParams, HttpDoReturns]("vela/http", "http.#Do")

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
var KubeApply = sdk.NewAction[KubeApplyParams, KubeApplyReturns]("vela/kube", "kube.#Apply")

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
var KubeGet = sdk.NewAction[KubeGetParams, KubeGetReturns]("vela/kube", "kube.#Get")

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
var KubeList = sdk.NewAction[KubeListParams, KubeListReturns]("vela/kube", "kube.#List")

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
var KubePatch = sdk.NewAction[KubePatchParams, KubePatchReturns]("vela/kube", "kube.#Patch")

// ModuleRenderParamsPlacement is generated.
type ModuleRenderParamsPlacement struct {
	sdk.ValOf[ModuleRenderParamsPlacement] `json:"-"`
	Clusters                               sdk.Val[[]string]          `json:"clusters,omitzero"`
	ClusterLabelSelector                   sdk.Val[map[string]string] `json:"clusterLabelSelector,omitzero"`
	AllowEmpty                             sdk.Val[bool]              `json:"allowEmpty,omitzero"`
}

// ModuleRenderParamsPlacementRef reads a ModuleRenderParamsPlacement through its fields.
type ModuleRenderParamsPlacementRef struct {
	sdk.Ref[ModuleRenderParamsPlacement]
}

// ModuleRenderParamsPlacementAt reads r through its fields.
func ModuleRenderParamsPlacementAt(r sdk.Ref[ModuleRenderParamsPlacement]) ModuleRenderParamsPlacementRef {
	return ModuleRenderParamsPlacementRef{r}
}

func (r ModuleRenderParamsPlacementRef) Clusters() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "clusters")
}

func (r ModuleRenderParamsPlacementRef) ClusterLabelSelector() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "clusterLabelSelector")
}

func (r ModuleRenderParamsPlacementRef) AllowEmpty() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "allowEmpty")
}

// ModuleRenderParams is what ModuleRender takes.
type ModuleRenderParams struct {
	sdk.ValOf[ModuleRenderParams] `json:"-"`
	Module                        sdk.Val[string]                      `json:"module,omitzero"`
	Registry                      sdk.Val[string]                      `json:"registry,omitzero"`
	Namespace                     sdk.Val[string]                      `json:"namespace,omitzero"`
	Version                       sdk.Val[string]                      `json:"version,omitzero"`
	Placement                     sdk.Val[ModuleRenderParamsPlacement] `json:"placement,omitzero"`
}

// ModuleRenderParamsRef reads a ModuleRenderParams through its fields.
type ModuleRenderParamsRef struct{ sdk.Ref[ModuleRenderParams] }

// ModuleRenderParamsAt reads r through its fields.
func ModuleRenderParamsAt(r sdk.Ref[ModuleRenderParams]) ModuleRenderParamsRef {
	return ModuleRenderParamsRef{r}
}

func (r ModuleRenderParamsRef) Module() sdk.Ref[string] { return sdk.Child[string](r.Ref, "module") }

func (r ModuleRenderParamsRef) Registry() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "registry")
}

func (r ModuleRenderParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r ModuleRenderParamsRef) Version() sdk.Ref[string] { return sdk.Child[string](r.Ref, "version") }

func (r ModuleRenderParamsRef) Placement() ModuleRenderParamsPlacementRef {
	return ModuleRenderParamsPlacementAt(sdk.Child[ModuleRenderParamsPlacement](r.Ref, "placement"))
}

// ModuleRenderReturns is what ModuleRender returns.
type ModuleRenderReturns struct {
	sdk.ValOf[ModuleRenderReturns] `json:"-"`
	Application                    sdk.Val[map[string]any] `json:"application,omitzero"`
}

// ModuleRenderReturnsRef reads a ModuleRenderReturns through its fields.
type ModuleRenderReturnsRef struct{ sdk.Ref[ModuleRenderReturns] }

// ModuleRenderReturnsAt reads r through its fields.
func ModuleRenderReturnsAt(r sdk.Ref[ModuleRenderReturns]) ModuleRenderReturnsRef {
	return ModuleRenderReturnsRef{r}
}

func (r ModuleRenderReturnsRef) Application() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "application")
}

// ModuleRender is the action module.#Render of vela/module.
var ModuleRender = sdk.NewAction[ModuleRenderParams, ModuleRenderReturns]("vela/module", "module.#Render")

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
var RegistryReadFile = sdk.NewAction[RegistryReadFileParams, RegistryReadFileReturns]("vela/registry", "registry.#ReadFile")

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
var VelaconfigRead = sdk.NewAction[VelaconfigReadParams, VelaconfigReadReturns]("vela/velaconfig", "velaconfig.#Read")
