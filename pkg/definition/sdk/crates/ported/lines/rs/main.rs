// The lines crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_thing.rs"]
mod v1_thing;
#[path = "v10_thing.rs"]
mod v10_thing;
#[path = "v1alpha10_thing.rs"]
mod v1alpha10_thing;
#[path = "v2beta3_thing.rs"]
mod v2beta3_thing;
#[path = "v3_thing.rs"]
mod v3_thing;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("lines", "2.0.0", "");
	c.placement("hub");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"note" => "takes the crate's placement",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"name" => "lines-marker",
		},
	});
	c.line("v1")
		.definition(v1_thing::v1_thing());
	c.line("v10")
		.definition(v10_thing::v10_thing());
	c.line("v1alpha10")
		.enabled(false)
		.definition(v1alpha10_thing::v1alpha10_thing());
	c.line("v2beta3")
		.enabled(false)
		.definition(v2beta3_thing::v2beta3_thing());
	c.line("v3")
		.placement("runtime")
		.definition(v3_thing::v3_thing());
	println!("{}", c.publish());
}
