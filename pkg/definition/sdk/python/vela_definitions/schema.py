# Code generated from the vela/definition schema and the context registry; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .core import Action, IntOrString, Ref, TypeOf, Val


@dataclass
class AppIdentity:
    appName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    appNamespace: Optional[Val[str]] = None
    appRevision: Optional[Val[str]] = None
    appRevisionNum: Optional[Val[int]] = None
    appLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    appAnnotations: Optional[Val[Mapping[str, Val[str]]]] = None


class AppIdentityRef(Ref["AppIdentity"]):
    """Reads a AppIdentity through its fields."""

    @property
    def appName(self) -> Ref[str]:
        return Ref(self._child("appName"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def appNamespace(self) -> Ref[str]:
        return Ref(self._child("appNamespace"))

    @property
    def appRevision(self) -> Ref[str]:
        return Ref(self._child("appRevision"))

    @property
    def appRevisionNum(self) -> Ref[int]:
        return Ref(self._child("appRevisionNum"))

    @property
    def appLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appLabels"))

    @property
    def appAnnotations(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appAnnotations"))


@dataclass
class ClusterIdentity:
    cluster: Optional[Val[str]] = None


class ClusterIdentityRef(Ref["ClusterIdentity"]):
    """Reads a ClusterIdentity through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))


@dataclass
class ComponentContextClusterVersion:
    major: Optional[Val[str]] = None
    minor: Optional[Val[int]] = None
    gitVersion: Optional[Val[str]] = None
    platform: Optional[Val[str]] = None


class ComponentContextClusterVersionRef(Ref["ComponentContextClusterVersion"]):
    """Reads a ComponentContextClusterVersion through its fields."""

    @property
    def major(self) -> Ref[str]:
        return Ref(self._child("major"))

    @property
    def minor(self) -> Ref[int]:
        return Ref(self._child("minor"))

    @property
    def gitVersion(self) -> Ref[str]:
        return Ref(self._child("gitVersion"))

    @property
    def platform(self) -> Ref[str]:
        return Ref(self._child("platform"))


@dataclass
class ComponentContext:
    appName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    appNamespace: Optional[Val[str]] = None
    appRevision: Optional[Val[str]] = None
    appRevisionNum: Optional[Val[int]] = None
    appLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    appAnnotations: Optional[Val[Mapping[str, Val[str]]]] = None
    clusterVersion: Optional[Val[ComponentContextClusterVersion]] = None
    publishVersion: Optional[Val[str]] = None
    workflowName: Optional[Val[str]] = None
    cluster: Optional[Val[str]] = None
    componentName: Optional[Val[str]] = None
    componentType: Optional[Val[str]] = None
    revision: Optional[Val[str]] = None
    replicaKey: Optional[Val[str]] = None
    custom: Optional[Val[Any]] = None
    name: Optional[Val[str]] = None


class ComponentContextRef(Ref["ComponentContext"]):
    """Reads a ComponentContext through its fields."""

    @property
    def appName(self) -> Ref[str]:
        return Ref(self._child("appName"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def appNamespace(self) -> Ref[str]:
        return Ref(self._child("appNamespace"))

    @property
    def appRevision(self) -> Ref[str]:
        return Ref(self._child("appRevision"))

    @property
    def appRevisionNum(self) -> Ref[int]:
        return Ref(self._child("appRevisionNum"))

    @property
    def appLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appLabels"))

    @property
    def appAnnotations(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appAnnotations"))

    @property
    def clusterVersion(self) -> ComponentContextClusterVersionRef:
        return ComponentContextClusterVersionRef(self._child("clusterVersion"))

    @property
    def publishVersion(self) -> Ref[str]:
        return Ref(self._child("publishVersion"))

    @property
    def workflowName(self) -> Ref[str]:
        return Ref(self._child("workflowName"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def componentName(self) -> Ref[str]:
        return Ref(self._child("componentName"))

    @property
    def componentType(self) -> Ref[str]:
        return Ref(self._child("componentType"))

    @property
    def revision(self) -> Ref[str]:
        return Ref(self._child("revision"))

    @property
    def replicaKey(self) -> Ref[str]:
        return Ref(self._child("replicaKey"))

    @property
    def custom(self) -> Ref[Any]:
        return Ref(self._child("custom"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


@dataclass
class ComponentIdentity:
    componentName: Optional[Val[str]] = None
    componentType: Optional[Val[str]] = None
    revision: Optional[Val[str]] = None
    replicaKey: Optional[Val[str]] = None


class ComponentIdentityRef(Ref["ComponentIdentity"]):
    """Reads a ComponentIdentity through its fields."""

    @property
    def componentName(self) -> Ref[str]:
        return Ref(self._child("componentName"))

    @property
    def componentType(self) -> Ref[str]:
        return Ref(self._child("componentType"))

    @property
    def revision(self) -> Ref[str]:
        return Ref(self._child("revision"))

    @property
    def replicaKey(self) -> Ref[str]:
        return Ref(self._child("replicaKey"))


@dataclass
class DeliveryIdentityClusterVersion:
    major: Optional[Val[str]] = None
    minor: Optional[Val[int]] = None
    gitVersion: Optional[Val[str]] = None
    platform: Optional[Val[str]] = None


class DeliveryIdentityClusterVersionRef(Ref["DeliveryIdentityClusterVersion"]):
    """Reads a DeliveryIdentityClusterVersion through its fields."""

    @property
    def major(self) -> Ref[str]:
        return Ref(self._child("major"))

    @property
    def minor(self) -> Ref[int]:
        return Ref(self._child("minor"))

    @property
    def gitVersion(self) -> Ref[str]:
        return Ref(self._child("gitVersion"))

    @property
    def platform(self) -> Ref[str]:
        return Ref(self._child("platform"))


@dataclass
class DeliveryIdentity:
    clusterVersion: Optional[Val[DeliveryIdentityClusterVersion]] = None
    publishVersion: Optional[Val[str]] = None
    workflowName: Optional[Val[str]] = None


class DeliveryIdentityRef(Ref["DeliveryIdentity"]):
    """Reads a DeliveryIdentity through its fields."""

    @property
    def clusterVersion(self) -> DeliveryIdentityClusterVersionRef:
        return DeliveryIdentityClusterVersionRef(self._child("clusterVersion"))

    @property
    def publishVersion(self) -> Ref[str]:
        return Ref(self._child("publishVersion"))

    @property
    def workflowName(self) -> Ref[str]:
        return Ref(self._child("workflowName"))


@dataclass
class HTTPGet:
    path: Optional[Val[str]] = None
    port: Optional[Val[int]] = None
    host: Optional[Val[str]] = None
    scheme: Optional[Val[str]] = None


class HTTPGetRef(Ref["HTTPGet"]):
    """Reads a HTTPGet through its fields."""

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def port(self) -> Ref[int]:
        return Ref(self._child("port"))

    @property
    def host(self) -> Ref[str]:
        return Ref(self._child("host"))

    @property
    def scheme(self) -> Ref[str]:
        return Ref(self._child("scheme"))


@dataclass
class PolicyIdentity:
    policyName: Optional[Val[str]] = None
    policyType: Optional[Val[str]] = None


class PolicyIdentityRef(Ref["PolicyIdentity"]):
    """Reads a PolicyIdentity through its fields."""

    @property
    def policyName(self) -> Ref[str]:
        return Ref(self._child("policyName"))

    @property
    def policyType(self) -> Ref[str]:
        return Ref(self._child("policyType"))


@dataclass
class PolicyRenderedContextClusterVersion:
    major: Optional[Val[str]] = None
    minor: Optional[Val[int]] = None
    gitVersion: Optional[Val[str]] = None
    platform: Optional[Val[str]] = None


class PolicyRenderedContextClusterVersionRef(Ref["PolicyRenderedContextClusterVersion"]):
    """Reads a PolicyRenderedContextClusterVersion through its fields."""

    @property
    def major(self) -> Ref[str]:
        return Ref(self._child("major"))

    @property
    def minor(self) -> Ref[int]:
        return Ref(self._child("minor"))

    @property
    def gitVersion(self) -> Ref[str]:
        return Ref(self._child("gitVersion"))

    @property
    def platform(self) -> Ref[str]:
        return Ref(self._child("platform"))


@dataclass
class PolicyRenderedContext:
    appName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    appNamespace: Optional[Val[str]] = None
    appRevision: Optional[Val[str]] = None
    appRevisionNum: Optional[Val[int]] = None
    appLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    appAnnotations: Optional[Val[Mapping[str, Val[str]]]] = None
    clusterVersion: Optional[Val[PolicyRenderedContextClusterVersion]] = None
    publishVersion: Optional[Val[str]] = None
    workflowName: Optional[Val[str]] = None
    cluster: Optional[Val[str]] = None
    custom: Optional[Val[Any]] = None
    policyName: Optional[Val[str]] = None
    policyType: Optional[Val[str]] = None
    name: Optional[Val[str]] = None


class PolicyRenderedContextRef(Ref["PolicyRenderedContext"]):
    """Reads a PolicyRenderedContext through its fields."""

    @property
    def appName(self) -> Ref[str]:
        return Ref(self._child("appName"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def appNamespace(self) -> Ref[str]:
        return Ref(self._child("appNamespace"))

    @property
    def appRevision(self) -> Ref[str]:
        return Ref(self._child("appRevision"))

    @property
    def appRevisionNum(self) -> Ref[int]:
        return Ref(self._child("appRevisionNum"))

    @property
    def appLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appLabels"))

    @property
    def appAnnotations(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appAnnotations"))

    @property
    def clusterVersion(self) -> PolicyRenderedContextClusterVersionRef:
        return PolicyRenderedContextClusterVersionRef(self._child("clusterVersion"))

    @property
    def publishVersion(self) -> Ref[str]:
        return Ref(self._child("publishVersion"))

    @property
    def workflowName(self) -> Ref[str]:
        return Ref(self._child("workflowName"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def custom(self) -> Ref[Any]:
        return Ref(self._child("custom"))

    @property
    def policyName(self) -> Ref[str]:
        return Ref(self._child("policyName"))

    @property
    def policyType(self) -> Ref[str]:
        return Ref(self._child("policyType"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


@dataclass
class PolicyRevisionIdentity:
    policyRevisionName: Optional[Val[str]] = None
    policyRevisionHash: Optional[Val[str]] = None
    policyRevision: Optional[Val[int]] = None


class PolicyRevisionIdentityRef(Ref["PolicyRevisionIdentity"]):
    """Reads a PolicyRevisionIdentity through its fields."""

    @property
    def policyRevisionName(self) -> Ref[str]:
        return Ref(self._child("policyRevisionName"))

    @property
    def policyRevisionHash(self) -> Ref[str]:
        return Ref(self._child("policyRevisionHash"))

    @property
    def policyRevision(self) -> Ref[int]:
        return Ref(self._child("policyRevision"))


@dataclass
class PublishedContext:
    custom: Optional[Val[Any]] = None


class PublishedContextRef(Ref["PublishedContext"]):
    """Reads a PublishedContext through its fields."""

    @property
    def custom(self) -> Ref[Any]:
        return Ref(self._child("custom"))


@dataclass
class StatusKstatusExclude:
    output: Optional[Val[str]] = None
    group: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    name: Optional[Val[str]] = None


class StatusKstatusExcludeRef(Ref["StatusKstatusExclude"]):
    """Reads a StatusKstatusExclude through its fields."""

    @property
    def output(self) -> Ref[str]:
        return Ref(self._child("output"))

    @property
    def group(self) -> Ref[str]:
        return Ref(self._child("group"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


@dataclass
class StatusKstatus:
    enabled: Optional[Val[bool]] = None
    strict: Optional[Val[bool]] = None
    exclude: Optional[Val[Sequence[Val[StatusKstatusExclude]]]] = None


class StatusKstatusRef(Ref["StatusKstatus"]):
    """Reads a StatusKstatus through its fields."""

    @property
    def enabled(self) -> Ref[bool]:
        return Ref(self._child("enabled"))

    @property
    def strict(self) -> Ref[bool]:
        return Ref(self._child("strict"))

    @property
    def exclude(self) -> Ref[Sequence[StatusKstatusExclude]]:
        return Ref(self._child("exclude"))


@dataclass
class Status:
    healthy: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None
    details: Optional[Val[Mapping[str, Val[Any]]]] = None
    kstatus: Optional[Val[StatusKstatus]] = None


class StatusRef(Ref["Status"]):
    """Reads a Status through its fields."""

    @property
    def healthy(self) -> Ref[bool]:
        return Ref(self._child("healthy"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))

    @property
    def details(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("details"))

    @property
    def kstatus(self) -> StatusKstatusRef:
        return StatusKstatusRef(self._child("kstatus"))


@dataclass
class StepIdentity:
    stepName: Optional[Val[str]] = None
    stepType: Optional[Val[str]] = None


class StepIdentityRef(Ref["StepIdentity"]):
    """Reads a StepIdentity through its fields."""

    @property
    def stepName(self) -> Ref[str]:
        return Ref(self._child("stepName"))

    @property
    def stepType(self) -> Ref[str]:
        return Ref(self._child("stepType"))


@dataclass
class StepRun:
    stepName: Optional[Val[str]] = None
    stepSessionID: Optional[Val[str]] = None


class StepRunRef(Ref["StepRun"]):
    """Reads a StepRun through its fields."""

    @property
    def stepName(self) -> Ref[str]:
        return Ref(self._child("stepName"))

    @property
    def stepSessionID(self) -> Ref[str]:
        return Ref(self._child("stepSessionID"))


@dataclass
class TraitContextClusterVersion:
    major: Optional[Val[str]] = None
    minor: Optional[Val[int]] = None
    gitVersion: Optional[Val[str]] = None
    platform: Optional[Val[str]] = None


class TraitContextClusterVersionRef(Ref["TraitContextClusterVersion"]):
    """Reads a TraitContextClusterVersion through its fields."""

    @property
    def major(self) -> Ref[str]:
        return Ref(self._child("major"))

    @property
    def minor(self) -> Ref[int]:
        return Ref(self._child("minor"))

    @property
    def gitVersion(self) -> Ref[str]:
        return Ref(self._child("gitVersion"))

    @property
    def platform(self) -> Ref[str]:
        return Ref(self._child("platform"))


@dataclass
class TraitContext:
    appName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    appNamespace: Optional[Val[str]] = None
    appRevision: Optional[Val[str]] = None
    appRevisionNum: Optional[Val[int]] = None
    appLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    appAnnotations: Optional[Val[Mapping[str, Val[str]]]] = None
    clusterVersion: Optional[Val[TraitContextClusterVersion]] = None
    publishVersion: Optional[Val[str]] = None
    workflowName: Optional[Val[str]] = None
    cluster: Optional[Val[str]] = None
    componentName: Optional[Val[str]] = None
    componentType: Optional[Val[str]] = None
    revision: Optional[Val[str]] = None
    replicaKey: Optional[Val[str]] = None
    custom: Optional[Val[Any]] = None
    name: Optional[Val[str]] = None
    traitType: Optional[Val[str]] = None


class TraitContextRef(Ref["TraitContext"]):
    """Reads a TraitContext through its fields."""

    @property
    def appName(self) -> Ref[str]:
        return Ref(self._child("appName"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def appNamespace(self) -> Ref[str]:
        return Ref(self._child("appNamespace"))

    @property
    def appRevision(self) -> Ref[str]:
        return Ref(self._child("appRevision"))

    @property
    def appRevisionNum(self) -> Ref[int]:
        return Ref(self._child("appRevisionNum"))

    @property
    def appLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appLabels"))

    @property
    def appAnnotations(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appAnnotations"))

    @property
    def clusterVersion(self) -> TraitContextClusterVersionRef:
        return TraitContextClusterVersionRef(self._child("clusterVersion"))

    @property
    def publishVersion(self) -> Ref[str]:
        return Ref(self._child("publishVersion"))

    @property
    def workflowName(self) -> Ref[str]:
        return Ref(self._child("workflowName"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def componentName(self) -> Ref[str]:
        return Ref(self._child("componentName"))

    @property
    def componentType(self) -> Ref[str]:
        return Ref(self._child("componentType"))

    @property
    def revision(self) -> Ref[str]:
        return Ref(self._child("revision"))

    @property
    def replicaKey(self) -> Ref[str]:
        return Ref(self._child("replicaKey"))

    @property
    def custom(self) -> Ref[Any]:
        return Ref(self._child("custom"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def traitType(self) -> Ref[str]:
        return Ref(self._child("traitType"))


@dataclass
class TraitIdentity:
    traitType: Optional[Val[str]] = None


class TraitIdentityRef(Ref["TraitIdentity"]):
    """Reads a TraitIdentity through its fields."""

    @property
    def traitType(self) -> Ref[str]:
        return Ref(self._child("traitType"))


@dataclass
class WorkflowstepTemplateContextClusterVersion:
    major: Optional[Val[str]] = None
    minor: Optional[Val[int]] = None
    gitVersion: Optional[Val[str]] = None
    platform: Optional[Val[str]] = None


class WorkflowstepTemplateContextClusterVersionRef(Ref["WorkflowstepTemplateContextClusterVersion"]):
    """Reads a WorkflowstepTemplateContextClusterVersion through its fields."""

    @property
    def major(self) -> Ref[str]:
        return Ref(self._child("major"))

    @property
    def minor(self) -> Ref[int]:
        return Ref(self._child("minor"))

    @property
    def gitVersion(self) -> Ref[str]:
        return Ref(self._child("gitVersion"))

    @property
    def platform(self) -> Ref[str]:
        return Ref(self._child("platform"))


@dataclass
class WorkflowstepTemplateContextEach:
    item: Optional[Val[Any]] = None
    index: Optional[Val[int]] = None
    key: Optional[Val[str]] = None


class WorkflowstepTemplateContextEachRef(Ref["WorkflowstepTemplateContextEach"]):
    """Reads a WorkflowstepTemplateContextEach through its fields."""

    @property
    def item(self) -> Ref[Any]:
        return Ref(self._child("item"))

    @property
    def index(self) -> Ref[int]:
        return Ref(self._child("index"))

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))


@dataclass
class WorkflowstepTemplateContext:
    appName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    appNamespace: Optional[Val[str]] = None
    appRevision: Optional[Val[str]] = None
    appRevisionNum: Optional[Val[int]] = None
    appLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    appAnnotations: Optional[Val[Mapping[str, Val[str]]]] = None
    clusterVersion: Optional[Val[WorkflowstepTemplateContextClusterVersion]] = None
    publishVersion: Optional[Val[str]] = None
    workflowName: Optional[Val[str]] = None
    custom: Optional[Val[Any]] = None
    stepName: Optional[Val[str]] = None
    stepSessionID: Optional[Val[str]] = None
    name: Optional[Val[str]] = None
    each: Optional[Val[WorkflowstepTemplateContextEach]] = None


class WorkflowstepTemplateContextRef(Ref["WorkflowstepTemplateContext"]):
    """Reads a WorkflowstepTemplateContext through its fields."""

    @property
    def appName(self) -> Ref[str]:
        return Ref(self._child("appName"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def appNamespace(self) -> Ref[str]:
        return Ref(self._child("appNamespace"))

    @property
    def appRevision(self) -> Ref[str]:
        return Ref(self._child("appRevision"))

    @property
    def appRevisionNum(self) -> Ref[int]:
        return Ref(self._child("appRevisionNum"))

    @property
    def appLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appLabels"))

    @property
    def appAnnotations(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("appAnnotations"))

    @property
    def clusterVersion(self) -> WorkflowstepTemplateContextClusterVersionRef:
        return WorkflowstepTemplateContextClusterVersionRef(self._child("clusterVersion"))

    @property
    def publishVersion(self) -> Ref[str]:
        return Ref(self._child("publishVersion"))

    @property
    def workflowName(self) -> Ref[str]:
        return Ref(self._child("workflowName"))

    @property
    def custom(self) -> Ref[Any]:
        return Ref(self._child("custom"))

    @property
    def stepName(self) -> Ref[str]:
        return Ref(self._child("stepName"))

    @property
    def stepSessionID(self) -> Ref[str]:
        return Ref(self._child("stepSessionID"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def each(self) -> WorkflowstepTemplateContextEachRef:
        return WorkflowstepTemplateContextEachRef(self._child("each"))


HTTPGetType: TypeOf[HTTPGet] = TypeOf("definition.#HTTPGet")
"""The built-in type HTTPGet, for a parameter."""
