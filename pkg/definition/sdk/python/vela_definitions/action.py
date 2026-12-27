# Code generated from the provider packages; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .define import SchemaType, package_schema
from .core import Action, IntOrString, Ref, TypeOf, Val


@dataclass
class ApplicationRestartWorkflowParams:
    """ApplicationRestartWorkflowParams is what ApplicationRestartWorkflow takes."""

    pass


class ApplicationRestartWorkflowParamsRef(Ref["ApplicationRestartWorkflowParams"]):
    """Reads a ApplicationRestartWorkflowParams through its fields."""

    pass


@dataclass
class ApplicationRestartWorkflowReturns:
    """ApplicationRestartWorkflowReturns is what ApplicationRestartWorkflow returns."""

    pass


class ApplicationRestartWorkflowReturnsRef(Ref["ApplicationRestartWorkflowReturns"]):
    """Reads a ApplicationRestartWorkflowReturns through its fields."""

    pass


ApplicationRestartWorkflow: Action[ApplicationRestartWorkflowParams, ApplicationRestartWorkflowReturnsRef] = Action("vela/application", "application.#RestartWorkflow", ApplicationRestartWorkflowReturnsRef)
"""The action application.#RestartWorkflow of vela/application."""


@dataclass
class ApplicationUpdateRevisionParams:
    """ApplicationUpdateRevisionParams is what ApplicationUpdateRevision takes."""

    version: Optional[Val[str]] = None


class ApplicationUpdateRevisionParamsRef(Ref["ApplicationUpdateRevisionParams"]):
    """Reads a ApplicationUpdateRevisionParams through its fields."""

    @property
    def version(self) -> Ref[str]:
        return Ref(self._child("version"))


@dataclass
class ApplicationUpdateRevisionReturns:
    """ApplicationUpdateRevisionReturns is what ApplicationUpdateRevision returns."""

    pass


class ApplicationUpdateRevisionReturnsRef(Ref["ApplicationUpdateRevisionReturns"]):
    """Reads a ApplicationUpdateRevisionReturns through its fields."""

    pass


ApplicationUpdateRevision: Action[ApplicationUpdateRevisionParams, ApplicationUpdateRevisionReturnsRef] = Action("vela/application", "application.#UpdateRevision", ApplicationUpdateRevisionReturnsRef)
"""The action application.#UpdateRevision of vela/application."""


@dataclass
class ApplicationSuspendParams:
    """ApplicationSuspendParams is what ApplicationSuspend takes."""

    step: Optional[Val[str]] = None


class ApplicationSuspendParamsRef(Ref["ApplicationSuspendParams"]):
    """Reads a ApplicationSuspendParams through its fields."""

    @property
    def step(self) -> Ref[str]:
        return Ref(self._child("step"))


@dataclass
class ApplicationSuspendReturns:
    """ApplicationSuspendReturns is what ApplicationSuspend returns."""

    pass


class ApplicationSuspendReturnsRef(Ref["ApplicationSuspendReturns"]):
    """Reads a ApplicationSuspendReturns through its fields."""

    pass


ApplicationSuspend: Action[ApplicationSuspendParams, ApplicationSuspendReturnsRef] = Action("vela/application", "application.#Suspend", ApplicationSuspendReturnsRef)
"""The action application.#Suspend of vela/application."""


@dataclass
class ApplicationResumeParams:
    """ApplicationResumeParams is what ApplicationResume takes."""

    step: Optional[Val[str]] = None


class ApplicationResumeParamsRef(Ref["ApplicationResumeParams"]):
    """Reads a ApplicationResumeParams through its fields."""

    @property
    def step(self) -> Ref[str]:
        return Ref(self._child("step"))


@dataclass
class ApplicationResumeReturns:
    """ApplicationResumeReturns is what ApplicationResume returns."""

    pass


class ApplicationResumeReturnsRef(Ref["ApplicationResumeReturns"]):
    """Reads a ApplicationResumeReturns through its fields."""

    pass


ApplicationResume: Action[ApplicationResumeParams, ApplicationResumeReturnsRef] = Action("vela/application", "application.#Resume", ApplicationResumeReturnsRef)
"""The action application.#Resume of vela/application."""


@dataclass
class ApplicationTerminateParams:
    """ApplicationTerminateParams is what ApplicationTerminate takes."""

    pass


