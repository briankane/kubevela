# Code generated from the vela/definition schema and the context registry; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .core import Action, IntOrString, Ref, TypeOf, Val


@dataclass
class ActionTemplateContext:
    sourceType: Optional[Val[str]] = None
    event: Optional[Val[Any]] = None
    data: Optional[Val[Any]] = None
    timestamp: Optional[Val[str]] = None
    changed: Optional[Val[Mapping[str, Val[Any]]]] = None
    old: Optional[Val[Any]] = None
    previous: Optional[Val[Any]] = None
    appName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class ActionTemplateContextRef(Ref["ActionTemplateContext"]):
    """Reads a ActionTemplateContext through its fields."""

    @property
    def sourceType(self) -> Ref[str]:
        return Ref(self._child("sourceType"))

    @property
    def event(self) -> Ref[Any]:
        return Ref(self._child("event"))

    @property
    def data(self) -> Ref[Any]:
        return Ref(self._child("data"))

    @property
    def timestamp(self) -> Ref[str]:
        return Ref(self._child("timestamp"))

    @property
    def changed(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("changed"))

    @property
    def old(self) -> Ref[Any]:
        return Ref(self._child("old"))

    @property
    def previous(self) -> Ref[Any]:
        return Ref(self._child("previous"))

    @property
    def appName(self) -> Ref[str]:
        return Ref(self._child("appName"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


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
class ComponentContextTenant:
    name: Optional[Val[str]] = None
    path: Optional[Val[Sequence[Val[str]]]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None


class ComponentContextTenantRef(Ref["ComponentContextTenant"]):
    """Reads a ComponentContextTenant through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def path(self) -> Ref[Sequence[str]]:
        return Ref(self._child("path"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))


@dataclass
class ComponentContextProjectEnvironments:
    namespace: Optional[Val[str]] = None
    clusters: Optional[Val[Sequence[Val[str]]]] = None


class ComponentContextProjectEnvironmentsRef(Ref["ComponentContextProjectEnvironments"]):
    """Reads a ComponentContextProjectEnvironments through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))


@dataclass
class ComponentContextProject:
    name: Optional[Val[str]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None
    environments: Optional[Val[Mapping[str, Val[ComponentContextProjectEnvironments]]]] = None


class ComponentContextProjectRef(Ref["ComponentContextProject"]):
    """Reads a ComponentContextProject through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))

    @property
    def environments(self) -> Ref[Mapping[str, ComponentContextProjectEnvironments]]:
        return Ref(self._child("environments"))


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
    tenant: Optional[Val[ComponentContextTenant]] = None
    project: Optional[Val[ComponentContextProject]] = None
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
    def tenant(self) -> ComponentContextTenantRef:
        return ComponentContextTenantRef(self._child("tenant"))

    @property
    def project(self) -> ComponentContextProjectRef:
        return ComponentContextProjectRef(self._child("project"))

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
class Event:
    sourceType: Optional[Val[str]] = None
    event: Optional[Val[Any]] = None
    data: Optional[Val[Any]] = None
    timestamp: Optional[Val[str]] = None
    changed: Optional[Val[Mapping[str, Val[Any]]]] = None
    old: Optional[Val[Any]] = None
    previous: Optional[Val[Any]] = None


class EventRef(Ref["Event"]):
    """Reads a Event through its fields."""

    @property
    def sourceType(self) -> Ref[str]:
        return Ref(self._child("sourceType"))

    @property
    def event(self) -> Ref[Any]:
        return Ref(self._child("event"))

    @property
    def data(self) -> Ref[Any]:
        return Ref(self._child("data"))

    @property
    def timestamp(self) -> Ref[str]:
        return Ref(self._child("timestamp"))

    @property
    def changed(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("changed"))

    @property
    def old(self) -> Ref[Any]:
        return Ref(self._child("old"))

    @property
    def previous(self) -> Ref[Any]:
        return Ref(self._child("previous"))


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
class OperationIdentity:
    operationName: Optional[Val[str]] = None
    operationScope: Optional[Val[str]] = None
    operationParams: Optional[Val[Mapping[str, Val[Any]]]] = None
    startTime: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class OperationIdentityRef(Ref["OperationIdentity"]):
    """Reads a OperationIdentity through its fields."""

    @property
    def operationName(self) -> Ref[str]:
        return Ref(self._child("operationName"))

    @property
    def operationScope(self) -> Ref[str]:
        return Ref(self._child("operationScope"))

    @property
    def operationParams(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("operationParams"))

    @property
    def startTime(self) -> Ref[str]:
        return Ref(self._child("startTime"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class OperationTargetStatus:
    healthy: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None
    details: Optional[Val[Mapping[str, Val[Any]]]] = None


class OperationTargetStatusRef(Ref["OperationTargetStatus"]):
    """Reads a OperationTargetStatus through its fields."""

    @property
    def healthy(self) -> Ref[bool]:
        return Ref(self._child("healthy"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))

    @property
    def details(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("details"))


@dataclass
class OperationTarget:
    componentName: Optional[Val[str]] = None
    componentType: Optional[Val[str]] = None
    componentParams: Optional[Val[Mapping[str, Val[Any]]]] = None
    status: Optional[Val[OperationTargetStatus]] = None
    output: Optional[Val[Any]] = None
    outputs: Optional[Val[Mapping[str, Val[Any]]]] = None
    replicaKey: Optional[Val[str]] = None


class OperationTargetRef(Ref["OperationTarget"]):
    """Reads a OperationTarget through its fields."""

    @property
    def componentName(self) -> Ref[str]:
        return Ref(self._child("componentName"))

    @property
    def componentType(self) -> Ref[str]:
        return Ref(self._child("componentType"))

    @property
    def componentParams(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("componentParams"))

    @property
    def status(self) -> OperationTargetStatusRef:
        return OperationTargetStatusRef(self._child("status"))

    @property
    def output(self) -> Ref[Any]:
        return Ref(self._child("output"))

    @property
    def outputs(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("outputs"))

    @property
    def replicaKey(self) -> Ref[str]:
        return Ref(self._child("replicaKey"))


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
class PolicyTemplateContextTenant:
    name: Optional[Val[str]] = None
    path: Optional[Val[Sequence[Val[str]]]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None


class PolicyTemplateContextTenantRef(Ref["PolicyTemplateContextTenant"]):
    """Reads a PolicyTemplateContextTenant through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def path(self) -> Ref[Sequence[str]]:
        return Ref(self._child("path"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))


@dataclass
class PolicyTemplateContextProjectEnvironments:
    namespace: Optional[Val[str]] = None
    clusters: Optional[Val[Sequence[Val[str]]]] = None


class PolicyTemplateContextProjectEnvironmentsRef(Ref["PolicyTemplateContextProjectEnvironments"]):
    """Reads a PolicyTemplateContextProjectEnvironments through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))


@dataclass
class PolicyTemplateContextProject:
    name: Optional[Val[str]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None
    environments: Optional[Val[Mapping[str, Val[PolicyTemplateContextProjectEnvironments]]]] = None


class PolicyTemplateContextProjectRef(Ref["PolicyTemplateContextProject"]):
    """Reads a PolicyTemplateContextProject through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))

    @property
    def environments(self) -> Ref[Mapping[str, PolicyTemplateContextProjectEnvironments]]:
        return Ref(self._child("environments"))


