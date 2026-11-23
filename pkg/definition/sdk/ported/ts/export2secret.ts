// export2secret, generated from its CUE by structured.GenerateSDK.
import { and, call, cast, context, decl, def, eq, fmt, If, key, Let, local, marked, oneOf, parameterSchema, paramOf, paramRefs, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { secret } from "../../ts/kinds";
import { base64, json } from "../../ts/stdlib";
import type { Secret } from "../../ts/k8s";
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
		[exportCluster]: parameterSchema.with({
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
		"cluster": exportCluster.with({
			description: "Specify the cluster of the secret",
		}),
		"kind": t.enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
		"dockerRegistry": paramOf({
	username: marked(stringType).usage("Specify the username of the docker registry"),
	password: marked(stringType).usage("Specify the password of the docker registry"),
	server: marked(stringType.default("https://index.docker.io/v1/")).usage("Specify the server of the docker registry"),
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
			apply: call(kube.Apply.of<Secret>(), {
				value: cast<Secret>(secret({
					[If(and(p.type.isUnset(), eq(p.kind, "docker-registry")))]: {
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
				})),
				cluster: p.cluster,
			}),
		},
	},
}));
