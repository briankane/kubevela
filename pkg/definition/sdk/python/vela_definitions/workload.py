# Code generated from the provider packages; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .define import SchemaType, package_schema
from .core import Action, IntOrString, Ref, TypeOf, Val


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
class CrateRenderParamsPlacement:
    clusters: Optional[Val[Sequence[Val[str]]]] = None
    clusterLabelSelector: Optional[Val[Mapping[str, Val[str]]]] = None
    allowEmpty: Optional[Val[bool]] = None


class CrateRenderParamsPlacementRef(Ref["CrateRenderParamsPlacement"]):
    """Reads a CrateRenderParamsPlacement through its fields."""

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
class CrateRenderParams:
    """CrateRenderParams is what CrateRender takes."""

    crate: Optional[Val[str]] = None
    registry: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    version: Optional[Val[str]] = None
    placement: Optional[Val[CrateRenderParamsPlacement]] = None
    install: Optional[Val[Mapping[str, Val[Any]]]] = None


class CrateRenderParamsRef(Ref["CrateRenderParams"]):
    """Reads a CrateRenderParams through its fields."""

    @property
    def crate(self) -> Ref[str]:
        return Ref(self._child("crate"))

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
    def placement(self) -> CrateRenderParamsPlacementRef:
        return CrateRenderParamsPlacementRef(self._child("placement"))

    @property
    def install(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("install"))


@dataclass
class CrateRenderReturns:
    """CrateRenderReturns is what CrateRender returns."""

    application: Optional[Val[Mapping[str, Val[Any]]]] = None
    bootstrap: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None


class CrateRenderReturnsRef(Ref["CrateRenderReturns"]):
    """Reads a CrateRenderReturns through its fields."""

    @property
    def application(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("application"))

    @property
    def bootstrap(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("bootstrap"))


CrateRender: Action[CrateRenderParams, CrateRenderReturnsRef] = Action("vela/crate", "crate.#Render", CrateRenderReturnsRef)
"""The action crate.#Render of vela/crate."""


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


K8sAWSElasticBlockStoreVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#AWSElasticBlockStoreVolumeSource")
"""The definition k8s.#AWSElasticBlockStoreVolumeSource of vela/k8s."""


K8sAffinity: SchemaType = package_schema("vela/k8s", "k8s.#Affinity")
"""The definition k8s.#Affinity of vela/k8s."""


K8sAppArmorProfile: SchemaType = package_schema("vela/k8s", "k8s.#AppArmorProfile")
"""The definition k8s.#AppArmorProfile of vela/k8s."""


K8sAzureDiskVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#AzureDiskVolumeSource")
"""The definition k8s.#AzureDiskVolumeSource of vela/k8s."""


K8sAzureFileVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#AzureFileVolumeSource")
"""The definition k8s.#AzureFileVolumeSource of vela/k8s."""


K8sCSIVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#CSIVolumeSource")
"""The definition k8s.#CSIVolumeSource of vela/k8s."""


K8sCapabilities: SchemaType = package_schema("vela/k8s", "k8s.#Capabilities")
"""The definition k8s.#Capabilities of vela/k8s."""


K8sCephFSVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#CephFSVolumeSource")
"""The definition k8s.#CephFSVolumeSource of vela/k8s."""


K8sCinderVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#CinderVolumeSource")
"""The definition k8s.#CinderVolumeSource of vela/k8s."""


K8sClientIPConfig: SchemaType = package_schema("vela/k8s", "k8s.#ClientIPConfig")
"""The definition k8s.#ClientIPConfig of vela/k8s."""


K8sClusterTrustBundleProjection: SchemaType = package_schema("vela/k8s", "k8s.#ClusterTrustBundleProjection")
"""The definition k8s.#ClusterTrustBundleProjection of vela/k8s."""


K8sCondition: SchemaType = package_schema("vela/k8s", "k8s.#Condition")
"""The definition k8s.#Condition of vela/k8s."""


K8sConfigMap: SchemaType = package_schema("vela/k8s", "k8s.#ConfigMap")
"""The definition k8s.#ConfigMap of vela/k8s."""


K8sConfigMapEnvSource: SchemaType = package_schema("vela/k8s", "k8s.#ConfigMapEnvSource")
"""The definition k8s.#ConfigMapEnvSource of vela/k8s."""


K8sConfigMapKeySelector: SchemaType = package_schema("vela/k8s", "k8s.#ConfigMapKeySelector")
"""The definition k8s.#ConfigMapKeySelector of vela/k8s."""


K8sConfigMapProjection: SchemaType = package_schema("vela/k8s", "k8s.#ConfigMapProjection")
"""The definition k8s.#ConfigMapProjection of vela/k8s."""


K8sConfigMapVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#ConfigMapVolumeSource")
"""The definition k8s.#ConfigMapVolumeSource of vela/k8s."""


K8sContainer: SchemaType = package_schema("vela/k8s", "k8s.#Container")
"""The definition k8s.#Container of vela/k8s."""


K8sContainerExtendedResourceRequest: SchemaType = package_schema("vela/k8s", "k8s.#ContainerExtendedResourceRequest")
"""The definition k8s.#ContainerExtendedResourceRequest of vela/k8s."""


K8sContainerPort: SchemaType = package_schema("vela/k8s", "k8s.#ContainerPort")
"""The definition k8s.#ContainerPort of vela/k8s."""


K8sContainerResizePolicy: SchemaType = package_schema("vela/k8s", "k8s.#ContainerResizePolicy")
"""The definition k8s.#ContainerResizePolicy of vela/k8s."""


K8sContainerResourceMetricSource: SchemaType = package_schema("vela/k8s", "k8s.#ContainerResourceMetricSource")
"""The definition k8s.#ContainerResourceMetricSource of vela/k8s."""


