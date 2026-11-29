// note, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_note publishes note.
pub fn v1_note() -> String {
	ComponentDefinition {
		name: "note",
		description: "".into(),
		alias: "".into(),
		annotations: obj! {
			"resource.oam.dev/placement" => "runtime",
		}.into(),
		params: decl(obj! {
			"message" => param_of(one_of!("v1", string_type())).default("v1"),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"note" => p("message"),
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
