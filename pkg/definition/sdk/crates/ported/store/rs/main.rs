// The store crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_bucket.rs"]
mod v1_bucket;
#[path = "v1_note.rs"]
mod v1_note;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("store", "1.0.0", "");
	c.placement("runtime");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"role" => "defaults",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"name" => "store-defaults",
		},
	});
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"role" => "admission",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"annotations" => obj! {
				"resource.oam.dev/placement" => "hub",
			},
			"name" => "store-admission",
		},
	});
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"role" => "keep-runtime",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"annotations" => obj! {
				"resource.oam.dev/placement" => "runtime",
			},
			"name" => "store-keep-runtime",
		},
	});
	c.line("v1")
		.placement("runtime")
		.definition(v1_bucket::v1_bucket())
		.definition(v1_note::v1_note())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"role" => "line",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"name" => "store-v1-line",
			},
		});
	println!("{}", c.publish());
}
