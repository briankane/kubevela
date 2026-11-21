"""podsecuritycontext, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"podsecuritycontext",
	all_of(cue("PodTrait"), {
		"description": "Adds security context to the pod spec in path 'spec.template.spec.securityContext'.",
		"params": decl({
			"appArmorProfile": cue_type("#SecurityProfile").describe("Specify the AppArmor profile for the pod").optional(),
			"fsGroup": integer().optional(),
			"runAsGroup": integer().optional(),
			"runAsUser": integer().describe("Specify the UID to run the entrypoint of the container process").optional(),
			"runAsNonRoot": boolean().describe("Specify if the container runs as a non-root user").default(True),
			"seccompProfile": cue_type("#SecurityProfile").describe("Specify the seccomp profile for the pod").optional(),
		}),
		"patch": {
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
	}),
	prelude=r'''// A trait patching the pod template of the common pod-owning workloads, which
// restarts their pods.
let PodTrait = definition.#Trait & {
	podDisruptive: true
	appliesTo: *["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"] | [...string]
}

#SecurityProfile: {
	type: "RuntimeDefault" | "Unconfined" | "Localhost"
	// +usage:  localhostProfile is required when type is 'Localhost'
	localhostProfile?: string
}
''',
))