class ApplicationTerminateParamsRef(Ref["ApplicationTerminateParams"]):
    """Reads a ApplicationTerminateParams through its fields."""

    pass


@dataclass
class ApplicationTerminateReturns:
    """ApplicationTerminateReturns is what ApplicationTerminate returns."""

    pass


class ApplicationTerminateReturnsRef(Ref["ApplicationTerminateReturns"]):
    """Reads a ApplicationTerminateReturns through its fields."""

    pass


ApplicationTerminate: Action[ApplicationTerminateParams, ApplicationTerminateReturnsRef] = Action("vela/application", "application.#Terminate", ApplicationTerminateReturnsRef)
"""The action application.#Terminate of vela/application."""


@dataclass
class ApplicationRestartStepParams:
    """ApplicationRestartStepParams is what ApplicationRestartStep takes."""

    step: Optional[Val[str]] = None


class ApplicationRestartStepParamsRef(Ref["ApplicationRestartStepParams"]):
    """Reads a ApplicationRestartStepParams through its fields."""

    @property
    def step(self) -> Ref[str]:
        return Ref(self._child("step"))


@dataclass
class ApplicationRestartStepReturns:
    """ApplicationRestartStepReturns is what ApplicationRestartStep returns."""

    pass


class ApplicationRestartStepReturnsRef(Ref["ApplicationRestartStepReturns"]):
    """Reads a ApplicationRestartStepReturns through its fields."""

    pass


ApplicationRestartStep: Action[ApplicationRestartStepParams, ApplicationRestartStepReturnsRef] = Action("vela/application", "application.#RestartStep", ApplicationRestartStepReturnsRef)
"""The action application.#RestartStep of vela/application."""


@dataclass
class ApplicationRollbackParams:
    """ApplicationRollbackParams is what ApplicationRollback takes."""

    pass


class ApplicationRollbackParamsRef(Ref["ApplicationRollbackParams"]):
    """Reads a ApplicationRollbackParams through its fields."""

    pass


@dataclass
class ApplicationRollbackReturns:
    """ApplicationRollbackReturns is what ApplicationRollback returns."""

    pass


class ApplicationRollbackReturnsRef(Ref["ApplicationRollbackReturns"]):
    """Reads a ApplicationRollbackReturns through its fields."""

    pass


ApplicationRollback: Action[ApplicationRollbackParams, ApplicationRollbackReturnsRef] = Action("vela/application", "application.#Rollback", ApplicationRollbackReturnsRef)
"""The action application.#Rollback of vela/application."""


@dataclass
class ApplicationPauseReconciliationParams:
    """ApplicationPauseReconciliationParams is what ApplicationPauseReconciliation takes."""

    pass


class ApplicationPauseReconciliationParamsRef(Ref["ApplicationPauseReconciliationParams"]):
    """Reads a ApplicationPauseReconciliationParams through its fields."""

    pass


@dataclass
class ApplicationPauseReconciliationReturns:
    """ApplicationPauseReconciliationReturns is what ApplicationPauseReconciliation returns."""

    pass


class ApplicationPauseReconciliationReturnsRef(Ref["ApplicationPauseReconciliationReturns"]):
    """Reads a ApplicationPauseReconciliationReturns through its fields."""

    pass


ApplicationPauseReconciliation: Action[ApplicationPauseReconciliationParams, ApplicationPauseReconciliationReturnsRef] = Action("vela/application", "application.#PauseReconciliation", ApplicationPauseReconciliationReturnsRef)
"""The action application.#PauseReconciliation of vela/application."""


@dataclass
class ApplicationResumeReconciliationParams:
    """ApplicationResumeReconciliationParams is what ApplicationResumeReconciliation takes."""

    pass


class ApplicationResumeReconciliationParamsRef(Ref["ApplicationResumeReconciliationParams"]):
    """Reads a ApplicationResumeReconciliationParams through its fields."""

    pass


@dataclass
class ApplicationResumeReconciliationReturns:
    """ApplicationResumeReconciliationReturns is what ApplicationResumeReconciliation returns."""

    pass


class ApplicationResumeReconciliationReturnsRef(Ref["ApplicationResumeReconciliationReturns"]):
    """Reads a ApplicationResumeReconciliationReturns through its fields."""

    pass


