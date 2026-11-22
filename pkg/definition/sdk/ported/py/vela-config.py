"""vela-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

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
			"template": {
				"name": cue("string"),
				"namespace?": cue("string"),
			},
			"output": {
				"apiVersion": cue("string"),
				"kind": cue("string"),
				"name": cue("string"),
				"namespace?": cue("string"),
			},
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
			# Which configs a source may read depends on the namespace of the Application it resolves
			# for, so the resolved value is cached per namespace rather than shared across them.
			"_consumerNamespace": ctx.appNamespace,
			"_cfg": all_of(cue("velaconfig.#Read"), {
				"$params": {
					"name": p.name,
					If(p.namespace.is_set()): {
						"namespace": p.namespace,
					},
				},
			}),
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
