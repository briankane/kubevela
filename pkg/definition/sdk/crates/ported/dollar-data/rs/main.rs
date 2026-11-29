// The dollar-data crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_note.rs"]
mod v1_note;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("dollar-data", "1.0.0", "");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"json" => "{\"$cue\": \"x\"}",
			"lower" => "$home",
			"only" => "$",
			"ref" => "$(context.name)",
			"shell" => "$HOME",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"name" => "dollar-data-vars",
			"namespace" => "vela-system",
		},
	});
	c.line("v1")
		.definition(v1_note::v1_note())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"args" => "$(ARGS) $1",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"name" => "dollar-data-args",
				"namespace" => "vela-system",
			},
		});
	println!("{}", c.publish());
}
