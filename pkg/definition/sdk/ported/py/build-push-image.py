"""build-push-image, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"build-push-image",
	{
		"description": "Build and push image from git url",
		"alias": "",
		"attributes": {},
		"category": "CI Integration",
		"params": decl({
			"kanikoExecutor": string().describe("Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37").default("ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"),
			"context": cue_type("#Git | string").describe("Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"),
			"dockerfile": string().describe("Specify the dockerfile").default("./Dockerfile"),
			"image": string().describe("Specify the image"),
			"platform": string().describe("Specify the platform to build").optional(),
			"buildArgs": list_of(string()).describe("Specify the build args").optional(),
			"credentials": cue_type(r'''{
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
}''').describe("Specify the credentials to access git and image registry").optional(),
			"verbosity": enum("panic", "fatal", "error", "warn", "debug", "trace", "info").describe("Specify the verbosity level").default("info"),
		}),
		"run": {
			Let("build"): p.context,
			Let("creds"): p.credentials,
			Let("pod"): cue("\"\\(context.name)-\\(context.stepSessionID)-kaniko\""),
			"url": {
				If(cue("build.git").is_set()): {
					"address": cue("strings.TrimPrefix(build.git, \"git://\")"),
					"value": cue("\"git://\\(address)#refs/heads/\\(build.branch)\""),
				},
				If(not_(cue("build.git").is_set())): {
					"value": cue("build"),
				},
			},
			"kaniko": all_of(cue("kube.#Apply"), {
				"$params": {
					"value": {
						"apiVersion": "v1",
						"kind": "Pod",
						"metadata": {
							"name": cue("pod"),
							"namespace": ctx.namespace,
						},
						"spec": {
							"containers": [
								{
									"args": cue(r'''[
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
]'''),
									"image": p.kanikoExecutor,
									"name": "kaniko",
									Clause("if creds != _|_ if creds.image != _|_"): {
										"volumeMounts": [
											{
												"mountPath": "/kaniko/.docker/",
												"name": cue("creds.image.name"),
											},
										],
									},
									Clause("if creds != _|_ if creds.git != _|_"): {
										"env": [
											{
												"name": "GIT_TOKEN",
												"valueFrom": {
													"secretKeyRef": {
														"key": cue("creds.git.key"),
														"name": cue("creds.git.name"),
													},
												},
											},
										],
									},
								},
							],
							Clause("if creds != _|_ if creds.image != _|_"): {
								"volumes": [
									{
										"name": cue("creds.image.name"),
										"secret": {
											"defaultMode": 420,
											"items": [
												{
													"key": cue("creds.image.key"),
													"path": "config.json",
												},
											],
											"secretName": cue("creds.image.name"),
										},
									},
								],
							},
							"restartPolicy": "Never",
						},
					},
				},
			}),
			"log": all_of(cue("util.#Log"), {
				"$params": {
					"source": {
						"resources": [
							{
								"name": cue("pod"),
								"namespace": ctx.namespace,
							},
						],
					},
				},
			}),
			"read": all_of(cue("kube.#Read"), {
				"$params": {
					"value": {
						"apiVersion": "v1",
						"kind": "Pod",
						"metadata": {
							"name": cue("pod"),
							"namespace": ctx.namespace,
						},
					},
				},
			}),
			"wait": all_of(cue("builtin.#ConditionalWait"), {
				If(cue("read.$returns.value.status").is_set()): {
					"$params": {
						"continue": eq(cue("read.$returns.value.status.phase"), "Succeeded"),
					},
				},
			}),
		},
	},
	imports=["strings", "vela/builtin", "vela/kube", "vela/util"],
	prelude={
		# #Git is a build context in a branch of a git repository.
		"#Git": {
			"git": cue("string"),
			"branch": cue("*\"master\" | string"),
		},
	},
))
