# Code generated from the provider packages; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .define import SchemaType, package_schema
from .core import Action, IntOrString, Ref, TypeOf, Val


@dataclass
class ApplicationGetParams:
    """ApplicationGetParams is what ApplicationGet takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class ApplicationGetParamsRef(Ref["ApplicationGetParams"]):
    """Reads a ApplicationGetParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class ApplicationGetReturnsComponents:
    name: Optional[Val[str]] = None
    type: Optional[Val[str]] = None


class ApplicationGetReturnsComponentsRef(Ref["ApplicationGetReturnsComponents"]):
    """Reads a ApplicationGetReturnsComponents through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))


@dataclass
class ApplicationGetReturnsServicesTraits:
    type: Optional[Val[str]] = None
    healthy: Optional[Val[bool]] = None
    pending: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None


class ApplicationGetReturnsServicesTraitsRef(Ref["ApplicationGetReturnsServicesTraits"]):
    """Reads a ApplicationGetReturnsServicesTraits through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def healthy(self) -> Ref[bool]:
        return Ref(self._child("healthy"))

    @property
    def pending(self) -> Ref[bool]:
        return Ref(self._child("pending"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class ApplicationGetReturnsServices:
    name: Optional[Val[str]] = None
    cluster: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    healthy: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None
    traits: Optional[Val[Sequence[Val[ApplicationGetReturnsServicesTraits]]]] = None


class ApplicationGetReturnsServicesRef(Ref["ApplicationGetReturnsServices"]):
    """Reads a ApplicationGetReturnsServices through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def healthy(self) -> Ref[bool]:
        return Ref(self._child("healthy"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))

    @property
    def traits(self) -> Ref[Sequence[ApplicationGetReturnsServicesTraits]]:
        return Ref(self._child("traits"))


@dataclass
class ApplicationGetReturnsWorkflowSteps:
    subSteps: Optional[Val[Sequence[Val[Any]]]] = None


class ApplicationGetReturnsWorkflowStepsRef(Ref["ApplicationGetReturnsWorkflowSteps"]):
    """Reads a ApplicationGetReturnsWorkflowSteps through its fields."""

    @property
    def subSteps(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("subSteps"))


@dataclass
class ApplicationGetReturnsWorkflow:
    mode: Optional[Val[str]] = None
    phase: Optional[Val[str]] = None
    suspended: Optional[Val[bool]] = None
    terminated: Optional[Val[bool]] = None
    finished: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None
    steps: Optional[Val[Sequence[Val[ApplicationGetReturnsWorkflowSteps]]]] = None


class ApplicationGetReturnsWorkflowRef(Ref["ApplicationGetReturnsWorkflow"]):
    """Reads a ApplicationGetReturnsWorkflow through its fields."""

    @property
    def mode(self) -> Ref[str]:
        return Ref(self._child("mode"))

    @property
    def phase(self) -> Ref[str]:
        return Ref(self._child("phase"))

    @property
    def suspended(self) -> Ref[bool]:
        return Ref(self._child("suspended"))

    @property
    def terminated(self) -> Ref[bool]:
        return Ref(self._child("terminated"))

    @property
    def finished(self) -> Ref[bool]:
        return Ref(self._child("finished"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))

    @property
    def steps(self) -> Ref[Sequence[ApplicationGetReturnsWorkflowSteps]]:
        return Ref(self._child("steps"))


@dataclass
class ApplicationGetReturns:
    """ApplicationGetReturns is what ApplicationGet returns."""

    found: Optional[Val[bool]] = None
    components: Optional[Val[Sequence[Val[ApplicationGetReturnsComponents]]]] = None
    services: Optional[Val[Sequence[Val[ApplicationGetReturnsServices]]]] = None
    workflow: Optional[Val[ApplicationGetReturnsWorkflow]] = None


class ApplicationGetReturnsRef(Ref["ApplicationGetReturns"]):
    """Reads a ApplicationGetReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def components(self) -> Ref[Sequence[ApplicationGetReturnsComponents]]:
        return Ref(self._child("components"))

    @property
    def services(self) -> Ref[Sequence[ApplicationGetReturnsServices]]:
        return Ref(self._child("services"))

    @property
    def workflow(self) -> ApplicationGetReturnsWorkflowRef:
        return ApplicationGetReturnsWorkflowRef(self._child("workflow"))


ApplicationGet: Action[ApplicationGetParams, ApplicationGetReturnsRef] = Action("vela/application", "application.#Get", ApplicationGetReturnsRef)
"""The action application.#Get of vela/application."""


@dataclass
class ApplicationListParams:
    """ApplicationListParams is what ApplicationList takes."""

    namespace: Optional[Val[str]] = None
    labels: Optional[Val[Mapping[str, Val[str]]]] = None


class ApplicationListParamsRef(Ref["ApplicationListParams"]):
    """Reads a ApplicationListParams through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def labels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("labels"))


@dataclass
class ApplicationListReturns:
    """ApplicationListReturns is what ApplicationList returns."""

    applications: Optional[Val[Sequence[Val[Any]]]] = None


class ApplicationListReturnsRef(Ref["ApplicationListReturns"]):
    """Reads a ApplicationListReturns through its fields."""

    @property
    def applications(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("applications"))


ApplicationList: Action[ApplicationListParams, ApplicationListReturnsRef] = Action("vela/application", "application.#List", ApplicationListReturnsRef)
"""The action application.#List of vela/application."""


@dataclass
class ApplicationRevisionsParams:
    """ApplicationRevisionsParams is what ApplicationRevisions takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class ApplicationRevisionsParamsRef(Ref["ApplicationRevisionsParams"]):
    """Reads a ApplicationRevisionsParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class ApplicationRevisionsReturnsRevisions:
    name: Optional[Val[str]] = None
    revision: Optional[Val[int]] = None
    publishVersion: Optional[Val[str]] = None
    succeeded: Optional[Val[bool]] = None
    createdAt: Optional[Val[str]] = None


class ApplicationRevisionsReturnsRevisionsRef(Ref["ApplicationRevisionsReturnsRevisions"]):
    """Reads a ApplicationRevisionsReturnsRevisions through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def revision(self) -> Ref[int]:
        return Ref(self._child("revision"))

    @property
    def publishVersion(self) -> Ref[str]:
        return Ref(self._child("publishVersion"))

    @property
    def succeeded(self) -> Ref[bool]:
        return Ref(self._child("succeeded"))

    @property
    def createdAt(self) -> Ref[str]:
        return Ref(self._child("createdAt"))


@dataclass
class ApplicationRevisionsReturns:
    """ApplicationRevisionsReturns is what ApplicationRevisions returns."""

    revisions: Optional[Val[Sequence[Val[ApplicationRevisionsReturnsRevisions]]]] = None


class ApplicationRevisionsReturnsRef(Ref["ApplicationRevisionsReturns"]):
    """Reads a ApplicationRevisionsReturns through its fields."""

    @property
    def revisions(self) -> Ref[Sequence[ApplicationRevisionsReturnsRevisions]]:
        return Ref(self._child("revisions"))


ApplicationRevisions: Action[ApplicationRevisionsParams, ApplicationRevisionsReturnsRef] = Action("vela/application", "application.#Revisions", ApplicationRevisionsReturnsRef)
"""The action application.#Revisions of vela/application."""


@dataclass
class Base64EncodeParams:
    """Base64EncodeParams is what Base64Encode takes."""

    pass


class Base64EncodeParamsRef(Ref["Base64EncodeParams"]):
    """Reads a Base64EncodeParams through its fields."""

    pass


@dataclass
class Base64EncodeReturns:
    """Base64EncodeReturns is what Base64Encode returns."""

    pass


class Base64EncodeReturnsRef(Ref["Base64EncodeReturns"]):
    """Reads a Base64EncodeReturns through its fields."""

    pass


Base64Encode: Action[Base64EncodeParams, Base64EncodeReturnsRef] = Action("vela/base64", "base64.#Encode", Base64EncodeReturnsRef)
"""The action base64.#Encode of vela/base64."""


@dataclass
class Base64DecodeParams:
    """Base64DecodeParams is what Base64Decode takes."""

    pass


class Base64DecodeParamsRef(Ref["Base64DecodeParams"]):
    """Reads a Base64DecodeParams through its fields."""

    pass


@dataclass
class Base64DecodeReturns:
    """Base64DecodeReturns is what Base64Decode returns."""

    pass


class Base64DecodeReturnsRef(Ref["Base64DecodeReturns"]):
    """Reads a Base64DecodeReturns through its fields."""

    pass


Base64Decode: Action[Base64DecodeParams, Base64DecodeReturnsRef] = Action("vela/base64", "base64.#Decode", Base64DecodeReturnsRef)
"""The action base64.#Decode of vela/base64."""


@dataclass
class ClusterGetParams:
    """ClusterGetParams is what ClusterGet takes."""

    name: Optional[Val[str]] = None


class ClusterGetParamsRef(Ref["ClusterGetParams"]):
    """Reads a ClusterGetParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


@dataclass
class ClusterGetReturns:
    """ClusterGetReturns is what ClusterGet returns."""

    found: Optional[Val[bool]] = None


class ClusterGetReturnsRef(Ref["ClusterGetReturns"]):
    """Reads a ClusterGetReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))


