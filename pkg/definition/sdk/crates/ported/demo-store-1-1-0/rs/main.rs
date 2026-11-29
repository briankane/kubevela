// The demo-store crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_archive.rs"]
mod v1_archive;
#[path = "v1_bucket.rs"]
mod v1_bucket;
#[path = "v1_labeler.rs"]
mod v1_labeler;
#[path = "v1alpha1_preview.rs"]
mod v1alpha1_preview;
#[path = "v2_bucket.rs"]
mod v2_bucket;
#[path = "v2_retention.rs"]
mod v2_retention;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("demo-store", "1.1.0", "");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"owner" => "demo-store",
			"tier" => "crate",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"name" => "demo-store-shared",
		},
	});
	c.resource(obj! {
		"apiVersion" => "v1",
		"kind" => "ServiceAccount",
		"metadata" => obj! {
			"name" => "demo-store-runner",
		},
	});
	c.resource(obj! {
		"apiVersion" => "v1",
		"kind" => "Secret",
		"metadata" => obj! {
			"name" => "demo-store-shared-token",
		},
		"stringData" => obj! {
			"token" => "REPLACE_ME",
		},
		"type" => "Opaque",
	});
	c.line("v1")
		.definition(v1_archive::v1_archive())
		.definition(v1_bucket::v1_bucket())
		.definition(v1_labeler::v1_labeler())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"line" => "v1",
				"tier" => "line",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"name" => "demo-store-v1-settings",
			},
		})
		.resource(obj! {
			"apiVersion" => "rbac.authorization.k8s.io/v1",
			"kind" => "Role",
			"metadata" => obj! {
				"name" => "demo-store-v1-reader",
			},
			"rules" => arr![
				obj! {
					"apiGroups" => arr![
						"",
					],
					"resources" => arr![
						"configmaps",
					],
					"verbs" => arr![
						"get",
						"list",
						"watch",
					],
				},
			],
		})
		.resource(obj! {
			"apiVersion" => "rbac.authorization.k8s.io/v1",
			"kind" => "RoleBinding",
			"metadata" => obj! {
				"name" => "demo-store-v1-reader",
			},
			"roleRef" => obj! {
				"apiGroup" => "rbac.authorization.k8s.io",
				"kind" => "Role",
				"name" => "demo-store-v1-reader",
			},
			"subjects" => arr![
				obj! {
					"kind" => "ServiceAccount",
					"name" => "demo-store-runner",
				},
			],
		});
	c.line("v1alpha1")
		.definition(v1alpha1_preview::v1alpha1_preview());
	c.line("v2")
		.definition(v2_bucket::v2_bucket())
		.definition(v2_retention::v2_retention())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"crateVersion" => "1.1.0",
				"line" => "v2",
				"tier" => "line",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"name" => "demo-store-v2-settings",
			},
		});
	println!("{}", c.publish());
}
