"""vela-component, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)
from vela_definitions.source import KubeGet, KubeGetParams

p = param_refs()
ctx = context()

print(define(
	"source",
	"vela-component",
	all_of(cue("LiveStatus"), {
		"description": "The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.",
		"schema": {
			"name": cue("string"),
			"healthy": cue("bool"),
			"workloadHealthy": cue("bool"),
			"message": cue("string"),
			"details": cue(r'''{
	[string]: string
}'''),
			"cluster": cue("string"),
			"namespace": cue("string"),
			"traits": cue(r'''{
	[string]: {
		healthy: bool
		pending: bool
		message: string
		details: [string]: string
	}
}'''),
		},
		"params": decl({
			"app": string().describe("Name of the Application"),
			"component": string().describe("Name of the component within it"),
			"namespace": string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
			"cluster": string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
		}),
		"run": {
			"_ns": cue("*params.namespace.value | context.namespace"),
			"_app": call(KubeGet, KubeGetParams(
				resource=all_of(cue("#Application"), {
					"#name": p.app,
					"#namespace": cue("_ns"),
				}),
			)),
			"_cluster": cue("*params.cluster.value | \"local\""),
			"_services": cue("*_app.$returns.status.services | []"),
			"_named": [
				each(Clause("for s in _services if s.name == params.component.value"), {
					"cluster": cue("(#ClusterOf \u0026 {#service: s}).out"),
					"svc": cue("s"),
				}),
			],
			"_matches": cue("[for p in _named if p.cluster == _cluster {p}]"),
			"errs": cue(r'''[
	if len(_named) == 0 {
		"application \(_ns)/\(params.app.value) reports no component \(params.component.value)"
	},
	if len(_named) > 0 && len(_matches) == 0 {
		"component \(params.component.value) of application \(_ns)/\(params.app.value) is not placed in cluster \(_cluster); it is in: " +
		strings.Join([for p in _named {p.cluster}], ", ")
	},
]'''),
			"_svc": cue("[if len(_matches) \u003e 0 {_matches[0].svc}, {}][0]"),
			"_traits": cue("*_svc.traits | []"),
			"output": {
				"name": p.component,
				"healthy": cue("*_svc.healthy | false"),
				"workloadHealthy": cue("*_svc.workloadHealthy | false"),
				"message": cue("*_svc.message | \"\""),
				"details": cue("*_svc.details | {}"),
				"cluster": cue("_cluster"),
				"namespace": cue("*_svc.namespace | _ns"),
				# Keyed by type, so where a component carries two traits of one type the first wins:
				# the guard emits an entry only at the first index of its type.
				"traits": cue(r'''{
	for i, t in _traits if [for j, u in _traits if u.type == t.type {j}][0] == i {
		"\(t.type)": {
			healthy: t.healthy
			pending: *t.pending | false
			message: *t.message | ""
			details: *t.details | {}
		}
	}
}'''),
			},
		},
	}),
	imports=["strings", "vela/kube"],
	helpers={
		"#ApplicationKind": {
			"apiVersion": "core.oam.dev/v1beta1",
			"kind": "Application",
		},
		# An Application by name and namespace, as kube.#Get takes it.
		"#Application": cue(r'''{
	#ApplicationKind
	#name:      string
	#namespace: string
	metadata: {
		name:      #name
		namespace: #namespace
	}
}'''),
		# The cluster an Application's service entry is placed in, the hub reporting none.
		"#ClusterOf": {
			"#service": cue("_"),
			"out": cue("[if (*#service.cluster | \"\") != \"\" {*#service.cluster | \"\"}, \"local\"][0]"),
		},
		# A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus"): all_of(cue("definition.#Source"), {
			"storage": {
				"storageTTL": "1m",
				"onStaleFailure": "fail",
			},
		}),
	},
))
