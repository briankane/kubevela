"""podsecuritycontext, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"podsecuritycontext",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(cue("definition.#Trait"), {
			"podDisruptive": True,
			"appliesTo": cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		}),
		"#SecurityProfile": {
			"type": cue("\"RuntimeDefault\" | \"Unconfined\" | \"Localhost\""),
			Doc("localhostProfile?"): "+usage:  localhostProfile is required when type is 'Localhost'",
			"localhostProfile?": cue("string"),
		},
	},
	with_=[cue("PodTrait")],
	description="Adds security context to the pod spec in path 'spec.template.spec.securityContext'.",
	params=decl({
		"appArmorProfile": cue_type("#SecurityProfile").describe("Specify the AppArmor profile for the pod").optional(),
		"fsGroup": integer().optional(),
		"runAsGroup": integer().optional(),
		"runAsUser": integer().describe("Specify the UID to run the entrypoint of the container process").optional(),
		"runAsNonRoot": boolean().describe("Specify if the container runs as a non-root user").default(True),
		"seccompProfile": cue_type("#SecurityProfile").describe("Specify the seccomp profile for the pod").optional(),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					"securityContext": cue(r'''{
	for k, p in params if p.value != _|_ {(k): p.value}
}'''),
				},
			},
		},
	},
))
