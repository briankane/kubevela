"""The shipped apply-deployment step, fully typed: no CUE. Its tasks are the
generated provider actions, and the wait reads the apply's result as a
typed Deployment."""
from __future__ import annotations

import sys

from vela_definitions.build import step
from vela_definitions.core import Run, as_any, fmt, integer, list_of, string
from vela_definitions.k8s import (Container, Deployment, DeploymentRef, DeploymentSpec, LabelSelector,
                                  ObjectMeta, PodSpec, PodTemplateSpec)
from vela_definitions.providers import (BuiltinConditionalWait, BuiltinConditionalWaitParams, KubeApply,
                                        KubeApplyParams)
from vela_definitions.schema import WorkflowstepTemplateContextRef


class DeployParams:
    image = string()
    replicas = integer().default(1)
    cluster = string().default("")
    cmd = list_of(string()).optional()


def run(p: type[DeployParams], ctx: WorkflowstepTemplateContextRef, r: Run) -> None:
    labels = {"workflow.oam.dev/step-name": fmt("{}-{}", ctx.name, ctx.stepName)}
    out = r.task("output", KubeApply, KubeApplyParams(
        cluster=p.cluster.ref,
        # The typed Deployment placed where the action takes any resource.
        value=as_any(Deployment(
            apiVersion="apps/v1",
            kind="Deployment",
            metadata=ObjectMeta(name=ctx.stepName, namespace=ctx.namespace),
            spec=DeploymentSpec(
                selector=LabelSelector(matchLabels=labels),
                replicas=p.replicas.ref,
                template=PodTemplateSpec(
                    metadata=ObjectMeta(labels=labels),
                    spec=PodSpec(containers=[Container(name=ctx.stepName, image=p.image.ref, command=p.cmd.ref)]),
                ),
            ),
        )),
    ))
    # Kubernetes omits readyReplicas while it is zero.
    ready = DeploymentRef(out.value).status.readyReplicas.default(0)
    r.task("wait", BuiltinConditionalWait, BuiltinConditionalWaitParams(continue_=ready.eq(p.replicas.ref)))


if __name__ == "__main__":
    name = sys.argv[1] if len(sys.argv) > 1 else "apply-deployment"
    print(step(name, "Apply deployment with specified image and cmd.", DeployParams, run,
               category="Resource Management"))
