// Code generated from the provider packages; DO NOT EDIT.

package workload

import "github.com/oam-dev/kubevela/pkg/definition/sdk"

// AddonRenderParamsPlacement is generated.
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
	// Namespace of the Application that installs the addon; the addon's crates install their definitions into it.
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
var AddonRender = sdk.NewAction[AddonRenderParams, AddonRenderReturns, AddonRenderReturnsRef]("vela/addon", "addon.#Render", AddonRenderReturnsAt)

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
var ConfigImageRegistry = sdk.NewAction[ConfigImageRegistryParams, ConfigImageRegistryReturns, ConfigImageRegistryReturnsRef]("vela/config", "config.#ImageRegistry", ConfigImageRegistryReturnsAt)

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
var ConfigHelmRepository = sdk.NewAction[ConfigHelmRepositoryParams, ConfigHelmRepositoryReturns, ConfigHelmRepositoryReturnsRef]("vela/config", "config.#HelmRepository", ConfigHelmRepositoryReturnsAt)

// CrateRenderParamsPlacement is generated.
type CrateRenderParamsPlacement struct {
	sdk.ValOf[CrateRenderParamsPlacement] `json:"-"`
	Clusters                              sdk.Val[[]string]          `json:"clusters,omitzero"`
	ClusterLabelSelector                  sdk.Val[map[string]string] `json:"clusterLabelSelector,omitzero"`
	AllowEmpty                            sdk.Val[bool]              `json:"allowEmpty,omitzero"`
}

// CrateRenderParamsPlacementRef reads a CrateRenderParamsPlacement through its fields.
type CrateRenderParamsPlacementRef struct {
	sdk.Ref[CrateRenderParamsPlacement]
}

// CrateRenderParamsPlacementAt reads r through its fields.
func CrateRenderParamsPlacementAt(r sdk.Ref[CrateRenderParamsPlacement]) CrateRenderParamsPlacementRef {
	return CrateRenderParamsPlacementRef{r}
}

func (r CrateRenderParamsPlacementRef) Clusters() sdk.Ref[[]string] {
	return sdk.Child[[]string](r.Ref, "clusters")
}

func (r CrateRenderParamsPlacementRef) ClusterLabelSelector() sdk.Ref[map[string]string] {
	return sdk.Child[map[string]string](r.Ref, "clusterLabelSelector")
}

func (r CrateRenderParamsPlacementRef) AllowEmpty() sdk.Ref[bool] {
	return sdk.Child[bool](r.Ref, "allowEmpty")
}

// CrateRenderParams is what CrateRender takes.
type CrateRenderParams struct {
	sdk.ValOf[CrateRenderParams] `json:"-"`
	Crate                        sdk.Val[string]                     `json:"crate,omitzero"`
	Registry                     sdk.Val[string]                     `json:"registry,omitzero"`
	Namespace                    sdk.Val[string]                     `json:"namespace,omitzero"`
	Version                      sdk.Val[string]                     `json:"version,omitzero"`
	Placement                    sdk.Val[CrateRenderParamsPlacement] `json:"placement,omitzero"`
	Install                      sdk.Val[map[string]any]             `json:"install,omitzero"`
}

// CrateRenderParamsRef reads a CrateRenderParams through its fields.
type CrateRenderParamsRef struct{ sdk.Ref[CrateRenderParams] }

// CrateRenderParamsAt reads r through its fields.
func CrateRenderParamsAt(r sdk.Ref[CrateRenderParams]) CrateRenderParamsRef {
	return CrateRenderParamsRef{r}
}

func (r CrateRenderParamsRef) Crate() sdk.Ref[string] { return sdk.Child[string](r.Ref, "crate") }

func (r CrateRenderParamsRef) Registry() sdk.Ref[string] { return sdk.Child[string](r.Ref, "registry") }

func (r CrateRenderParamsRef) Namespace() sdk.Ref[string] {
	return sdk.Child[string](r.Ref, "namespace")
}

func (r CrateRenderParamsRef) Version() sdk.Ref[string] { return sdk.Child[string](r.Ref, "version") }

func (r CrateRenderParamsRef) Placement() CrateRenderParamsPlacementRef {
	return CrateRenderParamsPlacementAt(sdk.Child[CrateRenderParamsPlacement](r.Ref, "placement"))
}

func (r CrateRenderParamsRef) Install() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "install")
}

// CrateRenderReturns is what CrateRender returns.
type CrateRenderReturns struct {
	sdk.ValOf[CrateRenderReturns] `json:"-"`
	Application                   sdk.Val[map[string]any]   `json:"application,omitzero"`
	Bootstrap                     sdk.Val[[]map[string]any] `json:"bootstrap,omitzero"`
}

// CrateRenderReturnsRef reads a CrateRenderReturns through its fields.
type CrateRenderReturnsRef struct{ sdk.Ref[CrateRenderReturns] }

// CrateRenderReturnsAt reads r through its fields.
func CrateRenderReturnsAt(r sdk.Ref[CrateRenderReturns]) CrateRenderReturnsRef {
	return CrateRenderReturnsRef{r}
}

func (r CrateRenderReturnsRef) Application() sdk.Ref[map[string]any] {
	return sdk.Child[map[string]any](r.Ref, "application")
}

func (r CrateRenderReturnsRef) Bootstrap() sdk.Ref[[]map[string]any] {
	return sdk.Child[[]map[string]any](r.Ref, "bootstrap")
}

// CrateRender is the action crate.#Render of vela/crate.
var CrateRender = sdk.NewAction[CrateRenderParams, CrateRenderReturns, CrateRenderReturnsRef]("vela/crate", "crate.#Render", CrateRenderReturnsAt)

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
var HelmRender = sdk.NewAction[HelmRenderParams, HelmRenderReturns, HelmRenderReturnsRef]("vela/helm", "helm.#Render", HelmRenderReturnsAt)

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

// K8sAWSElasticBlockStoreVolumeSource is the definition k8s.#AWSElasticBlockStoreVolumeSource of vela/k8s.
var K8sAWSElasticBlockStoreVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#AWSElasticBlockStoreVolumeSource")

// K8sAffinity is the definition k8s.#Affinity of vela/k8s.
var K8sAffinity = sdk.NewPackageSchema("vela/k8s", "k8s.#Affinity")

// K8sAppArmorProfile is the definition k8s.#AppArmorProfile of vela/k8s.
var K8sAppArmorProfile = sdk.NewPackageSchema("vela/k8s", "k8s.#AppArmorProfile")

// K8sAzureDiskVolumeSource is the definition k8s.#AzureDiskVolumeSource of vela/k8s.
var K8sAzureDiskVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#AzureDiskVolumeSource")

