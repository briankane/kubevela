// export-service, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// export_service publishes export-service.
pub fn export_service() -> String {
	Def {
		kind: "workflow-step",
		name: "export-service",
		imports: vec!["vela/kube", "vela/op"],
		spec: obj! {
			"description" => "Export service to clusters specified by topology.",
			"category" => "Application Delivery",
			"scope" => "Application",
			"params" => decl(obj! {
				"name" => t::string().describe("Specify the name of the export destination").optional(),
				"namespace" => t::string().describe("Specify the namespace of the export destination").optional(),
				"ip" => t::string().describe("Specify the ip to be export"),
				"port" => t::int().describe("Specify the port to be used in service"),
				"targetPort" => t::int().describe("Specify the port to be export"),
				"topology" => t::string().describe("Specify the topology to export").optional(),
			}),
			"run" => obj! {
				"meta" => obj! {
					"name" => cue("*context.name | string"),
					"namespace" => cue("*context.namespace | string"),
					If(p("name").is_set()) => obj! {
						"name" => p("name"),
					},
					If(p("namespace").is_set()) => obj! {
						"namespace" => p("namespace"),
					},
				},
				"objects" => arr![
					obj! {
						"apiVersion" => "v1",
						"kind" => "Service",
						"metadata" => cue("meta"),
						"spec" => obj! {
							"type" => "ClusterIP",
							"ports" => arr![
								obj! {
									"protocol" => "TCP",
									"port" => p("port"),
									"targetPort" => p("targetPort"),
								},
							],
						},
					},
					obj! {
						"apiVersion" => "v1",
						"kind" => "Endpoints",
						"metadata" => cue("meta"),
						"subsets" => arr![
							obj! {
								"addresses" => arr![
									obj! {
										"ip" => p("ip"),
									},
								],
								"ports" => arr![
									obj! {
										"port" => p("targetPort"),
									},
								],
							},
						],
					},
				],
				"getPlacements" => all!(cue("op.#GetPlacementsFromTopologyPolicies"), obj! {
					"policies" => cue("*[] | [...string]"),
					If(p("topology").is_set()) => obj! {
						"policies" => arr![
							p("topology"),
						],
					},
				}),
				"apply" => cue(r#"{
	for p in getPlacements.placements {
		for o in objects {
			"\(p.cluster)-\(o.kind)": kube.#Apply & {
				$params: {
					value:   o
					cluster: p.cluster
				}
			}
		}
	}
}"#),
			},
		},
		..Default::default()
	}
	.publish()
}