K8sContainerResourceMetricStatus: SchemaType = package_schema("vela/k8s", "k8s.#ContainerResourceMetricStatus")
"""The definition k8s.#ContainerResourceMetricStatus of vela/k8s."""


K8sContainerRestartRule: SchemaType = package_schema("vela/k8s", "k8s.#ContainerRestartRule")
"""The definition k8s.#ContainerRestartRule of vela/k8s."""


K8sContainerRestartRuleOnExitCodes: SchemaType = package_schema("vela/k8s", "k8s.#ContainerRestartRuleOnExitCodes")
"""The definition k8s.#ContainerRestartRuleOnExitCodes of vela/k8s."""


K8sContainerState: SchemaType = package_schema("vela/k8s", "k8s.#ContainerState")
"""The definition k8s.#ContainerState of vela/k8s."""


K8sContainerStateRunning: SchemaType = package_schema("vela/k8s", "k8s.#ContainerStateRunning")
"""The definition k8s.#ContainerStateRunning of vela/k8s."""


K8sContainerStateTerminated: SchemaType = package_schema("vela/k8s", "k8s.#ContainerStateTerminated")
"""The definition k8s.#ContainerStateTerminated of vela/k8s."""


K8sContainerStateWaiting: SchemaType = package_schema("vela/k8s", "k8s.#ContainerStateWaiting")
"""The definition k8s.#ContainerStateWaiting of vela/k8s."""


K8sContainerStatus: SchemaType = package_schema("vela/k8s", "k8s.#ContainerStatus")
"""The definition k8s.#ContainerStatus of vela/k8s."""


K8sContainerUser: SchemaType = package_schema("vela/k8s", "k8s.#ContainerUser")
"""The definition k8s.#ContainerUser of vela/k8s."""


K8sCronJob: SchemaType = package_schema("vela/k8s", "k8s.#CronJob")
"""The definition k8s.#CronJob of vela/k8s."""


K8sCronJobSpec: SchemaType = package_schema("vela/k8s", "k8s.#CronJobSpec")
"""The definition k8s.#CronJobSpec of vela/k8s."""


K8sCronJobStatus: SchemaType = package_schema("vela/k8s", "k8s.#CronJobStatus")
"""The definition k8s.#CronJobStatus of vela/k8s."""


K8sCrossVersionObjectReference: SchemaType = package_schema("vela/k8s", "k8s.#CrossVersionObjectReference")
"""The definition k8s.#CrossVersionObjectReference of vela/k8s."""


K8sDaemonSet: SchemaType = package_schema("vela/k8s", "k8s.#DaemonSet")
"""The definition k8s.#DaemonSet of vela/k8s."""


K8sDaemonSetCondition: SchemaType = package_schema("vela/k8s", "k8s.#DaemonSetCondition")
"""The definition k8s.#DaemonSetCondition of vela/k8s."""


K8sDaemonSetSpec: SchemaType = package_schema("vela/k8s", "k8s.#DaemonSetSpec")
"""The definition k8s.#DaemonSetSpec of vela/k8s."""


K8sDaemonSetStatus: SchemaType = package_schema("vela/k8s", "k8s.#DaemonSetStatus")
"""The definition k8s.#DaemonSetStatus of vela/k8s."""


K8sDaemonSetUpdateStrategy: SchemaType = package_schema("vela/k8s", "k8s.#DaemonSetUpdateStrategy")
"""The definition k8s.#DaemonSetUpdateStrategy of vela/k8s."""


K8sDeployment: SchemaType = package_schema("vela/k8s", "k8s.#Deployment")
"""The definition k8s.#Deployment of vela/k8s."""


K8sDeploymentCondition: SchemaType = package_schema("vela/k8s", "k8s.#DeploymentCondition")
"""The definition k8s.#DeploymentCondition of vela/k8s."""


K8sDeploymentSpec: SchemaType = package_schema("vela/k8s", "k8s.#DeploymentSpec")
"""The definition k8s.#DeploymentSpec of vela/k8s."""


K8sDeploymentStatus: SchemaType = package_schema("vela/k8s", "k8s.#DeploymentStatus")
"""The definition k8s.#DeploymentStatus of vela/k8s."""


K8sDeploymentStrategy: SchemaType = package_schema("vela/k8s", "k8s.#DeploymentStrategy")
"""The definition k8s.#DeploymentStrategy of vela/k8s."""


K8sDownwardAPIProjection: SchemaType = package_schema("vela/k8s", "k8s.#DownwardAPIProjection")
"""The definition k8s.#DownwardAPIProjection of vela/k8s."""


K8sDownwardAPIVolumeFile: SchemaType = package_schema("vela/k8s", "k8s.#DownwardAPIVolumeFile")
"""The definition k8s.#DownwardAPIVolumeFile of vela/k8s."""


K8sDownwardAPIVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#DownwardAPIVolumeSource")
"""The definition k8s.#DownwardAPIVolumeSource of vela/k8s."""


K8sEmptyDirVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#EmptyDirVolumeSource")
"""The definition k8s.#EmptyDirVolumeSource of vela/k8s."""


K8sEnvFromSource: SchemaType = package_schema("vela/k8s", "k8s.#EnvFromSource")
"""The definition k8s.#EnvFromSource of vela/k8s."""


K8sEnvVar: SchemaType = package_schema("vela/k8s", "k8s.#EnvVar")
"""The definition k8s.#EnvVar of vela/k8s."""


K8sEnvVarSource: SchemaType = package_schema("vela/k8s", "k8s.#EnvVarSource")
"""The definition k8s.#EnvVarSource of vela/k8s."""


K8sEphemeralContainer: SchemaType = package_schema("vela/k8s", "k8s.#EphemeralContainer")
"""The definition k8s.#EphemeralContainer of vela/k8s."""


K8sEphemeralContainerCommon: SchemaType = package_schema("vela/k8s", "k8s.#EphemeralContainerCommon")
"""The definition k8s.#EphemeralContainerCommon of vela/k8s."""


