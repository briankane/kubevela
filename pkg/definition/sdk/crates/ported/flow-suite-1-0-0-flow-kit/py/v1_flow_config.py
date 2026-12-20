"""flow-config, decompiled by structured.DecompileCrate."""
from vela_definitions.core import string
from vela_definitions.define import (call, context, decl, hidden, map_type, param_refs, string_type)
from vela_definitions.roles import define_source
from vela_definitions.kinds import config_map
from vela_definitions.source import KubeGet, KubeGetParams

p = param_refs()
ctx = context()
cm = KubeGet.hidden("cm")

v1_flow_config = define_source(
	"flow-config",
	imports=["vela/kube"],
	description="Reads a ConfigMap's data from the Application's own namespace.",
	params=decl({
		"name": string().describe("Name of the ConfigMap, read from the Application's own namespace"),
	}),
	schema={
		"data": map_type(string_type),
	},
	storage={
		"storageTTL": "30s",
	},
	run={
		cm: call(KubeGet, KubeGetParams(
			cluster=ctx.cluster,
			resource=config_map({
				"metadata": {
					"name": p.name,
					"namespace": ctx.namespace,
				},
			}),
		)),
		"output": {
			"data": cm.returns().get("data"),
		},
	},
)
