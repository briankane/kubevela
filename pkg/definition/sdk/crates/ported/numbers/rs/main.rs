// The numbers crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_sized.rs"]
mod v1_sized;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("numbers", "1.0.0", "");
	c.resource(obj! {
		"apiVersion" => "v1",
		"kind" => "ResourceQuota",
		"metadata" => obj! {
			"name" => "numbers-limits",
			"namespace" => "vela-system",
		},
		"spec" => obj! {
			"hard" => obj! {
				"pods" => "10",
			},
		},
	});
	c.resource(obj! {
		"apiVersion" => "kit.example.com/v1",
		"kind" => "Numbers",
		"metadata" => obj! {
			"name" => "numbers-values",
		},
		"spec" => obj! {
			"big" => 9007199254740993i64,
			"float" => 3.14159_f64,
			"half" => 0.5_f64,
			"list" => arr![
				1,
				-1,
				1.5_f64,
				9007199254740993i64,
			],
			"max" => 9223372036854775807i64,
			"negative" => -42,
			"tiny" => 1e-7_f64,
			"wholeFloat" => 2,
			"zero" => 0,
		},
	});
	c.line("v1")
		.definition(v1_sized::v1_sized());
	println!("{}", c.publish());
}