ApplicationResumeReconciliation: Action[ApplicationResumeReconciliationParams, ApplicationResumeReconciliationReturnsRef] = Action("vela/application", "application.#ResumeReconciliation", ApplicationResumeReconciliationReturnsRef)
"""The action application.#ResumeReconciliation of vela/application."""


@dataclass
class ApplicationRestartComponentParams:
    """ApplicationRestartComponentParams is what ApplicationRestartComponent takes."""

    component: Optional[Val[str]] = None


class ApplicationRestartComponentParamsRef(Ref["ApplicationRestartComponentParams"]):
    """Reads a ApplicationRestartComponentParams through its fields."""

    @property
    def component(self) -> Ref[str]:
        return Ref(self._child("component"))


@dataclass
class ApplicationRestartComponentReturns:
    """ApplicationRestartComponentReturns is what ApplicationRestartComponent returns."""

    pass


class ApplicationRestartComponentReturnsRef(Ref["ApplicationRestartComponentReturns"]):
    """Reads a ApplicationRestartComponentReturns through its fields."""

    pass


ApplicationRestartComponent: Action[ApplicationRestartComponentParams, ApplicationRestartComponentReturnsRef] = Action("vela/application", "application.#RestartComponent", ApplicationRestartComponentReturnsRef)
"""The action application.#RestartComponent of vela/application."""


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
class KubeApplyParams:
    """KubeApplyParams is what KubeApply takes."""

    cluster: Optional[Val[str]] = None
    resource: Optional[Val[Mapping[str, Val[Any]]]] = None


class KubeApplyParamsRef(Ref["KubeApplyParams"]):
    """Reads a KubeApplyParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def resource(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("resource"))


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
class KubePatchParams:
    """KubePatchParams is what KubePatch takes."""

    cluster: Optional[Val[str]] = None
    resource: Optional[Val[Any]] = None
    patch: Optional[Val[Any]] = None


class KubePatchParamsRef(Ref["KubePatchParams"]):
    """Reads a KubePatchParams through its fields."""

    @property
    def cluster(self) -> Ref[str]:
        return Ref(self._child("cluster"))

    @property
    def resource(self) -> Ref[Any]:
        return Ref(self._child("resource"))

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
class NotifySlackParams:
    """NotifySlackParams is what NotifySlack takes."""

    config: Optional[Val[str]] = None
    text: Optional[Val[str]] = None
    blocks: Optional[Val[Sequence[Val[Mapping[str, Any]]]]] = None


class NotifySlackParamsRef(Ref["NotifySlackParams"]):
    """Reads a NotifySlackParams through its fields."""

    @property
    def config(self) -> Ref[str]:
        return Ref(self._child("config"))

    @property
    def text(self) -> Ref[str]:
        return Ref(self._child("text"))

    @property
    def blocks(self) -> Ref[Sequence[Mapping[str, Any]]]:
        return Ref(self._child("blocks"))


@dataclass
class NotifySlackReturns:
    """NotifySlackReturns is what NotifySlack returns."""

    pass


class NotifySlackReturnsRef(Ref["NotifySlackReturns"]):
    """Reads a NotifySlackReturns through its fields."""

    pass


NotifySlack: Action[NotifySlackParams, NotifySlackReturnsRef] = Action("vela/notify", "notify.#Slack", NotifySlackReturnsRef)
"""The action notify.#Slack of vela/notify."""


@dataclass
class NotifyWebhookParams:
    """NotifyWebhookParams is what NotifyWebhook takes."""

    config: Optional[Val[str]] = None
    body: Optional[Val[Mapping[str, Val[Any]]]] = None


class NotifyWebhookParamsRef(Ref["NotifyWebhookParams"]):
    """Reads a NotifyWebhookParams through its fields."""

    @property
    def config(self) -> Ref[str]:
        return Ref(self._child("config"))

    @property
    def body(self) -> Ref[Mapping[str, Any]]:
        return Ref(self._child("body"))


@dataclass
class NotifyWebhookReturns:
    """NotifyWebhookReturns is what NotifyWebhook returns."""

    pass


class NotifyWebhookReturnsRef(Ref["NotifyWebhookReturns"]):
    """Reads a NotifyWebhookReturns through its fields."""

    pass


NotifyWebhook: Action[NotifyWebhookParams, NotifyWebhookReturnsRef] = Action("vela/notify", "notify.#Webhook", NotifyWebhookReturnsRef)
"""The action notify.#Webhook of vela/notify."""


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
