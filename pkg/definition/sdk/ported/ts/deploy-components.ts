// deploy-components, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "deploy-components",
	imports: ["list", "strings", "vela/builtin", "vela/multicluster", "vela/oam"],
	prelude: String.raw`// A step delivering the Application's own components.
let DeliveryStep = definition.#WorkflowStep & {
	category: "Application Delivery"
	scope:    "Application"
}
`,
	spec: all(cue("DeliveryStep"), {
		description: "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.",
		params: decl({
			"components": t.cue(String.raw`[...{
	// +usage=the name of the component in the application to apply
	name: string
	// +usage=names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)
	policies: [...string]
}]`).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
		}),
		run: cue(String.raw`{
	components: oam.#LoadComponets

	// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
	_loadedNames: [for name, _ in components.$returns.value {name}]

	_missingComponents: [for entry in params.components.value if !list.Contains(_loadedNames, entry.name) {entry.name}]

	if len(_missingComponents) > 0 {
		validateComponents: builtin.#Fail & {
			$params: message: "component(s) not found in application: \(strings.Join(_missingComponents, ", "))"
		}
	}

	// Gated so nothing is applied unless every component name is valid.
	if len(_missingComponents) == 0 {
		deploy: {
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
		}
	}
}`),
	}),
}));
