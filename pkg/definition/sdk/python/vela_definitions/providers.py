# Code generated from the provider packages; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Callable, Generic, Mapping, Optional, Sequence, TypeVar

from .define import SchemaType, package_schema
from .core import Action, IntOrString, Ref, TypeOf, Val

_W = TypeVar("_W")
_WR = TypeVar("_WR")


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
    acknowledge: Optional[Val[Sequence[Val[str]]]] = None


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

    @property
    def acknowledge(self) -> Ref[Sequence[str]]:
        return Ref(self._child("acknowledge"))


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
class CrateRenderParamsRuntimeClusters:
    clusters: Optional[Val[Sequence[Val[str]]]] = None
    clusterLabelSelector: Optional[Val[Mapping[str, Val[str]]]] = None
    allowEmpty: Optional[Val[bool]] = None


class CrateRenderParamsRuntimeClustersRef(Ref["CrateRenderParamsRuntimeClusters"]):
    """Reads a CrateRenderParamsRuntimeClusters through its fields."""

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
    runtimeClusters: Optional[Val[CrateRenderParamsRuntimeClusters]] = None
    placement: Optional[Val[CrateRenderParamsPlacement]] = None
    parameters: Optional[Val[Mapping[str, Val[Any]]]] = None
    onlyLines: Optional[Val[Sequence[Val[str]]]] = None
    skipLines: Optional[Val[Sequence[Val[str]]]] = None
    lines: Optional[Val[Mapping[str, Val[bool]]]] = None
    deprecatedLines: Optional[Val[Mapping[str, Val[str]]]] = None
    auxiliary: Optional[Val[bool]] = None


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
    def runtimeClusters(self) -> CrateRenderParamsRuntimeClustersRef:
        return CrateRenderParamsRuntimeClustersRef(self._child("runtimeClusters"))

    @property
    def placement(self) -> CrateRenderParamsPlacementRef:
        return CrateRenderParamsPlacementRef(self._child("placement"))

    @property
    def parameters(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("parameters"))

    @property
    def onlyLines(self) -> Ref[Sequence[str]]:
        return Ref(self._child("onlyLines"))

    @property
    def skipLines(self) -> Ref[Sequence[str]]:
        return Ref(self._child("skipLines"))

    @property
    def lines(self) -> Ref[Mapping[str, bool]]:
        return Ref(self._child("lines"))

    @property
    def deprecatedLines(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("deprecatedLines"))

    @property
    def auxiliary(self) -> Ref[bool]:
        return Ref(self._child("auxiliary"))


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
class FleetGetClusterParams:
    """FleetGetClusterParams is what FleetGetCluster takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class FleetGetClusterParamsRef(Ref["FleetGetClusterParams"]):
    """Reads a FleetGetClusterParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class FleetGetClusterReturns:
    """FleetGetClusterReturns is what FleetGetCluster returns."""

    found: Optional[Val[bool]] = None


class FleetGetClusterReturnsRef(Ref["FleetGetClusterReturns"]):
    """Reads a FleetGetClusterReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))


FleetGetCluster: Action[FleetGetClusterParams, FleetGetClusterReturnsRef] = Action("vela/fleet", "fleet.#GetCluster", FleetGetClusterReturnsRef)
"""The action fleet.#GetCluster of vela/fleet."""


@dataclass
class FleetListClustersParams:
    """FleetListClustersParams is what FleetListClusters takes."""

    namespace: Optional[Val[str]] = None
    labels: Optional[Val[Mapping[str, Val[str]]]] = None


class FleetListClustersParamsRef(Ref["FleetListClustersParams"]):
    """Reads a FleetListClustersParams through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def labels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("labels"))


@dataclass
class FleetListClustersReturns:
    """FleetListClustersReturns is what FleetListClusters returns."""

    clusters: Optional[Val[Sequence[Val[Any]]]] = None


class FleetListClustersReturnsRef(Ref["FleetListClustersReturns"]):
    """Reads a FleetListClustersReturns through its fields."""

    @property
    def clusters(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("clusters"))


FleetListClusters: Action[FleetListClustersParams, FleetListClustersReturnsRef] = Action("vela/fleet", "fleet.#ListClusters", FleetListClustersReturnsRef)
"""The action fleet.#ListClusters of vela/fleet."""


@dataclass
class FleetGetBlueprintParams:
    """FleetGetBlueprintParams is what FleetGetBlueprint takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class FleetGetBlueprintParamsRef(Ref["FleetGetBlueprintParams"]):
    """Reads a FleetGetBlueprintParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class FleetGetBlueprintReturnsRevisions:
    name: Optional[Val[str]] = None
    version: Optional[Val[str]] = None


class FleetGetBlueprintReturnsRevisionsRef(Ref["FleetGetBlueprintReturnsRevisions"]):
    """Reads a FleetGetBlueprintReturnsRevisions through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def version(self) -> Ref[str]:
        return Ref(self._child("version"))


@dataclass
class FleetGetBlueprintReturns:
    """FleetGetBlueprintReturns is what FleetGetBlueprint returns."""

    found: Optional[Val[bool]] = None
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    latestRevision: Optional[Val[str]] = None
    revisions: Optional[Val[Sequence[Val[FleetGetBlueprintReturnsRevisions]]]] = None


class FleetGetBlueprintReturnsRef(Ref["FleetGetBlueprintReturns"]):
    """Reads a FleetGetBlueprintReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def latestRevision(self) -> Ref[str]:
        return Ref(self._child("latestRevision"))

    @property
    def revisions(self) -> Ref[Sequence[FleetGetBlueprintReturnsRevisions]]:
        return Ref(self._child("revisions"))


FleetGetBlueprint: Action[FleetGetBlueprintParams, FleetGetBlueprintReturnsRef] = Action("vela/fleet", "fleet.#GetBlueprint", FleetGetBlueprintReturnsRef)
"""The action fleet.#GetBlueprint of vela/fleet."""


@dataclass
class FleetCurrentRolloutParams:
    """FleetCurrentRolloutParams is what FleetCurrentRollout takes."""

    pass


class FleetCurrentRolloutParamsRef(Ref["FleetCurrentRolloutParams"]):
    """Reads a FleetCurrentRolloutParams through its fields."""

    pass


@dataclass
class FleetCurrentRolloutReturns:
    """FleetCurrentRolloutReturns is what FleetCurrentRollout returns."""

    pass


class FleetCurrentRolloutReturnsRef(Ref["FleetCurrentRolloutReturns"]):
    """Reads a FleetCurrentRolloutReturns through its fields."""

    pass


