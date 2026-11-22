// deploy-components, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// deploy_components publishes deploy-components.
pub fn deploy_components() -> String {
	Def {
		kind: "workflow-step",
		name: "deploy-components",
		imports: vec!["list", "strings", "vela/builtin", "vela/multicluster", "vela/oam"],
		helpers: Some(obj! {
			// A step delivering the Application's own components.
			Let("DeliveryStep") => all!(cue("definition.#WorkflowStep"), obj! {
				"category" => "Application Delivery",
				"scope" => "Application",
			}),
		}),
		spec: all!(cue("DeliveryStep"), obj! {
			"description" => "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.",
			"params" => decl(obj! {
				"components" => t::cue(r#"[...{
	// +usage=the name of the component in the application to apply
	name: string
	// +usage=names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)
	policies: [...string]
}]"#).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
			}),
			"run" => obj! {
				"components" => cue("oam.#LoadComponets"),
				// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
				"_loadedNames" => cue("[for name, _ in components.$returns.value {name}]"),
				"_missingComponents" => cue("[for entry in params.components.value if !list.Contains(_loadedNames, entry.name) {entry.name}]"),
				If(cue("len(_missingComponents) > 0")) => obj! {
					"validateComponents" => call(BUILTIN_FAIL, BuiltinFailParams {
						message: cue("\"component(s) not found in application: \\(strings.Join(_missingComponents, \", \"))\"").into(),
						..Default::default()
					}),
				},
				If(eq(cue("len(_missingComponents)"), 0)) => obj! {
					"deploy" => cue(r#"{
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
}"#),
				},
			},
		}),
		..Default::default()
	}
	.publish()
}
