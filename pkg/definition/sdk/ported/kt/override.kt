// override, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val patchParams = def("PatchParams")

/** override publishes override. */
fun override(): String = definePolicy(
	name = "override",
	helpers = obj(
		patchParams to obj(
			Doc(optional("name")) to usage("Specify the name of the patch component, if empty, all components will be merged"),
			optional("name") to stringType,
			Doc(optional("type")) to usage("Specify the type of the patch component."),
			optional("type") to stringType,
			Doc(optional("properties")) to usage("Specify the properties to override."),
			optional("properties") to objectType,
			Doc(optional("traits")) to usage("Specify the traits to override."),
			optional("traits") to listType(obj(
				Doc("type") to usage("Specify the type of the trait to be patched."),
				"type" to stringType,
				Doc(optional("properties")) to usage("Specify the properties to override."),
				optional("properties") to objectType,
				Doc("disable") to usage("Specify if the trait should be remove, default false"),
				"disable" to boolType.default(false),
			)),
		),
	),
	description = "Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
	params = decl(obj(
		"components" to paramOf(listType(patchParams)).describe("Specify the overridden component configuration."),
		"selector" to t.list(t.string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
	)),
)
