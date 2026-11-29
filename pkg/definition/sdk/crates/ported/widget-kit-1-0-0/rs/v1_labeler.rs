// labeler, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_labeler publishes labeler.
pub fn v1_labeler() -> String {
	TraitDefinition {
		name: "labeler",
		description: "Adds widget-kit labels to the component's workload.".into(),
		alias: "".into(),
		params: decl(obj! {
			"tier" => param_of(one_of!("bronze", string_type())).describe("Value of the kit.example.com/tier label").default("bronze"),
		}).into(),
		pod_disruptive: false.into(),
		patch: obj! {
			"metadata" => obj! {
				"labels" => obj! {
					"kit.example.com/tier" => p("tier"),
					"kit.example.com/labeled-by" => "widget-kit-v1-labeler",
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
