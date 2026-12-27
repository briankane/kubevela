"""clean-jobs, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, string
from vela_definitions.define import (If, Let, and_, at, call, context, decl, eq, fail, first_of, hidden, len_, local,
                                     object_type, only_if, or_else, param_of, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import job
from vela_definitions.stdlib import list_
from vela_definitions.providers import KubeDelete, KubeDeleteParams, KubeDeleteParamsValue, KubeDeleteParamsValueMetadata

p = param_refs()
ctx = context()
place = hidden("place")
at_ = local("at")
filter = local("filter")
targetNamespace = local("targetNamespace")

print(define_workflow_step(
	"clean-jobs",
	imports=["vela/kube"],
	description="clean applied jobs in the cluster",
	params=decl({
		"labelselector": param_of(object_type).optional(),
		"namespace": string().default(ctx.namespace),
		"cluster": string().describe("The cluster to clean, default is the current control plane cluster").default(""),
		"environment": string().describe("The project's environment to use, in place of a namespace").optional(),
	}),
	category="Resource Management",
	idempotent=True,
	run={
		# The environment's namespace and cluster, or those given.
		place: {
			If(p.environment.is_unset()): {
				"namespace": p.namespace,
				"cluster": p.cluster,
			},
			If(p.environment.is_set()): {
				Let("at"): or_else(at(ctx.project.environments, p.environment), fail(fmt("the project has no environment {}", p.environment))),
				"namespace": at_.namespace,
				"cluster": first_of(only_if(and_(eq(p.cluster, ""), eq(len_(at_.clusters), 1)), at(at_.clusters, 0)), only_if(eq(p.cluster, ""), fail(fmt("environment {} is on several clusters: set cluster", p.environment))), only_if(list_.contains(at_.clusters, p.cluster), p.cluster), fail(fmt("environment {} is not on cluster {}", p.environment, p.cluster))),
			},
		},
		# Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
		Let("targetNamespace"): fmt("{}", place.namespace),
		Let("filter"): {
			"namespace": targetNamespace,
			If(p.labelselector.is_set()): {
				"matchingLabels": p.labelselector,
			},
			If(p.labelselector.is_unset()): {
				"matchingLabels": {
					"workflow.oam.dev/name": ctx.name,
				},
			},
		},
		"cleanJobs": call(KubeDelete, KubeDeleteParams(
			cluster=place.cluster,
			value=job({
				"metadata": {
					"name": ctx.name,
					"namespace": targetNamespace,
				},
			}),
			filter=filter,
		)),
		"cleanPods": call(KubeDelete, KubeDeleteParams(
			cluster=place.cluster,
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
