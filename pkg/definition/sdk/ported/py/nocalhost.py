"""nocalhost, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, fmt, integer, list_of, string
from vela_definitions.define import (If, LABEL_APP_COMPONENT, Let, at, context, decl, def_, int_type, list_for,
                                     list_type, local, one_of, optional, param_of, param_refs, string_type)
from vela_definitions.roles import define_trait
from vela_definitions.kinds import service
from vela_definitions.stdlib import json_

p = param_refs()
ctx = context()
devImages = def_("DevImages")
devImage = local("devImage")
servicePort = local("servicePort")

print(define_trait(
	"nocalhost",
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
	podDisruptive=True,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	# json.Marshal keeps field order, and a parameter's value arrives in its own order, so each object is spelled out.
	patch={
		"metadata": {
			"annotations": {
				"dev.nocalhost/application-name": ctx.appName,
				"dev.nocalhost/application-namespace": ctx.namespace,
				"dev.nocalhost": json_.marshal({
					"name": ctx.name,
					"serviceType": p.serviceType,
					"containers": [
						{
							"name": ctx.name,
							"dev": {
								If(p.gitUrl.is_set()): {
									"gitUrl": p.gitUrl,
								},
								"image": one_of(devImage).default(at(devImages, devImage)),
								"shell": p.shell,
								"workDir": p.workDir,
								If(p.storageClass.is_set()): {
									"storageClass": p.storageClass,
								},
								"resources": {
									"limits": {
										"memory": p.resources.limits.memory,
										"cpu": p.resources.limits.cpu,
									},
									"requests": {
										"memory": p.resources.requests.memory,
										"cpu": p.resources.requests.cpu,
									},
								},
								If(p.persistentVolumeDirs.is_set()): {
									"persistentVolumeDirs": list_for(p.persistentVolumeDirs, lambda persistentVolumeDir: {
											"path": persistentVolumeDir.path,
											"capacity": persistentVolumeDir.capacity,
										}),
								},
								"command": {
									"run": p.command.run,
									"debug": p.command.debug,
								},
								If(p.debug.is_set()): {
									"debug": p.debug,
								},
								"hotReload": p.hotReload,
								"sync": {
									"type": p.sync.type,
									"filePattern": p.sync.filePattern,
									"ignoreFilePattern": p.sync.ignoreFilePattern,
								},
								If(p.env.is_set()): {
									"env": list_for(p.env, lambda env2: {
											"name": env2.name,
											"value": env2.value,
										}),
								},
								"portForward": one_of([
									fmt("{}:{}", servicePort, servicePort),
								]).default(p.portForward),
							},
						},
					],
				}),
			},
		},
	},
))
