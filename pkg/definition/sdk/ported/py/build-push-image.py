"""build-push-image, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, clauses, context, cue, decl,
                                     def_, each, eq, local, ne, not_, one_of, optional, or_, param_of, param_refs,
                                     raw_param, string_type, usage)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import pod
from vela_definitions.stdlib import strings
from vela_definitions.providers import BuiltinConditionalWait, KubeApply, KubeApplyParams, KubeRead, KubeReadParams, UtilLog, UtilLogParams

p = param_refs()
ctx = context()
git = def_("Git")
address = local("address")
arg = local("arg")
build = local("build")
creds = local("creds")
pod_ = local("pod")
read = local("read")
url = local("url")

print(define_workflow_step(
	"build-push-image",
	imports=["vela/builtin", "vela/kube", "vela/util"],
	helpers={
		# #Git is a build context in a branch of a git repository.
		git: {
			"git": string_type,
			"branch": string_type.default("master"),
		},
	},
	description="Build and push image from git url",
	alias="",
	attributes={},
	category="CI Integration",
	params=decl({
		"kanikoExecutor": string().describe("Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37").default("ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"),
		"context": param_of(one_of(git, string_type)).describe("Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"),
		"dockerfile": string().describe("Specify the dockerfile").default("./Dockerfile"),
		"image": string().describe("Specify the image"),
		"platform": string().describe("Specify the platform to build").optional(),
		"buildArgs": list_of(string()).describe("Specify the build args").optional(),
		"credentials": param_of({
	Doc(optional("git")): usage("Specify the credentials to access git"),
	optional("git"): {
		Doc("name"): usage("Specify the secret name"),
		"name": string_type,
		Doc("key"): usage("Specify the secret key"),
		"key": string_type,
	},
	Doc(optional("image")): usage("Specify the credentials to access image registry"),
	optional("image"): {
		Doc("name"): usage("Specify the secret name"),
		"name": string_type,
		Doc("key"): usage("Specify the secret key"),
		"key": string_type.default(".dockerconfigjson"),
	},
}).describe("Specify the credentials to access git and image registry").optional(),
		"verbosity": enum("panic", "fatal", "error", "warn", "debug", "trace", "info").describe("Specify the verbosity level").default("info"),
	}),
	run={
		Let("build"): p.context,
		Let("creds"): p.credentials,
		Let("pod"): fmt("{}-{}-kaniko", ctx.name, ctx.stepSessionID),
		"url": {
			If(build.git.is_set()): {
				"address": strings.trim_prefix(build.git, "git://"),
				"value": fmt("git://{}#refs/heads/{}", address, build.branch),
			},
			If(not_(build.git.is_set())): {
				"value": build,
			},
		},
		"kaniko": call(KubeApply, KubeApplyParams(
			value=pod({
				"metadata": {
					"name": pod_,
					"namespace": ctx.namespace,
				},
				"spec": {
					"containers": [
						{
							"args": [
								fmt("--dockerfile={}", p.dockerfile),
								fmt("--context={}", url.value),
								fmt("--destination={}", p.image),
								fmt("--verbosity={}", p.verbosity),
								each(If(p.platform.is_set()), fmt("--customPlatform={}", p.platform)),
								each(clauses(If(p.buildArgs.is_set()), For("arg", p.buildArgs)), fmt("--build-arg={}", arg)),
							],
							"image": p.kanikoExecutor,
							"name": "kaniko",
							clauses(If(creds.is_set()), If(creds.image.is_set())): {
								"volumeMounts": [
									{
										"mountPath": "/kaniko/.docker/",
										"name": creds.image.name,
									},
								],
							},
							clauses(If(creds.is_set()), If(creds.git.is_set())): {
								"env": [
									{
										"name": "GIT_TOKEN",
										"valueFrom": {
											"secretKeyRef": {
												"key": creds.git.key,
												"name": creds.git.name,
											},
										},
									},
								],
							},
						},
					],
					clauses(If(creds.is_set()), If(creds.image.is_set())): {
						"volumes": [
							{
								"name": creds.image.name,
								"secret": {
									"defaultMode": 420,
									"items": [
										{
											"key": creds.image.key,
											"path": "config.json",
										},
									],
									"secretName": creds.image.name,
								},
							},
						],
					},
					"restartPolicy": "Never",
				},
			}),
		)),
		"log": call(UtilLog, UtilLogParams(
			source={
				"resources": [
					{
						"name": pod_,
						"namespace": ctx.namespace,
					},
				],
			},
		)),
		"read": call(KubeRead, KubeReadParams(
			value=pod({
				"metadata": {
					"name": pod_,
					"namespace": ctx.namespace,
				},
			}),
		)),
		"wait": all_of(BuiltinConditionalWait, {
			If(read["$returns"].value.status.is_set()): {
				"$params": {
					"continue": eq(read["$returns"].value.status.phase, "Succeeded"),
				},
			},
		}),
	},
))
