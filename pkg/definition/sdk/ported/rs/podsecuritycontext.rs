// podsecuritycontext, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// podsecuritycontext publishes podsecuritycontext.
pub fn podsecuritycontext() -> String {
	let securityProfile = def("SecurityProfile");
	let podTrait = local("PodTrait");
	let params = local("params");
	TraitDefinition {
		name: "podsecuritycontext",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => trait_schema().with(obj! {
				"podDisruptive" => true,
				"appliesTo" => list_type(string_type()).default(arr![
					"deployments.apps",
					"statefulsets.apps",
					"daemonsets.apps",
					"jobs.batch",
				]),
			}),
			securityProfile => obj! {
				"type" => enum_type!("RuntimeDefault", "Unconfined", "Localhost"),
				optional("localhostProfile") => marked(string_type()).comment("+usage:  localhostProfile is required when type is 'Localhost'"),
			},
		}.into_value()),
		with: vec![podTrait.clone().into_value()],
		description: "Adds security context to the pod spec in path 'spec.template.spec.securityContext'.".into(),
		params: decl(obj! {
			"appArmorProfile" => param_of(securityProfile.clone()).describe("Specify the AppArmor profile for the pod").optional(),
			"fsGroup" => t::int().optional(),
			"runAsGroup" => t::int().optional(),
			"runAsUser" => t::int().describe("Specify the UID to run the entrypoint of the container process").optional(),
			"runAsNonRoot" => t::bool().describe("Specify if the container runs as a non-root user").default(true),
			"seccompProfile" => param_of(securityProfile.clone()).describe("Specify the seccomp profile for the pod").optional(),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"securityContext" => obj! {
							..obj_for_kv(params.clone(), |key_, param| only_if(param.get("value").is_set(), obj! {
									key(key_.clone()) => param.get("value"),
								})),
						},
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
