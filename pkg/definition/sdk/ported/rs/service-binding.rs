// service-binding, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// service_binding publishes service-binding.
pub fn service_binding() -> String {
	let envName = local("envName");
	let v = local("v");
	TraitDefinition {
		name: "service-binding",
		description: "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.".into(),
		labels: obj! {
			"ui-hidden" => "true",
		}.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		].into(),
		params: decl(obj! {
			"envMappings" => param_of(map_type(obj! {
			optional("key") => string_type(),
			"secret" => string_type(),
		})).describe("The mapping of environment variables to secret"),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						Doc("containers") => patch_key("name"),
						"containers" => arr![
							obj! {
								"name" => ctx().get("name"),
								Doc("env") => patch_key("name"),
								"env" => arr![
									each(For("envName, v", p("envMappings")), obj! {
										"name" => envName.clone(),
										"valueFrom" => obj! {
											"secretKeyRef" => obj! {
												"name" => v.get("secret"),
												"key" => one_of!(envName.clone()).default(v.get("key")),
											},
										},
									}),
								],
							},
						],
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
