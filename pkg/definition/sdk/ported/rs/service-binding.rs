// service-binding, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// service_binding publishes service-binding.
pub fn service_binding() -> String {
	TraitDefinition {
		name: "service-binding",
		description: "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.".into(),
		labels: obj! {
			"ui-hidden" => "true",
		}.into(),
		params: decl(obj! {
			"envMappings" => param_of(map_type(obj! {
			optional("key") => string_type(),
			"secret" => string_type(),
		})).describe("The mapping of environment variables to secret"),
		}).into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		].into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"containers" => marked(arr![
							obj! {
								"name" => ctx().get("name"),
								"env" => marked(list_for_kv(p("envMappings"), |key2, envMapping| obj! {
										"name" => key2.clone(),
										"valueFrom" => obj! {
											"secretKeyRef" => obj! {
												"name" => envMapping.get("secret"),
												"key" => one_of!(key2.clone()).default(envMapping.get("key")),
											},
										},
									})).patch_key("name"),
							},
						]).patch_key("name"),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
