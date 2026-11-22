"""vela-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (Doc, If, all_of, any_type, context, decl, hidden, map_type, optional, param_refs,
                                     sensitive, string_type)
from vela_definitions.roles import define_source
from vela_definitions.source import VelaconfigRead

p = param_refs()
ctx = context()
cfg = hidden("cfg")
consumerNamespace = hidden("consumerNamespace")

print(define_source(
	"vela-config",
	imports=["vela/velaconfig"],
	description="Reads a KubeVela Config: its properties, the ConfigTemplate it satisfies, and references to the Secret and named objects that template produced. Output values are never returned, only their references. A Config marked sensitive is refused.",
	schema={
		Doc("properties"): sensitive(),
		"properties": any_type,
		"template": {
			"name": string_type,
			optional("namespace"): string_type,
		},
		"output": {
			"apiVersion": string_type,
			"kind": string_type,
			"name": string_type,
			optional("namespace"): string_type,
		},
		"outputs": map_type({
			"apiVersion": string_type,
			"kind": string_type,
			"name": string_type,
			optional("namespace"): string_type,
		}),
	},
	storage={
		"storageTTL": "5m",
		"onStaleFailure": "use-stale",
	},
	params=decl({
		"name": string().describe("Name of the Config"),
		"namespace": string().describe("Namespace it lives in. Defaults to vela-system.").optional(),
	}),
	run={
		# Which configs a source may read depends on the namespace of the Application it resolves
		# for, so the resolved value is cached per namespace rather than shared across them.
		consumerNamespace: ctx.appNamespace,
		cfg: all_of(VelaconfigRead, {
			"$params": {
				"name": p.name,
				If(p.namespace.is_set()): {
					"namespace": p.namespace,
				},
			},
		}),
		"output": {
			"properties": cfg["$returns"].properties,
			"template": cfg["$returns"].template,
			"output": cfg["$returns"].output,
			"outputs": cfg["$returns"].outputs,
		},
	},
))
