// The long-names-for-the-kubernetes-limits crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1alpha1_a_rather_long_definition_name.rs"]
mod v1alpha1_a_rather_long_definition_name;
#[path = "v1alpha1_stamp.rs"]
mod v1alpha1_stamp;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("long-names-for-the-kubernetes-limits", "1.0.0", "");
	c.line("v1alpha1")
		.definition(v1alpha1_a_rather_long_definition_name::v1alpha1_a_rather_long_definition_name())
		.definition(v1alpha1_stamp::v1alpha1_stamp());
	println!("{}", c.publish());
}
