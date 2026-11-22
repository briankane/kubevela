// nocalhost, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** nocalhost publishes nocalhost. */
fun nocalhost(): String = define(
	kind = "trait",
	name = "nocalhost",
	imports = listOf("encoding/json"),
	helpers = obj(
		// The dev image for each language nocalhost ships one for.
		"#DevImages" to obj(
			"go" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/golang:latest",
			"java" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/java:latest",
			"python" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/python:latest",
			"node" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/node:latest",
			"ruby" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/ruby:latest",
		),
	),
	spec = obj(
		"description" to "nocalhost develop configuration.",
		"labels" to obj(
			"ui-hidden" to "true",
		),
		"podDisruptive" to true,
		"appliesTo" to arr(
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		),
		"params" to decl(obj(
			"port" to t.int(),
			"serviceType" to t.string().default("deployment"),
			"gitUrl" to t.string().optional(),
			"image" to t.cue("\"go\" | \"java\" | \"python\" | \"node\" | \"ruby\" | string"),
			"shell" to t.string().default("bash"),
			"workDir" to t.string().default("/home/nocalhost-dev"),
			"storageClass" to t.string().optional(),
			"command" to t.cue("""{
	run: *["sh", "run.sh"] | [...string]
	debug: *["sh", "debug.sh"] | [...string]
}"""),
			"debug" to t.cue("""{
	remoteDebugPort?: int
}""").optional(),
			"hotReload" to t.bool().default(true),
			"sync" to t.cue("""{
	type: *"send" | string
	filePattern: *["./"] | [...string]
	ignoreFilePattern: *[".git", ".vscode", ".idea", ".gradle", "build"] | [...string]
}"""),
			"env" to t.cue("""[...{
	name:  string
	value: string
}]""").optional(),
			"portForward" to t.list(t.string()).optional(),
			"persistentVolumeDirs" to t.cue("""[...{
	path:     string
	capacity: string
}]""").optional(),
			"resources" to t.cue("""{
	limits: {
		memory: *"2Gi" | string
		cpu:    *"2" | string
	}
	requests: {
		memory: *"512Mi" | string
		cpu:    *"0.5" | string
	}
}"""),
		)),
		Let("servicePort") to p("port"),
		Let("devImage") to p("image"),
		"outputs" to obj(
			"nocalhostService" to obj(
				"resource" to obj(
					"apiVersion" to "v1",
					"kind" to "Service",
					"metadata" to obj(
						"name" to ctx["name"],
					),
					"spec" to obj(
						"selector" to obj(
							"app.oam.dev/component" to ctx["name"],
						),
						"ports" to arr(
							obj(
								"port" to cue("servicePort"),
								"targetPort" to cue("servicePort"),
							),
						),
						"type" to "ClusterIP",
					),
				),
			),
		),
		// json.Marshal keeps field order, and a parameter's value arrives in its own order, so each object is spelled out.
		"patch" to obj(
			"metadata" to obj(
				"annotations" to obj(
					"dev.nocalhost/application-name" to ctx["appName"],
					"dev.nocalhost/application-namespace" to ctx["namespace"],
					"dev.nocalhost" to cue("""json.Marshal({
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
})"""),
				),
			),
		),
	),
)