K8sEphemeralVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#EphemeralVolumeSource")
"""The definition k8s.#EphemeralVolumeSource of vela/k8s."""


K8sEvictionResponder: SchemaType = package_schema("vela/k8s", "k8s.#EvictionResponder")
"""The definition k8s.#EvictionResponder of vela/k8s."""


K8sExecAction: SchemaType = package_schema("vela/k8s", "k8s.#ExecAction")
"""The definition k8s.#ExecAction of vela/k8s."""


K8sExternalMetricSource: SchemaType = package_schema("vela/k8s", "k8s.#ExternalMetricSource")
"""The definition k8s.#ExternalMetricSource of vela/k8s."""


K8sExternalMetricStatus: SchemaType = package_schema("vela/k8s", "k8s.#ExternalMetricStatus")
"""The definition k8s.#ExternalMetricStatus of vela/k8s."""


K8sFCVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#FCVolumeSource")
"""The definition k8s.#FCVolumeSource of vela/k8s."""


K8sFieldsV1: SchemaType = package_schema("vela/k8s", "k8s.#FieldsV1")
"""The definition k8s.#FieldsV1 of vela/k8s."""


K8sFileKeySelector: SchemaType = package_schema("vela/k8s", "k8s.#FileKeySelector")
"""The definition k8s.#FileKeySelector of vela/k8s."""


K8sFlexVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#FlexVolumeSource")
"""The definition k8s.#FlexVolumeSource of vela/k8s."""


K8sFlockerVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#FlockerVolumeSource")
"""The definition k8s.#FlockerVolumeSource of vela/k8s."""


K8sGCEPersistentDiskVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#GCEPersistentDiskVolumeSource")
"""The definition k8s.#GCEPersistentDiskVolumeSource of vela/k8s."""


K8sGRPCAction: SchemaType = package_schema("vela/k8s", "k8s.#GRPCAction")
"""The definition k8s.#GRPCAction of vela/k8s."""


K8sGitRepoVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#GitRepoVolumeSource")
"""The definition k8s.#GitRepoVolumeSource of vela/k8s."""


K8sGlusterfsVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#GlusterfsVolumeSource")
"""The definition k8s.#GlusterfsVolumeSource of vela/k8s."""


K8sHPAScalingPolicy: SchemaType = package_schema("vela/k8s", "k8s.#HPAScalingPolicy")
"""The definition k8s.#HPAScalingPolicy of vela/k8s."""


K8sHPAScalingRules: SchemaType = package_schema("vela/k8s", "k8s.#HPAScalingRules")
"""The definition k8s.#HPAScalingRules of vela/k8s."""


K8sHTTPGetAction: SchemaType = package_schema("vela/k8s", "k8s.#HTTPGetAction")
"""The definition k8s.#HTTPGetAction of vela/k8s."""


K8sHTTPHeader: SchemaType = package_schema("vela/k8s", "k8s.#HTTPHeader")
"""The definition k8s.#HTTPHeader of vela/k8s."""


K8sHTTPIngressPath: SchemaType = package_schema("vela/k8s", "k8s.#HTTPIngressPath")
"""The definition k8s.#HTTPIngressPath of vela/k8s."""


K8sHTTPIngressRuleValue: SchemaType = package_schema("vela/k8s", "k8s.#HTTPIngressRuleValue")
"""The definition k8s.#HTTPIngressRuleValue of vela/k8s."""


K8sHorizontalPodAutoscaler: SchemaType = package_schema("vela/k8s", "k8s.#HorizontalPodAutoscaler")
"""The definition k8s.#HorizontalPodAutoscaler of vela/k8s."""


K8sHorizontalPodAutoscalerBehavior: SchemaType = package_schema("vela/k8s", "k8s.#HorizontalPodAutoscalerBehavior")
"""The definition k8s.#HorizontalPodAutoscalerBehavior of vela/k8s."""


K8sHorizontalPodAutoscalerCondition: SchemaType = package_schema("vela/k8s", "k8s.#HorizontalPodAutoscalerCondition")
"""The definition k8s.#HorizontalPodAutoscalerCondition of vela/k8s."""


K8sHorizontalPodAutoscalerSpec: SchemaType = package_schema("vela/k8s", "k8s.#HorizontalPodAutoscalerSpec")
"""The definition k8s.#HorizontalPodAutoscalerSpec of vela/k8s."""


K8sHorizontalPodAutoscalerStatus: SchemaType = package_schema("vela/k8s", "k8s.#HorizontalPodAutoscalerStatus")
"""The definition k8s.#HorizontalPodAutoscalerStatus of vela/k8s."""


K8sHostAlias: SchemaType = package_schema("vela/k8s", "k8s.#HostAlias")
"""The definition k8s.#HostAlias of vela/k8s."""


K8sHostIP: SchemaType = package_schema("vela/k8s", "k8s.#HostIP")
"""The definition k8s.#HostIP of vela/k8s."""


K8sHostPathVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#HostPathVolumeSource")
"""The definition k8s.#HostPathVolumeSource of vela/k8s."""


K8sISCSIVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#ISCSIVolumeSource")
"""The definition k8s.#ISCSIVolumeSource of vela/k8s."""


K8sImageVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#ImageVolumeSource")
"""The definition k8s.#ImageVolumeSource of vela/k8s."""


K8sImageVolumeStatus: SchemaType = package_schema("vela/k8s", "k8s.#ImageVolumeStatus")
"""The definition k8s.#ImageVolumeStatus of vela/k8s."""


K8sIngress: SchemaType = package_schema("vela/k8s", "k8s.#Ingress")
"""The definition k8s.#Ingress of vela/k8s."""


K8sIngressBackend: SchemaType = package_schema("vela/k8s", "k8s.#IngressBackend")
"""The definition k8s.#IngressBackend of vela/k8s."""


