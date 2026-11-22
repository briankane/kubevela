// podsecuritycontext, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// podsecuritycontext publishes podsecuritycontext.
pub fn podsecuritycontext() -> String {
	let securityProfile = def("SecurityProfile");
	let podTrait = local("PodTrait");
	let k = local("k");
	let p_ = local("p");
	let params = local("params");
	TraitDefinition {
		name: "podsecuritycontext",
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
			securityProfile => obj! {
				"type" => enum_type!("RuntimeDefault", "Unconfined", "Localhost"),
				Doc(optional("localhostProfile")) => "+usage:  localhostProfile is required when type is 'Localhost'",
				optional("localhostProfile") => string_type(),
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
							clauses!(For("k, p", params.clone()), If(p_.get("value").is_set())) => obj! {
								key(k.clone()) => p_.get("value"),
							},
						},
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
