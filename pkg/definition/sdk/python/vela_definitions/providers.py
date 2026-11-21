# Code generated from the provider packages; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .core import Action, Ref, TypeOf, Val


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
