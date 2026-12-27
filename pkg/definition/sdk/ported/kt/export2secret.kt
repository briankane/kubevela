// export2secret, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

private val exportCluster = def("ExportCluster")
private val place = hidden("place")
private val at_ = local("at")
private val data = local("data")
private val registry = local("registry")
private val registryData = local("registryData")

/** export2secret publishes export2secret. */
fun export2secret(): String = defineWorkflowStep(
	name = "export2secret",
	imports = listOf("vela/kube"),
	helpers = obj(
		exportCluster to parameterSchema.with(obj(
			"type" to stringType,
			"default" to "",
		)),
	),
	description = "Export data to Kubernetes Secret in your workflow.",
	params = decl(obj(
		"secretName" to t.string().describe("Specify the name of the secret"),
		"environment" to t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"namespace" to t.string().describe("Specify the namespace of the secret").optional(),
		"type" to t.string().describe("Specify the type of the secret").optional(),
		"data" to paramOf(obj()).describe("Specify the data of secret"),
		"cluster" to exportCluster.with(obj(
			"description" to "Specify the cluster of the secret",
		)),
		"kind" to t.enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
		"dockerRegistry" to paramOf(obj(
			"username" to marked(stringType).usage("Specify the username of the docker registry"),
			"password" to marked(stringType).usage("Specify the password of the docker registry"),
			"server" to marked(stringType.default("https://index.docker.io/v1/")).usage("Specify the server of the docker registry"),
		)).describe("Specify the docker data").optional(),
	)),
	category = "Resource Management",
	idempotent = true,
	run = obj(
		// The environment's namespace and cluster, or those given.
		place to obj(
			If(p("environment").isUnset()) to obj(
				"namespace" to orElse(p("namespace"), ctx["namespace"]),
				"cluster" to p("cluster"),
			),
			If(p("environment").isSet()) to obj(
				Let("at") to orElse(at(ctx["project", "environments"], p("environment")), fail(fmt("the project has no environment {}", p("environment")))),
				"namespace" to at_["namespace"],
				"cluster" to firstOf(onlyIf(and(eq(p("cluster"), ""), eq(len(at_["clusters"]), 1)), at(at_["clusters"], 0)), onlyIf(eq(p("cluster"), ""), fail(fmt("environment {} is on several clusters: set cluster", p("environment")))), onlyIf(list.contains(at_["clusters"], p("cluster")), p("cluster")), fail(fmt("environment {} is not on cluster {}", p("environment"), p("cluster")))),
			),
		),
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
			"apply" to call(KubeApply.of(::SecretRef), KubeApplyParamsOf<Secret>(
				cluster = place["cluster"],
				value = As<Secret>(secret(obj(
					If(and(p("type").isUnset(), eq(p("kind"), "docker-registry"))) to obj(
						"type" to "kubernetes.io/dockerconfigjson",
					),
					If(p("type").isSet()) to obj(
						"type" to p("type"),
					),
					"metadata" to obj(
						"name" to p("secretName"),
						"namespace" to place["namespace"],
					),
					"stringData" to data,
				))),
			)),
		),
	),
)
