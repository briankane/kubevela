// export2secret, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val exportCluster = def("ExportCluster")
private val data = local("data")

/** export2secret publishes export2secret. */
fun export2secret(): String = defineWorkflowStep(
	name = "export2secret",
	imports = listOf("encoding/base64", "encoding/json", "vela/kube"),
	helpers = obj(
		exportCluster to all(parameterSchema, obj(
			"type" to stringType,
			"default" to "",
		)),
	),
	description = "Export data to Kubernetes Secret in your workflow.",
	category = "Resource Management",
	params = decl(obj(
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
	run = obj(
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
				value = As<Map<String, Val<Any?>>>(secret(obj(
					If(and(not(p("type").isSet()), eq(p("kind"), "docker-registry"))) to obj(
						"type" to "kubernetes.io/dockerconfigjson",
					),
					If(p("type").isSet()) to obj(
						"type" to p("type"),
					),
					"metadata" to obj(
						"namespace" to stringType.default(ctx["namespace"]),
						"name" to p("secretName"),
						If(p("namespace").isSet()) to obj(
							"namespace" to p("namespace"),
						),
					),
					"stringData" to data,
				))),
				cluster = p("cluster"),
			)),
		),
	),
)
