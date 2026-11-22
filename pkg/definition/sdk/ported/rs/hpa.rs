// hpa, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// hpa publishes hpa.
pub fn hpa() -> String {
	let scaleParams = def("ScaleParams");
	let scaleSpec = def("ScaleSpec");
	let target = def("Target");
	let params = def("params");
	let type_ = def("type");
	let value = def("value");
	let autoscaler = local("Autoscaler");
	let m = local("m");
	let params_ = local("params");
	TraitDefinition {
		name: "hpa",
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
			// A metric target: a percentage of the request, or a direct value.
			target => obj! {
				type_ => enum_type!("Utilization", "AverageValue"),
				value => any_type(),
				"type" => type_.clone(),
				If(eq(type_.clone(), "Utilization")) => obj! {
					"averageUtilization" => value.clone(),
				},
				If(eq(type_.clone(), "AverageValue")) => obj! {
					"averageValue" => value.clone(),
				},
			},
			Let("Autoscaler") => all!(trait_schema(), obj! {
				"appliesTo" => arr![
					"deployments.apps",
					"statefulsets.apps",
				],
				"params" => scaleParams.clone(),
			}),
		}.into_value()),
		with: vec![autoscaler.clone().into_value()],
		description: "Configure k8s HPA for Deployment or Statefulsets".into(),
		pod_disruptive: false.into(),
		params: decl(obj! {
			"cpu" => param_of(obj! {
			Doc("type") => usage("Specify resource metrics in terms of percentage(\"Utilization\") or direct value(\"AverageValue\")"),
			"type" => one_of!("AverageValue").default("Utilization"),
			Doc("value") => usage("Specify the value of CPU utilization or averageValue"),
			"value" => int_type().default(50),
		}),
			"mem" => param_of(obj! {
			Doc("type") => usage("Specify resource metrics in terms of percentage(\"Utilization\") or direct value(\"AverageValue\")"),
			"type" => one_of!("AverageValue").default("Utilization"),
			Doc("value") => usage("Specify  the value of MEM utilization or averageValue"),
			"value" => int_type().default(50),
		}).optional(),
			"podCustomMetrics" => param_of(list_type(obj! {
			Doc("name") => usage("Specify name of custom metrics"),
			"name" => string_type(),
			Doc("value") => usage("Specify target value of custom metrics"),
			"value" => string_type(),
		})).describe("Specify custom metrics of pod type").optional(),
		}).into(),
		outputs: obj! {
			"hpa" => obj! {
				"resource" => obj! {
					"apiVersion" => first_of!(each(If(lt(ctx().get("clusterVersion").get("minor"), 23)), "autoscaling/v2beta2"), "autoscaling/v2"),
					"kind" => "HorizontalPodAutoscaler",
					"metadata" => obj! {
						"name" => ctx().get("name"),
					},
					"spec" => all!(all!(scaleSpec.clone(), obj! {
						params => params_.clone(),
					}), obj! {
						"metrics" => arr![
							obj! {
								"type" => "Resource",
								"resource" => obj! {
									"name" => "cpu",
									"target" => all!(target.clone(), obj! {
										type_ => p("cpu").get("type"),
										value => p("cpu").get("value"),
									}),
								},
							},
							each(If(p("mem").is_set()), obj! {
								"type" => "Resource",
								"resource" => obj! {
									"name" => "memory",
									"target" => all!(target.clone(), obj! {
										type_ => p("mem").get("type"),
										value => p("mem").get("value"),
									}),
								},
							}),
							each(clauses!(If(p("podCustomMetrics").is_set()), For("m", p("podCustomMetrics"))), obj! {
								"type" => "Pods",
								"pods" => obj! {
									"metric" => obj! {
										"name" => m.get("name"),
									},
									"target" => obj! {
										"type" => "AverageValue",
										"averageValue" => m.get("value"),
									},
								},
							}),
						],
					}),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
