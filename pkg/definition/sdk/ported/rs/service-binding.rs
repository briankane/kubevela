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
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		].into(),
		params: decl(obj! {
			"envMappings" => t::cue(r#"{
	[string]: {
		key?:   string
		secret: string
	}
}"#).describe("The mapping of environment variables to secret"),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						Doc("containers") => "+patchKey=name",
						"containers" => arr![
							obj! {
								"name" => ctx().get("name"),
								Doc("env") => "+patchKey=name",
								"env" => arr![
									each(For("envName, v", p("envMappings")), obj! {
										"name" => cue("envName"),
										"valueFrom" => obj! {
											"secretKeyRef" => obj! {
												"name" => cue("v.secret"),
												"key" => cue("*v.key | envName"),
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
