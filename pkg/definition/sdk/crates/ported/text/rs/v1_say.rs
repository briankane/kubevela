// say, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_say publishes say.
pub fn v1_say() -> String {
	ComponentDefinition {
		name: "say",
		description: "Says \"hello\" in üñíçødé, with a\nsecond line and a \\backslash.".into(),
		labels: obj! {
			"custom.definition.oam.dev/emoji" => "rocket",
		}.into(),
		params: decl(obj! {
			"greeting" => param_of(one_of!("héllo \"world\"\n\tand a tab", string_type())).describe("A greeting, in \"quotes\" and üñíçødé, or none at all. Then call(it) or not(it).").default("héllo \"world\"\n\tand a tab"),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"greeting" => p("greeting"),
					"with-dash" => fmt!("{}-x", p("greeting")),
					"raw" => "no \\(interpolation) here",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
