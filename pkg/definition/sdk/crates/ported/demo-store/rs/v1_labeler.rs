// labeler, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_labeler publishes labeler.
pub fn v1_labeler() -> String {
	TraitDefinition {
		name: "labeler",
		description: "Adds labels to the component's rendered workload.".into(),
		params: decl(obj! {
			"labels" => param_of(map_type(string_type())).describe("Labels merged onto the workload's metadata."),
		}).into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"*",
		].into(),
		// A trait template uses "patch" to modify the component's output
		// in place, rather than "output" to render a new resource.
		patch: obj! {
			"metadata" => obj! {
				"labels" => obj! {
					..obj_for_kv(p("labels"), |key_, label| obj! {
							key(key_.clone()) => label.clone(),
						}),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
