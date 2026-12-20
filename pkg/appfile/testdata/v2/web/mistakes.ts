// Each mistake below must be rejected by the compiler: an expected error that
// does not occur fails the build.
import { Deployment } from "../../../../definition/sdk/ts/k8s";
import { component, params, t } from "../../../../definition/sdk/ts/typed";

const p = params({
  image: t.string(),
  port: t.int().default(8080),
});

component({
  name: "mistakes",
  description: "Mistakes the types catch.",
  params: p,
  workload: (p, ctx): Deployment => ({
    spec: {
      template: {
        spec: {
          containers: [{
            name: ctx.name,
            // @ts-expect-error a number is not an image
            image: p.port,
            // @ts-expect-error the context has no field nmae
            command: [ctx.nmae],
            // @ts-expect-error a container port is a number, not a string
            ports: [{ containerPort: p.image }],
          }],
        },
      },
    },
  }),
  status: (out) => ({
    // @ts-expect-error a Deployment's status has no field readyReplica
    message: out.status.readyReplica,
  }),
});

component({
  name: "unhealthy",
  description: "A count is not a health.",
  params: p,
  workload: (): Deployment => ({}),
  // @ts-expect-error a count is not a health: TypeScript reports it on the function
  status: (out) => ({ healthy: out.status.readyReplicas }),
});

// @ts-expect-error a default must be of the parameter's type
params({ port: t.int().default("8080") });
