// Code generated from the Kubernetes API types; DO NOT EDIT.

// Package k8s is the Kubernetes API as closed definitions.
package k8s

// #AWSElasticBlockStoreVolumeSource is the Kubernetes API type k8s.io/api/core/v1.AWSElasticBlockStoreVolumeSource.
#AWSElasticBlockStoreVolumeSource: {
	volumeID?: string
	fsType?: string
	partition?: int
	readOnly?: bool
}

// #Affinity is the Kubernetes API type k8s.io/api/core/v1.Affinity.
#Affinity: {
	nodeAffinity?: #NodeAffinity
	podAffinity?: #PodAffinity
	podAntiAffinity?: #PodAntiAffinity
}

// #AppArmorProfile is the Kubernetes API type k8s.io/api/core/v1.AppArmorProfile.
#AppArmorProfile: {
	type?: string
	localhostProfile?: string
}

// #AzureDiskVolumeSource is the Kubernetes API type k8s.io/api/core/v1.AzureDiskVolumeSource.
#AzureDiskVolumeSource: {
	diskName?: string
	diskURI?: string
	cachingMode?: string
	fsType?: string
	readOnly?: bool
	kind?: string
}

// #AzureFileVolumeSource is the Kubernetes API type k8s.io/api/core/v1.AzureFileVolumeSource.
#AzureFileVolumeSource: {
	secretName?: string
	shareName?: string
	readOnly?: bool
}

// #CSIVolumeSource is the Kubernetes API type k8s.io/api/core/v1.CSIVolumeSource.
#CSIVolumeSource: {
	driver?: string
	readOnly?: bool
	fsType?: string
	volumeAttributes?: {[string]: string}
	nodePublishSecretRef?: #LocalObjectReference
}

// #Capabilities is the Kubernetes API type k8s.io/api/core/v1.Capabilities.
#Capabilities: {
	add?: [...string]
	drop?: [...string]
}

// #CephFSVolumeSource is the Kubernetes API type k8s.io/api/core/v1.CephFSVolumeSource.
#CephFSVolumeSource: {
	monitors?: [...string]
	path?: string
	user?: string
	secretFile?: string
	secretRef?: #LocalObjectReference
	readOnly?: bool
}

// #CinderVolumeSource is the Kubernetes API type k8s.io/api/core/v1.CinderVolumeSource.
#CinderVolumeSource: {
	volumeID?: string
	fsType?: string
	readOnly?: bool
	secretRef?: #LocalObjectReference
}

// #ClientIPConfig is the Kubernetes API type k8s.io/api/core/v1.ClientIPConfig.
#ClientIPConfig: {
	timeoutSeconds?: int
}

// #ClusterTrustBundleProjection is the Kubernetes API type k8s.io/api/core/v1.ClusterTrustBundleProjection.
#ClusterTrustBundleProjection: {
	name?: string
	signerName?: string
	labelSelector?: #LabelSelector
	optional?: bool
	path?: string
	user?: int
}

// #Condition is the Kubernetes API type k8s.io/apimachinery/pkg/apis/meta/v1.Condition.
#Condition: {
	type?: string
	status?: string
	observedGeneration?: int
	lastTransitionTime?: string
	reason?: string
	message?: string
}

// #ConfigMap is the Kubernetes API type k8s.io/api/core/v1.ConfigMap.
#ConfigMap: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	immutable?: bool
	data?: {[string]: string}
	binaryData?: {[string]: string}
}

// #ConfigMapEnvSource is the Kubernetes API type k8s.io/api/core/v1.ConfigMapEnvSource.
#ConfigMapEnvSource: {
	name?: string
	optional?: bool
}

// #ConfigMapKeySelector is the Kubernetes API type k8s.io/api/core/v1.ConfigMapKeySelector.
#ConfigMapKeySelector: {
	name?: string
	key?: string
	optional?: bool
}

// #ConfigMapProjection is the Kubernetes API type k8s.io/api/core/v1.ConfigMapProjection.
#ConfigMapProjection: {
	name?: string
	items?: [...#KeyToPath]
	optional?: bool
}

// #ConfigMapVolumeSource is the Kubernetes API type k8s.io/api/core/v1.ConfigMapVolumeSource.
#ConfigMapVolumeSource: {
	name?: string
	items?: [...#KeyToPath]
	defaultMode?: int
	optional?: bool
	defaultUser?: int
}

// #Container is the Kubernetes API type k8s.io/api/core/v1.Container.
#Container: {
	name?: string
	image?: string
	command?: [...string]
	args?: [...string]
	workingDir?: string
	ports?: [...#ContainerPort]
	envFrom?: [...#EnvFromSource]
	env?: [...#EnvVar]
	resources?: #ResourceRequirements
	resizePolicy?: [...#ContainerResizePolicy]
	restartPolicy?: string
	restartPolicyRules?: [...#ContainerRestartRule]
	volumeMounts?: [...#VolumeMount]
	volumeDevices?: [...#VolumeDevice]
	livenessProbe?: #Probe
	readinessProbe?: #Probe
	startupProbe?: #Probe
	lifecycle?: #Lifecycle
	terminationMessagePath?: string
	terminationMessagePolicy?: string
	imagePullPolicy?: string
	securityContext?: #SecurityContext
	stdin?: bool
	stdinOnce?: bool
	tty?: bool
}

// #ContainerExtendedResourceRequest is the Kubernetes API type k8s.io/api/core/v1.ContainerExtendedResourceRequest.
#ContainerExtendedResourceRequest: {
	containerName?: string
	resourceName?: string
	requestName?: string
}

// #ContainerPort is the Kubernetes API type k8s.io/api/core/v1.ContainerPort.
#ContainerPort: {
	name?: string
	hostPort?: int
	containerPort?: int
	protocol?: string
	hostIP?: string
}

// #ContainerResizePolicy is the Kubernetes API type k8s.io/api/core/v1.ContainerResizePolicy.
#ContainerResizePolicy: {
	resourceName?: string
	restartPolicy?: string
}

// #ContainerResourceMetricSource is the Kubernetes API type k8s.io/api/autoscaling/v2.ContainerResourceMetricSource.
#ContainerResourceMetricSource: {
	name?: string
	target?: #MetricTarget
	container?: string
}

// #ContainerResourceMetricStatus is the Kubernetes API type k8s.io/api/autoscaling/v2.ContainerResourceMetricStatus.
#ContainerResourceMetricStatus: {
	name?: string
	current?: #MetricValueStatus
	container?: string
}

// #ContainerRestartRule is the Kubernetes API type k8s.io/api/core/v1.ContainerRestartRule.
#ContainerRestartRule: {
	action?: string
	exitCodes?: #ContainerRestartRuleOnExitCodes
}

// #ContainerRestartRuleOnExitCodes is the Kubernetes API type k8s.io/api/core/v1.ContainerRestartRuleOnExitCodes.
#ContainerRestartRuleOnExitCodes: {
	operator?: string
	values?: [...int]
}

// #ContainerState is the Kubernetes API type k8s.io/api/core/v1.ContainerState.
#ContainerState: {
	waiting?: #ContainerStateWaiting
	running?: #ContainerStateRunning
	terminated?: #ContainerStateTerminated
}

// #ContainerStateRunning is the Kubernetes API type k8s.io/api/core/v1.ContainerStateRunning.
#ContainerStateRunning: {
	startedAt?: string
}

// #ContainerStateTerminated is the Kubernetes API type k8s.io/api/core/v1.ContainerStateTerminated.
#ContainerStateTerminated: {
	exitCode?: int
	signal?: int
	reason?: string
	message?: string
	startedAt?: string
	finishedAt?: string
	containerID?: string
}

// #ContainerStateWaiting is the Kubernetes API type k8s.io/api/core/v1.ContainerStateWaiting.
#ContainerStateWaiting: {
	reason?: string
	message?: string
}

// #ContainerStatus is the Kubernetes API type k8s.io/api/core/v1.ContainerStatus.
#ContainerStatus: {
	name?: string
	state?: #ContainerState
	lastState?: #ContainerState
	ready?: bool
	restartCount?: int
	image?: string
	imageID?: string
	containerID?: string
	started?: bool
	allocatedResources?: {[string]: number | string}
	resources?: #ResourceRequirements
	volumeMounts?: [...#VolumeMountStatus]
	user?: #ContainerUser
	allocatedResourcesStatus?: [...#ResourceStatus]
	stopSignal?: string
}

// #ContainerUser is the Kubernetes API type k8s.io/api/core/v1.ContainerUser.
#ContainerUser: {
	linux?: #LinuxContainerUser
}

// #CronJob is the Kubernetes API type k8s.io/api/batch/v1.CronJob.
#CronJob: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #CronJobSpec
	status?: #CronJobStatus
}

