// apply-once, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val ruleSelector = def("RuleSelector")

/** applyOnce publishes apply-once. */
fun applyOnce(): String = definePolicy(
	name = "apply-once",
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
	description = "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
	params = decl(obj(
		"enable" to t.bool().describe("Whether to enable apply-once for the whole application").default(false),
		"rules" to paramOf(listType(obj(
			Doc(optional("selector")) to usage("Specify how to select the targets of the rule"),
			optional("selector") to ruleSelector,
			Doc("strategy") to usage("Specify the strategy for configuring the resource level configuration drift behaviour"),
			"strategy" to obj(
				Doc(optional("affect")) to usage("When the strategy takes effect,e.g. onUpdate、onStateKeep"),
				optional("affect") to stringType,
				Doc("path") to usage("Specify the path of the resource that allow configuration drift"),
				"path" to listType(stringType),
			),
		))).describe("Specify the rules for configuring apply-once policy in resource level").optional(),
	)),
)
