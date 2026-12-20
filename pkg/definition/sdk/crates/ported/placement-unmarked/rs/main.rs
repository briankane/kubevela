// The placement-unmarked crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_note.rs"]
mod v1_note;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("placement-unmarked", "1.0.0", "");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"role" => "config",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"name" => "placement-unmarked-config",
		},
	});
	c.line("v1")
		.definition(v1_note::v1_note());
	println!("{}", c.publish());
}
