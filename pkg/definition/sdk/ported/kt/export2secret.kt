// export2secret, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** export2secret publishes export2secret. */
fun export2secret(): String = define(
	kind = "workflow-step",
	name = "export2secret",
	imports = listOf("encoding/base64", "encoding/json", "vela/kube"),
	helpers = obj(
		"#ExportCluster" to all(cue("definition.#Parameter"), obj(
			"type" to cue("string"),
			"default" to "",
		)),
	),
	spec = obj(
		"description" to "Export data to Kubernetes Secret in your workflow.",
		"category" to "Resource Management",
		"params" to decl(obj(
			"secretName" to t.string().describe("Specify the name of the secret"),
			"namespace" to t.string().describe("Specify the namespace of the secret").optional(),
			"type" to t.string().describe("Specify the type of the secret").optional(),
			"data" to t.cue("{}").describe("Specify the data of secret"),
			"cluster" to rawParam("#ExportCluster & {description: \"Specify the cluster of the secret\"}"),
			"kind" to t.enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
			"dockerRegistry" to t.cue("""{
	// +usage=Specify the username of the docker registry
	username: string
	// +usage=Specify the password of the docker registry
	password: string
	// +usage=Specify the server of the docker registry
	server: *"https://index.docker.io/v1/" | string
}""").describe("Specify the docker data").optional(),
		)),
		"run" to obj(
			"secret" to obj(
				"data" to cue("*params.data.value | {}"),
				If(and(eq(p("kind"), "docker-registry"), p("dockerRegistry").isSet())) to obj(
					Let("registry") to p("dockerRegistry"),
					"registryData" to obj(
						"auths" to cue("""{
	"\(registry.server)": {
		username: registry.username
		password: registry.password
		auth:     base64.Encode(null, "\(registry.username):\(registry.password)")
	}
}"""),
					),
					"data" to obj(
						".dockerconfigjson" to cue("json.Marshal(registryData)"),
					),
				),
				"apply" to call(KubeApply, KubeApplyParams(
					value = As<Map<String, Val<Any?>>>(obj(
						"apiVersion" to "v1",
						"kind" to "Secret",
						If(and(not(p("type").isSet()), eq(p("kind"), "docker-registry"))) to obj(
							"type" to "kubernetes.io/dockerconfigjson",
						),
						If(p("type").isSet()) to obj(
							"type" to p("type"),
						),
						"metadata" to obj(
							"namespace" to cue("*context.namespace | string"),
							"name" to p("secretName"),
							If(p("namespace").isSet()) to obj(
								"namespace" to p("namespace"),
							),
						),
						"stringData" to cue("data"),
					)),
					cluster = p("cluster"),
				)),
			),
		),
	),
)