K8sIngressLoadBalancerIngress: SchemaType = package_schema("vela/k8s", "k8s.#IngressLoadBalancerIngress")
"""The definition k8s.#IngressLoadBalancerIngress of vela/k8s."""


K8sIngressLoadBalancerStatus: SchemaType = package_schema("vela/k8s", "k8s.#IngressLoadBalancerStatus")
"""The definition k8s.#IngressLoadBalancerStatus of vela/k8s."""


K8sIngressPortStatus: SchemaType = package_schema("vela/k8s", "k8s.#IngressPortStatus")
"""The definition k8s.#IngressPortStatus of vela/k8s."""


K8sIngressRule: SchemaType = package_schema("vela/k8s", "k8s.#IngressRule")
"""The definition k8s.#IngressRule of vela/k8s."""


K8sIngressRuleValue: SchemaType = package_schema("vela/k8s", "k8s.#IngressRuleValue")
"""The definition k8s.#IngressRuleValue of vela/k8s."""


K8sIngressServiceBackend: SchemaType = package_schema("vela/k8s", "k8s.#IngressServiceBackend")
"""The definition k8s.#IngressServiceBackend of vela/k8s."""


K8sIngressSpec: SchemaType = package_schema("vela/k8s", "k8s.#IngressSpec")
"""The definition k8s.#IngressSpec of vela/k8s."""


K8sIngressStatus: SchemaType = package_schema("vela/k8s", "k8s.#IngressStatus")
"""The definition k8s.#IngressStatus of vela/k8s."""


K8sIngressTLS: SchemaType = package_schema("vela/k8s", "k8s.#IngressTLS")
"""The definition k8s.#IngressTLS of vela/k8s."""


K8sJob: SchemaType = package_schema("vela/k8s", "k8s.#Job")
"""The definition k8s.#Job of vela/k8s."""


K8sJobCondition: SchemaType = package_schema("vela/k8s", "k8s.#JobCondition")
"""The definition k8s.#JobCondition of vela/k8s."""


K8sJobSchedulingConfiguration: SchemaType = package_schema("vela/k8s", "k8s.#JobSchedulingConfiguration")
"""The definition k8s.#JobSchedulingConfiguration of vela/k8s."""


K8sJobSpec: SchemaType = package_schema("vela/k8s", "k8s.#JobSpec")
"""The definition k8s.#JobSpec of vela/k8s."""


K8sJobStatus: SchemaType = package_schema("vela/k8s", "k8s.#JobStatus")
"""The definition k8s.#JobStatus of vela/k8s."""


K8sJobTemplateSpec: SchemaType = package_schema("vela/k8s", "k8s.#JobTemplateSpec")
"""The definition k8s.#JobTemplateSpec of vela/k8s."""


K8sKeyToPath: SchemaType = package_schema("vela/k8s", "k8s.#KeyToPath")
"""The definition k8s.#KeyToPath of vela/k8s."""


K8sLabelSelector: SchemaType = package_schema("vela/k8s", "k8s.#LabelSelector")
"""The definition k8s.#LabelSelector of vela/k8s."""


K8sLabelSelectorRequirement: SchemaType = package_schema("vela/k8s", "k8s.#LabelSelectorRequirement")
"""The definition k8s.#LabelSelectorRequirement of vela/k8s."""


K8sLifecycle: SchemaType = package_schema("vela/k8s", "k8s.#Lifecycle")
"""The definition k8s.#Lifecycle of vela/k8s."""


K8sLifecycleHandler: SchemaType = package_schema("vela/k8s", "k8s.#LifecycleHandler")
"""The definition k8s.#LifecycleHandler of vela/k8s."""


K8sLinuxContainerUser: SchemaType = package_schema("vela/k8s", "k8s.#LinuxContainerUser")
"""The definition k8s.#LinuxContainerUser of vela/k8s."""


K8sLoadBalancerIngress: SchemaType = package_schema("vela/k8s", "k8s.#LoadBalancerIngress")
"""The definition k8s.#LoadBalancerIngress of vela/k8s."""


K8sLoadBalancerStatus: SchemaType = package_schema("vela/k8s", "k8s.#LoadBalancerStatus")
"""The definition k8s.#LoadBalancerStatus of vela/k8s."""


K8sLocalObjectReference: SchemaType = package_schema("vela/k8s", "k8s.#LocalObjectReference")
"""The definition k8s.#LocalObjectReference of vela/k8s."""


K8sManagedFieldsEntry: SchemaType = package_schema("vela/k8s", "k8s.#ManagedFieldsEntry")
"""The definition k8s.#ManagedFieldsEntry of vela/k8s."""


K8sMetricIdentifier: SchemaType = package_schema("vela/k8s", "k8s.#MetricIdentifier")
"""The definition k8s.#MetricIdentifier of vela/k8s."""


K8sMetricSpec: SchemaType = package_schema("vela/k8s", "k8s.#MetricSpec")
"""The definition k8s.#MetricSpec of vela/k8s."""


K8sMetricStatus: SchemaType = package_schema("vela/k8s", "k8s.#MetricStatus")
"""The definition k8s.#MetricStatus of vela/k8s."""


K8sMetricTarget: SchemaType = package_schema("vela/k8s", "k8s.#MetricTarget")
"""The definition k8s.#MetricTarget of vela/k8s."""


K8sMetricValueStatus: SchemaType = package_schema("vela/k8s", "k8s.#MetricValueStatus")
"""The definition k8s.#MetricValueStatus of vela/k8s."""


K8sModifyVolumeStatus: SchemaType = package_schema("vela/k8s", "k8s.#ModifyVolumeStatus")
"""The definition k8s.#ModifyVolumeStatus of vela/k8s."""


K8sNFSVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#NFSVolumeSource")
"""The definition k8s.#NFSVolumeSource of vela/k8s."""


K8sNodeAffinity: SchemaType = package_schema("vela/k8s", "k8s.#NodeAffinity")
"""The definition k8s.#NodeAffinity of vela/k8s."""


