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
	idempotent = true,
	run = obj(
		"components" to OamLoadComponets,
		// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
		loadedNames to listForKV(components.returns().value, { key_, item -> key_ }),
		missingComponents to listFor(p("components"), { component -> onlyIf(not(list.contains(loadedNames, component["name"])), component["name"]) }),
		If(gt(len(missingComponents), 0)) to obj(
			"validateComponents" to call(BuiltinFail, BuiltinFailParams(
				message = As<String>(fmt("component(s) not found in application: {}", strings.join(missingComponents, ", "))),
			)),
		),
		If(eq(len(missingComponents), 0)) to obj(
			"deploy" to obj(
				spread(objForKV(components.returns().value, { key_, item -> obj(
						spread(objFor(p("components"), { component -> onlyIf(eq(component["name"], key_), obj(
								key(fmt("{}", key_)) to obj(
									"placements" to call(MulticlusterGetPlacementsFromTopologyPolicies, MulticlusterGetPlacementsFromTopologyPoliciesParams(
										policies = component["policies"],
									)),
									"apply" to obj(
										spread(objFor(placements.returns().placements, { placement -> obj(
												key(fmt("{}-{}", placement["cluster"], placement["namespace"])) to call(OamApplyComponent, OamApplyComponentParams(
													cluster = placement["cluster"],
													namespace = placement["namespace"],
													value = item,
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
