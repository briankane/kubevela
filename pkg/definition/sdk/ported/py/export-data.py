"""export-data, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     key, list_type, local, ne, not_, or_, param_of, param_refs, raw_param, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import KubeApply, KubeApplyParams, OpGetPlacementsFromTopologyPolicies

p = param_refs()
ctx = context()
getPlacements = local("getPlacements")
object = local("object")
p_ = local("p")

print(define_workflow_step(
	"export-data",
	imports=["vela/kube", "vela/op"],
	description="Export data to clusters specified by topology.",
	category="Application Delivery",
	scope="Application",
	params=decl({
		"name": string().describe("Specify the name of the export destination").optional(),
		"namespace": string().describe("Specify the namespace of the export destination").optional(),
		"kind": enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
		"data": param_of({}).describe("Specify the data to export"),
		"topology": string().describe("Specify the topology to export").optional(),
	}),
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
			},
			If(eq(p.kind, "ConfigMap")): {
				"data": p.data,
			},
			If(eq(p.kind, "Secret")): {
				"stringData": p.data,
			},
		},
		"getPlacements": all_of(OpGetPlacementsFromTopologyPolicies, {
			"policies": list_type(string_type).default([]),
			If(p.topology.is_set()): {
				"policies": [
					p.topology,
				],
			},
		}),
		"apply": {
			For("p", getPlacements.placements): {
				key(p_.cluster): call(KubeApply, KubeApplyParams(
					value=object,
					cluster=p_.cluster,
				)),
			},
		},
	},
))
