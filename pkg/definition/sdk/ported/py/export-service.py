"""export-service, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, integer, string
from vela_definitions.define import (If, call, context, decl, key, list_type, local, obj_for, param_refs, spread,
                                     string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import endpoints, service
from vela_definitions.providers import KubeApply, KubeApplyParams, OpGetPlacementsFromTopologyPolicies

p = param_refs()
ctx = context()
getPlacements = OpGetPlacementsFromTopologyPolicies.result("getPlacements")
meta = local("meta")
objects = local("objects")

print(define_workflow_step(
	"export-service",
	imports=["vela/kube", "vela/op"],
	description="Export service to clusters specified by topology.",
	params=decl({
		"name": string().describe("Specify the name of the export destination").optional(),
		"namespace": string().describe("Specify the namespace of the export destination").optional(),
		"ip": string().describe("Specify the ip to be export"),
		"port": integer().describe("Specify the port to be used in service"),
		"targetPort": integer().describe("Specify the port to be export"),
		"topology": string().describe("Specify the topology to export").optional(),
	}),
	category="Application Delivery",
	scope="Application",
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
		"getPlacements": OpGetPlacementsFromTopologyPolicies.with_({
			"policies": list_type(string_type).default([]),
			If(p.topology.is_set()): {
				"policies": [
					p.topology,
				],
			},
		}),
		"apply": {
			**spread(obj_for(getPlacements.placements, lambda placement: {
					**spread(obj_for(objects, lambda object: {
							key(fmt("{}-{}", placement.cluster, object.kind)): call(KubeApply, KubeApplyParams(
								cluster=placement.cluster,
								value=object,
							)),
						})),
				})),
		},
	},
))
