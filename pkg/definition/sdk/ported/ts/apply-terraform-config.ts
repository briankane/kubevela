// apply-terraform-config, generated from its CUE by structured.GenerateSDK.
import { and, at, call, closed, context, decl, def, eq, field, fmt, If, key, local, marked, objectType, objFor, oneOf, onlyIf, optional, paramOf, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { builtin, kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const namespacedRef = def("NamespacedRef");
const apply = kube.Apply.result("apply");
const params = local("params");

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
	params: decl({
		"source": paramOf(oneOf(closed({
	hcl: marked(stringType).usage("directly specify the hcl of the terraform configuration"),
}), closed({
	remote: marked(stringType.default("https://github.com/kubevela-contrib/terraform-modules.git")).usage("specify the remote url of the terraform configuration"),
	[optional("path")]: marked(stringType).usage("specify the path of the terraform configuration"),
}))).describe("specify the source of the terraform configuration"),
		"deleteResource": t.bool().describe("whether to delete resource").default(true),
		"variable": paramOf(objectType).describe("the variable in the configuration"),
		"writeConnectionSecretToRef": paramOf(namespacedRef).describe("this specifies the namespace and name of a secret to which any connection details for this managed resource should be written.").optional(),
		"providerRef": paramOf(namespacedRef).describe("providerRef specifies the reference to Provider").optional(),
		"region": t.string().describe("region is cloud provider's region. It will override the region in the region field of providerRef").optional(),
		"jobEnv": paramOf(objectType).describe("the envs for job").optional(),
		"forceDelete": t.bool().describe("forceDelete will force delete Configuration no matter which state it is or whether it has provisioned some resources").default(false),
	}),
	attributes: {},
	category: "Terraform",
	idempotent: true,
	run: {
		[If(and(p.source.hcl.isUnset(), p.source.remote.isUnset()))]: {
			validateParams: call(builtin.Fail, {
				message: "source is required: set source.hcl, or source.remote with an optional source.path",
			}),
		},
		apply: call(kube.Apply, {
			value: {
				apiVersion: "terraform.core.oam.dev/v1beta2",
				kind: "Configuration",
				metadata: {
					name: fmt`${ctx.name}-${ctx.stepName}`,
					namespace: ctx.namespace,
				},
				spec: {
					deleteResource: p.deleteResource,
					variable: p.variable,
					forceDelete: p.forceDelete,
					...spread(objFor([
						"path",
						"remote",
						"hcl",
					], (item) => onlyIf(at(p.source, item).isSet(), {
							[key(item)]: at(p.source, item),
						}))),
					...spread(objFor([
						"providerRef",
						"jobEnv",
						"writeConnectionSecretToRef",
						"region",
					], (item) => onlyIf(field(at(params, item), "value").isSet(), {
							[key(item)]: field(at(params, item), "value"),
						}))),
				},
			},
		}),
		check: builtin.ConditionalWait.with({
			[If(apply.returns().value.get("status").isSet())]: {
				[If(apply.returns().value.get("status", "apply").isSet())]: {
					$params: {
						continue: eq(apply.returns().value.get("status", "apply", "state"), "Available"),
					},
				},
			},
		}),
	},
}));
