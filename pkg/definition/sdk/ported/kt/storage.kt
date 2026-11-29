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
		Let("PodTrait") to traitSchema.with(obj(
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
				listFor(pvcs, { pvc2 -> obj(
						"name" to add("pvc-", pvc2["name"]),
						"persistentVolumeClaim" to obj(
							"claimName" to pvc2["name"],
						),
					) }),
			),
			arr(
				listFor(configMaps, { configMap2 -> onlyIf(configMap2["mountPath"].isSet(), obj(
						"name" to add("configmap-", configMap2["name"]),
						"configMap" to obj(
							"defaultMode" to configMap2["defaultMode"],
							"name" to configMap2["name"],
							If(configMap2["items"].isSet()) to obj(
								"items" to configMap2["items"],
							),
						),
					)) }),
			),
			arr(
				listFor(secrets, { secret2 -> onlyIf(secret2["mountPath"].isSet(), obj(
						"name" to add("secret-", secret2["name"]),
						"secret" to obj(
							"defaultMode" to secret2["defaultMode"],
							"secretName" to secret2["name"],
							If(secret2["items"].isSet()) to obj(
								"items" to secret2["items"],
							),
						),
					)) }),
			),
			arr(
				listFor(emptyDirs, { emptyDir2 -> obj(
						"name" to add("emptydir-", emptyDir2["name"]),
						"emptyDir" to obj(
							"medium" to emptyDir2["medium"],
						),
					) }),
			),
			arr(
				listFor(hostPaths, { hostPath2 -> obj(
						"name" to add("hostpath-", hostPath2["name"]),
						"hostPath" to obj(
							"path" to hostPath2["path"],
							"type" to hostPath2["type"],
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
				listFor(pvcs, { pvc2 -> onlyIf(eq(pvc2["volumeMode"], "Filesystem"), mountOf.with(obj(
						prefix to "pvc-",
						v_ to pvc2,
					))) }),
			),
			arr(
				listFor(configMaps, { configMap2 -> onlyIf(configMap2["mountPath"].isSet(), mountOf.with(obj(
						prefix to "configmap-",
						v_ to configMap2,
					))) }),
			),
			arr(
				listFor(secrets, { secret2 -> onlyIf(secret2["mountPath"].isSet(), mountOf.with(obj(
						prefix to "secret-",
						v_ to secret2,
					))) }),
			),
			arr(
				listFor(emptyDirs, { emptyDir2 -> mountOf.with(obj(
						prefix to "emptydir-",
						v_ to emptyDir2,
					)) }),
			),
			arr(
				listFor(hostPaths, { hostPath2 -> obj(
						"name" to add("hostpath-", hostPath2["name"]),
						"mountPath" to hostPath2["mountPath"],
					) }),
			),
		)),
		// Each key fed to an environment variable, as [name, source, key].
		Let("envKeys") to list.concat(arr(
			arr(
				listFor(configMaps, { configMap2 -> onlyIf(configMap2["mountToEnv"].isSet(), arr(
						configMap2["mountToEnv", "envName"],
						"configMapKeyRef",
						configMap2["name"],
						configMap2["mountToEnv", "configMapKey"],
					)) }),
			),
			arr(
				listFor(configMaps, { configMap2 -> onlyIf(configMap2["mountToEnvs"].isSet(), thenFor(configMap2["mountToEnvs"], { mountToEnv2 -> arr(
							mountToEnv2["envName"],
							"configMapKeyRef",
							configMap2["name"],
							mountToEnv2["configMapKey"],
						) })) }),
			),
			arr(
				listFor(secrets, { secret2 -> onlyIf(secret2["mountToEnv"].isSet(), arr(
						secret2["mountToEnv", "envName"],
						"secretKeyRef",
						secret2["name"],
						secret2["mountToEnv", "secretKey"],
					)) }),
			),
			arr(
				listFor(secrets, { secret2 -> onlyIf(secret2["mountToEnvs"].isSet(), thenFor(secret2["mountToEnvs"], { mountToEnv2 -> arr(
							mountToEnv2["envName"],
							"secretKeyRef",
							secret2["name"],
							mountToEnv2["secretKey"],
						) })) }),
			),
		)),
		Let("devices") to listFor(pvcs, { pvc2 -> onlyIf(eq(pvc2["volumeMode"], "Block"), obj(
				"name" to add("pvc-", pvc2["name"]),
				"devicePath" to pvc2["mountPath"],
				If(pvc2["subPath"].isSet()) to obj(
					"subPath" to pvc2["subPath"],
				),
			)) }),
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
	outputs = obj(
		spread(objFor(pvcs, { pvc2 -> onlyIf(eq(pvc2["mountOnly"], false), obj(
				key(fmt("pvc-{}", pvc2["name"])) to obj(
					"resource" to persistentVolumeClaim(obj(
						"metadata" to obj(
							"name" to pvc2["name"],
						),
						"spec" to obj(
							"accessModes" to pvc2["accessModes"],
							"volumeMode" to pvc2["volumeMode"],
							spread(objFor(arr(
								"volumeName",
								"storageClassName",
								"dataSourceRef",
								"dataSource",
								"selector",
							), { item -> onlyIf(at(pvc2, item).isSet(), obj(
									key(item) to at(pvc2, item),
								)) })),
							"resources" to obj(
								"requests" to obj(
									"storage" to orElse(pvc2["resources", "requests", "storage"], "8Gi"),
								),
							),
							If(pvc2["resources", "limits", "storage"].isSet()) to obj(
								"resources" to obj(
									"limits" to obj(
										"storage" to pvc2["resources", "limits", "storage"],
									),
								),
							),
						),
					)),
				),
			)) })),
		spread(objFor(configMaps, { configMap2 -> onlyIf(eq(configMap2["mountOnly"], false), obj(
				key(fmt("configmap-{}", configMap2["name"])) to obj(
					"resource" to configMap(obj(
						"metadata" to obj(
							"name" to configMap2["name"],
						),
						If(configMap2["data"].isSet()) to obj(
							"data" to configMap2["data"],
						),
					)),
				),
			)) })),
		spread(objFor(secrets, { secret2 -> onlyIf(eq(secret2["mountOnly"], false), obj(
				key(fmt("secret-{}", secret2["name"])) to obj(
					"resource" to secret(obj(
						"metadata" to obj(
							"name" to secret2["name"],
						),
						spread(objFor(arr(
							"data",
							"stringData",
						), { item -> onlyIf(at(secret2, item).isSet(), obj(
								key(item) to at(secret2, item),
							)) })),
					)),
				),
			)) })),
	),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"volumes" to marked(listForKV(vols, { key_, vol -> onlyIf(not(list.contains(listFor(list.slice(vols, 0, key_), { item -> item["name"] }), vol["name"])), vol) })).patchKey("name"),
					"containers" to arr(
						obj(
							"env" to marked(listFor(envKeys, { envKey -> obj(
									"name" to at(envKey, 0),
									"valueFrom" to obj(
										key(at(envKey, 1)) to obj(
											"name" to at(envKey, 2),
											"key" to at(envKey, 3),
										),
									),
								) })).patchKey("name").patchStrategy("retainKeys"),
							"volumeDevices" to marked(devices).patchKey("name"),
							"volumeMounts" to marked(mounts).patchKey("name"),
						),
						rest,
					),
				),
			),
		),
	),
)
