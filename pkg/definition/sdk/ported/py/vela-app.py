"""vela-app, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, string
from vela_definitions.define import (If, Let, and_, any_type, at, bool_type, call, context, decl, def_, eq, field,
                                     first_of, gt, hidden, key, len_, list_for, list_for_kv, list_type, local, map_type,
                                     ne, not_, obj_for, obj_for_kv, one_of, only_if, optional, param_refs,
                                     source_schema, spread, string_type)
from vela_definitions.roles import define_source
from vela_definitions.kinds import application
from vela_definitions.stdlib import json_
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
annos = hidden("annos")
app = KubeGet.hidden("app")
clusters = hidden("clusters")
labels = hidden("labels")
names = hidden("names")
ns = hidden("ns")
placed = hidden("placed")
placedByName = hidden("placedByName")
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
	description="The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in; for a crate's Application, the crate version, the registry, range and revision it was read at, which of its lines installed and the definition module each line was read from. It reads the Application's status, and a crate Application's labels and annotations; never its spec.",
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
		optional("crate"): {
			"name": string_type,
			"version": string_type,
			"lines": map_type(bool_type),
			"lineSources": map_type({
				"name": string_type,
				"version": string_type,
				optional("registry"): string_type,
				optional("range"): string_type,
				optional("revision"): string_type,
			}),
			optional("origin"): {
				"name": string_type,
				"version": string_type,
				optional("registry"): string_type,
				optional("range"): string_type,
				optional("revision"): string_type,
			},
		},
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
		# The consuming Application's namespace, not the one its component is placed in.
		ns: one_of(ctx.appNamespace).default(p.namespace),
		app: call(KubeGet, KubeGetParams(
			resource=application_.with_({
				name: p.name,
				namespace: ns,
			}),
		)),
		status: one_of({}).default(app.returns().get("status")),
		labels: one_of({}).default(app.returns().get("metadata", "labels")),
		annos: one_of({}).default(app.returns().get("metadata", "annotations")),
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
		# Each component's placements in order, keyed by name and then position, so a
		# component's are found without scanning every placement.
		placedByName: {
			**spread(obj_for_kv(placed, lambda key_, placed2: {
					key(fmt("{}", placed2.name)): {
						key(fmt("{}", key_)): placed2,
					},
				})),
		},
		names: list_for_kv(placedByName, lambda key_, placedByName2: key_),
		# Keyed to true, not to p.cluster: a key every placement in a cluster sets to a
		# computed value costs the evaluator quadratic time in their number.
		clusters: list_for_kv({
			**spread(obj_for(placed, lambda placed2: {
					key(fmt("{}", placed2.cluster)): True,
				})),
		}, lambda key_, item: key_),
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
			If(at(labels, "definition.oam.dev/crate").is_set()): {
				"crate": {
					"name": at(labels, "definition.oam.dev/crate"),
					# definition.oam.dev/crate-version is 1.12.0-alpha.3's spelling of
					# crates.oam.dev/version, read until v1.13.
					"version": first_of(only_if(at(annos, "crates.oam.dev/version").is_set(), at(annos, "crates.oam.dev/version")), only_if(at(annos, "definition.oam.dev/crate-version").is_set(), at(annos, "definition.oam.dev/crate-version")), ""),
					"lines": first_of(only_if(at(annos, "crates.oam.dev/lines").is_set(), json_.unmarshal(at(annos, "crates.oam.dev/lines"))), {}),
					"lineSources": first_of(only_if(at(annos, "crates.oam.dev/line-sources").is_set(), json_.unmarshal(at(annos, "crates.oam.dev/line-sources"))), {}),
					If(at(annos, "crates.oam.dev/origin").is_set()): {
						"origin": json_.unmarshal(at(annos, "crates.oam.dev/origin")),
					},
				},
			},
			"components": names,
			"clusters": clusters,
			"services": {
				**spread(obj_for_kv(placedByName, lambda key_, placedByName2: {
						key(fmt("{}", key_)): {
							"healthy": eq(len_(list_for_kv(placedByName2, lambda key2, placedByName22: only_if(not_(placedByName22.healthy), placedByName22))), 0),
							"clusters": {
								**spread(obj_for_kv(placedByName2, lambda key2, placedByName22: {
										key(fmt("{}", placedByName22.cluster)): {
											"healthy": placedByName22.healthy,
											"message": placedByName22.message,
											"namespace": placedByName22.namespace,
										},
									})),
							},
						},
					})),
			},
		},
	},
))
