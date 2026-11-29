// gauge, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_gauge publishes gauge.
pub fn v1_gauge() -> String {
	ComponentDefinition {
		name: "gauge",
		description: "widget-kit-inline v1 Gauge (added in crate 1.1.0).".into(),
		alias: "".into(),
		params: decl(obj! {
			"reading" => param_of(one_of!(50, int_type().min(0).max(100))).describe("Gauge reading").default(50),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"crate" => "widget-kit-inline",
					"line" => "v1",
					"reading" => fmt!("{}", p("reading")),
					"since" => "1.1.0",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
