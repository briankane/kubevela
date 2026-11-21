// apply-terraform-config, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "apply-terraform-config",
	imports: ["vela/builtin", "vela/kube"],
	prelude: String.raw`// #NamespacedRef names an object, in the step's namespace unless given.
#NamespacedRef: {
	name:      string
	namespace: *context.namespace | string
}
`,
	spec: {
		description: "Apply terraform configuration in the step",
		alias: "",
		attributes: {},
		category: "Terraform",
		params: decl({
			"source": t.cue(String.raw`close({
	// +usage=directly specify the hcl of the terraform configuration
	hcl: string
}) | close({
	// +usage=specify the remote url of the terraform configuration
	remote: *"https://github.com/kubevela-contrib/terraform-modules.git" | string
	// +usage=specify the path of the terraform configuration
	path?: string
})`).describe("specify the source of the terraform configuration"),
			"deleteResource": t.bool().describe("whether to delete resource").default(true),
			"variable": t.cue("{...}").describe("the variable in the configuration"),
			"writeConnectionSecretToRef": t.cue("#NamespacedRef").describe("this specifies the namespace and name of a secret to which any connection details for this managed resource should be written.").optional(),
			"providerRef": t.cue("#NamespacedRef").describe("providerRef specifies the reference to Provider").optional(),
			"region": t.string().describe("region is cloud provider's region. It will override the region in the region field of providerRef").optional(),
			"jobEnv": t.cue("{...}").describe("the envs for job").optional(),
			"forceDelete": t.bool().describe("forceDelete will force delete Configuration no matter which state it is or whether it has provisioned some resources").default(false),
		}),
		run: cue(String.raw`{
	// source is required, but a missing one is unresolved rather than absent, so test both of its forms
	if params.source.value.hcl == _|_ && params.source.value.remote == _|_ {
		validateParams: builtin.#Fail & {
			$params: message: "source is required: set source.hcl, or source.remote with an optional source.path"
		}
	}
	apply: kube.#Apply & {
		$params: value: {
			apiVersion: "terraform.core.oam.dev/v1beta2"
			kind:       "Configuration"
			metadata: {
				name:      "\(context.name)-\(context.stepName)"
				namespace: context.namespace
			}
			spec: {
				deleteResource: params.deleteResource.value
				variable:       params.variable.value
				forceDelete:    params.forceDelete.value
				for f in ["path", "remote", "hcl"] if params.source.value[f] != _|_ {
					(f): params.source.value[f]
				}
				for f in ["providerRef", "jobEnv", "writeConnectionSecretToRef", "region"] if params[f].value != _|_ {
					(f): params[f].value
				}
			}
		}
	}
	check: builtin.#ConditionalWait & {
		if apply.$returns.value.status != _|_ if apply.$returns.value.status.apply != _|_ {
			$params: continue: apply.$returns.value.status.apply.state == "Available"
		}
	}
}`),
	},
}));
