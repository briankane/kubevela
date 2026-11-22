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
class BuiltinDoVarParams:
    """BuiltinDoVarParams is what BuiltinDoVar takes."""

    method: Optional[Val[str]] = None
    path: Optional[Val[str]] = None
    value: Optional[Val[Any]] = None


class BuiltinDoVarParamsRef(Ref["BuiltinDoVarParams"]):
    """Reads a BuiltinDoVarParams through its fields."""

    @property
    def method(self) -> Ref[str]:
        return Ref(self._child("method"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def value(self) -> Ref[Any]:
        return Ref(self._child("value"))


@dataclass
class BuiltinDoVarReturns:
    """BuiltinDoVarReturns is what BuiltinDoVar returns."""

    value: Optional[Val[Any]] = None


class BuiltinDoVarReturnsRef(Ref["BuiltinDoVarReturns"]):
    """Reads a BuiltinDoVarReturns through its fields."""

    @property
    def value(self) -> Ref[Any]:
        return Ref(self._child("value"))


BuiltinDoVar: Action[BuiltinDoVarParams, BuiltinDoVarReturnsRef] = Action("vela/builtin", "builtin.#DoVar", BuiltinDoVarReturnsRef)
"""The action builtin.#DoVar of vela/builtin."""


@dataclass
class BuiltinConditionalWaitParams:
    """BuiltinConditionalWaitParams is what BuiltinConditionalWait takes."""

    continue_: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None


class BuiltinConditionalWaitParamsRef(Ref["BuiltinConditionalWaitParams"]):
    """Reads a BuiltinConditionalWaitParams through its fields."""

    @property
    def continue_(self) -> Ref[bool]:
        return Ref(self._child("continue"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class BuiltinConditionalWaitReturns:
    """BuiltinConditionalWaitReturns is what BuiltinConditionalWait returns."""

    pass


class BuiltinConditionalWaitReturnsRef(Ref["BuiltinConditionalWaitReturns"]):
    """Reads a BuiltinConditionalWaitReturns through its fields."""

    pass


BuiltinConditionalWait: Action[BuiltinConditionalWaitParams, BuiltinConditionalWaitReturnsRef] = Action("vela/builtin", "builtin.#ConditionalWait", BuiltinConditionalWaitReturnsRef)
"""The action builtin.#ConditionalWait of vela/builtin."""


@dataclass
class BuiltinSuspendParams:
    """BuiltinSuspendParams is what BuiltinSuspend takes."""

    duration: Optional[Val[str]] = None
    message: Optional[Val[str]] = None


class BuiltinSuspendParamsRef(Ref["BuiltinSuspendParams"]):
    """Reads a BuiltinSuspendParams through its fields."""

    @property
    def duration(self) -> Ref[str]:
        return Ref(self._child("duration"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class BuiltinSuspendReturns:
    """BuiltinSuspendReturns is what BuiltinSuspend returns."""

    pass


class BuiltinSuspendReturnsRef(Ref["BuiltinSuspendReturns"]):
    """Reads a BuiltinSuspendReturns through its fields."""

    pass


BuiltinSuspend: Action[BuiltinSuspendParams, BuiltinSuspendReturnsRef] = Action("vela/builtin", "builtin.#Suspend", BuiltinSuspendReturnsRef)
"""The action builtin.#Suspend of vela/builtin."""


@dataclass
class BuiltinBreakParams:
    """BuiltinBreakParams is what BuiltinBreak takes."""

    message: Optional[Val[str]] = None


class BuiltinBreakParamsRef(Ref["BuiltinBreakParams"]):
    """Reads a BuiltinBreakParams through its fields."""

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class BuiltinBreakReturns:
    """BuiltinBreakReturns is what BuiltinBreak returns."""

    pass


class BuiltinBreakReturnsRef(Ref["BuiltinBreakReturns"]):
    """Reads a BuiltinBreakReturns through its fields."""

    pass


BuiltinBreak: Action[BuiltinBreakParams, BuiltinBreakReturnsRef] = Action("vela/builtin", "builtin.#Break", BuiltinBreakReturnsRef)
"""The action builtin.#Break of vela/builtin."""


@dataclass
class BuiltinFailParams:
    """BuiltinFailParams is what BuiltinFail takes."""

    message: Optional[Val[str]] = None


class BuiltinFailParamsRef(Ref["BuiltinFailParams"]):
    """Reads a BuiltinFailParams through its fields."""

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class BuiltinFailReturns:
    """BuiltinFailReturns is what BuiltinFail returns."""

    pass


class BuiltinFailReturnsRef(Ref["BuiltinFailReturns"]):
    """Reads a BuiltinFailReturns through its fields."""

    pass


BuiltinFail: Action[BuiltinFailParams, BuiltinFailReturnsRef] = Action("vela/builtin", "builtin.#Fail", BuiltinFailReturnsRef)
"""The action builtin.#Fail of vela/builtin."""


@dataclass
class BuiltinMessageParams:
    """BuiltinMessageParams is what BuiltinMessage takes."""

    message: Optional[Val[str]] = None


class BuiltinMessageParamsRef(Ref["BuiltinMessageParams"]):
    """Reads a BuiltinMessageParams through its fields."""

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class BuiltinMessageReturns:
    """BuiltinMessageReturns is what BuiltinMessage returns."""

    pass


class BuiltinMessageReturnsRef(Ref["BuiltinMessageReturns"]):
    """Reads a BuiltinMessageReturns through its fields."""

    pass


BuiltinMessage: Action[BuiltinMessageParams, BuiltinMessageReturnsRef] = Action("vela/builtin", "builtin.#Message", BuiltinMessageReturnsRef)
"""The action builtin.#Message of vela/builtin."""


@dataclass
class ConfigCreateConfigParams:
    """ConfigCreateConfigParams is what ConfigCreateConfig takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    template: Optional[Val[str]] = None
    config: Optional[Val[Mapping[str, Val[Any]]]] = None


class ConfigCreateConfigParamsRef(Ref["ConfigCreateConfigParams"]):
    """Reads a ConfigCreateConfigParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def template(self) -> Ref[str]:
        return Ref(self._child("template"))

    @property
    def config(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("config"))


@dataclass
class ConfigCreateConfigReturns:
    """ConfigCreateConfigReturns is what ConfigCreateConfig returns."""

    pass


class ConfigCreateConfigReturnsRef(Ref["ConfigCreateConfigReturns"]):
    """Reads a ConfigCreateConfigReturns through its fields."""

    pass


ConfigCreateConfig: Action[ConfigCreateConfigParams, ConfigCreateConfigReturnsRef] = Action("vela/config", "config.#CreateConfig", ConfigCreateConfigReturnsRef)
"""The action config.#CreateConfig of vela/config."""


@dataclass
class ConfigDeleteConfigParams:
    """ConfigDeleteConfigParams is what ConfigDeleteConfig takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class ConfigDeleteConfigParamsRef(Ref["ConfigDeleteConfigParams"]):
    """Reads a ConfigDeleteConfigParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class ConfigDeleteConfigReturns:
    """ConfigDeleteConfigReturns is what ConfigDeleteConfig returns."""

    pass


class ConfigDeleteConfigReturnsRef(Ref["ConfigDeleteConfigReturns"]):
    """Reads a ConfigDeleteConfigReturns through its fields."""

    pass


ConfigDeleteConfig: Action[ConfigDeleteConfigParams, ConfigDeleteConfigReturnsRef] = Action("vela/config", "config.#DeleteConfig", ConfigDeleteConfigReturnsRef)
"""The action config.#DeleteConfig of vela/config."""


@dataclass
class ConfigReadConfigParams:
    """ConfigReadConfigParams is what ConfigReadConfig takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class ConfigReadConfigParamsRef(Ref["ConfigReadConfigParams"]):
    """Reads a ConfigReadConfigParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class ConfigReadConfigReturns:
    """ConfigReadConfigReturns is what ConfigReadConfig returns."""

    config: Optional[Val[Mapping[str, Val[Any]]]] = None


class ConfigReadConfigReturnsRef(Ref["ConfigReadConfigReturns"]):
    """Reads a ConfigReadConfigReturns through its fields."""

    @property
    def config(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("config"))


ConfigReadConfig: Action[ConfigReadConfigParams, ConfigReadConfigReturnsRef] = Action("vela/config", "config.#ReadConfig", ConfigReadConfigReturnsRef)
"""The action config.#ReadConfig of vela/config."""


@dataclass
class ConfigListConfigParams:
    """ConfigListConfigParams is what ConfigListConfig takes."""

    template: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class ConfigListConfigParamsRef(Ref["ConfigListConfigParams"]):
    """Reads a ConfigListConfigParams through its fields."""

    @property
    def template(self) -> Ref[str]:
        return Ref(self._child("template"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class ConfigListConfigReturns:
    """ConfigListConfigReturns is what ConfigListConfig returns."""

    configs: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None


class ConfigListConfigReturnsRef(Ref["ConfigListConfigReturns"]):
    """Reads a ConfigListConfigReturns through its fields."""

    @property
    def configs(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("configs"))


ConfigListConfig: Action[ConfigListConfigParams, ConfigListConfigReturnsRef] = Action("vela/config", "config.#ListConfig", ConfigListConfigReturnsRef)
"""The action config.#ListConfig of vela/config."""


@dataclass
class EmailSendEmailParamsFrom:
    address: Optional[Val[str]] = None
    alias: Optional[Val[str]] = None
    password: Optional[Val[str]] = None
    host: Optional[Val[str]] = None
    port: Optional[Val[int]] = None


class EmailSendEmailParamsFromRef(Ref["EmailSendEmailParamsFrom"]):
    """Reads a EmailSendEmailParamsFrom through its fields."""

    @property
    def address(self) -> Ref[str]:
        return Ref(self._child("address"))

    @property
    def alias(self) -> Ref[str]:
        return Ref(self._child("alias"))

    @property
    def password(self) -> Ref[str]:
        return Ref(self._child("password"))

    @property
    def host(self) -> Ref[str]:
        return Ref(self._child("host"))

    @property
    def port(self) -> Ref[int]:
        return Ref(self._child("port"))


@dataclass
class EmailSendEmailParamsContent:
    subject: Optional[Val[str]] = None
    body: Optional[Val[str]] = None


class EmailSendEmailParamsContentRef(Ref["EmailSendEmailParamsContent"]):
    """Reads a EmailSendEmailParamsContent through its fields."""

    @property
    def subject(self) -> Ref[str]:
        return Ref(self._child("subject"))

    @property
    def body(self) -> Ref[str]:
        return Ref(self._child("body"))


@dataclass
class EmailSendEmailParams:
    """EmailSendEmailParams is what EmailSendEmail takes."""

    from_: Optional[Val[EmailSendEmailParamsFrom]] = None
    to: Optional[Val[Sequence[Val[str]]]] = None
    content: Optional[Val[EmailSendEmailParamsContent]] = None


class EmailSendEmailParamsRef(Ref["EmailSendEmailParams"]):
    """Reads a EmailSendEmailParams through its fields."""

    @property
    def from_(self) -> EmailSendEmailParamsFromRef:
        return EmailSendEmailParamsFromRef(self._child("from"))

    @property
    def to(self) -> Ref[Sequence[str]]:
        return Ref(self._child("to"))

    @property
    def content(self) -> EmailSendEmailParamsContentRef:
        return EmailSendEmailParamsContentRef(self._child("content"))


@dataclass
class EmailSendEmailReturns:
    """EmailSendEmailReturns is what EmailSendEmail returns."""

    pass


class EmailSendEmailReturnsRef(Ref["EmailSendEmailReturns"]):
    """Reads a EmailSendEmailReturns through its fields."""

    pass


EmailSendEmail: Action[EmailSendEmailParams, EmailSendEmailReturnsRef] = Action("vela/email", "email.#SendEmail", EmailSendEmailReturnsRef)
"""The action email.#SendEmail of vela/email."""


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
class HttpHTTPDoParamsRequestRatelimiter:
    limit: Optional[Val[int]] = None
    period: Optional[Val[str]] = None


class HttpHTTPDoParamsRequestRatelimiterRef(Ref["HttpHTTPDoParamsRequestRatelimiter"]):
    """Reads a HttpHTTPDoParamsRequestRatelimiter through its fields."""

    @property
    def limit(self) -> Ref[int]:
        return Ref(self._child("limit"))

    @property
    def period(self) -> Ref[str]:
        return Ref(self._child("period"))


@dataclass
class HttpHTTPDoParamsRequestHeadersFromSecret:
    header: Optional[Val[str]] = None
    secret: Optional[Val[str]] = None
    key: Optional[Val[str]] = None


class HttpHTTPDoParamsRequestHeadersFromSecretRef(Ref["HttpHTTPDoParamsRequestHeadersFromSecret"]):
    """Reads a HttpHTTPDoParamsRequestHeadersFromSecret through its fields."""

    @property
    def header(self) -> Ref[str]:
        return Ref(self._child("header"))

    @property
    def secret(self) -> Ref[str]:
        return Ref(self._child("secret"))

    @property
    def key(self) -> Ref[str]:
        return Ref(self._child("key"))


@dataclass
class HttpHTTPDoParamsRequest:
    timeout: Optional[Val[str]] = None
    body: Optional[Val[str]] = None
    header: Optional[Val[Mapping[str, Val[str]]]] = None
    trailer: Optional[Val[Mapping[str, Val[str]]]] = None
    ratelimiter: Optional[Val[HttpHTTPDoParamsRequestRatelimiter]] = None
    headersFromSecret: Optional[Val[Sequence[Val[HttpHTTPDoParamsRequestHeadersFromSecret]]]] = None


class HttpHTTPDoParamsRequestRef(Ref["HttpHTTPDoParamsRequest"]):
    """Reads a HttpHTTPDoParamsRequest through its fields."""

    @property
    def timeout(self) -> Ref[str]:
        return Ref(self._child("timeout"))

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
    def ratelimiter(self) -> HttpHTTPDoParamsRequestRatelimiterRef:
        return HttpHTTPDoParamsRequestRatelimiterRef(self._child("ratelimiter"))

    @property
    def headersFromSecret(self) -> Ref[Sequence[HttpHTTPDoParamsRequestHeadersFromSecret]]:
        return Ref(self._child("headersFromSecret"))


@dataclass
class HttpHTTPDoParamsTls_config:
    secret: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class HttpHTTPDoParamsTls_configRef(Ref["HttpHTTPDoParamsTls_config"]):
    """Reads a HttpHTTPDoParamsTls_config through its fields."""

    @property
    def secret(self) -> Ref[str]:
        return Ref(self._child("secret"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class HttpHTTPDoParams:
    """HttpHTTPDoParams is what HttpHTTPDo takes."""

    method: Optional[Val[str]] = None
    url: Optional[Val[str]] = None
    request: Optional[Val[HttpHTTPDoParamsRequest]] = None
    tls_config: Optional[Val[HttpHTTPDoParamsTls_config]] = None


class HttpHTTPDoParamsRef(Ref["HttpHTTPDoParams"]):
    """Reads a HttpHTTPDoParams through its fields."""

    @property
    def method(self) -> Ref[str]:
        return Ref(self._child("method"))

    @property
    def url(self) -> Ref[str]:
        return Ref(self._child("url"))

    @property
    def request(self) -> HttpHTTPDoParamsRequestRef:
        return HttpHTTPDoParamsRequestRef(self._child("request"))

    @property
    def tls_config(self) -> HttpHTTPDoParamsTls_configRef:
        return HttpHTTPDoParamsTls_configRef(self._child("tls_config"))


@dataclass
class HttpHTTPDoReturns:
    """HttpHTTPDoReturns is what HttpHTTPDo returns."""

    body: Optional[Val[str]] = None
    header: Optional[Val[Mapping[str, Val[Sequence[str]]]]] = None
    trailer: Optional[Val[Mapping[str, Val[Sequence[str]]]]] = None
    statusCode: Optional[Val[int]] = None


class HttpHTTPDoReturnsRef(Ref["HttpHTTPDoReturns"]):
    """Reads a HttpHTTPDoReturns through its fields."""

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


HttpHTTPDo: Action[HttpHTTPDoParams, HttpHTTPDoReturnsRef] = Action("vela/http", "http.#HTTPDo", HttpHTTPDoReturnsRef)
"""The action http.#HTTPDo of vela/http."""


@dataclass
class KubeApplyParams:
    """KubeApplyParams is what KubeApply takes."""

    cluster: Optional[Val[str]] = None
    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    patch: Optional[Val[Mapping[str, Val[Any]]]] = None


class KubeApplyParamsRef(Ref["KubeApplyParams"]):
    """Reads a KubeApplyParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def patch(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("patch"))


@dataclass
class KubeApplyReturns:
    """KubeApplyReturns is what KubeApply returns."""

    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    err: Optional[Val[str]] = None


class KubeApplyReturnsRef(Ref["KubeApplyReturns"]):
    """Reads a KubeApplyReturns through its fields."""

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


KubeApply: Action[KubeApplyParams, KubeApplyReturnsRef] = Action("vela/kube", "kube.#Apply", KubeApplyReturnsRef)
"""The action kube.#Apply of vela/kube."""


@dataclass
class KubePatchParams:
    """KubePatchParams is what KubePatch takes."""

    cluster: Optional[Val[str]] = None
    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    patch: Optional[Val[Mapping[str, Val[Any]]]] = None


class KubePatchParamsRef(Ref["KubePatchParams"]):
    """Reads a KubePatchParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def patch(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("patch"))


@dataclass
class KubePatchReturns:
    """KubePatchReturns is what KubePatch returns."""

    result: Optional[Val[Mapping[str, Val[Any]]]] = None


class KubePatchReturnsRef(Ref["KubePatchReturns"]):
    """Reads a KubePatchReturns through its fields."""

    @property
    def result(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("result"))


KubePatch: Action[KubePatchParams, KubePatchReturnsRef] = Action("vela/kube", "kube.#Patch", KubePatchReturnsRef)
"""The action kube.#Patch of vela/kube."""


@dataclass
class KubeApplyInParallelParams:
    """KubeApplyInParallelParams is what KubeApplyInParallel takes."""

    cluster: Optional[Val[str]] = None
    value: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None


class KubeApplyInParallelParamsRef(Ref["KubeApplyInParallelParams"]):
    """Reads a KubeApplyInParallelParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def value(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("value"))


@dataclass
class KubeApplyInParallelReturns:
    """KubeApplyInParallelReturns is what KubeApplyInParallel returns."""

    value: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None


class KubeApplyInParallelReturnsRef(Ref["KubeApplyInParallelReturns"]):
    """Reads a KubeApplyInParallelReturns through its fields."""

    @property
    def value(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("value"))


KubeApplyInParallel: Action[KubeApplyInParallelParams, KubeApplyInParallelReturnsRef] = Action("vela/kube", "kube.#ApplyInParallel", KubeApplyInParallelReturnsRef)
"""The action kube.#ApplyInParallel of vela/kube."""


@dataclass
class KubeReadParams:
    """KubeReadParams is what KubeRead takes."""

    cluster: Optional[Val[str]] = None
    value: Optional[Val[Mapping[str, Val[Any]]]] = None


class KubeReadParamsRef(Ref["KubeReadParams"]):
    """Reads a KubeReadParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))


@dataclass
class KubeReadReturns:
    """KubeReadReturns is what KubeRead returns."""

    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    err: Optional[Val[str]] = None


class KubeReadReturnsRef(Ref["KubeReadReturns"]):
    """Reads a KubeReadReturns through its fields."""

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


KubeRead: Action[KubeReadParams, KubeReadReturnsRef] = Action("vela/kube", "kube.#Read", KubeReadReturnsRef)
"""The action kube.#Read of vela/kube."""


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

    values: Optional[Val[Mapping[str, Val[Any]]]] = None
    err: Optional[Val[str]] = None


class KubeListReturnsRef(Ref["KubeListReturns"]):
    """Reads a KubeListReturns through its fields."""

    @property
    def values(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("values"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


KubeList: Action[KubeListParams, KubeListReturnsRef] = Action("vela/kube", "kube.#List", KubeListReturnsRef)
"""The action kube.#List of vela/kube."""


@dataclass
class KubeDeleteParamsValueMetadata:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class KubeDeleteParamsValueMetadataRef(Ref["KubeDeleteParamsValueMetadata"]):
    """Reads a KubeDeleteParamsValueMetadata through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class KubeDeleteParamsValue:
    apiVersion: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    metadata: Optional[Val[KubeDeleteParamsValueMetadata]] = None


class KubeDeleteParamsValueRef(Ref["KubeDeleteParamsValue"]):
    """Reads a KubeDeleteParamsValue through its fields."""

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def metadata(self) -> KubeDeleteParamsValueMetadataRef:
        return KubeDeleteParamsValueMetadataRef(self._child("metadata"))


@dataclass
class KubeDeleteParamsFilter:
    namespace: Optional[Val[str]] = None
    matchingLabels: Optional[Val[Mapping[str, Val[Any]]]] = None


class KubeDeleteParamsFilterRef(Ref["KubeDeleteParamsFilter"]):
    """Reads a KubeDeleteParamsFilter through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def matchingLabels(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("matchingLabels"))


@dataclass
class KubeDeleteParams:
    """KubeDeleteParams is what KubeDelete takes."""

    cluster: Optional[Val[str]] = None
    value: Optional[Val[KubeDeleteParamsValue]] = None
    filter: Optional[Val[KubeDeleteParamsFilter]] = None


class KubeDeleteParamsRef(Ref["KubeDeleteParams"]):
    """Reads a KubeDeleteParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def value(self) -> KubeDeleteParamsValueRef:
        return KubeDeleteParamsValueRef(self._child("value"))

    @property
    def filter(self) -> KubeDeleteParamsFilterRef:
        return KubeDeleteParamsFilterRef(self._child("filter"))


@dataclass
class KubeDeleteReturns:
    """KubeDeleteReturns is what KubeDelete returns."""

    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    err: Optional[Val[str]] = None


class KubeDeleteReturnsRef(Ref["KubeDeleteReturns"]):
    """Reads a KubeDeleteReturns through its fields."""

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


KubeDelete: Action[KubeDeleteParams, KubeDeleteReturnsRef] = Action("vela/kube", "kube.#Delete", KubeDeleteReturnsRef)
"""The action kube.#Delete of vela/kube."""


@dataclass
class MetricsPromCheckParams:
    """MetricsPromCheckParams is what MetricsPromCheck takes."""

    query: Optional[Val[str]] = None
    metricEndpoint: Optional[Val[str]] = None
    condition: Optional[Val[str]] = None
    failDuration: Optional[Val[str]] = None
    duration: Optional[Val[str]] = None


class MetricsPromCheckParamsRef(Ref["MetricsPromCheckParams"]):
    """Reads a MetricsPromCheckParams through its fields."""

    @property
    def query(self) -> Ref[str]:
        return Ref(self._child("query"))

    @property
    def metricEndpoint(self) -> Ref[str]:
        return Ref(self._child("metricEndpoint"))

    @property
    def condition(self) -> Ref[str]:
        return Ref(self._child("condition"))

    @property
    def failDuration(self) -> Ref[str]:
        return Ref(self._child("failDuration"))

    @property
    def duration(self) -> Ref[str]:
        return Ref(self._child("duration"))


@dataclass
class MetricsPromCheckReturns:
    """MetricsPromCheckReturns is what MetricsPromCheck returns."""

    message: Optional[Val[str]] = None
    failed: Optional[Val[bool]] = None
    result: Optional[Val[bool]] = None


class MetricsPromCheckReturnsRef(Ref["MetricsPromCheckReturns"]):
    """Reads a MetricsPromCheckReturns through its fields."""

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))

    @property
    def failed(self) -> Ref[bool]:
        return Ref(self._child("failed"))

    @property
    def result(self) -> Ref[bool]:
        return Ref(self._child("result"))


MetricsPromCheck: Action[MetricsPromCheckParams, MetricsPromCheckReturnsRef] = Action("vela/metrics", "metrics.#PromCheck", MetricsPromCheckReturnsRef)
"""The action metrics.#PromCheck of vela/metrics."""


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
class MulticlusterListClustersParams:
    """MulticlusterListClustersParams is what MulticlusterListClusters takes."""

    pass


class MulticlusterListClustersParamsRef(Ref["MulticlusterListClustersParams"]):
    """Reads a MulticlusterListClustersParams through its fields."""

    pass


@dataclass
class MulticlusterListClustersReturnsOutputs:
    clusters: Optional[Val[Sequence[Val[str]]]] = None


class MulticlusterListClustersReturnsOutputsRef(Ref["MulticlusterListClustersReturnsOutputs"]):
    """Reads a MulticlusterListClustersReturnsOutputs through its fields."""

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))


@dataclass
class MulticlusterListClustersReturns:
    """MulticlusterListClustersReturns is what MulticlusterListClusters returns."""

    outputs: Optional[Val[MulticlusterListClustersReturnsOutputs]] = None


class MulticlusterListClustersReturnsRef(Ref["MulticlusterListClustersReturns"]):
    """Reads a MulticlusterListClustersReturns through its fields."""

    @property
    def outputs(self) -> MulticlusterListClustersReturnsOutputsRef:
        return MulticlusterListClustersReturnsOutputsRef(self._child("outputs"))


MulticlusterListClusters: Action[MulticlusterListClustersParams, MulticlusterListClustersReturnsRef] = Action("vela/multicluster", "multicluster.#ListClusters", MulticlusterListClustersReturnsRef)
"""The action multicluster.#ListClusters of vela/multicluster."""


@dataclass
class MulticlusterGetPlacementsFromTopologyPoliciesParams:
    """MulticlusterGetPlacementsFromTopologyPoliciesParams is what MulticlusterGetPlacementsFromTopologyPolicies takes."""

    policies: Optional[Val[Sequence[Val[str]]]] = None


class MulticlusterGetPlacementsFromTopologyPoliciesParamsRef(Ref["MulticlusterGetPlacementsFromTopologyPoliciesParams"]):
    """Reads a MulticlusterGetPlacementsFromTopologyPoliciesParams through its fields."""

    @property
    def policies(self) -> Ref[Sequence[str]]:
        return Ref(self._child("policies"))


@dataclass
class MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements:
    cluster: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef(Ref["MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements"]):
    """Reads a MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class MulticlusterGetPlacementsFromTopologyPoliciesReturns:
    """MulticlusterGetPlacementsFromTopologyPoliciesReturns is what MulticlusterGetPlacementsFromTopologyPolicies returns."""

    placements: Optional[Val[Sequence[Val[MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements]]]] = None


class MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef(Ref["MulticlusterGetPlacementsFromTopologyPoliciesReturns"]):
    """Reads a MulticlusterGetPlacementsFromTopologyPoliciesReturns through its fields."""

    @property
    def placements(self) -> Ref[Sequence[MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements]]:
        return Ref(self._child("placements"))


MulticlusterGetPlacementsFromTopologyPolicies: Action[MulticlusterGetPlacementsFromTopologyPoliciesParams, MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef] = Action("vela/multicluster", "multicluster.#GetPlacementsFromTopologyPolicies", MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef)
"""The action multicluster.#GetPlacementsFromTopologyPolicies of vela/multicluster."""


@dataclass
class MulticlusterDeployParams:
    """MulticlusterDeployParams is what MulticlusterDeploy takes."""

    policies: Optional[Val[Sequence[Val[str]]]] = None
    parallelism: Optional[Val[int]] = None
    ignoreTerraformComponent: Optional[Val[bool]] = None
    inlinePolicies: Optional[Val[Any]] = None


class MulticlusterDeployParamsRef(Ref["MulticlusterDeployParams"]):
    """Reads a MulticlusterDeployParams through its fields."""

    @property
    def policies(self) -> Ref[Sequence[str]]:
        return Ref(self._child("policies"))

    @property
    def parallelism(self) -> Ref[int]:
        return Ref(self._child("parallelism"))

    @property
    def ignoreTerraformComponent(self) -> Ref[bool]:
        return Ref(self._child("ignoreTerraformComponent"))

    @property
    def inlinePolicies(self) -> Ref[Any]:
        return Ref(self._child("inlinePolicies"))


@dataclass
class MulticlusterDeployReturns:
    """MulticlusterDeployReturns is what MulticlusterDeploy returns."""

    pass


class MulticlusterDeployReturnsRef(Ref["MulticlusterDeployReturns"]):
    """Reads a MulticlusterDeployReturns through its fields."""

    pass


MulticlusterDeploy: Action[MulticlusterDeployParams, MulticlusterDeployReturnsRef] = Action("vela/multicluster", "multicluster.#Deploy", MulticlusterDeployReturnsRef)
"""The action multicluster.#Deploy of vela/multicluster."""


@dataclass
class OamApplyComponentParams:
    """OamApplyComponentParams is what OamApplyComponent takes."""

    cluster: Optional[Val[str]] = None
    env: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    waitHealthy: Optional[Val[bool]] = None
    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    patch: Optional[Val[Mapping[str, Val[Any]]]] = None


class OamApplyComponentParamsRef(Ref["OamApplyComponentParams"]):
    """Reads a OamApplyComponentParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def env(self) -> Ref[str]:
        return Ref(self._child("env"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def waitHealthy(self) -> Ref[bool]:
        return Ref(self._child("waitHealthy"))

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def patch(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("patch"))


@dataclass
class OamApplyComponentReturns:
    """OamApplyComponentReturns is what OamApplyComponent returns."""

    output: Optional[Val[Mapping[str, Val[Any]]]] = None
    outputs: Optional[Val[Mapping[str, Val[Any]]]] = None


class OamApplyComponentReturnsRef(Ref["OamApplyComponentReturns"]):
    """Reads a OamApplyComponentReturns through its fields."""

    @property
    def output(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("output"))

    @property
    def outputs(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("outputs"))


OamApplyComponent: Action[OamApplyComponentParams, OamApplyComponentReturnsRef] = Action("vela/oam", "oam.#ApplyComponent", OamApplyComponentReturnsRef)
"""The action oam.#ApplyComponent of vela/oam."""


@dataclass
class OamRenderComponentParams:
    """OamRenderComponentParams is what OamRenderComponent takes."""

    cluster: Optional[Val[str]] = None
    env: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    patch: Optional[Val[Mapping[str, Val[Any]]]] = None


class OamRenderComponentParamsRef(Ref["OamRenderComponentParams"]):
    """Reads a OamRenderComponentParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def env(self) -> Ref[str]:
        return Ref(self._child("env"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def patch(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("patch"))


@dataclass
class OamRenderComponentReturns:
    """OamRenderComponentReturns is what OamRenderComponent returns."""

    output: Optional[Val[Mapping[str, Val[Any]]]] = None
    outputs: Optional[Val[Mapping[str, Val[Any]]]] = None


class OamRenderComponentReturnsRef(Ref["OamRenderComponentReturns"]):
    """Reads a OamRenderComponentReturns through its fields."""

    @property
    def output(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("output"))

    @property
    def outputs(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("outputs"))


OamRenderComponent: Action[OamRenderComponentParams, OamRenderComponentReturnsRef] = Action("vela/oam", "oam.#RenderComponent", OamRenderComponentReturnsRef)
"""The action oam.#RenderComponent of vela/oam."""


@dataclass
class OamLoadComponetsParams:
    """OamLoadComponetsParams is what OamLoadComponets takes."""

    app: Optional[Val[str]] = None


class OamLoadComponetsParamsRef(Ref["OamLoadComponetsParams"]):
    """Reads a OamLoadComponetsParams through its fields."""

    @property
    def app(self) -> Ref[str]:
        return Ref(self._child("app"))


@dataclass
class OamLoadComponetsReturns:
    """OamLoadComponetsReturns is what OamLoadComponets returns."""

    value: Optional[Val[Mapping[str, Val[Any]]]] = None


class OamLoadComponetsReturnsRef(Ref["OamLoadComponetsReturns"]):
    """Reads a OamLoadComponetsReturns through its fields."""

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))


OamLoadComponets: Action[OamLoadComponetsParams, OamLoadComponetsReturnsRef] = Action("vela/oam", "oam.#LoadComponets", OamLoadComponetsReturnsRef)
"""The action oam.#LoadComponets of vela/oam."""


@dataclass
class OamLoadPoliciesParams:
    """OamLoadPoliciesParams is what OamLoadPolicies takes."""

    app: Optional[Val[str]] = None


class OamLoadPoliciesParamsRef(Ref["OamLoadPoliciesParams"]):
    """Reads a OamLoadPoliciesParams through its fields."""

    @property
    def app(self) -> Ref[str]:
        return Ref(self._child("app"))


@dataclass
class OamLoadPoliciesReturns:
    """OamLoadPoliciesReturns is what OamLoadPolicies returns."""

    value: Optional[Val[Mapping[str, Val[Any]]]] = None


class OamLoadPoliciesReturnsRef(Ref["OamLoadPoliciesReturns"]):
    """Reads a OamLoadPoliciesReturns through its fields."""

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))


OamLoadPolicies: Action[OamLoadPoliciesParams, OamLoadPoliciesReturnsRef] = Action("vela/oam", "oam.#LoadPolicies", OamLoadPoliciesReturnsRef)
"""The action oam.#LoadPolicies of vela/oam."""


@dataclass
class OamLoadComponetsInOrderParams:
    """OamLoadComponetsInOrderParams is what OamLoadComponetsInOrder takes."""

    app: Optional[Val[str]] = None


class OamLoadComponetsInOrderParamsRef(Ref["OamLoadComponetsInOrderParams"]):
    """Reads a OamLoadComponetsInOrderParams through its fields."""

    @property
    def app(self) -> Ref[str]:
        return Ref(self._child("app"))


@dataclass
class OamLoadComponetsInOrderReturns:
    """OamLoadComponetsInOrderReturns is what OamLoadComponetsInOrder returns."""

    value: Optional[Val[Sequence[Val[Any]]]] = None


class OamLoadComponetsInOrderReturnsRef(Ref["OamLoadComponetsInOrderReturns"]):
    """Reads a OamLoadComponetsInOrderReturns through its fields."""

    @property
    def value(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("value"))


OamLoadComponetsInOrder: Action[OamLoadComponetsInOrderParams, OamLoadComponetsInOrderReturnsRef] = Action("vela/oam", "oam.#LoadComponetsInOrder", OamLoadComponetsInOrderReturnsRef)
"""The action oam.#LoadComponetsInOrder of vela/oam."""


@dataclass
class OpListClustersParams:
    """OpListClustersParams is what OpListClusters takes."""

    pass


class OpListClustersParamsRef(Ref["OpListClustersParams"]):
    """Reads a OpListClustersParams through its fields."""

    pass


@dataclass
class OpListClustersReturns:
    """OpListClustersReturns is what OpListClusters returns."""

    pass


class OpListClustersReturnsRef(Ref["OpListClustersReturns"]):
    """Reads a OpListClustersReturns through its fields."""

    pass


OpListClusters: Action[OpListClustersParams, OpListClustersReturnsRef] = Action("vela/op", "op.#ListClusters", OpListClustersReturnsRef)
"""The action op.#ListClusters of vela/op."""


@dataclass
class OpGetPlacementsFromTopologyPoliciesParams:
    """OpGetPlacementsFromTopologyPoliciesParams is what OpGetPlacementsFromTopologyPolicies takes."""

    pass


class OpGetPlacementsFromTopologyPoliciesParamsRef(Ref["OpGetPlacementsFromTopologyPoliciesParams"]):
    """Reads a OpGetPlacementsFromTopologyPoliciesParams through its fields."""

    pass


@dataclass
class OpGetPlacementsFromTopologyPoliciesReturns:
    """OpGetPlacementsFromTopologyPoliciesReturns is what OpGetPlacementsFromTopologyPolicies returns."""

    pass


class OpGetPlacementsFromTopologyPoliciesReturnsRef(Ref["OpGetPlacementsFromTopologyPoliciesReturns"]):
    """Reads a OpGetPlacementsFromTopologyPoliciesReturns through its fields."""

    pass


OpGetPlacementsFromTopologyPolicies: Action[OpGetPlacementsFromTopologyPoliciesParams, OpGetPlacementsFromTopologyPoliciesReturnsRef] = Action("vela/op", "op.#GetPlacementsFromTopologyPolicies", OpGetPlacementsFromTopologyPoliciesReturnsRef)
"""The action op.#GetPlacementsFromTopologyPolicies of vela/op."""


@dataclass
class OpDeployParams:
    """OpDeployParams is what OpDeploy takes."""

    pass


class OpDeployParamsRef(Ref["OpDeployParams"]):
    """Reads a OpDeployParams through its fields."""

    pass


@dataclass
class OpDeployReturns:
    """OpDeployReturns is what OpDeploy returns."""

    pass


class OpDeployReturnsRef(Ref["OpDeployReturns"]):
    """Reads a OpDeployReturns through its fields."""

    pass


OpDeploy: Action[OpDeployParams, OpDeployReturnsRef] = Action("vela/op", "op.#Deploy", OpDeployReturnsRef)
"""The action op.#Deploy of vela/op."""


@dataclass
class OpMakePlacementDecisionsParams:
    """OpMakePlacementDecisionsParams is what OpMakePlacementDecisions takes."""

    pass


class OpMakePlacementDecisionsParamsRef(Ref["OpMakePlacementDecisionsParams"]):
    """Reads a OpMakePlacementDecisionsParams through its fields."""

    pass


@dataclass
class OpMakePlacementDecisionsReturns:
    """OpMakePlacementDecisionsReturns is what OpMakePlacementDecisions returns."""

    pass


class OpMakePlacementDecisionsReturnsRef(Ref["OpMakePlacementDecisionsReturns"]):
    """Reads a OpMakePlacementDecisionsReturns through its fields."""

    pass


OpMakePlacementDecisions: Action[OpMakePlacementDecisionsParams, OpMakePlacementDecisionsReturnsRef] = Action("vela/op", "op.#MakePlacementDecisions", OpMakePlacementDecisionsReturnsRef)
"""The action op.#MakePlacementDecisions of vela/op."""


@dataclass
class OpPatchApplicationParams:
    """OpPatchApplicationParams is what OpPatchApplication takes."""

    pass


class OpPatchApplicationParamsRef(Ref["OpPatchApplicationParams"]):
    """Reads a OpPatchApplicationParams through its fields."""

    pass


@dataclass
class OpPatchApplicationReturns:
    """OpPatchApplicationReturns is what OpPatchApplication returns."""

    pass


class OpPatchApplicationReturnsRef(Ref["OpPatchApplicationReturns"]):
    """Reads a OpPatchApplicationReturns through its fields."""

    pass


OpPatchApplication: Action[OpPatchApplicationParams, OpPatchApplicationReturnsRef] = Action("vela/op", "op.#PatchApplication", OpPatchApplicationReturnsRef)
"""The action op.#PatchApplication of vela/op."""


@dataclass
class OpApplyComponentParams:
    """OpApplyComponentParams is what OpApplyComponent takes."""

    pass


class OpApplyComponentParamsRef(Ref["OpApplyComponentParams"]):
    """Reads a OpApplyComponentParams through its fields."""

    pass


@dataclass
class OpApplyComponentReturns:
    """OpApplyComponentReturns is what OpApplyComponent returns."""

    pass


class OpApplyComponentReturnsRef(Ref["OpApplyComponentReturns"]):
    """Reads a OpApplyComponentReturns through its fields."""

    pass


OpApplyComponent: Action[OpApplyComponentParams, OpApplyComponentReturnsRef] = Action("vela/op", "op.#ApplyComponent", OpApplyComponentReturnsRef)
"""The action op.#ApplyComponent of vela/op."""


@dataclass
class OpRenderComponentParams:
    """OpRenderComponentParams is what OpRenderComponent takes."""

    pass


class OpRenderComponentParamsRef(Ref["OpRenderComponentParams"]):
    """Reads a OpRenderComponentParams through its fields."""

    pass


@dataclass
class OpRenderComponentReturns:
    """OpRenderComponentReturns is what OpRenderComponent returns."""

    pass


class OpRenderComponentReturnsRef(Ref["OpRenderComponentReturns"]):
    """Reads a OpRenderComponentReturns through its fields."""

    pass


OpRenderComponent: Action[OpRenderComponentParams, OpRenderComponentReturnsRef] = Action("vela/op", "op.#RenderComponent", OpRenderComponentReturnsRef)
"""The action op.#RenderComponent of vela/op."""


@dataclass
class OpLoadComponetsParams:
    """OpLoadComponetsParams is what OpLoadComponets takes."""

    pass


class OpLoadComponetsParamsRef(Ref["OpLoadComponetsParams"]):
    """Reads a OpLoadComponetsParams through its fields."""

    pass


@dataclass
class OpLoadComponetsReturns:
    """OpLoadComponetsReturns is what OpLoadComponets returns."""

    pass


class OpLoadComponetsReturnsRef(Ref["OpLoadComponetsReturns"]):
    """Reads a OpLoadComponetsReturns through its fields."""

    pass


OpLoadComponets: Action[OpLoadComponetsParams, OpLoadComponetsReturnsRef] = Action("vela/op", "op.#LoadComponets", OpLoadComponetsReturnsRef)
"""The action op.#LoadComponets of vela/op."""


@dataclass
class OpLoadPoliciesParams:
    """OpLoadPoliciesParams is what OpLoadPolicies takes."""

    pass


class OpLoadPoliciesParamsRef(Ref["OpLoadPoliciesParams"]):
    """Reads a OpLoadPoliciesParams through its fields."""

    pass


@dataclass
class OpLoadPoliciesReturns:
    """OpLoadPoliciesReturns is what OpLoadPolicies returns."""

    pass


class OpLoadPoliciesReturnsRef(Ref["OpLoadPoliciesReturns"]):
    """Reads a OpLoadPoliciesReturns through its fields."""

    pass


OpLoadPolicies: Action[OpLoadPoliciesParams, OpLoadPoliciesReturnsRef] = Action("vela/op", "op.#LoadPolicies", OpLoadPoliciesReturnsRef)
"""The action op.#LoadPolicies of vela/op."""


@dataclass
class OpLoadComponetsInOrderParams:
    """OpLoadComponetsInOrderParams is what OpLoadComponetsInOrder takes."""

    pass


class OpLoadComponetsInOrderParamsRef(Ref["OpLoadComponetsInOrderParams"]):
    """Reads a OpLoadComponetsInOrderParams through its fields."""

    pass


@dataclass
class OpLoadComponetsInOrderReturns:
    """OpLoadComponetsInOrderReturns is what OpLoadComponetsInOrder returns."""

    pass


class OpLoadComponetsInOrderReturnsRef(Ref["OpLoadComponetsInOrderReturns"]):
    """Reads a OpLoadComponetsInOrderReturns through its fields."""

    pass


OpLoadComponetsInOrder: Action[OpLoadComponetsInOrderParams, OpLoadComponetsInOrderReturnsRef] = Action("vela/op", "op.#LoadComponetsInOrder", OpLoadComponetsInOrderReturnsRef)
"""The action op.#LoadComponetsInOrder of vela/op."""


@dataclass
class OpLoadTerraformComponentsParams:
    """OpLoadTerraformComponentsParams is what OpLoadTerraformComponents takes."""

    pass


class OpLoadTerraformComponentsParamsRef(Ref["OpLoadTerraformComponentsParams"]):
    """Reads a OpLoadTerraformComponentsParams through its fields."""

    pass


@dataclass
class OpLoadTerraformComponentsReturns:
    """OpLoadTerraformComponentsReturns is what OpLoadTerraformComponents returns."""

    pass


class OpLoadTerraformComponentsReturnsRef(Ref["OpLoadTerraformComponentsReturns"]):
    """Reads a OpLoadTerraformComponentsReturns through its fields."""

    pass


OpLoadTerraformComponents: Action[OpLoadTerraformComponentsParams, OpLoadTerraformComponentsReturnsRef] = Action("vela/op", "op.#LoadTerraformComponents", OpLoadTerraformComponentsReturnsRef)
"""The action op.#LoadTerraformComponents of vela/op."""


@dataclass
class OpGetConnectionStatusParams:
    """OpGetConnectionStatusParams is what OpGetConnectionStatus takes."""

    pass


class OpGetConnectionStatusParamsRef(Ref["OpGetConnectionStatusParams"]):
    """Reads a OpGetConnectionStatusParams through its fields."""

    pass


@dataclass
class OpGetConnectionStatusReturns:
    """OpGetConnectionStatusReturns is what OpGetConnectionStatus returns."""

    pass


class OpGetConnectionStatusReturnsRef(Ref["OpGetConnectionStatusReturns"]):
    """Reads a OpGetConnectionStatusReturns through its fields."""

    pass


OpGetConnectionStatus: Action[OpGetConnectionStatusParams, OpGetConnectionStatusReturnsRef] = Action("vela/op", "op.#GetConnectionStatus", OpGetConnectionStatusReturnsRef)
"""The action op.#GetConnectionStatus of vela/op."""


@dataclass
class OpCreateConfigParams:
    """OpCreateConfigParams is what OpCreateConfig takes."""

    pass


class OpCreateConfigParamsRef(Ref["OpCreateConfigParams"]):
    """Reads a OpCreateConfigParams through its fields."""

    pass


@dataclass
class OpCreateConfigReturns:
    """OpCreateConfigReturns is what OpCreateConfig returns."""

    pass


class OpCreateConfigReturnsRef(Ref["OpCreateConfigReturns"]):
    """Reads a OpCreateConfigReturns through its fields."""

    pass


OpCreateConfig: Action[OpCreateConfigParams, OpCreateConfigReturnsRef] = Action("vela/op", "op.#CreateConfig", OpCreateConfigReturnsRef)
"""The action op.#CreateConfig of vela/op."""


@dataclass
class OpDeleteConfigParams:
    """OpDeleteConfigParams is what OpDeleteConfig takes."""

    pass


class OpDeleteConfigParamsRef(Ref["OpDeleteConfigParams"]):
    """Reads a OpDeleteConfigParams through its fields."""

    pass


@dataclass
class OpDeleteConfigReturns:
    """OpDeleteConfigReturns is what OpDeleteConfig returns."""

    pass


class OpDeleteConfigReturnsRef(Ref["OpDeleteConfigReturns"]):
    """Reads a OpDeleteConfigReturns through its fields."""

    pass


OpDeleteConfig: Action[OpDeleteConfigParams, OpDeleteConfigReturnsRef] = Action("vela/op", "op.#DeleteConfig", OpDeleteConfigReturnsRef)
"""The action op.#DeleteConfig of vela/op."""


@dataclass
class OpReadConfigParams:
    """OpReadConfigParams is what OpReadConfig takes."""

    pass


class OpReadConfigParamsRef(Ref["OpReadConfigParams"]):
    """Reads a OpReadConfigParams through its fields."""

    pass


@dataclass
class OpReadConfigReturns:
    """OpReadConfigReturns is what OpReadConfig returns."""

    pass


class OpReadConfigReturnsRef(Ref["OpReadConfigReturns"]):
    """Reads a OpReadConfigReturns through its fields."""

    pass


OpReadConfig: Action[OpReadConfigParams, OpReadConfigReturnsRef] = Action("vela/op", "op.#ReadConfig", OpReadConfigReturnsRef)
"""The action op.#ReadConfig of vela/op."""


@dataclass
class OpListConfigParams:
    """OpListConfigParams is what OpListConfig takes."""

    pass


class OpListConfigParamsRef(Ref["OpListConfigParams"]):
    """Reads a OpListConfigParams through its fields."""

    pass


@dataclass
class OpListConfigReturns:
    """OpListConfigReturns is what OpListConfig returns."""

    pass


class OpListConfigReturnsRef(Ref["OpListConfigReturns"]):
    """Reads a OpListConfigReturns through its fields."""

    pass


OpListConfig: Action[OpListConfigParams, OpListConfigReturnsRef] = Action("vela/op", "op.#ListConfig", OpListConfigReturnsRef)
"""The action op.#ListConfig of vela/op."""


@dataclass
class OpSendEmailParams:
    """OpSendEmailParams is what OpSendEmail takes."""

    pass


class OpSendEmailParamsRef(Ref["OpSendEmailParams"]):
    """Reads a OpSendEmailParams through its fields."""

    pass


@dataclass
class OpSendEmailReturns:
    """OpSendEmailReturns is what OpSendEmail returns."""

    pass


class OpSendEmailReturnsRef(Ref["OpSendEmailReturns"]):
    """Reads a OpSendEmailReturns through its fields."""

    pass


OpSendEmail: Action[OpSendEmailParams, OpSendEmailReturnsRef] = Action("vela/op", "op.#SendEmail", OpSendEmailReturnsRef)
"""The action op.#SendEmail of vela/op."""


@dataclass
class OpHTTPDoParams:
    """OpHTTPDoParams is what OpHTTPDo takes."""

    pass


class OpHTTPDoParamsRef(Ref["OpHTTPDoParams"]):
    """Reads a OpHTTPDoParams through its fields."""

    pass


@dataclass
class OpHTTPDoReturns:
    """OpHTTPDoReturns is what OpHTTPDo returns."""

    pass


class OpHTTPDoReturnsRef(Ref["OpHTTPDoReturns"]):
    """Reads a OpHTTPDoReturns through its fields."""

    pass


OpHTTPDo: Action[OpHTTPDoParams, OpHTTPDoReturnsRef] = Action("vela/op", "op.#HTTPDo", OpHTTPDoReturnsRef)
"""The action op.#HTTPDo of vela/op."""


@dataclass
class OpApplyParams:
    """OpApplyParams is what OpApply takes."""

    pass


class OpApplyParamsRef(Ref["OpApplyParams"]):
    """Reads a OpApplyParams through its fields."""

    pass


@dataclass
class OpApplyReturns:
    """OpApplyReturns is what OpApply returns."""

    pass


class OpApplyReturnsRef(Ref["OpApplyReturns"]):
    """Reads a OpApplyReturns through its fields."""

    pass


OpApply: Action[OpApplyParams, OpApplyReturnsRef] = Action("vela/op", "op.#Apply", OpApplyReturnsRef)
"""The action op.#Apply of vela/op."""


@dataclass
class OpPatchParams:
    """OpPatchParams is what OpPatch takes."""

    pass


class OpPatchParamsRef(Ref["OpPatchParams"]):
    """Reads a OpPatchParams through its fields."""

    pass


@dataclass
class OpPatchReturns:
    """OpPatchReturns is what OpPatch returns."""

    pass


class OpPatchReturnsRef(Ref["OpPatchReturns"]):
    """Reads a OpPatchReturns through its fields."""

    pass


OpPatch: Action[OpPatchParams, OpPatchReturnsRef] = Action("vela/op", "op.#Patch", OpPatchReturnsRef)
"""The action op.#Patch of vela/op."""


@dataclass
class OpApplyInParallelParams:
    """OpApplyInParallelParams is what OpApplyInParallel takes."""

    pass


class OpApplyInParallelParamsRef(Ref["OpApplyInParallelParams"]):
    """Reads a OpApplyInParallelParams through its fields."""

    pass


@dataclass
class OpApplyInParallelReturns:
    """OpApplyInParallelReturns is what OpApplyInParallel returns."""

    pass


class OpApplyInParallelReturnsRef(Ref["OpApplyInParallelReturns"]):
    """Reads a OpApplyInParallelReturns through its fields."""

    pass


OpApplyInParallel: Action[OpApplyInParallelParams, OpApplyInParallelReturnsRef] = Action("vela/op", "op.#ApplyInParallel", OpApplyInParallelReturnsRef)
"""The action op.#ApplyInParallel of vela/op."""


@dataclass
class OpReadParams:
    """OpReadParams is what OpRead takes."""

    pass


class OpReadParamsRef(Ref["OpReadParams"]):
    """Reads a OpReadParams through its fields."""

    pass


@dataclass
class OpReadReturns:
    """OpReadReturns is what OpRead returns."""

    pass


class OpReadReturnsRef(Ref["OpReadReturns"]):
    """Reads a OpReadReturns through its fields."""

    pass


OpRead: Action[OpReadParams, OpReadReturnsRef] = Action("vela/op", "op.#Read", OpReadReturnsRef)
"""The action op.#Read of vela/op."""


@dataclass
class OpListParams:
    """OpListParams is what OpList takes."""

    pass


class OpListParamsRef(Ref["OpListParams"]):
    """Reads a OpListParams through its fields."""

    pass


@dataclass
class OpListReturns:
    """OpListReturns is what OpList returns."""

    pass


class OpListReturnsRef(Ref["OpListReturns"]):
    """Reads a OpListReturns through its fields."""

    pass


OpList: Action[OpListParams, OpListReturnsRef] = Action("vela/op", "op.#List", OpListReturnsRef)
"""The action op.#List of vela/op."""


@dataclass
class OpDeleteParams:
    """OpDeleteParams is what OpDelete takes."""

    pass


class OpDeleteParamsRef(Ref["OpDeleteParams"]):
    """Reads a OpDeleteParams through its fields."""

    pass


@dataclass
class OpDeleteReturns:
    """OpDeleteReturns is what OpDelete returns."""

    pass


class OpDeleteReturnsRef(Ref["OpDeleteReturns"]):
    """Reads a OpDeleteReturns through its fields."""

    pass


OpDelete: Action[OpDeleteParams, OpDeleteReturnsRef] = Action("vela/op", "op.#Delete", OpDeleteReturnsRef)
"""The action op.#Delete of vela/op."""


@dataclass
class OpPromCheckParams:
    """OpPromCheckParams is what OpPromCheck takes."""

    pass


class OpPromCheckParamsRef(Ref["OpPromCheckParams"]):
    """Reads a OpPromCheckParams through its fields."""

    pass


@dataclass
class OpPromCheckReturns:
    """OpPromCheckReturns is what OpPromCheck returns."""

    pass


class OpPromCheckReturnsRef(Ref["OpPromCheckReturns"]):
    """Reads a OpPromCheckReturns through its fields."""

    pass


OpPromCheck: Action[OpPromCheckParams, OpPromCheckReturnsRef] = Action("vela/op", "op.#PromCheck", OpPromCheckReturnsRef)
"""The action op.#PromCheck of vela/op."""


@dataclass
class OpDateToTimestampParams:
    """OpDateToTimestampParams is what OpDateToTimestamp takes."""

    pass


class OpDateToTimestampParamsRef(Ref["OpDateToTimestampParams"]):
    """Reads a OpDateToTimestampParams through its fields."""

    pass


@dataclass
class OpDateToTimestampReturns:
    """OpDateToTimestampReturns is what OpDateToTimestamp returns."""

    pass


class OpDateToTimestampReturnsRef(Ref["OpDateToTimestampReturns"]):
    """Reads a OpDateToTimestampReturns through its fields."""

    pass


OpDateToTimestamp: Action[OpDateToTimestampParams, OpDateToTimestampReturnsRef] = Action("vela/op", "op.#DateToTimestamp", OpDateToTimestampReturnsRef)
"""The action op.#DateToTimestamp of vela/op."""


@dataclass
class OpTimestampToDateParams:
    """OpTimestampToDateParams is what OpTimestampToDate takes."""

    pass


class OpTimestampToDateParamsRef(Ref["OpTimestampToDateParams"]):
    """Reads a OpTimestampToDateParams through its fields."""

    pass


@dataclass
class OpTimestampToDateReturns:
    """OpTimestampToDateReturns is what OpTimestampToDate returns."""

    pass


class OpTimestampToDateReturnsRef(Ref["OpTimestampToDateReturns"]):
    """Reads a OpTimestampToDateReturns through its fields."""

    pass


OpTimestampToDate: Action[OpTimestampToDateParams, OpTimestampToDateReturnsRef] = Action("vela/op", "op.#TimestampToDate", OpTimestampToDateReturnsRef)
"""The action op.#TimestampToDate of vela/op."""


@dataclass
class OpPatchK8sObjectParams:
    """OpPatchK8sObjectParams is what OpPatchK8sObject takes."""

    pass


class OpPatchK8sObjectParamsRef(Ref["OpPatchK8sObjectParams"]):
    """Reads a OpPatchK8sObjectParams through its fields."""

    pass


@dataclass
class OpPatchK8sObjectReturns:
    """OpPatchK8sObjectReturns is what OpPatchK8sObject returns."""

    pass


class OpPatchK8sObjectReturnsRef(Ref["OpPatchK8sObjectReturns"]):
    """Reads a OpPatchK8sObjectReturns through its fields."""

    pass


OpPatchK8sObject: Action[OpPatchK8sObjectParams, OpPatchK8sObjectReturnsRef] = Action("vela/op", "op.#PatchK8sObject", OpPatchK8sObjectReturnsRef)
"""The action op.#PatchK8sObject of vela/op."""


@dataclass
class OpConvertStringParams:
    """OpConvertStringParams is what OpConvertString takes."""

    pass


class OpConvertStringParamsRef(Ref["OpConvertStringParams"]):
    """Reads a OpConvertStringParams through its fields."""

    pass


@dataclass
class OpConvertStringReturns:
    """OpConvertStringReturns is what OpConvertString returns."""

    pass


class OpConvertStringReturnsRef(Ref["OpConvertStringReturns"]):
    """Reads a OpConvertStringReturns through its fields."""

    pass


OpConvertString: Action[OpConvertStringParams, OpConvertStringReturnsRef] = Action("vela/op", "op.#ConvertString", OpConvertStringReturnsRef)
"""The action op.#ConvertString of vela/op."""


@dataclass
class OpLogParams:
    """OpLogParams is what OpLog takes."""

    pass


class OpLogParamsRef(Ref["OpLogParams"]):
    """Reads a OpLogParams through its fields."""

    pass


@dataclass
class OpLogReturns:
    """OpLogReturns is what OpLog returns."""

    pass


class OpLogReturnsRef(Ref["OpLogReturns"]):
    """Reads a OpLogReturns through its fields."""

    pass


OpLog: Action[OpLogParams, OpLogReturnsRef] = Action("vela/op", "op.#Log", OpLogReturnsRef)
"""The action op.#Log of vela/op."""


@dataclass
class OpDoVarParams:
    """OpDoVarParams is what OpDoVar takes."""

    pass


class OpDoVarParamsRef(Ref["OpDoVarParams"]):
    """Reads a OpDoVarParams through its fields."""

    pass


@dataclass
class OpDoVarReturns:
    """OpDoVarReturns is what OpDoVar returns."""

    pass


class OpDoVarReturnsRef(Ref["OpDoVarReturns"]):
    """Reads a OpDoVarReturns through its fields."""

    pass


OpDoVar: Action[OpDoVarParams, OpDoVarReturnsRef] = Action("vela/op", "op.#DoVar", OpDoVarReturnsRef)
"""The action op.#DoVar of vela/op."""


@dataclass
class OpConditionalWaitParams:
    """OpConditionalWaitParams is what OpConditionalWait takes."""

    pass


class OpConditionalWaitParamsRef(Ref["OpConditionalWaitParams"]):
    """Reads a OpConditionalWaitParams through its fields."""

    pass


@dataclass
class OpConditionalWaitReturns:
    """OpConditionalWaitReturns is what OpConditionalWait returns."""

    pass


class OpConditionalWaitReturnsRef(Ref["OpConditionalWaitReturns"]):
    """Reads a OpConditionalWaitReturns through its fields."""

    pass


OpConditionalWait: Action[OpConditionalWaitParams, OpConditionalWaitReturnsRef] = Action("vela/op", "op.#ConditionalWait", OpConditionalWaitReturnsRef)
"""The action op.#ConditionalWait of vela/op."""


@dataclass
class OpSuspendParams:
    """OpSuspendParams is what OpSuspend takes."""

    pass


class OpSuspendParamsRef(Ref["OpSuspendParams"]):
    """Reads a OpSuspendParams through its fields."""

    pass


@dataclass
class OpSuspendReturns:
    """OpSuspendReturns is what OpSuspend returns."""

    pass


class OpSuspendReturnsRef(Ref["OpSuspendReturns"]):
    """Reads a OpSuspendReturns through its fields."""

    pass


OpSuspend: Action[OpSuspendParams, OpSuspendReturnsRef] = Action("vela/op", "op.#Suspend", OpSuspendReturnsRef)
"""The action op.#Suspend of vela/op."""


@dataclass
class OpBreakParams:
    """OpBreakParams is what OpBreak takes."""

    pass


class OpBreakParamsRef(Ref["OpBreakParams"]):
    """Reads a OpBreakParams through its fields."""

    pass


@dataclass
class OpBreakReturns:
    """OpBreakReturns is what OpBreak returns."""

    pass


class OpBreakReturnsRef(Ref["OpBreakReturns"]):
    """Reads a OpBreakReturns through its fields."""

    pass


OpBreak: Action[OpBreakParams, OpBreakReturnsRef] = Action("vela/op", "op.#Break", OpBreakReturnsRef)
"""The action op.#Break of vela/op."""


@dataclass
class OpFailParams:
    """OpFailParams is what OpFail takes."""

    pass


class OpFailParamsRef(Ref["OpFailParams"]):
    """Reads a OpFailParams through its fields."""

    pass


@dataclass
class OpFailReturns:
    """OpFailReturns is what OpFail returns."""

    pass


class OpFailReturnsRef(Ref["OpFailReturns"]):
    """Reads a OpFailReturns through its fields."""

    pass


OpFail: Action[OpFailParams, OpFailReturnsRef] = Action("vela/op", "op.#Fail", OpFailReturnsRef)
"""The action op.#Fail of vela/op."""


@dataclass
class OpMessageParams:
    """OpMessageParams is what OpMessage takes."""

    pass


class OpMessageParamsRef(Ref["OpMessageParams"]):
    """Reads a OpMessageParams through its fields."""

    pass


@dataclass
class OpMessageReturns:
    """OpMessageReturns is what OpMessage returns."""

    pass


class OpMessageReturnsRef(Ref["OpMessageReturns"]):
    """Reads a OpMessageReturns through its fields."""

    pass


OpMessage: Action[OpMessageParams, OpMessageReturnsRef] = Action("vela/op", "op.#Message", OpMessageReturnsRef)
"""The action op.#Message of vela/op."""


@dataclass
class QlListResourcesInAppParams:
    """QlListResourcesInAppParams is what QlListResourcesInApp takes."""

    pass


class QlListResourcesInAppParamsRef(Ref["QlListResourcesInAppParams"]):
    """Reads a QlListResourcesInAppParams through its fields."""

    pass


@dataclass
class QlListResourcesInAppReturns:
    """QlListResourcesInAppReturns is what QlListResourcesInApp returns."""

    pass


class QlListResourcesInAppReturnsRef(Ref["QlListResourcesInAppReturns"]):
    """Reads a QlListResourcesInAppReturns through its fields."""

    pass


QlListResourcesInApp: Action[QlListResourcesInAppParams, QlListResourcesInAppReturnsRef] = Action("vela/ql", "ql.#ListResourcesInApp", QlListResourcesInAppReturnsRef)
"""The action ql.#ListResourcesInApp of vela/ql."""


@dataclass
class QlListAppliedResourcesParams:
    """QlListAppliedResourcesParams is what QlListAppliedResources takes."""

    pass


class QlListAppliedResourcesParamsRef(Ref["QlListAppliedResourcesParams"]):
    """Reads a QlListAppliedResourcesParams through its fields."""

    pass


@dataclass
class QlListAppliedResourcesReturns:
    """QlListAppliedResourcesReturns is what QlListAppliedResources returns."""

    pass


class QlListAppliedResourcesReturnsRef(Ref["QlListAppliedResourcesReturns"]):
    """Reads a QlListAppliedResourcesReturns through its fields."""

    pass


QlListAppliedResources: Action[QlListAppliedResourcesParams, QlListAppliedResourcesReturnsRef] = Action("vela/ql", "ql.#ListAppliedResources", QlListAppliedResourcesReturnsRef)
"""The action ql.#ListAppliedResources of vela/ql."""


@dataclass
class QlCollectPodsParams:
    """QlCollectPodsParams is what QlCollectPods takes."""

    pass


class QlCollectPodsParamsRef(Ref["QlCollectPodsParams"]):
    """Reads a QlCollectPodsParams through its fields."""

    pass


@dataclass
class QlCollectPodsReturns:
    """QlCollectPodsReturns is what QlCollectPods returns."""

    pass


class QlCollectPodsReturnsRef(Ref["QlCollectPodsReturns"]):
    """Reads a QlCollectPodsReturns through its fields."""

    pass


QlCollectPods: Action[QlCollectPodsParams, QlCollectPodsReturnsRef] = Action("vela/ql", "ql.#CollectPods", QlCollectPodsReturnsRef)
"""The action ql.#CollectPods of vela/ql."""


@dataclass
class QlCollectServicesParams:
    """QlCollectServicesParams is what QlCollectServices takes."""

    pass


class QlCollectServicesParamsRef(Ref["QlCollectServicesParams"]):
    """Reads a QlCollectServicesParams through its fields."""

    pass


@dataclass
class QlCollectServicesReturns:
    """QlCollectServicesReturns is what QlCollectServices returns."""

    pass


class QlCollectServicesReturnsRef(Ref["QlCollectServicesReturns"]):
    """Reads a QlCollectServicesReturns through its fields."""

    pass


QlCollectServices: Action[QlCollectServicesParams, QlCollectServicesReturnsRef] = Action("vela/ql", "ql.#CollectServices", QlCollectServicesReturnsRef)
"""The action ql.#CollectServices of vela/ql."""


@dataclass
class QlSearchEventsParams:
    """QlSearchEventsParams is what QlSearchEvents takes."""

    pass


class QlSearchEventsParamsRef(Ref["QlSearchEventsParams"]):
    """Reads a QlSearchEventsParams through its fields."""

    pass


@dataclass
class QlSearchEventsReturns:
    """QlSearchEventsReturns is what QlSearchEvents returns."""

    pass


class QlSearchEventsReturnsRef(Ref["QlSearchEventsReturns"]):
    """Reads a QlSearchEventsReturns through its fields."""

    pass


QlSearchEvents: Action[QlSearchEventsParams, QlSearchEventsReturnsRef] = Action("vela/ql", "ql.#SearchEvents", QlSearchEventsReturnsRef)
"""The action ql.#SearchEvents of vela/ql."""


@dataclass
class QlCollectLogsInPodParams:
    """QlCollectLogsInPodParams is what QlCollectLogsInPod takes."""

    pass


class QlCollectLogsInPodParamsRef(Ref["QlCollectLogsInPodParams"]):
    """Reads a QlCollectLogsInPodParams through its fields."""

    pass


@dataclass
class QlCollectLogsInPodReturns:
    """QlCollectLogsInPodReturns is what QlCollectLogsInPod returns."""

    pass


class QlCollectLogsInPodReturnsRef(Ref["QlCollectLogsInPodReturns"]):
    """Reads a QlCollectLogsInPodReturns through its fields."""

    pass


QlCollectLogsInPod: Action[QlCollectLogsInPodParams, QlCollectLogsInPodReturnsRef] = Action("vela/ql", "ql.#CollectLogsInPod", QlCollectLogsInPodReturnsRef)
"""The action ql.#CollectLogsInPod of vela/ql."""


@dataclass
class QlCollectServiceEndpointsParams:
    """QlCollectServiceEndpointsParams is what QlCollectServiceEndpoints takes."""

    pass


class QlCollectServiceEndpointsParamsRef(Ref["QlCollectServiceEndpointsParams"]):
    """Reads a QlCollectServiceEndpointsParams through its fields."""

    pass


@dataclass
class QlCollectServiceEndpointsReturns:
    """QlCollectServiceEndpointsReturns is what QlCollectServiceEndpoints returns."""

    pass


class QlCollectServiceEndpointsReturnsRef(Ref["QlCollectServiceEndpointsReturns"]):
    """Reads a QlCollectServiceEndpointsReturns through its fields."""

    pass


QlCollectServiceEndpoints: Action[QlCollectServiceEndpointsParams, QlCollectServiceEndpointsReturnsRef] = Action("vela/ql", "ql.#CollectServiceEndpoints", QlCollectServiceEndpointsReturnsRef)
"""The action ql.#CollectServiceEndpoints of vela/ql."""


@dataclass
class QlGetApplicationTreeParams:
    """QlGetApplicationTreeParams is what QlGetApplicationTree takes."""

    pass


class QlGetApplicationTreeParamsRef(Ref["QlGetApplicationTreeParams"]):
    """Reads a QlGetApplicationTreeParams through its fields."""

    pass


@dataclass
class QlGetApplicationTreeReturns:
    """QlGetApplicationTreeReturns is what QlGetApplicationTree returns."""

    pass


class QlGetApplicationTreeReturnsRef(Ref["QlGetApplicationTreeReturns"]):
    """Reads a QlGetApplicationTreeReturns through its fields."""

    pass


QlGetApplicationTree: Action[QlGetApplicationTreeParams, QlGetApplicationTreeReturnsRef] = Action("vela/ql", "ql.#GetApplicationTree", QlGetApplicationTreeReturnsRef)
"""The action ql.#GetApplicationTree of vela/ql."""


@dataclass
class QlApplyParams:
    """QlApplyParams is what QlApply takes."""

    pass


class QlApplyParamsRef(Ref["QlApplyParams"]):
    """Reads a QlApplyParams through its fields."""

    pass


@dataclass
class QlApplyReturns:
    """QlApplyReturns is what QlApply returns."""

    pass


class QlApplyReturnsRef(Ref["QlApplyReturns"]):
    """Reads a QlApplyReturns through its fields."""

    pass


QlApply: Action[QlApplyParams, QlApplyReturnsRef] = Action("vela/ql", "ql.#Apply", QlApplyReturnsRef)
"""The action ql.#Apply of vela/ql."""


@dataclass
class QlPatchParams:
    """QlPatchParams is what QlPatch takes."""

    pass


class QlPatchParamsRef(Ref["QlPatchParams"]):
    """Reads a QlPatchParams through its fields."""

    pass


@dataclass
class QlPatchReturns:
    """QlPatchReturns is what QlPatch returns."""

    pass


class QlPatchReturnsRef(Ref["QlPatchReturns"]):
    """Reads a QlPatchReturns through its fields."""

    pass


QlPatch: Action[QlPatchParams, QlPatchReturnsRef] = Action("vela/ql", "ql.#Patch", QlPatchReturnsRef)
"""The action ql.#Patch of vela/ql."""


@dataclass
class QlApplyInParallelParams:
    """QlApplyInParallelParams is what QlApplyInParallel takes."""

    pass


class QlApplyInParallelParamsRef(Ref["QlApplyInParallelParams"]):
    """Reads a QlApplyInParallelParams through its fields."""

    pass


@dataclass
class QlApplyInParallelReturns:
    """QlApplyInParallelReturns is what QlApplyInParallel returns."""

    pass


class QlApplyInParallelReturnsRef(Ref["QlApplyInParallelReturns"]):
    """Reads a QlApplyInParallelReturns through its fields."""

    pass


QlApplyInParallel: Action[QlApplyInParallelParams, QlApplyInParallelReturnsRef] = Action("vela/ql", "ql.#ApplyInParallel", QlApplyInParallelReturnsRef)
"""The action ql.#ApplyInParallel of vela/ql."""


@dataclass
class QlReadParams:
    """QlReadParams is what QlRead takes."""

    pass


class QlReadParamsRef(Ref["QlReadParams"]):
    """Reads a QlReadParams through its fields."""

    pass


@dataclass
class QlReadReturns:
    """QlReadReturns is what QlRead returns."""

    pass


class QlReadReturnsRef(Ref["QlReadReturns"]):
    """Reads a QlReadReturns through its fields."""

    pass


QlRead: Action[QlReadParams, QlReadReturnsRef] = Action("vela/ql", "ql.#Read", QlReadReturnsRef)
"""The action ql.#Read of vela/ql."""


@dataclass
class QlListParams:
    """QlListParams is what QlList takes."""

    pass


class QlListParamsRef(Ref["QlListParams"]):
    """Reads a QlListParams through its fields."""

    pass


@dataclass
class QlListReturns:
    """QlListReturns is what QlList returns."""

    pass


class QlListReturnsRef(Ref["QlListReturns"]):
    """Reads a QlListReturns through its fields."""

    pass


QlList: Action[QlListParams, QlListReturnsRef] = Action("vela/ql", "ql.#List", QlListReturnsRef)
"""The action ql.#List of vela/ql."""


@dataclass
class QlDeleteParams:
    """QlDeleteParams is what QlDelete takes."""

    pass


class QlDeleteParamsRef(Ref["QlDeleteParams"]):
    """Reads a QlDeleteParams through its fields."""

    pass


@dataclass
class QlDeleteReturns:
    """QlDeleteReturns is what QlDelete returns."""

    pass


class QlDeleteReturnsRef(Ref["QlDeleteReturns"]):
    """Reads a QlDeleteReturns through its fields."""

    pass


QlDelete: Action[QlDeleteParams, QlDeleteReturnsRef] = Action("vela/ql", "ql.#Delete", QlDeleteReturnsRef)
"""The action ql.#Delete of vela/ql."""


@dataclass
class QueryListResourcesInAppParamsAppFilter:
    cluster: Optional[Val[str]] = None
    clusterNamespace: Optional[Val[str]] = None
    components: Optional[Val[Sequence[Val[str]]]] = None
    kind: Optional[Val[str]] = None
    apiVersion: Optional[Val[str]] = None


class QueryListResourcesInAppParamsAppFilterRef(Ref["QueryListResourcesInAppParamsAppFilter"]):
    """Reads a QueryListResourcesInAppParamsAppFilter through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def clusterNamespace(self) -> Ref[str]:
        return Ref(self._child("clusterNamespace"))

    @property
    def components(self) -> Ref[Sequence[str]]:
        return Ref(self._child("components"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))


@dataclass
class QueryListResourcesInAppParamsApp:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    filter: Optional[Val[QueryListResourcesInAppParamsAppFilter]] = None
    withStatus: Optional[Val[bool]] = None


class QueryListResourcesInAppParamsAppRef(Ref["QueryListResourcesInAppParamsApp"]):
    """Reads a QueryListResourcesInAppParamsApp through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def filter(self) -> QueryListResourcesInAppParamsAppFilterRef:
        return QueryListResourcesInAppParamsAppFilterRef(self._child("filter"))

    @property
    def withStatus(self) -> Ref[bool]:
        return Ref(self._child("withStatus"))


@dataclass
class QueryListResourcesInAppParams:
    """QueryListResourcesInAppParams is what QueryListResourcesInApp takes."""

    app: Optional[Val[QueryListResourcesInAppParamsApp]] = None


class QueryListResourcesInAppParamsRef(Ref["QueryListResourcesInAppParams"]):
    """Reads a QueryListResourcesInAppParams through its fields."""

    @property
    def app(self) -> QueryListResourcesInAppParamsAppRef:
        return QueryListResourcesInAppParamsAppRef(self._child("app"))


@dataclass
class QueryListResourcesInAppReturnsList:
    cluster: Optional[Val[str]] = None
    component: Optional[Val[str]] = None
    revision: Optional[Val[str]] = None
    object: Optional[Val[Mapping[str, Val[Any]]]] = None


class QueryListResourcesInAppReturnsListRef(Ref["QueryListResourcesInAppReturnsList"]):
    """Reads a QueryListResourcesInAppReturnsList through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def component(self) -> Ref[str]:
        return Ref(self._child("component"))

    @property
    def revision(self) -> Ref[str]:
        return Ref(self._child("revision"))

    @property
    def object(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("object"))


@dataclass
class QueryListResourcesInAppReturns:
    """QueryListResourcesInAppReturns is what QueryListResourcesInApp returns."""

    list: Optional[Val[Sequence[Val[QueryListResourcesInAppReturnsList]]]] = None


class QueryListResourcesInAppReturnsRef(Ref["QueryListResourcesInAppReturns"]):
    """Reads a QueryListResourcesInAppReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[QueryListResourcesInAppReturnsList]]:
        return Ref(self._child("list"))


QueryListResourcesInApp: Action[QueryListResourcesInAppParams, QueryListResourcesInAppReturnsRef] = Action("vela/query", "query.#ListResourcesInApp", QueryListResourcesInAppReturnsRef)
"""The action query.#ListResourcesInApp of vela/query."""


@dataclass
class QueryListAppliedResourcesParamsAppFilter:
    cluster: Optional[Val[str]] = None
    clusterNamespace: Optional[Val[str]] = None
    components: Optional[Val[Sequence[Val[str]]]] = None
    kind: Optional[Val[str]] = None
    apiVersion: Optional[Val[str]] = None


class QueryListAppliedResourcesParamsAppFilterRef(Ref["QueryListAppliedResourcesParamsAppFilter"]):
    """Reads a QueryListAppliedResourcesParamsAppFilter through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def clusterNamespace(self) -> Ref[str]:
        return Ref(self._child("clusterNamespace"))

    @property
    def components(self) -> Ref[Sequence[str]]:
        return Ref(self._child("components"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))


@dataclass
class QueryListAppliedResourcesParamsApp:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    filter: Optional[Val[QueryListAppliedResourcesParamsAppFilter]] = None


class QueryListAppliedResourcesParamsAppRef(Ref["QueryListAppliedResourcesParamsApp"]):
    """Reads a QueryListAppliedResourcesParamsApp through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def filter(self) -> QueryListAppliedResourcesParamsAppFilterRef:
        return QueryListAppliedResourcesParamsAppFilterRef(self._child("filter"))


@dataclass
class QueryListAppliedResourcesParams:
    """QueryListAppliedResourcesParams is what QueryListAppliedResources takes."""

    app: Optional[Val[QueryListAppliedResourcesParamsApp]] = None


class QueryListAppliedResourcesParamsRef(Ref["QueryListAppliedResourcesParams"]):
    """Reads a QueryListAppliedResourcesParams through its fields."""

    @property
    def app(self) -> QueryListAppliedResourcesParamsAppRef:
        return QueryListAppliedResourcesParamsAppRef(self._child("app"))


@dataclass
class QueryListAppliedResourcesReturnsList:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    cluster: Optional[Val[str]] = None
    component: Optional[Val[str]] = None
    trait: Optional[Val[str]] = None
    kind: Optional[Val[str]] = None
    uid: Optional[Val[str]] = None
    apiVersion: Optional[Val[str]] = None
    resourceVersion: Optional[Val[str]] = None
    publishVersion: Optional[Val[str]] = None
    deployVersion: Optional[Val[str]] = None
    revision: Optional[Val[str]] = None
    latest: Optional[Val[bool]] = None
    resourceTree: Optional[Val[Mapping[str, Val[Any]]]] = None


class QueryListAppliedResourcesReturnsListRef(Ref["QueryListAppliedResourcesReturnsList"]):
    """Reads a QueryListAppliedResourcesReturnsList through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def component(self) -> Ref[str]:
        return Ref(self._child("component"))

    @property
    def trait(self) -> Ref[str]:
        return Ref(self._child("trait"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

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
    def publishVersion(self) -> Ref[str]:
        return Ref(self._child("publishVersion"))

    @property
    def deployVersion(self) -> Ref[str]:
        return Ref(self._child("deployVersion"))

    @property
    def revision(self) -> Ref[str]:
        return Ref(self._child("revision"))

    @property
    def latest(self) -> Ref[bool]:
        return Ref(self._child("latest"))

    @property
    def resourceTree(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("resourceTree"))


@dataclass
class QueryListAppliedResourcesReturns:
    """QueryListAppliedResourcesReturns is what QueryListAppliedResources returns."""

    list: Optional[Val[Sequence[Val[QueryListAppliedResourcesReturnsList]]]] = None


class QueryListAppliedResourcesReturnsRef(Ref["QueryListAppliedResourcesReturns"]):
    """Reads a QueryListAppliedResourcesReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[QueryListAppliedResourcesReturnsList]]:
        return Ref(self._child("list"))


QueryListAppliedResources: Action[QueryListAppliedResourcesParams, QueryListAppliedResourcesReturnsRef] = Action("vela/query", "query.#ListAppliedResources", QueryListAppliedResourcesReturnsRef)
"""The action query.#ListAppliedResources of vela/query."""


@dataclass
class QueryCollectPodsParamsAppFilter:
    cluster: Optional[Val[str]] = None
    clusterNamespace: Optional[Val[str]] = None
    components: Optional[Val[Sequence[Val[str]]]] = None
    kind: Optional[Val[str]] = None
    apiVersion: Optional[Val[str]] = None


class QueryCollectPodsParamsAppFilterRef(Ref["QueryCollectPodsParamsAppFilter"]):
    """Reads a QueryCollectPodsParamsAppFilter through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def clusterNamespace(self) -> Ref[str]:
        return Ref(self._child("clusterNamespace"))

    @property
    def components(self) -> Ref[Sequence[str]]:
        return Ref(self._child("components"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))


@dataclass
class QueryCollectPodsParamsApp:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    filter: Optional[Val[QueryCollectPodsParamsAppFilter]] = None
    withTree: Optional[Val[bool]] = None


class QueryCollectPodsParamsAppRef(Ref["QueryCollectPodsParamsApp"]):
    """Reads a QueryCollectPodsParamsApp through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def filter(self) -> QueryCollectPodsParamsAppFilterRef:
        return QueryCollectPodsParamsAppFilterRef(self._child("filter"))

    @property
    def withTree(self) -> Ref[bool]:
        return Ref(self._child("withTree"))


@dataclass
class QueryCollectPodsParams:
    """QueryCollectPodsParams is what QueryCollectPods takes."""

    app: Optional[Val[QueryCollectPodsParamsApp]] = None


class QueryCollectPodsParamsRef(Ref["QueryCollectPodsParams"]):
    """Reads a QueryCollectPodsParams through its fields."""

    @property
    def app(self) -> QueryCollectPodsParamsAppRef:
        return QueryCollectPodsParamsAppRef(self._child("app"))


@dataclass
class QueryCollectPodsReturns:
    """QueryCollectPodsReturns is what QueryCollectPods returns."""

    list: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None


class QueryCollectPodsReturnsRef(Ref["QueryCollectPodsReturns"]):
    """Reads a QueryCollectPodsReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("list"))


QueryCollectPods: Action[QueryCollectPodsParams, QueryCollectPodsReturnsRef] = Action("vela/query", "query.#CollectPods", QueryCollectPodsReturnsRef)
"""The action query.#CollectPods of vela/query."""


@dataclass
class QueryCollectServicesParamsAppFilter:
    cluster: Optional[Val[str]] = None
    clusterNamespace: Optional[Val[str]] = None
    components: Optional[Val[Sequence[Val[str]]]] = None
    kind: Optional[Val[str]] = None
    apiVersion: Optional[Val[str]] = None


class QueryCollectServicesParamsAppFilterRef(Ref["QueryCollectServicesParamsAppFilter"]):
    """Reads a QueryCollectServicesParamsAppFilter through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def clusterNamespace(self) -> Ref[str]:
        return Ref(self._child("clusterNamespace"))

    @property
    def components(self) -> Ref[Sequence[str]]:
        return Ref(self._child("components"))

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def apiVersion(self) -> Ref[str]:
        return Ref(self._child("apiVersion"))


@dataclass
class QueryCollectServicesParamsApp:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    filter: Optional[Val[QueryCollectServicesParamsAppFilter]] = None
    withTree: Optional[Val[bool]] = None


class QueryCollectServicesParamsAppRef(Ref["QueryCollectServicesParamsApp"]):
    """Reads a QueryCollectServicesParamsApp through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def filter(self) -> QueryCollectServicesParamsAppFilterRef:
        return QueryCollectServicesParamsAppFilterRef(self._child("filter"))

    @property
    def withTree(self) -> Ref[bool]:
        return Ref(self._child("withTree"))


@dataclass
class QueryCollectServicesParams:
    """QueryCollectServicesParams is what QueryCollectServices takes."""

    app: Optional[Val[QueryCollectServicesParamsApp]] = None


class QueryCollectServicesParamsRef(Ref["QueryCollectServicesParams"]):
    """Reads a QueryCollectServicesParams through its fields."""

    @property
    def app(self) -> QueryCollectServicesParamsAppRef:
        return QueryCollectServicesParamsAppRef(self._child("app"))


@dataclass
class QueryCollectServicesReturns:
    """QueryCollectServicesReturns is what QueryCollectServices returns."""

    list: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None


class QueryCollectServicesReturnsRef(Ref["QueryCollectServicesReturns"]):
    """Reads a QueryCollectServicesReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("list"))


QueryCollectServices: Action[QueryCollectServicesParams, QueryCollectServicesReturnsRef] = Action("vela/query", "query.#CollectServices", QueryCollectServicesReturnsRef)
"""The action query.#CollectServices of vela/query."""


@dataclass
class QuerySearchEventsParams:
    """QuerySearchEventsParams is what QuerySearchEvents takes."""

    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    cluster: Optional[Val[str]] = None


class QuerySearchEventsParamsRef(Ref["QuerySearchEventsParams"]):
    """Reads a QuerySearchEventsParams through its fields."""

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))


