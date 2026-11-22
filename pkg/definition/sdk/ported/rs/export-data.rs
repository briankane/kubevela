// export-data, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// export_data publishes export-data.
pub fn export_data() -> String {
	Def {
		kind: "workflow-step",
		name: "export-data",
		imports: vec!["vela/kube", "vela/op"],
		spec: obj! {
			"description" => "Export data to clusters specified by topology.",
			"category" => "Application Delivery",
			"scope" => "Application",
			"params" => decl(obj! {
				"name" => t::string().describe("Specify the name of the export destination").optional(),
				"namespace" => t::string().describe("Specify the namespace of the export destination").optional(),
				"kind" => t::one_of(&["ConfigMap", "Secret"]).describe("Specify the kind of the export destination").default("ConfigMap"),
				"data" => t::cue("{}").describe("Specify the data to export"),
				"topology" => t::string().describe("Specify the topology to export").optional(),
			}),
			"run" => obj! {
				"object" => obj! {
					"apiVersion" => "v1",
					"kind" => p("kind"),
					"metadata" => obj! {
						"namespace" => cue("*context.namespace | string"),
						"name" => cue("*context.name | string"),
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
		(p.cluster): kube.#Apply & {
			$params: {
				value:   object
				cluster: p.cluster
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
