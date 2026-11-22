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
	let e = local("e");
	let emptyDirs = local("emptyDirs");
	let envKeys = local("envKeys");
	let hostPaths = local("hostPaths");
	let i = local("i");
	let k = local("k");
	let mountOf = local("mountOf");
	let mounts = local("mounts");
	let pvcs = local("pvcs");
	let secrets = local("secrets");
	let v_ = local("v");
	let vols = local("vols");
	let w = local("w");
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
					each(For("v", pvcs.clone()), obj! {
						"name" => add("pvc-", v_.get("name")),
						"persistentVolumeClaim" => obj! {
							"claimName" => v_.get("name"),
						},
					}),
				],
				arr![
					each(clauses!(For("v", configMaps.clone()), If(v_.get("mountPath").is_set())), obj! {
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
					each(clauses!(For("v", secrets.clone()), If(v_.get("mountPath").is_set())), obj! {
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
				clauses!(If(v.get("readOnly").is_set()), If(v.get("readOnly"))) => obj! {
					"readOnly" => true,
				},
			},
			Let("mounts") => list::concat(arr![
				arr![
					each(clauses!(For("v", pvcs.clone()), If(eq(v_.get("volumeMode"), "Filesystem"))), all!(mountOf.clone(), obj! {
						prefix => "pvc-",
						v => v_.clone(),
					})),
				],
				arr![
					each(clauses!(For("v", configMaps.clone()), If(v_.get("mountPath").is_set())), all!(mountOf.clone(), obj! {
						prefix => "configmap-",
						v => v_.clone(),
					})),
				],
				arr![
					each(clauses!(For("v", secrets.clone()), If(v_.get("mountPath").is_set())), all!(mountOf.clone(), obj! {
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
					each(clauses!(For("v", configMaps.clone()), If(v_.get("mountToEnv").is_set())), arr![
						v_.get("mountToEnv").get("envName"),
						"configMapKeyRef",
						v_.get("name"),
						v_.get("mountToEnv").get("configMapKey"),
					]),
				],
				arr![
					each(clauses!(For("v", configMaps.clone()), If(v_.get("mountToEnvs").is_set()), For("k", v_.get("mountToEnvs"))), arr![
						k.get("envName"),
						"configMapKeyRef",
						v_.get("name"),
						k.get("configMapKey"),
					]),
				],
				arr![
					each(clauses!(For("v", secrets.clone()), If(v_.get("mountToEnv").is_set())), arr![
						v_.get("mountToEnv").get("envName"),
						"secretKeyRef",
						v_.get("name"),
						v_.get("mountToEnv").get("secretKey"),
					]),
				],
				arr![
					each(clauses!(For("v", secrets.clone()), If(v_.get("mountToEnvs").is_set()), For("k", v_.get("mountToEnvs"))), arr![
						k.get("envName"),
						"secretKeyRef",
						v_.get("name"),
						k.get("secretKey"),
					]),
				],
			]),
			Let("devices") => arr![
				each(clauses!(For("v", pvcs.clone()), If(eq(v_.get("volumeMode"), "Block"))), obj! {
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
							each(clauses!(For("i, v", vols.clone()), If(not(list::contains(arr![
								each(For("w", list::slice(vols.clone(), 0, i.clone())), w.get("name")),
							], v_.get("name"))))), v_.clone()),
						],
						"containers" => arr![
							obj! {
								Doc("env") => markers!(patch_key("name"), patch_strategy("retainKeys")),
								"env" => arr![
									each(For("e", envKeys.clone()), obj! {
										"name" => at(e.clone(), 0),
										"valueFrom" => obj! {
											key(at(e.clone(), 1)) => obj! {
												"name" => at(e.clone(), 2),
												"key" => at(e.clone(), 3),
											},
										},
									}),
								],
								Doc("volumeDevices") => patch_key("name"),
								"volumeDevices" => devices.clone(),
								Doc("volumeMounts") => patch_key("name"),
								"volumeMounts" => mounts.clone(),
							},
							rest(),
						],
					},
				},
			},
		}.into(),
		outputs: obj! {
			clauses!(For("v", pvcs.clone()), If(eq(v_.get("mountOnly"), false))) => obj! {
				key(fmt!("pvc-{}", v_.get("name"))) => obj! {
					"resource" => persistent_volume_claim(obj! {
						"metadata" => obj! {
							"name" => v_.get("name"),
						},
						"spec" => obj! {
							"accessModes" => v_.get("accessModes"),
							"volumeMode" => v_.get("volumeMode"),
							clauses!(For("k", arr![
								"volumeName",
								"storageClassName",
								"dataSourceRef",
								"dataSource",
								"selector",
							]), If(at(v_.clone(), k.clone()).is_set())) => obj! {
								key(k.clone()) => at(v_.clone(), k.clone()),
							},
							"resources" => obj! {
								"requests" => obj! {
									"storage" => or_else(v_.get("resources").get("requests").get("storage"), "8Gi"),
								},
							},
							If(v_.get("resources").get("limits").get("storage").is_set()) => obj! {
								"resources" => obj! {
									"limits" => obj! {
										"storage" => v_.get("resources").get("limits").get("storage"),
									},
								},
							},
						},
					}),
				},
			},
			clauses!(For("v", configMaps.clone()), If(eq(v_.get("mountOnly"), false))) => obj! {
				key(fmt!("configmap-{}", v_.get("name"))) => obj! {
					"resource" => config_map(obj! {
						"metadata" => obj! {
							"name" => v_.get("name"),
						},
						If(v_.get("data").is_set()) => obj! {
							"data" => v_.get("data"),
						},
					}),
				},
			},
			clauses!(For("v", secrets.clone()), If(eq(v_.get("mountOnly"), false))) => obj! {
				key(fmt!("secret-{}", v_.get("name"))) => obj! {
					"resource" => secret(obj! {
						"metadata" => obj! {
							"name" => v_.get("name"),
						},
						clauses!(For("k", arr![
							"data",
							"stringData",
						]), If(at(v_.clone(), k.clone()).is_set())) => obj! {
							key(k.clone()) => at(v_.clone(), k.clone()),
						},
					}),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
