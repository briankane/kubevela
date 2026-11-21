"""vela-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"source",
	"vela-config",
	{
		"description": "Reads a KubeVela Config: its properties, the ConfigTemplate it satisfies, and references to the Secret and named objects that template produced. Output values are never returned, only their references. A Config marked sensitive is refused.",
		"schema": {
			Doc("properties"): "+sensitive",
			"properties": cue("_"),
			"template": cue(r'''{
	name:       string
	namespace?: string
}'''),
			"output": cue(r'''{
	apiVersion: string
	kind:       string
	name:       string
	namespace?: string
}'''),
			"outputs": cue(r'''{
	[string]: {
		apiVersion: string
		kind:       string
		name:       string
		namespace?: string
	}
}'''),
		},
		"storage": {
			"storageTTL": "5m",
			"onStaleFailure": "use-stale",
		},
		"params": decl({
			"name": string().describe("Name of the Config"),
			"namespace": string().describe("Namespace it lives in. Defaults to vela-system.").optional(),
		}),
		"run": {
			"_consumerNamespace": ctx.appNamespace,
			"_cfg": cue(r'''velaconfig.#Read & {
	$params: {
		name: params.name.value
		if params.namespace.value != _|_ {
			namespace: params.namespace.value
		}
	}
}'''),
			"output": {
				"properties": cue("_cfg.$returns.properties"),
				"template": cue("_cfg.$returns.template"),
				"output": cue("_cfg.$returns.output"),
				"outputs": cue("_cfg.$returns.outputs"),
			},
		},
	},
	imports=["vela/velaconfig"],
))
