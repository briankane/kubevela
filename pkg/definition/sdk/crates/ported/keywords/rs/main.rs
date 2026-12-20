// The keywords crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_class.rs"]
mod v1_class;
#[path = "v1_default.rs"]
mod v1_default;
#[path = "v1_fn.rs"]
mod v1_fn;
#[path = "v1_match.rs"]
mod v1_match;
#[path = "v1_object.rs"]
mod v1_object;
#[path = "v1_type.rs"]
mod v1_type;
#[path = "v1_when.rs"]
mod v1_when;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("keywords", "1.0.0", "");
	c.line("v1")
		.definition(v1_class::v1_class())
		.definition(v1_default::v1_default())
		.definition(v1_fn::v1_fn())
		.definition(v1_match::v1_match())
		.definition(v1_object::v1_object())
		.definition(v1_type::v1_type())
		.definition(v1_when::v1_when());
	println!("{}", c.publish());
}
