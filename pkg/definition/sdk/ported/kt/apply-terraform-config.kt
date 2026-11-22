// apply-terraform-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val namespacedRef = def("NamespacedRef")
private val apply = local("apply")
private val params = local("params")

/** applyTerraformConfig publishes apply-terraform-config. */
fun applyTerraformConfig(): String = defineWorkflowStep(
	name = "apply-terraform-config",
	imports = listOf("vela/builtin", "vela/kube"),
	helpers = obj(
		// #NamespacedRef names an object, in the step's namespace unless given.
		namespacedRef to obj(
			"name" to stringType,
			"namespace" to stringType.default(ctx["namespace"]),
		),
	),
	description = "Apply terraform configuration in the step",
	alias = "",
	attributes = obj(),
	category = "Terraform",
	params = decl(obj(
		"source" to paramOf(oneOf(closed(obj(
			Doc("hcl") to usage("directly specify the hcl of the terraform configuration"),
			"hcl" to stringType,
		)), closed(obj(
			Doc("remote") to usage("specify the remote url of the terraform configuration"),
			"remote" to stringType.default("https://github.com/kubevela-contrib/terraform-modules.git"),
			Doc(optional("path")) to usage("specify the path of the terraform configuration"),
			optional("path") to stringType,
		)))).describe("specify the source of the terraform configuration"),
		"deleteResource" to t.bool().describe("whether to delete resource").default(true),
		"variable" to paramOf(objectType).describe("the variable in the configuration"),
		"writeConnectionSecretToRef" to paramOf(namespacedRef).describe("this specifies the namespace and name of a secret to which any connection details for this managed resource should be written.").optional(),
		"providerRef" to paramOf(namespacedRef).describe("providerRef specifies the reference to Provider").optional(),
		"region" to t.string().describe("region is cloud provider's region. It will override the region in the region field of providerRef").optional(),
		"jobEnv" to paramOf(objectType).describe("the envs for job").optional(),
		"forceDelete" to t.bool().describe("forceDelete will force delete Configuration no matter which state it is or whether it has provisioned some resources").default(false),
	)),
	run = obj(
		If(and(not(p("source")["hcl"].isSet()), not(p("source")["remote"].isSet()))) to obj(
			"validateParams" to call(BuiltinFail, BuiltinFailParams(
				message = v<String>("source is required: set source.hcl, or source.remote with an optional source.path"),
			)),
		),
		"apply" to call(KubeApply, KubeApplyParams(
			value = As<Map<String, Val<Any?>>>(obj(
				"apiVersion" to "terraform.core.oam.dev/v1beta2",
				"kind" to "Configuration",
				"metadata" to obj(
					"name" to fmt("{}-{}", ctx["name"], ctx["stepName"]),
					"namespace" to ctx["namespace"],
				),
				"spec" to obj(
					"deleteResource" to p("deleteResource"),
					"variable" to p("variable"),
					"forceDelete" to p("forceDelete"),
					embed() to objFor(arr(
						"path",
						"remote",
						"hcl",
					), { f -> onlyIf(at(p("source"), f).isSet(), obj(
							key(f) to at(p("source"), f),
						)) }),
					embed() to objFor(arr(
						"providerRef",
						"jobEnv",
						"writeConnectionSecretToRef",
						"region",
					), { f -> onlyIf(field(at(params, f), "value").isSet(), obj(
							key(f) to field(at(params, f), "value"),
						)) }),
				),
			)),
		)),
		"check" to all(BuiltinConditionalWait, obj(
			If(apply["\$returns"]["value"]["status"].isSet()) to obj(
				If(apply["\$returns"]["value"]["status"]["apply"].isSet()) to obj(
					"\$params" to obj(
						"continue" to eq(apply["\$returns"]["value"]["status"]["apply"]["state"], "Available"),
					),
				),
			),
		)),
	),
)
