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
			"url": cue(r'''{
	if build.git != _|_ {
		address: strings.TrimPrefix(build.git, "git://")
		value:   "git://\(address)#refs/heads/\(build.branch)"
	}
	if build.git == _|_ {
		value: build
	}
}'''),
			"kaniko": cue(r'''kube.#Apply & {
	$params: value: {
		apiVersion: "v1"
		kind:       "Pod"
		metadata: {
			name:      pod
			namespace: context.namespace
		}
		spec: {
			containers: [{
				args: [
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
				]
				image: params.kanikoExecutor.value
				name:  "kaniko"
				if creds != _|_ if creds.image != _|_ {
					volumeMounts: [{
						mountPath: "/kaniko/.docker/"
						name:      creds.image.name
					}]
				}
				if creds != _|_ if creds.git != _|_ {
					env: [{
						name: "GIT_TOKEN"
						valueFrom: secretKeyRef: {
							key:  creds.git.key
							name: creds.git.name
						}
					}]
				}
			}]
			if creds != _|_ if creds.image != _|_ {
				volumes: [{
					name: creds.image.name
					secret: {
						defaultMode: 420
						items: [{
							key:  creds.image.key
							path: "config.json"
						}]
						secretName: creds.image.name
					}
				}]
			}
			restartPolicy: "Never"
		}
	}
}'''),
			"log": cue(r'''util.#Log & {
	$params: source: resources: [{
		name:      pod
		namespace: context.namespace
	}]
}'''),
			"read": cue(r'''kube.#Read & {
	$params: value: {
		apiVersion: "v1"
		kind:       "Pod"
		metadata: {
			name:      pod
			namespace: context.namespace
		}
	}
}'''),
			"wait": cue(r'''builtin.#ConditionalWait & {
	if read.$returns.value.status != _|_ {
		$params: continue: read.$returns.value.status.phase == "Succeeded"
	}
}'''),
		},
	},
	imports=["strings", "vela/builtin", "vela/kube", "vela/util"],
	prelude=r'''// #Git is a build context in a branch of a git repository.
#Git: {
	git:    string
	branch: *"master" | string
}
''',
))
