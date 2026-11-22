"""vela-app, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, bool_type, call, clauses,
                                     context, cue, decl, def_, each, embed, eq, field, first_of, gt, hidden, key, len_,
                                     list_type, local, map_type, ne, not_, one_of, optional, or_, param_refs, raw_param,
                                     source_schema, string_type)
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
c = local("c")
n = local("n")
p_ = local("p")
s = local("s")

print(define_source(
	"vela-app",
	imports=["vela/kube"],
	helpers={
		applicationKind: application({}),
		# An Application by name and namespace, as kube.#Get takes it.
		application_: {
			embed(): applicationKind,
			name: string_type,
			namespace: string_type,
			"metadata": {
				"name": name,
				"namespace": namespace,
			},
		},
		# The cluster an Application's service entry is placed in, the hub reporting none.
		clusterOf: {
			service: any_type,
			"out": first_of(each(If(ne(one_of("").default(service.cluster), "")), one_of("").default(service.cluster)), "local"),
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
		"services": map_type({
			"healthy": bool_type,
			"clusters": map_type({
				"healthy": bool_type,
				"message": string_type,
				"namespace": string_type,
			}),
		}),
	},
	params=decl({
		"name": string().describe("Name of the Application to read"),
		"namespace": string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
	}),
	run={
		ns: one_of(ctx.namespace).default(p.namespace),
		app: call(KubeGet, KubeGetParams(
			resource=all_of(application_, {
				name: p.name,
				namespace: ns,
			}),
		)),
		status: one_of({}).default(app["$returns"].status),
		services: one_of([]).default(status.services),
		placed: [
			each(For("s", services), {
				"name": s.name,
				"cluster": field(all_of(clusterOf, {
					service: s,
				}), "out"),
				"healthy": s.healthy,
				"message": one_of("").default(s.message),
				"namespace": one_of("").default(s.namespace),
			}),
		],
		names: [
			each(For("n", {
				For("p", placed): {
					key(fmt("{}", p_.name)): p_.name,
				},
			}), n),
		],
		clusters: [
			each(For("c", {
				For("p", placed): {
					key(fmt("{}", p_.cluster)): p_.cluster,
				},
			}), c),
		],
		"output": {
			"name": p.name,
			"namespace": ns,
			"phase": one_of("unknown").default(status.status),
			"healthy": and_(gt(len_(services), 0), eq(len_([
				each(clauses(For("s", services), If(not_(s.healthy))), s),
			]), 0)),
			If(status.latestRevision.is_set()): {
				"revision": status.latestRevision.name,
			},
			If(status.workflow.is_set()): {
				"workflow": {
					"mode": one_of("").default(status.workflow.mode),
					"phase": one_of("unknown").default(status.workflow.status),
					"suspend": one_of(False).default(status.workflow.suspend),
					"terminated": one_of(False).default(status.workflow.terminated),
					"finished": one_of(False).default(status.workflow.finished),
					"message": one_of("").default(status.workflow.message),
				},
			},
			"components": names,
			"clusters": clusters,
			"services": {
				For("n", names): {
					key(fmt("{}", n)): {
						"healthy": eq(len_([
							each(clauses(For("p", placed), If(eq(p_.name, n)), If(not_(p_.healthy))), p_),
						]), 0),
						"clusters": {
							clauses(For("p", placed), If(eq(p_.name, n))): {
								key(fmt("{}", p_.cluster)): {
									"healthy": p_.healthy,
									"message": p_.message,
									"namespace": p_.namespace,
								},
							},
						},
					},
				},
			},
		},
	},
))
