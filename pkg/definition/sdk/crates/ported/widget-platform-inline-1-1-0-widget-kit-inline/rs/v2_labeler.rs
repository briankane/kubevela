// labeler, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v2_labeler publishes labeler.
pub fn v2_labeler() -> String {
	TraitDefinition {
		name: "labeler",
		description: "widget-kit-inline v2 labeler: tier label plus a line label.".into(),
		params: decl(obj! {
			"tier" => param_of(one_of!("silver", string_type())).default("silver"),
		}).into(),
		pod_disruptive: false.into(),
		patch: obj! {
			"metadata" => obj! {
				"labels" => obj! {
					"kitinline.example.com/tier" => p("tier"),
					"kitinline.example.com/line" => "v2",
					"kitinline.example.com/labeled-by" => "widget-kit-inline-v2-labeler",
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
