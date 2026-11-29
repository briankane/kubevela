// labeler, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_labeler publishes labeler.
pub fn v1_labeler() -> String {
	TraitDefinition {
		name: "labeler",
		description: "Adds widget-kit-inline labels to the component's workload.".into(),
		alias: "".into(),
		params: decl(obj! {
			"tier" => param_of(one_of!("bronze", string_type())).describe("Value of the kitinline.example.com/tier label").default("bronze"),
		}).into(),
		pod_disruptive: false.into(),
		patch: obj! {
			"metadata" => obj! {
				"labels" => obj! {
					"kitinline.example.com/tier" => p("tier"),
					"kitinline.example.com/labeled-by" => "widget-kit-inline-v1-labeler",
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
