"""apply-component, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"apply-component",
	all_of(cue("DeliveryStep"), {
		"description": "Apply a specific component and its corresponding traits in application",
		"params": decl({
			"component": string().describe("Specify the component name to apply"),
			"cluster": string().describe("Specify the cluster").default(""),
			"namespace": string().describe("Specify the namespace").default(""),
		}),
	}),
	helpers={
		# A step delivering the Application's own components.
		Let("DeliveryStep"): all_of(cue("definition.#WorkflowStep"), {
			"category": "Application Delivery",
			"scope": "Application",
		}),
	},
))
