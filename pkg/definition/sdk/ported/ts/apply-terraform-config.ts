// apply-terraform-config, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, closed, context, cue, decl, def, Doc, each, eq, For, If, Let, local, ne, not, objectType, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { builtin, kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const namespacedRef = def("NamespacedRef");
const apply = local("apply");

console.log(defineWorkflowStep({
	name: "apply-terraform-config",
	imports: ["vela/builtin", "vela/kube"],
	helpers: {
		// #NamespacedRef names an object, in the step's namespace unless given.
		[namespacedRef]: {
			name: stringType,
			namespace: stringType.default(ctx.namespace),
		},
	},
	description: "Apply terraform configuration in the step",
	alias: "",
	attributes: {},
	category: "Terraform",
	params: decl({
		"source": paramOf(oneOf(closed({
	[Doc("hcl")]: usage("directly specify the hcl of the terraform configuration"),
	hcl: stringType,
}), closed({
	[Doc("remote")]: usage("specify the remote url of the terraform configuration"),
	remote: stringType.default("https://github.com/kubevela-contrib/terraform-modules.git"),
	[Doc(optional("path"))]: usage("specify the path of the terraform configuration"),
	[optional("path")]: stringType,
}))).describe("specify the source of the terraform configuration"),
		"deleteResource": t.bool().describe("whether to delete resource").default(true),
		"variable": paramOf(objectType).describe("the variable in the configuration"),
		"writeConnectionSecretToRef": paramOf(namespacedRef).describe("this specifies the namespace and name of a secret to which any connection details for this managed resource should be written.").optional(),
		"providerRef": paramOf(namespacedRef).describe("providerRef specifies the reference to Provider").optional(),
		"region": t.string().describe("region is cloud provider's region. It will override the region in the region field of providerRef").optional(),
		"jobEnv": paramOf(objectType).describe("the envs for job").optional(),
		"forceDelete": t.bool().describe("forceDelete will force delete Configuration no matter which state it is or whether it has provisioned some resources").default(false),
	}),
	run: {
		[If(and(not(p.source.hcl.isSet()), not(p.source.remote.isSet())))]: {
			validateParams: call(builtin.Fail, {
				message: "source is required: set source.hcl, or source.remote with an optional source.path",
			}),
		},
		apply: call(kube.Apply, {
			value: {
				apiVersion: "terraform.core.oam.dev/v1beta2",
				kind: "Configuration",
				metadata: {
					name: cue("\"\\(context.name)-\\(context.stepName)\""),
					namespace: ctx.namespace,
				},
				spec: cue(String.raw`{
	deleteResource: params.deleteResource.value
	variable:       params.variable.value
	forceDelete:    params.forceDelete.value
	for f in ["path", "remote", "hcl"] if params.source.value[f] != _|_ {
		(f): params.source.value[f]
	}
	for f in ["providerRef", "jobEnv", "writeConnectionSecretToRef", "region"] if params[f].value != _|_ {
		(f): params[f].value
	}
}`),
			},
		}),
		check: all(cue("builtin.#ConditionalWait"), {
			[Clause("if apply.$returns.value.status != _|_ if apply.$returns.value.status.apply != _|_")]: {
				$params: {
					continue: eq(apply.$returns.value.status.apply.state, "Available"),
				},
			},
		}),
	},
}));
