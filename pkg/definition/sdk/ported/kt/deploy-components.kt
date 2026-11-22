// deploy-components, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val deliveryStep = local("DeliveryStep")
private val loadedNames = hidden("loadedNames")
private val missingComponents = hidden("missingComponents")
private val components = OamLoadComponets.result("components")
private val placements = MulticlusterGetPlacementsFromTopologyPolicies.result("placements")

/** deployComponents publishes deploy-components. */
fun deployComponents(): String = defineWorkflowStep(
	name = "deploy-components",
	imports = listOf("vela/builtin", "vela/multicluster", "vela/oam"),
	helpers = obj(
		// A step delivering the Application's own components.
		Let("DeliveryStep") to workflowStepSchema.with(obj(
			"category" to "Application Delivery",
			"scope" to "Application",
		)),
	),
	with = listOf(deliveryStep),
	description = "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.",
	params = decl(obj(
		"components" to paramOf(listType(obj(
			"name" to marked(stringType).usage("the name of the component in the application to apply"),
			"policies" to marked(listType(stringType)).usage("names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)"),
		))).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
	)),
	run = obj(
		"components" to OamLoadComponets,
		// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
		loadedNames to listForKV(components.returns().value, { name, _ -> name }),
		missingComponents to listFor(p("components"), { entry -> onlyIf(not(list.contains(loadedNames, entry["name"])), entry["name"]) }),
		If(gt(len(missingComponents), 0)) to obj(
			"validateComponents" to call(BuiltinFail, BuiltinFailParams(
				message = As<String>(fmt("component(s) not found in application: {}", strings.join(missingComponents, ", "))),
			)),
		),
		If(eq(len(missingComponents), 0)) to obj(
			"deploy" to obj(
				spread(objForKV(components.returns().value, { name, comp -> obj(
						spread(objFor(p("components"), { entry -> onlyIf(eq(entry["name"], name), obj(
								key(fmt("{}", name)) to obj(
									"placements" to call(MulticlusterGetPlacementsFromTopologyPolicies, MulticlusterGetPlacementsFromTopologyPoliciesParams(
										policies = entry["policies"],
									)),
									"apply" to obj(
										spread(objFor(placements.returns().placements, { p_ -> obj(
												key(fmt("{}-{}", p_["cluster"], p_["namespace"])) to call(OamApplyComponent, OamApplyComponentParams(
													value = comp,
													cluster = p_["cluster"],
													namespace = p_["namespace"],
												)),
											) })),
									),
								),
							)) })),
					) })),
			),
		),
	),
)
