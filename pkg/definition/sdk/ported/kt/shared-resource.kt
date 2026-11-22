// shared-resource, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** sharedResource publishes shared-resource. */
fun sharedResource(): String = definePolicy(
	name = "shared-resource",
	helpers = obj(
		// #RuleSelector picks the resources a rule of the resource policies applies to.
		"#RuleSelector" to obj(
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
		// #SelectorRule is a rule that is only its selector.
		"#SelectorRule" to obj(
			Doc("selector") to usage("Specify how to select the targets of the rule"),
			"selector" to cue("#RuleSelector"),
		),
		// SelectorRules is a policy whose rules are only selectors.
		Let("SelectorRules") to all(policySchema, obj(
			"params" to obj(
				"rules" to obj(
					"type" to cue("[...#SelectorRule]"),
				),
			),
		)),
	),
	with = listOf(cue("SelectorRules")),
	description = "Configure the resources to be sharable across applications.",
	params = decl(obj(
		"rules" to rawParam("""{
	description: "Specify the list of rules to control shared-resource strategy at resource level.\nThe selected resource will be sharable across applications. (That means multiple applications\ncan all read it without conflict, but only the first one can write it)"
}"""),
	)),
)
