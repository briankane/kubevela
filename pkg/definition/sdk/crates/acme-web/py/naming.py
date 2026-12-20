# Code generated from the provider packages; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from vela_definitions.core import Action, IntOrString, Ref, TypeOf, Val


@dataclass
class NamingNameParams:
    """NamingNameParams is what NamingName takes."""

    team: Optional[Val[str]] = None
    app: Optional[Val[str]] = None


class NamingNameParamsRef(Ref["NamingNameParams"]):
    """Reads a NamingNameParams through its fields."""

    @property
    def team(self) -> Ref[str]:
        return Ref(self._child("team"))

    @property
    def app(self) -> Ref[str]:
        return Ref(self._child("app"))


@dataclass
class NamingNameReturns:
    """NamingNameReturns is what NamingName returns."""

    name: Optional[Val[str]] = None


class NamingNameReturnsRef(Ref["NamingNameReturns"]):
    """Reads a NamingNameReturns through its fields."""

    @property
    def name(self) -> Ref[str]:
        return Ref(self._child("name"))


NamingName: Action[NamingNameParams, NamingNameReturnsRef] = Action("acme-web/v1/naming", "naming.#Name", NamingNameReturnsRef)
"""The action naming.#Name of acme-web/v1/naming."""
