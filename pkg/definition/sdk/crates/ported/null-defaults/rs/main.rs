// The null-defaults crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_nullable.rs"]
mod v1_nullable;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("null-defaults", "1.0.0", "");
	c.line("v1")
		.definition(v1_nullable::v1_nullable());
	println!("{}", c.publish());
}
