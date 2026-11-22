// init-container, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** initContainer publishes init-container. */
fun initContainer(): String = define(
	kind = "trait",
	name = "init-container",
	imports = listOf("list"),
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to all(cue("definition.#Trait"), obj(
			"podDisruptive" to true,
			"appliesTo" to cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		)),
		"#SecretKeyRef" to obj(
			Doc("name") to "+usage=The name of the secret in the pod's namespace to select from",
			"name" to cue("string"),
			Doc("key") to "+usage=The key of the secret to select from. Must be a valid secret key",
			"key" to cue("string"),
		),
		"#ConfigMapKeyRef" to obj(
			Doc("name") to "+usage=The name of the config map in the pod's namespace to select from",
			"name" to cue("string"),
			Doc("key") to "+usage=The key of the config map to select from. Must be a valid secret key",
			"key" to cue("string"),
		),
		// One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar") to obj(
			Doc("name") to "+usage=Environment variable name",
			"name" to cue("string"),
			Doc("value?") to "+usage=The value of the environment variable",
			"value?" to cue("string"),
			Doc("valueFrom?") to "+usage=Specifies a source the value of this var should come from",
			"valueFrom?" to obj(
				Doc("secretKeyRef?") to "+usage=Selects a key of a secret in the pod's namespace",
				"secretKeyRef?" to cue("#SecretKeyRef"),
				Doc("configMapKeyRef?") to "+usage=Selects a key of a config map in the pod's namespace",
				"configMapKeyRef?" to cue("#ConfigMapKeyRef"),
			),
		),
		// A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer") to all(cue("PodTrait"), obj(
			"#kind" to cue("string"),
			"params" to obj(
				"name" to obj(
					"type" to cue("string"),
					"required" to true,
					"description" to cue("\"Specify the name of \\(#kind) container\""),
				),
				"image" to obj(
					"type" to cue("string"),
					"required" to true,
					"description" to cue("\"Specify the image of \\(#kind) container\""),
				),
				"cmd" to obj(
					"type" to cue("[...string]"),
				),
				"args" to obj(
					"type" to cue("[...string]"),
				),
				"env" to obj(
					"type" to cue("[...EnvVar]"),
				),
			),
			// #container is the fields of the added container the parameters above set.
			"#container" to obj(
				"name" to p("name"),
				"image" to p("image"),
				If(p("cmd").isSet()) to obj(
					"command" to p("cmd"),
				),
				If(p("args").isSet()) to obj(
					"args" to p("args"),
				),
				If(p("env").isSet()) to obj(
					"env" to p("env"),
				),
			),
		)),
	),
	spec = all(cue("AddsContainer"), obj(
		"#kind" to "init",
		"description" to "add an init container and use shared volume with pod",
		"params" to decl(obj(
			"imagePullPolicy" to t.enum("IfNotPresent", "Always", "Never").describe("Specify image pull policy for your service").default("IfNotPresent"),
			"cmd" to rawParam("""{
	description: "Specify the commands run in the init container"
}"""),
			"args" to rawParam("""{
	description: "Specify the args run in the init container"
}"""),
			"env" to rawParam("""{
	description: "Specify the env run in the init container"
}"""),
			"mountName" to t.string().describe("Specify the mount name of shared volume").default("workdir"),
			"appMountPath" to t.string().describe("Specify the mount path of app container"),
			"initMountPath" to t.string().describe("Specify the mount path of init container"),
			"extraVolumeMounts" to t.cue("""[...{
	// +usage=The name of the volume to be mounted
	name: string
	// +usage=The mountPath for mount in the init container
	mountPath: string
}]""").describe("Specify the extra volume mounts for the init container"),
		)),
		// The patcher matches entries on a concrete name and does not resolve
		// defaults, so mountName is interpolated wherever it is a patch key.
		Let("mount") to cue("\"\\(params.mountName.value)\""),
		"#container" to obj(
			"imagePullPolicy" to p("imagePullPolicy"),
			Doc("volumeMounts") to "+patchKey=name",
			"volumeMounts" to cue("list.Concat([[{name: mount, mountPath: params.initMountPath.value}], params.extraVolumeMounts.value])"),
		),
		"patch" to obj(
			"spec" to obj(
				"template" to obj(
					"spec" to obj(
						Doc("containers") to "+patchKey=name",
						"containers" to arr(
							obj(
								"name" to ctx["name"],
								Doc("volumeMounts") to "+patchKey=name",
								"volumeMounts" to arr(
									obj(
										"name" to cue("mount"),
										"mountPath" to p("appMountPath"),
									),
								),
							),
						),
						Doc("initContainers") to "+patchKey=name",
						"initContainers" to arr(
							cue("#container"),
						),
						Doc("volumes") to "+patchKey=name",
						"volumes" to arr(
							obj(
								"name" to cue("mount"),
								"emptyDir" to obj(),
							),
						),
					),
				),
			),
		),
	)),
)
