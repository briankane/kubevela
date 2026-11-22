// init-container, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, fmt, For, If, Let, listType, local, ne, not, optional, or, paramOf, paramRefs, patchKey, rawParam, stringType, t, traitSchema, usage } from "../../ts/typed";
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
		[Let("PodTrait")]: all(traitSchema, {
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		[secretKeyRef]: {
			[Doc("name")]: usage("The name of the secret in the pod's namespace to select from"),
			name: stringType,
			[Doc("key")]: usage("The key of the secret to select from. Must be a valid secret key"),
			key: stringType,
		},
		[configMapKeyRef]: {
			[Doc("name")]: usage("The name of the config map in the pod's namespace to select from"),
			name: stringType,
			[Doc("key")]: usage("The key of the config map to select from. Must be a valid secret key"),
			key: stringType,
		},
		// One environment variable; open, so a trait can add sources of its own.
		[Let("EnvVar")]: {
			[Doc("name")]: usage("Environment variable name"),
			name: stringType,
			[Doc(optional("value"))]: usage("The value of the environment variable"),
			[optional("value")]: stringType,
			[Doc(optional("valueFrom"))]: usage("Specifies a source the value of this var should come from"),
			[optional("valueFrom")]: {
				[Doc(optional("secretKeyRef"))]: usage("Selects a key of a secret in the pod's namespace"),
				[optional("secretKeyRef")]: secretKeyRef,
				[Doc(optional("configMapKeyRef"))]: usage("Selects a key of a config map in the pod's namespace"),
				[optional("configMapKeyRef")]: configMapKeyRef,
			},
		},
		// A trait adding a container of its own to the pod, called a #kind container.
		[Let("AddsContainer")]: all(podTrait, {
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
			[Doc("volumeMounts")]: patchKey("name"),
			volumeMounts: list.concat([
				[
					{
						name: mount,
						mountPath: p.initMountPath,
					},
				],
				p.extraVolumeMounts,
			]),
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
	[Doc("name")]: usage("The name of the volume to be mounted"),
	name: stringType,
	[Doc("mountPath")]: usage("The mountPath for mount in the init container"),
	mountPath: stringType,
})).describe("Specify the extra volume mounts for the init container"),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					[Doc("containers")]: patchKey("name"),
					containers: [
						{
							name: ctx.name,
							[Doc("volumeMounts")]: patchKey("name"),
							volumeMounts: [
								{
									name: mount,
									mountPath: p.appMountPath,
								},
							],
						},
					],
					[Doc("initContainers")]: patchKey("name"),
					initContainers: [
						container,
					],
					[Doc("volumes")]: patchKey("name"),
					volumes: [
						{
							name: mount,
							emptyDir: {},
						},
					],
				},
			},
		},
	},
}));
