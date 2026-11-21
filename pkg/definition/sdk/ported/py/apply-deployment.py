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
			"output": all_of(cue("kube.#Apply"), {
				"$params": {
					"cluster": p.cluster,
					"value": {
						"apiVersion": "apps/v1",
						"kind": "Deployment",
						"metadata": {
							"name": ctx.stepName,
							"namespace": ctx.namespace,
						},
						"spec": {
							"selector": {
								"matchLabels": {
									"workflow.oam.dev/step-name": cue("\"\\(context.name)-\\(context.stepName)\""),
								},
							},
							"replicas": p.replicas,
							"template": {
								"metadata": {
									"labels": {
										"workflow.oam.dev/step-name": cue("\"\\(context.name)-\\(context.stepName)\""),
									},
								},
								"spec": {
									"containers": [
										{
											"name": ctx.stepName,
											"image": p.image,
											If(p.cmd.is_set()): {
												"command": p.cmd,
											},
										},
									],
								},
							},
						},
					},
				},
			}),
			# Kubernetes omits readyReplicas while it is zero.
			Let("readyReplicas"): cue("[if output.$returns.value.status.readyReplicas != _|_ {output.$returns.value.status.readyReplicas}, 0][0]"),
			"wait": all_of(cue("builtin.#ConditionalWait"), {
				"$params": {
					"continue": eq(cue("readyReplicas"), p.replicas),
				},
			}),
		},
	},
	imports=["vela/builtin", "vela/kube"],
))
