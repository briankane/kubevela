// The widget-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_widget.rs"]
mod v1_widget;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("widget-kit", "1.0.0", "");
	c.line("v1")
		.definition(v1_widget::v1_widget());
	println!("{}", c.publish());
}
