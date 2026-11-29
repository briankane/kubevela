// retention, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v2_retention publishes retention.
pub fn v2_retention() -> String {
	PolicyDefinition {
		name: "retention",
		description: "Declares how long this application's buckets retain data.".into(),
		params: decl(obj! {
			"days" => param_of(one_of!(30, int_type())).describe("Retention window in days.").default(30),
		}).into(),
		..Default::default()
	}
	.publish()
}
