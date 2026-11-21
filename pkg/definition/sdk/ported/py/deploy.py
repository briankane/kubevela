"""deploy, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"deploy",
	all_of(cue("DeliveryStep"), {
		"description": "A powerful and unified deploy step for components multi-cluster delivery with policies.",
		"params": decl({
			"auto": boolean().describe("If set to false, the workflow will suspend automatically before this step, default to be true.").default(True),
			"policies": list_of(string()).describe("Declare the policies that used for this deployment. If not specified, the components will be deployed to the hub cluster.").default(cue("[]")),
			"parallelism": integer().describe("Maximum number of concurrent delivered components.").default(5),
			"ignoreTerraformComponent": boolean().describe("If set false, this step will apply the components with the terraform workload.").default(True),
		}),
		"run": cue(r'''{
	if params.auto.value == false {
		suspend: builtin.#Suspend & {$params: message: "Waiting approval to the deploy step \"\(context.stepName)\""}
	}
	deploy: multicluster.#Deploy & {
		$params: {
			policies:                 params.policies.value
			parallelism:              params.parallelism.value
			ignoreTerraformComponent: params.ignoreTerraformComponent.value
		}
	}
}'''),
	}),
	imports=["vela/builtin", "vela/multicluster"],
	prelude=r'''// A step delivering the Application's own components.
let DeliveryStep = definition.#WorkflowStep & {
	category: "Application Delivery"
	scope:    "Application"
}
''',
))
