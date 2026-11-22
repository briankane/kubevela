"""pure-ingress, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (If, Let, add, all_of, at, context, decl, def_, field, first_of, gt, int_type, len_,
                                     list_for_kv, local, lt, map_type, not_, only_if, param_refs, parameter_schema,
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
host = local("host")
lb = local("lb")
rules = local("rules")

print(define_trait(
	"pure-ingress",
	helpers={
		# Clusters before 1.19 serve only the beta Ingress API.
		legacy: lt(ctx.clusterVersion.minor, 19),
		ingressAPIVersion: first_of(only_if(legacy, "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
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
			"type": map_type(int_type),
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
		"domain": all_of(domain, {
			"required": True,
		}),
		"http": http,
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
									list_for_kv(p.http, lambda k, v: {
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
		Let("host"): first_of(only_if(rules.is_set(), only_if(gt(len_(rules), 0), only_if(field(at(rules, 0), "host").is_set(), field(at(rules, 0), "host")))), ""),
		"message": first_of(only_if(not_(lb.ingress.is_set()), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx.appName), " --route'\n")), only_if(lb.ingress.is_set(), only_if(gt(len_(lb.ingress), 0), only_if(field(at(lb.ingress, 0), "ip").is_set(), add(add(add("Visiting URL: ", host), ", IP: "), field(at(lb.ingress, 0), "ip"))))), only_if(lb.ingress.is_set(), only_if(gt(len_(lb.ingress), 0), add("Visiting URL: ", host)))),
	},
))
