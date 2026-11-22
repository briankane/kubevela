// init-container, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val configMapKeyRef = def("ConfigMapKeyRef")
private val secretKeyRef = def("SecretKeyRef")
private val container = def("container")
private val kind = def("kind")
private val addsContainer = local("AddsContainer")
private val envVar = local("EnvVar")
private val podTrait = local("PodTrait")
private val mount = local("mount")

/** initContainer publishes init-container. */
fun initContainer(): String = defineTrait(
	name = "init-container",
	imports = listOf("list"),
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to all(traitSchema, obj(
			"podDisruptive" to true,
			"appliesTo" to listType(stringType).default(arr(
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			)),
		)),
		secretKeyRef to obj(
			Doc("name") to usage("The name of the secret in the pod's namespace to select from"),
			"name" to stringType,
			Doc("key") to usage("The key of the secret to select from. Must be a valid secret key"),
			"key" to stringType,
		),
		configMapKeyRef to obj(
			Doc("name") to usage("The name of the config map in the pod's namespace to select from"),
			"name" to stringType,
			Doc("key") to usage("The key of the config map to select from. Must be a valid secret key"),
			"key" to stringType,
		),
		// One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar") to obj(
			Doc("name") to usage("Environment variable name"),
			"name" to stringType,
			Doc(optional("value")) to usage("The value of the environment variable"),
			optional("value") to stringType,
			Doc(optional("valueFrom")) to usage("Specifies a source the value of this var should come from"),
			optional("valueFrom") to obj(
				Doc(optional("secretKeyRef")) to usage("Selects a key of a secret in the pod's namespace"),
				optional("secretKeyRef") to secretKeyRef,
				Doc(optional("configMapKeyRef")) to usage("Selects a key of a config map in the pod's namespace"),
				optional("configMapKeyRef") to configMapKeyRef,
			),
		),
		// A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer") to all(podTrait, obj(
			kind to stringType,
			"params" to obj(
				"name" to obj(
					"type" to stringType,
					"required" to true,
					"description" to cue("\"Specify the name of \\(#kind) container\""),
				),
				"image" to obj(
					"type" to stringType,
					"required" to true,
					"description" to cue("\"Specify the image of \\(#kind) container\""),
				),
				"cmd" to obj(
					"type" to listType(stringType),
				),
				"args" to obj(
					"type" to listType(stringType),
				),
				"env" to obj(
					"type" to listType(envVar),
				),
			),
			// #container is the fields of the added container the parameters above set.
			container to obj(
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
	with = listOf(addsContainer),
	more = obj(
		kind to "init",
		// The patcher matches entries on a concrete name and does not resolve
		// defaults, so mountName is interpolated wherever it is a patch key.
		Let("mount") to cue("\"\\(params.mountName.value)\""),
		container to obj(
			"imagePullPolicy" to p("imagePullPolicy"),
			Doc("volumeMounts") to patchKey("name"),
			"volumeMounts" to cue("list.Concat([[{name: mount, mountPath: params.initMountPath.value}], params.extraVolumeMounts.value])"),
		),
	),
	description = "add an init container and use shared volume with pod",
	params = decl(obj(
		"imagePullPolicy" to t.enum("IfNotPresent", "Always", "Never").describe("Specify image pull policy for your service").default("IfNotPresent"),
		"cmd" to obj(
			"description" to "Specify the commands run in the init container",
		),
		"args" to obj(
			"description" to "Specify the args run in the init container",
		),
		"env" to obj(
			"description" to "Specify the env run in the init container",
		),
		"mountName" to t.string().describe("Specify the mount name of shared volume").default("workdir"),
		"appMountPath" to t.string().describe("Specify the mount path of app container"),
		"initMountPath" to t.string().describe("Specify the mount path of init container"),
		"extraVolumeMounts" to paramOf(listType(obj(
			Doc("name") to usage("The name of the volume to be mounted"),
			"name" to stringType,
			Doc("mountPath") to usage("The mountPath for mount in the init container"),
			"mountPath" to stringType,
		))).describe("Specify the extra volume mounts for the init container"),
	)),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					Doc("containers") to patchKey("name"),
					"containers" to arr(
						obj(
							"name" to ctx["name"],
							Doc("volumeMounts") to patchKey("name"),
							"volumeMounts" to arr(
								obj(
									"name" to mount,
									"mountPath" to p("appMountPath"),
								),
							),
						),
					),
					Doc("initContainers") to patchKey("name"),
					"initContainers" to arr(
						container,
					),
					Doc("volumes") to patchKey("name"),
					"volumes" to arr(
						obj(
							"name" to mount,
							"emptyDir" to obj(),
						),
					),
				),
			),
		),
	),
)
