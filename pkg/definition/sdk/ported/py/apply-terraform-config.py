"""apply-terraform-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, at, call, clauses, closed, context,
                                     cue, decl, def_, each, eq, field, key, local, ne, not_, object_type, one_of,
                                     optional, or_, param_of, param_refs, raw_param, string_type, usage)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import BuiltinConditionalWait, BuiltinFail, BuiltinFailParams, KubeApply, KubeApplyParams

p = param_refs()
ctx = context()
namespacedRef = def_("NamespacedRef")
apply = local("apply")
f = local("f")
params = local("params")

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
		"source": param_of(one_of(closed({
	Doc("hcl"): usage("directly specify the hcl of the terraform configuration"),
	"hcl": string_type,
}), closed({
	Doc("remote"): usage("specify the remote url of the terraform configuration"),
	"remote": string_type.default("https://github.com/kubevela-contrib/terraform-modules.git"),
	Doc(optional("path")): usage("specify the path of the terraform configuration"),
	optional("path"): string_type,
}))).describe("specify the source of the terraform configuration"),
		"deleteResource": boolean().describe("whether to delete resource").default(True),
		"variable": param_of(object_type).describe("the variable in the configuration"),
		"writeConnectionSecretToRef": param_of(namespacedRef).describe("this specifies the namespace and name of a secret to which any connection details for this managed resource should be written.").optional(),
		"providerRef": param_of(namespacedRef).describe("providerRef specifies the reference to Provider").optional(),
		"region": string().describe("region is cloud provider's region. It will override the region in the region field of providerRef").optional(),
		"jobEnv": param_of(object_type).describe("the envs for job").optional(),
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
					"name": fmt("{}-{}", ctx.name, ctx.stepName),
					"namespace": ctx.namespace,
				},
				"spec": {
					"deleteResource": p.deleteResource,
					"variable": p.variable,
					"forceDelete": p.forceDelete,
					clauses(For("f", [
						"path",
						"remote",
						"hcl",
					]), If(at(p.source, f).is_set())): {
						key(f): at(p.source, f),
					},
					clauses(For("f", [
						"providerRef",
						"jobEnv",
						"writeConnectionSecretToRef",
						"region",
					]), If(field(at(params, f), "value").is_set())): {
						key(f): field(at(params, f), "value"),
					},
				},
			},
		)),
		"check": all_of(BuiltinConditionalWait, {
			clauses(If(apply["$returns"].value.status.is_set()), If(apply["$returns"].value.status.apply.is_set())): {
				"$params": {
					"continue": eq(apply["$returns"].value.status.apply.state, "Available"),
				},
			},
		}),
	},
))
