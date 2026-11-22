// podsecuritycontext, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineTrait({
	name: "podsecuritycontext",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: all(cue("definition.#Trait"), {
			podDisruptive: true,
			appliesTo: cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		}),
		"#SecurityProfile": {
			type: cue("\"RuntimeDefault\" | \"Unconfined\" | \"Localhost\""),
			[Doc("localhostProfile?")]: "+usage:  localhostProfile is required when type is 'Localhost'",
			"localhostProfile?": cue("string"),
		},
	},
	with: [cue("PodTrait")],
	description: "Adds security context to the pod spec in path 'spec.template.spec.securityContext'.",
	params: decl({
		"appArmorProfile": t.cue("#SecurityProfile").describe("Specify the AppArmor profile for the pod").optional(),
		"fsGroup": t.int().optional(),
		"runAsGroup": t.int().optional(),
		"runAsUser": t.int().describe("Specify the UID to run the entrypoint of the container process").optional(),
		"runAsNonRoot": t.bool().describe("Specify if the container runs as a non-root user").default(true),
		"seccompProfile": t.cue("#SecurityProfile").describe("Specify the seccomp profile for the pod").optional(),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					securityContext: cue(String.raw`{
	for k, p in params if p.value != _|_ {(k): p.value}
}`),
				},
			},
		},
	},
}));
