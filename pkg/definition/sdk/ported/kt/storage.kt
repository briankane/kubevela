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
				listFor(pvcs, { pvc -> obj(
						"name" to add("pvc-", pvc["name"]),
						"persistentVolumeClaim" to obj(
							"claimName" to pvc["name"],
						),
					) }),
			),
			arr(
				listFor(configMaps, { configMap_ -> onlyIf(configMap_["mountPath"].isSet(), obj(
						"name" to add("configmap-", configMap_["name"]),
						"configMap" to obj(
							"defaultMode" to configMap_["defaultMode"],
							"name" to configMap_["name"],
							If(configMap_["items"].isSet()) to obj(
								"items" to configMap_["items"],
							),
						),
					)) }),
			),
			arr(
				listFor(secrets, { secret_ -> onlyIf(secret_["mountPath"].isSet(), obj(
						"name" to add("secret-", secret_["name"]),
						"secret" to obj(
							"defaultMode" to secret_["defaultMode"],
							"secretName" to secret_["name"],
							If(secret_["items"].isSet()) to obj(
								"items" to secret_["items"],
							),
						),
					)) }),
			),
			arr(
				listFor(emptyDirs, { emptyDir -> obj(
						"name" to add("emptydir-", emptyDir["name"]),
						"emptyDir" to obj(
							"medium" to emptyDir["medium"],
						),
					) }),
			),
			arr(
				listFor(hostPaths, { hostPath -> obj(
						"name" to add("hostpath-", hostPath["name"]),
						"hostPath" to obj(
							"path" to hostPath["path"],
							"type" to hostPath["type"],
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
				listFor(pvcs, { pvc -> onlyIf(eq(pvc["volumeMode"], "Filesystem"), mountOf.with(obj(
						prefix to "pvc-",
						v_ to pvc,
					))) }),
			),
			arr(
				listFor(configMaps, { configMap_ -> onlyIf(configMap_["mountPath"].isSet(), mountOf.with(obj(
						prefix to "configmap-",
						v_ to configMap_,
					))) }),
			),
			arr(
				listFor(secrets, { secret_ -> onlyIf(secret_["mountPath"].isSet(), mountOf.with(obj(
						prefix to "secret-",
						v_ to secret_,
					))) }),
			),
			arr(
				listFor(emptyDirs, { emptyDir -> mountOf.with(obj(
						prefix to "emptydir-",
						v_ to emptyDir,
					)) }),
			),
			arr(
				listFor(hostPaths, { hostPath -> obj(
						"name" to add("hostpath-", hostPath["name"]),
						"mountPath" to hostPath["mountPath"],
					) }),
			),
		)),
		// Each key fed to an environment variable, as [name, source, key].
		Let("envKeys") to list.concat(arr(
			arr(
				listFor(configMaps, { configMap_ -> onlyIf(configMap_["mountToEnv"].isSet(), arr(
						configMap_["mountToEnv", "envName"],
						"configMapKeyRef",
						configMap_["name"],
						configMap_["mountToEnv", "configMapKey"],
					)) }),
			),
			arr(
				listFor(configMaps, { configMap_ -> onlyIf(configMap_["mountToEnvs"].isSet(), thenFor(configMap_["mountToEnvs"], { mountToEnv -> arr(
							mountToEnv["envName"],
							"configMapKeyRef",
							configMap_["name"],
							mountToEnv["configMapKey"],
						) })) }),
			),
			arr(
				listFor(secrets, { secret_ -> onlyIf(secret_["mountToEnv"].isSet(), arr(
						secret_["mountToEnv", "envName"],
						"secretKeyRef",
						secret_["name"],
						secret_["mountToEnv", "secretKey"],
					)) }),
			),
			arr(
				listFor(secrets, { secret_ -> onlyIf(secret_["mountToEnvs"].isSet(), thenFor(secret_["mountToEnvs"], { mountToEnv -> arr(
							mountToEnv["envName"],
							"secretKeyRef",
							secret_["name"],
							mountToEnv["secretKey"],
						) })) }),
			),
		)),
		Let("devices") to listFor(pvcs, { pvc -> onlyIf(eq(pvc["volumeMode"], "Block"), obj(
				"name" to add("pvc-", pvc["name"]),
				"devicePath" to pvc["mountPath"],
				If(pvc["subPath"].isSet()) to obj(
					"subPath" to pvc["subPath"],
				),
			)) }),
	),
	description = "Add storages on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params = decl(obj(
		"pvc" to paramOf(listType(obj(
			"name" to stringType,
			"mountOnly" to boolType.default(false),
			"mountPath" to stringType,
			optional("subPath") to marked(stringType).comment("+ui:advanced"),
			"volumeMode" to marked(stringType.default("Filesystem")).comment("+ui:advanced"),
			optional("volumeName") to marked(stringType).comment("+ui:advanced"),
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
			optional("dataSourceRef") to marked(volumeSource).comment("+ui:advanced"),
			optional("dataSource") to marked(volumeSource).comment("+ui:advanced"),
			optional("selector") to marked(obj(
				optional("matchLabels") to mapType(stringType),
				optional("matchExpressions") to listType(obj(
					"key" to stringType,
					"operator" to stringType,
					optional("values") to listType(stringType),
				)),
			)).comment("+ui:advanced"),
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
			optional("subPath") to marked(stringType).comment("+ui:advanced"),
			"defaultMode" to marked(intType.default(420)).comment("+ui:advanced"),
			"readOnly" to marked(boolType.default(false)).comment("+ui:advanced"),
			optional("data") to objectType,
			optional("items") to marked(items).comment("+ui:advanced"),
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
			optional("subPath") to marked(stringType).comment("+ui:advanced"),
			"defaultMode" to marked(intType.default(420)).comment("+ui:advanced"),
			"readOnly" to marked(boolType.default(false)).comment("+ui:advanced"),
			optional("stringData") to objectType,
			optional("data") to objectType,
			optional("items") to marked(items).comment("+ui:advanced"),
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
		spread(objFor(pvcs, { pvc -> onlyIf(eq(pvc["mountOnly"], false), obj(
				key(fmt("pvc-{}", pvc["name"])) to obj(
					"resource" to persistentVolumeClaim(obj(
						"metadata" to obj(
							"name" to pvc["name"],
						),
						"spec" to obj(
							"accessModes" to pvc["accessModes"],
							"volumeMode" to pvc["volumeMode"],
							spread(objFor(arr(
								"volumeName",
								"storageClassName",
								"dataSourceRef",
								"dataSource",
								"selector",
							), { item -> onlyIf(at(pvc, item).isSet(), obj(
									key(item) to at(pvc, item),
								)) })),
							"resources" to obj(
								"requests" to obj(
									"storage" to orElse(pvc["resources", "requests", "storage"], "8Gi"),
								),
							),
							If(pvc["resources", "limits", "storage"].isSet()) to obj(
								"resources" to obj(
									"limits" to obj(
										"storage" to pvc["resources", "limits", "storage"],
									),
								),
							),
						),
					)),
				),
			)) })),
		spread(objFor(configMaps, { configMap_ -> onlyIf(eq(configMap_["mountOnly"], false), obj(
				key(fmt("configmap-{}", configMap_["name"])) to obj(
					"resource" to configMap(obj(
						"metadata" to obj(
							"name" to configMap_["name"],
						),
						If(configMap_["data"].isSet()) to obj(
							"data" to configMap_["data"],
						),
					)),
				),
			)) })),
		spread(objFor(secrets, { secret_ -> onlyIf(eq(secret_["mountOnly"], false), obj(
				key(fmt("secret-{}", secret_["name"])) to obj(
					"resource" to secret(obj(
						"metadata" to obj(
							"name" to secret_["name"],
						),
						spread(objFor(arr(
							"data",
							"stringData",
						), { item -> onlyIf(at(secret_, item).isSet(), obj(
								key(item) to at(secret_, item),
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
