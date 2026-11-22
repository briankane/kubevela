"""export-service, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     key, list_type, local, ne, not_, or_, param_refs, raw_param, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import endpoints, service
from vela_definitions.providers import KubeApply, KubeApplyParams, OpGetPlacementsFromTopologyPolicies

p = param_refs()
ctx = context()
getPlacements = local("getPlacements")
meta = local("meta")
o = local("o")
objects = local("objects")
p_ = local("p")

print(define_workflow_step(
	"export-service",
	imports=["vela/kube", "vela/op"],
	description="Export service to clusters specified by topology.",
	category="Application Delivery",
	scope="Application",
	params=decl({
		"name": string().describe("Specify the name of the export destination").optional(),
		"namespace": string().describe("Specify the namespace of the export destination").optional(),
		"ip": string().describe("Specify the ip to be export"),
		"port": integer().describe("Specify the port to be used in service"),
		"targetPort": integer().describe("Specify the port to be export"),
		"topology": string().describe("Specify the topology to export").optional(),
	}),
	run={
		"meta": {
			"name": string_type.default(ctx.name),
			"namespace": string_type.default(ctx.namespace),
			If(p.name.is_set()): {
				"name": p.name,
			},
			If(p.namespace.is_set()): {
				"namespace": p.namespace,
			},
		},
		"objects": [
			service({
				"metadata": meta,
				"spec": {
					"type": "ClusterIP",
					"ports": [
						{
							"protocol": "TCP",
							"port": p.port,
							"targetPort": p.targetPort,
						},
					],
				},
			}),
			endpoints({
				"metadata": meta,
				"subsets": [
					{
						"addresses": [
							{
								"ip": p.ip,
							},
						],
						"ports": [
							{
								"port": p.targetPort,
							},
						],
					},
				],
			}),
		],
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
				For("o", objects): {
					key(fmt("{}-{}", p_.cluster, o.kind)): call(KubeApply, KubeApplyParams(
						value=o,
						cluster=p_.cluster,
					)),
				},
			},
		},
	},
))