// #CronJobSpec is the Kubernetes API type k8s.io/api/batch/v1.CronJobSpec.
#CronJobSpec: {
	schedule?: string
	timeZone?: string
	startingDeadlineSeconds?: int
	concurrencyPolicy?: string
	suspend?: bool
	jobTemplate?: #JobTemplateSpec
	successfulJobsHistoryLimit?: int
	failedJobsHistoryLimit?: int
}

// #CronJobStatus is the Kubernetes API type k8s.io/api/batch/v1.CronJobStatus.
#CronJobStatus: {
	active?: [...#ObjectReference]
	lastScheduleTime?: string
	lastSuccessfulTime?: string
}

// #CrossVersionObjectReference is the Kubernetes API type k8s.io/api/autoscaling/v2.CrossVersionObjectReference.
#CrossVersionObjectReference: {
	kind?: string
	name?: string
	apiVersion?: string
}

// #DaemonSet is the Kubernetes API type k8s.io/api/apps/v1.DaemonSet.
#DaemonSet: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #DaemonSetSpec
	status?: #DaemonSetStatus
}

// #DaemonSetCondition is the Kubernetes API type k8s.io/api/apps/v1.DaemonSetCondition.
#DaemonSetCondition: {
	type?: string
	status?: string
	lastTransitionTime?: string
	reason?: string
	message?: string
}

// #DaemonSetSpec is the Kubernetes API type k8s.io/api/apps/v1.DaemonSetSpec.
#DaemonSetSpec: {
	selector?: #LabelSelector
	template?: #PodTemplateSpec
	updateStrategy?: #DaemonSetUpdateStrategy
	minReadySeconds?: int
	revisionHistoryLimit?: int
}

// #DaemonSetStatus is the Kubernetes API type k8s.io/api/apps/v1.DaemonSetStatus.
#DaemonSetStatus: {
	currentNumberScheduled?: int
	numberMisscheduled?: int
	desiredNumberScheduled?: int
	numberReady?: int
	observedGeneration?: int
	updatedNumberScheduled?: int
	numberAvailable?: int
	numberUnavailable?: int
	collisionCount?: int
	conditions?: [...#DaemonSetCondition]
}

// #DaemonSetUpdateStrategy is the Kubernetes API type k8s.io/api/apps/v1.DaemonSetUpdateStrategy.
#DaemonSetUpdateStrategy: {
	type?: string
	rollingUpdate?: #RollingUpdateDaemonSet
}

// #Deployment is the Kubernetes API type k8s.io/api/apps/v1.Deployment.
#Deployment: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #DeploymentSpec
	status?: #DeploymentStatus
}

// #DeploymentCondition is the Kubernetes API type k8s.io/api/apps/v1.DeploymentCondition.
#DeploymentCondition: {
	type?: string
	status?: string
	lastUpdateTime?: string
	lastTransitionTime?: string
	reason?: string
	message?: string
}

// #DeploymentSpec is the Kubernetes API type k8s.io/api/apps/v1.DeploymentSpec.
#DeploymentSpec: {
	replicas?: int
	selector?: #LabelSelector
	template?: #PodTemplateSpec
	strategy?: #DeploymentStrategy
	minReadySeconds?: int
	revisionHistoryLimit?: int
	paused?: bool
	progressDeadlineSeconds?: int
}

// #DeploymentStatus is the Kubernetes API type k8s.io/api/apps/v1.DeploymentStatus.
#DeploymentStatus: {
	observedGeneration?: int
	replicas?: int
	updatedReplicas?: int
	readyReplicas?: int
	availableReplicas?: int
	unavailableReplicas?: int
	terminatingReplicas?: int
	conditions?: [...#DeploymentCondition]
	collisionCount?: int
}

// #DeploymentStrategy is the Kubernetes API type k8s.io/api/apps/v1.DeploymentStrategy.
#DeploymentStrategy: {
	type?: string
	rollingUpdate?: #RollingUpdateDeployment
}

// #DownwardAPIProjection is the Kubernetes API type k8s.io/api/core/v1.DownwardAPIProjection.
#DownwardAPIProjection: {
	items?: [...#DownwardAPIVolumeFile]
}

// #DownwardAPIVolumeFile is the Kubernetes API type k8s.io/api/core/v1.DownwardAPIVolumeFile.
#DownwardAPIVolumeFile: {
	path?: string
	fieldRef?: #ObjectFieldSelector
	resourceFieldRef?: #ResourceFieldSelector
	mode?: int
	user?: int
}

// #DownwardAPIVolumeSource is the Kubernetes API type k8s.io/api/core/v1.DownwardAPIVolumeSource.
#DownwardAPIVolumeSource: {
	items?: [...#DownwardAPIVolumeFile]
	defaultMode?: int
	defaultUser?: int
}

// #EmptyDirVolumeSource is the Kubernetes API type k8s.io/api/core/v1.EmptyDirVolumeSource.
#EmptyDirVolumeSource: {
	medium?: string
	sizeLimit?: number | string
	mode?: int
}

// #EnvFromSource is the Kubernetes API type k8s.io/api/core/v1.EnvFromSource.
#EnvFromSource: {
	prefix?: string
	configMapRef?: #ConfigMapEnvSource
	secretRef?: #SecretEnvSource
}

// #EnvVar is the Kubernetes API type k8s.io/api/core/v1.EnvVar.
#EnvVar: {
	name?: string
	value?: string
	valueFrom?: #EnvVarSource
}

// #EnvVarSource is the Kubernetes API type k8s.io/api/core/v1.EnvVarSource.
#EnvVarSource: {
	fieldRef?: #ObjectFieldSelector
	resourceFieldRef?: #ResourceFieldSelector
	configMapKeyRef?: #ConfigMapKeySelector
	secretKeyRef?: #SecretKeySelector
	fileKeyRef?: #FileKeySelector
}

// #EphemeralContainer is the Kubernetes API type k8s.io/api/core/v1.EphemeralContainer.
#EphemeralContainer: {
	name?: string
	image?: string
	command?: [...string]
	args?: [...string]
	workingDir?: string
	ports?: [...#ContainerPort]
	envFrom?: [...#EnvFromSource]
	env?: [...#EnvVar]
	resources?: #ResourceRequirements
	resizePolicy?: [...#ContainerResizePolicy]
	restartPolicy?: string
	restartPolicyRules?: [...#ContainerRestartRule]
	volumeMounts?: [...#VolumeMount]
	volumeDevices?: [...#VolumeDevice]
	livenessProbe?: #Probe
	readinessProbe?: #Probe
	startupProbe?: #Probe
	lifecycle?: #Lifecycle
	terminationMessagePath?: string
	terminationMessagePolicy?: string
	imagePullPolicy?: string
	securityContext?: #SecurityContext
	stdin?: bool
	stdinOnce?: bool
	tty?: bool
	targetContainerName?: string
}

// #EphemeralContainerCommon is the Kubernetes API type k8s.io/api/core/v1.EphemeralContainerCommon.
#EphemeralContainerCommon: {
	name?: string
	image?: string
	command?: [...string]
	args?: [...string]
	workingDir?: string
	ports?: [...#ContainerPort]
	envFrom?: [...#EnvFromSource]
	env?: [...#EnvVar]
	resources?: #ResourceRequirements
	resizePolicy?: [...#ContainerResizePolicy]
	restartPolicy?: string
	restartPolicyRules?: [...#ContainerRestartRule]
	volumeMounts?: [...#VolumeMount]
	volumeDevices?: [...#VolumeDevice]
	livenessProbe?: #Probe
	readinessProbe?: #Probe
	startupProbe?: #Probe
	lifecycle?: #Lifecycle
	terminationMessagePath?: string
	terminationMessagePolicy?: string
	imagePullPolicy?: string
	securityContext?: #SecurityContext
	stdin?: bool
	stdinOnce?: bool
	tty?: bool
}

// #EphemeralVolumeSource is the Kubernetes API type k8s.io/api/core/v1.EphemeralVolumeSource.
#EphemeralVolumeSource: {
	volumeClaimTemplate?: #PersistentVolumeClaimTemplate
}

// #EvictionResponder is the Kubernetes API type k8s.io/api/core/v1.EvictionResponder.
#EvictionResponder: {
	name?: string
	priority?: int
}

// #ExecAction is the Kubernetes API type k8s.io/api/core/v1.ExecAction.
#ExecAction: {
	command?: [...string]
}

// #ExternalMetricSource is the Kubernetes API type k8s.io/api/autoscaling/v2.ExternalMetricSource.
#ExternalMetricSource: {
	metric?: #MetricIdentifier
	target?: #MetricTarget
}

// #ExternalMetricStatus is the Kubernetes API type k8s.io/api/autoscaling/v2.ExternalMetricStatus.
#ExternalMetricStatus: {
	metric?: #MetricIdentifier
	current?: #MetricValueStatus
}

// #FCVolumeSource is the Kubernetes API type k8s.io/api/core/v1.FCVolumeSource.
#FCVolumeSource: {
	targetWWNs?: [...string]
	lun?: int
	fsType?: string
	readOnly?: bool
	wwids?: [...string]
}

// #FieldsV1 is the Kubernetes API type k8s.io/apimachinery/pkg/apis/meta/v1.FieldsV1.
#FieldsV1: {
}

// #FileKeySelector is the Kubernetes API type k8s.io/api/core/v1.FileKeySelector.
#FileKeySelector: {
	volumeName?: string
	path?: string
	key?: string
	optional?: bool
}

// #FlexVolumeSource is the Kubernetes API type k8s.io/api/core/v1.FlexVolumeSource.
#FlexVolumeSource: {
	driver?: string
	fsType?: string
	secretRef?: #LocalObjectReference
	readOnly?: bool
	options?: {[string]: string}
}

// #FlockerVolumeSource is the Kubernetes API type k8s.io/api/core/v1.FlockerVolumeSource.
#FlockerVolumeSource: {
	datasetName?: string
	datasetUUID?: string
}

// #GCEPersistentDiskVolumeSource is the Kubernetes API type k8s.io/api/core/v1.GCEPersistentDiskVolumeSource.
#GCEPersistentDiskVolumeSource: {
	pdName?: string
	fsType?: string
	partition?: int
	readOnly?: bool
}

// #GRPCAction is the Kubernetes API type k8s.io/api/core/v1.GRPCAction.
#GRPCAction: {
	port?: int
	service?: string
	mode?: string
}

