# Code generated from the Kubernetes API types; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .core import Action, IntOrString, Ref, TypeOf, Val


@dataclass
class AWSElasticBlockStoreVolumeSource:
    """AWSElasticBlockStoreVolumeSource is the Kubernetes API type, every field taking a Val."""

    volumeID: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    partition: Optional[Val[int]] = None
    readOnly: Optional[Val[bool]] = None


class AWSElasticBlockStoreVolumeSourceRef(Ref["AWSElasticBlockStoreVolumeSource"]):
    """Reads a AWSElasticBlockStoreVolumeSource through its fields."""

    @property
    def volumeID(self) -> Ref[str]:
        return Ref(self._child("volumeID"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def partition(self) -> Ref[int]:
        return Ref(self._child("partition"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class Affinity:
    """Affinity is the Kubernetes API type, every field taking a Val."""

    nodeAffinity: Optional[Val[NodeAffinity]] = None
    podAffinity: Optional[Val[PodAffinity]] = None
    podAntiAffinity: Optional[Val[PodAntiAffinity]] = None


class AffinityRef(Ref["Affinity"]):
    """Reads a Affinity through its fields."""

    @property
    def nodeAffinity(self) -> NodeAffinityRef:
        return NodeAffinityRef(self._child("nodeAffinity"))

    @property
    def podAffinity(self) -> PodAffinityRef:
        return PodAffinityRef(self._child("podAffinity"))

    @property
    def podAntiAffinity(self) -> PodAntiAffinityRef:
        return PodAntiAffinityRef(self._child("podAntiAffinity"))


@dataclass
class AppArmorProfile:
    """AppArmorProfile is the Kubernetes API type, every field taking a Val."""

    type: Optional[Val[str]] = None
    localhostProfile: Optional[Val[str]] = None


class AppArmorProfileRef(Ref["AppArmorProfile"]):
    """Reads a AppArmorProfile through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def localhostProfile(self) -> Ref[str]:
        return Ref(self._child("localhostProfile"))


@dataclass
class AzureDiskVolumeSource:
    """AzureDiskVolumeSource is the Kubernetes API type, every field taking a Val."""

    diskName: Optional[Val[str]] = None
    diskURI: Optional[Val[str]] = None
    cachingMode: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None
    kind: Optional[Val[str]] = None


class AzureDiskVolumeSourceRef(Ref["AzureDiskVolumeSource"]):
    """Reads a AzureDiskVolumeSource through its fields."""

    @property
    def diskName(self) -> Ref[str]:
        return Ref(self._child("diskName"))

    @property
    def diskURI(self) -> Ref[str]:
        return Ref(self._child("diskURI"))

    @property
    def cachingMode(self) -> Ref[str]:
        return Ref(self._child("cachingMode"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))


@dataclass
class AzureFileVolumeSource:
    """AzureFileVolumeSource is the Kubernetes API type, every field taking a Val."""

    secretName: Optional[Val[str]] = None
    shareName: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None


class AzureFileVolumeSourceRef(Ref["AzureFileVolumeSource"]):
    """Reads a AzureFileVolumeSource through its fields."""

    @property
    def secretName(self) -> Ref[str]:
        return Ref(self._child("secretName"))

    @property
    def shareName(self) -> Ref[str]:
        return Ref(self._child("shareName"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class CSIVolumeSource:
    """CSIVolumeSource is the Kubernetes API type, every field taking a Val."""

    driver: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None
    fsType: Optional[Val[str]] = None
    volumeAttributes: Optional[Val[Mapping[str, Val[str]]]] = None
    nodePublishSecretRef: Optional[Val[LocalObjectReference]] = None


class CSIVolumeSourceRef(Ref["CSIVolumeSource"]):
    """Reads a CSIVolumeSource through its fields."""

    @property
    def driver(self) -> Ref[str]:
        return Ref(self._child("driver"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def volumeAttributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("volumeAttributes"))

    @property
    def nodePublishSecretRef(self) -> LocalObjectReferenceRef:
        return LocalObjectReferenceRef(self._child("nodePublishSecretRef"))


@dataclass
class Capabilities:
    """Capabilities is the Kubernetes API type, every field taking a Val."""

    add: Optional[Val[Sequence[Val[str]]]] = None
    drop: Optional[Val[Sequence[Val[str]]]] = None


class CapabilitiesRef(Ref["Capabilities"]):
    """Reads a Capabilities through its fields."""

    @property
    def add(self) -> Ref[Sequence[str]]:
        return Ref(self._child("add"))

    @property
    def drop(self) -> Ref[Sequence[str]]:
        return Ref(self._child("drop"))


@dataclass
class CephFSVolumeSource:
    """CephFSVolumeSource is the Kubernetes API type, every field taking a Val."""

    monitors: Optional[Val[Sequence[Val[str]]]] = None
    path: Optional[Val[str]] = None
    user: Optional[Val[str]] = None
    secretFile: Optional[Val[str]] = None
    secretRef: Optional[Val[LocalObjectReference]] = None
    readOnly: Optional[Val[bool]] = None


class CephFSVolumeSourceRef(Ref["CephFSVolumeSource"]):
    """Reads a CephFSVolumeSource through its fields."""

    @property
    def monitors(self) -> Ref[Sequence[str]]:
        return Ref(self._child("monitors"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def user(self) -> Ref[str]:
        return Ref(self._child("user"))

    @property
    def secretFile(self) -> Ref[str]:
        return Ref(self._child("secretFile"))

    @property
    def secretRef(self) -> LocalObjectReferenceRef:
        return LocalObjectReferenceRef(self._child("secretRef"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class CinderVolumeSource:
    """CinderVolumeSource is the Kubernetes API type, every field taking a Val."""

    volumeID: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None
    secretRef: Optional[Val[LocalObjectReference]] = None


class CinderVolumeSourceRef(Ref["CinderVolumeSource"]):
    """Reads a CinderVolumeSource through its fields."""

    @property
    def volumeID(self) -> Ref[str]:
        return Ref(self._child("volumeID"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def secretRef(self) -> LocalObjectReferenceRef:
        return LocalObjectReferenceRef(self._child("secretRef"))


@dataclass
class ClientIPConfig:
    """ClientIPConfig is the Kubernetes API type, every field taking a Val."""

    timeoutSeconds: Optional[Val[int]] = None


class ClientIPConfigRef(Ref["ClientIPConfig"]):
    """Reads a ClientIPConfig through its fields."""

    @property
    def timeoutSeconds(self) -> Ref[int]:
        return Ref(self._child("timeoutSeconds"))


@dataclass
class ClusterTrustBundleProjection:
    """ClusterTrustBundleProjection is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    signerName: Optional[Val[str]] = None
    labelSelector: Optional[Val[LabelSelector]] = None
    optional: Optional[Val[bool]] = None
    path: Optional[Val[str]] = None
    user: Optional[Val[int]] = None


class ClusterTrustBundleProjectionRef(Ref["ClusterTrustBundleProjection"]):
    """Reads a ClusterTrustBundleProjection through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def signerName(self) -> Ref[str]:
        return Ref(self._child("signerName"))

    @property
    def labelSelector(self) -> LabelSelectorRef:
        return LabelSelectorRef(self._child("labelSelector"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def user(self) -> Ref[int]:
        return Ref(self._child("user"))


@dataclass
class Condition:
    """Condition is the Kubernetes API type, every field taking a Val."""

    type: Optional[Val[str]] = None
    status: Optional[Val[str]] = None
    observedGeneration: Optional[Val[int]] = None
    lastTransitionTime: Optional[Val[str]] = None
    reason: Optional[Val[str]] = None
    message: Optional[Val[str]] = None


class ConditionRef(Ref["Condition"]):
    """Reads a Condition through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def status(self) -> Ref[str]:
        return Ref(self._child("status"))

    @property
    def observedGeneration(self) -> Ref[int]:
        return Ref(self._child("observedGeneration"))

    @property
    def lastTransitionTime(self) -> Ref[str]:
        return Ref(self._child("lastTransitionTime"))

    @property
    def reason(self) -> Ref[str]:
        return Ref(self._child("reason"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class ConfigMap:
    """ConfigMap is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[ObjectMeta]] = None
    immutable: Optional[Val[bool]] = None
    data: Optional[Val[Mapping[str, Val[str]]]] = None
    binaryData: Optional[Val[Mapping[str, Val[str]]]] = None


class ConfigMapRef(Ref["ConfigMap"]):
    """Reads a ConfigMap through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def immutable(self) -> Ref[bool]:
        return Ref(self._child("immutable"))

    @property
    def data(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("data"))

    @property
    def binaryData(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("binaryData"))


@dataclass
class ConfigMapEnvSource:
    """ConfigMapEnvSource is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    optional: Optional[Val[bool]] = None


class ConfigMapEnvSourceRef(Ref["ConfigMapEnvSource"]):
    """Reads a ConfigMapEnvSource through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))


@dataclass
class ConfigMapKeySelector:
    """ConfigMapKeySelector is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    key: Optional[Val[str]] = None
    optional: Optional[Val[bool]] = None


class ConfigMapKeySelectorRef(Ref["ConfigMapKeySelector"]):
    """Reads a ConfigMapKeySelector through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))


@dataclass
class ConfigMapProjection:
    """ConfigMapProjection is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    items: Optional[Val[Sequence[Val[KeyToPath]]]] = None
    optional: Optional[Val[bool]] = None


class ConfigMapProjectionRef(Ref["ConfigMapProjection"]):
    """Reads a ConfigMapProjection through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def items(self) -> Ref[Sequence[KeyToPath]]:
        return Ref(self._child("items"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))


@dataclass
class ConfigMapVolumeSource:
    """ConfigMapVolumeSource is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    items: Optional[Val[Sequence[Val[KeyToPath]]]] = None
    defaultMode: Optional[Val[int]] = None
    optional: Optional[Val[bool]] = None
    defaultUser: Optional[Val[int]] = None


class ConfigMapVolumeSourceRef(Ref["ConfigMapVolumeSource"]):
    """Reads a ConfigMapVolumeSource through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def items(self) -> Ref[Sequence[KeyToPath]]:
        return Ref(self._child("items"))

    @property
    def defaultMode(self) -> Ref[int]:
        return Ref(self._child("defaultMode"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))

    @property
    def defaultUser(self) -> Ref[int]:
        return Ref(self._child("defaultUser"))


@dataclass
class Container:
    """Container is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    image: Optional[Val[str]] = None
    command: Optional[Val[Sequence[Val[str]]]] = None
    args: Optional[Val[Sequence[Val[str]]]] = None
    workingDir: Optional[Val[str]] = None
    ports: Optional[Val[Sequence[Val[ContainerPort]]]] = None
    envFrom: Optional[Val[Sequence[Val[EnvFromSource]]]] = None
    env: Optional[Val[Sequence[Val[EnvVar]]]] = None
    resources: Optional[Val[ResourceRequirements]] = None
    resizePolicy: Optional[Val[Sequence[Val[ContainerResizePolicy]]]] = None
    restartPolicy: Optional[Val[str]] = None
    restartPolicyRules: Optional[Val[Sequence[Val[ContainerRestartRule]]]] = None
    volumeMounts: Optional[Val[Sequence[Val[VolumeMount]]]] = None
    volumeDevices: Optional[Val[Sequence[Val[VolumeDevice]]]] = None
    livenessProbe: Optional[Val[Probe]] = None
    readinessProbe: Optional[Val[Probe]] = None
    startupProbe: Optional[Val[Probe]] = None
    lifecycle: Optional[Val[Lifecycle]] = None
    terminationMessagePath: Optional[Val[str]] = None
    terminationMessagePolicy: Optional[Val[str]] = None
    imagePullPolicy: Optional[Val[str]] = None
    securityContext: Optional[Val[SecurityContext]] = None
    stdin: Optional[Val[bool]] = None
    stdinOnce: Optional[Val[bool]] = None
    tty: Optional[Val[bool]] = None


class ContainerRef(Ref["Container"]):
    """Reads a Container through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def image(self) -> Ref[str]:
        return Ref(self._child("image"))

    @property
    def command(self) -> Ref[Sequence[str]]:
        return Ref(self._child("command"))

    @property
    def args(self) -> Ref[Sequence[str]]:
        return Ref(self._child("args"))

    @property
    def workingDir(self) -> Ref[str]:
        return Ref(self._child("workingDir"))

    @property
    def ports(self) -> Ref[Sequence[ContainerPort]]:
        return Ref(self._child("ports"))

    @property
    def envFrom(self) -> Ref[Sequence[EnvFromSource]]:
        return Ref(self._child("envFrom"))

    @property
    def env(self) -> Ref[Sequence[EnvVar]]:
        return Ref(self._child("env"))

    @property
    def resources(self) -> ResourceRequirementsRef:
        return ResourceRequirementsRef(self._child("resources"))

    @property
    def resizePolicy(self) -> Ref[Sequence[ContainerResizePolicy]]:
        return Ref(self._child("resizePolicy"))

    @property
    def restartPolicy(self) -> Ref[str]:
        return Ref(self._child("restartPolicy"))

    @property
    def restartPolicyRules(self) -> Ref[Sequence[ContainerRestartRule]]:
        return Ref(self._child("restartPolicyRules"))

    @property
    def volumeMounts(self) -> Ref[Sequence[VolumeMount]]:
        return Ref(self._child("volumeMounts"))

    @property
    def volumeDevices(self) -> Ref[Sequence[VolumeDevice]]:
        return Ref(self._child("volumeDevices"))

    @property
    def livenessProbe(self) -> ProbeRef:
        return ProbeRef(self._child("livenessProbe"))

    @property
    def readinessProbe(self) -> ProbeRef:
        return ProbeRef(self._child("readinessProbe"))

    @property
    def startupProbe(self) -> ProbeRef:
        return ProbeRef(self._child("startupProbe"))

    @property
    def lifecycle(self) -> LifecycleRef:
        return LifecycleRef(self._child("lifecycle"))

    @property
    def terminationMessagePath(self) -> Ref[str]:
        return Ref(self._child("terminationMessagePath"))

    @property
    def terminationMessagePolicy(self) -> Ref[str]:
        return Ref(self._child("terminationMessagePolicy"))

    @property
    def imagePullPolicy(self) -> Ref[str]:
        return Ref(self._child("imagePullPolicy"))

    @property
    def securityContext(self) -> SecurityContextRef:
        return SecurityContextRef(self._child("securityContext"))

    @property
    def stdin(self) -> Ref[bool]:
        return Ref(self._child("stdin"))

    @property
    def stdinOnce(self) -> Ref[bool]:
        return Ref(self._child("stdinOnce"))

    @property
    def tty(self) -> Ref[bool]:
        return Ref(self._child("tty"))


@dataclass
class ContainerExtendedResourceRequest:
    """ContainerExtendedResourceRequest is the Kubernetes API type, every field taking a Val."""

    containerName: Optional[Val[str]] = None
    resourceName: Optional[Val[str]] = None
    requestName: Optional[Val[str]] = None


class ContainerExtendedResourceRequestRef(Ref["ContainerExtendedResourceRequest"]):
    """Reads a ContainerExtendedResourceRequest through its fields."""

    @property
    def containerName(self) -> Ref[str]:
        return Ref(self._child("containerName"))

    @property
    def resourceName(self) -> Ref[str]:
        return Ref(self._child("resourceName"))

    @property
    def requestName(self) -> Ref[str]:
        return Ref(self._child("requestName"))


@dataclass
class ContainerPort:
    """ContainerPort is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    hostPort: Optional[Val[int]] = None
    containerPort: Optional[Val[int]] = None
    protocol: Optional[Val[str]] = None
    hostIP: Optional[Val[str]] = None


class ContainerPortRef(Ref["ContainerPort"]):
    """Reads a ContainerPort through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def hostPort(self) -> Ref[int]:
        return Ref(self._child("hostPort"))

    @property
    def containerPort(self) -> Ref[int]:
        return Ref(self._child("containerPort"))

    @property
    def protocol(self) -> Ref[str]:
        return Ref(self._child("protocol"))

    @property
    def hostIP(self) -> Ref[str]:
        return Ref(self._child("hostIP"))


@dataclass
class ContainerResizePolicy:
    """ContainerResizePolicy is the Kubernetes API type, every field taking a Val."""

    resourceName: Optional[Val[str]] = None
    restartPolicy: Optional[Val[str]] = None


class ContainerResizePolicyRef(Ref["ContainerResizePolicy"]):
    """Reads a ContainerResizePolicy through its fields."""

    @property
    def resourceName(self) -> Ref[str]:
        return Ref(self._child("resourceName"))

    @property
    def restartPolicy(self) -> Ref[str]:
        return Ref(self._child("restartPolicy"))


@dataclass
class ContainerRestartRule:
    """ContainerRestartRule is the Kubernetes API type, every field taking a Val."""

    action: Optional[Val[str]] = None
    exitCodes: Optional[Val[ContainerRestartRuleOnExitCodes]] = None


class ContainerRestartRuleRef(Ref["ContainerRestartRule"]):
    """Reads a ContainerRestartRule through its fields."""

    @property
    def action(self) -> Ref[str]:
        return Ref(self._child("action"))

    @property
    def exitCodes(self) -> ContainerRestartRuleOnExitCodesRef:
        return ContainerRestartRuleOnExitCodesRef(self._child("exitCodes"))


@dataclass
class ContainerRestartRuleOnExitCodes:
    """ContainerRestartRuleOnExitCodes is the Kubernetes API type, every field taking a Val."""

    operator: Optional[Val[str]] = None
    values: Optional[Val[Sequence[Val[int]]]] = None


class ContainerRestartRuleOnExitCodesRef(Ref["ContainerRestartRuleOnExitCodes"]):
    """Reads a ContainerRestartRuleOnExitCodes through its fields."""

    @property
    def operator(self) -> Ref[str]:
        return Ref(self._child("operator"))

    @property
    def values(self) -> Ref[Sequence[int]]:
        return Ref(self._child("values"))


@dataclass
class ContainerState:
    """ContainerState is the Kubernetes API type, every field taking a Val."""

    waiting: Optional[Val[ContainerStateWaiting]] = None
    running: Optional[Val[ContainerStateRunning]] = None
    terminated: Optional[Val[ContainerStateTerminated]] = None


class ContainerStateRef(Ref["ContainerState"]):
    """Reads a ContainerState through its fields."""

    @property
    def waiting(self) -> ContainerStateWaitingRef:
        return ContainerStateWaitingRef(self._child("waiting"))

    @property
    def running(self) -> ContainerStateRunningRef:
        return ContainerStateRunningRef(self._child("running"))

    @property
    def terminated(self) -> ContainerStateTerminatedRef:
        return ContainerStateTerminatedRef(self._child("terminated"))


@dataclass
class ContainerStateRunning:
    """ContainerStateRunning is the Kubernetes API type, every field taking a Val."""

    startedAt: Optional[Val[str]] = None


class ContainerStateRunningRef(Ref["ContainerStateRunning"]):
    """Reads a ContainerStateRunning through its fields."""

    @property
    def startedAt(self) -> Ref[str]:
        return Ref(self._child("startedAt"))


@dataclass
class ContainerStateTerminated:
    """ContainerStateTerminated is the Kubernetes API type, every field taking a Val."""

    exitCode: Optional[Val[int]] = None
    signal: Optional[Val[int]] = None
    reason: Optional[Val[str]] = None
    message: Optional[Val[str]] = None
    startedAt: Optional[Val[str]] = None
    finishedAt: Optional[Val[str]] = None
    containerID: Optional[Val[str]] = None


class ContainerStateTerminatedRef(Ref["ContainerStateTerminated"]):
    """Reads a ContainerStateTerminated through its fields."""

    @property
    def exitCode(self) -> Ref[int]:
        return Ref(self._child("exitCode"))

    @property
    def signal(self) -> Ref[int]:
        return Ref(self._child("signal"))

    @property
    def reason(self) -> Ref[str]:
        return Ref(self._child("reason"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))

    @property
    def startedAt(self) -> Ref[str]:
        return Ref(self._child("startedAt"))

    @property
    def finishedAt(self) -> Ref[str]:
        return Ref(self._child("finishedAt"))

    @property
    def containerID(self) -> Ref[str]:
        return Ref(self._child("containerID"))


@dataclass
class ContainerStateWaiting:
    """ContainerStateWaiting is the Kubernetes API type, every field taking a Val."""

    reason: Optional[Val[str]] = None
    message: Optional[Val[str]] = None


class ContainerStateWaitingRef(Ref["ContainerStateWaiting"]):
    """Reads a ContainerStateWaiting through its fields."""

    @property
    def reason(self) -> Ref[str]:
        return Ref(self._child("reason"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class ContainerStatus:
    """ContainerStatus is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    state: Optional[Val[ContainerState]] = None
    lastState: Optional[Val[ContainerState]] = None
    ready: Optional[Val[bool]] = None
    restartCount: Optional[Val[int]] = None
    image: Optional[Val[str]] = None
    imageID: Optional[Val[str]] = None
    containerID: Optional[Val[str]] = None
    started: Optional[Val[bool]] = None
    allocatedResources: Optional[Val[Mapping[str, Val[str]]]] = None
    resources: Optional[Val[ResourceRequirements]] = None
    volumeMounts: Optional[Val[Sequence[Val[VolumeMountStatus]]]] = None
    user: Optional[Val[ContainerUser]] = None
    allocatedResourcesStatus: Optional[Val[Sequence[Val[ResourceStatus]]]] = None
    stopSignal: Optional[Val[str]] = None


class ContainerStatusRef(Ref["ContainerStatus"]):
    """Reads a ContainerStatus through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def state(self) -> ContainerStateRef:
        return ContainerStateRef(self._child("state"))

    @property
    def lastState(self) -> ContainerStateRef:
        return ContainerStateRef(self._child("lastState"))

    @property
    def ready(self) -> Ref[bool]:
        return Ref(self._child("ready"))

    @property
    def restartCount(self) -> Ref[int]:
        return Ref(self._child("restartCount"))

    @property
    def image(self) -> Ref[str]:
        return Ref(self._child("image"))

    @property
    def imageID(self) -> Ref[str]:
        return Ref(self._child("imageID"))

    @property
    def containerID(self) -> Ref[str]:
        return Ref(self._child("containerID"))

    @property
    def started(self) -> Ref[bool]:
        return Ref(self._child("started"))

    @property
    def allocatedResources(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("allocatedResources"))

    @property
    def resources(self) -> ResourceRequirementsRef:
        return ResourceRequirementsRef(self._child("resources"))

    @property
    def volumeMounts(self) -> Ref[Sequence[VolumeMountStatus]]:
        return Ref(self._child("volumeMounts"))

    @property
    def user(self) -> ContainerUserRef:
        return ContainerUserRef(self._child("user"))

    @property
    def allocatedResourcesStatus(self) -> Ref[Sequence[ResourceStatus]]:
        return Ref(self._child("allocatedResourcesStatus"))

    @property
    def stopSignal(self) -> Ref[str]:
        return Ref(self._child("stopSignal"))


@dataclass
class ContainerUser:
    """ContainerUser is the Kubernetes API type, every field taking a Val."""

    linux: Optional[Val[LinuxContainerUser]] = None


class ContainerUserRef(Ref["ContainerUser"]):
    """Reads a ContainerUser through its fields."""

    @property
    def linux(self) -> LinuxContainerUserRef:
        return LinuxContainerUserRef(self._child("linux"))


@dataclass
class Deployment:
    """Deployment is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[ObjectMeta]] = None
    spec: Optional[Val[DeploymentSpec]] = None
    status: Optional[Val[DeploymentStatus]] = None


class DeploymentRef(Ref["Deployment"]):
    """Reads a Deployment through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def spec(self) -> DeploymentSpecRef:
        return DeploymentSpecRef(self._child("spec"))

    @property
    def status(self) -> DeploymentStatusRef:
        return DeploymentStatusRef(self._child("status"))


@dataclass
class DeploymentCondition:
    """DeploymentCondition is the Kubernetes API type, every field taking a Val."""

    type: Optional[Val[str]] = None
    status: Optional[Val[str]] = None
    lastUpdateTime: Optional[Val[str]] = None
    lastTransitionTime: Optional[Val[str]] = None
    reason: Optional[Val[str]] = None
    message: Optional[Val[str]] = None


class DeploymentConditionRef(Ref["DeploymentCondition"]):
    """Reads a DeploymentCondition through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def status(self) -> Ref[str]:
        return Ref(self._child("status"))

    @property
    def lastUpdateTime(self) -> Ref[str]:
        return Ref(self._child("lastUpdateTime"))

    @property
    def lastTransitionTime(self) -> Ref[str]:
        return Ref(self._child("lastTransitionTime"))

    @property
    def reason(self) -> Ref[str]:
        return Ref(self._child("reason"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class DeploymentSpec:
    """DeploymentSpec is the Kubernetes API type, every field taking a Val."""

    replicas: Optional[Val[int]] = None
    selector: Optional[Val[LabelSelector]] = None
    template: Optional[Val[PodTemplateSpec]] = None
    strategy: Optional[Val[DeploymentStrategy]] = None
    minReadySeconds: Optional[Val[int]] = None
    revisionHistoryLimit: Optional[Val[int]] = None
    paused: Optional[Val[bool]] = None
    progressDeadlineSeconds: Optional[Val[int]] = None


class DeploymentSpecRef(Ref["DeploymentSpec"]):
    """Reads a DeploymentSpec through its fields."""

    @property
    def replicas(self) -> Ref[int]:
        return Ref(self._child("replicas"))

    @property
    def selector(self) -> LabelSelectorRef:
        return LabelSelectorRef(self._child("selector"))

    @property
    def template(self) -> PodTemplateSpecRef:
        return PodTemplateSpecRef(self._child("template"))

    @property
    def strategy(self) -> DeploymentStrategyRef:
        return DeploymentStrategyRef(self._child("strategy"))

    @property
    def minReadySeconds(self) -> Ref[int]:
        return Ref(self._child("minReadySeconds"))

    @property
    def revisionHistoryLimit(self) -> Ref[int]:
        return Ref(self._child("revisionHistoryLimit"))

    @property
    def paused(self) -> Ref[bool]:
        return Ref(self._child("paused"))

    @property
    def progressDeadlineSeconds(self) -> Ref[int]:
        return Ref(self._child("progressDeadlineSeconds"))


@dataclass
class DeploymentStatus:
    """DeploymentStatus is the Kubernetes API type, every field taking a Val."""

    observedGeneration: Optional[Val[int]] = None
    replicas: Optional[Val[int]] = None
    updatedReplicas: Optional[Val[int]] = None
    readyReplicas: Optional[Val[int]] = None
    availableReplicas: Optional[Val[int]] = None
    unavailableReplicas: Optional[Val[int]] = None
    terminatingReplicas: Optional[Val[int]] = None
    conditions: Optional[Val[Sequence[Val[DeploymentCondition]]]] = None
    collisionCount: Optional[Val[int]] = None


class DeploymentStatusRef(Ref["DeploymentStatus"]):
    """Reads a DeploymentStatus through its fields."""

    @property
    def observedGeneration(self) -> Ref[int]:
        return Ref(self._child("observedGeneration"))

    @property
    def replicas(self) -> Ref[int]:
        return Ref(self._child("replicas"))

    @property
    def updatedReplicas(self) -> Ref[int]:
        return Ref(self._child("updatedReplicas"))

    @property
    def readyReplicas(self) -> Ref[int]:
        return Ref(self._child("readyReplicas"))

    @property
    def availableReplicas(self) -> Ref[int]:
        return Ref(self._child("availableReplicas"))

    @property
    def unavailableReplicas(self) -> Ref[int]:
        return Ref(self._child("unavailableReplicas"))

    @property
    def terminatingReplicas(self) -> Ref[int]:
        return Ref(self._child("terminatingReplicas"))

    @property
    def conditions(self) -> Ref[Sequence[DeploymentCondition]]:
        return Ref(self._child("conditions"))

    @property
    def collisionCount(self) -> Ref[int]:
        return Ref(self._child("collisionCount"))


@dataclass
class DeploymentStrategy:
    """DeploymentStrategy is the Kubernetes API type, every field taking a Val."""

    type: Optional[Val[str]] = None
    rollingUpdate: Optional[Val[RollingUpdateDeployment]] = None


class DeploymentStrategyRef(Ref["DeploymentStrategy"]):
    """Reads a DeploymentStrategy through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def rollingUpdate(self) -> RollingUpdateDeploymentRef:
        return RollingUpdateDeploymentRef(self._child("rollingUpdate"))


@dataclass
class DownwardAPIProjection:
    """DownwardAPIProjection is the Kubernetes API type, every field taking a Val."""

    items: Optional[Val[Sequence[Val[DownwardAPIVolumeFile]]]] = None


class DownwardAPIProjectionRef(Ref["DownwardAPIProjection"]):
    """Reads a DownwardAPIProjection through its fields."""

    @property
    def items(self) -> Ref[Sequence[DownwardAPIVolumeFile]]:
        return Ref(self._child("items"))


@dataclass
class DownwardAPIVolumeFile:
    """DownwardAPIVolumeFile is the Kubernetes API type, every field taking a Val."""

    path: Optional[Val[str]] = None
    fieldRef: Optional[Val[ObjectFieldSelector]] = None
    resourceFieldRef: Optional[Val[ResourceFieldSelector]] = None
    mode: Optional[Val[int]] = None
    user: Optional[Val[int]] = None


class DownwardAPIVolumeFileRef(Ref["DownwardAPIVolumeFile"]):
    """Reads a DownwardAPIVolumeFile through its fields."""

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def fieldRef(self) -> ObjectFieldSelectorRef:
        return ObjectFieldSelectorRef(self._child("fieldRef"))

    @property
    def resourceFieldRef(self) -> ResourceFieldSelectorRef:
        return ResourceFieldSelectorRef(self._child("resourceFieldRef"))

    @property
    def mode(self) -> Ref[int]:
        return Ref(self._child("mode"))

    @property
    def user(self) -> Ref[int]:
        return Ref(self._child("user"))


@dataclass
class DownwardAPIVolumeSource:
    """DownwardAPIVolumeSource is the Kubernetes API type, every field taking a Val."""

    items: Optional[Val[Sequence[Val[DownwardAPIVolumeFile]]]] = None
    defaultMode: Optional[Val[int]] = None
    defaultUser: Optional[Val[int]] = None


class DownwardAPIVolumeSourceRef(Ref["DownwardAPIVolumeSource"]):
    """Reads a DownwardAPIVolumeSource through its fields."""

    @property
    def items(self) -> Ref[Sequence[DownwardAPIVolumeFile]]:
        return Ref(self._child("items"))

    @property
    def defaultMode(self) -> Ref[int]:
        return Ref(self._child("defaultMode"))

    @property
    def defaultUser(self) -> Ref[int]:
        return Ref(self._child("defaultUser"))


@dataclass
class EmptyDirVolumeSource:
    """EmptyDirVolumeSource is the Kubernetes API type, every field taking a Val."""

    medium: Optional[Val[str]] = None
    sizeLimit: Optional[Val[str]] = None
    mode: Optional[Val[int]] = None


class EmptyDirVolumeSourceRef(Ref["EmptyDirVolumeSource"]):
    """Reads a EmptyDirVolumeSource through its fields."""

    @property
    def medium(self) -> Ref[str]:
        return Ref(self._child("medium"))

    @property
    def sizeLimit(self) -> Ref[str]:
        return Ref(self._child("sizeLimit"))

    @property
    def mode(self) -> Ref[int]:
        return Ref(self._child("mode"))


@dataclass
class EndpointAddress:
    """EndpointAddress is the Kubernetes API type, every field taking a Val."""

    ip: Optional[Val[str]] = None
    hostname: Optional[Val[str]] = None
    nodeName: Optional[Val[str]] = None
    targetRef: Optional[Val[ObjectReference]] = None


class EndpointAddressRef(Ref["EndpointAddress"]):
    """Reads a EndpointAddress through its fields."""

    @property
    def ip(self) -> Ref[str]:
        return Ref(self._child("ip"))

    @property
    def hostname(self) -> Ref[str]:
        return Ref(self._child("hostname"))

    @property
    def nodeName(self) -> Ref[str]:
        return Ref(self._child("nodeName"))

    @property
    def targetRef(self) -> ObjectReferenceRef:
        return ObjectReferenceRef(self._child("targetRef"))


@dataclass
class EndpointPort:
    """EndpointPort is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    port: Optional[Val[int]] = None
    protocol: Optional[Val[str]] = None
    appProtocol: Optional[Val[str]] = None


class EndpointPortRef(Ref["EndpointPort"]):
    """Reads a EndpointPort through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def port(self) -> Ref[int]:
        return Ref(self._child("port"))

    @property
    def protocol(self) -> Ref[str]:
        return Ref(self._child("protocol"))

    @property
    def appProtocol(self) -> Ref[str]:
        return Ref(self._child("appProtocol"))


@dataclass
class EndpointSubset:
    """EndpointSubset is the Kubernetes API type, every field taking a Val."""

    addresses: Optional[Val[Sequence[Val[EndpointAddress]]]] = None
    notReadyAddresses: Optional[Val[Sequence[Val[EndpointAddress]]]] = None
    ports: Optional[Val[Sequence[Val[EndpointPort]]]] = None


class EndpointSubsetRef(Ref["EndpointSubset"]):
    """Reads a EndpointSubset through its fields."""

    @property
    def addresses(self) -> Ref[Sequence[EndpointAddress]]:
        return Ref(self._child("addresses"))

    @property
    def notReadyAddresses(self) -> Ref[Sequence[EndpointAddress]]:
        return Ref(self._child("notReadyAddresses"))

    @property
    def ports(self) -> Ref[Sequence[EndpointPort]]:
        return Ref(self._child("ports"))


@dataclass
class Endpoints:
    """Endpoints is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[ObjectMeta]] = None
    subsets: Optional[Val[Sequence[Val[EndpointSubset]]]] = None


class EndpointsRef(Ref["Endpoints"]):
    """Reads a Endpoints through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def subsets(self) -> Ref[Sequence[EndpointSubset]]:
        return Ref(self._child("subsets"))


@dataclass
class EnvFromSource:
    """EnvFromSource is the Kubernetes API type, every field taking a Val."""

    prefix: Optional[Val[str]] = None
    configMapRef: Optional[Val[ConfigMapEnvSource]] = None
    secretRef: Optional[Val[SecretEnvSource]] = None


class EnvFromSourceRef(Ref["EnvFromSource"]):
    """Reads a EnvFromSource through its fields."""

    @property
    def prefix(self) -> Ref[str]:
        return Ref(self._child("prefix"))

    @property
    def configMapRef(self) -> ConfigMapEnvSourceRef:
        return ConfigMapEnvSourceRef(self._child("configMapRef"))

    @property
    def secretRef(self) -> SecretEnvSourceRef:
        return SecretEnvSourceRef(self._child("secretRef"))


@dataclass
class EnvVar:
    """EnvVar is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    value: Optional[Val[str]] = None
    valueFrom: Optional[Val[EnvVarSource]] = None


class EnvVarRef(Ref["EnvVar"]):
    """Reads a EnvVar through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def value(self) -> Ref[str]:
        return Ref(self._child("value"))

    @property
    def valueFrom(self) -> EnvVarSourceRef:
        return EnvVarSourceRef(self._child("valueFrom"))


@dataclass
class EnvVarSource:
    """EnvVarSource is the Kubernetes API type, every field taking a Val."""

    fieldRef: Optional[Val[ObjectFieldSelector]] = None
    resourceFieldRef: Optional[Val[ResourceFieldSelector]] = None
    configMapKeyRef: Optional[Val[ConfigMapKeySelector]] = None
    secretKeyRef: Optional[Val[SecretKeySelector]] = None
    fileKeyRef: Optional[Val[FileKeySelector]] = None


class EnvVarSourceRef(Ref["EnvVarSource"]):
    """Reads a EnvVarSource through its fields."""

    @property
    def fieldRef(self) -> ObjectFieldSelectorRef:
        return ObjectFieldSelectorRef(self._child("fieldRef"))

    @property
    def resourceFieldRef(self) -> ResourceFieldSelectorRef:
        return ResourceFieldSelectorRef(self._child("resourceFieldRef"))

    @property
    def configMapKeyRef(self) -> ConfigMapKeySelectorRef:
        return ConfigMapKeySelectorRef(self._child("configMapKeyRef"))

    @property
    def secretKeyRef(self) -> SecretKeySelectorRef:
        return SecretKeySelectorRef(self._child("secretKeyRef"))

    @property
    def fileKeyRef(self) -> FileKeySelectorRef:
        return FileKeySelectorRef(self._child("fileKeyRef"))


@dataclass
class EphemeralContainer:
    """EphemeralContainer is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    image: Optional[Val[str]] = None
    command: Optional[Val[Sequence[Val[str]]]] = None
    args: Optional[Val[Sequence[Val[str]]]] = None
    workingDir: Optional[Val[str]] = None
    ports: Optional[Val[Sequence[Val[ContainerPort]]]] = None
    envFrom: Optional[Val[Sequence[Val[EnvFromSource]]]] = None
    env: Optional[Val[Sequence[Val[EnvVar]]]] = None
    resources: Optional[Val[ResourceRequirements]] = None
    resizePolicy: Optional[Val[Sequence[Val[ContainerResizePolicy]]]] = None
    restartPolicy: Optional[Val[str]] = None
    restartPolicyRules: Optional[Val[Sequence[Val[ContainerRestartRule]]]] = None
    volumeMounts: Optional[Val[Sequence[Val[VolumeMount]]]] = None
    volumeDevices: Optional[Val[Sequence[Val[VolumeDevice]]]] = None
    livenessProbe: Optional[Val[Probe]] = None
    readinessProbe: Optional[Val[Probe]] = None
    startupProbe: Optional[Val[Probe]] = None
    lifecycle: Optional[Val[Lifecycle]] = None
    terminationMessagePath: Optional[Val[str]] = None
    terminationMessagePolicy: Optional[Val[str]] = None
    imagePullPolicy: Optional[Val[str]] = None
    securityContext: Optional[Val[SecurityContext]] = None
    stdin: Optional[Val[bool]] = None
    stdinOnce: Optional[Val[bool]] = None
    tty: Optional[Val[bool]] = None
    targetContainerName: Optional[Val[str]] = None


class EphemeralContainerRef(Ref["EphemeralContainer"]):
    """Reads a EphemeralContainer through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def image(self) -> Ref[str]:
        return Ref(self._child("image"))

    @property
    def command(self) -> Ref[Sequence[str]]:
        return Ref(self._child("command"))

    @property
    def args(self) -> Ref[Sequence[str]]:
        return Ref(self._child("args"))

    @property
    def workingDir(self) -> Ref[str]:
        return Ref(self._child("workingDir"))

    @property
    def ports(self) -> Ref[Sequence[ContainerPort]]:
        return Ref(self._child("ports"))

    @property
    def envFrom(self) -> Ref[Sequence[EnvFromSource]]:
        return Ref(self._child("envFrom"))

    @property
    def env(self) -> Ref[Sequence[EnvVar]]:
        return Ref(self._child("env"))

    @property
    def resources(self) -> ResourceRequirementsRef:
        return ResourceRequirementsRef(self._child("resources"))

    @property
    def resizePolicy(self) -> Ref[Sequence[ContainerResizePolicy]]:
        return Ref(self._child("resizePolicy"))

    @property
    def restartPolicy(self) -> Ref[str]:
        return Ref(self._child("restartPolicy"))

    @property
    def restartPolicyRules(self) -> Ref[Sequence[ContainerRestartRule]]:
        return Ref(self._child("restartPolicyRules"))

    @property
    def volumeMounts(self) -> Ref[Sequence[VolumeMount]]:
        return Ref(self._child("volumeMounts"))

    @property
    def volumeDevices(self) -> Ref[Sequence[VolumeDevice]]:
        return Ref(self._child("volumeDevices"))

    @property
    def livenessProbe(self) -> ProbeRef:
        return ProbeRef(self._child("livenessProbe"))

    @property
    def readinessProbe(self) -> ProbeRef:
        return ProbeRef(self._child("readinessProbe"))

    @property
    def startupProbe(self) -> ProbeRef:
        return ProbeRef(self._child("startupProbe"))

    @property
    def lifecycle(self) -> LifecycleRef:
        return LifecycleRef(self._child("lifecycle"))

    @property
    def terminationMessagePath(self) -> Ref[str]:
        return Ref(self._child("terminationMessagePath"))

    @property
    def terminationMessagePolicy(self) -> Ref[str]:
        return Ref(self._child("terminationMessagePolicy"))

    @property
    def imagePullPolicy(self) -> Ref[str]:
        return Ref(self._child("imagePullPolicy"))

    @property
    def securityContext(self) -> SecurityContextRef:
        return SecurityContextRef(self._child("securityContext"))

    @property
    def stdin(self) -> Ref[bool]:
        return Ref(self._child("stdin"))

    @property
    def stdinOnce(self) -> Ref[bool]:
        return Ref(self._child("stdinOnce"))

    @property
    def tty(self) -> Ref[bool]:
        return Ref(self._child("tty"))

    @property
    def targetContainerName(self) -> Ref[str]:
        return Ref(self._child("targetContainerName"))


@dataclass
class EphemeralContainerCommon:
    """EphemeralContainerCommon is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    image: Optional[Val[str]] = None
    command: Optional[Val[Sequence[Val[str]]]] = None
    args: Optional[Val[Sequence[Val[str]]]] = None
    workingDir: Optional[Val[str]] = None
    ports: Optional[Val[Sequence[Val[ContainerPort]]]] = None
    envFrom: Optional[Val[Sequence[Val[EnvFromSource]]]] = None
    env: Optional[Val[Sequence[Val[EnvVar]]]] = None
    resources: Optional[Val[ResourceRequirements]] = None
    resizePolicy: Optional[Val[Sequence[Val[ContainerResizePolicy]]]] = None
    restartPolicy: Optional[Val[str]] = None
    restartPolicyRules: Optional[Val[Sequence[Val[ContainerRestartRule]]]] = None
    volumeMounts: Optional[Val[Sequence[Val[VolumeMount]]]] = None
    volumeDevices: Optional[Val[Sequence[Val[VolumeDevice]]]] = None
    livenessProbe: Optional[Val[Probe]] = None
    readinessProbe: Optional[Val[Probe]] = None
    startupProbe: Optional[Val[Probe]] = None
    lifecycle: Optional[Val[Lifecycle]] = None
    terminationMessagePath: Optional[Val[str]] = None
    terminationMessagePolicy: Optional[Val[str]] = None
    imagePullPolicy: Optional[Val[str]] = None
    securityContext: Optional[Val[SecurityContext]] = None
    stdin: Optional[Val[bool]] = None
    stdinOnce: Optional[Val[bool]] = None
    tty: Optional[Val[bool]] = None


class EphemeralContainerCommonRef(Ref["EphemeralContainerCommon"]):
    """Reads a EphemeralContainerCommon through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def image(self) -> Ref[str]:
        return Ref(self._child("image"))

    @property
    def command(self) -> Ref[Sequence[str]]:
        return Ref(self._child("command"))

    @property
    def args(self) -> Ref[Sequence[str]]:
        return Ref(self._child("args"))

    @property
    def workingDir(self) -> Ref[str]:
        return Ref(self._child("workingDir"))

    @property
    def ports(self) -> Ref[Sequence[ContainerPort]]:
        return Ref(self._child("ports"))

    @property
    def envFrom(self) -> Ref[Sequence[EnvFromSource]]:
        return Ref(self._child("envFrom"))

    @property
    def env(self) -> Ref[Sequence[EnvVar]]:
        return Ref(self._child("env"))

    @property
    def resources(self) -> ResourceRequirementsRef:
        return ResourceRequirementsRef(self._child("resources"))

    @property
    def resizePolicy(self) -> Ref[Sequence[ContainerResizePolicy]]:
        return Ref(self._child("resizePolicy"))

    @property
    def restartPolicy(self) -> Ref[str]:
        return Ref(self._child("restartPolicy"))

    @property
    def restartPolicyRules(self) -> Ref[Sequence[ContainerRestartRule]]:
        return Ref(self._child("restartPolicyRules"))

    @property
    def volumeMounts(self) -> Ref[Sequence[VolumeMount]]:
        return Ref(self._child("volumeMounts"))

    @property
    def volumeDevices(self) -> Ref[Sequence[VolumeDevice]]:
        return Ref(self._child("volumeDevices"))

    @property
    def livenessProbe(self) -> ProbeRef:
        return ProbeRef(self._child("livenessProbe"))

    @property
    def readinessProbe(self) -> ProbeRef:
        return ProbeRef(self._child("readinessProbe"))

    @property
    def startupProbe(self) -> ProbeRef:
        return ProbeRef(self._child("startupProbe"))

    @property
    def lifecycle(self) -> LifecycleRef:
        return LifecycleRef(self._child("lifecycle"))

    @property
    def terminationMessagePath(self) -> Ref[str]:
        return Ref(self._child("terminationMessagePath"))

    @property
    def terminationMessagePolicy(self) -> Ref[str]:
        return Ref(self._child("terminationMessagePolicy"))

    @property
    def imagePullPolicy(self) -> Ref[str]:
        return Ref(self._child("imagePullPolicy"))

    @property
    def securityContext(self) -> SecurityContextRef:
        return SecurityContextRef(self._child("securityContext"))

    @property
    def stdin(self) -> Ref[bool]:
        return Ref(self._child("stdin"))

    @property
    def stdinOnce(self) -> Ref[bool]:
        return Ref(self._child("stdinOnce"))

    @property
    def tty(self) -> Ref[bool]:
        return Ref(self._child("tty"))


@dataclass
class EphemeralVolumeSource:
    """EphemeralVolumeSource is the Kubernetes API type, every field taking a Val."""

    volumeClaimTemplate: Optional[Val[PersistentVolumeClaimTemplate]] = None


class EphemeralVolumeSourceRef(Ref["EphemeralVolumeSource"]):
    """Reads a EphemeralVolumeSource through its fields."""

    @property
    def volumeClaimTemplate(self) -> PersistentVolumeClaimTemplateRef:
        return PersistentVolumeClaimTemplateRef(self._child("volumeClaimTemplate"))


@dataclass
class EvictionResponder:
    """EvictionResponder is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    priority: Optional[Val[int]] = None


class EvictionResponderRef(Ref["EvictionResponder"]):
    """Reads a EvictionResponder through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def priority(self) -> Ref[int]:
        return Ref(self._child("priority"))


@dataclass
class ExecAction:
    """ExecAction is the Kubernetes API type, every field taking a Val."""

    command: Optional[Val[Sequence[Val[str]]]] = None


class ExecActionRef(Ref["ExecAction"]):
    """Reads a ExecAction through its fields."""

    @property
    def command(self) -> Ref[Sequence[str]]:
        return Ref(self._child("command"))


@dataclass
class FCVolumeSource:
    """FCVolumeSource is the Kubernetes API type, every field taking a Val."""

    targetWWNs: Optional[Val[Sequence[Val[str]]]] = None
    lun: Optional[Val[int]] = None
    fsType: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None
    wwids: Optional[Val[Sequence[Val[str]]]] = None


class FCVolumeSourceRef(Ref["FCVolumeSource"]):
    """Reads a FCVolumeSource through its fields."""

    @property
    def targetWWNs(self) -> Ref[Sequence[str]]:
        return Ref(self._child("targetWWNs"))

    @property
    def lun(self) -> Ref[int]:
        return Ref(self._child("lun"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def wwids(self) -> Ref[Sequence[str]]:
        return Ref(self._child("wwids"))


@dataclass
class FieldsV1:
    """FieldsV1 is the Kubernetes API type, every field taking a Val."""

    pass


class FieldsV1Ref(Ref["FieldsV1"]):
    """Reads a FieldsV1 through its fields."""

    pass


@dataclass
class FileKeySelector:
    """FileKeySelector is the Kubernetes API type, every field taking a Val."""

    volumeName: Optional[Val[str]] = None
    path: Optional[Val[str]] = None
    key: Optional[Val[str]] = None
    optional: Optional[Val[bool]] = None


class FileKeySelectorRef(Ref["FileKeySelector"]):
    """Reads a FileKeySelector through its fields."""

    @property
    def volumeName(self) -> Ref[str]:
        return Ref(self._child("volumeName"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))


@dataclass
class FlexVolumeSource:
    """FlexVolumeSource is the Kubernetes API type, every field taking a Val."""

    driver: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    secretRef: Optional[Val[LocalObjectReference]] = None
    readOnly: Optional[Val[bool]] = None
    options: Optional[Val[Mapping[str, Val[str]]]] = None


class FlexVolumeSourceRef(Ref["FlexVolumeSource"]):
    """Reads a FlexVolumeSource through its fields."""

    @property
    def driver(self) -> Ref[str]:
        return Ref(self._child("driver"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def secretRef(self) -> LocalObjectReferenceRef:
        return LocalObjectReferenceRef(self._child("secretRef"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def options(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("options"))


@dataclass
class FlockerVolumeSource:
    """FlockerVolumeSource is the Kubernetes API type, every field taking a Val."""

    datasetName: Optional[Val[str]] = None
    datasetUUID: Optional[Val[str]] = None


class FlockerVolumeSourceRef(Ref["FlockerVolumeSource"]):
    """Reads a FlockerVolumeSource through its fields."""

    @property
    def datasetName(self) -> Ref[str]:
        return Ref(self._child("datasetName"))

    @property
    def datasetUUID(self) -> Ref[str]:
        return Ref(self._child("datasetUUID"))


@dataclass
class GCEPersistentDiskVolumeSource:
    """GCEPersistentDiskVolumeSource is the Kubernetes API type, every field taking a Val."""

    pdName: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    partition: Optional[Val[int]] = None
    readOnly: Optional[Val[bool]] = None


class GCEPersistentDiskVolumeSourceRef(Ref["GCEPersistentDiskVolumeSource"]):
    """Reads a GCEPersistentDiskVolumeSource through its fields."""

    @property
    def pdName(self) -> Ref[str]:
        return Ref(self._child("pdName"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def partition(self) -> Ref[int]:
        return Ref(self._child("partition"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class GRPCAction:
    """GRPCAction is the Kubernetes API type, every field taking a Val."""

    port: Optional[Val[int]] = None
    service: Optional[Val[str]] = None
    mode: Optional[Val[str]] = None


class GRPCActionRef(Ref["GRPCAction"]):
    """Reads a GRPCAction through its fields."""

    @property
    def port(self) -> Ref[int]:
        return Ref(self._child("port"))

    @property
    def service(self) -> Ref[str]:
        return Ref(self._child("service"))

    @property
    def mode(self) -> Ref[str]:
        return Ref(self._child("mode"))


@dataclass
class GitRepoVolumeSource:
    """GitRepoVolumeSource is the Kubernetes API type, every field taking a Val."""

    repository: Optional[Val[str]] = None
    revision: Optional[Val[str]] = None
    directory: Optional[Val[str]] = None


class GitRepoVolumeSourceRef(Ref["GitRepoVolumeSource"]):
    """Reads a GitRepoVolumeSource through its fields."""

    @property
    def repository(self) -> Ref[str]:
        return Ref(self._child("repository"))

    @property
    def revision(self) -> Ref[str]:
        return Ref(self._child("revision"))

    @property
    def directory(self) -> Ref[str]:
        return Ref(self._child("directory"))


@dataclass
class GlusterfsVolumeSource:
    """GlusterfsVolumeSource is the Kubernetes API type, every field taking a Val."""

    endpoints: Optional[Val[str]] = None
    path: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None


class GlusterfsVolumeSourceRef(Ref["GlusterfsVolumeSource"]):
    """Reads a GlusterfsVolumeSource through its fields."""

    @property
    def endpoints(self) -> Ref[str]:
        return Ref(self._child("endpoints"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class HTTPGetAction:
    """HTTPGetAction is the Kubernetes API type, every field taking a Val."""

    path: Optional[Val[str]] = None
    port: Optional[Val[IntOrString]] = None
    host: Optional[Val[str]] = None
    scheme: Optional[Val[str]] = None
    httpHeaders: Optional[Val[Sequence[Val[HTTPHeader]]]] = None
    protocol: Optional[Val[str]] = None


class HTTPGetActionRef(Ref["HTTPGetAction"]):
    """Reads a HTTPGetAction through its fields."""

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def port(self) -> Ref[IntOrString]:
        return Ref(self._child("port"))

    @property
    def host(self) -> Ref[str]:
        return Ref(self._child("host"))

    @property
    def scheme(self) -> Ref[str]:
        return Ref(self._child("scheme"))

    @property
    def httpHeaders(self) -> Ref[Sequence[HTTPHeader]]:
        return Ref(self._child("httpHeaders"))

    @property
    def protocol(self) -> Ref[str]:
        return Ref(self._child("protocol"))


@dataclass
class HTTPHeader:
    """HTTPHeader is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    value: Optional[Val[str]] = None


class HTTPHeaderRef(Ref["HTTPHeader"]):
    """Reads a HTTPHeader through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def value(self) -> Ref[str]:
        return Ref(self._child("value"))


@dataclass
class HostAlias:
    """HostAlias is the Kubernetes API type, every field taking a Val."""

    ip: Optional[Val[str]] = None
    hostnames: Optional[Val[Sequence[Val[str]]]] = None


class HostAliasRef(Ref["HostAlias"]):
    """Reads a HostAlias through its fields."""

    @property
    def ip(self) -> Ref[str]:
        return Ref(self._child("ip"))

    @property
    def hostnames(self) -> Ref[Sequence[str]]:
        return Ref(self._child("hostnames"))


@dataclass
class HostIP:
    """HostIP is the Kubernetes API type, every field taking a Val."""

    ip: Optional[Val[str]] = None


class HostIPRef(Ref["HostIP"]):
    """Reads a HostIP through its fields."""

    @property
    def ip(self) -> Ref[str]:
        return Ref(self._child("ip"))


@dataclass
class HostPathVolumeSource:
    """HostPathVolumeSource is the Kubernetes API type, every field taking a Val."""

    path: Optional[Val[str]] = None
    type: Optional[Val[str]] = None


class HostPathVolumeSourceRef(Ref["HostPathVolumeSource"]):
    """Reads a HostPathVolumeSource through its fields."""

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))


@dataclass
class ISCSIVolumeSource:
    """ISCSIVolumeSource is the Kubernetes API type, every field taking a Val."""

    targetPortal: Optional[Val[str]] = None
    iqn: Optional[Val[str]] = None
    lun: Optional[Val[int]] = None
    iscsiInterface: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None
    portals: Optional[Val[Sequence[Val[str]]]] = None
    chapAuthDiscovery: Optional[Val[bool]] = None
    chapAuthSession: Optional[Val[bool]] = None
    secretRef: Optional[Val[LocalObjectReference]] = None
    initiatorName: Optional[Val[str]] = None


class ISCSIVolumeSourceRef(Ref["ISCSIVolumeSource"]):
    """Reads a ISCSIVolumeSource through its fields."""

    @property
    def targetPortal(self) -> Ref[str]:
        return Ref(self._child("targetPortal"))

    @property
    def iqn(self) -> Ref[str]:
        return Ref(self._child("iqn"))

    @property
    def lun(self) -> Ref[int]:
        return Ref(self._child("lun"))

    @property
    def iscsiInterface(self) -> Ref[str]:
        return Ref(self._child("iscsiInterface"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def portals(self) -> Ref[Sequence[str]]:
        return Ref(self._child("portals"))

    @property
    def chapAuthDiscovery(self) -> Ref[bool]:
        return Ref(self._child("chapAuthDiscovery"))

    @property
    def chapAuthSession(self) -> Ref[bool]:
        return Ref(self._child("chapAuthSession"))

    @property
    def secretRef(self) -> LocalObjectReferenceRef:
        return LocalObjectReferenceRef(self._child("secretRef"))

    @property
    def initiatorName(self) -> Ref[str]:
        return Ref(self._child("initiatorName"))


@dataclass
class ImageVolumeSource:
    """ImageVolumeSource is the Kubernetes API type, every field taking a Val."""

    reference: Optional[Val[str]] = None
    pullPolicy: Optional[Val[str]] = None


class ImageVolumeSourceRef(Ref["ImageVolumeSource"]):
    """Reads a ImageVolumeSource through its fields."""

    @property
    def reference(self) -> Ref[str]:
        return Ref(self._child("reference"))

    @property
    def pullPolicy(self) -> Ref[str]:
        return Ref(self._child("pullPolicy"))


@dataclass
class ImageVolumeStatus:
    """ImageVolumeStatus is the Kubernetes API type, every field taking a Val."""

    imageRef: Optional[Val[str]] = None


class ImageVolumeStatusRef(Ref["ImageVolumeStatus"]):
    """Reads a ImageVolumeStatus through its fields."""

    @property
    def imageRef(self) -> Ref[str]:
        return Ref(self._child("imageRef"))


@dataclass
class Job:
    """Job is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[ObjectMeta]] = None
    spec: Optional[Val[JobSpec]] = None
    status: Optional[Val[JobStatus]] = None


class JobRef(Ref["Job"]):
    """Reads a Job through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def spec(self) -> JobSpecRef:
        return JobSpecRef(self._child("spec"))

    @property
    def status(self) -> JobStatusRef:
        return JobStatusRef(self._child("status"))


@dataclass
class JobCondition:
    """JobCondition is the Kubernetes API type, every field taking a Val."""

    type: Optional[Val[str]] = None
    status: Optional[Val[str]] = None
    lastProbeTime: Optional[Val[str]] = None
    lastTransitionTime: Optional[Val[str]] = None
    reason: Optional[Val[str]] = None
    message: Optional[Val[str]] = None


class JobConditionRef(Ref["JobCondition"]):
    """Reads a JobCondition through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def status(self) -> Ref[str]:
        return Ref(self._child("status"))

    @property
    def lastProbeTime(self) -> Ref[str]:
        return Ref(self._child("lastProbeTime"))

    @property
    def lastTransitionTime(self) -> Ref[str]:
        return Ref(self._child("lastTransitionTime"))

    @property
    def reason(self) -> Ref[str]:
        return Ref(self._child("reason"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class JobSchedulingConfiguration:
    """JobSchedulingConfiguration is the Kubernetes API type, every field taking a Val."""

    schedulingPolicy: Optional[Val[WorkloadPodGroupSchedulingPolicy]] = None
    schedulingConstraints: Optional[Val[WorkloadPodGroupSchedulingConstraints]] = None
    disruptionMode: Optional[Val[WorkloadPodGroupDisruptionMode]] = None
    resourceClaims: Optional[Val[Sequence[Val[WorkloadPodGroupResourceClaim]]]] = None


class JobSchedulingConfigurationRef(Ref["JobSchedulingConfiguration"]):
    """Reads a JobSchedulingConfiguration through its fields."""

    @property
    def schedulingPolicy(self) -> WorkloadPodGroupSchedulingPolicyRef:
        return WorkloadPodGroupSchedulingPolicyRef(self._child("schedulingPolicy"))

    @property
    def schedulingConstraints(self) -> WorkloadPodGroupSchedulingConstraintsRef:
        return WorkloadPodGroupSchedulingConstraintsRef(self._child("schedulingConstraints"))

    @property
    def disruptionMode(self) -> WorkloadPodGroupDisruptionModeRef:
        return WorkloadPodGroupDisruptionModeRef(self._child("disruptionMode"))

    @property
    def resourceClaims(self) -> Ref[Sequence[WorkloadPodGroupResourceClaim]]:
        return Ref(self._child("resourceClaims"))


@dataclass
class JobSpec:
    """JobSpec is the Kubernetes API type, every field taking a Val."""

    parallelism: Optional[Val[int]] = None
    completions: Optional[Val[int]] = None
    activeDeadlineSeconds: Optional[Val[int]] = None
    podFailurePolicy: Optional[Val[PodFailurePolicy]] = None
    successPolicy: Optional[Val[SuccessPolicy]] = None
    backoffLimit: Optional[Val[int]] = None
    backoffLimitPerIndex: Optional[Val[int]] = None
    maxFailedIndexes: Optional[Val[int]] = None
    selector: Optional[Val[LabelSelector]] = None
    manualSelector: Optional[Val[bool]] = None
    template: Optional[Val[PodTemplateSpec]] = None
    ttlSecondsAfterFinished: Optional[Val[int]] = None
    completionMode: Optional[Val[str]] = None
    suspend: Optional[Val[bool]] = None
    podReplacementPolicy: Optional[Val[str]] = None
    managedBy: Optional[Val[str]] = None
    scheduling: Optional[Val[JobSchedulingConfiguration]] = None


class JobSpecRef(Ref["JobSpec"]):
    """Reads a JobSpec through its fields."""

    @property
    def parallelism(self) -> Ref[int]:
        return Ref(self._child("parallelism"))

    @property
    def completions(self) -> Ref[int]:
        return Ref(self._child("completions"))

    @property
    def activeDeadlineSeconds(self) -> Ref[int]:
        return Ref(self._child("activeDeadlineSeconds"))

    @property
    def podFailurePolicy(self) -> PodFailurePolicyRef:
        return PodFailurePolicyRef(self._child("podFailurePolicy"))

    @property
    def successPolicy(self) -> SuccessPolicyRef:
        return SuccessPolicyRef(self._child("successPolicy"))

    @property
    def backoffLimit(self) -> Ref[int]:
        return Ref(self._child("backoffLimit"))

    @property
    def backoffLimitPerIndex(self) -> Ref[int]:
        return Ref(self._child("backoffLimitPerIndex"))

    @property
    def maxFailedIndexes(self) -> Ref[int]:
        return Ref(self._child("maxFailedIndexes"))

    @property
    def selector(self) -> LabelSelectorRef:
        return LabelSelectorRef(self._child("selector"))

    @property
    def manualSelector(self) -> Ref[bool]:
        return Ref(self._child("manualSelector"))

    @property
    def template(self) -> PodTemplateSpecRef:
        return PodTemplateSpecRef(self._child("template"))

    @property
    def ttlSecondsAfterFinished(self) -> Ref[int]:
        return Ref(self._child("ttlSecondsAfterFinished"))

    @property
    def completionMode(self) -> Ref[str]:
        return Ref(self._child("completionMode"))

    @property
    def suspend(self) -> Ref[bool]:
        return Ref(self._child("suspend"))

    @property
    def podReplacementPolicy(self) -> Ref[str]:
        return Ref(self._child("podReplacementPolicy"))

    @property
    def managedBy(self) -> Ref[str]:
        return Ref(self._child("managedBy"))

    @property
    def scheduling(self) -> JobSchedulingConfigurationRef:
        return JobSchedulingConfigurationRef(self._child("scheduling"))


@dataclass
class JobStatus:
    """JobStatus is the Kubernetes API type, every field taking a Val."""

    conditions: Optional[Val[Sequence[Val[JobCondition]]]] = None
    startTime: Optional[Val[str]] = None
    completionTime: Optional[Val[str]] = None
    active: Optional[Val[int]] = None
    succeeded: Optional[Val[int]] = None
    failed: Optional[Val[int]] = None
    terminating: Optional[Val[int]] = None
    completedIndexes: Optional[Val[str]] = None
    failedIndexes: Optional[Val[str]] = None
    uncountedTerminatedPods: Optional[Val[UncountedTerminatedPods]] = None
    ready: Optional[Val[int]] = None


class JobStatusRef(Ref["JobStatus"]):
    """Reads a JobStatus through its fields."""

    @property
    def conditions(self) -> Ref[Sequence[JobCondition]]:
        return Ref(self._child("conditions"))

    @property
    def startTime(self) -> Ref[str]:
        return Ref(self._child("startTime"))

    @property
    def completionTime(self) -> Ref[str]:
        return Ref(self._child("completionTime"))

    @property
    def active(self) -> Ref[int]:
        return Ref(self._child("active"))

    @property
    def succeeded(self) -> Ref[int]:
        return Ref(self._child("succeeded"))

    @property
    def failed(self) -> Ref[int]:
        return Ref(self._child("failed"))

    @property
    def terminating(self) -> Ref[int]:
        return Ref(self._child("terminating"))

    @property
    def completedIndexes(self) -> Ref[str]:
        return Ref(self._child("completedIndexes"))

    @property
    def failedIndexes(self) -> Ref[str]:
        return Ref(self._child("failedIndexes"))

    @property
    def uncountedTerminatedPods(self) -> UncountedTerminatedPodsRef:
        return UncountedTerminatedPodsRef(self._child("uncountedTerminatedPods"))

    @property
    def ready(self) -> Ref[int]:
        return Ref(self._child("ready"))


@dataclass
class KeyToPath:
    """KeyToPath is the Kubernetes API type, every field taking a Val."""

    key: Optional[Val[str]] = None
    path: Optional[Val[str]] = None
    mode: Optional[Val[int]] = None
    user: Optional[Val[int]] = None


class KeyToPathRef(Ref["KeyToPath"]):
    """Reads a KeyToPath through its fields."""

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def mode(self) -> Ref[int]:
        return Ref(self._child("mode"))

    @property
    def user(self) -> Ref[int]:
        return Ref(self._child("user"))


@dataclass
class LabelSelector:
    """LabelSelector is the Kubernetes API type, every field taking a Val."""

    matchLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    matchExpressions: Optional[Val[Sequence[Val[LabelSelectorRequirement]]]] = None


class LabelSelectorRef(Ref["LabelSelector"]):
    """Reads a LabelSelector through its fields."""

    @property
    def matchLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("matchLabels"))

    @property
    def matchExpressions(self) -> Ref[Sequence[LabelSelectorRequirement]]:
        return Ref(self._child("matchExpressions"))


@dataclass
class LabelSelectorRequirement:
    """LabelSelectorRequirement is the Kubernetes API type, every field taking a Val."""

    key: Optional[Val[str]] = None
    operator: Optional[Val[str]] = None
    values: Optional[Val[Sequence[Val[str]]]] = None


class LabelSelectorRequirementRef(Ref["LabelSelectorRequirement"]):
    """Reads a LabelSelectorRequirement through its fields."""

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))

    @property
    def operator(self) -> Ref[str]:
        return Ref(self._child("operator"))

    @property
    def values(self) -> Ref[Sequence[str]]:
        return Ref(self._child("values"))


@dataclass
class Lifecycle:
    """Lifecycle is the Kubernetes API type, every field taking a Val."""

    postStart: Optional[Val[LifecycleHandler]] = None
    preStop: Optional[Val[LifecycleHandler]] = None
    stopSignal: Optional[Val[str]] = None


class LifecycleRef(Ref["Lifecycle"]):
    """Reads a Lifecycle through its fields."""

    @property
    def postStart(self) -> LifecycleHandlerRef:
        return LifecycleHandlerRef(self._child("postStart"))

    @property
    def preStop(self) -> LifecycleHandlerRef:
        return LifecycleHandlerRef(self._child("preStop"))

    @property
    def stopSignal(self) -> Ref[str]:
        return Ref(self._child("stopSignal"))


@dataclass
class LifecycleHandler:
    """LifecycleHandler is the Kubernetes API type, every field taking a Val."""

    exec: Optional[Val[ExecAction]] = None
    httpGet: Optional[Val[HTTPGetAction]] = None
    tcpSocket: Optional[Val[TCPSocketAction]] = None
    sleep: Optional[Val[SleepAction]] = None


class LifecycleHandlerRef(Ref["LifecycleHandler"]):
    """Reads a LifecycleHandler through its fields."""

    @property
    def exec(self) -> ExecActionRef:
        return ExecActionRef(self._child("exec"))

    @property
    def httpGet(self) -> HTTPGetActionRef:
        return HTTPGetActionRef(self._child("httpGet"))

    @property
    def tcpSocket(self) -> TCPSocketActionRef:
        return TCPSocketActionRef(self._child("tcpSocket"))

    @property
    def sleep(self) -> SleepActionRef:
        return SleepActionRef(self._child("sleep"))


@dataclass
class LinuxContainerUser:
    """LinuxContainerUser is the Kubernetes API type, every field taking a Val."""

    uid: Optional[Val[int]] = None
    gid: Optional[Val[int]] = None
    supplementalGroups: Optional[Val[Sequence[Val[int]]]] = None


class LinuxContainerUserRef(Ref["LinuxContainerUser"]):
    """Reads a LinuxContainerUser through its fields."""

    @property
    def uid(self) -> Ref[int]:
        return Ref(self._child("uid"))

    @property
    def gid(self) -> Ref[int]:
        return Ref(self._child("gid"))

    @property
    def supplementalGroups(self) -> Ref[Sequence[int]]:
        return Ref(self._child("supplementalGroups"))


@dataclass
class LoadBalancerIngress:
    """LoadBalancerIngress is the Kubernetes API type, every field taking a Val."""

    ip: Optional[Val[str]] = None
    hostname: Optional[Val[str]] = None
    ipMode: Optional[Val[str]] = None
    ports: Optional[Val[Sequence[Val[PortStatus]]]] = None


class LoadBalancerIngressRef(Ref["LoadBalancerIngress"]):
    """Reads a LoadBalancerIngress through its fields."""

    @property
    def ip(self) -> Ref[str]:
        return Ref(self._child("ip"))

    @property
    def hostname(self) -> Ref[str]:
        return Ref(self._child("hostname"))

    @property
    def ipMode(self) -> Ref[str]:
        return Ref(self._child("ipMode"))

    @property
    def ports(self) -> Ref[Sequence[PortStatus]]:
        return Ref(self._child("ports"))


@dataclass
class LoadBalancerStatus:
    """LoadBalancerStatus is the Kubernetes API type, every field taking a Val."""

    ingress: Optional[Val[Sequence[Val[LoadBalancerIngress]]]] = None


class LoadBalancerStatusRef(Ref["LoadBalancerStatus"]):
    """Reads a LoadBalancerStatus through its fields."""

    @property
    def ingress(self) -> Ref[Sequence[LoadBalancerIngress]]:
        return Ref(self._child("ingress"))


@dataclass
class LocalObjectReference:
    """LocalObjectReference is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None


class LocalObjectReferenceRef(Ref["LocalObjectReference"]):
    """Reads a LocalObjectReference through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


@dataclass
class ManagedFieldsEntry:
    """ManagedFieldsEntry is the Kubernetes API type, every field taking a Val."""

    manager: Optional[Val[str]] = None
    operation: Optional[Val[str]] = None
    apiVersion: Optional[Val[str]] = None
    time: Optional[Val[str]] = None
    fieldsType: Optional[Val[str]] = None
    fieldsV1: Optional[Val[FieldsV1]] = None
    subresource: Optional[Val[str]] = None


class ManagedFieldsEntryRef(Ref["ManagedFieldsEntry"]):
    """Reads a ManagedFieldsEntry through its fields."""

    @property
    def manager(self) -> Ref[str]:
        return Ref(self._child("manager"))

    @property
    def operation(self) -> Ref[str]:
        return Ref(self._child("operation"))

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def time(self) -> Ref[str]:
        return Ref(self._child("time"))

    @property
    def fieldsType(self) -> Ref[str]:
        return Ref(self._child("fieldsType"))

    @property
    def fieldsV1(self) -> FieldsV1Ref:
        return FieldsV1Ref(self._child("fieldsV1"))

    @property
    def subresource(self) -> Ref[str]:
        return Ref(self._child("subresource"))


@dataclass
class NFSVolumeSource:
    """NFSVolumeSource is the Kubernetes API type, every field taking a Val."""

    server: Optional[Val[str]] = None
    path: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None


class NFSVolumeSourceRef(Ref["NFSVolumeSource"]):
    """Reads a NFSVolumeSource through its fields."""

    @property
    def server(self) -> Ref[str]:
        return Ref(self._child("server"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class NodeAffinity:
    """NodeAffinity is the Kubernetes API type, every field taking a Val."""

    requiredDuringSchedulingIgnoredDuringExecution: Optional[Val[NodeSelector]] = None
    preferredDuringSchedulingIgnoredDuringExecution: Optional[Val[Sequence[Val[PreferredSchedulingTerm]]]] = None


class NodeAffinityRef(Ref["NodeAffinity"]):
    """Reads a NodeAffinity through its fields."""

    @property
    def requiredDuringSchedulingIgnoredDuringExecution(self) -> NodeSelectorRef:
        return NodeSelectorRef(self._child("requiredDuringSchedulingIgnoredDuringExecution"))

    @property
    def preferredDuringSchedulingIgnoredDuringExecution(self) -> Ref[Sequence[PreferredSchedulingTerm]]:
        return Ref(self._child("preferredDuringSchedulingIgnoredDuringExecution"))


@dataclass
class NodeAllocatableMappedResources:
    """NodeAllocatableMappedResources is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    quantity: Optional[Val[str]] = None


class NodeAllocatableMappedResourcesRef(Ref["NodeAllocatableMappedResources"]):
    """Reads a NodeAllocatableMappedResources through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def quantity(self) -> Ref[str]:
        return Ref(self._child("quantity"))


@dataclass
class NodeAllocatableOverheadResources:
    """NodeAllocatableOverheadResources is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    perPod: Optional[Val[str]] = None
    perContainer: Optional[Val[str]] = None


class NodeAllocatableOverheadResourcesRef(Ref["NodeAllocatableOverheadResources"]):
    """Reads a NodeAllocatableOverheadResources through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def perPod(self) -> Ref[str]:
        return Ref(self._child("perPod"))

    @property
    def perContainer(self) -> Ref[str]:
        return Ref(self._child("perContainer"))


@dataclass
class NodeAllocatableResourceClaimStatus:
    """NodeAllocatableResourceClaimStatus is the Kubernetes API type, every field taking a Val."""

    resourceClaimName: Optional[Val[str]] = None
    containers: Optional[Val[Sequence[Val[str]]]] = None
    mapping: Optional[Val[Sequence[Val[NodeAllocatableMappedResources]]]] = None
    overhead: Optional[Val[Sequence[Val[NodeAllocatableOverheadResources]]]] = None


class NodeAllocatableResourceClaimStatusRef(Ref["NodeAllocatableResourceClaimStatus"]):
    """Reads a NodeAllocatableResourceClaimStatus through its fields."""

    @property
    def resourceClaimName(self) -> Ref[str]:
        return Ref(self._child("resourceClaimName"))

    @property
    def containers(self) -> Ref[Sequence[str]]:
        return Ref(self._child("containers"))

    @property
    def mapping(self) -> Ref[Sequence[NodeAllocatableMappedResources]]:
        return Ref(self._child("mapping"))

    @property
    def overhead(self) -> Ref[Sequence[NodeAllocatableOverheadResources]]:
        return Ref(self._child("overhead"))


@dataclass
class NodeSelector:
    """NodeSelector is the Kubernetes API type, every field taking a Val."""

    nodeSelectorTerms: Optional[Val[Sequence[Val[NodeSelectorTerm]]]] = None


class NodeSelectorRef(Ref["NodeSelector"]):
    """Reads a NodeSelector through its fields."""

    @property
    def nodeSelectorTerms(self) -> Ref[Sequence[NodeSelectorTerm]]:
        return Ref(self._child("nodeSelectorTerms"))


@dataclass
class NodeSelectorRequirement:
    """NodeSelectorRequirement is the Kubernetes API type, every field taking a Val."""

    key: Optional[Val[str]] = None
    operator: Optional[Val[str]] = None
    values: Optional[Val[Sequence[Val[str]]]] = None


class NodeSelectorRequirementRef(Ref["NodeSelectorRequirement"]):
    """Reads a NodeSelectorRequirement through its fields."""

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))

    @property
    def operator(self) -> Ref[str]:
        return Ref(self._child("operator"))

    @property
    def values(self) -> Ref[Sequence[str]]:
        return Ref(self._child("values"))


@dataclass
class NodeSelectorTerm:
    """NodeSelectorTerm is the Kubernetes API type, every field taking a Val."""

    matchExpressions: Optional[Val[Sequence[Val[NodeSelectorRequirement]]]] = None
    matchFields: Optional[Val[Sequence[Val[NodeSelectorRequirement]]]] = None


class NodeSelectorTermRef(Ref["NodeSelectorTerm"]):
    """Reads a NodeSelectorTerm through its fields."""

    @property
    def matchExpressions(self) -> Ref[Sequence[NodeSelectorRequirement]]:
        return Ref(self._child("matchExpressions"))

    @property
    def matchFields(self) -> Ref[Sequence[NodeSelectorRequirement]]:
        return Ref(self._child("matchFields"))


@dataclass
class ObjectFieldSelector:
    """ObjectFieldSelector is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    fieldPath: Optional[Val[str]] = None


class ObjectFieldSelectorRef(Ref["ObjectFieldSelector"]):
    """Reads a ObjectFieldSelector through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def fieldPath(self) -> Ref[str]:
        return Ref(self._child("fieldPath"))


@dataclass
class ObjectMeta:
    """ObjectMeta is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    generateName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    selfLink: Optional[Val[str]] = None
    uid: Optional[Val[str]] = None
    resourceVersion: Optional[Val[str]] = None
    generation: Optional[Val[int]] = None
    creationTimestamp: Optional[Val[str]] = None
    deletionTimestamp: Optional[Val[str]] = None
    deletionGracePeriodSeconds: Optional[Val[int]] = None
    labels: Optional[Val[Mapping[str, Val[str]]]] = None
    annotations: Optional[Val[Mapping[str, Val[str]]]] = None
    ownerReferences: Optional[Val[Sequence[Val[OwnerReference]]]] = None
    finalizers: Optional[Val[Sequence[Val[str]]]] = None
    managedFields: Optional[Val[Sequence[Val[ManagedFieldsEntry]]]] = None


class ObjectMetaRef(Ref["ObjectMeta"]):
    """Reads a ObjectMeta through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def generateName(self) -> Ref[str]:
        return Ref(self._child("generateName"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def selfLink(self) -> Ref[str]:
        return Ref(self._child("selfLink"))

    @property
    def uid(self) -> Ref[str]:
        return Ref(self._child("uid"))

    @property
    def resourceVersion(self) -> Ref[str]:
        return Ref(self._child("resourceVersion"))

    @property
    def generation(self) -> Ref[int]:
        return Ref(self._child("generation"))

    @property
    def creationTimestamp(self) -> Ref[str]:
        return Ref(self._child("creationTimestamp"))

    @property
    def deletionTimestamp(self) -> Ref[str]:
        return Ref(self._child("deletionTimestamp"))

    @property
    def deletionGracePeriodSeconds(self) -> Ref[int]:
        return Ref(self._child("deletionGracePeriodSeconds"))

    @property
    def labels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("labels"))

    @property
    def annotations(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("annotations"))

    @property
    def ownerReferences(self) -> Ref[Sequence[OwnerReference]]:
        return Ref(self._child("ownerReferences"))

    @property
    def finalizers(self) -> Ref[Sequence[str]]:
        return Ref(self._child("finalizers"))

    @property
    def managedFields(self) -> Ref[Sequence[ManagedFieldsEntry]]:
        return Ref(self._child("managedFields"))


@dataclass
class ObjectReference:
    """ObjectReference is the Kubernetes API type, every field taking a Val."""

    kind: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    name: Optional[Val[str]] = None
    uid: Optional[Val[str]] = None
    apiVersion: Optional[Val[str]] = None
    resourceVersion: Optional[Val[str]] = None
    fieldPath: Optional[Val[str]] = None


class ObjectReferenceRef(Ref["ObjectReference"]):
    """Reads a ObjectReference through its fields."""

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def uid(self) -> Ref[str]:
        return Ref(self._child("uid"))

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def resourceVersion(self) -> Ref[str]:
        return Ref(self._child("resourceVersion"))

    @property
    def fieldPath(self) -> Ref[str]:
        return Ref(self._child("fieldPath"))


@dataclass
class OwnerReference:
    """OwnerReference is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    name: Optional[Val[str]] = None
    uid: Optional[Val[str]] = None
    controller: Optional[Val[bool]] = None
    blockOwnerDeletion: Optional[Val[bool]] = None


class OwnerReferenceRef(Ref["OwnerReference"]):
    """Reads a OwnerReference through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def uid(self) -> Ref[str]:
        return Ref(self._child("uid"))

    @property
    def controller(self) -> Ref[bool]:
        return Ref(self._child("controller"))

    @property
    def blockOwnerDeletion(self) -> Ref[bool]:
        return Ref(self._child("blockOwnerDeletion"))


@dataclass
class PersistentVolumeClaimSpec:
    """PersistentVolumeClaimSpec is the Kubernetes API type, every field taking a Val."""

    accessModes: Optional[Val[Sequence[Val[str]]]] = None
    selector: Optional[Val[LabelSelector]] = None
    resources: Optional[Val[VolumeResourceRequirements]] = None
    volumeName: Optional[Val[str]] = None
    storageClassName: Optional[Val[str]] = None
    volumeMode: Optional[Val[str]] = None
    dataSource: Optional[Val[TypedLocalObjectReference]] = None
    dataSourceRef: Optional[Val[TypedObjectReference]] = None
    volumeAttributesClassName: Optional[Val[str]] = None


class PersistentVolumeClaimSpecRef(Ref["PersistentVolumeClaimSpec"]):
    """Reads a PersistentVolumeClaimSpec through its fields."""

    @property
    def accessModes(self) -> Ref[Sequence[str]]:
        return Ref(self._child("accessModes"))

    @property
    def selector(self) -> LabelSelectorRef:
        return LabelSelectorRef(self._child("selector"))

    @property
    def resources(self) -> VolumeResourceRequirementsRef:
        return VolumeResourceRequirementsRef(self._child("resources"))

    @property
    def volumeName(self) -> Ref[str]:
        return Ref(self._child("volumeName"))

    @property
    def storageClassName(self) -> Ref[str]:
        return Ref(self._child("storageClassName"))

    @property
    def volumeMode(self) -> Ref[str]:
        return Ref(self._child("volumeMode"))

    @property
    def dataSource(self) -> TypedLocalObjectReferenceRef:
        return TypedLocalObjectReferenceRef(self._child("dataSource"))

    @property
    def dataSourceRef(self) -> TypedObjectReferenceRef:
        return TypedObjectReferenceRef(self._child("dataSourceRef"))

    @property
    def volumeAttributesClassName(self) -> Ref[str]:
        return Ref(self._child("volumeAttributesClassName"))


@dataclass
class PersistentVolumeClaimTemplate:
    """PersistentVolumeClaimTemplate is the Kubernetes API type, every field taking a Val."""

    metadata: Optional[Val[ObjectMeta]] = None
    spec: Optional[Val[PersistentVolumeClaimSpec]] = None


class PersistentVolumeClaimTemplateRef(Ref["PersistentVolumeClaimTemplate"]):
    """Reads a PersistentVolumeClaimTemplate through its fields."""

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def spec(self) -> PersistentVolumeClaimSpecRef:
        return PersistentVolumeClaimSpecRef(self._child("spec"))


@dataclass
class PersistentVolumeClaimVolumeSource:
    """PersistentVolumeClaimVolumeSource is the Kubernetes API type, every field taking a Val."""

    claimName: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None


class PersistentVolumeClaimVolumeSourceRef(Ref["PersistentVolumeClaimVolumeSource"]):
    """Reads a PersistentVolumeClaimVolumeSource through its fields."""

    @property
    def claimName(self) -> Ref[str]:
        return Ref(self._child("claimName"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class PhotonPersistentDiskVolumeSource:
    """PhotonPersistentDiskVolumeSource is the Kubernetes API type, every field taking a Val."""

    pdID: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None


class PhotonPersistentDiskVolumeSourceRef(Ref["PhotonPersistentDiskVolumeSource"]):
    """Reads a PhotonPersistentDiskVolumeSource through its fields."""

    @property
    def pdID(self) -> Ref[str]:
        return Ref(self._child("pdID"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))


@dataclass
class Pod:
    """Pod is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[ObjectMeta]] = None
    spec: Optional[Val[PodSpec]] = None
    status: Optional[Val[PodStatus]] = None


class PodRef(Ref["Pod"]):
    """Reads a Pod through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def spec(self) -> PodSpecRef:
        return PodSpecRef(self._child("spec"))

    @property
    def status(self) -> PodStatusRef:
        return PodStatusRef(self._child("status"))


@dataclass
class PodAffinity:
    """PodAffinity is the Kubernetes API type, every field taking a Val."""

    requiredDuringSchedulingIgnoredDuringExecution: Optional[Val[Sequence[Val[PodAffinityTerm]]]] = None
    preferredDuringSchedulingIgnoredDuringExecution: Optional[Val[Sequence[Val[WeightedPodAffinityTerm]]]] = None


class PodAffinityRef(Ref["PodAffinity"]):
    """Reads a PodAffinity through its fields."""

    @property
    def requiredDuringSchedulingIgnoredDuringExecution(self) -> Ref[Sequence[PodAffinityTerm]]:
        return Ref(self._child("requiredDuringSchedulingIgnoredDuringExecution"))

    @property
    def preferredDuringSchedulingIgnoredDuringExecution(self) -> Ref[Sequence[WeightedPodAffinityTerm]]:
        return Ref(self._child("preferredDuringSchedulingIgnoredDuringExecution"))


@dataclass
class PodAffinityTerm:
    """PodAffinityTerm is the Kubernetes API type, every field taking a Val."""

    labelSelector: Optional[Val[LabelSelector]] = None
    namespaces: Optional[Val[Sequence[Val[str]]]] = None
    topologyKey: Optional[Val[str]] = None
    namespaceSelector: Optional[Val[LabelSelector]] = None
    matchLabelKeys: Optional[Val[Sequence[Val[str]]]] = None
    mismatchLabelKeys: Optional[Val[Sequence[Val[str]]]] = None


class PodAffinityTermRef(Ref["PodAffinityTerm"]):
    """Reads a PodAffinityTerm through its fields."""

    @property
    def labelSelector(self) -> LabelSelectorRef:
        return LabelSelectorRef(self._child("labelSelector"))

    @property
    def namespaces(self) -> Ref[Sequence[str]]:
        return Ref(self._child("namespaces"))

    @property
    def topologyKey(self) -> Ref[str]:
        return Ref(self._child("topologyKey"))

    @property
    def namespaceSelector(self) -> LabelSelectorRef:
        return LabelSelectorRef(self._child("namespaceSelector"))

    @property
    def matchLabelKeys(self) -> Ref[Sequence[str]]:
        return Ref(self._child("matchLabelKeys"))

    @property
    def mismatchLabelKeys(self) -> Ref[Sequence[str]]:
        return Ref(self._child("mismatchLabelKeys"))


@dataclass
class PodAntiAffinity:
    """PodAntiAffinity is the Kubernetes API type, every field taking a Val."""

    requiredDuringSchedulingIgnoredDuringExecution: Optional[Val[Sequence[Val[PodAffinityTerm]]]] = None
    preferredDuringSchedulingIgnoredDuringExecution: Optional[Val[Sequence[Val[WeightedPodAffinityTerm]]]] = None


class PodAntiAffinityRef(Ref["PodAntiAffinity"]):
    """Reads a PodAntiAffinity through its fields."""

    @property
    def requiredDuringSchedulingIgnoredDuringExecution(self) -> Ref[Sequence[PodAffinityTerm]]:
        return Ref(self._child("requiredDuringSchedulingIgnoredDuringExecution"))

    @property
    def preferredDuringSchedulingIgnoredDuringExecution(self) -> Ref[Sequence[WeightedPodAffinityTerm]]:
        return Ref(self._child("preferredDuringSchedulingIgnoredDuringExecution"))


@dataclass
class PodCertificateProjection:
    """PodCertificateProjection is the Kubernetes API type, every field taking a Val."""

    signerName: Optional[Val[str]] = None
    keyType: Optional[Val[str]] = None
    maxExpirationSeconds: Optional[Val[int]] = None
    credentialBundlePath: Optional[Val[str]] = None
    keyPath: Optional[Val[str]] = None
    certificateChainPath: Optional[Val[str]] = None
    userAnnotations: Optional[Val[Mapping[str, Val[str]]]] = None
    user: Optional[Val[int]] = None


class PodCertificateProjectionRef(Ref["PodCertificateProjection"]):
    """Reads a PodCertificateProjection through its fields."""

    @property
    def signerName(self) -> Ref[str]:
        return Ref(self._child("signerName"))

    @property
    def keyType(self) -> Ref[str]:
        return Ref(self._child("keyType"))

    @property
    def maxExpirationSeconds(self) -> Ref[int]:
        return Ref(self._child("maxExpirationSeconds"))

    @property
    def credentialBundlePath(self) -> Ref[str]:
        return Ref(self._child("credentialBundlePath"))

    @property
    def keyPath(self) -> Ref[str]:
        return Ref(self._child("keyPath"))

    @property
    def certificateChainPath(self) -> Ref[str]:
        return Ref(self._child("certificateChainPath"))

    @property
    def userAnnotations(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("userAnnotations"))

    @property
    def user(self) -> Ref[int]:
        return Ref(self._child("user"))


@dataclass
class PodCondition:
    """PodCondition is the Kubernetes API type, every field taking a Val."""

    type: Optional[Val[str]] = None
    observedGeneration: Optional[Val[int]] = None
    status: Optional[Val[str]] = None
    lastProbeTime: Optional[Val[str]] = None
    lastTransitionTime: Optional[Val[str]] = None
    reason: Optional[Val[str]] = None
    message: Optional[Val[str]] = None


class PodConditionRef(Ref["PodCondition"]):
    """Reads a PodCondition through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def observedGeneration(self) -> Ref[int]:
        return Ref(self._child("observedGeneration"))

    @property
    def status(self) -> Ref[str]:
        return Ref(self._child("status"))

    @property
    def lastProbeTime(self) -> Ref[str]:
        return Ref(self._child("lastProbeTime"))

    @property
    def lastTransitionTime(self) -> Ref[str]:
        return Ref(self._child("lastTransitionTime"))

    @property
    def reason(self) -> Ref[str]:
        return Ref(self._child("reason"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class PodDNSConfig:
    """PodDNSConfig is the Kubernetes API type, every field taking a Val."""

    nameservers: Optional[Val[Sequence[Val[str]]]] = None
    searches: Optional[Val[Sequence[Val[str]]]] = None
    options: Optional[Val[Sequence[Val[PodDNSConfigOption]]]] = None


class PodDNSConfigRef(Ref["PodDNSConfig"]):
    """Reads a PodDNSConfig through its fields."""

    @property
    def nameservers(self) -> Ref[Sequence[str]]:
        return Ref(self._child("nameservers"))

    @property
    def searches(self) -> Ref[Sequence[str]]:
        return Ref(self._child("searches"))

    @property
    def options(self) -> Ref[Sequence[PodDNSConfigOption]]:
        return Ref(self._child("options"))


@dataclass
class PodDNSConfigOption:
    """PodDNSConfigOption is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    value: Optional[Val[str]] = None


class PodDNSConfigOptionRef(Ref["PodDNSConfigOption"]):
    """Reads a PodDNSConfigOption through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def value(self) -> Ref[str]:
        return Ref(self._child("value"))


@dataclass
class PodExtendedResourceClaimStatus:
    """PodExtendedResourceClaimStatus is the Kubernetes API type, every field taking a Val."""

    requestMappings: Optional[Val[Sequence[Val[ContainerExtendedResourceRequest]]]] = None
    resourceClaimName: Optional[Val[str]] = None


class PodExtendedResourceClaimStatusRef(Ref["PodExtendedResourceClaimStatus"]):
    """Reads a PodExtendedResourceClaimStatus through its fields."""

    @property
    def requestMappings(self) -> Ref[Sequence[ContainerExtendedResourceRequest]]:
        return Ref(self._child("requestMappings"))

    @property
    def resourceClaimName(self) -> Ref[str]:
        return Ref(self._child("resourceClaimName"))


@dataclass
class PodFailurePolicy:
    """PodFailurePolicy is the Kubernetes API type, every field taking a Val."""

    rules: Optional[Val[Sequence[Val[PodFailurePolicyRule]]]] = None


class PodFailurePolicyRef(Ref["PodFailurePolicy"]):
    """Reads a PodFailurePolicy through its fields."""

    @property
    def rules(self) -> Ref[Sequence[PodFailurePolicyRule]]:
        return Ref(self._child("rules"))


@dataclass
class PodFailurePolicyOnExitCodesRequirement:
    """PodFailurePolicyOnExitCodesRequirement is the Kubernetes API type, every field taking a Val."""

    containerName: Optional[Val[str]] = None
    operator: Optional[Val[str]] = None
    values: Optional[Val[Sequence[Val[int]]]] = None


class PodFailurePolicyOnExitCodesRequirementRef(Ref["PodFailurePolicyOnExitCodesRequirement"]):
    """Reads a PodFailurePolicyOnExitCodesRequirement through its fields."""

    @property
    def containerName(self) -> Ref[str]:
        return Ref(self._child("containerName"))

    @property
    def operator(self) -> Ref[str]:
        return Ref(self._child("operator"))

    @property
    def values(self) -> Ref[Sequence[int]]:
        return Ref(self._child("values"))


@dataclass
class PodFailurePolicyOnPodConditionsPattern:
    """PodFailurePolicyOnPodConditionsPattern is the Kubernetes API type, every field taking a Val."""

    type: Optional[Val[str]] = None
    status: Optional[Val[str]] = None


class PodFailurePolicyOnPodConditionsPatternRef(Ref["PodFailurePolicyOnPodConditionsPattern"]):
    """Reads a PodFailurePolicyOnPodConditionsPattern through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def status(self) -> Ref[str]:
        return Ref(self._child("status"))


@dataclass
class PodFailurePolicyRule:
    """PodFailurePolicyRule is the Kubernetes API type, every field taking a Val."""

    action: Optional[Val[str]] = None
    onExitCodes: Optional[Val[PodFailurePolicyOnExitCodesRequirement]] = None
    onPodConditions: Optional[Val[Sequence[Val[PodFailurePolicyOnPodConditionsPattern]]]] = None


class PodFailurePolicyRuleRef(Ref["PodFailurePolicyRule"]):
    """Reads a PodFailurePolicyRule through its fields."""

    @property
    def action(self) -> Ref[str]:
        return Ref(self._child("action"))

    @property
    def onExitCodes(self) -> PodFailurePolicyOnExitCodesRequirementRef:
        return PodFailurePolicyOnExitCodesRequirementRef(self._child("onExitCodes"))

    @property
    def onPodConditions(self) -> Ref[Sequence[PodFailurePolicyOnPodConditionsPattern]]:
        return Ref(self._child("onPodConditions"))


@dataclass
class PodIP:
    """PodIP is the Kubernetes API type, every field taking a Val."""

    ip: Optional[Val[str]] = None


class PodIPRef(Ref["PodIP"]):
    """Reads a PodIP through its fields."""

    @property
    def ip(self) -> Ref[str]:
        return Ref(self._child("ip"))


@dataclass
class PodOS:
    """PodOS is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None


class PodOSRef(Ref["PodOS"]):
    """Reads a PodOS through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


@dataclass
class PodReadinessGate:
    """PodReadinessGate is the Kubernetes API type, every field taking a Val."""

    conditionType: Optional[Val[str]] = None


class PodReadinessGateRef(Ref["PodReadinessGate"]):
    """Reads a PodReadinessGate through its fields."""

    @property
    def conditionType(self) -> Ref[str]:
        return Ref(self._child("conditionType"))


@dataclass
class PodResourceClaim:
    """PodResourceClaim is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    resourceClaimName: Optional[Val[str]] = None
    resourceClaimTemplateName: Optional[Val[str]] = None


class PodResourceClaimRef(Ref["PodResourceClaim"]):
    """Reads a PodResourceClaim through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def resourceClaimName(self) -> Ref[str]:
        return Ref(self._child("resourceClaimName"))

    @property
    def resourceClaimTemplateName(self) -> Ref[str]:
        return Ref(self._child("resourceClaimTemplateName"))


@dataclass
class PodResourceClaimStatus:
    """PodResourceClaimStatus is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    resourceClaimName: Optional[Val[str]] = None


class PodResourceClaimStatusRef(Ref["PodResourceClaimStatus"]):
    """Reads a PodResourceClaimStatus through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def resourceClaimName(self) -> Ref[str]:
        return Ref(self._child("resourceClaimName"))


@dataclass
class PodSchedulingGate:
    """PodSchedulingGate is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None


class PodSchedulingGateRef(Ref["PodSchedulingGate"]):
    """Reads a PodSchedulingGate through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


@dataclass
class PodSchedulingGroup:
    """PodSchedulingGroup is the Kubernetes API type, every field taking a Val."""

    podGroupName: Optional[Val[str]] = None


class PodSchedulingGroupRef(Ref["PodSchedulingGroup"]):
    """Reads a PodSchedulingGroup through its fields."""

    @property
    def podGroupName(self) -> Ref[str]:
        return Ref(self._child("podGroupName"))


@dataclass
class PodSecurityContext:
    """PodSecurityContext is the Kubernetes API type, every field taking a Val."""

    seLinuxOptions: Optional[Val[SELinuxOptions]] = None
    windowsOptions: Optional[Val[WindowsSecurityContextOptions]] = None
    runAsUser: Optional[Val[int]] = None
    runAsGroup: Optional[Val[int]] = None
    runAsNonRoot: Optional[Val[bool]] = None
    supplementalGroups: Optional[Val[Sequence[Val[int]]]] = None
    supplementalGroupsPolicy: Optional[Val[str]] = None
    fsGroup: Optional[Val[int]] = None
    sysctls: Optional[Val[Sequence[Val[Sysctl]]]] = None
    fsGroupChangePolicy: Optional[Val[str]] = None
    seccompProfile: Optional[Val[SeccompProfile]] = None
    appArmorProfile: Optional[Val[AppArmorProfile]] = None
    seLinuxChangePolicy: Optional[Val[str]] = None


class PodSecurityContextRef(Ref["PodSecurityContext"]):
    """Reads a PodSecurityContext through its fields."""

    @property
    def seLinuxOptions(self) -> SELinuxOptionsRef:
        return SELinuxOptionsRef(self._child("seLinuxOptions"))

    @property
    def windowsOptions(self) -> WindowsSecurityContextOptionsRef:
        return WindowsSecurityContextOptionsRef(self._child("windowsOptions"))

    @property
    def runAsUser(self) -> Ref[int]:
        return Ref(self._child("runAsUser"))

    @property
    def runAsGroup(self) -> Ref[int]:
        return Ref(self._child("runAsGroup"))

    @property
    def runAsNonRoot(self) -> Ref[bool]:
        return Ref(self._child("runAsNonRoot"))

    @property
    def supplementalGroups(self) -> Ref[Sequence[int]]:
        return Ref(self._child("supplementalGroups"))

    @property
    def supplementalGroupsPolicy(self) -> Ref[str]:
        return Ref(self._child("supplementalGroupsPolicy"))

    @property
    def fsGroup(self) -> Ref[int]:
        return Ref(self._child("fsGroup"))

    @property
    def sysctls(self) -> Ref[Sequence[Sysctl]]:
        return Ref(self._child("sysctls"))

    @property
    def fsGroupChangePolicy(self) -> Ref[str]:
        return Ref(self._child("fsGroupChangePolicy"))

    @property
    def seccompProfile(self) -> SeccompProfileRef:
        return SeccompProfileRef(self._child("seccompProfile"))

    @property
    def appArmorProfile(self) -> AppArmorProfileRef:
        return AppArmorProfileRef(self._child("appArmorProfile"))

    @property
    def seLinuxChangePolicy(self) -> Ref[str]:
        return Ref(self._child("seLinuxChangePolicy"))


@dataclass
class PodSpec:
    """PodSpec is the Kubernetes API type, every field taking a Val."""

    volumes: Optional[Val[Sequence[Val[Volume]]]] = None
    initContainers: Optional[Val[Sequence[Val[Container]]]] = None
    containers: Optional[Val[Sequence[Val[Container]]]] = None
    ephemeralContainers: Optional[Val[Sequence[Val[EphemeralContainer]]]] = None
    restartPolicy: Optional[Val[str]] = None
    terminationGracePeriodSeconds: Optional[Val[int]] = None
    activeDeadlineSeconds: Optional[Val[int]] = None
    dnsPolicy: Optional[Val[str]] = None
    nodeSelector: Optional[Val[Mapping[str, Val[str]]]] = None
    serviceAccountName: Optional[Val[str]] = None
    serviceAccount: Optional[Val[str]] = None
    automountServiceAccountToken: Optional[Val[bool]] = None
    nodeName: Optional[Val[str]] = None
    hostNetwork: Optional[Val[bool]] = None
    hostPID: Optional[Val[bool]] = None
    hostIPC: Optional[Val[bool]] = None
    shareProcessNamespace: Optional[Val[bool]] = None
    securityContext: Optional[Val[PodSecurityContext]] = None
    imagePullSecrets: Optional[Val[Sequence[Val[LocalObjectReference]]]] = None
    hostname: Optional[Val[str]] = None
    subdomain: Optional[Val[str]] = None
    affinity: Optional[Val[Affinity]] = None
    schedulerName: Optional[Val[str]] = None
    tolerations: Optional[Val[Sequence[Val[Toleration]]]] = None
    hostAliases: Optional[Val[Sequence[Val[HostAlias]]]] = None
    priorityClassName: Optional[Val[str]] = None
    priority: Optional[Val[int]] = None
    dnsConfig: Optional[Val[PodDNSConfig]] = None
    readinessGates: Optional[Val[Sequence[Val[PodReadinessGate]]]] = None
    runtimeClassName: Optional[Val[str]] = None
    enableServiceLinks: Optional[Val[bool]] = None
    preemptionPolicy: Optional[Val[str]] = None
    overhead: Optional[Val[Mapping[str, Val[str]]]] = None
    topologySpreadConstraints: Optional[Val[Sequence[Val[TopologySpreadConstraint]]]] = None
    setHostnameAsFQDN: Optional[Val[bool]] = None
    os: Optional[Val[PodOS]] = None
    hostUsers: Optional[Val[bool]] = None
    schedulingGates: Optional[Val[Sequence[Val[PodSchedulingGate]]]] = None
    resourceClaims: Optional[Val[Sequence[Val[PodResourceClaim]]]] = None
    resources: Optional[Val[ResourceRequirements]] = None
    hostnameOverride: Optional[Val[str]] = None
    schedulingGroup: Optional[Val[PodSchedulingGroup]] = None
    evictionResponders: Optional[Val[Sequence[Val[EvictionResponder]]]] = None


class PodSpecRef(Ref["PodSpec"]):
    """Reads a PodSpec through its fields."""

    @property
    def volumes(self) -> Ref[Sequence[Volume]]:
        return Ref(self._child("volumes"))

    @property
    def initContainers(self) -> Ref[Sequence[Container]]:
        return Ref(self._child("initContainers"))

    @property
    def containers(self) -> Ref[Sequence[Container]]:
        return Ref(self._child("containers"))

    @property
    def ephemeralContainers(self) -> Ref[Sequence[EphemeralContainer]]:
        return Ref(self._child("ephemeralContainers"))

    @property
    def restartPolicy(self) -> Ref[str]:
        return Ref(self._child("restartPolicy"))

    @property
    def terminationGracePeriodSeconds(self) -> Ref[int]:
        return Ref(self._child("terminationGracePeriodSeconds"))

    @property
    def activeDeadlineSeconds(self) -> Ref[int]:
        return Ref(self._child("activeDeadlineSeconds"))

    @property
    def dnsPolicy(self) -> Ref[str]:
        return Ref(self._child("dnsPolicy"))

    @property
    def nodeSelector(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("nodeSelector"))

    @property
    def serviceAccountName(self) -> Ref[str]:
        return Ref(self._child("serviceAccountName"))

    @property
    def serviceAccount(self) -> Ref[str]:
        return Ref(self._child("serviceAccount"))

    @property
    def automountServiceAccountToken(self) -> Ref[bool]:
        return Ref(self._child("automountServiceAccountToken"))

    @property
    def nodeName(self) -> Ref[str]:
        return Ref(self._child("nodeName"))

    @property
    def hostNetwork(self) -> Ref[bool]:
        return Ref(self._child("hostNetwork"))

    @property
    def hostPID(self) -> Ref[bool]:
        return Ref(self._child("hostPID"))

    @property
    def hostIPC(self) -> Ref[bool]:
        return Ref(self._child("hostIPC"))

    @property
    def shareProcessNamespace(self) -> Ref[bool]:
        return Ref(self._child("shareProcessNamespace"))

    @property
    def securityContext(self) -> PodSecurityContextRef:
        return PodSecurityContextRef(self._child("securityContext"))

    @property
    def imagePullSecrets(self) -> Ref[Sequence[LocalObjectReference]]:
        return Ref(self._child("imagePullSecrets"))

    @property
    def hostname(self) -> Ref[str]:
        return Ref(self._child("hostname"))

    @property
    def subdomain(self) -> Ref[str]:
        return Ref(self._child("subdomain"))

    @property
    def affinity(self) -> AffinityRef:
        return AffinityRef(self._child("affinity"))

    @property
    def schedulerName(self) -> Ref[str]:
        return Ref(self._child("schedulerName"))

    @property
    def tolerations(self) -> Ref[Sequence[Toleration]]:
        return Ref(self._child("tolerations"))

    @property
    def hostAliases(self) -> Ref[Sequence[HostAlias]]:
        return Ref(self._child("hostAliases"))

    @property
    def priorityClassName(self) -> Ref[str]:
        return Ref(self._child("priorityClassName"))

    @property
    def priority(self) -> Ref[int]:
        return Ref(self._child("priority"))

    @property
    def dnsConfig(self) -> PodDNSConfigRef:
        return PodDNSConfigRef(self._child("dnsConfig"))

    @property
    def readinessGates(self) -> Ref[Sequence[PodReadinessGate]]:
        return Ref(self._child("readinessGates"))

    @property
    def runtimeClassName(self) -> Ref[str]:
        return Ref(self._child("runtimeClassName"))

    @property
    def enableServiceLinks(self) -> Ref[bool]:
        return Ref(self._child("enableServiceLinks"))

    @property
    def preemptionPolicy(self) -> Ref[str]:
        return Ref(self._child("preemptionPolicy"))

    @property
    def overhead(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("overhead"))

    @property
    def topologySpreadConstraints(self) -> Ref[Sequence[TopologySpreadConstraint]]:
        return Ref(self._child("topologySpreadConstraints"))

    @property
    def setHostnameAsFQDN(self) -> Ref[bool]:
        return Ref(self._child("setHostnameAsFQDN"))

    @property
    def os(self) -> PodOSRef:
        return PodOSRef(self._child("os"))

    @property
    def hostUsers(self) -> Ref[bool]:
        return Ref(self._child("hostUsers"))

    @property
    def schedulingGates(self) -> Ref[Sequence[PodSchedulingGate]]:
        return Ref(self._child("schedulingGates"))

    @property
    def resourceClaims(self) -> Ref[Sequence[PodResourceClaim]]:
        return Ref(self._child("resourceClaims"))

    @property
    def resources(self) -> ResourceRequirementsRef:
        return ResourceRequirementsRef(self._child("resources"))

    @property
    def hostnameOverride(self) -> Ref[str]:
        return Ref(self._child("hostnameOverride"))

    @property
    def schedulingGroup(self) -> PodSchedulingGroupRef:
        return PodSchedulingGroupRef(self._child("schedulingGroup"))

    @property
    def evictionResponders(self) -> Ref[Sequence[EvictionResponder]]:
        return Ref(self._child("evictionResponders"))


@dataclass
class PodStatus:
    """PodStatus is the Kubernetes API type, every field taking a Val."""

    observedGeneration: Optional[Val[int]] = None
    phase: Optional[Val[str]] = None
    conditions: Optional[Val[Sequence[Val[PodCondition]]]] = None
    message: Optional[Val[str]] = None
    reason: Optional[Val[str]] = None
    nominatedNodeName: Optional[Val[str]] = None
    hostIP: Optional[Val[str]] = None
    hostIPs: Optional[Val[Sequence[Val[HostIP]]]] = None
    podIP: Optional[Val[str]] = None
    podIPs: Optional[Val[Sequence[Val[PodIP]]]] = None
    startTime: Optional[Val[str]] = None
    initContainerStatuses: Optional[Val[Sequence[Val[ContainerStatus]]]] = None
    containerStatuses: Optional[Val[Sequence[Val[ContainerStatus]]]] = None
    qosClass: Optional[Val[str]] = None
    ephemeralContainerStatuses: Optional[Val[Sequence[Val[ContainerStatus]]]] = None
    resize: Optional[Val[str]] = None
    resourceClaimStatuses: Optional[Val[Sequence[Val[PodResourceClaimStatus]]]] = None
    extendedResourceClaimStatus: Optional[Val[PodExtendedResourceClaimStatus]] = None
    allocatedResources: Optional[Val[Mapping[str, Val[str]]]] = None
    resources: Optional[Val[ResourceRequirements]] = None
    nodeAllocatableResourceClaimStatuses: Optional[Val[Sequence[Val[NodeAllocatableResourceClaimStatus]]]] = None
    volumeHealth: Optional[Val[Sequence[Val[PodVolumeHealth]]]] = None


class PodStatusRef(Ref["PodStatus"]):
    """Reads a PodStatus through its fields."""

    @property
    def observedGeneration(self) -> Ref[int]:
        return Ref(self._child("observedGeneration"))

    @property
    def phase(self) -> Ref[str]:
        return Ref(self._child("phase"))

    @property
    def conditions(self) -> Ref[Sequence[PodCondition]]:
        return Ref(self._child("conditions"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))

    @property
    def reason(self) -> Ref[str]:
        return Ref(self._child("reason"))

    @property
    def nominatedNodeName(self) -> Ref[str]:
        return Ref(self._child("nominatedNodeName"))

    @property
    def hostIP(self) -> Ref[str]:
        return Ref(self._child("hostIP"))

    @property
    def hostIPs(self) -> Ref[Sequence[HostIP]]:
        return Ref(self._child("hostIPs"))

    @property
    def podIP(self) -> Ref[str]:
        return Ref(self._child("podIP"))

    @property
    def podIPs(self) -> Ref[Sequence[PodIP]]:
        return Ref(self._child("podIPs"))

    @property
    def startTime(self) -> Ref[str]:
        return Ref(self._child("startTime"))

    @property
    def initContainerStatuses(self) -> Ref[Sequence[ContainerStatus]]:
        return Ref(self._child("initContainerStatuses"))

    @property
    def containerStatuses(self) -> Ref[Sequence[ContainerStatus]]:
        return Ref(self._child("containerStatuses"))

    @property
    def qosClass(self) -> Ref[str]:
        return Ref(self._child("qosClass"))

    @property
    def ephemeralContainerStatuses(self) -> Ref[Sequence[ContainerStatus]]:
        return Ref(self._child("ephemeralContainerStatuses"))

    @property
    def resize(self) -> Ref[str]:
        return Ref(self._child("resize"))

    @property
    def resourceClaimStatuses(self) -> Ref[Sequence[PodResourceClaimStatus]]:
        return Ref(self._child("resourceClaimStatuses"))

    @property
    def extendedResourceClaimStatus(self) -> PodExtendedResourceClaimStatusRef:
        return PodExtendedResourceClaimStatusRef(self._child("extendedResourceClaimStatus"))

    @property
    def allocatedResources(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("allocatedResources"))

    @property
    def resources(self) -> ResourceRequirementsRef:
        return ResourceRequirementsRef(self._child("resources"))

    @property
    def nodeAllocatableResourceClaimStatuses(self) -> Ref[Sequence[NodeAllocatableResourceClaimStatus]]:
        return Ref(self._child("nodeAllocatableResourceClaimStatuses"))

    @property
    def volumeHealth(self) -> Ref[Sequence[PodVolumeHealth]]:
        return Ref(self._child("volumeHealth"))


@dataclass
class PodTemplateSpec:
    """PodTemplateSpec is the Kubernetes API type, every field taking a Val."""

    metadata: Optional[Val[ObjectMeta]] = None
    spec: Optional[Val[PodSpec]] = None


class PodTemplateSpecRef(Ref["PodTemplateSpec"]):
    """Reads a PodTemplateSpec through its fields."""

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def spec(self) -> PodSpecRef:
        return PodSpecRef(self._child("spec"))


@dataclass
class PodVolumeHealth:
    """PodVolumeHealth is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    healthConditions: Optional[Val[Sequence[Val[VolumeHealthCondition]]]] = None
    lastTransitionTime: Optional[Val[str]] = None


class PodVolumeHealthRef(Ref["PodVolumeHealth"]):
    """Reads a PodVolumeHealth through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def healthConditions(self) -> Ref[Sequence[VolumeHealthCondition]]:
        return Ref(self._child("healthConditions"))

    @property
    def lastTransitionTime(self) -> Ref[str]:
        return Ref(self._child("lastTransitionTime"))


@dataclass
class PortStatus:
    """PortStatus is the Kubernetes API type, every field taking a Val."""

    port: Optional[Val[int]] = None
    protocol: Optional[Val[str]] = None
    error: Optional[Val[str]] = None


class PortStatusRef(Ref["PortStatus"]):
    """Reads a PortStatus through its fields."""

    @property
    def port(self) -> Ref[int]:
        return Ref(self._child("port"))

    @property
    def protocol(self) -> Ref[str]:
        return Ref(self._child("protocol"))

    @property
    def error(self) -> Ref[str]:
        return Ref(self._child("error"))


@dataclass
class PortworxVolumeSource:
    """PortworxVolumeSource is the Kubernetes API type, every field taking a Val."""

    volumeID: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None


class PortworxVolumeSourceRef(Ref["PortworxVolumeSource"]):
    """Reads a PortworxVolumeSource through its fields."""

    @property
    def volumeID(self) -> Ref[str]:
        return Ref(self._child("volumeID"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class PreferredSchedulingTerm:
    """PreferredSchedulingTerm is the Kubernetes API type, every field taking a Val."""

    weight: Optional[Val[int]] = None
    preference: Optional[Val[NodeSelectorTerm]] = None


class PreferredSchedulingTermRef(Ref["PreferredSchedulingTerm"]):
    """Reads a PreferredSchedulingTerm through its fields."""

    @property
    def weight(self) -> Ref[int]:
        return Ref(self._child("weight"))

    @property
    def preference(self) -> NodeSelectorTermRef:
        return NodeSelectorTermRef(self._child("preference"))


@dataclass
class Probe:
    """Probe is the Kubernetes API type, every field taking a Val."""

    exec: Optional[Val[ExecAction]] = None
    httpGet: Optional[Val[HTTPGetAction]] = None
    tcpSocket: Optional[Val[TCPSocketAction]] = None
    grpc: Optional[Val[GRPCAction]] = None
    initialDelaySeconds: Optional[Val[int]] = None
    timeoutSeconds: Optional[Val[int]] = None
    periodSeconds: Optional[Val[int]] = None
    successThreshold: Optional[Val[int]] = None
    failureThreshold: Optional[Val[int]] = None
    terminationGracePeriodSeconds: Optional[Val[int]] = None


class ProbeRef(Ref["Probe"]):
    """Reads a Probe through its fields."""

    @property
    def exec(self) -> ExecActionRef:
        return ExecActionRef(self._child("exec"))

    @property
    def httpGet(self) -> HTTPGetActionRef:
        return HTTPGetActionRef(self._child("httpGet"))

    @property
    def tcpSocket(self) -> TCPSocketActionRef:
        return TCPSocketActionRef(self._child("tcpSocket"))

    @property
    def grpc(self) -> GRPCActionRef:
        return GRPCActionRef(self._child("grpc"))

    @property
    def initialDelaySeconds(self) -> Ref[int]:
        return Ref(self._child("initialDelaySeconds"))

    @property
    def timeoutSeconds(self) -> Ref[int]:
        return Ref(self._child("timeoutSeconds"))

    @property
    def periodSeconds(self) -> Ref[int]:
        return Ref(self._child("periodSeconds"))

    @property
    def successThreshold(self) -> Ref[int]:
        return Ref(self._child("successThreshold"))

    @property
    def failureThreshold(self) -> Ref[int]:
        return Ref(self._child("failureThreshold"))

    @property
    def terminationGracePeriodSeconds(self) -> Ref[int]:
        return Ref(self._child("terminationGracePeriodSeconds"))


@dataclass
class ProbeHandler:
    """ProbeHandler is the Kubernetes API type, every field taking a Val."""

    exec: Optional[Val[ExecAction]] = None
    httpGet: Optional[Val[HTTPGetAction]] = None
    tcpSocket: Optional[Val[TCPSocketAction]] = None
    grpc: Optional[Val[GRPCAction]] = None


class ProbeHandlerRef(Ref["ProbeHandler"]):
    """Reads a ProbeHandler through its fields."""

    @property
    def exec(self) -> ExecActionRef:
        return ExecActionRef(self._child("exec"))

    @property
    def httpGet(self) -> HTTPGetActionRef:
        return HTTPGetActionRef(self._child("httpGet"))

    @property
    def tcpSocket(self) -> TCPSocketActionRef:
        return TCPSocketActionRef(self._child("tcpSocket"))

    @property
    def grpc(self) -> GRPCActionRef:
        return GRPCActionRef(self._child("grpc"))


@dataclass
class ProjectedVolumeSource:
    """ProjectedVolumeSource is the Kubernetes API type, every field taking a Val."""

    sources: Optional[Val[Sequence[Val[VolumeProjection]]]] = None
    defaultMode: Optional[Val[int]] = None
    defaultUser: Optional[Val[int]] = None


class ProjectedVolumeSourceRef(Ref["ProjectedVolumeSource"]):
    """Reads a ProjectedVolumeSource through its fields."""

    @property
    def sources(self) -> Ref[Sequence[VolumeProjection]]:
        return Ref(self._child("sources"))

    @property
    def defaultMode(self) -> Ref[int]:
        return Ref(self._child("defaultMode"))

    @property
    def defaultUser(self) -> Ref[int]:
        return Ref(self._child("defaultUser"))


@dataclass
class QuobyteVolumeSource:
    """QuobyteVolumeSource is the Kubernetes API type, every field taking a Val."""

    registry: Optional[Val[str]] = None
    volume: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None
    user: Optional[Val[str]] = None
    group: Optional[Val[str]] = None
    tenant: Optional[Val[str]] = None


class QuobyteVolumeSourceRef(Ref["QuobyteVolumeSource"]):
    """Reads a QuobyteVolumeSource through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def volume(self) -> Ref[str]:
        return Ref(self._child("volume"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def user(self) -> Ref[str]:
        return Ref(self._child("user"))

    @property
    def group(self) -> Ref[str]:
        return Ref(self._child("group"))

    @property
    def tenant(self) -> Ref[str]:
        return Ref(self._child("tenant"))


@dataclass
class RBDVolumeSource:
    """RBDVolumeSource is the Kubernetes API type, every field taking a Val."""

    monitors: Optional[Val[Sequence[Val[str]]]] = None
    image: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    pool: Optional[Val[str]] = None
    user: Optional[Val[str]] = None
    keyring: Optional[Val[str]] = None
    secretRef: Optional[Val[LocalObjectReference]] = None
    readOnly: Optional[Val[bool]] = None


class RBDVolumeSourceRef(Ref["RBDVolumeSource"]):
    """Reads a RBDVolumeSource through its fields."""

    @property
    def monitors(self) -> Ref[Sequence[str]]:
        return Ref(self._child("monitors"))

    @property
    def image(self) -> Ref[str]:
        return Ref(self._child("image"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def pool(self) -> Ref[str]:
        return Ref(self._child("pool"))

    @property
    def user(self) -> Ref[str]:
        return Ref(self._child("user"))

    @property
    def keyring(self) -> Ref[str]:
        return Ref(self._child("keyring"))

    @property
    def secretRef(self) -> LocalObjectReferenceRef:
        return LocalObjectReferenceRef(self._child("secretRef"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class ResourceClaim:
    """ResourceClaim is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    request: Optional[Val[str]] = None


class ResourceClaimRef(Ref["ResourceClaim"]):
    """Reads a ResourceClaim through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def request(self) -> Ref[str]:
        return Ref(self._child("request"))


@dataclass
class ResourceFieldSelector:
    """ResourceFieldSelector is the Kubernetes API type, every field taking a Val."""

    containerName: Optional[Val[str]] = None
    resource: Optional[Val[str]] = None
    divisor: Optional[Val[str]] = None


class ResourceFieldSelectorRef(Ref["ResourceFieldSelector"]):
    """Reads a ResourceFieldSelector through its fields."""

    @property
    def containerName(self) -> Ref[str]:
        return Ref(self._child("containerName"))

    @property
    def resource(self) -> Ref[str]:
        return Ref(self._child("resource"))

    @property
    def divisor(self) -> Ref[str]:
        return Ref(self._child("divisor"))


@dataclass
class ResourceHealth:
    """ResourceHealth is the Kubernetes API type, every field taking a Val."""

    resourceID: Optional[Val[str]] = None
    health: Optional[Val[str]] = None
    message: Optional[Val[str]] = None


class ResourceHealthRef(Ref["ResourceHealth"]):
    """Reads a ResourceHealth through its fields."""

    @property
    def resourceID(self) -> Ref[str]:
        return Ref(self._child("resourceID"))

    @property
    def health(self) -> Ref[str]:
        return Ref(self._child("health"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class ResourceRequirements:
    """ResourceRequirements is the Kubernetes API type, every field taking a Val."""

    limits: Optional[Val[Mapping[str, Val[str]]]] = None
    requests: Optional[Val[Mapping[str, Val[str]]]] = None
    claims: Optional[Val[Sequence[Val[ResourceClaim]]]] = None


class ResourceRequirementsRef(Ref["ResourceRequirements"]):
    """Reads a ResourceRequirements through its fields."""

    @property
    def limits(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("limits"))

    @property
    def requests(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("requests"))

    @property
    def claims(self) -> Ref[Sequence[ResourceClaim]]:
        return Ref(self._child("claims"))


@dataclass
class ResourceStatus:
    """ResourceStatus is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    resources: Optional[Val[Sequence[Val[ResourceHealth]]]] = None


class ResourceStatusRef(Ref["ResourceStatus"]):
    """Reads a ResourceStatus through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def resources(self) -> Ref[Sequence[ResourceHealth]]:
        return Ref(self._child("resources"))


@dataclass
class RollingUpdateDeployment:
    """RollingUpdateDeployment is the Kubernetes API type, every field taking a Val."""

    maxUnavailable: Optional[Val[IntOrString]] = None
    maxSurge: Optional[Val[IntOrString]] = None


class RollingUpdateDeploymentRef(Ref["RollingUpdateDeployment"]):
    """Reads a RollingUpdateDeployment through its fields."""

    @property
    def maxUnavailable(self) -> Ref[IntOrString]:
        return Ref(self._child("maxUnavailable"))

    @property
    def maxSurge(self) -> Ref[IntOrString]:
        return Ref(self._child("maxSurge"))


@dataclass
class SELinuxOptions:
    """SELinuxOptions is the Kubernetes API type, every field taking a Val."""

    user: Optional[Val[str]] = None
    role: Optional[Val[str]] = None
    type: Optional[Val[str]] = None
    level: Optional[Val[str]] = None


class SELinuxOptionsRef(Ref["SELinuxOptions"]):
    """Reads a SELinuxOptions through its fields."""

    @property
    def user(self) -> Ref[str]:
        return Ref(self._child("user"))

    @property
    def role(self) -> Ref[str]:
        return Ref(self._child("role"))

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def level(self) -> Ref[str]:
        return Ref(self._child("level"))


@dataclass
class ScaleIOVolumeSource:
    """ScaleIOVolumeSource is the Kubernetes API type, every field taking a Val."""

    gateway: Optional[Val[str]] = None
    system: Optional[Val[str]] = None
    secretRef: Optional[Val[LocalObjectReference]] = None
    sslEnabled: Optional[Val[bool]] = None
    protectionDomain: Optional[Val[str]] = None
    storagePool: Optional[Val[str]] = None
    storageMode: Optional[Val[str]] = None
    volumeName: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None


class ScaleIOVolumeSourceRef(Ref["ScaleIOVolumeSource"]):
    """Reads a ScaleIOVolumeSource through its fields."""

    @property
    def gateway(self) -> Ref[str]:
        return Ref(self._child("gateway"))

    @property
    def system(self) -> Ref[str]:
        return Ref(self._child("system"))

    @property
    def secretRef(self) -> LocalObjectReferenceRef:
        return LocalObjectReferenceRef(self._child("secretRef"))

    @property
    def sslEnabled(self) -> Ref[bool]:
        return Ref(self._child("sslEnabled"))

    @property
    def protectionDomain(self) -> Ref[str]:
        return Ref(self._child("protectionDomain"))

    @property
    def storagePool(self) -> Ref[str]:
        return Ref(self._child("storagePool"))

    @property
    def storageMode(self) -> Ref[str]:
        return Ref(self._child("storageMode"))

    @property
    def volumeName(self) -> Ref[str]:
        return Ref(self._child("volumeName"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))


@dataclass
class SeccompProfile:
    """SeccompProfile is the Kubernetes API type, every field taking a Val."""

    type: Optional[Val[str]] = None
    localhostProfile: Optional[Val[str]] = None


class SeccompProfileRef(Ref["SeccompProfile"]):
    """Reads a SeccompProfile through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def localhostProfile(self) -> Ref[str]:
        return Ref(self._child("localhostProfile"))


@dataclass
class Secret:
    """Secret is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[ObjectMeta]] = None
    immutable: Optional[Val[bool]] = None
    data: Optional[Val[Mapping[str, Val[str]]]] = None
    stringData: Optional[Val[Mapping[str, Val[str]]]] = None
    type: Optional[Val[str]] = None


class SecretRef(Ref["Secret"]):
    """Reads a Secret through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def immutable(self) -> Ref[bool]:
        return Ref(self._child("immutable"))

    @property
    def data(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("data"))

    @property
    def stringData(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("stringData"))

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))


@dataclass
class SecretEnvSource:
    """SecretEnvSource is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    optional: Optional[Val[bool]] = None


class SecretEnvSourceRef(Ref["SecretEnvSource"]):
    """Reads a SecretEnvSource through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))


@dataclass
class SecretKeySelector:
    """SecretKeySelector is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    key: Optional[Val[str]] = None
    optional: Optional[Val[bool]] = None


class SecretKeySelectorRef(Ref["SecretKeySelector"]):
    """Reads a SecretKeySelector through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))


@dataclass
class SecretProjection:
    """SecretProjection is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    items: Optional[Val[Sequence[Val[KeyToPath]]]] = None
    optional: Optional[Val[bool]] = None


class SecretProjectionRef(Ref["SecretProjection"]):
    """Reads a SecretProjection through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def items(self) -> Ref[Sequence[KeyToPath]]:
        return Ref(self._child("items"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))


@dataclass
class SecretVolumeSource:
    """SecretVolumeSource is the Kubernetes API type, every field taking a Val."""

    secretName: Optional[Val[str]] = None
    items: Optional[Val[Sequence[Val[KeyToPath]]]] = None
    defaultMode: Optional[Val[int]] = None
    optional: Optional[Val[bool]] = None
    defaultUser: Optional[Val[int]] = None


class SecretVolumeSourceRef(Ref["SecretVolumeSource"]):
    """Reads a SecretVolumeSource through its fields."""

    @property
    def secretName(self) -> Ref[str]:
        return Ref(self._child("secretName"))

    @property
    def items(self) -> Ref[Sequence[KeyToPath]]:
        return Ref(self._child("items"))

    @property
    def defaultMode(self) -> Ref[int]:
        return Ref(self._child("defaultMode"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))

    @property
    def defaultUser(self) -> Ref[int]:
        return Ref(self._child("defaultUser"))


@dataclass
class SecurityContext:
    """SecurityContext is the Kubernetes API type, every field taking a Val."""

    capabilities: Optional[Val[Capabilities]] = None
    privileged: Optional[Val[bool]] = None
    seLinuxOptions: Optional[Val[SELinuxOptions]] = None
    windowsOptions: Optional[Val[WindowsSecurityContextOptions]] = None
    runAsUser: Optional[Val[int]] = None
    runAsGroup: Optional[Val[int]] = None
    runAsNonRoot: Optional[Val[bool]] = None
    readOnlyRootFilesystem: Optional[Val[bool]] = None
    allowPrivilegeEscalation: Optional[Val[bool]] = None
    procMount: Optional[Val[str]] = None
    seccompProfile: Optional[Val[SeccompProfile]] = None
    appArmorProfile: Optional[Val[AppArmorProfile]] = None


class SecurityContextRef(Ref["SecurityContext"]):
    """Reads a SecurityContext through its fields."""

    @property
    def capabilities(self) -> CapabilitiesRef:
        return CapabilitiesRef(self._child("capabilities"))

    @property
    def privileged(self) -> Ref[bool]:
        return Ref(self._child("privileged"))

    @property
    def seLinuxOptions(self) -> SELinuxOptionsRef:
        return SELinuxOptionsRef(self._child("seLinuxOptions"))

    @property
    def windowsOptions(self) -> WindowsSecurityContextOptionsRef:
        return WindowsSecurityContextOptionsRef(self._child("windowsOptions"))

    @property
    def runAsUser(self) -> Ref[int]:
        return Ref(self._child("runAsUser"))

    @property
    def runAsGroup(self) -> Ref[int]:
        return Ref(self._child("runAsGroup"))

    @property
    def runAsNonRoot(self) -> Ref[bool]:
        return Ref(self._child("runAsNonRoot"))

    @property
    def readOnlyRootFilesystem(self) -> Ref[bool]:
        return Ref(self._child("readOnlyRootFilesystem"))

    @property
    def allowPrivilegeEscalation(self) -> Ref[bool]:
        return Ref(self._child("allowPrivilegeEscalation"))

    @property
    def procMount(self) -> Ref[str]:
        return Ref(self._child("procMount"))

    @property
    def seccompProfile(self) -> SeccompProfileRef:
        return SeccompProfileRef(self._child("seccompProfile"))

    @property
    def appArmorProfile(self) -> AppArmorProfileRef:
        return AppArmorProfileRef(self._child("appArmorProfile"))


@dataclass
class Service:
    """Service is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[ObjectMeta]] = None
    spec: Optional[Val[ServiceSpec]] = None
    status: Optional[Val[ServiceStatus]] = None


class ServiceRef(Ref["Service"]):
    """Reads a Service through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def spec(self) -> ServiceSpecRef:
        return ServiceSpecRef(self._child("spec"))

    @property
    def status(self) -> ServiceStatusRef:
        return ServiceStatusRef(self._child("status"))


@dataclass
class ServiceAccount:
    """ServiceAccount is the Kubernetes API type, every field taking a Val."""

    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[ObjectMeta]] = None
    secrets: Optional[Val[Sequence[Val[ObjectReference]]]] = None
    imagePullSecrets: Optional[Val[Sequence[Val[LocalObjectReference]]]] = None
    automountServiceAccountToken: Optional[Val[bool]] = None


class ServiceAccountRef(Ref["ServiceAccount"]):
    """Reads a ServiceAccount through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> ObjectMetaRef:
        return ObjectMetaRef(self._child("metadata"))

    @property
    def secrets(self) -> Ref[Sequence[ObjectReference]]:
        return Ref(self._child("secrets"))

    @property
    def imagePullSecrets(self) -> Ref[Sequence[LocalObjectReference]]:
        return Ref(self._child("imagePullSecrets"))

    @property
    def automountServiceAccountToken(self) -> Ref[bool]:
        return Ref(self._child("automountServiceAccountToken"))


@dataclass
class ServiceAccountTokenProjection:
    """ServiceAccountTokenProjection is the Kubernetes API type, every field taking a Val."""

    audience: Optional[Val[str]] = None
    expirationSeconds: Optional[Val[int]] = None
    path: Optional[Val[str]] = None
    user: Optional[Val[int]] = None


class ServiceAccountTokenProjectionRef(Ref["ServiceAccountTokenProjection"]):
    """Reads a ServiceAccountTokenProjection through its fields."""

    @property
    def audience(self) -> Ref[str]:
        return Ref(self._child("audience"))

    @property
    def expirationSeconds(self) -> Ref[int]:
        return Ref(self._child("expirationSeconds"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def user(self) -> Ref[int]:
        return Ref(self._child("user"))


@dataclass
class ServicePort:
    """ServicePort is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    protocol: Optional[Val[str]] = None
    appProtocol: Optional[Val[str]] = None
    port: Optional[Val[int]] = None
    targetPort: Optional[Val[IntOrString]] = None
    nodePort: Optional[Val[int]] = None


class ServicePortRef(Ref["ServicePort"]):
    """Reads a ServicePort through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def protocol(self) -> Ref[str]:
        return Ref(self._child("protocol"))

    @property
    def appProtocol(self) -> Ref[str]:
        return Ref(self._child("appProtocol"))

    @property
    def port(self) -> Ref[int]:
        return Ref(self._child("port"))

    @property
    def targetPort(self) -> Ref[IntOrString]:
        return Ref(self._child("targetPort"))

    @property
    def nodePort(self) -> Ref[int]:
        return Ref(self._child("nodePort"))


@dataclass
class ServiceSpec:
    """ServiceSpec is the Kubernetes API type, every field taking a Val."""

    ports: Optional[Val[Sequence[Val[ServicePort]]]] = None
    selector: Optional[Val[Mapping[str, Val[str]]]] = None
    clusterIP: Optional[Val[str]] = None
    clusterIPs: Optional[Val[Sequence[Val[str]]]] = None
    type: Optional[Val[str]] = None
    externalIPs: Optional[Val[Sequence[Val[str]]]] = None
    sessionAffinity: Optional[Val[str]] = None
    loadBalancerIP: Optional[Val[str]] = None
    loadBalancerSourceRanges: Optional[Val[Sequence[Val[str]]]] = None
    externalName: Optional[Val[str]] = None
    externalTrafficPolicy: Optional[Val[str]] = None
    healthCheckNodePort: Optional[Val[int]] = None
    publishNotReadyAddresses: Optional[Val[bool]] = None
    sessionAffinityConfig: Optional[Val[SessionAffinityConfig]] = None
    ipFamilies: Optional[Val[Sequence[Val[str]]]] = None
    ipFamilyPolicy: Optional[Val[str]] = None
    allocateLoadBalancerNodePorts: Optional[Val[bool]] = None
    loadBalancerClass: Optional[Val[str]] = None
    internalTrafficPolicy: Optional[Val[str]] = None
    trafficDistribution: Optional[Val[str]] = None


class ServiceSpecRef(Ref["ServiceSpec"]):
    """Reads a ServiceSpec through its fields."""

    @property
    def ports(self) -> Ref[Sequence[ServicePort]]:
        return Ref(self._child("ports"))

    @property
    def selector(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("selector"))

    @property
    def clusterIP(self) -> Ref[str]:
        return Ref(self._child("clusterIP"))

    @property
    def clusterIPs(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusterIPs"))

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def externalIPs(self) -> Ref[Sequence[str]]:
        return Ref(self._child("externalIPs"))

    @property
    def sessionAffinity(self) -> Ref[str]:
        return Ref(self._child("sessionAffinity"))

    @property
    def loadBalancerIP(self) -> Ref[str]:
        return Ref(self._child("loadBalancerIP"))

    @property
    def loadBalancerSourceRanges(self) -> Ref[Sequence[str]]:
        return Ref(self._child("loadBalancerSourceRanges"))

    @property
    def externalName(self) -> Ref[str]:
        return Ref(self._child("externalName"))

    @property
    def externalTrafficPolicy(self) -> Ref[str]:
        return Ref(self._child("externalTrafficPolicy"))

    @property
    def healthCheckNodePort(self) -> Ref[int]:
        return Ref(self._child("healthCheckNodePort"))

    @property
    def publishNotReadyAddresses(self) -> Ref[bool]:
        return Ref(self._child("publishNotReadyAddresses"))

    @property
    def sessionAffinityConfig(self) -> SessionAffinityConfigRef:
        return SessionAffinityConfigRef(self._child("sessionAffinityConfig"))

    @property
    def ipFamilies(self) -> Ref[Sequence[str]]:
        return Ref(self._child("ipFamilies"))

    @property
    def ipFamilyPolicy(self) -> Ref[str]:
        return Ref(self._child("ipFamilyPolicy"))

    @property
    def allocateLoadBalancerNodePorts(self) -> Ref[bool]:
        return Ref(self._child("allocateLoadBalancerNodePorts"))

    @property
    def loadBalancerClass(self) -> Ref[str]:
        return Ref(self._child("loadBalancerClass"))

    @property
    def internalTrafficPolicy(self) -> Ref[str]:
        return Ref(self._child("internalTrafficPolicy"))

    @property
    def trafficDistribution(self) -> Ref[str]:
        return Ref(self._child("trafficDistribution"))


@dataclass
class ServiceStatus:
    """ServiceStatus is the Kubernetes API type, every field taking a Val."""

    loadBalancer: Optional[Val[LoadBalancerStatus]] = None
    conditions: Optional[Val[Sequence[Val[Condition]]]] = None


class ServiceStatusRef(Ref["ServiceStatus"]):
    """Reads a ServiceStatus through its fields."""

    @property
    def loadBalancer(self) -> LoadBalancerStatusRef:
        return LoadBalancerStatusRef(self._child("loadBalancer"))

    @property
    def conditions(self) -> Ref[Sequence[Condition]]:
        return Ref(self._child("conditions"))


@dataclass
class SessionAffinityConfig:
    """SessionAffinityConfig is the Kubernetes API type, every field taking a Val."""

    clientIP: Optional[Val[ClientIPConfig]] = None


class SessionAffinityConfigRef(Ref["SessionAffinityConfig"]):
    """Reads a SessionAffinityConfig through its fields."""

    @property
    def clientIP(self) -> ClientIPConfigRef:
        return ClientIPConfigRef(self._child("clientIP"))


@dataclass
class SleepAction:
    """SleepAction is the Kubernetes API type, every field taking a Val."""

    seconds: Optional[Val[int]] = None


class SleepActionRef(Ref["SleepAction"]):
    """Reads a SleepAction through its fields."""

    @property
    def seconds(self) -> Ref[int]:
        return Ref(self._child("seconds"))


@dataclass
class StorageOSVolumeSource:
    """StorageOSVolumeSource is the Kubernetes API type, every field taking a Val."""

    volumeName: Optional[Val[str]] = None
    volumeNamespace: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None
    secretRef: Optional[Val[LocalObjectReference]] = None


class StorageOSVolumeSourceRef(Ref["StorageOSVolumeSource"]):
    """Reads a StorageOSVolumeSource through its fields."""

    @property
    def volumeName(self) -> Ref[str]:
        return Ref(self._child("volumeName"))

    @property
    def volumeNamespace(self) -> Ref[str]:
        return Ref(self._child("volumeNamespace"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def secretRef(self) -> LocalObjectReferenceRef:
        return LocalObjectReferenceRef(self._child("secretRef"))


@dataclass
class SuccessPolicy:
    """SuccessPolicy is the Kubernetes API type, every field taking a Val."""

    rules: Optional[Val[Sequence[Val[SuccessPolicyRule]]]] = None


class SuccessPolicyRef(Ref["SuccessPolicy"]):
    """Reads a SuccessPolicy through its fields."""

    @property
    def rules(self) -> Ref[Sequence[SuccessPolicyRule]]:
        return Ref(self._child("rules"))


@dataclass
class SuccessPolicyRule:
    """SuccessPolicyRule is the Kubernetes API type, every field taking a Val."""

    succeededIndexes: Optional[Val[str]] = None
    succeededCount: Optional[Val[int]] = None


class SuccessPolicyRuleRef(Ref["SuccessPolicyRule"]):
    """Reads a SuccessPolicyRule through its fields."""

    @property
    def succeededIndexes(self) -> Ref[str]:
        return Ref(self._child("succeededIndexes"))

    @property
    def succeededCount(self) -> Ref[int]:
        return Ref(self._child("succeededCount"))


@dataclass
class Sysctl:
    """Sysctl is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    value: Optional[Val[str]] = None


class SysctlRef(Ref["Sysctl"]):
    """Reads a Sysctl through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def value(self) -> Ref[str]:
        return Ref(self._child("value"))


@dataclass
class TCPSocketAction:
    """TCPSocketAction is the Kubernetes API type, every field taking a Val."""

    port: Optional[Val[IntOrString]] = None
    host: Optional[Val[str]] = None


class TCPSocketActionRef(Ref["TCPSocketAction"]):
    """Reads a TCPSocketAction through its fields."""

    @property
    def port(self) -> Ref[IntOrString]:
        return Ref(self._child("port"))

    @property
    def host(self) -> Ref[str]:
        return Ref(self._child("host"))


@dataclass
class Toleration:
    """Toleration is the Kubernetes API type, every field taking a Val."""

    key: Optional[Val[str]] = None
    operator: Optional[Val[str]] = None
    value: Optional[Val[str]] = None
    effect: Optional[Val[str]] = None
    tolerationSeconds: Optional[Val[int]] = None


class TolerationRef(Ref["Toleration"]):
    """Reads a Toleration through its fields."""

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))

    @property
    def operator(self) -> Ref[str]:
        return Ref(self._child("operator"))

    @property
    def value(self) -> Ref[str]:
        return Ref(self._child("value"))

    @property
    def effect(self) -> Ref[str]:
        return Ref(self._child("effect"))

    @property
    def tolerationSeconds(self) -> Ref[int]:
        return Ref(self._child("tolerationSeconds"))


@dataclass
class TopologyConstraint:
    """TopologyConstraint is the Kubernetes API type, every field taking a Val."""

    key: Optional[Val[str]] = None


class TopologyConstraintRef(Ref["TopologyConstraint"]):
    """Reads a TopologyConstraint through its fields."""

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))


@dataclass
class TopologySpreadConstraint:
    """TopologySpreadConstraint is the Kubernetes API type, every field taking a Val."""

    maxSkew: Optional[Val[int]] = None
    topologyKey: Optional[Val[str]] = None
    whenUnsatisfiable: Optional[Val[str]] = None
    labelSelector: Optional[Val[LabelSelector]] = None
    minDomains: Optional[Val[int]] = None
    nodeAffinityPolicy: Optional[Val[str]] = None
    nodeTaintsPolicy: Optional[Val[str]] = None
    matchLabelKeys: Optional[Val[Sequence[Val[str]]]] = None


class TopologySpreadConstraintRef(Ref["TopologySpreadConstraint"]):
    """Reads a TopologySpreadConstraint through its fields."""

    @property
    def maxSkew(self) -> Ref[int]:
        return Ref(self._child("maxSkew"))

    @property
    def topologyKey(self) -> Ref[str]:
        return Ref(self._child("topologyKey"))

    @property
    def whenUnsatisfiable(self) -> Ref[str]:
        return Ref(self._child("whenUnsatisfiable"))

    @property
    def labelSelector(self) -> LabelSelectorRef:
        return LabelSelectorRef(self._child("labelSelector"))

    @property
    def minDomains(self) -> Ref[int]:
        return Ref(self._child("minDomains"))

    @property
    def nodeAffinityPolicy(self) -> Ref[str]:
        return Ref(self._child("nodeAffinityPolicy"))

    @property
    def nodeTaintsPolicy(self) -> Ref[str]:
        return Ref(self._child("nodeTaintsPolicy"))

    @property
    def matchLabelKeys(self) -> Ref[Sequence[str]]:
        return Ref(self._child("matchLabelKeys"))


@dataclass
class TypeMeta:
    """TypeMeta is the Kubernetes API type, every field taking a Val."""

    kind: Optional[Val[str]] = None
    apiVersion: Optional[Val[str]] = None


class TypeMetaRef(Ref["TypeMeta"]):
    """Reads a TypeMeta through its fields."""

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))


@dataclass
class TypedLocalObjectReference:
    """TypedLocalObjectReference is the Kubernetes API type, every field taking a Val."""

    apiGroup: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    name: Optional[Val[str]] = None


class TypedLocalObjectReferenceRef(Ref["TypedLocalObjectReference"]):
    """Reads a TypedLocalObjectReference through its fields."""

    @property
    def apiGroup(self) -> Ref[str]:
        return Ref(self._child("apiGroup"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


@dataclass
class TypedObjectReference:
    """TypedObjectReference is the Kubernetes API type, every field taking a Val."""

    apiGroup: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class TypedObjectReferenceRef(Ref["TypedObjectReference"]):
    """Reads a TypedObjectReference through its fields."""

    @property
    def apiGroup(self) -> Ref[str]:
        return Ref(self._child("apiGroup"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class UncountedTerminatedPods:
    """UncountedTerminatedPods is the Kubernetes API type, every field taking a Val."""

    succeeded: Optional[Val[Sequence[Val[str]]]] = None
    failed: Optional[Val[Sequence[Val[str]]]] = None


class UncountedTerminatedPodsRef(Ref["UncountedTerminatedPods"]):
    """Reads a UncountedTerminatedPods through its fields."""

    @property
    def succeeded(self) -> Ref[Sequence[str]]:
        return Ref(self._child("succeeded"))

    @property
    def failed(self) -> Ref[Sequence[str]]:
        return Ref(self._child("failed"))


@dataclass
class Volume:
    """Volume is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    hostPath: Optional[Val[HostPathVolumeSource]] = None
    emptyDir: Optional[Val[EmptyDirVolumeSource]] = None
    gcePersistentDisk: Optional[Val[GCEPersistentDiskVolumeSource]] = None
    awsElasticBlockStore: Optional[Val[AWSElasticBlockStoreVolumeSource]] = None
    gitRepo: Optional[Val[GitRepoVolumeSource]] = None
    secret: Optional[Val[SecretVolumeSource]] = None
    nfs: Optional[Val[NFSVolumeSource]] = None
    iscsi: Optional[Val[ISCSIVolumeSource]] = None
    glusterfs: Optional[Val[GlusterfsVolumeSource]] = None
    persistentVolumeClaim: Optional[Val[PersistentVolumeClaimVolumeSource]] = None
    rbd: Optional[Val[RBDVolumeSource]] = None
    flexVolume: Optional[Val[FlexVolumeSource]] = None
    cinder: Optional[Val[CinderVolumeSource]] = None
    cephfs: Optional[Val[CephFSVolumeSource]] = None
    flocker: Optional[Val[FlockerVolumeSource]] = None
    downwardAPI: Optional[Val[DownwardAPIVolumeSource]] = None
    fc: Optional[Val[FCVolumeSource]] = None
    azureFile: Optional[Val[AzureFileVolumeSource]] = None
    configMap: Optional[Val[ConfigMapVolumeSource]] = None
    vsphereVolume: Optional[Val[VsphereVirtualDiskVolumeSource]] = None
    quobyte: Optional[Val[QuobyteVolumeSource]] = None
    azureDisk: Optional[Val[AzureDiskVolumeSource]] = None
    photonPersistentDisk: Optional[Val[PhotonPersistentDiskVolumeSource]] = None
    projected: Optional[Val[ProjectedVolumeSource]] = None
    portworxVolume: Optional[Val[PortworxVolumeSource]] = None
    scaleIO: Optional[Val[ScaleIOVolumeSource]] = None
    storageos: Optional[Val[StorageOSVolumeSource]] = None
    csi: Optional[Val[CSIVolumeSource]] = None
    ephemeral: Optional[Val[EphemeralVolumeSource]] = None
    image: Optional[Val[ImageVolumeSource]] = None


class VolumeRef(Ref["Volume"]):
    """Reads a Volume through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def hostPath(self) -> HostPathVolumeSourceRef:
        return HostPathVolumeSourceRef(self._child("hostPath"))

    @property
    def emptyDir(self) -> EmptyDirVolumeSourceRef:
        return EmptyDirVolumeSourceRef(self._child("emptyDir"))

    @property
    def gcePersistentDisk(self) -> GCEPersistentDiskVolumeSourceRef:
        return GCEPersistentDiskVolumeSourceRef(self._child("gcePersistentDisk"))

    @property
    def awsElasticBlockStore(self) -> AWSElasticBlockStoreVolumeSourceRef:
        return AWSElasticBlockStoreVolumeSourceRef(self._child("awsElasticBlockStore"))

    @property
    def gitRepo(self) -> GitRepoVolumeSourceRef:
        return GitRepoVolumeSourceRef(self._child("gitRepo"))

    @property
    def secret(self) -> SecretVolumeSourceRef:
        return SecretVolumeSourceRef(self._child("secret"))

    @property
    def nfs(self) -> NFSVolumeSourceRef:
        return NFSVolumeSourceRef(self._child("nfs"))

    @property
    def iscsi(self) -> ISCSIVolumeSourceRef:
        return ISCSIVolumeSourceRef(self._child("iscsi"))

    @property
    def glusterfs(self) -> GlusterfsVolumeSourceRef:
        return GlusterfsVolumeSourceRef(self._child("glusterfs"))

    @property
    def persistentVolumeClaim(self) -> PersistentVolumeClaimVolumeSourceRef:
        return PersistentVolumeClaimVolumeSourceRef(self._child("persistentVolumeClaim"))

    @property
    def rbd(self) -> RBDVolumeSourceRef:
        return RBDVolumeSourceRef(self._child("rbd"))

    @property
    def flexVolume(self) -> FlexVolumeSourceRef:
        return FlexVolumeSourceRef(self._child("flexVolume"))

    @property
    def cinder(self) -> CinderVolumeSourceRef:
        return CinderVolumeSourceRef(self._child("cinder"))

    @property
    def cephfs(self) -> CephFSVolumeSourceRef:
        return CephFSVolumeSourceRef(self._child("cephfs"))

    @property
    def flocker(self) -> FlockerVolumeSourceRef:
        return FlockerVolumeSourceRef(self._child("flocker"))

    @property
    def downwardAPI(self) -> DownwardAPIVolumeSourceRef:
        return DownwardAPIVolumeSourceRef(self._child("downwardAPI"))

    @property
    def fc(self) -> FCVolumeSourceRef:
        return FCVolumeSourceRef(self._child("fc"))

    @property
    def azureFile(self) -> AzureFileVolumeSourceRef:
        return AzureFileVolumeSourceRef(self._child("azureFile"))

    @property
    def configMap(self) -> ConfigMapVolumeSourceRef:
        return ConfigMapVolumeSourceRef(self._child("configMap"))

    @property
    def vsphereVolume(self) -> VsphereVirtualDiskVolumeSourceRef:
        return VsphereVirtualDiskVolumeSourceRef(self._child("vsphereVolume"))

    @property
    def quobyte(self) -> QuobyteVolumeSourceRef:
        return QuobyteVolumeSourceRef(self._child("quobyte"))

    @property
    def azureDisk(self) -> AzureDiskVolumeSourceRef:
        return AzureDiskVolumeSourceRef(self._child("azureDisk"))

    @property
    def photonPersistentDisk(self) -> PhotonPersistentDiskVolumeSourceRef:
        return PhotonPersistentDiskVolumeSourceRef(self._child("photonPersistentDisk"))

    @property
    def projected(self) -> ProjectedVolumeSourceRef:
        return ProjectedVolumeSourceRef(self._child("projected"))

    @property
    def portworxVolume(self) -> PortworxVolumeSourceRef:
        return PortworxVolumeSourceRef(self._child("portworxVolume"))

    @property
    def scaleIO(self) -> ScaleIOVolumeSourceRef:
        return ScaleIOVolumeSourceRef(self._child("scaleIO"))

    @property
    def storageos(self) -> StorageOSVolumeSourceRef:
        return StorageOSVolumeSourceRef(self._child("storageos"))

    @property
    def csi(self) -> CSIVolumeSourceRef:
        return CSIVolumeSourceRef(self._child("csi"))

    @property
    def ephemeral(self) -> EphemeralVolumeSourceRef:
        return EphemeralVolumeSourceRef(self._child("ephemeral"))

    @property
    def image(self) -> ImageVolumeSourceRef:
        return ImageVolumeSourceRef(self._child("image"))


@dataclass
class VolumeDevice:
    """VolumeDevice is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    devicePath: Optional[Val[str]] = None


class VolumeDeviceRef(Ref["VolumeDevice"]):
    """Reads a VolumeDevice through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def devicePath(self) -> Ref[str]:
        return Ref(self._child("devicePath"))


@dataclass
class VolumeHealthCondition:
    """VolumeHealthCondition is the Kubernetes API type, every field taking a Val."""

    status: Optional[Val[str]] = None
    reason: Optional[Val[str]] = None
    message: Optional[Val[str]] = None


class VolumeHealthConditionRef(Ref["VolumeHealthCondition"]):
    """Reads a VolumeHealthCondition through its fields."""

    @property
    def status(self) -> Ref[str]:
        return Ref(self._child("status"))

    @property
    def reason(self) -> Ref[str]:
        return Ref(self._child("reason"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class VolumeMount:
    """VolumeMount is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None
    recursiveReadOnly: Optional[Val[str]] = None
    mountPath: Optional[Val[str]] = None
    subPath: Optional[Val[str]] = None
    mountPropagation: Optional[Val[str]] = None
    subPathExpr: Optional[Val[str]] = None
    bindMountOptions: Optional[Val[Sequence[Val[str]]]] = None


class VolumeMountRef(Ref["VolumeMount"]):
    """Reads a VolumeMount through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def recursiveReadOnly(self) -> Ref[str]:
        return Ref(self._child("recursiveReadOnly"))

    @property
    def mountPath(self) -> Ref[str]:
        return Ref(self._child("mountPath"))

    @property
    def subPath(self) -> Ref[str]:
        return Ref(self._child("subPath"))

    @property
    def mountPropagation(self) -> Ref[str]:
        return Ref(self._child("mountPropagation"))

    @property
    def subPathExpr(self) -> Ref[str]:
        return Ref(self._child("subPathExpr"))

    @property
    def bindMountOptions(self) -> Ref[Sequence[str]]:
        return Ref(self._child("bindMountOptions"))


@dataclass
class VolumeMountStatus:
    """VolumeMountStatus is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    mountPath: Optional[Val[str]] = None
    readOnly: Optional[Val[bool]] = None
    recursiveReadOnly: Optional[Val[str]] = None
    volumeStatus: Optional[Val[VolumeStatus]] = None


class VolumeMountStatusRef(Ref["VolumeMountStatus"]):
    """Reads a VolumeMountStatus through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def mountPath(self) -> Ref[str]:
        return Ref(self._child("mountPath"))

    @property
    def readOnly(self) -> Ref[bool]:
        return Ref(self._child("readOnly"))

    @property
    def recursiveReadOnly(self) -> Ref[str]:
        return Ref(self._child("recursiveReadOnly"))

    @property
    def volumeStatus(self) -> VolumeStatusRef:
        return VolumeStatusRef(self._child("volumeStatus"))


@dataclass
class VolumeProjection:
    """VolumeProjection is the Kubernetes API type, every field taking a Val."""

    secret: Optional[Val[SecretProjection]] = None
    downwardAPI: Optional[Val[DownwardAPIProjection]] = None
    configMap: Optional[Val[ConfigMapProjection]] = None
    serviceAccountToken: Optional[Val[ServiceAccountTokenProjection]] = None
    clusterTrustBundle: Optional[Val[ClusterTrustBundleProjection]] = None
    podCertificate: Optional[Val[PodCertificateProjection]] = None


class VolumeProjectionRef(Ref["VolumeProjection"]):
    """Reads a VolumeProjection through its fields."""

    @property
    def secret(self) -> SecretProjectionRef:
        return SecretProjectionRef(self._child("secret"))

    @property
    def downwardAPI(self) -> DownwardAPIProjectionRef:
        return DownwardAPIProjectionRef(self._child("downwardAPI"))

    @property
    def configMap(self) -> ConfigMapProjectionRef:
        return ConfigMapProjectionRef(self._child("configMap"))

    @property
    def serviceAccountToken(self) -> ServiceAccountTokenProjectionRef:
        return ServiceAccountTokenProjectionRef(self._child("serviceAccountToken"))

    @property
    def clusterTrustBundle(self) -> ClusterTrustBundleProjectionRef:
        return ClusterTrustBundleProjectionRef(self._child("clusterTrustBundle"))

    @property
    def podCertificate(self) -> PodCertificateProjectionRef:
        return PodCertificateProjectionRef(self._child("podCertificate"))


@dataclass
class VolumeResourceRequirements:
    """VolumeResourceRequirements is the Kubernetes API type, every field taking a Val."""

    limits: Optional[Val[Mapping[str, Val[str]]]] = None
    requests: Optional[Val[Mapping[str, Val[str]]]] = None


class VolumeResourceRequirementsRef(Ref["VolumeResourceRequirements"]):
    """Reads a VolumeResourceRequirements through its fields."""

    @property
    def limits(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("limits"))

    @property
    def requests(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("requests"))


@dataclass
class VolumeSource:
    """VolumeSource is the Kubernetes API type, every field taking a Val."""

    hostPath: Optional[Val[HostPathVolumeSource]] = None
    emptyDir: Optional[Val[EmptyDirVolumeSource]] = None
    gcePersistentDisk: Optional[Val[GCEPersistentDiskVolumeSource]] = None
    awsElasticBlockStore: Optional[Val[AWSElasticBlockStoreVolumeSource]] = None
    gitRepo: Optional[Val[GitRepoVolumeSource]] = None
    secret: Optional[Val[SecretVolumeSource]] = None
    nfs: Optional[Val[NFSVolumeSource]] = None
    iscsi: Optional[Val[ISCSIVolumeSource]] = None
    glusterfs: Optional[Val[GlusterfsVolumeSource]] = None
    persistentVolumeClaim: Optional[Val[PersistentVolumeClaimVolumeSource]] = None
    rbd: Optional[Val[RBDVolumeSource]] = None
    flexVolume: Optional[Val[FlexVolumeSource]] = None
    cinder: Optional[Val[CinderVolumeSource]] = None
    cephfs: Optional[Val[CephFSVolumeSource]] = None
    flocker: Optional[Val[FlockerVolumeSource]] = None
    downwardAPI: Optional[Val[DownwardAPIVolumeSource]] = None
    fc: Optional[Val[FCVolumeSource]] = None
    azureFile: Optional[Val[AzureFileVolumeSource]] = None
    configMap: Optional[Val[ConfigMapVolumeSource]] = None
    vsphereVolume: Optional[Val[VsphereVirtualDiskVolumeSource]] = None
    quobyte: Optional[Val[QuobyteVolumeSource]] = None
    azureDisk: Optional[Val[AzureDiskVolumeSource]] = None
    photonPersistentDisk: Optional[Val[PhotonPersistentDiskVolumeSource]] = None
    projected: Optional[Val[ProjectedVolumeSource]] = None
    portworxVolume: Optional[Val[PortworxVolumeSource]] = None
    scaleIO: Optional[Val[ScaleIOVolumeSource]] = None
    storageos: Optional[Val[StorageOSVolumeSource]] = None
    csi: Optional[Val[CSIVolumeSource]] = None
    ephemeral: Optional[Val[EphemeralVolumeSource]] = None
    image: Optional[Val[ImageVolumeSource]] = None


class VolumeSourceRef(Ref["VolumeSource"]):
    """Reads a VolumeSource through its fields."""

    @property
    def hostPath(self) -> HostPathVolumeSourceRef:
        return HostPathVolumeSourceRef(self._child("hostPath"))

    @property
    def emptyDir(self) -> EmptyDirVolumeSourceRef:
        return EmptyDirVolumeSourceRef(self._child("emptyDir"))

    @property
    def gcePersistentDisk(self) -> GCEPersistentDiskVolumeSourceRef:
        return GCEPersistentDiskVolumeSourceRef(self._child("gcePersistentDisk"))

    @property
    def awsElasticBlockStore(self) -> AWSElasticBlockStoreVolumeSourceRef:
        return AWSElasticBlockStoreVolumeSourceRef(self._child("awsElasticBlockStore"))

    @property
    def gitRepo(self) -> GitRepoVolumeSourceRef:
        return GitRepoVolumeSourceRef(self._child("gitRepo"))

    @property
    def secret(self) -> SecretVolumeSourceRef:
        return SecretVolumeSourceRef(self._child("secret"))

    @property
    def nfs(self) -> NFSVolumeSourceRef:
        return NFSVolumeSourceRef(self._child("nfs"))

    @property
    def iscsi(self) -> ISCSIVolumeSourceRef:
        return ISCSIVolumeSourceRef(self._child("iscsi"))

    @property
    def glusterfs(self) -> GlusterfsVolumeSourceRef:
        return GlusterfsVolumeSourceRef(self._child("glusterfs"))

    @property
    def persistentVolumeClaim(self) -> PersistentVolumeClaimVolumeSourceRef:
        return PersistentVolumeClaimVolumeSourceRef(self._child("persistentVolumeClaim"))

    @property
    def rbd(self) -> RBDVolumeSourceRef:
        return RBDVolumeSourceRef(self._child("rbd"))

    @property
    def flexVolume(self) -> FlexVolumeSourceRef:
        return FlexVolumeSourceRef(self._child("flexVolume"))

    @property
    def cinder(self) -> CinderVolumeSourceRef:
        return CinderVolumeSourceRef(self._child("cinder"))

    @property
    def cephfs(self) -> CephFSVolumeSourceRef:
        return CephFSVolumeSourceRef(self._child("cephfs"))

    @property
    def flocker(self) -> FlockerVolumeSourceRef:
        return FlockerVolumeSourceRef(self._child("flocker"))

    @property
    def downwardAPI(self) -> DownwardAPIVolumeSourceRef:
        return DownwardAPIVolumeSourceRef(self._child("downwardAPI"))

    @property
    def fc(self) -> FCVolumeSourceRef:
        return FCVolumeSourceRef(self._child("fc"))

    @property
    def azureFile(self) -> AzureFileVolumeSourceRef:
        return AzureFileVolumeSourceRef(self._child("azureFile"))

    @property
    def configMap(self) -> ConfigMapVolumeSourceRef:
        return ConfigMapVolumeSourceRef(self._child("configMap"))

    @property
    def vsphereVolume(self) -> VsphereVirtualDiskVolumeSourceRef:
        return VsphereVirtualDiskVolumeSourceRef(self._child("vsphereVolume"))

    @property
    def quobyte(self) -> QuobyteVolumeSourceRef:
        return QuobyteVolumeSourceRef(self._child("quobyte"))

    @property
    def azureDisk(self) -> AzureDiskVolumeSourceRef:
        return AzureDiskVolumeSourceRef(self._child("azureDisk"))

    @property
    def photonPersistentDisk(self) -> PhotonPersistentDiskVolumeSourceRef:
        return PhotonPersistentDiskVolumeSourceRef(self._child("photonPersistentDisk"))

    @property
    def projected(self) -> ProjectedVolumeSourceRef:
        return ProjectedVolumeSourceRef(self._child("projected"))

    @property
    def portworxVolume(self) -> PortworxVolumeSourceRef:
        return PortworxVolumeSourceRef(self._child("portworxVolume"))

    @property
    def scaleIO(self) -> ScaleIOVolumeSourceRef:
        return ScaleIOVolumeSourceRef(self._child("scaleIO"))

    @property
    def storageos(self) -> StorageOSVolumeSourceRef:
        return StorageOSVolumeSourceRef(self._child("storageos"))

    @property
    def csi(self) -> CSIVolumeSourceRef:
        return CSIVolumeSourceRef(self._child("csi"))

    @property
    def ephemeral(self) -> EphemeralVolumeSourceRef:
        return EphemeralVolumeSourceRef(self._child("ephemeral"))

    @property
    def image(self) -> ImageVolumeSourceRef:
        return ImageVolumeSourceRef(self._child("image"))


@dataclass
class VolumeStatus:
    """VolumeStatus is the Kubernetes API type, every field taking a Val."""

    image: Optional[Val[ImageVolumeStatus]] = None


class VolumeStatusRef(Ref["VolumeStatus"]):
    """Reads a VolumeStatus through its fields."""

    @property
    def image(self) -> ImageVolumeStatusRef:
        return ImageVolumeStatusRef(self._child("image"))


@dataclass
class VsphereVirtualDiskVolumeSource:
    """VsphereVirtualDiskVolumeSource is the Kubernetes API type, every field taking a Val."""

    volumePath: Optional[Val[str]] = None
    fsType: Optional[Val[str]] = None
    storagePolicyName: Optional[Val[str]] = None
    storagePolicyID: Optional[Val[str]] = None


class VsphereVirtualDiskVolumeSourceRef(Ref["VsphereVirtualDiskVolumeSource"]):
    """Reads a VsphereVirtualDiskVolumeSource through its fields."""

    @property
    def volumePath(self) -> Ref[str]:
        return Ref(self._child("volumePath"))

    @property
    def fsType(self) -> Ref[str]:
        return Ref(self._child("fsType"))

    @property
    def storagePolicyName(self) -> Ref[str]:
        return Ref(self._child("storagePolicyName"))

    @property
    def storagePolicyID(self) -> Ref[str]:
        return Ref(self._child("storagePolicyID"))


@dataclass
class WeightedPodAffinityTerm:
    """WeightedPodAffinityTerm is the Kubernetes API type, every field taking a Val."""

    weight: Optional[Val[int]] = None
    podAffinityTerm: Optional[Val[PodAffinityTerm]] = None


class WeightedPodAffinityTermRef(Ref["WeightedPodAffinityTerm"]):
    """Reads a WeightedPodAffinityTerm through its fields."""

    @property
    def weight(self) -> Ref[int]:
        return Ref(self._child("weight"))

    @property
    def podAffinityTerm(self) -> PodAffinityTermRef:
        return PodAffinityTermRef(self._child("podAffinityTerm"))


@dataclass
class WindowsSecurityContextOptions:
    """WindowsSecurityContextOptions is the Kubernetes API type, every field taking a Val."""

    gmsaCredentialSpecName: Optional[Val[str]] = None
    gmsaCredentialSpec: Optional[Val[str]] = None
    runAsUserName: Optional[Val[str]] = None
    hostProcess: Optional[Val[bool]] = None


class WindowsSecurityContextOptionsRef(Ref["WindowsSecurityContextOptions"]):
    """Reads a WindowsSecurityContextOptions through its fields."""

    @property
    def gmsaCredentialSpecName(self) -> Ref[str]:
        return Ref(self._child("gmsaCredentialSpecName"))

    @property
    def gmsaCredentialSpec(self) -> Ref[str]:
        return Ref(self._child("gmsaCredentialSpec"))

    @property
    def runAsUserName(self) -> Ref[str]:
        return Ref(self._child("runAsUserName"))

    @property
    def hostProcess(self) -> Ref[bool]:
        return Ref(self._child("hostProcess"))


@dataclass
class WorkloadPodGroupAllDisruptionMode:
    """WorkloadPodGroupAllDisruptionMode is the Kubernetes API type, every field taking a Val."""

    pass


class WorkloadPodGroupAllDisruptionModeRef(Ref["WorkloadPodGroupAllDisruptionMode"]):
    """Reads a WorkloadPodGroupAllDisruptionMode through its fields."""

    pass


@dataclass
class WorkloadPodGroupBasicSchedulingPolicy:
    """WorkloadPodGroupBasicSchedulingPolicy is the Kubernetes API type, every field taking a Val."""

    pass


class WorkloadPodGroupBasicSchedulingPolicyRef(Ref["WorkloadPodGroupBasicSchedulingPolicy"]):
    """Reads a WorkloadPodGroupBasicSchedulingPolicy through its fields."""

    pass


@dataclass
class WorkloadPodGroupDisruptionMode:
    """WorkloadPodGroupDisruptionMode is the Kubernetes API type, every field taking a Val."""

    single: Optional[Val[WorkloadPodGroupSingleDisruptionMode]] = None
    all: Optional[Val[WorkloadPodGroupAllDisruptionMode]] = None


class WorkloadPodGroupDisruptionModeRef(Ref["WorkloadPodGroupDisruptionMode"]):
    """Reads a WorkloadPodGroupDisruptionMode through its fields."""

    @property
    def single(self) -> WorkloadPodGroupSingleDisruptionModeRef:
        return WorkloadPodGroupSingleDisruptionModeRef(self._child("single"))

    @property
    def all(self) -> WorkloadPodGroupAllDisruptionModeRef:
        return WorkloadPodGroupAllDisruptionModeRef(self._child("all"))


@dataclass
class WorkloadPodGroupGangSchedulingPolicy:
    """WorkloadPodGroupGangSchedulingPolicy is the Kubernetes API type, every field taking a Val."""

    minCount: Optional[Val[int]] = None


class WorkloadPodGroupGangSchedulingPolicyRef(Ref["WorkloadPodGroupGangSchedulingPolicy"]):
    """Reads a WorkloadPodGroupGangSchedulingPolicy through its fields."""

    @property
    def minCount(self) -> Ref[int]:
        return Ref(self._child("minCount"))


@dataclass
class WorkloadPodGroupResourceClaim:
    """WorkloadPodGroupResourceClaim is the Kubernetes API type, every field taking a Val."""

    name: Optional[Val[str]] = None
    resourceClaimName: Optional[Val[str]] = None
    resourceClaimTemplateName: Optional[Val[str]] = None


class WorkloadPodGroupResourceClaimRef(Ref["WorkloadPodGroupResourceClaim"]):
    """Reads a WorkloadPodGroupResourceClaim through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def resourceClaimName(self) -> Ref[str]:
        return Ref(self._child("resourceClaimName"))

    @property
    def resourceClaimTemplateName(self) -> Ref[str]:
        return Ref(self._child("resourceClaimTemplateName"))


@dataclass
class WorkloadPodGroupSchedulingConstraints:
    """WorkloadPodGroupSchedulingConstraints is the Kubernetes API type, every field taking a Val."""

    topology: Optional[Val[Sequence[Val[TopologyConstraint]]]] = None


class WorkloadPodGroupSchedulingConstraintsRef(Ref["WorkloadPodGroupSchedulingConstraints"]):
    """Reads a WorkloadPodGroupSchedulingConstraints through its fields."""

    @property
    def topology(self) -> Ref[Sequence[TopologyConstraint]]:
        return Ref(self._child("topology"))


@dataclass
class WorkloadPodGroupSchedulingPolicy:
    """WorkloadPodGroupSchedulingPolicy is the Kubernetes API type, every field taking a Val."""

    basic: Optional[Val[WorkloadPodGroupBasicSchedulingPolicy]] = None
    gang: Optional[Val[WorkloadPodGroupGangSchedulingPolicy]] = None


class WorkloadPodGroupSchedulingPolicyRef(Ref["WorkloadPodGroupSchedulingPolicy"]):
    """Reads a WorkloadPodGroupSchedulingPolicy through its fields."""

    @property
    def basic(self) -> WorkloadPodGroupBasicSchedulingPolicyRef:
        return WorkloadPodGroupBasicSchedulingPolicyRef(self._child("basic"))

    @property
    def gang(self) -> WorkloadPodGroupGangSchedulingPolicyRef:
        return WorkloadPodGroupGangSchedulingPolicyRef(self._child("gang"))


@dataclass
class WorkloadPodGroupSingleDisruptionMode:
    """WorkloadPodGroupSingleDisruptionMode is the Kubernetes API type, every field taking a Val."""

    pass


class WorkloadPodGroupSingleDisruptionModeRef(Ref["WorkloadPodGroupSingleDisruptionMode"]):
    """Reads a WorkloadPodGroupSingleDisruptionMode through its fields."""

    pass
