// Each mistake below must be rejected by the compiler: an expected error that
// does not occur fails the build.
import { Deployment } from "../ts/k8s";
import { kube, builtin } from "../ts/providers";
import { defineComponent } from "../ts/roles";
import { params, t, step } from "../ts/typed";

const p = params({ image: t.string(), replicas: t.int().default(1) });

step({
  name: "mistakes",
  description: "Mistakes the types catch in a step.",
  params: p,
  run: (p, ctx, task) => {
    const output = task("output", kube.Apply.of<Deployment>(), {
      value: {
        spec: {
          template: { spec: { containers: [{
            // @ts-expect-error a step's context has no componentName
            name: ctx.componentName,
            // @ts-expect-error a count is not an image
            image: p.replicas,
          }] } },
        },
      },
    });
    task("wait", builtin.ConditionalWait, {
      // @ts-expect-error a count is not whether to continue
      continue: output.$returns.value.status.readyReplicas.default(0),
    });
    task("again", builtin.ConditionalWait, {
      // @ts-expect-error a Deployment's status has no readyReplica
      continue: output.$returns.value.status.readyReplica.eq(1),
    });
    // @ts-expect-error kube.Apply needs the resource to apply
    task("bare", kube.Apply, { cluster: "local" });
  },
});

defineComponent({
  name: "c",
  // @ts-expect-error a component has no patch
  patch: {},
});
