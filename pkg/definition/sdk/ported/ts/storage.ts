// storage, generated from its CUE by structured.GenerateSDK.
import { add, anyType, at, boolType, context, decl, def, eq, fmt, If, intType, key, Let, listFor, listForKV, listType, local, mapType, marked, not, objectType, objFor, oneOf, onlyIf, optional, orElse, paramOf, paramRefs, rest, spread, stringType, thenFor, traitSchema } from "../../ts/typed";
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
const emptyDirs = local("emptyDirs");
const envKeys = local("envKeys");
const hostPaths = local("hostPaths");
const mountOf = local("mountOf");
const mounts = local("mounts");
const pvcs = local("pvcs");
const secrets = local("secrets");
const vols = local("vols");

console.log(defineTrait({
	name: "storage",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: traitSchema.with({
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
				listFor(pvcs, (pvc2) => ({
						name: add("pvc-", pvc2.name),
						persistentVolumeClaim: {
							claimName: pvc2.name,
						},
					})),
			],
			[
				listFor(configMaps, (configMap2) => onlyIf(configMap2.mountPath.isSet(), {
						name: add("configmap-", configMap2.name),
						configMap: {
							defaultMode: configMap2.defaultMode,
							name: configMap2.name,
							[If(configMap2.items.isSet())]: {
								items: configMap2.items,
							},
						},
					})),
			],
			[
				listFor(secrets, (secret2) => onlyIf(secret2.mountPath.isSet(), {
						name: add("secret-", secret2.name),
						secret: {
							defaultMode: secret2.defaultMode,
							secretName: secret2.name,
							[If(secret2.items.isSet())]: {
								items: secret2.items,
							},
						},
					})),
			],
			[
				listFor(emptyDirs, (emptyDir2) => ({
						name: add("emptydir-", emptyDir2.name),
						emptyDir: {
							medium: emptyDir2.medium,
						},
					})),
			],
			[
				listFor(hostPaths, (hostPath2) => ({
						name: add("hostpath-", hostPath2.name),
						hostPath: {
							path: hostPath2.path,
							type: hostPath2.type,
						},
					})),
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
			[If(v.readOnly.isSet())]: {
				[If(v.readOnly)]: {
					readOnly: true,
				},
			},
		},
		[Let("mounts")]: list.concat([
			[
				listFor(pvcs, (pvc2) => onlyIf(eq(pvc2.volumeMode, "Filesystem"), mountOf.with({
						[prefix]: "pvc-",
						[v]: pvc2,
					}))),
			],
			[
				listFor(configMaps, (configMap2) => onlyIf(configMap2.mountPath.isSet(), mountOf.with({
						[prefix]: "configmap-",
						[v]: configMap2,
					}))),
			],
			[
				listFor(secrets, (secret2) => onlyIf(secret2.mountPath.isSet(), mountOf.with({
						[prefix]: "secret-",
						[v]: secret2,
					}))),
			],
			[
				listFor(emptyDirs, (emptyDir2) => mountOf.with({
						[prefix]: "emptydir-",
						[v]: emptyDir2,
					})),
			],
			[
				listFor(hostPaths, (hostPath2) => ({
						name: add("hostpath-", hostPath2.name),
						mountPath: hostPath2.mountPath,
					})),
			],
		]),
		// Each key fed to an environment variable, as [name, source, key].
		[Let("envKeys")]: list.concat([
			[
				listFor(configMaps, (configMap2) => onlyIf(configMap2.mountToEnv.isSet(), [
						configMap2.mountToEnv.envName,
						"configMapKeyRef",
						configMap2.name,
						configMap2.mountToEnv.configMapKey,
					])),
			],
			[
				listFor(configMaps, (configMap2) => onlyIf(configMap2.mountToEnvs.isSet(), thenFor(configMap2.mountToEnvs, (mountToEnv2) => [
							mountToEnv2.envName,
							"configMapKeyRef",
							configMap2.name,
							mountToEnv2.configMapKey,
						]))),
			],
			[
				listFor(secrets, (secret2) => onlyIf(secret2.mountToEnv.isSet(), [
						secret2.mountToEnv.envName,
						"secretKeyRef",
						secret2.name,
						secret2.mountToEnv.secretKey,
					])),
			],
			[
				listFor(secrets, (secret2) => onlyIf(secret2.mountToEnvs.isSet(), thenFor(secret2.mountToEnvs, (mountToEnv2) => [
							mountToEnv2.envName,
							"secretKeyRef",
							secret2.name,
							mountToEnv2.secretKey,
						]))),
			],
		]),
		[Let("devices")]: listFor(pvcs, (pvc2) => onlyIf(eq(pvc2.volumeMode, "Block"), {
				name: add("pvc-", pvc2.name),
				devicePath: pvc2.mountPath,
				[If(pvc2.subPath.isSet())]: {
					subPath: pvc2.subPath,
				},
			})),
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
	outputs: {
		...spread(objFor(pvcs, (pvc2) => onlyIf(eq(pvc2.mountOnly, false), {
				[key(fmt`pvc-${pvc2.name}`)]: {
					resource: persistentVolumeClaim({
						metadata: {
							name: pvc2.name,
						},
						spec: {
							accessModes: pvc2.accessModes,
							volumeMode: pvc2.volumeMode,
							...spread(objFor([
								"volumeName",
								"storageClassName",
								"dataSourceRef",
								"dataSource",
								"selector",
							], (item) => onlyIf(at(pvc2, item).isSet(), {
									[key(item)]: at(pvc2, item),
								}))),
							resources: {
								requests: {
									storage: orElse(pvc2.resources.requests.storage, "8Gi"),
								},
							},
							[If(pvc2.resources.limits.storage.isSet())]: {
								resources: {
									limits: {
										storage: pvc2.resources.limits.storage,
									},
								},
							},
						},
					}),
				},
			}))),
		...spread(objFor(configMaps, (configMap2) => onlyIf(eq(configMap2.mountOnly, false), {
				[key(fmt`configmap-${configMap2.name}`)]: {
					resource: configMap({
						metadata: {
							name: configMap2.name,
						},
						[If(configMap2.data.isSet())]: {
							data: configMap2.data,
						},
					}),
				},
			}))),
		...spread(objFor(secrets, (secret2) => onlyIf(eq(secret2.mountOnly, false), {
				[key(fmt`secret-${secret2.name}`)]: {
					resource: secret({
						metadata: {
							name: secret2.name,
						},
						...spread(objFor([
							"data",
							"stringData",
						], (item) => onlyIf(at(secret2, item).isSet(), {
								[key(item)]: at(secret2, item),
							}))),
					}),
				},
			}))),
	},
	patch: {
		spec: {
			template: {
				spec: {
					volumes: marked(listForKV(vols, (key_, vol) => onlyIf(not(list.contains(listFor(list.slice(vols, 0, key_), (item) => item.name), vol.name)), vol))).patchKey("name"),
					containers: [
						{
							env: marked(listFor(envKeys, (envKey) => ({
									name: at(envKey, 0),
									valueFrom: {
										[key(at(envKey, 1))]: {
											name: at(envKey, 2),
											key: at(envKey, 3),
										},
									},
								}))).patchKey("name").patchStrategy("retainKeys"),
							volumeDevices: marked(devices).patchKey("name"),
							volumeMounts: marked(mounts).patchKey("name"),
						},
						rest,
					],
				},
			},
		},
	},
}));
