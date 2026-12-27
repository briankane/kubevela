"""export2config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, string
from vela_definitions.define import (If, Let, and_, at, call, context, decl, def_, eq, fail, first_of, hidden, len_,
                                     local, only_if, or_else, param_of, param_refs, parameter_schema, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import config_map
from vela_definitions.stdlib import list_
from vela_definitions.k8s import ConfigMapRef
from vela_definitions.providers import KubeApply, KubeApplyParamsOf

p = param_refs()
ctx = context()
exportCluster = def_("ExportCluster")
place = hidden("place")
at_ = local("at")

print(define_workflow_step(
	"export2config",
	imports=["vela/kube"],
	helpers={
		exportCluster: parameter_schema.with_({
			"type": string_type,
			"default": "",
		}),
	},
	description="Export data to specified Kubernetes ConfigMap in your workflow.",
	params=decl({
		"configName": string().describe("Specify the name of the config map"),
		"environment": string().describe("The project's environment to use, in place of a namespace").optional(),
		"namespace": string().describe("Specify the namespace of the config map").optional(),
		"data": param_of({}).describe("Specify the data of config map"),
		"cluster": exportCluster.with_({
			"description": "Specify the cluster of the config map",
		}),
	}),
	category="Resource Management",
	idempotent=True,
	run={
		# The environment's namespace and cluster, or those given.
		place: {
			If(p.environment.is_unset()): {
				"namespace": or_else(p.namespace, ctx.namespace),
				"cluster": p.cluster,
			},
			If(p.environment.is_set()): {
				Let("at"): or_else(at(ctx.project.environments, p.environment), fail(fmt("the project has no environment {}", p.environment))),
				"namespace": at_.namespace,
				"cluster": first_of(only_if(and_(eq(p.cluster, ""), eq(len_(at_.clusters), 1)), at(at_.clusters, 0)), only_if(eq(p.cluster, ""), fail(fmt("environment {} is on several clusters: set cluster", p.environment))), only_if(list_.contains(at_.clusters, p.cluster), p.cluster), fail(fmt("environment {} is not on cluster {}", p.environment, p.cluster))),
			},
		},
		"apply": call(KubeApply.of(ConfigMapRef), KubeApplyParamsOf(
			cluster=place.cluster,
			value=config_map({
				"metadata": {
					"name": p.configName,
					"namespace": place.namespace,
				},
				"data": p.data,
			}),
		)),
	},
))