FleetCurrentRollout: Action[FleetCurrentRolloutParams, FleetCurrentRolloutReturnsRef] = Action("vela/fleet", "fleet.#CurrentRollout", FleetCurrentRolloutReturnsRef)
"""The action fleet.#CurrentRollout of vela/fleet."""


@dataclass
class FleetSelectClustersParams:
    """FleetSelectClustersParams is what FleetSelectClusters takes."""

    matchLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    maxClusters: Optional[Val[int]] = None


class FleetSelectClustersParamsRef(Ref["FleetSelectClustersParams"]):
    """Reads a FleetSelectClustersParams through its fields."""

    @property
    def matchLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("matchLabels"))

    @property
    def maxClusters(self) -> Ref[int]:
        return Ref(self._child("maxClusters"))


@dataclass
class FleetSelectClustersReturns:
    """FleetSelectClustersReturns is what FleetSelectClusters returns."""

    pass


class FleetSelectClustersReturnsRef(Ref["FleetSelectClustersReturns"]):
    """Reads a FleetSelectClustersReturns through its fields."""

    pass


FleetSelectClusters: Action[FleetSelectClustersParams, FleetSelectClustersReturnsRef] = Action("vela/fleet", "fleet.#SelectClusters", FleetSelectClustersReturnsRef)
"""The action fleet.#SelectClusters of vela/fleet."""


@dataclass
class FleetMoveClustersParams:
    """FleetMoveClustersParams is what FleetMoveClusters takes."""

    clusters: Optional[Val[Sequence[Val[str]]]] = None
    timeout: Optional[Val[str]] = None


class FleetMoveClustersParamsRef(Ref["FleetMoveClustersParams"]):
    """Reads a FleetMoveClustersParams through its fields."""

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))

    @property
    def timeout(self) -> Ref[str]:
        return Ref(self._child("timeout"))


@dataclass
class FleetMoveClustersReturns:
    """FleetMoveClustersReturns is what FleetMoveClusters returns."""

    pass


class FleetMoveClustersReturnsRef(Ref["FleetMoveClustersReturns"]):
    """Reads a FleetMoveClustersReturns through its fields."""

    pass


FleetMoveClusters: Action[FleetMoveClustersParams, FleetMoveClustersReturnsRef] = Action("vela/fleet", "fleet.#MoveClusters", FleetMoveClustersReturnsRef)
"""The action fleet.#MoveClusters of vela/fleet."""


@dataclass
class FleetWaitClustersParams:
    """FleetWaitClustersParams is what FleetWaitClusters takes."""

    clusters: Optional[Val[Sequence[Val[str]]]] = None
    timeout: Optional[Val[str]] = None
    healthyFor: Optional[Val[str]] = None


class FleetWaitClustersParamsRef(Ref["FleetWaitClustersParams"]):
    """Reads a FleetWaitClustersParams through its fields."""

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))

    @property
    def timeout(self) -> Ref[str]:
        return Ref(self._child("timeout"))

    @property
    def healthyFor(self) -> Ref[str]:
        return Ref(self._child("healthyFor"))


@dataclass
class FleetWaitClustersReturns:
    """FleetWaitClustersReturns is what FleetWaitClusters returns."""

    pass


class FleetWaitClustersReturnsRef(Ref["FleetWaitClustersReturns"]):
    """Reads a FleetWaitClustersReturns through its fields."""

    pass


FleetWaitClusters: Action[FleetWaitClustersParams, FleetWaitClustersReturnsRef] = Action("vela/fleet", "fleet.#WaitClusters", FleetWaitClustersReturnsRef)
"""The action fleet.#WaitClusters of vela/fleet."""


@dataclass
class FleetRollClustersParams:
    """FleetRollClustersParams is what FleetRollClusters takes."""

    matchLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    maxClusters: Optional[Val[int]] = None
    batchSize: Optional[Val[int]] = None
    timeout: Optional[Val[str]] = None
    healthyFor: Optional[Val[str]] = None


class FleetRollClustersParamsRef(Ref["FleetRollClustersParams"]):
    """Reads a FleetRollClustersParams through its fields."""

    @property
    def matchLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("matchLabels"))

    @property
    def maxClusters(self) -> Ref[int]:
        return Ref(self._child("maxClusters"))

    @property
    def batchSize(self) -> Ref[int]:
        return Ref(self._child("batchSize"))

    @property
    def timeout(self) -> Ref[str]:
        return Ref(self._child("timeout"))

    @property
    def healthyFor(self) -> Ref[str]:
        return Ref(self._child("healthyFor"))


@dataclass
class FleetRollClustersReturns:
    """FleetRollClustersReturns is what FleetRollClusters returns."""

    pass


class FleetRollClustersReturnsRef(Ref["FleetRollClustersReturns"]):
    """Reads a FleetRollClustersReturns through its fields."""

    pass


FleetRollClusters: Action[FleetRollClustersParams, FleetRollClustersReturnsRef] = Action("vela/fleet", "fleet.#RollClusters", FleetRollClustersReturnsRef)
"""The action fleet.#RollClusters of vela/fleet."""


@dataclass
class FleetUndoRolloutParams:
    """FleetUndoRolloutParams is what FleetUndoRollout takes."""

    clusters: Optional[Val[Sequence[Val[str]]]] = None
    timeout: Optional[Val[str]] = None


class FleetUndoRolloutParamsRef(Ref["FleetUndoRolloutParams"]):
    """Reads a FleetUndoRolloutParams through its fields."""

    @property
    def clusters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("clusters"))

    @property
    def timeout(self) -> Ref[str]:
        return Ref(self._child("timeout"))


@dataclass
class FleetUndoRolloutReturns:
    """FleetUndoRolloutReturns is what FleetUndoRollout returns."""

    pass


class FleetUndoRolloutReturnsRef(Ref["FleetUndoRolloutReturns"]):
    """Reads a FleetUndoRolloutReturns through its fields."""

    pass


FleetUndoRollout: Action[FleetUndoRolloutParams, FleetUndoRolloutReturnsRef] = Action("vela/fleet", "fleet.#UndoRollout", FleetUndoRolloutReturnsRef)
"""The action fleet.#UndoRollout of vela/fleet."""


