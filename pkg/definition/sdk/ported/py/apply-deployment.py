"""apply-deployment, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"apply-deployment",
	{
		"description": "Apply deployment with specified image and cmd.",
		"alias": "",
		"category": "Resource Management",
		"params": decl({
			"image": string(),
			"replicas": integer().default(1),
			"cluster": string().default(""),
			"cmd": list_of(string()).optional(),
		}),
		"run": {
			"output": cue(r'''kube.#Apply & {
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
}'''),
			Let("readyReplicas"): cue("[if output.$returns.value.status.readyReplicas != _|_ {output.$returns.value.status.readyReplicas}, 0][0]"),
			"wait": cue(r'''builtin.#ConditionalWait & {
	$params: continue: readyReplicas == params.replicas.value
}'''),
		},
	},
	imports=["vela/builtin", "vela/kube"],
))
