"""init-container, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"init-container",
	all_of(cue("AddsContainer"), {
		"#kind": "init",
		"description": "add an init container and use shared volume with pod",
		"params": decl({
			"imagePullPolicy": enum("IfNotPresent", "Always", "Never").describe("Specify image pull policy for your service").default("IfNotPresent"),
			"cmd": raw_param(r'''{
	description: "Specify the commands run in the init container"
}'''),
			"args": raw_param(r'''{
	description: "Specify the args run in the init container"
}'''),
			"env": raw_param(r'''{
	description: "Specify the env run in the init container"
}'''),
			"mountName": string().describe("Specify the mount name of shared volume").default("workdir"),
			"appMountPath": string().describe("Specify the mount path of app container"),
			"initMountPath": string().describe("Specify the mount path of init container"),
			"extraVolumeMounts": cue_type(r'''[...{
	// +usage=The name of the volume to be mounted
	name: string
	// +usage=The mountPath for mount in the init container
	mountPath: string
}]''').describe("Specify the extra volume mounts for the init container"),
		}),
		# The patcher matches entries on a concrete name and does not resolve
		# defaults, so mountName is interpolated wherever it is a patch key.
		Let("mount"): cue("\"\\(params.mountName.value)\""),
		"#container": {
			"imagePullPolicy": p.imagePullPolicy,
			Doc("volumeMounts"): "+patchKey=name",
			"volumeMounts": cue("list.Concat([[{name: mount, mountPath: params.initMountPath.value}], params.extraVolumeMounts.value])"),
		},
		"patch": {
			"spec": {
				"template": {
					"spec": {
						Doc("containers"): "+patchKey=name",
						"containers": [
							{
								"name": ctx.name,
								Doc("volumeMounts"): "+patchKey=name",
								"volumeMounts": [
									{
										"name": cue("mount"),
										"mountPath": p.appMountPath,
									},
								],
							},
						],
						Doc("initContainers"): "+patchKey=name",
						"initContainers": [
							cue("#container"),
						],
						Doc("volumes"): "+patchKey=name",
						"volumes": [
							{
								"name": cue("mount"),
								"emptyDir": {},
							},
						],
					},
				},
			},
		},
	}),
	imports=["list"],
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(cue("definition.#Trait"), {
			"podDisruptive": True,
			"appliesTo": cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		}),
		"#SecretKeyRef": {
			Doc("name"): "+usage=The name of the secret in the pod's namespace to select from",
			"name": cue("string"),
			Doc("key"): "+usage=The key of the secret to select from. Must be a valid secret key",
			"key": cue("string"),
		},
		"#ConfigMapKeyRef": {
			Doc("name"): "+usage=The name of the config map in the pod's namespace to select from",
			"name": cue("string"),
			Doc("key"): "+usage=The key of the config map to select from. Must be a valid secret key",
			"key": cue("string"),
		},
		# One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar"): {
			Doc("name"): "+usage=Environment variable name",
			"name": cue("string"),
			Doc("value?"): "+usage=The value of the environment variable",
			"value?": cue("string"),
			Doc("valueFrom?"): "+usage=Specifies a source the value of this var should come from",
			"valueFrom?": {
				Doc("secretKeyRef?"): "+usage=Selects a key of a secret in the pod's namespace",
				"secretKeyRef?": cue("#SecretKeyRef"),
				Doc("configMapKeyRef?"): "+usage=Selects a key of a config map in the pod's namespace",
				"configMapKeyRef?": cue("#ConfigMapKeyRef"),
			},
		},
		# A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer"): all_of(cue("PodTrait"), {
			"#kind": cue("string"),
			"params": {
				"name": {
					"type": cue("string"),
					"required": True,
					"description": cue("\"Specify the name of \\(#kind) container\""),
				},
				"image": {
					"type": cue("string"),
					"required": True,
					"description": cue("\"Specify the image of \\(#kind) container\""),
				},
				"cmd": {
					"type": cue("[...string]"),
				},
				"args": {
					"type": cue("[...string]"),
				},
				"env": {
					"type": cue("[...EnvVar]"),
				},
			},
			# #container is the fields of the added container the parameters above set.
			"#container": {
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
))
