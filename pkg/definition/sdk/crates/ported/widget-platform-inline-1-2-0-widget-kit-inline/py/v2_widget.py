"""widget, decompiled by structured.DecompileCrate."""
from vela_definitions.core import enum
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component

p = param_refs()
ctx = context()

v2_widget = define_component(
	"widget",
	description="widget-kit-inline v2 Widget (size-based, premium class).",
	alias="",
	params=decl({
		"size": enum("S", "M", "L").describe("Widget size"),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": {
			"apiVersion": "kitinline.example.com/v1alpha1",
			"kind": "Widget",
			"metadata": {
				"name": ctx.name,
			},
			"spec": {
				"apiLine": "v2",
				"classRef": "widget-kit-inline-v2-premium",
				"size": p.size,
			},
		},
	},
)
