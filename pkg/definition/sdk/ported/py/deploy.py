"""deploy, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     local, ne, not_, or_, param_refs, raw_param, workflow_step_schema)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import BuiltinSuspend, BuiltinSuspendParams, MulticlusterDeploy, MulticlusterDeployParams

p = param_refs()
ctx = context()
deliveryStep = local("DeliveryStep")

print(define_workflow_step(
	"deploy",
	imports=["vela/builtin", "vela/multicluster"],
	helpers={
		# A step delivering the Application's own components.
		Let("DeliveryStep"): all_of(workflow_step_schema, {
			"category": "Application Delivery",
			"scope": "Application",
		}),
	},
	with_=[deliveryStep],
	description="A powerful and unified deploy step for components multi-cluster delivery with policies.",
	params=decl({
		"auto": boolean().describe("If set to false, the workflow will suspend automatically before this step, default to be true.").default(True),
		"policies": list_of(string()).describe("Declare the policies that used for this deployment. If not specified, the components will be deployed to the hub cluster.").default(cue("[]")),
		"parallelism": integer().describe("Maximum number of concurrent delivered components.").default(5),
		"ignoreTerraformComponent": boolean().describe("If set false, this step will apply the components with the terraform workload.").default(True),
	}),
	run={
		If(eq(p.auto, False)): {
			"suspend": call(BuiltinSuspend, BuiltinSuspendParams(
				message=cue("\"Waiting approval to the deploy step \\\"\\(context.stepName)\\\"\""),
			)),
		},
		"deploy": call(MulticlusterDeploy, MulticlusterDeployParams(
			policies=p.policies,
			parallelism=p.parallelism,
			ignoreTerraformComponent=p.ignoreTerraformComponent,
		)),
	},
))
