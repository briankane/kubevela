"""flow-note, decompiled by structured.DecompileCrate."""
from vela_definitions.core import string
from vela_definitions.define import (call, context, decl, map_type, param_of, param_refs, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import config_map
from vela_definitions.k8s import ConfigMapRef
from vela_definitions.providers import KubeApply, KubeApplyParamsOf

p = param_refs()
ctx = context()

v1_flow_note = define_workflow_step(
	"flow-note",
	imports=["vela/kube"],
	description="Applies a ConfigMap in the Application's namespace holding the given data.",
	params=decl({
		"name": string().describe("Name of the ConfigMap to apply"),
		"data": param_of(map_type(string_type)).describe("Data the ConfigMap holds"),
	}),
	run={
		"apply": call(KubeApply.of(ConfigMapRef), KubeApplyParamsOf(
			value=config_map({
				"metadata": {
					"name": p.name,
					"namespace": ctx.namespace,
				},
				"data": p.data,
			}),
		)),
	},
)
