// build-push-image, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** buildPushImage publishes build-push-image. */
fun buildPushImage(): String = define(
	kind = "workflow-step",
	name = "build-push-image",
	imports = listOf("strings", "vela/builtin", "vela/kube", "vela/util"),
	helpers = obj(
		// #Git is a build context in a branch of a git repository.
		"#Git" to obj(
			"git" to cue("string"),
			"branch" to cue("*\"master\" | string"),
		),
	),
	spec = obj(
		"description" to "Build and push image from git url",
		"alias" to "",
		"attributes" to obj(),
		"category" to "CI Integration",
		"params" to decl(obj(
			"kanikoExecutor" to t.string().describe("Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37").default("ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"),
			"context" to t.cue("#Git | string").describe("Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"),
			"dockerfile" to t.string().describe("Specify the dockerfile").default("./Dockerfile"),
			"image" to t.string().describe("Specify the image"),
			"platform" to t.string().describe("Specify the platform to build").optional(),
			"buildArgs" to t.list(t.string()).describe("Specify the build args").optional(),
			"credentials" to t.cue("""{
	// +usage=Specify the credentials to access git
	git?: {
		// +usage=Specify the secret name
		name: string
		// +usage=Specify the secret key
		key: string
	}
	// +usage=Specify the credentials to access image registry
	image?: {
		// +usage=Specify the secret name
		name: string
		// +usage=Specify the secret key
		key: *".dockerconfigjson" | string
	}
}""").describe("Specify the credentials to access git and image registry").optional(),
			"verbosity" to t.enum("panic", "fatal", "error", "warn", "debug", "trace", "info").describe("Specify the verbosity level").default("info"),
		)),
		"run" to obj(
			Let("build") to p("context"),
			Let("creds") to p("credentials"),
			Let("pod") to cue("\"\\(context.name)-\\(context.stepSessionID)-kaniko\""),
			"url" to obj(
				If(cue("build.git").isSet()) to obj(
					"address" to cue("strings.TrimPrefix(build.git, \"git://\")"),
					"value" to cue("\"git://\\(address)#refs/heads/\\(build.branch)\""),
				),
				If(not(cue("build.git").isSet())) to obj(
					"value" to cue("build"),
				),
			),
			"kaniko" to call(KubeApply, KubeApplyParams(
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "v1",
					"kind" to "Pod",
					"metadata" to obj(
						"name" to cue("pod"),
						"namespace" to ctx["namespace"],
					),
					"spec" to obj(
						"containers" to arr(
							obj(
								"args" to cue("""[
	"--dockerfile=\(params.dockerfile.value)",
	"--context=\(url.value)",
	"--destination=\(params.image.value)",
	"--verbosity=\(params.verbosity.value)",
	if params.platform.value != _|_ {
		"--customPlatform=\(params.platform.value)"
	},
	if params.buildArgs.value != _|_ for arg in params.buildArgs.value {
		"--build-arg=\(arg)"
	},
]"""),
								"image" to p("kanikoExecutor"),
								"name" to "kaniko",
								Clause("if creds != _|_ if creds.image != _|_") to obj(
									"volumeMounts" to arr(
										obj(
											"mountPath" to "/kaniko/.docker/",
											"name" to cue("creds.image.name"),
										),
									),
								),
								Clause("if creds != _|_ if creds.git != _|_") to obj(
									"env" to arr(
										obj(
											"name" to "GIT_TOKEN",
											"valueFrom" to obj(
												"secretKeyRef" to obj(
													"key" to cue("creds.git.key"),
													"name" to cue("creds.git.name"),
												),
											),
										),
									),
								),
							),
						),
						Clause("if creds != _|_ if creds.image != _|_") to obj(
							"volumes" to arr(
								obj(
									"name" to cue("creds.image.name"),
									"secret" to obj(
										"defaultMode" to 420,
										"items" to arr(
											obj(
												"key" to cue("creds.image.key"),
												"path" to "config.json",
											),
										),
										"secretName" to cue("creds.image.name"),
									),
								),
							),
						),
						"restartPolicy" to "Never",
					),
				)),
			)),
			"log" to call(UtilLog, UtilLogParams(
				source = As<Any?>(obj(
					"resources" to arr(
						obj(
							"name" to cue("pod"),
							"namespace" to ctx["namespace"],
						),
					),
				)),
			)),
			"read" to call(KubeRead, KubeReadParams(
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "v1",
					"kind" to "Pod",
					"metadata" to obj(
						"name" to cue("pod"),
						"namespace" to ctx["namespace"],
					),
				)),
			)),
			"wait" to all(cue("builtin.#ConditionalWait"), obj(
				If(cue("read.\$returns.value.status").isSet()) to obj(
					"\$params" to obj(
						"continue" to eq(cue("read.\$returns.value.status.phase"), "Succeeded"),
					),
				),
			)),
		),
	),
)
