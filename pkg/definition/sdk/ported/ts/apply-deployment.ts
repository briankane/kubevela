// apply-deployment, generated from its CUE by structured.GenerateSDK.
import { and, at, call, cast, context, decl, eq, fail, firstOf, fmt, hidden, If, len, Let, local, onlyIf, orElse, paramRefs, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { deployment } from "../../ts/kinds";
import { list } from "../../ts/stdlib";
import type { Deployment } from "../../ts/k8s";
import { builtin, kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const place = hidden("place");
const at_ = local("at");
const output = kube.Apply.of<Deployment>().result("output");
const readyReplicas = local("readyReplicas");

console.log(defineWorkflowStep({
	name: "apply-deployment",
	imports: ["vela/builtin", "vela/kube"],
	description: "Apply deployment with specified image and cmd.",
	alias: "",
	params: decl({
		"image": t.string(),
		"replicas": t.int().default(1),
		"cluster": t.string().default(""),
		"environment": t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"cmd": t.list(t.string()).optional(),
	}),
	category: "Resource Management",
	idempotent: true,
	run: {
		// The environment's namespace and cluster, or those given.
		[place]: {
			[If(p.environment.isUnset())]: {
				namespace: ctx.namespace,
				cluster: p.cluster,
			},
			[If(p.environment.isSet())]: {
				[Let("at")]: orElse(at(ctx.project.environments, p.environment), fail(fmt`the project has no environment ${p.environment}`)),
				namespace: at_.namespace,
				cluster: firstOf(onlyIf(and(eq(p.cluster, ""), eq(len(at_.clusters), 1)), at(at_.clusters, 0)), onlyIf(eq(p.cluster, ""), fail(fmt`environment ${p.environment} is on several clusters: set cluster`)), onlyIf(list.contains(at_.clusters, p.cluster), p.cluster), fail(fmt`environment ${p.environment} is not on cluster ${p.cluster}`)),
			},
		},
		output: call(kube.Apply.of<Deployment>(), {
			cluster: place.cluster,
			value: cast<Deployment>(deployment({
				metadata: {
					name: ctx.stepName,
					namespace: place.namespace,
				},
				spec: {
					selector: {
						matchLabels: {
							"workflow.oam.dev/step-name": fmt`${ctx.name}-${ctx.stepName}`,
						},
					},
					replicas: p.replicas,
					template: {
						metadata: {
							labels: {
								"workflow.oam.dev/step-name": fmt`${ctx.name}-${ctx.stepName}`,
							},
						},
						spec: {
							containers: [
								{
									name: ctx.stepName,
									image: p.image,
									[If(p.cmd.isSet())]: {
										command: p.cmd,
									},
								},
							],
						},
					},
				},
			})),
		}),
		// Kubernetes omits readyReplicas while it is zero.
		[Let("readyReplicas")]: orElse(output.returns().value.status.readyReplicas, 0),
		wait: call(builtin.ConditionalWait, {
			continue: eq(readyReplicas, p.replicas),
		}),
	},
}));
