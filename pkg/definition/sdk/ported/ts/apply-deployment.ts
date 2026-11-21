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
			output: cue(String.raw`kube.#Apply & {
	$params: {
		cluster: params.cluster.value
		value: {
			apiVersion: "apps/v1"
			kind:       "Deployment"
			metadata: {
				name:      context.stepName
				namespace: context.namespace
			}
			spec: {
				selector: matchLabels: "workflow.oam.dev/step-name": "\(context.name)-\(context.stepName)"
				replicas: params.replicas.value
				template: {
					metadata: labels: "workflow.oam.dev/step-name": "\(context.name)-\(context.stepName)"
					spec: containers: [{
						name:  context.stepName
						image: params.image.value
						if params.cmd.value != _|_ {
							command: params.cmd.value
						}
					}]
				}
			}
		}
	}
}`),
			[Let("readyReplicas")]: cue("[if output.$returns.value.status.readyReplicas != _|_ {output.$returns.value.status.readyReplicas}, 0][0]"),
			wait: cue(String.raw`builtin.#ConditionalWait & {
	$params: continue: readyReplicas == params.replicas.value
}`),
		},
	},
}));
