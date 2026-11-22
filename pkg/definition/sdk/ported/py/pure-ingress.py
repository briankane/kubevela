"""pure-ingress, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, int_type, local, ne, not_, or_, param_refs, parameter_schema, raw_param,
                                     string_type)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
backend = def_("Backend")
domain = def_("Domain")
http = def_("HTTP")
ingressAPIVersion = def_("IngressAPIVersion")
legacy = def_("Legacy")
port = def_("port")
service = def_("service")
k = local("k")
v = local("v")

print(define_trait(
	"pure-ingress",
	helpers={
		# Clusters before 1.19 serve only the beta Ingress API.
		legacy: cue("context.clusterVersion.minor \u003c 19"),
		ingressAPIVersion: cue("[if #Legacy {\"networking.k8s.io/v1beta1\"}, \"networking.k8s.io/v1\"][0]"),
		# The backend an Ingress path routes to, in the shape its API version takes.
		backend: {
			service: string_type,
			port: int_type,
			If(legacy): {
				"serviceName": service,
				"servicePort": port,
			},
			If(not_(legacy)): {
				"service": {
					"name": service,
					"port": {
						"number": port,
					},
				},
			},
		},
		domain: all_of(parameter_schema, {
			"type": string_type,
			"description": "Specify the domain you want to expose",
		}),
		http: all_of(parameter_schema, {
			"type": cue(r'''{
	[string]: int
}'''),
			"required": True,
			"description": "Specify the mapping relationship between the http path and the workload port",
		}),
	},
	description="Enable public web traffic for the component without creating a Service.",
	labels={
		"ui-hidden": "true",
		"deprecated": "true",
	},
	podDisruptive=False,
	appliesTo=[
		"*",
	],
	conflictsWith=[],
	workloadRefPath="",
	params=decl({
		"domain": raw_param("#Domain \u0026 {required: true}"),
		"http": raw_param("#HTTP"),
	}),
	outputs={
		"ingress": {
			"resource": {
				"apiVersion": ingressAPIVersion,
				"kind": "Ingress",
				"metadata": {
					"name": ctx.name,
				},
				"spec": {
					"rules": [
						{
							"host": p.domain,
							"http": {
								"paths": [
									each(For("k, v", p.http), {
										"path": k,
										If(not_(legacy)): {
											"pathType": "ImplementationSpecific",
										},
										"backend": all_of(backend, {
											service: ctx.name,
											port: v,
										}),
									}),
								],
							},
						},
					],
				},
			},
		},
	},
	status={
		Let("lb"): ctx.outputs.ingress.status.loadBalancer,
		Let("rules"): ctx.outputs.ingress.spec.rules,
		Let("host"): cue("[if rules != _|_ if len(rules) \u003e 0 if rules[0].host != _|_ {rules[0].host}, \"\"][0]"),
		"message": cue(r'''[
	if lb.ingress == _|_ {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + " --route'\n"},
	if lb.ingress != _|_ if len(lb.ingress) > 0 if lb.ingress[0].ip != _|_ {"Visiting URL: " + host + ", IP: " + lb.ingress[0].ip},
	if lb.ingress != _|_ if len(lb.ingress) > 0 {"Visiting URL: " + host},
][0]'''),
	},
))
