"""vela-addon, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, bool_type, call, context, cue, decl,
                                     each, eq, ne, not_, or_, param_refs, raw_param, source_schema, string_type)
from vela_definitions.roles import define_source
from vela_definitions.source import KubeList, KubeListParams, KubeListParamsFilter

p = param_refs()
ctx = context()

print(define_source(
	"vela-addon",
	imports=["vela/kube"],
	helpers={
		"#ApplicationKind": {
			"apiVersion": "core.oam.dev/v1beta1",
			"kind": "Application",
		},
		# A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus"): all_of(source_schema, {
			"storage": {
				"storageTTL": "1m",
				"onStaleFailure": "fail",
			},
		}),
	},
	with_=[cue("LiveStatus")],
	description="Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail.",
	schema={
		"installed": bool_type,
		"running": bool_type,
		"app": string_type,
		"namespace": string_type,
	},
	params=decl({
		"name": string().describe("Name of the addon, as `vela addon list` reports it"),
		"namespace": string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace.").default("vela-system"),
	}),
	run={
		# interpolated, so the parameter's default is settled before it meets kube.#List's own default for filter.namespace
		"_addonNamespace": cue("\"\\(params.namespace.value)\""),
		"_apps": call(KubeList, KubeListParams(
			resource=cue("#ApplicationKind"),
			filter=KubeListParamsFilter(
				namespace=cue("_addonNamespace"),
				matchingLabels={
					"addons.oam.dev/name": p.name,
				},
			),
		)),
		"_items": cue("*_apps.$returns.items | []"),
		"_found": cue("len(_items) \u003e 0"),
		"output": {
			"installed": cue("_found"),
			"running": cue("[if _found if (*_items[0].status.status | \"\") == \"running\" {true}, false][0]"),
			"app": cue("[if _found {_items[0].metadata.name}, \"\"][0]"),
			"namespace": cue("_addonNamespace"),
		},
	},
))
