"""deploy-components, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, clauses, context, cue, decl,
                                     each, eq, gt, hidden, key, len_, list_type, local, ne, not_, or_, param_of,
                                     param_refs, raw_param, string_type, usage, workflow_step_schema)
from vela_definitions.roles import define_workflow_step
from vela_definitions.stdlib import list_, strings
from vela_definitions.providers import BuiltinFail, BuiltinFailParams, MulticlusterGetPlacementsFromTopologyPolicies, MulticlusterGetPlacementsFromTopologyPoliciesParams, OamApplyComponent, OamApplyComponentParams, OamLoadComponets

p = param_refs()
ctx = context()
deliveryStep = local("DeliveryStep")
loadedNames = hidden("loadedNames")
missingComponents = hidden("missingComponents")
comp = local("comp")
components = local("components")
entry = local("entry")
name = local("name")
p_ = local("p")
placements = local("placements")

print(define_workflow_step(
	"deploy-components",
	imports=["vela/builtin", "vela/multicluster", "vela/oam"],
	helpers={
		# A step delivering the Application's own components.
		Let("DeliveryStep"): all_of(workflow_step_schema, {
			"category": "Application Delivery",
			"scope": "Application",
		}),
	},
	with_=[deliveryStep],
	description="Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.",
	params=decl({
		"components": param_of(list_type({
	Doc("name"): usage("the name of the component in the application to apply"),
	"name": string_type,
	Doc("policies"): usage("names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)"),
	"policies": list_type(string_type),
})).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
	}),
	run={
		"components": OamLoadComponets,
		# Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
		loadedNames: [
			each(For("name, _", components["$returns"].value), name),
		],
		missingComponents: [
			each(clauses(For("entry", p.components), If(not_(list_.contains(loadedNames, entry.name)))), entry.name),
		],
		If(gt(len_(missingComponents), 0)): {
			"validateComponents": call(BuiltinFail, BuiltinFailParams(
				message=fmt("component(s) not found in application: {}", strings.join(missingComponents, ", ")),
			)),
		},
		If(eq(len_(missingComponents), 0)): {
			"deploy": {
				For("name, comp", components["$returns"].value): {
					clauses(For("entry", p.components), If(eq(entry.name, name))): {
						key(fmt("{}", name)): {
							"placements": call(MulticlusterGetPlacementsFromTopologyPolicies, MulticlusterGetPlacementsFromTopologyPoliciesParams(
								policies=entry.policies,
							)),
							"apply": {
								For("p", placements["$returns"].placements): {
									key(fmt("{}-{}", p_.cluster, p_.namespace)): call(OamApplyComponent, OamApplyComponentParams(
										value=comp,
										cluster=p_.cluster,
										namespace=p_.namespace,
									)),
								},
							},
						},
					},
				},
			},
		},
	},
))
