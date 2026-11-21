"""vela-addon, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"source",
	"vela-addon",
	all_of(cue("LiveStatus"), {
		"description": "Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail.",
		"schema": {
			"installed": cue("bool"),
			"running": cue("bool"),
			"app": cue("string"),
			"namespace": cue("string"),
		},
		"params": decl({
			"name": string().describe("Name of the addon, as `vela addon list` reports it"),
			"namespace": string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace.").default("vela-system"),
		}),
		"run": {
			"_addonNamespace": cue("\"\\(params.namespace.value)\""),
			"_apps": cue(r'''kube.#List & {
	$params: {
		resource: #ApplicationKind
		filter: {
			namespace: _addonNamespace
			matchingLabels: "addons.oam.dev/name": params.name.value
		}
	}
}'''),
			"_items": cue("*_apps.$returns.items | []"),
			"_found": cue("len(_items) \u003e 0"),
			"output": {
				"installed": cue("_found"),
				"running": cue("[if _found if (*_items[0].status.status | \"\") == \"running\" {true}, false][0]"),
				"app": cue("[if _found {_items[0].metadata.name}, \"\"][0]"),
				"namespace": cue("_addonNamespace"),
			},
		},
	}),
	imports=["vela/kube"],
	prelude=r'''#ApplicationKind: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
}

// A source reporting live status: kept for a minute, and never served stale.
let LiveStatus = definition.#Source & {
	storage: {storageTTL: "1m", onStaleFailure: "fail"}
}
''',
))