// K8sAzureFileVolumeSource is the definition k8s.#AzureFileVolumeSource of vela/k8s.
var K8sAzureFileVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#AzureFileVolumeSource")

// K8sCSIVolumeSource is the definition k8s.#CSIVolumeSource of vela/k8s.
var K8sCSIVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#CSIVolumeSource")

// K8sCapabilities is the definition k8s.#Capabilities of vela/k8s.
var K8sCapabilities = sdk.NewPackageSchema("vela/k8s", "k8s.#Capabilities")

// K8sCephFSVolumeSource is the definition k8s.#CephFSVolumeSource of vela/k8s.
var K8sCephFSVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#CephFSVolumeSource")

// K8sCinderVolumeSource is the definition k8s.#CinderVolumeSource of vela/k8s.
var K8sCinderVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#CinderVolumeSource")

// K8sClientIPConfig is the definition k8s.#ClientIPConfig of vela/k8s.
var K8sClientIPConfig = sdk.NewPackageSchema("vela/k8s", "k8s.#ClientIPConfig")

// K8sClusterTrustBundleProjection is the definition k8s.#ClusterTrustBundleProjection of vela/k8s.
var K8sClusterTrustBundleProjection = sdk.NewPackageSchema("vela/k8s", "k8s.#ClusterTrustBundleProjection")

// K8sCondition is the definition k8s.#Condition of vela/k8s.
var K8sCondition = sdk.NewPackageSchema("vela/k8s", "k8s.#Condition")

// K8sConfigMap is the definition k8s.#ConfigMap of vela/k8s.
var K8sConfigMap = sdk.NewPackageSchema("vela/k8s", "k8s.#ConfigMap")

// K8sConfigMapEnvSource is the definition k8s.#ConfigMapEnvSource of vela/k8s.
var K8sConfigMapEnvSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ConfigMapEnvSource")

// K8sConfigMapKeySelector is the definition k8s.#ConfigMapKeySelector of vela/k8s.
var K8sConfigMapKeySelector = sdk.NewPackageSchema("vela/k8s", "k8s.#ConfigMapKeySelector")

// K8sConfigMapProjection is the definition k8s.#ConfigMapProjection of vela/k8s.
var K8sConfigMapProjection = sdk.NewPackageSchema("vela/k8s", "k8s.#ConfigMapProjection")

// K8sConfigMapVolumeSource is the definition k8s.#ConfigMapVolumeSource of vela/k8s.
var K8sConfigMapVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ConfigMapVolumeSource")

// K8sContainer is the definition k8s.#Container of vela/k8s.
var K8sContainer = sdk.NewPackageSchema("vela/k8s", "k8s.#Container")

// K8sContainerExtendedResourceRequest is the definition k8s.#ContainerExtendedResourceRequest of vela/k8s.
var K8sContainerExtendedResourceRequest = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerExtendedResourceRequest")

// K8sContainerPort is the definition k8s.#ContainerPort of vela/k8s.
var K8sContainerPort = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerPort")

// K8sContainerResizePolicy is the definition k8s.#ContainerResizePolicy of vela/k8s.
var K8sContainerResizePolicy = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerResizePolicy")

// K8sContainerResourceMetricSource is the definition k8s.#ContainerResourceMetricSource of vela/k8s.
var K8sContainerResourceMetricSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerResourceMetricSource")

// K8sContainerResourceMetricStatus is the definition k8s.#ContainerResourceMetricStatus of vela/k8s.
var K8sContainerResourceMetricStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerResourceMetricStatus")

// K8sContainerRestartRule is the definition k8s.#ContainerRestartRule of vela/k8s.
var K8sContainerRestartRule = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerRestartRule")

// K8sContainerRestartRuleOnExitCodes is the definition k8s.#ContainerRestartRuleOnExitCodes of vela/k8s.
var K8sContainerRestartRuleOnExitCodes = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerRestartRuleOnExitCodes")

// K8sContainerState is the definition k8s.#ContainerState of vela/k8s.
var K8sContainerState = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerState")

// K8sContainerStateRunning is the definition k8s.#ContainerStateRunning of vela/k8s.
var K8sContainerStateRunning = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerStateRunning")

// K8sContainerStateTerminated is the definition k8s.#ContainerStateTerminated of vela/k8s.
var K8sContainerStateTerminated = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerStateTerminated")

// K8sContainerStateWaiting is the definition k8s.#ContainerStateWaiting of vela/k8s.
var K8sContainerStateWaiting = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerStateWaiting")

// K8sContainerStatus is the definition k8s.#ContainerStatus of vela/k8s.
var K8sContainerStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerStatus")

// K8sContainerUser is the definition k8s.#ContainerUser of vela/k8s.
var K8sContainerUser = sdk.NewPackageSchema("vela/k8s", "k8s.#ContainerUser")

// K8sCronJob is the definition k8s.#CronJob of vela/k8s.
var K8sCronJob = sdk.NewPackageSchema("vela/k8s", "k8s.#CronJob")

// K8sCronJobSpec is the definition k8s.#CronJobSpec of vela/k8s.
var K8sCronJobSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#CronJobSpec")

// K8sCronJobStatus is the definition k8s.#CronJobStatus of vela/k8s.
var K8sCronJobStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#CronJobStatus")

// K8sCrossVersionObjectReference is the definition k8s.#CrossVersionObjectReference of vela/k8s.
var K8sCrossVersionObjectReference = sdk.NewPackageSchema("vela/k8s", "k8s.#CrossVersionObjectReference")

// K8sDaemonSet is the definition k8s.#DaemonSet of vela/k8s.
var K8sDaemonSet = sdk.NewPackageSchema("vela/k8s", "k8s.#DaemonSet")

// K8sDaemonSetCondition is the definition k8s.#DaemonSetCondition of vela/k8s.
var K8sDaemonSetCondition = sdk.NewPackageSchema("vela/k8s", "k8s.#DaemonSetCondition")

// K8sDaemonSetSpec is the definition k8s.#DaemonSetSpec of vela/k8s.
var K8sDaemonSetSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#DaemonSetSpec")

// K8sDaemonSetStatus is the definition k8s.#DaemonSetStatus of vela/k8s.
var K8sDaemonSetStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#DaemonSetStatus")

// K8sDaemonSetUpdateStrategy is the definition k8s.#DaemonSetUpdateStrategy of vela/k8s.
var K8sDaemonSetUpdateStrategy = sdk.NewPackageSchema("vela/k8s", "k8s.#DaemonSetUpdateStrategy")

// K8sDeployment is the definition k8s.#Deployment of vela/k8s.
var K8sDeployment = sdk.NewPackageSchema("vela/k8s", "k8s.#Deployment")

// K8sDeploymentCondition is the definition k8s.#DeploymentCondition of vela/k8s.
var K8sDeploymentCondition = sdk.NewPackageSchema("vela/k8s", "k8s.#DeploymentCondition")