// #GitRepoVolumeSource is the Kubernetes API type k8s.io/api/core/v1.GitRepoVolumeSource.
#GitRepoVolumeSource: {
	repository?: string
	revision?: string
	directory?: string
}

// #GlusterfsVolumeSource is the Kubernetes API type k8s.io/api/core/v1.GlusterfsVolumeSource.
#GlusterfsVolumeSource: {
	endpoints?: string
	path?: string
	readOnly?: bool
}

// #HPAScalingPolicy is the Kubernetes API type k8s.io/api/autoscaling/v2.HPAScalingPolicy.
#HPAScalingPolicy: {
	type?: string
	value?: int
	periodSeconds?: int
}

// #HPAScalingRules is the Kubernetes API type k8s.io/api/autoscaling/v2.HPAScalingRules.
#HPAScalingRules: {
	stabilizationWindowSeconds?: int
	selectPolicy?: string
	policies?: [...#HPAScalingPolicy]
	tolerance?: number | string
}

// #HTTPGetAction is the Kubernetes API type k8s.io/api/core/v1.HTTPGetAction.
#HTTPGetAction: {
	path?: string
	port?: int | string
	host?: string
	scheme?: string
	httpHeaders?: [...#HTTPHeader]
	protocol?: string
}

// #HTTPHeader is the Kubernetes API type k8s.io/api/core/v1.HTTPHeader.
#HTTPHeader: {
	name?: string
	value?: string
}

// #HTTPIngressPath is the Kubernetes API type k8s.io/api/networking/v1.HTTPIngressPath.
#HTTPIngressPath: {
	path?: string
	pathType?: string
	backend?: #IngressBackend
}

// #HTTPIngressRuleValue is the Kubernetes API type k8s.io/api/networking/v1.HTTPIngressRuleValue.
#HTTPIngressRuleValue: {
	paths?: [...#HTTPIngressPath]
}

// #HorizontalPodAutoscaler is the Kubernetes API type k8s.io/api/autoscaling/v2.HorizontalPodAutoscaler.
#HorizontalPodAutoscaler: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #HorizontalPodAutoscalerSpec
	status?: #HorizontalPodAutoscalerStatus
}

// #HorizontalPodAutoscalerBehavior is the Kubernetes API type k8s.io/api/autoscaling/v2.HorizontalPodAutoscalerBehavior.
#HorizontalPodAutoscalerBehavior: {
	scaleUp?: #HPAScalingRules
	scaleDown?: #HPAScalingRules
}

// #HorizontalPodAutoscalerCondition is the Kubernetes API type k8s.io/api/autoscaling/v2.HorizontalPodAutoscalerCondition.
#HorizontalPodAutoscalerCondition: {
	type?: string
	status?: string
	lastTransitionTime?: string
	reason?: string
	message?: string
	observedGeneration?: int
}

// #HorizontalPodAutoscalerSpec is the Kubernetes API type k8s.io/api/autoscaling/v2.HorizontalPodAutoscalerSpec.
#HorizontalPodAutoscalerSpec: {
	scaleTargetRef?: #CrossVersionObjectReference
	minReplicas?: int
	maxReplicas?: int
	metrics?: [...#MetricSpec]
	behavior?: #HorizontalPodAutoscalerBehavior
}

// #HorizontalPodAutoscalerStatus is the Kubernetes API type k8s.io/api/autoscaling/v2.HorizontalPodAutoscalerStatus.
#HorizontalPodAutoscalerStatus: {
	observedGeneration?: int
	lastScaleTime?: string
	currentReplicas?: int
	desiredReplicas?: int
	currentMetrics?: [...#MetricStatus]
	conditions?: [...#HorizontalPodAutoscalerCondition]
}

// #HostAlias is the Kubernetes API type k8s.io/api/core/v1.HostAlias.
#HostAlias: {
	ip?: string
	hostnames?: [...string]
}

// #HostIP is the Kubernetes API type k8s.io/api/core/v1.HostIP.
#HostIP: {
	ip?: string
}

// #HostPathVolumeSource is the Kubernetes API type k8s.io/api/core/v1.HostPathVolumeSource.
#HostPathVolumeSource: {
	path?: string
	type?: string
}

// #ISCSIVolumeSource is the Kubernetes API type k8s.io/api/core/v1.ISCSIVolumeSource.
#ISCSIVolumeSource: {
	targetPortal?: string
	iqn?: string
	lun?: int
	iscsiInterface?: string
	fsType?: string
	readOnly?: bool
	portals?: [...string]
	chapAuthDiscovery?: bool
	chapAuthSession?: bool
	secretRef?: #LocalObjectReference
	initiatorName?: string
}

// #ImageVolumeSource is the Kubernetes API type k8s.io/api/core/v1.ImageVolumeSource.
#ImageVolumeSource: {
	reference?: string
	pullPolicy?: string
}

// #ImageVolumeStatus is the Kubernetes API type k8s.io/api/core/v1.ImageVolumeStatus.
#ImageVolumeStatus: {
	imageRef?: string
}

// #Ingress is the Kubernetes API type k8s.io/api/networking/v1.Ingress.
#Ingress: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #IngressSpec
	status?: #IngressStatus
}

// #IngressBackend is the Kubernetes API type k8s.io/api/networking/v1.IngressBackend.
#IngressBackend: {
	service?: #IngressServiceBackend
	resource?: #TypedLocalObjectReference
}

// #IngressLoadBalancerIngress is the Kubernetes API type k8s.io/api/networking/v1.IngressLoadBalancerIngress.
#IngressLoadBalancerIngress: {
	ip?: string
	hostname?: string
	ports?: [...#IngressPortStatus]
}

// #IngressLoadBalancerStatus is the Kubernetes API type k8s.io/api/networking/v1.IngressLoadBalancerStatus.
#IngressLoadBalancerStatus: {
	ingress?: [...#IngressLoadBalancerIngress]
}

// #IngressPortStatus is the Kubernetes API type k8s.io/api/networking/v1.IngressPortStatus.
#IngressPortStatus: {
	port?: int
	protocol?: string
	error?: string
}

// #IngressRule is the Kubernetes API type k8s.io/api/networking/v1.IngressRule.
#IngressRule: {
	host?: string
	http?: #HTTPIngressRuleValue
}

// #IngressRuleValue is the Kubernetes API type k8s.io/api/networking/v1.IngressRuleValue.
#IngressRuleValue: {
	http?: #HTTPIngressRuleValue
}

// #IngressServiceBackend is the Kubernetes API type k8s.io/api/networking/v1.IngressServiceBackend.
#IngressServiceBackend: {
	name?: string
	port?: #ServiceBackendPort
}

// #IngressSpec is the Kubernetes API type k8s.io/api/networking/v1.IngressSpec.
#IngressSpec: {
	ingressClassName?: string
	defaultBackend?: #IngressBackend
	tls?: [...#IngressTLS]
	rules?: [...#IngressRule]
}

// #IngressStatus is the Kubernetes API type k8s.io/api/networking/v1.IngressStatus.
#IngressStatus: {
	loadBalancer?: #IngressLoadBalancerStatus
}

// #IngressTLS is the Kubernetes API type k8s.io/api/networking/v1.IngressTLS.
#IngressTLS: {
	hosts?: [...string]
	secretName?: string
}

// #Job is the Kubernetes API type k8s.io/api/batch/v1.Job.
#Job: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #JobSpec
	status?: #JobStatus
}

