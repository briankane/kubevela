import (
	"encoding/json"
	"vela/definition"
)

// The dev image for each language nocalhost ships one for.
#DevImages: {
	go:     "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/golang:latest"
	java:   "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/java:latest"
	python: "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/python:latest"
	node:   "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/node:latest"
	ruby:   "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/ruby:latest"
}

nocalhost: definition.#Trait & {
	description:   "nocalhost develop configuration."
	labels: "ui-hidden": "true"
	podDisruptive: true
	appliesTo: ["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"]
	params: {
		port: {type: int, required: true}
		serviceType: {type: string, default: "deployment"}
		gitUrl: type: string
		image: {type: "go" | "java" | "python" | "node" | "ruby" | string, required: true}
		shell: {type: string, default: "bash"}
		workDir: {type: string, default: "/home/nocalhost-dev"}
		storageClass: type: string
		command: {
			required: true
			type: {
				run: *["sh", "run.sh"] | [...string]
				debug: *["sh", "debug.sh"] | [...string]
			}
		}
		debug: type: remoteDebugPort?: int
		hotReload: {type: bool, default: true}
		sync: {
			required: true
			type: {
				type: *"send" | string
				filePattern: *["./"] | [...string]
				ignoreFilePattern: *[".git", ".vscode", ".idea", ".gradle", "build"] | [...string]
			}
		}
		env: type: [...{
			name:  string
			value: string
		}]
		portForward: type: [...string]
		persistentVolumeDirs: type: [...{
			path:     string
			capacity: string
		}]
		resources: {
			required: true
			type: {
				limits: {
					memory: *"2Gi" | string
					cpu:    *"2" | string
				}
				requests: {
					memory: *"512Mi" | string
					cpu:    *"0.5" | string
				}
			}
		}
	}

	let servicePort = params.port.value
	let devImage = params.image.value
	outputs: nocalhostService: resource: {
		apiVersion: "v1"
		kind:       "Service"
		metadata: name: context.name
		spec: {
			selector: "app.oam.dev/component": context.name
			ports: [{
				port:       servicePort
				targetPort: servicePort
			}]
			type: "ClusterIP"
		}
	}

	// json.Marshal keeps field order, and a parameter's value arrives in its own order, so each object is spelled out.
	patch: metadata: annotations: {
		"dev.nocalhost/application-name":      context.appName
		"dev.nocalhost/application-namespace": context.namespace
		"dev.nocalhost": json.Marshal({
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
		})
	}
}
