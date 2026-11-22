"""apply-component, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (Let, all_of, context, decl, local, param_refs, workflow_step_schema)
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
