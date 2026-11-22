// export2secret, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "export2secret",
	imports: ["encoding/base64", "encoding/json", "vela/kube"],
	helpers: {
		"#ExportCluster": all(cue("definition.#Parameter"), {
			type: cue("string"),
			default: "",
		}),
	},
	spec: {
		description: "Export data to Kubernetes Secret in your workflow.",
		category: "Resource Management",
		params: decl({
			"secretName": t.string().describe("Specify the name of the secret"),
			"namespace": t.string().describe("Specify the namespace of the secret").optional(),
			"type": t.string().describe("Specify the type of the secret").optional(),
			"data": t.cue("{}").describe("Specify the data of secret"),
			"cluster": rawParam("#ExportCluster \u0026 {description: \"Specify the cluster of the secret\"}"),
			"kind": t.enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
			"dockerRegistry": t.cue(String.raw`{
	// +usage=Specify the username of the docker registry
	username: string
	// +usage=Specify the password of the docker registry
	password: string
	// +usage=Specify the server of the docker registry
	server: *"https://index.docker.io/v1/" | string
}`).describe("Specify the docker data").optional(),
		}),
		run: {
			secret: {
				data: cue("*params.data.value | {}"),
				[If(and(eq(p.kind, "docker-registry"), p.dockerRegistry.isSet()))]: {
					[Let("registry")]: p.dockerRegistry,
					registryData: {
						auths: cue(String.raw`{
	"\(registry.server)": {
		username: registry.username
		password: registry.password
		auth:     base64.Encode(null, "\(registry.username):\(registry.password)")
	}
}`),
					},
					data: {
						".dockerconfigjson": cue("json.Marshal(registryData)"),
					},
				},
				apply: all(cue("kube.#Apply"), {
					$params: {
						value: {
							apiVersion: "v1",
							kind: "Secret",
							[If(and(not(p.type.isSet()), eq(p.kind, "docker-registry")))]: {
								type: "kubernetes.io/dockerconfigjson",
							},
							[If(p.type.isSet())]: {
								type: p.type,
							},
							metadata: {
								namespace: cue("*context.namespace | string"),
								name: p.secretName,
								[If(p.namespace.isSet())]: {
									namespace: p.namespace,
								},
							},
							stringData: cue("data"),
						},
						cluster: p.cluster,
					},
				}),
			},
		},
	},
}));
