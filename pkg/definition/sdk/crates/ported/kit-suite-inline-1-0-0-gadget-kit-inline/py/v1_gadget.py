"""gadget, decompiled by structured.DecompileCrate."""
from vela_definitions.core import enum
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component

p = param_refs()
ctx = context()

v1_gadget = define_component(
	"gadget",
	description="gadget-kit-inline v1 Gadget custom resource.",
	params=decl({
		"mode": enum("eco", "turbo").describe("Gadget mode").default("eco"),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": {
			"apiVersion": "kitinline.example.com/v1alpha1",
			"kind": "Gadget",
			"metadata": {
				"name": ctx.name,
			},
			"spec": {
				"apiLine": "v1",
				"mode": p.mode,
			},
		},
	},
)
