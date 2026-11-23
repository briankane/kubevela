// apply-deployment, generated from its CUE by structured.GenerateSDK.
import { call, cast, context, decl, eq, fmt, If, Let, local, orElse, paramRefs, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { deployment } from "../../ts/kinds";
import type { Deployment } from "../../ts/k8s";
import { builtin, kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const output = kube.Apply.of<Deployment>().result("output");
const readyReplicas = local("readyReplicas");

console.log(defineWorkflowStep({
	name: "apply-deployment",
	imports: ["vela/builtin", "vela/kube"],
	description: "Apply deployment with specified image and cmd.",
	alias: "",
	category: "Resource Management",
	params: decl({
		"image": t.string(),
		"replicas": t.int().default(1),
		"cluster": t.string().default(""),
		"cmd": t.list(t.string()).optional(),
	}),
	run: {
		output: call(kube.Apply.of<Deployment>(), {
			cluster: p.cluster,
			value: cast<Deployment>(deployment({
				metadata: {
					name: ctx.stepName,
					namespace: ctx.namespace,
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