@dataclass
class FleetStartRolloutParams:
    """FleetStartRolloutParams is what FleetStartRollout takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    blueprint: Optional[Val[str]] = None
    revision: Optional[Val[str]] = None
    strategy: Optional[Val[str]] = None
    matchLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    breakRequirements: Optional[Val[bool]] = None


class FleetStartRolloutParamsRef(Ref["FleetStartRolloutParams"]):
    """Reads a FleetStartRolloutParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def blueprint(self) -> Ref[str]:
        return Ref(self._child("blueprint"))

    @property
    def revision(self) -> Ref[str]:
        return Ref(self._child("revision"))

    @property
    def strategy(self) -> Ref[str]:
        return Ref(self._child("strategy"))

    @property
    def matchLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("matchLabels"))

    @property
    def breakRequirements(self) -> Ref[bool]:
        return Ref(self._child("breakRequirements"))


@dataclass
class FleetStartRolloutReturns:
    """FleetStartRolloutReturns is what FleetStartRollout returns."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class FleetStartRolloutReturnsRef(Ref["FleetStartRolloutReturns"]):
    """Reads a FleetStartRolloutReturns through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


FleetStartRollout: Action[FleetStartRolloutParams, FleetStartRolloutReturnsRef] = Action("vela/fleet", "fleet.#StartRollout", FleetStartRolloutReturnsRef)
"""The action fleet.#StartRollout of vela/fleet."""


@dataclass
class FleetGetRolloutParams:
    """FleetGetRolloutParams is what FleetGetRollout takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class FleetGetRolloutParamsRef(Ref["FleetGetRolloutParams"]):
    """Reads a FleetGetRolloutParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class FleetGetRolloutReturns:
    """FleetGetRolloutReturns is what FleetGetRollout returns."""

    found: Optional[Val[bool]] = None
    over: Optional[Val[bool]] = None


class FleetGetRolloutReturnsRef(Ref["FleetGetRolloutReturns"]):
    """Reads a FleetGetRolloutReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def over(self) -> Ref[bool]:
        return Ref(self._child("over"))


FleetGetRollout: Action[FleetGetRolloutParams, FleetGetRolloutReturnsRef] = Action("vela/fleet", "fleet.#GetRollout", FleetGetRolloutReturnsRef)
"""The action fleet.#GetRollout of vela/fleet."""


@dataclass
class FleetWaitRolloutParams:
    """FleetWaitRolloutParams is what FleetWaitRollout takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class FleetWaitRolloutParamsRef(Ref["FleetWaitRolloutParams"]):
    """Reads a FleetWaitRolloutParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class FleetWaitRolloutReturns:
    """FleetWaitRolloutReturns is what FleetWaitRollout returns."""

    found: Optional[Val[bool]] = None
    over: Optional[Val[bool]] = None


class FleetWaitRolloutReturnsRef(Ref["FleetWaitRolloutReturns"]):
    """Reads a FleetWaitRolloutReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def over(self) -> Ref[bool]:
        return Ref(self._child("over"))


FleetWaitRollout: Action[FleetWaitRolloutParams, FleetWaitRolloutReturnsRef] = Action("vela/fleet", "fleet.#WaitRollout", FleetWaitRolloutReturnsRef)
"""The action fleet.#WaitRollout of vela/fleet."""


@dataclass
class FleetRunRolloutParams:
    """FleetRunRolloutParams is what FleetRunRollout takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    blueprint: Optional[Val[str]] = None
    revision: Optional[Val[str]] = None
    strategy: Optional[Val[str]] = None
    matchLabels: Optional[Val[Mapping[str, Val[str]]]] = None
    breakRequirements: Optional[Val[bool]] = None


class FleetRunRolloutParamsRef(Ref["FleetRunRolloutParams"]):
    """Reads a FleetRunRolloutParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def blueprint(self) -> Ref[str]:
        return Ref(self._child("blueprint"))

    @property
    def revision(self) -> Ref[str]:
        return Ref(self._child("revision"))

    @property
    def strategy(self) -> Ref[str]:
        return Ref(self._child("strategy"))

    @property
    def matchLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("matchLabels"))

    @property
    def breakRequirements(self) -> Ref[bool]:
        return Ref(self._child("breakRequirements"))


@dataclass
class FleetRunRolloutReturns:
    """FleetRunRolloutReturns is what FleetRunRollout returns."""

    found: Optional[Val[bool]] = None
    over: Optional[Val[bool]] = None


class FleetRunRolloutReturnsRef(Ref["FleetRunRolloutReturns"]):
    """Reads a FleetRunRolloutReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def over(self) -> Ref[bool]:
        return Ref(self._child("over"))


FleetRunRollout: Action[FleetRunRolloutParams, FleetRunRolloutReturnsRef] = Action("vela/fleet", "fleet.#RunRollout", FleetRunRolloutReturnsRef)
"""The action fleet.#RunRollout of vela/fleet."""


@dataclass
class FleetGetPoolParams:
    """FleetGetPoolParams is what FleetGetPool takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class FleetGetPoolParamsRef(Ref["FleetGetPoolParams"]):
    """Reads a FleetGetPoolParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class FleetGetPoolReturns:
    """FleetGetPoolReturns is what FleetGetPool returns."""

    found: Optional[Val[bool]] = None


class FleetGetPoolReturnsRef(Ref["FleetGetPoolReturns"]):
    """Reads a FleetGetPoolReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))


FleetGetPool: Action[FleetGetPoolParams, FleetGetPoolReturnsRef] = Action("vela/fleet", "fleet.#GetPool", FleetGetPoolReturnsRef)
"""The action fleet.#GetPool of vela/fleet."""


@dataclass
class FleetListPoolsParams:
    """FleetListPoolsParams is what FleetListPools takes."""

    namespace: Optional[Val[str]] = None
    labels: Optional[Val[Mapping[str, Val[str]]]] = None


class FleetListPoolsParamsRef(Ref["FleetListPoolsParams"]):
    """Reads a FleetListPoolsParams through its fields."""

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def labels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("labels"))


@dataclass
class FleetListPoolsReturns:
    """FleetListPoolsReturns is what FleetListPools returns."""

    pools: Optional[Val[Sequence[Val[Any]]]] = None


class FleetListPoolsReturnsRef(Ref["FleetListPoolsReturns"]):
    """Reads a FleetListPoolsReturns through its fields."""

    @property
    def pools(self) -> Ref[Sequence[Any]]:
        return Ref(self._child("pools"))


FleetListPools: Action[FleetListPoolsParams, FleetListPoolsReturnsRef] = Action("vela/fleet", "fleet.#ListPools", FleetListPoolsReturnsRef)
"""The action fleet.#ListPools of vela/fleet."""


