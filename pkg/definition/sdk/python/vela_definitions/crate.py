"""A crate as it is published: its install parameters and its API lines, each
holding definitions, packages and resources. Every member is a document of
its own; publish is the crate document vela crate publish reads."""
from __future__ import annotations

import json
from typing import Any, Dict, List, Optional


def _plain(v: Any) -> bool:
    """Whether v is data alone: no key starting with "$", which a document
    reads as an SDK term. A string is data whatever it holds."""
    if isinstance(v, dict):
        return all(not k.startswith("$") and _plain(e) for k, e in v.items())
    if isinstance(v, list):
        return all(_plain(e) for e in v)
    return True


def _data(obj: Any) -> Any:
    plain = json.loads(json.dumps(obj))
    if not _plain(plain):
        raise ValueError("a resource is data; one built from install parameters belongs in install")
    return plain


class Line:
    """One API line of a crate."""

    def __init__(self, api_version: str) -> None:
        self.api_version = api_version
        self._when: Optional[Any] = None
        self._placement = ""
        self._enabled: Optional[bool] = None
        self._packages: List[Dict[str, Any]] = []
        self._definitions: List[Any] = []
        self._resources: List[Any] = []

    def definition(self, doc: str) -> "Line":
        """Adds a component, trait, policy or workflow step, as its define result."""
        self._definitions.append(json.loads(doc))
        return self

    def package(self, name: str, templates: Dict[str, str]) -> "Line":
        """Adds a CueX package by its CUE files; members import it as <crate>/<apiVersion>/<name>."""
        self._packages.append({"name": name, "templates": templates})
        return self

    def resource(self, obj: Any) -> "Line":
        """Adds an object the line installs before its definitions."""
        self._resources.append(_data(obj))
        return self

    def placement(self, p: str) -> "Line":
        """Where the line's objects install by default, hub or runtime."""
        self._placement = p
        return self

    def enabled(self, on: bool) -> "Line":
        """The author's switch for the line: a line not enabled is left out of every install."""
        self._enabled = on
        return self

    def enabled_when(self, doc: str) -> "Line":
        """Installs the line while a source's output holds enabled: true, read
        live; once it stops holding, an installed line stays, deprecated."""
        self._when = json.loads(doc)
        return self

    def document(self) -> Dict[str, Any]:
        doc: Dict[str, Any] = {"apiVersion": self.api_version, "definitions": self._definitions}
        if self._placement:
            doc["placement"] = self._placement
        if self._enabled is not None:
            doc["enabled"] = self._enabled
        if self._when is not None:
            doc["when"] = self._when
        if self._packages:
            doc["packages"] = self._packages
        if self._resources:
            doc["resources"] = self._resources
        return doc


class Crate:
    """A crate and its members."""

    def __init__(self, name: str, version: str, description: str = "") -> None:
        self.name, self.version, self.description = name, version, description
        self._install: Optional[Any] = None
        self._placement = ""
        self._auxiliary: List[Any] = []
        self._lines: List[Line] = []

    def install(self, doc: str) -> "Crate":
        """Sets the install parameters: a component whose params an install sets."""
        self._install = json.loads(doc)
        return self

    def placement(self, p: str) -> "Crate":
        """Where the crate's objects install by default, hub or runtime."""
        self._placement = p
        return self

    def resource(self, obj: Any) -> "Crate":
        """Adds a crate-wide object."""
        self._auxiliary.append(_data(obj))
        return self

    def line(self, api_version: str) -> Line:
        """The API line api_version, added the first time it is named."""
        for l in self._lines:
            if l.api_version == api_version:
                return l
        l = Line(api_version)
        self._lines.append(l)
        return l

    def document(self) -> Dict[str, Any]:
        doc: Dict[str, Any] = {"crate": self.name, "version": self.version, "lines": [l.document() for l in self._lines]}
        if self.description:
            doc["description"] = self.description
        if self._placement:
            doc["placement"] = self._placement
        if self._install is not None:
            doc["install"] = self._install
        if self._auxiliary:
            doc["auxiliary"] = self._auxiliary
        return doc

    def publish(self) -> str:
        """The crate document as JSON."""
        return json.dumps(self.document())


class Addon:
    """An addon: its metadata, its CUE package, and the definitions, objects
    and files it installs, and any crates, whose install parameters are its
    args where it has no package of its own. vela crate addon writes it as an
    addon directory."""

    def __init__(self, name: str, version: str, description: str, crates: Optional[List[Crate]] = None) -> None:
        self.name, self.version, self.description, self.crates = name, version, description, crates or []
        self._metadata: Optional[Any] = None
        self._application: Optional[Dict[str, Any]] = None
        self._components: Dict[str, Any] = {}
        self._definitions: List[Any] = []
        self._resources: Dict[str, Any] = {}
        self._schemas: Dict[str, str] = {}
        self._files: Dict[str, str] = {}
        self._binaries: Dict[str, str] = {}

    def metadata(self, obj: Any) -> "Addon":
        """metadata.yaml's keys other than name, version and description, as data."""
        self._metadata = _data(obj)
        return self

    def application(self, imports: List[str], fields: Any) -> "Addon":
        """The addon's CUE package, imports and fields: parameter, output, and what they read."""
        self._application = _package(imports, fields)
        return self

    def yaml_application(self, imports: List[str], fields: Any) -> "Addon":
        """application for an addon whose output, concrete, is written as template.yaml."""
        self._application = dict(_package(imports, fields), yaml=True)
        return self

    def component(self, name: str, imports: List[str], fields: Any) -> "Addon":
        """Adds a component template the addon renders on its own, resources/<name>.cue."""
        self._components[name] = _package(imports, fields)
        return self

    def definition(self, doc: str) -> "Addon":
        """Adds a definition the addon installs, as its define result."""
        self._definitions.append(json.loads(doc))
        return self

    def resource(self, name: str, obj: Any) -> "Addon":
        """Adds an object, resources/<name>.yaml. A resource is data."""
        self._resources[name] = _data(obj)
        return self

    def schema(self, file: str, text: str) -> "Addon":
        """Adds a UI schema by its file name, schemas/<file>."""
        self._schemas[file] = text
        return self

    def file(self, path: str, text: str) -> "Addon":
        """Adds any other file by its path in the addon, as written."""
        self._files[path] = text
        return self

    def binary_file(self, path: str, base64: str) -> "Addon":
        """Adds a file that is not text, by its path, as base64."""
        self._binaries[path] = base64
        return self

    def publish(self) -> str:
        doc: Dict[str, Any] = {"addon": self.name, "version": self.version, "description": self.description}
        if self._metadata is not None:
            doc["metadata"] = self._metadata
        if self._application is not None:
            doc["application"] = self._application
        for key, m in (("components", self._components), ("definitions", self._definitions),
                       ("resources", self._resources), ("schemas", self._schemas), ("files", self._files),
                       ("binaryFiles", self._binaries)):
            if m:
                doc[key] = m if isinstance(m, list) else {k: m[k] for k in sorted(m)}
        doc["crates"] = [c.document() for c in self.crates]
        return json.dumps(doc)


def _package(imports: List[str], fields: Any) -> Dict[str, Any]:
    p: Dict[str, Any] = {}
    if imports:
        p["imports"] = imports
    p["fields"] = json.loads(json.dumps(fields))
    return p
