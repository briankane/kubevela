// podsecuritycontext, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val securityProfile = def("SecurityProfile")
private val podTrait = local("PodTrait")
private val k = local("k")
private val p_ = local("p")
private val params = local("params")

/** podsecuritycontext publishes podsecuritycontext. */
fun podsecuritycontext(): String = defineTrait(
	name = "podsecuritycontext",
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to all(traitSchema, obj(
			"podDisruptive" to true,
			"appliesTo" to listType(stringType).default(arr(
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			)),
		)),
		securityProfile to obj(
			"type" to enumType("RuntimeDefault", "Unconfined", "Localhost"),
			Doc(optional("localhostProfile")) to "+usage:  localhostProfile is required when type is 'Localhost'",
			optional("localhostProfile") to stringType,
		),
	),
	with = listOf(podTrait),
	description = "Adds security context to the pod spec in path 'spec.template.spec.securityContext'.",
	params = decl(obj(
		"appArmorProfile" to paramOf(securityProfile).describe("Specify the AppArmor profile for the pod").optional(),
		"fsGroup" to t.int().optional(),
		"runAsGroup" to t.int().optional(),
		"runAsUser" to t.int().describe("Specify the UID to run the entrypoint of the container process").optional(),
		"runAsNonRoot" to t.bool().describe("Specify if the container runs as a non-root user").default(true),
		"seccompProfile" to paramOf(securityProfile).describe("Specify the seccomp profile for the pod").optional(),
	)),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"securityContext" to obj(
						clauses(For("k, p", params), If(p_["value"].isSet())) to obj(
							key(k) to p_["value"],
						),
					),
				),
			),
		),
	),
)
