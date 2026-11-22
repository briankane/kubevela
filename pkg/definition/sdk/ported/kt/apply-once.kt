// apply-once, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** applyOnce publishes apply-once. */
fun applyOnce(): String = define(
	kind = "policy",
	name = "apply-once",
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
		"description" to "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
		"params" to decl(obj(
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
	),
)
