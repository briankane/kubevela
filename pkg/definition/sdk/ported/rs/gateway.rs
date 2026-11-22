// gateway, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// gateway publishes gateway.
pub fn gateway() -> String {
	let backend = def("Backend");
	let domain = def("Domain");
	let http = def("HTTP");
	let ingressAPIVersion = def("IngressAPIVersion");
	let legacy = def("Legacy");
	let port = def("port");
	let service = def("service");
	let hosts = local("hosts");
	let i = local("i");
	let ingresses = local("ingresses");
	let lb = local("lb");
	let lbs = local("lbs");
	let r = local("r");
	let suffix = local("suffix");
	TraitDefinition {
		name: "gateway",
		helpers: Some(obj! {
			// Clusters before 1.19 serve only the beta Ingress API.
			legacy => lt(ctx().get("clusterVersion").get("minor"), 19),
			ingressAPIVersion => first_of!(each(If(legacy.clone()), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
			// The backend an Ingress path routes to, in the shape its API version takes.
			backend => obj! {
				service => string_type(),
				port => int_type(),
				If(legacy.clone()) => obj! {
					"serviceName" => service.clone(),
					"servicePort" => port.clone(),
				},
				If(not(legacy.clone())) => obj! {
					"service" => obj! {
						"name" => service.clone(),
						"port" => obj! {
							"number" => port.clone(),
						},
					},
				},
			},
			domain => all!(parameter_schema(), obj! {
				"type" => string_type(),
				"description" => "Specify the domain you want to expose",
			}),
			http => all!(parameter_schema(), obj! {
				"type" => map_type(int_type()),
				"required" => true,
				"description" => "Specify the mapping relationship between the http path and the workload port",
			}),
		}.into_value()),
		more: obj! {
			// a name suffixes every object, so several gateways can sit on one component
			Let("suffix") => first_of!(each(If(p("name").is_set()), add("-", p("name"))), ""),
			Let("serviceName") => one_of!(add(ctx().get("name"), suffix.clone())).default(p("existingServiceName")),
			Let("ingressName") => add(ctx().get("name"), suffix.clone()),
		},
		description: "Enable public web traffic for the component, the ingress API matches K8s v1.20+.".into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
		].into(),
		params: decl(obj! {
			"domain" => domain.clone(),
			"http" => http.clone(),
			"class" => t::string().describe("Specify the class of ingress to use").default("nginx"),
			"classInSpec" => t::bool().describe("Set ingress class in '.spec.ingressClassName' instead of 'kubernetes.io/ingress.class' annotation.").default(false),
			"secretName" => t::string().describe("Specify the secret name you want to quote to use tls.").optional(),
			"gatewayHost" => t::string().describe("Specify the host of the ingress gateway, which is used to generate the endpoints when the host is empty.").optional(),
			"name" => t::string().describe("Specify a unique name for this gateway, required to support multiple gateway traits on a component").optional(),
			"pathType" => t::one_of(&["ImplementationSpecific", "Prefix", "Exact"]).describe("Specify a pathType for the ingress rules, defaults to \"ImplementationSpecific\"").default("ImplementationSpecific"),
			"annotations" => param_of(map_type(string_type())).describe("Specify the annotations to be added to the ingress").optional(),
			"labels" => param_of(map_type(string_type())).describe("Specify the labels to be added to the ingress").optional(),
			"existingServiceName" => t::string().describe("If specified, use an existing Service rather than creating one").optional(),
		}).into(),
		outputs: all!(cue(r#"{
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
}"#), cue(r#"{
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
}"#)).into(),
		status: obj! {
			Let("ingresses") => arr![
				each(Clause("for i in context.outputs if i.kind == \"Ingress\" if i.metadata.name == ingressName"), i.clone()),
			],
			Let("lbs") => arr![
				each(Clause("for ig in ingresses if ig.status.loadBalancer.ingress != _|_ for lb in ig.status.loadBalancer.ingress"), lb.clone()),
			],
			Let("hosts") => arr![
				each(Clause("for ig in ingresses if ig.spec.rules != _|_ for r in ig.spec.rules if r.host != _|_"), r.get("host")),
			],
			"healthy" => gt(len(ingresses.clone()), 0),
			"message" => first_of!(each(If(eq(len(lbs.clone()), 0)), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx().get("appName")), "'\n")), each(Clause("if lbs[0].ip != _|_ if len(hosts) > 0"), fmt!("Visiting URL: {}, IP: {}\n", at(hosts.clone(), 0), cue("lbs[0].ip"))), each(If(cue("lbs[0].ip").is_set()), fmt!("Host not specified, visit the cluster or load balancer in front of the cluster, IP: {}\n", cue("lbs[0].ip"))), each(If(gt(len(hosts.clone()), 0)), fmt!("Visiting URL: {}\n", at(hosts.clone(), 0))), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
		}.into(),
		..Default::default()
	}
	.publish()
}