// K8sDeploymentSpec is the definition k8s.#DeploymentSpec of vela/k8s.
var K8sDeploymentSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#DeploymentSpec")

// K8sDeploymentStatus is the definition k8s.#DeploymentStatus of vela/k8s.
var K8sDeploymentStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#DeploymentStatus")

// K8sDeploymentStrategy is the definition k8s.#DeploymentStrategy of vela/k8s.
var K8sDeploymentStrategy = sdk.NewPackageSchema("vela/k8s", "k8s.#DeploymentStrategy")

// K8sDownwardAPIProjection is the definition k8s.#DownwardAPIProjection of vela/k8s.
var K8sDownwardAPIProjection = sdk.NewPackageSchema("vela/k8s", "k8s.#DownwardAPIProjection")

// K8sDownwardAPIVolumeFile is the definition k8s.#DownwardAPIVolumeFile of vela/k8s.
var K8sDownwardAPIVolumeFile = sdk.NewPackageSchema("vela/k8s", "k8s.#DownwardAPIVolumeFile")

// K8sDownwardAPIVolumeSource is the definition k8s.#DownwardAPIVolumeSource of vela/k8s.
var K8sDownwardAPIVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#DownwardAPIVolumeSource")

// K8sEmptyDirVolumeSource is the definition k8s.#EmptyDirVolumeSource of vela/k8s.
var K8sEmptyDirVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#EmptyDirVolumeSource")

// K8sEnvFromSource is the definition k8s.#EnvFromSource of vela/k8s.
var K8sEnvFromSource = sdk.NewPackageSchema("vela/k8s", "k8s.#EnvFromSource")

// K8sEnvVar is the definition k8s.#EnvVar of vela/k8s.
var K8sEnvVar = sdk.NewPackageSchema("vela/k8s", "k8s.#EnvVar")

// K8sEnvVarSource is the definition k8s.#EnvVarSource of vela/k8s.
var K8sEnvVarSource = sdk.NewPackageSchema("vela/k8s", "k8s.#EnvVarSource")

// K8sEphemeralContainer is the definition k8s.#EphemeralContainer of vela/k8s.
var K8sEphemeralContainer = sdk.NewPackageSchema("vela/k8s", "k8s.#EphemeralContainer")

// K8sEphemeralContainerCommon is the definition k8s.#EphemeralContainerCommon of vela/k8s.
var K8sEphemeralContainerCommon = sdk.NewPackageSchema("vela/k8s", "k8s.#EphemeralContainerCommon")

// K8sEphemeralVolumeSource is the definition k8s.#EphemeralVolumeSource of vela/k8s.
var K8sEphemeralVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#EphemeralVolumeSource")

// K8sEvictionResponder is the definition k8s.#EvictionResponder of vela/k8s.
var K8sEvictionResponder = sdk.NewPackageSchema("vela/k8s", "k8s.#EvictionResponder")

// K8sExecAction is the definition k8s.#ExecAction of vela/k8s.
var K8sExecAction = sdk.NewPackageSchema("vela/k8s", "k8s.#ExecAction")

// K8sExternalMetricSource is the definition k8s.#ExternalMetricSource of vela/k8s.
var K8sExternalMetricSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ExternalMetricSource")

// K8sExternalMetricStatus is the definition k8s.#ExternalMetricStatus of vela/k8s.
var K8sExternalMetricStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#ExternalMetricStatus")

// K8sFCVolumeSource is the definition k8s.#FCVolumeSource of vela/k8s.
var K8sFCVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#FCVolumeSource")

// K8sFieldsV1 is the definition k8s.#FieldsV1 of vela/k8s.
var K8sFieldsV1 = sdk.NewPackageSchema("vela/k8s", "k8s.#FieldsV1")

// K8sFileKeySelector is the definition k8s.#FileKeySelector of vela/k8s.
var K8sFileKeySelector = sdk.NewPackageSchema("vela/k8s", "k8s.#FileKeySelector")

// K8sFlexVolumeSource is the definition k8s.#FlexVolumeSource of vela/k8s.
var K8sFlexVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#FlexVolumeSource")

// K8sFlockerVolumeSource is the definition k8s.#FlockerVolumeSource of vela/k8s.
var K8sFlockerVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#FlockerVolumeSource")

// K8sGCEPersistentDiskVolumeSource is the definition k8s.#GCEPersistentDiskVolumeSource of vela/k8s.
var K8sGCEPersistentDiskVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#GCEPersistentDiskVolumeSource")

// K8sGRPCAction is the definition k8s.#GRPCAction of vela/k8s.
var K8sGRPCAction = sdk.NewPackageSchema("vela/k8s", "k8s.#GRPCAction")

// K8sGitRepoVolumeSource is the definition k8s.#GitRepoVolumeSource of vela/k8s.
var K8sGitRepoVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#GitRepoVolumeSource")

// K8sGlusterfsVolumeSource is the definition k8s.#GlusterfsVolumeSource of vela/k8s.
var K8sGlusterfsVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#GlusterfsVolumeSource")

// K8sHPAScalingPolicy is the definition k8s.#HPAScalingPolicy of vela/k8s.
var K8sHPAScalingPolicy = sdk.NewPackageSchema("vela/k8s", "k8s.#HPAScalingPolicy")

// K8sHPAScalingRules is the definition k8s.#HPAScalingRules of vela/k8s.
var K8sHPAScalingRules = sdk.NewPackageSchema("vela/k8s", "k8s.#HPAScalingRules")

// K8sHTTPGetAction is the definition k8s.#HTTPGetAction of vela/k8s.
var K8sHTTPGetAction = sdk.NewPackageSchema("vela/k8s", "k8s.#HTTPGetAction")

// K8sHTTPHeader is the definition k8s.#HTTPHeader of vela/k8s.
var K8sHTTPHeader = sdk.NewPackageSchema("vela/k8s", "k8s.#HTTPHeader")

// K8sHTTPIngressPath is the definition k8s.#HTTPIngressPath of vela/k8s.
var K8sHTTPIngressPath = sdk.NewPackageSchema("vela/k8s", "k8s.#HTTPIngressPath")

// K8sHTTPIngressRuleValue is the definition k8s.#HTTPIngressRuleValue of vela/k8s.
var K8sHTTPIngressRuleValue = sdk.NewPackageSchema("vela/k8s", "k8s.#HTTPIngressRuleValue")

// K8sHorizontalPodAutoscaler is the definition k8s.#HorizontalPodAutoscaler of vela/k8s.
var K8sHorizontalPodAutoscaler = sdk.NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscaler")

