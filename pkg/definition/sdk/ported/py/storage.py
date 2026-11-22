"""storage, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, add, all_of, and_, any_type, at, bool_type, call,
                                     clauses, context, cue, decl, def_, each, eq, int_type, key, list_type, local,
                                     map_type, markers, ne, not_, object_type, one_of, optional, or_, or_else, param_of,
                                     param_refs, patch_key, patch_strategy, raw_param, rest, string_type, trait_schema)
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
e = local("e")
emptyDirs = local("emptyDirs")
envKeys = local("envKeys")
hostPaths = local("hostPaths")
i = local("i")
k = local("k")
mountOf = local("mountOf")
mounts = local("mounts")
pvcs = local("pvcs")
secrets = local("secrets")
v_ = local("v")
vols = local("vols")
w = local("w")

print(define_trait(
	"storage",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(trait_schema, {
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
				each(For("v", pvcs), {
					"name": add("pvc-", v_.name),
					"persistentVolumeClaim": {
						"claimName": v_.name,
					},
				}),
			],
			[
				each(clauses(For("v", configMaps), If(v_.mountPath.is_set())), {
					"name": add("configmap-", v_.name),
					"configMap": {
						"defaultMode": v_.defaultMode,
						"name": v_.name,
						If(v_.items.is_set()): {
							"items": v_.items,
						},
					},
				}),
			],
			[
				each(clauses(For("v", secrets), If(v_.mountPath.is_set())), {
					"name": add("secret-", v_.name),
					"secret": {
						"defaultMode": v_.defaultMode,
						"secretName": v_.name,
						If(v_.items.is_set()): {
							"items": v_.items,
						},
					},
				}),
			],
			[
				each(For("v", emptyDirs), {
					"name": add("emptydir-", v_.name),
					"emptyDir": {
						"medium": v_.medium,
					},
				}),
			],
			[
				each(For("v", hostPaths), {
					"name": add("hostpath-", v_.name),
					"hostPath": {
						"path": v_.path,
						"type": v_.type,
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
			clauses(If(v.readOnly.is_set()), If(v.readOnly)): {
				"readOnly": True,
			},
		},
		Let("mounts"): list_.concat([
			[
				each(clauses(For("v", pvcs), If(eq(v_.volumeMode, "Filesystem"))), all_of(mountOf, {
					prefix: "pvc-",
					v: v_,
				})),
			],
			[
				each(clauses(For("v", configMaps), If(v_.mountPath.is_set())), all_of(mountOf, {
					prefix: "configmap-",
					v: v_,
				})),
			],
			[
				each(clauses(For("v", secrets), If(v_.mountPath.is_set())), all_of(mountOf, {
					prefix: "secret-",
					v: v_,
				})),
			],
			[
				each(For("v", emptyDirs), all_of(mountOf, {
					prefix: "emptydir-",
					v: v_,
				})),
			],
			[
				each(For("v", hostPaths), {
					"name": add("hostpath-", v_.name),
					"mountPath": v_.mountPath,
				}),
			],
		]),
		# Each key fed to an environment variable, as [name, source, key].
		Let("envKeys"): list_.concat([
			[
				each(clauses(For("v", configMaps), If(v_.mountToEnv.is_set())), [
					v_.mountToEnv.envName,
					"configMapKeyRef",
					v_.name,
					v_.mountToEnv.configMapKey,
				]),
			],
			[
				each(clauses(For("v", configMaps), If(v_.mountToEnvs.is_set()), For("k", v_.mountToEnvs)), [
					k.envName,
					"configMapKeyRef",
					v_.name,
					k.configMapKey,
				]),
			],
			[
				each(clauses(For("v", secrets), If(v_.mountToEnv.is_set())), [
					v_.mountToEnv.envName,
					"secretKeyRef",
					v_.name,
					v_.mountToEnv.secretKey,
				]),
			],
			[
				each(clauses(For("v", secrets), If(v_.mountToEnvs.is_set()), For("k", v_.mountToEnvs)), [
					k.envName,
					"secretKeyRef",
					v_.name,
					k.secretKey,
				]),
			],
		]),
		Let("devices"): [
			each(clauses(For("v", pvcs), If(eq(v_.volumeMode, "Block"))), {
				"name": add("pvc-", v_.name),
				"devicePath": v_.mountPath,
				If(v_.subPath.is_set()): {
					"subPath": v_.subPath,
				},
			}),
		],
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
	patch={
		"spec": {
			"template": {
				"spec": {
					Doc("volumes"): patch_key("name"),
					"volumes": [
						each(clauses(For("i, v", vols), If(not_(list_.contains([
							each(For("w", list_.slice(vols, 0, i)), w.name),
						], v_.name)))), v_),
					],
					"containers": [
						{
							Doc("env"): markers(patch_key("name"), patch_strategy("retainKeys")),
							"env": [
								each(For("e", envKeys), {
									"name": at(e, 0),
									"valueFrom": {
										key(at(e, 1)): {
											"name": at(e, 2),
											"key": at(e, 3),
										},
									},
								}),
							],
							Doc("volumeDevices"): patch_key("name"),
							"volumeDevices": devices,
							Doc("volumeMounts"): patch_key("name"),
							"volumeMounts": mounts,
						},
						rest,
					],
				},
			},
		},
	},
	outputs={
		clauses(For("v", pvcs), If(eq(v_.mountOnly, False))): {
			key(fmt("pvc-{}", v_.name)): {
				"resource": persistent_volume_claim({
					"metadata": {
						"name": v_.name,
					},
					"spec": {
						"accessModes": v_.accessModes,
						"volumeMode": v_.volumeMode,
						clauses(For("k", [
							"volumeName",
							"storageClassName",
							"dataSourceRef",
							"dataSource",
							"selector",
						]), If(at(v_, k).is_set())): {
							key(k): at(v_, k),
						},
						"resources": {
							"requests": {
								"storage": or_else(v_.resources.requests.storage, "8Gi"),
							},
						},
						If(v_.resources.limits.storage.is_set()): {
							"resources": {
								"limits": {
									"storage": v_.resources.limits.storage,
								},
							},
						},
					},
				}),
			},
		},
		clauses(For("v", configMaps), If(eq(v_.mountOnly, False))): {
			key(fmt("configmap-{}", v_.name)): {
				"resource": config_map({
					"metadata": {
						"name": v_.name,
					},
					If(v_.data.is_set()): {
						"data": v_.data,
					},
				}),
			},
		},
		clauses(For("v", secrets), If(eq(v_.mountOnly, False))): {
			key(fmt("secret-{}", v_.name)): {
				"resource": secret({
					"metadata": {
						"name": v_.name,
					},
					clauses(For("k", [
						"data",
						"stringData",
					]), If(at(v_, k).is_set())): {
						key(k): at(v_, k),
					},
				}),
			},
		},
	},
))
