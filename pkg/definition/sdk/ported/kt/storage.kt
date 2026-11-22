// storage, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val items = def("Items")
private val size = def("Size")
private val volumeSource = def("VolumeSource")
private val prefix = def("prefix")
private val v_ = def("v")
private val podTrait = local("PodTrait")
private val configMaps = local("configMaps")
private val devices = local("devices")
private val emptyDirs = local("emptyDirs")
private val envKeys = local("envKeys")
private val hostPaths = local("hostPaths")
private val mountOf = local("mountOf")
private val mounts = local("mounts")
private val pvcs = local("pvcs")
private val secrets = local("secrets")
private val vols = local("vols")

/** storage publishes storage. */
fun storage(): String = defineTrait(
	name = "storage",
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
		size to anyType.matches("^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)\$"),
		// A data source for a PVC.
		volumeSource to obj(
			"name" to stringType,
			"kind" to stringType,
			"apiGroup" to stringType,
		),
		// Keys of a ConfigMap or Secret projected into the volume.
		items to listType(obj(
			"key" to stringType,
			"path" to stringType,
			"mode" to intType.default(511),
		)),
	),
	with = listOf(podTrait),
	more = obj(
		Let("pvcs") to orElse(p("pvc"), arr()),
		Let("configMaps") to orElse(p("configMap"), arr()),
		Let("secrets") to orElse(p("secret"), arr()),
		Let("emptyDirs") to orElse(p("emptyDir"), arr()),
		Let("hostPaths") to orElse(p("hostPath"), arr()),
		Let("vols") to list.concat(arr(
			arr(
				listFor(pvcs, { v__ -> obj(
						"name" to add("pvc-", v__["name"]),
						"persistentVolumeClaim" to obj(
							"claimName" to v__["name"],
						),
					) }),
			),
			arr(
				listFor(configMaps, { v__ -> onlyIf(v__["mountPath"].isSet(), obj(
						"name" to add("configmap-", v__["name"]),
						"configMap" to obj(
							"defaultMode" to v__["defaultMode"],
							"name" to v__["name"],
							If(v__["items"].isSet()) to obj(
								"items" to v__["items"],
							),
						),
					)) }),
			),
			arr(
				listFor(secrets, { v__ -> onlyIf(v__["mountPath"].isSet(), obj(
						"name" to add("secret-", v__["name"]),
						"secret" to obj(
							"defaultMode" to v__["defaultMode"],
							"secretName" to v__["name"],
							If(v__["items"].isSet()) to obj(
								"items" to v__["items"],
							),
						),
					)) }),
			),
			arr(
				listFor(emptyDirs, { v__ -> obj(
						"name" to add("emptydir-", v__["name"]),
						"emptyDir" to obj(
							"medium" to v__["medium"],
						),
					) }),
			),
			arr(
				listFor(hostPaths, { v__ -> obj(
						"name" to add("hostpath-", v__["name"]),
						"hostPath" to obj(
							"path" to v__["path"],
							"type" to v__["type"],
						),
					) }),
			),
		)),
		// A mount of the volume named prefix + v.name, read-only if v asks for it.
		Let("mountOf") to obj(
			prefix to stringType,
			v_ to objectType,
			"name" to add(prefix, v_["name"]),
			"mountPath" to v_["mountPath"],
			If(v_["subPath"].isSet()) to obj(
				"subPath" to v_["subPath"],
			),
			If(v_["readOnly"].isSet()) to obj(
				If(v_["readOnly"]) to obj(
					"readOnly" to true,
				),
			),
		),
		Let("mounts") to list.concat(arr(
			arr(
				listFor(pvcs, { v__ -> onlyIf(eq(v__["volumeMode"], "Filesystem"), all(mountOf, obj(
						prefix to "pvc-",
						v_ to v__,
					))) }),
			),
			arr(
				listFor(configMaps, { v__ -> onlyIf(v__["mountPath"].isSet(), all(mountOf, obj(
						prefix to "configmap-",
						v_ to v__,
					))) }),
			),
			arr(
				listFor(secrets, { v__ -> onlyIf(v__["mountPath"].isSet(), all(mountOf, obj(
						prefix to "secret-",
						v_ to v__,
					))) }),
			),
			arr(
				listFor(emptyDirs, { v__ -> all(mountOf, obj(
						prefix to "emptydir-",
						v_ to v__,
					)) }),
			),
			arr(
				listFor(hostPaths, { v__ -> obj(
						"name" to add("hostpath-", v__["name"]),
						"mountPath" to v__["mountPath"],
					) }),
			),
		)),
		// Each key fed to an environment variable, as [name, source, key].
		Let("envKeys") to list.concat(arr(
			arr(
				listFor(configMaps, { v__ -> onlyIf(v__["mountToEnv"].isSet(), arr(
						v__["mountToEnv"]["envName"],
						"configMapKeyRef",
						v__["name"],
						v__["mountToEnv"]["configMapKey"],
					)) }),
			),
			arr(
				listFor(configMaps, { v__ -> onlyIf(v__["mountToEnvs"].isSet(), thenFor(v__["mountToEnvs"], { k -> arr(
							k["envName"],
							"configMapKeyRef",
							v__["name"],
							k["configMapKey"],
						) })) }),
			),
			arr(
				listFor(secrets, { v__ -> onlyIf(v__["mountToEnv"].isSet(), arr(
						v__["mountToEnv"]["envName"],
						"secretKeyRef",
						v__["name"],
						v__["mountToEnv"]["secretKey"],
					)) }),
			),
			arr(
				listFor(secrets, { v__ -> onlyIf(v__["mountToEnvs"].isSet(), thenFor(v__["mountToEnvs"], { k -> arr(
							k["envName"],
							"secretKeyRef",
							v__["name"],
							k["secretKey"],
						) })) }),
			),
		)),
		Let("devices") to arr(
			listFor(pvcs, { v__ -> onlyIf(eq(v__["volumeMode"], "Block"), obj(
					"name" to add("pvc-", v__["name"]),
					"devicePath" to v__["mountPath"],
					If(v__["subPath"].isSet()) to obj(
						"subPath" to v__["subPath"],
					),
				)) }),
		),
	),
	description = "Add storages on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params = decl(obj(
		"pvc" to paramOf(listType(obj(
			"name" to stringType,
			"mountOnly" to boolType.default(false),
			"mountPath" to stringType,
			optional("subPath") to stringType,
			"volumeMode" to stringType.default("Filesystem"),
			optional("volumeName") to stringType,
			"accessModes" to listType(stringType).default(arr(
				"ReadWriteOnce",
			)),
			optional("storageClassName") to stringType,
			optional("resources") to obj(
				"requests" to obj(
					"storage" to size,
				),
				optional("limits") to obj(
					"storage" to size,
				),
			),
			optional("dataSourceRef") to volumeSource,
			optional("dataSource") to volumeSource,
			optional("selector") to obj(
				optional("matchLabels") to mapType(stringType),
				optional("matchExpressions") to listType(obj(
					"key" to stringType,
					"operator" to stringType,
					optional("values") to listType(stringType),
				)),
			),
		))).describe("Declare pvc type storage").optional(),
		"configMap" to paramOf(listType(obj(
			"name" to stringType,
			"mountOnly" to boolType.default(false),
			optional("mountToEnv") to obj(
				"envName" to stringType,
				"configMapKey" to stringType,
			),
			optional("mountToEnvs") to listType(obj(
				"envName" to stringType,
				"configMapKey" to stringType,
			)),
			optional("mountPath") to stringType,
			optional("subPath") to stringType,
			"defaultMode" to intType.default(420),
			"readOnly" to boolType.default(false),
			optional("data") to objectType,
			optional("items") to items,
		))).describe("Declare config map type storage").optional(),
		"secret" to paramOf(listType(obj(
			"name" to stringType,
			"mountOnly" to boolType.default(false),
			optional("mountToEnv") to obj(
				"envName" to stringType,
				"secretKey" to stringType,
			),
			optional("mountToEnvs") to listType(obj(
				"envName" to stringType,
				"secretKey" to stringType,
			)),
			"mountPath" to stringType,
			optional("subPath") to stringType,
			"defaultMode" to intType.default(420),
			"readOnly" to boolType.default(false),
			optional("stringData") to objectType,
			optional("data") to objectType,
			optional("items") to items,
		))).describe("Declare secret type storage").optional(),
		"emptyDir" to paramOf(listType(obj(
			"name" to stringType,
			"mountPath" to stringType,
			optional("subPath") to stringType,
			"medium" to oneOf("Memory").default(""),
		))).describe("Declare empty dir type storage").optional(),
		"hostPath" to paramOf(listType(obj(
			"name" to stringType,
			"path" to stringType,
			"mountPath" to stringType,
			"type" to oneOf("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
		))).describe("Declare host path type storage").optional(),
	)),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					Doc("volumes") to patchKey("name"),
					"volumes" to arr(
						listForKV(vols, { i, v__ -> onlyIf(not(list.contains(arr(
								listFor(list.slice(vols, 0, i), { w -> w["name"] }),
							), v__["name"])), v__) }),
					),
					"containers" to arr(
						obj(
							Doc("env") to markers(patchKey("name"), patchStrategy("retainKeys")),
							"env" to arr(
								listFor(envKeys, { e -> obj(
										"name" to at(e, 0),
										"valueFrom" to obj(
											key(at(e, 1)) to obj(
												"name" to at(e, 2),
												"key" to at(e, 3),
											),
										),
									) }),
							),
							Doc("volumeDevices") to patchKey("name"),
							"volumeDevices" to devices,
							Doc("volumeMounts") to patchKey("name"),
							"volumeMounts" to mounts,
						),
						rest,
					),
				),
			),
		),
	),
	outputs = obj(
		embed() to objFor(pvcs, { v__ -> onlyIf(eq(v__["mountOnly"], false), obj(
				key(fmt("pvc-{}", v__["name"])) to obj(
					"resource" to persistentVolumeClaim(obj(
						"metadata" to obj(
							"name" to v__["name"],
						),
						"spec" to obj(
							"accessModes" to v__["accessModes"],
							"volumeMode" to v__["volumeMode"],
							embed() to objFor(arr(
								"volumeName",
								"storageClassName",
								"dataSourceRef",
								"dataSource",
								"selector",
							), { k -> onlyIf(at(v__, k).isSet(), obj(
									key(k) to at(v__, k),
								)) }),
							"resources" to obj(
								"requests" to obj(
									"storage" to orElse(v__["resources"]["requests"]["storage"], "8Gi"),
								),
							),
							If(v__["resources"]["limits"]["storage"].isSet()) to obj(
								"resources" to obj(
									"limits" to obj(
										"storage" to v__["resources"]["limits"]["storage"],
									),
								),
							),
						),
					)),
				),
			)) }),
		embed() to objFor(configMaps, { v__ -> onlyIf(eq(v__["mountOnly"], false), obj(
				key(fmt("configmap-{}", v__["name"])) to obj(
					"resource" to configMap(obj(
						"metadata" to obj(
							"name" to v__["name"],
						),
						If(v__["data"].isSet()) to obj(
							"data" to v__["data"],
						),
					)),
				),
			)) }),
		embed() to objFor(secrets, { v__ -> onlyIf(eq(v__["mountOnly"], false), obj(
				key(fmt("secret-{}", v__["name"])) to obj(
					"resource" to secret(obj(
						"metadata" to obj(
							"name" to v__["name"],
						),
						embed() to objFor(arr(
							"data",
							"stringData",
						), { k -> onlyIf(at(v__, k).isSet(), obj(
								key(k) to at(v__, k),
							)) }),
					)),
				),
			)) }),
	),
)
