// stamp, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1alpha1_stamp publishes stamp.
pub fn v1alpha1_stamp() -> String {
	TraitDefinition {
		name: "stamp",
		description: "A trait with a long installed name.".into(),
		params: decl(obj! {
		}).into(),
		applies_to: arr![
			"*",
		].into(),
		patch: obj! {
			"metadata" => obj! {
				"labels" => obj! {
					"stamped" => "yes",
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
