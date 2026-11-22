// export2secret, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val exportCluster = def("ExportCluster")
private val data = local("data")
private val registry = local("registry")
private val registryData = local("registryData")

/** export2secret publishes export2secret. */
fun export2secret(): String = defineWorkflowStep(
	name = "export2secret",
	imports = listOf("vela/kube"),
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
		"data" to paramOf(obj()).describe("Specify the data of secret"),
		"cluster" to all(exportCluster, obj(
			"description" to "Specify the cluster of the secret",
		)),
		"kind" to t.enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
		"dockerRegistry" to paramOf(obj(
			Doc("username") to usage("Specify the username of the docker registry"),
			"username" to stringType,
			Doc("password") to usage("Specify the password of the docker registry"),
			"password" to stringType,
			Doc("server") to usage("Specify the server of the docker registry"),
			"server" to stringType.default("https://index.docker.io/v1/"),
		)).describe("Specify the docker data").optional(),
	)),
	run = obj(
		"secret" to obj(
			"data" to oneOf(obj()).default(p("data")),
			If(and(eq(p("kind"), "docker-registry"), p("dockerRegistry").isSet())) to obj(
				Let("registry") to p("dockerRegistry"),
				"registryData" to obj(
					"auths" to obj(
						key(fmt("{}", registry["server"])) to obj(
							"username" to registry["username"],
							"password" to registry["password"],
							"auth" to base64.encode(null, fmt("{}:{}", registry["username"], registry["password"])),
						),
					),
				),
				"data" to obj(
					".dockerconfigjson" to json.marshal(registryData),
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
