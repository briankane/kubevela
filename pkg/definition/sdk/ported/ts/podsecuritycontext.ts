// podsecuritycontext, generated from its CUE by structured.GenerateSDK.
import { all, context, decl, def, Doc, enumType, key, Let, listType, local, objForKV, onlyIf, optional, paramOf, paramRefs, spread, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const securityProfile = def("SecurityProfile");
const podTrait = local("PodTrait");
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
						...spread(objForKV(params, (k, p_) => onlyIf(p_.value.isSet(), {
								[key(k)]: p_.value,
							}))),
					},
				},
			},
		},
	},
}));