@dataclass
class FleetScalePoolParams:
    """FleetScalePoolParams is what FleetScalePool takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    replicas: Optional[Val[int]] = None


class FleetScalePoolParamsRef(Ref["FleetScalePoolParams"]):
    """Reads a FleetScalePoolParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def replicas(self) -> Ref[int]:
        return Ref(self._child("replicas"))


@dataclass
class FleetScalePoolReturns:
    """FleetScalePoolReturns is what FleetScalePool returns."""

    found: Optional[Val[bool]] = None


class FleetScalePoolReturnsRef(Ref["FleetScalePoolReturns"]):
    """Reads a FleetScalePoolReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))


FleetScalePool: Action[FleetScalePoolParams, FleetScalePoolReturnsRef] = Action("vela/fleet", "fleet.#ScalePool", FleetScalePoolReturnsRef)
"""The action fleet.#ScalePool of vela/fleet."""


@dataclass
class FleetWaitPoolParams:
    """FleetWaitPoolParams is what FleetWaitPool takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None


class FleetWaitPoolParamsRef(Ref["FleetWaitPoolParams"]):
    """Reads a FleetWaitPoolParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))


@dataclass
class FleetWaitPoolReturns:
    """FleetWaitPoolReturns is what FleetWaitPool returns."""

    found: Optional[Val[bool]] = None


class FleetWaitPoolReturnsRef(Ref["FleetWaitPoolReturns"]):
    """Reads a FleetWaitPoolReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))


FleetWaitPool: Action[FleetWaitPoolParams, FleetWaitPoolReturnsRef] = Action("vela/fleet", "fleet.#WaitPool", FleetWaitPoolReturnsRef)
"""The action fleet.#WaitPool of vela/fleet."""


@dataclass
class FleetScalePoolAndWaitParams:
    """FleetScalePoolAndWaitParams is what FleetScalePoolAndWait takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    replicas: Optional[Val[int]] = None


class FleetScalePoolAndWaitParamsRef(Ref["FleetScalePoolAndWaitParams"]):
    """Reads a FleetScalePoolAndWaitParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def replicas(self) -> Ref[int]:
        return Ref(self._child("replicas"))


@dataclass
class FleetScalePoolAndWaitReturns:
    """FleetScalePoolAndWaitReturns is what FleetScalePoolAndWait returns."""

    found: Optional[Val[bool]] = None


class FleetScalePoolAndWaitReturnsRef(Ref["FleetScalePoolAndWaitReturns"]):
    """Reads a FleetScalePoolAndWaitReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))


FleetScalePoolAndWait: Action[FleetScalePoolAndWaitParams, FleetScalePoolAndWaitReturnsRef] = Action("vela/fleet", "fleet.#ScalePoolAndWait", FleetScalePoolAndWaitReturnsRef)
"""The action fleet.#ScalePoolAndWait of vela/fleet."""


@dataclass
class FleetReplaceMemberParams:
    """FleetReplaceMemberParams is what FleetReplaceMember takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    member: Optional[Val[str]] = None
    index: Optional[Val[int]] = None


class FleetReplaceMemberParamsRef(Ref["FleetReplaceMemberParams"]):
    """Reads a FleetReplaceMemberParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def member(self) -> Ref[str]:
        return Ref(self._child("member"))

    @property
    def index(self) -> Ref[int]:
        return Ref(self._child("index"))


@dataclass
class FleetReplaceMemberReturns:
    """FleetReplaceMemberReturns is what FleetReplaceMember returns."""

    found: Optional[Val[bool]] = None
    member: Optional[Val[str]] = None
    gone: Optional[Val[bool]] = None


class FleetReplaceMemberReturnsRef(Ref["FleetReplaceMemberReturns"]):
    """Reads a FleetReplaceMemberReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def member(self) -> Ref[str]:
        return Ref(self._child("member"))

    @property
    def gone(self) -> Ref[bool]:
        return Ref(self._child("gone"))


FleetReplaceMember: Action[FleetReplaceMemberParams, FleetReplaceMemberReturnsRef] = Action("vela/fleet", "fleet.#ReplaceMember", FleetReplaceMemberReturnsRef)
"""The action fleet.#ReplaceMember of vela/fleet."""


@dataclass
class FleetReplaceMemberAndWaitParams:
    """FleetReplaceMemberAndWaitParams is what FleetReplaceMemberAndWait takes."""

    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    member: Optional[Val[str]] = None
    index: Optional[Val[int]] = None


class FleetReplaceMemberAndWaitParamsRef(Ref["FleetReplaceMemberAndWaitParams"]):
    """Reads a FleetReplaceMemberAndWaitParams through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def member(self) -> Ref[str]:
        return Ref(self._child("member"))

    @property
    def index(self) -> Ref[int]:
        return Ref(self._child("index"))


@dataclass
class FleetReplaceMemberAndWaitReturns:
    """FleetReplaceMemberAndWaitReturns is what FleetReplaceMemberAndWait returns."""

    found: Optional[Val[bool]] = None
    member: Optional[Val[str]] = None
    gone: Optional[Val[bool]] = None


class FleetReplaceMemberAndWaitReturnsRef(Ref["FleetReplaceMemberAndWaitReturns"]):
    """Reads a FleetReplaceMemberAndWaitReturns through its fields."""

    @property
    def found(self) -> Ref[bool]:
        return Ref(self._child("found"))

    @property
    def member(self) -> Ref[str]:
        return Ref(self._child("member"))

    @property
    def gone(self) -> Ref[bool]:
        return Ref(self._child("gone"))


FleetReplaceMemberAndWait: Action[FleetReplaceMemberAndWaitParams, FleetReplaceMemberAndWaitReturnsRef] = Action("vela/fleet", "fleet.#ReplaceMemberAndWait", FleetReplaceMemberAndWaitReturnsRef)
"""The action fleet.#ReplaceMemberAndWait of vela/fleet."""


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
class HelmRenderParamsOptionsPostRenderCue:
    template: Optional[Val[str]] = None


class HelmRenderParamsOptionsPostRenderCueRef(Ref["HelmRenderParamsOptionsPostRenderCue"]):
    """Reads a HelmRenderParamsOptionsPostRenderCue through its fields."""

    @property
    def template(self) -> Ref[str]:
        return Ref(self._child("template"))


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
class HelmRenderParamsOptionsPostRender:
    cue: Optional[Val[HelmRenderParamsOptionsPostRenderCue]] = None
    kustomize: Optional[Val[HelmRenderParamsOptionsPostRenderKustomize]] = None


