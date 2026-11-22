// podsecuritycontext, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// podsecuritycontext publishes podsecuritycontext.
pub fn podsecuritycontext() -> String {
	Def {
		kind: "trait",
		name: "podsecuritycontext",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => all!(cue("definition.#Trait"), obj! {
				"podDisruptive" => true,
				"appliesTo" => cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
			}),
			"#SecurityProfile" => obj! {
				"type" => cue("\"RuntimeDefault\" | \"Unconfined\" | \"Localhost\""),
				Doc("localhostProfile?") => "+usage:  localhostProfile is required when type is 'Localhost'",
				"localhostProfile?" => cue("string"),
			},
		}),
		spec: all!(cue("PodTrait"), obj! {
			"description" => "Adds security context to the pod spec in path 'spec.template.spec.securityContext'.",
			"params" => decl(obj! {
				"appArmorProfile" => t::cue("#SecurityProfile").describe("Specify the AppArmor profile for the pod").optional(),
				"fsGroup" => t::int().optional(),
				"runAsGroup" => t::int().optional(),
				"runAsUser" => t::int().describe("Specify the UID to run the entrypoint of the container process").optional(),
				"runAsNonRoot" => t::bool().describe("Specify if the container runs as a non-root user").default(true),
				"seccompProfile" => t::cue("#SecurityProfile").describe("Specify the seccomp profile for the pod").optional(),
			}),
			"patch" => obj! {
				"spec" => obj! {
					"template" => obj! {
						"spec" => obj! {
							"securityContext" => cue(r#"{
	for k, p in params if p.value != _|_ {(k): p.value}
}"#),
						},
					},
				},
			},
		}),
		..Default::default()
	}
	.publish()
}
