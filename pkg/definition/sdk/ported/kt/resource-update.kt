// resource-update, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val ruleSelector = def("RuleSelector")

/** resourceUpdate publishes resource-update. */
fun resourceUpdate(): String = definePolicy(
	name = "resource-update",
	helpers = obj(
		// #RuleSelector picks the resources a rule of the resource policies applies to.
		ruleSelector to obj(
			optional("componentNames") to marked(listType(stringType)).usage("Select resources by component names"),
			optional("componentTypes") to marked(listType(stringType)).usage("Select resources by component types"),
			optional("oamTypes") to marked(listType(stringType)).usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
			optional("traitTypes") to marked(listType(stringType)).usage("Select resources by trait types"),
			optional("resourceTypes") to marked(listType(stringType)).usage("Select resources by resource types (like Deployment)"),
			optional("resourceNames") to marked(listType(stringType)).usage("Select resources by their names"),
		),
	),
	description = "Configure the update strategy for selected resources.",
	params = decl(obj(
		"rules" to paramOf(listType(obj(
			"selector" to marked(ruleSelector).usage("Specify how to select the targets of the rule"),
			"strategy" to marked(obj(
				"op" to marked(oneOf("replace").default("patch")).usage("Specify the op for updating target resources"),
				optional("recreateFields") to marked(listType(stringType)).usage("Specify which fields would trigger recreation when updated"),
			)).usage("The update strategy for the target resources"),
		))).describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
	)),
)
