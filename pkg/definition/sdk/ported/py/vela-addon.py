"""vela-addon, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, string
from vela_definitions.define import (Let, at, bool_type, call, context, decl, def_, eq, field, first_of, gt, hidden,
                                     len_, local, one_of, only_if, param_refs, source_schema, string_type)
from vela_definitions.roles import define_source
from vela_definitions.kinds import application
from vela_definitions.source import KubeList, KubeListParams, KubeListParamsFilter

p = param_refs()
ctx = context()
applicationKind = def_("ApplicationKind")
liveStatus = local("LiveStatus")
addonNamespace = hidden("addonNamespace")
apps = KubeList.hidden("apps")
found = hidden("found")
items = hidden("items")

print(define_source(
	"vela-addon",
	imports=["vela/kube"],
	helpers={
		applicationKind: application({}),
		# A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus"): source_schema.with_({
			"storage": {
				"storageTTL": "1m",
				"onStaleFailure": "fail",
			},
		}),
	},
	with_=[liveStatus],
	description="Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail. It lists the addon's Applications in vela-system (or the namespace given), so it is for Applications in that namespace; an Application elsewhere needs that namespace to grant it reads (definition.oam.dev/readable-from).",
	params=decl({
		"name": string().describe("Name of the addon, as `vela addon list` reports it"),
		"namespace": string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace. An Application outside it needs it to grant reads with definition.oam.dev/readable-from.").default("vela-system"),
	}),
	schema={
		"installed": bool_type,
		"running": bool_type,
		"app": string_type,
		"namespace": string_type,
	},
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
		items: one_of([]).default(apps.returns().get("items")),
		found: gt(len_(items), 0),
		"output": {
			"installed": found,
			"running": first_of(only_if(found, only_if(eq(one_of("").default(field(at(items, 0), "status", "status")), "running"), True)), False),
			"app": first_of(only_if(found, field(at(items, 0), "metadata", "name")), ""),
			"namespace": addonNamespace,
		},
	},
))