@dataclass
class QuerySearchEventsReturns:
    """QuerySearchEventsReturns is what QuerySearchEvents returns."""

    list: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None


class QuerySearchEventsReturnsRef(Ref["QuerySearchEventsReturns"]):
    """Reads a QuerySearchEventsReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("list"))


QuerySearchEvents: Action[QuerySearchEventsParams, QuerySearchEventsReturnsRef] = Action("vela/query", "query.#SearchEvents", QuerySearchEventsReturnsRef)
"""The action query.#SearchEvents of vela/query."""


@dataclass
class QueryCollectLogsInPodParamsOptions:
    container: Optional[Val[str]] = None
    previous: Optional[Val[bool]] = None
    sinceSeconds: Optional[Val[Any]] = None
    sinceTime: Optional[Val[Any]] = None
    timestamps: Optional[Val[bool]] = None
    tailLines: Optional[Val[Any]] = None
    limitBytes: Optional[Val[Any]] = None


class QueryCollectLogsInPodParamsOptionsRef(Ref["QueryCollectLogsInPodParamsOptions"]):
    """Reads a QueryCollectLogsInPodParamsOptions through its fields."""

    @property
    def container(self) -> Ref[str]:
        return Ref(self._child("container"))

    @property
    def previous(self) -> Ref[bool]:
        return Ref(self._child("previous"))

    @property
    def sinceSeconds(self) -> Ref[Any]:
        return Ref(self._child("sinceSeconds"))

    @property
    def sinceTime(self) -> Ref[Any]:
        return Ref(self._child("sinceTime"))

    @property
    def timestamps(self) -> Ref[bool]:
        return Ref(self._child("timestamps"))

    @property
    def tailLines(self) -> Ref[Any]:
        return Ref(self._child("tailLines"))

    @property
    def limitBytes(self) -> Ref[Any]:
        return Ref(self._child("limitBytes"))


