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


VelaconfigObjectRef: SchemaType = package_schema("vela/velaconfig", "velaconfig.#ObjectRef")
"""The definition velaconfig.#ObjectRef of vela/velaconfig."""
