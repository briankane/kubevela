// deploy-components, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// deploy_components publishes deploy-components.
pub fn deploy_components() -> String {
	let deliveryStep = local("DeliveryStep");
	let loadedNames = hidden("loadedNames");
	let missingComponents = hidden("missingComponents");
	let components = local("components");
	let placements = local("placements");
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
				list_for_kv(components.get("$returns").get("value"), |name, _| name.clone()),
			],
			missingComponents => arr![
				list_for(p("components"), |entry| only_if(not(list::contains(loadedNames.clone(), entry.get("name"))), entry.get("name"))),
			],
			If(gt(len(missingComponents.clone()), 0)) => obj! {
				"validateComponents" => call(BUILTIN_FAIL, BuiltinFailParams {
					message: as_val(fmt!("component(s) not found in application: {}", strings::join(missingComponents.clone(), ", "))),
					..Default::default()
				}),
			},
			If(eq(len(missingComponents.clone()), 0)) => obj! {
				"deploy" => obj! {
					embed() => obj_for_kv(components.get("$returns").get("value"), |name, comp| obj! {
							embed() => obj_for(p("components"), |entry| only_if(eq(entry.get("name"), name.clone()), obj! {
									key(fmt!("{}", name.clone())) => obj! {
										"placements" => call(MULTICLUSTER_GET_PLACEMENTS_FROM_TOPOLOGY_POLICIES, MulticlusterGetPlacementsFromTopologyPoliciesParams {
											policies: entry.get("policies").into(),
											..Default::default()
										}),
										"apply" => obj! {
											embed() => obj_for(placements.get("$returns").get("placements"), |p_| obj! {
													key(fmt!("{}-{}", p_.get("cluster"), p_.get("namespace"))) => call(OAM_APPLY_COMPONENT, OamApplyComponentParams {
														value: comp.clone().into(),
														cluster: p_.get("cluster").into(),
														namespace: p_.get("namespace").into(),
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