K8sNodeAllocatableMappedResources: SchemaType = package_schema("vela/k8s", "k8s.#NodeAllocatableMappedResources")
"""The definition k8s.#NodeAllocatableMappedResources of vela/k8s."""


K8sNodeAllocatableOverheadResources: SchemaType = package_schema("vela/k8s", "k8s.#NodeAllocatableOverheadResources")
"""The definition k8s.#NodeAllocatableOverheadResources of vela/k8s."""


K8sNodeAllocatableResourceClaimStatus: SchemaType = package_schema("vela/k8s", "k8s.#NodeAllocatableResourceClaimStatus")
"""The definition k8s.#NodeAllocatableResourceClaimStatus of vela/k8s."""


K8sNodeSelector: SchemaType = package_schema("vela/k8s", "k8s.#NodeSelector")
"""The definition k8s.#NodeSelector of vela/k8s."""


K8sNodeSelectorRequirement: SchemaType = package_schema("vela/k8s", "k8s.#NodeSelectorRequirement")
"""The definition k8s.#NodeSelectorRequirement of vela/k8s."""


K8sNodeSelectorTerm: SchemaType = package_schema("vela/k8s", "k8s.#NodeSelectorTerm")
"""The definition k8s.#NodeSelectorTerm of vela/k8s."""


K8sObjectFieldSelector: SchemaType = package_schema("vela/k8s", "k8s.#ObjectFieldSelector")
"""The definition k8s.#ObjectFieldSelector of vela/k8s."""


K8sObjectMeta: SchemaType = package_schema("vela/k8s", "k8s.#ObjectMeta")
"""The definition k8s.#ObjectMeta of vela/k8s."""


K8sObjectMetricSource: SchemaType = package_schema("vela/k8s", "k8s.#ObjectMetricSource")
"""The definition k8s.#ObjectMetricSource of vela/k8s."""


K8sObjectMetricStatus: SchemaType = package_schema("vela/k8s", "k8s.#ObjectMetricStatus")
"""The definition k8s.#ObjectMetricStatus of vela/k8s."""


K8sObjectReference: SchemaType = package_schema("vela/k8s", "k8s.#ObjectReference")
"""The definition k8s.#ObjectReference of vela/k8s."""


K8sOwnerReference: SchemaType = package_schema("vela/k8s", "k8s.#OwnerReference")
"""The definition k8s.#OwnerReference of vela/k8s."""


K8sPersistentVolumeClaim: SchemaType = package_schema("vela/k8s", "k8s.#PersistentVolumeClaim")
"""The definition k8s.#PersistentVolumeClaim of vela/k8s."""


K8sPersistentVolumeClaimCondition: SchemaType = package_schema("vela/k8s", "k8s.#PersistentVolumeClaimCondition")
"""The definition k8s.#PersistentVolumeClaimCondition of vela/k8s."""


K8sPersistentVolumeClaimSpec: SchemaType = package_schema("vela/k8s", "k8s.#PersistentVolumeClaimSpec")
"""The definition k8s.#PersistentVolumeClaimSpec of vela/k8s."""


K8sPersistentVolumeClaimStatus: SchemaType = package_schema("vela/k8s", "k8s.#PersistentVolumeClaimStatus")
"""The definition k8s.#PersistentVolumeClaimStatus of vela/k8s."""


K8sPersistentVolumeClaimTemplate: SchemaType = package_schema("vela/k8s", "k8s.#PersistentVolumeClaimTemplate")
"""The definition k8s.#PersistentVolumeClaimTemplate of vela/k8s."""


K8sPersistentVolumeClaimVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#PersistentVolumeClaimVolumeSource")
"""The definition k8s.#PersistentVolumeClaimVolumeSource of vela/k8s."""


K8sPhotonPersistentDiskVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#PhotonPersistentDiskVolumeSource")
"""The definition k8s.#PhotonPersistentDiskVolumeSource of vela/k8s."""


K8sPod: SchemaType = package_schema("vela/k8s", "k8s.#Pod")
"""The definition k8s.#Pod of vela/k8s."""


K8sPodAffinity: SchemaType = package_schema("vela/k8s", "k8s.#PodAffinity")
"""The definition k8s.#PodAffinity of vela/k8s."""


K8sPodAffinityTerm: SchemaType = package_schema("vela/k8s", "k8s.#PodAffinityTerm")
"""The definition k8s.#PodAffinityTerm of vela/k8s."""


K8sPodAntiAffinity: SchemaType = package_schema("vela/k8s", "k8s.#PodAntiAffinity")
"""The definition k8s.#PodAntiAffinity of vela/k8s."""


K8sPodCertificateProjection: SchemaType = package_schema("vela/k8s", "k8s.#PodCertificateProjection")
"""The definition k8s.#PodCertificateProjection of vela/k8s."""


K8sPodCondition: SchemaType = package_schema("vela/k8s", "k8s.#PodCondition")
"""The definition k8s.#PodCondition of vela/k8s."""


K8sPodDNSConfig: SchemaType = package_schema("vela/k8s", "k8s.#PodDNSConfig")
"""The definition k8s.#PodDNSConfig of vela/k8s."""


K8sPodDNSConfigOption: SchemaType = package_schema("vela/k8s", "k8s.#PodDNSConfigOption")
"""The definition k8s.#PodDNSConfigOption of vela/k8s."""


K8sPodExtendedResourceClaimStatus: SchemaType = package_schema("vela/k8s", "k8s.#PodExtendedResourceClaimStatus")
"""The definition k8s.#PodExtendedResourceClaimStatus of vela/k8s."""


K8sPodFailurePolicy: SchemaType = package_schema("vela/k8s", "k8s.#PodFailurePolicy")
"""The definition k8s.#PodFailurePolicy of vela/k8s."""


