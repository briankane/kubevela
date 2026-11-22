// build-push-image, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// build_push_image publishes build-push-image.
pub fn build_push_image() -> String {
	let git = def("Git");
	let address = local("address");
	let arg = local("arg");
	let build = local("build");
	let creds = local("creds");
	let pod_ = local("pod");
	let read = local("read");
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
		attributes: obj! {}.into(),
		category: "CI Integration".into(),
		params: decl(obj! {
			"kanikoExecutor" => t::string().describe("Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37").default("ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"),
			"context" => param_of(one_of!(git.clone(), string_type())).describe("Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"),
			"dockerfile" => t::string().describe("Specify the dockerfile").default("./Dockerfile"),
			"image" => t::string().describe("Specify the image"),
			"platform" => t::string().describe("Specify the platform to build").optional(),
			"buildArgs" => t::list(t::string()).describe("Specify the build args").optional(),
			"credentials" => param_of(obj! {
			Doc(optional("git")) => usage("Specify the credentials to access git"),
			optional("git") => obj! {
				Doc("name") => usage("Specify the secret name"),
				"name" => string_type(),
				Doc("key") => usage("Specify the secret key"),
				"key" => string_type(),
			},
			Doc(optional("image")) => usage("Specify the credentials to access image registry"),
			optional("image") => obj! {
				Doc("name") => usage("Specify the secret name"),
				"name" => string_type(),
				Doc("key") => usage("Specify the secret key"),
				"key" => string_type().default(".dockerconfigjson"),
			},
		}).describe("Specify the credentials to access git and image registry").optional(),
			"verbosity" => t::one_of(&["panic", "fatal", "error", "warn", "debug", "trace", "info"]).describe("Specify the verbosity level").default("info"),
		}).into(),
		run: obj! {
			Let("build") => p("context"),
			Let("creds") => p("credentials"),
			Let("pod") => fmt!("{}-{}-kaniko", ctx().get("name"), ctx().get("stepSessionID")),
			"url" => obj! {
				If(build.get("git").is_set()) => obj! {
					"address" => strings::trim_prefix(build.get("git"), "git://"),
					"value" => fmt!("git://{}#refs/heads/{}", address.clone(), build.get("branch")),
				},
				If(not(build.get("git").is_set())) => obj! {
					"value" => build.clone(),
				},
			},
			"kaniko" => call(KUBE_APPLY, KubeApplyParams {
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
									each(If(p("platform").is_set()), fmt!("--customPlatform={}", p("platform"))),
									each(clauses!(If(p("buildArgs").is_set()), For("arg", p("buildArgs"))), fmt!("--build-arg={}", arg.clone())),
								],
								"image" => p("kanikoExecutor"),
								"name" => "kaniko",
								clauses!(If(creds.clone().is_set()), If(creds.get("image").is_set())) => obj! {
									"volumeMounts" => arr![
										obj! {
											"mountPath" => "/kaniko/.docker/",
											"name" => creds.get("image").get("name"),
										},
									],
								},
								clauses!(If(creds.clone().is_set()), If(creds.get("git").is_set())) => obj! {
									"env" => arr![
										obj! {
											"name" => "GIT_TOKEN",
											"valueFrom" => obj! {
												"secretKeyRef" => obj! {
													"key" => creds.get("git").get("key"),
													"name" => creds.get("git").get("name"),
												},
											},
										},
									],
								},
							},
						],
						clauses!(If(creds.clone().is_set()), If(creds.get("image").is_set())) => obj! {
							"volumes" => arr![
								obj! {
									"name" => creds.get("image").get("name"),
									"secret" => obj! {
										"defaultMode" => 420,
										"items" => arr![
											obj! {
												"key" => creds.get("image").get("key"),
												"path" => "config.json",
											},
										],
										"secretName" => creds.get("image").get("name"),
									},
								},
							],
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
			"read" => call(KUBE_READ, KubeReadParams {
				value: as_val(pod(obj! {
					"metadata" => obj! {
						"name" => pod_.clone(),
						"namespace" => ctx().get("namespace"),
					},
				})),
				..Default::default()
			}),
			"wait" => all!(BUILTIN_CONDITIONAL_WAIT, obj! {
				If(read.get("$returns").get("value").get("status").is_set()) => obj! {
					"$params" => obj! {
						"continue" => eq(read.get("$returns").get("value").get("status").get("phase"), "Succeeded"),
					},
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
