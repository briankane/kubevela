"""build-push-image, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, fmt, list_of, string
from vela_definitions.define import (If, Let, call, context, decl, def_, eq, list_for, local, marked, one_of, only_if,
                                     optional, param_of, param_refs, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import pod
from vela_definitions.stdlib import strings
from vela_definitions.k8s import PodRef
from vela_definitions.providers import BuiltinConditionalWait, KubeApply, KubeApplyParamsOf, KubeRead, KubeReadParamsOf, UtilLog, UtilLogParams

p = param_refs()
ctx = context()
git = def_("Git")
address = local("address")
build = local("build")
creds = local("creds")
pod_ = local("pod")
read = KubeRead.of(PodRef).result("read")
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
	params=decl({
		"kanikoExecutor": string().describe("Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37").default("ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"),
		"context": param_of(one_of(git, string_type)).describe("Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"),
		"dockerfile": string().describe("Specify the dockerfile").default("./Dockerfile"),
		"image": string().describe("Specify the image"),
		"platform": string().describe("Specify the platform to build").optional(),
		"buildArgs": list_of(string()).describe("Specify the build args").optional(),
		"credentials": param_of({
	optional("git"): marked({
		"name": marked(string_type).usage("Specify the secret name"),
		"key": marked(string_type).usage("Specify the secret key"),
	}).usage("Specify the credentials to access git"),
	optional("image"): marked({
		"name": marked(string_type).usage("Specify the secret name"),
		"key": marked(string_type.default(".dockerconfigjson")).usage("Specify the secret key"),
	}).usage("Specify the credentials to access image registry"),
}).describe("Specify the credentials to access git and image registry").optional(),
		"verbosity": enum("panic", "fatal", "error", "warn", "debug", "trace", "info").describe("Specify the verbosity level").default("info"),
	}),
	attributes={},
	category="CI Integration",
	idempotent=False,
	run={
		Let("build"): p.context,
		Let("creds"): p.credentials,
		Let("pod"): fmt("{}-{}-kaniko", ctx.name, ctx.stepSessionID),
		"url": {
			If(build.git.is_set()): {
				"address": strings.trim_prefix(build.git, "git://"),
				"value": fmt("git://{}#refs/heads/{}", address, build.branch),
			},
			If(build.git.is_unset()): {
				"value": build,
			},
		},
		"kaniko": call(KubeApply.of(PodRef), KubeApplyParamsOf(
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
								only_if(p.platform.is_set(), fmt("--customPlatform={}", p.platform)),
								only_if(p.buildArgs.is_set(), list_for(p.buildArgs, lambda buildArg: fmt("--build-arg={}", buildArg))),
							],
							"image": p.kanikoExecutor,
							"name": "kaniko",
							If(creds.is_set()): {
								If(creds.image.is_set()): {
									"volumeMounts": [
										{
											"mountPath": "/kaniko/.docker/",
											"name": creds.image.name,
										},
									],
								},
								If(creds.git.is_set()): {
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
						},
					],
					If(creds.is_set()): {
						If(creds.image.is_set()): {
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
		"read": call(KubeRead.of(PodRef), KubeReadParamsOf(
			value=pod({
				"metadata": {
					"name": pod_,
					"namespace": ctx.namespace,
				},
			}),
		)),
		"wait": BuiltinConditionalWait.with_({
			If(read.returns().value.status.is_set()): {
				"$params": {
					"continue": eq(read.returns().value.status.phase, "Succeeded"),
				},
			},
		}),
	},
))
