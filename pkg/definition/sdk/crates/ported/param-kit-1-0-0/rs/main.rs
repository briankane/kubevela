// The param-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_meter.rs"]
mod v1_meter;
#[path = "v2_dial.rs"]
mod v2_dial;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("param-kit", "1.0.0", "");
	c.parameter("{\n\ttier: *\"standard\" | \"premium\"\n\ttags?: [string]: string\n}");
	c.line("v1")
		.definition(v1_meter::v1_meter());
	c.line("v2")
		.definition(v2_dial::v2_dial())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"line" => "v2",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"name" => "param-kit-v2-config",
			},
		});
	println!("{}", c.publish());
}
