// build-push-image, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// build_push_image publishes build-push-image.
pub fn build_push_image() -> String {
	Def {
		kind: "workflow-step",
		name: "build-push-image",
		imports: vec!["strings", "vela/builtin", "vela/kube", "vela/util"],
		helpers: Some(obj! {
			// #Git is a build context in a branch of a git repository.
			"#Git" => obj! {
				"git" => cue("string"),
				"branch" => cue("*\"master\" | string"),
			},
		}),
		spec: obj! {
			"description" => "Build and push image from git url",
			"alias" => "",
			"attributes" => obj! {},
			"category" => "CI Integration",
			"params" => decl(obj! {
				"kanikoExecutor" => t::string().describe("Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37").default("ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"),
				"context" => t::cue("#Git | string").describe("Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"),
				"dockerfile" => t::string().describe("Specify the dockerfile").default("./Dockerfile"),
				"image" => t::string().describe("Specify the image"),
				"platform" => t::string().describe("Specify the platform to build").optional(),
				"buildArgs" => t::list(t::string()).describe("Specify the build args").optional(),
				"credentials" => t::cue(r#"{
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
}"#).describe("Specify the credentials to access git and image registry").optional(),
				"verbosity" => t::one_of(&["panic", "fatal", "error", "warn", "debug", "trace", "info"]).describe("Specify the verbosity level").default("info"),
			}),
			"run" => obj! {
				Let("build") => p("context"),
				Let("creds") => p("credentials"),
				Let("pod") => cue("\"\\(context.name)-\\(context.stepSessionID)-kaniko\""),
				"url" => obj! {
					If(cue("build.git").is_set()) => obj! {
						"address" => cue("strings.TrimPrefix(build.git, \"git://\")"),
						"value" => cue("\"git://\\(address)#refs/heads/\\(build.branch)\""),
					},
					If(not(cue("build.git").is_set())) => obj! {
						"value" => cue("build"),
					},
				},
				"kaniko" => call(KUBE_APPLY, KubeApplyParams {
					value: as_val(obj! {
						"apiVersion" => "v1",
						"kind" => "Pod",
						"metadata" => obj! {
							"name" => cue("pod"),
							"namespace" => ctx().get("namespace"),
						},
						"spec" => obj! {
							"containers" => arr![
								obj! {
									"args" => cue(r#"[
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
]"#),
									"image" => p("kanikoExecutor"),
									"name" => "kaniko",
									Clause("if creds != _|_ if creds.image != _|_") => obj! {
										"volumeMounts" => arr![
											obj! {
												"mountPath" => "/kaniko/.docker/",
												"name" => cue("creds.image.name"),
											},
										],
									},
									Clause("if creds != _|_ if creds.git != _|_") => obj! {
										"env" => arr![
											obj! {
												"name" => "GIT_TOKEN",
												"valueFrom" => obj! {
													"secretKeyRef" => obj! {
														"key" => cue("creds.git.key"),
														"name" => cue("creds.git.name"),
													},
												},
											},
										],
									},
								},
							],
							Clause("if creds != _|_ if creds.image != _|_") => obj! {
								"volumes" => arr![
									obj! {
										"name" => cue("creds.image.name"),
										"secret" => obj! {
											"defaultMode" => 420,
											"items" => arr![
												obj! {
													"key" => cue("creds.image.key"),
													"path" => "config.json",
												},
											],
											"secretName" => cue("creds.image.name"),
										},
									},
								],
							},
							"restartPolicy" => "Never",
						},
					}),
					..Default::default()
				}),
				"log" => call(UTIL_LOG, UtilLogParams {
					source: as_val(obj! {
						"resources" => arr![
							obj! {
								"name" => cue("pod"),
								"namespace" => ctx().get("namespace"),
							},
						],
					}),
					..Default::default()
				}),
				"read" => call(KUBE_READ, KubeReadParams {
					value: as_val(obj! {
						"apiVersion" => "v1",
						"kind" => "Pod",
						"metadata" => obj! {
							"name" => cue("pod"),
							"namespace" => ctx().get("namespace"),
						},
					}),
					..Default::default()
				}),
				"wait" => all!(cue("builtin.#ConditionalWait"), obj! {
					If(cue("read.$returns.value.status").is_set()) => obj! {
						"$params" => obj! {
							"continue" => eq(cue("read.$returns.value.status.phase"), "Succeeded"),
						},
					},
				}),
			},
		},
		..Default::default()
	}
	.publish()
}
