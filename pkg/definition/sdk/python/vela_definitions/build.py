"""component and step, typed against the generated context and status."""
from __future__ import annotations

from typing import Callable, Optional, Type, TypeVar

from . import core
from .core import Run
from .schema import ComponentContextRef, Status, WorkflowstepTemplateContextRef

PC = TypeVar("PC")
W = TypeVar("W")
R = TypeVar("R")


def component(
    name: str,
    description: str,
    params: Type[PC],
    workload: Callable[[Type[PC], ComponentContextRef], W],
    at: Callable[[str], R],
    status: Optional[Callable[[R, ComponentContextRef], Status]] = None,
) -> str:
    """The document of a component whose workload is a W, read by status
    through R (DeploymentRef for a Deployment)."""
    return core.component(name, description, params, workload, at, status, context=ComponentContextRef)


def step(
    name: str,
    description: str,
    params: Type[PC],
    run: Callable[[Type[PC], WorkflowstepTemplateContextRef, Run], None],
    category: str = "",
    scope: str = "",
    idempotent: bool = False,
) -> str:
    """The document of a workflow step; idempotent says it is safe to run again, which an Operation reads."""
    return core.step(name, description, params, run, category, scope, context=WorkflowstepTemplateContextRef,
                     idempotent=idempotent)
