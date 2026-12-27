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
class CompositionDiffParams:
    """CompositionDiffParams is what CompositionDiff takes."""

    desired: Optional[Val[Mapping[str, Val[Any]]]] = None
    live: Optional[Val[Any]] = None
    sets: Optional[Val[Sequence[Val[str]]]] = None


class CompositionDiffParamsRef(Ref["CompositionDiffParams"]):
    """Reads a CompositionDiffParams through its fields."""

    @property
    def desired(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("desired"))

    @property
    def live(self) -> Ref[Any]:
        return Ref(self._child("live"))

    @property
    def sets(self) -> Ref[Sequence[str]]:
        return Ref(self._child("sets"))


@dataclass
class CompositionDiffReturns:
    """CompositionDiffReturns is what CompositionDiff returns."""

    fields: Optional[Val[Sequence[Val[str]]]] = None


class CompositionDiffReturnsRef(Ref["CompositionDiffReturns"]):
    """Reads a CompositionDiffReturns through its fields."""

    @property
    def fields(self) -> Ref[Sequence[str]]:
        return Ref(self._child("fields"))


CompositionDiff: Action[CompositionDiffParams, CompositionDiffReturnsRef] = Action("vela/composition", "composition.#Diff", CompositionDiffReturnsRef)
"""The action composition.#Diff of vela/composition."""


@dataclass
class CompositionRecordParamsReplaces:
    kind: Optional[Val[str]] = None
    id: Optional[Val[Mapping[str, Val[Any]]]] = None


class CompositionRecordParamsReplacesRef(Ref["CompositionRecordParamsReplaces"]):
    """Reads a CompositionRecordParamsReplaces through its fields."""

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def id(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("id"))


@dataclass
class CompositionRecordParams:
    """CompositionRecordParams is what CompositionRecord takes."""

    kind: Optional[Val[str]] = None
    id: Optional[Val[Mapping[str, Val[Any]]]] = None
    fields: Optional[Val[Mapping[str, Val[Any]]]] = None
    at: Optional[Val[str]] = None
    desired: Optional[Val[Mapping[str, Val[Any]]]] = None
    secret: Optional[Val[Any]] = None
    replaces: Optional[Val[CompositionRecordParamsReplaces]] = None


class CompositionRecordParamsRef(Ref["CompositionRecordParams"]):
    """Reads a CompositionRecordParams through its fields."""

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def id(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("id"))

    @property
    def fields(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("fields"))

    @property
    def at(self) -> Ref[str]:
        return Ref(self._child("at"))

    @property
    def desired(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("desired"))

    @property
    def secret(self) -> Ref[Any]:
        return Ref(self._child("secret"))

    @property
    def replaces(self) -> CompositionRecordParamsReplacesRef:
        return CompositionRecordParamsReplacesRef(self._child("replaces"))


@dataclass
class CompositionRecordReturns:
    """CompositionRecordReturns is what CompositionRecord returns."""

    pass


class CompositionRecordReturnsRef(Ref["CompositionRecordReturns"]):
    """Reads a CompositionRecordReturns through its fields."""

    pass


CompositionRecord: Action[CompositionRecordParams, CompositionRecordReturnsRef] = Action("vela/composition", "composition.#Record", CompositionRecordReturnsRef)
"""The action composition.#Record of vela/composition."""


@dataclass
class CompositionForgetParams:
    """CompositionForgetParams is what CompositionForget takes."""

    kind: Optional[Val[str]] = None
    id: Optional[Val[Mapping[str, Val[Any]]]] = None


class CompositionForgetParamsRef(Ref["CompositionForgetParams"]):
    """Reads a CompositionForgetParams through its fields."""

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def id(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("id"))


@dataclass
class CompositionForgetReturns:
    """CompositionForgetReturns is what CompositionForget returns."""

    pass


class CompositionForgetReturnsRef(Ref["CompositionForgetReturns"]):
    """Reads a CompositionForgetReturns through its fields."""

    pass


CompositionForget: Action[CompositionForgetParams, CompositionForgetReturnsRef] = Action("vela/composition", "composition.#Forget", CompositionForgetReturnsRef)
"""The action composition.#Forget of vela/composition."""


@dataclass
class CompositionWriteSecretParams:
    """CompositionWriteSecretParams is what CompositionWriteSecret takes."""

    pass


class CompositionWriteSecretParamsRef(Ref["CompositionWriteSecretParams"]):
    """Reads a CompositionWriteSecretParams through its fields."""

    pass


@dataclass
class CompositionWriteSecretReturns:
    """CompositionWriteSecretReturns is what CompositionWriteSecret returns."""

    pass


class CompositionWriteSecretReturnsRef(Ref["CompositionWriteSecretReturns"]):
    """Reads a CompositionWriteSecretReturns through its fields."""

    pass


CompositionWriteSecret: Action[CompositionWriteSecretParams, CompositionWriteSecretReturnsRef] = Action("vela/composition", "composition.#WriteSecret", CompositionWriteSecretReturnsRef)
"""The action composition.#WriteSecret of vela/composition."""


