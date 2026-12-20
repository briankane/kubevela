import (
	"strconv"
	"vela/definition"
)

// Clusters before 1.19 serve only the beta Ingress API.
#Legacy: context.clusterVersion.minor < 19

#IngressAPIVersion: [if #Legacy {"networking.k8s.io/v1beta1"}, "networking.k8s.io/v1"][0]

// The backend an Ingress path routes to, in the shape its API version takes.
#Backend: {
	#service: string
	#port:    int
	if #Legacy {
		serviceName: #service
		servicePort: #port
	}
	if !#Legacy {
		service: {
			name: #service
			port: number: #port
		}
	}
}

#Domain: definition.#Parameter & {type: string, description: "Specify the domain you want to expose"}

#HTTP: definition.#Parameter & {
	type: [string]: int
	required:    true
	description: "Specify the mapping relationship between the http path and the workload port"
}

gateway: definition.#Trait & {
	description:   "Enable public web traffic for the component, the ingress API matches K8s v1.20+."
	podDisruptive: false
	appliesTo: ["deployments.apps", "statefulsets.apps", "daemonsets.apps"]
	params: {
		domain: #Domain
		http:   #HTTP
		class: {type: string, default: "nginx", description: "Specify the class of ingress to use"}
		classInSpec: {type: bool, default: false, description: "Set ingress class in '.spec.ingressClassName' instead of 'kubernetes.io/ingress.class' annotation."}
		secretName: {type: string, description: "Specify the secret name you want to quote to use tls."}
		gatewayHost: {type: string, description: "Specify the host of the ingress gateway, which is used to generate the endpoints when the host is empty."}
		name: {type: string, description: "Specify a unique name for this gateway, required to support multiple gateway traits on a component"}
		pathType: {
			type:        "ImplementationSpecific" | "Prefix" | "Exact"
			default:     "ImplementationSpecific"
			description: #"Specify a pathType for the ingress rules, defaults to "ImplementationSpecific""#
		}
		annotations: {type: [string]: string, description: "Specify the annotations to be added to the ingress"}
		labels: {type: [string]: string, description: "Specify the labels to be added to the ingress"}
		existingServiceName: {type: string, description: "If specified, use an existing Service rather than creating one"}
	}

	// a name suffixes every object, so several gateways can sit on one component
	let suffix = [if params.name.value != _|_ {"-" + params.name.value}, ""][0]
	let serviceName = *params.existingServiceName.value | context.name + suffix
	let ingressName = context.name + suffix

	outputs: ("service" + suffix): {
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

	outputs: ("ingress" + suffix): resource: {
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

	status: {
		let ingresses = [for i in context.outputs if i.kind == "Ingress" if i.metadata.name == ingressName {i}]
		let lbs = [for ig in ingresses if ig.status.loadBalancer.ingress != _|_ for lb in ig.status.loadBalancer.ingress {lb}]
		let hosts = [for ig in ingresses if ig.spec.rules != _|_ for r in ig.spec.rules if r.host != _|_ {r.host}]
		healthy: len(ingresses) > 0
		message: [
			if len(lbs) == 0 {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + "'\n"},
			if lbs[0].ip != _|_ if len(hosts) > 0 {"Visiting URL: \(hosts[0]), IP: \(lbs[0].ip)\n"},
			if lbs[0].ip != _|_ {"Host not specified, visit the cluster or load balancer in front of the cluster, IP: \(lbs[0].ip)\n"},
			if len(hosts) > 0 {"Visiting URL: \(hosts[0])\n"},
			"Host not specified, visit the cluster or load balancer in front of the cluster\n",
		][0]
	}
}

"pure-ingress": definition.#Trait & {
	description:   "Enable public web traffic for the component without creating a Service."
	labels: {"ui-hidden": "true", "definition.oam.dev/deprecated": "true", "definition.oam.dev/permit-deprecated-usage": "true"}
	podDisruptive: false
	appliesTo: ["*"]
	conflictsWith: []
	workloadRefPath: ""
	params: {
		domain: #Domain & {required: true}
		http:   #HTTP
	}

	outputs: ingress: resource: {
		apiVersion: #IngressAPIVersion
		kind:       "Ingress"
		metadata: name: context.name
		spec: rules: [{
			host: params.domain.value
			http: paths: [for k, v in params.http.value {
				path: k
				if !#Legacy {
					pathType: "ImplementationSpecific"
				}
				backend: #Backend & {#service: context.name, #port: v}
			}]
		}]
	}

	status: {
		let lb = context.outputs.ingress.status.loadBalancer
		let rules = context.outputs.ingress.spec.rules
		let host = [if rules != _|_ if len(rules) > 0 if rules[0].host != _|_ {rules[0].host}, ""][0]
		message: [
			if lb.ingress == _|_ {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + " --route'\n"},
			if lb.ingress != _|_ if len(lb.ingress) > 0 if lb.ingress[0].ip != _|_ {"Visiting URL: " + host + ", IP: " + lb.ingress[0].ip},
			if lb.ingress != _|_ if len(lb.ingress) > 0 {"Visiting URL: " + host},
		][0]
	}
}