ClusterGet: Action[ClusterGetParams, ClusterGetReturnsRef] = Action("vela/cluster", "cluster.#Get", ClusterGetReturnsRef)
"""The action cluster.#Get of vela/cluster."""


@dataclass
class ClusterListParams:
    """ClusterListParams is what ClusterList takes."""

    labels: Optional[Val[Mapping[str, Val[str]]]] = None


class ClusterListParamsRef(Ref["ClusterListParams"]):
    """Reads a ClusterListParams through its fields."""

    @property
    def labels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("labels"))


@dataclass
class ClusterListReturns:
    """ClusterListReturns is what ClusterList returns."""

    clusters: Optional[Val[Sequence[Val[Any]]]] = None


class ClusterListReturnsRef(Ref["ClusterListReturns"]):
    """Reads a ClusterListReturns through its fields."""

    @property
    def clusters(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("clusters"))


ClusterList: Action[ClusterListParams, ClusterListReturnsRef] = Action("vela/cluster", "cluster.#List", ClusterListReturnsRef)
"""The action cluster.#List of vela/cluster."""


@dataclass
class ConfigGetParams:
    """ConfigGetParams is what ConfigGet takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class ConfigGetParamsRef(Ref["ConfigGetParams"]):
    """Reads a ConfigGetParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class ConfigGetReturns:
    """ConfigGetReturns is what ConfigGet returns."""

    found: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None
    output: Optional[Val[Any]] = None
    outputs: Optional[Val[Mapping[str, Val[Any]]]] = None


