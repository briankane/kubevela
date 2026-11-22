"""topology, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     map_type, ne, not_, or_, param_of, param_refs, raw_param, string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

print(define_policy(
	"topology",
	description="Describe the destination where components should be deployed to.",
	params=decl({
		"clusters": list_of(string()).describe("Specify the names of the clusters to select.").optional(),
		"clusterLabelSelector": param_of(map_type(string_type)).describe("Specify the label selector for clusters").optional(),
		"allowEmpty": boolean().describe("Ignore empty cluster error").optional(),
		"clusterSelector": param_of(map_type(string_type)).describe("Deprecated: Use clusterLabelSelector instead.").optional(),
		"namespace": string().describe("Specify the target namespace to deploy in the selected clusters, default inherit the original namespace.").optional(),
	}),
))
