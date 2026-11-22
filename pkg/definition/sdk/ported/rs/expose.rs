// expose, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// expose publishes expose.
pub fn expose() -> String {
	Def {
		kind: "trait",
		name: "expose",
		imports: vec!["strconv", "strings"],
		spec: obj! {
			"description" => "Expose port to enable web traffic for your component.",
			"podDisruptive" => false,
			"stage" => "PostDispatch",
			"appliesTo" => arr![
				"deployments.apps",
				"statefulsets.apps",
			],
			"params" => decl(obj! {
				"port" => t::list(t::int()).describe("Deprecated, the old way to specify the exposion ports").optional(),
				"ports" => t::cue(r#"[...{
	// +usage=Number of port to expose on the pod's IP address
	port: int
	// +usage=Name of the port
	name?: string
	// +usage=Protocol for port. Must be UDP, TCP, or SCTP
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=exposed node port. Only Valid when exposeType is NodePort
	nodePort?: int
}]"#).describe("Specify portsyou want customer traffic sent to").optional(),
				"annotations" => t::cue(r#"{
	[string]: string
}"#).describe("Specify the annotations of the exposed service"),
				"matchLabels" => t::cue(r#"{
	[string]: string
}"#).optional(),
				"type" => t::one_of(&["ClusterIP", "NodePort", "LoadBalancer", "ExternalName"]).describe("Specify what kind of Service you want. options: \"ClusterIP\",\"NodePort\",\"LoadBalancer\",\"ExternalName\"").default("ClusterIP"),
			}),
			"outputs" => obj! {
				"service" => obj! {
					"resource" => obj! {
						"apiVersion" => "v1",
						"kind" => "Service",
						"metadata" => obj! {
							"name" => ctx().get("name"),
							"annotations" => p("annotations"),
						},
						"spec" => obj! {
							If(not(p("matchLabels").is_set())) => obj! {
								"selector" => obj! {
									"app.oam.dev/component" => ctx().get("name"),
								},
							},
							If(p("matchLabels").is_set()) => obj! {
								"selector" => p("matchLabels"),
							},
							Clause("if params.port.value != _|_ if params.ports.value == _|_") => obj! {
								"ports" => arr![
									each(For("p", p("port")), obj! {
										"name" => cue("\"port-\" + strconv.FormatInt(p, 10)"),
										"port" => cue("p"),
										"targetPort" => cue("p"),
									}),
								],
							},
							If(p("ports").is_set()) => obj! {
								"ports" => arr![
									each(For("v", p("ports")), obj! {
										"port" => cue("v.port"),
										"targetPort" => cue("v.port"),
										If(cue("v.name").is_set()) => obj! {
											"name" => cue("v.name"),
										},
										If(not(cue("v.name").is_set())) => obj! {
											"_name" => cue("\"port-\" + strconv.FormatInt(v.port, 10)"),
											"name" => cue("*_name | string"),
											If(ne(cue("v.protocol"), "TCP")) => obj! {
												"name" => cue("_name + \"-\" + strings.ToLower(v.protocol)"),
											},
										},
										Clause("if v.nodePort != _|_ if params.type.value == \"NodePort\"") => obj! {
											"nodePort" => cue("v.nodePort"),
										},
										If(cue("v.protocol").is_set()) => obj! {
											"protocol" => cue("v.protocol"),
										},
									}),
								],
							},
							"type" => p("type"),
						},
					},
				},
			},
			"status" => obj! {
				Let("svc") => ctx().get("outputs").get("service"),
				Let("ip") => cue("[if svc.status.loadBalancer.ingress[0].ip != _|_ {svc.status.loadBalancer.ingress[0].ip}, \"\"][0]"),
				"healthy" => or(ne(cue("svc.spec.type"), "LoadBalancer"), ne(cue("ip"), "")),
				"message" => cue(r#"[
	if svc.spec.type == "ClusterIP" {"ClusterIP: \(svc.spec.clusterIP)"},
	if svc.spec.type == "LoadBalancer" && ip != "" {"ExternalIP: \(ip)"},
	if svc.spec.type == "LoadBalancer" {"ExternalIP: Pending"},
	"",
][0]"#),
			},
		},
		..Default::default()
	}
	.publish()
}