class ConfigGetReturnsRef(Ref["ConfigGetReturns"]):
    """Reads a ConfigGetReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))

    @property
    def output(self) -> Ref[Any]:
        return Ref(self._child("output"))

    @property
    def outputs(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("outputs"))


ConfigGet: Action[ConfigGetParams, ConfigGetReturnsRef] = Action("vela/config", "config.#Get", ConfigGetReturnsRef)
"""The action config.#Get of vela/config."""


@dataclass
class ConfigListParams:
    """ConfigListParams is what ConfigList takes."""

    namespace: Optional[Val[str]] = None
    template: Optional[Val[str]] = None


class ConfigListParamsRef(Ref["ConfigListParams"]):
    """Reads a ConfigListParams through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def template(self) -> Ref[str]:
        return Ref(self._child("template"))


@dataclass
class ConfigListReturnsConfigs:
    sensitive: Optional[Val[bool]] = None


class ConfigListReturnsConfigsRef(Ref["ConfigListReturnsConfigs"]):
    """Reads a ConfigListReturnsConfigs through its fields."""

    @property
    def sensitive(self) -> Ref[bool]:
        return Ref(self._child("sensitive"))


@dataclass
class ConfigListReturns:
    """ConfigListReturns is what ConfigList returns."""

    configs: Optional[Val[Sequence[Val[ConfigListReturnsConfigs]]]] = None


class ConfigListReturnsRef(Ref["ConfigListReturns"]):
    """Reads a ConfigListReturns through its fields."""

    @property
    def configs(self) -> Ref[Sequence[ConfigListReturnsConfigs]]:
        return Ref(self._child("configs"))


ConfigList: Action[ConfigListParams, ConfigListReturnsRef] = Action("vela/config", "config.#List", ConfigListReturnsRef)
"""The action config.#List of vela/config."""


@dataclass
class ConfigTemplateParams:
    """ConfigTemplateParams is what ConfigTemplate takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class ConfigTemplateParamsRef(Ref["ConfigTemplateParams"]):
    """Reads a ConfigTemplateParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class ConfigTemplateReturns:
    """ConfigTemplateReturns is what ConfigTemplate returns."""

    found: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None
    schema: Optional[Val[Mapping[str, Val[Any]]]] = None


class ConfigTemplateReturnsRef(Ref["ConfigTemplateReturns"]):
    """Reads a ConfigTemplateReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))

    @property
    def schema(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("schema"))


ConfigTemplate: Action[ConfigTemplateParams, ConfigTemplateReturnsRef] = Action("vela/config", "config.#Template", ConfigTemplateReturnsRef)
"""The action config.#Template of vela/config."""


@dataclass
class ConfigTemplatesParams:
    """ConfigTemplatesParams is what ConfigTemplates takes."""

    namespace: Optional[Val[str]] = None


class ConfigTemplatesParamsRef(Ref["ConfigTemplatesParams"]):
    """Reads a ConfigTemplatesParams through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class ConfigTemplatesReturns:
    """ConfigTemplatesReturns is what ConfigTemplates returns."""

    templates: Optional[Val[Sequence[Val[Any]]]] = None


class ConfigTemplatesReturnsRef(Ref["ConfigTemplatesReturns"]):
    """Reads a ConfigTemplatesReturns through its fields."""

    @property
    def templates(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("templates"))


ConfigTemplates: Action[ConfigTemplatesParams, ConfigTemplatesReturnsRef] = Action("vela/config", "config.#Templates", ConfigTemplatesReturnsRef)
"""The action config.#Templates of vela/config."""


@dataclass
class CueStrategyUnifyParams:
    """CueStrategyUnifyParams is what CueStrategyUnify takes."""

    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    patch: Optional[Val[Mapping[str, Val[Any]]]] = None


class CueStrategyUnifyParamsRef(Ref["CueStrategyUnifyParams"]):
    """Reads a CueStrategyUnifyParams through its fields."""

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def patch(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("patch"))


@dataclass
class CueStrategyUnifyReturns:
    """CueStrategyUnifyReturns is what CueStrategyUnify returns."""

    pass


class CueStrategyUnifyReturnsRef(Ref["CueStrategyUnifyReturns"]):
    """Reads a CueStrategyUnifyReturns through its fields."""

    pass


CueStrategyUnify: Action[CueStrategyUnifyParams, CueStrategyUnifyReturnsRef] = Action("vela/cue", "cue.#StrategyUnify", CueStrategyUnifyReturnsRef)
"""The action cue.#StrategyUnify of vela/cue."""


@dataclass
class HttpDoParamsRequestAuth:
    config: Optional[Val[str]] = None


class HttpDoParamsRequestAuthRef(Ref["HttpDoParamsRequestAuth"]):
    """Reads a HttpDoParamsRequestAuth through its fields."""

    @property
    def config(self) -> Ref[str]:
        return Ref(self._child("config"))


@dataclass
class HttpDoParamsRequest:
    body: Optional[Val[str]] = None
    header: Optional[Val[Mapping[str, Val[str]]]] = None
    trailer: Optional[Val[Mapping[str, Val[str]]]] = None
    auth: Optional[Val[HttpDoParamsRequestAuth]] = None


