"""web-service, fully typed: no CUE. The workload is a generated Deployment
and status reads it through DeploymentRef."""
from __future__ import annotations

import sys

from vela_definitions.build import component
from vela_definitions.core import as_any, fmt, integer, of, string, when
from vela_definitions.k8s import (Container, ContainerPort, Deployment, DeploymentRef, DeploymentSpec,
                                  LabelSelector, ObjectMeta, PodSpec, PodTemplateSpec, Probe)
from vela_definitions.schema import ComponentContextRef, HTTPGetType, Status


class WebParams:
    image = string().describe("Image to run")
    port = integer().min(1).max(65535).default(8080).describe("Port to serve on")
    probe = of(HTTPGetType).optional().describe("Readiness probe")
    replicas = integer().default(1).optional().describe("Pods to run")


def workload(p: type[WebParams], ctx: ComponentContextRef) -> Deployment:
    labels = {"app.oam.dev/component": ctx.name}
    return Deployment(
        apiVersion="apps/v1",
        kind="Deployment",
        spec=DeploymentSpec(
            replicas=p.replicas.ref,
            selector=LabelSelector(matchLabels=labels),
            template=PodTemplateSpec(
                metadata=ObjectMeta(labels=labels),
                spec=PodSpec(containers=[Container(
                    name=ctx.name,
                    image=p.image.ref,
                    ports=[ContainerPort(containerPort=p.port.ref)],
                    # The built-in HTTPGet placed where Kubernetes takes its own.
                    readinessProbe=when(p.probe.ref.is_set(), Probe(httpGet=as_any(p.probe.ref))),
                )]),
            ),
        ),
    )


def status(out: DeploymentRef, ctx: ComponentContextRef) -> Status:
    ready = out.status.readyReplicas.default(0)
    return Status(healthy=ready.gt(0), message=fmt("Ready: {}", ready))


if __name__ == "__main__":
    name = sys.argv[1] if len(sys.argv) > 1 else "web-service"
    print(component(name, "A web app.", WebParams, workload, DeploymentRef, status))
