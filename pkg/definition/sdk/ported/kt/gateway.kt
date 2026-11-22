// gateway, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** gateway publishes gateway. */
fun gateway(): String = define(
	kind = "trait",
	name = "gateway",
	imports = listOf("strconv"),
	helpers = obj(
		// Clusters before 1.19 serve only the beta Ingress API.
		"#Legacy" to cue("context.clusterVersion.minor < 19"),
		"#IngressAPIVersion" to cue("[if #Legacy {\"networking.k8s.io/v1beta1\"}, \"networking.k8s.io/v1\"][0]"),
		// The backend an Ingress path routes to, in the shape its API version takes.
		"#Backend" to obj(
			"#service" to cue("string"),
			"#port" to cue("int"),
			If(cue("#Legacy")) to obj(
				"serviceName" to cue("#service"),
				"servicePort" to cue("#port"),
			),
			If(not(cue("#Legacy"))) to obj(
				"service" to obj(
					"name" to cue("#service"),
					"port" to obj(
						"number" to cue("#port"),
					),
				),
			),
		),
		"#Domain" to all(cue("definition.#Parameter"), obj(
			"type" to cue("string"),
			"description" to "Specify the domain you want to expose",
		)),
		"#HTTP" to all(cue("definition.#Parameter"), obj(
			"type" to cue("""{
	[string]: int
}"""),
			"required" to true,
			"description" to "Specify the mapping relationship between the http path and the workload port",
		)),
	),
	spec = obj(
		"description" to "Enable public web traffic for the component, the ingress API matches K8s v1.20+.",
		"podDisruptive" to false,
		"appliesTo" to arr(
			"deployments.apps",
			"statefulsets.apps",
		),
		"params" to decl(obj(
			"domain" to rawParam("#Domain"),
			"http" to rawParam("#HTTP"),
			"class" to t.string().describe("Specify the class of ingress to use").default("nginx"),
			"classInSpec" to t.bool().describe("Set ingress class in '.spec.ingressClassName' instead of 'kubernetes.io/ingress.class' annotation.").default(false),
			"secretName" to t.string().describe("Specify the secret name you want to quote to use tls.").optional(),
			"gatewayHost" to t.string().describe("Specify the host of the ingress gateway, which is used to generate the endpoints when the host is empty.").optional(),
			"name" to t.string().describe("Specify a unique name for this gateway, required to support multiple gateway traits on a component").optional(),
			"pathType" to t.enum("ImplementationSpecific", "Prefix", "Exact").describe("Specify a pathType for the ingress rules, defaults to \"ImplementationSpecific\"").default("ImplementationSpecific"),
			"annotations" to t.cue("""{
	[string]: string
}""").describe("Specify the annotations to be added to the ingress").optional(),
			"labels" to t.cue("""{
	[string]: string
}""").describe("Specify the labels to be added to the ingress").optional(),
			"existingServiceName" to t.string().describe("If specified, use an existing Service rather than creating one").optional(),
		)),
		// a name suffixes every object, so several gateways can sit on one component
		Let("suffix") to cue("[if params.name.value != _|_ {\"-\" + params.name.value}, \"\"][0]"),
		Let("serviceName") to cue("*params.existingServiceName.value | context.name+suffix"),
		Let("ingressName") to cue("context.name + suffix"),
		"outputs" to all(cue("""{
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
}"""), cue("""{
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
}""")),
		"status" to obj(
			Let("ingresses") to cue("[for i in context.outputs if i.kind == \"Ingress\" if i.metadata.name == ingressName {i}]"),
			Let("lbs") to cue("[for ig in ingresses if ig.status.loadBalancer.ingress != _|_ for lb in ig.status.loadBalancer.ingress {lb}]"),
			Let("hosts") to cue("[for ig in ingresses if ig.spec.rules != _|_ for r in ig.spec.rules if r.host != _|_ {r.host}]"),
			"healthy" to cue("len(ingresses) > 0"),
			"message" to cue("""[
	if len(lbs) == 0 {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + "'\n"},
	if lbs[0].ip != _|_ if len(hosts) > 0 {"Visiting URL: \(hosts[0]), IP: \(lbs[0].ip)\n"},
	if lbs[0].ip != _|_ {"Host not specified, visit the cluster or load balancer in front of the cluster, IP: \(lbs[0].ip)\n"},
	if len(hosts) > 0 {"Visiting URL: \(hosts[0])\n"},
	"Host not specified, visit the cluster or load balancer in front of the cluster\n",
][0]"""),
		),
	),
)
