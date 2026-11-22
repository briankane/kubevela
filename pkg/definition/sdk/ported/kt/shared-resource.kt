// shared-resource, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** sharedResource publishes shared-resource. */
fun sharedResource(): String = define(
	kind = "policy",
	name = "shared-resource",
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
		"description" to "Configure the resources to be sharable across applications.",
		"params" to decl(obj(
			"rules" to rawParam("""{
	description: "Specify the list of rules to control shared-resource strategy at resource level.\nThe selected resource will be sharable across applications. (That means multiple applications\ncan all read it without conflict, but only the first one can write it)"
}"""),
		)),
	)),
)