class HelmRenderParamsOptionsPostRenderRef(Ref["HelmRenderParamsOptionsPostRender"]):
    """Reads a HelmRenderParamsOptionsPostRender through its fields."""

    @property
    def cue_(self) -> HelmRenderParamsOptionsPostRenderCueRef:
        return HelmRenderParamsOptionsPostRenderCueRef(self._child("cue"))

    @property
    def kustomize(self) -> HelmRenderParamsOptionsPostRenderKustomizeRef:
        return HelmRenderParamsOptionsPostRenderKustomizeRef(self._child("kustomize"))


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


@dataclass
class KubeApplyParamsOf(Generic[_W]):
    """KubeApplyParams with its value a W."""

    cluster: Optional[Val[str]] = None
    value: Optional[Val[_W]] = None
    patch: Optional[Val[Mapping[str, Val[Any]]]] = None


class KubeApplyReturnsOf(Ref["KubeApplyReturns"], Generic[_WR]):
    """Reads what KubeApply.of returns, its value through WR."""

    __slots__ = ("_at",)

    def __init__(self, path: str, at: Callable[[str], _WR]) -> None:
        super().__init__(path)
        self._at = at

    @property
    def value(self) -> _WR:
        return self._at(self._child("value"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


class KubeApplyAction(Action[KubeApplyParams, KubeApplyReturnsRef]):
    """KubeApply, which of types the resource it takes and returns."""

    def of(self, at: Callable[[str], _WR]) -> Action[KubeApplyParamsOf[Any], KubeApplyReturnsOf[_WR]]:
        """KubeApply taking and returning a resource, read through at: of(DeploymentRef)."""
        return Action(self.pkg, self.action, lambda path: KubeApplyReturnsOf(path, at))


KubeApply: KubeApplyAction = KubeApplyAction("vela/kube", "kube.#Apply", KubeApplyReturnsRef)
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


@dataclass
class KubeReadParamsOf(Generic[_W]):
    """KubeReadParams with its value a W."""

    cluster: Optional[Val[str]] = None
    value: Optional[Val[_W]] = None


class KubeReadReturnsOf(Ref["KubeReadReturns"], Generic[_WR]):
    """Reads what KubeRead.of returns, its value through WR."""

    __slots__ = ("_at",)

    def __init__(self, path: str, at: Callable[[str], _WR]) -> None:
        super().__init__(path)
        self._at = at

    @property
    def value(self) -> _WR:
        return self._at(self._child("value"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


class KubeReadAction(Action[KubeReadParams, KubeReadReturnsRef]):
    """KubeRead, which of types the resource it takes and returns."""

    def of(self, at: Callable[[str], _WR]) -> Action[KubeReadParamsOf[Any], KubeReadReturnsOf[_WR]]:
        """KubeRead taking and returning a resource, read through at: of(DeploymentRef)."""
        return Action(self.pkg, self.action, lambda path: KubeReadReturnsOf(path, at))


KubeRead: KubeReadAction = KubeReadAction("vela/kube", "kube.#Read", KubeReadReturnsRef)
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
class OperationDispatchParamsSelector:
    componentType: Optional[Val[str]] = None
    matchLabels: Optional[Val[Mapping[str, Val[str]]]] = None


class OperationDispatchParamsSelectorRef(Ref["OperationDispatchParamsSelector"]):
    """Reads a OperationDispatchParamsSelector through its fields."""

    @property
    def componentType(self) -> Ref[str]:
        return Ref(self._child("componentType"))

    @property
    def matchLabels(self) -> Ref[Mapping[str, str]]:
        return Ref(self._child("matchLabels"))


@dataclass
class OperationDispatchParams:
    """OperationDispatchParams is what OperationDispatch takes."""

    selector: Optional[Val[OperationDispatchParamsSelector]] = None
    template: Optional[Val[str]] = None
    cluster: Optional[Val[str]] = None
    parameters: Optional[Val[Mapping[str, Val[Any]]]] = None
    inheritParameters: Optional[Val[Sequence[Val[str]]]] = None
    onChildFailure: Optional[Val[Any]] = None
    onMissing: Optional[Val[str]] = None
    retention: Optional[Val[Mapping[str, Val[Any]]]] = None


class OperationDispatchParamsRef(Ref["OperationDispatchParams"]):
    """Reads a OperationDispatchParams through its fields."""

    @property
    def selector(self) -> OperationDispatchParamsSelectorRef:
        return OperationDispatchParamsSelectorRef(self._child("selector"))

    @property
    def template(self) -> Ref[str]:
        return Ref(self._child("template"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def parameters(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("parameters"))

    @property
    def inheritParameters(self) -> Ref[Sequence[str]]:
        return Ref(self._child("inheritParameters"))

    @property
    def onChildFailure(self) -> Ref[Any]:
        return Ref(self._child("onChildFailure"))

    @property
    def onMissing(self) -> Ref[str]:
        return Ref(self._child("onMissing"))

    @property
    def retention(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("retention"))


@dataclass
class OperationDispatchReturnsChildren:
    name: Optional[Val[str]] = None
    step: Optional[Val[str]] = None
    template: Optional[Val[str]] = None
    component: Optional[Val[str]] = None
    cluster: Optional[Val[str]] = None
    phase: Optional[Val[str]] = None
    message: Optional[Val[str]] = None


class OperationDispatchReturnsChildrenRef(Ref["OperationDispatchReturnsChildren"]):
    """Reads a OperationDispatchReturnsChildren through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def step(self) -> Ref[str]:
        return Ref(self._child("step"))

    @property
    def template(self) -> Ref[str]:
        return Ref(self._child("template"))

    @property
    def component(self) -> Ref[str]:
        return Ref(self._child("component"))

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def phase(self) -> Ref[str]:
        return Ref(self._child("phase"))

    @property
    def message(self) -> Ref[str]:
        return Ref(self._child("message"))


@dataclass
class OperationDispatchReturns:
    """OperationDispatchReturns is what OperationDispatch returns."""

    succeeded: Optional[Val[int]] = None
    failed: Optional[Val[int]] = None
    children: Optional[Val[Sequence[Val[OperationDispatchReturnsChildren]]]] = None


class OperationDispatchReturnsRef(Ref["OperationDispatchReturns"]):
    """Reads a OperationDispatchReturns through its fields."""

    @property
    def succeeded(self) -> Ref[int]:
        return Ref(self._child("succeeded"))

    @property
    def failed(self) -> Ref[int]:
        return Ref(self._child("failed"))

    @property
    def children(self) -> Ref[Sequence[OperationDispatchReturnsChildren]]:
        return Ref(self._child("children"))


OperationDispatch: Action[OperationDispatchParams, OperationDispatchReturnsRef] = Action("vela/operation", "operation.#Dispatch", OperationDispatchReturnsRef)
"""The action operation.#Dispatch of vela/operation."""


@dataclass
class OperationControlWorkflowParams:
    """OperationControlWorkflowParams is what OperationControlWorkflow takes."""

    action: Optional[Val[str]] = None
    step: Optional[Val[str]] = None


class OperationControlWorkflowParamsRef(Ref["OperationControlWorkflowParams"]):
    """Reads a OperationControlWorkflowParams through its fields."""

    @property
    def action(self) -> Ref[str]:
        return Ref(self._child("action"))

    @property
    def step(self) -> Ref[str]:
        return Ref(self._child("step"))


@dataclass
class OperationControlWorkflowReturns:
    """OperationControlWorkflowReturns is what OperationControlWorkflow returns."""

    pass


class OperationControlWorkflowReturnsRef(Ref["OperationControlWorkflowReturns"]):
    """Reads a OperationControlWorkflowReturns through its fields."""

    pass


OperationControlWorkflow: Action[OperationControlWorkflowParams, OperationControlWorkflowReturnsRef] = Action("vela/operation", "operation.#ControlWorkflow", OperationControlWorkflowReturnsRef)
"""The action operation.#ControlWorkflow of vela/operation."""


@dataclass
class OperationMigrateComponentParams:
    """OperationMigrateComponentParams is what OperationMigrateComponent takes."""

    pass


class OperationMigrateComponentParamsRef(Ref["OperationMigrateComponentParams"]):
    """Reads a OperationMigrateComponentParams through its fields."""

    pass


@dataclass
class OperationMigrateComponentReturns:
    """OperationMigrateComponentReturns is what OperationMigrateComponent returns."""

    pass


class OperationMigrateComponentReturnsRef(Ref["OperationMigrateComponentReturns"]):
    """Reads a OperationMigrateComponentReturns through its fields."""

    pass


OperationMigrateComponent: Action[OperationMigrateComponentParams, OperationMigrateComponentReturnsRef] = Action("vela/operation", "operation.#MigrateComponent", OperationMigrateComponentReturnsRef)
"""The action operation.#MigrateComponent of vela/operation."""


@dataclass
class OperationRemoveTargetParams:
    """OperationRemoveTargetParams is what OperationRemoveTarget takes."""

    pass


class OperationRemoveTargetParamsRef(Ref["OperationRemoveTargetParams"]):
    """Reads a OperationRemoveTargetParams through its fields."""

    pass


@dataclass
class OperationRemoveTargetReturns:
    """OperationRemoveTargetReturns is what OperationRemoveTarget returns."""

    pass


class OperationRemoveTargetReturnsRef(Ref["OperationRemoveTargetReturns"]):
    """Reads a OperationRemoveTargetReturns through its fields."""

    pass


OperationRemoveTarget: Action[OperationRemoveTargetParams, OperationRemoveTargetReturnsRef] = Action("vela/operation", "operation.#RemoveTarget", OperationRemoveTargetReturnsRef)
"""The action operation.#RemoveTarget of vela/operation."""


@dataclass
class OperationUpgradeAddonParams:
    """OperationUpgradeAddonParams is what OperationUpgradeAddon takes."""

    pass


class OperationUpgradeAddonParamsRef(Ref["OperationUpgradeAddonParams"]):
    """Reads a OperationUpgradeAddonParams through its fields."""

    pass


@dataclass
class OperationUpgradeAddonReturns:
    """OperationUpgradeAddonReturns is what OperationUpgradeAddon returns."""

    pass


class OperationUpgradeAddonReturnsRef(Ref["OperationUpgradeAddonReturns"]):
    """Reads a OperationUpgradeAddonReturns through its fields."""

    pass


OperationUpgradeAddon: Action[OperationUpgradeAddonParams, OperationUpgradeAddonReturnsRef] = Action("vela/operation", "operation.#UpgradeAddon", OperationUpgradeAddonReturnsRef)
"""The action operation.#UpgradeAddon of vela/operation."""


@dataclass
class OperationWriteStatusParams:
    """OperationWriteStatusParams is what OperationWriteStatus takes."""

    patch: Optional[Val[Mapping[str, Val[Any]]]] = None


class OperationWriteStatusParamsRef(Ref["OperationWriteStatusParams"]):
    """Reads a OperationWriteStatusParams through its fields."""

    @property
    def patch(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("patch"))


@dataclass
class OperationWriteStatusReturns:
    """OperationWriteStatusReturns is what OperationWriteStatus returns."""

    pass


class OperationWriteStatusReturnsRef(Ref["OperationWriteStatusReturns"]):
    """Reads a OperationWriteStatusReturns through its fields."""

    pass


OperationWriteStatus: Action[OperationWriteStatusParams, OperationWriteStatusReturnsRef] = Action("vela/operation", "operation.#WriteStatus", OperationWriteStatusReturnsRef)
"""The action operation.#WriteStatus of vela/operation."""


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
    err: Optional[Val[str]] = None


class QueryListResourcesInAppReturnsRef(Ref["QueryListResourcesInAppReturns"]):
    """Reads a QueryListResourcesInAppReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[QueryListResourcesInAppReturnsList]]:
        return Ref(self._child("list"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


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
    err: Optional[Val[str]] = None


class QueryListAppliedResourcesReturnsRef(Ref["QueryListAppliedResourcesReturns"]):
    """Reads a QueryListAppliedResourcesReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[QueryListAppliedResourcesReturnsList]]:
        return Ref(self._child("list"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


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
    err: Optional[Val[str]] = None


class QueryCollectPodsReturnsRef(Ref["QueryCollectPodsReturns"]):
    """Reads a QueryCollectPodsReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("list"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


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
    err: Optional[Val[str]] = None


class QueryCollectServicesReturnsRef(Ref["QueryCollectServicesReturns"]):
    """Reads a QueryCollectServicesReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("list"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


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
    err: Optional[Val[str]] = None


class QuerySearchEventsReturnsRef(Ref["QuerySearchEventsReturns"]):
    """Reads a QuerySearchEventsReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("list"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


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
class QueryGetApplicationTreeParamsAppFilter:
    cluster: Optional[Val[str]] = None
    clusterNamespace: Optional[Val[str]] = None
    components: Optional[Val[Sequence[Val[str]]]] = None
    queryNewest: Optional[Val[bool]] = None


class QueryGetApplicationTreeParamsAppFilterRef(Ref["QueryGetApplicationTreeParamsAppFilter"]):
    """Reads a QueryGetApplicationTreeParamsAppFilter through its fields."""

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
    def queryNewest(self) -> Ref[bool]:
        return Ref(self._child("queryNewest"))


@dataclass
class QueryGetApplicationTreeParamsApp:
    name: Optional[Val[str]] = None
    namespace: Optional[Val[str]] = None
    filter: Optional[Val[QueryGetApplicationTreeParamsAppFilter]] = None
    withTree: Optional[Val[bool]] = None


class QueryGetApplicationTreeParamsAppRef(Ref["QueryGetApplicationTreeParamsApp"]):
    """Reads a QueryGetApplicationTreeParamsApp through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))

    @property
    def namespace(self) -> Ref[str]:
        return Ref(self._child("namespace"))

    @property
    def filter(self) -> QueryGetApplicationTreeParamsAppFilterRef:
        return QueryGetApplicationTreeParamsAppFilterRef(self._child("filter"))

    @property
    def withTree(self) -> Ref[bool]:
        return Ref(self._child("withTree"))


@dataclass
class QueryGetApplicationTreeParams:
    """QueryGetApplicationTreeParams is what QueryGetApplicationTree takes."""

    app: Optional[Val[QueryGetApplicationTreeParamsApp]] = None


class QueryGetApplicationTreeParamsRef(Ref["QueryGetApplicationTreeParams"]):
    """Reads a QueryGetApplicationTreeParams through its fields."""

    @property
    def app(self) -> QueryGetApplicationTreeParamsAppRef:
        return QueryGetApplicationTreeParamsAppRef(self._child("app"))


@dataclass
class QueryGetApplicationTreeReturnsList:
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


class QueryGetApplicationTreeReturnsListRef(Ref["QueryGetApplicationTreeReturnsList"]):
    """Reads a QueryGetApplicationTreeReturnsList through its fields."""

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


@dataclass
class QueryGetApplicationTreeReturns:
    """QueryGetApplicationTreeReturns is what QueryGetApplicationTree returns."""

    list: Optional[Val[Sequence[Val[QueryGetApplicationTreeReturnsList]]]] = None
    err: Optional[Val[str]] = None


class QueryGetApplicationTreeReturnsRef(Ref["QueryGetApplicationTreeReturns"]):
    """Reads a QueryGetApplicationTreeReturns through its fields."""

    @property
    def list(self) -> Ref[Sequence[QueryGetApplicationTreeReturnsList]]:
        return Ref(self._child("list"))

    @property
    def err(self) -> Ref[str]:
        return Ref(self._child("err"))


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


ApplicationSummary: SchemaType = package_schema("vela/application", "application.#Summary")
"""The definition application.#Summary of vela/application."""


ApplicationStep: SchemaType = package_schema("vela/application", "application.#Step")
"""The definition application.#Step of vela/application."""


BuiltinSteps: SchemaType = package_schema("vela/builtin", "builtin.#Steps")
"""The definition builtin.#Steps of vela/builtin."""


ClusterCluster: SchemaType = package_schema("vela/cluster", "cluster.#Cluster")
"""The definition cluster.#Cluster of vela/cluster."""


CompositionSecretData: SchemaType = package_schema("vela/composition", "composition.#SecretData")
"""The definition composition.#SecretData of vela/composition."""


CompositionResource: SchemaType = package_schema("vela/composition", "composition.#Resource")
"""The definition composition.#Resource of vela/composition."""


CompositionObserve: SchemaType = package_schema("vela/composition", "composition.#Observe")
"""The definition composition.#Observe of vela/composition."""


CompositionRemove: SchemaType = package_schema("vela/composition", "composition.#Remove")
"""The definition composition.#Remove of vela/composition."""


ConfigSummary: SchemaType = package_schema("vela/config", "config.#Summary")
"""The definition config.#Summary of vela/config."""


ConfigTemplateSummary: SchemaType = package_schema("vela/config", "config.#TemplateSummary")
"""The definition config.#TemplateSummary of vela/config."""


ConfigObjectRef: SchemaType = package_schema("vela/config", "config.#ObjectRef")
"""The definition config.#ObjectRef of vela/config."""


DefinitionParameter: SchemaType = package_schema("vela/definition", "definition.#Parameter")
"""The definition definition.#Parameter of vela/definition."""


DefinitionHTTPGet: SchemaType = package_schema("vela/definition", "definition.#HTTPGet")
"""The definition definition.#HTTPGet of vela/definition."""


DefinitionWholeParameter: SchemaType = package_schema("vela/definition", "definition.#WholeParameter")
"""The definition definition.#WholeParameter of vela/definition."""


DefinitionParams: SchemaType = package_schema("vela/definition", "definition.#Params")
"""The definition definition.#Params of vela/definition."""


DefinitionResource: SchemaType = package_schema("vela/definition", "definition.#Resource")
"""The definition definition.#Resource of vela/definition."""


DefinitionOutput: SchemaType = package_schema("vela/definition", "definition.#Output")
"""The definition definition.#Output of vela/definition."""


DefinitionOutputs: SchemaType = package_schema("vela/definition", "definition.#Outputs")
"""The definition definition.#Outputs of vela/definition."""


DefinitionWorkload: SchemaType = package_schema("vela/definition", "definition.#Workload")
"""The definition definition.#Workload of vela/definition."""


DefinitionRequirements: SchemaType = package_schema("vela/definition", "definition.#Requirements")
"""The definition definition.#Requirements of vela/definition."""


DefinitionStatus: SchemaType = package_schema("vela/definition", "definition.#Status")
"""The definition definition.#Status of vela/definition."""


DefinitionProgram: SchemaType = package_schema("vela/definition", "definition.#Program")
"""The definition definition.#Program of vela/definition."""


DefinitionContext: SchemaType = package_schema("vela/definition", "definition.#Context")
"""The definition definition.#Context of vela/definition."""


DefinitionBase: SchemaType = package_schema("vela/definition", "definition.#Base")
"""The definition definition.#Base of vela/definition."""


DefinitionCommon: SchemaType = package_schema("vela/definition", "definition.#Common")
"""The definition definition.#Common of vela/definition."""


DefinitionComponent: SchemaType = package_schema("vela/definition", "definition.#Component")
"""The definition definition.#Component of vela/definition."""


DefinitionTrait: SchemaType = package_schema("vela/definition", "definition.#Trait")
"""The definition definition.#Trait of vela/definition."""


DefinitionPolicy: SchemaType = package_schema("vela/definition", "definition.#Policy")
"""The definition definition.#Policy of vela/definition."""


DefinitionWorkflowStep: SchemaType = package_schema("vela/definition", "definition.#WorkflowStep")
"""The definition definition.#WorkflowStep of vela/definition."""


DefinitionStorage: SchemaType = package_schema("vela/definition", "definition.#Storage")
"""The definition definition.#Storage of vela/definition."""


DefinitionTrigger: SchemaType = package_schema("vela/definition", "definition.#Trigger")
"""The definition definition.#Trigger of vela/definition."""


DefinitionTriggerAction: SchemaType = package_schema("vela/definition", "definition.#TriggerAction")
"""The definition definition.#TriggerAction of vela/definition."""


DefinitionSource: SchemaType = package_schema("vela/definition", "definition.#Source")
"""The definition definition.#Source of vela/definition."""


FleetCluster: SchemaType = package_schema("vela/fleet", "fleet.#Cluster")
"""The definition fleet.#Cluster of vela/fleet."""


FleetRolloutClusters: SchemaType = package_schema("vela/fleet", "fleet.#RolloutClusters")
"""The definition fleet.#RolloutClusters of vela/fleet."""


FleetRollout: SchemaType = package_schema("vela/fleet", "fleet.#Rollout")
"""The definition fleet.#Rollout of vela/fleet."""


FleetPool: SchemaType = package_schema("vela/fleet", "fleet.#Pool")
"""The definition fleet.#Pool of vela/fleet."""


HttpHTTPGet: SchemaType = package_schema("vela/http", "http.#HTTPGet")
"""The definition http.#HTTPGet of vela/http."""


HttpHTTPPost: SchemaType = package_schema("vela/http", "http.#HTTPPost")
"""The definition http.#HTTPPost of vela/http."""


HttpHTTPPut: SchemaType = package_schema("vela/http", "http.#HTTPPut")
"""The definition http.#HTTPPut of vela/http."""


HttpHTTPDelete: SchemaType = package_schema("vela/http", "http.#HTTPDelete")
"""The definition http.#HTTPDelete of vela/http."""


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


OamApplyApplicationInParallel: SchemaType = package_schema("vela/oam", "oam.#ApplyApplicationInParallel")
"""The definition oam.#ApplyApplicationInParallel of vela/oam."""


OpPlacement: SchemaType = package_schema("vela/op", "op.#Placement")
"""The definition op.#Placement of vela/op."""


OpPlacementDecision: SchemaType = package_schema("vela/op", "op.#PlacementDecision")
"""The definition op.#PlacementDecision of vela/op."""


OpComponent: SchemaType = package_schema("vela/op", "op.#Component")
"""The definition op.#Component of vela/op."""


OpLoadEnvBindingEnv: SchemaType = package_schema("vela/op", "op.#LoadEnvBindingEnv")
"""The definition op.#LoadEnvBindingEnv of vela/op."""


OpPrepareEnvBinding: SchemaType = package_schema("vela/op", "op.#PrepareEnvBinding")
"""The definition op.#PrepareEnvBinding of vela/op."""


OpApplyComponentsToEnv: SchemaType = package_schema("vela/op", "op.#ApplyComponentsToEnv")
"""The definition op.#ApplyComponentsToEnv of vela/op."""


OpApplyEnvBindApp: SchemaType = package_schema("vela/op", "op.#ApplyEnvBindApp")
"""The definition op.#ApplyEnvBindApp of vela/op."""


OpLoad: SchemaType = package_schema("vela/op", "op.#Load")
"""The definition op.#Load of vela/op."""


OpLoadInOrder: SchemaType = package_schema("vela/op", "op.#LoadInOrder")
"""The definition op.#LoadInOrder of vela/op."""


OpApplyApplication: SchemaType = package_schema("vela/op", "op.#ApplyApplication")
"""The definition op.#ApplyApplication of vela/op."""


OpApplyApplicationInParallel: SchemaType = package_schema("vela/op", "op.#ApplyApplicationInParallel")
"""The definition op.#ApplyApplicationInParallel of vela/op."""


OpApplyComponentRemaining: SchemaType = package_schema("vela/op", "op.#ApplyComponentRemaining")
"""The definition op.#ApplyComponentRemaining of vela/op."""


OpApplyRemaining: SchemaType = package_schema("vela/op", "op.#ApplyRemaining")
"""The definition op.#ApplyRemaining of vela/op."""


OpPrepareTerraformEnvBinding: SchemaType = package_schema("vela/op", "op.#PrepareTerraformEnvBinding")
"""The definition op.#PrepareTerraformEnvBinding of vela/op."""


OploadSecretInfo: SchemaType = package_schema("vela/op", "op.#loadSecretInfo")
"""The definition op.#loadSecretInfo of vela/op."""


OpbindTerraformComponentToCluster: SchemaType = package_schema("vela/op", "op.#bindTerraformComponentToCluster")
"""The definition op.#bindTerraformComponentToCluster of vela/op."""


OpDeployCloudResource: SchemaType = package_schema("vela/op", "op.#DeployCloudResource")
"""The definition op.#DeployCloudResource of vela/op."""


OpShareCloudResource: SchemaType = package_schema("vela/op", "op.#ShareCloudResource")
"""The definition op.#ShareCloudResource of vela/op."""


OpHTTPGet: SchemaType = package_schema("vela/op", "op.#HTTPGet")
"""The definition op.#HTTPGet of vela/op."""


OpHTTPPost: SchemaType = package_schema("vela/op", "op.#HTTPPost")
"""The definition op.#HTTPPost of vela/op."""


OpHTTPPut: SchemaType = package_schema("vela/op", "op.#HTTPPut")
"""The definition op.#HTTPPut of vela/op."""


OpHTTPDelete: SchemaType = package_schema("vela/op", "op.#HTTPDelete")
"""The definition op.#HTTPDelete of vela/op."""


OpSteps: SchemaType = package_schema("vela/op", "op.#Steps")
"""The definition op.#Steps of vela/op."""


PlatformInstalledDefinition: SchemaType = package_schema("vela/platform", "platform.#InstalledDefinition")
"""The definition platform.#InstalledDefinition of vela/platform."""


PlatformEnabledAddon: SchemaType = package_schema("vela/platform", "platform.#EnabledAddon")
"""The definition platform.#EnabledAddon of vela/platform."""


VelaconfigObjectRef: SchemaType = package_schema("vela/velaconfig", "velaconfig.#ObjectRef")
"""The definition velaconfig.#ObjectRef of vela/velaconfig."""
