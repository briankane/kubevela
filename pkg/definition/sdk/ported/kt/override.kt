// override, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** override publishes override. */
fun override(): String = define(
	kind = "policy",
	name = "override",
	helpers = obj(
		"#PatchParams" to obj(
			Doc("name?") to "+usage=Specify the name of the patch component, if empty, all components will be merged",
			"name?" to cue("string"),
			Doc("type?") to "+usage=Specify the type of the patch component.",
			"type?" to cue("string"),
			Doc("properties?") to "+usage=Specify the properties to override.",
			"properties?" to cue("{...}"),
			Doc("traits?") to "+usage=Specify the traits to override.",
			"traits?" to cue("""[...{
	// +usage=Specify the type of the trait to be patched.
	type: string
	// +usage=Specify the properties to override.
	properties?: {...}
	// +usage=Specify if the trait should be remove, default false
	disable: *false | bool
}]"""),
		),
	),
	spec = obj(
		"description" to "Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
		"params" to decl(obj(
			"components" to t.cue("[...#PatchParams]").describe("Specify the overridden component configuration."),
			"selector" to t.list(t.string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
		)),
	),
)
