"""apply-terraform-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, fmt, string
from vela_definitions.define import (If, and_, at, call, closed, context, decl, def_, eq, field, key, local, marked,
                                     obj_for, object_type, one_of, only_if, optional, param_of, param_refs, spread,
                                     string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import BuiltinConditionalWait, BuiltinFail, BuiltinFailParams, KubeApply, KubeApplyParams

p = param_refs()
ctx = context()
namespacedRef = def_("NamespacedRef")
apply = KubeApply.result("apply")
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
	params=decl({
		"source": param_of(one_of(closed({
	"hcl": marked(string_type).usage("directly specify the hcl of the terraform configuration"),
}), closed({
	"remote": marked(string_type.default("https://github.com/kubevela-contrib/terraform-modules.git")).usage("specify the remote url of the terraform configuration"),
	optional("path"): marked(string_type).usage("specify the path of the terraform configuration"),
}))).describe("specify the source of the terraform configuration"),
		"deleteResource": boolean().describe("whether to delete resource").default(True),
		"variable": param_of(object_type).describe("the variable in the configuration"),
		"writeConnectionSecretToRef": param_of(namespacedRef).describe("this specifies the namespace and name of a secret to which any connection details for this managed resource should be written.").optional(),
		"providerRef": param_of(namespacedRef).describe("providerRef specifies the reference to Provider").optional(),
		"region": string().describe("region is cloud provider's region. It will override the region in the region field of providerRef").optional(),
		"jobEnv": param_of(object_type).describe("the envs for job").optional(),
		"forceDelete": boolean().describe("forceDelete will force delete Configuration no matter which state it is or whether it has provisioned some resources").default(False),
	}),
	attributes={},
	category="Terraform",
	idempotent=True,
	run={
		If(and_(p.source.hcl.is_unset(), p.source.remote.is_unset())): {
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
					**spread(obj_for([
						"path",
						"remote",
						"hcl",
					], lambda item: only_if(at(p.source, item).is_set(), {
							key(item): at(p.source, item),
						}))),
					**spread(obj_for([
						"providerRef",
						"jobEnv",
						"writeConnectionSecretToRef",
						"region",
					], lambda item: only_if(field(at(params, item), "value").is_set(), {
							key(item): field(at(params, item), "value"),
						}))),
				},
			},
		)),
		"check": BuiltinConditionalWait.with_({
			If(apply.returns().value.get("status").is_set()): {
				If(apply.returns().value.get("status", "apply").is_set()): {
					"$params": {
						"continue": eq(apply.returns().value.get("status", "apply", "state"), "Available"),
					},
				},
			},
		}),
	},
))
