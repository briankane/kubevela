// The shipped apply-deployment step, fully typed: no CUE. Its tasks are
// typed actions of the provider packages, and the wait reads the apply's
// result as a typed Deployment.
import { Deployment } from "../ts/k8s";
import { kube, builtin } from "../ts/providers";
import { params, t, fmt, step } from "../ts/typed";

const p = params({
  image: t.string(),
  replicas: t.int().default(1),
  cluster: t.string().default(""),
  cmd: t.list(t.string()).optional(),
});

console.log(step({
  name: "apply-deployment",
  description: "Apply deployment with specified image and cmd.",
  category: "Resource Management",
  params: p,
  run: (p, ctx, task) => {
    const label = fmt`${ctx.name}-${ctx.stepName}`;
    const output = task("output", kube.Apply.of<Deployment>(), {
      cluster: p.cluster,
      value: {
        apiVersion: "apps/v1",
        kind: "Deployment",
        metadata: { name: ctx.stepName, namespace: ctx.namespace },
        spec: {
          selector: { matchLabels: { "workflow.oam.dev/step-name": label } },
          replicas: p.replicas,
          template: {
            metadata: { labels: { "workflow.oam.dev/step-name": label } },
            spec: { containers: [{ name: ctx.stepName, image: p.image, command: p.cmd }] },
          },
        },
      },
    });
    // Kubernetes omits readyReplicas while it is zero.
    task("wait", builtin.ConditionalWait, {
      continue: output.$returns.value.status.readyReplicas.default(0).eq(p.replicas),
    });
  },
}));
