"""apply-terraform-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, local, ne, not_, or_, param_refs, raw_param, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import BuiltinFail, BuiltinFailParams, KubeApply, KubeApplyParams

p = param_refs()
ctx = context()
namespacedRef = def_("NamespacedRef")
apply = local("apply")

print(define_workflow_step(
	"apply-terraform-config",
	imports=["vela/builtin", "vela/kube"],
	helpers={
		# #NamespacedRef names an object, in the step's namespace unless given.
		namespacedRef: {
			"name": string_type,
			"namespace": string_type.default(ctx.namespace),
		},
	},
	description="Apply terraform configuration in the step",
	alias="",
	attributes={},
	category="Terraform",
	params=decl({
		"source": cue_type(r'''close({
	// +usage=directly specify the hcl of the terraform configuration
	hcl: string
}) | close({
	// +usage=specify the remote url of the terraform configuration
	remote: *"https://github.com/kubevela-contrib/terraform-modules.git" | string
	// +usage=specify the path of the terraform configuration
	path?: string
})''').describe("specify the source of the terraform configuration"),
		"deleteResource": boolean().describe("whether to delete resource").default(True),
		"variable": cue_type("{...}").describe("the variable in the configuration"),
		"writeConnectionSecretToRef": cue_type("#NamespacedRef").describe("this specifies the namespace and name of a secret to which any connection details for this managed resource should be written.").optional(),
		"providerRef": cue_type("#NamespacedRef").describe("providerRef specifies the reference to Provider").optional(),
		"region": string().describe("region is cloud provider's region. It will override the region in the region field of providerRef").optional(),
		"jobEnv": cue_type("{...}").describe("the envs for job").optional(),
		"forceDelete": boolean().describe("forceDelete will force delete Configuration no matter which state it is or whether it has provisioned some resources").default(False),
	}),
	run={
		If(and_(not_(p.source.hcl.is_set()), not_(p.source.remote.is_set()))): {
			"validateParams": call(BuiltinFail, BuiltinFailParams(
				message="source is required: set source.hcl, or source.remote with an optional source.path",
			)),
		},
		"apply": call(KubeApply, KubeApplyParams(
			value={
				"apiVersion": "terraform.core.oam.dev/v1beta2",
				"kind": "Configuration",
				"metadata": {
					"name": cue("\"\\(context.name)-\\(context.stepName)\""),
					"namespace": ctx.namespace,
				},
				"spec": cue(r'''{
	deleteResource: params.deleteResource.value
	variable:       params.variable.value
	forceDelete:    params.forceDelete.value
	for f in ["path", "remote", "hcl"] if params.source.value[f] != _|_ {
		(f): params.source.value[f]
	}
	for f in ["providerRef", "jobEnv", "writeConnectionSecretToRef", "region"] if params[f].value != _|_ {
		(f): params[f].value
	}
}'''),
			},
		)),
		"check": all_of(cue("builtin.#ConditionalWait"), {
			Clause("if apply.$returns.value.status != _|_ if apply.$returns.value.status.apply != _|_"): {
				"$params": {
					"continue": eq(apply["$returns"].value.status.apply.state, "Available"),
				},
			},
		}),
	},
))
