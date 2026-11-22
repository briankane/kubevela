// storage, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val items = def("Items")
private val size = def("Size")
private val volumeSource = def("VolumeSource")
private val prefix = def("prefix")
private val v_ = def("v")
private val podTrait = local("PodTrait")
private val emptyDirs = local("emptyDirs")
private val hostPaths = local("hostPaths")
private val k = local("k")
private val mountOf = local("mountOf")
private val pvcs = local("pvcs")
private val v__ = local("v")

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
		size to cue("=~\"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)\$\""),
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
				each(For("v", pvcs), obj(
					"name" to add("pvc-", v__["name"]),
					"persistentVolumeClaim" to obj(
						"claimName" to v__["name"],
					),
				)),
			),
			arr(
				each(Clause("for v in configMaps if v.mountPath != _|_"), obj(
					"name" to add("configmap-", v__["name"]),
					"configMap" to obj(
						"defaultMode" to v__["defaultMode"],
						"name" to v__["name"],
						If(v__["items"].isSet()) to obj(
							"items" to v__["items"],
						),
					),
				)),
			),
			arr(
				each(Clause("for v in secrets if v.mountPath != _|_"), obj(
					"name" to add("secret-", v__["name"]),
					"secret" to obj(
						"defaultMode" to v__["defaultMode"],
						"secretName" to v__["name"],
						If(v__["items"].isSet()) to obj(
							"items" to v__["items"],
						),
					),
				)),
			),
			arr(
				each(For("v", emptyDirs), obj(
					"name" to add("emptydir-", v__["name"]),
					"emptyDir" to obj(
						"medium" to v__["medium"],
					),
				)),
			),
			arr(
				each(For("v", hostPaths), obj(
					"name" to add("hostpath-", v__["name"]),
					"hostPath" to obj(
						"path" to v__["path"],
						"type" to v__["type"],
					),
				)),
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
			Clause("if #v.readOnly != _|_ if #v.readOnly") to obj(
				"readOnly" to true,
			),
		),
		Let("mounts") to list.concat(arr(
			arr(
				each(Clause("for v in pvcs if v.volumeMode == \"Filesystem\""), all(mountOf, obj(
					prefix to "pvc-",
					v_ to v__,
				))),
			),
			arr(
				each(Clause("for v in configMaps if v.mountPath != _|_"), all(mountOf, obj(
					prefix to "configmap-",
					v_ to v__,
				))),
			),
			arr(
				each(Clause("for v in secrets if v.mountPath != _|_"), all(mountOf, obj(
					prefix to "secret-",
					v_ to v__,
				))),
			),
			arr(
				each(For("v", emptyDirs), all(mountOf, obj(
					prefix to "emptydir-",
					v_ to v__,
				))),
			),
			arr(
				each(For("v", hostPaths), obj(
					"name" to add("hostpath-", v__["name"]),
					"mountPath" to v__["mountPath"],
				)),
			),
		)),
		// Each key fed to an environment variable, as [name, source, key].
		Let("envKeys") to list.concat(arr(
			arr(
				each(Clause("for v in configMaps if v.mountToEnv != _|_"), arr(
					v__["mountToEnv"]["envName"],
					"configMapKeyRef",
					v__["name"],
					v__["mountToEnv"]["configMapKey"],
				)),
			),
			arr(
				each(Clause("for v in configMaps if v.mountToEnvs != _|_ for k in v.mountToEnvs"), arr(
					k["envName"],
					"configMapKeyRef",
					v__["name"],
					k["configMapKey"],
				)),
			),
			arr(
				each(Clause("for v in secrets if v.mountToEnv != _|_"), arr(
					v__["mountToEnv"]["envName"],
					"secretKeyRef",
					v__["name"],
					v__["mountToEnv"]["secretKey"],
				)),
			),
			arr(
				each(Clause("for v in secrets if v.mountToEnvs != _|_ for k in v.mountToEnvs"), arr(
					k["envName"],
					"secretKeyRef",
					v__["name"],
					k["secretKey"],
				)),
			),
		)),
		Let("devices") to arr(
			each(Clause("for v in pvcs if v.volumeMode == \"Block\""), obj(
				"name" to add("pvc-", v__["name"]),
				"devicePath" to v__["mountPath"],
				If(v__["subPath"].isSet()) to obj(
					"subPath" to v__["subPath"],
				),
			)),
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
						each(Clause("for i, v in vols if !list.Contains([for w in list.Slice(vols, 0, i) {w.name}], v.name)"), v__),
					),
					"containers" to cue("""[{
	// +patchKey=name
	// +patchStrategy=retainKeys
	env: [for e in envKeys {name: e[0], valueFrom: (e[1]): {name: e[2], key: e[3]}}]
	// +patchKey=name
	volumeDevices: devices
	// +patchKey=name
	volumeMounts: mounts
}, ...]"""),
				),
			),
		),
	),
	outputs = cue("""{
	for v in pvcs if v.mountOnly == false {
		"pvc-\(v.name)": resource: {
			apiVersion: "v1"
			kind:       "PersistentVolumeClaim"
			metadata: name: v.name
			spec: {
				accessModes: v.accessModes
				volumeMode:  v.volumeMode
				for k in ["volumeName", "storageClassName", "dataSourceRef", "dataSource", "selector"] if v[k] != _|_ {(k): v[k]}
				resources: requests: storage: [if v.resources.requests.storage != _|_ {v.resources.requests.storage}, "8Gi"][0]
				if v.resources.limits.storage != _|_ {
					resources: limits: storage: v.resources.limits.storage
				}
			}
		}
	}
	for v in configMaps if v.mountOnly == false {
		"configmap-\(v.name)": resource: {
			apiVersion: "v1"
			kind:       "ConfigMap"
			metadata: name: v.name
			if v.data != _|_ {
				data: v.data
			}
		}
	}
	for v in secrets if v.mountOnly == false {
		"secret-\(v.name)": resource: {
			apiVersion: "v1"
			kind:       "Secret"
			metadata: name: v.name
			for k in ["data", "stringData"] if v[k] != _|_ {(k): v[k]}
		}
	}
}"""),
)
