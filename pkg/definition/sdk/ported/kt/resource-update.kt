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
			Doc(optional("componentNames")) to usage("Select resources by component names"),
			optional("componentNames") to listType(stringType),
			Doc(optional("componentTypes")) to usage("Select resources by component types"),
			optional("componentTypes") to listType(stringType),
			Doc(optional("oamTypes")) to usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
			optional("oamTypes") to listType(stringType),
			Doc(optional("traitTypes")) to usage("Select resources by trait types"),
			optional("traitTypes") to listType(stringType),
			Doc(optional("resourceTypes")) to usage("Select resources by resource types (like Deployment)"),
			optional("resourceTypes") to listType(stringType),
			Doc(optional("resourceNames")) to usage("Select resources by their names"),
			optional("resourceNames") to listType(stringType),
		),
	),
	description = "Configure the update strategy for selected resources.",
	params = decl(obj(
		"rules" to paramOf(listType(obj(
			Doc("selector") to usage("Specify how to select the targets of the rule"),
			"selector" to ruleSelector,
			Doc("strategy") to usage("The update strategy for the target resources"),
			"strategy" to obj(
				Doc("op") to usage("Specify the op for updating target resources"),
				"op" to oneOf("replace").default("patch"),
				Doc(optional("recreateFields")) to usage("Specify which fields would trigger recreation when updated"),
				optional("recreateFields") to listType(stringType),
			),
		))).describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
	)),
)
