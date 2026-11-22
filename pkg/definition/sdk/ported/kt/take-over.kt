// take-over, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** takeOver publishes take-over. */
fun takeOver(): String = define(
	kind = "policy",
	name = "take-over",
	helpers = obj(
		// #RuleSelector picks the resources a rule of the resource policies applies to.
		"#RuleSelector" to obj(
			Doc("componentNames?") to "+usage=Select resources by component names",
			"componentNames?" to cue("[...string]"),
			Doc("componentTypes?") to "+usage=Select resources by component types",
			"componentTypes?" to cue("[...string]"),
			Doc("oamTypes?") to "+usage=Select resources by oamTypes (COMPONENT or TRAIT)",
			"oamTypes?" to cue("[...string]"),
			Doc("traitTypes?") to "+usage=Select resources by trait types",
			"traitTypes?" to cue("[...string]"),
			Doc("resourceTypes?") to "+usage=Select resources by resource types (like Deployment)",
			"resourceTypes?" to cue("[...string]"),
			Doc("resourceNames?") to "+usage=Select resources by their names",
			"resourceNames?" to cue("[...string]"),
		),
		// #SelectorRule is a rule that is only its selector.
		"#SelectorRule" to obj(
			Doc("selector") to "+usage=Specify how to select the targets of the rule",
			"selector" to cue("#RuleSelector"),
		),
		// SelectorRules is a policy whose rules are only selectors.
		Let("SelectorRules") to all(cue("definition.#Policy"), obj(
			"params" to obj(
				"rules" to obj(
					"type" to cue("[...#SelectorRule]"),
				),
			),
		)),
	),
	spec = all(cue("SelectorRules"), obj(
		"description" to "Configure the resources to be able to take over when it belongs to no application.",
		"params" to decl(obj(
			"rules" to rawParam("""{
	description: "Specify the list of rules to control take over strategy at resource level.\nThe selected resource will be able to be taken over by the current application when the resource belongs to no\none."
}"""),
		)),
	)),
)
