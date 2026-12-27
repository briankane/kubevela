// The shipped apply-deployment step, fully typed: no CUE. Its tasks are
// typed actions of the provider packages, and the wait reads the apply's
// result as a typed Deployment.
import { Deployment } from "../ts/k8s";
import { kube, builtin } from "../ts/providers";
import { list } from "../ts/stdlib";
import { params, t, fmt, step, firstOf, onlyIf, at, and, eq, len, fail } from "../ts/typed";

const p = params({
  image: t.string(),
  replicas: t.int().default(1),
  cluster: t.string().default(""),
  environment: t.string().describe("The project's environment to use, in place of a namespace").optional(),
  cmd: t.list(t.string()).optional(),
});

console.log(step({
  name: "apply-deployment",
  description: "Apply deployment with specified image and cmd.",
  category: "Resource Management",
  idempotent: true,
  params: p,
  run: (p, ctx, task) => {
    const label = fmt`${ctx.name}-${ctx.stepName}`;
    // The environment's namespace and cluster, or those given. What reads the
    // environment sits in a branch taken only once it is set: CUE's &&
    // evaluates both sides.
    const environments = ctx.project.environments;
    const env = at(environments, p.environment);
    const place = firstOf(onlyIf(env.isSet(), env), fail(fmt`the project has no environment ${p.environment}`));
    const clusters = place.clusters;
    const namespace = firstOf(onlyIf(p.environment.isUnset(), ctx.namespace), onlyIf(p.environment.isSet(), place.namespace));
    const cluster = firstOf(
      onlyIf(p.environment.isUnset(), p.cluster),
      onlyIf(p.environment.isSet(), firstOf(
        onlyIf(and(eq(p.cluster, ""), eq(len(clusters), 1)), at(clusters, 0)),
        onlyIf(eq(p.cluster, ""), fail(fmt`environment ${p.environment} is on several clusters: set cluster`)),
        onlyIf(list.contains(clusters, p.cluster), p.cluster),
        fail(fmt`environment ${p.environment} is not on cluster ${p.cluster}`),
      )),
    );
    const output = task("output", kube.Apply.of<Deployment>(), {
      cluster: cluster,
      value: {
        apiVersion: "apps/v1",
        kind: "Deployment",
        metadata: { name: ctx.stepName, namespace: namespace },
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
      continue: output.value.status.readyReplicas.default(0).eq(p.replicas),
    });
  },
}));
