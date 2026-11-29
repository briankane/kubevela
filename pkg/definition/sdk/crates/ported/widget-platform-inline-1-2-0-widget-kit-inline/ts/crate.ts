// The widget-kit-inline crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Gauge } from "./v1-gauge";
import { v1Labeler } from "./v1-labeler";
import { v1Note } from "./v1-note";
import { v1Widget } from "./v1-widget";
import { v1beta1Widget } from "./v1beta1-widget";
import { v2Labeler } from "./v2-labeler";
import { v2Widget } from "./v2-widget";

const c = new Crate("widget-kit-inline", "1.2.0");
c.resource({
	apiVersion: "apiextensions.k8s.io/v1",
	kind: "CustomResourceDefinition",
	metadata: {
		name: "widgets.kitinline.example.com",
	},
	spec: {
		group: "kitinline.example.com",
		names: {
			kind: "Widget",
			listKind: "WidgetList",
			plural: "widgets",
			singular: "widget",
		},
		scope: "Namespaced",
		versions: [
			{
				additionalPrinterColumns: [
					{
						jsonPath: ".spec.classRef",
						name: "Class",
						type: "string",
					},
					{
						jsonPath: ".spec.apiLine",
						name: "Line",
						type: "string",
					},
				],
				name: "v1alpha1",
				schema: {
					openAPIV3Schema: {
						properties: {
							spec: {
								type: "object",
								"x-kubernetes-preserve-unknown-fields": true,
							},
						},
						type: "object",
					},
				},
				served: true,
				storage: true,
			},
		],
	},
});
c.resource({
	apiVersion: "apiextensions.k8s.io/v1",
	kind: "CustomResourceDefinition",
	metadata: {
		name: "widgetclasses.kitinline.example.com",
	},
	spec: {
		group: "kitinline.example.com",
		names: {
			kind: "WidgetClass",
			listKind: "WidgetClassList",
			plural: "widgetclasses",
			singular: "widgetclass",
		},
		scope: "Cluster",
		versions: [
			{
				name: "v1alpha1",
				schema: {
					openAPIV3Schema: {
						properties: {
							spec: {
								type: "object",
								"x-kubernetes-preserve-unknown-fields": true,
							},
						},
						type: "object",
					},
				},
				served: true,
				storage: true,
			},
		],
	},
});
c.resource({
	apiVersion: "v1",
	data: {
		crate: "widget-kit-inline",
		crateVersion: "1.2.0",
		disabledLines: "v1beta1,v2",
		renderedFrom: "auxiliary/10-crate-info.cue",
		servedLines: "v1",
	},
	kind: "ConfigMap",
	metadata: {
		labels: {
			"kitinline.example.com/tier": "crate",
		},
		name: "widget-kit-inline-crate-info",
	},
});
c.resource({
	apiVersion: "rbac.authorization.k8s.io/v1",
	kind: "ClusterRole",
	metadata: {
		labels: {
			"kitinline.example.com/tier": "crate",
		},
		name: "widget-kit-inline-viewer",
	},
	rules: [
		{
			apiGroups: [
				"kitinline.example.com",
			],
			resources: [
				"widgets",
				"widgetclasses",
			],
			verbs: [
				"get",
				"list",
				"watch",
			],
		},
	],
});
c.line("v1")
	.definition(v1Gauge)
	.definition(v1Labeler)
	.definition(v1Note)
	.definition(v1Widget)
	.resource({
		apiVersion: "kitinline.example.com/v1alpha1",
		kind: "WidgetClass",
		metadata: {
			labels: {
				"kitinline.example.com/line": "v1",
				"kitinline.example.com/tier": "line",
			},
			name: "widget-kit-inline-v1-standard",
		},
		spec: {
			colors: [
				"blue",
				"red",
				"green",
			],
			line: "v1",
			maxReplicas: 3,
		},
	})
	.resource({
		apiVersion: "v1",
		data: {
			configRevision: "2",
			defaultClass: "widget-kit-inline-v1-standard",
			line: "v1",
		},
		kind: "ConfigMap",
		metadata: {
			labels: {
				"kitinline.example.com/line": "v1",
				"kitinline.example.com/tier": "line",
			},
			name: "widget-kit-inline-v1-line-config",
		},
	});
c.line("v1beta1")
	.enabled(false)
	.definition(v1beta1Widget)
	.resource({
		apiVersion: "v1",
		data: {
			line: "v1beta1",
		},
		kind: "ConfigMap",
		metadata: {
			name: "widget-kit-inline-v1beta1-preview",
		},
	});
c.line("v2")
	.enabled(false)
	.definition(v2Labeler)
	.definition(v2Widget)
	.resource({
		apiVersion: "kitinline.example.com/v1alpha1",
		kind: "WidgetClass",
		metadata: {
			labels: {
				"kitinline.example.com/line": "v2",
				"kitinline.example.com/tier": "line",
			},
			name: "widget-kit-inline-v2-premium",
		},
		spec: {
			line: "v2",
			sizes: [
				"S",
				"M",
				"L",
			],
		},
	})
	.resource({
		apiVersion: "v1",
		data: {
			defaultClass: "widget-kit-inline-v2-premium",
			line: "v2",
		},
		kind: "ConfigMap",
		metadata: {
			labels: {
				"kitinline.example.com/line": "v2",
				"kitinline.example.com/tier": "line",
			},
			name: "widget-kit-inline-v2-line-config",
		},
	});

console.log(c.publish());