// K8sHorizontalPodAutoscalerBehavior is the definition k8s.#HorizontalPodAutoscalerBehavior of vela/k8s.
var K8sHorizontalPodAutoscalerBehavior = sdk.NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerBehavior")

// K8sHorizontalPodAutoscalerCondition is the definition k8s.#HorizontalPodAutoscalerCondition of vela/k8s.
var K8sHorizontalPodAutoscalerCondition = sdk.NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerCondition")

// K8sHorizontalPodAutoscalerSpec is the definition k8s.#HorizontalPodAutoscalerSpec of vela/k8s.
var K8sHorizontalPodAutoscalerSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerSpec")

// K8sHorizontalPodAutoscalerStatus is the definition k8s.#HorizontalPodAutoscalerStatus of vela/k8s.
var K8sHorizontalPodAutoscalerStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerStatus")

// K8sHostAlias is the definition k8s.#HostAlias of vela/k8s.
var K8sHostAlias = sdk.NewPackageSchema("vela/k8s", "k8s.#HostAlias")

// K8sHostIP is the definition k8s.#HostIP of vela/k8s.
var K8sHostIP = sdk.NewPackageSchema("vela/k8s", "k8s.#HostIP")

// K8sHostPathVolumeSource is the definition k8s.#HostPathVolumeSource of vela/k8s.
var K8sHostPathVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#HostPathVolumeSource")

// K8sISCSIVolumeSource is the definition k8s.#ISCSIVolumeSource of vela/k8s.
var K8sISCSIVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ISCSIVolumeSource")

// K8sImageVolumeSource is the definition k8s.#ImageVolumeSource of vela/k8s.
var K8sImageVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ImageVolumeSource")

// K8sImageVolumeStatus is the definition k8s.#ImageVolumeStatus of vela/k8s.
var K8sImageVolumeStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#ImageVolumeStatus")

// K8sIngress is the definition k8s.#Ingress of vela/k8s.
var K8sIngress = sdk.NewPackageSchema("vela/k8s", "k8s.#Ingress")

// K8sIngressBackend is the definition k8s.#IngressBackend of vela/k8s.
var K8sIngressBackend = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressBackend")

// K8sIngressLoadBalancerIngress is the definition k8s.#IngressLoadBalancerIngress of vela/k8s.
var K8sIngressLoadBalancerIngress = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressLoadBalancerIngress")

// K8sIngressLoadBalancerStatus is the definition k8s.#IngressLoadBalancerStatus of vela/k8s.
var K8sIngressLoadBalancerStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressLoadBalancerStatus")

// K8sIngressPortStatus is the definition k8s.#IngressPortStatus of vela/k8s.
var K8sIngressPortStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressPortStatus")

// K8sIngressRule is the definition k8s.#IngressRule of vela/k8s.
var K8sIngressRule = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressRule")

// K8sIngressRuleValue is the definition k8s.#IngressRuleValue of vela/k8s.
var K8sIngressRuleValue = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressRuleValue")

// K8sIngressServiceBackend is the definition k8s.#IngressServiceBackend of vela/k8s.
var K8sIngressServiceBackend = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressServiceBackend")

// K8sIngressSpec is the definition k8s.#IngressSpec of vela/k8s.
var K8sIngressSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressSpec")

// K8sIngressStatus is the definition k8s.#IngressStatus of vela/k8s.
var K8sIngressStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressStatus")

// K8sIngressTLS is the definition k8s.#IngressTLS of vela/k8s.
var K8sIngressTLS = sdk.NewPackageSchema("vela/k8s", "k8s.#IngressTLS")

// K8sJob is the definition k8s.#Job of vela/k8s.
var K8sJob = sdk.NewPackageSchema("vela/k8s", "k8s.#Job")

// K8sJobCondition is the definition k8s.#JobCondition of vela/k8s.
var K8sJobCondition = sdk.NewPackageSchema("vela/k8s", "k8s.#JobCondition")

// K8sJobSchedulingConfiguration is the definition k8s.#JobSchedulingConfiguration of vela/k8s.
var K8sJobSchedulingConfiguration = sdk.NewPackageSchema("vela/k8s", "k8s.#JobSchedulingConfiguration")

// K8sJobSpec is the definition k8s.#JobSpec of vela/k8s.
var K8sJobSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#JobSpec")

// K8sJobStatus is the definition k8s.#JobStatus of vela/k8s.
var K8sJobStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#JobStatus")

// K8sJobTemplateSpec is the definition k8s.#JobTemplateSpec of vela/k8s.
var K8sJobTemplateSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#JobTemplateSpec")

// K8sKeyToPath is the definition k8s.#KeyToPath of vela/k8s.
var K8sKeyToPath = sdk.NewPackageSchema("vela/k8s", "k8s.#KeyToPath")

// K8sLabelSelector is the definition k8s.#LabelSelector of vela/k8s.
var K8sLabelSelector = sdk.NewPackageSchema("vela/k8s", "k8s.#LabelSelector")

// K8sLabelSelectorRequirement is the definition k8s.#LabelSelectorRequirement of vela/k8s.
var K8sLabelSelectorRequirement = sdk.NewPackageSchema("vela/k8s", "k8s.#LabelSelectorRequirement")

// K8sLifecycle is the definition k8s.#Lifecycle of vela/k8s.
var K8sLifecycle = sdk.NewPackageSchema("vela/k8s", "k8s.#Lifecycle")

// K8sLifecycleHandler is the definition k8s.#LifecycleHandler of vela/k8s.
var K8sLifecycleHandler = sdk.NewPackageSchema("vela/k8s", "k8s.#LifecycleHandler")

// K8sLinuxContainerUser is the definition k8s.#LinuxContainerUser of vela/k8s.
var K8sLinuxContainerUser = sdk.NewPackageSchema("vela/k8s", "k8s.#LinuxContainerUser")

// K8sLoadBalancerIngress is the definition k8s.#LoadBalancerIngress of vela/k8s.
var K8sLoadBalancerIngress = sdk.NewPackageSchema("vela/k8s", "k8s.#LoadBalancerIngress")

// K8sLoadBalancerStatus is the definition k8s.#LoadBalancerStatus of vela/k8s.
var K8sLoadBalancerStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#LoadBalancerStatus")

// K8sLocalObjectReference is the definition k8s.#LocalObjectReference of vela/k8s.
var K8sLocalObjectReference = sdk.NewPackageSchema("vela/k8s", "k8s.#LocalObjectReference")

// K8sManagedFieldsEntry is the definition k8s.#ManagedFieldsEntry of vela/k8s.
var K8sManagedFieldsEntry = sdk.NewPackageSchema("vela/k8s", "k8s.#ManagedFieldsEntry")

// K8sMetricIdentifier is the definition k8s.#MetricIdentifier of vela/k8s.
var K8sMetricIdentifier = sdk.NewPackageSchema("vela/k8s", "k8s.#MetricIdentifier")

