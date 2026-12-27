"""apply-deployment, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, integer, list_of, string
from vela_definitions.define import (If, Let, and_, at, call, context, decl, eq, fail, first_of, hidden, len_, local,
                                     only_if, or_else, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import deployment
from vela_definitions.stdlib import list_
from vela_definitions.k8s import DeploymentRef
from vela_definitions.providers import BuiltinConditionalWait, BuiltinConditionalWaitParams, KubeApply, KubeApplyParamsOf

p = param_refs()
ctx = context()
place = hidden("place")
at_ = local("at")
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
		"environment": string().describe("The project's environment to use, in place of a namespace").optional(),
		"cmd": list_of(string()).optional(),
	}),
	category="Resource Management",
	idempotent=True,
	run={
		# The environment's namespace and cluster, or those given.
		place: {
			If(p.environment.is_unset()): {
				"namespace": ctx.namespace,
				"cluster": p.cluster,
			},
			If(p.environment.is_set()): {
				Let("at"): or_else(at(ctx.project.environments, p.environment), fail(fmt("the project has no environment {}", p.environment))),
				"namespace": at_.namespace,
				"cluster": first_of(only_if(and_(eq(p.cluster, ""), eq(len_(at_.clusters), 1)), at(at_.clusters, 0)), only_if(eq(p.cluster, ""), fail(fmt("environment {} is on several clusters: set cluster", p.environment))), only_if(list_.contains(at_.clusters, p.cluster), p.cluster), fail(fmt("environment {} is not on cluster {}", p.environment, p.cluster))),
			},
		},
		"output": call(KubeApply.of(DeploymentRef), KubeApplyParamsOf(
			cluster=place.cluster,
			value=deployment({
				"metadata": {
					"name": ctx.stepName,
					"namespace": place.namespace,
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
