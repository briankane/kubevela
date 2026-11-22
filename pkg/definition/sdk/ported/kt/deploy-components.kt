// deploy-components, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val deliveryStep = local("DeliveryStep")
private val loadedNames = hidden("loadedNames")
private val missingComponents = hidden("missingComponents")
private val comp = local("comp")
private val components = local("components")
private val entry = local("entry")
private val name = local("name")
private val p_ = local("p")
private val placements = local("placements")

/** deployComponents publishes deploy-components. */
fun deployComponents(): String = defineWorkflowStep(
	name = "deploy-components",
	imports = listOf("vela/builtin", "vela/multicluster", "vela/oam"),
	helpers = obj(
		// A step delivering the Application's own components.
		Let("DeliveryStep") to all(workflowStepSchema, obj(
			"category" to "Application Delivery",
			"scope" to "Application",
		)),
	),
	with = listOf(deliveryStep),
	description = "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.",
	params = decl(obj(
		"components" to paramOf(listType(obj(
			Doc("name") to usage("the name of the component in the application to apply"),
			"name" to stringType,
			Doc("policies") to usage("names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)"),
			"policies" to listType(stringType),
		))).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
	)),
	run = obj(
		"components" to OamLoadComponets,
		// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
		loadedNames to arr(
			each(For("name, _", components["\$returns"]["value"]), name),
		),
		missingComponents to arr(
			each(clauses(For("entry", p("components")), If(cue("!list.Contains(_loadedNames, entry.name)"))), entry["name"]),
		),
		If(gt(len(missingComponents), 0)) to obj(
			"validateComponents" to call(BuiltinFail, BuiltinFailParams(
				message = As<String>(fmt("component(s) not found in application: {}", strings.join(missingComponents, ", "))),
			)),
		),
		If(eq(len(missingComponents), 0)) to obj(
			"deploy" to obj(
				For("name, comp", components["\$returns"]["value"]) to obj(
					clauses(For("entry", p("components")), If(eq(entry["name"], name))) to obj(
						key(fmt("{}", name)) to obj(
							"placements" to call(MulticlusterGetPlacementsFromTopologyPolicies, MulticlusterGetPlacementsFromTopologyPoliciesParams(
								policies = entry["policies"],
							)),
							"apply" to obj(
								For("p", placements["\$returns"]["placements"]) to obj(
									key(fmt("{}-{}", p_["cluster"], p_["namespace"])) to call(OamApplyComponent, OamApplyComponentParams(
										value = comp,
										cluster = p_["cluster"],
										namespace = p_["namespace"],
									)),
								),
							),
						),
					),
				),
			),
		),
	),
)
