# Code generated from the provider packages; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .define import SchemaType, package_schema
from .core import Action, IntOrString, Ref, TypeOf, Val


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
class ClusterHealthParams:
    """ClusterHealthParams is what ClusterHealth takes."""

    pass


class ClusterHealthParamsRef(Ref["ClusterHealthParams"]):
    """Reads a ClusterHealthParams through its fields."""

    pass


@dataclass
class ClusterHealthReturnsClusters:
    name: Optional[Val[str]] = None
    healthy: Optional[Val[bool]] = None
    since: Optional[Val[str]] = None
    seconds: Optional[Val[int]] = None
    labels: Optional[Val[Mapping[str, Val[str]]]] = None


class ClusterHealthReturnsClustersRef(Ref["ClusterHealthReturnsClusters"]):
    """Reads a ClusterHealthReturnsClusters through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def healthy(self) -> Ref[bool]:
        return Ref(self._child("healthy"))

    @property
    def since(self) -> Ref[str]:
        return Ref(self._child("since"))

    @property
    def seconds(self) -> Ref[int]:
        return Ref(self._child("seconds"))

    @property
    def labels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("labels"))


@dataclass
class ClusterHealthReturns:
    """ClusterHealthReturns is what ClusterHealth returns."""

    probing: Optional[Val[bool]] = None
    clusters: Optional[Val[Sequence[Val[ClusterHealthReturnsClusters]]]] = None


class ClusterHealthReturnsRef(Ref["ClusterHealthReturns"]):
    """Reads a ClusterHealthReturns through its fields."""

    @property
    def probing(self) -> Ref[bool]:
        return Ref(self._child("probing"))

    @property
    def clusters(self) -> Ref[Sequence[ClusterHealthReturnsClusters]]:
        return Ref(self._child("clusters"))


ClusterHealth: Action[ClusterHealthParams, ClusterHealthReturnsRef] = Action("vela/cluster", "cluster.#Health", ClusterHealthReturnsRef)
"""The action cluster.#Health of vela/cluster."""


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
class KubeGetParams:
    """KubeGetParams is what KubeGet takes."""

    cluster: Optional[Val[str]] = None
    resource: Optional[Val[Any]] = None


class KubeGetParamsRef(Ref["KubeGetParams"]):
    """Reads a KubeGetParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def resource(self) -> Ref[Any]:
        return Ref(self._child("resource"))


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
class PrometheusQueryParams:
    """PrometheusQueryParams is what PrometheusQuery takes."""

    config: Optional[Val[str]] = None
    query: Optional[Val[str]] = None


class PrometheusQueryParamsRef(Ref["PrometheusQueryParams"]):
    """Reads a PrometheusQueryParams through its fields."""

    @property
    def config(self) -> Ref[str]:
        return Ref(self._child("config"))

    @property
    def query(self) -> Ref[str]:
        return Ref(self._child("query"))


@dataclass
class PrometheusQueryReturns:
    """PrometheusQueryReturns is what PrometheusQuery returns."""

    resultType: Optional[Val[str]] = None
    value: Optional[Val[str]] = None
    samples: Optional[Val[int]] = None


class PrometheusQueryReturnsRef(Ref["PrometheusQueryReturns"]):
    """Reads a PrometheusQueryReturns through its fields."""

    @property
    def resultType(self) -> Ref[str]:
        return Ref(self._child("resultType"))

    @property
    def value(self) -> Ref[str]:
        return Ref(self._child("value"))

    @property
    def samples(self) -> Ref[int]:
        return Ref(self._child("samples"))


PrometheusQuery: Action[PrometheusQueryParams, PrometheusQueryReturnsRef] = Action("vela/prometheus", "prometheus.#Query", PrometheusQueryReturnsRef)
"""The action prometheus.#Query of vela/prometheus."""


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
class SemverHighestParams:
    """SemverHighestParams is what SemverHighest takes."""

    versions: Optional[Val[Sequence[Val[str]]]] = None
    range: Optional[Val[str]] = None


