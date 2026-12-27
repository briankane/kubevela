// export-data, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// export_data publishes export-data.
pub fn export_data() -> String {
	let clusters = hidden("clusters");
	let environment = hidden("environment");
	let getPlacements = OP_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES.result("getPlacements");
	let object = local("object");
	WorkflowStepDefinition {
		name: "export-data",
		imports: vec!["vela/kube", "vela/op"],
		description: "Export data to clusters specified by topology.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of the export destination").optional(),
			"environment" => t::string().describe("The project's environment to export to, on all its clusters, in place of a namespace and topology").optional(),
			"namespace" => t::string().describe("Specify the namespace of the export destination").optional(),
			"kind" => t::one_of(&["ConfigMap", "Secret"]).describe("Specify the kind of the export destination").default("ConfigMap"),
			"data" => param_of(obj! {}).describe("Specify the data to export"),
			"topology" => t::string().describe("Specify the topology to export").optional(),
		}).into(),
		category: "Application Delivery".into(),
		scope: "Application".into(),
		idempotent: true.into(),
		run: obj! {
			"object" => obj! {
				"apiVersion" => "v1",
				"kind" => p("kind"),
				"metadata" => obj! {
					"namespace" => string_type().default(ctx().get("namespace")),
					"name" => string_type().default(ctx().get("name")),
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
				If(eq(p("kind"), "ConfigMap")) => obj! {
					"data" => p("data"),
				},
				If(eq(p("kind"), "Secret")) => obj! {
					"stringData" => p("data"),
				},
			},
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
						key(cluster.clone()) => call(KUBE_APPLY, KubeApplyParams {
							cluster: cluster.clone().into(),
							value: object.clone().into(),
							..Default::default()
						}),
					}),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