@dataclass
class QueryCollectLogsInPodParams:
    """QueryCollectLogsInPodParams is what QueryCollectLogsInPod takes."""

    cluster: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    pod: Optional[Val[str]] = None
    options: Optional[Val[QueryCollectLogsInPodParamsOptions]] = None


class QueryCollectLogsInPodParamsRef(Ref["QueryCollectLogsInPodParams"]):
    """Reads a QueryCollectLogsInPodParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def pod(self) -> Ref[str]:
        return Ref(self._child("pod"))

    @property
    def options(self) -> QueryCollectLogsInPodParamsOptionsRef:
        return QueryCollectLogsInPodParamsOptionsRef(self._child("options"))


@dataclass
class QueryCollectLogsInPodReturnsOutputsInfo:
    fromDate: Optional[Val[str]] = None
    toDate: Optional[Val[str]] = None


class QueryCollectLogsInPodReturnsOutputsInfoRef(Ref["QueryCollectLogsInPodReturnsOutputsInfo"]):
    """Reads a QueryCollectLogsInPodReturnsOutputsInfo through its fields."""

    @property
    def fromDate(self) -> Ref[str]:
        return Ref(self._child("fromDate"))

    @property
    def toDate(self) -> Ref[str]:
        return Ref(self._child("toDate"))


@dataclass
class QueryCollectLogsInPodReturnsOutputs:
    logs: Optional[Val[str]] = None
    err: Optional[Val[str]] = None
    info: Optional[Val[QueryCollectLogsInPodReturnsOutputsInfo]] = None


class QueryCollectLogsInPodReturnsOutputsRef(Ref["QueryCollectLogsInPodReturnsOutputs"]):
    """Reads a QueryCollectLogsInPodReturnsOutputs through its fields."""

    @property
    def logs(self) -> Ref[str]:
        return Ref(self._child("logs"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))

    @property
    def info(self) -> QueryCollectLogsInPodReturnsOutputsInfoRef:
        return QueryCollectLogsInPodReturnsOutputsInfoRef(self._child("info"))


@dataclass
class QueryCollectLogsInPodReturns:
    """QueryCollectLogsInPodReturns is what QueryCollectLogsInPod returns."""

    outputs: Optional[Val[QueryCollectLogsInPodReturnsOutputs]] = None


class QueryCollectLogsInPodReturnsRef(Ref["QueryCollectLogsInPodReturns"]):
    """Reads a QueryCollectLogsInPodReturns through its fields."""

    @property
    def outputs(self) -> QueryCollectLogsInPodReturnsOutputsRef:
        return QueryCollectLogsInPodReturnsOutputsRef(self._child("outputs"))


QueryCollectLogsInPod: Action[QueryCollectLogsInPodParams, QueryCollectLogsInPodReturnsRef] = Action("vela/query", "query.#CollectLogsInPod", QueryCollectLogsInPodReturnsRef)
"""The action query.#CollectLogsInPod of vela/query."""


