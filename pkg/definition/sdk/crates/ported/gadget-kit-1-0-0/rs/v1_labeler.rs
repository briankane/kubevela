// labeler, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_labeler publishes labeler.
pub fn v1_labeler() -> String {
	TraitDefinition {
		name: "labeler",
		description: "Adds gadget-kit labels to the component's workload.".into(),
		alias: "".into(),
		params: decl(obj! {
		}).into(),
		pod_disruptive: false.into(),
		patch: obj! {
			"metadata" => obj! {
				"labels" => obj! {
					"kit.example.com/labeled-by" => "gadget-kit-v1-labeler",
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
