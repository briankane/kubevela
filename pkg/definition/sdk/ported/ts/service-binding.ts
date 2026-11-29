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
	params: decl({
		"envMappings": paramOf(mapType({
	[optional("key")]: stringType,
	secret: stringType,
})).describe("The mapping of environment variables to secret"),
	}),
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	patch: {
		spec: {
			template: {
				spec: {
					containers: marked([
						{
							name: ctx.name,
							env: marked(listForKV(p.envMappings, (key2, envMapping) => ({
									name: key2,
									valueFrom: {
										secretKeyRef: {
											name: envMapping.secret,
											key: oneOf(key2).default(envMapping.key),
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
