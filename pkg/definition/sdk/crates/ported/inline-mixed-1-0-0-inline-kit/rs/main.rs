// The inline-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_bucket.rs"]
mod v1_bucket;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("inline-kit", "0.1.0", "");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"crateVersion" => "0.1.0",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"name" => "inline-kit-crate-info",
		},
	});
	c.line("v1")
		.definition(v1_bucket::v1_bucket());
	println!("{}", c.publish());
}