// K8sMetricSpec is the definition k8s.#MetricSpec of vela/k8s.
var K8sMetricSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#MetricSpec")

// K8sMetricStatus is the definition k8s.#MetricStatus of vela/k8s.
var K8sMetricStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#MetricStatus")

// K8sMetricTarget is the definition k8s.#MetricTarget of vela/k8s.
var K8sMetricTarget = sdk.NewPackageSchema("vela/k8s", "k8s.#MetricTarget")

// K8sMetricValueStatus is the definition k8s.#MetricValueStatus of vela/k8s.
var K8sMetricValueStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#MetricValueStatus")

// K8sModifyVolumeStatus is the definition k8s.#ModifyVolumeStatus of vela/k8s.
var K8sModifyVolumeStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#ModifyVolumeStatus")

// K8sNFSVolumeSource is the definition k8s.#NFSVolumeSource of vela/k8s.
var K8sNFSVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#NFSVolumeSource")

// K8sNodeAffinity is the definition k8s.#NodeAffinity of vela/k8s.
var K8sNodeAffinity = sdk.NewPackageSchema("vela/k8s", "k8s.#NodeAffinity")

// K8sNodeAllocatableMappedResources is the definition k8s.#NodeAllocatableMappedResources of vela/k8s.
var K8sNodeAllocatableMappedResources = sdk.NewPackageSchema("vela/k8s", "k8s.#NodeAllocatableMappedResources")

// K8sNodeAllocatableOverheadResources is the definition k8s.#NodeAllocatableOverheadResources of vela/k8s.
var K8sNodeAllocatableOverheadResources = sdk.NewPackageSchema("vela/k8s", "k8s.#NodeAllocatableOverheadResources")

// K8sNodeAllocatableResourceClaimStatus is the definition k8s.#NodeAllocatableResourceClaimStatus of vela/k8s.
var K8sNodeAllocatableResourceClaimStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#NodeAllocatableResourceClaimStatus")

// K8sNodeSelector is the definition k8s.#NodeSelector of vela/k8s.
var K8sNodeSelector = sdk.NewPackageSchema("vela/k8s", "k8s.#NodeSelector")

// K8sNodeSelectorRequirement is the definition k8s.#NodeSelectorRequirement of vela/k8s.
var K8sNodeSelectorRequirement = sdk.NewPackageSchema("vela/k8s", "k8s.#NodeSelectorRequirement")

// K8sNodeSelectorTerm is the definition k8s.#NodeSelectorTerm of vela/k8s.
var K8sNodeSelectorTerm = sdk.NewPackageSchema("vela/k8s", "k8s.#NodeSelectorTerm")

// K8sObjectFieldSelector is the definition k8s.#ObjectFieldSelector of vela/k8s.
var K8sObjectFieldSelector = sdk.NewPackageSchema("vela/k8s", "k8s.#ObjectFieldSelector")

// K8sObjectMeta is the definition k8s.#ObjectMeta of vela/k8s.
var K8sObjectMeta = sdk.NewPackageSchema("vela/k8s", "k8s.#ObjectMeta")

// K8sObjectMetricSource is the definition k8s.#ObjectMetricSource of vela/k8s.
var K8sObjectMetricSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ObjectMetricSource")

// K8sObjectMetricStatus is the definition k8s.#ObjectMetricStatus of vela/k8s.
var K8sObjectMetricStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#ObjectMetricStatus")

// K8sObjectReference is the definition k8s.#ObjectReference of vela/k8s.
var K8sObjectReference = sdk.NewPackageSchema("vela/k8s", "k8s.#ObjectReference")

// K8sOwnerReference is the definition k8s.#OwnerReference of vela/k8s.
var K8sOwnerReference = sdk.NewPackageSchema("vela/k8s", "k8s.#OwnerReference")

// K8sPersistentVolumeClaim is the definition k8s.#PersistentVolumeClaim of vela/k8s.
var K8sPersistentVolumeClaim = sdk.NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaim")

// K8sPersistentVolumeClaimCondition is the definition k8s.#PersistentVolumeClaimCondition of vela/k8s.
var K8sPersistentVolumeClaimCondition = sdk.NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimCondition")

// K8sPersistentVolumeClaimSpec is the definition k8s.#PersistentVolumeClaimSpec of vela/k8s.
var K8sPersistentVolumeClaimSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimSpec")

// K8sPersistentVolumeClaimStatus is the definition k8s.#PersistentVolumeClaimStatus of vela/k8s.
var K8sPersistentVolumeClaimStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimStatus")

// K8sPersistentVolumeClaimTemplate is the definition k8s.#PersistentVolumeClaimTemplate of vela/k8s.
var K8sPersistentVolumeClaimTemplate = sdk.NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimTemplate")

// K8sPersistentVolumeClaimVolumeSource is the definition k8s.#PersistentVolumeClaimVolumeSource of vela/k8s.
var K8sPersistentVolumeClaimVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#PersistentVolumeClaimVolumeSource")

// K8sPhotonPersistentDiskVolumeSource is the definition k8s.#PhotonPersistentDiskVolumeSource of vela/k8s.
var K8sPhotonPersistentDiskVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#PhotonPersistentDiskVolumeSource")

// K8sPod is the definition k8s.#Pod of vela/k8s.
var K8sPod = sdk.NewPackageSchema("vela/k8s", "k8s.#Pod")

// K8sPodAffinity is the definition k8s.#PodAffinity of vela/k8s.
var K8sPodAffinity = sdk.NewPackageSchema("vela/k8s", "k8s.#PodAffinity")

// K8sPodAffinityTerm is the definition k8s.#PodAffinityTerm of vela/k8s.
var K8sPodAffinityTerm = sdk.NewPackageSchema("vela/k8s", "k8s.#PodAffinityTerm")

// K8sPodAntiAffinity is the definition k8s.#PodAntiAffinity of vela/k8s.
var K8sPodAntiAffinity = sdk.NewPackageSchema("vela/k8s", "k8s.#PodAntiAffinity")

// K8sPodCertificateProjection is the definition k8s.#PodCertificateProjection of vela/k8s.
var K8sPodCertificateProjection = sdk.NewPackageSchema("vela/k8s", "k8s.#PodCertificateProjection")

// K8sPodCondition is the definition k8s.#PodCondition of vela/k8s.
var K8sPodCondition = sdk.NewPackageSchema("vela/k8s", "k8s.#PodCondition")

// K8sPodDNSConfig is the definition k8s.#PodDNSConfig of vela/k8s.
var K8sPodDNSConfig = sdk.NewPackageSchema("vela/k8s", "k8s.#PodDNSConfig")

