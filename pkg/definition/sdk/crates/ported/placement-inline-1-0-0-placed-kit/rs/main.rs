// The placed-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_note.rs"]
mod v1_note;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("placed-kit", "0.1.0", "");
	c.placement("runtime");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"placement" => "runtime",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"name" => "placed-kit-defaults",
			"namespace" => "default",
		},
	});
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"placement" => "hub",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"annotations" => obj! {
				"resource.oam.dev/placement" => "hub",
			},
			"name" => "placed-kit-admission",
			"namespace" => "default",
		},
	});
	c.line("v1")
		.definition(v1_note::v1_note());
	println!("{}", c.publish());
}
