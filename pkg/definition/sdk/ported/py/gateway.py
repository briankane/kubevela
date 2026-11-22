"""gateway, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, add, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, gt, int_type, len_, local, lt, map_type, ne, not_, one_of, or_, param_of,
                                     param_refs, parameter_schema, raw_param, string_type)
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
i = local("i")
ingresses = local("ingresses")
lb = local("lb")
r = local("r")
suffix = local("suffix")

print(define_trait(
	"gateway",
	helpers={
		# Clusters before 1.19 serve only the beta Ingress API.
		legacy: lt(ctx.clusterVersion.minor, 19),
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
			"type": map_type(int_type),
			"required": True,
			"description": "Specify the mapping relationship between the http path and the workload port",
		}),
	},
	more={
		# a name suffixes every object, so several gateways can sit on one component
		Let("suffix"): cue("[if params.name.value != _|_ {\"-\" + params.name.value}, \"\"][0]"),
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
	outputs=all_of(cue(r'''{
	("service" + suffix): {
		when: params.existingServiceName.value == _|_
		resource: {
			apiVersion: "v1"
			kind:       "Service"
			metadata: name: serviceName
			spec: {
				selector: "app.oam.dev/component": context.name
				ports: [for _, v in params.http.value {
					name:       "port-" + strconv.FormatInt(v, 10)
					port:       v
					targetPort: v
				}]
			}
		}
	}
}'''), cue(r'''{
	("ingress" + suffix): resource: {
		apiVersion: #IngressAPIVersion
		kind:       "Ingress"
		metadata: {
			name: ingressName
			annotations: {
				if !params.classInSpec.value {
					"kubernetes.io/ingress.class": params.class.value
				}
				if params.gatewayHost.value != _|_ {
					"ingress.controller/host": params.gatewayHost.value
				}
				if params.annotations.value != _|_ for k, v in params.annotations.value {
					"\(k)": "\(v)"
				}
			}
			labels: {
				if params.labels.value != _|_ for k, v in params.labels.value {
					"\(k)": "\(v)"
				}
			}
		}
		spec: {
			if params.classInSpec.value {
				ingressClassName: params.class.value
			}
			if params.secretName.value != _|_ {
				tls: [{
					hosts: [params.domain.value]
					secretName: params.secretName.value
				}]
			}
			rules: [{
				if params.domain.value != _|_ {
					host: params.domain.value
				}
				http: paths: [for k, v in params.http.value {
					path:     k
					pathType: params.pathType.value
					backend: #Backend & {#service: serviceName, #port: v}
				}]
			}]
		}
	}
}''')),
	status={
		Let("ingresses"): [
			each(Clause("for i in context.outputs if i.kind == \"Ingress\" if i.metadata.name == ingressName"), i),
		],
		Let("lbs"): [
			each(Clause("for ig in ingresses if ig.status.loadBalancer.ingress != _|_ for lb in ig.status.loadBalancer.ingress"), lb),
		],
		Let("hosts"): [
			each(Clause("for ig in ingresses if ig.spec.rules != _|_ for r in ig.spec.rules if r.host != _|_"), r.host),
		],
		"healthy": gt(len_(ingresses), 0),
		"message": cue(r'''[
	if len(lbs) == 0 {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + "'\n"},
	if lbs[0].ip != _|_ if len(hosts) > 0 {"Visiting URL: \(hosts[0]), IP: \(lbs[0].ip)\n"},
	if lbs[0].ip != _|_ {"Host not specified, visit the cluster or load balancer in front of the cluster, IP: \(lbs[0].ip)\n"},
	if len(hosts) > 0 {"Visiting URL: \(hosts[0])\n"},
	"Host not specified, visit the cluster or load balancer in front of the cluster\n",
][0]'''),
	},
))
