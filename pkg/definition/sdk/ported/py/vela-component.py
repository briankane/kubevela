"""vela-component, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, add, all_of, and_, any_type, at, bool_type, call,
                                     clauses, context, cue, decl, def_, each, embed, eq, field, first_of, gt, hidden,
                                     key, len_, local, map_type, ne, not_, one_of, or_, param_refs, raw_param,
                                     source_schema, string_type)
from vela_definitions.roles import define_source
from vela_definitions.kinds import application
from vela_definitions.stdlib import strings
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
cluster = hidden("cluster")
matches_ = hidden("matches")
named = hidden("named")
ns = hidden("ns")
services = hidden("services")
svc = hidden("svc")
traits = hidden("traits")
i = local("i")
j = local("j")
p_ = local("p")
s = local("s")
t_ = local("t")
u = local("u")

print(define_source(
	"vela-component",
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
	description="The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.",
	schema={
		"name": string_type,
		"healthy": bool_type,
		"workloadHealthy": bool_type,
		"message": string_type,
		"details": map_type(string_type),
		"cluster": string_type,
		"namespace": string_type,
		"traits": map_type({
			"healthy": bool_type,
			"pending": bool_type,
			"message": string_type,
			"details": map_type(string_type),
		}),
	},
	params=decl({
		"app": string().describe("Name of the Application"),
		"component": string().describe("Name of the component within it"),
		"namespace": string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
		"cluster": string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
	}),
	run={
		ns: one_of(ctx.namespace).default(p.namespace),
		app: call(KubeGet, KubeGetParams(
			resource=all_of(application_, {
				name: p.app,
				namespace: ns,
			}),
		)),
		cluster: one_of("local").default(p.cluster),
		services: one_of([]).default(app["$returns"].status.services),
		named: [
			each(clauses(For("s", services), If(eq(s.name, p.component))), {
				"cluster": field(all_of(clusterOf, {
					service: s,
				}), "out"),
				"svc": s,
			}),
		],
		matches_: [
			each(clauses(For("p", named), If(eq(p_.cluster, cluster))), p_),
		],
		"errs": [
			each(If(eq(len_(named), 0)), fmt("application {}/{} reports no component {}", ns, p.app, p.component)),
			each(If(and_(gt(len_(named), 0), eq(len_(matches_), 0))), add(fmt("component {} of application {}/{} is not placed in cluster {}; it is in: ", p.component, ns, p.app, cluster), strings.join([
				each(For("p", named), p_.cluster),
			], ", "))),
		],
		svc: first_of(each(If(gt(len_(matches_), 0)), field(at(matches_, 0), "svc")), {}),
		traits: one_of([]).default(svc.traits),
		"output": {
			"name": p.component,
			"healthy": one_of(False).default(svc.healthy),
			"workloadHealthy": one_of(False).default(svc.workloadHealthy),
			"message": one_of("").default(svc.message),
			"details": one_of({}).default(svc.details),
			"cluster": cluster,
			"namespace": one_of(ns).default(svc.namespace),
			# Keyed by type, so where a component carries two traits of one type the first wins:
			# the guard emits an entry only at the first index of its type.
			"traits": {
				clauses(For("i, t", traits), If(eq(first_of(each(clauses(For("j, u", traits), If(eq(u.type, t_.type))), j)), i))): {
					key(fmt("{}", t_.type)): {
						"healthy": t_.healthy,
						"pending": one_of(False).default(t_.pending),
						"message": one_of("").default(t_.message),
						"details": one_of({}).default(t_.details),
					},
				},
			},
		},
	},
))
