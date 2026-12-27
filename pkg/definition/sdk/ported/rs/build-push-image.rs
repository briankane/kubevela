// build-push-image, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{Pod, PodRef};

/// build_push_image publishes build-push-image.
pub fn build_push_image() -> String {
	let git = def("Git");
	let address = local("address");
	let build = local("build");
	let creds = local("creds");
	let pod_ = local("pod");
	let read = KUBE_READ.of(PodRef).result("read");
	let url = local("url");
	WorkflowStepDefinition {
		name: "build-push-image",
		imports: vec!["vela/builtin", "vela/kube", "vela/util"],
		helpers: Some(obj! {
			// #Git is a build context in a branch of a git repository.
			git => obj! {
				"git" => string_type(),
				"branch" => string_type().default("master"),
			},
		}.into_value()),
		description: "Build and push image from git url".into(),
		alias: "".into(),
		params: decl(obj! {
			"kanikoExecutor" => t::string().describe("Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37").default("ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"),
			"context" => param_of(one_of!(git.clone(), string_type())).describe("Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"),
			"dockerfile" => t::string().describe("Specify the dockerfile").default("./Dockerfile"),
			"image" => t::string().describe("Specify the image"),
			"platform" => t::string().describe("Specify the platform to build").optional(),
			"buildArgs" => t::list(t::string()).describe("Specify the build args").optional(),
			"credentials" => param_of(obj! {
			optional("git") => marked(obj! {
				"name" => marked(string_type()).usage("Specify the secret name"),
				"key" => marked(string_type()).usage("Specify the secret key"),
			}).usage("Specify the credentials to access git"),
			optional("image") => marked(obj! {
				"name" => marked(string_type()).usage("Specify the secret name"),
				"key" => marked(string_type().default(".dockerconfigjson")).usage("Specify the secret key"),
			}).usage("Specify the credentials to access image registry"),
		}).describe("Specify the credentials to access git and image registry").optional(),
			"verbosity" => t::one_of(&["panic", "fatal", "error", "warn", "debug", "trace", "info"]).describe("Specify the verbosity level").default("info"),
		}).into(),
		attributes: obj! {}.into(),
		category: "CI Integration".into(),
		idempotent: false.into(),
		run: obj! {
			Let("build") => p("context"),
			Let("creds") => p("credentials"),
			Let("pod") => fmt!("{}-{}-kaniko", ctx().get("name"), ctx().get("stepSessionID")),
			"url" => obj! {
				If(build.get("git").is_set()) => obj! {
					"address" => strings::trim_prefix(build.get("git"), "git://"),
					"value" => fmt!("git://{}#refs/heads/{}", address.clone(), build.get("branch")),
				},
				If(build.get("git").is_unset()) => obj! {
					"value" => build.clone(),
				},
			},
			"kaniko" => call(KUBE_APPLY.of(PodRef), KubeApplyParamsOf::<Pod> {
				value: as_val(pod(obj! {
					"metadata" => obj! {
						"name" => pod_.clone(),
						"namespace" => ctx().get("namespace"),
					},
					"spec" => obj! {
						"containers" => arr![
							obj! {
								"args" => arr![
									fmt!("--dockerfile={}", p("dockerfile")),
									fmt!("--context={}", url.get("value")),
									fmt!("--destination={}", p("image")),
									fmt!("--verbosity={}", p("verbosity")),
									only_if(p("platform").is_set(), fmt!("--customPlatform={}", p("platform"))),
									only_if(p("buildArgs").is_set(), list_for(p("buildArgs"), |buildArg| fmt!("--build-arg={}", buildArg.clone()))),
								],
								"image" => p("kanikoExecutor"),
								"name" => "kaniko",
								If(creds.clone().is_set()) => obj! {
									If(creds.get("image").is_set()) => obj! {
										"volumeMounts" => arr![
											obj! {
												"mountPath" => "/kaniko/.docker/",
												"name" => creds.get(["image", "name"]),
											},
										],
									},
									If(creds.get("git").is_set()) => obj! {
										"env" => arr![
											obj! {
												"name" => "GIT_TOKEN",
												"valueFrom" => obj! {
													"secretKeyRef" => obj! {
														"key" => creds.get(["git", "key"]),
														"name" => creds.get(["git", "name"]),
													},
												},
											},
										],
									},
								},
							},
						],
						If(creds.clone().is_set()) => obj! {
							If(creds.get("image").is_set()) => obj! {
								"volumes" => arr![
									obj! {
										"name" => creds.get(["image", "name"]),
										"secret" => obj! {
											"defaultMode" => 420,
											"items" => arr![
												obj! {
													"key" => creds.get(["image", "key"]),
													"path" => "config.json",
												},
											],
											"secretName" => creds.get(["image", "name"]),
										},
									},
								],
							},
						},
						"restartPolicy" => "Never",
					},
				})),
				..Default::default()
			}),
			"log" => call(UTIL_LOG, UtilLogParams {
				source: as_val(obj! {
					"resources" => arr![
						obj! {
							"name" => pod_.clone(),
							"namespace" => ctx().get("namespace"),
						},
					],
				}),
				..Default::default()
			}),
			"read" => call(KUBE_READ.of(PodRef), KubeReadParamsOf::<Pod> {
				value: as_val(pod(obj! {
					"metadata" => obj! {
						"name" => pod_.clone(),
						"namespace" => ctx().get("namespace"),
					},
				})),
				..Default::default()
			}),
			"wait" => BUILTIN_CONDITIONAL_WAIT.with(obj! {
				If(read.returns().value().status().0.clone().is_set()) => obj! {
					"$params" => obj! {
						"continue" => eq(read.returns().value().status().phase(), "Succeeded"),
					},
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
