// apply-deployment, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "apply-deployment",
	imports: ["vela/builtin", "vela/kube"],
	spec: {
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
			output: all(cue("kube.#Apply"), {
				$params: {
					cluster: p.cluster,
					value: {
						apiVersion: "apps/v1",
						kind: "Deployment",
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
					},
				},
			}),
			// Kubernetes omits readyReplicas while it is zero.
			[Let("readyReplicas")]: cue("[if output.$returns.value.status.readyReplicas != _|_ {output.$returns.value.status.readyReplicas}, 0][0]"),
			wait: all(cue("builtin.#ConditionalWait"), {
				$params: {
					continue: eq(cue("readyReplicas"), p.replicas),
				},
			}),
		},
	},
}));
