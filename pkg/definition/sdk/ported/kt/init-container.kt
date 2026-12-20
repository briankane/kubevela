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
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to traitSchema.with(obj(
			"podDisruptive" to true,
			"appliesTo" to listType(stringType).default(arr(
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			)),
		)),
		secretKeyRef to obj(
			"name" to marked(stringType).usage("The name of the secret in the pod's namespace to select from"),
			"key" to marked(stringType).usage("The key of the secret to select from. Must be a valid secret key"),
		),
		configMapKeyRef to obj(
			"name" to marked(stringType).usage("The name of the config map in the pod's namespace to select from"),
			"key" to marked(stringType).usage("The key of the config map to select from. Must be a valid secret key"),
		),
		// One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar") to obj(
			"name" to marked(stringType).usage("Environment variable name"),
			optional("value") to marked(stringType).usage("The value of the environment variable"),
			optional("valueFrom") to marked(obj(
				optional("secretKeyRef") to marked(secretKeyRef).usage("Selects a key of a secret in the pod's namespace"),
				optional("configMapKeyRef") to marked(configMapKeyRef).usage("Selects a key of a config map in the pod's namespace"),
			)).usage("Specifies a source the value of this var should come from"),
		),
		// A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer") to podTrait.with(obj(
			kind to stringType,
			"params" to obj(
				"name" to obj(
					"type" to stringType,
					"required" to true,
					"description" to fmt("Specify the name of {} container", kind),
				),
				"image" to obj(
					"type" to stringType,
					"required" to true,
					"description" to fmt("Specify the image of {} container", kind),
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
		Let("mount") to fmt("{}", p("mountName")),
		container to obj(
			"imagePullPolicy" to p("imagePullPolicy"),
			"volumeMounts" to marked(list.concat(arr(
				arr(
					obj(
						"name" to mount,
						"mountPath" to p("initMountPath"),
					),
				),
				p("extraVolumeMounts"),
			))).patchKey("name"),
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
			"name" to marked(stringType).usage("The name of the volume to be mounted"),
			"mountPath" to marked(stringType).usage("The mountPath for mount in the init container"),
		))).describe("Specify the extra volume mounts for the init container"),
	)),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"containers" to marked(arr(
						obj(
							"name" to ctx["name"],
							"volumeMounts" to marked(arr(
								obj(
									"name" to mount,
									"mountPath" to p("appMountPath"),
								),
							)).patchKey("name"),
						),
					)).patchKey("name"),
					"initContainers" to marked(arr(
						container,
					)).patchKey("name"),
					"volumes" to marked(arr(
						obj(
							"name" to mount,
							"emptyDir" to obj(),
						),
					)).patchKey("name"),
				),
			),
		),
	),
)
