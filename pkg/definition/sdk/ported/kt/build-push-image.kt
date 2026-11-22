// build-push-image, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val git = def("Git")
private val address = local("address")
private val arg = local("arg")
private val build = local("build")
private val creds = local("creds")
private val pod_ = local("pod")
private val read = local("read")
private val url = local("url")

/** buildPushImage publishes build-push-image. */
fun buildPushImage(): String = defineWorkflowStep(
	name = "build-push-image",
	imports = listOf("vela/builtin", "vela/kube", "vela/util"),
	helpers = obj(
		// #Git is a build context in a branch of a git repository.
		git to obj(
			"git" to stringType,
			"branch" to stringType.default("master"),
		),
	),
	description = "Build and push image from git url",
	alias = "",
	attributes = obj(),
	category = "CI Integration",
	params = decl(obj(
		"kanikoExecutor" to t.string().describe("Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37").default("ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"),
		"context" to paramOf(oneOf(git, stringType)).describe("Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"),
		"dockerfile" to t.string().describe("Specify the dockerfile").default("./Dockerfile"),
		"image" to t.string().describe("Specify the image"),
		"platform" to t.string().describe("Specify the platform to build").optional(),
		"buildArgs" to t.list(t.string()).describe("Specify the build args").optional(),
		"credentials" to paramOf(obj(
			Doc(optional("git")) to usage("Specify the credentials to access git"),
			optional("git") to obj(
				Doc("name") to usage("Specify the secret name"),
				"name" to stringType,
				Doc("key") to usage("Specify the secret key"),
				"key" to stringType,
			),
			Doc(optional("image")) to usage("Specify the credentials to access image registry"),
			optional("image") to obj(
				Doc("name") to usage("Specify the secret name"),
				"name" to stringType,
				Doc("key") to usage("Specify the secret key"),
				"key" to stringType.default(".dockerconfigjson"),
			),
		)).describe("Specify the credentials to access git and image registry").optional(),
		"verbosity" to t.enum("panic", "fatal", "error", "warn", "debug", "trace", "info").describe("Specify the verbosity level").default("info"),
	)),
	run = obj(
		Let("build") to p("context"),
		Let("creds") to p("credentials"),
		Let("pod") to fmt("{}-{}-kaniko", ctx["name"], ctx["stepSessionID"]),
		"url" to obj(
			If(build["git"].isSet()) to obj(
				"address" to strings.trimPrefix(build["git"], "git://"),
				"value" to fmt("git://{}#refs/heads/{}", address, build["branch"]),
			),
			If(not(build["git"].isSet())) to obj(
				"value" to build,
			),
		),
		"kaniko" to call(KubeApply, KubeApplyParams(
			value = As<Map<String, Val<Any?>>>(pod(obj(
				"metadata" to obj(
					"name" to pod_,
					"namespace" to ctx["namespace"],
				),
				"spec" to obj(
					"containers" to arr(
						obj(
							"args" to arr(
								fmt("--dockerfile={}", p("dockerfile")),
								fmt("--context={}", url["value"]),
								fmt("--destination={}", p("image")),
								fmt("--verbosity={}", p("verbosity")),
								each(If(p("platform").isSet()), fmt("--customPlatform={}", p("platform"))),
								each(clauses(If(p("buildArgs").isSet()), For("arg", p("buildArgs"))), fmt("--build-arg={}", arg)),
							),
							"image" to p("kanikoExecutor"),
							"name" to "kaniko",
							clauses(If(creds.isSet()), If(creds["image"].isSet())) to obj(
								"volumeMounts" to arr(
									obj(
										"mountPath" to "/kaniko/.docker/",
										"name" to creds["image"]["name"],
									),
								),
							),
							clauses(If(creds.isSet()), If(creds["git"].isSet())) to obj(
								"env" to arr(
									obj(
										"name" to "GIT_TOKEN",
										"valueFrom" to obj(
											"secretKeyRef" to obj(
												"key" to creds["git"]["key"],
												"name" to creds["git"]["name"],
											),
										),
									),
								),
							),
						),
					),
					clauses(If(creds.isSet()), If(creds["image"].isSet())) to obj(
						"volumes" to arr(
							obj(
								"name" to creds["image"]["name"],
								"secret" to obj(
									"defaultMode" to 420,
									"items" to arr(
										obj(
											"key" to creds["image"]["key"],
											"path" to "config.json",
										),
									),
									"secretName" to creds["image"]["name"],
								),
							),
						),
					),
					"restartPolicy" to "Never",
				),
			))),
		)),
		"log" to call(UtilLog, UtilLogParams(
			source = As<Any?>(obj(
				"resources" to arr(
					obj(
						"name" to pod_,
						"namespace" to ctx["namespace"],
					),
				),
			)),
		)),
		"read" to call(KubeRead, KubeReadParams(
			value = As<Map<String, Val<Any?>>>(pod(obj(
				"metadata" to obj(
					"name" to pod_,
					"namespace" to ctx["namespace"],
				),
			))),
		)),
		"wait" to all(BuiltinConditionalWait, obj(
			If(read["\$returns"]["value"]["status"].isSet()) to obj(
				"\$params" to obj(
					"continue" to eq(read["\$returns"]["value"]["status"]["phase"], "Succeeded"),
				),
			),
		)),
	),
)