class HttpDoParamsRequestRef(Ref["HttpDoParamsRequest"]):
    """Reads a HttpDoParamsRequest through its fields."""

    @property
    def body(self) -> Ref[str]:
        return Ref(self._child("body"))

    @property
    def header(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("header"))

    @property
    def trailer(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("trailer"))

    @property
    def auth(self) -> HttpDoParamsRequestAuthRef:
        return HttpDoParamsRequestAuthRef(self._child("auth"))


@dataclass
class HttpDoParams:
    """HttpDoParams is what HttpDo takes."""

    method: Optional[Val[str]] = None
    url: Optional[Val[str]] = None
    request: Optional[Val[HttpDoParamsRequest]] = None


class HttpDoParamsRef(Ref["HttpDoParams"]):
    """Reads a HttpDoParams through its fields."""

    @property
    def method(self) -> Ref[str]:
        return Ref(self._child("method"))

    @property
    def url(self) -> Ref[str]:
        return Ref(self._child("url"))

    @property
    def request(self) -> HttpDoParamsRequestRef:
        return HttpDoParamsRequestRef(self._child("request"))


@dataclass
class HttpDoReturns:
    """HttpDoReturns is what HttpDo returns."""

    body: Optional[Val[str]] = None
    header: Optional[Val[Mapping[str, Val[Sequence[str]]]]] = None
    trailer: Optional[Val[Mapping[str, Val[Sequence[str]]]]] = None
    statusCode: Optional[Val[int]] = None


class HttpDoReturnsRef(Ref["HttpDoReturns"]):
    """Reads a HttpDoReturns through its fields."""

    @property
    def body(self) -> Ref[str]:
        return Ref(self._child("body"))

    @property
    def header(self) -> Ref[Mapping[str, Sequence[str]]]:
        return Ref(self._child("header"))

    @property
    def trailer(self) -> Ref[Mapping[str, Sequence[str]]]:
        return Ref(self._child("trailer"))

    @property
    def statusCode(self) -> Ref[int]:
        return Ref(self._child("statusCode"))


HttpDo: Action[HttpDoParams, HttpDoReturnsRef] = Action("vela/http", "http.#Do", HttpDoReturnsRef)
"""The action http.#Do of vela/http."""


@dataclass
class KubeGetParamsResourceMetadata:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class KubeGetParamsResourceMetadataRef(Ref["KubeGetParamsResourceMetadata"]):
    """Reads a KubeGetParamsResourceMetadata through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class KubeGetParamsResource:
    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[KubeGetParamsResourceMetadata]] = None


class KubeGetParamsResourceRef(Ref["KubeGetParamsResource"]):
    """Reads a KubeGetParamsResource through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> KubeGetParamsResourceMetadataRef:
        return KubeGetParamsResourceMetadataRef(self._child("metadata"))


@dataclass
class KubeGetParams:
    """KubeGetParams is what KubeGet takes."""

    cluster: Optional[Val[str]] = None
    resource: Optional[Val[KubeGetParamsResource]] = None


class KubeGetParamsRef(Ref["KubeGetParams"]):
    """Reads a KubeGetParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def resource(self) -> KubeGetParamsResourceRef:
        return KubeGetParamsResourceRef(self._child("resource"))


@dataclass
class KubeGetReturns:
    """KubeGetReturns is what KubeGet returns."""

    pass


class KubeGetReturnsRef(Ref["KubeGetReturns"]):
    """Reads a KubeGetReturns through its fields."""

    pass


KubeGet: Action[KubeGetParams, KubeGetReturnsRef] = Action("vela/kube", "kube.#Get", KubeGetReturnsRef)
"""The action kube.#Get of vela/kube."""


@dataclass
class KubeListParamsResource:
    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None


class KubeListParamsResourceRef(Ref["KubeListParamsResource"]):
    """Reads a KubeListParamsResource through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))


@dataclass
class KubeListParamsFilter:
    namespace: Optional[Val[str]] = None
    matchingLabels: Optional[Val[Mapping[str, Val[Any]]]] = None


class KubeListParamsFilterRef(Ref["KubeListParamsFilter"]):
    """Reads a KubeListParamsFilter through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def matchingLabels(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("matchingLabels"))


@dataclass
class KubeListParams:
    """KubeListParams is what KubeList takes."""

    cluster: Optional[Val[str]] = None
    resource: Optional[Val[KubeListParamsResource]] = None
    filter: Optional[Val[KubeListParamsFilter]] = None


class KubeListParamsRef(Ref["KubeListParams"]):
    """Reads a KubeListParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def resource(self) -> KubeListParamsResourceRef:
        return KubeListParamsResourceRef(self._child("resource"))

    @property
    def filter(self) -> KubeListParamsFilterRef:
        return KubeListParamsFilterRef(self._child("filter"))


@dataclass
class KubeListReturns:
    """KubeListReturns is what KubeList returns."""

    pass


class KubeListReturnsRef(Ref["KubeListReturns"]):
    """Reads a KubeListReturns through its fields."""

    pass


KubeList: Action[KubeListParams, KubeListReturnsRef] = Action("vela/kube", "kube.#List", KubeListReturnsRef)
"""The action kube.#List of vela/kube."""


@dataclass
class PlatformInfoParams:
    """PlatformInfoParams is what PlatformInfo takes."""

    pass


class PlatformInfoParamsRef(Ref["PlatformInfoParams"]):
    """Reads a PlatformInfoParams through its fields."""

    pass