@dataclass
class PolicyTemplateContextClusterVersion:
    major: Optional[Val[str]] = None
    minor: Optional[Val[int]] = None
    gitVersion: Optional[Val[str]] = None
    platform: Optional[Val[str]] = None


class PolicyTemplateContextClusterVersionRef(Ref["PolicyTemplateContextClusterVersion"]):
    """Reads a PolicyTemplateContextClusterVersion through its fields."""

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
class PolicyTemplateContext:
    appName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    appNamespace: Optional[Val[str]] = None
    appRevision: Optional[Val[str]] = None
    appRevisionNum: Optional[Val[int]] = None
    appLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    appAnnotations: Optional[Val[Mapping[str, Val[str]]]] = None
    tenant: Optional[Val[PolicyTemplateContextTenant]] = None
    project: Optional[Val[PolicyTemplateContextProject]] = None
    clusterVersion: Optional[Val[PolicyTemplateContextClusterVersion]] = None
    publishVersion: Optional[Val[str]] = None
    workflowName: Optional[Val[str]] = None
    cluster: Optional[Val[str]] = None
    custom: Optional[Val[Any]] = None
    policyName: Optional[Val[str]] = None
    policyType: Optional[Val[str]] = None
    policyRevisionName: Optional[Val[str]] = None
    policyRevisionHash: Optional[Val[str]] = None
    policyRevision: Optional[Val[int]] = None
    name: Optional[Val[str]] = None
    artifacts: Optional[Val[Mapping[str, Val[Mapping[str, Any]]]]] = None
    appComponents: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None
    appWorkflow: Optional[Val[Any]] = None
    appPolicies: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None


