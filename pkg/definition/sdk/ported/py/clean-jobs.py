"""clean-jobs, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)
from vela_definitions.providers import KubeDelete, KubeDeleteParams, KubeDeleteParamsValue, KubeDeleteParamsValueMetadata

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
			"cleanJobs": call(KubeDelete, KubeDeleteParams(
				value=KubeDeleteParamsValue(
					apiVersion="batch/v1",
					kind="Job",
					metadata=KubeDeleteParamsValueMetadata(
						name=ctx.name,
						namespace=cue("targetNamespace"),
					),
				),
				filter=cue("filter"),
			)),
			"cleanPods": call(KubeDelete, KubeDeleteParams(
				value=KubeDeleteParamsValue(
					apiVersion="v1",
					kind="pod",
					metadata=KubeDeleteParamsValueMetadata(
						name=ctx.name,
						namespace=cue("targetNamespace"),
					),
				),
				filter=cue("filter"),
			)),
		},
	},
	imports=["vela/kube"],
))
