// The e2e-widget crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_e2e_widget.rs"]
mod v1_e2e_widget;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("e2e-widget", "1.0.0", "");
	c.line("v1")
		.definition(v1_e2e_widget::v1_e2e_widget());
	println!("{}", c.publish());
}
