"""deploy-components, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     gt, hidden, len_, list_type, local, ne, not_, or_, param_of, param_refs, raw_param,
                                     string_type, usage, workflow_step_schema)
from vela_definitions.roles import define_workflow_step
from vela_definitions.stdlib import strings
from vela_definitions.providers import BuiltinFail, BuiltinFailParams, OamLoadComponets

p = param_refs()
ctx = context()
deliveryStep = local("DeliveryStep")
loadedNames = hidden("loadedNames")
missingComponents = hidden("missingComponents")
components = local("components")
entry = local("entry")
name = local("name")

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
			each(Clause("for entry in params.components.value if !list.Contains(_loadedNames, entry.name)"), entry.name),
		],
		If(gt(len_(missingComponents), 0)): {
			"validateComponents": call(BuiltinFail, BuiltinFailParams(
				message=fmt("component(s) not found in application: {}", strings.join(missingComponents, ", ")),
			)),
		},
		If(eq(len_(missingComponents), 0)): {
			"deploy": cue(r'''{
	// "comp", not "value": "value" would shadow the $params.value field below.
	for name, comp in components.$returns.value {
		for entry in params.components.value if entry.name == name {
			"\(name)": {
				placements: multicluster.#GetPlacementsFromTopologyPolicies & {
					$params: policies: entry.policies
				}
				apply: {
					for p in placements.$returns.placements {
						"\(p.cluster)-\(p.namespace)": oam.#ApplyComponent & {
							$params: {
								value:     comp
								cluster:   p.cluster
								namespace: p.namespace
							}
						}
					}
				}
			}
		}
	}
}'''),
		},
	},
))
