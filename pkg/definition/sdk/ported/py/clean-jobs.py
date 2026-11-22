"""clean-jobs, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     local, ne, not_, object_type, or_, param_of, param_refs, raw_param)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import job
from vela_definitions.providers import KubeDelete, KubeDeleteParams, KubeDeleteParamsValue, KubeDeleteParamsValueMetadata

p = param_refs()
ctx = context()
filter = local("filter")
targetNamespace = local("targetNamespace")

print(define_workflow_step(
	"clean-jobs",
	imports=["vela/kube"],
	description="clean applied jobs in the cluster",
	category="Resource Management",
	params=decl({
		"labelselector": param_of(object_type).optional(),
		"namespace": string().default(ctx.namespace),
	}),
	run={
		# Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
		Let("targetNamespace"): cue("\"\\(params.namespace.value)\""),
		Let("filter"): {
			"namespace": targetNamespace,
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
			value=job({
				"metadata": {
					"name": ctx.name,
					"namespace": targetNamespace,
				},
			}),
			filter=filter,
		)),
		"cleanPods": call(KubeDelete, KubeDeleteParams(
			value=KubeDeleteParamsValue(
				apiVersion="v1",
				kind="pod",
				metadata=KubeDeleteParamsValueMetadata(
					name=ctx.name,
					namespace=targetNamespace,
				),
			),
			filter=filter,
		)),
	},
))
