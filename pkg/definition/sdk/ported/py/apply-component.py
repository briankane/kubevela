"""apply-component, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     local, ne, not_, or_, param_refs, raw_param, workflow_step_schema)
from vela_definitions.roles import define_workflow_step

p = param_refs()
ctx = context()
deliveryStep = local("DeliveryStep")

print(define_workflow_step(
	"apply-component",
	helpers={
		# A step delivering the Application's own components.
		Let("DeliveryStep"): all_of(workflow_step_schema, {
			"category": "Application Delivery",
			"scope": "Application",
		}),
	},
	with_=[deliveryStep],
	description="Apply a specific component and its corresponding traits in application",
	params=decl({
		"component": string().describe("Specify the component name to apply"),
		"cluster": string().describe("Specify the cluster").default(""),
		"namespace": string().describe("Specify the namespace").default(""),
	}),
))