@dataclass
class QueryCollectServiceEndpointsParamsAppFilter:
    cluster: Optional[Val[str]] = None
    clusterNamespace: Optional[Val[str]] = None
    components: Optional[Val[Sequence[Val[str]]]] = None


class QueryCollectServiceEndpointsParamsAppFilterRef(Ref["QueryCollectServiceEndpointsParamsAppFilter"]):
    """Reads a QueryCollectServiceEndpointsParamsAppFilter through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def clusterNamespace(self) -> Ref[str]:
        return Ref(self._child("clusterNamespace"))

    @property
    def components(self) -> Ref[Sequence[str]]:
        return Ref(self._child("components"))


@dataclass
class QueryCollectServiceEndpointsParamsApp:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    filter: Optional[Val[QueryCollectServiceEndpointsParamsAppFilter]] = None
    withTree: Optional[Val[bool]] = None


class QueryCollectServiceEndpointsParamsAppRef(Ref["QueryCollectServiceEndpointsParamsApp"]):
    """Reads a QueryCollectServiceEndpointsParamsApp through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def filter(self) -> QueryCollectServiceEndpointsParamsAppFilterRef:
        return QueryCollectServiceEndpointsParamsAppFilterRef(self._child("filter"))

    @property
    def withTree(self) -> Ref[bool]:
        return Ref(self._child("withTree"))


