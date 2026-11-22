// podsecuritycontext, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// podsecuritycontext publishes podsecuritycontext.
pub fn podsecuritycontext() -> String {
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
			"#SecurityProfile" => obj! {
				"type" => enum_type!("RuntimeDefault", "Unconfined", "Localhost"),
				Doc(optional("localhostProfile")) => usage("localhostProfile is required when type is 'Localhost'"),
				optional("localhostProfile") => string_type(),
			},
		}.into_value()),
		with: vec![cue("PodTrait").into_value()],
		description: "Adds security context to the pod spec in path 'spec.template.spec.securityContext'.".into(),
		params: decl(obj! {
			"appArmorProfile" => t::cue("#SecurityProfile").describe("Specify the AppArmor profile for the pod").optional(),
			"fsGroup" => t::int().optional(),
			"runAsGroup" => t::int().optional(),
			"runAsUser" => t::int().describe("Specify the UID to run the entrypoint of the container process").optional(),
			"runAsNonRoot" => t::bool().describe("Specify if the container runs as a non-root user").default(true),
			"seccompProfile" => t::cue("#SecurityProfile").describe("Specify the seccomp profile for the pod").optional(),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"securityContext" => cue(r#"{
	for k, p in params if p.value != _|_ {(k): p.value}
}"#),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
