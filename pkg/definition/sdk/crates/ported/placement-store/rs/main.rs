// The placement-store crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_note.rs"]
mod v1_note;
#[path = "v2_note.rs"]
mod v2_note;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("placement-store", "1.0.0", "");
	c.placement("runtime");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"role" => "defaults",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"name" => "placement-store-defaults",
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
			"name" => "placement-store-admission",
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
			"name" => "placement-store-keep-runtime",
		},
	});
	c.line("v1")
		.placement("runtime")
		.definition(v1_note::v1_note())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"role" => "v1-line",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"name" => "placement-store-v1-line",
			},
		})
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"role" => "v1-controller",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"annotations" => obj! {
					"resource.oam.dev/placement" => "hub",
				},
				"name" => "placement-store-v1-controller",
			},
		});
	c.line("v2")
		.placement("hub")
		.definition(v2_note::v2_note())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"role" => "v2-migration",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"name" => "placement-store-v2-migration",
			},
		});
	println!("{}", c.publish());
}
