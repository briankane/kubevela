// init-container, generated from its CUE by structured.GenerateSDK.
import { context, decl, def, fmt, If, Let, listType, local, marked, optional, paramOf, paramRefs, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { list } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const configMapKeyRef = def("ConfigMapKeyRef");
const secretKeyRef = def("SecretKeyRef");
const container = def("container");
const kind = def("kind");
const addsContainer = local("AddsContainer");
const envVar = local("EnvVar");
const podTrait = local("PodTrait");
const mount = local("mount");

console.log(defineTrait({
	name: "init-container",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: traitSchema.with({
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		[secretKeyRef]: {
			name: marked(stringType).usage("The name of the secret in the pod's namespace to select from"),
			key: marked(stringType).usage("The key of the secret to select from. Must be a valid secret key"),
		},
		[configMapKeyRef]: {
			name: marked(stringType).usage("The name of the config map in the pod's namespace to select from"),
			key: marked(stringType).usage("The key of the config map to select from. Must be a valid secret key"),
		},
		// One environment variable; open, so a trait can add sources of its own.
		[Let("EnvVar")]: {
			name: marked(stringType).usage("Environment variable name"),
			[optional("value")]: marked(stringType).usage("The value of the environment variable"),
			[optional("valueFrom")]: marked({
				[optional("secretKeyRef")]: marked(secretKeyRef).usage("Selects a key of a secret in the pod's namespace"),
				[optional("configMapKeyRef")]: marked(configMapKeyRef).usage("Selects a key of a config map in the pod's namespace"),
			}).usage("Specifies a source the value of this var should come from"),
		},
		// A trait adding a container of its own to the pod, called a #kind container.
		[Let("AddsContainer")]: podTrait.with({
			[kind]: stringType,
			params: {
				name: {
					type: stringType,
					required: true,
					description: fmt`Specify the name of ${kind} container`,
				},
				image: {
					type: stringType,
					required: true,
					description: fmt`Specify the image of ${kind} container`,
				},
				cmd: {
					type: listType(stringType),
				},
				args: {
					type: listType(stringType),
				},
				env: {
					type: listType(envVar),
				},
			},
			// #container is the fields of the added container the parameters above set.
			[container]: {
				name: p.name,
				image: p.image,
				[If(p.cmd.isSet())]: {
					command: p.cmd,
				},
				[If(p.args.isSet())]: {
					args: p.args,
				},
				[If(p.env.isSet())]: {
					env: p.env,
				},
			},
		}),
	},
	with: [addsContainer],
	more: {
		[kind]: "init",
		// The patcher matches entries on a concrete name and does not resolve
		// defaults, so mountName is interpolated wherever it is a patch key.
		[Let("mount")]: fmt`${p.mountName}`,
		[container]: {
			imagePullPolicy: p.imagePullPolicy,
			volumeMounts: marked(list.concat([
				[
					{
						name: mount,
						mountPath: p.initMountPath,
					},
				],
				p.extraVolumeMounts,
			])).patchKey("name"),
		},
	},
	description: "add an init container and use shared volume with pod",
	params: decl({
		"imagePullPolicy": t.enum("IfNotPresent", "Always", "Never").describe("Specify image pull policy for your service").default("IfNotPresent"),
		"cmd": {
			description: "Specify the commands run in the init container",
		},
		"args": {
			description: "Specify the args run in the init container",
		},
		"env": {
			description: "Specify the env run in the init container",
		},
		"mountName": t.string().describe("Specify the mount name of shared volume").default("workdir"),
		"appMountPath": t.string().describe("Specify the mount path of app container"),
		"initMountPath": t.string().describe("Specify the mount path of init container"),
		"extraVolumeMounts": paramOf(listType({
	name: marked(stringType).usage("The name of the volume to be mounted"),
	mountPath: marked(stringType).usage("The mountPath for mount in the init container"),
})).describe("Specify the extra volume mounts for the init container"),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					containers: marked([
						{
							name: ctx.name,
							volumeMounts: marked([
								{
									name: mount,
									mountPath: p.appMountPath,
								},
							]).patchKey("name"),
						},
					]).patchKey("name"),
					initContainers: marked([
						container,
					]).patchKey("name"),
					volumes: marked([
						{
							name: mount,
							emptyDir: {},
						},
					]).patchKey("name"),
				},
			},
		},
	},
}));
