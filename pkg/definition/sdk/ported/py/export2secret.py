"""export2secret, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"export2secret",
	{
		"description": "Export data to Kubernetes Secret in your workflow.",
		"category": "Resource Management",
		"params": decl({
			"secretName": string().describe("Specify the name of the secret"),
			"namespace": string().describe("Specify the namespace of the secret").optional(),
			"type": string().describe("Specify the type of the secret").optional(),
			"data": cue_type("{}").describe("Specify the data of secret"),
			"cluster": raw_param("#ExportCluster \u0026 {description: \"Specify the cluster of the secret\"}"),
			"kind": enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
			"dockerRegistry": cue_type(r'''{
	// +usage=Specify the username of the docker registry
	username: string
	// +usage=Specify the password of the docker registry
	password: string
	// +usage=Specify the server of the docker registry
	server: *"https://index.docker.io/v1/" | string
}''').describe("Specify the docker data").optional(),
		}),
		"run": {
			"secret": cue(r'''{
	data: *params.data.value | {}
	if params.kind.value == "docker-registry" && params.dockerRegistry.value != _|_ {
		let registry = params.dockerRegistry.value
		registryData: auths: "\(registry.server)": {
			username: registry.username
			password: registry.password
			auth:     base64.Encode(null, "\(registry.username):\(registry.password)")
		}
		data: ".dockerconfigjson": json.Marshal(registryData)
	}
	apply: kube.#Apply & {
		$params: {
			value: {
				apiVersion: "v1"
				kind:       "Secret"
				if params.type.value == _|_ && params.kind.value == "docker-registry" {
					type: "kubernetes.io/dockerconfigjson"
				}
				if params.type.value != _|_ {
					type: params.type.value
				}
				metadata: {
					namespace: *context.namespace | string
					name:      params.secretName.value
					if params.namespace.value != _|_ {
						namespace: params.namespace.value
					}
				}
				stringData: data
			}
			cluster: params.cluster.value
		}
	}
}'''),
		},
	},
	imports=["encoding/base64", "encoding/json", "vela/kube"],
	prelude=r'''#ExportCluster: definition.#Parameter & {type: string, default: ""}
''',
))
