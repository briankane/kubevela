// export2secret, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, fmt, For, If, key, Let, local, ne, not, oneOf, or, parameterSchema, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { secret } from "../../ts/kinds";
import { base64, json } from "../../ts/stdlib";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const exportCluster = def("ExportCluster");
const data = local("data");
const registry = local("registry");
const registryData = local("registryData");

console.log(defineWorkflowStep({
	name: "export2secret",
	imports: ["vela/kube"],
	helpers: {
		[exportCluster]: all(parameterSchema, {
			type: stringType,
			default: "",
		}),
	},
	description: "Export data to Kubernetes Secret in your workflow.",
	category: "Resource Management",
	params: decl({
		"secretName": t.string().describe("Specify the name of the secret"),
		"namespace": t.string().describe("Specify the namespace of the secret").optional(),
		"type": t.string().describe("Specify the type of the secret").optional(),
		"data": paramOf({}).describe("Specify the data of secret"),
		"cluster": all(exportCluster, {
			description: "Specify the cluster of the secret",
		}),
		"kind": t.enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
		"dockerRegistry": paramOf({
	[Doc("username")]: usage("Specify the username of the docker registry"),
	username: stringType,
	[Doc("password")]: usage("Specify the password of the docker registry"),
	password: stringType,
	[Doc("server")]: usage("Specify the server of the docker registry"),
	server: stringType.default("https://index.docker.io/v1/"),
}).describe("Specify the docker data").optional(),
	}),
	run: {
		secret: {
			data: oneOf({}).default(p.data),
			[If(and(eq(p.kind, "docker-registry"), p.dockerRegistry.isSet()))]: {
				[Let("registry")]: p.dockerRegistry,
				registryData: {
					auths: {
						[key(fmt`${registry.server}`)]: {
							username: registry.username,
							password: registry.password,
							auth: base64.encode(null, fmt`${registry.username}:${registry.password}`),
						},
					},
				},
				data: {
					".dockerconfigjson": json.marshal(registryData),
				},
			},
			apply: call(kube.Apply, {
				value: secret({
					[If(and(not(p.type.isSet()), eq(p.kind, "docker-registry")))]: {
						type: "kubernetes.io/dockerconfigjson",
					},
					[If(p.type.isSet())]: {
						type: p.type,
					},
					metadata: {
						namespace: stringType.default(ctx.namespace),
						name: p.secretName,
						[If(p.namespace.isSet())]: {
							namespace: p.namespace,
						},
					},
					stringData: data,
				}),
				cluster: p.cluster,
			}),
		},
	},
}));
