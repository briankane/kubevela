"""retention, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, int_type, one_of, param_of, param_refs)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

v2_retention = define_policy(
	"retention",
	description="Declares how long this application's buckets retain data.",
	params=decl({
		"days": param_of(one_of(30, int_type)).describe("Retention window in days.").default(30),
	}),
)