@dataclass
class QueryCollectServiceEndpointsParams:
    """QueryCollectServiceEndpointsParams is what QueryCollectServiceEndpoints takes."""

    app: Optional[Val[QueryCollectServiceEndpointsParamsApp]] = None


class QueryCollectServiceEndpointsParamsRef(Ref["QueryCollectServiceEndpointsParams"]):
    """Reads a QueryCollectServiceEndpointsParams through its fields."""

    @property
    def app(self) -> QueryCollectServiceEndpointsParamsAppRef:
        return QueryCollectServiceEndpointsParamsAppRef(self._child("app"))


@dataclass
class QueryCollectServiceEndpointsReturnsListEndpoint:
    protocol: Optional[Val[str]] = None
    appProtocol: Optional[Val[str]] = None
    host: Optional[Val[str]] = None
    port: Optional[Val[int]] = None
    portName: Optional[Val[str]] = None
    path: Optional[Val[str]] = None
    inner: Optional[Val[bool]] = None


class QueryCollectServiceEndpointsReturnsListEndpointRef(Ref["QueryCollectServiceEndpointsReturnsListEndpoint"]):
    """Reads a QueryCollectServiceEndpointsReturnsListEndpoint through its fields."""

    @property
    def protocol(self) -> Ref[str]:
        return Ref(self._child("protocol"))

    @property
    def appProtocol(self) -> Ref[str]:
        return Ref(self._child("appProtocol"))

    @property
    def host(self) -> Ref[str]:
        return Ref(self._child("host"))

    @property
    def port(self) -> Ref[int]:
        return Ref(self._child("port"))

    @property
    def portName(self) -> Ref[str]:
        return Ref(self._child("portName"))

    @property
    def path(self) -> Ref[str]:
        return Ref(self._child("path"))

    @property
    def inner(self) -> Ref[bool]:
        return Ref(self._child("inner"))