@dataclass
class PlatformInfoReturns:
    """PlatformInfoReturns is what PlatformInfo returns."""

    version: Optional[Val[str]] = None
    revision: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    featureGates: Optional[Val[Mapping[str, Val[bool]]]] = None


class PlatformInfoReturnsRef(Ref["PlatformInfoReturns"]):
    """Reads a PlatformInfoReturns through its fields."""

    @property
    def version(self) -> Ref[str]:
        return Ref(self._child("version"))

    @property
    def revision(self) -> Ref[str]:
        return Ref(self._child("revision"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def featureGates(self) -> Ref[Mapping[str, bool]]:
        return Ref(self._child("featureGates"))


PlatformInfo: Action[PlatformInfoParams, PlatformInfoReturnsRef] = Action("vela/platform", "platform.#Info", PlatformInfoReturnsRef)
"""The action platform.#Info of vela/platform."""


@dataclass
class PlatformDefinitionsParams:
    """PlatformDefinitionsParams is what PlatformDefinitions takes."""

    type: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    labels: Optional[Val[Mapping[str, Val[str]]]] = None


class PlatformDefinitionsParamsRef(Ref["PlatformDefinitionsParams"]):
    """Reads a PlatformDefinitionsParams through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def labels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("labels"))


@dataclass
class PlatformDefinitionsReturns:
    """PlatformDefinitionsReturns is what PlatformDefinitions returns."""

    definitions: Optional[Val[Sequence[Val[Any]]]] = None


class PlatformDefinitionsReturnsRef(Ref["PlatformDefinitionsReturns"]):
    """Reads a PlatformDefinitionsReturns through its fields."""

    @property
    def definitions(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("definitions"))


PlatformDefinitions: Action[PlatformDefinitionsParams, PlatformDefinitionsReturnsRef] = Action("vela/platform", "platform.#Definitions", PlatformDefinitionsReturnsRef)
"""The action platform.#Definitions of vela/platform."""


@dataclass
class PlatformDefinitionParams:
    """PlatformDefinitionParams is what PlatformDefinition takes."""

    type: Optional[Val[str]] = None
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class PlatformDefinitionParamsRef(Ref["PlatformDefinitionParams"]):
    """Reads a PlatformDefinitionParams through its fields."""

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class PlatformDefinitionReturns:
    """PlatformDefinitionReturns is what PlatformDefinition returns."""

    found: Optional[Val[bool]] = None
    parameters: Optional[Val[Mapping[str, Val[Any]]]] = None
    required: Optional[Val[Sequence[Val[str]]]] = None
    message: Optional[Val[str]] = None


class PlatformDefinitionReturnsRef(Ref["PlatformDefinitionReturns"]):
    """Reads a PlatformDefinitionReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def parameters(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("parameters"))

    @property
    def required(self) -> Ref[Sequence[str]]:
        return Ref(self._child("required"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


PlatformDefinition: Action[PlatformDefinitionParams, PlatformDefinitionReturnsRef] = Action("vela/platform", "platform.#Definition", PlatformDefinitionReturnsRef)
"""The action platform.#Definition of vela/platform."""


@dataclass
class PlatformAddonsParams:
    """PlatformAddonsParams is what PlatformAddons takes."""

    pass


class PlatformAddonsParamsRef(Ref["PlatformAddonsParams"]):
    """Reads a PlatformAddonsParams through its fields."""

    pass


@dataclass
class PlatformAddonsReturns:
    """PlatformAddonsReturns is what PlatformAddons returns."""

    addons: Optional[Val[Sequence[Val[Any]]]] = None


class PlatformAddonsReturnsRef(Ref["PlatformAddonsReturns"]):
    """Reads a PlatformAddonsReturns through its fields."""

    @property
    def addons(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("addons"))


PlatformAddons: Action[PlatformAddonsParams, PlatformAddonsReturnsRef] = Action("vela/platform", "platform.#Addons", PlatformAddonsReturnsRef)
"""The action platform.#Addons of vela/platform."""


@dataclass
class PlatformAddonParams:
    """PlatformAddonParams is what PlatformAddon takes."""

    name: Optional[Val[str]] = None


class PlatformAddonParamsRef(Ref["PlatformAddonParams"]):
    """Reads a PlatformAddonParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


@dataclass
class PlatformAddonReturns:
    """PlatformAddonReturns is what PlatformAddon returns."""

    found: Optional[Val[bool]] = None


class PlatformAddonReturnsRef(Ref["PlatformAddonReturns"]):
    """Reads a PlatformAddonReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))


PlatformAddon: Action[PlatformAddonParams, PlatformAddonReturnsRef] = Action("vela/platform", "platform.#Addon", PlatformAddonReturnsRef)
"""The action platform.#Addon of vela/platform."""


@dataclass
class PlatformCratesParams:
    """PlatformCratesParams is what PlatformCrates takes."""

    pass


class PlatformCratesParamsRef(Ref["PlatformCratesParams"]):
    """Reads a PlatformCratesParams through its fields."""

    pass


@dataclass
class PlatformCratesReturnsCratesLines:
    apiVersion: Optional[Val[str]] = None
    state: Optional[Val[str]] = None
    definitions: Optional[Val[Sequence[Val[str]]]] = None


