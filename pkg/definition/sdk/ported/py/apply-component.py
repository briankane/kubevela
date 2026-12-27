"""apply-component, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (Let, context, decl, local, param_refs, workflow_step_schema)
from vela_definitions.roles import define_workflow_step

p = param_refs()
ctx = context()
deliveryStep = local("DeliveryStep")

print(define_workflow_step(
	"apply-component",
	helpers={
		# A step delivering the Application's own components.
		Let("DeliveryStep"): workflow_step_schema.with_({
			"category": "Application Delivery",
			"scope": "Application",
		}),
	},
	with_=[deliveryStep],
	description="Apply a specific component and its corresponding traits in application",
	params=decl({
		"component": string().describe("Specify the component name to apply"),
		"environment": string().describe("The project's environment to use, in place of a namespace").optional(),
		"cluster": string().describe("Specify the cluster").default(""),
		"namespace": string().describe("Specify the namespace").default(""),
	}),
	idempotent=True,
))
