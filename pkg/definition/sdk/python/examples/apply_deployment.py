"""The shipped apply-deployment step, fully typed: no CUE. Its tasks are the
generated provider actions, and the wait reads the apply's result as a
typed Deployment."""
from __future__ import annotations

import sys

from vela_definitions.build import step
from vela_definitions.core import Run, as_any, fmt, integer, list_of, string
from vela_definitions.define import and_, at, eq, fail, first_of, len_, only_if
from vela_definitions.k8s import (Container, Deployment, DeploymentRef, DeploymentSpec, LabelSelector,
                                  ObjectMeta, PodSpec, PodTemplateSpec)
from vela_definitions.providers import (BuiltinConditionalWait, BuiltinConditionalWaitParams, KubeApply,
                                        KubeApplyParams)
from vela_definitions.schema import WorkflowstepTemplateContextRef
from vela_definitions.stdlib import list_


class DeployParams:
    image = string()
    replicas = integer().default(1)
    cluster = string().default("")
    environment = string().describe("The project's environment to use, in place of a namespace").optional()
    cmd = list_of(string()).optional()


def placement(p: type[DeployParams], ctx: WorkflowstepTemplateContextRef):
    """The environment's namespace and cluster, or those given. What reads the
    environment sits in a branch taken only once it is set: CUE's && evaluates
    both sides."""
    env, given = p.environment.ref, p.cluster.ref
    found = at(ctx.project.environments, env)
    place = first_of(only_if(found.is_set(), found), fail(fmt("the project has no environment {}", env)))
    clusters = place.clusters
    namespace = first_of(only_if(env.is_unset(), ctx.namespace), only_if(env.is_set(), place.namespace))
    cluster = first_of(
        only_if(env.is_unset(), given),
        only_if(env.is_set(), first_of(
            only_if(and_(eq(given, ""), eq(len_(clusters), 1)), at(clusters, 0)),
            only_if(eq(given, ""), fail(fmt("environment {} is on several clusters: set cluster", env))),
            only_if(list_.contains(clusters, given), given),
            fail(fmt("environment {} is not on cluster {}", env, given)),
        )),
    )
    return namespace, cluster


def run(p: type[DeployParams], ctx: WorkflowstepTemplateContextRef, r: Run) -> None:
    labels = {"workflow.oam.dev/step-name": fmt("{}-{}", ctx.name, ctx.stepName)}
    namespace, cluster = placement(p, ctx)
    out = r.task("output", KubeApply, KubeApplyParams(
        cluster=as_any(cluster),
        # The typed Deployment placed where the action takes any resource.
        value=as_any(Deployment(
            apiVersion="apps/v1",
            kind="Deployment",
            metadata=ObjectMeta(name=ctx.stepName, namespace=as_any(namespace)),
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
               category="Resource Management", idempotent=True))