K8sPodFailurePolicyOnExitCodesRequirement: SchemaType = package_schema("vela/k8s", "k8s.#PodFailurePolicyOnExitCodesRequirement")
"""The definition k8s.#PodFailurePolicyOnExitCodesRequirement of vela/k8s."""


K8sPodFailurePolicyOnPodConditionsPattern: SchemaType = package_schema("vela/k8s", "k8s.#PodFailurePolicyOnPodConditionsPattern")
"""The definition k8s.#PodFailurePolicyOnPodConditionsPattern of vela/k8s."""


K8sPodFailurePolicyRule: SchemaType = package_schema("vela/k8s", "k8s.#PodFailurePolicyRule")
"""The definition k8s.#PodFailurePolicyRule of vela/k8s."""


K8sPodIP: SchemaType = package_schema("vela/k8s", "k8s.#PodIP")
"""The definition k8s.#PodIP of vela/k8s."""


K8sPodOS: SchemaType = package_schema("vela/k8s", "k8s.#PodOS")
"""The definition k8s.#PodOS of vela/k8s."""


K8sPodReadinessGate: SchemaType = package_schema("vela/k8s", "k8s.#PodReadinessGate")
"""The definition k8s.#PodReadinessGate of vela/k8s."""


K8sPodResourceClaim: SchemaType = package_schema("vela/k8s", "k8s.#PodResourceClaim")
"""The definition k8s.#PodResourceClaim of vela/k8s."""


K8sPodResourceClaimStatus: SchemaType = package_schema("vela/k8s", "k8s.#PodResourceClaimStatus")
"""The definition k8s.#PodResourceClaimStatus of vela/k8s."""


K8sPodSchedulingGate: SchemaType = package_schema("vela/k8s", "k8s.#PodSchedulingGate")
"""The definition k8s.#PodSchedulingGate of vela/k8s."""


K8sPodSchedulingGroup: SchemaType = package_schema("vela/k8s", "k8s.#PodSchedulingGroup")
"""The definition k8s.#PodSchedulingGroup of vela/k8s."""


K8sPodSecurityContext: SchemaType = package_schema("vela/k8s", "k8s.#PodSecurityContext")
"""The definition k8s.#PodSecurityContext of vela/k8s."""


K8sPodSpec: SchemaType = package_schema("vela/k8s", "k8s.#PodSpec")
"""The definition k8s.#PodSpec of vela/k8s."""


K8sPodStatus: SchemaType = package_schema("vela/k8s", "k8s.#PodStatus")
"""The definition k8s.#PodStatus of vela/k8s."""


K8sPodTemplateSpec: SchemaType = package_schema("vela/k8s", "k8s.#PodTemplateSpec")
"""The definition k8s.#PodTemplateSpec of vela/k8s."""


K8sPodVolumeHealth: SchemaType = package_schema("vela/k8s", "k8s.#PodVolumeHealth")
"""The definition k8s.#PodVolumeHealth of vela/k8s."""


K8sPodsMetricSource: SchemaType = package_schema("vela/k8s", "k8s.#PodsMetricSource")
"""The definition k8s.#PodsMetricSource of vela/k8s."""


K8sPodsMetricStatus: SchemaType = package_schema("vela/k8s", "k8s.#PodsMetricStatus")
"""The definition k8s.#PodsMetricStatus of vela/k8s."""


K8sPortStatus: SchemaType = package_schema("vela/k8s", "k8s.#PortStatus")
"""The definition k8s.#PortStatus of vela/k8s."""


K8sPortworxVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#PortworxVolumeSource")
"""The definition k8s.#PortworxVolumeSource of vela/k8s."""


K8sPreferredSchedulingTerm: SchemaType = package_schema("vela/k8s", "k8s.#PreferredSchedulingTerm")
"""The definition k8s.#PreferredSchedulingTerm of vela/k8s."""


K8sProbe: SchemaType = package_schema("vela/k8s", "k8s.#Probe")
"""The definition k8s.#Probe of vela/k8s."""


K8sProbeHandler: SchemaType = package_schema("vela/k8s", "k8s.#ProbeHandler")
"""The definition k8s.#ProbeHandler of vela/k8s."""


K8sProjectedVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#ProjectedVolumeSource")
"""The definition k8s.#ProjectedVolumeSource of vela/k8s."""


K8sQuobyteVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#QuobyteVolumeSource")
"""The definition k8s.#QuobyteVolumeSource of vela/k8s."""


K8sRBDVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#RBDVolumeSource")
"""The definition k8s.#RBDVolumeSource of vela/k8s."""


K8sResourceClaim: SchemaType = package_schema("vela/k8s", "k8s.#ResourceClaim")
"""The definition k8s.#ResourceClaim of vela/k8s."""


K8sResourceFieldSelector: SchemaType = package_schema("vela/k8s", "k8s.#ResourceFieldSelector")
"""The definition k8s.#ResourceFieldSelector of vela/k8s."""


K8sResourceHealth: SchemaType = package_schema("vela/k8s", "k8s.#ResourceHealth")
"""The definition k8s.#ResourceHealth of vela/k8s."""


K8sResourceMetricSource: SchemaType = package_schema("vela/k8s", "k8s.#ResourceMetricSource")
"""The definition k8s.#ResourceMetricSource of vela/k8s."""


K8sResourceMetricStatus: SchemaType = package_schema("vela/k8s", "k8s.#ResourceMetricStatus")
"""The definition k8s.#ResourceMetricStatus of vela/k8s."""


K8sResourceRequirements: SchemaType = package_schema("vela/k8s", "k8s.#ResourceRequirements")
"""The definition k8s.#ResourceRequirements of vela/k8s."""


K8sResourceStatus: SchemaType = package_schema("vela/k8s", "k8s.#ResourceStatus")
"""The definition k8s.#ResourceStatus of vela/k8s."""


