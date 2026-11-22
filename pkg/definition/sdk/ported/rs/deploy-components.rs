// deploy-components, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// deploy_components publishes deploy-components.
pub fn deploy_components() -> String {
	let deliveryStep = local("DeliveryStep");
	let loadedNames = hidden("loadedNames");
	let missingComponents = hidden("missingComponents");
	let components = local("components");
	let entry = local("entry");
	let name = local("name");
	WorkflowStepDefinition {
		name: "deploy-components",
		imports: vec!["vela/builtin", "vela/multicluster", "vela/oam"],
		helpers: Some(obj! {
			// A step delivering the Application's own components.
			Let("DeliveryStep") => all!(workflow_step_schema(), obj! {
				"category" => "Application Delivery",
				"scope" => "Application",
			}),
		}.into_value()),
		with: vec![deliveryStep.clone().into_value()],
		description: "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.".into(),
		params: decl(obj! {
			"components" => param_of(list_type(obj! {
			Doc("name") => usage("the name of the component in the application to apply"),
			"name" => string_type(),
			Doc("policies") => usage("names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)"),
			"policies" => list_type(string_type()),
		})).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
		}).into(),
		run: obj! {
			"components" => OAM_LOAD_COMPONETS,
			// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
			loadedNames => arr![
				each(For("name, _", components.get("$returns").get("value")), name.clone()),
			],
			missingComponents => arr![
				each(Clause("for entry in params.components.value if !list.Contains(_loadedNames, entry.name)"), entry.get("name")),
			],
			If(gt(len(missingComponents.clone()), 0)) => obj! {
				"validateComponents" => call(BUILTIN_FAIL, BuiltinFailParams {
					message: as_val(fmt!("component(s) not found in application: {}", strings::join(missingComponents.clone(), ", "))),
					..Default::default()
				}),
			},
			If(eq(len(missingComponents.clone()), 0)) => obj! {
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
		}.into(),
		..Default::default()
	}
	.publish()
}