// K8sPodDNSConfigOption is the definition k8s.#PodDNSConfigOption of vela/k8s.
var K8sPodDNSConfigOption = sdk.NewPackageSchema("vela/k8s", "k8s.#PodDNSConfigOption")

// K8sPodExtendedResourceClaimStatus is the definition k8s.#PodExtendedResourceClaimStatus of vela/k8s.
var K8sPodExtendedResourceClaimStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#PodExtendedResourceClaimStatus")

// K8sPodFailurePolicy is the definition k8s.#PodFailurePolicy of vela/k8s.
var K8sPodFailurePolicy = sdk.NewPackageSchema("vela/k8s", "k8s.#PodFailurePolicy")

// K8sPodFailurePolicyOnExitCodesRequirement is the definition k8s.#PodFailurePolicyOnExitCodesRequirement of vela/k8s.
var K8sPodFailurePolicyOnExitCodesRequirement = sdk.NewPackageSchema("vela/k8s", "k8s.#PodFailurePolicyOnExitCodesRequirement")

// K8sPodFailurePolicyOnPodConditionsPattern is the definition k8s.#PodFailurePolicyOnPodConditionsPattern of vela/k8s.
var K8sPodFailurePolicyOnPodConditionsPattern = sdk.NewPackageSchema("vela/k8s", "k8s.#PodFailurePolicyOnPodConditionsPattern")

// K8sPodFailurePolicyRule is the definition k8s.#PodFailurePolicyRule of vela/k8s.
var K8sPodFailurePolicyRule = sdk.NewPackageSchema("vela/k8s", "k8s.#PodFailurePolicyRule")

// K8sPodIP is the definition k8s.#PodIP of vela/k8s.
var K8sPodIP = sdk.NewPackageSchema("vela/k8s", "k8s.#PodIP")

// K8sPodOS is the definition k8s.#PodOS of vela/k8s.
var K8sPodOS = sdk.NewPackageSchema("vela/k8s", "k8s.#PodOS")

// K8sPodReadinessGate is the definition k8s.#PodReadinessGate of vela/k8s.
var K8sPodReadinessGate = sdk.NewPackageSchema("vela/k8s", "k8s.#PodReadinessGate")

// K8sPodResourceClaim is the definition k8s.#PodResourceClaim of vela/k8s.
var K8sPodResourceClaim = sdk.NewPackageSchema("vela/k8s", "k8s.#PodResourceClaim")

// K8sPodResourceClaimStatus is the definition k8s.#PodResourceClaimStatus of vela/k8s.
var K8sPodResourceClaimStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#PodResourceClaimStatus")

// K8sPodSchedulingGate is the definition k8s.#PodSchedulingGate of vela/k8s.
var K8sPodSchedulingGate = sdk.NewPackageSchema("vela/k8s", "k8s.#PodSchedulingGate")

// K8sPodSchedulingGroup is the definition k8s.#PodSchedulingGroup of vela/k8s.
var K8sPodSchedulingGroup = sdk.NewPackageSchema("vela/k8s", "k8s.#PodSchedulingGroup")

// K8sPodSecurityContext is the definition k8s.#PodSecurityContext of vela/k8s.
var K8sPodSecurityContext = sdk.NewPackageSchema("vela/k8s", "k8s.#PodSecurityContext")

// K8sPodSpec is the definition k8s.#PodSpec of vela/k8s.
var K8sPodSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#PodSpec")

// K8sPodStatus is the definition k8s.#PodStatus of vela/k8s.
var K8sPodStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#PodStatus")

// K8sPodTemplateSpec is the definition k8s.#PodTemplateSpec of vela/k8s.
var K8sPodTemplateSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#PodTemplateSpec")

// K8sPodVolumeHealth is the definition k8s.#PodVolumeHealth of vela/k8s.
var K8sPodVolumeHealth = sdk.NewPackageSchema("vela/k8s", "k8s.#PodVolumeHealth")

// K8sPodsMetricSource is the definition k8s.#PodsMetricSource of vela/k8s.
var K8sPodsMetricSource = sdk.NewPackageSchema("vela/k8s", "k8s.#PodsMetricSource")

// K8sPodsMetricStatus is the definition k8s.#PodsMetricStatus of vela/k8s.
var K8sPodsMetricStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#PodsMetricStatus")

// K8sPortStatus is the definition k8s.#PortStatus of vela/k8s.
var K8sPortStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#PortStatus")

// K8sPortworxVolumeSource is the definition k8s.#PortworxVolumeSource of vela/k8s.
var K8sPortworxVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#PortworxVolumeSource")

// K8sPreferredSchedulingTerm is the definition k8s.#PreferredSchedulingTerm of vela/k8s.
var K8sPreferredSchedulingTerm = sdk.NewPackageSchema("vela/k8s", "k8s.#PreferredSchedulingTerm")

// K8sProbe is the definition k8s.#Probe of vela/k8s.
var K8sProbe = sdk.NewPackageSchema("vela/k8s", "k8s.#Probe")

// K8sProbeHandler is the definition k8s.#ProbeHandler of vela/k8s.
var K8sProbeHandler = sdk.NewPackageSchema("vela/k8s", "k8s.#ProbeHandler")

// K8sProjectedVolumeSource is the definition k8s.#ProjectedVolumeSource of vela/k8s.
var K8sProjectedVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ProjectedVolumeSource")

// K8sQuobyteVolumeSource is the definition k8s.#QuobyteVolumeSource of vela/k8s.
var K8sQuobyteVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#QuobyteVolumeSource")

// K8sRBDVolumeSource is the definition k8s.#RBDVolumeSource of vela/k8s.
var K8sRBDVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#RBDVolumeSource")

// K8sResourceClaim is the definition k8s.#ResourceClaim of vela/k8s.
var K8sResourceClaim = sdk.NewPackageSchema("vela/k8s", "k8s.#ResourceClaim")

// K8sResourceFieldSelector is the definition k8s.#ResourceFieldSelector of vela/k8s.
var K8sResourceFieldSelector = sdk.NewPackageSchema("vela/k8s", "k8s.#ResourceFieldSelector")

// K8sResourceHealth is the definition k8s.#ResourceHealth of vela/k8s.
var K8sResourceHealth = sdk.NewPackageSchema("vela/k8s", "k8s.#ResourceHealth")

// K8sResourceMetricSource is the definition k8s.#ResourceMetricSource of vela/k8s.
var K8sResourceMetricSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ResourceMetricSource")

// K8sResourceMetricStatus is the definition k8s.#ResourceMetricStatus of vela/k8s.
var K8sResourceMetricStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#ResourceMetricStatus")

// K8sResourceRequirements is the definition k8s.#ResourceRequirements of vela/k8s.
var K8sResourceRequirements = sdk.NewPackageSchema("vela/k8s", "k8s.#ResourceRequirements")

