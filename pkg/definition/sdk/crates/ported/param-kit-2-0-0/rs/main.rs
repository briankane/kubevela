// The param-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_meter.rs"]
mod v1_meter;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("param-kit", "2.0.0", "");
	c.line("v1")
		.definition(v1_meter::v1_meter());
	println!("{}", c.publish());
}
