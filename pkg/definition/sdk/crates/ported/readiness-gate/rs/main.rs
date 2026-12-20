// The readiness-gate crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_gated.rs"]
mod v1_gated;
#[path = "v2_gated.rs"]
mod v2_gated;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("readiness-gate", "1.0.0", "");
	c.line("v1")
		.definition(v1_gated::v1_gated())
		.resource(obj! {
			"apiVersion" => "apps/v1",
			"kind" => "Deployment",
			"metadata" => obj! {
				"name" => "readiness-gate-v1-stuck",
			},
			"spec" => obj! {
				"progressDeadlineSeconds" => 30,
				"replicas" => 1,
				"selector" => obj! {
					"matchLabels" => obj! {
						"app" => "readiness-gate-v1-stuck",
					},
				},
				"template" => obj! {
					"metadata" => obj! {
						"labels" => obj! {
							"app" => "readiness-gate-v1-stuck",
						},
					},
					"spec" => obj! {
						"containers" => arr![
							obj! {
								"image" => "registry.invalid/readiness-gate/never:0",
								"name" => "stuck",
							},
						],
					},
				},
			},
		});
	c.line("v2")
		.definition(v2_gated::v2_gated())
		.resource(obj! {
			"apiVersion" => "apps/v1",
			"kind" => "Deployment",
			"metadata" => obj! {
				"name" => "readiness-gate-v2-stuck",
			},
			"spec" => obj! {
				"progressDeadlineSeconds" => 30,
				"replicas" => 1,
				"selector" => obj! {
					"matchLabels" => obj! {
						"app" => "readiness-gate-v2-stuck",
					},
				},
				"template" => obj! {
					"metadata" => obj! {
						"labels" => obj! {
							"app" => "readiness-gate-v2-stuck",
						},
					},
					"spec" => obj! {
						"containers" => arr![
							obj! {
								"image" => "registry.invalid/readiness-gate/never:0",
								"name" => "stuck",
							},
						],
					},
				},
			},
		});
	println!("{}", c.publish());
}