// #JobCondition is the Kubernetes API type k8s.io/api/batch/v1.JobCondition.
#JobCondition: {
	type?: string
	status?: string
	lastProbeTime?: string
	lastTransitionTime?: string
	reason?: string
	message?: string
}

// #JobSchedulingConfiguration is the Kubernetes API type k8s.io/api/batch/v1.JobSchedulingConfiguration.
#JobSchedulingConfiguration: {
	schedulingPolicy?: #WorkloadPodGroupSchedulingPolicy
	schedulingConstraints?: #WorkloadPodGroupSchedulingConstraints
	disruptionMode?: #WorkloadPodGroupDisruptionMode
	resourceClaims?: [...#WorkloadPodGroupResourceClaim]
}

// #JobSpec is the Kubernetes API type k8s.io/api/batch/v1.JobSpec.
#JobSpec: {
	parallelism?: int
	completions?: int
	activeDeadlineSeconds?: int
	podFailurePolicy?: #PodFailurePolicy
	successPolicy?: #SuccessPolicy
	backoffLimit?: int
	backoffLimitPerIndex?: int
	maxFailedIndexes?: int
	selector?: #LabelSelector
	manualSelector?: bool
	template?: #PodTemplateSpec
	ttlSecondsAfterFinished?: int
	completionMode?: string
	suspend?: bool
	podReplacementPolicy?: string
	managedBy?: string
	scheduling?: #JobSchedulingConfiguration
}

// #JobStatus is the Kubernetes API type k8s.io/api/batch/v1.JobStatus.
#JobStatus: {
	conditions?: [...#JobCondition]
	startTime?: string
	completionTime?: string
	active?: int
	succeeded?: int
	failed?: int
	terminating?: int
	completedIndexes?: string
	failedIndexes?: string
	uncountedTerminatedPods?: #UncountedTerminatedPods
	ready?: int
}

// #JobTemplateSpec is the Kubernetes API type k8s.io/api/batch/v1.JobTemplateSpec.
#JobTemplateSpec: {
	metadata?: #ObjectMeta
	spec?: #JobSpec
}

// #KeyToPath is the Kubernetes API type k8s.io/api/core/v1.KeyToPath.
#KeyToPath: {
	key?: string
	path?: string
	mode?: int
	user?: int
}

// #LabelSelector is the Kubernetes API type k8s.io/apimachinery/pkg/apis/meta/v1.LabelSelector.
#LabelSelector: {
	matchLabels?: {[string]: string}
	matchExpressions?: [...#LabelSelectorRequirement]
}

// #LabelSelectorRequirement is the Kubernetes API type k8s.io/apimachinery/pkg/apis/meta/v1.LabelSelectorRequirement.
#LabelSelectorRequirement: {
	key?: string
	operator?: string
	values?: [...string]
}

// #Lifecycle is the Kubernetes API type k8s.io/api/core/v1.Lifecycle.
#Lifecycle: {
	postStart?: #LifecycleHandler
	preStop?: #LifecycleHandler
	stopSignal?: string
}

// #LifecycleHandler is the Kubernetes API type k8s.io/api/core/v1.LifecycleHandler.
#LifecycleHandler: {
	exec?: #ExecAction
	httpGet?: #HTTPGetAction
	tcpSocket?: #TCPSocketAction
	sleep?: #SleepAction
}

// #LinuxContainerUser is the Kubernetes API type k8s.io/api/core/v1.LinuxContainerUser.
#LinuxContainerUser: {
	uid?: int
	gid?: int
	supplementalGroups?: [...int]
}

// #LoadBalancerIngress is the Kubernetes API type k8s.io/api/core/v1.LoadBalancerIngress.
#LoadBalancerIngress: {
	ip?: string
	hostname?: string
	ipMode?: string
	ports?: [...#PortStatus]
}

// #LoadBalancerStatus is the Kubernetes API type k8s.io/api/core/v1.LoadBalancerStatus.
#LoadBalancerStatus: {
	ingress?: [...#LoadBalancerIngress]
}

// #LocalObjectReference is the Kubernetes API type k8s.io/api/core/v1.LocalObjectReference.
#LocalObjectReference: {
	name?: string
}

// #ManagedFieldsEntry is the Kubernetes API type k8s.io/apimachinery/pkg/apis/meta/v1.ManagedFieldsEntry.
#ManagedFieldsEntry: {
	manager?: string
	operation?: string
	apiVersion?: string
	time?: string
	fieldsType?: string
	fieldsV1?: #FieldsV1
	subresource?: string
}

// #MetricIdentifier is the Kubernetes API type k8s.io/api/autoscaling/v2.MetricIdentifier.
#MetricIdentifier: {
	name?: string
	selector?: #LabelSelector
}

// #MetricSpec is the Kubernetes API type k8s.io/api/autoscaling/v2.MetricSpec.
#MetricSpec: {
	type?: string
	object?: #ObjectMetricSource
	pods?: #PodsMetricSource
	resource?: #ResourceMetricSource
	containerResource?: #ContainerResourceMetricSource
	external?: #ExternalMetricSource
}

// #MetricStatus is the Kubernetes API type k8s.io/api/autoscaling/v2.MetricStatus.
#MetricStatus: {
	type?: string
	object?: #ObjectMetricStatus
	pods?: #PodsMetricStatus
	resource?: #ResourceMetricStatus
	containerResource?: #ContainerResourceMetricStatus
	external?: #ExternalMetricStatus
}

// #MetricTarget is the Kubernetes API type k8s.io/api/autoscaling/v2.MetricTarget.
#MetricTarget: {
	type?: string
	value?: number | string
	averageValue?: number | string
	averageUtilization?: int
}

// #MetricValueStatus is the Kubernetes API type k8s.io/api/autoscaling/v2.MetricValueStatus.
#MetricValueStatus: {
	value?: number | string
	averageValue?: number | string
	averageUtilization?: int
}

// #ModifyVolumeStatus is the Kubernetes API type k8s.io/api/core/v1.ModifyVolumeStatus.
#ModifyVolumeStatus: {
	targetVolumeAttributesClassName?: string
	status?: string
}

// #NFSVolumeSource is the Kubernetes API type k8s.io/api/core/v1.NFSVolumeSource.
#NFSVolumeSource: {
	server?: string
	path?: string
	readOnly?: bool
}

// #NodeAffinity is the Kubernetes API type k8s.io/api/core/v1.NodeAffinity.
#NodeAffinity: {
	requiredDuringSchedulingIgnoredDuringExecution?: #NodeSelector
	preferredDuringSchedulingIgnoredDuringExecution?: [...#PreferredSchedulingTerm]
}

// #NodeAllocatableMappedResources is the Kubernetes API type k8s.io/api/core/v1.NodeAllocatableMappedResources.
#NodeAllocatableMappedResources: {
	name?: string
	quantity?: number | string
}

// #NodeAllocatableOverheadResources is the Kubernetes API type k8s.io/api/core/v1.NodeAllocatableOverheadResources.
#NodeAllocatableOverheadResources: {
	name?: string
	perPod?: number | string
	perContainer?: number | string
}

// #NodeAllocatableResourceClaimStatus is the Kubernetes API type k8s.io/api/core/v1.NodeAllocatableResourceClaimStatus.
#NodeAllocatableResourceClaimStatus: {
	resourceClaimName?: string
	containers?: [...string]
	mapping?: [...#NodeAllocatableMappedResources]
	overhead?: [...#NodeAllocatableOverheadResources]
}

// #NodeSelector is the Kubernetes API type k8s.io/api/core/v1.NodeSelector.
#NodeSelector: {
	nodeSelectorTerms?: [...#NodeSelectorTerm]
}

// #NodeSelectorRequirement is the Kubernetes API type k8s.io/api/core/v1.NodeSelectorRequirement.
#NodeSelectorRequirement: {
	key?: string
	operator?: string
	values?: [...string]
}

// #NodeSelectorTerm is the Kubernetes API type k8s.io/api/core/v1.NodeSelectorTerm.
#NodeSelectorTerm: {
	matchExpressions?: [...#NodeSelectorRequirement]
	matchFields?: [...#NodeSelectorRequirement]
}

// #ObjectFieldSelector is the Kubernetes API type k8s.io/api/core/v1.ObjectFieldSelector.
#ObjectFieldSelector: {
	apiVersion?: string
	fieldPath?: string
}

// #ObjectMeta is the Kubernetes API type k8s.io/apimachinery/pkg/apis/meta/v1.ObjectMeta.
#ObjectMeta: {
	name?: string
	generateName?: string
	namespace?: string
	selfLink?: string
	uid?: string
	resourceVersion?: string
	generation?: int
	creationTimestamp?: string
	deletionTimestamp?: string
	deletionGracePeriodSeconds?: int
	labels?: {[string]: string}
	annotations?: {[string]: string}
	ownerReferences?: [...#OwnerReference]
	finalizers?: [...string]
	managedFields?: [...#ManagedFieldsEntry]
}

// #ObjectMetricSource is the Kubernetes API type k8s.io/api/autoscaling/v2.ObjectMetricSource.
#ObjectMetricSource: {
	describedObject?: #CrossVersionObjectReference
	target?: #MetricTarget
	metric?: #MetricIdentifier
}