class PlatformCratesReturnsCratesLinesRef(Ref["PlatformCratesReturnsCratesLines"]):
    """Reads a PlatformCratesReturnsCratesLines through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def state(self) -> Ref[str]:
        return Ref(self._child("state"))

    @property
    def definitions(self) -> Ref[Sequence[str]]:
        return Ref(self._child("definitions"))


@dataclass
class PlatformCratesReturnsCrates:
    name: Optional[Val[str]] = None
    version: Optional[Val[str]] = None
    registry: Optional[Val[str]] = None
    addon: Optional[Val[str]] = None
    lines: Optional[Val[Sequence[Val[PlatformCratesReturnsCratesLines]]]] = None


class PlatformCratesReturnsCratesRef(Ref["PlatformCratesReturnsCrates"]):
    """Reads a PlatformCratesReturnsCrates through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def version(self) -> Ref[str]:
        return Ref(self._child("version"))

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def addon(self) -> Ref[str]:
        return Ref(self._child("addon"))

    @property
    def lines(self) -> Ref[Sequence[PlatformCratesReturnsCratesLines]]:
        return Ref(self._child("lines"))


@dataclass
class PlatformCratesReturns:
    """PlatformCratesReturns is what PlatformCrates returns."""

    crates: Optional[Val[Sequence[Val[PlatformCratesReturnsCrates]]]] = None


class PlatformCratesReturnsRef(Ref["PlatformCratesReturns"]):
    """Reads a PlatformCratesReturns through its fields."""

    @property
    def crates(self) -> Ref[Sequence[PlatformCratesReturnsCrates]]:
        return Ref(self._child("crates"))


PlatformCrates: Action[PlatformCratesParams, PlatformCratesReturnsRef] = Action("vela/platform", "platform.#Crates", PlatformCratesReturnsRef)
"""The action platform.#Crates of vela/platform."""


@dataclass
class RegistryReadFileParams:
    """RegistryReadFileParams is what RegistryReadFile takes."""

    registry: Optional[Val[str]] = None
    path: Optional[Val[str]] = None
    ref: Optional[Val[str]] = None


class RegistryReadFileParamsRef(Ref["RegistryReadFileParams"]):
    """Reads a RegistryReadFileParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def ref(self) -> Ref[str]:
        return Ref(self._child("ref"))


@dataclass
class RegistryReadFileReturns:
    """RegistryReadFileReturns is what RegistryReadFile returns."""

    content: Optional[Val[str]] = None
    found: Optional[Val[bool]] = None


class RegistryReadFileReturnsRef(Ref["RegistryReadFileReturns"]):
    """Reads a RegistryReadFileReturns through its fields."""

    @property
    def content(self) -> Ref[str]:
        return Ref(self._child("content"))

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))


RegistryReadFile: Action[RegistryReadFileParams, RegistryReadFileReturnsRef] = Action("vela/registry", "registry.#ReadFile", RegistryReadFileReturnsRef)
"""The action registry.#ReadFile of vela/registry."""


@dataclass
class RegistryMustReadFileParams:
    """RegistryMustReadFileParams is what RegistryMustReadFile takes."""

    registry: Optional[Val[str]] = None
    path: Optional[Val[str]] = None
    ref: Optional[Val[str]] = None


class RegistryMustReadFileParamsRef(Ref["RegistryMustReadFileParams"]):
    """Reads a RegistryMustReadFileParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def ref(self) -> Ref[str]:
        return Ref(self._child("ref"))


@dataclass
class RegistryMustReadFileReturns:
    """RegistryMustReadFileReturns is what RegistryMustReadFile returns."""

    content: Optional[Val[Any]] = None
    found: Optional[Val[bool]] = None


class RegistryMustReadFileReturnsRef(Ref["RegistryMustReadFileReturns"]):
    """Reads a RegistryMustReadFileReturns through its fields."""

    @property
    def content(self) -> Ref[Any]:
        return Ref(self._child("content"))

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))


RegistryMustReadFile: Action[RegistryMustReadFileParams, RegistryMustReadFileReturnsRef] = Action("vela/registry", "registry.#MustReadFile", RegistryMustReadFileReturnsRef)
"""The action registry.#MustReadFile of vela/registry."""


@dataclass
class RegistryChartVersionsParams:
    """RegistryChartVersionsParams is what RegistryChartVersions takes."""

    registry: Optional[Val[str]] = None
    chart: Optional[Val[str]] = None


class RegistryChartVersionsParamsRef(Ref["RegistryChartVersionsParams"]):
    """Reads a RegistryChartVersionsParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def chart(self) -> Ref[str]:
        return Ref(self._child("chart"))


@dataclass
class RegistryChartVersionsReturns:
    """RegistryChartVersionsReturns is what RegistryChartVersions returns."""

    versions: Optional[Val[Sequence[Val[str]]]] = None


class RegistryChartVersionsReturnsRef(Ref["RegistryChartVersionsReturns"]):
    """Reads a RegistryChartVersionsReturns through its fields."""

    @property
    def versions(self) -> Ref[Sequence[str]]:
        return Ref(self._child("versions"))


RegistryChartVersions: Action[RegistryChartVersionsParams, RegistryChartVersionsReturnsRef] = Action("vela/registry", "registry.#ChartVersions", RegistryChartVersionsReturnsRef)
"""The action registry.#ChartVersions of vela/registry."""


@dataclass
class RegistryTagsParams:
    """RegistryTagsParams is what RegistryTags takes."""

    registry: Optional[Val[str]] = None
    repository: Optional[Val[str]] = None


