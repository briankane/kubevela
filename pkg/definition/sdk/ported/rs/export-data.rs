// export-data, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// export_data publishes export-data.
pub fn export_data() -> String {
	let getPlacements = OP_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES.result("getPlacements");
	let object = local("object");
	WorkflowStepDefinition {
		name: "export-data",
		imports: vec!["vela/kube", "vela/op"],
		description: "Export data to clusters specified by topology.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of the export destination").optional(),
			"namespace" => t::string().describe("Specify the namespace of the export destination").optional(),
			"kind" => t::one_of(&["ConfigMap", "Secret"]).describe("Specify the kind of the export destination").default("ConfigMap"),
			"data" => param_of(obj! {}).describe("Specify the data to export"),
			"topology" => t::string().describe("Specify the topology to export").optional(),
		}).into(),
		category: "Application Delivery".into(),
		scope: "Application".into(),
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
				},
				If(eq(p("kind"), "ConfigMap")) => obj! {
					"data" => p("data"),
				},
				If(eq(p("kind"), "Secret")) => obj! {
					"stringData" => p("data"),
				},
			},
			"getPlacements" => OP_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES.with(obj! {
				"policies" => list_type(string_type()).default(arr![]),
				If(p("topology").is_set()) => obj! {
					"policies" => arr![
						p("topology"),
					],
				},
			}),
			"apply" => obj! {
				..obj_for(getPlacements.get("placements"), |placement| obj! {
						key(placement.get("cluster")) => call(KUBE_APPLY, KubeApplyParams {
							cluster: placement.get("cluster").into(),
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