// #ObjectMetricStatus is the Kubernetes API type k8s.io/api/autoscaling/v2.ObjectMetricStatus.
#ObjectMetricStatus: {
	metric?: #MetricIdentifier
	current?: #MetricValueStatus
	describedObject?: #CrossVersionObjectReference
}

// #ObjectReference is the Kubernetes API type k8s.io/api/core/v1.ObjectReference.
#ObjectReference: {
	kind?: string
	namespace?: string
	name?: string
	uid?: string
	apiVersion?: string
	resourceVersion?: string
	fieldPath?: string
}

// #OwnerReference is the Kubernetes API type k8s.io/apimachinery/pkg/apis/meta/v1.OwnerReference.
#OwnerReference: {
	apiVersion?: string
	kind?: string
	name?: string
	uid?: string
	controller?: bool
	blockOwnerDeletion?: bool
}

// #PersistentVolumeClaim is the Kubernetes API type k8s.io/api/core/v1.PersistentVolumeClaim.
#PersistentVolumeClaim: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #PersistentVolumeClaimSpec
	status?: #PersistentVolumeClaimStatus
}

// #PersistentVolumeClaimCondition is the Kubernetes API type k8s.io/api/core/v1.PersistentVolumeClaimCondition.
#PersistentVolumeClaimCondition: {
	type?: string
	status?: string
	lastProbeTime?: string
	lastTransitionTime?: string
	reason?: string
	message?: string
}

// #PersistentVolumeClaimSpec is the Kubernetes API type k8s.io/api/core/v1.PersistentVolumeClaimSpec.
#PersistentVolumeClaimSpec: {
	accessModes?: [...string]
	selector?: #LabelSelector
	resources?: #VolumeResourceRequirements
	volumeName?: string
	storageClassName?: string
	volumeMode?: string
	dataSource?: #TypedLocalObjectReference
	dataSourceRef?: #TypedObjectReference
	volumeAttributesClassName?: string
}

// #PersistentVolumeClaimStatus is the Kubernetes API type k8s.io/api/core/v1.PersistentVolumeClaimStatus.
#PersistentVolumeClaimStatus: {
	phase?: string
	accessModes?: [...string]
	capacity?: {[string]: number | string}
	conditions?: [...#PersistentVolumeClaimCondition]
	allocatedResources?: {[string]: number | string}
	allocatedResourceStatuses?: {[string]: string}
	currentVolumeAttributesClassName?: string
	modifyVolumeStatus?: #ModifyVolumeStatus
	healthStatus?: #VolumeHealthStatus
}

// #PersistentVolumeClaimTemplate is the Kubernetes API type k8s.io/api/core/v1.PersistentVolumeClaimTemplate.
#PersistentVolumeClaimTemplate: {
	metadata?: #ObjectMeta
	spec?: #PersistentVolumeClaimSpec
}

// #PersistentVolumeClaimVolumeSource is the Kubernetes API type k8s.io/api/core/v1.PersistentVolumeClaimVolumeSource.
#PersistentVolumeClaimVolumeSource: {
	claimName?: string
	readOnly?: bool
}

// #PhotonPersistentDiskVolumeSource is the Kubernetes API type k8s.io/api/core/v1.PhotonPersistentDiskVolumeSource.
#PhotonPersistentDiskVolumeSource: {
	pdID?: string
	fsType?: string
}

// #Pod is the Kubernetes API type k8s.io/api/core/v1.Pod.
#Pod: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #PodSpec
	status?: #PodStatus
}

// #PodAffinity is the Kubernetes API type k8s.io/api/core/v1.PodAffinity.
#PodAffinity: {
	requiredDuringSchedulingIgnoredDuringExecution?: [...#PodAffinityTerm]
	preferredDuringSchedulingIgnoredDuringExecution?: [...#WeightedPodAffinityTerm]
}

// #PodAffinityTerm is the Kubernetes API type k8s.io/api/core/v1.PodAffinityTerm.
#PodAffinityTerm: {
	labelSelector?: #LabelSelector
	namespaces?: [...string]
	topologyKey?: string
	namespaceSelector?: #LabelSelector
	matchLabelKeys?: [...string]
	mismatchLabelKeys?: [...string]
}

// #PodAntiAffinity is the Kubernetes API type k8s.io/api/core/v1.PodAntiAffinity.
#PodAntiAffinity: {
	requiredDuringSchedulingIgnoredDuringExecution?: [...#PodAffinityTerm]
	preferredDuringSchedulingIgnoredDuringExecution?: [...#WeightedPodAffinityTerm]
}

// #PodCertificateProjection is the Kubernetes API type k8s.io/api/core/v1.PodCertificateProjection.
#PodCertificateProjection: {
	signerName?: string
	keyType?: string
	maxExpirationSeconds?: int
	credentialBundlePath?: string
	keyPath?: string
	certificateChainPath?: string
	userAnnotations?: {[string]: string}
	user?: int
}

// #PodCondition is the Kubernetes API type k8s.io/api/core/v1.PodCondition.
#PodCondition: {
	type?: string
	observedGeneration?: int
	status?: string
	lastProbeTime?: string
	lastTransitionTime?: string
	reason?: string
	message?: string
}

// #PodDNSConfig is the Kubernetes API type k8s.io/api/core/v1.PodDNSConfig.
#PodDNSConfig: {
	nameservers?: [...string]
	searches?: [...string]
	options?: [...#PodDNSConfigOption]
}

// #PodDNSConfigOption is the Kubernetes API type k8s.io/api/core/v1.PodDNSConfigOption.
#PodDNSConfigOption: {
	name?: string
	value?: string
}

// #PodExtendedResourceClaimStatus is the Kubernetes API type k8s.io/api/core/v1.PodExtendedResourceClaimStatus.
#PodExtendedResourceClaimStatus: {
	requestMappings?: [...#ContainerExtendedResourceRequest]
	resourceClaimName?: string
}

// #PodFailurePolicy is the Kubernetes API type k8s.io/api/batch/v1.PodFailurePolicy.
#PodFailurePolicy: {
	rules?: [...#PodFailurePolicyRule]
}

// #PodFailurePolicyOnExitCodesRequirement is the Kubernetes API type k8s.io/api/batch/v1.PodFailurePolicyOnExitCodesRequirement.
#PodFailurePolicyOnExitCodesRequirement: {
	containerName?: string
	operator?: string
	values?: [...int]
}

// #PodFailurePolicyOnPodConditionsPattern is the Kubernetes API type k8s.io/api/batch/v1.PodFailurePolicyOnPodConditionsPattern.
#PodFailurePolicyOnPodConditionsPattern: {
	type?: string
	status?: string
}

// #PodFailurePolicyRule is the Kubernetes API type k8s.io/api/batch/v1.PodFailurePolicyRule.
#PodFailurePolicyRule: {
	action?: string
	onExitCodes?: #PodFailurePolicyOnExitCodesRequirement
	onPodConditions?: [...#PodFailurePolicyOnPodConditionsPattern]
}

// #PodIP is the Kubernetes API type k8s.io/api/core/v1.PodIP.
#PodIP: {
	ip?: string
}

// #PodOS is the Kubernetes API type k8s.io/api/core/v1.PodOS.
#PodOS: {
	name?: string
}

// #PodReadinessGate is the Kubernetes API type k8s.io/api/core/v1.PodReadinessGate.
#PodReadinessGate: {
	conditionType?: string
}

// #PodResourceClaim is the Kubernetes API type k8s.io/api/core/v1.PodResourceClaim.
#PodResourceClaim: {
	name?: string
	resourceClaimName?: string
	resourceClaimTemplateName?: string
}

// #PodResourceClaimStatus is the Kubernetes API type k8s.io/api/core/v1.PodResourceClaimStatus.
#PodResourceClaimStatus: {
	name?: string
	resourceClaimName?: string
}

// #PodSchedulingGate is the Kubernetes API type k8s.io/api/core/v1.PodSchedulingGate.
#PodSchedulingGate: {
	name?: string
}

// #PodSchedulingGroup is the Kubernetes API type k8s.io/api/core/v1.PodSchedulingGroup.
#PodSchedulingGroup: {
	podGroupName?: string
}

// #PodSecurityContext is the Kubernetes API type k8s.io/api/core/v1.PodSecurityContext.
#PodSecurityContext: {
	seLinuxOptions?: #SELinuxOptions
	windowsOptions?: #WindowsSecurityContextOptions
	runAsUser?: int
	runAsGroup?: int
	runAsNonRoot?: bool
	supplementalGroups?: [...int]
	supplementalGroupsPolicy?: string
	fsGroup?: int
	sysctls?: [...#Sysctl]
	fsGroupChangePolicy?: string
	seccompProfile?: #SeccompProfile
	appArmorProfile?: #AppArmorProfile
	seLinuxChangePolicy?: string
}

