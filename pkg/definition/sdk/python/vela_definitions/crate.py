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
    """An addon that installs crates: its args are the values of their install parameters."""

    def __init__(self, name: str, version: str, description: str, crates: List[Crate]) -> None:
        self.name, self.version, self.description, self.crates = name, version, description, crates

    def publish(self) -> str:
        return json.dumps({"addon": self.name, "version": self.version, "description": self.description,
                           "crates": [c.document() for c in self.crates]})
