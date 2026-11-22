// service-binding, generated from its CUE by structured.GenerateSDK.
import { context, decl, listForKV, mapType, marked, oneOf, optional, paramOf, paramRefs, stringType } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineTrait({
	name: "service-binding",
	description: "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.",
	labels: {
		"ui-hidden": "true",
	},
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	params: decl({
		"envMappings": paramOf(mapType({
	[optional("key")]: stringType,
	secret: stringType,
})).describe("The mapping of environment variables to secret"),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					containers: marked([
						{
							name: ctx.name,
							env: marked(listForKV(p.envMappings, (envName, v) => ({
									name: envName,
									valueFrom: {
										secretKeyRef: {
											name: v.secret,
											key: oneOf(envName).default(v.key),
										},
									},
								}))).patchKey("name"),
						},
					]).patchKey("name"),
				},
			},
		},
	},
}));
