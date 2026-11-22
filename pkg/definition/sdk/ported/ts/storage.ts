// storage, generated from its CUE by structured.GenerateSDK.
import { add, all, and, anyType, at, boolType, call, Clause, clauses, context, cue, decl, def, Doc, each, eq, fmt, For, If, intType, key, Let, listType, local, mapType, markers, ne, not, objectType, oneOf, optional, or, orElse, paramOf, paramRefs, patchKey, patchStrategy, rawParam, rest, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { configMap, persistentVolumeClaim, secret } from "../../ts/kinds";
import { list } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const items = def("Items");
const size = def("Size");
const volumeSource = def("VolumeSource");
const prefix = def("prefix");
const v = def("v");
const podTrait = local("PodTrait");
const configMaps = local("configMaps");
const devices = local("devices");
const e = local("e");
const emptyDirs = local("emptyDirs");
const envKeys = local("envKeys");
const hostPaths = local("hostPaths");
const i = local("i");
const k = local("k");
const mountOf = local("mountOf");
const mounts = local("mounts");
const pvcs = local("pvcs");
const secrets = local("secrets");
const v_ = local("v");
const vols = local("vols");
const w = local("w");

console.log(defineTrait({
	name: "storage",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: all(traitSchema, {
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		[size]: anyType.matches("^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"),
		// A data source for a PVC.
		[volumeSource]: {
			name: stringType,
			kind: stringType,
			apiGroup: stringType,
		},
		// Keys of a ConfigMap or Secret projected into the volume.
		[items]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
	},
	with: [podTrait],
	more: {
		[Let("pvcs")]: orElse(p.pvc, []),
		[Let("configMaps")]: orElse(p.configMap, []),
		[Let("secrets")]: orElse(p.secret, []),
		[Let("emptyDirs")]: orElse(p.emptyDir, []),
		[Let("hostPaths")]: orElse(p.hostPath, []),
		[Let("vols")]: list.concat([
			[
				each(For("v", pvcs), {
					name: add("pvc-", v_.name),
					persistentVolumeClaim: {
						claimName: v_.name,
					},
				}),
			],
			[
				each(clauses(For("v", configMaps), If(v_.mountPath.isSet())), {
					name: add("configmap-", v_.name),
					configMap: {
						defaultMode: v_.defaultMode,
						name: v_.name,
						[If(v_.items.isSet())]: {
							items: v_.items,
						},
					},
				}),
			],
			[
				each(clauses(For("v", secrets), If(v_.mountPath.isSet())), {
					name: add("secret-", v_.name),
					secret: {
						defaultMode: v_.defaultMode,
						secretName: v_.name,
						[If(v_.items.isSet())]: {
							items: v_.items,
						},
					},
				}),
			],
			[
				each(For("v", emptyDirs), {
					name: add("emptydir-", v_.name),
					emptyDir: {
						medium: v_.medium,
					},
				}),
			],
			[
				each(For("v", hostPaths), {
					name: add("hostpath-", v_.name),
					hostPath: {
						path: v_.path,
						type: v_.type,
					},
				}),
			],
		]),
		// A mount of the volume named prefix + v.name, read-only if v asks for it.
		[Let("mountOf")]: {
			[prefix]: stringType,
			[v]: objectType,
			name: add(prefix, v.name),
			mountPath: v.mountPath,
			[If(v.subPath.isSet())]: {
				subPath: v.subPath,
			},
			[clauses(If(v.readOnly.isSet()), If(v.readOnly))]: {
				readOnly: true,
			},
		},
		[Let("mounts")]: list.concat([
			[
				each(clauses(For("v", pvcs), If(eq(v_.volumeMode, "Filesystem"))), all(mountOf, {
					[prefix]: "pvc-",
					[v]: v_,
				})),
			],
			[
				each(clauses(For("v", configMaps), If(v_.mountPath.isSet())), all(mountOf, {
					[prefix]: "configmap-",
					[v]: v_,
				})),
			],
			[
				each(clauses(For("v", secrets), If(v_.mountPath.isSet())), all(mountOf, {
					[prefix]: "secret-",
					[v]: v_,
				})),
			],
			[
				each(For("v", emptyDirs), all(mountOf, {
					[prefix]: "emptydir-",
					[v]: v_,
				})),
			],
			[
				each(For("v", hostPaths), {
					name: add("hostpath-", v_.name),
					mountPath: v_.mountPath,
				}),
			],
		]),
		// Each key fed to an environment variable, as [name, source, key].
		[Let("envKeys")]: list.concat([
			[
				each(clauses(For("v", configMaps), If(v_.mountToEnv.isSet())), [
					v_.mountToEnv.envName,
					"configMapKeyRef",
					v_.name,
					v_.mountToEnv.configMapKey,
				]),
			],
			[
				each(clauses(For("v", configMaps), If(v_.mountToEnvs.isSet()), For("k", v_.mountToEnvs)), [
					k.envName,
					"configMapKeyRef",
					v_.name,
					k.configMapKey,
				]),
			],
			[
				each(clauses(For("v", secrets), If(v_.mountToEnv.isSet())), [
					v_.mountToEnv.envName,
					"secretKeyRef",
					v_.name,
					v_.mountToEnv.secretKey,
				]),
			],
			[
				each(clauses(For("v", secrets), If(v_.mountToEnvs.isSet()), For("k", v_.mountToEnvs)), [
					k.envName,
					"secretKeyRef",
					v_.name,
					k.secretKey,
				]),
			],
		]),
		[Let("devices")]: [
			each(clauses(For("v", pvcs), If(eq(v_.volumeMode, "Block"))), {
				name: add("pvc-", v_.name),
				devicePath: v_.mountPath,
				[If(v_.subPath.isSet())]: {
					subPath: v_.subPath,
				},
			}),
		],
	},
	description: "Add storages on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params: decl({
		"pvc": paramOf(listType({
	name: stringType,
	mountOnly: boolType.default(false),
	mountPath: stringType,
	[optional("subPath")]: stringType,
	volumeMode: stringType.default("Filesystem"),
	[optional("volumeName")]: stringType,
	accessModes: listType(stringType).default([
		"ReadWriteOnce",
	]),
	[optional("storageClassName")]: stringType,
	[optional("resources")]: {
		requests: {
			storage: size,
		},
		[optional("limits")]: {
			storage: size,
		},
	},
	[optional("dataSourceRef")]: volumeSource,
	[optional("dataSource")]: volumeSource,
	[optional("selector")]: {
		[optional("matchLabels")]: mapType(stringType),
		[optional("matchExpressions")]: listType({
			key: stringType,
			operator: stringType,
			[optional("values")]: listType(stringType),
		}),
	},
})).describe("Declare pvc type storage").optional(),
		"configMap": paramOf(listType({
	name: stringType,
	mountOnly: boolType.default(false),
	[optional("mountToEnv")]: {
		envName: stringType,
		configMapKey: stringType,
	},
	[optional("mountToEnvs")]: listType({
		envName: stringType,
		configMapKey: stringType,
	}),
	[optional("mountPath")]: stringType,
	[optional("subPath")]: stringType,
	defaultMode: intType.default(420),
	readOnly: boolType.default(false),
	[optional("data")]: objectType,
	[optional("items")]: items,
})).describe("Declare config map type storage").optional(),
		"secret": paramOf(listType({
	name: stringType,
	mountOnly: boolType.default(false),
	[optional("mountToEnv")]: {
		envName: stringType,
		secretKey: stringType,
	},
	[optional("mountToEnvs")]: listType({
		envName: stringType,
		secretKey: stringType,
	}),
	mountPath: stringType,
	[optional("subPath")]: stringType,
	defaultMode: intType.default(420),
	readOnly: boolType.default(false),
	[optional("stringData")]: objectType,
	[optional("data")]: objectType,
	[optional("items")]: items,
})).describe("Declare secret type storage").optional(),
		"emptyDir": paramOf(listType({
	name: stringType,
	mountPath: stringType,
	[optional("subPath")]: stringType,
	medium: oneOf("Memory").default(""),
})).describe("Declare empty dir type storage").optional(),
		"hostPath": paramOf(listType({
	name: stringType,
	path: stringType,
	mountPath: stringType,
	type: oneOf("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
})).describe("Declare host path type storage").optional(),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					[Doc("volumes")]: patchKey("name"),
					volumes: [
						each(clauses(For("i, v", vols), If(not(list.contains([
							each(For("w", list.slice(vols, 0, i)), w.name),
						], v_.name)))), v_),
					],
					containers: [
						{
							[Doc("env")]: markers(patchKey("name"), patchStrategy("retainKeys")),
							env: [
								each(For("e", envKeys), {
									name: at(e, 0),
									valueFrom: {
										[key(at(e, 1))]: {
											name: at(e, 2),
											key: at(e, 3),
										},
									},
								}),
							],
							[Doc("volumeDevices")]: patchKey("name"),
							volumeDevices: devices,
							[Doc("volumeMounts")]: patchKey("name"),
							volumeMounts: mounts,
						},
						rest,
					],
				},
			},
		},
	},
	outputs: {
		[clauses(For("v", pvcs), If(eq(v_.mountOnly, false)))]: {
			[key(fmt`pvc-${v_.name}`)]: {
				resource: persistentVolumeClaim({
					metadata: {
						name: v_.name,
					},
					spec: {
						accessModes: v_.accessModes,
						volumeMode: v_.volumeMode,
						[clauses(For("k", [
							"volumeName",
							"storageClassName",
							"dataSourceRef",
							"dataSource",
							"selector",
						]), If(at(v_, k).isSet()))]: {
							[key(k)]: at(v_, k),
						},
						resources: {
							requests: {
								storage: orElse(v_.resources.requests.storage, "8Gi"),
							},
						},
						[If(v_.resources.limits.storage.isSet())]: {
							resources: {
								limits: {
									storage: v_.resources.limits.storage,
								},
							},
						},
					},
				}),
			},
		},
		[clauses(For("v", configMaps), If(eq(v_.mountOnly, false)))]: {
			[key(fmt`configmap-${v_.name}`)]: {
				resource: configMap({
					metadata: {
						name: v_.name,
					},
					[If(v_.data.isSet())]: {
						data: v_.data,
					},
				}),
			},
		},
		[clauses(For("v", secrets), If(eq(v_.mountOnly, false)))]: {
			[key(fmt`secret-${v_.name}`)]: {
				resource: secret({
					metadata: {
						name: v_.name,
					},
					[clauses(For("k", [
						"data",
						"stringData",
					]), If(at(v_, k).isSet()))]: {
						[key(k)]: at(v_, k),
					},
				}),
			},
		},
	},
}));