K8sRollingUpdateDaemonSet: SchemaType = package_schema("vela/k8s", "k8s.#RollingUpdateDaemonSet")
"""The definition k8s.#RollingUpdateDaemonSet of vela/k8s."""


K8sRollingUpdateDeployment: SchemaType = package_schema("vela/k8s", "k8s.#RollingUpdateDeployment")
"""The definition k8s.#RollingUpdateDeployment of vela/k8s."""


K8sRollingUpdateStatefulSetStrategy: SchemaType = package_schema("vela/k8s", "k8s.#RollingUpdateStatefulSetStrategy")
"""The definition k8s.#RollingUpdateStatefulSetStrategy of vela/k8s."""


K8sSELinuxOptions: SchemaType = package_schema("vela/k8s", "k8s.#SELinuxOptions")
"""The definition k8s.#SELinuxOptions of vela/k8s."""


K8sScaleIOVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#ScaleIOVolumeSource")
"""The definition k8s.#ScaleIOVolumeSource of vela/k8s."""


K8sSeccompProfile: SchemaType = package_schema("vela/k8s", "k8s.#SeccompProfile")
"""The definition k8s.#SeccompProfile of vela/k8s."""


K8sSecret: SchemaType = package_schema("vela/k8s", "k8s.#Secret")
"""The definition k8s.#Secret of vela/k8s."""


K8sSecretEnvSource: SchemaType = package_schema("vela/k8s", "k8s.#SecretEnvSource")
"""The definition k8s.#SecretEnvSource of vela/k8s."""


K8sSecretKeySelector: SchemaType = package_schema("vela/k8s", "k8s.#SecretKeySelector")
"""The definition k8s.#SecretKeySelector of vela/k8s."""


K8sSecretProjection: SchemaType = package_schema("vela/k8s", "k8s.#SecretProjection")
"""The definition k8s.#SecretProjection of vela/k8s."""


K8sSecretVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#SecretVolumeSource")
"""The definition k8s.#SecretVolumeSource of vela/k8s."""


K8sSecurityContext: SchemaType = package_schema("vela/k8s", "k8s.#SecurityContext")
"""The definition k8s.#SecurityContext of vela/k8s."""


K8sService: SchemaType = package_schema("vela/k8s", "k8s.#Service")
"""The definition k8s.#Service of vela/k8s."""


K8sServiceAccountTokenProjection: SchemaType = package_schema("vela/k8s", "k8s.#ServiceAccountTokenProjection")
"""The definition k8s.#ServiceAccountTokenProjection of vela/k8s."""


K8sServiceBackendPort: SchemaType = package_schema("vela/k8s", "k8s.#ServiceBackendPort")
"""The definition k8s.#ServiceBackendPort of vela/k8s."""


K8sServicePort: SchemaType = package_schema("vela/k8s", "k8s.#ServicePort")
"""The definition k8s.#ServicePort of vela/k8s."""


K8sServiceSpec: SchemaType = package_schema("vela/k8s", "k8s.#ServiceSpec")
"""The definition k8s.#ServiceSpec of vela/k8s."""


K8sServiceStatus: SchemaType = package_schema("vela/k8s", "k8s.#ServiceStatus")
"""The definition k8s.#ServiceStatus of vela/k8s."""


K8sSessionAffinityConfig: SchemaType = package_schema("vela/k8s", "k8s.#SessionAffinityConfig")
"""The definition k8s.#SessionAffinityConfig of vela/k8s."""


K8sSleepAction: SchemaType = package_schema("vela/k8s", "k8s.#SleepAction")
"""The definition k8s.#SleepAction of vela/k8s."""


K8sStatefulSet: SchemaType = package_schema("vela/k8s", "k8s.#StatefulSet")
"""The definition k8s.#StatefulSet of vela/k8s."""


K8sStatefulSetCondition: SchemaType = package_schema("vela/k8s", "k8s.#StatefulSetCondition")
"""The definition k8s.#StatefulSetCondition of vela/k8s."""


K8sStatefulSetOrdinals: SchemaType = package_schema("vela/k8s", "k8s.#StatefulSetOrdinals")
"""The definition k8s.#StatefulSetOrdinals of vela/k8s."""


K8sStatefulSetPersistentVolumeClaimRetentionPolicy: SchemaType = package_schema("vela/k8s", "k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy")
"""The definition k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy of vela/k8s."""


K8sStatefulSetSpec: SchemaType = package_schema("vela/k8s", "k8s.#StatefulSetSpec")
"""The definition k8s.#StatefulSetSpec of vela/k8s."""


K8sStatefulSetStatus: SchemaType = package_schema("vela/k8s", "k8s.#StatefulSetStatus")
"""The definition k8s.#StatefulSetStatus of vela/k8s."""


K8sStatefulSetUpdateStrategy: SchemaType = package_schema("vela/k8s", "k8s.#StatefulSetUpdateStrategy")
"""The definition k8s.#StatefulSetUpdateStrategy of vela/k8s."""


K8sStorageOSVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#StorageOSVolumeSource")
"""The definition k8s.#StorageOSVolumeSource of vela/k8s."""


K8sSuccessPolicy: SchemaType = package_schema("vela/k8s", "k8s.#SuccessPolicy")
"""The definition k8s.#SuccessPolicy of vela/k8s."""


K8sSuccessPolicyRule: SchemaType = package_schema("vela/k8s", "k8s.#SuccessPolicyRule")
"""The definition k8s.#SuccessPolicyRule of vela/k8s."""


K8sSysctl: SchemaType = package_schema("vela/k8s", "k8s.#Sysctl")
"""The definition k8s.#Sysctl of vela/k8s."""


K8sTCPSocketAction: SchemaType = package_schema("vela/k8s", "k8s.#TCPSocketAction")
"""The definition k8s.#TCPSocketAction of vela/k8s."""


K8sToleration: SchemaType = package_schema("vela/k8s", "k8s.#Toleration")
"""The definition k8s.#Toleration of vela/k8s."""


