"""apply-object, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, string
from vela_definitions.define import (If, Let, and_, at, context, decl, eq, fail, first_of, hidden, len_, local,
                                     object_type, only_if, or_else, param_of, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.stdlib import list_
from vela_definitions.providers import KubeApply

p = param_refs()
ctx = context()
place = hidden("place")
at_ = local("at")

print(define_workflow_step(
	"apply-object",
	imports=["vela/kube"],
	description="Apply raw kubernetes objects for your workflow steps",
	params=decl({
		"value": param_of(object_type).describe("Specify Kubernetes native resource object to be applied"),
		"environment": string().describe("The project's environment to use, in place of a namespace").optional(),
		"cluster": string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
	}),
	category="Resource Management",
	idempotent=True,
	run={
		# The environment's namespace and cluster, or those given.
		place: {
			If(p.environment.is_unset()): {
				"cluster": p.cluster,
			},
			If(p.environment.is_set()): {
				Let("at"): or_else(at(ctx.project.environments, p.environment), fail(fmt("the project has no environment {}", p.environment))),
				"namespace": at_.namespace,
				"cluster": first_of(only_if(and_(eq(p.cluster, ""), eq(len_(at_.clusters), 1)), at(at_.clusters, 0)), only_if(eq(p.cluster, ""), fail(fmt("environment {} is on several clusters: set cluster", p.environment))), only_if(list_.contains(at_.clusters, p.cluster), p.cluster), fail(fmt("environment {} is not on cluster {}", p.environment, p.cluster))),
			},
		},
		"apply": KubeApply.call_with({
			"value": p.value,
			"cluster": place.cluster,
			If(p.environment.is_set()): {
				"value": {
					"metadata": {
						"namespace": place.namespace,
					},
				},
			},
		}),
	},
))
