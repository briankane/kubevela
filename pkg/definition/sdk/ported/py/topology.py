"""topology, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

print(define_policy(
	"topology",
	description="Describe the destination where components should be deployed to.",
	params=decl({
		"clusters": list_of(string()).describe("Specify the names of the clusters to select.").optional(),
		"clusterLabelSelector": cue_type(r'''{
	[string]: string
}''').describe("Specify the label selector for clusters").optional(),
		"allowEmpty": boolean().describe("Ignore empty cluster error").optional(),
		"clusterSelector": cue_type(r'''{
	[string]: string
}''').describe("Deprecated: Use clusterLabelSelector instead.").optional(),
		"namespace": string().describe("Specify the target namespace to deploy in the selected clusters, default inherit the original namespace.").optional(),
	}),
))
