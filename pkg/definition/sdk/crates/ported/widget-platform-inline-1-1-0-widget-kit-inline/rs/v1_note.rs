// note, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_note publishes note.
pub fn v1_note() -> String {
	TraitDefinition {
		name: "note",
		description: "Writes a ConfigMap note next to the component.".into(),
		params: decl(obj! {
			"text" => param_of(one_of!("noted by widget-kit-inline v1", string_type())).describe("Text stored in the note").default("noted by widget-kit-inline v1"),
		}).into(),
		outputs: obj! {
			"note" => obj! {
				"resource" => config_map(obj! {
					"metadata" => obj! {
						"name" => fmt!("{}-note", ctx().get("name")),
					},
					"data" => obj! {
						"text" => p("text"),
					},
				}),
			},
		}.into(),
		pod_disruptive: false.into(),
		..Default::default()
	}
	.publish()
}
