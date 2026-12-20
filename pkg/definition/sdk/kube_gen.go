// Code generated from the Kubernetes API types; DO NOT EDIT.

package sdk

// AWSElasticBlockStoreVolumeSource is the Kubernetes API type, with every field taking a Val.
type AWSElasticBlockStoreVolumeSource struct {
	ValOf[AWSElasticBlockStoreVolumeSource] `json:"-"`
	VolumeID                                Val[string] `json:"volumeID,omitzero"`
	FsType                                  Val[string] `json:"fsType,omitzero"`
	Partition                               Val[int]    `json:"partition,omitzero"`
	ReadOnly                                Val[bool]   `json:"readOnly,omitzero"`
}

// AWSElasticBlockStoreVolumeSourceRef reads a AWSElasticBlockStoreVolumeSource through its fields.
type AWSElasticBlockStoreVolumeSourceRef struct {
	Ref[AWSElasticBlockStoreVolumeSource]
}

// AWSElasticBlockStoreVolumeSourceAt reads r through its fields.
func AWSElasticBlockStoreVolumeSourceAt(r Ref[AWSElasticBlockStoreVolumeSource]) AWSElasticBlockStoreVolumeSourceRef {
	return AWSElasticBlockStoreVolumeSourceRef{r}
}

func (r AWSElasticBlockStoreVolumeSourceRef) VolumeID() Ref[string] {
	return Child[string](r.Ref, "volumeID")
}

func (r AWSElasticBlockStoreVolumeSourceRef) FsType() Ref[string] {
	return Child[string](r.Ref, "fsType")
}

func (r AWSElasticBlockStoreVolumeSourceRef) Partition() Ref[int] {
	return Child[int](r.Ref, "partition")
}

func (r AWSElasticBlockStoreVolumeSourceRef) ReadOnly() Ref[bool] {
	return Child[bool](r.Ref, "readOnly")
}

// Affinity is the Kubernetes API type, with every field taking a Val.
type Affinity struct {
	ValOf[Affinity] `json:"-"`
	NodeAffinity    Val[NodeAffinity]    `json:"nodeAffinity,omitzero"`
	PodAffinity     Val[PodAffinity]     `json:"podAffinity,omitzero"`
	PodAntiAffinity Val[PodAntiAffinity] `json:"podAntiAffinity,omitzero"`
}

// AffinityRef reads a Affinity through its fields.
type AffinityRef struct{ Ref[Affinity] }

// AffinityAt reads r through its fields.
func AffinityAt(r Ref[Affinity]) AffinityRef { return AffinityRef{r} }

func (r AffinityRef) NodeAffinity() NodeAffinityRef {
	return NodeAffinityAt(Child[NodeAffinity](r.Ref, "nodeAffinity"))
}

func (r AffinityRef) PodAffinity() PodAffinityRef {
	return PodAffinityAt(Child[PodAffinity](r.Ref, "podAffinity"))
}

func (r AffinityRef) PodAntiAffinity() PodAntiAffinityRef {
	return PodAntiAffinityAt(Child[PodAntiAffinity](r.Ref, "podAntiAffinity"))
}

// AppArmorProfile is the Kubernetes API type, with every field taking a Val.
type AppArmorProfile struct {
	ValOf[AppArmorProfile] `json:"-"`
	Type                   Val[string] `json:"type,omitzero"`
	LocalhostProfile       Val[string] `json:"localhostProfile,omitzero"`
}

// AppArmorProfileRef reads a AppArmorProfile through its fields.
type AppArmorProfileRef struct{ Ref[AppArmorProfile] }

// AppArmorProfileAt reads r through its fields.
func AppArmorProfileAt(r Ref[AppArmorProfile]) AppArmorProfileRef { return AppArmorProfileRef{r} }

func (r AppArmorProfileRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r AppArmorProfileRef) LocalhostProfile() Ref[string] {
	return Child[string](r.Ref, "localhostProfile")
}

// AzureDiskVolumeSource is the Kubernetes API type, with every field taking a Val.
type AzureDiskVolumeSource struct {
	ValOf[AzureDiskVolumeSource] `json:"-"`
	DiskName                     Val[string] `json:"diskName,omitzero"`
	DiskURI                      Val[string] `json:"diskURI,omitzero"`
	CachingMode                  Val[string] `json:"cachingMode,omitzero"`
	FsType                       Val[string] `json:"fsType,omitzero"`
	ReadOnly                     Val[bool]   `json:"readOnly,omitzero"`
	Kind                         Val[string] `json:"kind,omitzero"`
}

// AzureDiskVolumeSourceRef reads a AzureDiskVolumeSource through its fields.
type AzureDiskVolumeSourceRef struct{ Ref[AzureDiskVolumeSource] }

// AzureDiskVolumeSourceAt reads r through its fields.
func AzureDiskVolumeSourceAt(r Ref[AzureDiskVolumeSource]) AzureDiskVolumeSourceRef {
	return AzureDiskVolumeSourceRef{r}
}

func (r AzureDiskVolumeSourceRef) DiskName() Ref[string] { return Child[string](r.Ref, "diskName") }

func (r AzureDiskVolumeSourceRef) DiskURI() Ref[string] { return Child[string](r.Ref, "diskURI") }

func (r AzureDiskVolumeSourceRef) CachingMode() Ref[string] {
	return Child[string](r.Ref, "cachingMode")
}

func (r AzureDiskVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r AzureDiskVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r AzureDiskVolumeSourceRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

// AzureFileVolumeSource is the Kubernetes API type, with every field taking a Val.
type AzureFileVolumeSource struct {
	ValOf[AzureFileVolumeSource] `json:"-"`
	SecretName                   Val[string] `json:"secretName,omitzero"`
	ShareName                    Val[string] `json:"shareName,omitzero"`
	ReadOnly                     Val[bool]   `json:"readOnly,omitzero"`
}

// AzureFileVolumeSourceRef reads a AzureFileVolumeSource through its fields.
type AzureFileVolumeSourceRef struct{ Ref[AzureFileVolumeSource] }

// AzureFileVolumeSourceAt reads r through its fields.
func AzureFileVolumeSourceAt(r Ref[AzureFileVolumeSource]) AzureFileVolumeSourceRef {
	return AzureFileVolumeSourceRef{r}
}

func (r AzureFileVolumeSourceRef) SecretName() Ref[string] { return Child[string](r.Ref, "secretName") }

func (r AzureFileVolumeSourceRef) ShareName() Ref[string] { return Child[string](r.Ref, "shareName") }

func (r AzureFileVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

// CSIVolumeSource is the Kubernetes API type, with every field taking a Val.
type CSIVolumeSource struct {
	ValOf[CSIVolumeSource] `json:"-"`
	Driver                 Val[string]               `json:"driver,omitzero"`
	ReadOnly               Val[bool]                 `json:"readOnly,omitzero"`
	FsType                 Val[string]               `json:"fsType,omitzero"`
	VolumeAttributes       Val[map[string]string]    `json:"volumeAttributes,omitzero"`
	NodePublishSecretRef   Val[LocalObjectReference] `json:"nodePublishSecretRef,omitzero"`
}

// CSIVolumeSourceRef reads a CSIVolumeSource through its fields.
type CSIVolumeSourceRef struct{ Ref[CSIVolumeSource] }

// CSIVolumeSourceAt reads r through its fields.
func CSIVolumeSourceAt(r Ref[CSIVolumeSource]) CSIVolumeSourceRef { return CSIVolumeSourceRef{r} }

func (r CSIVolumeSourceRef) Driver() Ref[string] { return Child[string](r.Ref, "driver") }

func (r CSIVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r CSIVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r CSIVolumeSourceRef) VolumeAttributes() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "volumeAttributes")
}

func (r CSIVolumeSourceRef) NodePublishSecretRef() LocalObjectReferenceRef {
	return LocalObjectReferenceAt(Child[LocalObjectReference](r.Ref, "nodePublishSecretRef"))
}

// Capabilities is the Kubernetes API type, with every field taking a Val.
type Capabilities struct {
	ValOf[Capabilities] `json:"-"`
	Add                 Val[[]string] `json:"add,omitzero"`
	Drop                Val[[]string] `json:"drop,omitzero"`
}

// CapabilitiesRef reads a Capabilities through its fields.
type CapabilitiesRef struct{ Ref[Capabilities] }

// CapabilitiesAt reads r through its fields.
func CapabilitiesAt(r Ref[Capabilities]) CapabilitiesRef { return CapabilitiesRef{r} }

func (r CapabilitiesRef) Add() Ref[[]string] { return Child[[]string](r.Ref, "add") }

func (r CapabilitiesRef) Drop() Ref[[]string] { return Child[[]string](r.Ref, "drop") }

// CephFSVolumeSource is the Kubernetes API type, with every field taking a Val.
type CephFSVolumeSource struct {
	ValOf[CephFSVolumeSource] `json:"-"`
	Monitors                  Val[[]string]             `json:"monitors,omitzero"`
	Path                      Val[string]               `json:"path,omitzero"`
	User                      Val[string]               `json:"user,omitzero"`
	SecretFile                Val[string]               `json:"secretFile,omitzero"`
	SecretRef                 Val[LocalObjectReference] `json:"secretRef,omitzero"`
	ReadOnly                  Val[bool]                 `json:"readOnly,omitzero"`
}

// CephFSVolumeSourceRef reads a CephFSVolumeSource through its fields.
type CephFSVolumeSourceRef struct{ Ref[CephFSVolumeSource] }

// CephFSVolumeSourceAt reads r through its fields.
func CephFSVolumeSourceAt(r Ref[CephFSVolumeSource]) CephFSVolumeSourceRef {
	return CephFSVolumeSourceRef{r}
}

func (r CephFSVolumeSourceRef) Monitors() Ref[[]string] { return Child[[]string](r.Ref, "monitors") }

func (r CephFSVolumeSourceRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r CephFSVolumeSourceRef) User() Ref[string] { return Child[string](r.Ref, "user") }

func (r CephFSVolumeSourceRef) SecretFile() Ref[string] { return Child[string](r.Ref, "secretFile") }

func (r CephFSVolumeSourceRef) SecretRef() LocalObjectReferenceRef {
	return LocalObjectReferenceAt(Child[LocalObjectReference](r.Ref, "secretRef"))
}

