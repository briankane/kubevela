"""storage, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (If, Let, add, any_type, at, bool_type, context, decl, def_, eq, int_type, key,
                                     list_for, list_for_kv, list_type, local, map_type, marked, not_, obj_for,
                                     object_type, one_of, only_if, optional, or_else, param_of, param_refs, rest,
                                     spread, string_type, then_for, trait_schema)
from vela_definitions.roles import define_trait
from vela_definitions.kinds import config_map, persistent_volume_claim, secret
from vela_definitions.stdlib import list_

p = param_refs()
ctx = context()
items = def_("Items")
size = def_("Size")
volumeSource = def_("VolumeSource")
prefix = def_("prefix")
v = def_("v")
podTrait = local("PodTrait")
configMaps = local("configMaps")
devices = local("devices")
emptyDirs = local("emptyDirs")
envKeys = local("envKeys")
hostPaths = local("hostPaths")
mountOf = local("mountOf")
mounts = local("mounts")
pvcs = local("pvcs")
secrets = local("secrets")
vols = local("vols")

print(define_trait(
	"storage",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): trait_schema.with_({
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		size: any_type.matches("^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"),
		# A data source for a PVC.
		volumeSource: {
			"name": string_type,
			"kind": string_type,
			"apiGroup": string_type,
		},
		# Keys of a ConfigMap or Secret projected into the volume.
		items: list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
	},
	with_=[podTrait],
	more={
		Let("pvcs"): or_else(p.pvc, []),
		Let("configMaps"): or_else(p.configMap, []),
		Let("secrets"): or_else(p.secret, []),
		Let("emptyDirs"): or_else(p.emptyDir, []),
		Let("hostPaths"): or_else(p.hostPath, []),
		Let("vols"): list_.concat([
			[
				list_for(pvcs, lambda pvc2: {
						"name": add("pvc-", pvc2.name),
						"persistentVolumeClaim": {
							"claimName": pvc2.name,
						},
					}),
			],
			[
				list_for(configMaps, lambda configMap2: only_if(configMap2.mountPath.is_set(), {
						"name": add("configmap-", configMap2.name),
						"configMap": {
							"defaultMode": configMap2.defaultMode,
							"name": configMap2.name,
							If(configMap2.items.is_set()): {
								"items": configMap2.items,
							},
						},
					})),
			],
			[
				list_for(secrets, lambda secret2: only_if(secret2.mountPath.is_set(), {
						"name": add("secret-", secret2.name),
						"secret": {
							"defaultMode": secret2.defaultMode,
							"secretName": secret2.name,
							If(secret2.items.is_set()): {
								"items": secret2.items,
							},
						},
					})),
			],
			[
				list_for(emptyDirs, lambda emptyDir2: {
						"name": add("emptydir-", emptyDir2.name),
						"emptyDir": {
							"medium": emptyDir2.medium,
						},
					}),
			],
			[
				list_for(hostPaths, lambda hostPath2: {
						"name": add("hostpath-", hostPath2.name),
						"hostPath": {
							"path": hostPath2.path,
							"type": hostPath2.type,
						},
					}),
			],
		]),
		# A mount of the volume named prefix + v.name, read-only if v asks for it.
		Let("mountOf"): {
			prefix: string_type,
			v: object_type,
			"name": add(prefix, v.name),
			"mountPath": v.mountPath,
			If(v.subPath.is_set()): {
				"subPath": v.subPath,
			},
			If(v.readOnly.is_set()): {
				If(v.readOnly): {
					"readOnly": True,
				},
			},
		},
		Let("mounts"): list_.concat([
			[
				list_for(pvcs, lambda pvc2: only_if(eq(pvc2.volumeMode, "Filesystem"), mountOf.with_({
						prefix: "pvc-",
						v: pvc2,
					}))),
			],
			[
				list_for(configMaps, lambda configMap2: only_if(configMap2.mountPath.is_set(), mountOf.with_({
						prefix: "configmap-",
						v: configMap2,
					}))),
			],
			[
				list_for(secrets, lambda secret2: only_if(secret2.mountPath.is_set(), mountOf.with_({
						prefix: "secret-",
						v: secret2,
					}))),
			],
			[
				list_for(emptyDirs, lambda emptyDir2: mountOf.with_({
						prefix: "emptydir-",
						v: emptyDir2,
					})),
			],
			[
				list_for(hostPaths, lambda hostPath2: {
						"name": add("hostpath-", hostPath2.name),
						"mountPath": hostPath2.mountPath,
					}),
			],
		]),
		# Each key fed to an environment variable, as [name, source, key].
		Let("envKeys"): list_.concat([
			[
				list_for(configMaps, lambda configMap2: only_if(configMap2.mountToEnv.is_set(), [
						configMap2.mountToEnv.envName,
						"configMapKeyRef",
						configMap2.name,
						configMap2.mountToEnv.configMapKey,
					])),
			],
			[
				list_for(configMaps, lambda configMap2: only_if(configMap2.mountToEnvs.is_set(), then_for(configMap2.mountToEnvs, lambda mountToEnv2: [
							mountToEnv2.envName,
							"configMapKeyRef",
							configMap2.name,
							mountToEnv2.configMapKey,
						]))),
			],
			[
				list_for(secrets, lambda secret2: only_if(secret2.mountToEnv.is_set(), [
						secret2.mountToEnv.envName,
						"secretKeyRef",
						secret2.name,
						secret2.mountToEnv.secretKey,
					])),
			],
			[
				list_for(secrets, lambda secret2: only_if(secret2.mountToEnvs.is_set(), then_for(secret2.mountToEnvs, lambda mountToEnv2: [
							mountToEnv2.envName,
							"secretKeyRef",
							secret2.name,
							mountToEnv2.secretKey,
						]))),
			],
		]),
		Let("devices"): list_for(pvcs, lambda pvc2: only_if(eq(pvc2.volumeMode, "Block"), {
				"name": add("pvc-", pvc2.name),
				"devicePath": pvc2.mountPath,
				If(pvc2.subPath.is_set()): {
					"subPath": pvc2.subPath,
				},
			})),
	},
	description="Add storages on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params=decl({
		"pvc": param_of(list_type({
	"name": string_type,
	"mountOnly": bool_type.default(False),
	"mountPath": string_type,
	optional("subPath"): string_type,
	"volumeMode": string_type.default("Filesystem"),
	optional("volumeName"): string_type,
	"accessModes": list_type(string_type).default([
		"ReadWriteOnce",
	]),
	optional("storageClassName"): string_type,
	optional("resources"): {
		"requests": {
			"storage": size,
		},
		optional("limits"): {
			"storage": size,
		},
	},
	optional("dataSourceRef"): volumeSource,
	optional("dataSource"): volumeSource,
	optional("selector"): {
		optional("matchLabels"): map_type(string_type),
		optional("matchExpressions"): list_type({
			"key": string_type,
			"operator": string_type,
			optional("values"): list_type(string_type),
		}),
	},
})).describe("Declare pvc type storage").optional(),
		"configMap": param_of(list_type({
	"name": string_type,
	"mountOnly": bool_type.default(False),
	optional("mountToEnv"): {
		"envName": string_type,
		"configMapKey": string_type,
	},
	optional("mountToEnvs"): list_type({
		"envName": string_type,
		"configMapKey": string_type,
	}),
	optional("mountPath"): string_type,
	optional("subPath"): string_type,
	"defaultMode": int_type.default(420),
	"readOnly": bool_type.default(False),
	optional("data"): object_type,
	optional("items"): items,
})).describe("Declare config map type storage").optional(),
		"secret": param_of(list_type({
	"name": string_type,
	"mountOnly": bool_type.default(False),
	optional("mountToEnv"): {
		"envName": string_type,
		"secretKey": string_type,
	},
	optional("mountToEnvs"): list_type({
		"envName": string_type,
		"secretKey": string_type,
	}),
	"mountPath": string_type,
	optional("subPath"): string_type,
	"defaultMode": int_type.default(420),
	"readOnly": bool_type.default(False),
	optional("stringData"): object_type,
	optional("data"): object_type,
	optional("items"): items,
})).describe("Declare secret type storage").optional(),
		"emptyDir": param_of(list_type({
	"name": string_type,
	"mountPath": string_type,
	optional("subPath"): string_type,
	"medium": one_of("Memory").default(""),
})).describe("Declare empty dir type storage").optional(),
		"hostPath": param_of(list_type({
	"name": string_type,
	"path": string_type,
	"mountPath": string_type,
	"type": one_of("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
})).describe("Declare host path type storage").optional(),
	}),
	outputs={
		**spread(obj_for(pvcs, lambda pvc2: only_if(eq(pvc2.mountOnly, False), {
				key(fmt("pvc-{}", pvc2.name)): {
					"resource": persistent_volume_claim({
						"metadata": {
							"name": pvc2.name,
						},
						"spec": {
							"accessModes": pvc2.accessModes,
							"volumeMode": pvc2.volumeMode,
							**spread(obj_for([
								"volumeName",
								"storageClassName",
								"dataSourceRef",
								"dataSource",
								"selector",
							], lambda item: only_if(at(pvc2, item).is_set(), {
									key(item): at(pvc2, item),
								}))),
							"resources": {
								"requests": {
									"storage": or_else(pvc2.resources.requests.storage, "8Gi"),
								},
							},
							If(pvc2.resources.limits.storage.is_set()): {
								"resources": {
									"limits": {
										"storage": pvc2.resources.limits.storage,
									},
								},
							},
						},
					}),
				},
			}))),
		**spread(obj_for(configMaps, lambda configMap2: only_if(eq(configMap2.mountOnly, False), {
				key(fmt("configmap-{}", configMap2.name)): {
					"resource": config_map({
						"metadata": {
							"name": configMap2.name,
						},
						If(configMap2.data.is_set()): {
							"data": configMap2.data,
						},
					}),
				},
			}))),
		**spread(obj_for(secrets, lambda secret2: only_if(eq(secret2.mountOnly, False), {
				key(fmt("secret-{}", secret2.name)): {
					"resource": secret({
						"metadata": {
							"name": secret2.name,
						},
						**spread(obj_for([
							"data",
							"stringData",
						], lambda item: only_if(at(secret2, item).is_set(), {
								key(item): at(secret2, item),
							}))),
					}),
				},
			}))),
	},
	patch={
		"spec": {
			"template": {
				"spec": {
					"volumes": marked(list_for_kv(vols, lambda key_, vol: only_if(not_(list_.contains(list_for(list_.slice(vols, 0, key_), lambda item: item.name), vol.name)), vol))).patch_key("name"),
					"containers": [
						{
							"env": marked(list_for(envKeys, lambda envKey: {
									"name": at(envKey, 0),
									"valueFrom": {
										key(at(envKey, 1)): {
											"name": at(envKey, 2),
											"key": at(envKey, 3),
										},
									},
								})).patch_key("name").patch_strategy("retainKeys"),
							"volumeDevices": marked(devices).patch_key("name"),
							"volumeMounts": marked(mounts).patch_key("name"),
						},
						rest,
					],
				},
			},
		},
	},
))