// #PodSpec is the Kubernetes API type k8s.io/api/core/v1.PodSpec.
#PodSpec: {
	volumes?: [...#Volume]
	initContainers?: [...#Container]
	containers?: [...#Container]
	ephemeralContainers?: [...#EphemeralContainer]
	restartPolicy?: string
	terminationGracePeriodSeconds?: int
	activeDeadlineSeconds?: int
	dnsPolicy?: string
	nodeSelector?: {[string]: string}
	serviceAccountName?: string
	serviceAccount?: string
	automountServiceAccountToken?: bool
	nodeName?: string
	hostNetwork?: bool
	hostPID?: bool
	hostIPC?: bool
	shareProcessNamespace?: bool
	securityContext?: #PodSecurityContext
	imagePullSecrets?: [...#LocalObjectReference]
	hostname?: string
	subdomain?: string
	affinity?: #Affinity
	schedulerName?: string
	tolerations?: [...#Toleration]
	hostAliases?: [...#HostAlias]
	priorityClassName?: string
	priority?: int
	dnsConfig?: #PodDNSConfig
	readinessGates?: [...#PodReadinessGate]
	runtimeClassName?: string
	enableServiceLinks?: bool
	preemptionPolicy?: string
	overhead?: {[string]: number | string}
	topologySpreadConstraints?: [...#TopologySpreadConstraint]
	setHostnameAsFQDN?: bool
	os?: #PodOS
	hostUsers?: bool
	schedulingGates?: [...#PodSchedulingGate]
	resourceClaims?: [...#PodResourceClaim]
	resources?: #ResourceRequirements
	hostnameOverride?: string
	schedulingGroup?: #PodSchedulingGroup
	evictionResponders?: [...#EvictionResponder]
}

// #PodStatus is the Kubernetes API type k8s.io/api/core/v1.PodStatus.
#PodStatus: {
	observedGeneration?: int
	phase?: string
	conditions?: [...#PodCondition]
	message?: string
	reason?: string
	nominatedNodeName?: string
	hostIP?: string
	hostIPs?: [...#HostIP]
	podIP?: string
	podIPs?: [...#PodIP]
	startTime?: string
	initContainerStatuses?: [...#ContainerStatus]
	containerStatuses?: [...#ContainerStatus]
	qosClass?: string
	ephemeralContainerStatuses?: [...#ContainerStatus]
	resize?: string
	resourceClaimStatuses?: [...#PodResourceClaimStatus]
	extendedResourceClaimStatus?: #PodExtendedResourceClaimStatus
	allocatedResources?: {[string]: number | string}
	resources?: #ResourceRequirements
	nodeAllocatableResourceClaimStatuses?: [...#NodeAllocatableResourceClaimStatus]
	volumeHealth?: [...#PodVolumeHealth]
}

// #PodTemplateSpec is the Kubernetes API type k8s.io/api/core/v1.PodTemplateSpec.
#PodTemplateSpec: {
	metadata?: #ObjectMeta
	spec?: #PodSpec
}

// #PodVolumeHealth is the Kubernetes API type k8s.io/api/core/v1.PodVolumeHealth.
#PodVolumeHealth: {
	name?: string
	healthConditions?: [...#VolumeHealthCondition]
	lastTransitionTime?: string
}

// #PodsMetricSource is the Kubernetes API type k8s.io/api/autoscaling/v2.PodsMetricSource.
#PodsMetricSource: {
	metric?: #MetricIdentifier
	target?: #MetricTarget
}

// #PodsMetricStatus is the Kubernetes API type k8s.io/api/autoscaling/v2.PodsMetricStatus.
#PodsMetricStatus: {
	metric?: #MetricIdentifier
	current?: #MetricValueStatus
}

// #PortStatus is the Kubernetes API type k8s.io/api/core/v1.PortStatus.
#PortStatus: {
	port?: int
	protocol?: string
	error?: string
}

// #PortworxVolumeSource is the Kubernetes API type k8s.io/api/core/v1.PortworxVolumeSource.
#PortworxVolumeSource: {
	volumeID?: string
	fsType?: string
	readOnly?: bool
}

// #PreferredSchedulingTerm is the Kubernetes API type k8s.io/api/core/v1.PreferredSchedulingTerm.
#PreferredSchedulingTerm: {
	weight?: int
	preference?: #NodeSelectorTerm
}

// #Probe is the Kubernetes API type k8s.io/api/core/v1.Probe.
#Probe: {
	exec?: #ExecAction
	httpGet?: #HTTPGetAction
	tcpSocket?: #TCPSocketAction
	grpc?: #GRPCAction
	initialDelaySeconds?: int
	timeoutSeconds?: int
	periodSeconds?: int
	successThreshold?: int
	failureThreshold?: int
	terminationGracePeriodSeconds?: int
}

// #ProbeHandler is the Kubernetes API type k8s.io/api/core/v1.ProbeHandler.
#ProbeHandler: {
	exec?: #ExecAction
	httpGet?: #HTTPGetAction
	tcpSocket?: #TCPSocketAction
	grpc?: #GRPCAction
}

// #ProjectedVolumeSource is the Kubernetes API type k8s.io/api/core/v1.ProjectedVolumeSource.
#ProjectedVolumeSource: {
	sources?: [...#VolumeProjection]
	defaultMode?: int
	defaultUser?: int
}

// #QuobyteVolumeSource is the Kubernetes API type k8s.io/api/core/v1.QuobyteVolumeSource.
#QuobyteVolumeSource: {
	registry?: string
	volume?: string
	readOnly?: bool
	user?: string
	group?: string
	tenant?: string
}

// #RBDVolumeSource is the Kubernetes API type k8s.io/api/core/v1.RBDVolumeSource.
#RBDVolumeSource: {
	monitors?: [...string]
	image?: string
	fsType?: string
	pool?: string
	user?: string
	keyring?: string
	secretRef?: #LocalObjectReference
	readOnly?: bool
}

// #ResourceClaim is the Kubernetes API type k8s.io/api/core/v1.ResourceClaim.
#ResourceClaim: {
	name?: string
	request?: string
}

// #ResourceFieldSelector is the Kubernetes API type k8s.io/api/core/v1.ResourceFieldSelector.
#ResourceFieldSelector: {
	containerName?: string
	resource?: string
	divisor?: number | string
}

// #ResourceHealth is the Kubernetes API type k8s.io/api/core/v1.ResourceHealth.
#ResourceHealth: {
	resourceID?: string
	health?: string
	message?: string
}

// #ResourceMetricSource is the Kubernetes API type k8s.io/api/autoscaling/v2.ResourceMetricSource.
#ResourceMetricSource: {
	name?: string
	target?: #MetricTarget
}

// #ResourceMetricStatus is the Kubernetes API type k8s.io/api/autoscaling/v2.ResourceMetricStatus.
#ResourceMetricStatus: {
	name?: string
	current?: #MetricValueStatus
}

// #ResourceRequirements is the Kubernetes API type k8s.io/api/core/v1.ResourceRequirements.
#ResourceRequirements: {
	limits?: {[string]: number | string}
	requests?: {[string]: number | string}
	claims?: [...#ResourceClaim]
}

// #ResourceStatus is the Kubernetes API type k8s.io/api/core/v1.ResourceStatus.
#ResourceStatus: {
	name?: string
	resources?: [...#ResourceHealth]
}

// #RollingUpdateDaemonSet is the Kubernetes API type k8s.io/api/apps/v1.RollingUpdateDaemonSet.
#RollingUpdateDaemonSet: {
	maxUnavailable?: int | string
	maxSurge?: int | string
}

// #RollingUpdateDeployment is the Kubernetes API type k8s.io/api/apps/v1.RollingUpdateDeployment.
#RollingUpdateDeployment: {
	maxUnavailable?: int | string
	maxSurge?: int | string
}

// #RollingUpdateStatefulSetStrategy is the Kubernetes API type k8s.io/api/apps/v1.RollingUpdateStatefulSetStrategy.
#RollingUpdateStatefulSetStrategy: {
	partition?: int
	maxUnavailable?: int | string
}

// #SELinuxOptions is the Kubernetes API type k8s.io/api/core/v1.SELinuxOptions.
#SELinuxOptions: {
	user?: string
	role?: string
	type?: string
	level?: string
}

// #ScaleIOVolumeSource is the Kubernetes API type k8s.io/api/core/v1.ScaleIOVolumeSource.
#ScaleIOVolumeSource: {
	gateway?: string
	system?: string
	secretRef?: #LocalObjectReference
	sslEnabled?: bool
	protectionDomain?: string
	storagePool?: string
	storageMode?: string
	volumeName?: string
	fsType?: string
	readOnly?: bool
}