class PolicyTemplateContextRef(Ref["PolicyTemplateContext"]):
    """Reads a PolicyTemplateContext through its fields."""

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
    def tenant(self) -> PolicyTemplateContextTenantRef:
        return PolicyTemplateContextTenantRef(self._child("tenant"))

    @property
    def project(self) -> PolicyTemplateContextProjectRef:
        return PolicyTemplateContextProjectRef(self._child("project"))

    @property
    def clusterVersion(self) -> PolicyTemplateContextClusterVersionRef:
        return PolicyTemplateContextClusterVersionRef(self._child("clusterVersion"))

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
    def policyRevisionName(self) -> Ref[str]:
        return Ref(self._child("policyRevisionName"))

    @property
    def policyRevisionHash(self) -> Ref[str]:
        return Ref(self._child("policyRevisionHash"))

    @property
    def policyRevision(self) -> Ref[int]:
        return Ref(self._child("policyRevision"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def artifacts(self) -> Ref[Mapping[str, Mapping[str, Any]]]:
        return Ref(self._child("artifacts"))

    @property
    def appComponents(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("appComponents"))

    @property
    def appWorkflow(self) -> Ref[Any]:
        return Ref(self._child("appWorkflow"))

    @property
    def appPolicies(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("appPolicies"))


@dataclass
class PublishedContext:
    custom: Optional[Val[Any]] = None


class PublishedContextRef(Ref["PublishedContext"]):
    """Reads a PublishedContext through its fields."""

    @property
    def custom(self) -> Ref[Any]:
        return Ref(self._child("custom"))


@dataclass
class SourceTemplateContext:
    appName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    appNamespace: Optional[Val[str]] = None
    appRevision: Optional[Val[str]] = None
    appRevisionNum: Optional[Val[int]] = None
    appLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    appAnnotations: Optional[Val[Mapping[str, Val[str]]]] = None
    cluster: Optional[Val[str]] = None
    name: Optional[Val[str]] = None


class SourceTemplateContextRef(Ref["SourceTemplateContext"]):
    """Reads a SourceTemplateContext through its fields."""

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
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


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
class TenancyIdentityTenant:
    name: Optional[Val[str]] = None
    path: Optional[Val[Sequence[Val[str]]]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None


class TenancyIdentityTenantRef(Ref["TenancyIdentityTenant"]):
    """Reads a TenancyIdentityTenant through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def path(self) -> Ref[Sequence[str]]:
        return Ref(self._child("path"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))


@dataclass
class TenancyIdentityProjectEnvironments:
    namespace: Optional[Val[str]] = None
    clusters: Optional[Val[Sequence[Val[str]]]] = None


class TenancyIdentityProjectEnvironmentsRef(Ref["TenancyIdentityProjectEnvironments"]):
    """Reads a TenancyIdentityProjectEnvironments through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))


@dataclass
class TenancyIdentityProject:
    name: Optional[Val[str]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None
    environments: Optional[Val[Mapping[str, Val[TenancyIdentityProjectEnvironments]]]] = None


class TenancyIdentityProjectRef(Ref["TenancyIdentityProject"]):
    """Reads a TenancyIdentityProject through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))

    @property
    def environments(self) -> Ref[Mapping[str, TenancyIdentityProjectEnvironments]]:
        return Ref(self._child("environments"))


@dataclass
class TenancyIdentity:
    tenant: Optional[Val[TenancyIdentityTenant]] = None
    project: Optional[Val[TenancyIdentityProject]] = None


class TenancyIdentityRef(Ref["TenancyIdentity"]):
    """Reads a TenancyIdentity through its fields."""

    @property
    def tenant(self) -> TenancyIdentityTenantRef:
        return TenancyIdentityTenantRef(self._child("tenant"))

    @property
    def project(self) -> TenancyIdentityProjectRef:
        return TenancyIdentityProjectRef(self._child("project"))


@dataclass
class TraitContextTenant:
    name: Optional[Val[str]] = None
    path: Optional[Val[Sequence[Val[str]]]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None


class TraitContextTenantRef(Ref["TraitContextTenant"]):
    """Reads a TraitContextTenant through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def path(self) -> Ref[Sequence[str]]:
        return Ref(self._child("path"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))


@dataclass
class TraitContextProjectEnvironments:
    namespace: Optional[Val[str]] = None
    clusters: Optional[Val[Sequence[Val[str]]]] = None


class TraitContextProjectEnvironmentsRef(Ref["TraitContextProjectEnvironments"]):
    """Reads a TraitContextProjectEnvironments through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))


@dataclass
class TraitContextProject:
    name: Optional[Val[str]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None
    environments: Optional[Val[Mapping[str, Val[TraitContextProjectEnvironments]]]] = None


class TraitContextProjectRef(Ref["TraitContextProject"]):
    """Reads a TraitContextProject through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))

    @property
    def environments(self) -> Ref[Mapping[str, TraitContextProjectEnvironments]]:
        return Ref(self._child("environments"))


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
    tenant: Optional[Val[TraitContextTenant]] = None
    project: Optional[Val[TraitContextProject]] = None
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
    def tenant(self) -> TraitContextTenantRef:
        return TraitContextTenantRef(self._child("tenant"))

    @property
    def project(self) -> TraitContextProjectRef:
        return TraitContextProjectRef(self._child("project"))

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
class TriggerTemplateContext:
    sourceType: Optional[Val[str]] = None
    event: Optional[Val[Any]] = None
    data: Optional[Val[Any]] = None
    timestamp: Optional[Val[str]] = None
    changed: Optional[Val[Mapping[str, Val[Any]]]] = None
    old: Optional[Val[Any]] = None
    previous: Optional[Val[Any]] = None
    appName: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class TriggerTemplateContextRef(Ref["TriggerTemplateContext"]):
    """Reads a TriggerTemplateContext through its fields."""

    @property
    def sourceType(self) -> Ref[str]:
        return Ref(self._child("sourceType"))

    @property
    def event(self) -> Ref[Any]:
        return Ref(self._child("event"))

    @property
    def data(self) -> Ref[Any]:
        return Ref(self._child("data"))

    @property
    def timestamp(self) -> Ref[str]:
        return Ref(self._child("timestamp"))

    @property
    def changed(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("changed"))

    @property
    def old(self) -> Ref[Any]:
        return Ref(self._child("old"))

    @property
    def previous(self) -> Ref[Any]:
        return Ref(self._child("previous"))

    @property
    def appName(self) -> Ref[str]:
        return Ref(self._child("appName"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class WorkflowstepTemplateContextTenant:
    name: Optional[Val[str]] = None
    path: Optional[Val[Sequence[Val[str]]]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None


class WorkflowstepTemplateContextTenantRef(Ref["WorkflowstepTemplateContextTenant"]):
    """Reads a WorkflowstepTemplateContextTenant through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def path(self) -> Ref[Sequence[str]]:
        return Ref(self._child("path"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))


@dataclass
class WorkflowstepTemplateContextProjectEnvironments:
    namespace: Optional[Val[str]] = None
    clusters: Optional[Val[Sequence[Val[str]]]] = None


class WorkflowstepTemplateContextProjectEnvironmentsRef(Ref["WorkflowstepTemplateContextProjectEnvironments"]):
    """Reads a WorkflowstepTemplateContextProjectEnvironments through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))


@dataclass
class WorkflowstepTemplateContextProject:
    name: Optional[Val[str]] = None
    attributes: Optional[Val[Mapping[str, Val[str]]]] = None
    environments: Optional[Val[Mapping[str, Val[WorkflowstepTemplateContextProjectEnvironments]]]] = None


class WorkflowstepTemplateContextProjectRef(Ref["WorkflowstepTemplateContextProject"]):
    """Reads a WorkflowstepTemplateContextProject through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def attributes(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("attributes"))

    @property
    def environments(self) -> Ref[Mapping[str, WorkflowstepTemplateContextProjectEnvironments]]:
        return Ref(self._child("environments"))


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
    tenant: Optional[Val[WorkflowstepTemplateContextTenant]] = None
    project: Optional[Val[WorkflowstepTemplateContextProject]] = None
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
    def tenant(self) -> WorkflowstepTemplateContextTenantRef:
        return WorkflowstepTemplateContextTenantRef(self._child("tenant"))

    @property
    def project(self) -> WorkflowstepTemplateContextProjectRef:
        return WorkflowstepTemplateContextProjectRef(self._child("project"))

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
