// resource-update, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** resourceUpdate publishes resource-update. */
fun resourceUpdate(): String = define(
	kind = "policy",
	name = "resource-update",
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
	),
	spec = obj(
		"description" to "Configure the update strategy for selected resources.",
		"params" to decl(obj(
			"rules" to t.cue("""[...{
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
	// +usage=The update strategy for the target resources
	strategy: {
		// +usage=Specify the op for updating target resources
		op: *"patch" | "replace"
		// +usage=Specify which fields would trigger recreation when updated
		recreateFields?: [...string]
	}
}]""").describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
		)),
	),
)
