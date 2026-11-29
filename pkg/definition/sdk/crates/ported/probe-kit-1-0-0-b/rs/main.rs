// The probe-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_probe.rs"]
mod v1_probe;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("probe-kit", "1.0.0", "");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"build" => "b",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"name" => "probe-kit-build",
		},
	});
	c.line("v1")
		.definition(v1_probe::v1_probe())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"build" => "b",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"name" => "probe-kit-v1-line",
			},
		});
	println!("{}", c.publish());
}
