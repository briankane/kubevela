// deploy-components, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// deploy_components publishes deploy-components.
pub fn deploy_components() -> String {
	let deliveryStep = local("DeliveryStep");
	let loadedNames = hidden("loadedNames");
	let missingComponents = hidden("missingComponents");
	let components = OAM_LOAD_COMPONETS.result("components");
	let placements = MULTICLUSTER_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES.result("placements");
	WorkflowStepDefinition {
		name: "deploy-components",
		imports: vec!["vela/builtin", "vela/multicluster", "vela/oam"],
		helpers: Some(obj! {
			// A step delivering the Application's own components.
			Let("DeliveryStep") => workflow_step_schema().with(obj! {
				"category" => "Application Delivery",
				"scope" => "Application",
			}),
		}.into_value()),
		with: vec![deliveryStep.clone().into_value()],
		description: "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.".into(),
		params: decl(obj! {
			"components" => param_of(list_type(obj! {
			"name" => marked(string_type()).usage("the name of the component in the application to apply"),
			"policies" => marked(list_type(string_type())).usage("names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)"),
		})).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
		}).into(),
		idempotent: true.into(),
		run: obj! {
			"components" => OAM_LOAD_COMPONETS,
			// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
			loadedNames => list_for_kv(components.returns().value(), |key_, item| key_.clone()),
			missingComponents => list_for(p("components"), |component| only_if(not(list::contains(loadedNames.clone(), component.get("name"))), component.get("name"))),
			If(gt(len(missingComponents.clone()), 0)) => obj! {
				"validateComponents" => call(BUILTIN_FAIL, BuiltinFailParams {
					message: as_val(fmt!("component(s) not found in application: {}", strings::join(missingComponents.clone(), ", "))),
					..Default::default()
				}),
			},
			If(eq(len(missingComponents.clone()), 0)) => obj! {
				"deploy" => obj! {
					..obj_for_kv(components.returns().value(), |key_, item| obj! {
							..obj_for(p("components"), |component| only_if(eq(component.get("name"), key_.clone()), obj! {
									key(fmt!("{}", key_.clone())) => obj! {
										"placements" => call(MULTICLUSTER_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES, MulticlusterGetPlacementsFromTopologyPoliciesParams {
											policies: component.get("policies").into(),
											..Default::default()
										}),
										"apply" => obj! {
											..obj_for(placements.returns().placements(), |placement| obj! {
													key(fmt!("{}-{}", placement.get("cluster"), placement.get("namespace"))) => call(OAM_APPLY_COMPONENT, OamApplyComponentParams {
														cluster: placement.get("cluster").into(),
														namespace: placement.get("namespace").into(),
														value: item.clone().into(),
														..Default::default()
													}),
												}),
										},
									},
								})),
						}),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
