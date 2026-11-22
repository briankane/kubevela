// service-binding, generated from its CUE by structured.GenerateSDK.
import { context, decl, Doc, each, For, local, mapType, oneOf, optional, paramOf, paramRefs, patchKey, stringType } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const envName = local("envName");
const v = local("v");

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
					[Doc("containers")]: patchKey("name"),
					containers: [
						{
							name: ctx.name,
							[Doc("env")]: patchKey("name"),
							env: [
								each(For("envName, v", p.envMappings), {
									name: envName,
									valueFrom: {
										secretKeyRef: {
											name: v.secret,
											key: oneOf(envName).default(v.key),
										},
									},
								}),
							],
						},
					],
				},
			},
		},
	},
}));
