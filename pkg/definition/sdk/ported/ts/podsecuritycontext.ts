// podsecuritycontext, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, clauses, context, cue, decl, def, Doc, each, enumType, eq, For, If, key, Let, listType, local, ne, not, optional, or, paramOf, paramRefs, rawParam, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const securityProfile = def("SecurityProfile");
const podTrait = local("PodTrait");
const k = local("k");
const p_ = local("p");
const params = local("params");

console.log(defineTrait({
	name: "podsecuritycontext",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: all(traitSchema, {
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		[securityProfile]: {
			type: enumType("RuntimeDefault", "Unconfined", "Localhost"),
			[Doc(optional("localhostProfile"))]: "+usage:  localhostProfile is required when type is 'Localhost'",
			[optional("localhostProfile")]: stringType,
		},
	},
	with: [podTrait],
	description: "Adds security context to the pod spec in path 'spec.template.spec.securityContext'.",
	params: decl({
		"appArmorProfile": paramOf(securityProfile).describe("Specify the AppArmor profile for the pod").optional(),
		"fsGroup": t.int().optional(),
		"runAsGroup": t.int().optional(),
		"runAsUser": t.int().describe("Specify the UID to run the entrypoint of the container process").optional(),
		"runAsNonRoot": t.bool().describe("Specify if the container runs as a non-root user").default(true),
		"seccompProfile": paramOf(securityProfile).describe("Specify the seccomp profile for the pod").optional(),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					securityContext: {
						[clauses(For("k, p", params), If(p_.value.isSet()))]: {
							[key(k)]: p_.value,
						},
					},
				},
			},
		},
	},
}));
