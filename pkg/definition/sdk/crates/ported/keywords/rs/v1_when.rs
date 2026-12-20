// when, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_when publishes when.
pub fn v1_when() -> String {
	TraitDefinition {
		name: "when",
		description: "A trait named when.".into(),
		params: decl(obj! {
			"return" => param_of(one_of!("r", string_type())).default("r"),
		}).into(),
		applies_to: arr![
			"*",
		].into(),
		patch: obj! {
			"metadata" => obj! {
				"labels" => obj! {
					"keywords/when" => p("return"),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
