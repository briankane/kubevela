"""vela-component, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, string
from vela_definitions.define import (Let, add, and_, any_type, at, bool_type, call, context, decl, def_, eq, field,
                                     first_of, gt, hidden, key, len_, list_for, list_for_kv, local, map_type, ne,
                                     obj_for_kv, one_of, only_if, param_refs, source_schema, spread, string_type)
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
app = KubeGet.hidden("app")
cluster = hidden("cluster")
matches_ = hidden("matches")
named = hidden("named")
ns = hidden("ns")
services = hidden("services")
svc = hidden("svc")
traits = hidden("traits")

print(define_source(
	"vela-component",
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
	description="The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.",
	params=decl({
		"app": string().describe("Name of the Application"),
		"component": string().describe("Name of the component within it"),
		"namespace": string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
		"cluster": string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
	}),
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
	run={
		# The consuming Application's namespace, not the one its component is placed in.
		ns: one_of(ctx.appNamespace).default(p.namespace),
		app: call(KubeGet, KubeGetParams(
			resource=application_.with_({
				name: p.app,
				namespace: ns,
			}),
		)),
		cluster: one_of("local").default(p.cluster),
		services: one_of([]).default(app.returns().get("status", "services")),
		named: list_for(services, lambda service2: only_if(eq(service2.name, p.component), {
				"cluster": field(clusterOf.with_({
					service: service2,
				}), "out"),
				"svc": service2,
			})),
		matches_: list_for(named, lambda named2: only_if(eq(named2.cluster, cluster), named2)),
		"errs": [
			only_if(eq(len_(named), 0), fmt("application {}/{} reports no component {}", ns, p.app, p.component)),
			only_if(and_(gt(len_(named), 0), eq(len_(matches_), 0)), add(fmt("component {} of application {}/{} is not placed in cluster {}; it is in: ", p.component, ns, p.app, cluster), strings.join(list_for(named, lambda named2: named2.cluster), ", "))),
		],
		svc: first_of(only_if(gt(len_(matches_), 0), field(at(matches_, 0), "svc")), {}),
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
				**spread(obj_for_kv(traits, lambda key_, trait: only_if(eq(first_of(list_for_kv(traits, lambda key2, trait2: only_if(eq(trait2.type, trait.type), key2))), key_), {
						key(fmt("{}", trait.type)): {
							"healthy": trait.healthy,
							"pending": one_of(False).default(trait.pending),
							"message": one_of("").default(trait.message),
							"details": one_of({}).default(trait.details),
						},
					}))),
			},
		},
	},
))
