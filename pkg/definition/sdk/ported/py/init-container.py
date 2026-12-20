"""init-container, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, fmt, string
from vela_definitions.define import (If, Let, context, decl, def_, list_type, local, marked, optional, param_of,
                                     param_refs, string_type, trait_schema)
from vela_definitions.roles import define_trait
from vela_definitions.stdlib import list_

p = param_refs()
ctx = context()
configMapKeyRef = def_("ConfigMapKeyRef")
secretKeyRef = def_("SecretKeyRef")
container = def_("container")
kind = def_("kind")
addsContainer = local("AddsContainer")
envVar = local("EnvVar")
podTrait = local("PodTrait")
mount = local("mount")

print(define_trait(
	"init-container",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): trait_schema.with_({
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		secretKeyRef: {
			"name": marked(string_type).usage("The name of the secret in the pod's namespace to select from"),
			"key": marked(string_type).usage("The key of the secret to select from. Must be a valid secret key"),
		},
		configMapKeyRef: {
			"name": marked(string_type).usage("The name of the config map in the pod's namespace to select from"),
			"key": marked(string_type).usage("The key of the config map to select from. Must be a valid secret key"),
		},
		# One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar"): {
			"name": marked(string_type).usage("Environment variable name"),
			optional("value"): marked(string_type).usage("The value of the environment variable"),
			optional("valueFrom"): marked({
				optional("secretKeyRef"): marked(secretKeyRef).usage("Selects a key of a secret in the pod's namespace"),
				optional("configMapKeyRef"): marked(configMapKeyRef).usage("Selects a key of a config map in the pod's namespace"),
			}).usage("Specifies a source the value of this var should come from"),
		},
		# A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer"): podTrait.with_({
			kind: string_type,
			"params": {
				"name": {
					"type": string_type,
					"required": True,
					"description": fmt("Specify the name of {} container", kind),
				},
				"image": {
					"type": string_type,
					"required": True,
					"description": fmt("Specify the image of {} container", kind),
				},
				"cmd": {
					"type": list_type(string_type),
				},
				"args": {
					"type": list_type(string_type),
				},
				"env": {
					"type": list_type(envVar),
				},
			},
			# #container is the fields of the added container the parameters above set.
			container: {
				"name": p.name,
				"image": p.image,
				If(p.cmd.is_set()): {
					"command": p.cmd,
				},
				If(p.args.is_set()): {
					"args": p.args,
				},
				If(p.env.is_set()): {
					"env": p.env,
				},
			},
		}),
	},
	with_=[addsContainer],
	more={
		kind: "init",
		# The patcher matches entries on a concrete name and does not resolve
		# defaults, so mountName is interpolated wherever it is a patch key.
		Let("mount"): fmt("{}", p.mountName),
		container: {
			"imagePullPolicy": p.imagePullPolicy,
			"volumeMounts": marked(list_.concat([
				[
					{
						"name": mount,
						"mountPath": p.initMountPath,
					},
				],
				p.extraVolumeMounts,
			])).patch_key("name"),
		},
	},
	description="add an init container and use shared volume with pod",
	params=decl({
		"imagePullPolicy": enum("IfNotPresent", "Always", "Never").describe("Specify image pull policy for your service").default("IfNotPresent"),
		"cmd": {
			"description": "Specify the commands run in the init container",
		},
		"args": {
			"description": "Specify the args run in the init container",
		},
		"env": {
			"description": "Specify the env run in the init container",
		},
		"mountName": string().describe("Specify the mount name of shared volume").default("workdir"),
		"appMountPath": string().describe("Specify the mount path of app container"),
		"initMountPath": string().describe("Specify the mount path of init container"),
		"extraVolumeMounts": param_of(list_type({
	"name": marked(string_type).usage("The name of the volume to be mounted"),
	"mountPath": marked(string_type).usage("The mountPath for mount in the init container"),
})).describe("Specify the extra volume mounts for the init container"),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					"containers": marked([
						{
							"name": ctx.name,
							"volumeMounts": marked([
								{
									"name": mount,
									"mountPath": p.appMountPath,
								},
							]).patch_key("name"),
						},
					]).patch_key("name"),
					"initContainers": marked([
						container,
					]).patch_key("name"),
					"volumes": marked([
						{
							"name": mount,
							"emptyDir": {},
						},
					]).patch_key("name"),
				},
			},
		},
	},
))