@dataclass
class CompositionClaimParams:
    """CompositionClaimParams is what CompositionClaim takes."""

    kind: Optional[Val[str]] = None
    at: Optional[Val[str]] = None
    desired: Optional[Val[Mapping[str, Val[Any]]]] = None


class CompositionClaimParamsRef(Ref["CompositionClaimParams"]):
    """Reads a CompositionClaimParams through its fields."""

    @property
    def kind(self) -> Ref[str]:
        return Ref(self._child("kind"))

    @property
    def at(self) -> Ref[str]:
        return Ref(self._child("at"))

    @property
    def desired(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("desired"))


@dataclass
class CompositionClaimReturns:
    """CompositionClaimReturns is what CompositionClaim returns."""

    ok: Optional[Val[bool]] = None


class CompositionClaimReturnsRef(Ref["CompositionClaimReturns"]):
    """Reads a CompositionClaimReturns through its fields."""

    @property
    def ok(self) -> Ref[bool]:
        return Ref(self._child("ok"))


CompositionClaim: Action[CompositionClaimParams, CompositionClaimReturnsRef] = Action("vela/composition", "composition.#Claim", CompositionClaimReturnsRef)
"""The action composition.#Claim of vela/composition."""


@dataclass
class CompositionComponentParamsOutputs:
    name: Optional[Val[str]] = None
    valueFrom: Optional[Val[str]] = None


class CompositionComponentParamsOutputsRef(Ref["CompositionComponentParamsOutputs"]):
    """Reads a CompositionComponentParamsOutputs through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def valueFrom(self) -> Ref[str]:
        return Ref(self._child("valueFrom"))


@dataclass
class CompositionComponentParams:
    """CompositionComponentParams is what CompositionComponent takes."""

    name: Optional[Val[str]] = None
    type: Optional[Val[str]] = None
    properties: Optional[Val[Mapping[str, Val[Any]]]] = None
    outputs: Optional[Val[Sequence[Val[CompositionComponentParamsOutputs]]]] = None


class CompositionComponentParamsRef(Ref["CompositionComponentParams"]):
    """Reads a CompositionComponentParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def type(self) -> Ref[str]:
        return Ref(self._child("type"))

    @property
    def properties(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("properties"))

    @property
    def outputs(self) -> Ref[Sequence[CompositionComponentParamsOutputs]]:
        return Ref(self._child("outputs"))


@dataclass
class CompositionComponentReturns:
    """CompositionComponentReturns is what CompositionComponent returns."""

    settled: Optional[Val[bool]] = None
    healthy: Optional[Val[bool]] = None
    failed: Optional[Val[bool]] = None
    outputs: Optional[Val[Mapping[str, Val[Any]]]] = None
    errs: Optional[Val[Sequence[Val[str]]]] = None


class CompositionComponentReturnsRef(Ref["CompositionComponentReturns"]):
    """Reads a CompositionComponentReturns through its fields."""

    @property
    def settled(self) -> Ref[bool]:
        return Ref(self._child("settled"))

    @property
    def healthy(self) -> Ref[bool]:
        return Ref(self._child("healthy"))

    @property
    def failed(self) -> Ref[bool]:
        return Ref(self._child("failed"))

    @property
    def outputs(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("outputs"))

    @property
    def errs(self) -> Ref[Sequence[str]]:
        return Ref(self._child("errs"))


CompositionComponent: Action[CompositionComponentParams, CompositionComponentReturnsRef] = Action("vela/composition", "composition.#Component", CompositionComponentReturnsRef)
"""The action composition.#Component of vela/composition."""


@dataclass
class CompositionWaitParams:
    """CompositionWaitParams is what CompositionWait takes."""

    continue_: Optional[Val[bool]] = None
    message: Optional[Val[str]] = None


class CompositionWaitParamsRef(Ref["CompositionWaitParams"]):
    """Reads a CompositionWaitParams through its fields."""

    @property
    def continue_(self) -> Ref[bool]:
        return Ref(self._child("continue"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class CompositionWaitReturns:
    """CompositionWaitReturns is what CompositionWait returns."""

    pass


class CompositionWaitReturnsRef(Ref["CompositionWaitReturns"]):
    """Reads a CompositionWaitReturns through its fields."""

    pass


CompositionWait: Action[CompositionWaitParams, CompositionWaitReturnsRef] = Action("vela/composition", "composition.#Wait", CompositionWaitReturnsRef)
"""The action composition.#Wait of vela/composition."""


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


CompositionSecretData: SchemaType = package_schema("vela/composition", "composition.#SecretData")
"""The definition composition.#SecretData of vela/composition."""


CompositionResource: SchemaType = package_schema("vela/composition", "composition.#Resource")
"""The definition composition.#Resource of vela/composition."""


CompositionObserve: SchemaType = package_schema("vela/composition", "composition.#Observe")
"""The definition composition.#Observe of vela/composition."""


CompositionRemove: SchemaType = package_schema("vela/composition", "composition.#Remove")
"""The definition composition.#Remove of vela/composition."""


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
