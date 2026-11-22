# Code generated from the provider packages; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .core import Action, Ref, TypeOf, Val


@dataclass
class AddonRenderParamsPlacement:
    clusters: Optional[Val[Sequence[Val[str]]]] = None
    clusterLabelSelector: Optional[Val[Mapping[str, Val[str]]]] = None
    allowEmpty: Optional[Val[bool]] = None


class AddonRenderParamsPlacementRef(Ref["AddonRenderParamsPlacement"]):
    """Reads a AddonRenderParamsPlacement through its fields."""

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))

    @property
    def clusterLabelSelector(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("clusterLabelSelector"))

    @property
    def allowEmpty(self) -> Ref[bool]:
        return Ref(self._child("allowEmpty"))


@dataclass
class AddonRenderParams:
    """AddonRenderParams is what AddonRender takes."""

    addon: Optional[Val[str]] = None
    version: Optional[Val[str]] = None
    registry: Optional[Val[str]] = None
    properties: Optional[Val[Mapping[str, Val[Any]]]] = None
    skipVersionValidate: Optional[Val[bool]] = None
    namespace: Optional[Val[str]] = None
    placement: Optional[Val[AddonRenderParamsPlacement]] = None


class AddonRenderParamsRef(Ref["AddonRenderParams"]):
    """Reads a AddonRenderParams through its fields."""

    @property
    def addon(self) -> Ref[str]:
        return Ref(self._child("addon"))

    @property
    def version(self) -> Ref[str]:
        return Ref(self._child("version"))

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def properties(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("properties"))

    @property
    def skipVersionValidate(self) -> Ref[bool]:
        return Ref(self._child("skipVersionValidate"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def placement(self) -> AddonRenderParamsPlacementRef:
        return AddonRenderParamsPlacementRef(self._child("placement"))


@dataclass
class AddonRenderReturns:
    """AddonRenderReturns is what AddonRender returns."""

    resolvedVersion: Optional[Val[str]] = None
    registry: Optional[Val[str]] = None
    application: Optional[Val[Mapping[str, Val[Any]]]] = None


class AddonRenderReturnsRef(Ref["AddonRenderReturns"]):
    """Reads a AddonRenderReturns through its fields."""

    @property
    def resolvedVersion(self) -> Ref[str]:
        return Ref(self._child("resolvedVersion"))

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def application(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("application"))


AddonRender: Action[AddonRenderParams, AddonRenderReturnsRef] = Action("vela/addon", "addon.#Render", AddonRenderReturnsRef)
"""The action addon.#Render of vela/addon."""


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
class ConfigImageRegistryParamsAuth:
    username: Optional[Val[str]] = None
    password: Optional[Val[str]] = None
    email: Optional[Val[str]] = None


class ConfigImageRegistryParamsAuthRef(Ref["ConfigImageRegistryParamsAuth"]):
    """Reads a ConfigImageRegistryParamsAuth through its fields."""

    @property
    def username(self) -> Ref[str]:
        return Ref(self._child("username"))

    @property
    def password(self) -> Ref[str]:
        return Ref(self._child("password"))

    @property
    def email(self) -> Ref[str]:
        return Ref(self._child("email"))


@dataclass
class ConfigImageRegistryParams:
    """ConfigImageRegistryParams is what ConfigImageRegistry takes."""

    registry: Optional[Val[str]] = None
    auth: Optional[Val[ConfigImageRegistryParamsAuth]] = None
    insecure: Optional[Val[bool]] = None
    useHTTP: Optional[Val[bool]] = None


class ConfigImageRegistryParamsRef(Ref["ConfigImageRegistryParams"]):
    """Reads a ConfigImageRegistryParams through its fields."""

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def auth(self) -> ConfigImageRegistryParamsAuthRef:
        return ConfigImageRegistryParamsAuthRef(self._child("auth"))

    @property
    def insecure(self) -> Ref[bool]:
        return Ref(self._child("insecure"))

    @property
    def useHTTP(self) -> Ref[bool]:
        return Ref(self._child("useHTTP"))


@dataclass
class ConfigImageRegistryReturns:
    """ConfigImageRegistryReturns is what ConfigImageRegistry returns."""

    result: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None


class ConfigImageRegistryReturnsRef(Ref["ConfigImageRegistryReturns"]):
    """Reads a ConfigImageRegistryReturns through its fields."""

    @property
    def result(self) -> Ref[bool]:
        return Ref(self._child("result"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


ConfigImageRegistry: Action[ConfigImageRegistryParams, ConfigImageRegistryReturnsRef] = Action("vela/config", "config.#ImageRegistry", ConfigImageRegistryReturnsRef)
"""The action config.#ImageRegistry of vela/config."""


@dataclass
class ConfigHelmRepositoryParams:
    """ConfigHelmRepositoryParams is what ConfigHelmRepository takes."""

    url: Optional[Val[str]] = None
    username: Optional[Val[str]] = None
    password: Optional[Val[str]] = None
    caFile: Optional[Val[str]] = None


class ConfigHelmRepositoryParamsRef(Ref["ConfigHelmRepositoryParams"]):
    """Reads a ConfigHelmRepositoryParams through its fields."""

    @property
    def url(self) -> Ref[str]:
        return Ref(self._child("url"))

    @property
    def username(self) -> Ref[str]:
        return Ref(self._child("username"))

    @property
    def password(self) -> Ref[str]:
        return Ref(self._child("password"))

    @property
    def caFile(self) -> Ref[str]:
        return Ref(self._child("caFile"))


@dataclass
class ConfigHelmRepositoryReturns:
    """ConfigHelmRepositoryReturns is what ConfigHelmRepository returns."""

    result: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None


class ConfigHelmRepositoryReturnsRef(Ref["ConfigHelmRepositoryReturns"]):
    """Reads a ConfigHelmRepositoryReturns through its fields."""

    @property
    def result(self) -> Ref[bool]:
        return Ref(self._child("result"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


ConfigHelmRepository: Action[ConfigHelmRepositoryParams, ConfigHelmRepositoryReturnsRef] = Action("vela/config", "config.#HelmRepository", ConfigHelmRepositoryReturnsRef)
"""The action config.#HelmRepository of vela/config."""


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
class HelmRenderParamsChartAuthSecretRef:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class HelmRenderParamsChartAuthSecretRefRef(Ref["HelmRenderParamsChartAuthSecretRef"]):
    """Reads a HelmRenderParamsChartAuthSecretRef through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class HelmRenderParamsChartAuth:
    secretRef: Optional[Val[HelmRenderParamsChartAuthSecretRef]] = None


class HelmRenderParamsChartAuthRef(Ref["HelmRenderParamsChartAuth"]):
    """Reads a HelmRenderParamsChartAuth through its fields."""

    @property
    def secretRef(self) -> HelmRenderParamsChartAuthSecretRefRef:
        return HelmRenderParamsChartAuthSecretRefRef(self._child("secretRef"))


@dataclass
class HelmRenderParamsChart:
    source: Optional[Val[str]] = None
    repoURL: Optional[Val[str]] = None
    version: Optional[Val[str]] = None
    auth: Optional[Val[HelmRenderParamsChartAuth]] = None


class HelmRenderParamsChartRef(Ref["HelmRenderParamsChart"]):
    """Reads a HelmRenderParamsChart through its fields."""

    @property
    def source(self) -> Ref[str]:
        return Ref(self._child("source"))

    @property
    def repoURL(self) -> Ref[str]:
        return Ref(self._child("repoURL"))

    @property
    def version(self) -> Ref[str]:
        return Ref(self._child("version"))

    @property
    def auth(self) -> HelmRenderParamsChartAuthRef:
        return HelmRenderParamsChartAuthRef(self._child("auth"))


@dataclass
class HelmRenderParamsRelease:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class HelmRenderParamsReleaseRef(Ref["HelmRenderParamsRelease"]):
    """Reads a HelmRenderParamsRelease through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class HelmRenderParamsValuesFrom:
    kind: Optional[Val[str]] = None
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    key: Optional[Val[str]] = None
    optional: Optional[Val[bool]] = None


class HelmRenderParamsValuesFromRef(Ref["HelmRenderParamsValuesFrom"]):
    """Reads a HelmRenderParamsValuesFrom through its fields."""

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))

    @property
    def optional(self) -> Ref[bool]:
        return Ref(self._child("optional"))


@dataclass
class HelmRenderParamsContext:
    appName: Optional[Val[str]] = None
    appNamespace: Optional[Val[str]] = None
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    cluster: Optional[Val[str]] = None


class HelmRenderParamsContextRef(Ref["HelmRenderParamsContext"]):
    """Reads a HelmRenderParamsContext through its fields."""

    @property
    def appName(self) -> Ref[str]:
        return Ref(self._child("appName"))

    @property
    def appNamespace(self) -> Ref[str]:
        return Ref(self._child("appNamespace"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))


@dataclass
class HelmRenderParamsOptionsCache:
    key: Optional[Val[str]] = None
    ttl: Optional[Val[str]] = None
    immutableTTL: Optional[Val[str]] = None
    mutableTTL: Optional[Val[str]] = None


class HelmRenderParamsOptionsCacheRef(Ref["HelmRenderParamsOptionsCache"]):
    """Reads a HelmRenderParamsOptionsCache through its fields."""

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))

    @property
    def ttl(self) -> Ref[str]:
        return Ref(self._child("ttl"))

    @property
    def immutableTTL(self) -> Ref[str]:
        return Ref(self._child("immutableTTL"))

    @property
    def mutableTTL(self) -> Ref[str]:
        return Ref(self._child("mutableTTL"))


@dataclass
class HelmRenderParamsOptionsPostRenderKustomize:
    patches: Optional[Val[Sequence[Val[Any]]]] = None
    patchesJson6902: Optional[Val[Sequence[Val[Any]]]] = None
    patchesStrategicMerge: Optional[Val[Sequence[Val[Any]]]] = None
    images: Optional[Val[Sequence[Val[Any]]]] = None
    replicas: Optional[Val[Sequence[Val[Any]]]] = None


class HelmRenderParamsOptionsPostRenderKustomizeRef(Ref["HelmRenderParamsOptionsPostRenderKustomize"]):
    """Reads a HelmRenderParamsOptionsPostRenderKustomize through its fields."""

    @property
    def patches(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("patches"))

    @property
    def patchesJson6902(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("patchesJson6902"))

    @property
    def patchesStrategicMerge(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("patchesStrategicMerge"))

    @property
    def images(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("images"))

    @property
    def replicas(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("replicas"))


@dataclass
class HelmRenderParamsOptionsPostRenderExec:
    command: Optional[Val[str]] = None
    args: Optional[Val[Sequence[Val[Any]]]] = None
    env: Optional[Val[Sequence[Val[Any]]]] = None


class HelmRenderParamsOptionsPostRenderExecRef(Ref["HelmRenderParamsOptionsPostRenderExec"]):
    """Reads a HelmRenderParamsOptionsPostRenderExec through its fields."""

    @property
    def command(self) -> Ref[str]:
        return Ref(self._child("command"))

    @property
    def args(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("args"))

    @property
    def env(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("env"))


@dataclass
class HelmRenderParamsOptionsPostRender:
    kustomize: Optional[Val[HelmRenderParamsOptionsPostRenderKustomize]] = None
    exec: Optional[Val[HelmRenderParamsOptionsPostRenderExec]] = None


class HelmRenderParamsOptionsPostRenderRef(Ref["HelmRenderParamsOptionsPostRender"]):
    """Reads a HelmRenderParamsOptionsPostRender through its fields."""

    @property
    def kustomize(self) -> HelmRenderParamsOptionsPostRenderKustomizeRef:
        return HelmRenderParamsOptionsPostRenderKustomizeRef(self._child("kustomize"))

    @property
    def exec(self) -> HelmRenderParamsOptionsPostRenderExecRef:
        return HelmRenderParamsOptionsPostRenderExecRef(self._child("exec"))


@dataclass
class HelmRenderParamsOptions:
    includeCRDs: Optional[Val[bool]] = None
    skipTests: Optional[Val[bool]] = None
    skipHooks: Optional[Val[bool]] = None
    createNamespace: Optional[Val[bool]] = None
    timeout: Optional[Val[str]] = None
    maxHistory: Optional[Val[int]] = None
    atomic: Optional[Val[bool]] = None
    wait: Optional[Val[bool]] = None
    force: Optional[Val[bool]] = None
    recreatePods: Optional[Val[bool]] = None
    cleanupOnFail: Optional[Val[bool]] = None
    cache: Optional[Val[HelmRenderParamsOptionsCache]] = None
    postRender: Optional[Val[HelmRenderParamsOptionsPostRender]] = None


class HelmRenderParamsOptionsRef(Ref["HelmRenderParamsOptions"]):
    """Reads a HelmRenderParamsOptions through its fields."""

    @property
    def includeCRDs(self) -> Ref[bool]:
        return Ref(self._child("includeCRDs"))

    @property
    def skipTests(self) -> Ref[bool]:
        return Ref(self._child("skipTests"))

    @property
    def skipHooks(self) -> Ref[bool]:
        return Ref(self._child("skipHooks"))

    @property
    def createNamespace(self) -> Ref[bool]:
        return Ref(self._child("createNamespace"))

    @property
    def timeout(self) -> Ref[str]:
        return Ref(self._child("timeout"))

    @property
    def maxHistory(self) -> Ref[int]:
        return Ref(self._child("maxHistory"))

    @property
    def atomic(self) -> Ref[bool]:
        return Ref(self._child("atomic"))

    @property
    def wait(self) -> Ref[bool]:
        return Ref(self._child("wait"))

    @property
    def force(self) -> Ref[bool]:
        return Ref(self._child("force"))

    @property
    def recreatePods(self) -> Ref[bool]:
        return Ref(self._child("recreatePods"))

    @property
    def cleanupOnFail(self) -> Ref[bool]:
        return Ref(self._child("cleanupOnFail"))

    @property
    def cache(self) -> HelmRenderParamsOptionsCacheRef:
        return HelmRenderParamsOptionsCacheRef(self._child("cache"))

    @property
    def postRender(self) -> HelmRenderParamsOptionsPostRenderRef:
        return HelmRenderParamsOptionsPostRenderRef(self._child("postRender"))


@dataclass
class HelmRenderParams:
    """HelmRenderParams is what HelmRender takes."""

    chart: Optional[Val[HelmRenderParamsChart]] = None
    release: Optional[Val[HelmRenderParamsRelease]] = None
    values: Optional[Val[Mapping[str, Val[Any]]]] = None
    valuesFrom: Optional[Val[Sequence[Val[HelmRenderParamsValuesFrom]]]] = None
    context: Optional[Val[HelmRenderParamsContext]] = None
    options: Optional[Val[HelmRenderParamsOptions]] = None


class HelmRenderParamsRef(Ref["HelmRenderParams"]):
    """Reads a HelmRenderParams through its fields."""

    @property
    def chart(self) -> HelmRenderParamsChartRef:
        return HelmRenderParamsChartRef(self._child("chart"))

    @property
    def release(self) -> HelmRenderParamsReleaseRef:
        return HelmRenderParamsReleaseRef(self._child("release"))

    @property
    def values(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("values"))

    @property
    def valuesFrom(self) -> Ref[Sequence[HelmRenderParamsValuesFrom]]:
        return Ref(self._child("valuesFrom"))

    @property
    def context(self) -> HelmRenderParamsContextRef:
        return HelmRenderParamsContextRef(self._child("context"))

    @property
    def options(self) -> HelmRenderParamsOptionsRef:
        return HelmRenderParamsOptionsRef(self._child("options"))


@dataclass
class HelmRenderReturnsResources:
    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[Mapping[str, Val[Any]]]] = None


class HelmRenderReturnsResourcesRef(Ref["HelmRenderReturnsResources"]):
    """Reads a HelmRenderReturnsResources through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("metadata"))


@dataclass
class HelmRenderReturns:
    """HelmRenderReturns is what HelmRender returns."""

    resources: Optional[Val[Sequence[Val[HelmRenderReturnsResources]]]] = None
    notes: Optional[Val[str]] = None


class HelmRenderReturnsRef(Ref["HelmRenderReturns"]):
    """Reads a HelmRenderReturns through its fields."""

    @property
    def resources(self) -> Ref[Sequence[HelmRenderReturnsResources]]:
        return Ref(self._child("resources"))

    @property
    def notes(self) -> Ref[str]:
        return Ref(self._child("notes"))


HelmRender: Action[HelmRenderParams, HelmRenderReturnsRef] = Action("vela/helm", "helm.#Render", HelmRenderReturnsRef)
"""The action helm.#Render of vela/helm."""


@dataclass
class HttpDoParamsRequest:
    body: Optional[Val[str]] = None
    header: Optional[Val[Mapping[str, Val[str]]]] = None
    trailer: Optional[Val[Mapping[str, Val[str]]]] = None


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
class KubeApplyParamsOptionsThreeWayMergePatch:
    enabled: Optional[Val[bool]] = None
    annotationPrefix: Optional[Val[str]] = None


class KubeApplyParamsOptionsThreeWayMergePatchRef(Ref["KubeApplyParamsOptionsThreeWayMergePatch"]):
    """Reads a KubeApplyParamsOptionsThreeWayMergePatch through its fields."""

    @property
    def enabled(self) -> Ref[bool]:
        return Ref(self._child("enabled"))

    @property
    def annotationPrefix(self) -> Ref[str]:
        return Ref(self._child("annotationPrefix"))


@dataclass
class KubeApplyParamsOptions:
    threeWayMergePatch: Optional[Val[KubeApplyParamsOptionsThreeWayMergePatch]] = None


class KubeApplyParamsOptionsRef(Ref["KubeApplyParamsOptions"]):
    """Reads a KubeApplyParamsOptions through its fields."""

    @property
    def threeWayMergePatch(self) -> KubeApplyParamsOptionsThreeWayMergePatchRef:
        return KubeApplyParamsOptionsThreeWayMergePatchRef(self._child("threeWayMergePatch"))


@dataclass
class KubeApplyParams:
    """KubeApplyParams is what KubeApply takes."""

    cluster: Optional[Val[str]] = None
    resource: Optional[Val[Mapping[str, Val[Any]]]] = None
    options: Optional[Val[KubeApplyParamsOptions]] = None


class KubeApplyParamsRef(Ref["KubeApplyParams"]):
    """Reads a KubeApplyParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def resource(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("resource"))

    @property
    def options(self) -> KubeApplyParamsOptionsRef:
        return KubeApplyParamsOptionsRef(self._child("options"))


@dataclass
class KubeApplyReturns:
    """KubeApplyReturns is what KubeApply returns."""

    pass


class KubeApplyReturnsRef(Ref["KubeApplyReturns"]):
    """Reads a KubeApplyReturns through its fields."""

    pass


KubeApply: Action[KubeApplyParams, KubeApplyReturnsRef] = Action("vela/kube", "kube.#Apply", KubeApplyReturnsRef)
"""The action kube.#Apply of vela/kube."""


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
class KubePatchParamsResourceMetadata:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class KubePatchParamsResourceMetadataRef(Ref["KubePatchParamsResourceMetadata"]):
    """Reads a KubePatchParamsResourceMetadata through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class KubePatchParamsResource:
    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[KubePatchParamsResourceMetadata]] = None


class KubePatchParamsResourceRef(Ref["KubePatchParamsResource"]):
    """Reads a KubePatchParamsResource through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> KubePatchParamsResourceMetadataRef:
        return KubePatchParamsResourceMetadataRef(self._child("metadata"))


@dataclass
class KubePatchParams:
    """KubePatchParams is what KubePatch takes."""

    cluster: Optional[Val[str]] = None
    resource: Optional[Val[KubePatchParamsResource]] = None
    patch: Optional[Val[Any]] = None


class KubePatchParamsRef(Ref["KubePatchParams"]):
    """Reads a KubePatchParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def resource(self) -> KubePatchParamsResourceRef:
        return KubePatchParamsResourceRef(self._child("resource"))

    @property
    def patch(self) -> Ref[Any]:
        return Ref(self._child("patch"))


@dataclass
class KubePatchReturns:
    """KubePatchReturns is what KubePatch returns."""

    pass


class KubePatchReturnsRef(Ref["KubePatchReturns"]):
    """Reads a KubePatchReturns through its fields."""

    pass


KubePatch: Action[KubePatchParams, KubePatchReturnsRef] = Action("vela/kube", "kube.#Patch", KubePatchReturnsRef)
"""The action kube.#Patch of vela/kube."""


@dataclass
class ModuleRenderParamsPlacement:
    clusters: Optional[Val[Sequence[Val[str]]]] = None
    clusterLabelSelector: Optional[Val[Mapping[str, Val[str]]]] = None
    allowEmpty: Optional[Val[bool]] = None


class ModuleRenderParamsPlacementRef(Ref["ModuleRenderParamsPlacement"]):
    """Reads a ModuleRenderParamsPlacement through its fields."""

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))

    @property
    def clusterLabelSelector(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("clusterLabelSelector"))

    @property
    def allowEmpty(self) -> Ref[bool]:
        return Ref(self._child("allowEmpty"))


