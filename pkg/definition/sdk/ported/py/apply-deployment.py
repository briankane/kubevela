"""apply-deployment, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     local, ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import deployment
from vela_definitions.providers import BuiltinConditionalWait, BuiltinConditionalWaitParams, KubeApply, KubeApplyParams

p = param_refs()
ctx = context()
readyReplicas = local("readyReplicas")

print(define_workflow_step(
	"apply-deployment",
	imports=["vela/builtin", "vela/kube"],
	description="Apply deployment with specified image and cmd.",
	alias="",
	category="Resource Management",
	params=decl({
		"image": string(),
		"replicas": integer().default(1),
		"cluster": string().default(""),
		"cmd": list_of(string()).optional(),
	}),
	run={
		"output": call(KubeApply, KubeApplyParams(
			cluster=p.cluster,
			value=deployment({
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
			}),
		)),
		# Kubernetes omits readyReplicas while it is zero.
		Let("readyReplicas"): cue("[if output.$returns.value.status.readyReplicas != _|_ {output.$returns.value.status.readyReplicas}, 0][0]"),
		"wait": call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
			continue_=eq(readyReplicas, p.replicas),
		)),
	},
))
