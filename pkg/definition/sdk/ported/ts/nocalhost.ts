// nocalhost, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, intType, labelAppComponent, Let, listType, local, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { service } from "../../ts/kinds";

const p = paramRefs();
const ctx = context();
const devImages = def("DevImages");
const servicePort = local("servicePort");

console.log(defineTrait({
	name: "nocalhost",
	imports: ["encoding/json"],
	helpers: {
		// The dev image for each language nocalhost ships one for.
		[devImages]: {
			go: "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/golang:latest",
			java: "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/java:latest",
			python: "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/python:latest",
			node: "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/node:latest",
			ruby: "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/ruby:latest",
		},
	},
	more: {
		[Let("servicePort")]: p.port,
		[Let("devImage")]: p.image,
	},
	description: "nocalhost develop configuration.",
	labels: {
		"ui-hidden": "true",
	},
	podDisruptive: true,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	params: decl({
		"port": t.int(),
		"serviceType": t.string().default("deployment"),
		"gitUrl": t.string().optional(),
		"image": paramOf(oneOf("go", "java", "python", "node", "ruby", stringType)),
		"shell": t.string().default("bash"),
		"workDir": t.string().default("/home/nocalhost-dev"),
		"storageClass": t.string().optional(),
		"command": paramOf({
	run: listType(stringType).default([
		"sh",
		"run.sh",
	]),
	debug: listType(stringType).default([
		"sh",
		"debug.sh",
	]),
}),
		"debug": paramOf({
	[optional("remoteDebugPort")]: intType,
}).optional(),
		"hotReload": t.bool().default(true),
		"sync": paramOf({
	type: stringType.default("send"),
	filePattern: listType(stringType).default([
		"./",
	]),
	ignoreFilePattern: listType(stringType).default([
		".git",
		".vscode",
		".idea",
		".gradle",
		"build",
	]),
}),
		"env": paramOf(listType({
	name: stringType,
	value: stringType,
})).optional(),
		"portForward": t.list(t.string()).optional(),
		"persistentVolumeDirs": paramOf(listType({
	path: stringType,
	capacity: stringType,
})).optional(),
		"resources": paramOf({
	limits: {
		memory: stringType.default("2Gi"),
		cpu: stringType.default("2"),
	},
	requests: {
		memory: stringType.default("512Mi"),
		cpu: stringType.default("0.5"),
	},
}),
	}),
	outputs: {
		nocalhostService: {
			resource: service({
				metadata: {
					name: ctx.name,
				},
				spec: {
					selector: {
						[labelAppComponent]: ctx.name,
					},
					ports: [
						{
							port: servicePort,
							targetPort: servicePort,
						},
					],
					type: "ClusterIP",
				},
			}),
		},
	},
	// json.Marshal keeps field order, and a parameter's value arrives in its own order, so each object is spelled out.
	patch: {
		metadata: {
			annotations: {
				"dev.nocalhost/application-name": ctx.appName,
				"dev.nocalhost/application-namespace": ctx.namespace,
				"dev.nocalhost": cue(String.raw`json.Marshal({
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
})`),
			},
		},
	},
}));
