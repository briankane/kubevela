// The mod-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]


use vela_definitions::*;

fn main() {
	let mut c = Crate::new("mod-kit", "1.0.0", "");
	c.line("v1")
		.source(obj! {
			"name" => "mod-defs",
			"version" => "1.0.0",
		});
	c.line("v2")
		.source(obj! {
			"name" => "mod-defs",
			"version" => "2.0.0",
		});
	println!("{}", c.publish());
}
