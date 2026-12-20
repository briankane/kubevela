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
					list_for(pvcs.clone(), |pvc| obj! {
							"name" => add("pvc-", pvc.get("name")),
							"persistentVolumeClaim" => obj! {
								"claimName" => pvc.get("name"),
							},
						}),
				],
				arr![
					list_for(configMaps.clone(), |configMap| only_if(configMap.get("mountPath").is_set(), obj! {
							"name" => add("configmap-", configMap.get("name")),
							"configMap" => obj! {
								"defaultMode" => configMap.get("defaultMode"),
								"name" => configMap.get("name"),
								If(configMap.get("items").is_set()) => obj! {
									"items" => configMap.get("items"),
								},
							},
						})),
				],
				arr![
					list_for(secrets.clone(), |secret_| only_if(secret_.get("mountPath").is_set(), obj! {
							"name" => add("secret-", secret_.get("name")),
							"secret" => obj! {
								"defaultMode" => secret_.get("defaultMode"),
								"secretName" => secret_.get("name"),
								If(secret_.get("items").is_set()) => obj! {
									"items" => secret_.get("items"),
								},
							},
						})),
				],
				arr![
					list_for(emptyDirs.clone(), |emptyDir| obj! {
							"name" => add("emptydir-", emptyDir.get("name")),
							"emptyDir" => obj! {
								"medium" => emptyDir.get("medium"),
							},
						}),
				],
				arr![
					list_for(hostPaths.clone(), |hostPath| obj! {
							"name" => add("hostpath-", hostPath.get("name")),
							"hostPath" => obj! {
								"path" => hostPath.get("path"),
								"type" => hostPath.get("type"),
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
					list_for(pvcs.clone(), |pvc| only_if(eq(pvc.get("volumeMode"), "Filesystem"), mountOf.clone().with(obj! {
							prefix => "pvc-",
							v => pvc.clone(),
						}))),
				],
				arr![
					list_for(configMaps.clone(), |configMap| only_if(configMap.get("mountPath").is_set(), mountOf.clone().with(obj! {
							prefix => "configmap-",
							v => configMap.clone(),
						}))),
				],
				arr![
					list_for(secrets.clone(), |secret_| only_if(secret_.get("mountPath").is_set(), mountOf.clone().with(obj! {
							prefix => "secret-",
							v => secret_.clone(),
						}))),
				],
				arr![
					list_for(emptyDirs.clone(), |emptyDir| mountOf.clone().with(obj! {
							prefix => "emptydir-",
							v => emptyDir.clone(),
						})),
				],
				arr![
					list_for(hostPaths.clone(), |hostPath| obj! {
							"name" => add("hostpath-", hostPath.get("name")),
							"mountPath" => hostPath.get("mountPath"),
						}),
				],
			]),
			// Each key fed to an environment variable, as [name, source, key].
			Let("envKeys") => list::concat(arr![
				arr![
					list_for(configMaps.clone(), |configMap| only_if(configMap.get("mountToEnv").is_set(), arr![
							configMap.get(["mountToEnv", "envName"]),
							"configMapKeyRef",
							configMap.get("name"),
							configMap.get(["mountToEnv", "configMapKey"]),
						])),
				],
				arr![
					list_for(configMaps.clone(), |configMap| only_if(configMap.get("mountToEnvs").is_set(), then_for(configMap.get("mountToEnvs"), |mountToEnv| arr![
								mountToEnv.get("envName"),
								"configMapKeyRef",
								configMap.get("name"),
								mountToEnv.get("configMapKey"),
							]))),
				],
				arr![
					list_for(secrets.clone(), |secret_| only_if(secret_.get("mountToEnv").is_set(), arr![
							secret_.get(["mountToEnv", "envName"]),
							"secretKeyRef",
							secret_.get("name"),
							secret_.get(["mountToEnv", "secretKey"]),
						])),
				],
				arr![
					list_for(secrets.clone(), |secret_| only_if(secret_.get("mountToEnvs").is_set(), then_for(secret_.get("mountToEnvs"), |mountToEnv| arr![
								mountToEnv.get("envName"),
								"secretKeyRef",
								secret_.get("name"),
								mountToEnv.get("secretKey"),
							]))),
				],
			]),
			Let("devices") => list_for(pvcs.clone(), |pvc| only_if(eq(pvc.get("volumeMode"), "Block"), obj! {
					"name" => add("pvc-", pvc.get("name")),
					"devicePath" => pvc.get("mountPath"),
					If(pvc.get("subPath").is_set()) => obj! {
						"subPath" => pvc.get("subPath"),
					},
				})),
		},
		description: "Add storages on K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"pvc" => param_of(list_type(obj! {
			"name" => string_type(),
			"mountOnly" => bool_type().default(false),
			"mountPath" => string_type(),
			optional("subPath") => marked(string_type()).comment("+ui:advanced"),
			"volumeMode" => marked(string_type().default("Filesystem")).comment("+ui:advanced"),
			optional("volumeName") => marked(string_type()).comment("+ui:advanced"),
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
			optional("dataSourceRef") => marked(volumeSource.clone()).comment("+ui:advanced"),
			optional("dataSource") => marked(volumeSource.clone()).comment("+ui:advanced"),
			optional("selector") => marked(obj! {
				optional("matchLabels") => map_type(string_type()),
				optional("matchExpressions") => list_type(obj! {
					"key" => string_type(),
					"operator" => string_type(),
					optional("values") => list_type(string_type()),
				}),
			}).comment("+ui:advanced"),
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
			optional("subPath") => marked(string_type()).comment("+ui:advanced"),
			"defaultMode" => marked(int_type().default(420)).comment("+ui:advanced"),
			"readOnly" => marked(bool_type().default(false)).comment("+ui:advanced"),
			optional("data") => object_type(),
			optional("items") => marked(items.clone()).comment("+ui:advanced"),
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
			optional("subPath") => marked(string_type()).comment("+ui:advanced"),
			"defaultMode" => marked(int_type().default(420)).comment("+ui:advanced"),
			"readOnly" => marked(bool_type().default(false)).comment("+ui:advanced"),
			optional("stringData") => object_type(),
			optional("data") => object_type(),
			optional("items") => marked(items.clone()).comment("+ui:advanced"),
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
			..obj_for(pvcs.clone(), |pvc| only_if(eq(pvc.get("mountOnly"), false), obj! {
					key(fmt!("pvc-{}", pvc.get("name"))) => obj! {
						"resource" => persistent_volume_claim(obj! {
							"metadata" => obj! {
								"name" => pvc.get("name"),
							},
							"spec" => obj! {
								"accessModes" => pvc.get("accessModes"),
								"volumeMode" => pvc.get("volumeMode"),
								..obj_for(arr![
									"volumeName",
									"storageClassName",
									"dataSourceRef",
									"dataSource",
									"selector",
								], |item| only_if(at(pvc.clone(), item.clone()).is_set(), obj! {
										key(item.clone()) => at(pvc.clone(), item.clone()),
									})),
								"resources" => obj! {
									"requests" => obj! {
										"storage" => or_else(pvc.get(["resources", "requests", "storage"]), "8Gi"),
									},
								},
								If(pvc.get(["resources", "limits", "storage"]).is_set()) => obj! {
									"resources" => obj! {
										"limits" => obj! {
											"storage" => pvc.get(["resources", "limits", "storage"]),
										},
									},
								},
							},
						}),
					},
				})),
			..obj_for(configMaps.clone(), |configMap| only_if(eq(configMap.get("mountOnly"), false), obj! {
					key(fmt!("configmap-{}", configMap.get("name"))) => obj! {
						"resource" => config_map(obj! {
							"metadata" => obj! {
								"name" => configMap.get("name"),
							},
							If(configMap.get("data").is_set()) => obj! {
								"data" => configMap.get("data"),
							},
						}),
					},
				})),
			..obj_for(secrets.clone(), |secret_| only_if(eq(secret_.get("mountOnly"), false), obj! {
					key(fmt!("secret-{}", secret_.get("name"))) => obj! {
						"resource" => secret(obj! {
							"metadata" => obj! {
								"name" => secret_.get("name"),
							},
							..obj_for(arr![
								"data",
								"stringData",
							], |item| only_if(at(secret_.clone(), item.clone()).is_set(), obj! {
									key(item.clone()) => at(secret_.clone(), item.clone()),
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
