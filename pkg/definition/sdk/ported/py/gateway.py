"""gateway, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, enum, fmt, string
from vela_definitions.define import (If, LABEL_APP_COMPONENT, Let, add, at, context, decl, def_, eq, field, first_of,
                                     gt, int_type, key, len_, list_for, list_for_kv, local, lt, map_type, not_,
                                     obj_for_kv, one_of, only_if, param_of, param_refs, parameter_schema, spread,
                                     string_type, then_for)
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
		domain: parameter_schema.with_({
			"type": string_type,
			"description": "Specify the domain you want to expose",
		}),
		http: parameter_schema.with_({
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
			"when": p.existingServiceName.is_unset(),
			"resource": service({
				"metadata": {
					"name": serviceName,
				},
				"spec": {
					"selector": {
						LABEL_APP_COMPONENT: ctx.name,
					},
					"ports": list_for_kv(p.http, lambda key_, http2: {
							"name": add("port-", strconv.format_int(http2, 10)),
							"port": http2,
							"targetPort": http2,
						}),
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
						**spread(only_if(p.annotations.is_set(), obj_for_kv(p.annotations, lambda key_, annotation: {
								key(fmt("{}", key_)): fmt("{}", annotation),
							}))),
					},
					"labels": {
						**spread(only_if(p.labels.is_set(), obj_for_kv(p.labels, lambda key_, label: {
								key(fmt("{}", key_)): fmt("{}", label),
							}))),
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
								"paths": list_for_kv(p.http, lambda key_, http2: {
										"path": key_,
										"pathType": p.pathType,
										"backend": backend.with_({
											service_: serviceName,
											port: http2,
										}),
									}),
							},
						},
					],
				},
			},
		},
	},
	status={
		Let("ingresses"): list_for(ctx.outputs, lambda output: only_if(eq(output.kind, "Ingress"), only_if(eq(output.metadata.name, ingressName), output))),
		Let("lbs"): list_for(ingresses, lambda ingress: only_if(ingress.status.loadBalancer.ingress.is_set(), then_for(ingress.status.loadBalancer.ingress, lambda ingress2: ingress2))),
		Let("hosts"): list_for(ingresses, lambda ingress: only_if(ingress.spec.rules.is_set(), then_for(ingress.spec.rules, lambda rule: only_if(rule.host.is_set(), rule.host)))),
		"healthy": gt(len_(ingresses), 0),
		"message": first_of(only_if(eq(len_(lbs), 0), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx.appName), "'\n")), only_if(field(at(lbs, 0), "ip").is_set(), only_if(gt(len_(hosts), 0), fmt("Visiting URL: {}, IP: {}\n", at(hosts, 0), field(at(lbs, 0), "ip")))), only_if(field(at(lbs, 0), "ip").is_set(), fmt("Host not specified, visit the cluster or load balancer in front of the cluster, IP: {}\n", field(at(lbs, 0), "ip"))), only_if(gt(len_(hosts), 0), fmt("Visiting URL: {}\n", at(hosts, 0))), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
	},
	podDisruptive=False,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
	],
))
