"""podsecuritycontext, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, enum_type, eq, list_type, local, ne, not_, optional, or_, param_refs,
                                     raw_param, string_type, trait_schema, usage)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
securityProfile = def_("SecurityProfile")
podTrait = local("PodTrait")

print(define_trait(
	"podsecuritycontext",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(trait_schema, {
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		securityProfile: {
			"type": enum_type("RuntimeDefault", "Unconfined", "Localhost"),
			Doc(optional("localhostProfile")): usage("localhostProfile is required when type is 'Localhost'"),
			optional("localhostProfile"): string_type,
		},
	},
	with_=[podTrait],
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
