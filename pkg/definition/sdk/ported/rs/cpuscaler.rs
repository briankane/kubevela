// cpuscaler, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// cpuscaler publishes cpuscaler.
pub fn cpuscaler() -> String {
	let scaleParams = def("ScaleParams");
	let scaleSpec = def("ScaleSpec");
	let params = def("params");
	let autoscaler = local("Autoscaler");
	let params_ = local("params");
	TraitDefinition {
		name: "cpuscaler",
		helpers: Some(obj! {
			// The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
			scaleParams => all!(params_schema(), obj! {
				"min" => obj! {
					"type" => int_type(),
					"default" => 1,
					"description" => "Specify the minimal number of replicas to which the autoscaler can scale down",
				},
				"max" => obj! {
					"type" => int_type(),
					"default" => 10,
					"description" => "Specify the maximum number of of replicas to which the autoscaler can scale up",
				},
				"targetAPIVersion" => obj! {
					"type" => string_type(),
					"default" => "apps/v1",
					"description" => "Specify the apiVersion of scale target",
				},
				"targetKind" => obj! {
					"type" => string_type(),
					"default" => "Deployment",
					"description" => "Specify the kind of scale target",
				},
			}),
			// The spec fields of a HorizontalPodAutoscaler set from #ScaleParams.
			scaleSpec => open(obj! {
				params => any_type(),
				"scaleTargetRef" => obj! {
					"apiVersion" => params.get("targetAPIVersion").get("value"),
					"kind" => params.get("targetKind").get("value"),
					"name" => ctx().get("name"),
				},
				"minReplicas" => params.get("min").get("value"),
				"maxReplicas" => params.get("max").get("value"),
			}),
			Let("Autoscaler") => all!(trait_schema(), obj! {
				"appliesTo" => arr![
					"deployments.apps",
					"statefulsets.apps",
				],
				"params" => scaleParams.clone(),
			}),
		}.into_value()),
		with: vec![autoscaler.clone().into_value()],
		description: "Automatically scale the component based on CPU usage.".into(),
		params: decl(obj! {
			"cpuUtil" => t::int().describe("Specify the average CPU utilization, for example, 50 means the CPU usage is 50%").default(50),
		}).into(),
		outputs: obj! {
			"cpuscaler" => obj! {
				"resource" => obj! {
					"apiVersion" => "autoscaling/v1",
					"kind" => "HorizontalPodAutoscaler",
					"metadata" => obj! {
						"name" => ctx().get("name"),
					},
					"spec" => all!(all!(scaleSpec.clone(), obj! {
						params => params_.clone(),
					}), obj! {
						"targetCPUUtilizationPercentage" => p("cpuUtil"),
					}),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
