// worker, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// worker publishes worker.
pub fn worker() -> String {
	let healthProbe = def("HealthProbe");
	let ignore = hidden("ignore");
	let deDupVolumesArray = local("deDupVolumesArray");
	let mountsArray = local("mountsArray");
	let observed = local("observed");
	let out = local("out");
	let ready = local("ready");
	let replicas = local("replicas");
	let type_ = local("type");
	let updated = local("updated");
	let volumesList = local("volumesList");
	ComponentDefinition {
		name: "worker",
		helpers: Some(obj! {
			healthProbe => obj! {
				optional("exec") => marked(obj! {
					"command" => marked(list_type(string_type())).usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
				}).usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
				optional("httpGet") => marked(obj! {
					"path" => marked(string_type()).usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
					"port" => marked(int_type()).usage("The TCP socket within the container to which the HTTP GET request should be directed."),
					optional("httpHeaders") => list_type(obj! {
						"name" => string_type(),
						"value" => string_type(),
					}),
				}).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
				optional("tcpSocket") => marked(obj! {
					"port" => marked(int_type()).usage("The TCP socket within the container that should be probed to assess container health."),
				}).usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
				"initialDelaySeconds" => marked(int_type().default(0)).usage("Number of seconds after the container is started before the first probe is initiated."),
				"periodSeconds" => marked(int_type().default(10)).usage("How often, in seconds, to execute the probe."),
				"timeoutSeconds" => marked(int_type().default(1)).usage("Number of seconds after which the probe times out."),
				"successThreshold" => marked(int_type().default(1)).usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
				"failureThreshold" => marked(int_type().default(3)).usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
			},
		}.into_value()),
		more: obj! {
			Let("mountsArray") => arr![
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("pvc").is_set()), list_for(p("volumeMounts").get("pvc"), |pvc2| obj! {
						"mountPath" => pvc2.get("mountPath"),
						If(pvc2.get("subPath").is_set()) => obj! {
							"subPath" => pvc2.get("subPath"),
						},
						"name" => pvc2.get("name"),
					})),
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("configMap").is_set()), list_for(p("volumeMounts").get("configMap"), |configMap2| obj! {
						"mountPath" => configMap2.get("mountPath"),
						If(configMap2.get("subPath").is_set()) => obj! {
							"subPath" => configMap2.get("subPath"),
						},
						"name" => configMap2.get("name"),
					})),
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("secret").is_set()), list_for(p("volumeMounts").get("secret"), |secret2| obj! {
						"mountPath" => secret2.get("mountPath"),
						If(secret2.get("subPath").is_set()) => obj! {
							"subPath" => secret2.get("subPath"),
						},
						"name" => secret2.get("name"),
					})),
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("emptyDir").is_set()), list_for(p("volumeMounts").get("emptyDir"), |emptyDir2| obj! {
						"mountPath" => emptyDir2.get("mountPath"),
						If(emptyDir2.get("subPath").is_set()) => obj! {
							"subPath" => emptyDir2.get("subPath"),
						},
						"name" => emptyDir2.get("name"),
					})),
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("hostPath").is_set()), list_for(p("volumeMounts").get("hostPath"), |hostPath2| obj! {
						"mountPath" => hostPath2.get("mountPath"),
						If(hostPath2.get("subPath").is_set()) => obj! {
							"subPath" => hostPath2.get("subPath"),
						},
						"name" => hostPath2.get("name"),
					})),
			],
			Let("volumesList") => arr![
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("pvc").is_set()), list_for(p("volumeMounts").get("pvc"), |pvc2| obj! {
						"name" => pvc2.get("name"),
						"persistentVolumeClaim" => obj! {
							"claimName" => pvc2.get("claimName"),
						},
					})),
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("configMap").is_set()), list_for(p("volumeMounts").get("configMap"), |configMap2| obj! {
						"name" => configMap2.get("name"),
						"configMap" => obj! {
							"defaultMode" => configMap2.get("defaultMode"),
							"name" => configMap2.get("cmName"),
							If(configMap2.get("items").is_set()) => obj! {
								"items" => configMap2.get("items"),
							},
						},
					})),
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("secret").is_set()), list_for(p("volumeMounts").get("secret"), |secret2| obj! {
						"name" => secret2.get("name"),
						"secret" => obj! {
							"defaultMode" => secret2.get("defaultMode"),
							"secretName" => secret2.get("secretName"),
							If(secret2.get("items").is_set()) => obj! {
								"items" => secret2.get("items"),
							},
						},
					})),
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("emptyDir").is_set()), list_for(p("volumeMounts").get("emptyDir"), |emptyDir2| obj! {
						"name" => emptyDir2.get("name"),
						"emptyDir" => obj! {
							"medium" => emptyDir2.get("medium"),
						},
					})),
				only_if(and(p("volumeMounts").is_set(), p("volumeMounts").get("hostPath").is_set()), list_for(p("volumeMounts").get("hostPath"), |hostPath2| obj! {
						"name" => hostPath2.get("name"),
						"hostPath" => obj! {
							"path" => hostPath2.get("path"),
						},
					})),
			],
			Let("deDupVolumesArray") => list_for(list_for_kv(volumesList.clone(), |key_, volumesList2| obj! {
					..obj_for_kv(volumesList.clone(), |key2, volumesList3| only_if(and(lt(key2.clone(), key_.clone()), eq(volumesList2.get("name"), volumesList3.get("name"))), obj! {
							ignore => true,
						})),
					..volumesList2.clone(),
				}), |item| only_if(item.get("_ignore").is_unset(), item.clone())),
		},
		description: "Describes long-running, scalable, containerized services that running at backend. They do NOT have network endpoint to receive external network traffic.".into(),
		labels: obj! {
			"ui-hidden" => "true",
		}.into(),
		params: decl(obj! {
			"image" => t::string().describe("Which image would you like to use for your service").short("i"),
			"imagePullPolicy" => t::string().describe("Specify image pull policy for your service").optional(),
			"imagePullSecrets" => t::list(t::string()).describe("Specify image pull secrets for your service").optional(),
			"cmd" => t::list(t::string()).describe("Commands to run in the container").optional(),
			"env" => param_of(list_type(obj! {
			"name" => marked(string_type()).usage("Environment variable name"),
			optional("value") => marked(string_type()).usage("The value of the environment variable"),
			optional("valueFrom") => marked(obj! {
				optional("fieldRef") => marked(obj! {
					"fieldPath" => marked(string_type()).usage("Path of the field to select, such as metadata.namespace"),
					optional("apiVersion") => marked(string_type()).usage("Version of the schema the fieldPath is written in, v1 by default"),
				}).usage("Selects a field of the pod, such as metadata.name or status.podIP"),
				optional("resourceFieldRef") => marked(obj! {
					"resource" => marked(string_type()).usage("The resource to select, such as limits.cpu or requests.memory"),
					optional("containerName") => marked(string_type()).usage("Container to read the resource from, this container by default"),
					optional("divisor") => marked(one_of!(string_type(), int_type())).usage("Unit the value is expressed in, such as 1Mi, 1 by default"),
				}).usage("Selects a resource limit or request of a container, such as limits.memory"),
				optional("secretKeyRef") => marked(obj! {
					"name" => marked(string_type()).usage("The name of the secret in the pod's namespace to select from"),
					"key" => marked(string_type()).usage("The key of the secret to select from. Must be a valid secret key"),
				}).usage("Selects a key of a secret in the pod's namespace"),
				optional("configMapKeyRef") => marked(obj! {
					"name" => marked(string_type()).usage("The name of the config map in the pod's namespace to select from"),
					"key" => marked(string_type()).usage("The key of the config map to select from. Must be a valid secret key"),
				}).usage("Selects a key of a config map in the pod's namespace"),
			}).usage("Specifies a source the value of this var should come from"),
		})).describe("Define arguments by using environment variables").optional(),
			"cpu" => t::string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
			"memory" => t::string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
			"volumeMounts" => param_of(obj! {
			optional("pvc") => marked(list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"claimName" => marked(string_type()).usage("The name of the PVC"),
			})).usage("Mount PVC type volume"),
			optional("configMap") => marked(list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"defaultMode" => int_type().default(420),
				"cmName" => string_type(),
				optional("items") => list_type(obj! {
					"key" => string_type(),
					"path" => string_type(),
					"mode" => int_type().default(511),
				}),
			})).usage("Mount ConfigMap type volume"),
			optional("secret") => marked(list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"defaultMode" => int_type().default(420),
				"secretName" => string_type(),
				optional("items") => list_type(obj! {
					"key" => string_type(),
					"path" => string_type(),
					"mode" => int_type().default(511),
				}),
			})).usage("Mount Secret type volume"),
			optional("emptyDir") => marked(list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"medium" => one_of!("Memory").default(""),
			})).usage("Mount EmptyDir type volume"),
			optional("hostPath") => marked(list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"path" => string_type(),
			})).usage("Mount HostPath type volume"),
		}).optional(),
			"volumes" => param_of(list_type(obj! {
			"name" => string_type(),
			"mountPath" => string_type(),
			"type" => marked(one_of!("pvc", "configMap", "secret").default("emptyDir")).usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
			If(eq(type_.clone(), "pvc")) => obj! {
				"claimName" => string_type(),
			},
			If(eq(type_.clone(), "configMap")) => obj! {
				"defaultMode" => int_type().default(420),
				"cmName" => string_type(),
				optional("items") => list_type(obj! {
					"key" => string_type(),
					"path" => string_type(),
					"mode" => int_type().default(511),
				}),
			},
			If(eq(type_.clone(), "secret")) => obj! {
				"defaultMode" => int_type().default(420),
				"secretName" => string_type(),
				optional("items") => list_type(obj! {
					"key" => string_type(),
					"path" => string_type(),
					"mode" => int_type().default(511),
				}),
			},
			If(eq(type_.clone(), "emptyDir")) => obj! {
				"medium" => one_of!("Memory").default(""),
			},
		})).describe("Deprecated field, use volumeMounts instead.").optional(),
			"livenessProbe" => param_of(healthProbe.clone()).describe("Instructions for assessing whether the container is alive.").optional(),
			"readinessProbe" => param_of(healthProbe.clone()).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		}).into(),
		status: obj! {
			Let("out") => ctx().get("output"),
			Let("ready") => or_else(out.get(["status", "readyReplicas"]), 0),
			Let("updated") => or_else(out.get(["status", "updatedReplicas"]), 0),
			Let("replicas") => or_else(out.get(["status", "replicas"]), 0),
			Let("observed") => or_else(out.get(["status", "observedGeneration"]), 0),
			"healthy" => and(and(and(eq(out.get(["spec", "replicas"]), ready.clone()), eq(out.get(["spec", "replicas"]), updated.clone())), eq(out.get(["spec", "replicas"]), replicas.clone())), ge(observed.clone(), out.get(["metadata", "generation"]))),
			"message" => fmt!("Ready:{}/{}", ready.clone(), out.get(["spec", "replicas"])),
		}.into(),
		workload: obj! {
			"type" => "deployments.apps",
			"resource" => deployment(obj! {
				"spec" => obj! {
					"selector" => obj! {
						"matchLabels" => obj! {
							LABEL_APP_COMPONENT => ctx().get("name"),
						},
					},
					"template" => obj! {
						"metadata" => obj! {
							"labels" => obj! {
								LABEL_APP_NAME => ctx().get("appName"),
								LABEL_APP_COMPONENT => ctx().get("name"),
							},
						},
						"spec" => obj! {
							"containers" => arr![
								obj! {
									"name" => ctx().get("name"),
									"image" => p("image"),
									If(p("imagePullPolicy").is_set()) => obj! {
										"imagePullPolicy" => p("imagePullPolicy"),
									},
									If(p("cmd").is_set()) => obj! {
										"command" => p("cmd"),
									},
									If(p("env").is_set()) => obj! {
										"env" => p("env"),
									},
									If(p("cpu").is_set()) => obj! {
										"resources" => obj! {
											"limits" => obj! {
												"cpu" => p("cpu"),
											},
											"requests" => obj! {
												"cpu" => p("cpu"),
											},
										},
									},
									If(p("memory").is_set()) => obj! {
										"resources" => obj! {
											"limits" => obj! {
												"memory" => p("memory"),
											},
											"requests" => obj! {
												"memory" => p("memory"),
											},
										},
									},
									If(and(p("volumes").is_set(), p("volumeMounts").is_unset())) => obj! {
										"volumeMounts" => list_for(p("volumes"), |volume| obj! {
												"mountPath" => volume.get("mountPath"),
												"name" => volume.get("name"),
											}),
									},
									If(p("volumeMounts").is_set()) => obj! {
										"volumeMounts" => mountsArray.clone(),
									},
									If(p("livenessProbe").is_set()) => obj! {
										"livenessProbe" => p("livenessProbe"),
									},
									If(p("readinessProbe").is_set()) => obj! {
										"readinessProbe" => p("readinessProbe"),
									},
								},
							],
							If(p("imagePullSecrets").is_set()) => obj! {
								"imagePullSecrets" => list_for(p("imagePullSecrets"), |imagePullSecret| obj! {
										"name" => imagePullSecret.clone(),
									}),
							},
							If(and(p("volumes").is_set(), p("volumeMounts").is_unset())) => obj! {
								"volumes" => list_for(p("volumes"), |volume| obj! {
										"name" => volume.get("name"),
										If(eq(volume.get("type"), "pvc")) => obj! {
											"persistentVolumeClaim" => obj! {
												"claimName" => volume.get("claimName"),
											},
										},
										If(eq(volume.get("type"), "configMap")) => obj! {
											"configMap" => obj! {
												"defaultMode" => volume.get("defaultMode"),
												"name" => volume.get("cmName"),
												If(volume.get("items").is_set()) => obj! {
													"items" => volume.get("items"),
												},
											},
										},
										If(eq(volume.get("type"), "secret")) => obj! {
											"secret" => obj! {
												"defaultMode" => volume.get("defaultMode"),
												"secretName" => volume.get("secretName"),
												If(volume.get("items").is_set()) => obj! {
													"items" => volume.get("items"),
												},
											},
										},
										If(eq(volume.get("type"), "emptyDir")) => obj! {
											"emptyDir" => obj! {
												"medium" => volume.get("medium"),
											},
										},
									}),
							},
							If(p("volumeMounts").is_set()) => obj! {
								"volumes" => deDupVolumesArray.clone(),
							},
						},
					},
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
