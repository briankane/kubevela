"""export2secret, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)
from vela_definitions.providers import KubeApply, KubeApplyParams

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
			"secret": {
				"data": cue("*params.data.value | {}"),
				If(and_(eq(p.kind, "docker-registry"), p.dockerRegistry.is_set())): {
					Let("registry"): p.dockerRegistry,
					"registryData": {
						"auths": cue(r'''{
	"\(registry.server)": {
		username: registry.username
		password: registry.password
		auth:     base64.Encode(null, "\(registry.username):\(registry.password)")
	}
}'''),
					},
					"data": {
						".dockerconfigjson": cue("json.Marshal(registryData)"),
					},
				},
				"apply": call(KubeApply, KubeApplyParams(
					value={
						"apiVersion": "v1",
						"kind": "Secret",
						If(and_(not_(p.type.is_set()), eq(p.kind, "docker-registry"))): {
							"type": "kubernetes.io/dockerconfigjson",
						},
						If(p.type.is_set()): {
							"type": p.type,
						},
						"metadata": {
							"namespace": cue("*context.namespace | string"),
							"name": p.secretName,
							If(p.namespace.is_set()): {
								"namespace": p.namespace,
							},
						},
						"stringData": cue("data"),
					},
					cluster=p.cluster,
				)),
			},
		},
	},
	imports=["encoding/base64", "encoding/json", "vela/kube"],
	helpers={
		"#ExportCluster": all_of(cue("definition.#Parameter"), {
			"type": cue("string"),
			"default": "",
		}),
	},
))
