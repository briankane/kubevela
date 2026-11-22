// storage, generated from its CUE by structured.GenerateSDK.
import { add, all, and, boolType, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, intType, Let, listType, local, mapType, ne, not, objectType, oneOf, optional, or, orElse, paramOf, paramRefs, patchKey, rawParam, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { list } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const items = def("Items");
const size = def("Size");
const volumeSource = def("VolumeSource");
const prefix = def("prefix");
const v = def("v");
const podTrait = local("PodTrait");
const emptyDirs = local("emptyDirs");
const hostPaths = local("hostPaths");
const k = local("k");
const mountOf = local("mountOf");
const pvcs = local("pvcs");
const v_ = local("v");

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
		[size]: cue("=~\"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$\""),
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
				each(Clause("for v in configMaps if v.mountPath != _|_"), {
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
				each(Clause("for v in secrets if v.mountPath != _|_"), {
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
			[Clause("if #v.readOnly != _|_ if #v.readOnly")]: {
				readOnly: true,
			},
		},
		[Let("mounts")]: list.concat([
			[
				each(Clause("for v in pvcs if v.volumeMode == \"Filesystem\""), all(mountOf, {
					[prefix]: "pvc-",
					[v]: v_,
				})),
			],
			[
				each(Clause("for v in configMaps if v.mountPath != _|_"), all(mountOf, {
					[prefix]: "configmap-",
					[v]: v_,
				})),
			],
			[
				each(Clause("for v in secrets if v.mountPath != _|_"), all(mountOf, {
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
				each(Clause("for v in configMaps if v.mountToEnv != _|_"), [
					v_.mountToEnv.envName,
					"configMapKeyRef",
					v_.name,
					v_.mountToEnv.configMapKey,
				]),
			],
			[
				each(Clause("for v in configMaps if v.mountToEnvs != _|_ for k in v.mountToEnvs"), [
					k.envName,
					"configMapKeyRef",
					v_.name,
					k.configMapKey,
				]),
			],
			[
				each(Clause("for v in secrets if v.mountToEnv != _|_"), [
					v_.mountToEnv.envName,
					"secretKeyRef",
					v_.name,
					v_.mountToEnv.secretKey,
				]),
			],
			[
				each(Clause("for v in secrets if v.mountToEnvs != _|_ for k in v.mountToEnvs"), [
					k.envName,
					"secretKeyRef",
					v_.name,
					k.secretKey,
				]),
			],
		]),
		[Let("devices")]: [
			each(Clause("for v in pvcs if v.volumeMode == \"Block\""), {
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
						each(Clause("for i, v in vols if !list.Contains([for w in list.Slice(vols, 0, i) {w.name}], v.name)"), v_),
					],
					containers: cue(String.raw`[{
	// +patchKey=name
	// +patchStrategy=retainKeys
	env: [for e in envKeys {name: e[0], valueFrom: (e[1]): {name: e[2], key: e[3]}}]
	// +patchKey=name
	volumeDevices: devices
	// +patchKey=name
	volumeMounts: mounts
}, ...]`),
				},
			},
		},
	},
	outputs: cue(String.raw`{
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
}`),
}));
