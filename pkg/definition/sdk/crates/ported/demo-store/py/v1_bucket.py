"""bucket, decompiled by structured.DecompileCrate."""
from vela_definitions.core import enum, string
from vela_definitions.define import (add, context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_bucket = define_component(
	"bucket",
	description="v1 of the bucket capability: renders a ConfigMap standing in for a storage bucket.",
	params=decl({
		"bucketName": string().describe("Name recorded for the bucket. Required, no default."),
		"tier": enum("standard", "premium").describe("Optional tier label. The \"*\" marks the default.").default("standard"),
	}),
	outputs={
		"marker": {
			"resource": config_map({
				"metadata": {
					"name": add(ctx.name, "-marker"),
				},
				"data": {
					"line": "v1",
				},
			}),
		},
	},
	# output is the single main resource the component renders.
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"bucket": p.bucketName,
				# Pinning the line into the rendered object is what makes a v1
				# vs v2 install visible in the cluster without reading labels.
				"renderedBy": "demo-store-v1-bucket",
			},
		}),
	},
)
