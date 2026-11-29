// The widget-kit-inline crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_gauge.rs"]
mod v1_gauge;
#[path = "v1_labeler.rs"]
mod v1_labeler;
#[path = "v1_note.rs"]
mod v1_note;
#[path = "v1_widget.rs"]
mod v1_widget;
#[path = "v1beta1_widget.rs"]
mod v1beta1_widget;
#[path = "v2_labeler.rs"]
mod v2_labeler;
#[path = "v2_widget.rs"]
mod v2_widget;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("widget-kit-inline", "1.2.0", "");
	c.resource(obj! {
		"apiVersion" => "apiextensions.k8s.io/v1",
		"kind" => "CustomResourceDefinition",
		"metadata" => obj! {
			"name" => "widgets.kitinline.example.com",
		},
		"spec" => obj! {
			"group" => "kitinline.example.com",
			"names" => obj! {
				"kind" => "Widget",
				"listKind" => "WidgetList",
				"plural" => "widgets",
				"singular" => "widget",
			},
			"scope" => "Namespaced",
			"versions" => arr![
				obj! {
					"additionalPrinterColumns" => arr![
						obj! {
							"jsonPath" => ".spec.classRef",
							"name" => "Class",
							"type" => "string",
						},
						obj! {
							"jsonPath" => ".spec.apiLine",
							"name" => "Line",
							"type" => "string",
						},
					],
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
		"apiVersion" => "apiextensions.k8s.io/v1",
		"kind" => "CustomResourceDefinition",
		"metadata" => obj! {
			"name" => "widgetclasses.kitinline.example.com",
		},
		"spec" => obj! {
			"group" => "kitinline.example.com",
			"names" => obj! {
				"kind" => "WidgetClass",
				"listKind" => "WidgetClassList",
				"plural" => "widgetclasses",
				"singular" => "widgetclass",
			},
			"scope" => "Cluster",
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
		"apiVersion" => "v1",
		"data" => obj! {
			"crate" => "widget-kit-inline",
			"crateVersion" => "1.2.0",
			"disabledLines" => "v1beta1,v2",
			"renderedFrom" => "auxiliary/10-crate-info.cue",
			"servedLines" => "v1",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"labels" => obj! {
				"kitinline.example.com/tier" => "crate",
			},
			"name" => "widget-kit-inline-crate-info",
		},
	});
	c.resource(obj! {
		"apiVersion" => "rbac.authorization.k8s.io/v1",
		"kind" => "ClusterRole",
		"metadata" => obj! {
			"labels" => obj! {
				"kitinline.example.com/tier" => "crate",
			},
			"name" => "widget-kit-inline-viewer",
		},
		"rules" => arr![
			obj! {
				"apiGroups" => arr![
					"kitinline.example.com",
				],
				"resources" => arr![
					"widgets",
					"widgetclasses",
				],
				"verbs" => arr![
					"get",
					"list",
					"watch",
				],
			},
		],
	});
	c.line("v1")
		.definition(v1_gauge::v1_gauge())
		.definition(v1_labeler::v1_labeler())
		.definition(v1_note::v1_note())
		.definition(v1_widget::v1_widget())
		.resource(obj! {
			"apiVersion" => "kitinline.example.com/v1alpha1",
			"kind" => "WidgetClass",
			"metadata" => obj! {
				"labels" => obj! {
					"kitinline.example.com/line" => "v1",
					"kitinline.example.com/tier" => "line",
				},
				"name" => "widget-kit-inline-v1-standard",
			},
			"spec" => obj! {
				"colors" => arr![
					"blue",
					"red",
					"green",
				],
				"line" => "v1",
				"maxReplicas" => 3,
			},
		})
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"configRevision" => "2",
				"defaultClass" => "widget-kit-inline-v1-standard",
				"line" => "v1",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"labels" => obj! {
					"kitinline.example.com/line" => "v1",
					"kitinline.example.com/tier" => "line",
				},
				"name" => "widget-kit-inline-v1-line-config",
			},
		});
	c.line("v1beta1")
		.enabled(false)
		.definition(v1beta1_widget::v1beta1_widget())
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"line" => "v1beta1",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"name" => "widget-kit-inline-v1beta1-preview",
			},
		});
	c.line("v2")
		.enabled(false)
		.definition(v2_labeler::v2_labeler())
		.definition(v2_widget::v2_widget())
		.resource(obj! {
			"apiVersion" => "kitinline.example.com/v1alpha1",
			"kind" => "WidgetClass",
			"metadata" => obj! {
				"labels" => obj! {
					"kitinline.example.com/line" => "v2",
					"kitinline.example.com/tier" => "line",
				},
				"name" => "widget-kit-inline-v2-premium",
			},
			"spec" => obj! {
				"line" => "v2",
				"sizes" => arr![
					"S",
					"M",
					"L",
				],
			},
		})
		.resource(obj! {
			"apiVersion" => "v1",
			"data" => obj! {
				"defaultClass" => "widget-kit-inline-v2-premium",
				"line" => "v2",
			},
			"kind" => "ConfigMap",
			"metadata" => obj! {
				"labels" => obj! {
					"kitinline.example.com/line" => "v2",
					"kitinline.example.com/tier" => "line",
				},
				"name" => "widget-kit-inline-v2-line-config",
			},
		});
	println!("{}", c.publish());
}
