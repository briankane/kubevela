"""nocalhost, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, LABEL_APP_COMPONENT, Let, NULL, all_of, and_, call, context,
                                     cue, decl, def_, each, eq, int_type, list_type, local, ne, not_, one_of, optional,
                                     or_, param_of, param_refs, raw_param, string_type)
from vela_definitions.roles import define_trait
from vela_definitions.kinds import service

p = param_refs()
ctx = context()
devImages = def_("DevImages")
servicePort = local("servicePort")

print(define_trait(
	"nocalhost",
	imports=["encoding/json"],
	helpers={
		# The dev image for each language nocalhost ships one for.
		devImages: {
			"go": "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/golang:latest",
			"java": "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/java:latest",
			"python": "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/python:latest",
			"node": "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/node:latest",
			"ruby": "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/ruby:latest",
		},
	},
	more={
		Let("servicePort"): p.port,
		Let("devImage"): p.image,
	},
	description="nocalhost develop configuration.",
	labels={
		"ui-hidden": "true",
	},
	podDisruptive=True,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	params=decl({
		"port": integer(),
		"serviceType": string().default("deployment"),
		"gitUrl": string().optional(),
		"image": param_of(one_of("go", "java", "python", "node", "ruby", string_type)),
		"shell": string().default("bash"),
		"workDir": string().default("/home/nocalhost-dev"),
		"storageClass": string().optional(),
		"command": param_of({
	"run": list_type(string_type).default([
		"sh",
		"run.sh",
	]),
	"debug": list_type(string_type).default([
		"sh",
		"debug.sh",
	]),
}),
		"debug": param_of({
	optional("remoteDebugPort"): int_type,
}).optional(),
		"hotReload": boolean().default(True),
		"sync": param_of({
	"type": string_type.default("send"),
	"filePattern": list_type(string_type).default([
		"./",
	]),
	"ignoreFilePattern": list_type(string_type).default([
		".git",
		".vscode",
		".idea",
		".gradle",
		"build",
	]),
}),
		"env": param_of(list_type({
	"name": string_type,
	"value": string_type,
})).optional(),
		"portForward": list_of(string()).optional(),
		"persistentVolumeDirs": param_of(list_type({
	"path": string_type,
	"capacity": string_type,
})).optional(),
		"resources": param_of({
	"limits": {
		"memory": string_type.default("2Gi"),
		"cpu": string_type.default("2"),
	},
	"requests": {
		"memory": string_type.default("512Mi"),
		"cpu": string_type.default("0.5"),
	},
}),
	}),
	outputs={
		"nocalhostService": {
			"resource": service({
				"metadata": {
					"name": ctx.name,
				},
				"spec": {
					"selector": {
						LABEL_APP_COMPONENT: ctx.name,
					},
					"ports": [
						{
							"port": servicePort,
							"targetPort": servicePort,
						},
					],
					"type": "ClusterIP",
				},
			}),
		},
	},
	# json.Marshal keeps field order, and a parameter's value arrives in its own order, so each object is spelled out.
	patch={
		"metadata": {
			"annotations": {
				"dev.nocalhost/application-name": ctx.appName,
				"dev.nocalhost/application-namespace": ctx.namespace,
				"dev.nocalhost": cue(r'''json.Marshal({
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
})'''),
			},
		},
	},
))
