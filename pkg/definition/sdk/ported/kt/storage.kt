// storage, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val items = def("Items")
private val size = def("Size")
private val volumeSource = def("VolumeSource")
private val prefix = def("prefix")
private val v_ = def("v")
private val podTrait = local("PodTrait")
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
		Let("vols") to cue("""list.Concat([
	[for v in pvcs {name: "pvc-" + v.name, persistentVolumeClaim: claimName: v.name}],
	[for v in configMaps if v.mountPath != _|_ {
		name: "configmap-" + v.name
		configMap: {
			defaultMode: v.defaultMode
			name:        v.name
			if v.items != _|_ {
				items: v.items
			}
		}
	}],
	[for v in secrets if v.mountPath != _|_ {
		name: "secret-" + v.name
		secret: {
			defaultMode: v.defaultMode
			secretName:  v.name
			if v.items != _|_ {
				items: v.items
			}
		}
	}],
	[for v in emptyDirs {name: "emptydir-" + v.name, emptyDir: medium: v.medium}],
	[for v in hostPaths {name: "hostpath-" + v.name, hostPath: {path: v.path, type: v.type}}],
])"""),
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
		Let("mounts") to cue("""list.Concat([
	[for v in pvcs if v.volumeMode == "Filesystem" {mountOf & {#prefix: "pvc-", #v: v}}],
	[for v in configMaps if v.mountPath != _|_ {mountOf & {#prefix: "configmap-", #v: v}}],
	[for v in secrets if v.mountPath != _|_ {mountOf & {#prefix: "secret-", #v: v}}],
	[for v in emptyDirs {mountOf & {#prefix: "emptydir-", #v: v}}],
	[for v in hostPaths {name: "hostpath-" + v.name, mountPath: v.mountPath}],
])"""),
		// Each key fed to an environment variable, as [name, source, key].
		Let("envKeys") to list.concat(arr(
			cue("[for v in configMaps if v.mountToEnv != _|_ {[v.mountToEnv.envName, \"configMapKeyRef\", v.name, v.mountToEnv.configMapKey]}]"),
			cue("[for v in configMaps if v.mountToEnvs != _|_ for k in v.mountToEnvs {[k.envName, \"configMapKeyRef\", v.name, k.configMapKey]}]"),
			cue("[for v in secrets if v.mountToEnv != _|_ {[v.mountToEnv.envName, \"secretKeyRef\", v.name, v.mountToEnv.secretKey]}]"),
			cue("[for v in secrets if v.mountToEnvs != _|_ for k in v.mountToEnvs {[k.envName, \"secretKeyRef\", v.name, k.secretKey]}]"),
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
					"volumes" to cue("[for i, v in vols if !list.Contains([for w in list.Slice(vols, 0, i) {w.name}], v.name) {v}]"),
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
