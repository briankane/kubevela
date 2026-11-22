// lifecycle, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// lifecycle publishes lifecycle.
pub fn lifecycle() -> String {
	TraitDefinition {
		name: "lifecycle",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => all!(cue("definition.#Trait"), obj! {
				"podDisruptive" => true,
				"appliesTo" => cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
			}),
			"#Port" => cue("int & >=1 & <=65535"),
			"#LifeCycleHandler" => obj! {
				"exec?" => obj! {
					"command" => cue("[...string]"),
				},
				"httpGet?" => obj! {
					"path?" => cue("string"),
					"port" => cue("#Port"),
					"host?" => cue("string"),
					"scheme" => cue("*\"HTTP\" | \"HTTPS\""),
					"httpHeaders?" => cue(r#"[...{
	name:  string
	value: string
}]"#),
				},
				"tcpSocket?" => obj! {
					"port" => cue("#Port"),
					"host?" => cue("string"),
				},
			},
		}.into_value()),
		with: vec![cue("PodTrait").into_value()],
		description: "Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"postStart" => t::cue("#LifeCycleHandler").optional(),
			"preStop" => t::cue("#LifeCycleHandler").optional(),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"containers" => cue(r#"[...{
	lifecycle: {
		if params.postStart.value != _|_ {
			postStart: params.postStart.value
		}
		if params.preStop.value != _|_ {
			preStop: params.preStop.value
		}
	}
}]"#),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
