// note, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_note publishes note.
pub fn v1_note() -> String {
	ComponentDefinition {
		name: "note",
		description: "A note.".into(),
		params: decl(obj! {
			"text" => param_of(one_of!("$HOME", string_type())).default("$HOME"),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"text" => p("text"),
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
