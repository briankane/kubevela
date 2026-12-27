"""deploy-components, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (If, Let, call, context, decl, eq, gt, hidden, key, len_, list_for, list_for_kv,
                                     list_type, local, marked, not_, obj_for, obj_for_kv, only_if, param_of, param_refs,
                                     spread, string_type, workflow_step_schema)
from vela_definitions.roles import define_workflow_step
from vela_definitions.stdlib import list_, strings
from vela_definitions.providers import BuiltinFail, BuiltinFailParams, MulticlusterGetPlacementsFromTopologyPolicies, MulticlusterGetPlacementsFromTopologyPoliciesParams, OamApplyComponent, OamApplyComponentParams, OamLoadComponets

p = param_refs()
ctx = context()
deliveryStep = local("DeliveryStep")
loadedNames = hidden("loadedNames")
missingComponents = hidden("missingComponents")
components = OamLoadComponets.result("components")
placements = MulticlusterGetPlacementsFromTopologyPolicies.result("placements")

print(define_workflow_step(
	"deploy-components",
	imports=["vela/builtin", "vela/multicluster", "vela/oam"],
	helpers={
		# A step delivering the Application's own components.
		Let("DeliveryStep"): workflow_step_schema.with_({
			"category": "Application Delivery",
			"scope": "Application",
		}),
	},
	with_=[deliveryStep],
	description="Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.",
	params=decl({
		"components": param_of(list_type({
	"name": marked(string_type).usage("the name of the component in the application to apply"),
	"policies": marked(list_type(string_type)).usage("names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)"),
})).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
	}),
	idempotent=True,
	run={
		"components": OamLoadComponets,
		# Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
		loadedNames: list_for_kv(components.returns().value, lambda key_, item: key_),
		missingComponents: list_for(p.components, lambda component: only_if(not_(list_.contains(loadedNames, component.name)), component.name)),
		If(gt(len_(missingComponents), 0)): {
			"validateComponents": call(BuiltinFail, BuiltinFailParams(
				message=fmt("component(s) not found in application: {}", strings.join(missingComponents, ", ")),
			)),
		},
		If(eq(len_(missingComponents), 0)): {
			"deploy": {
				**spread(obj_for_kv(components.returns().value, lambda key_, item: {
						**spread(obj_for(p.components, lambda component: only_if(eq(component.name, key_), {
								key(fmt("{}", key_)): {
									"placements": call(MulticlusterGetPlacementsFromTopologyPolicies, MulticlusterGetPlacementsFromTopologyPoliciesParams(
										policies=component.policies,
									)),
									"apply": {
										**spread(obj_for(placements.returns().placements, lambda placement: {
												key(fmt("{}-{}", placement.cluster, placement.namespace)): call(OamApplyComponent, OamApplyComponentParams(
													cluster=placement.cluster,
													namespace=placement.namespace,
													value=item,
												)),
											})),
									},
								},
							}))),
					})),
			},
		},
	},
))
