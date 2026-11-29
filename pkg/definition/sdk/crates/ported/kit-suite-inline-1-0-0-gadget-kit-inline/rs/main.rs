// The gadget-kit-inline crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_gadget.rs"]
mod v1_gadget;
#[path = "v1_labeler.rs"]
mod v1_labeler;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("gadget-kit-inline", "1.0.0", "");
	c.resource(obj! {
		"apiVersion" => "apiextensions.k8s.io/v1",
		"kind" => "CustomResourceDefinition",
		"metadata" => obj! {
			"name" => "gadgets.kitinline.example.com",
		},
		"spec" => obj! {
			"group" => "kitinline.example.com",
			"names" => obj! {
				"kind" => "Gadget",
				"listKind" => "GadgetList",
				"plural" => "gadgets",
				"singular" => "gadget",
			},
			"scope" => "Namespaced",
			"versions" => arr![
				obj! {
					"name" => "v1alpha1",
					"schema" => obj! {
						"openAPIV3Schema" => obj! {
							"properties" => obj! {
								"spec" => obj! {
									"type" => "object",
									"x-kubernetes-preserve-unknown-fields" => true,
								},
							},
							"type" => "object",
						},
					},
					"served" => true,
					"storage" => true,
				},
			],
		},
	});
	c.resource(obj! {
		"apiVersion" => "rbac.authorization.k8s.io/v1",
		"kind" => "ClusterRole",
		"metadata" => obj! {
			"labels" => obj! {
				"kitinline.example.com/tier" => "crate",
			},
			"name" => "gadget-kit-inline-editor",
		},
		"rules" => arr![
			obj! {
				"apiGroups" => arr![
					"kitinline.example.com",
				],
				"resources" => arr![
					"gadgets",
				],
				"verbs" => arr![
					"get",
					"list",
					"watch",
					"create",
					"update",
					"patch",
					"delete",
				],
			},
		],
	});
	c.line("v1")
		.definition(v1_gadget::v1_gadget())
		.definition(v1_labeler::v1_labeler())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"defaultMode" => "eco",
				"line" => "v1",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"labels" => obj! {
					"kitinline.example.com/line" => "v1",
					"kitinline.example.com/tier" => "line",
				},
				"name" => "gadget-kit-inline-v1-defaults",
			},
		})
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"profiles" => "eco,turbo",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"labels" => obj! {
					"kitinline.example.com/line" => "v1",
					"kitinline.example.com/tier" => "line",
				},
				"name" => "gadget-kit-inline-v1-profile",
			},
		});
	println!("{}", c.publish());
}
