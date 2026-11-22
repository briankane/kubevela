// apply-once, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** applyOnce publishes apply-once. */
fun applyOnce(): String = definePolicy(
	name = "apply-once",
	helpers = obj(
		// #RuleSelector picks the resources a rule of the resource policies applies to.
		"#RuleSelector" to obj(
			Doc("componentNames?") to "+usage=Select resources by component names",
			"componentNames?" to listType(stringType),
			Doc("componentTypes?") to "+usage=Select resources by component types",
			"componentTypes?" to listType(stringType),
			Doc("oamTypes?") to "+usage=Select resources by oamTypes (COMPONENT or TRAIT)",
			"oamTypes?" to listType(stringType),
			Doc("traitTypes?") to "+usage=Select resources by trait types",
			"traitTypes?" to listType(stringType),
			Doc("resourceTypes?") to "+usage=Select resources by resource types (like Deployment)",
			"resourceTypes?" to listType(stringType),
			Doc("resourceNames?") to "+usage=Select resources by their names",
			"resourceNames?" to listType(stringType),
		),
	),
	description = "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
	params = decl(obj(
		"enable" to t.bool().describe("Whether to enable apply-once for the whole application").default(false),
		"rules" to t.cue("""[...{
	// +usage=Specify how to select the targets of the rule
	selector?: #RuleSelector
	// +usage=Specify the strategy for configuring the resource level configuration drift behaviour
	strategy: {
		// +usage=When the strategy takes effect,e.g. onUpdate、onStateKeep
		affect?: string
		// +usage=Specify the path of the resource that allow configuration drift
		path: [...string]
	}
}]""").describe("Specify the rules for configuring apply-once policy in resource level").optional(),
	)),
)