class SemverHighestParamsRef(Ref["SemverHighestParams"]):
    """Reads a SemverHighestParams through its fields."""

    @property
    def versions(self) -> Ref[Sequence[str]]:
        return Ref(self._child("versions"))

    @property
    def range(self) -> Ref[str]:
        return Ref(self._child("range"))


@dataclass
class SemverHighestReturns:
    """SemverHighestReturns is what SemverHighest returns."""

    version: Optional[Val[str]] = None


class SemverHighestReturnsRef(Ref["SemverHighestReturns"]):
    """Reads a SemverHighestReturns through its fields."""

    @property
    def version(self) -> Ref[str]:
        return Ref(self._child("version"))


SemverHighest: Action[SemverHighestParams, SemverHighestReturnsRef] = Action("vela/semver", "semver.#Highest", SemverHighestReturnsRef)
"""The action semver.#Highest of vela/semver."""


@dataclass
class SemverSatisfiesParams:
    """SemverSatisfiesParams is what SemverSatisfies takes."""

    version: Optional[Val[str]] = None
    range: Optional[Val[str]] = None


class SemverSatisfiesParamsRef(Ref["SemverSatisfiesParams"]):
    """Reads a SemverSatisfiesParams through its fields."""

    @property
    def version(self) -> Ref[str]:
        return Ref(self._child("version"))

    @property
    def range(self) -> Ref[str]:
        return Ref(self._child("range"))


@dataclass
class SemverSatisfiesReturns:
    """SemverSatisfiesReturns is what SemverSatisfies returns."""

    ok: Optional[Val[bool]] = None


class SemverSatisfiesReturnsRef(Ref["SemverSatisfiesReturns"]):
    """Reads a SemverSatisfiesReturns through its fields."""

    @property
    def ok(self) -> Ref[bool]:
        return Ref(self._child("ok"))


SemverSatisfies: Action[SemverSatisfiesParams, SemverSatisfiesReturnsRef] = Action("vela/semver", "semver.#Satisfies", SemverSatisfiesReturnsRef)
"""The action semver.#Satisfies of vela/semver."""


@dataclass
class UtilTruncateParams:
    """UtilTruncateParams is what UtilTruncate takes."""

    value: Optional[Val[str]] = None
    maxLength: Optional[Val[int]] = None
    delimiter: Optional[Val[str]] = None
    hashLength: Optional[Val[int]] = None
    prefix: Optional[Val[str]] = None
    preserveSegments: Optional[Val[bool]] = None


class UtilTruncateParamsRef(Ref["UtilTruncateParams"]):
    """Reads a UtilTruncateParams through its fields."""

    @property
    def value(self) -> Ref[str]:
        return Ref(self._child("value"))

    @property
    def maxLength(self) -> Ref[int]:
        return Ref(self._child("maxLength"))

    @property
    def delimiter(self) -> Ref[str]:
        return Ref(self._child("delimiter"))

    @property
    def hashLength(self) -> Ref[int]:
        return Ref(self._child("hashLength"))

    @property
    def prefix(self) -> Ref[str]:
        return Ref(self._child("prefix"))

    @property
    def preserveSegments(self) -> Ref[bool]:
        return Ref(self._child("preserveSegments"))


@dataclass
class UtilTruncateReturns:
    """UtilTruncateReturns is what UtilTruncate returns."""

    value: Optional[Val[str]] = None


class UtilTruncateReturnsRef(Ref["UtilTruncateReturns"]):
    """Reads a UtilTruncateReturns through its fields."""

    @property
    def value(self) -> Ref[str]:
        return Ref(self._child("value"))


UtilTruncate: Action[UtilTruncateParams, UtilTruncateReturnsRef] = Action("vela/util", "util.#Truncate", UtilTruncateReturnsRef)
"""The action util.#Truncate of vela/util."""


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


Kubereference: SchemaType = package_schema("vela/kube", "kube.#reference")
"""The definition kube.#reference of vela/kube."""


VelaconfigObjectRef: SchemaType = package_schema("vela/velaconfig", "velaconfig.#ObjectRef")
"""The definition velaconfig.#ObjectRef of vela/velaconfig."""