func (r CephFSVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

// CinderVolumeSource is the Kubernetes API type, with every field taking a Val.
type CinderVolumeSource struct {
	ValOf[CinderVolumeSource] `json:"-"`
	VolumeID                  Val[string]               `json:"volumeID,omitzero"`
	FsType                    Val[string]               `json:"fsType,omitzero"`
	ReadOnly                  Val[bool]                 `json:"readOnly,omitzero"`
	SecretRef                 Val[LocalObjectReference] `json:"secretRef,omitzero"`
}

// CinderVolumeSourceRef reads a CinderVolumeSource through its fields.
type CinderVolumeSourceRef struct{ Ref[CinderVolumeSource] }

// CinderVolumeSourceAt reads r through its fields.
func CinderVolumeSourceAt(r Ref[CinderVolumeSource]) CinderVolumeSourceRef {
	return CinderVolumeSourceRef{r}
}

func (r CinderVolumeSourceRef) VolumeID() Ref[string] { return Child[string](r.Ref, "volumeID") }

func (r CinderVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r CinderVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r CinderVolumeSourceRef) SecretRef() LocalObjectReferenceRef {
	return LocalObjectReferenceAt(Child[LocalObjectReference](r.Ref, "secretRef"))
}

// ClientIPConfig is the Kubernetes API type, with every field taking a Val.
type ClientIPConfig struct {
	ValOf[ClientIPConfig] `json:"-"`
	TimeoutSeconds        Val[int] `json:"timeoutSeconds,omitzero"`
}

// ClientIPConfigRef reads a ClientIPConfig through its fields.
type ClientIPConfigRef struct{ Ref[ClientIPConfig] }

// ClientIPConfigAt reads r through its fields.
func ClientIPConfigAt(r Ref[ClientIPConfig]) ClientIPConfigRef { return ClientIPConfigRef{r} }

func (r ClientIPConfigRef) TimeoutSeconds() Ref[int] { return Child[int](r.Ref, "timeoutSeconds") }

// ClusterTrustBundleProjection is the Kubernetes API type, with every field taking a Val.
type ClusterTrustBundleProjection struct {
	ValOf[ClusterTrustBundleProjection] `json:"-"`
	Name                                Val[string]        `json:"name,omitzero"`
	SignerName                          Val[string]        `json:"signerName,omitzero"`
	LabelSelector                       Val[LabelSelector] `json:"labelSelector,omitzero"`
	Optional                            Val[bool]          `json:"optional,omitzero"`
	Path                                Val[string]        `json:"path,omitzero"`
	User                                Val[int]           `json:"user,omitzero"`
}

// ClusterTrustBundleProjectionRef reads a ClusterTrustBundleProjection through its fields.
type ClusterTrustBundleProjectionRef struct {
	Ref[ClusterTrustBundleProjection]
}

// ClusterTrustBundleProjectionAt reads r through its fields.
func ClusterTrustBundleProjectionAt(r Ref[ClusterTrustBundleProjection]) ClusterTrustBundleProjectionRef {
	return ClusterTrustBundleProjectionRef{r}
}

func (r ClusterTrustBundleProjectionRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ClusterTrustBundleProjectionRef) SignerName() Ref[string] {
	return Child[string](r.Ref, "signerName")
}

func (r ClusterTrustBundleProjectionRef) LabelSelector() LabelSelectorRef {
	return LabelSelectorAt(Child[LabelSelector](r.Ref, "labelSelector"))
}

func (r ClusterTrustBundleProjectionRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

func (r ClusterTrustBundleProjectionRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r ClusterTrustBundleProjectionRef) User() Ref[int] { return Child[int](r.Ref, "user") }

// Condition is the Kubernetes API type, with every field taking a Val.
type Condition struct {
	ValOf[Condition]   `json:"-"`
	Type               Val[string] `json:"type,omitzero"`
	Status             Val[string] `json:"status,omitzero"`
	ObservedGeneration Val[int]    `json:"observedGeneration,omitzero"`
	LastTransitionTime Val[string] `json:"lastTransitionTime,omitzero"`
	Reason             Val[string] `json:"reason,omitzero"`
	Message            Val[string] `json:"message,omitzero"`
}

// ConditionRef reads a Condition through its fields.
type ConditionRef struct{ Ref[Condition] }

// ConditionAt reads r through its fields.
func ConditionAt(r Ref[Condition]) ConditionRef { return ConditionRef{r} }

func (r ConditionRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r ConditionRef) Status() Ref[string] { return Child[string](r.Ref, "status") }

func (r ConditionRef) ObservedGeneration() Ref[int] { return Child[int](r.Ref, "observedGeneration") }

func (r ConditionRef) LastTransitionTime() Ref[string] {
	return Child[string](r.Ref, "lastTransitionTime")
}

func (r ConditionRef) Reason() Ref[string] { return Child[string](r.Ref, "reason") }

func (r ConditionRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// ConfigMap is the Kubernetes API type, with every field taking a Val.
type ConfigMap struct {
	ValOf[ConfigMap] `json:"-"`
	ApiVersion       Val[string]            `json:"apiVersion,omitzero"`
	Kind             Val[string]            `json:"kind,omitzero"`
	Metadata         Val[ObjectMeta]        `json:"metadata,omitzero"`
	Immutable        Val[bool]              `json:"immutable,omitzero"`
	Data             Val[map[string]string] `json:"data,omitzero"`
	BinaryData       Val[map[string]string] `json:"binaryData,omitzero"`
}

// ConfigMapRef reads a ConfigMap through its fields.
type ConfigMapRef struct{ Ref[ConfigMap] }

// ConfigMapAt reads r through its fields.
func ConfigMapAt(r Ref[ConfigMap]) ConfigMapRef { return ConfigMapRef{r} }

func (r ConfigMapRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r ConfigMapRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r ConfigMapRef) Metadata() ObjectMetaRef {
	return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata"))
}

func (r ConfigMapRef) Immutable() Ref[bool] { return Child[bool](r.Ref, "immutable") }

func (r ConfigMapRef) Data() Ref[map[string]string] { return Child[map[string]string](r.Ref, "data") }

func (r ConfigMapRef) BinaryData() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "binaryData")
}

// ConfigMapEnvSource is the Kubernetes API type, with every field taking a Val.
type ConfigMapEnvSource struct {
	ValOf[ConfigMapEnvSource] `json:"-"`
	Name                      Val[string] `json:"name,omitzero"`
	Optional                  Val[bool]   `json:"optional,omitzero"`
}

// ConfigMapEnvSourceRef reads a ConfigMapEnvSource through its fields.
type ConfigMapEnvSourceRef struct{ Ref[ConfigMapEnvSource] }

// ConfigMapEnvSourceAt reads r through its fields.
func ConfigMapEnvSourceAt(r Ref[ConfigMapEnvSource]) ConfigMapEnvSourceRef {
	return ConfigMapEnvSourceRef{r}
}

func (r ConfigMapEnvSourceRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigMapEnvSourceRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

// ConfigMapKeySelector is the Kubernetes API type, with every field taking a Val.
type ConfigMapKeySelector struct {
	ValOf[ConfigMapKeySelector] `json:"-"`
	Name                        Val[string] `json:"name,omitzero"`
	Key                         Val[string] `json:"key,omitzero"`
	Optional                    Val[bool]   `json:"optional,omitzero"`
}

// ConfigMapKeySelectorRef reads a ConfigMapKeySelector through its fields.
type ConfigMapKeySelectorRef struct{ Ref[ConfigMapKeySelector] }

// ConfigMapKeySelectorAt reads r through its fields.
func ConfigMapKeySelectorAt(r Ref[ConfigMapKeySelector]) ConfigMapKeySelectorRef {
	return ConfigMapKeySelectorRef{r}
}

func (r ConfigMapKeySelectorRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigMapKeySelectorRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r ConfigMapKeySelectorRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

// ConfigMapProjection is the Kubernetes API type, with every field taking a Val.
type ConfigMapProjection struct {
	ValOf[ConfigMapProjection] `json:"-"`
	Name                       Val[string]      `json:"name,omitzero"`
	Items                      Val[[]KeyToPath] `json:"items,omitzero"`
	Optional                   Val[bool]        `json:"optional,omitzero"`
}

// ConfigMapProjectionRef reads a ConfigMapProjection through its fields.
type ConfigMapProjectionRef struct{ Ref[ConfigMapProjection] }

// ConfigMapProjectionAt reads r through its fields.
func ConfigMapProjectionAt(r Ref[ConfigMapProjection]) ConfigMapProjectionRef {
	return ConfigMapProjectionRef{r}
}

func (r ConfigMapProjectionRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigMapProjectionRef) Items() Ref[[]KeyToPath] { return Child[[]KeyToPath](r.Ref, "items") }

func (r ConfigMapProjectionRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

// ConfigMapVolumeSource is the Kubernetes API type, with every field taking a Val.
type ConfigMapVolumeSource struct {
	ValOf[ConfigMapVolumeSource] `json:"-"`
	Name                         Val[string]      `json:"name,omitzero"`
	Items                        Val[[]KeyToPath] `json:"items,omitzero"`
	DefaultMode                  Val[int]         `json:"defaultMode,omitzero"`
	Optional                     Val[bool]        `json:"optional,omitzero"`
	DefaultUser                  Val[int]         `json:"defaultUser,omitzero"`
}

// ConfigMapVolumeSourceRef reads a ConfigMapVolumeSource through its fields.
type ConfigMapVolumeSourceRef struct{ Ref[ConfigMapVolumeSource] }

// ConfigMapVolumeSourceAt reads r through its fields.
func ConfigMapVolumeSourceAt(r Ref[ConfigMapVolumeSource]) ConfigMapVolumeSourceRef {
	return ConfigMapVolumeSourceRef{r}
}

func (r ConfigMapVolumeSourceRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ConfigMapVolumeSourceRef) Items() Ref[[]KeyToPath] { return Child[[]KeyToPath](r.Ref, "items") }

func (r ConfigMapVolumeSourceRef) DefaultMode() Ref[int] { return Child[int](r.Ref, "defaultMode") }

func (r ConfigMapVolumeSourceRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

func (r ConfigMapVolumeSourceRef) DefaultUser() Ref[int] { return Child[int](r.Ref, "defaultUser") }

// Container is the Kubernetes API type, with every field taking a Val.
type Container struct {
	ValOf[Container]         `json:"-"`
	Name                     Val[string]                  `json:"name,omitzero"`
	Image                    Val[string]                  `json:"image,omitzero"`
	Command                  Val[[]string]                `json:"command,omitzero"`
	Args                     Val[[]string]                `json:"args,omitzero"`
	WorkingDir               Val[string]                  `json:"workingDir,omitzero"`
	Ports                    Val[[]ContainerPort]         `json:"ports,omitzero"`
	EnvFrom                  Val[[]EnvFromSource]         `json:"envFrom,omitzero"`
	Env                      Val[[]EnvVar]                `json:"env,omitzero"`
	Resources                Val[ResourceRequirements]    `json:"resources,omitzero"`
	ResizePolicy             Val[[]ContainerResizePolicy] `json:"resizePolicy,omitzero"`
	RestartPolicy            Val[string]                  `json:"restartPolicy,omitzero"`
	RestartPolicyRules       Val[[]ContainerRestartRule]  `json:"restartPolicyRules,omitzero"`
	VolumeMounts             Val[[]VolumeMount]           `json:"volumeMounts,omitzero"`
	VolumeDevices            Val[[]VolumeDevice]          `json:"volumeDevices,omitzero"`
	LivenessProbe            Val[Probe]                   `json:"livenessProbe,omitzero"`
	ReadinessProbe           Val[Probe]                   `json:"readinessProbe,omitzero"`
	StartupProbe             Val[Probe]                   `json:"startupProbe,omitzero"`
	Lifecycle                Val[Lifecycle]               `json:"lifecycle,omitzero"`
	TerminationMessagePath   Val[string]                  `json:"terminationMessagePath,omitzero"`
	TerminationMessagePolicy Val[string]                  `json:"terminationMessagePolicy,omitzero"`
	ImagePullPolicy          Val[string]                  `json:"imagePullPolicy,omitzero"`
	SecurityContext          Val[SecurityContext]         `json:"securityContext,omitzero"`
	Stdin                    Val[bool]                    `json:"stdin,omitzero"`
	StdinOnce                Val[bool]                    `json:"stdinOnce,omitzero"`
	Tty                      Val[bool]                    `json:"tty,omitzero"`
}

// ContainerRef reads a Container through its fields.
type ContainerRef struct{ Ref[Container] }

// ContainerAt reads r through its fields.
func ContainerAt(r Ref[Container]) ContainerRef { return ContainerRef{r} }

func (r ContainerRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ContainerRef) Image() Ref[string] { return Child[string](r.Ref, "image") }

func (r ContainerRef) Command() Ref[[]string] { return Child[[]string](r.Ref, "command") }

func (r ContainerRef) Args() Ref[[]string] { return Child[[]string](r.Ref, "args") }

func (r ContainerRef) WorkingDir() Ref[string] { return Child[string](r.Ref, "workingDir") }

func (r ContainerRef) Ports() Ref[[]ContainerPort] { return Child[[]ContainerPort](r.Ref, "ports") }

func (r ContainerRef) EnvFrom() Ref[[]EnvFromSource] { return Child[[]EnvFromSource](r.Ref, "envFrom") }

func (r ContainerRef) Env() Ref[[]EnvVar] { return Child[[]EnvVar](r.Ref, "env") }

func (r ContainerRef) Resources() ResourceRequirementsRef {
	return ResourceRequirementsAt(Child[ResourceRequirements](r.Ref, "resources"))
}

func (r ContainerRef) ResizePolicy() Ref[[]ContainerResizePolicy] {
	return Child[[]ContainerResizePolicy](r.Ref, "resizePolicy")
}

func (r ContainerRef) RestartPolicy() Ref[string] { return Child[string](r.Ref, "restartPolicy") }

func (r ContainerRef) RestartPolicyRules() Ref[[]ContainerRestartRule] {
	return Child[[]ContainerRestartRule](r.Ref, "restartPolicyRules")
}

func (r ContainerRef) VolumeMounts() Ref[[]VolumeMount] {
	return Child[[]VolumeMount](r.Ref, "volumeMounts")
}

func (r ContainerRef) VolumeDevices() Ref[[]VolumeDevice] {
	return Child[[]VolumeDevice](r.Ref, "volumeDevices")
}

func (r ContainerRef) LivenessProbe() ProbeRef { return ProbeAt(Child[Probe](r.Ref, "livenessProbe")) }

func (r ContainerRef) ReadinessProbe() ProbeRef {
	return ProbeAt(Child[Probe](r.Ref, "readinessProbe"))
}

func (r ContainerRef) StartupProbe() ProbeRef { return ProbeAt(Child[Probe](r.Ref, "startupProbe")) }

func (r ContainerRef) Lifecycle() LifecycleRef {
	return LifecycleAt(Child[Lifecycle](r.Ref, "lifecycle"))
}

func (r ContainerRef) TerminationMessagePath() Ref[string] {
	return Child[string](r.Ref, "terminationMessagePath")
}

func (r ContainerRef) TerminationMessagePolicy() Ref[string] {
	return Child[string](r.Ref, "terminationMessagePolicy")
}

func (r ContainerRef) ImagePullPolicy() Ref[string] { return Child[string](r.Ref, "imagePullPolicy") }

func (r ContainerRef) SecurityContext() SecurityContextRef {
	return SecurityContextAt(Child[SecurityContext](r.Ref, "securityContext"))
}

func (r ContainerRef) Stdin() Ref[bool] { return Child[bool](r.Ref, "stdin") }

func (r ContainerRef) StdinOnce() Ref[bool] { return Child[bool](r.Ref, "stdinOnce") }

func (r ContainerRef) Tty() Ref[bool] { return Child[bool](r.Ref, "tty") }

// ContainerExtendedResourceRequest is the Kubernetes API type, with every field taking a Val.
type ContainerExtendedResourceRequest struct {
	ValOf[ContainerExtendedResourceRequest] `json:"-"`
	ContainerName                           Val[string] `json:"containerName,omitzero"`
	ResourceName                            Val[string] `json:"resourceName,omitzero"`
	RequestName                             Val[string] `json:"requestName,omitzero"`
}

// ContainerExtendedResourceRequestRef reads a ContainerExtendedResourceRequest through its fields.
type ContainerExtendedResourceRequestRef struct {
	Ref[ContainerExtendedResourceRequest]
}

// ContainerExtendedResourceRequestAt reads r through its fields.
func ContainerExtendedResourceRequestAt(r Ref[ContainerExtendedResourceRequest]) ContainerExtendedResourceRequestRef {
	return ContainerExtendedResourceRequestRef{r}
}

func (r ContainerExtendedResourceRequestRef) ContainerName() Ref[string] {
	return Child[string](r.Ref, "containerName")
}

func (r ContainerExtendedResourceRequestRef) ResourceName() Ref[string] {
	return Child[string](r.Ref, "resourceName")
}

func (r ContainerExtendedResourceRequestRef) RequestName() Ref[string] {
	return Child[string](r.Ref, "requestName")
}

// ContainerPort is the Kubernetes API type, with every field taking a Val.
type ContainerPort struct {
	ValOf[ContainerPort] `json:"-"`
	Name                 Val[string] `json:"name,omitzero"`
	HostPort             Val[int]    `json:"hostPort,omitzero"`
	ContainerPort        Val[int]    `json:"containerPort,omitzero"`
	Protocol             Val[string] `json:"protocol,omitzero"`
	HostIP               Val[string] `json:"hostIP,omitzero"`
}

// ContainerPortRef reads a ContainerPort through its fields.
type ContainerPortRef struct{ Ref[ContainerPort] }

// ContainerPortAt reads r through its fields.
func ContainerPortAt(r Ref[ContainerPort]) ContainerPortRef { return ContainerPortRef{r} }

func (r ContainerPortRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ContainerPortRef) HostPort() Ref[int] { return Child[int](r.Ref, "hostPort") }

func (r ContainerPortRef) ContainerPort() Ref[int] { return Child[int](r.Ref, "containerPort") }

func (r ContainerPortRef) Protocol() Ref[string] { return Child[string](r.Ref, "protocol") }

func (r ContainerPortRef) HostIP() Ref[string] { return Child[string](r.Ref, "hostIP") }

// ContainerResizePolicy is the Kubernetes API type, with every field taking a Val.
type ContainerResizePolicy struct {
	ValOf[ContainerResizePolicy] `json:"-"`
	ResourceName                 Val[string] `json:"resourceName,omitzero"`
	RestartPolicy                Val[string] `json:"restartPolicy,omitzero"`
}

// ContainerResizePolicyRef reads a ContainerResizePolicy through its fields.
type ContainerResizePolicyRef struct{ Ref[ContainerResizePolicy] }

// ContainerResizePolicyAt reads r through its fields.
func ContainerResizePolicyAt(r Ref[ContainerResizePolicy]) ContainerResizePolicyRef {
	return ContainerResizePolicyRef{r}
}

func (r ContainerResizePolicyRef) ResourceName() Ref[string] {
	return Child[string](r.Ref, "resourceName")
}

func (r ContainerResizePolicyRef) RestartPolicy() Ref[string] {
	return Child[string](r.Ref, "restartPolicy")
}

// ContainerRestartRule is the Kubernetes API type, with every field taking a Val.
type ContainerRestartRule struct {
	ValOf[ContainerRestartRule] `json:"-"`
	Action                      Val[string]                          `json:"action,omitzero"`
	ExitCodes                   Val[ContainerRestartRuleOnExitCodes] `json:"exitCodes,omitzero"`
}

// ContainerRestartRuleRef reads a ContainerRestartRule through its fields.
type ContainerRestartRuleRef struct{ Ref[ContainerRestartRule] }

// ContainerRestartRuleAt reads r through its fields.
func ContainerRestartRuleAt(r Ref[ContainerRestartRule]) ContainerRestartRuleRef {
	return ContainerRestartRuleRef{r}
}

func (r ContainerRestartRuleRef) Action() Ref[string] { return Child[string](r.Ref, "action") }

func (r ContainerRestartRuleRef) ExitCodes() ContainerRestartRuleOnExitCodesRef {
	return ContainerRestartRuleOnExitCodesAt(Child[ContainerRestartRuleOnExitCodes](r.Ref, "exitCodes"))
}

// ContainerRestartRuleOnExitCodes is the Kubernetes API type, with every field taking a Val.
type ContainerRestartRuleOnExitCodes struct {
	ValOf[ContainerRestartRuleOnExitCodes] `json:"-"`
	Operator                               Val[string] `json:"operator,omitzero"`
	Values                                 Val[[]int]  `json:"values,omitzero"`
}

// ContainerRestartRuleOnExitCodesRef reads a ContainerRestartRuleOnExitCodes through its fields.
type ContainerRestartRuleOnExitCodesRef struct {
	Ref[ContainerRestartRuleOnExitCodes]
}

// ContainerRestartRuleOnExitCodesAt reads r through its fields.
func ContainerRestartRuleOnExitCodesAt(r Ref[ContainerRestartRuleOnExitCodes]) ContainerRestartRuleOnExitCodesRef {
	return ContainerRestartRuleOnExitCodesRef{r}
}

func (r ContainerRestartRuleOnExitCodesRef) Operator() Ref[string] {
	return Child[string](r.Ref, "operator")
}

func (r ContainerRestartRuleOnExitCodesRef) Values() Ref[[]int] { return Child[[]int](r.Ref, "values") }

// ContainerState is the Kubernetes API type, with every field taking a Val.
type ContainerState struct {
	ValOf[ContainerState] `json:"-"`
	Waiting               Val[ContainerStateWaiting]    `json:"waiting,omitzero"`
	Running               Val[ContainerStateRunning]    `json:"running,omitzero"`
	Terminated            Val[ContainerStateTerminated] `json:"terminated,omitzero"`
}

// ContainerStateRef reads a ContainerState through its fields.
type ContainerStateRef struct{ Ref[ContainerState] }

// ContainerStateAt reads r through its fields.
func ContainerStateAt(r Ref[ContainerState]) ContainerStateRef { return ContainerStateRef{r} }

func (r ContainerStateRef) Waiting() ContainerStateWaitingRef {
	return ContainerStateWaitingAt(Child[ContainerStateWaiting](r.Ref, "waiting"))
}

func (r ContainerStateRef) Running() ContainerStateRunningRef {
	return ContainerStateRunningAt(Child[ContainerStateRunning](r.Ref, "running"))
}

func (r ContainerStateRef) Terminated() ContainerStateTerminatedRef {
	return ContainerStateTerminatedAt(Child[ContainerStateTerminated](r.Ref, "terminated"))
}

// ContainerStateRunning is the Kubernetes API type, with every field taking a Val.
type ContainerStateRunning struct {
	ValOf[ContainerStateRunning] `json:"-"`
	StartedAt                    Val[string] `json:"startedAt,omitzero"`
}

// ContainerStateRunningRef reads a ContainerStateRunning through its fields.
type ContainerStateRunningRef struct{ Ref[ContainerStateRunning] }

// ContainerStateRunningAt reads r through its fields.
func ContainerStateRunningAt(r Ref[ContainerStateRunning]) ContainerStateRunningRef {
	return ContainerStateRunningRef{r}
}

func (r ContainerStateRunningRef) StartedAt() Ref[string] { return Child[string](r.Ref, "startedAt") }

// ContainerStateTerminated is the Kubernetes API type, with every field taking a Val.
type ContainerStateTerminated struct {
	ValOf[ContainerStateTerminated] `json:"-"`
	ExitCode                        Val[int]    `json:"exitCode,omitzero"`
	Signal                          Val[int]    `json:"signal,omitzero"`
	Reason                          Val[string] `json:"reason,omitzero"`
	Message                         Val[string] `json:"message,omitzero"`
	StartedAt                       Val[string] `json:"startedAt,omitzero"`
	FinishedAt                      Val[string] `json:"finishedAt,omitzero"`
	ContainerID                     Val[string] `json:"containerID,omitzero"`
}

// ContainerStateTerminatedRef reads a ContainerStateTerminated through its fields.
type ContainerStateTerminatedRef struct{ Ref[ContainerStateTerminated] }

// ContainerStateTerminatedAt reads r through its fields.
func ContainerStateTerminatedAt(r Ref[ContainerStateTerminated]) ContainerStateTerminatedRef {
	return ContainerStateTerminatedRef{r}
}

func (r ContainerStateTerminatedRef) ExitCode() Ref[int] { return Child[int](r.Ref, "exitCode") }

func (r ContainerStateTerminatedRef) Signal() Ref[int] { return Child[int](r.Ref, "signal") }

func (r ContainerStateTerminatedRef) Reason() Ref[string] { return Child[string](r.Ref, "reason") }

func (r ContainerStateTerminatedRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

func (r ContainerStateTerminatedRef) StartedAt() Ref[string] {
	return Child[string](r.Ref, "startedAt")
}

func (r ContainerStateTerminatedRef) FinishedAt() Ref[string] {
	return Child[string](r.Ref, "finishedAt")
}

func (r ContainerStateTerminatedRef) ContainerID() Ref[string] {
	return Child[string](r.Ref, "containerID")
}

// ContainerStateWaiting is the Kubernetes API type, with every field taking a Val.
type ContainerStateWaiting struct {
	ValOf[ContainerStateWaiting] `json:"-"`
	Reason                       Val[string] `json:"reason,omitzero"`
	Message                      Val[string] `json:"message,omitzero"`
}

// ContainerStateWaitingRef reads a ContainerStateWaiting through its fields.
type ContainerStateWaitingRef struct{ Ref[ContainerStateWaiting] }

// ContainerStateWaitingAt reads r through its fields.
func ContainerStateWaitingAt(r Ref[ContainerStateWaiting]) ContainerStateWaitingRef {
	return ContainerStateWaitingRef{r}
}

func (r ContainerStateWaitingRef) Reason() Ref[string] { return Child[string](r.Ref, "reason") }

func (r ContainerStateWaitingRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// ContainerStatus is the Kubernetes API type, with every field taking a Val.
type ContainerStatus struct {
	ValOf[ContainerStatus]   `json:"-"`
	Name                     Val[string]               `json:"name,omitzero"`
	State                    Val[ContainerState]       `json:"state,omitzero"`
	LastState                Val[ContainerState]       `json:"lastState,omitzero"`
	Ready                    Val[bool]                 `json:"ready,omitzero"`
	RestartCount             Val[int]                  `json:"restartCount,omitzero"`
	Image                    Val[string]               `json:"image,omitzero"`
	ImageID                  Val[string]               `json:"imageID,omitzero"`
	ContainerID              Val[string]               `json:"containerID,omitzero"`
	Started                  Val[bool]                 `json:"started,omitzero"`
	AllocatedResources       Val[map[string]string]    `json:"allocatedResources,omitzero"`
	Resources                Val[ResourceRequirements] `json:"resources,omitzero"`
	VolumeMounts             Val[[]VolumeMountStatus]  `json:"volumeMounts,omitzero"`
	User                     Val[ContainerUser]        `json:"user,omitzero"`
	AllocatedResourcesStatus Val[[]ResourceStatus]     `json:"allocatedResourcesStatus,omitzero"`
	StopSignal               Val[string]               `json:"stopSignal,omitzero"`
}

// ContainerStatusRef reads a ContainerStatus through its fields.
type ContainerStatusRef struct{ Ref[ContainerStatus] }

// ContainerStatusAt reads r through its fields.
func ContainerStatusAt(r Ref[ContainerStatus]) ContainerStatusRef { return ContainerStatusRef{r} }

func (r ContainerStatusRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ContainerStatusRef) State() ContainerStateRef {
	return ContainerStateAt(Child[ContainerState](r.Ref, "state"))
}

func (r ContainerStatusRef) LastState() ContainerStateRef {
	return ContainerStateAt(Child[ContainerState](r.Ref, "lastState"))
}

func (r ContainerStatusRef) Ready() Ref[bool] { return Child[bool](r.Ref, "ready") }

func (r ContainerStatusRef) RestartCount() Ref[int] { return Child[int](r.Ref, "restartCount") }

func (r ContainerStatusRef) Image() Ref[string] { return Child[string](r.Ref, "image") }

func (r ContainerStatusRef) ImageID() Ref[string] { return Child[string](r.Ref, "imageID") }

func (r ContainerStatusRef) ContainerID() Ref[string] { return Child[string](r.Ref, "containerID") }

func (r ContainerStatusRef) Started() Ref[bool] { return Child[bool](r.Ref, "started") }

func (r ContainerStatusRef) AllocatedResources() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "allocatedResources")
}

func (r ContainerStatusRef) Resources() ResourceRequirementsRef {
	return ResourceRequirementsAt(Child[ResourceRequirements](r.Ref, "resources"))
}

func (r ContainerStatusRef) VolumeMounts() Ref[[]VolumeMountStatus] {
	return Child[[]VolumeMountStatus](r.Ref, "volumeMounts")
}

func (r ContainerStatusRef) User() ContainerUserRef {
	return ContainerUserAt(Child[ContainerUser](r.Ref, "user"))
}

func (r ContainerStatusRef) AllocatedResourcesStatus() Ref[[]ResourceStatus] {
	return Child[[]ResourceStatus](r.Ref, "allocatedResourcesStatus")
}

func (r ContainerStatusRef) StopSignal() Ref[string] { return Child[string](r.Ref, "stopSignal") }

// ContainerUser is the Kubernetes API type, with every field taking a Val.
type ContainerUser struct {
	ValOf[ContainerUser] `json:"-"`
	Linux                Val[LinuxContainerUser] `json:"linux,omitzero"`
}

// ContainerUserRef reads a ContainerUser through its fields.
type ContainerUserRef struct{ Ref[ContainerUser] }

// ContainerUserAt reads r through its fields.
func ContainerUserAt(r Ref[ContainerUser]) ContainerUserRef { return ContainerUserRef{r} }

func (r ContainerUserRef) Linux() LinuxContainerUserRef {
	return LinuxContainerUserAt(Child[LinuxContainerUser](r.Ref, "linux"))
}

// Deployment is the Kubernetes API type, with every field taking a Val.
type Deployment struct {
	ValOf[Deployment] `json:"-"`
	ApiVersion        Val[string]           `json:"apiVersion,omitzero"`
	Kind              Val[string]           `json:"kind,omitzero"`
	Metadata          Val[ObjectMeta]       `json:"metadata,omitzero"`
	Spec              Val[DeploymentSpec]   `json:"spec,omitzero"`
	Status            Val[DeploymentStatus] `json:"status,omitzero"`
}

// DeploymentRef reads a Deployment through its fields.
type DeploymentRef struct{ Ref[Deployment] }

// DeploymentAt reads r through its fields.
func DeploymentAt(r Ref[Deployment]) DeploymentRef { return DeploymentRef{r} }

func (r DeploymentRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r DeploymentRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r DeploymentRef) Metadata() ObjectMetaRef {
	return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata"))
}

func (r DeploymentRef) Spec() DeploymentSpecRef {
	return DeploymentSpecAt(Child[DeploymentSpec](r.Ref, "spec"))
}

func (r DeploymentRef) Status() DeploymentStatusRef {
	return DeploymentStatusAt(Child[DeploymentStatus](r.Ref, "status"))
}

// DeploymentCondition is the Kubernetes API type, with every field taking a Val.
type DeploymentCondition struct {
	ValOf[DeploymentCondition] `json:"-"`
	Type                       Val[string] `json:"type,omitzero"`
	Status                     Val[string] `json:"status,omitzero"`
	LastUpdateTime             Val[string] `json:"lastUpdateTime,omitzero"`
	LastTransitionTime         Val[string] `json:"lastTransitionTime,omitzero"`
	Reason                     Val[string] `json:"reason,omitzero"`
	Message                    Val[string] `json:"message,omitzero"`
}

// DeploymentConditionRef reads a DeploymentCondition through its fields.
type DeploymentConditionRef struct{ Ref[DeploymentCondition] }

// DeploymentConditionAt reads r through its fields.
func DeploymentConditionAt(r Ref[DeploymentCondition]) DeploymentConditionRef {
	return DeploymentConditionRef{r}
}

func (r DeploymentConditionRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r DeploymentConditionRef) Status() Ref[string] { return Child[string](r.Ref, "status") }

func (r DeploymentConditionRef) LastUpdateTime() Ref[string] {
	return Child[string](r.Ref, "lastUpdateTime")
}

func (r DeploymentConditionRef) LastTransitionTime() Ref[string] {
	return Child[string](r.Ref, "lastTransitionTime")
}

func (r DeploymentConditionRef) Reason() Ref[string] { return Child[string](r.Ref, "reason") }

func (r DeploymentConditionRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// DeploymentSpec is the Kubernetes API type, with every field taking a Val.
type DeploymentSpec struct {
	ValOf[DeploymentSpec]   `json:"-"`
	Replicas                Val[int]                `json:"replicas,omitzero"`
	Selector                Val[LabelSelector]      `json:"selector,omitzero"`
	Template                Val[PodTemplateSpec]    `json:"template,omitzero"`
	Strategy                Val[DeploymentStrategy] `json:"strategy,omitzero"`
	MinReadySeconds         Val[int]                `json:"minReadySeconds,omitzero"`
	RevisionHistoryLimit    Val[int]                `json:"revisionHistoryLimit,omitzero"`
	Paused                  Val[bool]               `json:"paused,omitzero"`
	ProgressDeadlineSeconds Val[int]                `json:"progressDeadlineSeconds,omitzero"`
}

// DeploymentSpecRef reads a DeploymentSpec through its fields.
type DeploymentSpecRef struct{ Ref[DeploymentSpec] }

// DeploymentSpecAt reads r through its fields.
func DeploymentSpecAt(r Ref[DeploymentSpec]) DeploymentSpecRef { return DeploymentSpecRef{r} }

func (r DeploymentSpecRef) Replicas() Ref[int] { return Child[int](r.Ref, "replicas") }

func (r DeploymentSpecRef) Selector() LabelSelectorRef {
	return LabelSelectorAt(Child[LabelSelector](r.Ref, "selector"))
}

func (r DeploymentSpecRef) Template() PodTemplateSpecRef {
	return PodTemplateSpecAt(Child[PodTemplateSpec](r.Ref, "template"))
}

func (r DeploymentSpecRef) Strategy() DeploymentStrategyRef {
	return DeploymentStrategyAt(Child[DeploymentStrategy](r.Ref, "strategy"))
}

func (r DeploymentSpecRef) MinReadySeconds() Ref[int] { return Child[int](r.Ref, "minReadySeconds") }

func (r DeploymentSpecRef) RevisionHistoryLimit() Ref[int] {
	return Child[int](r.Ref, "revisionHistoryLimit")
}

func (r DeploymentSpecRef) Paused() Ref[bool] { return Child[bool](r.Ref, "paused") }

func (r DeploymentSpecRef) ProgressDeadlineSeconds() Ref[int] {
	return Child[int](r.Ref, "progressDeadlineSeconds")
}

// DeploymentStatus is the Kubernetes API type, with every field taking a Val.
type DeploymentStatus struct {
	ValOf[DeploymentStatus] `json:"-"`
	ObservedGeneration      Val[int]                   `json:"observedGeneration,omitzero"`
	Replicas                Val[int]                   `json:"replicas,omitzero"`
	UpdatedReplicas         Val[int]                   `json:"updatedReplicas,omitzero"`
	ReadyReplicas           Val[int]                   `json:"readyReplicas,omitzero"`
	AvailableReplicas       Val[int]                   `json:"availableReplicas,omitzero"`
	UnavailableReplicas     Val[int]                   `json:"unavailableReplicas,omitzero"`
	TerminatingReplicas     Val[int]                   `json:"terminatingReplicas,omitzero"`
	Conditions              Val[[]DeploymentCondition] `json:"conditions,omitzero"`
	CollisionCount          Val[int]                   `json:"collisionCount,omitzero"`
}

// DeploymentStatusRef reads a DeploymentStatus through its fields.
type DeploymentStatusRef struct{ Ref[DeploymentStatus] }

// DeploymentStatusAt reads r through its fields.
func DeploymentStatusAt(r Ref[DeploymentStatus]) DeploymentStatusRef { return DeploymentStatusRef{r} }

func (r DeploymentStatusRef) ObservedGeneration() Ref[int] {
	return Child[int](r.Ref, "observedGeneration")
}

func (r DeploymentStatusRef) Replicas() Ref[int] { return Child[int](r.Ref, "replicas") }

func (r DeploymentStatusRef) UpdatedReplicas() Ref[int] { return Child[int](r.Ref, "updatedReplicas") }

func (r DeploymentStatusRef) ReadyReplicas() Ref[int] { return Child[int](r.Ref, "readyReplicas") }

func (r DeploymentStatusRef) AvailableReplicas() Ref[int] {
	return Child[int](r.Ref, "availableReplicas")
}

func (r DeploymentStatusRef) UnavailableReplicas() Ref[int] {
	return Child[int](r.Ref, "unavailableReplicas")
}

func (r DeploymentStatusRef) TerminatingReplicas() Ref[int] {
	return Child[int](r.Ref, "terminatingReplicas")
}

func (r DeploymentStatusRef) Conditions() Ref[[]DeploymentCondition] {
	return Child[[]DeploymentCondition](r.Ref, "conditions")
}

func (r DeploymentStatusRef) CollisionCount() Ref[int] { return Child[int](r.Ref, "collisionCount") }

// DeploymentStrategy is the Kubernetes API type, with every field taking a Val.
type DeploymentStrategy struct {
	ValOf[DeploymentStrategy] `json:"-"`
	Type                      Val[string]                  `json:"type,omitzero"`
	RollingUpdate             Val[RollingUpdateDeployment] `json:"rollingUpdate,omitzero"`
}

// DeploymentStrategyRef reads a DeploymentStrategy through its fields.
type DeploymentStrategyRef struct{ Ref[DeploymentStrategy] }

// DeploymentStrategyAt reads r through its fields.
func DeploymentStrategyAt(r Ref[DeploymentStrategy]) DeploymentStrategyRef {
	return DeploymentStrategyRef{r}
}

func (r DeploymentStrategyRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r DeploymentStrategyRef) RollingUpdate() RollingUpdateDeploymentRef {
	return RollingUpdateDeploymentAt(Child[RollingUpdateDeployment](r.Ref, "rollingUpdate"))
}

// DownwardAPIProjection is the Kubernetes API type, with every field taking a Val.
type DownwardAPIProjection struct {
	ValOf[DownwardAPIProjection] `json:"-"`
	Items                        Val[[]DownwardAPIVolumeFile] `json:"items,omitzero"`
}

// DownwardAPIProjectionRef reads a DownwardAPIProjection through its fields.
type DownwardAPIProjectionRef struct{ Ref[DownwardAPIProjection] }

// DownwardAPIProjectionAt reads r through its fields.
func DownwardAPIProjectionAt(r Ref[DownwardAPIProjection]) DownwardAPIProjectionRef {
	return DownwardAPIProjectionRef{r}
}

func (r DownwardAPIProjectionRef) Items() Ref[[]DownwardAPIVolumeFile] {
	return Child[[]DownwardAPIVolumeFile](r.Ref, "items")
}

// DownwardAPIVolumeFile is the Kubernetes API type, with every field taking a Val.
type DownwardAPIVolumeFile struct {
	ValOf[DownwardAPIVolumeFile] `json:"-"`
	Path                         Val[string]                `json:"path,omitzero"`
	FieldRef                     Val[ObjectFieldSelector]   `json:"fieldRef,omitzero"`
	ResourceFieldRef             Val[ResourceFieldSelector] `json:"resourceFieldRef,omitzero"`
	Mode                         Val[int]                   `json:"mode,omitzero"`
	User                         Val[int]                   `json:"user,omitzero"`
}

// DownwardAPIVolumeFileRef reads a DownwardAPIVolumeFile through its fields.
type DownwardAPIVolumeFileRef struct{ Ref[DownwardAPIVolumeFile] }

// DownwardAPIVolumeFileAt reads r through its fields.
func DownwardAPIVolumeFileAt(r Ref[DownwardAPIVolumeFile]) DownwardAPIVolumeFileRef {
	return DownwardAPIVolumeFileRef{r}
}

func (r DownwardAPIVolumeFileRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r DownwardAPIVolumeFileRef) FieldRef() ObjectFieldSelectorRef {
	return ObjectFieldSelectorAt(Child[ObjectFieldSelector](r.Ref, "fieldRef"))
}

func (r DownwardAPIVolumeFileRef) ResourceFieldRef() ResourceFieldSelectorRef {
	return ResourceFieldSelectorAt(Child[ResourceFieldSelector](r.Ref, "resourceFieldRef"))
}

func (r DownwardAPIVolumeFileRef) Mode() Ref[int] { return Child[int](r.Ref, "mode") }

func (r DownwardAPIVolumeFileRef) User() Ref[int] { return Child[int](r.Ref, "user") }

// DownwardAPIVolumeSource is the Kubernetes API type, with every field taking a Val.
type DownwardAPIVolumeSource struct {
	ValOf[DownwardAPIVolumeSource] `json:"-"`
	Items                          Val[[]DownwardAPIVolumeFile] `json:"items,omitzero"`
	DefaultMode                    Val[int]                     `json:"defaultMode,omitzero"`
	DefaultUser                    Val[int]                     `json:"defaultUser,omitzero"`
}

// DownwardAPIVolumeSourceRef reads a DownwardAPIVolumeSource through its fields.
type DownwardAPIVolumeSourceRef struct{ Ref[DownwardAPIVolumeSource] }

// DownwardAPIVolumeSourceAt reads r through its fields.
func DownwardAPIVolumeSourceAt(r Ref[DownwardAPIVolumeSource]) DownwardAPIVolumeSourceRef {
	return DownwardAPIVolumeSourceRef{r}
}

func (r DownwardAPIVolumeSourceRef) Items() Ref[[]DownwardAPIVolumeFile] {
	return Child[[]DownwardAPIVolumeFile](r.Ref, "items")
}

func (r DownwardAPIVolumeSourceRef) DefaultMode() Ref[int] { return Child[int](r.Ref, "defaultMode") }

func (r DownwardAPIVolumeSourceRef) DefaultUser() Ref[int] { return Child[int](r.Ref, "defaultUser") }

// EmptyDirVolumeSource is the Kubernetes API type, with every field taking a Val.
type EmptyDirVolumeSource struct {
	ValOf[EmptyDirVolumeSource] `json:"-"`
	Medium                      Val[string] `json:"medium,omitzero"`
	SizeLimit                   Val[string] `json:"sizeLimit,omitzero"`
	Mode                        Val[int]    `json:"mode,omitzero"`
}

// EmptyDirVolumeSourceRef reads a EmptyDirVolumeSource through its fields.
type EmptyDirVolumeSourceRef struct{ Ref[EmptyDirVolumeSource] }

// EmptyDirVolumeSourceAt reads r through its fields.
func EmptyDirVolumeSourceAt(r Ref[EmptyDirVolumeSource]) EmptyDirVolumeSourceRef {
	return EmptyDirVolumeSourceRef{r}
}

func (r EmptyDirVolumeSourceRef) Medium() Ref[string] { return Child[string](r.Ref, "medium") }

func (r EmptyDirVolumeSourceRef) SizeLimit() Ref[string] { return Child[string](r.Ref, "sizeLimit") }

func (r EmptyDirVolumeSourceRef) Mode() Ref[int] { return Child[int](r.Ref, "mode") }

// EndpointAddress is the Kubernetes API type, with every field taking a Val.
type EndpointAddress struct {
	ValOf[EndpointAddress] `json:"-"`
	Ip                     Val[string]          `json:"ip,omitzero"`
	Hostname               Val[string]          `json:"hostname,omitzero"`
	NodeName               Val[string]          `json:"nodeName,omitzero"`
	TargetRef              Val[ObjectReference] `json:"targetRef,omitzero"`
}

// EndpointAddressRef reads a EndpointAddress through its fields.
type EndpointAddressRef struct{ Ref[EndpointAddress] }

// EndpointAddressAt reads r through its fields.
func EndpointAddressAt(r Ref[EndpointAddress]) EndpointAddressRef { return EndpointAddressRef{r} }

func (r EndpointAddressRef) Ip() Ref[string] { return Child[string](r.Ref, "ip") }

func (r EndpointAddressRef) Hostname() Ref[string] { return Child[string](r.Ref, "hostname") }

func (r EndpointAddressRef) NodeName() Ref[string] { return Child[string](r.Ref, "nodeName") }

func (r EndpointAddressRef) TargetRef() ObjectReferenceRef {
	return ObjectReferenceAt(Child[ObjectReference](r.Ref, "targetRef"))
}

// EndpointPort is the Kubernetes API type, with every field taking a Val.
type EndpointPort struct {
	ValOf[EndpointPort] `json:"-"`
	Name                Val[string] `json:"name,omitzero"`
	Port                Val[int]    `json:"port,omitzero"`
	Protocol            Val[string] `json:"protocol,omitzero"`
	AppProtocol         Val[string] `json:"appProtocol,omitzero"`
}

// EndpointPortRef reads a EndpointPort through its fields.
type EndpointPortRef struct{ Ref[EndpointPort] }

// EndpointPortAt reads r through its fields.
func EndpointPortAt(r Ref[EndpointPort]) EndpointPortRef { return EndpointPortRef{r} }

func (r EndpointPortRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r EndpointPortRef) Port() Ref[int] { return Child[int](r.Ref, "port") }

func (r EndpointPortRef) Protocol() Ref[string] { return Child[string](r.Ref, "protocol") }

func (r EndpointPortRef) AppProtocol() Ref[string] { return Child[string](r.Ref, "appProtocol") }

// EndpointSubset is the Kubernetes API type, with every field taking a Val.
type EndpointSubset struct {
	ValOf[EndpointSubset] `json:"-"`
	Addresses             Val[[]EndpointAddress] `json:"addresses,omitzero"`
	NotReadyAddresses     Val[[]EndpointAddress] `json:"notReadyAddresses,omitzero"`
	Ports                 Val[[]EndpointPort]    `json:"ports,omitzero"`
}

// EndpointSubsetRef reads a EndpointSubset through its fields.
type EndpointSubsetRef struct{ Ref[EndpointSubset] }

// EndpointSubsetAt reads r through its fields.
func EndpointSubsetAt(r Ref[EndpointSubset]) EndpointSubsetRef { return EndpointSubsetRef{r} }

func (r EndpointSubsetRef) Addresses() Ref[[]EndpointAddress] {
	return Child[[]EndpointAddress](r.Ref, "addresses")
}

func (r EndpointSubsetRef) NotReadyAddresses() Ref[[]EndpointAddress] {
	return Child[[]EndpointAddress](r.Ref, "notReadyAddresses")
}

func (r EndpointSubsetRef) Ports() Ref[[]EndpointPort] { return Child[[]EndpointPort](r.Ref, "ports") }

// Endpoints is the Kubernetes API type, with every field taking a Val.
type Endpoints struct {
	ValOf[Endpoints] `json:"-"`
	ApiVersion       Val[string]           `json:"apiVersion,omitzero"`
	Kind             Val[string]           `json:"kind,omitzero"`
	Metadata         Val[ObjectMeta]       `json:"metadata,omitzero"`
	Subsets          Val[[]EndpointSubset] `json:"subsets,omitzero"`
}

// EndpointsRef reads a Endpoints through its fields.
type EndpointsRef struct{ Ref[Endpoints] }

// EndpointsAt reads r through its fields.
func EndpointsAt(r Ref[Endpoints]) EndpointsRef { return EndpointsRef{r} }

func (r EndpointsRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r EndpointsRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r EndpointsRef) Metadata() ObjectMetaRef {
	return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata"))
}

func (r EndpointsRef) Subsets() Ref[[]EndpointSubset] {
	return Child[[]EndpointSubset](r.Ref, "subsets")
}

// EnvFromSource is the Kubernetes API type, with every field taking a Val.
type EnvFromSource struct {
	ValOf[EnvFromSource] `json:"-"`
	Prefix               Val[string]             `json:"prefix,omitzero"`
	ConfigMapRef         Val[ConfigMapEnvSource] `json:"configMapRef,omitzero"`
	SecretRef            Val[SecretEnvSource]    `json:"secretRef,omitzero"`
}

// EnvFromSourceRef reads a EnvFromSource through its fields.
type EnvFromSourceRef struct{ Ref[EnvFromSource] }

// EnvFromSourceAt reads r through its fields.
func EnvFromSourceAt(r Ref[EnvFromSource]) EnvFromSourceRef { return EnvFromSourceRef{r} }

func (r EnvFromSourceRef) Prefix() Ref[string] { return Child[string](r.Ref, "prefix") }

func (r EnvFromSourceRef) ConfigMapRef() ConfigMapEnvSourceRef {
	return ConfigMapEnvSourceAt(Child[ConfigMapEnvSource](r.Ref, "configMapRef"))
}

func (r EnvFromSourceRef) SecretRef() SecretEnvSourceRef {
	return SecretEnvSourceAt(Child[SecretEnvSource](r.Ref, "secretRef"))
}

// EnvVar is the Kubernetes API type, with every field taking a Val.
type EnvVar struct {
	ValOf[EnvVar] `json:"-"`
	Name          Val[string]       `json:"name,omitzero"`
	Value         Val[string]       `json:"value,omitzero"`
	ValueFrom     Val[EnvVarSource] `json:"valueFrom,omitzero"`
}

// EnvVarRef reads a EnvVar through its fields.
type EnvVarRef struct{ Ref[EnvVar] }

// EnvVarAt reads r through its fields.
func EnvVarAt(r Ref[EnvVar]) EnvVarRef { return EnvVarRef{r} }

func (r EnvVarRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r EnvVarRef) Value() Ref[string] { return Child[string](r.Ref, "value") }

func (r EnvVarRef) ValueFrom() EnvVarSourceRef {
	return EnvVarSourceAt(Child[EnvVarSource](r.Ref, "valueFrom"))
}

// EnvVarSource is the Kubernetes API type, with every field taking a Val.
type EnvVarSource struct {
	ValOf[EnvVarSource] `json:"-"`
	FieldRef            Val[ObjectFieldSelector]   `json:"fieldRef,omitzero"`
	ResourceFieldRef    Val[ResourceFieldSelector] `json:"resourceFieldRef,omitzero"`
	ConfigMapKeyRef     Val[ConfigMapKeySelector]  `json:"configMapKeyRef,omitzero"`
	SecretKeyRef        Val[SecretKeySelector]     `json:"secretKeyRef,omitzero"`
	FileKeyRef          Val[FileKeySelector]       `json:"fileKeyRef,omitzero"`
}

// EnvVarSourceRef reads a EnvVarSource through its fields.
type EnvVarSourceRef struct{ Ref[EnvVarSource] }

// EnvVarSourceAt reads r through its fields.
func EnvVarSourceAt(r Ref[EnvVarSource]) EnvVarSourceRef { return EnvVarSourceRef{r} }

func (r EnvVarSourceRef) FieldRef() ObjectFieldSelectorRef {
	return ObjectFieldSelectorAt(Child[ObjectFieldSelector](r.Ref, "fieldRef"))
}

func (r EnvVarSourceRef) ResourceFieldRef() ResourceFieldSelectorRef {
	return ResourceFieldSelectorAt(Child[ResourceFieldSelector](r.Ref, "resourceFieldRef"))
}

func (r EnvVarSourceRef) ConfigMapKeyRef() ConfigMapKeySelectorRef {
	return ConfigMapKeySelectorAt(Child[ConfigMapKeySelector](r.Ref, "configMapKeyRef"))
}

func (r EnvVarSourceRef) SecretKeyRef() SecretKeySelectorRef {
	return SecretKeySelectorAt(Child[SecretKeySelector](r.Ref, "secretKeyRef"))
}

func (r EnvVarSourceRef) FileKeyRef() FileKeySelectorRef {
	return FileKeySelectorAt(Child[FileKeySelector](r.Ref, "fileKeyRef"))
}

// EphemeralContainer is the Kubernetes API type, with every field taking a Val.
type EphemeralContainer struct {
	ValOf[EphemeralContainer] `json:"-"`
	Name                      Val[string]                  `json:"name,omitzero"`
	Image                     Val[string]                  `json:"image,omitzero"`
	Command                   Val[[]string]                `json:"command,omitzero"`
	Args                      Val[[]string]                `json:"args,omitzero"`
	WorkingDir                Val[string]                  `json:"workingDir,omitzero"`
	Ports                     Val[[]ContainerPort]         `json:"ports,omitzero"`
	EnvFrom                   Val[[]EnvFromSource]         `json:"envFrom,omitzero"`
	Env                       Val[[]EnvVar]                `json:"env,omitzero"`
	Resources                 Val[ResourceRequirements]    `json:"resources,omitzero"`
	ResizePolicy              Val[[]ContainerResizePolicy] `json:"resizePolicy,omitzero"`
	RestartPolicy             Val[string]                  `json:"restartPolicy,omitzero"`
	RestartPolicyRules        Val[[]ContainerRestartRule]  `json:"restartPolicyRules,omitzero"`
	VolumeMounts              Val[[]VolumeMount]           `json:"volumeMounts,omitzero"`
	VolumeDevices             Val[[]VolumeDevice]          `json:"volumeDevices,omitzero"`
	LivenessProbe             Val[Probe]                   `json:"livenessProbe,omitzero"`
	ReadinessProbe            Val[Probe]                   `json:"readinessProbe,omitzero"`
	StartupProbe              Val[Probe]                   `json:"startupProbe,omitzero"`
	Lifecycle                 Val[Lifecycle]               `json:"lifecycle,omitzero"`
	TerminationMessagePath    Val[string]                  `json:"terminationMessagePath,omitzero"`
	TerminationMessagePolicy  Val[string]                  `json:"terminationMessagePolicy,omitzero"`
	ImagePullPolicy           Val[string]                  `json:"imagePullPolicy,omitzero"`
	SecurityContext           Val[SecurityContext]         `json:"securityContext,omitzero"`
	Stdin                     Val[bool]                    `json:"stdin,omitzero"`
	StdinOnce                 Val[bool]                    `json:"stdinOnce,omitzero"`
	Tty                       Val[bool]                    `json:"tty,omitzero"`
	TargetContainerName       Val[string]                  `json:"targetContainerName,omitzero"`
}

// EphemeralContainerRef reads a EphemeralContainer through its fields.
type EphemeralContainerRef struct{ Ref[EphemeralContainer] }

// EphemeralContainerAt reads r through its fields.
func EphemeralContainerAt(r Ref[EphemeralContainer]) EphemeralContainerRef {
	return EphemeralContainerRef{r}
}

func (r EphemeralContainerRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r EphemeralContainerRef) Image() Ref[string] { return Child[string](r.Ref, "image") }

func (r EphemeralContainerRef) Command() Ref[[]string] { return Child[[]string](r.Ref, "command") }

func (r EphemeralContainerRef) Args() Ref[[]string] { return Child[[]string](r.Ref, "args") }

func (r EphemeralContainerRef) WorkingDir() Ref[string] { return Child[string](r.Ref, "workingDir") }

func (r EphemeralContainerRef) Ports() Ref[[]ContainerPort] {
	return Child[[]ContainerPort](r.Ref, "ports")
}

func (r EphemeralContainerRef) EnvFrom() Ref[[]EnvFromSource] {
	return Child[[]EnvFromSource](r.Ref, "envFrom")
}

func (r EphemeralContainerRef) Env() Ref[[]EnvVar] { return Child[[]EnvVar](r.Ref, "env") }

func (r EphemeralContainerRef) Resources() ResourceRequirementsRef {
	return ResourceRequirementsAt(Child[ResourceRequirements](r.Ref, "resources"))
}

func (r EphemeralContainerRef) ResizePolicy() Ref[[]ContainerResizePolicy] {
	return Child[[]ContainerResizePolicy](r.Ref, "resizePolicy")
}

func (r EphemeralContainerRef) RestartPolicy() Ref[string] {
	return Child[string](r.Ref, "restartPolicy")
}

func (r EphemeralContainerRef) RestartPolicyRules() Ref[[]ContainerRestartRule] {
	return Child[[]ContainerRestartRule](r.Ref, "restartPolicyRules")
}

func (r EphemeralContainerRef) VolumeMounts() Ref[[]VolumeMount] {
	return Child[[]VolumeMount](r.Ref, "volumeMounts")
}

func (r EphemeralContainerRef) VolumeDevices() Ref[[]VolumeDevice] {
	return Child[[]VolumeDevice](r.Ref, "volumeDevices")
}

func (r EphemeralContainerRef) LivenessProbe() ProbeRef {
	return ProbeAt(Child[Probe](r.Ref, "livenessProbe"))
}

func (r EphemeralContainerRef) ReadinessProbe() ProbeRef {
	return ProbeAt(Child[Probe](r.Ref, "readinessProbe"))
}

func (r EphemeralContainerRef) StartupProbe() ProbeRef {
	return ProbeAt(Child[Probe](r.Ref, "startupProbe"))
}

func (r EphemeralContainerRef) Lifecycle() LifecycleRef {
	return LifecycleAt(Child[Lifecycle](r.Ref, "lifecycle"))
}

func (r EphemeralContainerRef) TerminationMessagePath() Ref[string] {
	return Child[string](r.Ref, "terminationMessagePath")
}

func (r EphemeralContainerRef) TerminationMessagePolicy() Ref[string] {
	return Child[string](r.Ref, "terminationMessagePolicy")
}

func (r EphemeralContainerRef) ImagePullPolicy() Ref[string] {
	return Child[string](r.Ref, "imagePullPolicy")
}

func (r EphemeralContainerRef) SecurityContext() SecurityContextRef {
	return SecurityContextAt(Child[SecurityContext](r.Ref, "securityContext"))
}

func (r EphemeralContainerRef) Stdin() Ref[bool] { return Child[bool](r.Ref, "stdin") }

func (r EphemeralContainerRef) StdinOnce() Ref[bool] { return Child[bool](r.Ref, "stdinOnce") }

func (r EphemeralContainerRef) Tty() Ref[bool] { return Child[bool](r.Ref, "tty") }

func (r EphemeralContainerRef) TargetContainerName() Ref[string] {
	return Child[string](r.Ref, "targetContainerName")
}

// EphemeralContainerCommon is the Kubernetes API type, with every field taking a Val.
type EphemeralContainerCommon struct {
	ValOf[EphemeralContainerCommon] `json:"-"`
	Name                            Val[string]                  `json:"name,omitzero"`
	Image                           Val[string]                  `json:"image,omitzero"`
	Command                         Val[[]string]                `json:"command,omitzero"`
	Args                            Val[[]string]                `json:"args,omitzero"`
	WorkingDir                      Val[string]                  `json:"workingDir,omitzero"`
	Ports                           Val[[]ContainerPort]         `json:"ports,omitzero"`
	EnvFrom                         Val[[]EnvFromSource]         `json:"envFrom,omitzero"`
	Env                             Val[[]EnvVar]                `json:"env,omitzero"`
	Resources                       Val[ResourceRequirements]    `json:"resources,omitzero"`
	ResizePolicy                    Val[[]ContainerResizePolicy] `json:"resizePolicy,omitzero"`
	RestartPolicy                   Val[string]                  `json:"restartPolicy,omitzero"`
	RestartPolicyRules              Val[[]ContainerRestartRule]  `json:"restartPolicyRules,omitzero"`
	VolumeMounts                    Val[[]VolumeMount]           `json:"volumeMounts,omitzero"`
	VolumeDevices                   Val[[]VolumeDevice]          `json:"volumeDevices,omitzero"`
	LivenessProbe                   Val[Probe]                   `json:"livenessProbe,omitzero"`
	ReadinessProbe                  Val[Probe]                   `json:"readinessProbe,omitzero"`
	StartupProbe                    Val[Probe]                   `json:"startupProbe,omitzero"`
	Lifecycle                       Val[Lifecycle]               `json:"lifecycle,omitzero"`
	TerminationMessagePath          Val[string]                  `json:"terminationMessagePath,omitzero"`
	TerminationMessagePolicy        Val[string]                  `json:"terminationMessagePolicy,omitzero"`
	ImagePullPolicy                 Val[string]                  `json:"imagePullPolicy,omitzero"`
	SecurityContext                 Val[SecurityContext]         `json:"securityContext,omitzero"`
	Stdin                           Val[bool]                    `json:"stdin,omitzero"`
	StdinOnce                       Val[bool]                    `json:"stdinOnce,omitzero"`
	Tty                             Val[bool]                    `json:"tty,omitzero"`
}

// EphemeralContainerCommonRef reads a EphemeralContainerCommon through its fields.
type EphemeralContainerCommonRef struct{ Ref[EphemeralContainerCommon] }

// EphemeralContainerCommonAt reads r through its fields.
func EphemeralContainerCommonAt(r Ref[EphemeralContainerCommon]) EphemeralContainerCommonRef {
	return EphemeralContainerCommonRef{r}
}

func (r EphemeralContainerCommonRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r EphemeralContainerCommonRef) Image() Ref[string] { return Child[string](r.Ref, "image") }

func (r EphemeralContainerCommonRef) Command() Ref[[]string] {
	return Child[[]string](r.Ref, "command")
}

func (r EphemeralContainerCommonRef) Args() Ref[[]string] { return Child[[]string](r.Ref, "args") }

func (r EphemeralContainerCommonRef) WorkingDir() Ref[string] {
	return Child[string](r.Ref, "workingDir")
}

func (r EphemeralContainerCommonRef) Ports() Ref[[]ContainerPort] {
	return Child[[]ContainerPort](r.Ref, "ports")
}

func (r EphemeralContainerCommonRef) EnvFrom() Ref[[]EnvFromSource] {
	return Child[[]EnvFromSource](r.Ref, "envFrom")
}

func (r EphemeralContainerCommonRef) Env() Ref[[]EnvVar] { return Child[[]EnvVar](r.Ref, "env") }

func (r EphemeralContainerCommonRef) Resources() ResourceRequirementsRef {
	return ResourceRequirementsAt(Child[ResourceRequirements](r.Ref, "resources"))
}

func (r EphemeralContainerCommonRef) ResizePolicy() Ref[[]ContainerResizePolicy] {
	return Child[[]ContainerResizePolicy](r.Ref, "resizePolicy")
}

func (r EphemeralContainerCommonRef) RestartPolicy() Ref[string] {
	return Child[string](r.Ref, "restartPolicy")
}

func (r EphemeralContainerCommonRef) RestartPolicyRules() Ref[[]ContainerRestartRule] {
	return Child[[]ContainerRestartRule](r.Ref, "restartPolicyRules")
}

func (r EphemeralContainerCommonRef) VolumeMounts() Ref[[]VolumeMount] {
	return Child[[]VolumeMount](r.Ref, "volumeMounts")
}

func (r EphemeralContainerCommonRef) VolumeDevices() Ref[[]VolumeDevice] {
	return Child[[]VolumeDevice](r.Ref, "volumeDevices")
}

func (r EphemeralContainerCommonRef) LivenessProbe() ProbeRef {
	return ProbeAt(Child[Probe](r.Ref, "livenessProbe"))
}

func (r EphemeralContainerCommonRef) ReadinessProbe() ProbeRef {
	return ProbeAt(Child[Probe](r.Ref, "readinessProbe"))
}

func (r EphemeralContainerCommonRef) StartupProbe() ProbeRef {
	return ProbeAt(Child[Probe](r.Ref, "startupProbe"))
}

func (r EphemeralContainerCommonRef) Lifecycle() LifecycleRef {
	return LifecycleAt(Child[Lifecycle](r.Ref, "lifecycle"))
}

func (r EphemeralContainerCommonRef) TerminationMessagePath() Ref[string] {
	return Child[string](r.Ref, "terminationMessagePath")
}

func (r EphemeralContainerCommonRef) TerminationMessagePolicy() Ref[string] {
	return Child[string](r.Ref, "terminationMessagePolicy")
}

func (r EphemeralContainerCommonRef) ImagePullPolicy() Ref[string] {
	return Child[string](r.Ref, "imagePullPolicy")
}

func (r EphemeralContainerCommonRef) SecurityContext() SecurityContextRef {
	return SecurityContextAt(Child[SecurityContext](r.Ref, "securityContext"))
}

func (r EphemeralContainerCommonRef) Stdin() Ref[bool] { return Child[bool](r.Ref, "stdin") }

func (r EphemeralContainerCommonRef) StdinOnce() Ref[bool] { return Child[bool](r.Ref, "stdinOnce") }

func (r EphemeralContainerCommonRef) Tty() Ref[bool] { return Child[bool](r.Ref, "tty") }

// EphemeralVolumeSource is the Kubernetes API type, with every field taking a Val.
type EphemeralVolumeSource struct {
	ValOf[EphemeralVolumeSource] `json:"-"`
	VolumeClaimTemplate          Val[PersistentVolumeClaimTemplate] `json:"volumeClaimTemplate,omitzero"`
}

// EphemeralVolumeSourceRef reads a EphemeralVolumeSource through its fields.
type EphemeralVolumeSourceRef struct{ Ref[EphemeralVolumeSource] }

// EphemeralVolumeSourceAt reads r through its fields.
func EphemeralVolumeSourceAt(r Ref[EphemeralVolumeSource]) EphemeralVolumeSourceRef {
	return EphemeralVolumeSourceRef{r}
}

func (r EphemeralVolumeSourceRef) VolumeClaimTemplate() PersistentVolumeClaimTemplateRef {
	return PersistentVolumeClaimTemplateAt(Child[PersistentVolumeClaimTemplate](r.Ref, "volumeClaimTemplate"))
}

// EvictionResponder is the Kubernetes API type, with every field taking a Val.
type EvictionResponder struct {
	ValOf[EvictionResponder] `json:"-"`
	Name                     Val[string] `json:"name,omitzero"`
	Priority                 Val[int]    `json:"priority,omitzero"`
}

// EvictionResponderRef reads a EvictionResponder through its fields.
type EvictionResponderRef struct{ Ref[EvictionResponder] }

// EvictionResponderAt reads r through its fields.
func EvictionResponderAt(r Ref[EvictionResponder]) EvictionResponderRef {
	return EvictionResponderRef{r}
}

func (r EvictionResponderRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r EvictionResponderRef) Priority() Ref[int] { return Child[int](r.Ref, "priority") }

// ExecAction is the Kubernetes API type, with every field taking a Val.
type ExecAction struct {
	ValOf[ExecAction] `json:"-"`
	Command           Val[[]string] `json:"command,omitzero"`
}

// ExecActionRef reads a ExecAction through its fields.
type ExecActionRef struct{ Ref[ExecAction] }

// ExecActionAt reads r through its fields.
func ExecActionAt(r Ref[ExecAction]) ExecActionRef { return ExecActionRef{r} }

func (r ExecActionRef) Command() Ref[[]string] { return Child[[]string](r.Ref, "command") }

// FCVolumeSource is the Kubernetes API type, with every field taking a Val.
type FCVolumeSource struct {
	ValOf[FCVolumeSource] `json:"-"`
	TargetWWNs            Val[[]string] `json:"targetWWNs,omitzero"`
	Lun                   Val[int]      `json:"lun,omitzero"`
	FsType                Val[string]   `json:"fsType,omitzero"`
	ReadOnly              Val[bool]     `json:"readOnly,omitzero"`
	Wwids                 Val[[]string] `json:"wwids,omitzero"`
}

// FCVolumeSourceRef reads a FCVolumeSource through its fields.
type FCVolumeSourceRef struct{ Ref[FCVolumeSource] }

// FCVolumeSourceAt reads r through its fields.
func FCVolumeSourceAt(r Ref[FCVolumeSource]) FCVolumeSourceRef { return FCVolumeSourceRef{r} }

func (r FCVolumeSourceRef) TargetWWNs() Ref[[]string] { return Child[[]string](r.Ref, "targetWWNs") }

func (r FCVolumeSourceRef) Lun() Ref[int] { return Child[int](r.Ref, "lun") }

func (r FCVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r FCVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r FCVolumeSourceRef) Wwids() Ref[[]string] { return Child[[]string](r.Ref, "wwids") }

// FieldsV1 is the Kubernetes API type, with every field taking a Val.
type FieldsV1 struct {
	ValOf[FieldsV1] `json:"-"`
}

// FieldsV1Ref reads a FieldsV1 through its fields.
type FieldsV1Ref struct{ Ref[FieldsV1] }

// FieldsV1At reads r through its fields.
func FieldsV1At(r Ref[FieldsV1]) FieldsV1Ref { return FieldsV1Ref{r} }

// FileKeySelector is the Kubernetes API type, with every field taking a Val.
type FileKeySelector struct {
	ValOf[FileKeySelector] `json:"-"`
	VolumeName             Val[string] `json:"volumeName,omitzero"`
	Path                   Val[string] `json:"path,omitzero"`
	Key                    Val[string] `json:"key,omitzero"`
	Optional               Val[bool]   `json:"optional,omitzero"`
}

// FileKeySelectorRef reads a FileKeySelector through its fields.
type FileKeySelectorRef struct{ Ref[FileKeySelector] }

// FileKeySelectorAt reads r through its fields.
func FileKeySelectorAt(r Ref[FileKeySelector]) FileKeySelectorRef { return FileKeySelectorRef{r} }

func (r FileKeySelectorRef) VolumeName() Ref[string] { return Child[string](r.Ref, "volumeName") }

func (r FileKeySelectorRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r FileKeySelectorRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r FileKeySelectorRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

// FlexVolumeSource is the Kubernetes API type, with every field taking a Val.
type FlexVolumeSource struct {
	ValOf[FlexVolumeSource] `json:"-"`
	Driver                  Val[string]               `json:"driver,omitzero"`
	FsType                  Val[string]               `json:"fsType,omitzero"`
	SecretRef               Val[LocalObjectReference] `json:"secretRef,omitzero"`
	ReadOnly                Val[bool]                 `json:"readOnly,omitzero"`
	Options                 Val[map[string]string]    `json:"options,omitzero"`
}

// FlexVolumeSourceRef reads a FlexVolumeSource through its fields.
type FlexVolumeSourceRef struct{ Ref[FlexVolumeSource] }

// FlexVolumeSourceAt reads r through its fields.
func FlexVolumeSourceAt(r Ref[FlexVolumeSource]) FlexVolumeSourceRef { return FlexVolumeSourceRef{r} }

func (r FlexVolumeSourceRef) Driver() Ref[string] { return Child[string](r.Ref, "driver") }

func (r FlexVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r FlexVolumeSourceRef) SecretRef() LocalObjectReferenceRef {
	return LocalObjectReferenceAt(Child[LocalObjectReference](r.Ref, "secretRef"))
}

func (r FlexVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r FlexVolumeSourceRef) Options() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "options")
}

// FlockerVolumeSource is the Kubernetes API type, with every field taking a Val.
type FlockerVolumeSource struct {
	ValOf[FlockerVolumeSource] `json:"-"`
	DatasetName                Val[string] `json:"datasetName,omitzero"`
	DatasetUUID                Val[string] `json:"datasetUUID,omitzero"`
}

// FlockerVolumeSourceRef reads a FlockerVolumeSource through its fields.
type FlockerVolumeSourceRef struct{ Ref[FlockerVolumeSource] }

// FlockerVolumeSourceAt reads r through its fields.
func FlockerVolumeSourceAt(r Ref[FlockerVolumeSource]) FlockerVolumeSourceRef {
	return FlockerVolumeSourceRef{r}
}

func (r FlockerVolumeSourceRef) DatasetName() Ref[string] { return Child[string](r.Ref, "datasetName") }

func (r FlockerVolumeSourceRef) DatasetUUID() Ref[string] { return Child[string](r.Ref, "datasetUUID") }

// GCEPersistentDiskVolumeSource is the Kubernetes API type, with every field taking a Val.
type GCEPersistentDiskVolumeSource struct {
	ValOf[GCEPersistentDiskVolumeSource] `json:"-"`
	PdName                               Val[string] `json:"pdName,omitzero"`
	FsType                               Val[string] `json:"fsType,omitzero"`
	Partition                            Val[int]    `json:"partition,omitzero"`
	ReadOnly                             Val[bool]   `json:"readOnly,omitzero"`
}

// GCEPersistentDiskVolumeSourceRef reads a GCEPersistentDiskVolumeSource through its fields.
type GCEPersistentDiskVolumeSourceRef struct {
	Ref[GCEPersistentDiskVolumeSource]
}

// GCEPersistentDiskVolumeSourceAt reads r through its fields.
func GCEPersistentDiskVolumeSourceAt(r Ref[GCEPersistentDiskVolumeSource]) GCEPersistentDiskVolumeSourceRef {
	return GCEPersistentDiskVolumeSourceRef{r}
}

func (r GCEPersistentDiskVolumeSourceRef) PdName() Ref[string] { return Child[string](r.Ref, "pdName") }

func (r GCEPersistentDiskVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r GCEPersistentDiskVolumeSourceRef) Partition() Ref[int] { return Child[int](r.Ref, "partition") }

func (r GCEPersistentDiskVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

// GRPCAction is the Kubernetes API type, with every field taking a Val.
type GRPCAction struct {
	ValOf[GRPCAction] `json:"-"`
	Port              Val[int]    `json:"port,omitzero"`
	Service           Val[string] `json:"service,omitzero"`
	Mode              Val[string] `json:"mode,omitzero"`
}

// GRPCActionRef reads a GRPCAction through its fields.
type GRPCActionRef struct{ Ref[GRPCAction] }

// GRPCActionAt reads r through its fields.
func GRPCActionAt(r Ref[GRPCAction]) GRPCActionRef { return GRPCActionRef{r} }

func (r GRPCActionRef) Port() Ref[int] { return Child[int](r.Ref, "port") }

func (r GRPCActionRef) Service() Ref[string] { return Child[string](r.Ref, "service") }

func (r GRPCActionRef) Mode() Ref[string] { return Child[string](r.Ref, "mode") }

// GitRepoVolumeSource is the Kubernetes API type, with every field taking a Val.
type GitRepoVolumeSource struct {
	ValOf[GitRepoVolumeSource] `json:"-"`
	Repository                 Val[string] `json:"repository,omitzero"`
	Revision                   Val[string] `json:"revision,omitzero"`
	Directory                  Val[string] `json:"directory,omitzero"`
}

// GitRepoVolumeSourceRef reads a GitRepoVolumeSource through its fields.
type GitRepoVolumeSourceRef struct{ Ref[GitRepoVolumeSource] }

// GitRepoVolumeSourceAt reads r through its fields.
func GitRepoVolumeSourceAt(r Ref[GitRepoVolumeSource]) GitRepoVolumeSourceRef {
	return GitRepoVolumeSourceRef{r}
}

func (r GitRepoVolumeSourceRef) Repository() Ref[string] { return Child[string](r.Ref, "repository") }

func (r GitRepoVolumeSourceRef) Revision() Ref[string] { return Child[string](r.Ref, "revision") }

func (r GitRepoVolumeSourceRef) Directory() Ref[string] { return Child[string](r.Ref, "directory") }

// GlusterfsVolumeSource is the Kubernetes API type, with every field taking a Val.
type GlusterfsVolumeSource struct {
	ValOf[GlusterfsVolumeSource] `json:"-"`
	Endpoints                    Val[string] `json:"endpoints,omitzero"`
	Path                         Val[string] `json:"path,omitzero"`
	ReadOnly                     Val[bool]   `json:"readOnly,omitzero"`
}

// GlusterfsVolumeSourceRef reads a GlusterfsVolumeSource through its fields.
type GlusterfsVolumeSourceRef struct{ Ref[GlusterfsVolumeSource] }

// GlusterfsVolumeSourceAt reads r through its fields.
func GlusterfsVolumeSourceAt(r Ref[GlusterfsVolumeSource]) GlusterfsVolumeSourceRef {
	return GlusterfsVolumeSourceRef{r}
}

func (r GlusterfsVolumeSourceRef) Endpoints() Ref[string] { return Child[string](r.Ref, "endpoints") }

func (r GlusterfsVolumeSourceRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r GlusterfsVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

// HTTPGetAction is the Kubernetes API type, with every field taking a Val.
type HTTPGetAction struct {
	ValOf[HTTPGetAction] `json:"-"`
	Path                 Val[string]       `json:"path,omitzero"`
	Port                 Val[IntOrString]  `json:"port,omitzero"`
	Host                 Val[string]       `json:"host,omitzero"`
	Scheme               Val[string]       `json:"scheme,omitzero"`
	HttpHeaders          Val[[]HTTPHeader] `json:"httpHeaders,omitzero"`
	Protocol             Val[string]       `json:"protocol,omitzero"`
}

// HTTPGetActionRef reads a HTTPGetAction through its fields.
type HTTPGetActionRef struct{ Ref[HTTPGetAction] }

// HTTPGetActionAt reads r through its fields.
func HTTPGetActionAt(r Ref[HTTPGetAction]) HTTPGetActionRef { return HTTPGetActionRef{r} }

func (r HTTPGetActionRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r HTTPGetActionRef) Port() Ref[IntOrString] { return Child[IntOrString](r.Ref, "port") }

func (r HTTPGetActionRef) Host() Ref[string] { return Child[string](r.Ref, "host") }

func (r HTTPGetActionRef) Scheme() Ref[string] { return Child[string](r.Ref, "scheme") }

func (r HTTPGetActionRef) HttpHeaders() Ref[[]HTTPHeader] {
	return Child[[]HTTPHeader](r.Ref, "httpHeaders")
}

func (r HTTPGetActionRef) Protocol() Ref[string] { return Child[string](r.Ref, "protocol") }

// HTTPHeader is the Kubernetes API type, with every field taking a Val.
type HTTPHeader struct {
	ValOf[HTTPHeader] `json:"-"`
	Name              Val[string] `json:"name,omitzero"`
	Value             Val[string] `json:"value,omitzero"`
}

// HTTPHeaderRef reads a HTTPHeader through its fields.
type HTTPHeaderRef struct{ Ref[HTTPHeader] }

// HTTPHeaderAt reads r through its fields.
func HTTPHeaderAt(r Ref[HTTPHeader]) HTTPHeaderRef { return HTTPHeaderRef{r} }

func (r HTTPHeaderRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r HTTPHeaderRef) Value() Ref[string] { return Child[string](r.Ref, "value") }

// HostAlias is the Kubernetes API type, with every field taking a Val.
type HostAlias struct {
	ValOf[HostAlias] `json:"-"`
	Ip               Val[string]   `json:"ip,omitzero"`
	Hostnames        Val[[]string] `json:"hostnames,omitzero"`
}

// HostAliasRef reads a HostAlias through its fields.
type HostAliasRef struct{ Ref[HostAlias] }

// HostAliasAt reads r through its fields.
func HostAliasAt(r Ref[HostAlias]) HostAliasRef { return HostAliasRef{r} }

func (r HostAliasRef) Ip() Ref[string] { return Child[string](r.Ref, "ip") }

func (r HostAliasRef) Hostnames() Ref[[]string] { return Child[[]string](r.Ref, "hostnames") }

// HostIP is the Kubernetes API type, with every field taking a Val.
type HostIP struct {
	ValOf[HostIP] `json:"-"`
	Ip            Val[string] `json:"ip,omitzero"`
}

// HostIPRef reads a HostIP through its fields.
type HostIPRef struct{ Ref[HostIP] }

// HostIPAt reads r through its fields.
func HostIPAt(r Ref[HostIP]) HostIPRef { return HostIPRef{r} }

func (r HostIPRef) Ip() Ref[string] { return Child[string](r.Ref, "ip") }

// HostPathVolumeSource is the Kubernetes API type, with every field taking a Val.
type HostPathVolumeSource struct {
	ValOf[HostPathVolumeSource] `json:"-"`
	Path                        Val[string] `json:"path,omitzero"`
	Type                        Val[string] `json:"type,omitzero"`
}

// HostPathVolumeSourceRef reads a HostPathVolumeSource through its fields.
type HostPathVolumeSourceRef struct{ Ref[HostPathVolumeSource] }

// HostPathVolumeSourceAt reads r through its fields.
func HostPathVolumeSourceAt(r Ref[HostPathVolumeSource]) HostPathVolumeSourceRef {
	return HostPathVolumeSourceRef{r}
}

func (r HostPathVolumeSourceRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r HostPathVolumeSourceRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

// ISCSIVolumeSource is the Kubernetes API type, with every field taking a Val.
type ISCSIVolumeSource struct {
	ValOf[ISCSIVolumeSource] `json:"-"`
	TargetPortal             Val[string]               `json:"targetPortal,omitzero"`
	Iqn                      Val[string]               `json:"iqn,omitzero"`
	Lun                      Val[int]                  `json:"lun,omitzero"`
	IscsiInterface           Val[string]               `json:"iscsiInterface,omitzero"`
	FsType                   Val[string]               `json:"fsType,omitzero"`
	ReadOnly                 Val[bool]                 `json:"readOnly,omitzero"`
	Portals                  Val[[]string]             `json:"portals,omitzero"`
	ChapAuthDiscovery        Val[bool]                 `json:"chapAuthDiscovery,omitzero"`
	ChapAuthSession          Val[bool]                 `json:"chapAuthSession,omitzero"`
	SecretRef                Val[LocalObjectReference] `json:"secretRef,omitzero"`
	InitiatorName            Val[string]               `json:"initiatorName,omitzero"`
}

// ISCSIVolumeSourceRef reads a ISCSIVolumeSource through its fields.
type ISCSIVolumeSourceRef struct{ Ref[ISCSIVolumeSource] }

// ISCSIVolumeSourceAt reads r through its fields.
func ISCSIVolumeSourceAt(r Ref[ISCSIVolumeSource]) ISCSIVolumeSourceRef {
	return ISCSIVolumeSourceRef{r}
}

func (r ISCSIVolumeSourceRef) TargetPortal() Ref[string] { return Child[string](r.Ref, "targetPortal") }

func (r ISCSIVolumeSourceRef) Iqn() Ref[string] { return Child[string](r.Ref, "iqn") }

func (r ISCSIVolumeSourceRef) Lun() Ref[int] { return Child[int](r.Ref, "lun") }

func (r ISCSIVolumeSourceRef) IscsiInterface() Ref[string] {
	return Child[string](r.Ref, "iscsiInterface")
}

func (r ISCSIVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r ISCSIVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r ISCSIVolumeSourceRef) Portals() Ref[[]string] { return Child[[]string](r.Ref, "portals") }

func (r ISCSIVolumeSourceRef) ChapAuthDiscovery() Ref[bool] {
	return Child[bool](r.Ref, "chapAuthDiscovery")
}

func (r ISCSIVolumeSourceRef) ChapAuthSession() Ref[bool] {
	return Child[bool](r.Ref, "chapAuthSession")
}

func (r ISCSIVolumeSourceRef) SecretRef() LocalObjectReferenceRef {
	return LocalObjectReferenceAt(Child[LocalObjectReference](r.Ref, "secretRef"))
}

func (r ISCSIVolumeSourceRef) InitiatorName() Ref[string] {
	return Child[string](r.Ref, "initiatorName")
}

// ImageVolumeSource is the Kubernetes API type, with every field taking a Val.
type ImageVolumeSource struct {
	ValOf[ImageVolumeSource] `json:"-"`
	Reference                Val[string] `json:"reference,omitzero"`
	PullPolicy               Val[string] `json:"pullPolicy,omitzero"`
}

// ImageVolumeSourceRef reads a ImageVolumeSource through its fields.
type ImageVolumeSourceRef struct{ Ref[ImageVolumeSource] }

// ImageVolumeSourceAt reads r through its fields.
func ImageVolumeSourceAt(r Ref[ImageVolumeSource]) ImageVolumeSourceRef {
	return ImageVolumeSourceRef{r}
}

func (r ImageVolumeSourceRef) Reference() Ref[string] { return Child[string](r.Ref, "reference") }

func (r ImageVolumeSourceRef) PullPolicy() Ref[string] { return Child[string](r.Ref, "pullPolicy") }

// ImageVolumeStatus is the Kubernetes API type, with every field taking a Val.
type ImageVolumeStatus struct {
	ValOf[ImageVolumeStatus] `json:"-"`
	ImageRef                 Val[string] `json:"imageRef,omitzero"`
}

// ImageVolumeStatusRef reads a ImageVolumeStatus through its fields.
type ImageVolumeStatusRef struct{ Ref[ImageVolumeStatus] }

// ImageVolumeStatusAt reads r through its fields.
func ImageVolumeStatusAt(r Ref[ImageVolumeStatus]) ImageVolumeStatusRef {
	return ImageVolumeStatusRef{r}
}

func (r ImageVolumeStatusRef) ImageRef() Ref[string] { return Child[string](r.Ref, "imageRef") }

// Job is the Kubernetes API type, with every field taking a Val.
type Job struct {
	ValOf[Job] `json:"-"`
	ApiVersion Val[string]     `json:"apiVersion,omitzero"`
	Kind       Val[string]     `json:"kind,omitzero"`
	Metadata   Val[ObjectMeta] `json:"metadata,omitzero"`
	Spec       Val[JobSpec]    `json:"spec,omitzero"`
	Status     Val[JobStatus]  `json:"status,omitzero"`
}

// JobRef reads a Job through its fields.
type JobRef struct{ Ref[Job] }

// JobAt reads r through its fields.
func JobAt(r Ref[Job]) JobRef { return JobRef{r} }

func (r JobRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r JobRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r JobRef) Metadata() ObjectMetaRef { return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata")) }

func (r JobRef) Spec() JobSpecRef { return JobSpecAt(Child[JobSpec](r.Ref, "spec")) }

func (r JobRef) Status() JobStatusRef { return JobStatusAt(Child[JobStatus](r.Ref, "status")) }

// JobCondition is the Kubernetes API type, with every field taking a Val.
type JobCondition struct {
	ValOf[JobCondition] `json:"-"`
	Type                Val[string] `json:"type,omitzero"`
	Status              Val[string] `json:"status,omitzero"`
	LastProbeTime       Val[string] `json:"lastProbeTime,omitzero"`
	LastTransitionTime  Val[string] `json:"lastTransitionTime,omitzero"`
	Reason              Val[string] `json:"reason,omitzero"`
	Message             Val[string] `json:"message,omitzero"`
}

// JobConditionRef reads a JobCondition through its fields.
type JobConditionRef struct{ Ref[JobCondition] }

// JobConditionAt reads r through its fields.
func JobConditionAt(r Ref[JobCondition]) JobConditionRef { return JobConditionRef{r} }

func (r JobConditionRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r JobConditionRef) Status() Ref[string] { return Child[string](r.Ref, "status") }

func (r JobConditionRef) LastProbeTime() Ref[string] { return Child[string](r.Ref, "lastProbeTime") }

func (r JobConditionRef) LastTransitionTime() Ref[string] {
	return Child[string](r.Ref, "lastTransitionTime")
}

func (r JobConditionRef) Reason() Ref[string] { return Child[string](r.Ref, "reason") }

func (r JobConditionRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// JobSchedulingConfiguration is the Kubernetes API type, with every field taking a Val.
type JobSchedulingConfiguration struct {
	ValOf[JobSchedulingConfiguration] `json:"-"`
	SchedulingPolicy                  Val[WorkloadPodGroupSchedulingPolicy]      `json:"schedulingPolicy,omitzero"`
	SchedulingConstraints             Val[WorkloadPodGroupSchedulingConstraints] `json:"schedulingConstraints,omitzero"`
	DisruptionMode                    Val[WorkloadPodGroupDisruptionMode]        `json:"disruptionMode,omitzero"`
	ResourceClaims                    Val[[]WorkloadPodGroupResourceClaim]       `json:"resourceClaims,omitzero"`
}

// JobSchedulingConfigurationRef reads a JobSchedulingConfiguration through its fields.
type JobSchedulingConfigurationRef struct {
	Ref[JobSchedulingConfiguration]
}

// JobSchedulingConfigurationAt reads r through its fields.
func JobSchedulingConfigurationAt(r Ref[JobSchedulingConfiguration]) JobSchedulingConfigurationRef {
	return JobSchedulingConfigurationRef{r}
}

func (r JobSchedulingConfigurationRef) SchedulingPolicy() WorkloadPodGroupSchedulingPolicyRef {
	return WorkloadPodGroupSchedulingPolicyAt(Child[WorkloadPodGroupSchedulingPolicy](r.Ref, "schedulingPolicy"))
}

func (r JobSchedulingConfigurationRef) SchedulingConstraints() WorkloadPodGroupSchedulingConstraintsRef {
	return WorkloadPodGroupSchedulingConstraintsAt(Child[WorkloadPodGroupSchedulingConstraints](r.Ref, "schedulingConstraints"))
}

func (r JobSchedulingConfigurationRef) DisruptionMode() WorkloadPodGroupDisruptionModeRef {
	return WorkloadPodGroupDisruptionModeAt(Child[WorkloadPodGroupDisruptionMode](r.Ref, "disruptionMode"))
}

func (r JobSchedulingConfigurationRef) ResourceClaims() Ref[[]WorkloadPodGroupResourceClaim] {
	return Child[[]WorkloadPodGroupResourceClaim](r.Ref, "resourceClaims")
}

// JobSpec is the Kubernetes API type, with every field taking a Val.
type JobSpec struct {
	ValOf[JobSpec]          `json:"-"`
	Parallelism             Val[int]                        `json:"parallelism,omitzero"`
	Completions             Val[int]                        `json:"completions,omitzero"`
	ActiveDeadlineSeconds   Val[int]                        `json:"activeDeadlineSeconds,omitzero"`
	PodFailurePolicy        Val[PodFailurePolicy]           `json:"podFailurePolicy,omitzero"`
	SuccessPolicy           Val[SuccessPolicy]              `json:"successPolicy,omitzero"`
	BackoffLimit            Val[int]                        `json:"backoffLimit,omitzero"`
	BackoffLimitPerIndex    Val[int]                        `json:"backoffLimitPerIndex,omitzero"`
	MaxFailedIndexes        Val[int]                        `json:"maxFailedIndexes,omitzero"`
	Selector                Val[LabelSelector]              `json:"selector,omitzero"`
	ManualSelector          Val[bool]                       `json:"manualSelector,omitzero"`
	Template                Val[PodTemplateSpec]            `json:"template,omitzero"`
	TtlSecondsAfterFinished Val[int]                        `json:"ttlSecondsAfterFinished,omitzero"`
	CompletionMode          Val[string]                     `json:"completionMode,omitzero"`
	Suspend                 Val[bool]                       `json:"suspend,omitzero"`
	PodReplacementPolicy    Val[string]                     `json:"podReplacementPolicy,omitzero"`
	ManagedBy               Val[string]                     `json:"managedBy,omitzero"`
	Scheduling              Val[JobSchedulingConfiguration] `json:"scheduling,omitzero"`
}

// JobSpecRef reads a JobSpec through its fields.
type JobSpecRef struct{ Ref[JobSpec] }

// JobSpecAt reads r through its fields.
func JobSpecAt(r Ref[JobSpec]) JobSpecRef { return JobSpecRef{r} }

func (r JobSpecRef) Parallelism() Ref[int] { return Child[int](r.Ref, "parallelism") }

func (r JobSpecRef) Completions() Ref[int] { return Child[int](r.Ref, "completions") }

func (r JobSpecRef) ActiveDeadlineSeconds() Ref[int] {
	return Child[int](r.Ref, "activeDeadlineSeconds")
}

func (r JobSpecRef) PodFailurePolicy() PodFailurePolicyRef {
	return PodFailurePolicyAt(Child[PodFailurePolicy](r.Ref, "podFailurePolicy"))
}

func (r JobSpecRef) SuccessPolicy() SuccessPolicyRef {
	return SuccessPolicyAt(Child[SuccessPolicy](r.Ref, "successPolicy"))
}

func (r JobSpecRef) BackoffLimit() Ref[int] { return Child[int](r.Ref, "backoffLimit") }

func (r JobSpecRef) BackoffLimitPerIndex() Ref[int] { return Child[int](r.Ref, "backoffLimitPerIndex") }

func (r JobSpecRef) MaxFailedIndexes() Ref[int] { return Child[int](r.Ref, "maxFailedIndexes") }

func (r JobSpecRef) Selector() LabelSelectorRef {
	return LabelSelectorAt(Child[LabelSelector](r.Ref, "selector"))
}

func (r JobSpecRef) ManualSelector() Ref[bool] { return Child[bool](r.Ref, "manualSelector") }

func (r JobSpecRef) Template() PodTemplateSpecRef {
	return PodTemplateSpecAt(Child[PodTemplateSpec](r.Ref, "template"))
}

func (r JobSpecRef) TtlSecondsAfterFinished() Ref[int] {
	return Child[int](r.Ref, "ttlSecondsAfterFinished")
}

func (r JobSpecRef) CompletionMode() Ref[string] { return Child[string](r.Ref, "completionMode") }

func (r JobSpecRef) Suspend() Ref[bool] { return Child[bool](r.Ref, "suspend") }

func (r JobSpecRef) PodReplacementPolicy() Ref[string] {
	return Child[string](r.Ref, "podReplacementPolicy")
}

func (r JobSpecRef) ManagedBy() Ref[string] { return Child[string](r.Ref, "managedBy") }

func (r JobSpecRef) Scheduling() JobSchedulingConfigurationRef {
	return JobSchedulingConfigurationAt(Child[JobSchedulingConfiguration](r.Ref, "scheduling"))
}

// JobStatus is the Kubernetes API type, with every field taking a Val.
type JobStatus struct {
	ValOf[JobStatus]        `json:"-"`
	Conditions              Val[[]JobCondition]          `json:"conditions,omitzero"`
	StartTime               Val[string]                  `json:"startTime,omitzero"`
	CompletionTime          Val[string]                  `json:"completionTime,omitzero"`
	Active                  Val[int]                     `json:"active,omitzero"`
	Succeeded               Val[int]                     `json:"succeeded,omitzero"`
	Failed                  Val[int]                     `json:"failed,omitzero"`
	Terminating             Val[int]                     `json:"terminating,omitzero"`
	CompletedIndexes        Val[string]                  `json:"completedIndexes,omitzero"`
	FailedIndexes           Val[string]                  `json:"failedIndexes,omitzero"`
	UncountedTerminatedPods Val[UncountedTerminatedPods] `json:"uncountedTerminatedPods,omitzero"`
	Ready                   Val[int]                     `json:"ready,omitzero"`
}

// JobStatusRef reads a JobStatus through its fields.
type JobStatusRef struct{ Ref[JobStatus] }

// JobStatusAt reads r through its fields.
func JobStatusAt(r Ref[JobStatus]) JobStatusRef { return JobStatusRef{r} }

func (r JobStatusRef) Conditions() Ref[[]JobCondition] {
	return Child[[]JobCondition](r.Ref, "conditions")
}

func (r JobStatusRef) StartTime() Ref[string] { return Child[string](r.Ref, "startTime") }

func (r JobStatusRef) CompletionTime() Ref[string] { return Child[string](r.Ref, "completionTime") }

func (r JobStatusRef) Active() Ref[int] { return Child[int](r.Ref, "active") }

func (r JobStatusRef) Succeeded() Ref[int] { return Child[int](r.Ref, "succeeded") }

func (r JobStatusRef) Failed() Ref[int] { return Child[int](r.Ref, "failed") }

func (r JobStatusRef) Terminating() Ref[int] { return Child[int](r.Ref, "terminating") }

func (r JobStatusRef) CompletedIndexes() Ref[string] { return Child[string](r.Ref, "completedIndexes") }

func (r JobStatusRef) FailedIndexes() Ref[string] { return Child[string](r.Ref, "failedIndexes") }

func (r JobStatusRef) UncountedTerminatedPods() UncountedTerminatedPodsRef {
	return UncountedTerminatedPodsAt(Child[UncountedTerminatedPods](r.Ref, "uncountedTerminatedPods"))
}

func (r JobStatusRef) Ready() Ref[int] { return Child[int](r.Ref, "ready") }

// KeyToPath is the Kubernetes API type, with every field taking a Val.
type KeyToPath struct {
	ValOf[KeyToPath] `json:"-"`
	Key              Val[string] `json:"key,omitzero"`
	Path             Val[string] `json:"path,omitzero"`
	Mode             Val[int]    `json:"mode,omitzero"`
	User             Val[int]    `json:"user,omitzero"`
}

// KeyToPathRef reads a KeyToPath through its fields.
type KeyToPathRef struct{ Ref[KeyToPath] }

// KeyToPathAt reads r through its fields.
func KeyToPathAt(r Ref[KeyToPath]) KeyToPathRef { return KeyToPathRef{r} }

func (r KeyToPathRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r KeyToPathRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r KeyToPathRef) Mode() Ref[int] { return Child[int](r.Ref, "mode") }

func (r KeyToPathRef) User() Ref[int] { return Child[int](r.Ref, "user") }

// LabelSelector is the Kubernetes API type, with every field taking a Val.
type LabelSelector struct {
	ValOf[LabelSelector] `json:"-"`
	MatchLabels          Val[map[string]string]          `json:"matchLabels,omitzero"`
	MatchExpressions     Val[[]LabelSelectorRequirement] `json:"matchExpressions,omitzero"`
}

// LabelSelectorRef reads a LabelSelector through its fields.
type LabelSelectorRef struct{ Ref[LabelSelector] }

// LabelSelectorAt reads r through its fields.
func LabelSelectorAt(r Ref[LabelSelector]) LabelSelectorRef { return LabelSelectorRef{r} }

func (r LabelSelectorRef) MatchLabels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "matchLabels")
}

func (r LabelSelectorRef) MatchExpressions() Ref[[]LabelSelectorRequirement] {
	return Child[[]LabelSelectorRequirement](r.Ref, "matchExpressions")
}

// LabelSelectorRequirement is the Kubernetes API type, with every field taking a Val.
type LabelSelectorRequirement struct {
	ValOf[LabelSelectorRequirement] `json:"-"`
	Key                             Val[string]   `json:"key,omitzero"`
	Operator                        Val[string]   `json:"operator,omitzero"`
	Values                          Val[[]string] `json:"values,omitzero"`
}

// LabelSelectorRequirementRef reads a LabelSelectorRequirement through its fields.
type LabelSelectorRequirementRef struct{ Ref[LabelSelectorRequirement] }

// LabelSelectorRequirementAt reads r through its fields.
func LabelSelectorRequirementAt(r Ref[LabelSelectorRequirement]) LabelSelectorRequirementRef {
	return LabelSelectorRequirementRef{r}
}

func (r LabelSelectorRequirementRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r LabelSelectorRequirementRef) Operator() Ref[string] { return Child[string](r.Ref, "operator") }

func (r LabelSelectorRequirementRef) Values() Ref[[]string] { return Child[[]string](r.Ref, "values") }

// Lifecycle is the Kubernetes API type, with every field taking a Val.
type Lifecycle struct {
	ValOf[Lifecycle] `json:"-"`
	PostStart        Val[LifecycleHandler] `json:"postStart,omitzero"`
	PreStop          Val[LifecycleHandler] `json:"preStop,omitzero"`
	StopSignal       Val[string]           `json:"stopSignal,omitzero"`
}

// LifecycleRef reads a Lifecycle through its fields.
type LifecycleRef struct{ Ref[Lifecycle] }

// LifecycleAt reads r through its fields.
func LifecycleAt(r Ref[Lifecycle]) LifecycleRef { return LifecycleRef{r} }

func (r LifecycleRef) PostStart() LifecycleHandlerRef {
	return LifecycleHandlerAt(Child[LifecycleHandler](r.Ref, "postStart"))
}

func (r LifecycleRef) PreStop() LifecycleHandlerRef {
	return LifecycleHandlerAt(Child[LifecycleHandler](r.Ref, "preStop"))
}

func (r LifecycleRef) StopSignal() Ref[string] { return Child[string](r.Ref, "stopSignal") }

// LifecycleHandler is the Kubernetes API type, with every field taking a Val.
type LifecycleHandler struct {
	ValOf[LifecycleHandler] `json:"-"`
	Exec                    Val[ExecAction]      `json:"exec,omitzero"`
	HttpGet                 Val[HTTPGetAction]   `json:"httpGet,omitzero"`
	TcpSocket               Val[TCPSocketAction] `json:"tcpSocket,omitzero"`
	Sleep                   Val[SleepAction]     `json:"sleep,omitzero"`
}

// LifecycleHandlerRef reads a LifecycleHandler through its fields.
type LifecycleHandlerRef struct{ Ref[LifecycleHandler] }

// LifecycleHandlerAt reads r through its fields.
func LifecycleHandlerAt(r Ref[LifecycleHandler]) LifecycleHandlerRef { return LifecycleHandlerRef{r} }

func (r LifecycleHandlerRef) Exec() ExecActionRef {
	return ExecActionAt(Child[ExecAction](r.Ref, "exec"))
}

func (r LifecycleHandlerRef) HttpGet() HTTPGetActionRef {
	return HTTPGetActionAt(Child[HTTPGetAction](r.Ref, "httpGet"))
}

func (r LifecycleHandlerRef) TcpSocket() TCPSocketActionRef {
	return TCPSocketActionAt(Child[TCPSocketAction](r.Ref, "tcpSocket"))
}

func (r LifecycleHandlerRef) Sleep() SleepActionRef {
	return SleepActionAt(Child[SleepAction](r.Ref, "sleep"))
}

// LinuxContainerUser is the Kubernetes API type, with every field taking a Val.
type LinuxContainerUser struct {
	ValOf[LinuxContainerUser] `json:"-"`
	Uid                       Val[int]   `json:"uid,omitzero"`
	Gid                       Val[int]   `json:"gid,omitzero"`
	SupplementalGroups        Val[[]int] `json:"supplementalGroups,omitzero"`
}

// LinuxContainerUserRef reads a LinuxContainerUser through its fields.
type LinuxContainerUserRef struct{ Ref[LinuxContainerUser] }

// LinuxContainerUserAt reads r through its fields.
func LinuxContainerUserAt(r Ref[LinuxContainerUser]) LinuxContainerUserRef {
	return LinuxContainerUserRef{r}
}

func (r LinuxContainerUserRef) Uid() Ref[int] { return Child[int](r.Ref, "uid") }

func (r LinuxContainerUserRef) Gid() Ref[int] { return Child[int](r.Ref, "gid") }

func (r LinuxContainerUserRef) SupplementalGroups() Ref[[]int] {
	return Child[[]int](r.Ref, "supplementalGroups")
}

// LoadBalancerIngress is the Kubernetes API type, with every field taking a Val.
type LoadBalancerIngress struct {
	ValOf[LoadBalancerIngress] `json:"-"`
	Ip                         Val[string]       `json:"ip,omitzero"`
	Hostname                   Val[string]       `json:"hostname,omitzero"`
	IpMode                     Val[string]       `json:"ipMode,omitzero"`
	Ports                      Val[[]PortStatus] `json:"ports,omitzero"`
}

// LoadBalancerIngressRef reads a LoadBalancerIngress through its fields.
type LoadBalancerIngressRef struct{ Ref[LoadBalancerIngress] }

// LoadBalancerIngressAt reads r through its fields.
func LoadBalancerIngressAt(r Ref[LoadBalancerIngress]) LoadBalancerIngressRef {
	return LoadBalancerIngressRef{r}
}

func (r LoadBalancerIngressRef) Ip() Ref[string] { return Child[string](r.Ref, "ip") }

func (r LoadBalancerIngressRef) Hostname() Ref[string] { return Child[string](r.Ref, "hostname") }

func (r LoadBalancerIngressRef) IpMode() Ref[string] { return Child[string](r.Ref, "ipMode") }

func (r LoadBalancerIngressRef) Ports() Ref[[]PortStatus] { return Child[[]PortStatus](r.Ref, "ports") }

// LoadBalancerStatus is the Kubernetes API type, with every field taking a Val.
type LoadBalancerStatus struct {
	ValOf[LoadBalancerStatus] `json:"-"`
	Ingress                   Val[[]LoadBalancerIngress] `json:"ingress,omitzero"`
}

// LoadBalancerStatusRef reads a LoadBalancerStatus through its fields.
type LoadBalancerStatusRef struct{ Ref[LoadBalancerStatus] }

// LoadBalancerStatusAt reads r through its fields.
func LoadBalancerStatusAt(r Ref[LoadBalancerStatus]) LoadBalancerStatusRef {
	return LoadBalancerStatusRef{r}
}

func (r LoadBalancerStatusRef) Ingress() Ref[[]LoadBalancerIngress] {
	return Child[[]LoadBalancerIngress](r.Ref, "ingress")
}

// LocalObjectReference is the Kubernetes API type, with every field taking a Val.
type LocalObjectReference struct {
	ValOf[LocalObjectReference] `json:"-"`
	Name                        Val[string] `json:"name,omitzero"`
}

// LocalObjectReferenceRef reads a LocalObjectReference through its fields.
type LocalObjectReferenceRef struct{ Ref[LocalObjectReference] }

// LocalObjectReferenceAt reads r through its fields.
func LocalObjectReferenceAt(r Ref[LocalObjectReference]) LocalObjectReferenceRef {
	return LocalObjectReferenceRef{r}
}

func (r LocalObjectReferenceRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

// ManagedFieldsEntry is the Kubernetes API type, with every field taking a Val.
type ManagedFieldsEntry struct {
	ValOf[ManagedFieldsEntry] `json:"-"`
	Manager                   Val[string]   `json:"manager,omitzero"`
	Operation                 Val[string]   `json:"operation,omitzero"`
	ApiVersion                Val[string]   `json:"apiVersion,omitzero"`
	Time                      Val[string]   `json:"time,omitzero"`
	FieldsType                Val[string]   `json:"fieldsType,omitzero"`
	FieldsV1                  Val[FieldsV1] `json:"fieldsV1,omitzero"`
	Subresource               Val[string]   `json:"subresource,omitzero"`
}

// ManagedFieldsEntryRef reads a ManagedFieldsEntry through its fields.
type ManagedFieldsEntryRef struct{ Ref[ManagedFieldsEntry] }

// ManagedFieldsEntryAt reads r through its fields.
func ManagedFieldsEntryAt(r Ref[ManagedFieldsEntry]) ManagedFieldsEntryRef {
	return ManagedFieldsEntryRef{r}
}

func (r ManagedFieldsEntryRef) Manager() Ref[string] { return Child[string](r.Ref, "manager") }

func (r ManagedFieldsEntryRef) Operation() Ref[string] { return Child[string](r.Ref, "operation") }

func (r ManagedFieldsEntryRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r ManagedFieldsEntryRef) Time() Ref[string] { return Child[string](r.Ref, "time") }

func (r ManagedFieldsEntryRef) FieldsType() Ref[string] { return Child[string](r.Ref, "fieldsType") }

func (r ManagedFieldsEntryRef) FieldsV1() FieldsV1Ref {
	return FieldsV1At(Child[FieldsV1](r.Ref, "fieldsV1"))
}

func (r ManagedFieldsEntryRef) Subresource() Ref[string] { return Child[string](r.Ref, "subresource") }

// NFSVolumeSource is the Kubernetes API type, with every field taking a Val.
type NFSVolumeSource struct {
	ValOf[NFSVolumeSource] `json:"-"`
	Server                 Val[string] `json:"server,omitzero"`
	Path                   Val[string] `json:"path,omitzero"`
	ReadOnly               Val[bool]   `json:"readOnly,omitzero"`
}

// NFSVolumeSourceRef reads a NFSVolumeSource through its fields.
type NFSVolumeSourceRef struct{ Ref[NFSVolumeSource] }

// NFSVolumeSourceAt reads r through its fields.
func NFSVolumeSourceAt(r Ref[NFSVolumeSource]) NFSVolumeSourceRef { return NFSVolumeSourceRef{r} }

func (r NFSVolumeSourceRef) Server() Ref[string] { return Child[string](r.Ref, "server") }

func (r NFSVolumeSourceRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r NFSVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

// NodeAffinity is the Kubernetes API type, with every field taking a Val.
type NodeAffinity struct {
	ValOf[NodeAffinity]                             `json:"-"`
	RequiredDuringSchedulingIgnoredDuringExecution  Val[NodeSelector]              `json:"requiredDuringSchedulingIgnoredDuringExecution,omitzero"`
	PreferredDuringSchedulingIgnoredDuringExecution Val[[]PreferredSchedulingTerm] `json:"preferredDuringSchedulingIgnoredDuringExecution,omitzero"`
}

// NodeAffinityRef reads a NodeAffinity through its fields.
type NodeAffinityRef struct{ Ref[NodeAffinity] }

// NodeAffinityAt reads r through its fields.
func NodeAffinityAt(r Ref[NodeAffinity]) NodeAffinityRef { return NodeAffinityRef{r} }

func (r NodeAffinityRef) RequiredDuringSchedulingIgnoredDuringExecution() NodeSelectorRef {
	return NodeSelectorAt(Child[NodeSelector](r.Ref, "requiredDuringSchedulingIgnoredDuringExecution"))
}

func (r NodeAffinityRef) PreferredDuringSchedulingIgnoredDuringExecution() Ref[[]PreferredSchedulingTerm] {
	return Child[[]PreferredSchedulingTerm](r.Ref, "preferredDuringSchedulingIgnoredDuringExecution")
}

// NodeAllocatableMappedResources is the Kubernetes API type, with every field taking a Val.
type NodeAllocatableMappedResources struct {
	ValOf[NodeAllocatableMappedResources] `json:"-"`
	Name                                  Val[string] `json:"name,omitzero"`
	Quantity                              Val[string] `json:"quantity,omitzero"`
}

// NodeAllocatableMappedResourcesRef reads a NodeAllocatableMappedResources through its fields.
type NodeAllocatableMappedResourcesRef struct {
	Ref[NodeAllocatableMappedResources]
}

// NodeAllocatableMappedResourcesAt reads r through its fields.
func NodeAllocatableMappedResourcesAt(r Ref[NodeAllocatableMappedResources]) NodeAllocatableMappedResourcesRef {
	return NodeAllocatableMappedResourcesRef{r}
}

func (r NodeAllocatableMappedResourcesRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r NodeAllocatableMappedResourcesRef) Quantity() Ref[string] {
	return Child[string](r.Ref, "quantity")
}

// NodeAllocatableOverheadResources is the Kubernetes API type, with every field taking a Val.
type NodeAllocatableOverheadResources struct {
	ValOf[NodeAllocatableOverheadResources] `json:"-"`
	Name                                    Val[string] `json:"name,omitzero"`
	PerPod                                  Val[string] `json:"perPod,omitzero"`
	PerContainer                            Val[string] `json:"perContainer,omitzero"`
}

// NodeAllocatableOverheadResourcesRef reads a NodeAllocatableOverheadResources through its fields.
type NodeAllocatableOverheadResourcesRef struct {
	Ref[NodeAllocatableOverheadResources]
}

// NodeAllocatableOverheadResourcesAt reads r through its fields.
func NodeAllocatableOverheadResourcesAt(r Ref[NodeAllocatableOverheadResources]) NodeAllocatableOverheadResourcesRef {
	return NodeAllocatableOverheadResourcesRef{r}
}

func (r NodeAllocatableOverheadResourcesRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r NodeAllocatableOverheadResourcesRef) PerPod() Ref[string] {
	return Child[string](r.Ref, "perPod")
}

func (r NodeAllocatableOverheadResourcesRef) PerContainer() Ref[string] {
	return Child[string](r.Ref, "perContainer")
}

// NodeAllocatableResourceClaimStatus is the Kubernetes API type, with every field taking a Val.
type NodeAllocatableResourceClaimStatus struct {
	ValOf[NodeAllocatableResourceClaimStatus] `json:"-"`
	ResourceClaimName                         Val[string]                             `json:"resourceClaimName,omitzero"`
	Containers                                Val[[]string]                           `json:"containers,omitzero"`
	Mapping                                   Val[[]NodeAllocatableMappedResources]   `json:"mapping,omitzero"`
	Overhead                                  Val[[]NodeAllocatableOverheadResources] `json:"overhead,omitzero"`
}

// NodeAllocatableResourceClaimStatusRef reads a NodeAllocatableResourceClaimStatus through its fields.
type NodeAllocatableResourceClaimStatusRef struct {
	Ref[NodeAllocatableResourceClaimStatus]
}

// NodeAllocatableResourceClaimStatusAt reads r through its fields.
func NodeAllocatableResourceClaimStatusAt(r Ref[NodeAllocatableResourceClaimStatus]) NodeAllocatableResourceClaimStatusRef {
	return NodeAllocatableResourceClaimStatusRef{r}
}

func (r NodeAllocatableResourceClaimStatusRef) ResourceClaimName() Ref[string] {
	return Child[string](r.Ref, "resourceClaimName")
}

func (r NodeAllocatableResourceClaimStatusRef) Containers() Ref[[]string] {
	return Child[[]string](r.Ref, "containers")
}

func (r NodeAllocatableResourceClaimStatusRef) Mapping() Ref[[]NodeAllocatableMappedResources] {
	return Child[[]NodeAllocatableMappedResources](r.Ref, "mapping")
}

func (r NodeAllocatableResourceClaimStatusRef) Overhead() Ref[[]NodeAllocatableOverheadResources] {
	return Child[[]NodeAllocatableOverheadResources](r.Ref, "overhead")
}

// NodeSelector is the Kubernetes API type, with every field taking a Val.
type NodeSelector struct {
	ValOf[NodeSelector] `json:"-"`
	NodeSelectorTerms   Val[[]NodeSelectorTerm] `json:"nodeSelectorTerms,omitzero"`
}

// NodeSelectorRef reads a NodeSelector through its fields.
type NodeSelectorRef struct{ Ref[NodeSelector] }

// NodeSelectorAt reads r through its fields.
func NodeSelectorAt(r Ref[NodeSelector]) NodeSelectorRef { return NodeSelectorRef{r} }

func (r NodeSelectorRef) NodeSelectorTerms() Ref[[]NodeSelectorTerm] {
	return Child[[]NodeSelectorTerm](r.Ref, "nodeSelectorTerms")
}

// NodeSelectorRequirement is the Kubernetes API type, with every field taking a Val.
type NodeSelectorRequirement struct {
	ValOf[NodeSelectorRequirement] `json:"-"`
	Key                            Val[string]   `json:"key,omitzero"`
	Operator                       Val[string]   `json:"operator,omitzero"`
	Values                         Val[[]string] `json:"values,omitzero"`
}

// NodeSelectorRequirementRef reads a NodeSelectorRequirement through its fields.
type NodeSelectorRequirementRef struct{ Ref[NodeSelectorRequirement] }

// NodeSelectorRequirementAt reads r through its fields.
func NodeSelectorRequirementAt(r Ref[NodeSelectorRequirement]) NodeSelectorRequirementRef {
	return NodeSelectorRequirementRef{r}
}

func (r NodeSelectorRequirementRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r NodeSelectorRequirementRef) Operator() Ref[string] { return Child[string](r.Ref, "operator") }

func (r NodeSelectorRequirementRef) Values() Ref[[]string] { return Child[[]string](r.Ref, "values") }

// NodeSelectorTerm is the Kubernetes API type, with every field taking a Val.
type NodeSelectorTerm struct {
	ValOf[NodeSelectorTerm] `json:"-"`
	MatchExpressions        Val[[]NodeSelectorRequirement] `json:"matchExpressions,omitzero"`
	MatchFields             Val[[]NodeSelectorRequirement] `json:"matchFields,omitzero"`
}

// NodeSelectorTermRef reads a NodeSelectorTerm through its fields.
type NodeSelectorTermRef struct{ Ref[NodeSelectorTerm] }

// NodeSelectorTermAt reads r through its fields.
func NodeSelectorTermAt(r Ref[NodeSelectorTerm]) NodeSelectorTermRef { return NodeSelectorTermRef{r} }

func (r NodeSelectorTermRef) MatchExpressions() Ref[[]NodeSelectorRequirement] {
	return Child[[]NodeSelectorRequirement](r.Ref, "matchExpressions")
}

func (r NodeSelectorTermRef) MatchFields() Ref[[]NodeSelectorRequirement] {
	return Child[[]NodeSelectorRequirement](r.Ref, "matchFields")
}

// ObjectFieldSelector is the Kubernetes API type, with every field taking a Val.
type ObjectFieldSelector struct {
	ValOf[ObjectFieldSelector] `json:"-"`
	ApiVersion                 Val[string] `json:"apiVersion,omitzero"`
	FieldPath                  Val[string] `json:"fieldPath,omitzero"`
}

// ObjectFieldSelectorRef reads a ObjectFieldSelector through its fields.
type ObjectFieldSelectorRef struct{ Ref[ObjectFieldSelector] }

// ObjectFieldSelectorAt reads r through its fields.
func ObjectFieldSelectorAt(r Ref[ObjectFieldSelector]) ObjectFieldSelectorRef {
	return ObjectFieldSelectorRef{r}
}

func (r ObjectFieldSelectorRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r ObjectFieldSelectorRef) FieldPath() Ref[string] { return Child[string](r.Ref, "fieldPath") }

// ObjectMeta is the Kubernetes API type, with every field taking a Val.
type ObjectMeta struct {
	ValOf[ObjectMeta]          `json:"-"`
	Name                       Val[string]               `json:"name,omitzero"`
	GenerateName               Val[string]               `json:"generateName,omitzero"`
	Namespace                  Val[string]               `json:"namespace,omitzero"`
	SelfLink                   Val[string]               `json:"selfLink,omitzero"`
	Uid                        Val[string]               `json:"uid,omitzero"`
	ResourceVersion            Val[string]               `json:"resourceVersion,omitzero"`
	Generation                 Val[int]                  `json:"generation,omitzero"`
	CreationTimestamp          Val[string]               `json:"creationTimestamp,omitzero"`
	DeletionTimestamp          Val[string]               `json:"deletionTimestamp,omitzero"`
	DeletionGracePeriodSeconds Val[int]                  `json:"deletionGracePeriodSeconds,omitzero"`
	Labels                     Val[map[string]string]    `json:"labels,omitzero"`
	Annotations                Val[map[string]string]    `json:"annotations,omitzero"`
	OwnerReferences            Val[[]OwnerReference]     `json:"ownerReferences,omitzero"`
	Finalizers                 Val[[]string]             `json:"finalizers,omitzero"`
	ManagedFields              Val[[]ManagedFieldsEntry] `json:"managedFields,omitzero"`
}

// ObjectMetaRef reads a ObjectMeta through its fields.
type ObjectMetaRef struct{ Ref[ObjectMeta] }

// ObjectMetaAt reads r through its fields.
func ObjectMetaAt(r Ref[ObjectMeta]) ObjectMetaRef { return ObjectMetaRef{r} }

func (r ObjectMetaRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ObjectMetaRef) GenerateName() Ref[string] { return Child[string](r.Ref, "generateName") }

func (r ObjectMetaRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r ObjectMetaRef) SelfLink() Ref[string] { return Child[string](r.Ref, "selfLink") }

func (r ObjectMetaRef) Uid() Ref[string] { return Child[string](r.Ref, "uid") }

func (r ObjectMetaRef) ResourceVersion() Ref[string] { return Child[string](r.Ref, "resourceVersion") }

func (r ObjectMetaRef) Generation() Ref[int] { return Child[int](r.Ref, "generation") }

func (r ObjectMetaRef) CreationTimestamp() Ref[string] {
	return Child[string](r.Ref, "creationTimestamp")
}

func (r ObjectMetaRef) DeletionTimestamp() Ref[string] {
	return Child[string](r.Ref, "deletionTimestamp")
}

func (r ObjectMetaRef) DeletionGracePeriodSeconds() Ref[int] {
	return Child[int](r.Ref, "deletionGracePeriodSeconds")
}

func (r ObjectMetaRef) Labels() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "labels")
}

func (r ObjectMetaRef) Annotations() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "annotations")
}

func (r ObjectMetaRef) OwnerReferences() Ref[[]OwnerReference] {
	return Child[[]OwnerReference](r.Ref, "ownerReferences")
}

func (r ObjectMetaRef) Finalizers() Ref[[]string] { return Child[[]string](r.Ref, "finalizers") }

func (r ObjectMetaRef) ManagedFields() Ref[[]ManagedFieldsEntry] {
	return Child[[]ManagedFieldsEntry](r.Ref, "managedFields")
}

// ObjectReference is the Kubernetes API type, with every field taking a Val.
type ObjectReference struct {
	ValOf[ObjectReference] `json:"-"`
	Kind                   Val[string] `json:"kind,omitzero"`
	Namespace              Val[string] `json:"namespace,omitzero"`
	Name                   Val[string] `json:"name,omitzero"`
	Uid                    Val[string] `json:"uid,omitzero"`
	ApiVersion             Val[string] `json:"apiVersion,omitzero"`
	ResourceVersion        Val[string] `json:"resourceVersion,omitzero"`
	FieldPath              Val[string] `json:"fieldPath,omitzero"`
}

// ObjectReferenceRef reads a ObjectReference through its fields.
type ObjectReferenceRef struct{ Ref[ObjectReference] }

// ObjectReferenceAt reads r through its fields.
func ObjectReferenceAt(r Ref[ObjectReference]) ObjectReferenceRef { return ObjectReferenceRef{r} }

func (r ObjectReferenceRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r ObjectReferenceRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

func (r ObjectReferenceRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ObjectReferenceRef) Uid() Ref[string] { return Child[string](r.Ref, "uid") }

func (r ObjectReferenceRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r ObjectReferenceRef) ResourceVersion() Ref[string] {
	return Child[string](r.Ref, "resourceVersion")
}

func (r ObjectReferenceRef) FieldPath() Ref[string] { return Child[string](r.Ref, "fieldPath") }

// OwnerReference is the Kubernetes API type, with every field taking a Val.
type OwnerReference struct {
	ValOf[OwnerReference] `json:"-"`
	ApiVersion            Val[string] `json:"apiVersion,omitzero"`
	Kind                  Val[string] `json:"kind,omitzero"`
	Name                  Val[string] `json:"name,omitzero"`
	Uid                   Val[string] `json:"uid,omitzero"`
	Controller            Val[bool]   `json:"controller,omitzero"`
	BlockOwnerDeletion    Val[bool]   `json:"blockOwnerDeletion,omitzero"`
}

// OwnerReferenceRef reads a OwnerReference through its fields.
type OwnerReferenceRef struct{ Ref[OwnerReference] }

// OwnerReferenceAt reads r through its fields.
func OwnerReferenceAt(r Ref[OwnerReference]) OwnerReferenceRef { return OwnerReferenceRef{r} }

func (r OwnerReferenceRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r OwnerReferenceRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r OwnerReferenceRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r OwnerReferenceRef) Uid() Ref[string] { return Child[string](r.Ref, "uid") }

func (r OwnerReferenceRef) Controller() Ref[bool] { return Child[bool](r.Ref, "controller") }

func (r OwnerReferenceRef) BlockOwnerDeletion() Ref[bool] {
	return Child[bool](r.Ref, "blockOwnerDeletion")
}

// PersistentVolumeClaimSpec is the Kubernetes API type, with every field taking a Val.
type PersistentVolumeClaimSpec struct {
	ValOf[PersistentVolumeClaimSpec] `json:"-"`
	AccessModes                      Val[[]string]                   `json:"accessModes,omitzero"`
	Selector                         Val[LabelSelector]              `json:"selector,omitzero"`
	Resources                        Val[VolumeResourceRequirements] `json:"resources,omitzero"`
	VolumeName                       Val[string]                     `json:"volumeName,omitzero"`
	StorageClassName                 Val[string]                     `json:"storageClassName,omitzero"`
	VolumeMode                       Val[string]                     `json:"volumeMode,omitzero"`
	DataSource                       Val[TypedLocalObjectReference]  `json:"dataSource,omitzero"`
	DataSourceRef                    Val[TypedObjectReference]       `json:"dataSourceRef,omitzero"`
	VolumeAttributesClassName        Val[string]                     `json:"volumeAttributesClassName,omitzero"`
}

// PersistentVolumeClaimSpecRef reads a PersistentVolumeClaimSpec through its fields.
type PersistentVolumeClaimSpecRef struct{ Ref[PersistentVolumeClaimSpec] }

// PersistentVolumeClaimSpecAt reads r through its fields.
func PersistentVolumeClaimSpecAt(r Ref[PersistentVolumeClaimSpec]) PersistentVolumeClaimSpecRef {
	return PersistentVolumeClaimSpecRef{r}
}

func (r PersistentVolumeClaimSpecRef) AccessModes() Ref[[]string] {
	return Child[[]string](r.Ref, "accessModes")
}

func (r PersistentVolumeClaimSpecRef) Selector() LabelSelectorRef {
	return LabelSelectorAt(Child[LabelSelector](r.Ref, "selector"))
}

func (r PersistentVolumeClaimSpecRef) Resources() VolumeResourceRequirementsRef {
	return VolumeResourceRequirementsAt(Child[VolumeResourceRequirements](r.Ref, "resources"))
}

func (r PersistentVolumeClaimSpecRef) VolumeName() Ref[string] {
	return Child[string](r.Ref, "volumeName")
}

func (r PersistentVolumeClaimSpecRef) StorageClassName() Ref[string] {
	return Child[string](r.Ref, "storageClassName")
}

func (r PersistentVolumeClaimSpecRef) VolumeMode() Ref[string] {
	return Child[string](r.Ref, "volumeMode")
}

func (r PersistentVolumeClaimSpecRef) DataSource() TypedLocalObjectReferenceRef {
	return TypedLocalObjectReferenceAt(Child[TypedLocalObjectReference](r.Ref, "dataSource"))
}

func (r PersistentVolumeClaimSpecRef) DataSourceRef() TypedObjectReferenceRef {
	return TypedObjectReferenceAt(Child[TypedObjectReference](r.Ref, "dataSourceRef"))
}

func (r PersistentVolumeClaimSpecRef) VolumeAttributesClassName() Ref[string] {
	return Child[string](r.Ref, "volumeAttributesClassName")
}

// PersistentVolumeClaimTemplate is the Kubernetes API type, with every field taking a Val.
type PersistentVolumeClaimTemplate struct {
	ValOf[PersistentVolumeClaimTemplate] `json:"-"`
	Metadata                             Val[ObjectMeta]                `json:"metadata,omitzero"`
	Spec                                 Val[PersistentVolumeClaimSpec] `json:"spec,omitzero"`
}

// PersistentVolumeClaimTemplateRef reads a PersistentVolumeClaimTemplate through its fields.
type PersistentVolumeClaimTemplateRef struct {
	Ref[PersistentVolumeClaimTemplate]
}

// PersistentVolumeClaimTemplateAt reads r through its fields.
func PersistentVolumeClaimTemplateAt(r Ref[PersistentVolumeClaimTemplate]) PersistentVolumeClaimTemplateRef {
	return PersistentVolumeClaimTemplateRef{r}
}

func (r PersistentVolumeClaimTemplateRef) Metadata() ObjectMetaRef {
	return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata"))
}

func (r PersistentVolumeClaimTemplateRef) Spec() PersistentVolumeClaimSpecRef {
	return PersistentVolumeClaimSpecAt(Child[PersistentVolumeClaimSpec](r.Ref, "spec"))
}

// PersistentVolumeClaimVolumeSource is the Kubernetes API type, with every field taking a Val.
type PersistentVolumeClaimVolumeSource struct {
	ValOf[PersistentVolumeClaimVolumeSource] `json:"-"`
	ClaimName                                Val[string] `json:"claimName,omitzero"`
	ReadOnly                                 Val[bool]   `json:"readOnly,omitzero"`
}

// PersistentVolumeClaimVolumeSourceRef reads a PersistentVolumeClaimVolumeSource through its fields.
type PersistentVolumeClaimVolumeSourceRef struct {
	Ref[PersistentVolumeClaimVolumeSource]
}

// PersistentVolumeClaimVolumeSourceAt reads r through its fields.
func PersistentVolumeClaimVolumeSourceAt(r Ref[PersistentVolumeClaimVolumeSource]) PersistentVolumeClaimVolumeSourceRef {
	return PersistentVolumeClaimVolumeSourceRef{r}
}

func (r PersistentVolumeClaimVolumeSourceRef) ClaimName() Ref[string] {
	return Child[string](r.Ref, "claimName")
}

func (r PersistentVolumeClaimVolumeSourceRef) ReadOnly() Ref[bool] {
	return Child[bool](r.Ref, "readOnly")
}

// PhotonPersistentDiskVolumeSource is the Kubernetes API type, with every field taking a Val.
type PhotonPersistentDiskVolumeSource struct {
	ValOf[PhotonPersistentDiskVolumeSource] `json:"-"`
	PdID                                    Val[string] `json:"pdID,omitzero"`
	FsType                                  Val[string] `json:"fsType,omitzero"`
}

// PhotonPersistentDiskVolumeSourceRef reads a PhotonPersistentDiskVolumeSource through its fields.
type PhotonPersistentDiskVolumeSourceRef struct {
	Ref[PhotonPersistentDiskVolumeSource]
}

// PhotonPersistentDiskVolumeSourceAt reads r through its fields.
func PhotonPersistentDiskVolumeSourceAt(r Ref[PhotonPersistentDiskVolumeSource]) PhotonPersistentDiskVolumeSourceRef {
	return PhotonPersistentDiskVolumeSourceRef{r}
}

func (r PhotonPersistentDiskVolumeSourceRef) PdID() Ref[string] { return Child[string](r.Ref, "pdID") }

func (r PhotonPersistentDiskVolumeSourceRef) FsType() Ref[string] {
	return Child[string](r.Ref, "fsType")
}

// Pod is the Kubernetes API type, with every field taking a Val.
type Pod struct {
	ValOf[Pod] `json:"-"`
	ApiVersion Val[string]     `json:"apiVersion,omitzero"`
	Kind       Val[string]     `json:"kind,omitzero"`
	Metadata   Val[ObjectMeta] `json:"metadata,omitzero"`
	Spec       Val[PodSpec]    `json:"spec,omitzero"`
	Status     Val[PodStatus]  `json:"status,omitzero"`
}

// PodRef reads a Pod through its fields.
type PodRef struct{ Ref[Pod] }

// PodAt reads r through its fields.
func PodAt(r Ref[Pod]) PodRef { return PodRef{r} }

func (r PodRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r PodRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r PodRef) Metadata() ObjectMetaRef { return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata")) }

func (r PodRef) Spec() PodSpecRef { return PodSpecAt(Child[PodSpec](r.Ref, "spec")) }

func (r PodRef) Status() PodStatusRef { return PodStatusAt(Child[PodStatus](r.Ref, "status")) }

// PodAffinity is the Kubernetes API type, with every field taking a Val.
type PodAffinity struct {
	ValOf[PodAffinity]                              `json:"-"`
	RequiredDuringSchedulingIgnoredDuringExecution  Val[[]PodAffinityTerm]         `json:"requiredDuringSchedulingIgnoredDuringExecution,omitzero"`
	PreferredDuringSchedulingIgnoredDuringExecution Val[[]WeightedPodAffinityTerm] `json:"preferredDuringSchedulingIgnoredDuringExecution,omitzero"`
}

// PodAffinityRef reads a PodAffinity through its fields.
type PodAffinityRef struct{ Ref[PodAffinity] }

// PodAffinityAt reads r through its fields.
func PodAffinityAt(r Ref[PodAffinity]) PodAffinityRef { return PodAffinityRef{r} }

func (r PodAffinityRef) RequiredDuringSchedulingIgnoredDuringExecution() Ref[[]PodAffinityTerm] {
	return Child[[]PodAffinityTerm](r.Ref, "requiredDuringSchedulingIgnoredDuringExecution")
}

func (r PodAffinityRef) PreferredDuringSchedulingIgnoredDuringExecution() Ref[[]WeightedPodAffinityTerm] {
	return Child[[]WeightedPodAffinityTerm](r.Ref, "preferredDuringSchedulingIgnoredDuringExecution")
}

// PodAffinityTerm is the Kubernetes API type, with every field taking a Val.
type PodAffinityTerm struct {
	ValOf[PodAffinityTerm] `json:"-"`
	LabelSelector          Val[LabelSelector] `json:"labelSelector,omitzero"`
	Namespaces             Val[[]string]      `json:"namespaces,omitzero"`
	TopologyKey            Val[string]        `json:"topologyKey,omitzero"`
	NamespaceSelector      Val[LabelSelector] `json:"namespaceSelector,omitzero"`
	MatchLabelKeys         Val[[]string]      `json:"matchLabelKeys,omitzero"`
	MismatchLabelKeys      Val[[]string]      `json:"mismatchLabelKeys,omitzero"`
}

// PodAffinityTermRef reads a PodAffinityTerm through its fields.
type PodAffinityTermRef struct{ Ref[PodAffinityTerm] }

// PodAffinityTermAt reads r through its fields.
func PodAffinityTermAt(r Ref[PodAffinityTerm]) PodAffinityTermRef { return PodAffinityTermRef{r} }

func (r PodAffinityTermRef) LabelSelector() LabelSelectorRef {
	return LabelSelectorAt(Child[LabelSelector](r.Ref, "labelSelector"))
}

func (r PodAffinityTermRef) Namespaces() Ref[[]string] { return Child[[]string](r.Ref, "namespaces") }

func (r PodAffinityTermRef) TopologyKey() Ref[string] { return Child[string](r.Ref, "topologyKey") }

func (r PodAffinityTermRef) NamespaceSelector() LabelSelectorRef {
	return LabelSelectorAt(Child[LabelSelector](r.Ref, "namespaceSelector"))
}

func (r PodAffinityTermRef) MatchLabelKeys() Ref[[]string] {
	return Child[[]string](r.Ref, "matchLabelKeys")
}

func (r PodAffinityTermRef) MismatchLabelKeys() Ref[[]string] {
	return Child[[]string](r.Ref, "mismatchLabelKeys")
}

// PodAntiAffinity is the Kubernetes API type, with every field taking a Val.
type PodAntiAffinity struct {
	ValOf[PodAntiAffinity]                          `json:"-"`
	RequiredDuringSchedulingIgnoredDuringExecution  Val[[]PodAffinityTerm]         `json:"requiredDuringSchedulingIgnoredDuringExecution,omitzero"`
	PreferredDuringSchedulingIgnoredDuringExecution Val[[]WeightedPodAffinityTerm] `json:"preferredDuringSchedulingIgnoredDuringExecution,omitzero"`
}

// PodAntiAffinityRef reads a PodAntiAffinity through its fields.
type PodAntiAffinityRef struct{ Ref[PodAntiAffinity] }

// PodAntiAffinityAt reads r through its fields.
func PodAntiAffinityAt(r Ref[PodAntiAffinity]) PodAntiAffinityRef { return PodAntiAffinityRef{r} }

func (r PodAntiAffinityRef) RequiredDuringSchedulingIgnoredDuringExecution() Ref[[]PodAffinityTerm] {
	return Child[[]PodAffinityTerm](r.Ref, "requiredDuringSchedulingIgnoredDuringExecution")
}

func (r PodAntiAffinityRef) PreferredDuringSchedulingIgnoredDuringExecution() Ref[[]WeightedPodAffinityTerm] {
	return Child[[]WeightedPodAffinityTerm](r.Ref, "preferredDuringSchedulingIgnoredDuringExecution")
}

// PodCertificateProjection is the Kubernetes API type, with every field taking a Val.
type PodCertificateProjection struct {
	ValOf[PodCertificateProjection] `json:"-"`
	SignerName                      Val[string]            `json:"signerName,omitzero"`
	KeyType                         Val[string]            `json:"keyType,omitzero"`
	MaxExpirationSeconds            Val[int]               `json:"maxExpirationSeconds,omitzero"`
	CredentialBundlePath            Val[string]            `json:"credentialBundlePath,omitzero"`
	KeyPath                         Val[string]            `json:"keyPath,omitzero"`
	CertificateChainPath            Val[string]            `json:"certificateChainPath,omitzero"`
	UserAnnotations                 Val[map[string]string] `json:"userAnnotations,omitzero"`
	User                            Val[int]               `json:"user,omitzero"`
}

// PodCertificateProjectionRef reads a PodCertificateProjection through its fields.
type PodCertificateProjectionRef struct{ Ref[PodCertificateProjection] }

// PodCertificateProjectionAt reads r through its fields.
func PodCertificateProjectionAt(r Ref[PodCertificateProjection]) PodCertificateProjectionRef {
	return PodCertificateProjectionRef{r}
}

func (r PodCertificateProjectionRef) SignerName() Ref[string] {
	return Child[string](r.Ref, "signerName")
}

func (r PodCertificateProjectionRef) KeyType() Ref[string] { return Child[string](r.Ref, "keyType") }

func (r PodCertificateProjectionRef) MaxExpirationSeconds() Ref[int] {
	return Child[int](r.Ref, "maxExpirationSeconds")
}

func (r PodCertificateProjectionRef) CredentialBundlePath() Ref[string] {
	return Child[string](r.Ref, "credentialBundlePath")
}

func (r PodCertificateProjectionRef) KeyPath() Ref[string] { return Child[string](r.Ref, "keyPath") }

func (r PodCertificateProjectionRef) CertificateChainPath() Ref[string] {
	return Child[string](r.Ref, "certificateChainPath")
}

func (r PodCertificateProjectionRef) UserAnnotations() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "userAnnotations")
}

func (r PodCertificateProjectionRef) User() Ref[int] { return Child[int](r.Ref, "user") }

// PodCondition is the Kubernetes API type, with every field taking a Val.
type PodCondition struct {
	ValOf[PodCondition] `json:"-"`
	Type                Val[string] `json:"type,omitzero"`
	ObservedGeneration  Val[int]    `json:"observedGeneration,omitzero"`
	Status              Val[string] `json:"status,omitzero"`
	LastProbeTime       Val[string] `json:"lastProbeTime,omitzero"`
	LastTransitionTime  Val[string] `json:"lastTransitionTime,omitzero"`
	Reason              Val[string] `json:"reason,omitzero"`
	Message             Val[string] `json:"message,omitzero"`
}

// PodConditionRef reads a PodCondition through its fields.
type PodConditionRef struct{ Ref[PodCondition] }

// PodConditionAt reads r through its fields.
func PodConditionAt(r Ref[PodCondition]) PodConditionRef { return PodConditionRef{r} }

func (r PodConditionRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r PodConditionRef) ObservedGeneration() Ref[int] {
	return Child[int](r.Ref, "observedGeneration")
}

func (r PodConditionRef) Status() Ref[string] { return Child[string](r.Ref, "status") }

func (r PodConditionRef) LastProbeTime() Ref[string] { return Child[string](r.Ref, "lastProbeTime") }

func (r PodConditionRef) LastTransitionTime() Ref[string] {
	return Child[string](r.Ref, "lastTransitionTime")
}

func (r PodConditionRef) Reason() Ref[string] { return Child[string](r.Ref, "reason") }

func (r PodConditionRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// PodDNSConfig is the Kubernetes API type, with every field taking a Val.
type PodDNSConfig struct {
	ValOf[PodDNSConfig] `json:"-"`
	Nameservers         Val[[]string]             `json:"nameservers,omitzero"`
	Searches            Val[[]string]             `json:"searches,omitzero"`
	Options             Val[[]PodDNSConfigOption] `json:"options,omitzero"`
}

// PodDNSConfigRef reads a PodDNSConfig through its fields.
type PodDNSConfigRef struct{ Ref[PodDNSConfig] }

// PodDNSConfigAt reads r through its fields.
func PodDNSConfigAt(r Ref[PodDNSConfig]) PodDNSConfigRef { return PodDNSConfigRef{r} }

func (r PodDNSConfigRef) Nameservers() Ref[[]string] { return Child[[]string](r.Ref, "nameservers") }

func (r PodDNSConfigRef) Searches() Ref[[]string] { return Child[[]string](r.Ref, "searches") }

func (r PodDNSConfigRef) Options() Ref[[]PodDNSConfigOption] {
	return Child[[]PodDNSConfigOption](r.Ref, "options")
}

// PodDNSConfigOption is the Kubernetes API type, with every field taking a Val.
type PodDNSConfigOption struct {
	ValOf[PodDNSConfigOption] `json:"-"`
	Name                      Val[string] `json:"name,omitzero"`
	Value                     Val[string] `json:"value,omitzero"`
}

// PodDNSConfigOptionRef reads a PodDNSConfigOption through its fields.
type PodDNSConfigOptionRef struct{ Ref[PodDNSConfigOption] }

// PodDNSConfigOptionAt reads r through its fields.
func PodDNSConfigOptionAt(r Ref[PodDNSConfigOption]) PodDNSConfigOptionRef {
	return PodDNSConfigOptionRef{r}
}

func (r PodDNSConfigOptionRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r PodDNSConfigOptionRef) Value() Ref[string] { return Child[string](r.Ref, "value") }

// PodExtendedResourceClaimStatus is the Kubernetes API type, with every field taking a Val.
type PodExtendedResourceClaimStatus struct {
	ValOf[PodExtendedResourceClaimStatus] `json:"-"`
	RequestMappings                       Val[[]ContainerExtendedResourceRequest] `json:"requestMappings,omitzero"`
	ResourceClaimName                     Val[string]                             `json:"resourceClaimName,omitzero"`
}

// PodExtendedResourceClaimStatusRef reads a PodExtendedResourceClaimStatus through its fields.
type PodExtendedResourceClaimStatusRef struct {
	Ref[PodExtendedResourceClaimStatus]
}

// PodExtendedResourceClaimStatusAt reads r through its fields.
func PodExtendedResourceClaimStatusAt(r Ref[PodExtendedResourceClaimStatus]) PodExtendedResourceClaimStatusRef {
	return PodExtendedResourceClaimStatusRef{r}
}

func (r PodExtendedResourceClaimStatusRef) RequestMappings() Ref[[]ContainerExtendedResourceRequest] {
	return Child[[]ContainerExtendedResourceRequest](r.Ref, "requestMappings")
}

func (r PodExtendedResourceClaimStatusRef) ResourceClaimName() Ref[string] {
	return Child[string](r.Ref, "resourceClaimName")
}

// PodFailurePolicy is the Kubernetes API type, with every field taking a Val.
type PodFailurePolicy struct {
	ValOf[PodFailurePolicy] `json:"-"`
	Rules                   Val[[]PodFailurePolicyRule] `json:"rules,omitzero"`
}

// PodFailurePolicyRef reads a PodFailurePolicy through its fields.
type PodFailurePolicyRef struct{ Ref[PodFailurePolicy] }

// PodFailurePolicyAt reads r through its fields.
func PodFailurePolicyAt(r Ref[PodFailurePolicy]) PodFailurePolicyRef { return PodFailurePolicyRef{r} }

func (r PodFailurePolicyRef) Rules() Ref[[]PodFailurePolicyRule] {
	return Child[[]PodFailurePolicyRule](r.Ref, "rules")
}

// PodFailurePolicyOnExitCodesRequirement is the Kubernetes API type, with every field taking a Val.
type PodFailurePolicyOnExitCodesRequirement struct {
	ValOf[PodFailurePolicyOnExitCodesRequirement] `json:"-"`
	ContainerName                                 Val[string] `json:"containerName,omitzero"`
	Operator                                      Val[string] `json:"operator,omitzero"`
	Values                                        Val[[]int]  `json:"values,omitzero"`
}

// PodFailurePolicyOnExitCodesRequirementRef reads a PodFailurePolicyOnExitCodesRequirement through its fields.
type PodFailurePolicyOnExitCodesRequirementRef struct {
	Ref[PodFailurePolicyOnExitCodesRequirement]
}

// PodFailurePolicyOnExitCodesRequirementAt reads r through its fields.
func PodFailurePolicyOnExitCodesRequirementAt(r Ref[PodFailurePolicyOnExitCodesRequirement]) PodFailurePolicyOnExitCodesRequirementRef {
	return PodFailurePolicyOnExitCodesRequirementRef{r}
}

func (r PodFailurePolicyOnExitCodesRequirementRef) ContainerName() Ref[string] {
	return Child[string](r.Ref, "containerName")
}

func (r PodFailurePolicyOnExitCodesRequirementRef) Operator() Ref[string] {
	return Child[string](r.Ref, "operator")
}

func (r PodFailurePolicyOnExitCodesRequirementRef) Values() Ref[[]int] {
	return Child[[]int](r.Ref, "values")
}

// PodFailurePolicyOnPodConditionsPattern is the Kubernetes API type, with every field taking a Val.
type PodFailurePolicyOnPodConditionsPattern struct {
	ValOf[PodFailurePolicyOnPodConditionsPattern] `json:"-"`
	Type                                          Val[string] `json:"type,omitzero"`
	Status                                        Val[string] `json:"status,omitzero"`
}

// PodFailurePolicyOnPodConditionsPatternRef reads a PodFailurePolicyOnPodConditionsPattern through its fields.
type PodFailurePolicyOnPodConditionsPatternRef struct {
	Ref[PodFailurePolicyOnPodConditionsPattern]
}

// PodFailurePolicyOnPodConditionsPatternAt reads r through its fields.
func PodFailurePolicyOnPodConditionsPatternAt(r Ref[PodFailurePolicyOnPodConditionsPattern]) PodFailurePolicyOnPodConditionsPatternRef {
	return PodFailurePolicyOnPodConditionsPatternRef{r}
}

func (r PodFailurePolicyOnPodConditionsPatternRef) Type() Ref[string] {
	return Child[string](r.Ref, "type")
}

func (r PodFailurePolicyOnPodConditionsPatternRef) Status() Ref[string] {
	return Child[string](r.Ref, "status")
}

// PodFailurePolicyRule is the Kubernetes API type, with every field taking a Val.
type PodFailurePolicyRule struct {
	ValOf[PodFailurePolicyRule] `json:"-"`
	Action                      Val[string]                                   `json:"action,omitzero"`
	OnExitCodes                 Val[PodFailurePolicyOnExitCodesRequirement]   `json:"onExitCodes,omitzero"`
	OnPodConditions             Val[[]PodFailurePolicyOnPodConditionsPattern] `json:"onPodConditions,omitzero"`
}

// PodFailurePolicyRuleRef reads a PodFailurePolicyRule through its fields.
type PodFailurePolicyRuleRef struct{ Ref[PodFailurePolicyRule] }

// PodFailurePolicyRuleAt reads r through its fields.
func PodFailurePolicyRuleAt(r Ref[PodFailurePolicyRule]) PodFailurePolicyRuleRef {
	return PodFailurePolicyRuleRef{r}
}

func (r PodFailurePolicyRuleRef) Action() Ref[string] { return Child[string](r.Ref, "action") }

func (r PodFailurePolicyRuleRef) OnExitCodes() PodFailurePolicyOnExitCodesRequirementRef {
	return PodFailurePolicyOnExitCodesRequirementAt(Child[PodFailurePolicyOnExitCodesRequirement](r.Ref, "onExitCodes"))
}

func (r PodFailurePolicyRuleRef) OnPodConditions() Ref[[]PodFailurePolicyOnPodConditionsPattern] {
	return Child[[]PodFailurePolicyOnPodConditionsPattern](r.Ref, "onPodConditions")
}

// PodIP is the Kubernetes API type, with every field taking a Val.
type PodIP struct {
	ValOf[PodIP] `json:"-"`
	Ip           Val[string] `json:"ip,omitzero"`
}

// PodIPRef reads a PodIP through its fields.
type PodIPRef struct{ Ref[PodIP] }

// PodIPAt reads r through its fields.
func PodIPAt(r Ref[PodIP]) PodIPRef { return PodIPRef{r} }

func (r PodIPRef) Ip() Ref[string] { return Child[string](r.Ref, "ip") }

// PodOS is the Kubernetes API type, with every field taking a Val.
type PodOS struct {
	ValOf[PodOS] `json:"-"`
	Name         Val[string] `json:"name,omitzero"`
}

// PodOSRef reads a PodOS through its fields.
type PodOSRef struct{ Ref[PodOS] }

// PodOSAt reads r through its fields.
func PodOSAt(r Ref[PodOS]) PodOSRef { return PodOSRef{r} }

func (r PodOSRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

// PodReadinessGate is the Kubernetes API type, with every field taking a Val.
type PodReadinessGate struct {
	ValOf[PodReadinessGate] `json:"-"`
	ConditionType           Val[string] `json:"conditionType,omitzero"`
}

// PodReadinessGateRef reads a PodReadinessGate through its fields.
type PodReadinessGateRef struct{ Ref[PodReadinessGate] }

// PodReadinessGateAt reads r through its fields.
func PodReadinessGateAt(r Ref[PodReadinessGate]) PodReadinessGateRef { return PodReadinessGateRef{r} }

func (r PodReadinessGateRef) ConditionType() Ref[string] {
	return Child[string](r.Ref, "conditionType")
}

// PodResourceClaim is the Kubernetes API type, with every field taking a Val.
type PodResourceClaim struct {
	ValOf[PodResourceClaim]   `json:"-"`
	Name                      Val[string] `json:"name,omitzero"`
	ResourceClaimName         Val[string] `json:"resourceClaimName,omitzero"`
	ResourceClaimTemplateName Val[string] `json:"resourceClaimTemplateName,omitzero"`
}

// PodResourceClaimRef reads a PodResourceClaim through its fields.
type PodResourceClaimRef struct{ Ref[PodResourceClaim] }

// PodResourceClaimAt reads r through its fields.
func PodResourceClaimAt(r Ref[PodResourceClaim]) PodResourceClaimRef { return PodResourceClaimRef{r} }

func (r PodResourceClaimRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r PodResourceClaimRef) ResourceClaimName() Ref[string] {
	return Child[string](r.Ref, "resourceClaimName")
}

func (r PodResourceClaimRef) ResourceClaimTemplateName() Ref[string] {
	return Child[string](r.Ref, "resourceClaimTemplateName")
}

// PodResourceClaimStatus is the Kubernetes API type, with every field taking a Val.
type PodResourceClaimStatus struct {
	ValOf[PodResourceClaimStatus] `json:"-"`
	Name                          Val[string] `json:"name,omitzero"`
	ResourceClaimName             Val[string] `json:"resourceClaimName,omitzero"`
}

// PodResourceClaimStatusRef reads a PodResourceClaimStatus through its fields.
type PodResourceClaimStatusRef struct{ Ref[PodResourceClaimStatus] }

// PodResourceClaimStatusAt reads r through its fields.
func PodResourceClaimStatusAt(r Ref[PodResourceClaimStatus]) PodResourceClaimStatusRef {
	return PodResourceClaimStatusRef{r}
}

func (r PodResourceClaimStatusRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r PodResourceClaimStatusRef) ResourceClaimName() Ref[string] {
	return Child[string](r.Ref, "resourceClaimName")
}

// PodSchedulingGate is the Kubernetes API type, with every field taking a Val.
type PodSchedulingGate struct {
	ValOf[PodSchedulingGate] `json:"-"`
	Name                     Val[string] `json:"name,omitzero"`
}

// PodSchedulingGateRef reads a PodSchedulingGate through its fields.
type PodSchedulingGateRef struct{ Ref[PodSchedulingGate] }

// PodSchedulingGateAt reads r through its fields.
func PodSchedulingGateAt(r Ref[PodSchedulingGate]) PodSchedulingGateRef {
	return PodSchedulingGateRef{r}
}

func (r PodSchedulingGateRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

// PodSchedulingGroup is the Kubernetes API type, with every field taking a Val.
type PodSchedulingGroup struct {
	ValOf[PodSchedulingGroup] `json:"-"`
	PodGroupName              Val[string] `json:"podGroupName,omitzero"`
}

// PodSchedulingGroupRef reads a PodSchedulingGroup through its fields.
type PodSchedulingGroupRef struct{ Ref[PodSchedulingGroup] }

// PodSchedulingGroupAt reads r through its fields.
func PodSchedulingGroupAt(r Ref[PodSchedulingGroup]) PodSchedulingGroupRef {
	return PodSchedulingGroupRef{r}
}

func (r PodSchedulingGroupRef) PodGroupName() Ref[string] {
	return Child[string](r.Ref, "podGroupName")
}

// PodSecurityContext is the Kubernetes API type, with every field taking a Val.
type PodSecurityContext struct {
	ValOf[PodSecurityContext] `json:"-"`
	SeLinuxOptions            Val[SELinuxOptions]                `json:"seLinuxOptions,omitzero"`
	WindowsOptions            Val[WindowsSecurityContextOptions] `json:"windowsOptions,omitzero"`
	RunAsUser                 Val[int]                           `json:"runAsUser,omitzero"`
	RunAsGroup                Val[int]                           `json:"runAsGroup,omitzero"`
	RunAsNonRoot              Val[bool]                          `json:"runAsNonRoot,omitzero"`
	SupplementalGroups        Val[[]int]                         `json:"supplementalGroups,omitzero"`
	SupplementalGroupsPolicy  Val[string]                        `json:"supplementalGroupsPolicy,omitzero"`
	FsGroup                   Val[int]                           `json:"fsGroup,omitzero"`
	Sysctls                   Val[[]Sysctl]                      `json:"sysctls,omitzero"`
	FsGroupChangePolicy       Val[string]                        `json:"fsGroupChangePolicy,omitzero"`
	SeccompProfile            Val[SeccompProfile]                `json:"seccompProfile,omitzero"`
	AppArmorProfile           Val[AppArmorProfile]               `json:"appArmorProfile,omitzero"`
	SeLinuxChangePolicy       Val[string]                        `json:"seLinuxChangePolicy,omitzero"`
}

// PodSecurityContextRef reads a PodSecurityContext through its fields.
type PodSecurityContextRef struct{ Ref[PodSecurityContext] }

// PodSecurityContextAt reads r through its fields.
func PodSecurityContextAt(r Ref[PodSecurityContext]) PodSecurityContextRef {
	return PodSecurityContextRef{r}
}

func (r PodSecurityContextRef) SeLinuxOptions() SELinuxOptionsRef {
	return SELinuxOptionsAt(Child[SELinuxOptions](r.Ref, "seLinuxOptions"))
}

func (r PodSecurityContextRef) WindowsOptions() WindowsSecurityContextOptionsRef {
	return WindowsSecurityContextOptionsAt(Child[WindowsSecurityContextOptions](r.Ref, "windowsOptions"))
}

func (r PodSecurityContextRef) RunAsUser() Ref[int] { return Child[int](r.Ref, "runAsUser") }

func (r PodSecurityContextRef) RunAsGroup() Ref[int] { return Child[int](r.Ref, "runAsGroup") }

func (r PodSecurityContextRef) RunAsNonRoot() Ref[bool] { return Child[bool](r.Ref, "runAsNonRoot") }

func (r PodSecurityContextRef) SupplementalGroups() Ref[[]int] {
	return Child[[]int](r.Ref, "supplementalGroups")
}

func (r PodSecurityContextRef) SupplementalGroupsPolicy() Ref[string] {
	return Child[string](r.Ref, "supplementalGroupsPolicy")
}

func (r PodSecurityContextRef) FsGroup() Ref[int] { return Child[int](r.Ref, "fsGroup") }

func (r PodSecurityContextRef) Sysctls() Ref[[]Sysctl] { return Child[[]Sysctl](r.Ref, "sysctls") }

func (r PodSecurityContextRef) FsGroupChangePolicy() Ref[string] {
	return Child[string](r.Ref, "fsGroupChangePolicy")
}

func (r PodSecurityContextRef) SeccompProfile() SeccompProfileRef {
	return SeccompProfileAt(Child[SeccompProfile](r.Ref, "seccompProfile"))
}

func (r PodSecurityContextRef) AppArmorProfile() AppArmorProfileRef {
	return AppArmorProfileAt(Child[AppArmorProfile](r.Ref, "appArmorProfile"))
}

func (r PodSecurityContextRef) SeLinuxChangePolicy() Ref[string] {
	return Child[string](r.Ref, "seLinuxChangePolicy")
}

// PodSpec is the Kubernetes API type, with every field taking a Val.
type PodSpec struct {
	ValOf[PodSpec]                `json:"-"`
	Volumes                       Val[[]Volume]                   `json:"volumes,omitzero"`
	InitContainers                Val[[]Container]                `json:"initContainers,omitzero"`
	Containers                    Val[[]Container]                `json:"containers,omitzero"`
	EphemeralContainers           Val[[]EphemeralContainer]       `json:"ephemeralContainers,omitzero"`
	RestartPolicy                 Val[string]                     `json:"restartPolicy,omitzero"`
	TerminationGracePeriodSeconds Val[int]                        `json:"terminationGracePeriodSeconds,omitzero"`
	ActiveDeadlineSeconds         Val[int]                        `json:"activeDeadlineSeconds,omitzero"`
	DnsPolicy                     Val[string]                     `json:"dnsPolicy,omitzero"`
	NodeSelector                  Val[map[string]string]          `json:"nodeSelector,omitzero"`
	ServiceAccountName            Val[string]                     `json:"serviceAccountName,omitzero"`
	ServiceAccount                Val[string]                     `json:"serviceAccount,omitzero"`
	AutomountServiceAccountToken  Val[bool]                       `json:"automountServiceAccountToken,omitzero"`
	NodeName                      Val[string]                     `json:"nodeName,omitzero"`
	HostNetwork                   Val[bool]                       `json:"hostNetwork,omitzero"`
	HostPID                       Val[bool]                       `json:"hostPID,omitzero"`
	HostIPC                       Val[bool]                       `json:"hostIPC,omitzero"`
	ShareProcessNamespace         Val[bool]                       `json:"shareProcessNamespace,omitzero"`
	SecurityContext               Val[PodSecurityContext]         `json:"securityContext,omitzero"`
	ImagePullSecrets              Val[[]LocalObjectReference]     `json:"imagePullSecrets,omitzero"`
	Hostname                      Val[string]                     `json:"hostname,omitzero"`
	Subdomain                     Val[string]                     `json:"subdomain,omitzero"`
	Affinity                      Val[Affinity]                   `json:"affinity,omitzero"`
	SchedulerName                 Val[string]                     `json:"schedulerName,omitzero"`
	Tolerations                   Val[[]Toleration]               `json:"tolerations,omitzero"`
	HostAliases                   Val[[]HostAlias]                `json:"hostAliases,omitzero"`
	PriorityClassName             Val[string]                     `json:"priorityClassName,omitzero"`
	Priority                      Val[int]                        `json:"priority,omitzero"`
	DnsConfig                     Val[PodDNSConfig]               `json:"dnsConfig,omitzero"`
	ReadinessGates                Val[[]PodReadinessGate]         `json:"readinessGates,omitzero"`
	RuntimeClassName              Val[string]                     `json:"runtimeClassName,omitzero"`
	EnableServiceLinks            Val[bool]                       `json:"enableServiceLinks,omitzero"`
	PreemptionPolicy              Val[string]                     `json:"preemptionPolicy,omitzero"`
	Overhead                      Val[map[string]string]          `json:"overhead,omitzero"`
	TopologySpreadConstraints     Val[[]TopologySpreadConstraint] `json:"topologySpreadConstraints,omitzero"`
	SetHostnameAsFQDN             Val[bool]                       `json:"setHostnameAsFQDN,omitzero"`
	Os                            Val[PodOS]                      `json:"os,omitzero"`
	HostUsers                     Val[bool]                       `json:"hostUsers,omitzero"`
	SchedulingGates               Val[[]PodSchedulingGate]        `json:"schedulingGates,omitzero"`
	ResourceClaims                Val[[]PodResourceClaim]         `json:"resourceClaims,omitzero"`
	Resources                     Val[ResourceRequirements]       `json:"resources,omitzero"`
	HostnameOverride              Val[string]                     `json:"hostnameOverride,omitzero"`
	SchedulingGroup               Val[PodSchedulingGroup]         `json:"schedulingGroup,omitzero"`
	EvictionResponders            Val[[]EvictionResponder]        `json:"evictionResponders,omitzero"`
}

// PodSpecRef reads a PodSpec through its fields.
type PodSpecRef struct{ Ref[PodSpec] }

// PodSpecAt reads r through its fields.
func PodSpecAt(r Ref[PodSpec]) PodSpecRef { return PodSpecRef{r} }

func (r PodSpecRef) Volumes() Ref[[]Volume] { return Child[[]Volume](r.Ref, "volumes") }

func (r PodSpecRef) InitContainers() Ref[[]Container] {
	return Child[[]Container](r.Ref, "initContainers")
}

func (r PodSpecRef) Containers() Ref[[]Container] { return Child[[]Container](r.Ref, "containers") }

func (r PodSpecRef) EphemeralContainers() Ref[[]EphemeralContainer] {
	return Child[[]EphemeralContainer](r.Ref, "ephemeralContainers")
}

func (r PodSpecRef) RestartPolicy() Ref[string] { return Child[string](r.Ref, "restartPolicy") }

func (r PodSpecRef) TerminationGracePeriodSeconds() Ref[int] {
	return Child[int](r.Ref, "terminationGracePeriodSeconds")
}

func (r PodSpecRef) ActiveDeadlineSeconds() Ref[int] {
	return Child[int](r.Ref, "activeDeadlineSeconds")
}

func (r PodSpecRef) DnsPolicy() Ref[string] { return Child[string](r.Ref, "dnsPolicy") }

func (r PodSpecRef) NodeSelector() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "nodeSelector")
}

func (r PodSpecRef) ServiceAccountName() Ref[string] {
	return Child[string](r.Ref, "serviceAccountName")
}

func (r PodSpecRef) ServiceAccount() Ref[string] { return Child[string](r.Ref, "serviceAccount") }

func (r PodSpecRef) AutomountServiceAccountToken() Ref[bool] {
	return Child[bool](r.Ref, "automountServiceAccountToken")
}

func (r PodSpecRef) NodeName() Ref[string] { return Child[string](r.Ref, "nodeName") }

func (r PodSpecRef) HostNetwork() Ref[bool] { return Child[bool](r.Ref, "hostNetwork") }

func (r PodSpecRef) HostPID() Ref[bool] { return Child[bool](r.Ref, "hostPID") }

func (r PodSpecRef) HostIPC() Ref[bool] { return Child[bool](r.Ref, "hostIPC") }

func (r PodSpecRef) ShareProcessNamespace() Ref[bool] {
	return Child[bool](r.Ref, "shareProcessNamespace")
}

func (r PodSpecRef) SecurityContext() PodSecurityContextRef {
	return PodSecurityContextAt(Child[PodSecurityContext](r.Ref, "securityContext"))
}

func (r PodSpecRef) ImagePullSecrets() Ref[[]LocalObjectReference] {
	return Child[[]LocalObjectReference](r.Ref, "imagePullSecrets")
}

func (r PodSpecRef) Hostname() Ref[string] { return Child[string](r.Ref, "hostname") }

func (r PodSpecRef) Subdomain() Ref[string] { return Child[string](r.Ref, "subdomain") }

func (r PodSpecRef) Affinity() AffinityRef { return AffinityAt(Child[Affinity](r.Ref, "affinity")) }

func (r PodSpecRef) SchedulerName() Ref[string] { return Child[string](r.Ref, "schedulerName") }

func (r PodSpecRef) Tolerations() Ref[[]Toleration] { return Child[[]Toleration](r.Ref, "tolerations") }

func (r PodSpecRef) HostAliases() Ref[[]HostAlias] { return Child[[]HostAlias](r.Ref, "hostAliases") }

func (r PodSpecRef) PriorityClassName() Ref[string] { return Child[string](r.Ref, "priorityClassName") }

func (r PodSpecRef) Priority() Ref[int] { return Child[int](r.Ref, "priority") }

func (r PodSpecRef) DnsConfig() PodDNSConfigRef {
	return PodDNSConfigAt(Child[PodDNSConfig](r.Ref, "dnsConfig"))
}

func (r PodSpecRef) ReadinessGates() Ref[[]PodReadinessGate] {
	return Child[[]PodReadinessGate](r.Ref, "readinessGates")
}

func (r PodSpecRef) RuntimeClassName() Ref[string] { return Child[string](r.Ref, "runtimeClassName") }

func (r PodSpecRef) EnableServiceLinks() Ref[bool] { return Child[bool](r.Ref, "enableServiceLinks") }

func (r PodSpecRef) PreemptionPolicy() Ref[string] { return Child[string](r.Ref, "preemptionPolicy") }

func (r PodSpecRef) Overhead() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "overhead")
}

func (r PodSpecRef) TopologySpreadConstraints() Ref[[]TopologySpreadConstraint] {
	return Child[[]TopologySpreadConstraint](r.Ref, "topologySpreadConstraints")
}

func (r PodSpecRef) SetHostnameAsFQDN() Ref[bool] { return Child[bool](r.Ref, "setHostnameAsFQDN") }

func (r PodSpecRef) Os() PodOSRef { return PodOSAt(Child[PodOS](r.Ref, "os")) }

func (r PodSpecRef) HostUsers() Ref[bool] { return Child[bool](r.Ref, "hostUsers") }

func (r PodSpecRef) SchedulingGates() Ref[[]PodSchedulingGate] {
	return Child[[]PodSchedulingGate](r.Ref, "schedulingGates")
}

func (r PodSpecRef) ResourceClaims() Ref[[]PodResourceClaim] {
	return Child[[]PodResourceClaim](r.Ref, "resourceClaims")
}

func (r PodSpecRef) Resources() ResourceRequirementsRef {
	return ResourceRequirementsAt(Child[ResourceRequirements](r.Ref, "resources"))
}

func (r PodSpecRef) HostnameOverride() Ref[string] { return Child[string](r.Ref, "hostnameOverride") }

func (r PodSpecRef) SchedulingGroup() PodSchedulingGroupRef {
	return PodSchedulingGroupAt(Child[PodSchedulingGroup](r.Ref, "schedulingGroup"))
}

func (r PodSpecRef) EvictionResponders() Ref[[]EvictionResponder] {
	return Child[[]EvictionResponder](r.Ref, "evictionResponders")
}

// PodStatus is the Kubernetes API type, with every field taking a Val.
type PodStatus struct {
	ValOf[PodStatus]                     `json:"-"`
	ObservedGeneration                   Val[int]                                  `json:"observedGeneration,omitzero"`
	Phase                                Val[string]                               `json:"phase,omitzero"`
	Conditions                           Val[[]PodCondition]                       `json:"conditions,omitzero"`
	Message                              Val[string]                               `json:"message,omitzero"`
	Reason                               Val[string]                               `json:"reason,omitzero"`
	NominatedNodeName                    Val[string]                               `json:"nominatedNodeName,omitzero"`
	HostIP                               Val[string]                               `json:"hostIP,omitzero"`
	HostIPs                              Val[[]HostIP]                             `json:"hostIPs,omitzero"`
	PodIP                                Val[string]                               `json:"podIP,omitzero"`
	PodIPs                               Val[[]PodIP]                              `json:"podIPs,omitzero"`
	StartTime                            Val[string]                               `json:"startTime,omitzero"`
	InitContainerStatuses                Val[[]ContainerStatus]                    `json:"initContainerStatuses,omitzero"`
	ContainerStatuses                    Val[[]ContainerStatus]                    `json:"containerStatuses,omitzero"`
	QosClass                             Val[string]                               `json:"qosClass,omitzero"`
	EphemeralContainerStatuses           Val[[]ContainerStatus]                    `json:"ephemeralContainerStatuses,omitzero"`
	Resize                               Val[string]                               `json:"resize,omitzero"`
	ResourceClaimStatuses                Val[[]PodResourceClaimStatus]             `json:"resourceClaimStatuses,omitzero"`
	ExtendedResourceClaimStatus          Val[PodExtendedResourceClaimStatus]       `json:"extendedResourceClaimStatus,omitzero"`
	AllocatedResources                   Val[map[string]string]                    `json:"allocatedResources,omitzero"`
	Resources                            Val[ResourceRequirements]                 `json:"resources,omitzero"`
	NodeAllocatableResourceClaimStatuses Val[[]NodeAllocatableResourceClaimStatus] `json:"nodeAllocatableResourceClaimStatuses,omitzero"`
	VolumeHealth                         Val[[]PodVolumeHealth]                    `json:"volumeHealth,omitzero"`
}

// PodStatusRef reads a PodStatus through its fields.
type PodStatusRef struct{ Ref[PodStatus] }

// PodStatusAt reads r through its fields.
func PodStatusAt(r Ref[PodStatus]) PodStatusRef { return PodStatusRef{r} }

func (r PodStatusRef) ObservedGeneration() Ref[int] { return Child[int](r.Ref, "observedGeneration") }

func (r PodStatusRef) Phase() Ref[string] { return Child[string](r.Ref, "phase") }

func (r PodStatusRef) Conditions() Ref[[]PodCondition] {
	return Child[[]PodCondition](r.Ref, "conditions")
}

func (r PodStatusRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

func (r PodStatusRef) Reason() Ref[string] { return Child[string](r.Ref, "reason") }

func (r PodStatusRef) NominatedNodeName() Ref[string] {
	return Child[string](r.Ref, "nominatedNodeName")
}

func (r PodStatusRef) HostIP() Ref[string] { return Child[string](r.Ref, "hostIP") }

func (r PodStatusRef) HostIPs() Ref[[]HostIP] { return Child[[]HostIP](r.Ref, "hostIPs") }

func (r PodStatusRef) PodIP() Ref[string] { return Child[string](r.Ref, "podIP") }

func (r PodStatusRef) PodIPs() Ref[[]PodIP] { return Child[[]PodIP](r.Ref, "podIPs") }

func (r PodStatusRef) StartTime() Ref[string] { return Child[string](r.Ref, "startTime") }

func (r PodStatusRef) InitContainerStatuses() Ref[[]ContainerStatus] {
	return Child[[]ContainerStatus](r.Ref, "initContainerStatuses")
}

func (r PodStatusRef) ContainerStatuses() Ref[[]ContainerStatus] {
	return Child[[]ContainerStatus](r.Ref, "containerStatuses")
}

func (r PodStatusRef) QosClass() Ref[string] { return Child[string](r.Ref, "qosClass") }

func (r PodStatusRef) EphemeralContainerStatuses() Ref[[]ContainerStatus] {
	return Child[[]ContainerStatus](r.Ref, "ephemeralContainerStatuses")
}

func (r PodStatusRef) Resize() Ref[string] { return Child[string](r.Ref, "resize") }

func (r PodStatusRef) ResourceClaimStatuses() Ref[[]PodResourceClaimStatus] {
	return Child[[]PodResourceClaimStatus](r.Ref, "resourceClaimStatuses")
}

func (r PodStatusRef) ExtendedResourceClaimStatus() PodExtendedResourceClaimStatusRef {
	return PodExtendedResourceClaimStatusAt(Child[PodExtendedResourceClaimStatus](r.Ref, "extendedResourceClaimStatus"))
}

func (r PodStatusRef) AllocatedResources() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "allocatedResources")
}

func (r PodStatusRef) Resources() ResourceRequirementsRef {
	return ResourceRequirementsAt(Child[ResourceRequirements](r.Ref, "resources"))
}

func (r PodStatusRef) NodeAllocatableResourceClaimStatuses() Ref[[]NodeAllocatableResourceClaimStatus] {
	return Child[[]NodeAllocatableResourceClaimStatus](r.Ref, "nodeAllocatableResourceClaimStatuses")
}

func (r PodStatusRef) VolumeHealth() Ref[[]PodVolumeHealth] {
	return Child[[]PodVolumeHealth](r.Ref, "volumeHealth")
}

// PodTemplateSpec is the Kubernetes API type, with every field taking a Val.
type PodTemplateSpec struct {
	ValOf[PodTemplateSpec] `json:"-"`
	Metadata               Val[ObjectMeta] `json:"metadata,omitzero"`
	Spec                   Val[PodSpec]    `json:"spec,omitzero"`
}

// PodTemplateSpecRef reads a PodTemplateSpec through its fields.
type PodTemplateSpecRef struct{ Ref[PodTemplateSpec] }

// PodTemplateSpecAt reads r through its fields.
func PodTemplateSpecAt(r Ref[PodTemplateSpec]) PodTemplateSpecRef { return PodTemplateSpecRef{r} }

func (r PodTemplateSpecRef) Metadata() ObjectMetaRef {
	return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata"))
}

func (r PodTemplateSpecRef) Spec() PodSpecRef { return PodSpecAt(Child[PodSpec](r.Ref, "spec")) }

// PodVolumeHealth is the Kubernetes API type, with every field taking a Val.
type PodVolumeHealth struct {
	ValOf[PodVolumeHealth] `json:"-"`
	Name                   Val[string]                  `json:"name,omitzero"`
	HealthConditions       Val[[]VolumeHealthCondition] `json:"healthConditions,omitzero"`
	LastTransitionTime     Val[string]                  `json:"lastTransitionTime,omitzero"`
}

// PodVolumeHealthRef reads a PodVolumeHealth through its fields.
type PodVolumeHealthRef struct{ Ref[PodVolumeHealth] }

// PodVolumeHealthAt reads r through its fields.
func PodVolumeHealthAt(r Ref[PodVolumeHealth]) PodVolumeHealthRef { return PodVolumeHealthRef{r} }

func (r PodVolumeHealthRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r PodVolumeHealthRef) HealthConditions() Ref[[]VolumeHealthCondition] {
	return Child[[]VolumeHealthCondition](r.Ref, "healthConditions")
}

func (r PodVolumeHealthRef) LastTransitionTime() Ref[string] {
	return Child[string](r.Ref, "lastTransitionTime")
}

// PortStatus is the Kubernetes API type, with every field taking a Val.
type PortStatus struct {
	ValOf[PortStatus] `json:"-"`
	Port              Val[int]    `json:"port,omitzero"`
	Protocol          Val[string] `json:"protocol,omitzero"`
	Error             Val[string] `json:"error,omitzero"`
}

// PortStatusRef reads a PortStatus through its fields.
type PortStatusRef struct{ Ref[PortStatus] }

// PortStatusAt reads r through its fields.
func PortStatusAt(r Ref[PortStatus]) PortStatusRef { return PortStatusRef{r} }

func (r PortStatusRef) Port() Ref[int] { return Child[int](r.Ref, "port") }

func (r PortStatusRef) Protocol() Ref[string] { return Child[string](r.Ref, "protocol") }

func (r PortStatusRef) Error() Ref[string] { return Child[string](r.Ref, "error") }

// PortworxVolumeSource is the Kubernetes API type, with every field taking a Val.
type PortworxVolumeSource struct {
	ValOf[PortworxVolumeSource] `json:"-"`
	VolumeID                    Val[string] `json:"volumeID,omitzero"`
	FsType                      Val[string] `json:"fsType,omitzero"`
	ReadOnly                    Val[bool]   `json:"readOnly,omitzero"`
}

// PortworxVolumeSourceRef reads a PortworxVolumeSource through its fields.
type PortworxVolumeSourceRef struct{ Ref[PortworxVolumeSource] }

// PortworxVolumeSourceAt reads r through its fields.
func PortworxVolumeSourceAt(r Ref[PortworxVolumeSource]) PortworxVolumeSourceRef {
	return PortworxVolumeSourceRef{r}
}

func (r PortworxVolumeSourceRef) VolumeID() Ref[string] { return Child[string](r.Ref, "volumeID") }

func (r PortworxVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r PortworxVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

// PreferredSchedulingTerm is the Kubernetes API type, with every field taking a Val.
type PreferredSchedulingTerm struct {
	ValOf[PreferredSchedulingTerm] `json:"-"`
	Weight                         Val[int]              `json:"weight,omitzero"`
	Preference                     Val[NodeSelectorTerm] `json:"preference,omitzero"`
}

// PreferredSchedulingTermRef reads a PreferredSchedulingTerm through its fields.
type PreferredSchedulingTermRef struct{ Ref[PreferredSchedulingTerm] }

// PreferredSchedulingTermAt reads r through its fields.
func PreferredSchedulingTermAt(r Ref[PreferredSchedulingTerm]) PreferredSchedulingTermRef {
	return PreferredSchedulingTermRef{r}
}

func (r PreferredSchedulingTermRef) Weight() Ref[int] { return Child[int](r.Ref, "weight") }

func (r PreferredSchedulingTermRef) Preference() NodeSelectorTermRef {
	return NodeSelectorTermAt(Child[NodeSelectorTerm](r.Ref, "preference"))
}

// Probe is the Kubernetes API type, with every field taking a Val.
type Probe struct {
	ValOf[Probe]                  `json:"-"`
	Exec                          Val[ExecAction]      `json:"exec,omitzero"`
	HttpGet                       Val[HTTPGetAction]   `json:"httpGet,omitzero"`
	TcpSocket                     Val[TCPSocketAction] `json:"tcpSocket,omitzero"`
	Grpc                          Val[GRPCAction]      `json:"grpc,omitzero"`
	InitialDelaySeconds           Val[int]             `json:"initialDelaySeconds,omitzero"`
	TimeoutSeconds                Val[int]             `json:"timeoutSeconds,omitzero"`
	PeriodSeconds                 Val[int]             `json:"periodSeconds,omitzero"`
	SuccessThreshold              Val[int]             `json:"successThreshold,omitzero"`
	FailureThreshold              Val[int]             `json:"failureThreshold,omitzero"`
	TerminationGracePeriodSeconds Val[int]             `json:"terminationGracePeriodSeconds,omitzero"`
}

// ProbeRef reads a Probe through its fields.
type ProbeRef struct{ Ref[Probe] }

// ProbeAt reads r through its fields.
func ProbeAt(r Ref[Probe]) ProbeRef { return ProbeRef{r} }

func (r ProbeRef) Exec() ExecActionRef { return ExecActionAt(Child[ExecAction](r.Ref, "exec")) }

func (r ProbeRef) HttpGet() HTTPGetActionRef {
	return HTTPGetActionAt(Child[HTTPGetAction](r.Ref, "httpGet"))
}

func (r ProbeRef) TcpSocket() TCPSocketActionRef {
	return TCPSocketActionAt(Child[TCPSocketAction](r.Ref, "tcpSocket"))
}

func (r ProbeRef) Grpc() GRPCActionRef { return GRPCActionAt(Child[GRPCAction](r.Ref, "grpc")) }

func (r ProbeRef) InitialDelaySeconds() Ref[int] { return Child[int](r.Ref, "initialDelaySeconds") }

func (r ProbeRef) TimeoutSeconds() Ref[int] { return Child[int](r.Ref, "timeoutSeconds") }

func (r ProbeRef) PeriodSeconds() Ref[int] { return Child[int](r.Ref, "periodSeconds") }

func (r ProbeRef) SuccessThreshold() Ref[int] { return Child[int](r.Ref, "successThreshold") }

func (r ProbeRef) FailureThreshold() Ref[int] { return Child[int](r.Ref, "failureThreshold") }

func (r ProbeRef) TerminationGracePeriodSeconds() Ref[int] {
	return Child[int](r.Ref, "terminationGracePeriodSeconds")
}

// ProbeHandler is the Kubernetes API type, with every field taking a Val.
type ProbeHandler struct {
	ValOf[ProbeHandler] `json:"-"`
	Exec                Val[ExecAction]      `json:"exec,omitzero"`
	HttpGet             Val[HTTPGetAction]   `json:"httpGet,omitzero"`
	TcpSocket           Val[TCPSocketAction] `json:"tcpSocket,omitzero"`
	Grpc                Val[GRPCAction]      `json:"grpc,omitzero"`
}

// ProbeHandlerRef reads a ProbeHandler through its fields.
type ProbeHandlerRef struct{ Ref[ProbeHandler] }

// ProbeHandlerAt reads r through its fields.
func ProbeHandlerAt(r Ref[ProbeHandler]) ProbeHandlerRef { return ProbeHandlerRef{r} }

func (r ProbeHandlerRef) Exec() ExecActionRef { return ExecActionAt(Child[ExecAction](r.Ref, "exec")) }

func (r ProbeHandlerRef) HttpGet() HTTPGetActionRef {
	return HTTPGetActionAt(Child[HTTPGetAction](r.Ref, "httpGet"))
}

func (r ProbeHandlerRef) TcpSocket() TCPSocketActionRef {
	return TCPSocketActionAt(Child[TCPSocketAction](r.Ref, "tcpSocket"))
}

func (r ProbeHandlerRef) Grpc() GRPCActionRef { return GRPCActionAt(Child[GRPCAction](r.Ref, "grpc")) }

// ProjectedVolumeSource is the Kubernetes API type, with every field taking a Val.
type ProjectedVolumeSource struct {
	ValOf[ProjectedVolumeSource] `json:"-"`
	Sources                      Val[[]VolumeProjection] `json:"sources,omitzero"`
	DefaultMode                  Val[int]                `json:"defaultMode,omitzero"`
	DefaultUser                  Val[int]                `json:"defaultUser,omitzero"`
}

// ProjectedVolumeSourceRef reads a ProjectedVolumeSource through its fields.
type ProjectedVolumeSourceRef struct{ Ref[ProjectedVolumeSource] }

// ProjectedVolumeSourceAt reads r through its fields.
func ProjectedVolumeSourceAt(r Ref[ProjectedVolumeSource]) ProjectedVolumeSourceRef {
	return ProjectedVolumeSourceRef{r}
}

func (r ProjectedVolumeSourceRef) Sources() Ref[[]VolumeProjection] {
	return Child[[]VolumeProjection](r.Ref, "sources")
}

func (r ProjectedVolumeSourceRef) DefaultMode() Ref[int] { return Child[int](r.Ref, "defaultMode") }

func (r ProjectedVolumeSourceRef) DefaultUser() Ref[int] { return Child[int](r.Ref, "defaultUser") }

// QuobyteVolumeSource is the Kubernetes API type, with every field taking a Val.
type QuobyteVolumeSource struct {
	ValOf[QuobyteVolumeSource] `json:"-"`
	Registry                   Val[string] `json:"registry,omitzero"`
	Volume                     Val[string] `json:"volume,omitzero"`
	ReadOnly                   Val[bool]   `json:"readOnly,omitzero"`
	User                       Val[string] `json:"user,omitzero"`
	Group                      Val[string] `json:"group,omitzero"`
	Tenant                     Val[string] `json:"tenant,omitzero"`
}

// QuobyteVolumeSourceRef reads a QuobyteVolumeSource through its fields.
type QuobyteVolumeSourceRef struct{ Ref[QuobyteVolumeSource] }

// QuobyteVolumeSourceAt reads r through its fields.
func QuobyteVolumeSourceAt(r Ref[QuobyteVolumeSource]) QuobyteVolumeSourceRef {
	return QuobyteVolumeSourceRef{r}
}

func (r QuobyteVolumeSourceRef) Registry() Ref[string] { return Child[string](r.Ref, "registry") }

func (r QuobyteVolumeSourceRef) Volume() Ref[string] { return Child[string](r.Ref, "volume") }

func (r QuobyteVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r QuobyteVolumeSourceRef) User() Ref[string] { return Child[string](r.Ref, "user") }

func (r QuobyteVolumeSourceRef) Group() Ref[string] { return Child[string](r.Ref, "group") }

func (r QuobyteVolumeSourceRef) Tenant() Ref[string] { return Child[string](r.Ref, "tenant") }

// RBDVolumeSource is the Kubernetes API type, with every field taking a Val.
type RBDVolumeSource struct {
	ValOf[RBDVolumeSource] `json:"-"`
	Monitors               Val[[]string]             `json:"monitors,omitzero"`
	Image                  Val[string]               `json:"image,omitzero"`
	FsType                 Val[string]               `json:"fsType,omitzero"`
	Pool                   Val[string]               `json:"pool,omitzero"`
	User                   Val[string]               `json:"user,omitzero"`
	Keyring                Val[string]               `json:"keyring,omitzero"`
	SecretRef              Val[LocalObjectReference] `json:"secretRef,omitzero"`
	ReadOnly               Val[bool]                 `json:"readOnly,omitzero"`
}

// RBDVolumeSourceRef reads a RBDVolumeSource through its fields.
type RBDVolumeSourceRef struct{ Ref[RBDVolumeSource] }

// RBDVolumeSourceAt reads r through its fields.
func RBDVolumeSourceAt(r Ref[RBDVolumeSource]) RBDVolumeSourceRef { return RBDVolumeSourceRef{r} }

func (r RBDVolumeSourceRef) Monitors() Ref[[]string] { return Child[[]string](r.Ref, "monitors") }

func (r RBDVolumeSourceRef) Image() Ref[string] { return Child[string](r.Ref, "image") }

func (r RBDVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r RBDVolumeSourceRef) Pool() Ref[string] { return Child[string](r.Ref, "pool") }

func (r RBDVolumeSourceRef) User() Ref[string] { return Child[string](r.Ref, "user") }

func (r RBDVolumeSourceRef) Keyring() Ref[string] { return Child[string](r.Ref, "keyring") }

func (r RBDVolumeSourceRef) SecretRef() LocalObjectReferenceRef {
	return LocalObjectReferenceAt(Child[LocalObjectReference](r.Ref, "secretRef"))
}

func (r RBDVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

// ResourceClaim is the Kubernetes API type, with every field taking a Val.
type ResourceClaim struct {
	ValOf[ResourceClaim] `json:"-"`
	Name                 Val[string] `json:"name,omitzero"`
	Request              Val[string] `json:"request,omitzero"`
}

// ResourceClaimRef reads a ResourceClaim through its fields.
type ResourceClaimRef struct{ Ref[ResourceClaim] }

// ResourceClaimAt reads r through its fields.
func ResourceClaimAt(r Ref[ResourceClaim]) ResourceClaimRef { return ResourceClaimRef{r} }

func (r ResourceClaimRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ResourceClaimRef) Request() Ref[string] { return Child[string](r.Ref, "request") }

// ResourceFieldSelector is the Kubernetes API type, with every field taking a Val.
type ResourceFieldSelector struct {
	ValOf[ResourceFieldSelector] `json:"-"`
	ContainerName                Val[string] `json:"containerName,omitzero"`
	Resource                     Val[string] `json:"resource,omitzero"`
	Divisor                      Val[string] `json:"divisor,omitzero"`
}

// ResourceFieldSelectorRef reads a ResourceFieldSelector through its fields.
type ResourceFieldSelectorRef struct{ Ref[ResourceFieldSelector] }

// ResourceFieldSelectorAt reads r through its fields.
func ResourceFieldSelectorAt(r Ref[ResourceFieldSelector]) ResourceFieldSelectorRef {
	return ResourceFieldSelectorRef{r}
}

func (r ResourceFieldSelectorRef) ContainerName() Ref[string] {
	return Child[string](r.Ref, "containerName")
}

func (r ResourceFieldSelectorRef) Resource() Ref[string] { return Child[string](r.Ref, "resource") }

func (r ResourceFieldSelectorRef) Divisor() Ref[string] { return Child[string](r.Ref, "divisor") }

// ResourceHealth is the Kubernetes API type, with every field taking a Val.
type ResourceHealth struct {
	ValOf[ResourceHealth] `json:"-"`
	ResourceID            Val[string] `json:"resourceID,omitzero"`
	Health                Val[string] `json:"health,omitzero"`
	Message               Val[string] `json:"message,omitzero"`
}

// ResourceHealthRef reads a ResourceHealth through its fields.
type ResourceHealthRef struct{ Ref[ResourceHealth] }

// ResourceHealthAt reads r through its fields.
func ResourceHealthAt(r Ref[ResourceHealth]) ResourceHealthRef { return ResourceHealthRef{r} }

func (r ResourceHealthRef) ResourceID() Ref[string] { return Child[string](r.Ref, "resourceID") }

func (r ResourceHealthRef) Health() Ref[string] { return Child[string](r.Ref, "health") }

func (r ResourceHealthRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// ResourceRequirements is the Kubernetes API type, with every field taking a Val.
type ResourceRequirements struct {
	ValOf[ResourceRequirements] `json:"-"`
	Limits                      Val[map[string]string] `json:"limits,omitzero"`
	Requests                    Val[map[string]string] `json:"requests,omitzero"`
	Claims                      Val[[]ResourceClaim]   `json:"claims,omitzero"`
}

// ResourceRequirementsRef reads a ResourceRequirements through its fields.
type ResourceRequirementsRef struct{ Ref[ResourceRequirements] }

// ResourceRequirementsAt reads r through its fields.
func ResourceRequirementsAt(r Ref[ResourceRequirements]) ResourceRequirementsRef {
	return ResourceRequirementsRef{r}
}

func (r ResourceRequirementsRef) Limits() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "limits")
}

func (r ResourceRequirementsRef) Requests() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "requests")
}

func (r ResourceRequirementsRef) Claims() Ref[[]ResourceClaim] {
	return Child[[]ResourceClaim](r.Ref, "claims")
}

// ResourceStatus is the Kubernetes API type, with every field taking a Val.
type ResourceStatus struct {
	ValOf[ResourceStatus] `json:"-"`
	Name                  Val[string]           `json:"name,omitzero"`
	Resources             Val[[]ResourceHealth] `json:"resources,omitzero"`
}

// ResourceStatusRef reads a ResourceStatus through its fields.
type ResourceStatusRef struct{ Ref[ResourceStatus] }

// ResourceStatusAt reads r through its fields.
func ResourceStatusAt(r Ref[ResourceStatus]) ResourceStatusRef { return ResourceStatusRef{r} }

func (r ResourceStatusRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ResourceStatusRef) Resources() Ref[[]ResourceHealth] {
	return Child[[]ResourceHealth](r.Ref, "resources")
}

// RollingUpdateDeployment is the Kubernetes API type, with every field taking a Val.
type RollingUpdateDeployment struct {
	ValOf[RollingUpdateDeployment] `json:"-"`
	MaxUnavailable                 Val[IntOrString] `json:"maxUnavailable,omitzero"`
	MaxSurge                       Val[IntOrString] `json:"maxSurge,omitzero"`
}

// RollingUpdateDeploymentRef reads a RollingUpdateDeployment through its fields.
type RollingUpdateDeploymentRef struct{ Ref[RollingUpdateDeployment] }

// RollingUpdateDeploymentAt reads r through its fields.
func RollingUpdateDeploymentAt(r Ref[RollingUpdateDeployment]) RollingUpdateDeploymentRef {
	return RollingUpdateDeploymentRef{r}
}

func (r RollingUpdateDeploymentRef) MaxUnavailable() Ref[IntOrString] {
	return Child[IntOrString](r.Ref, "maxUnavailable")
}

func (r RollingUpdateDeploymentRef) MaxSurge() Ref[IntOrString] {
	return Child[IntOrString](r.Ref, "maxSurge")
}

// SELinuxOptions is the Kubernetes API type, with every field taking a Val.
type SELinuxOptions struct {
	ValOf[SELinuxOptions] `json:"-"`
	User                  Val[string] `json:"user,omitzero"`
	Role                  Val[string] `json:"role,omitzero"`
	Type                  Val[string] `json:"type,omitzero"`
	Level                 Val[string] `json:"level,omitzero"`
}

// SELinuxOptionsRef reads a SELinuxOptions through its fields.
type SELinuxOptionsRef struct{ Ref[SELinuxOptions] }

// SELinuxOptionsAt reads r through its fields.
func SELinuxOptionsAt(r Ref[SELinuxOptions]) SELinuxOptionsRef { return SELinuxOptionsRef{r} }

func (r SELinuxOptionsRef) User() Ref[string] { return Child[string](r.Ref, "user") }

func (r SELinuxOptionsRef) Role() Ref[string] { return Child[string](r.Ref, "role") }

func (r SELinuxOptionsRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r SELinuxOptionsRef) Level() Ref[string] { return Child[string](r.Ref, "level") }

// ScaleIOVolumeSource is the Kubernetes API type, with every field taking a Val.
type ScaleIOVolumeSource struct {
	ValOf[ScaleIOVolumeSource] `json:"-"`
	Gateway                    Val[string]               `json:"gateway,omitzero"`
	System                     Val[string]               `json:"system,omitzero"`
	SecretRef                  Val[LocalObjectReference] `json:"secretRef,omitzero"`
	SslEnabled                 Val[bool]                 `json:"sslEnabled,omitzero"`
	ProtectionDomain           Val[string]               `json:"protectionDomain,omitzero"`
	StoragePool                Val[string]               `json:"storagePool,omitzero"`
	StorageMode                Val[string]               `json:"storageMode,omitzero"`
	VolumeName                 Val[string]               `json:"volumeName,omitzero"`
	FsType                     Val[string]               `json:"fsType,omitzero"`
	ReadOnly                   Val[bool]                 `json:"readOnly,omitzero"`
}

// ScaleIOVolumeSourceRef reads a ScaleIOVolumeSource through its fields.
type ScaleIOVolumeSourceRef struct{ Ref[ScaleIOVolumeSource] }

// ScaleIOVolumeSourceAt reads r through its fields.
func ScaleIOVolumeSourceAt(r Ref[ScaleIOVolumeSource]) ScaleIOVolumeSourceRef {
	return ScaleIOVolumeSourceRef{r}
}

func (r ScaleIOVolumeSourceRef) Gateway() Ref[string] { return Child[string](r.Ref, "gateway") }

func (r ScaleIOVolumeSourceRef) System() Ref[string] { return Child[string](r.Ref, "system") }

func (r ScaleIOVolumeSourceRef) SecretRef() LocalObjectReferenceRef {
	return LocalObjectReferenceAt(Child[LocalObjectReference](r.Ref, "secretRef"))
}

func (r ScaleIOVolumeSourceRef) SslEnabled() Ref[bool] { return Child[bool](r.Ref, "sslEnabled") }

func (r ScaleIOVolumeSourceRef) ProtectionDomain() Ref[string] {
	return Child[string](r.Ref, "protectionDomain")
}

func (r ScaleIOVolumeSourceRef) StoragePool() Ref[string] { return Child[string](r.Ref, "storagePool") }

func (r ScaleIOVolumeSourceRef) StorageMode() Ref[string] { return Child[string](r.Ref, "storageMode") }

func (r ScaleIOVolumeSourceRef) VolumeName() Ref[string] { return Child[string](r.Ref, "volumeName") }

func (r ScaleIOVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r ScaleIOVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

// SeccompProfile is the Kubernetes API type, with every field taking a Val.
type SeccompProfile struct {
	ValOf[SeccompProfile] `json:"-"`
	Type                  Val[string] `json:"type,omitzero"`
	LocalhostProfile      Val[string] `json:"localhostProfile,omitzero"`
}

// SeccompProfileRef reads a SeccompProfile through its fields.
type SeccompProfileRef struct{ Ref[SeccompProfile] }

// SeccompProfileAt reads r through its fields.
func SeccompProfileAt(r Ref[SeccompProfile]) SeccompProfileRef { return SeccompProfileRef{r} }

func (r SeccompProfileRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r SeccompProfileRef) LocalhostProfile() Ref[string] {
	return Child[string](r.Ref, "localhostProfile")
}

// Secret is the Kubernetes API type, with every field taking a Val.
type Secret struct {
	ValOf[Secret] `json:"-"`
	ApiVersion    Val[string]            `json:"apiVersion,omitzero"`
	Kind          Val[string]            `json:"kind,omitzero"`
	Metadata      Val[ObjectMeta]        `json:"metadata,omitzero"`
	Immutable     Val[bool]              `json:"immutable,omitzero"`
	Data          Val[map[string]string] `json:"data,omitzero"`
	StringData    Val[map[string]string] `json:"stringData,omitzero"`
	Type          Val[string]            `json:"type,omitzero"`
}

// SecretRef reads a Secret through its fields.
type SecretRef struct{ Ref[Secret] }

// SecretAt reads r through its fields.
func SecretAt(r Ref[Secret]) SecretRef { return SecretRef{r} }

func (r SecretRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r SecretRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r SecretRef) Metadata() ObjectMetaRef {
	return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata"))
}

func (r SecretRef) Immutable() Ref[bool] { return Child[bool](r.Ref, "immutable") }

func (r SecretRef) Data() Ref[map[string]string] { return Child[map[string]string](r.Ref, "data") }

func (r SecretRef) StringData() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "stringData")
}

func (r SecretRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

// SecretEnvSource is the Kubernetes API type, with every field taking a Val.
type SecretEnvSource struct {
	ValOf[SecretEnvSource] `json:"-"`
	Name                   Val[string] `json:"name,omitzero"`
	Optional               Val[bool]   `json:"optional,omitzero"`
}

// SecretEnvSourceRef reads a SecretEnvSource through its fields.
type SecretEnvSourceRef struct{ Ref[SecretEnvSource] }

// SecretEnvSourceAt reads r through its fields.
func SecretEnvSourceAt(r Ref[SecretEnvSource]) SecretEnvSourceRef { return SecretEnvSourceRef{r} }

func (r SecretEnvSourceRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r SecretEnvSourceRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

// SecretKeySelector is the Kubernetes API type, with every field taking a Val.
type SecretKeySelector struct {
	ValOf[SecretKeySelector] `json:"-"`
	Name                     Val[string] `json:"name,omitzero"`
	Key                      Val[string] `json:"key,omitzero"`
	Optional                 Val[bool]   `json:"optional,omitzero"`
}

// SecretKeySelectorRef reads a SecretKeySelector through its fields.
type SecretKeySelectorRef struct{ Ref[SecretKeySelector] }

// SecretKeySelectorAt reads r through its fields.
func SecretKeySelectorAt(r Ref[SecretKeySelector]) SecretKeySelectorRef {
	return SecretKeySelectorRef{r}
}

func (r SecretKeySelectorRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r SecretKeySelectorRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r SecretKeySelectorRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

// SecretProjection is the Kubernetes API type, with every field taking a Val.
type SecretProjection struct {
	ValOf[SecretProjection] `json:"-"`
	Name                    Val[string]      `json:"name,omitzero"`
	Items                   Val[[]KeyToPath] `json:"items,omitzero"`
	Optional                Val[bool]        `json:"optional,omitzero"`
}

// SecretProjectionRef reads a SecretProjection through its fields.
type SecretProjectionRef struct{ Ref[SecretProjection] }

// SecretProjectionAt reads r through its fields.
func SecretProjectionAt(r Ref[SecretProjection]) SecretProjectionRef { return SecretProjectionRef{r} }

func (r SecretProjectionRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r SecretProjectionRef) Items() Ref[[]KeyToPath] { return Child[[]KeyToPath](r.Ref, "items") }

func (r SecretProjectionRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

// SecretVolumeSource is the Kubernetes API type, with every field taking a Val.
type SecretVolumeSource struct {
	ValOf[SecretVolumeSource] `json:"-"`
	SecretName                Val[string]      `json:"secretName,omitzero"`
	Items                     Val[[]KeyToPath] `json:"items,omitzero"`
	DefaultMode               Val[int]         `json:"defaultMode,omitzero"`
	Optional                  Val[bool]        `json:"optional,omitzero"`
	DefaultUser               Val[int]         `json:"defaultUser,omitzero"`
}

// SecretVolumeSourceRef reads a SecretVolumeSource through its fields.
type SecretVolumeSourceRef struct{ Ref[SecretVolumeSource] }

// SecretVolumeSourceAt reads r through its fields.
func SecretVolumeSourceAt(r Ref[SecretVolumeSource]) SecretVolumeSourceRef {
	return SecretVolumeSourceRef{r}
}

func (r SecretVolumeSourceRef) SecretName() Ref[string] { return Child[string](r.Ref, "secretName") }

func (r SecretVolumeSourceRef) Items() Ref[[]KeyToPath] { return Child[[]KeyToPath](r.Ref, "items") }

func (r SecretVolumeSourceRef) DefaultMode() Ref[int] { return Child[int](r.Ref, "defaultMode") }

func (r SecretVolumeSourceRef) Optional() Ref[bool] { return Child[bool](r.Ref, "optional") }

func (r SecretVolumeSourceRef) DefaultUser() Ref[int] { return Child[int](r.Ref, "defaultUser") }

// SecurityContext is the Kubernetes API type, with every field taking a Val.
type SecurityContext struct {
	ValOf[SecurityContext]   `json:"-"`
	Capabilities             Val[Capabilities]                  `json:"capabilities,omitzero"`
	Privileged               Val[bool]                          `json:"privileged,omitzero"`
	SeLinuxOptions           Val[SELinuxOptions]                `json:"seLinuxOptions,omitzero"`
	WindowsOptions           Val[WindowsSecurityContextOptions] `json:"windowsOptions,omitzero"`
	RunAsUser                Val[int]                           `json:"runAsUser,omitzero"`
	RunAsGroup               Val[int]                           `json:"runAsGroup,omitzero"`
	RunAsNonRoot             Val[bool]                          `json:"runAsNonRoot,omitzero"`
	ReadOnlyRootFilesystem   Val[bool]                          `json:"readOnlyRootFilesystem,omitzero"`
	AllowPrivilegeEscalation Val[bool]                          `json:"allowPrivilegeEscalation,omitzero"`
	ProcMount                Val[string]                        `json:"procMount,omitzero"`
	SeccompProfile           Val[SeccompProfile]                `json:"seccompProfile,omitzero"`
	AppArmorProfile          Val[AppArmorProfile]               `json:"appArmorProfile,omitzero"`
}

// SecurityContextRef reads a SecurityContext through its fields.
type SecurityContextRef struct{ Ref[SecurityContext] }

// SecurityContextAt reads r through its fields.
func SecurityContextAt(r Ref[SecurityContext]) SecurityContextRef { return SecurityContextRef{r} }

func (r SecurityContextRef) Capabilities() CapabilitiesRef {
	return CapabilitiesAt(Child[Capabilities](r.Ref, "capabilities"))
}

func (r SecurityContextRef) Privileged() Ref[bool] { return Child[bool](r.Ref, "privileged") }

func (r SecurityContextRef) SeLinuxOptions() SELinuxOptionsRef {
	return SELinuxOptionsAt(Child[SELinuxOptions](r.Ref, "seLinuxOptions"))
}

func (r SecurityContextRef) WindowsOptions() WindowsSecurityContextOptionsRef {
	return WindowsSecurityContextOptionsAt(Child[WindowsSecurityContextOptions](r.Ref, "windowsOptions"))
}

func (r SecurityContextRef) RunAsUser() Ref[int] { return Child[int](r.Ref, "runAsUser") }

func (r SecurityContextRef) RunAsGroup() Ref[int] { return Child[int](r.Ref, "runAsGroup") }

func (r SecurityContextRef) RunAsNonRoot() Ref[bool] { return Child[bool](r.Ref, "runAsNonRoot") }

func (r SecurityContextRef) ReadOnlyRootFilesystem() Ref[bool] {
	return Child[bool](r.Ref, "readOnlyRootFilesystem")
}

func (r SecurityContextRef) AllowPrivilegeEscalation() Ref[bool] {
	return Child[bool](r.Ref, "allowPrivilegeEscalation")
}

func (r SecurityContextRef) ProcMount() Ref[string] { return Child[string](r.Ref, "procMount") }

func (r SecurityContextRef) SeccompProfile() SeccompProfileRef {
	return SeccompProfileAt(Child[SeccompProfile](r.Ref, "seccompProfile"))
}

func (r SecurityContextRef) AppArmorProfile() AppArmorProfileRef {
	return AppArmorProfileAt(Child[AppArmorProfile](r.Ref, "appArmorProfile"))
}

// Service is the Kubernetes API type, with every field taking a Val.
type Service struct {
	ValOf[Service] `json:"-"`
	ApiVersion     Val[string]        `json:"apiVersion,omitzero"`
	Kind           Val[string]        `json:"kind,omitzero"`
	Metadata       Val[ObjectMeta]    `json:"metadata,omitzero"`
	Spec           Val[ServiceSpec]   `json:"spec,omitzero"`
	Status         Val[ServiceStatus] `json:"status,omitzero"`
}

// ServiceRef reads a Service through its fields.
type ServiceRef struct{ Ref[Service] }

// ServiceAt reads r through its fields.
func ServiceAt(r Ref[Service]) ServiceRef { return ServiceRef{r} }

func (r ServiceRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r ServiceRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r ServiceRef) Metadata() ObjectMetaRef {
	return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata"))
}

func (r ServiceRef) Spec() ServiceSpecRef { return ServiceSpecAt(Child[ServiceSpec](r.Ref, "spec")) }

func (r ServiceRef) Status() ServiceStatusRef {
	return ServiceStatusAt(Child[ServiceStatus](r.Ref, "status"))
}

// ServiceAccount is the Kubernetes API type, with every field taking a Val.
type ServiceAccount struct {
	ValOf[ServiceAccount]        `json:"-"`
	ApiVersion                   Val[string]                 `json:"apiVersion,omitzero"`
	Kind                         Val[string]                 `json:"kind,omitzero"`
	Metadata                     Val[ObjectMeta]             `json:"metadata,omitzero"`
	Secrets                      Val[[]ObjectReference]      `json:"secrets,omitzero"`
	ImagePullSecrets             Val[[]LocalObjectReference] `json:"imagePullSecrets,omitzero"`
	AutomountServiceAccountToken Val[bool]                   `json:"automountServiceAccountToken,omitzero"`
}

// ServiceAccountRef reads a ServiceAccount through its fields.
type ServiceAccountRef struct{ Ref[ServiceAccount] }

// ServiceAccountAt reads r through its fields.
func ServiceAccountAt(r Ref[ServiceAccount]) ServiceAccountRef { return ServiceAccountRef{r} }

func (r ServiceAccountRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

func (r ServiceAccountRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r ServiceAccountRef) Metadata() ObjectMetaRef {
	return ObjectMetaAt(Child[ObjectMeta](r.Ref, "metadata"))
}

func (r ServiceAccountRef) Secrets() Ref[[]ObjectReference] {
	return Child[[]ObjectReference](r.Ref, "secrets")
}

func (r ServiceAccountRef) ImagePullSecrets() Ref[[]LocalObjectReference] {
	return Child[[]LocalObjectReference](r.Ref, "imagePullSecrets")
}

func (r ServiceAccountRef) AutomountServiceAccountToken() Ref[bool] {
	return Child[bool](r.Ref, "automountServiceAccountToken")
}

// ServiceAccountTokenProjection is the Kubernetes API type, with every field taking a Val.
type ServiceAccountTokenProjection struct {
	ValOf[ServiceAccountTokenProjection] `json:"-"`
	Audience                             Val[string] `json:"audience,omitzero"`
	ExpirationSeconds                    Val[int]    `json:"expirationSeconds,omitzero"`
	Path                                 Val[string] `json:"path,omitzero"`
	User                                 Val[int]    `json:"user,omitzero"`
}

// ServiceAccountTokenProjectionRef reads a ServiceAccountTokenProjection through its fields.
type ServiceAccountTokenProjectionRef struct {
	Ref[ServiceAccountTokenProjection]
}

// ServiceAccountTokenProjectionAt reads r through its fields.
func ServiceAccountTokenProjectionAt(r Ref[ServiceAccountTokenProjection]) ServiceAccountTokenProjectionRef {
	return ServiceAccountTokenProjectionRef{r}
}

func (r ServiceAccountTokenProjectionRef) Audience() Ref[string] {
	return Child[string](r.Ref, "audience")
}

func (r ServiceAccountTokenProjectionRef) ExpirationSeconds() Ref[int] {
	return Child[int](r.Ref, "expirationSeconds")
}

func (r ServiceAccountTokenProjectionRef) Path() Ref[string] { return Child[string](r.Ref, "path") }

func (r ServiceAccountTokenProjectionRef) User() Ref[int] { return Child[int](r.Ref, "user") }

// ServicePort is the Kubernetes API type, with every field taking a Val.
type ServicePort struct {
	ValOf[ServicePort] `json:"-"`
	Name               Val[string]      `json:"name,omitzero"`
	Protocol           Val[string]      `json:"protocol,omitzero"`
	AppProtocol        Val[string]      `json:"appProtocol,omitzero"`
	Port               Val[int]         `json:"port,omitzero"`
	TargetPort         Val[IntOrString] `json:"targetPort,omitzero"`
	NodePort           Val[int]         `json:"nodePort,omitzero"`
}

// ServicePortRef reads a ServicePort through its fields.
type ServicePortRef struct{ Ref[ServicePort] }

// ServicePortAt reads r through its fields.
func ServicePortAt(r Ref[ServicePort]) ServicePortRef { return ServicePortRef{r} }

func (r ServicePortRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r ServicePortRef) Protocol() Ref[string] { return Child[string](r.Ref, "protocol") }

func (r ServicePortRef) AppProtocol() Ref[string] { return Child[string](r.Ref, "appProtocol") }

func (r ServicePortRef) Port() Ref[int] { return Child[int](r.Ref, "port") }

func (r ServicePortRef) TargetPort() Ref[IntOrString] { return Child[IntOrString](r.Ref, "targetPort") }

func (r ServicePortRef) NodePort() Ref[int] { return Child[int](r.Ref, "nodePort") }

// ServiceSpec is the Kubernetes API type, with every field taking a Val.
type ServiceSpec struct {
	ValOf[ServiceSpec]            `json:"-"`
	Ports                         Val[[]ServicePort]         `json:"ports,omitzero"`
	Selector                      Val[map[string]string]     `json:"selector,omitzero"`
	ClusterIP                     Val[string]                `json:"clusterIP,omitzero"`
	ClusterIPs                    Val[[]string]              `json:"clusterIPs,omitzero"`
	Type                          Val[string]                `json:"type,omitzero"`
	ExternalIPs                   Val[[]string]              `json:"externalIPs,omitzero"`
	SessionAffinity               Val[string]                `json:"sessionAffinity,omitzero"`
	LoadBalancerIP                Val[string]                `json:"loadBalancerIP,omitzero"`
	LoadBalancerSourceRanges      Val[[]string]              `json:"loadBalancerSourceRanges,omitzero"`
	ExternalName                  Val[string]                `json:"externalName,omitzero"`
	ExternalTrafficPolicy         Val[string]                `json:"externalTrafficPolicy,omitzero"`
	HealthCheckNodePort           Val[int]                   `json:"healthCheckNodePort,omitzero"`
	PublishNotReadyAddresses      Val[bool]                  `json:"publishNotReadyAddresses,omitzero"`
	SessionAffinityConfig         Val[SessionAffinityConfig] `json:"sessionAffinityConfig,omitzero"`
	IpFamilies                    Val[[]string]              `json:"ipFamilies,omitzero"`
	IpFamilyPolicy                Val[string]                `json:"ipFamilyPolicy,omitzero"`
	AllocateLoadBalancerNodePorts Val[bool]                  `json:"allocateLoadBalancerNodePorts,omitzero"`
	LoadBalancerClass             Val[string]                `json:"loadBalancerClass,omitzero"`
	InternalTrafficPolicy         Val[string]                `json:"internalTrafficPolicy,omitzero"`
	TrafficDistribution           Val[string]                `json:"trafficDistribution,omitzero"`
}

// ServiceSpecRef reads a ServiceSpec through its fields.
type ServiceSpecRef struct{ Ref[ServiceSpec] }

// ServiceSpecAt reads r through its fields.
func ServiceSpecAt(r Ref[ServiceSpec]) ServiceSpecRef { return ServiceSpecRef{r} }

func (r ServiceSpecRef) Ports() Ref[[]ServicePort] { return Child[[]ServicePort](r.Ref, "ports") }

func (r ServiceSpecRef) Selector() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "selector")
}

func (r ServiceSpecRef) ClusterIP() Ref[string] { return Child[string](r.Ref, "clusterIP") }

func (r ServiceSpecRef) ClusterIPs() Ref[[]string] { return Child[[]string](r.Ref, "clusterIPs") }

func (r ServiceSpecRef) Type() Ref[string] { return Child[string](r.Ref, "type") }

func (r ServiceSpecRef) ExternalIPs() Ref[[]string] { return Child[[]string](r.Ref, "externalIPs") }

func (r ServiceSpecRef) SessionAffinity() Ref[string] { return Child[string](r.Ref, "sessionAffinity") }

func (r ServiceSpecRef) LoadBalancerIP() Ref[string] { return Child[string](r.Ref, "loadBalancerIP") }

func (r ServiceSpecRef) LoadBalancerSourceRanges() Ref[[]string] {
	return Child[[]string](r.Ref, "loadBalancerSourceRanges")
}

func (r ServiceSpecRef) ExternalName() Ref[string] { return Child[string](r.Ref, "externalName") }

func (r ServiceSpecRef) ExternalTrafficPolicy() Ref[string] {
	return Child[string](r.Ref, "externalTrafficPolicy")
}

func (r ServiceSpecRef) HealthCheckNodePort() Ref[int] {
	return Child[int](r.Ref, "healthCheckNodePort")
}

func (r ServiceSpecRef) PublishNotReadyAddresses() Ref[bool] {
	return Child[bool](r.Ref, "publishNotReadyAddresses")
}

func (r ServiceSpecRef) SessionAffinityConfig() SessionAffinityConfigRef {
	return SessionAffinityConfigAt(Child[SessionAffinityConfig](r.Ref, "sessionAffinityConfig"))
}

func (r ServiceSpecRef) IpFamilies() Ref[[]string] { return Child[[]string](r.Ref, "ipFamilies") }

func (r ServiceSpecRef) IpFamilyPolicy() Ref[string] { return Child[string](r.Ref, "ipFamilyPolicy") }

func (r ServiceSpecRef) AllocateLoadBalancerNodePorts() Ref[bool] {
	return Child[bool](r.Ref, "allocateLoadBalancerNodePorts")
}

func (r ServiceSpecRef) LoadBalancerClass() Ref[string] {
	return Child[string](r.Ref, "loadBalancerClass")
}

func (r ServiceSpecRef) InternalTrafficPolicy() Ref[string] {
	return Child[string](r.Ref, "internalTrafficPolicy")
}

func (r ServiceSpecRef) TrafficDistribution() Ref[string] {
	return Child[string](r.Ref, "trafficDistribution")
}

// ServiceStatus is the Kubernetes API type, with every field taking a Val.
type ServiceStatus struct {
	ValOf[ServiceStatus] `json:"-"`
	LoadBalancer         Val[LoadBalancerStatus] `json:"loadBalancer,omitzero"`
	Conditions           Val[[]Condition]        `json:"conditions,omitzero"`
}

// ServiceStatusRef reads a ServiceStatus through its fields.
type ServiceStatusRef struct{ Ref[ServiceStatus] }

// ServiceStatusAt reads r through its fields.
func ServiceStatusAt(r Ref[ServiceStatus]) ServiceStatusRef { return ServiceStatusRef{r} }

func (r ServiceStatusRef) LoadBalancer() LoadBalancerStatusRef {
	return LoadBalancerStatusAt(Child[LoadBalancerStatus](r.Ref, "loadBalancer"))
}

func (r ServiceStatusRef) Conditions() Ref[[]Condition] {
	return Child[[]Condition](r.Ref, "conditions")
}

// SessionAffinityConfig is the Kubernetes API type, with every field taking a Val.
type SessionAffinityConfig struct {
	ValOf[SessionAffinityConfig] `json:"-"`
	ClientIP                     Val[ClientIPConfig] `json:"clientIP,omitzero"`
}

// SessionAffinityConfigRef reads a SessionAffinityConfig through its fields.
type SessionAffinityConfigRef struct{ Ref[SessionAffinityConfig] }

// SessionAffinityConfigAt reads r through its fields.
func SessionAffinityConfigAt(r Ref[SessionAffinityConfig]) SessionAffinityConfigRef {
	return SessionAffinityConfigRef{r}
}

func (r SessionAffinityConfigRef) ClientIP() ClientIPConfigRef {
	return ClientIPConfigAt(Child[ClientIPConfig](r.Ref, "clientIP"))
}

// SleepAction is the Kubernetes API type, with every field taking a Val.
type SleepAction struct {
	ValOf[SleepAction] `json:"-"`
	Seconds            Val[int] `json:"seconds,omitzero"`
}

// SleepActionRef reads a SleepAction through its fields.
type SleepActionRef struct{ Ref[SleepAction] }

// SleepActionAt reads r through its fields.
func SleepActionAt(r Ref[SleepAction]) SleepActionRef { return SleepActionRef{r} }

func (r SleepActionRef) Seconds() Ref[int] { return Child[int](r.Ref, "seconds") }

// StorageOSVolumeSource is the Kubernetes API type, with every field taking a Val.
type StorageOSVolumeSource struct {
	ValOf[StorageOSVolumeSource] `json:"-"`
	VolumeName                   Val[string]               `json:"volumeName,omitzero"`
	VolumeNamespace              Val[string]               `json:"volumeNamespace,omitzero"`
	FsType                       Val[string]               `json:"fsType,omitzero"`
	ReadOnly                     Val[bool]                 `json:"readOnly,omitzero"`
	SecretRef                    Val[LocalObjectReference] `json:"secretRef,omitzero"`
}

// StorageOSVolumeSourceRef reads a StorageOSVolumeSource through its fields.
type StorageOSVolumeSourceRef struct{ Ref[StorageOSVolumeSource] }

// StorageOSVolumeSourceAt reads r through its fields.
func StorageOSVolumeSourceAt(r Ref[StorageOSVolumeSource]) StorageOSVolumeSourceRef {
	return StorageOSVolumeSourceRef{r}
}

func (r StorageOSVolumeSourceRef) VolumeName() Ref[string] { return Child[string](r.Ref, "volumeName") }

func (r StorageOSVolumeSourceRef) VolumeNamespace() Ref[string] {
	return Child[string](r.Ref, "volumeNamespace")
}

func (r StorageOSVolumeSourceRef) FsType() Ref[string] { return Child[string](r.Ref, "fsType") }

func (r StorageOSVolumeSourceRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r StorageOSVolumeSourceRef) SecretRef() LocalObjectReferenceRef {
	return LocalObjectReferenceAt(Child[LocalObjectReference](r.Ref, "secretRef"))
}

// SuccessPolicy is the Kubernetes API type, with every field taking a Val.
type SuccessPolicy struct {
	ValOf[SuccessPolicy] `json:"-"`
	Rules                Val[[]SuccessPolicyRule] `json:"rules,omitzero"`
}

// SuccessPolicyRef reads a SuccessPolicy through its fields.
type SuccessPolicyRef struct{ Ref[SuccessPolicy] }

// SuccessPolicyAt reads r through its fields.
func SuccessPolicyAt(r Ref[SuccessPolicy]) SuccessPolicyRef { return SuccessPolicyRef{r} }

func (r SuccessPolicyRef) Rules() Ref[[]SuccessPolicyRule] {
	return Child[[]SuccessPolicyRule](r.Ref, "rules")
}

// SuccessPolicyRule is the Kubernetes API type, with every field taking a Val.
type SuccessPolicyRule struct {
	ValOf[SuccessPolicyRule] `json:"-"`
	SucceededIndexes         Val[string] `json:"succeededIndexes,omitzero"`
	SucceededCount           Val[int]    `json:"succeededCount,omitzero"`
}

// SuccessPolicyRuleRef reads a SuccessPolicyRule through its fields.
type SuccessPolicyRuleRef struct{ Ref[SuccessPolicyRule] }

// SuccessPolicyRuleAt reads r through its fields.
func SuccessPolicyRuleAt(r Ref[SuccessPolicyRule]) SuccessPolicyRuleRef {
	return SuccessPolicyRuleRef{r}
}

func (r SuccessPolicyRuleRef) SucceededIndexes() Ref[string] {
	return Child[string](r.Ref, "succeededIndexes")
}

func (r SuccessPolicyRuleRef) SucceededCount() Ref[int] { return Child[int](r.Ref, "succeededCount") }

// Sysctl is the Kubernetes API type, with every field taking a Val.
type Sysctl struct {
	ValOf[Sysctl] `json:"-"`
	Name          Val[string] `json:"name,omitzero"`
	Value         Val[string] `json:"value,omitzero"`
}

// SysctlRef reads a Sysctl through its fields.
type SysctlRef struct{ Ref[Sysctl] }

// SysctlAt reads r through its fields.
func SysctlAt(r Ref[Sysctl]) SysctlRef { return SysctlRef{r} }

func (r SysctlRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r SysctlRef) Value() Ref[string] { return Child[string](r.Ref, "value") }

// TCPSocketAction is the Kubernetes API type, with every field taking a Val.
type TCPSocketAction struct {
	ValOf[TCPSocketAction] `json:"-"`
	Port                   Val[IntOrString] `json:"port,omitzero"`
	Host                   Val[string]      `json:"host,omitzero"`
}

// TCPSocketActionRef reads a TCPSocketAction through its fields.
type TCPSocketActionRef struct{ Ref[TCPSocketAction] }

// TCPSocketActionAt reads r through its fields.
func TCPSocketActionAt(r Ref[TCPSocketAction]) TCPSocketActionRef { return TCPSocketActionRef{r} }

func (r TCPSocketActionRef) Port() Ref[IntOrString] { return Child[IntOrString](r.Ref, "port") }

func (r TCPSocketActionRef) Host() Ref[string] { return Child[string](r.Ref, "host") }

// Toleration is the Kubernetes API type, with every field taking a Val.
type Toleration struct {
	ValOf[Toleration] `json:"-"`
	Key               Val[string] `json:"key,omitzero"`
	Operator          Val[string] `json:"operator,omitzero"`
	Value             Val[string] `json:"value,omitzero"`
	Effect            Val[string] `json:"effect,omitzero"`
	TolerationSeconds Val[int]    `json:"tolerationSeconds,omitzero"`
}

// TolerationRef reads a Toleration through its fields.
type TolerationRef struct{ Ref[Toleration] }

// TolerationAt reads r through its fields.
func TolerationAt(r Ref[Toleration]) TolerationRef { return TolerationRef{r} }

func (r TolerationRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

func (r TolerationRef) Operator() Ref[string] { return Child[string](r.Ref, "operator") }

func (r TolerationRef) Value() Ref[string] { return Child[string](r.Ref, "value") }

func (r TolerationRef) Effect() Ref[string] { return Child[string](r.Ref, "effect") }

func (r TolerationRef) TolerationSeconds() Ref[int] { return Child[int](r.Ref, "tolerationSeconds") }

// TopologyConstraint is the Kubernetes API type, with every field taking a Val.
type TopologyConstraint struct {
	ValOf[TopologyConstraint] `json:"-"`
	Key                       Val[string] `json:"key,omitzero"`
}

// TopologyConstraintRef reads a TopologyConstraint through its fields.
type TopologyConstraintRef struct{ Ref[TopologyConstraint] }

// TopologyConstraintAt reads r through its fields.
func TopologyConstraintAt(r Ref[TopologyConstraint]) TopologyConstraintRef {
	return TopologyConstraintRef{r}
}

func (r TopologyConstraintRef) Key() Ref[string] { return Child[string](r.Ref, "key") }

// TopologySpreadConstraint is the Kubernetes API type, with every field taking a Val.
type TopologySpreadConstraint struct {
	ValOf[TopologySpreadConstraint] `json:"-"`
	MaxSkew                         Val[int]           `json:"maxSkew,omitzero"`
	TopologyKey                     Val[string]        `json:"topologyKey,omitzero"`
	WhenUnsatisfiable               Val[string]        `json:"whenUnsatisfiable,omitzero"`
	LabelSelector                   Val[LabelSelector] `json:"labelSelector,omitzero"`
	MinDomains                      Val[int]           `json:"minDomains,omitzero"`
	NodeAffinityPolicy              Val[string]        `json:"nodeAffinityPolicy,omitzero"`
	NodeTaintsPolicy                Val[string]        `json:"nodeTaintsPolicy,omitzero"`
	MatchLabelKeys                  Val[[]string]      `json:"matchLabelKeys,omitzero"`
}

// TopologySpreadConstraintRef reads a TopologySpreadConstraint through its fields.
type TopologySpreadConstraintRef struct{ Ref[TopologySpreadConstraint] }

// TopologySpreadConstraintAt reads r through its fields.
func TopologySpreadConstraintAt(r Ref[TopologySpreadConstraint]) TopologySpreadConstraintRef {
	return TopologySpreadConstraintRef{r}
}

func (r TopologySpreadConstraintRef) MaxSkew() Ref[int] { return Child[int](r.Ref, "maxSkew") }

func (r TopologySpreadConstraintRef) TopologyKey() Ref[string] {
	return Child[string](r.Ref, "topologyKey")
}

func (r TopologySpreadConstraintRef) WhenUnsatisfiable() Ref[string] {
	return Child[string](r.Ref, "whenUnsatisfiable")
}

func (r TopologySpreadConstraintRef) LabelSelector() LabelSelectorRef {
	return LabelSelectorAt(Child[LabelSelector](r.Ref, "labelSelector"))
}

func (r TopologySpreadConstraintRef) MinDomains() Ref[int] { return Child[int](r.Ref, "minDomains") }

func (r TopologySpreadConstraintRef) NodeAffinityPolicy() Ref[string] {
	return Child[string](r.Ref, "nodeAffinityPolicy")
}

func (r TopologySpreadConstraintRef) NodeTaintsPolicy() Ref[string] {
	return Child[string](r.Ref, "nodeTaintsPolicy")
}

func (r TopologySpreadConstraintRef) MatchLabelKeys() Ref[[]string] {
	return Child[[]string](r.Ref, "matchLabelKeys")
}

// TypeMeta is the Kubernetes API type, with every field taking a Val.
type TypeMeta struct {
	ValOf[TypeMeta] `json:"-"`
	Kind            Val[string] `json:"kind,omitzero"`
	ApiVersion      Val[string] `json:"apiVersion,omitzero"`
}

// TypeMetaRef reads a TypeMeta through its fields.
type TypeMetaRef struct{ Ref[TypeMeta] }

// TypeMetaAt reads r through its fields.
func TypeMetaAt(r Ref[TypeMeta]) TypeMetaRef { return TypeMetaRef{r} }

func (r TypeMetaRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r TypeMetaRef) ApiVersion() Ref[string] { return Child[string](r.Ref, "apiVersion") }

// TypedLocalObjectReference is the Kubernetes API type, with every field taking a Val.
type TypedLocalObjectReference struct {
	ValOf[TypedLocalObjectReference] `json:"-"`
	ApiGroup                         Val[string] `json:"apiGroup,omitzero"`
	Kind                             Val[string] `json:"kind,omitzero"`
	Name                             Val[string] `json:"name,omitzero"`
}

// TypedLocalObjectReferenceRef reads a TypedLocalObjectReference through its fields.
type TypedLocalObjectReferenceRef struct{ Ref[TypedLocalObjectReference] }

// TypedLocalObjectReferenceAt reads r through its fields.
func TypedLocalObjectReferenceAt(r Ref[TypedLocalObjectReference]) TypedLocalObjectReferenceRef {
	return TypedLocalObjectReferenceRef{r}
}

func (r TypedLocalObjectReferenceRef) ApiGroup() Ref[string] { return Child[string](r.Ref, "apiGroup") }

func (r TypedLocalObjectReferenceRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r TypedLocalObjectReferenceRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

// TypedObjectReference is the Kubernetes API type, with every field taking a Val.
type TypedObjectReference struct {
	ValOf[TypedObjectReference] `json:"-"`
	ApiGroup                    Val[string] `json:"apiGroup,omitzero"`
	Kind                        Val[string] `json:"kind,omitzero"`
	Name                        Val[string] `json:"name,omitzero"`
	Namespace                   Val[string] `json:"namespace,omitzero"`
}

// TypedObjectReferenceRef reads a TypedObjectReference through its fields.
type TypedObjectReferenceRef struct{ Ref[TypedObjectReference] }

// TypedObjectReferenceAt reads r through its fields.
func TypedObjectReferenceAt(r Ref[TypedObjectReference]) TypedObjectReferenceRef {
	return TypedObjectReferenceRef{r}
}

func (r TypedObjectReferenceRef) ApiGroup() Ref[string] { return Child[string](r.Ref, "apiGroup") }

func (r TypedObjectReferenceRef) Kind() Ref[string] { return Child[string](r.Ref, "kind") }

func (r TypedObjectReferenceRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r TypedObjectReferenceRef) Namespace() Ref[string] { return Child[string](r.Ref, "namespace") }

// UncountedTerminatedPods is the Kubernetes API type, with every field taking a Val.
type UncountedTerminatedPods struct {
	ValOf[UncountedTerminatedPods] `json:"-"`
	Succeeded                      Val[[]string] `json:"succeeded,omitzero"`
	Failed                         Val[[]string] `json:"failed,omitzero"`
}

// UncountedTerminatedPodsRef reads a UncountedTerminatedPods through its fields.
type UncountedTerminatedPodsRef struct{ Ref[UncountedTerminatedPods] }

// UncountedTerminatedPodsAt reads r through its fields.
func UncountedTerminatedPodsAt(r Ref[UncountedTerminatedPods]) UncountedTerminatedPodsRef {
	return UncountedTerminatedPodsRef{r}
}

func (r UncountedTerminatedPodsRef) Succeeded() Ref[[]string] {
	return Child[[]string](r.Ref, "succeeded")
}

func (r UncountedTerminatedPodsRef) Failed() Ref[[]string] { return Child[[]string](r.Ref, "failed") }

// Volume is the Kubernetes API type, with every field taking a Val.
type Volume struct {
	ValOf[Volume]         `json:"-"`
	Name                  Val[string]                            `json:"name,omitzero"`
	HostPath              Val[HostPathVolumeSource]              `json:"hostPath,omitzero"`
	EmptyDir              Val[EmptyDirVolumeSource]              `json:"emptyDir,omitzero"`
	GcePersistentDisk     Val[GCEPersistentDiskVolumeSource]     `json:"gcePersistentDisk,omitzero"`
	AwsElasticBlockStore  Val[AWSElasticBlockStoreVolumeSource]  `json:"awsElasticBlockStore,omitzero"`
	GitRepo               Val[GitRepoVolumeSource]               `json:"gitRepo,omitzero"`
	Secret                Val[SecretVolumeSource]                `json:"secret,omitzero"`
	Nfs                   Val[NFSVolumeSource]                   `json:"nfs,omitzero"`
	Iscsi                 Val[ISCSIVolumeSource]                 `json:"iscsi,omitzero"`
	Glusterfs             Val[GlusterfsVolumeSource]             `json:"glusterfs,omitzero"`
	PersistentVolumeClaim Val[PersistentVolumeClaimVolumeSource] `json:"persistentVolumeClaim,omitzero"`
	Rbd                   Val[RBDVolumeSource]                   `json:"rbd,omitzero"`
	FlexVolume            Val[FlexVolumeSource]                  `json:"flexVolume,omitzero"`
	Cinder                Val[CinderVolumeSource]                `json:"cinder,omitzero"`
	Cephfs                Val[CephFSVolumeSource]                `json:"cephfs,omitzero"`
	Flocker               Val[FlockerVolumeSource]               `json:"flocker,omitzero"`
	DownwardAPI           Val[DownwardAPIVolumeSource]           `json:"downwardAPI,omitzero"`
	Fc                    Val[FCVolumeSource]                    `json:"fc,omitzero"`
	AzureFile             Val[AzureFileVolumeSource]             `json:"azureFile,omitzero"`
	ConfigMap             Val[ConfigMapVolumeSource]             `json:"configMap,omitzero"`
	VsphereVolume         Val[VsphereVirtualDiskVolumeSource]    `json:"vsphereVolume,omitzero"`
	Quobyte               Val[QuobyteVolumeSource]               `json:"quobyte,omitzero"`
	AzureDisk             Val[AzureDiskVolumeSource]             `json:"azureDisk,omitzero"`
	PhotonPersistentDisk  Val[PhotonPersistentDiskVolumeSource]  `json:"photonPersistentDisk,omitzero"`
	Projected             Val[ProjectedVolumeSource]             `json:"projected,omitzero"`
	PortworxVolume        Val[PortworxVolumeSource]              `json:"portworxVolume,omitzero"`
	ScaleIO               Val[ScaleIOVolumeSource]               `json:"scaleIO,omitzero"`
	Storageos             Val[StorageOSVolumeSource]             `json:"storageos,omitzero"`
	Csi                   Val[CSIVolumeSource]                   `json:"csi,omitzero"`
	Ephemeral             Val[EphemeralVolumeSource]             `json:"ephemeral,omitzero"`
	Image                 Val[ImageVolumeSource]                 `json:"image,omitzero"`
}

// VolumeRef reads a Volume through its fields.
type VolumeRef struct{ Ref[Volume] }

// VolumeAt reads r through its fields.
func VolumeAt(r Ref[Volume]) VolumeRef { return VolumeRef{r} }

func (r VolumeRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r VolumeRef) HostPath() HostPathVolumeSourceRef {
	return HostPathVolumeSourceAt(Child[HostPathVolumeSource](r.Ref, "hostPath"))
}

func (r VolumeRef) EmptyDir() EmptyDirVolumeSourceRef {
	return EmptyDirVolumeSourceAt(Child[EmptyDirVolumeSource](r.Ref, "emptyDir"))
}

func (r VolumeRef) GcePersistentDisk() GCEPersistentDiskVolumeSourceRef {
	return GCEPersistentDiskVolumeSourceAt(Child[GCEPersistentDiskVolumeSource](r.Ref, "gcePersistentDisk"))
}

func (r VolumeRef) AwsElasticBlockStore() AWSElasticBlockStoreVolumeSourceRef {
	return AWSElasticBlockStoreVolumeSourceAt(Child[AWSElasticBlockStoreVolumeSource](r.Ref, "awsElasticBlockStore"))
}

func (r VolumeRef) GitRepo() GitRepoVolumeSourceRef {
	return GitRepoVolumeSourceAt(Child[GitRepoVolumeSource](r.Ref, "gitRepo"))
}

func (r VolumeRef) Secret() SecretVolumeSourceRef {
	return SecretVolumeSourceAt(Child[SecretVolumeSource](r.Ref, "secret"))
}

func (r VolumeRef) Nfs() NFSVolumeSourceRef {
	return NFSVolumeSourceAt(Child[NFSVolumeSource](r.Ref, "nfs"))
}

func (r VolumeRef) Iscsi() ISCSIVolumeSourceRef {
	return ISCSIVolumeSourceAt(Child[ISCSIVolumeSource](r.Ref, "iscsi"))
}

func (r VolumeRef) Glusterfs() GlusterfsVolumeSourceRef {
	return GlusterfsVolumeSourceAt(Child[GlusterfsVolumeSource](r.Ref, "glusterfs"))
}

func (r VolumeRef) PersistentVolumeClaim() PersistentVolumeClaimVolumeSourceRef {
	return PersistentVolumeClaimVolumeSourceAt(Child[PersistentVolumeClaimVolumeSource](r.Ref, "persistentVolumeClaim"))
}

func (r VolumeRef) Rbd() RBDVolumeSourceRef {
	return RBDVolumeSourceAt(Child[RBDVolumeSource](r.Ref, "rbd"))
}

func (r VolumeRef) FlexVolume() FlexVolumeSourceRef {
	return FlexVolumeSourceAt(Child[FlexVolumeSource](r.Ref, "flexVolume"))
}

func (r VolumeRef) Cinder() CinderVolumeSourceRef {
	return CinderVolumeSourceAt(Child[CinderVolumeSource](r.Ref, "cinder"))
}

func (r VolumeRef) Cephfs() CephFSVolumeSourceRef {
	return CephFSVolumeSourceAt(Child[CephFSVolumeSource](r.Ref, "cephfs"))
}

func (r VolumeRef) Flocker() FlockerVolumeSourceRef {
	return FlockerVolumeSourceAt(Child[FlockerVolumeSource](r.Ref, "flocker"))
}

func (r VolumeRef) DownwardAPI() DownwardAPIVolumeSourceRef {
	return DownwardAPIVolumeSourceAt(Child[DownwardAPIVolumeSource](r.Ref, "downwardAPI"))
}

func (r VolumeRef) Fc() FCVolumeSourceRef {
	return FCVolumeSourceAt(Child[FCVolumeSource](r.Ref, "fc"))
}

func (r VolumeRef) AzureFile() AzureFileVolumeSourceRef {
	return AzureFileVolumeSourceAt(Child[AzureFileVolumeSource](r.Ref, "azureFile"))
}

func (r VolumeRef) ConfigMap() ConfigMapVolumeSourceRef {
	return ConfigMapVolumeSourceAt(Child[ConfigMapVolumeSource](r.Ref, "configMap"))
}

func (r VolumeRef) VsphereVolume() VsphereVirtualDiskVolumeSourceRef {
	return VsphereVirtualDiskVolumeSourceAt(Child[VsphereVirtualDiskVolumeSource](r.Ref, "vsphereVolume"))
}

func (r VolumeRef) Quobyte() QuobyteVolumeSourceRef {
	return QuobyteVolumeSourceAt(Child[QuobyteVolumeSource](r.Ref, "quobyte"))
}

func (r VolumeRef) AzureDisk() AzureDiskVolumeSourceRef {
	return AzureDiskVolumeSourceAt(Child[AzureDiskVolumeSource](r.Ref, "azureDisk"))
}

func (r VolumeRef) PhotonPersistentDisk() PhotonPersistentDiskVolumeSourceRef {
	return PhotonPersistentDiskVolumeSourceAt(Child[PhotonPersistentDiskVolumeSource](r.Ref, "photonPersistentDisk"))
}

func (r VolumeRef) Projected() ProjectedVolumeSourceRef {
	return ProjectedVolumeSourceAt(Child[ProjectedVolumeSource](r.Ref, "projected"))
}

func (r VolumeRef) PortworxVolume() PortworxVolumeSourceRef {
	return PortworxVolumeSourceAt(Child[PortworxVolumeSource](r.Ref, "portworxVolume"))
}

func (r VolumeRef) ScaleIO() ScaleIOVolumeSourceRef {
	return ScaleIOVolumeSourceAt(Child[ScaleIOVolumeSource](r.Ref, "scaleIO"))
}

func (r VolumeRef) Storageos() StorageOSVolumeSourceRef {
	return StorageOSVolumeSourceAt(Child[StorageOSVolumeSource](r.Ref, "storageos"))
}

func (r VolumeRef) Csi() CSIVolumeSourceRef {
	return CSIVolumeSourceAt(Child[CSIVolumeSource](r.Ref, "csi"))
}

func (r VolumeRef) Ephemeral() EphemeralVolumeSourceRef {
	return EphemeralVolumeSourceAt(Child[EphemeralVolumeSource](r.Ref, "ephemeral"))
}

func (r VolumeRef) Image() ImageVolumeSourceRef {
	return ImageVolumeSourceAt(Child[ImageVolumeSource](r.Ref, "image"))
}

// VolumeDevice is the Kubernetes API type, with every field taking a Val.
type VolumeDevice struct {
	ValOf[VolumeDevice] `json:"-"`
	Name                Val[string] `json:"name,omitzero"`
	DevicePath          Val[string] `json:"devicePath,omitzero"`
}

// VolumeDeviceRef reads a VolumeDevice through its fields.
type VolumeDeviceRef struct{ Ref[VolumeDevice] }

// VolumeDeviceAt reads r through its fields.
func VolumeDeviceAt(r Ref[VolumeDevice]) VolumeDeviceRef { return VolumeDeviceRef{r} }

func (r VolumeDeviceRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r VolumeDeviceRef) DevicePath() Ref[string] { return Child[string](r.Ref, "devicePath") }

// VolumeHealthCondition is the Kubernetes API type, with every field taking a Val.
type VolumeHealthCondition struct {
	ValOf[VolumeHealthCondition] `json:"-"`
	Status                       Val[string] `json:"status,omitzero"`
	Reason                       Val[string] `json:"reason,omitzero"`
	Message                      Val[string] `json:"message,omitzero"`
}

// VolumeHealthConditionRef reads a VolumeHealthCondition through its fields.
type VolumeHealthConditionRef struct{ Ref[VolumeHealthCondition] }

// VolumeHealthConditionAt reads r through its fields.
func VolumeHealthConditionAt(r Ref[VolumeHealthCondition]) VolumeHealthConditionRef {
	return VolumeHealthConditionRef{r}
}

func (r VolumeHealthConditionRef) Status() Ref[string] { return Child[string](r.Ref, "status") }

func (r VolumeHealthConditionRef) Reason() Ref[string] { return Child[string](r.Ref, "reason") }

func (r VolumeHealthConditionRef) Message() Ref[string] { return Child[string](r.Ref, "message") }

// VolumeMount is the Kubernetes API type, with every field taking a Val.
type VolumeMount struct {
	ValOf[VolumeMount] `json:"-"`
	Name               Val[string]   `json:"name,omitzero"`
	ReadOnly           Val[bool]     `json:"readOnly,omitzero"`
	RecursiveReadOnly  Val[string]   `json:"recursiveReadOnly,omitzero"`
	MountPath          Val[string]   `json:"mountPath,omitzero"`
	SubPath            Val[string]   `json:"subPath,omitzero"`
	MountPropagation   Val[string]   `json:"mountPropagation,omitzero"`
	SubPathExpr        Val[string]   `json:"subPathExpr,omitzero"`
	BindMountOptions   Val[[]string] `json:"bindMountOptions,omitzero"`
}

// VolumeMountRef reads a VolumeMount through its fields.
type VolumeMountRef struct{ Ref[VolumeMount] }

// VolumeMountAt reads r through its fields.
func VolumeMountAt(r Ref[VolumeMount]) VolumeMountRef { return VolumeMountRef{r} }

func (r VolumeMountRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r VolumeMountRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r VolumeMountRef) RecursiveReadOnly() Ref[string] {
	return Child[string](r.Ref, "recursiveReadOnly")
}

func (r VolumeMountRef) MountPath() Ref[string] { return Child[string](r.Ref, "mountPath") }

func (r VolumeMountRef) SubPath() Ref[string] { return Child[string](r.Ref, "subPath") }

func (r VolumeMountRef) MountPropagation() Ref[string] {
	return Child[string](r.Ref, "mountPropagation")
}

func (r VolumeMountRef) SubPathExpr() Ref[string] { return Child[string](r.Ref, "subPathExpr") }

func (r VolumeMountRef) BindMountOptions() Ref[[]string] {
	return Child[[]string](r.Ref, "bindMountOptions")
}

// VolumeMountStatus is the Kubernetes API type, with every field taking a Val.
type VolumeMountStatus struct {
	ValOf[VolumeMountStatus] `json:"-"`
	Name                     Val[string]       `json:"name,omitzero"`
	MountPath                Val[string]       `json:"mountPath,omitzero"`
	ReadOnly                 Val[bool]         `json:"readOnly,omitzero"`
	RecursiveReadOnly        Val[string]       `json:"recursiveReadOnly,omitzero"`
	VolumeStatus             Val[VolumeStatus] `json:"volumeStatus,omitzero"`
}

// VolumeMountStatusRef reads a VolumeMountStatus through its fields.
type VolumeMountStatusRef struct{ Ref[VolumeMountStatus] }

// VolumeMountStatusAt reads r through its fields.
func VolumeMountStatusAt(r Ref[VolumeMountStatus]) VolumeMountStatusRef {
	return VolumeMountStatusRef{r}
}

func (r VolumeMountStatusRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r VolumeMountStatusRef) MountPath() Ref[string] { return Child[string](r.Ref, "mountPath") }

func (r VolumeMountStatusRef) ReadOnly() Ref[bool] { return Child[bool](r.Ref, "readOnly") }

func (r VolumeMountStatusRef) RecursiveReadOnly() Ref[string] {
	return Child[string](r.Ref, "recursiveReadOnly")
}

func (r VolumeMountStatusRef) VolumeStatus() VolumeStatusRef {
	return VolumeStatusAt(Child[VolumeStatus](r.Ref, "volumeStatus"))
}

// VolumeProjection is the Kubernetes API type, with every field taking a Val.
type VolumeProjection struct {
	ValOf[VolumeProjection] `json:"-"`
	Secret                  Val[SecretProjection]              `json:"secret,omitzero"`
	DownwardAPI             Val[DownwardAPIProjection]         `json:"downwardAPI,omitzero"`
	ConfigMap               Val[ConfigMapProjection]           `json:"configMap,omitzero"`
	ServiceAccountToken     Val[ServiceAccountTokenProjection] `json:"serviceAccountToken,omitzero"`
	ClusterTrustBundle      Val[ClusterTrustBundleProjection]  `json:"clusterTrustBundle,omitzero"`
	PodCertificate          Val[PodCertificateProjection]      `json:"podCertificate,omitzero"`
}

// VolumeProjectionRef reads a VolumeProjection through its fields.
type VolumeProjectionRef struct{ Ref[VolumeProjection] }

// VolumeProjectionAt reads r through its fields.
func VolumeProjectionAt(r Ref[VolumeProjection]) VolumeProjectionRef { return VolumeProjectionRef{r} }

func (r VolumeProjectionRef) Secret() SecretProjectionRef {
	return SecretProjectionAt(Child[SecretProjection](r.Ref, "secret"))
}

func (r VolumeProjectionRef) DownwardAPI() DownwardAPIProjectionRef {
	return DownwardAPIProjectionAt(Child[DownwardAPIProjection](r.Ref, "downwardAPI"))
}

func (r VolumeProjectionRef) ConfigMap() ConfigMapProjectionRef {
	return ConfigMapProjectionAt(Child[ConfigMapProjection](r.Ref, "configMap"))
}

func (r VolumeProjectionRef) ServiceAccountToken() ServiceAccountTokenProjectionRef {
	return ServiceAccountTokenProjectionAt(Child[ServiceAccountTokenProjection](r.Ref, "serviceAccountToken"))
}

func (r VolumeProjectionRef) ClusterTrustBundle() ClusterTrustBundleProjectionRef {
	return ClusterTrustBundleProjectionAt(Child[ClusterTrustBundleProjection](r.Ref, "clusterTrustBundle"))
}

func (r VolumeProjectionRef) PodCertificate() PodCertificateProjectionRef {
	return PodCertificateProjectionAt(Child[PodCertificateProjection](r.Ref, "podCertificate"))
}

// VolumeResourceRequirements is the Kubernetes API type, with every field taking a Val.
type VolumeResourceRequirements struct {
	ValOf[VolumeResourceRequirements] `json:"-"`
	Limits                            Val[map[string]string] `json:"limits,omitzero"`
	Requests                          Val[map[string]string] `json:"requests,omitzero"`
}

// VolumeResourceRequirementsRef reads a VolumeResourceRequirements through its fields.
type VolumeResourceRequirementsRef struct {
	Ref[VolumeResourceRequirements]
}

// VolumeResourceRequirementsAt reads r through its fields.
func VolumeResourceRequirementsAt(r Ref[VolumeResourceRequirements]) VolumeResourceRequirementsRef {
	return VolumeResourceRequirementsRef{r}
}

func (r VolumeResourceRequirementsRef) Limits() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "limits")
}

func (r VolumeResourceRequirementsRef) Requests() Ref[map[string]string] {
	return Child[map[string]string](r.Ref, "requests")
}

// VolumeSource is the Kubernetes API type, with every field taking a Val.
type VolumeSource struct {
	ValOf[VolumeSource]   `json:"-"`
	HostPath              Val[HostPathVolumeSource]              `json:"hostPath,omitzero"`
	EmptyDir              Val[EmptyDirVolumeSource]              `json:"emptyDir,omitzero"`
	GcePersistentDisk     Val[GCEPersistentDiskVolumeSource]     `json:"gcePersistentDisk,omitzero"`
	AwsElasticBlockStore  Val[AWSElasticBlockStoreVolumeSource]  `json:"awsElasticBlockStore,omitzero"`
	GitRepo               Val[GitRepoVolumeSource]               `json:"gitRepo,omitzero"`
	Secret                Val[SecretVolumeSource]                `json:"secret,omitzero"`
	Nfs                   Val[NFSVolumeSource]                   `json:"nfs,omitzero"`
	Iscsi                 Val[ISCSIVolumeSource]                 `json:"iscsi,omitzero"`
	Glusterfs             Val[GlusterfsVolumeSource]             `json:"glusterfs,omitzero"`
	PersistentVolumeClaim Val[PersistentVolumeClaimVolumeSource] `json:"persistentVolumeClaim,omitzero"`
	Rbd                   Val[RBDVolumeSource]                   `json:"rbd,omitzero"`
	FlexVolume            Val[FlexVolumeSource]                  `json:"flexVolume,omitzero"`
	Cinder                Val[CinderVolumeSource]                `json:"cinder,omitzero"`
	Cephfs                Val[CephFSVolumeSource]                `json:"cephfs,omitzero"`
	Flocker               Val[FlockerVolumeSource]               `json:"flocker,omitzero"`
	DownwardAPI           Val[DownwardAPIVolumeSource]           `json:"downwardAPI,omitzero"`
	Fc                    Val[FCVolumeSource]                    `json:"fc,omitzero"`
	AzureFile             Val[AzureFileVolumeSource]             `json:"azureFile,omitzero"`
	ConfigMap             Val[ConfigMapVolumeSource]             `json:"configMap,omitzero"`
	VsphereVolume         Val[VsphereVirtualDiskVolumeSource]    `json:"vsphereVolume,omitzero"`
	Quobyte               Val[QuobyteVolumeSource]               `json:"quobyte,omitzero"`
	AzureDisk             Val[AzureDiskVolumeSource]             `json:"azureDisk,omitzero"`
	PhotonPersistentDisk  Val[PhotonPersistentDiskVolumeSource]  `json:"photonPersistentDisk,omitzero"`
	Projected             Val[ProjectedVolumeSource]             `json:"projected,omitzero"`
	PortworxVolume        Val[PortworxVolumeSource]              `json:"portworxVolume,omitzero"`
	ScaleIO               Val[ScaleIOVolumeSource]               `json:"scaleIO,omitzero"`
	Storageos             Val[StorageOSVolumeSource]             `json:"storageos,omitzero"`
	Csi                   Val[CSIVolumeSource]                   `json:"csi,omitzero"`
	Ephemeral             Val[EphemeralVolumeSource]             `json:"ephemeral,omitzero"`
	Image                 Val[ImageVolumeSource]                 `json:"image,omitzero"`
}

// VolumeSourceRef reads a VolumeSource through its fields.
type VolumeSourceRef struct{ Ref[VolumeSource] }

// VolumeSourceAt reads r through its fields.
func VolumeSourceAt(r Ref[VolumeSource]) VolumeSourceRef { return VolumeSourceRef{r} }

func (r VolumeSourceRef) HostPath() HostPathVolumeSourceRef {
	return HostPathVolumeSourceAt(Child[HostPathVolumeSource](r.Ref, "hostPath"))
}

func (r VolumeSourceRef) EmptyDir() EmptyDirVolumeSourceRef {
	return EmptyDirVolumeSourceAt(Child[EmptyDirVolumeSource](r.Ref, "emptyDir"))
}

func (r VolumeSourceRef) GcePersistentDisk() GCEPersistentDiskVolumeSourceRef {
	return GCEPersistentDiskVolumeSourceAt(Child[GCEPersistentDiskVolumeSource](r.Ref, "gcePersistentDisk"))
}

func (r VolumeSourceRef) AwsElasticBlockStore() AWSElasticBlockStoreVolumeSourceRef {
	return AWSElasticBlockStoreVolumeSourceAt(Child[AWSElasticBlockStoreVolumeSource](r.Ref, "awsElasticBlockStore"))
}

func (r VolumeSourceRef) GitRepo() GitRepoVolumeSourceRef {
	return GitRepoVolumeSourceAt(Child[GitRepoVolumeSource](r.Ref, "gitRepo"))
}

func (r VolumeSourceRef) Secret() SecretVolumeSourceRef {
	return SecretVolumeSourceAt(Child[SecretVolumeSource](r.Ref, "secret"))
}

func (r VolumeSourceRef) Nfs() NFSVolumeSourceRef {
	return NFSVolumeSourceAt(Child[NFSVolumeSource](r.Ref, "nfs"))
}

func (r VolumeSourceRef) Iscsi() ISCSIVolumeSourceRef {
	return ISCSIVolumeSourceAt(Child[ISCSIVolumeSource](r.Ref, "iscsi"))
}

func (r VolumeSourceRef) Glusterfs() GlusterfsVolumeSourceRef {
	return GlusterfsVolumeSourceAt(Child[GlusterfsVolumeSource](r.Ref, "glusterfs"))
}

func (r VolumeSourceRef) PersistentVolumeClaim() PersistentVolumeClaimVolumeSourceRef {
	return PersistentVolumeClaimVolumeSourceAt(Child[PersistentVolumeClaimVolumeSource](r.Ref, "persistentVolumeClaim"))
}

func (r VolumeSourceRef) Rbd() RBDVolumeSourceRef {
	return RBDVolumeSourceAt(Child[RBDVolumeSource](r.Ref, "rbd"))
}

func (r VolumeSourceRef) FlexVolume() FlexVolumeSourceRef {
	return FlexVolumeSourceAt(Child[FlexVolumeSource](r.Ref, "flexVolume"))
}

func (r VolumeSourceRef) Cinder() CinderVolumeSourceRef {
	return CinderVolumeSourceAt(Child[CinderVolumeSource](r.Ref, "cinder"))
}

func (r VolumeSourceRef) Cephfs() CephFSVolumeSourceRef {
	return CephFSVolumeSourceAt(Child[CephFSVolumeSource](r.Ref, "cephfs"))
}

func (r VolumeSourceRef) Flocker() FlockerVolumeSourceRef {
	return FlockerVolumeSourceAt(Child[FlockerVolumeSource](r.Ref, "flocker"))
}

func (r VolumeSourceRef) DownwardAPI() DownwardAPIVolumeSourceRef {
	return DownwardAPIVolumeSourceAt(Child[DownwardAPIVolumeSource](r.Ref, "downwardAPI"))
}

func (r VolumeSourceRef) Fc() FCVolumeSourceRef {
	return FCVolumeSourceAt(Child[FCVolumeSource](r.Ref, "fc"))
}

func (r VolumeSourceRef) AzureFile() AzureFileVolumeSourceRef {
	return AzureFileVolumeSourceAt(Child[AzureFileVolumeSource](r.Ref, "azureFile"))
}

func (r VolumeSourceRef) ConfigMap() ConfigMapVolumeSourceRef {
	return ConfigMapVolumeSourceAt(Child[ConfigMapVolumeSource](r.Ref, "configMap"))
}

func (r VolumeSourceRef) VsphereVolume() VsphereVirtualDiskVolumeSourceRef {
	return VsphereVirtualDiskVolumeSourceAt(Child[VsphereVirtualDiskVolumeSource](r.Ref, "vsphereVolume"))
}

func (r VolumeSourceRef) Quobyte() QuobyteVolumeSourceRef {
	return QuobyteVolumeSourceAt(Child[QuobyteVolumeSource](r.Ref, "quobyte"))
}

func (r VolumeSourceRef) AzureDisk() AzureDiskVolumeSourceRef {
	return AzureDiskVolumeSourceAt(Child[AzureDiskVolumeSource](r.Ref, "azureDisk"))
}

func (r VolumeSourceRef) PhotonPersistentDisk() PhotonPersistentDiskVolumeSourceRef {
	return PhotonPersistentDiskVolumeSourceAt(Child[PhotonPersistentDiskVolumeSource](r.Ref, "photonPersistentDisk"))
}

func (r VolumeSourceRef) Projected() ProjectedVolumeSourceRef {
	return ProjectedVolumeSourceAt(Child[ProjectedVolumeSource](r.Ref, "projected"))
}

func (r VolumeSourceRef) PortworxVolume() PortworxVolumeSourceRef {
	return PortworxVolumeSourceAt(Child[PortworxVolumeSource](r.Ref, "portworxVolume"))
}

func (r VolumeSourceRef) ScaleIO() ScaleIOVolumeSourceRef {
	return ScaleIOVolumeSourceAt(Child[ScaleIOVolumeSource](r.Ref, "scaleIO"))
}

func (r VolumeSourceRef) Storageos() StorageOSVolumeSourceRef {
	return StorageOSVolumeSourceAt(Child[StorageOSVolumeSource](r.Ref, "storageos"))
}

func (r VolumeSourceRef) Csi() CSIVolumeSourceRef {
	return CSIVolumeSourceAt(Child[CSIVolumeSource](r.Ref, "csi"))
}

func (r VolumeSourceRef) Ephemeral() EphemeralVolumeSourceRef {
	return EphemeralVolumeSourceAt(Child[EphemeralVolumeSource](r.Ref, "ephemeral"))
}

func (r VolumeSourceRef) Image() ImageVolumeSourceRef {
	return ImageVolumeSourceAt(Child[ImageVolumeSource](r.Ref, "image"))
}

// VolumeStatus is the Kubernetes API type, with every field taking a Val.
type VolumeStatus struct {
	ValOf[VolumeStatus] `json:"-"`
	Image               Val[ImageVolumeStatus] `json:"image,omitzero"`
}

// VolumeStatusRef reads a VolumeStatus through its fields.
type VolumeStatusRef struct{ Ref[VolumeStatus] }

// VolumeStatusAt reads r through its fields.
func VolumeStatusAt(r Ref[VolumeStatus]) VolumeStatusRef { return VolumeStatusRef{r} }

func (r VolumeStatusRef) Image() ImageVolumeStatusRef {
	return ImageVolumeStatusAt(Child[ImageVolumeStatus](r.Ref, "image"))
}

// VsphereVirtualDiskVolumeSource is the Kubernetes API type, with every field taking a Val.
type VsphereVirtualDiskVolumeSource struct {
	ValOf[VsphereVirtualDiskVolumeSource] `json:"-"`
	VolumePath                            Val[string] `json:"volumePath,omitzero"`
	FsType                                Val[string] `json:"fsType,omitzero"`
	StoragePolicyName                     Val[string] `json:"storagePolicyName,omitzero"`
	StoragePolicyID                       Val[string] `json:"storagePolicyID,omitzero"`
}

// VsphereVirtualDiskVolumeSourceRef reads a VsphereVirtualDiskVolumeSource through its fields.
type VsphereVirtualDiskVolumeSourceRef struct {
	Ref[VsphereVirtualDiskVolumeSource]
}

// VsphereVirtualDiskVolumeSourceAt reads r through its fields.
func VsphereVirtualDiskVolumeSourceAt(r Ref[VsphereVirtualDiskVolumeSource]) VsphereVirtualDiskVolumeSourceRef {
	return VsphereVirtualDiskVolumeSourceRef{r}
}

func (r VsphereVirtualDiskVolumeSourceRef) VolumePath() Ref[string] {
	return Child[string](r.Ref, "volumePath")
}

func (r VsphereVirtualDiskVolumeSourceRef) FsType() Ref[string] {
	return Child[string](r.Ref, "fsType")
}

func (r VsphereVirtualDiskVolumeSourceRef) StoragePolicyName() Ref[string] {
	return Child[string](r.Ref, "storagePolicyName")
}

func (r VsphereVirtualDiskVolumeSourceRef) StoragePolicyID() Ref[string] {
	return Child[string](r.Ref, "storagePolicyID")
}

// WeightedPodAffinityTerm is the Kubernetes API type, with every field taking a Val.
type WeightedPodAffinityTerm struct {
	ValOf[WeightedPodAffinityTerm] `json:"-"`
	Weight                         Val[int]             `json:"weight,omitzero"`
	PodAffinityTerm                Val[PodAffinityTerm] `json:"podAffinityTerm,omitzero"`
}

// WeightedPodAffinityTermRef reads a WeightedPodAffinityTerm through its fields.
type WeightedPodAffinityTermRef struct{ Ref[WeightedPodAffinityTerm] }

// WeightedPodAffinityTermAt reads r through its fields.
func WeightedPodAffinityTermAt(r Ref[WeightedPodAffinityTerm]) WeightedPodAffinityTermRef {
	return WeightedPodAffinityTermRef{r}
}

func (r WeightedPodAffinityTermRef) Weight() Ref[int] { return Child[int](r.Ref, "weight") }

func (r WeightedPodAffinityTermRef) PodAffinityTerm() PodAffinityTermRef {
	return PodAffinityTermAt(Child[PodAffinityTerm](r.Ref, "podAffinityTerm"))
}

// WindowsSecurityContextOptions is the Kubernetes API type, with every field taking a Val.
type WindowsSecurityContextOptions struct {
	ValOf[WindowsSecurityContextOptions] `json:"-"`
	GmsaCredentialSpecName               Val[string] `json:"gmsaCredentialSpecName,omitzero"`
	GmsaCredentialSpec                   Val[string] `json:"gmsaCredentialSpec,omitzero"`
	RunAsUserName                        Val[string] `json:"runAsUserName,omitzero"`
	HostProcess                          Val[bool]   `json:"hostProcess,omitzero"`
}

// WindowsSecurityContextOptionsRef reads a WindowsSecurityContextOptions through its fields.
type WindowsSecurityContextOptionsRef struct {
	Ref[WindowsSecurityContextOptions]
}

// WindowsSecurityContextOptionsAt reads r through its fields.
func WindowsSecurityContextOptionsAt(r Ref[WindowsSecurityContextOptions]) WindowsSecurityContextOptionsRef {
	return WindowsSecurityContextOptionsRef{r}
}

func (r WindowsSecurityContextOptionsRef) GmsaCredentialSpecName() Ref[string] {
	return Child[string](r.Ref, "gmsaCredentialSpecName")
}

func (r WindowsSecurityContextOptionsRef) GmsaCredentialSpec() Ref[string] {
	return Child[string](r.Ref, "gmsaCredentialSpec")
}

func (r WindowsSecurityContextOptionsRef) RunAsUserName() Ref[string] {
	return Child[string](r.Ref, "runAsUserName")
}

func (r WindowsSecurityContextOptionsRef) HostProcess() Ref[bool] {
	return Child[bool](r.Ref, "hostProcess")
}

// WorkloadPodGroupAllDisruptionMode is the Kubernetes API type, with every field taking a Val.
type WorkloadPodGroupAllDisruptionMode struct {
	ValOf[WorkloadPodGroupAllDisruptionMode] `json:"-"`
}

// WorkloadPodGroupAllDisruptionModeRef reads a WorkloadPodGroupAllDisruptionMode through its fields.
type WorkloadPodGroupAllDisruptionModeRef struct {
	Ref[WorkloadPodGroupAllDisruptionMode]
}

// WorkloadPodGroupAllDisruptionModeAt reads r through its fields.
func WorkloadPodGroupAllDisruptionModeAt(r Ref[WorkloadPodGroupAllDisruptionMode]) WorkloadPodGroupAllDisruptionModeRef {
	return WorkloadPodGroupAllDisruptionModeRef{r}
}

// WorkloadPodGroupBasicSchedulingPolicy is the Kubernetes API type, with every field taking a Val.
type WorkloadPodGroupBasicSchedulingPolicy struct {
	ValOf[WorkloadPodGroupBasicSchedulingPolicy] `json:"-"`
}

// WorkloadPodGroupBasicSchedulingPolicyRef reads a WorkloadPodGroupBasicSchedulingPolicy through its fields.
type WorkloadPodGroupBasicSchedulingPolicyRef struct {
	Ref[WorkloadPodGroupBasicSchedulingPolicy]
}

// WorkloadPodGroupBasicSchedulingPolicyAt reads r through its fields.
func WorkloadPodGroupBasicSchedulingPolicyAt(r Ref[WorkloadPodGroupBasicSchedulingPolicy]) WorkloadPodGroupBasicSchedulingPolicyRef {
	return WorkloadPodGroupBasicSchedulingPolicyRef{r}
}

// WorkloadPodGroupDisruptionMode is the Kubernetes API type, with every field taking a Val.
type WorkloadPodGroupDisruptionMode struct {
	ValOf[WorkloadPodGroupDisruptionMode] `json:"-"`
	Single                                Val[WorkloadPodGroupSingleDisruptionMode] `json:"single,omitzero"`
	All                                   Val[WorkloadPodGroupAllDisruptionMode]    `json:"all,omitzero"`
}

// WorkloadPodGroupDisruptionModeRef reads a WorkloadPodGroupDisruptionMode through its fields.
type WorkloadPodGroupDisruptionModeRef struct {
	Ref[WorkloadPodGroupDisruptionMode]
}

// WorkloadPodGroupDisruptionModeAt reads r through its fields.
func WorkloadPodGroupDisruptionModeAt(r Ref[WorkloadPodGroupDisruptionMode]) WorkloadPodGroupDisruptionModeRef {
	return WorkloadPodGroupDisruptionModeRef{r}
}

func (r WorkloadPodGroupDisruptionModeRef) Single() WorkloadPodGroupSingleDisruptionModeRef {
	return WorkloadPodGroupSingleDisruptionModeAt(Child[WorkloadPodGroupSingleDisruptionMode](r.Ref, "single"))
}

func (r WorkloadPodGroupDisruptionModeRef) All() WorkloadPodGroupAllDisruptionModeRef {
	return WorkloadPodGroupAllDisruptionModeAt(Child[WorkloadPodGroupAllDisruptionMode](r.Ref, "all"))
}

// WorkloadPodGroupGangSchedulingPolicy is the Kubernetes API type, with every field taking a Val.
type WorkloadPodGroupGangSchedulingPolicy struct {
	ValOf[WorkloadPodGroupGangSchedulingPolicy] `json:"-"`
	MinCount                                    Val[int] `json:"minCount,omitzero"`
}

// WorkloadPodGroupGangSchedulingPolicyRef reads a WorkloadPodGroupGangSchedulingPolicy through its fields.
type WorkloadPodGroupGangSchedulingPolicyRef struct {
	Ref[WorkloadPodGroupGangSchedulingPolicy]
}

// WorkloadPodGroupGangSchedulingPolicyAt reads r through its fields.
func WorkloadPodGroupGangSchedulingPolicyAt(r Ref[WorkloadPodGroupGangSchedulingPolicy]) WorkloadPodGroupGangSchedulingPolicyRef {
	return WorkloadPodGroupGangSchedulingPolicyRef{r}
}

func (r WorkloadPodGroupGangSchedulingPolicyRef) MinCount() Ref[int] {
	return Child[int](r.Ref, "minCount")
}

// WorkloadPodGroupResourceClaim is the Kubernetes API type, with every field taking a Val.
type WorkloadPodGroupResourceClaim struct {
	ValOf[WorkloadPodGroupResourceClaim] `json:"-"`
	Name                                 Val[string] `json:"name,omitzero"`
	ResourceClaimName                    Val[string] `json:"resourceClaimName,omitzero"`
	ResourceClaimTemplateName            Val[string] `json:"resourceClaimTemplateName,omitzero"`
}

// WorkloadPodGroupResourceClaimRef reads a WorkloadPodGroupResourceClaim through its fields.
type WorkloadPodGroupResourceClaimRef struct {
	Ref[WorkloadPodGroupResourceClaim]
}

// WorkloadPodGroupResourceClaimAt reads r through its fields.
func WorkloadPodGroupResourceClaimAt(r Ref[WorkloadPodGroupResourceClaim]) WorkloadPodGroupResourceClaimRef {
	return WorkloadPodGroupResourceClaimRef{r}
}

func (r WorkloadPodGroupResourceClaimRef) Name() Ref[string] { return Child[string](r.Ref, "name") }

func (r WorkloadPodGroupResourceClaimRef) ResourceClaimName() Ref[string] {
	return Child[string](r.Ref, "resourceClaimName")
}

func (r WorkloadPodGroupResourceClaimRef) ResourceClaimTemplateName() Ref[string] {
	return Child[string](r.Ref, "resourceClaimTemplateName")
}

// WorkloadPodGroupSchedulingConstraints is the Kubernetes API type, with every field taking a Val.
type WorkloadPodGroupSchedulingConstraints struct {
	ValOf[WorkloadPodGroupSchedulingConstraints] `json:"-"`
	Topology                                     Val[[]TopologyConstraint] `json:"topology,omitzero"`
}

// WorkloadPodGroupSchedulingConstraintsRef reads a WorkloadPodGroupSchedulingConstraints through its fields.
type WorkloadPodGroupSchedulingConstraintsRef struct {
	Ref[WorkloadPodGroupSchedulingConstraints]
}

// WorkloadPodGroupSchedulingConstraintsAt reads r through its fields.
func WorkloadPodGroupSchedulingConstraintsAt(r Ref[WorkloadPodGroupSchedulingConstraints]) WorkloadPodGroupSchedulingConstraintsRef {
	return WorkloadPodGroupSchedulingConstraintsRef{r}
}

func (r WorkloadPodGroupSchedulingConstraintsRef) Topology() Ref[[]TopologyConstraint] {
	return Child[[]TopologyConstraint](r.Ref, "topology")
}

// WorkloadPodGroupSchedulingPolicy is the Kubernetes API type, with every field taking a Val.
type WorkloadPodGroupSchedulingPolicy struct {
	ValOf[WorkloadPodGroupSchedulingPolicy] `json:"-"`
	Basic                                   Val[WorkloadPodGroupBasicSchedulingPolicy] `json:"basic,omitzero"`
	Gang                                    Val[WorkloadPodGroupGangSchedulingPolicy]  `json:"gang,omitzero"`
}

// WorkloadPodGroupSchedulingPolicyRef reads a WorkloadPodGroupSchedulingPolicy through its fields.
type WorkloadPodGroupSchedulingPolicyRef struct {
	Ref[WorkloadPodGroupSchedulingPolicy]
}

// WorkloadPodGroupSchedulingPolicyAt reads r through its fields.
func WorkloadPodGroupSchedulingPolicyAt(r Ref[WorkloadPodGroupSchedulingPolicy]) WorkloadPodGroupSchedulingPolicyRef {
	return WorkloadPodGroupSchedulingPolicyRef{r}
}

func (r WorkloadPodGroupSchedulingPolicyRef) Basic() WorkloadPodGroupBasicSchedulingPolicyRef {
	return WorkloadPodGroupBasicSchedulingPolicyAt(Child[WorkloadPodGroupBasicSchedulingPolicy](r.Ref, "basic"))
}

func (r WorkloadPodGroupSchedulingPolicyRef) Gang() WorkloadPodGroupGangSchedulingPolicyRef {
	return WorkloadPodGroupGangSchedulingPolicyAt(Child[WorkloadPodGroupGangSchedulingPolicy](r.Ref, "gang"))
}

// WorkloadPodGroupSingleDisruptionMode is the Kubernetes API type, with every field taking a Val.
type WorkloadPodGroupSingleDisruptionMode struct {
	ValOf[WorkloadPodGroupSingleDisruptionMode] `json:"-"`
}

// WorkloadPodGroupSingleDisruptionModeRef reads a WorkloadPodGroupSingleDisruptionMode through its fields.
type WorkloadPodGroupSingleDisruptionModeRef struct {
	Ref[WorkloadPodGroupSingleDisruptionMode]
}

// WorkloadPodGroupSingleDisruptionModeAt reads r through its fields.
func WorkloadPodGroupSingleDisruptionModeAt(r Ref[WorkloadPodGroupSingleDisruptionMode]) WorkloadPodGroupSingleDisruptionModeRef {
	return WorkloadPodGroupSingleDisruptionModeRef{r}
}
