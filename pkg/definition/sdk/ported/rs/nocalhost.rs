// nocalhost, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// nocalhost publishes nocalhost.
pub fn nocalhost() -> String {
	let devImages = def("DevImages");
	let devImage = local("devImage");
	let servicePort = local("servicePort");
	let v = local("v");
	TraitDefinition {
		name: "nocalhost",
		helpers: Some(obj! {
			// The dev image for each language nocalhost ships one for.
			devImages => obj! {
				"go" => "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/golang:latest",
				"java" => "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/java:latest",
				"python" => "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/python:latest",
				"node" => "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/node:latest",
				"ruby" => "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/ruby:latest",
			},
		}.into_value()),
		more: obj! {
			Let("servicePort") => p("port"),
			Let("devImage") => p("image"),
		},
		description: "nocalhost develop configuration.".into(),
		labels: obj! {
			"ui-hidden" => "true",
		}.into(),
		pod_disruptive: true.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		].into(),
		params: decl(obj! {
			"port" => t::int(),
			"serviceType" => t::string().default("deployment"),
			"gitUrl" => t::string().optional(),
			"image" => param_of(one_of!("go", "java", "python", "node", "ruby", string_type())),
			"shell" => t::string().default("bash"),
			"workDir" => t::string().default("/home/nocalhost-dev"),
			"storageClass" => t::string().optional(),
			"command" => param_of(obj! {
			"run" => list_type(string_type()).default(arr![
				"sh",
				"run.sh",
			]),
			"debug" => list_type(string_type()).default(arr![
				"sh",
				"debug.sh",
			]),
		}),
			"debug" => param_of(obj! {
			optional("remoteDebugPort") => int_type(),
		}).optional(),
			"hotReload" => t::bool().default(true),
			"sync" => param_of(obj! {
			"type" => string_type().default("send"),
			"filePattern" => list_type(string_type()).default(arr![
				"./",
			]),
			"ignoreFilePattern" => list_type(string_type()).default(arr![
				".git",
				".vscode",
				".idea",
				".gradle",
				"build",
			]),
		}),
			"env" => param_of(list_type(obj! {
			"name" => string_type(),
			"value" => string_type(),
		})).optional(),
			"portForward" => t::list(t::string()).optional(),
			"persistentVolumeDirs" => param_of(list_type(obj! {
			"path" => string_type(),
			"capacity" => string_type(),
		})).optional(),
			"resources" => param_of(obj! {
			"limits" => obj! {
				"memory" => string_type().default("2Gi"),
				"cpu" => string_type().default("2"),
			},
			"requests" => obj! {
				"memory" => string_type().default("512Mi"),
				"cpu" => string_type().default("0.5"),
			},
		}),
		}).into(),
		outputs: obj! {
			"nocalhostService" => obj! {
				"resource" => service(obj! {
					"metadata" => obj! {
						"name" => ctx().get("name"),
					},
					"spec" => obj! {
						"selector" => obj! {
							LABEL_APP_COMPONENT => ctx().get("name"),
						},
						"ports" => arr![
							obj! {
								"port" => servicePort.clone(),
								"targetPort" => servicePort.clone(),
							},
						],
						"type" => "ClusterIP",
					},
				}),
			},
		}.into(),
		// json.Marshal keeps field order, and a parameter's value arrives in its own order, so each object is spelled out.
		patch: obj! {
			"metadata" => obj! {
				"annotations" => obj! {
					"dev.nocalhost/application-name" => ctx().get("appName"),
					"dev.nocalhost/application-namespace" => ctx().get("namespace"),
					"dev.nocalhost" => json::marshal(obj! {
						"name" => ctx().get("name"),
						"serviceType" => p("serviceType"),
						"containers" => arr![
							obj! {
								"name" => ctx().get("name"),
								"dev" => obj! {
									If(p("gitUrl").is_set()) => obj! {
										"gitUrl" => p("gitUrl"),
									},
									"image" => one_of!(devImage.clone()).default(at(devImages.clone(), devImage.clone())),
									"shell" => p("shell"),
									"workDir" => p("workDir"),
									If(p("storageClass").is_set()) => obj! {
										"storageClass" => p("storageClass"),
									},
									"resources" => obj! {
										"limits" => obj! {
											"memory" => p("resources").get("limits").get("memory"),
											"cpu" => p("resources").get("limits").get("cpu"),
										},
										"requests" => obj! {
											"memory" => p("resources").get("requests").get("memory"),
											"cpu" => p("resources").get("requests").get("cpu"),
										},
									},
									If(p("persistentVolumeDirs").is_set()) => obj! {
										"persistentVolumeDirs" => arr![
											each(For("v", p("persistentVolumeDirs")), obj! {
												"path" => v.get("path"),
												"capacity" => v.get("capacity"),
											}),
										],
									},
									"command" => obj! {
										"run" => p("command").get("run"),
										"debug" => p("command").get("debug"),
									},
									If(p("debug").is_set()) => obj! {
										"debug" => p("debug"),
									},
									"hotReload" => p("hotReload"),
									"sync" => obj! {
										"type" => p("sync").get("type"),
										"filePattern" => p("sync").get("filePattern"),
										"ignoreFilePattern" => p("sync").get("ignoreFilePattern"),
									},
									If(p("env").is_set()) => obj! {
										"env" => arr![
											each(For("v", p("env")), obj! {
												"name" => v.get("name"),
												"value" => v.get("value"),
											}),
										],
									},
									"portForward" => one_of!(arr![
										fmt!("{}:{}", servicePort.clone(), servicePort.clone()),
									]).default(p("portForward")),
								},
							},
						],
					}),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
