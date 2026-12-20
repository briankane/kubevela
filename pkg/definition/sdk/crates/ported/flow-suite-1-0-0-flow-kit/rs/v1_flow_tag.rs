// flow-tag, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_flow_tag publishes flow-tag.
pub fn v1_flow_tag() -> String {
	PolicyDefinition {
		name: "flow-tag",
		description: "Labels the Application with who tagged it.".into(),
		params: decl(obj! {
			"by" => t::string().describe("Value of the flow.example.com/tagged-by label"),
		}).into(),
		scope: "Application".into(),
		output: obj! {
			"labels" => obj! {
				"flow.example.com/tagged-by" => p("by"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
