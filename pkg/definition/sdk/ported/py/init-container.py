"""init-container, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, list_type, local, ne, not_, optional, or_, param_of, param_refs,
                                     patch_key, raw_param, string_type, trait_schema, usage)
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
		Let("PodTrait"): all_of(trait_schema, {
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		secretKeyRef: {
			Doc("name"): usage("The name of the secret in the pod's namespace to select from"),
			"name": string_type,
			Doc("key"): usage("The key of the secret to select from. Must be a valid secret key"),
			"key": string_type,
		},
		configMapKeyRef: {
			Doc("name"): usage("The name of the config map in the pod's namespace to select from"),
			"name": string_type,
			Doc("key"): usage("The key of the config map to select from. Must be a valid secret key"),
			"key": string_type,
		},
		# One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar"): {
			Doc("name"): usage("Environment variable name"),
			"name": string_type,
			Doc(optional("value")): usage("The value of the environment variable"),
			optional("value"): string_type,
			Doc(optional("valueFrom")): usage("Specifies a source the value of this var should come from"),
			optional("valueFrom"): {
				Doc(optional("secretKeyRef")): usage("Selects a key of a secret in the pod's namespace"),
				optional("secretKeyRef"): secretKeyRef,
				Doc(optional("configMapKeyRef")): usage("Selects a key of a config map in the pod's namespace"),
				optional("configMapKeyRef"): configMapKeyRef,
			},
		},
		# A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer"): all_of(podTrait, {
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
			Doc("volumeMounts"): patch_key("name"),
			"volumeMounts": list_.concat([
				[
					{
						"name": mount,
						"mountPath": p.initMountPath,
					},
				],
				p.extraVolumeMounts,
			]),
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
	Doc("name"): usage("The name of the volume to be mounted"),
	"name": string_type,
	Doc("mountPath"): usage("The mountPath for mount in the init container"),
	"mountPath": string_type,
})).describe("Specify the extra volume mounts for the init container"),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					Doc("containers"): patch_key("name"),
					"containers": [
						{
							"name": ctx.name,
							Doc("volumeMounts"): patch_key("name"),
							"volumeMounts": [
								{
									"name": mount,
									"mountPath": p.appMountPath,
								},
							],
						},
					],
					Doc("initContainers"): patch_key("name"),
					"initContainers": [
						container,
					],
					Doc("volumes"): patch_key("name"),
					"volumes": [
						{
							"name": mount,
							"emptyDir": {},
						},
					],
				},
			},
		},
	},
))