K8sTopologyConstraint: SchemaType = package_schema("vela/k8s", "k8s.#TopologyConstraint")
"""The definition k8s.#TopologyConstraint of vela/k8s."""


K8sTopologySpreadConstraint: SchemaType = package_schema("vela/k8s", "k8s.#TopologySpreadConstraint")
"""The definition k8s.#TopologySpreadConstraint of vela/k8s."""


K8sTypeMeta: SchemaType = package_schema("vela/k8s", "k8s.#TypeMeta")
"""The definition k8s.#TypeMeta of vela/k8s."""


K8sTypedLocalObjectReference: SchemaType = package_schema("vela/k8s", "k8s.#TypedLocalObjectReference")
"""The definition k8s.#TypedLocalObjectReference of vela/k8s."""


K8sTypedObjectReference: SchemaType = package_schema("vela/k8s", "k8s.#TypedObjectReference")
"""The definition k8s.#TypedObjectReference of vela/k8s."""


K8sUncountedTerminatedPods: SchemaType = package_schema("vela/k8s", "k8s.#UncountedTerminatedPods")
"""The definition k8s.#UncountedTerminatedPods of vela/k8s."""


K8sVolume: SchemaType = package_schema("vela/k8s", "k8s.#Volume")
"""The definition k8s.#Volume of vela/k8s."""


K8sVolumeDevice: SchemaType = package_schema("vela/k8s", "k8s.#VolumeDevice")
"""The definition k8s.#VolumeDevice of vela/k8s."""


K8sVolumeHealthCondition: SchemaType = package_schema("vela/k8s", "k8s.#VolumeHealthCondition")
"""The definition k8s.#VolumeHealthCondition of vela/k8s."""


K8sVolumeHealthStatus: SchemaType = package_schema("vela/k8s", "k8s.#VolumeHealthStatus")
"""The definition k8s.#VolumeHealthStatus of vela/k8s."""


K8sVolumeMount: SchemaType = package_schema("vela/k8s", "k8s.#VolumeMount")
"""The definition k8s.#VolumeMount of vela/k8s."""


K8sVolumeMountStatus: SchemaType = package_schema("vela/k8s", "k8s.#VolumeMountStatus")
"""The definition k8s.#VolumeMountStatus of vela/k8s."""


K8sVolumeProjection: SchemaType = package_schema("vela/k8s", "k8s.#VolumeProjection")
"""The definition k8s.#VolumeProjection of vela/k8s."""


K8sVolumeResourceRequirements: SchemaType = package_schema("vela/k8s", "k8s.#VolumeResourceRequirements")
"""The definition k8s.#VolumeResourceRequirements of vela/k8s."""


K8sVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#VolumeSource")
"""The definition k8s.#VolumeSource of vela/k8s."""


K8sVolumeStatus: SchemaType = package_schema("vela/k8s", "k8s.#VolumeStatus")
"""The definition k8s.#VolumeStatus of vela/k8s."""


K8sVsphereVirtualDiskVolumeSource: SchemaType = package_schema("vela/k8s", "k8s.#VsphereVirtualDiskVolumeSource")
"""The definition k8s.#VsphereVirtualDiskVolumeSource of vela/k8s."""


K8sWeightedPodAffinityTerm: SchemaType = package_schema("vela/k8s", "k8s.#WeightedPodAffinityTerm")
"""The definition k8s.#WeightedPodAffinityTerm of vela/k8s."""


K8sWindowsSecurityContextOptions: SchemaType = package_schema("vela/k8s", "k8s.#WindowsSecurityContextOptions")
"""The definition k8s.#WindowsSecurityContextOptions of vela/k8s."""


K8sWorkloadPodGroupAllDisruptionMode: SchemaType = package_schema("vela/k8s", "k8s.#WorkloadPodGroupAllDisruptionMode")
"""The definition k8s.#WorkloadPodGroupAllDisruptionMode of vela/k8s."""


K8sWorkloadPodGroupBasicSchedulingPolicy: SchemaType = package_schema("vela/k8s", "k8s.#WorkloadPodGroupBasicSchedulingPolicy")
"""The definition k8s.#WorkloadPodGroupBasicSchedulingPolicy of vela/k8s."""


K8sWorkloadPodGroupDisruptionMode: SchemaType = package_schema("vela/k8s", "k8s.#WorkloadPodGroupDisruptionMode")
"""The definition k8s.#WorkloadPodGroupDisruptionMode of vela/k8s."""


K8sWorkloadPodGroupGangSchedulingPolicy: SchemaType = package_schema("vela/k8s", "k8s.#WorkloadPodGroupGangSchedulingPolicy")
"""The definition k8s.#WorkloadPodGroupGangSchedulingPolicy of vela/k8s."""


K8sWorkloadPodGroupResourceClaim: SchemaType = package_schema("vela/k8s", "k8s.#WorkloadPodGroupResourceClaim")
"""The definition k8s.#WorkloadPodGroupResourceClaim of vela/k8s."""


K8sWorkloadPodGroupSchedulingConstraints: SchemaType = package_schema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingConstraints")
"""The definition k8s.#WorkloadPodGroupSchedulingConstraints of vela/k8s."""


K8sWorkloadPodGroupSchedulingPolicy: SchemaType = package_schema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingPolicy")
"""The definition k8s.#WorkloadPodGroupSchedulingPolicy of vela/k8s."""


K8sWorkloadPodGroupSingleDisruptionMode: SchemaType = package_schema("vela/k8s", "k8s.#WorkloadPodGroupSingleDisruptionMode")
"""The definition k8s.#WorkloadPodGroupSingleDisruptionMode of vela/k8s."""


VelaconfigObjectRef: SchemaType = package_schema("vela/velaconfig", "velaconfig.#ObjectRef")
"""The definition velaconfig.#ObjectRef of vela/velaconfig."""
