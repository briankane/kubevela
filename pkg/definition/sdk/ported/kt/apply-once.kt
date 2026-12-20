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
			optional("componentNames") to marked(listType(stringType)).usage("Select resources by component names"),
			optional("componentTypes") to marked(listType(stringType)).usage("Select resources by component types"),
			optional("oamTypes") to marked(listType(stringType)).usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
			optional("traitTypes") to marked(listType(stringType)).usage("Select resources by trait types"),
			optional("resourceTypes") to marked(listType(stringType)).usage("Select resources by resource types (like Deployment)"),
			optional("resourceNames") to marked(listType(stringType)).usage("Select resources by their names"),
		),
	),
	description = "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
	params = decl(obj(
		"enable" to t.bool().describe("Whether to enable apply-once for the whole application").default(false),
		"rules" to paramOf(listType(obj(
			optional("selector") to marked(ruleSelector).usage("Specify how to select the targets of the rule"),
			"strategy" to marked(obj(
				optional("affect") to marked(stringType).usage("When the strategy takes effect,e.g. onUpdate、onStateKeep"),
				"path" to marked(listType(stringType)).usage("Specify the path of the resource that allow configuration drift"),
			)).usage("Specify the strategy for configuring the resource level configuration drift behaviour"),
		))).describe("Specify the rules for configuring apply-once policy in resource level").optional(),
	)),
)
