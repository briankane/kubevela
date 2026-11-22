"""vela-app, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, bool_type, call, context, cue, decl,
                                     def_, each, eq, hidden, list_type, local, ne, not_, optional, or_, param_refs,
                                     raw_param, source_schema, string_type)
from vela_definitions.roles import define_source
from vela_definitions.kinds import application
from vela_definitions.source import KubeGet, KubeGetParams

p = param_refs()
ctx = context()
application_ = def_("Application")
applicationKind = def_("ApplicationKind")
clusterOf = def_("ClusterOf")
name = def_("name")
namespace = def_("namespace")
service = def_("service")
liveStatus = local("LiveStatus")
app = hidden("app")
clusters = hidden("clusters")
names = hidden("names")
ns = hidden("ns")
placed = hidden("placed")
services = hidden("services")
status = hidden("status")
s = local("s")

print(define_source(
	"vela-app",
	imports=["vela/kube"],
	helpers={
		applicationKind: application({}),
		# An Application by name and namespace, as kube.#Get takes it.
		application_: cue(r'''{
	#ApplicationKind
	#name:      string
	#namespace: string
	metadata: {
		name:      #name
		namespace: #namespace
	}
}'''),
		# The cluster an Application's service entry is placed in, the hub reporting none.
		clusterOf: {
			service: cue("_"),
			"out": cue("[if (*#service.cluster | \"\") != \"\" {*#service.cluster | \"\"}, \"local\"][0]"),
		},
		# A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus"): all_of(source_schema, {
			"storage": {
				"storageTTL": "1m",
				"onStaleFailure": "fail",
			},
		}),
	},
	with_=[liveStatus],
	description="The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.",
	schema={
		"name": string_type,
		"namespace": string_type,
		"phase": string_type,
		"healthy": bool_type,
		optional("revision"): string_type,
		optional("workflow"): {
			"mode": string_type,
			"phase": string_type,
			"suspend": bool_type,
			"terminated": bool_type,
			"finished": bool_type,
			"message": string_type,
		},
		"components": list_type(string_type),
		"clusters": list_type(string_type),
		"services": cue(r'''{
	[string]: {
		healthy: bool
		clusters: [string]: {
			healthy:   bool
			message:   string
			namespace: string
		}
	}
}'''),
	},
	params=decl({
		"name": string().describe("Name of the Application to read"),
		"namespace": string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
	}),
	run={
		ns: cue("*params.namespace.value | context.namespace"),
		app: call(KubeGet, KubeGetParams(
			resource=all_of(application_, {
				name: p.name,
				namespace: ns,
			}),
		)),
		status: cue("*_app.$returns.status | {}"),
		services: cue("*_status.services | []"),
		placed: [
			each(For("s", services), {
				"name": s.name,
				"cluster": cue("(#ClusterOf \u0026 {#service: s}).out"),
				"healthy": s.healthy,
				"message": cue("*s.message | \"\""),
				"namespace": cue("*s.namespace | \"\""),
			}),
		],
		names: cue("[for n in {for p in _placed {\"\\(p.name)\": p.name}} {n}]"),
		clusters: cue("[for c in {for p in _placed {\"\\(p.cluster)\": p.cluster}} {c}]"),
		"output": {
			"name": p.name,
			"namespace": ns,
			"phase": cue("*_status.status | \"unknown\""),
			"healthy": and_(cue("(len(_services) \u003e 0)"), eq(cue("len([for s in _services if !s.healthy {s}])"), 0)),
			If(status.latestRevision.is_set()): {
				"revision": status.latestRevision.name,
			},
			If(status.workflow.is_set()): {
				"workflow": {
					"mode": cue("*_status.workflow.mode | \"\""),
					"phase": cue("*_status.workflow.status | \"unknown\""),
					"suspend": cue("*_status.workflow.suspend | false"),
					"terminated": cue("*_status.workflow.terminated | false"),
					"finished": cue("*_status.workflow.finished | false"),
					"message": cue("*_status.workflow.message | \"\""),
				},
			},
			"components": names,
			"clusters": clusters,
			"services": cue(r'''{
	for n in _names {
		"\(n)": {
			healthy: len([for p in _placed if p.name == n if !p.healthy {p}]) == 0
			clusters: {
				for p in _placed if p.name == n {
					"\(p.cluster)": {
						healthy:   p.healthy
						message:   p.message
						namespace: p.namespace
					}
				}
			}
		}
	}
}'''),
		},
	},
))
