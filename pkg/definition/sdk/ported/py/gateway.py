"""gateway, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, enum, fmt, string
from vela_definitions.define import (If, LABEL_APP_COMPONENT, Let, add, all_of, at, context, decl, def_, embed, eq,
                                     field, first_of, gt, int_type, key, len_, list_for, list_for_kv, local, lt,
                                     map_type, not_, obj_for_kv, one_of, only_if, param_of, param_refs,
                                     parameter_schema, string_type, then_for)
from vela_definitions.roles import define_trait
from vela_definitions.kinds import service
from vela_definitions.stdlib import strconv

p = param_refs()
ctx = context()
backend = def_("Backend")
domain = def_("Domain")
http = def_("HTTP")
ingressAPIVersion = def_("IngressAPIVersion")
legacy = def_("Legacy")
port = def_("port")
service_ = def_("service")
hosts = local("hosts")
ingressName = local("ingressName")
ingresses = local("ingresses")
lbs = local("lbs")
serviceName = local("serviceName")
suffix = local("suffix")

print(define_trait(
	"gateway",
	helpers={
		# Clusters before 1.19 serve only the beta Ingress API.
		legacy: lt(ctx.clusterVersion.minor, 19),
		ingressAPIVersion: first_of(only_if(legacy, "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
		# The backend an Ingress path routes to, in the shape its API version takes.
		backend: {
			service_: string_type,
			port: int_type,
			If(legacy): {
				"serviceName": service_,
				"servicePort": port,
			},
			If(not_(legacy)): {
				"service": {
					"name": service_,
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
	more={
		# a name suffixes every object, so several gateways can sit on one component
		Let("suffix"): first_of(only_if(p.name.is_set(), add("-", p.name)), ""),
		Let("serviceName"): one_of(add(ctx.name, suffix)).default(p.existingServiceName),
		Let("ingressName"): add(ctx.name, suffix),
	},
	description="Enable public web traffic for the component, the ingress API matches K8s v1.20+.",
	podDisruptive=False,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
	],
	params=decl({
		"domain": domain,
		"http": http,
		"class": string().describe("Specify the class of ingress to use").default("nginx"),
		"classInSpec": boolean().describe("Set ingress class in '.spec.ingressClassName' instead of 'kubernetes.io/ingress.class' annotation.").default(False),
		"secretName": string().describe("Specify the secret name you want to quote to use tls.").optional(),
		"gatewayHost": string().describe("Specify the host of the ingress gateway, which is used to generate the endpoints when the host is empty.").optional(),
		"name": string().describe("Specify a unique name for this gateway, required to support multiple gateway traits on a component").optional(),
		"pathType": enum("ImplementationSpecific", "Prefix", "Exact").describe("Specify a pathType for the ingress rules, defaults to \"ImplementationSpecific\"").default("ImplementationSpecific"),
		"annotations": param_of(map_type(string_type)).describe("Specify the annotations to be added to the ingress").optional(),
		"labels": param_of(map_type(string_type)).describe("Specify the labels to be added to the ingress").optional(),
		"existingServiceName": string().describe("If specified, use an existing Service rather than creating one").optional(),
	}),
	outputs={
		key(add("service", suffix)): {
			"when": not_(p.existingServiceName.is_set()),
			"resource": service({
				"metadata": {
					"name": serviceName,
				},
				"spec": {
					"selector": {
						LABEL_APP_COMPONENT: ctx.name,
					},
					"ports": [
						list_for_kv(p.http, lambda _, v: {
								"name": add("port-", strconv.format_int(v, 10)),
								"port": v,
								"targetPort": v,
							}),
					],
				},
			}),
		},
		key(add("ingress", suffix)): {
			"resource": {
				"apiVersion": ingressAPIVersion,
				"kind": "Ingress",
				"metadata": {
					"name": ingressName,
					"annotations": {
						If(not_(p.classInSpec)): {
							"kubernetes.io/ingress.class": p["class"],
						},
						If(p.gatewayHost.is_set()): {
							"ingress.controller/host": p.gatewayHost,
						},
						embed(): only_if(p.annotations.is_set(), obj_for_kv(p.annotations, lambda k, v: {
								key(fmt("{}", k)): fmt("{}", v),
							})),
					},
					"labels": {
						embed(): only_if(p.labels.is_set(), obj_for_kv(p.labels, lambda k, v: {
								key(fmt("{}", k)): fmt("{}", v),
							})),
					},
				},
				"spec": {
					If(p.classInSpec): {
						"ingressClassName": p["class"],
					},
					If(p.secretName.is_set()): {
						"tls": [
							{
								"hosts": [
									p.domain,
								],
								"secretName": p.secretName,
							},
						],
					},
					"rules": [
						{
							If(p.domain.is_set()): {
								"host": p.domain,
							},
							"http": {
								"paths": [
									list_for_kv(p.http, lambda k, v: {
											"path": k,
											"pathType": p.pathType,
											"backend": all_of(backend, {
												service_: serviceName,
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
		Let("ingresses"): [
			list_for(ctx.outputs, lambda i: only_if(eq(i.kind, "Ingress"), only_if(eq(i.metadata.name, ingressName), i))),
		],
		Let("lbs"): [
			list_for(ingresses, lambda ig: only_if(ig.status.loadBalancer.ingress.is_set(), then_for(ig.status.loadBalancer.ingress, lambda lb: lb))),
		],
		Let("hosts"): [
			list_for(ingresses, lambda ig: only_if(ig.spec.rules.is_set(), then_for(ig.spec.rules, lambda r: only_if(r.host.is_set(), r.host)))),
		],
		"healthy": gt(len_(ingresses), 0),
		"message": first_of(only_if(eq(len_(lbs), 0), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx.appName), "'\n")), only_if(field(at(lbs, 0), "ip").is_set(), only_if(gt(len_(hosts), 0), fmt("Visiting URL: {}, IP: {}\n", at(hosts, 0), field(at(lbs, 0), "ip")))), only_if(field(at(lbs, 0), "ip").is_set(), fmt("Host not specified, visit the cluster or load balancer in front of the cluster, IP: {}\n", field(at(lbs, 0), "ip"))), only_if(gt(len_(hosts), 0), fmt("Visiting URL: {}\n", at(hosts, 0))), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
	},
))
