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
	let configMaps = local("configMaps");
	let devices = local("devices");
	let emptyDirs = local("emptyDirs");
	let envKeys = local("envKeys");
	let hostPaths = local("hostPaths");
	let mountOf = local("mountOf");
	let mounts = local("mounts");
	let pvcs = local("pvcs");
	let secrets = local("secrets");
	let vols = local("vols");
	TraitDefinition {
		name: "storage",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => trait_schema().with(obj! {
				"podDisruptive" => true,
				"appliesTo" => list_type(string_type()).default(arr![
					"deployments.apps",
					"statefulsets.apps",
					"daemonsets.apps",
					"jobs.batch",
				]),
			}),
			size => any_type().matches("^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"),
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
					list_for(pvcs.clone(), |pvc2| obj! {
							"name" => add("pvc-", pvc2.get("name")),
							"persistentVolumeClaim" => obj! {
								"claimName" => pvc2.get("name"),
							},
						}),
				],
				arr![
					list_for(configMaps.clone(), |configMap2| only_if(configMap2.get("mountPath").is_set(), obj! {
							"name" => add("configmap-", configMap2.get("name")),
							"configMap" => obj! {
								"defaultMode" => configMap2.get("defaultMode"),
								"name" => configMap2.get("name"),
								If(configMap2.get("items").is_set()) => obj! {
									"items" => configMap2.get("items"),
								},
							},
						})),
				],
				arr![
					list_for(secrets.clone(), |secret2| only_if(secret2.get("mountPath").is_set(), obj! {
							"name" => add("secret-", secret2.get("name")),
							"secret" => obj! {
								"defaultMode" => secret2.get("defaultMode"),
								"secretName" => secret2.get("name"),
								If(secret2.get("items").is_set()) => obj! {
									"items" => secret2.get("items"),
								},
							},
						})),
				],
				arr![
					list_for(emptyDirs.clone(), |emptyDir2| obj! {
							"name" => add("emptydir-", emptyDir2.get("name")),
							"emptyDir" => obj! {
								"medium" => emptyDir2.get("medium"),
							},
						}),
				],
				arr![
					list_for(hostPaths.clone(), |hostPath2| obj! {
							"name" => add("hostpath-", hostPath2.get("name")),
							"hostPath" => obj! {
								"path" => hostPath2.get("path"),
								"type" => hostPath2.get("type"),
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
				If(v.get("readOnly").is_set()) => obj! {
					If(v.get("readOnly")) => obj! {
						"readOnly" => true,
					},
				},
			},
			Let("mounts") => list::concat(arr![
				arr![
					list_for(pvcs.clone(), |pvc2| only_if(eq(pvc2.get("volumeMode"), "Filesystem"), mountOf.clone().with(obj! {
							prefix => "pvc-",
							v => pvc2.clone(),
						}))),
				],
				arr![
					list_for(configMaps.clone(), |configMap2| only_if(configMap2.get("mountPath").is_set(), mountOf.clone().with(obj! {
							prefix => "configmap-",
							v => configMap2.clone(),
						}))),
				],
				arr![
					list_for(secrets.clone(), |secret2| only_if(secret2.get("mountPath").is_set(), mountOf.clone().with(obj! {
							prefix => "secret-",
							v => secret2.clone(),
						}))),
				],
				arr![
					list_for(emptyDirs.clone(), |emptyDir2| mountOf.clone().with(obj! {
							prefix => "emptydir-",
							v => emptyDir2.clone(),
						})),
				],
				arr![
					list_for(hostPaths.clone(), |hostPath2| obj! {
							"name" => add("hostpath-", hostPath2.get("name")),
							"mountPath" => hostPath2.get("mountPath"),
						}),
				],
			]),
			// Each key fed to an environment variable, as [name, source, key].
			Let("envKeys") => list::concat(arr![
				arr![
					list_for(configMaps.clone(), |configMap2| only_if(configMap2.get("mountToEnv").is_set(), arr![
							configMap2.get(["mountToEnv", "envName"]),
							"configMapKeyRef",
							configMap2.get("name"),
							configMap2.get(["mountToEnv", "configMapKey"]),
						])),
				],
				arr![
					list_for(configMaps.clone(), |configMap2| only_if(configMap2.get("mountToEnvs").is_set(), then_for(configMap2.get("mountToEnvs"), |mountToEnv2| arr![
								mountToEnv2.get("envName"),
								"configMapKeyRef",
								configMap2.get("name"),
								mountToEnv2.get("configMapKey"),
							]))),
				],
				arr![
					list_for(secrets.clone(), |secret2| only_if(secret2.get("mountToEnv").is_set(), arr![
							secret2.get(["mountToEnv", "envName"]),
							"secretKeyRef",
							secret2.get("name"),
							secret2.get(["mountToEnv", "secretKey"]),
						])),
				],
				arr![
					list_for(secrets.clone(), |secret2| only_if(secret2.get("mountToEnvs").is_set(), then_for(secret2.get("mountToEnvs"), |mountToEnv2| arr![
								mountToEnv2.get("envName"),
								"secretKeyRef",
								secret2.get("name"),
								mountToEnv2.get("secretKey"),
							]))),
				],
			]),
			Let("devices") => list_for(pvcs.clone(), |pvc2| only_if(eq(pvc2.get("volumeMode"), "Block"), obj! {
					"name" => add("pvc-", pvc2.get("name")),
					"devicePath" => pvc2.get("mountPath"),
					If(pvc2.get("subPath").is_set()) => obj! {
						"subPath" => pvc2.get("subPath"),
					},
				})),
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
		outputs: obj! {
			..obj_for(pvcs.clone(), |pvc2| only_if(eq(pvc2.get("mountOnly"), false), obj! {
					key(fmt!("pvc-{}", pvc2.get("name"))) => obj! {
						"resource" => persistent_volume_claim(obj! {
							"metadata" => obj! {
								"name" => pvc2.get("name"),
							},
							"spec" => obj! {
								"accessModes" => pvc2.get("accessModes"),
								"volumeMode" => pvc2.get("volumeMode"),
								..obj_for(arr![
									"volumeName",
									"storageClassName",
									"dataSourceRef",
									"dataSource",
									"selector",
								], |item| only_if(at(pvc2.clone(), item.clone()).is_set(), obj! {
										key(item.clone()) => at(pvc2.clone(), item.clone()),
									})),
								"resources" => obj! {
									"requests" => obj! {
										"storage" => or_else(pvc2.get(["resources", "requests", "storage"]), "8Gi"),
									},
								},
								If(pvc2.get(["resources", "limits", "storage"]).is_set()) => obj! {
									"resources" => obj! {
										"limits" => obj! {
											"storage" => pvc2.get(["resources", "limits", "storage"]),
										},
									},
								},
							},
						}),
					},
				})),
			..obj_for(configMaps.clone(), |configMap2| only_if(eq(configMap2.get("mountOnly"), false), obj! {
					key(fmt!("configmap-{}", configMap2.get("name"))) => obj! {
						"resource" => config_map(obj! {
							"metadata" => obj! {
								"name" => configMap2.get("name"),
							},
							If(configMap2.get("data").is_set()) => obj! {
								"data" => configMap2.get("data"),
							},
						}),
					},
				})),
			..obj_for(secrets.clone(), |secret2| only_if(eq(secret2.get("mountOnly"), false), obj! {
					key(fmt!("secret-{}", secret2.get("name"))) => obj! {
						"resource" => secret(obj! {
							"metadata" => obj! {
								"name" => secret2.get("name"),
							},
							..obj_for(arr![
								"data",
								"stringData",
							], |item| only_if(at(secret2.clone(), item.clone()).is_set(), obj! {
									key(item.clone()) => at(secret2.clone(), item.clone()),
								})),
						}),
					},
				})),
		}.into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"volumes" => marked(list_for_kv(vols.clone(), |key_, vol| only_if(not(list::contains(list_for(list::slice(vols.clone(), 0, key_.clone()), |item| item.get("name")), vol.get("name"))), vol.clone()))).patch_key("name"),
						"containers" => arr![
							obj! {
								"env" => marked(list_for(envKeys.clone(), |envKey| obj! {
										"name" => at(envKey.clone(), 0),
										"valueFrom" => obj! {
											key(at(envKey.clone(), 1)) => obj! {
												"name" => at(envKey.clone(), 2),
												"key" => at(envKey.clone(), 3),
											},
										},
									})).patch_key("name").patch_strategy("retainKeys"),
								"volumeDevices" => marked(devices.clone()).patch_key("name"),
								"volumeMounts" => marked(mounts.clone()).patch_key("name"),
							},
							rest(),
						],
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
