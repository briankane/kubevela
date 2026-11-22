// storage, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, listType, local, ne, not, or, orElse, paramRefs, patchKey, rawParam, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const items = def("Items");
const size = def("Size");
const volumeSource = def("VolumeSource");
const prefix = def("prefix");
const v = def("v");
const podTrait = local("PodTrait");
const v_ = local("v");

console.log(defineTrait({
	name: "storage",
	imports: ["list"],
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
		[items]: cue(String.raw`[...{
	key:  string
	path: string
	mode: *511 | int
}]`),
	},
	with: [podTrait],
	more: {
		[Let("pvcs")]: orElse(p.pvc, []),
		[Let("configMaps")]: orElse(p.configMap, []),
		[Let("secrets")]: orElse(p.secret, []),
		[Let("emptyDirs")]: orElse(p.emptyDir, []),
		[Let("hostPaths")]: orElse(p.hostPath, []),
		[Let("vols")]: cue(String.raw`list.Concat([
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
])`),
		// A mount of the volume named prefix + v.name, read-only if v asks for it.
		[Let("mountOf")]: {
			[prefix]: stringType,
			[v]: cue("{...}"),
			name: cue("#prefix + #v.name"),
			mountPath: v.mountPath,
			[If(v.subPath.isSet())]: {
				subPath: v.subPath,
			},
			[Clause("if #v.readOnly != _|_ if #v.readOnly")]: {
				readOnly: true,
			},
		},
		[Let("mounts")]: cue(String.raw`list.Concat([
	[for v in pvcs if v.volumeMode == "Filesystem" {mountOf & {#prefix: "pvc-", #v: v}}],
	[for v in configMaps if v.mountPath != _|_ {mountOf & {#prefix: "configmap-", #v: v}}],
	[for v in secrets if v.mountPath != _|_ {mountOf & {#prefix: "secret-", #v: v}}],
	[for v in emptyDirs {mountOf & {#prefix: "emptydir-", #v: v}}],
	[for v in hostPaths {name: "hostpath-" + v.name, mountPath: v.mountPath}],
])`),
		// Each key fed to an environment variable, as [name, source, key].
		[Let("envKeys")]: cue(String.raw`list.Concat([
	[for v in configMaps if v.mountToEnv != _|_ {[v.mountToEnv.envName, "configMapKeyRef", v.name, v.mountToEnv.configMapKey]}],
	[for v in configMaps if v.mountToEnvs != _|_ for k in v.mountToEnvs {[k.envName, "configMapKeyRef", v.name, k.configMapKey]}],
	[for v in secrets if v.mountToEnv != _|_ {[v.mountToEnv.envName, "secretKeyRef", v.name, v.mountToEnv.secretKey]}],
	[for v in secrets if v.mountToEnvs != _|_ for k in v.mountToEnvs {[k.envName, "secretKeyRef", v.name, k.secretKey]}],
])`),
		[Let("devices")]: [
			each(Clause("for v in pvcs if v.volumeMode == \"Block\""), {
				name: cue("\"pvc-\" + v.name"),
				devicePath: v_.mountPath,
				[If(v_.subPath.isSet())]: {
					subPath: v_.subPath,
				},
			}),
		],
	},
	description: "Add storages on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params: decl({
		"pvc": t.cue(String.raw`[...{
	name:        string
	mountOnly:   *false | bool
	mountPath:   string
	subPath?:    string
	volumeMode:  *"Filesystem" | string
	volumeName?: string
	accessModes: *["ReadWriteOnce"] | [...string]
	storageClassName?: string
	resources?: {
		requests: storage: #Size
		limits?: storage:  #Size
	}
	dataSourceRef?: #VolumeSource
	dataSource?:    #VolumeSource
	selector?: {
		matchLabels?: [string]: string
		matchExpressions?: [...{
			key:      string
			operator: string
			values?: [...string]
		}]
	}
}]`).describe("Declare pvc type storage").optional(),
		"configMap": t.cue(String.raw`[...{
	name:      string
	mountOnly: *false | bool
	mountToEnv?: {
		envName:      string
		configMapKey: string
	}
	mountToEnvs?: [...{
		envName:      string
		configMapKey: string
	}]
	mountPath?:  string
	subPath?:    string
	defaultMode: *420 | int
	readOnly:    *false | bool
	data?: {...}
	items?: #Items
}]`).describe("Declare config map type storage").optional(),
		"secret": t.cue(String.raw`[...{
	name:      string
	mountOnly: *false | bool
	mountToEnv?: {
		envName:   string
		secretKey: string
	}
	mountToEnvs?: [...{
		envName:   string
		secretKey: string
	}]
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	readOnly:    *false | bool
	stringData?: {...}
	data?: {...}
	items?: #Items
}]`).describe("Declare secret type storage").optional(),
		"emptyDir": t.cue(String.raw`[...{
	name:      string
	mountPath: string
	subPath?:  string
	medium:    *"" | "Memory"
}]`).describe("Declare empty dir type storage").optional(),
		"hostPath": t.cue(String.raw`[...{
	name:      string
	path:      string
	mountPath: string
	type:      *"Directory" | "DirectoryOrCreate" | "FileOrCreate" | "File" | "Socket" | "CharDevice" | "BlockDevice"
}]`).describe("Declare host path type storage").optional(),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					[Doc("volumes")]: patchKey("name"),
					volumes: cue("[for i, v in vols if !list.Contains([for w in list.Slice(vols, 0, i) {w.name}], v.name) {v}]"),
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
