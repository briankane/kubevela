"""bucket, decompiled by structured.DecompileCrate."""
from vela_definitions.core import enum, string
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v2_bucket = define_component(
	"bucket",
	description="v2 of the bucket capability: renames tier to class and adds a required region.",
	params=decl({
		"bucketName": string(),
		"region": string().describe("Required in v2 and absent from v1: the breaking change this line\nexists for."),
		"class": enum("standard", "premium", "archive").describe("v1's \"tier\" renamed, with a new allowed value.").default("standard"),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"bucket": p.bucketName,
				"region": p.region,
				"class": p["class"],
				"renderedBy": "demo-store-v2-bucket",
				# Added in 1.1.0. An upgrade rewrites this definition in place.
				"crateVersion": "1.1.0",
			},
		}),
	},
)
