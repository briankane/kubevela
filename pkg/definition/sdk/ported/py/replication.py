"""replication, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import list_of, string
from vela_definitions.define import (context, decl, param_refs)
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
