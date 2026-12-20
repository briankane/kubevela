// web-service, fully typed: no CUE strings. The workload is a typed
// Deployment, parameters are typed, and status is typed against the workload.
import { HTTPGetType } from "../../../../definition/sdk/ts/types";
import { Deployment } from "../../../../definition/sdk/ts/k8s";
import { component, params, t, fmt } from "../../../../definition/sdk/ts/typed";

const p = params({
  image: t.string().describe("Image to run"),
  port: t.int().min(1).max(65535).default(8080).describe("Port to serve on"),
  probe: t.of(HTTPGetType).optional().describe("Readiness probe"),
  replicas: t.int().default(1).optional().describe("Pods to run"),
});

console.log(component({
  name: "web-service",
  description: "A web app.",
  params: p,
  workload: (p, ctx): Deployment => ({
    apiVersion: "apps/v1",
    kind: "Deployment",
    spec: {
      replicas: p.replicas,
      selector: { matchLabels: { "app.oam.dev/component": ctx.name } },
      template: {
        metadata: { labels: { "app.oam.dev/component": ctx.name } },
        spec: {
          containers: [{
            name: ctx.name,
            image: p.image,
            ports: [{ containerPort: p.port }],
            readinessProbe: p.probe.map((probe) => ({ httpGet: probe })),
          }],
        },
      },
    },
  }),
  status: (out) => ({
    healthy: out.status.readyReplicas.default(0).gt(0),
    message: fmt`Ready: ${out.status.readyReplicas.default(0)}`,
  }),
}));
