// deploy-components, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, hidden, If, Let, listType, local, ne, not, or, paramOf, paramRefs, rawParam, stringType, t, usage, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { builtin } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const deliveryStep = local("DeliveryStep");
const loadedNames = hidden("loadedNames");
const missingComponents = hidden("missingComponents");

console.log(defineWorkflowStep({
	name: "deploy-components",
	imports: ["list", "strings", "vela/builtin", "vela/multicluster", "vela/oam"],
	helpers: {
		// A step delivering the Application's own components.
		[Let("DeliveryStep")]: all(workflowStepSchema, {
			category: "Application Delivery",
			scope: "Application",
		}),
	},
	with: [deliveryStep],
	description: "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.",
	params: decl({
		"components": paramOf(listType({
	[Doc("name")]: usage("the name of the component in the application to apply"),
	name: stringType,
	[Doc("policies")]: usage("names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)"),
	policies: listType(stringType),
})).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
	}),
	run: {
		components: cue("oam.#LoadComponets"),
		// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
		[loadedNames]: cue("[for name, _ in components.$returns.value {name}]"),
		[missingComponents]: cue("[for entry in params.components.value if !list.Contains(_loadedNames, entry.name) {entry.name}]"),
		[If(cue("len(_missingComponents) \u003e 0"))]: {
			validateComponents: call(builtin.Fail, {
				message: cue("\"component(s) not found in application: \\(strings.Join(_missingComponents, \", \"))\""),
			}),
		},
		[If(eq(cue("len(_missingComponents)"), 0))]: {
			deploy: cue(String.raw`{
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
}`),
		},
	},
}));
