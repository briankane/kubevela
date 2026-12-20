// sized, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_sized publishes sized.
pub fn v1_sized() -> String {
	ComponentDefinition {
		name: "sized",
		description: "Defaults past what a float holds.".into(),
		params: decl(obj! {
			"big" => param_of(one_of!(9007199254740993_i64, int_type())).default(9007199254740993_i64),
			"neg" => t::int().default(-7),
			"frac" => param_of(one_of!(0.25, float_type())).default(0.25),
			"min" => param_of(int_type().min(-9223372036854775808_i64)),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"big" => fmt!("{}", p("big")),
					"neg" => fmt!("{}", p("neg")),
					"frac" => fmt!("{}", p("frac")),
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