class RegistryTagsParamsRef(Ref["RegistryTagsParams"]):
    """Reads a RegistryTagsParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def repository(self) -> Ref[str]:
        return Ref(self._child("repository"))


@dataclass
class RegistryTagsReturns:
    """RegistryTagsReturns is what RegistryTags returns."""

    tags: Optional[Val[Sequence[Val[str]]]] = None


class RegistryTagsReturnsRef(Ref["RegistryTagsReturns"]):
    """Reads a RegistryTagsReturns through its fields."""

    @property
    def tags(self) -> Ref[Sequence[str]]:
        return Ref(self._child("tags"))


RegistryTags: Action[RegistryTagsParams, RegistryTagsReturnsRef] = Action("vela/registry", "registry.#Tags", RegistryTagsReturnsRef)
"""The action registry.#Tags of vela/registry."""


@dataclass
class RegistryDigestParams:
    """RegistryDigestParams is what RegistryDigest takes."""

    registry: Optional[Val[str]] = None
    repository: Optional[Val[str]] = None
    tag: Optional[Val[str]] = None


class RegistryDigestParamsRef(Ref["RegistryDigestParams"]):
    """Reads a RegistryDigestParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def repository(self) -> Ref[str]:
        return Ref(self._child("repository"))

    @property
    def tag(self) -> Ref[str]:
        return Ref(self._child("tag"))


@dataclass
class RegistryDigestReturns:
    """RegistryDigestReturns is what RegistryDigest returns."""

    digest: Optional[Val[str]] = None


class RegistryDigestReturnsRef(Ref["RegistryDigestReturns"]):
    """Reads a RegistryDigestReturns through its fields."""

    @property
    def digest(self) -> Ref[str]:
        return Ref(self._child("digest"))


RegistryDigest: Action[RegistryDigestParams, RegistryDigestReturnsRef] = Action("vela/registry", "registry.#Digest", RegistryDigestReturnsRef)
"""The action registry.#Digest of vela/registry."""


@dataclass
class RegistryRefsParams:
    """RegistryRefsParams is what RegistryRefs takes."""

    registry: Optional[Val[str]] = None


class RegistryRefsParamsRef(Ref["RegistryRefsParams"]):
    """Reads a RegistryRefsParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))


@dataclass
class RegistryRefsReturns:
    """RegistryRefsReturns is what RegistryRefs returns."""

    branch: Optional[Val[str]] = None
    branches: Optional[Val[Mapping[str, Val[str]]]] = None
    tags: Optional[Val[Mapping[str, Val[str]]]] = None


class RegistryRefsReturnsRef(Ref["RegistryRefsReturns"]):
    """Reads a RegistryRefsReturns through its fields."""

    @property
    def branch(self) -> Ref[str]:
        return Ref(self._child("branch"))

    @property
    def branches(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("branches"))

    @property
    def tags(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("tags"))


RegistryRefs: Action[RegistryRefsParams, RegistryRefsReturnsRef] = Action("vela/registry", "registry.#Refs", RegistryRefsReturnsRef)
"""The action registry.#Refs of vela/registry."""


@dataclass
class RegistryCrateVersionsParams:
    """RegistryCrateVersionsParams is what RegistryCrateVersions takes."""

    registry: Optional[Val[str]] = None
    crate: Optional[Val[str]] = None


class RegistryCrateVersionsParamsRef(Ref["RegistryCrateVersionsParams"]):
    """Reads a RegistryCrateVersionsParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def crate(self) -> Ref[str]:
        return Ref(self._child("crate"))


@dataclass
class RegistryCrateVersionsReturns:
    """RegistryCrateVersionsReturns is what RegistryCrateVersions returns."""

    versions: Optional[Val[Sequence[Val[str]]]] = None


class RegistryCrateVersionsReturnsRef(Ref["RegistryCrateVersionsReturns"]):
    """Reads a RegistryCrateVersionsReturns through its fields."""

    @property
    def versions(self) -> Ref[Sequence[str]]:
        return Ref(self._child("versions"))


RegistryCrateVersions: Action[RegistryCrateVersionsParams, RegistryCrateVersionsReturnsRef] = Action("vela/registry", "registry.#CrateVersions", RegistryCrateVersionsReturnsRef)
"""The action registry.#CrateVersions of vela/registry."""


@dataclass
class RegistryAddonVersionsParams:
    """RegistryAddonVersionsParams is what RegistryAddonVersions takes."""

    registry: Optional[Val[str]] = None
    addon: Optional[Val[str]] = None


class RegistryAddonVersionsParamsRef(Ref["RegistryAddonVersionsParams"]):
    """Reads a RegistryAddonVersionsParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def addon(self) -> Ref[str]:
        return Ref(self._child("addon"))


@dataclass
class RegistryAddonVersionsReturns:
    """RegistryAddonVersionsReturns is what RegistryAddonVersions returns."""

    versions: Optional[Val[Sequence[Val[str]]]] = None


class RegistryAddonVersionsReturnsRef(Ref["RegistryAddonVersionsReturns"]):
    """Reads a RegistryAddonVersionsReturns through its fields."""

    @property
    def versions(self) -> Ref[Sequence[str]]:
        return Ref(self._child("versions"))


RegistryAddonVersions: Action[RegistryAddonVersionsParams, RegistryAddonVersionsReturnsRef] = Action("vela/registry", "registry.#AddonVersions", RegistryAddonVersionsReturnsRef)
"""The action registry.#AddonVersions of vela/registry."""