@dataclass
class ModuleRenderParams:
    """ModuleRenderParams is what ModuleRender takes."""

    module: Optional[Val[str]] = None
    registry: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    version: Optional[Val[str]] = None
    placement: Optional[Val[ModuleRenderParamsPlacement]] = None


class ModuleRenderParamsRef(Ref["ModuleRenderParams"]):
    """Reads a ModuleRenderParams through its fields."""

    @property
    def module(self) -> Ref[str]:
        return Ref(self._child("module"))

    @property
    def registry(self) -> Ref[str]:
        return Ref(self._child("registry"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def version(self) -> Ref[str]:
        return Ref(self._child("version"))

    @property
    def placement(self) -> ModuleRenderParamsPlacementRef:
        return ModuleRenderParamsPlacementRef(self._child("placement"))


@dataclass
class ModuleRenderReturns:
    """ModuleRenderReturns is what ModuleRender returns."""

    application: Optional[Val[Mapping[str, Val[Any]]]] = None


class ModuleRenderReturnsRef(Ref["ModuleRenderReturns"]):
    """Reads a ModuleRenderReturns through its fields."""

    @property
    def application(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("application"))


ModuleRender: Action[ModuleRenderParams, ModuleRenderReturnsRef] = Action("vela/module", "module.#Render", ModuleRenderReturnsRef)
"""The action module.#Render of vela/module."""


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