// K8sResourceStatus is the definition k8s.#ResourceStatus of vela/k8s.
var K8sResourceStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#ResourceStatus")

// K8sRollingUpdateDaemonSet is the definition k8s.#RollingUpdateDaemonSet of vela/k8s.
var K8sRollingUpdateDaemonSet = sdk.NewPackageSchema("vela/k8s", "k8s.#RollingUpdateDaemonSet")

// K8sRollingUpdateDeployment is the definition k8s.#RollingUpdateDeployment of vela/k8s.
var K8sRollingUpdateDeployment = sdk.NewPackageSchema("vela/k8s", "k8s.#RollingUpdateDeployment")

// K8sRollingUpdateStatefulSetStrategy is the definition k8s.#RollingUpdateStatefulSetStrategy of vela/k8s.
var K8sRollingUpdateStatefulSetStrategy = sdk.NewPackageSchema("vela/k8s", "k8s.#RollingUpdateStatefulSetStrategy")

// K8sSELinuxOptions is the definition k8s.#SELinuxOptions of vela/k8s.
var K8sSELinuxOptions = sdk.NewPackageSchema("vela/k8s", "k8s.#SELinuxOptions")

// K8sScaleIOVolumeSource is the definition k8s.#ScaleIOVolumeSource of vela/k8s.
var K8sScaleIOVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#ScaleIOVolumeSource")

// K8sSeccompProfile is the definition k8s.#SeccompProfile of vela/k8s.
var K8sSeccompProfile = sdk.NewPackageSchema("vela/k8s", "k8s.#SeccompProfile")

// K8sSecret is the definition k8s.#Secret of vela/k8s.
var K8sSecret = sdk.NewPackageSchema("vela/k8s", "k8s.#Secret")

// K8sSecretEnvSource is the definition k8s.#SecretEnvSource of vela/k8s.
var K8sSecretEnvSource = sdk.NewPackageSchema("vela/k8s", "k8s.#SecretEnvSource")

// K8sSecretKeySelector is the definition k8s.#SecretKeySelector of vela/k8s.
var K8sSecretKeySelector = sdk.NewPackageSchema("vela/k8s", "k8s.#SecretKeySelector")

// K8sSecretProjection is the definition k8s.#SecretProjection of vela/k8s.
var K8sSecretProjection = sdk.NewPackageSchema("vela/k8s", "k8s.#SecretProjection")

// K8sSecretVolumeSource is the definition k8s.#SecretVolumeSource of vela/k8s.
var K8sSecretVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#SecretVolumeSource")

// K8sSecurityContext is the definition k8s.#SecurityContext of vela/k8s.
var K8sSecurityContext = sdk.NewPackageSchema("vela/k8s", "k8s.#SecurityContext")

// K8sService is the definition k8s.#Service of vela/k8s.
var K8sService = sdk.NewPackageSchema("vela/k8s", "k8s.#Service")

// K8sServiceAccountTokenProjection is the definition k8s.#ServiceAccountTokenProjection of vela/k8s.
var K8sServiceAccountTokenProjection = sdk.NewPackageSchema("vela/k8s", "k8s.#ServiceAccountTokenProjection")

// K8sServiceBackendPort is the definition k8s.#ServiceBackendPort of vela/k8s.
var K8sServiceBackendPort = sdk.NewPackageSchema("vela/k8s", "k8s.#ServiceBackendPort")

// K8sServicePort is the definition k8s.#ServicePort of vela/k8s.
var K8sServicePort = sdk.NewPackageSchema("vela/k8s", "k8s.#ServicePort")

// K8sServiceSpec is the definition k8s.#ServiceSpec of vela/k8s.
var K8sServiceSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#ServiceSpec")

// K8sServiceStatus is the definition k8s.#ServiceStatus of vela/k8s.
var K8sServiceStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#ServiceStatus")

// K8sSessionAffinityConfig is the definition k8s.#SessionAffinityConfig of vela/k8s.
var K8sSessionAffinityConfig = sdk.NewPackageSchema("vela/k8s", "k8s.#SessionAffinityConfig")

// K8sSleepAction is the definition k8s.#SleepAction of vela/k8s.
var K8sSleepAction = sdk.NewPackageSchema("vela/k8s", "k8s.#SleepAction")

// K8sStatefulSet is the definition k8s.#StatefulSet of vela/k8s.
var K8sStatefulSet = sdk.NewPackageSchema("vela/k8s", "k8s.#StatefulSet")

// K8sStatefulSetCondition is the definition k8s.#StatefulSetCondition of vela/k8s.
var K8sStatefulSetCondition = sdk.NewPackageSchema("vela/k8s", "k8s.#StatefulSetCondition")

// K8sStatefulSetOrdinals is the definition k8s.#StatefulSetOrdinals of vela/k8s.
var K8sStatefulSetOrdinals = sdk.NewPackageSchema("vela/k8s", "k8s.#StatefulSetOrdinals")

// K8sStatefulSetPersistentVolumeClaimRetentionPolicy is the definition k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy of vela/k8s.
var K8sStatefulSetPersistentVolumeClaimRetentionPolicy = sdk.NewPackageSchema("vela/k8s", "k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy")

// K8sStatefulSetSpec is the definition k8s.#StatefulSetSpec of vela/k8s.
var K8sStatefulSetSpec = sdk.NewPackageSchema("vela/k8s", "k8s.#StatefulSetSpec")

// K8sStatefulSetStatus is the definition k8s.#StatefulSetStatus of vela/k8s.
var K8sStatefulSetStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#StatefulSetStatus")

// K8sStatefulSetUpdateStrategy is the definition k8s.#StatefulSetUpdateStrategy of vela/k8s.
var K8sStatefulSetUpdateStrategy = sdk.NewPackageSchema("vela/k8s", "k8s.#StatefulSetUpdateStrategy")

// K8sStorageOSVolumeSource is the definition k8s.#StorageOSVolumeSource of vela/k8s.
var K8sStorageOSVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#StorageOSVolumeSource")

// K8sSuccessPolicy is the definition k8s.#SuccessPolicy of vela/k8s.
var K8sSuccessPolicy = sdk.NewPackageSchema("vela/k8s", "k8s.#SuccessPolicy")

// K8sSuccessPolicyRule is the definition k8s.#SuccessPolicyRule of vela/k8s.
var K8sSuccessPolicyRule = sdk.NewPackageSchema("vela/k8s", "k8s.#SuccessPolicyRule")

// K8sSysctl is the definition k8s.#Sysctl of vela/k8s.
var K8sSysctl = sdk.NewPackageSchema("vela/k8s", "k8s.#Sysctl")

