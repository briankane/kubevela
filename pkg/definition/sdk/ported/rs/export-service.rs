// export-service, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// export_service publishes export-service.
pub fn export_service() -> String {
	WorkflowStepDefinition {
		name: "export-service",
		imports: vec!["vela/kube", "vela/op"],
		description: "Export service to clusters specified by topology.".into(),
		category: "Application Delivery".into(),
		scope: "Application".into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of the export destination").optional(),
			"namespace" => t::string().describe("Specify the namespace of the export destination").optional(),
			"ip" => t::string().describe("Specify the ip to be export"),
			"port" => t::int().describe("Specify the port to be used in service"),
			"targetPort" => t::int().describe("Specify the port to be export"),
			"topology" => t::string().describe("Specify the topology to export").optional(),
		}).into(),
		run: obj! {
			"meta" => obj! {
				"name" => string_type().default(ctx().get("name")),
				"namespace" => string_type().default(ctx().get("namespace")),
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
				"policies" => list_type(string_type()).default(arr![]),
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
		}.into(),
		..Default::default()
	}
	.publish()
}
