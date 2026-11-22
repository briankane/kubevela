// nocalhost, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// nocalhost publishes nocalhost.
pub fn nocalhost() -> String {
	let devImages = def("DevImages");
	let servicePort = local("servicePort");
	TraitDefinition {
		name: "nocalhost",
		imports: vec!["encoding/json"],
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
					"dev.nocalhost" => cue(r#"json.Marshal({
	name:        context.name
	serviceType: params.serviceType.value
	containers: [{
		name: context.name
		dev: {
			if params.gitUrl.value != _|_ {
				gitUrl: params.gitUrl.value
			}
			image:   *#DevImages[devImage] | devImage
			shell:   params.shell.value
			workDir: params.workDir.value
			if params.storageClass.value != _|_ {
				storageClass: params.storageClass.value
			}
			resources: {
				limits: {
					memory: params.resources.value.limits.memory
					cpu:    params.resources.value.limits.cpu
				}
				requests: {
					memory: params.resources.value.requests.memory
					cpu:    params.resources.value.requests.cpu
				}
			}
			if params.persistentVolumeDirs.value != _|_ {
				persistentVolumeDirs: [for v in params.persistentVolumeDirs.value {
					path:     v.path
					capacity: v.capacity
				}]
			}
			command: {
				run:   params.command.value.run
				debug: params.command.value.debug
			}
			if params.debug.value != _|_ {
				debug: params.debug.value
			}
			hotReload: params.hotReload.value
			sync: {
				type:              params.sync.value.type
				filePattern:       params.sync.value.filePattern
				ignoreFilePattern: params.sync.value.ignoreFilePattern
			}
			if params.env.value != _|_ {
				env: [for v in params.env.value {
					name:  v.name
					value: v.value
				}]
			}
			portForward: *params.portForward.value | ["\(servicePort):\(servicePort)"]
		}
	}]
})"#),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
