// read-only, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val ruleSelector = def("RuleSelector")
private val selectorRule = def("SelectorRule")
private val selectorRules = local("SelectorRules")

/** readOnly publishes read-only. */
fun readOnly(): String = definePolicy(
	name = "read-only",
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
		// #SelectorRule is a rule that is only its selector.
		selectorRule to obj(
			"selector" to marked(ruleSelector).usage("Specify how to select the targets of the rule"),
		),
		// SelectorRules is a policy whose rules are only selectors.
		Let("SelectorRules") to policySchema.with(obj(
			"params" to obj(
				"rules" to obj(
					"type" to listType(selectorRule),
				),
			),
		)),
	),
	with = listOf(selectorRules),
	description = "Configure the resources to be read-only in the application (no update / state-keep).",
	params = decl(obj(
		"rules" to obj(
			"description" to "Specify the list of rules to control read only strategy at resource level.\nThe selected resource will be read-only to the current application. If the target resource does\nnot exist, error will be raised.",
		),
	)),
)
