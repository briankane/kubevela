"""apply-deployment, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, integer, list_of, string
from vela_definitions.define import (If, Let, call, context, decl, eq, local, or_else, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import deployment
from vela_definitions.k8s import DeploymentRef
from vela_definitions.providers import BuiltinConditionalWait, BuiltinConditionalWaitParams, KubeApply, KubeApplyParamsOf

p = param_refs()
ctx = context()
output = KubeApply.of(DeploymentRef).result("output")
readyReplicas = local("readyReplicas")

print(define_workflow_step(
	"apply-deployment",
	imports=["vela/builtin", "vela/kube"],
	description="Apply deployment with specified image and cmd.",
	alias="",
	params=decl({
		"image": string(),
		"replicas": integer().default(1),
		"cluster": string().default(""),
		"cmd": list_of(string()).optional(),
	}),
	category="Resource Management",
	run={
		"output": call(KubeApply.of(DeploymentRef), KubeApplyParamsOf(
			cluster=p.cluster,
			value=deployment({
				"metadata": {
					"name": ctx.stepName,
					"namespace": ctx.namespace,
				},
				"spec": {
					"selector": {
						"matchLabels": {
							"workflow.oam.dev/step-name": fmt("{}-{}", ctx.name, ctx.stepName),
						},
					},
					"replicas": p.replicas,
					"template": {
						"metadata": {
							"labels": {
								"workflow.oam.dev/step-name": fmt("{}-{}", ctx.name, ctx.stepName),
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
		Let("readyReplicas"): or_else(output.returns().value.status.readyReplicas, 0),
		"wait": call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
			continue_=eq(readyReplicas, p.replicas),
		)),
	},
))
