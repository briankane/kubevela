// flow-note, decompiled by structured.DecompileCrate.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{ConfigMap, ConfigMapRef};

/// v1_flow_note publishes flow-note.
pub fn v1_flow_note() -> String {
	WorkflowStepDefinition {
		name: "flow-note",
		imports: vec!["vela/kube"],
		description: "Applies a ConfigMap in the Application's namespace holding the given data.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Name of the ConfigMap to apply"),
			"data" => param_of(map_type(string_type())).describe("Data the ConfigMap holds"),
		}).into(),
		run: obj! {
			"apply" => call(KUBE_APPLY.of(ConfigMapRef), KubeApplyParamsOf::<ConfigMap> {
				value: as_val(config_map(obj! {
					"metadata" => obj! {
						"name" => p("name"),
						"namespace" => ctx().get("namespace"),
					},
					"data" => p("data"),
				})),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
