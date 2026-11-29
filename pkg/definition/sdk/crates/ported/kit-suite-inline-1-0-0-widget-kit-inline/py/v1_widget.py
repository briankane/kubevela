"""widget, decompiled by structured.DecompileCrate."""
from vela_definitions.core import enum, fmt
from vela_definitions.define import (context, decl, int_type, one_of, param_of, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_widget = define_component(
	"widget",
	description="widget-kit-inline v1 Widget: a Widget custom resource plus a ConfigMap card.",
	params=decl({
		"color": enum("blue", "red", "green").describe("Widget colour").default("blue"),
		"replicas": param_of(one_of(1, int_type.min(1).max(3))).describe("Replica count recorded on the Widget").default(1),
	}),
	outputs={
		"card": {
			"resource": config_map({
				"metadata": {
					"name": fmt("{}-card", ctx.name),
				},
				"data": {
					"crate": "widget-kit-inline",
					"line": "v1",
					"color": p.color,
				},
			}),
		},
	},
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": {
			"apiVersion": "kitinline.example.com/v1alpha1",
			"kind": "Widget",
			"metadata": {
				"name": ctx.name,
			},
			"spec": {
				"apiLine": "v1",
				"classRef": "widget-kit-inline-v1-standard",
				"color": p.color,
				"replicas": p.replicas,
			},
		},
	},
)