// #SeccompProfile is the Kubernetes API type k8s.io/api/core/v1.SeccompProfile.
#SeccompProfile: {
	type?: string
	localhostProfile?: string
}

// #Secret is the Kubernetes API type k8s.io/api/core/v1.Secret.
#Secret: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	immutable?: bool
	data?: {[string]: string}
	stringData?: {[string]: string}
	type?: string
}

// #SecretEnvSource is the Kubernetes API type k8s.io/api/core/v1.SecretEnvSource.
#SecretEnvSource: {
	name?: string
	optional?: bool
}

// #SecretKeySelector is the Kubernetes API type k8s.io/api/core/v1.SecretKeySelector.
#SecretKeySelector: {
	name?: string
	key?: string
	optional?: bool
}

// #SecretProjection is the Kubernetes API type k8s.io/api/core/v1.SecretProjection.
#SecretProjection: {
	name?: string
	items?: [...#KeyToPath]
	optional?: bool
}

// #SecretVolumeSource is the Kubernetes API type k8s.io/api/core/v1.SecretVolumeSource.
#SecretVolumeSource: {
	secretName?: string
	items?: [...#KeyToPath]
	defaultMode?: int
	optional?: bool
	defaultUser?: int
}

// #SecurityContext is the Kubernetes API type k8s.io/api/core/v1.SecurityContext.
#SecurityContext: {
	capabilities?: #Capabilities
	privileged?: bool
	seLinuxOptions?: #SELinuxOptions
	windowsOptions?: #WindowsSecurityContextOptions
	runAsUser?: int
	runAsGroup?: int
	runAsNonRoot?: bool
	readOnlyRootFilesystem?: bool
	allowPrivilegeEscalation?: bool
	procMount?: string
	seccompProfile?: #SeccompProfile
	appArmorProfile?: #AppArmorProfile
}

// #Service is the Kubernetes API type k8s.io/api/core/v1.Service.
#Service: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #ServiceSpec
	status?: #ServiceStatus
}

// #ServiceAccountTokenProjection is the Kubernetes API type k8s.io/api/core/v1.ServiceAccountTokenProjection.
#ServiceAccountTokenProjection: {
	audience?: string
	expirationSeconds?: int
	path?: string
	user?: int
}

// #ServiceBackendPort is the Kubernetes API type k8s.io/api/networking/v1.ServiceBackendPort.
#ServiceBackendPort: {
	name?: string
	number?: int
}

// #ServicePort is the Kubernetes API type k8s.io/api/core/v1.ServicePort.
#ServicePort: {
	name?: string
	protocol?: string
	appProtocol?: string
	port?: int
	targetPort?: int | string
	nodePort?: int
}

// #ServiceSpec is the Kubernetes API type k8s.io/api/core/v1.ServiceSpec.
#ServiceSpec: {
	ports?: [...#ServicePort]
	selector?: {[string]: string}
	clusterIP?: string
	clusterIPs?: [...string]
	type?: string
	externalIPs?: [...string]
	sessionAffinity?: string
	loadBalancerIP?: string
	loadBalancerSourceRanges?: [...string]
	externalName?: string
	externalTrafficPolicy?: string
	healthCheckNodePort?: int
	publishNotReadyAddresses?: bool
	sessionAffinityConfig?: #SessionAffinityConfig
	ipFamilies?: [...string]
	ipFamilyPolicy?: string
	allocateLoadBalancerNodePorts?: bool
	loadBalancerClass?: string
	internalTrafficPolicy?: string
	trafficDistribution?: string
}

// #ServiceStatus is the Kubernetes API type k8s.io/api/core/v1.ServiceStatus.
#ServiceStatus: {
	loadBalancer?: #LoadBalancerStatus
	conditions?: [...#Condition]
}

// #SessionAffinityConfig is the Kubernetes API type k8s.io/api/core/v1.SessionAffinityConfig.
#SessionAffinityConfig: {
	clientIP?: #ClientIPConfig
}

// #SleepAction is the Kubernetes API type k8s.io/api/core/v1.SleepAction.
#SleepAction: {
	seconds?: int
}

// #StatefulSet is the Kubernetes API type k8s.io/api/apps/v1.StatefulSet.
#StatefulSet: {
	apiVersion?: string
	kind?:       string
	metadata?: #ObjectMeta
	spec?: #StatefulSetSpec
	status?: #StatefulSetStatus
}

// #StatefulSetCondition is the Kubernetes API type k8s.io/api/apps/v1.StatefulSetCondition.
#StatefulSetCondition: {
	type?: string
	status?: string
	lastTransitionTime?: string
	reason?: string
	message?: string
}

// #StatefulSetOrdinals is the Kubernetes API type k8s.io/api/apps/v1.StatefulSetOrdinals.
#StatefulSetOrdinals: {
	start?: int
}

// #StatefulSetPersistentVolumeClaimRetentionPolicy is the Kubernetes API type k8s.io/api/apps/v1.StatefulSetPersistentVolumeClaimRetentionPolicy.
#StatefulSetPersistentVolumeClaimRetentionPolicy: {
	whenDeleted?: string
	whenScaled?: string
}

// #StatefulSetSpec is the Kubernetes API type k8s.io/api/apps/v1.StatefulSetSpec.
#StatefulSetSpec: {
	replicas?: int
	selector?: #LabelSelector
	template?: #PodTemplateSpec
	volumeClaimTemplates?: [...#PersistentVolumeClaim]
	serviceName?: string
	podManagementPolicy?: string
	updateStrategy?: #StatefulSetUpdateStrategy
	revisionHistoryLimit?: int
	minReadySeconds?: int
	persistentVolumeClaimRetentionPolicy?: #StatefulSetPersistentVolumeClaimRetentionPolicy
	ordinals?: #StatefulSetOrdinals
}

// #StatefulSetStatus is the Kubernetes API type k8s.io/api/apps/v1.StatefulSetStatus.
#StatefulSetStatus: {
	observedGeneration?: int
	replicas?: int
	readyReplicas?: int
	currentReplicas?: int
	updatedReplicas?: int
	currentRevision?: string
	updateRevision?: string
	collisionCount?: int
	conditions?: [...#StatefulSetCondition]
	availableReplicas?: int
}

// #StatefulSetUpdateStrategy is the Kubernetes API type k8s.io/api/apps/v1.StatefulSetUpdateStrategy.
#StatefulSetUpdateStrategy: {
	type?: string
	rollingUpdate?: #RollingUpdateStatefulSetStrategy
}

// #StorageOSVolumeSource is the Kubernetes API type k8s.io/api/core/v1.StorageOSVolumeSource.
#StorageOSVolumeSource: {
	volumeName?: string
	volumeNamespace?: string
	fsType?: string
	readOnly?: bool
	secretRef?: #LocalObjectReference
}

// #SuccessPolicy is the Kubernetes API type k8s.io/api/batch/v1.SuccessPolicy.
#SuccessPolicy: {
	rules?: [...#SuccessPolicyRule]
}

// #SuccessPolicyRule is the Kubernetes API type k8s.io/api/batch/v1.SuccessPolicyRule.
#SuccessPolicyRule: {
	succeededIndexes?: string
	succeededCount?: int
}

// #Sysctl is the Kubernetes API type k8s.io/api/core/v1.Sysctl.
#Sysctl: {
	name?: string
	value?: string
}

// #TCPSocketAction is the Kubernetes API type k8s.io/api/core/v1.TCPSocketAction.
#TCPSocketAction: {
	port?: int | string
	host?: string
}

// #Toleration is the Kubernetes API type k8s.io/api/core/v1.Toleration.
#Toleration: {
	key?: string
	operator?: string
	value?: string
	effect?: string
	tolerationSeconds?: int
}

// #TopologyConstraint is the Kubernetes API type k8s.io/api/scheduling/v1alpha3.TopologyConstraint.
#TopologyConstraint: {
	key?: string
}

// #TopologySpreadConstraint is the Kubernetes API type k8s.io/api/core/v1.TopologySpreadConstraint.
#TopologySpreadConstraint: {
	maxSkew?: int
	topologyKey?: string
	whenUnsatisfiable?: string
	labelSelector?: #LabelSelector
	minDomains?: int
	nodeAffinityPolicy?: string
	nodeTaintsPolicy?: string
	matchLabelKeys?: [...string]
}

// #TypeMeta is the Kubernetes API type k8s.io/apimachinery/pkg/apis/meta/v1.TypeMeta.
#TypeMeta: {
	kind?: string
	apiVersion?: string
}

// #TypedLocalObjectReference is the Kubernetes API type k8s.io/api/core/v1.TypedLocalObjectReference.
#TypedLocalObjectReference: {
	apiGroup?: string
	kind?: string
	name?: string
}

// #TypedObjectReference is the Kubernetes API type k8s.io/api/core/v1.TypedObjectReference.
#TypedObjectReference: {
	apiGroup?: string
	kind?: string
	name?: string
	namespace?: string
}

