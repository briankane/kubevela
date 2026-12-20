// nullable, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_nullable publishes nullable.
pub fn v1_nullable() -> String {
	ComponentDefinition {
		name: "nullable",
		description: "Parameters defaulting to null.".into(),
		params: decl(obj! {
			"name" => param_of(one_of!(Value::Null, string_type())).default_cue("null"),
			"limits" => param_of(one_of!(Value::Null, object_type())).default_cue("null"),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				If(ne(p("name"), Value::Null)) => obj! {
					"data" => obj! {
						"name" => p("name"),
					},
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
