// web-service written in TypeScript against the generated SDK: the same
// definition as base.cue and web-service.cue beside it.
import { Component, Params, cue, param, isSet, when, ctx, publish } from "../../../../definition/sdk/ts/index";

const probe = "#Probe: {\n\tpath: string\n\tport: int\n}\n";

const webParams: Params = {
  image: { type: cue("string"), required: true, description: "Image to run" },
  port: { type: cue("int & >0 & <65536"), default: 8080, description: "Port to serve on" },
  probe: { type: cue("#Probe"), description: "Readiness probe" },
};

// web is the mixin: a function the definitions call with what they vary.
function web(description: string, params: Params, spec: Record<string, unknown>): Component {
  return {
    description,
    params: { ...webParams, ...params },
    workload: {
      resource: {
        apiVersion: "apps/v1",
        kind: "Deployment",
        spec: {
          ...spec,
          selector: { matchLabels: { "app.oam.dev/component": ctx.name } },
          template: { metadata: { labels: { "app.oam.dev/component": ctx.name } }, spec: { containers: [{
            name: ctx.name,
            image: param("image"),
            ports: [{ containerPort: param("port") }],
            [when(isSet(param("probe")))]: { readinessProbe: { httpGet: param("probe") } },
          }] } },
        },
      },
    },
    status: {
      healthy: cue("(*context.output.status.readyReplicas | 0) > 0"),
      message: cue('"Ready: \\(*context.output.status.readyReplicas | 0)"'),
    },
  };
}

const webService = web(
  "A web app.",
  { replicas: { type: cue("int"), default: 1, optional: true, description: "Pods to run" } },
  { [when(isSet(param("replicas")))]: { replicas: param("replicas") } },
);

console.log(publish("component", "web-service", webService, { helpers: probe }));
