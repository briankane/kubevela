// storage, generated from its CUE by structured.GenerateSDK.
import { add, all, anyType, at, boolType, context, decl, def, Doc, embed, eq, fmt, If, intType, key, Let, listFor, listForKV, listType, local, mapType, markers, not, objectType, objFor, oneOf, onlyIf, optional, orElse, paramOf, paramRefs, patchKey, patchStrategy, rest, stringType, thenFor, traitSchema } from "../../ts/typed";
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
				listFor(pvcs, (v_) => ({
						name: add("pvc-", v_.name),
						persistentVolumeClaim: {
							claimName: v_.name,
						},
					})),
			],
			[
				listFor(configMaps, (v_) => onlyIf(v_.mountPath.isSet(), {
						name: add("configmap-", v_.name),
						configMap: {
							defaultMode: v_.defaultMode,
							name: v_.name,
							[If(v_.items.isSet())]: {
								items: v_.items,
							},
						},
					})),
			],
			[
				listFor(secrets, (v_) => onlyIf(v_.mountPath.isSet(), {
						name: add("secret-", v_.name),
						secret: {
							defaultMode: v_.defaultMode,
							secretName: v_.name,
							[If(v_.items.isSet())]: {
								items: v_.items,
							},
						},
					})),
			],
			[
				listFor(emptyDirs, (v_) => ({
						name: add("emptydir-", v_.name),
						emptyDir: {
							medium: v_.medium,
						},
					})),
			],
			[
				listFor(hostPaths, (v_) => ({
						name: add("hostpath-", v_.name),
						hostPath: {
							path: v_.path,
							type: v_.type,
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
				listFor(pvcs, (v_) => onlyIf(eq(v_.volumeMode, "Filesystem"), all(mountOf, {
						[prefix]: "pvc-",
						[v]: v_,
					}))),
			],
			[
				listFor(configMaps, (v_) => onlyIf(v_.mountPath.isSet(), all(mountOf, {
						[prefix]: "configmap-",
						[v]: v_,
					}))),
			],
			[
				listFor(secrets, (v_) => onlyIf(v_.mountPath.isSet(), all(mountOf, {
						[prefix]: "secret-",
						[v]: v_,
					}))),
			],
			[
				listFor(emptyDirs, (v_) => all(mountOf, {
						[prefix]: "emptydir-",
						[v]: v_,
					})),
			],
			[
				listFor(hostPaths, (v_) => ({
						name: add("hostpath-", v_.name),
						mountPath: v_.mountPath,
					})),
			],
		]),
		// Each key fed to an environment variable, as [name, source, key].
		[Let("envKeys")]: list.concat([
			[
				listFor(configMaps, (v_) => onlyIf(v_.mountToEnv.isSet(), [
						v_.mountToEnv.envName,
						"configMapKeyRef",
						v_.name,
						v_.mountToEnv.configMapKey,
					])),
			],
			[
				listFor(configMaps, (v_) => onlyIf(v_.mountToEnvs.isSet(), thenFor(v_.mountToEnvs, (k) => [
							k.envName,
							"configMapKeyRef",
							v_.name,
							k.configMapKey,
						]))),
			],
			[
				listFor(secrets, (v_) => onlyIf(v_.mountToEnv.isSet(), [
						v_.mountToEnv.envName,
						"secretKeyRef",
						v_.name,
						v_.mountToEnv.secretKey,
					])),
			],
			[
				listFor(secrets, (v_) => onlyIf(v_.mountToEnvs.isSet(), thenFor(v_.mountToEnvs, (k) => [
							k.envName,
							"secretKeyRef",
							v_.name,
							k.secretKey,
						]))),
			],
		]),
		[Let("devices")]: [
			listFor(pvcs, (v_) => onlyIf(eq(v_.volumeMode, "Block"), {
					name: add("pvc-", v_.name),
					devicePath: v_.mountPath,
					[If(v_.subPath.isSet())]: {
						subPath: v_.subPath,
					},
				})),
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
						listForKV(vols, (i, v_) => onlyIf(not(list.contains([
								listFor(list.slice(vols, 0, i), (w) => w.name),
							], v_.name)), v_)),
					],
					containers: [
						{
							[Doc("env")]: markers(patchKey("name"), patchStrategy("retainKeys")),
							env: [
								listFor(envKeys, (e) => ({
										name: at(e, 0),
										valueFrom: {
											[key(at(e, 1))]: {
												name: at(e, 2),
												key: at(e, 3),
											},
										},
									})),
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
		[embed()]: objFor(pvcs, (v_) => onlyIf(eq(v_.mountOnly, false), {
				[key(fmt`pvc-${v_.name}`)]: {
					resource: persistentVolumeClaim({
						metadata: {
							name: v_.name,
						},
						spec: {
							accessModes: v_.accessModes,
							volumeMode: v_.volumeMode,
							[embed()]: objFor([
								"volumeName",
								"storageClassName",
								"dataSourceRef",
								"dataSource",
								"selector",
							], (k) => onlyIf(at(v_, k).isSet(), {
									[key(k)]: at(v_, k),
								})),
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
			})),
		[embed()]: objFor(configMaps, (v_) => onlyIf(eq(v_.mountOnly, false), {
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
			})),
		[embed()]: objFor(secrets, (v_) => onlyIf(eq(v_.mountOnly, false), {
				[key(fmt`secret-${v_.name}`)]: {
					resource: secret({
						metadata: {
							name: v_.name,
						},
						[embed()]: objFor([
							"data",
							"stringData",
						], (k) => onlyIf(at(v_, k).isSet(), {
								[key(k)]: at(v_, k),
							})),
					}),
				},
			})),
	},
}));
