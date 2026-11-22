"""vela-addon, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, at, bool_type, call, clauses,
                                     context, cue, decl, def_, each, eq, field, first_of, gt, hidden, len_, local, ne,
                                     not_, one_of, or_, param_refs, raw_param, source_schema, string_type)
from vela_definitions.roles import define_source
from vela_definitions.kinds import application
from vela_definitions.source import KubeList, KubeListParams, KubeListParamsFilter

p = param_refs()
ctx = context()
applicationKind = def_("ApplicationKind")
liveStatus = local("LiveStatus")
addonNamespace = hidden("addonNamespace")
apps = hidden("apps")
found = hidden("found")
items = hidden("items")

print(define_source(
	"vela-addon",
	imports=["vela/kube"],
	helpers={
		applicationKind: application({}),
		# A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus"): all_of(source_schema, {
			"storage": {
				"storageTTL": "1m",
				"onStaleFailure": "fail",
			},
		}),
	},
	with_=[liveStatus],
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
		addonNamespace: fmt("{}", p.namespace),
		apps: call(KubeList, KubeListParams(
			resource=applicationKind,
			filter=KubeListParamsFilter(
				namespace=addonNamespace,
				matchingLabels={
					"addons.oam.dev/name": p.name,
				},
			),
		)),
		items: one_of([]).default(apps["$returns"].items),
		found: gt(len_(items), 0),
		"output": {
			"installed": found,
			"running": first_of(each(clauses(If(found), If(eq(one_of("").default(field(at(items, 0), "status", "status")), "running"))), True), False),
			"app": first_of(each(If(found), field(at(items, 0), "metadata", "name")), ""),
			"namespace": addonNamespace,
		},
	},
))
