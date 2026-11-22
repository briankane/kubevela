// service-binding, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// service_binding publishes service-binding.
pub fn service_binding() -> String {
	Def {
		kind: "trait",
		name: "service-binding",
		spec: obj! {
			"description" => "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.",
			"labels" => obj! {
				"ui-hidden" => "true",
			},
			"appliesTo" => arr![
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			],
			"params" => decl(obj! {
				"envMappings" => t::cue(r#"{
	[string]: {
		key?:   string
		secret: string
	}
}"#).describe("The mapping of environment variables to secret"),
			}),
			"patch" => obj! {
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
			},
		},
		..Default::default()
	}
	.publish()
}