// K8sTCPSocketAction is the definition k8s.#TCPSocketAction of vela/k8s.
var K8sTCPSocketAction = sdk.NewPackageSchema("vela/k8s", "k8s.#TCPSocketAction")

// K8sToleration is the definition k8s.#Toleration of vela/k8s.
var K8sToleration = sdk.NewPackageSchema("vela/k8s", "k8s.#Toleration")

// K8sTopologyConstraint is the definition k8s.#TopologyConstraint of vela/k8s.
var K8sTopologyConstraint = sdk.NewPackageSchema("vela/k8s", "k8s.#TopologyConstraint")

// K8sTopologySpreadConstraint is the definition k8s.#TopologySpreadConstraint of vela/k8s.
var K8sTopologySpreadConstraint = sdk.NewPackageSchema("vela/k8s", "k8s.#TopologySpreadConstraint")

// K8sTypeMeta is the definition k8s.#TypeMeta of vela/k8s.
var K8sTypeMeta = sdk.NewPackageSchema("vela/k8s", "k8s.#TypeMeta")

// K8sTypedLocalObjectReference is the definition k8s.#TypedLocalObjectReference of vela/k8s.
var K8sTypedLocalObjectReference = sdk.NewPackageSchema("vela/k8s", "k8s.#TypedLocalObjectReference")

// K8sTypedObjectReference is the definition k8s.#TypedObjectReference of vela/k8s.
var K8sTypedObjectReference = sdk.NewPackageSchema("vela/k8s", "k8s.#TypedObjectReference")

// K8sUncountedTerminatedPods is the definition k8s.#UncountedTerminatedPods of vela/k8s.
var K8sUncountedTerminatedPods = sdk.NewPackageSchema("vela/k8s", "k8s.#UncountedTerminatedPods")

// K8sVolume is the definition k8s.#Volume of vela/k8s.
var K8sVolume = sdk.NewPackageSchema("vela/k8s", "k8s.#Volume")

// K8sVolumeDevice is the definition k8s.#VolumeDevice of vela/k8s.
var K8sVolumeDevice = sdk.NewPackageSchema("vela/k8s", "k8s.#VolumeDevice")

// K8sVolumeHealthCondition is the definition k8s.#VolumeHealthCondition of vela/k8s.
var K8sVolumeHealthCondition = sdk.NewPackageSchema("vela/k8s", "k8s.#VolumeHealthCondition")

// K8sVolumeHealthStatus is the definition k8s.#VolumeHealthStatus of vela/k8s.
var K8sVolumeHealthStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#VolumeHealthStatus")

// K8sVolumeMount is the definition k8s.#VolumeMount of vela/k8s.
var K8sVolumeMount = sdk.NewPackageSchema("vela/k8s", "k8s.#VolumeMount")

// K8sVolumeMountStatus is the definition k8s.#VolumeMountStatus of vela/k8s.
var K8sVolumeMountStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#VolumeMountStatus")

// K8sVolumeProjection is the definition k8s.#VolumeProjection of vela/k8s.
var K8sVolumeProjection = sdk.NewPackageSchema("vela/k8s", "k8s.#VolumeProjection")

// K8sVolumeResourceRequirements is the definition k8s.#VolumeResourceRequirements of vela/k8s.
var K8sVolumeResourceRequirements = sdk.NewPackageSchema("vela/k8s", "k8s.#VolumeResourceRequirements")

// K8sVolumeSource is the definition k8s.#VolumeSource of vela/k8s.
var K8sVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#VolumeSource")

// K8sVolumeStatus is the definition k8s.#VolumeStatus of vela/k8s.
var K8sVolumeStatus = sdk.NewPackageSchema("vela/k8s", "k8s.#VolumeStatus")

// K8sVsphereVirtualDiskVolumeSource is the definition k8s.#VsphereVirtualDiskVolumeSource of vela/k8s.
var K8sVsphereVirtualDiskVolumeSource = sdk.NewPackageSchema("vela/k8s", "k8s.#VsphereVirtualDiskVolumeSource")

// K8sWeightedPodAffinityTerm is the definition k8s.#WeightedPodAffinityTerm of vela/k8s.
var K8sWeightedPodAffinityTerm = sdk.NewPackageSchema("vela/k8s", "k8s.#WeightedPodAffinityTerm")

// K8sWindowsSecurityContextOptions is the definition k8s.#WindowsSecurityContextOptions of vela/k8s.
var K8sWindowsSecurityContextOptions = sdk.NewPackageSchema("vela/k8s", "k8s.#WindowsSecurityContextOptions")

// K8sWorkloadPodGroupAllDisruptionMode is the definition k8s.#WorkloadPodGroupAllDisruptionMode of vela/k8s.
var K8sWorkloadPodGroupAllDisruptionMode = sdk.NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupAllDisruptionMode")

// K8sWorkloadPodGroupBasicSchedulingPolicy is the definition k8s.#WorkloadPodGroupBasicSchedulingPolicy of vela/k8s.
var K8sWorkloadPodGroupBasicSchedulingPolicy = sdk.NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupBasicSchedulingPolicy")

// K8sWorkloadPodGroupDisruptionMode is the definition k8s.#WorkloadPodGroupDisruptionMode of vela/k8s.
var K8sWorkloadPodGroupDisruptionMode = sdk.NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupDisruptionMode")

// K8sWorkloadPodGroupGangSchedulingPolicy is the definition k8s.#WorkloadPodGroupGangSchedulingPolicy of vela/k8s.
var K8sWorkloadPodGroupGangSchedulingPolicy = sdk.NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupGangSchedulingPolicy")

// K8sWorkloadPodGroupResourceClaim is the definition k8s.#WorkloadPodGroupResourceClaim of vela/k8s.
var K8sWorkloadPodGroupResourceClaim = sdk.NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupResourceClaim")

// K8sWorkloadPodGroupSchedulingConstraints is the definition k8s.#WorkloadPodGroupSchedulingConstraints of vela/k8s.
var K8sWorkloadPodGroupSchedulingConstraints = sdk.NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingConstraints")

// K8sWorkloadPodGroupSchedulingPolicy is the definition k8s.#WorkloadPodGroupSchedulingPolicy of vela/k8s.
var K8sWorkloadPodGroupSchedulingPolicy = sdk.NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingPolicy")

// K8sWorkloadPodGroupSingleDisruptionMode is the definition k8s.#WorkloadPodGroupSingleDisruptionMode of vela/k8s.
var K8sWorkloadPodGroupSingleDisruptionMode = sdk.NewPackageSchema("vela/k8s", "k8s.#WorkloadPodGroupSingleDisruptionMode")

// VelaconfigObjectRef is the definition velaconfig.#ObjectRef of vela/velaconfig.
var VelaconfigObjectRef = sdk.NewPackageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