@dataclass
class RegistryPathCommitParams:
    """RegistryPathCommitParams is what RegistryPathCommit takes."""

    registry: Optional[Val[str]] = None
    ref: Optional[Val[str]] = None
    path: Optional[Val[str]] = None


class RegistryPathCommitParamsRef(Ref["RegistryPathCommitParams"]):
    """Reads a RegistryPathCommitParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def ref(self) -> Ref[str]:
        return Ref(self._child("ref"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))


@dataclass
class RegistryPathCommitReturns:
    """RegistryPathCommitReturns is what RegistryPathCommit returns."""

    commit: Optional[Val[str]] = None
    tree: Optional[Val[str]] = None


class RegistryPathCommitReturnsRef(Ref["RegistryPathCommitReturns"]):
    """Reads a RegistryPathCommitReturns through its fields."""

    @property
    def commit(self) -> Ref[str]:
        return Ref(self._child("commit"))

    @property
    def tree(self) -> Ref[str]:
        return Ref(self._child("tree"))


RegistryPathCommit: Action[RegistryPathCommitParams, RegistryPathCommitReturnsRef] = Action("vela/registry", "registry.#PathCommit", RegistryPathCommitReturnsRef)
"""The action registry.#PathCommit of vela/registry."""


@dataclass
class VelaconfigReadParams:
    """VelaconfigReadParams is what VelaconfigRead takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class VelaconfigReadParamsRef(Ref["VelaconfigReadParams"]):
    """Reads a VelaconfigReadParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class VelaconfigReadReturnsTemplate:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class VelaconfigReadReturnsTemplateRef(Ref["VelaconfigReadReturnsTemplate"]):
    """Reads a VelaconfigReadReturnsTemplate through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class VelaconfigReadReturns:
    """VelaconfigReadReturns is what VelaconfigRead returns."""

    properties: Optional[Val[Mapping[str, Val[Any]]]] = None
    template: Optional[Val[VelaconfigReadReturnsTemplate]] = None
    output: Optional[Val[Any]] = None
    outputs: Optional[Val[Mapping[str, Val[Any]]]] = None


class VelaconfigReadReturnsRef(Ref["VelaconfigReadReturns"]):
    """Reads a VelaconfigReadReturns through its fields."""

    @property
    def properties(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("properties"))

    @property
    def template(self) -> VelaconfigReadReturnsTemplateRef:
        return VelaconfigReadReturnsTemplateRef(self._child("template"))

    @property
    def output(self) -> Ref[Any]:
        return Ref(self._child("output"))

    @property
    def outputs(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("outputs"))


VelaconfigRead: Action[VelaconfigReadParams, VelaconfigReadReturnsRef] = Action("vela/velaconfig", "velaconfig.#Read", VelaconfigReadReturnsRef)
"""The action velaconfig.#Read of vela/velaconfig."""


ApplicationSummary: SchemaType = package_schema("vela/application", "application.#Summary")
"""The definition application.#Summary of vela/application."""


ApplicationStep: SchemaType = package_schema("vela/application", "application.#Step")
"""The definition application.#Step of vela/application."""


ClusterCluster: SchemaType = package_schema("vela/cluster", "cluster.#Cluster")
"""The definition cluster.#Cluster of vela/cluster."""


ConfigSummary: SchemaType = package_schema("vela/config", "config.#Summary")
"""The definition config.#Summary of vela/config."""


ConfigTemplateSummary: SchemaType = package_schema("vela/config", "config.#TemplateSummary")
"""The definition config.#TemplateSummary of vela/config."""


ConfigObjectRef: SchemaType = package_schema("vela/config", "config.#ObjectRef")
"""The definition config.#ObjectRef of vela/config."""


HttpGet: SchemaType = package_schema("vela/http", "http.#Get")
"""The definition http.#Get of vela/http."""


HttpPost: SchemaType = package_schema("vela/http", "http.#Post")
"""The definition http.#Post of vela/http."""


HttpPut: SchemaType = package_schema("vela/http", "http.#Put")
"""The definition http.#Put of vela/http."""


HttpPatch: SchemaType = package_schema("vela/http", "http.#Patch")
"""The definition http.#Patch of vela/http."""


HttpDelete: SchemaType = package_schema("vela/http", "http.#Delete")
"""The definition http.#Delete of vela/http."""


HttpConnect: SchemaType = package_schema("vela/http", "http.#Connect")
"""The definition http.#Connect of vela/http."""


HttpOPTIONS: SchemaType = package_schema("vela/http", "http.#OPTIONS")
"""The definition http.#OPTIONS of vela/http."""


HttpTRACE: SchemaType = package_schema("vela/http", "http.#TRACE")
"""The definition http.#TRACE of vela/http."""


HttpHead: SchemaType = package_schema("vela/http", "http.#Head")
"""The definition http.#Head of vela/http."""


PlatformInstalledDefinition: SchemaType = package_schema("vela/platform", "platform.#InstalledDefinition")
"""The definition platform.#InstalledDefinition of vela/platform."""


PlatformEnabledAddon: SchemaType = package_schema("vela/platform", "platform.#EnabledAddon")
"""The definition platform.#EnabledAddon of vela/platform."""


VelaconfigObjectRef: SchemaType = package_schema("vela/velaconfig", "velaconfig.#ObjectRef")
"""The definition velaconfig.#ObjectRef of vela/velaconfig."""
