"""replication, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

print(define_policy(
	"replication",
	description="Describe the configuration to replicate components when deploying resources, it only works with specified `deploy` step in workflow.",
	params=decl({
		"keys": list_of(string()).describe("Spicify the keys of replication. Every key coresponds to a replication components"),
		"selector": list_of(string()).describe("Specify the components which will be replicated.").optional(),
	}),
))
