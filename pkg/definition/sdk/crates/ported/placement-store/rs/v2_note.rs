// note, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v2_note publishes note.
pub fn v2_note() -> String {
	ComponentDefinition {
		name: "note",
		description: "Placement e2e component.".into(),
		params: decl(obj! {
			"message" => param_of(one_of!("v2", string_type())).default("v2"),
		}).into(),
		workload: obj! {
			"definition" => config_map(obj! {}),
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
