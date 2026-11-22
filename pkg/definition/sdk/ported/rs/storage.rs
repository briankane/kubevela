// storage, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// storage publishes storage.
pub fn storage() -> String {
	let items = def("Items");
	let size = def("Size");
	let volumeSource = def("VolumeSource");
	let prefix = def("prefix");
	let v = def("v");
	let podTrait = local("PodTrait");
	let emptyDirs = local("emptyDirs");
	let hostPaths = local("hostPaths");
	let k = local("k");
	let mountOf = local("mountOf");
	let pvcs = local("pvcs");
	let v_ = local("v");
	TraitDefinition {
		name: "storage",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => all!(trait_schema(), obj! {
				"podDisruptive" => true,
				"appliesTo" => list_type(string_type()).default(arr![
					"deployments.apps",
					"statefulsets.apps",
					"daemonsets.apps",
					"jobs.batch",
				]),
			}),
			size => cue("=~\"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$\""),
			// A data source for a PVC.
			volumeSource => obj! {
				"name" => string_type(),
				"kind" => string_type(),
				"apiGroup" => string_type(),
			},
			// Keys of a ConfigMap or Secret projected into the volume.
			items => list_type(obj! {
				"key" => string_type(),
				"path" => string_type(),
				"mode" => int_type().default(511),
			}),
		}.into_value()),
		with: vec![podTrait.clone().into_value()],
		more: obj! {
			Let("pvcs") => or_else(p("pvc"), arr![]),
			Let("configMaps") => or_else(p("configMap"), arr![]),
			Let("secrets") => or_else(p("secret"), arr![]),
			Let("emptyDirs") => or_else(p("emptyDir"), arr![]),
			Let("hostPaths") => or_else(p("hostPath"), arr![]),
			Let("vols") => list::concat(arr![
				arr![
					each(For("v", pvcs.clone()), obj! {
						"name" => add("pvc-", v_.get("name")),
						"persistentVolumeClaim" => obj! {
							"claimName" => v_.get("name"),
						},
					}),
				],
				arr![
					each(Clause("for v in configMaps if v.mountPath != _|_"), obj! {
						"name" => add("configmap-", v_.get("name")),
						"configMap" => obj! {
							"defaultMode" => v_.get("defaultMode"),
							"name" => v_.get("name"),
							If(v_.get("items").is_set()) => obj! {
								"items" => v_.get("items"),
							},
						},
					}),
				],
				arr![
					each(Clause("for v in secrets if v.mountPath != _|_"), obj! {
						"name" => add("secret-", v_.get("name")),
						"secret" => obj! {
							"defaultMode" => v_.get("defaultMode"),
							"secretName" => v_.get("name"),
							If(v_.get("items").is_set()) => obj! {
								"items" => v_.get("items"),
							},
						},
					}),
				],
				arr![
					each(For("v", emptyDirs.clone()), obj! {
						"name" => add("emptydir-", v_.get("name")),
						"emptyDir" => obj! {
							"medium" => v_.get("medium"),
						},
					}),
				],
				arr![
					each(For("v", hostPaths.clone()), obj! {
						"name" => add("hostpath-", v_.get("name")),
						"hostPath" => obj! {
							"path" => v_.get("path"),
							"type" => v_.get("type"),
						},
					}),
				],
			]),
			// A mount of the volume named prefix + v.name, read-only if v asks for it.
			Let("mountOf") => obj! {
				prefix => string_type(),
				v => object_type(),
				"name" => add(prefix.clone(), v.get("name")),
				"mountPath" => v.get("mountPath"),
				If(v.get("subPath").is_set()) => obj! {
					"subPath" => v.get("subPath"),
				},
				Clause("if #v.readOnly != _|_ if #v.readOnly") => obj! {
					"readOnly" => true,
				},
			},
			Let("mounts") => list::concat(arr![
				arr![
					each(Clause("for v in pvcs if v.volumeMode == \"Filesystem\""), all!(mountOf.clone(), obj! {
						prefix => "pvc-",
						v => v_.clone(),
					})),
				],
				arr![
					each(Clause("for v in configMaps if v.mountPath != _|_"), all!(mountOf.clone(), obj! {
						prefix => "configmap-",
						v => v_.clone(),
					})),
				],
				arr![
					each(Clause("for v in secrets if v.mountPath != _|_"), all!(mountOf.clone(), obj! {
						prefix => "secret-",
						v => v_.clone(),
					})),
				],
				arr![
					each(For("v", emptyDirs.clone()), all!(mountOf.clone(), obj! {
						prefix => "emptydir-",
						v => v_.clone(),
					})),
				],
				arr![
					each(For("v", hostPaths.clone()), obj! {
						"name" => add("hostpath-", v_.get("name")),
						"mountPath" => v_.get("mountPath"),
					}),
				],
			]),
			// Each key fed to an environment variable, as [name, source, key].
			Let("envKeys") => list::concat(arr![
				arr![
					each(Clause("for v in configMaps if v.mountToEnv != _|_"), arr![
						v_.get("mountToEnv").get("envName"),
						"configMapKeyRef",
						v_.get("name"),
						v_.get("mountToEnv").get("configMapKey"),
					]),
				],
				arr![
					each(Clause("for v in configMaps if v.mountToEnvs != _|_ for k in v.mountToEnvs"), arr![
						k.get("envName"),
						"configMapKeyRef",
						v_.get("name"),
						k.get("configMapKey"),
					]),
				],
				arr![
					each(Clause("for v in secrets if v.mountToEnv != _|_"), arr![
						v_.get("mountToEnv").get("envName"),
						"secretKeyRef",
						v_.get("name"),
						v_.get("mountToEnv").get("secretKey"),
					]),
				],
				arr![
					each(Clause("for v in secrets if v.mountToEnvs != _|_ for k in v.mountToEnvs"), arr![
						k.get("envName"),
						"secretKeyRef",
						v_.get("name"),
						k.get("secretKey"),
					]),
				],
			]),
			Let("devices") => arr![
				each(Clause("for v in pvcs if v.volumeMode == \"Block\""), obj! {
					"name" => add("pvc-", v_.get("name")),
					"devicePath" => v_.get("mountPath"),
					If(v_.get("subPath").is_set()) => obj! {
						"subPath" => v_.get("subPath"),
					},
				}),
			],
		},
		description: "Add storages on K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"pvc" => param_of(list_type(obj! {
			"name" => string_type(),
			"mountOnly" => bool_type().default(false),
			"mountPath" => string_type(),
			optional("subPath") => string_type(),
			"volumeMode" => string_type().default("Filesystem"),
			optional("volumeName") => string_type(),
			"accessModes" => list_type(string_type()).default(arr![
				"ReadWriteOnce",
			]),
			optional("storageClassName") => string_type(),
			optional("resources") => obj! {
				"requests" => obj! {
					"storage" => size.clone(),
				},
				optional("limits") => obj! {
					"storage" => size.clone(),
				},
			},
			optional("dataSourceRef") => volumeSource.clone(),
			optional("dataSource") => volumeSource.clone(),
			optional("selector") => obj! {
				optional("matchLabels") => map_type(string_type()),
				optional("matchExpressions") => list_type(obj! {
					"key" => string_type(),
					"operator" => string_type(),
					optional("values") => list_type(string_type()),
				}),
			},
		})).describe("Declare pvc type storage").optional(),
			"configMap" => param_of(list_type(obj! {
			"name" => string_type(),
			"mountOnly" => bool_type().default(false),
			optional("mountToEnv") => obj! {
				"envName" => string_type(),
				"configMapKey" => string_type(),
			},
			optional("mountToEnvs") => list_type(obj! {
				"envName" => string_type(),
				"configMapKey" => string_type(),
			}),
			optional("mountPath") => string_type(),
			optional("subPath") => string_type(),
			"defaultMode" => int_type().default(420),
			"readOnly" => bool_type().default(false),
			optional("data") => object_type(),
			optional("items") => items.clone(),
		})).describe("Declare config map type storage").optional(),
			"secret" => param_of(list_type(obj! {
			"name" => string_type(),
			"mountOnly" => bool_type().default(false),
			optional("mountToEnv") => obj! {
				"envName" => string_type(),
				"secretKey" => string_type(),
			},
			optional("mountToEnvs") => list_type(obj! {
				"envName" => string_type(),
				"secretKey" => string_type(),
			}),
			"mountPath" => string_type(),
			optional("subPath") => string_type(),
			"defaultMode" => int_type().default(420),
			"readOnly" => bool_type().default(false),
			optional("stringData") => object_type(),
			optional("data") => object_type(),
			optional("items") => items.clone(),
		})).describe("Declare secret type storage").optional(),
			"emptyDir" => param_of(list_type(obj! {
			"name" => string_type(),
			"mountPath" => string_type(),
			optional("subPath") => string_type(),
			"medium" => one_of!("Memory").default(""),
		})).describe("Declare empty dir type storage").optional(),
			"hostPath" => param_of(list_type(obj! {
			"name" => string_type(),
			"path" => string_type(),
			"mountPath" => string_type(),
			"type" => one_of!("DirectoryOrCreate", "FileOrCreate", "File", "Socket", "CharDevice", "BlockDevice").default("Directory"),
		})).describe("Declare host path type storage").optional(),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						Doc("volumes") => patch_key("name"),
						"volumes" => arr![
							each(Clause("for i, v in vols if !list.Contains([for w in list.Slice(vols, 0, i) {w.name}], v.name)"), v_.clone()),
						],
						"containers" => cue(r#"[{
	// +patchKey=name
	// +patchStrategy=retainKeys
	env: [for e in envKeys {name: e[0], valueFrom: (e[1]): {name: e[2], key: e[3]}}]
	// +patchKey=name
	volumeDevices: devices
	// +patchKey=name
	volumeMounts: mounts
}, ...]"#),
					},
				},
			},
		}.into(),
		outputs: cue(r#"{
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
}"#).into(),
		..Default::default()
	}
	.publish()
}
