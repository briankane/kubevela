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
				listFor(pvcs, (pvc) => ({
						name: add("pvc-", pvc.name),
						persistentVolumeClaim: {
							claimName: pvc.name,
						},
					})),
			],
			[
				listFor(configMaps, (configMap_) => onlyIf(configMap_.mountPath.isSet(), {
						name: add("configmap-", configMap_.name),
						configMap: {
							defaultMode: configMap_.defaultMode,
							name: configMap_.name,
							[If(configMap_.items.isSet())]: {
								items: configMap_.items,
							},
						},
					})),
			],
			[
				listFor(secrets, (secret_) => onlyIf(secret_.mountPath.isSet(), {
						name: add("secret-", secret_.name),
						secret: {
							defaultMode: secret_.defaultMode,
							secretName: secret_.name,
							[If(secret_.items.isSet())]: {
								items: secret_.items,
							},
						},
					})),
			],
			[
				listFor(emptyDirs, (emptyDir) => ({
						name: add("emptydir-", emptyDir.name),
						emptyDir: {
							medium: emptyDir.medium,
						},
					})),
			],
			[
				listFor(hostPaths, (hostPath) => ({
						name: add("hostpath-", hostPath.name),
						hostPath: {
							path: hostPath.path,
							type: hostPath.type,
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
				listFor(pvcs, (pvc) => onlyIf(eq(pvc.volumeMode, "Filesystem"), mountOf.with({
						[prefix]: "pvc-",
						[v]: pvc,
					}))),
			],
			[
				listFor(configMaps, (configMap_) => onlyIf(configMap_.mountPath.isSet(), mountOf.with({
						[prefix]: "configmap-",
						[v]: configMap_,
					}))),
			],
			[
				listFor(secrets, (secret_) => onlyIf(secret_.mountPath.isSet(), mountOf.with({
						[prefix]: "secret-",
						[v]: secret_,
					}))),
			],
			[
				listFor(emptyDirs, (emptyDir) => mountOf.with({
						[prefix]: "emptydir-",
						[v]: emptyDir,
					})),
			],
			[
				listFor(hostPaths, (hostPath) => ({
						name: add("hostpath-", hostPath.name),
						mountPath: hostPath.mountPath,
					})),
			],
		]),
		// Each key fed to an environment variable, as [name, source, key].
		[Let("envKeys")]: list.concat([
			[
				listFor(configMaps, (configMap_) => onlyIf(configMap_.mountToEnv.isSet(), [
						configMap_.mountToEnv.envName,
						"configMapKeyRef",
						configMap_.name,
						configMap_.mountToEnv.configMapKey,
					])),
			],
			[
				listFor(configMaps, (configMap_) => onlyIf(configMap_.mountToEnvs.isSet(), thenFor(configMap_.mountToEnvs, (mountToEnv) => [
							mountToEnv.envName,
							"configMapKeyRef",
							configMap_.name,
							mountToEnv.configMapKey,
						]))),
			],
			[
				listFor(secrets, (secret_) => onlyIf(secret_.mountToEnv.isSet(), [
						secret_.mountToEnv.envName,
						"secretKeyRef",
						secret_.name,
						secret_.mountToEnv.secretKey,
					])),
			],
			[
				listFor(secrets, (secret_) => onlyIf(secret_.mountToEnvs.isSet(), thenFor(secret_.mountToEnvs, (mountToEnv) => [
							mountToEnv.envName,
							"secretKeyRef",
							secret_.name,
							mountToEnv.secretKey,
						]))),
			],
		]),
		[Let("devices")]: listFor(pvcs, (pvc) => onlyIf(eq(pvc.volumeMode, "Block"), {
				name: add("pvc-", pvc.name),
				devicePath: pvc.mountPath,
				[If(pvc.subPath.isSet())]: {
					subPath: pvc.subPath,
				},
			})),
	},
	description: "Add storages on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params: decl({
		"pvc": paramOf(listType({
	name: stringType,
	mountOnly: boolType.default(false),
	mountPath: stringType,
	[optional("subPath")]: marked(stringType).comment("+ui:advanced"),
	volumeMode: marked(stringType.default("Filesystem")).comment("+ui:advanced"),
	[optional("volumeName")]: marked(stringType).comment("+ui:advanced"),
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
	[optional("dataSourceRef")]: marked(volumeSource).comment("+ui:advanced"),
	[optional("dataSource")]: marked(volumeSource).comment("+ui:advanced"),
	[optional("selector")]: marked({
		[optional("matchLabels")]: mapType(stringType),
		[optional("matchExpressions")]: listType({
			key: stringType,
			operator: stringType,
			[optional("values")]: listType(stringType),
		}),
	}).comment("+ui:advanced"),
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
	[optional("subPath")]: marked(stringType).comment("+ui:advanced"),
	defaultMode: marked(intType.default(420)).comment("+ui:advanced"),
	readOnly: marked(boolType.default(false)).comment("+ui:advanced"),
	[optional("data")]: objectType,
	[optional("items")]: marked(items).comment("+ui:advanced"),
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
	[optional("subPath")]: marked(stringType).comment("+ui:advanced"),
	defaultMode: marked(intType.default(420)).comment("+ui:advanced"),
	readOnly: marked(boolType.default(false)).comment("+ui:advanced"),
	[optional("stringData")]: objectType,
	[optional("data")]: objectType,
	[optional("items")]: marked(items).comment("+ui:advanced"),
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
		...spread(objFor(pvcs, (pvc) => onlyIf(eq(pvc.mountOnly, false), {
				[key(fmt`pvc-${pvc.name}`)]: {
					resource: persistentVolumeClaim({
						metadata: {
							name: pvc.name,
						},
						spec: {
							accessModes: pvc.accessModes,
							volumeMode: pvc.volumeMode,
							...spread(objFor([
								"volumeName",
								"storageClassName",
								"dataSourceRef",
								"dataSource",
								"selector",
							], (item) => onlyIf(at(pvc, item).isSet(), {
									[key(item)]: at(pvc, item),
								}))),
							resources: {
								requests: {
									storage: orElse(pvc.resources.requests.storage, "8Gi"),
								},
							},
							[If(pvc.resources.limits.storage.isSet())]: {
								resources: {
									limits: {
										storage: pvc.resources.limits.storage,
									},
								},
							},
						},
					}),
				},
			}))),
		...spread(objFor(configMaps, (configMap_) => onlyIf(eq(configMap_.mountOnly, false), {
				[key(fmt`configmap-${configMap_.name}`)]: {
					resource: configMap({
						metadata: {
							name: configMap_.name,
						},
						[If(configMap_.data.isSet())]: {
							data: configMap_.data,
						},
					}),
				},
			}))),
		...spread(objFor(secrets, (secret_) => onlyIf(eq(secret_.mountOnly, false), {
				[key(fmt`secret-${secret_.name}`)]: {
					resource: secret({
						metadata: {
							name: secret_.name,
						},
						...spread(objFor([
							"data",
							"stringData",
						], (item) => onlyIf(at(secret_, item).isSet(), {
								[key(item)]: at(secret_, item),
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
