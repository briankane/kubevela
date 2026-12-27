"""topology, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, list_of, string
from vela_definitions.define import (context, decl, map_type, param_of, param_refs, string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

print(define_policy(
	"topology",
	description="Describe the destination where components should be deployed to.",
	params=decl({
		"environment": string().describe("Deploy to an environment of the project, on all its clusters or the ones selected below").optional(),
		"targets": list_of(string()).describe("Deploy to targets set up on the project or its Tenant. Use on their own").optional(),
		"clusters": list_of(string()).describe("Specify the names of the clusters to select.").optional(),
		"clusterLabelSelector": param_of(map_type(string_type)).describe("Specify the label selector for clusters").optional(),
		"allowEmpty": boolean().describe("Ignore empty cluster error").optional(),
		"clusterSelector": param_of(map_type(string_type)).describe("Deprecated: Use clusterLabelSelector instead.").optional(),
		"namespace": string().describe("The namespace by its raw name, where no environment is given; the Application's own by default").optional(),
	}),
))