@dataclass
class QueryCollectServiceEndpointsReturnsList:
    endpoint: Optional[Val[QueryCollectServiceEndpointsReturnsListEndpoint]] = None
    ref: Optional[Val[Mapping[str, Val[Any]]]] = None
    cluster: Optional[Val[str]] = None
    component: Optional[Val[str]] = None


class QueryCollectServiceEndpointsReturnsListRef(Ref["QueryCollectServiceEndpointsReturnsList"]):
    """Reads a QueryCollectServiceEndpointsReturnsList through its fields."""

    @property
    def endpoint(self) -> QueryCollectServiceEndpointsReturnsListEndpointRef:
        return QueryCollectServiceEndpointsReturnsListEndpointRef(self._child("endpoint"))

    @property
    def ref(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("ref"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def component(self) -> Ref[str]:
        return Ref(self._child("component"))


@dataclass
class QueryCollectServiceEndpointsReturns:
    """QueryCollectServiceEndpointsReturns is what QueryCollectServiceEndpoints returns."""

    list: Optional[Val[Sequence[Val[QueryCollectServiceEndpointsReturnsList]]]] = None


class QueryCollectServiceEndpointsReturnsRef(Ref["QueryCollectServiceEndpointsReturns"]):
    """Reads a QueryCollectServiceEndpointsReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[QueryCollectServiceEndpointsReturnsList]]:
        return Ref(self._child("list"))


QueryCollectServiceEndpoints: Action[QueryCollectServiceEndpointsParams, QueryCollectServiceEndpointsReturnsRef] = Action("vela/query", "query.#CollectServiceEndpoints", QueryCollectServiceEndpointsReturnsRef)
"""The action query.#CollectServiceEndpoints of vela/query."""


@dataclass
class QueryGetApplicationTreeParams:
    """QueryGetApplicationTreeParams is what QueryGetApplicationTree takes."""

    pass


class QueryGetApplicationTreeParamsRef(Ref["QueryGetApplicationTreeParams"]):
    """Reads a QueryGetApplicationTreeParams through its fields."""

    pass


@dataclass
class QueryGetApplicationTreeReturns:
    """QueryGetApplicationTreeReturns is what QueryGetApplicationTree returns."""

    pass


class QueryGetApplicationTreeReturnsRef(Ref["QueryGetApplicationTreeReturns"]):
    """Reads a QueryGetApplicationTreeReturns through its fields."""

    pass


QueryGetApplicationTree: Action[QueryGetApplicationTreeParams, QueryGetApplicationTreeReturnsRef] = Action("vela/query", "query.#GetApplicationTree", QueryGetApplicationTreeReturnsRef)
"""The action query.#GetApplicationTree of vela/query."""


@dataclass
class QueryApplyParams:
    """QueryApplyParams is what QueryApply takes."""

    pass


class QueryApplyParamsRef(Ref["QueryApplyParams"]):
    """Reads a QueryApplyParams through its fields."""

    pass


@dataclass
class QueryApplyReturns:
    """QueryApplyReturns is what QueryApply returns."""

    pass


class QueryApplyReturnsRef(Ref["QueryApplyReturns"]):
    """Reads a QueryApplyReturns through its fields."""

    pass


QueryApply: Action[QueryApplyParams, QueryApplyReturnsRef] = Action("vela/query", "query.#Apply", QueryApplyReturnsRef)
"""The action query.#Apply of vela/query."""


@dataclass
class QueryPatchParams:
    """QueryPatchParams is what QueryPatch takes."""

    pass


class QueryPatchParamsRef(Ref["QueryPatchParams"]):
    """Reads a QueryPatchParams through its fields."""

    pass


@dataclass
class QueryPatchReturns:
    """QueryPatchReturns is what QueryPatch returns."""

    pass


class QueryPatchReturnsRef(Ref["QueryPatchReturns"]):
    """Reads a QueryPatchReturns through its fields."""

    pass


QueryPatch: Action[QueryPatchParams, QueryPatchReturnsRef] = Action("vela/query", "query.#Patch", QueryPatchReturnsRef)
"""The action query.#Patch of vela/query."""


@dataclass
class QueryApplyInParallelParams:
    """QueryApplyInParallelParams is what QueryApplyInParallel takes."""

    pass


class QueryApplyInParallelParamsRef(Ref["QueryApplyInParallelParams"]):
    """Reads a QueryApplyInParallelParams through its fields."""

    pass


@dataclass
class QueryApplyInParallelReturns:
    """QueryApplyInParallelReturns is what QueryApplyInParallel returns."""

    pass


class QueryApplyInParallelReturnsRef(Ref["QueryApplyInParallelReturns"]):
    """Reads a QueryApplyInParallelReturns through its fields."""

    pass


QueryApplyInParallel: Action[QueryApplyInParallelParams, QueryApplyInParallelReturnsRef] = Action("vela/query", "query.#ApplyInParallel", QueryApplyInParallelReturnsRef)
"""The action query.#ApplyInParallel of vela/query."""


@dataclass
class QueryReadParams:
    """QueryReadParams is what QueryRead takes."""

    pass


class QueryReadParamsRef(Ref["QueryReadParams"]):
    """Reads a QueryReadParams through its fields."""

    pass


@dataclass
class QueryReadReturns:
    """QueryReadReturns is what QueryRead returns."""

    pass


class QueryReadReturnsRef(Ref["QueryReadReturns"]):
    """Reads a QueryReadReturns through its fields."""

    pass


QueryRead: Action[QueryReadParams, QueryReadReturnsRef] = Action("vela/query", "query.#Read", QueryReadReturnsRef)
"""The action query.#Read of vela/query."""


@dataclass
class QueryListParams:
    """QueryListParams is what QueryList takes."""

    pass


class QueryListParamsRef(Ref["QueryListParams"]):
    """Reads a QueryListParams through its fields."""

    pass


@dataclass
class QueryListReturns:
    """QueryListReturns is what QueryList returns."""

    pass


class QueryListReturnsRef(Ref["QueryListReturns"]):
    """Reads a QueryListReturns through its fields."""

    pass


QueryList: Action[QueryListParams, QueryListReturnsRef] = Action("vela/query", "query.#List", QueryListReturnsRef)
"""The action query.#List of vela/query."""


@dataclass
class QueryDeleteParams:
    """QueryDeleteParams is what QueryDelete takes."""

    pass


class QueryDeleteParamsRef(Ref["QueryDeleteParams"]):
    """Reads a QueryDeleteParams through its fields."""

    pass


@dataclass
class QueryDeleteReturns:
    """QueryDeleteReturns is what QueryDelete returns."""

    pass


class QueryDeleteReturnsRef(Ref["QueryDeleteReturns"]):
    """Reads a QueryDeleteReturns through its fields."""

    pass


QueryDelete: Action[QueryDeleteParams, QueryDeleteReturnsRef] = Action("vela/query", "query.#Delete", QueryDeleteReturnsRef)
"""The action query.#Delete of vela/query."""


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
class TerraformLoadTerraformComponentsParams:
    """TerraformLoadTerraformComponentsParams is what TerraformLoadTerraformComponents takes."""

    pass


class TerraformLoadTerraformComponentsParamsRef(Ref["TerraformLoadTerraformComponentsParams"]):
    """Reads a TerraformLoadTerraformComponentsParams through its fields."""

    pass


@dataclass
class TerraformLoadTerraformComponentsReturnsOutputs:
    components: Optional[Val[Sequence[Val[Any]]]] = None


class TerraformLoadTerraformComponentsReturnsOutputsRef(Ref["TerraformLoadTerraformComponentsReturnsOutputs"]):
    """Reads a TerraformLoadTerraformComponentsReturnsOutputs through its fields."""

    @property
    def components(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("components"))


@dataclass
class TerraformLoadTerraformComponentsReturns:
    """TerraformLoadTerraformComponentsReturns is what TerraformLoadTerraformComponents returns."""

    outputs: Optional[Val[TerraformLoadTerraformComponentsReturnsOutputs]] = None


class TerraformLoadTerraformComponentsReturnsRef(Ref["TerraformLoadTerraformComponentsReturns"]):
    """Reads a TerraformLoadTerraformComponentsReturns through its fields."""

    @property
    def outputs(self) -> TerraformLoadTerraformComponentsReturnsOutputsRef:
        return TerraformLoadTerraformComponentsReturnsOutputsRef(self._child("outputs"))


TerraformLoadTerraformComponents: Action[TerraformLoadTerraformComponentsParams, TerraformLoadTerraformComponentsReturnsRef] = Action("vela/terraform", "terraform.#LoadTerraformComponents", TerraformLoadTerraformComponentsReturnsRef)
"""The action terraform.#LoadTerraformComponents of vela/terraform."""


@dataclass
class TerraformGetConnectionStatusParamsInputs:
    componentName: Optional[Val[str]] = None


class TerraformGetConnectionStatusParamsInputsRef(Ref["TerraformGetConnectionStatusParamsInputs"]):
    """Reads a TerraformGetConnectionStatusParamsInputs through its fields."""

    @property
    def componentName(self) -> Ref[str]:
        return Ref(self._child("componentName"))


@dataclass
class TerraformGetConnectionStatusParams:
    """TerraformGetConnectionStatusParams is what TerraformGetConnectionStatus takes."""

    inputs: Optional[Val[TerraformGetConnectionStatusParamsInputs]] = None


class TerraformGetConnectionStatusParamsRef(Ref["TerraformGetConnectionStatusParams"]):
    """Reads a TerraformGetConnectionStatusParams through its fields."""

    @property
    def inputs(self) -> TerraformGetConnectionStatusParamsInputsRef:
        return TerraformGetConnectionStatusParamsInputsRef(self._child("inputs"))


@dataclass
class TerraformGetConnectionStatusReturnsOutputs:
    healthy: Optional[Val[bool]] = None


class TerraformGetConnectionStatusReturnsOutputsRef(Ref["TerraformGetConnectionStatusReturnsOutputs"]):
    """Reads a TerraformGetConnectionStatusReturnsOutputs through its fields."""

    @property
    def healthy(self) -> Ref[bool]:
        return Ref(self._child("healthy"))


@dataclass
class TerraformGetConnectionStatusReturns:
    """TerraformGetConnectionStatusReturns is what TerraformGetConnectionStatus returns."""

    outputs: Optional[Val[TerraformGetConnectionStatusReturnsOutputs]] = None


class TerraformGetConnectionStatusReturnsRef(Ref["TerraformGetConnectionStatusReturns"]):
    """Reads a TerraformGetConnectionStatusReturns through its fields."""

    @property
    def outputs(self) -> TerraformGetConnectionStatusReturnsOutputsRef:
        return TerraformGetConnectionStatusReturnsOutputsRef(self._child("outputs"))


TerraformGetConnectionStatus: Action[TerraformGetConnectionStatusParams, TerraformGetConnectionStatusReturnsRef] = Action("vela/terraform", "terraform.#GetConnectionStatus", TerraformGetConnectionStatusReturnsRef)
"""The action terraform.#GetConnectionStatus of vela/terraform."""


@dataclass
class TimeDateToTimestampParams:
    """TimeDateToTimestampParams is what TimeDateToTimestamp takes."""

    date: Optional[Val[str]] = None
    layout: Optional[Val[str]] = None


class TimeDateToTimestampParamsRef(Ref["TimeDateToTimestampParams"]):
    """Reads a TimeDateToTimestampParams through its fields."""

    @property
    def date(self) -> Ref[str]:
        return Ref(self._child("date"))

    @property
    def layout(self) -> Ref[str]:
        return Ref(self._child("layout"))


@dataclass
class TimeDateToTimestampReturns:
    """TimeDateToTimestampReturns is what TimeDateToTimestamp returns."""

    timestamp: Optional[Val[Any]] = None


class TimeDateToTimestampReturnsRef(Ref["TimeDateToTimestampReturns"]):
    """Reads a TimeDateToTimestampReturns through its fields."""

    @property
    def timestamp(self) -> Ref[Any]:
        return Ref(self._child("timestamp"))


TimeDateToTimestamp: Action[TimeDateToTimestampParams, TimeDateToTimestampReturnsRef] = Action("vela/time", "time.#DateToTimestamp", TimeDateToTimestampReturnsRef)
"""The action time.#DateToTimestamp of vela/time."""


@dataclass
class TimeTimestampToDateParams:
    """TimeTimestampToDateParams is what TimeTimestampToDate takes."""

    timestamp: Optional[Val[Any]] = None
    layout: Optional[Val[str]] = None


class TimeTimestampToDateParamsRef(Ref["TimeTimestampToDateParams"]):
    """Reads a TimeTimestampToDateParams through its fields."""

    @property
    def timestamp(self) -> Ref[Any]:
        return Ref(self._child("timestamp"))

    @property
    def layout(self) -> Ref[str]:
        return Ref(self._child("layout"))


@dataclass
class TimeTimestampToDateReturns:
    """TimeTimestampToDateReturns is what TimeTimestampToDate returns."""

    date: Optional[Val[str]] = None


class TimeTimestampToDateReturnsRef(Ref["TimeTimestampToDateReturns"]):
    """Reads a TimeTimestampToDateReturns through its fields."""

    @property
    def date(self) -> Ref[str]:
        return Ref(self._child("date"))


TimeTimestampToDate: Action[TimeTimestampToDateParams, TimeTimestampToDateReturnsRef] = Action("vela/time", "time.#TimestampToDate", TimeTimestampToDateReturnsRef)
"""The action time.#TimestampToDate of vela/time."""


@dataclass
class UtilPatchK8sObjectParams:
    """UtilPatchK8sObjectParams is what UtilPatchK8sObject takes."""

    value: Optional[Val[Mapping[str, Val[Any]]]] = None
    patch: Optional[Val[Mapping[str, Val[Any]]]] = None


class UtilPatchK8sObjectParamsRef(Ref["UtilPatchK8sObjectParams"]):
    """Reads a UtilPatchK8sObjectParams through its fields."""

    @property
    def value(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("value"))

    @property
    def patch(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("patch"))


@dataclass
class UtilPatchK8sObjectReturns:
    """UtilPatchK8sObjectReturns is what UtilPatchK8sObject returns."""

    result: Optional[Val[Mapping[str, Val[Any]]]] = None


class UtilPatchK8sObjectReturnsRef(Ref["UtilPatchK8sObjectReturns"]):
    """Reads a UtilPatchK8sObjectReturns through its fields."""

    @property
    def result(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("result"))


UtilPatchK8sObject: Action[UtilPatchK8sObjectParams, UtilPatchK8sObjectReturnsRef] = Action("vela/util", "util.#PatchK8sObject", UtilPatchK8sObjectReturnsRef)
"""The action util.#PatchK8sObject of vela/util."""


@dataclass
class UtilConvertStringParams:
    """UtilConvertStringParams is what UtilConvertString takes."""

    bt: Optional[Val[Any]] = None


class UtilConvertStringParamsRef(Ref["UtilConvertStringParams"]):
    """Reads a UtilConvertStringParams through its fields."""

    @property
    def bt(self) -> Ref[Any]:
        return Ref(self._child("bt"))


@dataclass
class UtilConvertStringReturns:
    """UtilConvertStringReturns is what UtilConvertString returns."""

    str: Optional[Val[str]] = None


class UtilConvertStringReturnsRef(Ref["UtilConvertStringReturns"]):
    """Reads a UtilConvertStringReturns through its fields."""

    @property
    def str(self) -> Ref[str]:
        return Ref(self._child("str"))


UtilConvertString: Action[UtilConvertStringParams, UtilConvertStringReturnsRef] = Action("vela/util", "util.#ConvertString", UtilConvertStringReturnsRef)
"""The action util.#ConvertString of vela/util."""


@dataclass
class UtilLogParams:
    """UtilLogParams is what UtilLog takes."""

    data: Optional[Val[Any]] = None
    level: Optional[Val[int]] = None
    source: Optional[Val[Any]] = None


class UtilLogParamsRef(Ref["UtilLogParams"]):
    """Reads a UtilLogParams through its fields."""

    @property
    def data(self) -> Ref[Any]:
        return Ref(self._child("data"))

    @property
    def level(self) -> Ref[int]:
        return Ref(self._child("level"))

    @property
    def source(self) -> Ref[Any]:
        return Ref(self._child("source"))


@dataclass
class UtilLogReturns:
    """UtilLogReturns is what UtilLog returns."""

    pass


class UtilLogReturnsRef(Ref["UtilLogReturns"]):
    """Reads a UtilLogReturns through its fields."""

    pass


UtilLog: Action[UtilLogParams, UtilLogReturnsRef] = Action("vela/util", "util.#Log", UtilLogReturnsRef)
"""The action util.#Log of vela/util."""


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
