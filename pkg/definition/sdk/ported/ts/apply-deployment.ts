// apply-deployment, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, local, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { deployment } from "../../ts/kinds";
import { builtin, kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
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
		output: call(kube.Apply, {
			cluster: p.cluster,
			value: deployment({
				metadata: {
					name: ctx.stepName,
					namespace: ctx.namespace,
				},
				spec: {
					selector: {
						matchLabels: {
							"workflow.oam.dev/step-name": cue("\"\\(context.name)-\\(context.stepName)\""),
						},
					},
					replicas: p.replicas,
					template: {
						metadata: {
							labels: {
								"workflow.oam.dev/step-name": cue("\"\\(context.name)-\\(context.stepName)\""),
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
			}),
		}),
		// Kubernetes omits readyReplicas while it is zero.
		[Let("readyReplicas")]: cue("[if output.$returns.value.status.readyReplicas != _|_ {output.$returns.value.status.readyReplicas}, 0][0]"),
		wait: call(builtin.ConditionalWait, {
			continue: eq(readyReplicas, p.replicas),
		}),
	},
}));
