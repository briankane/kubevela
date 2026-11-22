// lifecycle, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// lifecycle publishes lifecycle.
pub fn lifecycle() -> String {
	let lifeCycleHandler = def("LifeCycleHandler");
	let port = def("Port");
	let podTrait = local("PodTrait");
	TraitDefinition {
		name: "lifecycle",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => all!(trait_schema(), obj! {
				"podDisruptive" => true,
				"appliesTo" => list_type(string_type()).default(arr![
					"deployments.apps",
					"statefulsets.apps",
					"daemonsets.apps",
					"jobs.batch",
				]),
			}),
			port => int_type().min(1).max(65535),
			lifeCycleHandler => obj! {
				optional("exec") => obj! {
					"command" => list_type(string_type()),
				},
				optional("httpGet") => obj! {
					optional("path") => string_type(),
					"port" => port.clone(),
					optional("host") => string_type(),
					"scheme" => one_of!("HTTPS").default("HTTP"),
					optional("httpHeaders") => list_type(obj! {
						"name" => string_type(),
						"value" => string_type(),
					}),
				},
				optional("tcpSocket") => obj! {
					"port" => port.clone(),
					optional("host") => string_type(),
				},
			},
		}.into_value()),
		with: vec![podTrait.clone().into_value()],
		description: "Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"postStart" => param_of(lifeCycleHandler.clone()).optional(),
			"preStop" => param_of(lifeCycleHandler.clone()).optional(),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"containers" => list_type(obj! {
							"lifecycle" => obj! {
								If(p("postStart").is_set()) => obj! {
									"postStart" => p("postStart"),
								},
								If(p("preStop").is_set()) => obj! {
									"preStop" => p("preStop"),
								},
							},
						}),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
