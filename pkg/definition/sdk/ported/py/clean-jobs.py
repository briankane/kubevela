"""clean-jobs, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"clean-jobs",
	{
		"description": "clean applied jobs in the cluster",
		"category": "Resource Management",
		"params": decl({
			"labelselector": cue_type("{...}").optional(),
			"namespace": string().default(cue("context.namespace")),
		}),
		"run": {
			# Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
			Let("targetNamespace"): cue("\"\\(params.namespace.value)\""),
			Let("filter"): {
				"namespace": cue("targetNamespace"),
				If(p.labelselector.is_set()): {
					"matchingLabels": p.labelselector,
				},
				If(not_(p.labelselector.is_set())): {
					"matchingLabels": {
						"workflow.oam.dev/name": ctx.name,
					},
				},
			},
			"cleanJobs": all_of(cue("kube.#Delete"), {
				"$params": {
					"value": {
						"apiVersion": "batch/v1",
						"kind": "Job",
						"metadata": {
							"name": ctx.name,
							"namespace": cue("targetNamespace"),
						},
					},
					"filter": cue("filter"),
				},
			}),
			"cleanPods": all_of(cue("kube.#Delete"), {
				"$params": {
					"value": {
						"apiVersion": "v1",
						"kind": "pod",
						"metadata": {
							"name": ctx.name,
							"namespace": cue("targetNamespace"),
						},
					},
					"filter": cue("filter"),
				},
			}),
		},
	},
	imports=["vela/kube"],
))
