"""vela-app, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, string
from vela_definitions.define import (If, Let, and_, any_type, bool_type, call, context, decl, def_, eq, field, first_of,
                                     gt, hidden, key, len_, list_for, list_type, local, map_type, ne, not_, obj_for,
                                     one_of, only_if, optional, param_refs, source_schema, spread, string_type)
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
app = KubeGet.hidden("app")
clusters = hidden("clusters")
names = hidden("names")
ns = hidden("ns")
placed = hidden("placed")
services = hidden("services")
status = hidden("status")

print(define_source(
	"vela-app",
	imports=["vela/kube"],
	helpers={
		applicationKind: application({}),
		# An Application by name and namespace, as kube.#Get takes it.
		application_: {
			**spread(applicationKind),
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
			"out": first_of(only_if(ne(one_of("").default(service.cluster), ""), one_of("").default(service.cluster)), "local"),
		},
		# A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus"): source_schema.with_({
			"storage": {
				"storageTTL": "1m",
				"onStaleFailure": "fail",
			},
		}),
	},
	with_=[liveStatus],
	description="The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.",
	params=decl({
		"name": string().describe("Name of the Application to read"),
		"namespace": string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
	}),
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
	run={
		ns: one_of(ctx.namespace).default(p.namespace),
		app: call(KubeGet, KubeGetParams(
			resource=application_.with_({
				name: p.name,
				namespace: ns,
			}),
		)),
		status: one_of({}).default(app.returns().get("status")),
		services: one_of([]).default(status.services),
		placed: list_for(services, lambda service2: {
				"name": service2.name,
				"cluster": field(clusterOf.with_({
					service: service2,
				}), "out"),
				"healthy": service2.healthy,
				"message": one_of("").default(service2.message),
				"namespace": one_of("").default(service2.namespace),
			}),
		names: list_for({
			**spread(obj_for(placed, lambda placed2: {
					key(fmt("{}", placed2.name)): placed2.name,
				})),
		}, lambda item: item),
		clusters: list_for({
			**spread(obj_for(placed, lambda placed2: {
					key(fmt("{}", placed2.cluster)): placed2.cluster,
				})),
		}, lambda item: item),
		"output": {
			"name": p.name,
			"namespace": ns,
			"phase": one_of("unknown").default(status.status),
			"healthy": and_(gt(len_(services), 0), eq(len_(list_for(services, lambda service2: only_if(not_(service2.healthy), service2))), 0)),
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
				**spread(obj_for(names, lambda name2: {
						key(fmt("{}", name2)): {
							"healthy": eq(len_(list_for(placed, lambda placed2: only_if(eq(placed2.name, name2), only_if(not_(placed2.healthy), placed2)))), 0),
							"clusters": {
								**spread(obj_for(placed, lambda placed2: only_if(eq(placed2.name, name2), {
										key(fmt("{}", placed2.cluster)): {
											"healthy": placed2.healthy,
											"message": placed2.message,
											"namespace": placed2.namespace,
										},
									}))),
							},
						},
					})),
			},
		},
	},
))
