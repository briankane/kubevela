// override, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val patchParams = def("PatchParams")

/** override publishes override. */
fun override(): String = definePolicy(
	name = "override",
	helpers = obj(
		patchParams to obj(
			optional("name") to marked(stringType).usage("Specify the name of the patch component, if empty, all components will be merged"),
			optional("type") to marked(stringType).usage("Specify the type of the patch component."),
			optional("properties") to marked(objectType).usage("Specify the properties to override."),
			optional("traits") to marked(listType(obj(
				"type" to marked(stringType).usage("Specify the type of the trait to be patched."),
				optional("properties") to marked(objectType).usage("Specify the properties to override."),
				"disable" to marked(boolType.default(false)).usage("Specify if the trait should be remove, default false"),
			))).usage("Specify the traits to override."),
		),
	),
	description = "Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
	params = decl(obj(
		"components" to paramOf(listType(patchParams)).describe("Specify the overridden component configuration."),
		"selector" to t.list(t.string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
	)),
)
