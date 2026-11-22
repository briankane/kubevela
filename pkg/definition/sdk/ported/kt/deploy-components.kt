// deploy-components, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** deployComponents publishes deploy-components. */
fun deployComponents(): String = define(
	kind = "workflow-step",
	name = "deploy-components",
	imports = listOf("list", "strings", "vela/builtin", "vela/multicluster", "vela/oam"),
	helpers = obj(
		// A step delivering the Application's own components.
		Let("DeliveryStep") to all(cue("definition.#WorkflowStep"), obj(
			"category" to "Application Delivery",
			"scope" to "Application",
		)),
	),
	spec = all(cue("DeliveryStep"), obj(
		"description" to "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.",
		"params" to decl(obj(
			"components" to t.cue("""[...{
	// +usage=the name of the component in the application to apply
	name: string
	// +usage=names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)
	policies: [...string]
}]""").describe("Per-component mapping of which topology policies determine its target cluster(s)"),
		)),
		"run" to obj(
			"components" to cue("oam.#LoadComponets"),
			// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
			"_loadedNames" to cue("[for name, _ in components.\$returns.value {name}]"),
			"_missingComponents" to cue("[for entry in params.components.value if !list.Contains(_loadedNames, entry.name) {entry.name}]"),
			If(cue("len(_missingComponents) > 0")) to obj(
				"validateComponents" to call(BuiltinFail, BuiltinFailParams(
					message = cue("\"component(s) not found in application: \\(strings.Join(_missingComponents, \", \"))\""),
				)),
			),
			If(eq(cue("len(_missingComponents)"), 0)) to obj(
				"deploy" to cue("{\n\t// \"comp\", not \"value\": \"value\" would shadow the \$params.value field below.\n\tfor name, comp in components.\$returns.value {\n\t\tfor entry in params.components.value if entry.name == name {\n\t\t\t\"\\(name)\": {\n\t\t\t\tplacements: multicluster.#GetPlacementsFromTopologyPolicies & {\n\t\t\t\t\t\$params: policies: entry.policies\n\t\t\t\t}\n\t\t\t\tapply: {\n\t\t\t\t\tfor p in placements.\$returns.placements {\n\t\t\t\t\t\t\"\\(p.cluster)-\\(p.namespace)\": oam.#ApplyComponent & {\n\t\t\t\t\t\t\t\$params: {\n\t\t\t\t\t\t\t\tvalue:     comp\n\t\t\t\t\t\t\t\tcluster:   p.cluster\n\t\t\t\t\t\t\t\tnamespace: p.namespace\n\t\t\t\t\t\t\t}\n\t\t\t\t\t\t}\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n}"),
			),
		),
	)),
)
