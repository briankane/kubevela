"""Each line marked type: ignore is a mistake the types catch. mypy runs with
--warn-unused-ignores, so a mistake it would accept fails the check."""
from __future__ import annotations

from vela_definitions.build import component, step
from vela_definitions.core import Run, integer, string
from vela_definitions.k8s import Container, Deployment, DeploymentRef
from vela_definitions.providers import (BuiltinConditionalWait, BuiltinConditionalWaitParams, KubeApply,
                                        KubeApplyParams)
from vela_definitions.roles import define_component
from vela_definitions.schema import ComponentContextRef, Status, WorkflowstepTemplateContextRef


class Ps:
    image = string()
    replicas = integer().default(1)


def run(p: type[Ps], ctx: WorkflowstepTemplateContextRef, r: Run) -> None:
    Container(image=p.replicas.ref)  # type: ignore[arg-type]  # a count is not an image
    Container(name=ctx.componentName)  # type: ignore[attr-defined]  # a step's context has no componentName
    out = r.task("output", KubeApply, KubeApplyParams())
    DeploymentRef(out.value).status.readyReplica  # type: ignore[attr-defined]  # no field readyReplica
    count = DeploymentRef(out.value).status.readyReplicas
    BuiltinConditionalWaitParams(continue_=count)  # type: ignore[arg-type]  # a count is not whether to continue


def unhealthy(out: DeploymentRef, ctx: ComponentContextRef) -> Status:
    return Status(healthy=out.status.readyReplicas)  # type: ignore[arg-type]  # a count is not a health


integer().default("8080")  # type: ignore[arg-type]  # a default must be of the parameter's type
string().ref.gt(1)  # type: ignore[misc]  # a string is not compared as a number

step("m", "mistakes", Ps, run)
component("u", "unhealthy", Ps, lambda p, ctx: Deployment(), DeploymentRef, unhealthy)
define_component("c", patch={})  # type: ignore[call-arg]  # a component has no patch
