// export-service, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// export_service publishes export-service.
pub fn export_service() -> String {
	let clusters = hidden("clusters");
	let environment = hidden("environment");
	let getPlacements = OP_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES.result("getPlacements");
	let meta = local("meta");
	let objects = local("objects");
	WorkflowStepDefinition {
		name: "export-service",
		imports: vec!["vela/kube", "vela/op"],
		description: "Export service to clusters specified by topology.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of the export destination").optional(),
			"environment" => t::string().describe("The project's environment to export to, on all its clusters, in place of a namespace and topology").optional(),
			"namespace" => t::string().describe("Specify the namespace of the export destination").optional(),
			"ip" => t::string().describe("Specify the ip to be export"),
			"port" => t::int().describe("Specify the port to be used in service"),
			"targetPort" => t::int().describe("Specify the port to be export"),
			"topology" => t::string().describe("Specify the topology to export").optional(),
		}).into(),
		category: "Application Delivery".into(),
		scope: "Application".into(),
		idempotent: true.into(),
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
				If(p("environment").is_set()) => obj! {
					"namespace" => environment.get("namespace"),
				},
			},
			"objects" => arr![
				service(obj! {
					"metadata" => meta.clone(),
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
				}),
				endpoints(obj! {
					"metadata" => meta.clone(),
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
				}),
			],
			environment => first_of!(only_if(p("environment").is_unset(), obj! {
				"namespace" => "",
				"clusters" => arr![],
			}), only_if(at(ctx().get(["project", "environments"]), p("environment")).is_set(), at(ctx().get(["project", "environments"]), p("environment"))), fail(fmt!("the project has no environment {}", p("environment")))),
			"getPlacements" => OP_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES.with(obj! {
				"policies" => list_type(string_type()).default(arr![]),
				If(p("topology").is_set()) => obj! {
					"policies" => arr![
						p("topology"),
					],
				},
			}),
			// Every cluster of the environment, or those of the topology.
			clusters => first_of!(only_if(p("environment").is_set(), environment.get("clusters")), arr![
				list_for(getPlacements.get("placements"), |placement| placement.get("cluster")),
			]),
			"apply" => obj! {
				..obj_for(clusters.clone(), |cluster| obj! {
						..obj_for(objects.clone(), |object| obj! {
								key(fmt!("{}-{}", cluster.clone(), object.get("kind"))) => call(KUBE_APPLY, KubeApplyParams {
									cluster: cluster.clone().into(),
									value: object.clone().into(),
									..Default::default()
								}),
							}),
					}),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
