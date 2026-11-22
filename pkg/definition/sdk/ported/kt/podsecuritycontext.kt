// podsecuritycontext, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** podsecuritycontext publishes podsecuritycontext. */
fun podsecuritycontext(): String = define(
	kind = "trait",
	name = "podsecuritycontext",
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to all(cue("definition.#Trait"), obj(
			"podDisruptive" to true,
			"appliesTo" to cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		)),
		"#SecurityProfile" to obj(
			"type" to cue("\"RuntimeDefault\" | \"Unconfined\" | \"Localhost\""),
			Doc("localhostProfile?") to "+usage:  localhostProfile is required when type is 'Localhost'",
			"localhostProfile?" to cue("string"),
		),
	),
	spec = all(cue("PodTrait"), obj(
		"description" to "Adds security context to the pod spec in path 'spec.template.spec.securityContext'.",
		"params" to decl(obj(
			"appArmorProfile" to t.cue("#SecurityProfile").describe("Specify the AppArmor profile for the pod").optional(),
			"fsGroup" to t.int().optional(),
			"runAsGroup" to t.int().optional(),
			"runAsUser" to t.int().describe("Specify the UID to run the entrypoint of the container process").optional(),
			"runAsNonRoot" to t.bool().describe("Specify if the container runs as a non-root user").default(true),
			"seccompProfile" to t.cue("#SecurityProfile").describe("Specify the seccomp profile for the pod").optional(),
		)),
		"patch" to obj(
			"spec" to obj(
				"template" to obj(
					"spec" to obj(
						"securityContext" to cue("""{
	for k, p in params if p.value != _|_ {(k): p.value}
}"""),
					),
				),
			),
		),
	)),
)
