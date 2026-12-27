"""export-data, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, fmt, string
from vela_definitions.define import (If, at, call, context, decl, eq, fail, first_of, hidden, key, list_for, list_type,
                                     local, obj_for, only_if, param_of, param_refs, spread, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import KubeApply, KubeApplyParams, OpGetPlacementsFromTopologyPolicies

p = param_refs()
ctx = context()
clusters = hidden("clusters")
environment = hidden("environment")
getPlacements = OpGetPlacementsFromTopologyPolicies.result("getPlacements")
object = local("object")

print(define_workflow_step(
	"export-data",
	imports=["vela/kube", "vela/op"],
	description="Export data to clusters specified by topology.",
	params=decl({
		"name": string().describe("Specify the name of the export destination").optional(),
		"environment": string().describe("The project's environment to export to, on all its clusters, in place of a namespace and topology").optional(),
		"namespace": string().describe("Specify the namespace of the export destination").optional(),
		"kind": enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
		"data": param_of({}).describe("Specify the data to export"),
		"topology": string().describe("Specify the topology to export").optional(),
	}),
	category="Application Delivery",
	scope="Application",
	idempotent=True,
	run={
		"object": {
			"apiVersion": "v1",
			"kind": p.kind,
			"metadata": {
				"namespace": string_type.default(ctx.namespace),
				"name": string_type.default(ctx.name),
				If(p.name.is_set()): {
					"name": p.name,
				},
				If(p.namespace.is_set()): {
					"namespace": p.namespace,
				},
				If(p.environment.is_set()): {
					"namespace": environment.namespace,
				},
			},
			If(eq(p.kind, "ConfigMap")): {
				"data": p.data,
			},
			If(eq(p.kind, "Secret")): {
				"stringData": p.data,
			},
		},
		environment: first_of(only_if(p.environment.is_unset(), {
			"namespace": "",
			"clusters": [],
		}), only_if(at(ctx.project.environments, p.environment).is_set(), at(ctx.project.environments, p.environment)), fail(fmt("the project has no environment {}", p.environment))),
		"getPlacements": OpGetPlacementsFromTopologyPolicies.with_({
			"policies": list_type(string_type).default([]),
			If(p.topology.is_set()): {
				"policies": [
					p.topology,
				],
			},
		}),
		# Every cluster of the environment, or those of the topology.
		clusters: first_of(only_if(p.environment.is_set(), environment.clusters), [
			list_for(getPlacements.placements, lambda placement: placement.cluster),
		]),
		"apply": {
			**spread(obj_for(clusters, lambda cluster: {
					key(cluster): call(KubeApply, KubeApplyParams(
						cluster=cluster,
						value=object,
					)),
				})),
		},
	},
))
