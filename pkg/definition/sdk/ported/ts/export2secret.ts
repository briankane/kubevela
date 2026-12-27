// export2secret, generated from its CUE by structured.GenerateSDK.
import { and, at, call, cast, context, decl, def, eq, fail, firstOf, fmt, hidden, If, key, len, Let, local, marked, oneOf, onlyIf, orElse, parameterSchema, paramOf, paramRefs, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { secret } from "../../ts/kinds";
import { base64, json, list } from "../../ts/stdlib";
import type { Secret } from "../../ts/k8s";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const exportCluster = def("ExportCluster");
const place = hidden("place");
const at_ = local("at");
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
	params: decl({
		"secretName": t.string().describe("Specify the name of the secret"),
		"environment": t.string().describe("The project's environment to use, in place of a namespace").optional(),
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
	category: "Resource Management",
	idempotent: true,
	run: {
		// The environment's namespace and cluster, or those given.
		[place]: {
			[If(p.environment.isUnset())]: {
				namespace: orElse(p.namespace, ctx.namespace),
				cluster: p.cluster,
			},
			[If(p.environment.isSet())]: {
				[Let("at")]: orElse(at(ctx.project.environments, p.environment), fail(fmt`the project has no environment ${p.environment}`)),
				namespace: at_.namespace,
				cluster: firstOf(onlyIf(and(eq(p.cluster, ""), eq(len(at_.clusters), 1)), at(at_.clusters, 0)), onlyIf(eq(p.cluster, ""), fail(fmt`environment ${p.environment} is on several clusters: set cluster`)), onlyIf(list.contains(at_.clusters, p.cluster), p.cluster), fail(fmt`environment ${p.environment} is not on cluster ${p.cluster}`)),
			},
		},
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
				cluster: place.cluster,
				value: cast<Secret>(secret({
					[If(and(p.type.isUnset(), eq(p.kind, "docker-registry")))]: {
						type: "kubernetes.io/dockerconfigjson",
					},
					[If(p.type.isSet())]: {
						type: p.type,
					},
					metadata: {
						name: p.secretName,
						namespace: place.namespace,
					},
					stringData: data,
				})),
			}),
		},
	},
}));