// #UncountedTerminatedPods is the Kubernetes API type k8s.io/api/batch/v1.UncountedTerminatedPods.
#UncountedTerminatedPods: {
	succeeded?: [...string]
	failed?: [...string]
}

// #Volume is the Kubernetes API type k8s.io/api/core/v1.Volume.
#Volume: {
	name?: string
	hostPath?: #HostPathVolumeSource
	emptyDir?: #EmptyDirVolumeSource
	gcePersistentDisk?: #GCEPersistentDiskVolumeSource
	awsElasticBlockStore?: #AWSElasticBlockStoreVolumeSource
	gitRepo?: #GitRepoVolumeSource
	secret?: #SecretVolumeSource
	nfs?: #NFSVolumeSource
	iscsi?: #ISCSIVolumeSource
	glusterfs?: #GlusterfsVolumeSource
	persistentVolumeClaim?: #PersistentVolumeClaimVolumeSource
	rbd?: #RBDVolumeSource
	flexVolume?: #FlexVolumeSource
	cinder?: #CinderVolumeSource
	cephfs?: #CephFSVolumeSource
	flocker?: #FlockerVolumeSource
	downwardAPI?: #DownwardAPIVolumeSource
	fc?: #FCVolumeSource
	azureFile?: #AzureFileVolumeSource
	configMap?: #ConfigMapVolumeSource
	vsphereVolume?: #VsphereVirtualDiskVolumeSource
	quobyte?: #QuobyteVolumeSource
	azureDisk?: #AzureDiskVolumeSource
	photonPersistentDisk?: #PhotonPersistentDiskVolumeSource
	projected?: #ProjectedVolumeSource
	portworxVolume?: #PortworxVolumeSource
	scaleIO?: #ScaleIOVolumeSource
	storageos?: #StorageOSVolumeSource
	csi?: #CSIVolumeSource
	ephemeral?: #EphemeralVolumeSource
	image?: #ImageVolumeSource
}

// #VolumeDevice is the Kubernetes API type k8s.io/api/core/v1.VolumeDevice.
#VolumeDevice: {
	name?: string
	devicePath?: string
}

// #VolumeHealthCondition is the Kubernetes API type k8s.io/api/core/v1.VolumeHealthCondition.
#VolumeHealthCondition: {
	status?: string
	reason?: string
	message?: string
}

// #VolumeHealthStatus is the Kubernetes API type k8s.io/api/core/v1.VolumeHealthStatus.
#VolumeHealthStatus: {
	healthConditions?: [...#VolumeHealthCondition]
	lastTransitionTime?: string
}

// #VolumeMount is the Kubernetes API type k8s.io/api/core/v1.VolumeMount.
#VolumeMount: {
	name?: string
	readOnly?: bool
	recursiveReadOnly?: string
	mountPath?: string
	subPath?: string
	mountPropagation?: string
	subPathExpr?: string
	bindMountOptions?: [...string]
}

// #VolumeMountStatus is the Kubernetes API type k8s.io/api/core/v1.VolumeMountStatus.
#VolumeMountStatus: {
	name?: string
	mountPath?: string
	readOnly?: bool
	recursiveReadOnly?: string
	volumeStatus?: #VolumeStatus
}

// #VolumeProjection is the Kubernetes API type k8s.io/api/core/v1.VolumeProjection.
#VolumeProjection: {
	secret?: #SecretProjection
	downwardAPI?: #DownwardAPIProjection
	configMap?: #ConfigMapProjection
	serviceAccountToken?: #ServiceAccountTokenProjection
	clusterTrustBundle?: #ClusterTrustBundleProjection
	podCertificate?: #PodCertificateProjection
}

// #VolumeResourceRequirements is the Kubernetes API type k8s.io/api/core/v1.VolumeResourceRequirements.
#VolumeResourceRequirements: {
	limits?: {[string]: number | string}
	requests?: {[string]: number | string}
}

// #VolumeSource is the Kubernetes API type k8s.io/api/core/v1.VolumeSource.
#VolumeSource: {
	hostPath?: #HostPathVolumeSource
	emptyDir?: #EmptyDirVolumeSource
	gcePersistentDisk?: #GCEPersistentDiskVolumeSource
	awsElasticBlockStore?: #AWSElasticBlockStoreVolumeSource
	gitRepo?: #GitRepoVolumeSource
	secret?: #SecretVolumeSource
	nfs?: #NFSVolumeSource
	iscsi?: #ISCSIVolumeSource
	glusterfs?: #GlusterfsVolumeSource
	persistentVolumeClaim?: #PersistentVolumeClaimVolumeSource
	rbd?: #RBDVolumeSource
	flexVolume?: #FlexVolumeSource
	cinder?: #CinderVolumeSource
	cephfs?: #CephFSVolumeSource
	flocker?: #FlockerVolumeSource
	downwardAPI?: #DownwardAPIVolumeSource
	fc?: #FCVolumeSource
	azureFile?: #AzureFileVolumeSource
	configMap?: #ConfigMapVolumeSource
	vsphereVolume?: #VsphereVirtualDiskVolumeSource
	quobyte?: #QuobyteVolumeSource
	azureDisk?: #AzureDiskVolumeSource
	photonPersistentDisk?: #PhotonPersistentDiskVolumeSource
	projected?: #ProjectedVolumeSource
	portworxVolume?: #PortworxVolumeSource
	scaleIO?: #ScaleIOVolumeSource
	storageos?: #StorageOSVolumeSource
	csi?: #CSIVolumeSource
	ephemeral?: #EphemeralVolumeSource
	image?: #ImageVolumeSource
}

// #VolumeStatus is the Kubernetes API type k8s.io/api/core/v1.VolumeStatus.
#VolumeStatus: {
	image?: #ImageVolumeStatus
}

// #VsphereVirtualDiskVolumeSource is the Kubernetes API type k8s.io/api/core/v1.VsphereVirtualDiskVolumeSource.
#VsphereVirtualDiskVolumeSource: {
	volumePath?: string
	fsType?: string
	storagePolicyName?: string
	storagePolicyID?: string
}

// #WeightedPodAffinityTerm is the Kubernetes API type k8s.io/api/core/v1.WeightedPodAffinityTerm.
#WeightedPodAffinityTerm: {
	weight?: int
	podAffinityTerm?: #PodAffinityTerm
}

// #WindowsSecurityContextOptions is the Kubernetes API type k8s.io/api/core/v1.WindowsSecurityContextOptions.
#WindowsSecurityContextOptions: {
	gmsaCredentialSpecName?: string
	gmsaCredentialSpec?: string
	runAsUserName?: string
	hostProcess?: bool
}

// #WorkloadPodGroupAllDisruptionMode is the Kubernetes API type k8s.io/api/scheduling/v1alpha3.WorkloadPodGroupAllDisruptionMode.
#WorkloadPodGroupAllDisruptionMode: {
}

// #WorkloadPodGroupBasicSchedulingPolicy is the Kubernetes API type k8s.io/api/scheduling/v1alpha3.WorkloadPodGroupBasicSchedulingPolicy.
#WorkloadPodGroupBasicSchedulingPolicy: {
}

// #WorkloadPodGroupDisruptionMode is the Kubernetes API type k8s.io/api/scheduling/v1alpha3.WorkloadPodGroupDisruptionMode.
#WorkloadPodGroupDisruptionMode: {
	single?: #WorkloadPodGroupSingleDisruptionMode
	all?: #WorkloadPodGroupAllDisruptionMode
}

// #WorkloadPodGroupGangSchedulingPolicy is the Kubernetes API type k8s.io/api/scheduling/v1alpha3.WorkloadPodGroupGangSchedulingPolicy.
#WorkloadPodGroupGangSchedulingPolicy: {
	minCount?: int
}

// #WorkloadPodGroupResourceClaim is the Kubernetes API type k8s.io/api/scheduling/v1alpha3.WorkloadPodGroupResourceClaim.
#WorkloadPodGroupResourceClaim: {
	name?: string
	resourceClaimName?: string
	resourceClaimTemplateName?: string
}

// #WorkloadPodGroupSchedulingConstraints is the Kubernetes API type k8s.io/api/scheduling/v1alpha3.WorkloadPodGroupSchedulingConstraints.
#WorkloadPodGroupSchedulingConstraints: {
	topology?: [...#TopologyConstraint]
}

// #WorkloadPodGroupSchedulingPolicy is the Kubernetes API type k8s.io/api/scheduling/v1alpha3.WorkloadPodGroupSchedulingPolicy.
#WorkloadPodGroupSchedulingPolicy: {
	basic?: #WorkloadPodGroupBasicSchedulingPolicy
	gang?: #WorkloadPodGroupGangSchedulingPolicy
}

// #WorkloadPodGroupSingleDisruptionMode is the Kubernetes API type k8s.io/api/scheduling/v1alpha3.WorkloadPodGroupSingleDisruptionMode.
#WorkloadPodGroupSingleDisruptionMode: {
}
