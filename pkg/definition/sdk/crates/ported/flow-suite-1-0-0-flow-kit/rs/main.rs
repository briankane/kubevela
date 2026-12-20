// The flow-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_flow_config.rs"]
mod v1_flow_config;
#[path = "v1_flow_note.rs"]
mod v1_flow_note;
#[path = "v1_flow_tag.rs"]
mod v1_flow_tag;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("flow-kit", "1.0.0", "");
	c.line("v1")
		.definition(v1_flow_config::v1_flow_config())
		.definition(v1_flow_note::v1_flow_note())
		.definition(v1_flow_tag::v1_flow_tag());
	println!("{}", c.publish());
}
