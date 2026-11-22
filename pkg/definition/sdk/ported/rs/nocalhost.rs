// nocalhost, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// nocalhost publishes nocalhost.
pub fn nocalhost() -> String {
	let servicePort = local("servicePort");
	TraitDefinition {
		name: "nocalhost",
		imports: vec!["encoding/json"],
		helpers: Some(obj! {
			// The dev image for each language nocalhost ships one for.
			"#DevImages" => obj! {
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
			"image" => t::cue("\"go\" | \"java\" | \"python\" | \"node\" | \"ruby\" | string"),
			"shell" => t::string().default("bash"),
			"workDir" => t::string().default("/home/nocalhost-dev"),
			"storageClass" => t::string().optional(),
			"command" => t::cue(r#"{
	run: *["sh", "run.sh"] | [...string]
	debug: *["sh", "debug.sh"] | [...string]
}"#),
			"debug" => t::cue(r#"{
	remoteDebugPort?: int
}"#).optional(),
			"hotReload" => t::bool().default(true),
			"sync" => t::cue(r#"{
	type: *"send" | string
	filePattern: *["./"] | [...string]
	ignoreFilePattern: *[".git", ".vscode", ".idea", ".gradle", "build"] | [...string]
}"#),
			"env" => t::cue(r#"[...{
	name:  string
	value: string
}]"#).optional(),
			"portForward" => t::list(t::string()).optional(),
			"persistentVolumeDirs" => t::cue(r#"[...{
	path:     string
	capacity: string
}]"#).optional(),
			"resources" => t::cue(r#"{
	limits: {
		memory: *"2Gi" | string
		cpu:    *"2" | string
	}
	requests: {
		memory: *"512Mi" | string
		cpu:    *"0.5" | string
	}
}"#),
		}).into(),
		outputs: obj! {
			"nocalhostService" => obj! {
				"resource" => obj! {
					"apiVersion" => "v1",
					"kind" => "Service",
					"metadata" => obj! {
						"name" => ctx().get("name"),
					},
					"spec" => obj! {
						"selector" => obj! {
							"app.oam.dev/component" => ctx().get("name"),
						},
						"ports" => arr![
							obj! {
								"port" => servicePort.clone(),
								"targetPort" => servicePort.clone(),
							},
						],
						"type" => "ClusterIP",
					},
				},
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
