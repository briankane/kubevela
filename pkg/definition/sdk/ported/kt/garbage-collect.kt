// garbage-collect, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val ruleSelector = def("RuleSelector")

/** garbageCollect publishes garbage-collect. */
fun garbageCollect(): String = definePolicy(
	name = "garbage-collect",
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
	description = "Configure the garbage collect behaviour for the application.",
	params = decl(obj(
		"applicationRevisionLimit" to t.int().describe("If set, it will override the default revision limit number and customize this number for the current application").optional(),
		"keepLegacyResource" to t.bool().describe("If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually").default(false),
		"continueOnFailure" to t.bool().describe("If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds").default(false),
		"rules" to paramOf(listType(obj(
			Doc("selector") to usage("Specify how to select the targets of the rule"),
			"selector" to ruleSelector,
			Doc("strategy") to usage("Specify the strategy for target resource to recycle"),
			"strategy" to oneOf("onAppDelete", "never").default("onAppUpdate"),
			Doc(optional("propagation")) to usage("Specify the deletion propagation strategy for target resource to delete"),
			optional("propagation") to enumType("orphan", "cascading"),
		))).describe("Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used").optional(),
	)),
)
