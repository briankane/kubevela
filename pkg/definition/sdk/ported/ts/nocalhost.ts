// nocalhost, generated from its CUE by structured.GenerateSDK.
import { all, and, at, call, Clause, context, cue, decl, def, Doc, each, eq, fmt, For, If, intType, labelAppComponent, Let, listType, local, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { service } from "../../ts/kinds";
import { json } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const devImages = def("DevImages");
const devImage = local("devImage");
const servicePort = local("servicePort");
const v = local("v");

console.log(defineTrait({
	name: "nocalhost",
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
				"dev.nocalhost": json.marshal({
					name: ctx.name,
					serviceType: p.serviceType,
					containers: [
						{
							name: ctx.name,
							dev: {
								[If(p.gitUrl.isSet())]: {
									gitUrl: p.gitUrl,
								},
								image: oneOf(devImage).default(at(devImages, devImage)),
								shell: p.shell,
								workDir: p.workDir,
								[If(p.storageClass.isSet())]: {
									storageClass: p.storageClass,
								},
								resources: {
									limits: {
										memory: p.resources.limits.memory,
										cpu: p.resources.limits.cpu,
									},
									requests: {
										memory: p.resources.requests.memory,
										cpu: p.resources.requests.cpu,
									},
								},
								[If(p.persistentVolumeDirs.isSet())]: {
									persistentVolumeDirs: [
										each(For("v", p.persistentVolumeDirs), {
											path: v.path,
											capacity: v.capacity,
										}),
									],
								},
								command: {
									run: p.command.run,
									debug: p.command.debug,
								},
								[If(p.debug.isSet())]: {
									debug: p.debug,
								},
								hotReload: p.hotReload,
								sync: {
									type: p.sync.type,
									filePattern: p.sync.filePattern,
									ignoreFilePattern: p.sync.ignoreFilePattern,
								},
								[If(p.env.isSet())]: {
									env: [
										each(For("v", p.env), {
											name: v.name,
											value: v.value,
										}),
									],
								},
								portForward: oneOf([
									fmt`${servicePort}:${servicePort}`,
								]).default(p.portForward),
							},
						},
					],
				}),
			},
		},
	},
}));
