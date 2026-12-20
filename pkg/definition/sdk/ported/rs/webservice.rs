// webservice, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::workload::*;

/// webservice publishes webservice.
pub fn webservice() -> String {
	let env = def("Env");
	let httpGet = def("HTTPGet");
	let hostAliases = def("HostAliases");
	let items = def("Items");
	let legacyVolumes = def("LegacyVolumes");
	let podParams = def("PodParams");
	let probeBase = def("ProbeBase");
	let replicaHealth = def("ReplicaHealth");
	let serviceParams = def("ServiceParams");
	let serviceProbe = def("ServiceProbe");
	let volumeMounts = def("VolumeMounts");
	let expose = def("expose");
	let kind = def("kind");
	let pod = hidden("Pod");
	let routed = hidden("Routed");
	let service_ = hidden("Service");
	let exposed = hidden("exposed");
	let pod_ = hidden("pod");
	let auto = local("auto");
	let disabled = local("disabled");
	let legacy = local("legacy");
	let mounts = local("mounts");
	let observed = local("observed");
	let out = local("out");
	let podVolumes = local("podVolumes");
	let portList = local("portList");
	let ready = local("ready");
	let replicas = local("replicas");
	let target = local("target");
	let type_ = local("type");
	let updated = local("updated");
	let vm = local("vm");
	let volumesList = local("volumesList");
	ComponentDefinition {
		name: "webservice",
		imports: vec!["vela/k8s"],
		helpers: Some(obj! {
			// _Pod is a workload whose resource carries _pod, the pod template.
			pod => component_schema().with(obj! {
				"params" => podParams.clone(),
				Let("vm") => p("volumeMounts"),
				Let("mounts") => list_for(arr![
					"pvc",
					"configMap",
					"secret",
					"emptyDir",
					"hostPath",
				], |item| only_if(vm.clone().is_set(), only_if(at(vm.clone(), item.clone()).is_set(), then_for(at(vm.clone(), item.clone()), |item2| obj! {
							"mountPath" => item2.get("mountPath"),
							If(item2.get("subPath").is_set()) => obj! {
								"subPath" => item2.get("subPath"),
							},
							If(item2.get("readOnly").is_set()) => obj! {
								"readOnly" => item2.get("readOnly"),
							},
							If(item2.get("mountPropagation").is_set()) => obj! {
								"mountPropagation" => item2.get("mountPropagation"),
							},
							"name" => item2.get("name"),
						})))),
				Let("volumesList") => arr![
					only_if(vm.clone().is_set(), only_if(vm.get("pvc").is_set(), list_for(vm.get("pvc"), |pvc| obj! {
							"name" => pvc.get("name"),
							"persistentVolumeClaim" => obj! {
								"claimName" => pvc.get("claimName"),
							},
						}))),
					only_if(vm.clone().is_set(), only_if(vm.get("configMap").is_set(), list_for(vm.get("configMap"), |configMap| obj! {
							"name" => configMap.get("name"),
							"configMap" => obj! {
								"defaultMode" => configMap.get("defaultMode"),
								"name" => configMap.get("cmName"),
								If(configMap.get("items").is_set()) => obj! {
									"items" => configMap.get("items"),
								},
							},
						}))),
					only_if(vm.clone().is_set(), only_if(vm.get("secret").is_set(), list_for(vm.get("secret"), |secret| obj! {
							"name" => secret.get("name"),
							"secret" => obj! {
								"defaultMode" => secret.get("defaultMode"),
								"secretName" => secret.get("secretName"),
								If(secret.get("items").is_set()) => obj! {
									"items" => secret.get("items"),
								},
							},
						}))),
					only_if(vm.clone().is_set(), only_if(vm.get("emptyDir").is_set(), list_for(vm.get("emptyDir"), |emptyDir| obj! {
							"name" => emptyDir.get("name"),
							"emptyDir" => obj! {
								"medium" => emptyDir.get("medium"),
							},
						}))),
					only_if(vm.clone().is_set(), only_if(vm.get("hostPath").is_set(), list_for(vm.get("hostPath"), |hostPath| obj! {
							"name" => hostPath.get("name"),
							"hostPath" => obj! {
								"path" => hostPath.get("path"),
							},
						}))),
				],
				// The first volume of each name wins.
				Let("podVolumes") => list_for_kv(volumesList.clone(), |key_, volumesList2| only_if(eq(len(list_for_kv(volumesList.clone(), |key2, volumesList3| only_if(and(lt(key2.clone(), key_.clone()), eq(volumesList3.get("name"), volumesList2.get("name"))), volumesList3.clone()))), 0), volumesList2.clone())),
				Let("legacy") => and(p("volumes").is_set(), p("volumeMounts").is_unset()),
				pod_ => obj! {
					"metadata" => obj! {
						"labels" => obj! {
							If(p("labels").is_set()) => obj! {
								..p("labels"),
							},
							LABEL_APP_NAME => ctx().get("appName"),
							LABEL_APP_COMPONENT => ctx().get("name"),
						},
						If(p("annotations").is_set()) => obj! {
							"annotations" => p("annotations"),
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
										"requests" => obj! {
											"cpu" => p("cpu"),
										},
										"limits" => obj! {
											"cpu" => or_else(p("limit").get("cpu"), p("cpu")),
										},
									},
								},
								If(p("memory").is_set()) => obj! {
									"resources" => obj! {
										"requests" => obj! {
											"memory" => p("memory"),
										},
										"limits" => obj! {
											"memory" => or_else(p("limit").get("memory"), p("memory")),
										},
									},
								},
								If(legacy.clone()) => obj! {
									"volumeMounts" => list_for(p("volumes"), |volume| obj! {
											"mountPath" => volume.get("mountPath"),
											"name" => volume.get("name"),
										}),
								},
								If(p("volumeMounts").is_set()) => obj! {
									"volumeMounts" => mounts.clone(),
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
						If(legacy.clone()) => obj! {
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
							"volumes" => podVolumes.clone(),
						},
					},
				},
			}),
			// _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
			// published as the Service #expose.
			service_ => pod.clone().with(obj! {
				kind => string_type(),
				expose => string_type(),
				"params" => serviceParams.clone(),
				"workload" => obj! {
					"resource" => obj! {
						"apiVersion" => "apps/v1",
						"kind" => kind.clone(),
						"spec" => obj! {
							"selector" => obj! {
								"matchLabels" => obj! {
									LABEL_APP_COMPONENT => ctx().get("name"),
								},
							},
							"template" => pod_.clone(),
						},
					},
				},
				pod_ => obj! {
					"metadata" => obj! {
						"labels" => obj! {
							If(p("addRevisionLabel")) => obj! {
								LABEL_APP_COMPONENT_REVISION => ctx().get("revision"),
							},
						},
					},
					"spec" => obj! {
						"containers" => arr![
							obj! {
								If(p("port").is_set()) => obj! {
									If(p("ports").is_unset()) => obj! {
										"ports" => arr![
											obj! {
												"containerPort" => p("port"),
											},
										],
									},
								},
							},
						],
						If(p("hostAliases").is_set()) => obj! {
							"hostAliases" => marked(p("hostAliases")).patch_key("ip"),
						},
					},
				},
				exposed => list_type(any_type()),
				"outputs" => obj! {
					key(expose.clone()) => obj! {
						"when" => ne(len(exposed.clone()), 0),
						"resource" => K8S_SERVICE.with(service(obj! {
							"metadata" => obj! {
								"name" => ctx().get("name"),
							},
							"spec" => obj! {
								"selector" => obj! {
									LABEL_APP_COMPONENT => ctx().get("name"),
								},
								"ports" => exposed.clone(),
								"type" => p("exposeType"),
							},
						})),
					},
				},
			}),
			// _Routed is a _Service whose ports may target another container port and pin a node port.
			routed => service_.clone().with(obj! {
				"params" => obj! {
					"ports" => obj! {
						"type" => list_type(obj! {
							"port" => marked(int_type()).usage("Number of port to expose on the pod's IP address"),
							optional("containerPort") => marked(int_type()).usage("Number of container port to connect to, defaults to port"),
							optional("name") => marked(string_type()).usage("Name of the port"),
							"protocol" => marked(one_of!("UDP", "SCTP").default("TCP")).usage("Protocol for port. Must be UDP, TCP, or SCTP"),
							"expose" => marked(bool_type().default(false)).usage("Specify if the port should be exposed"),
							optional("nodePort") => marked(int_type()).usage("exposed node port. Only Valid when exposeType is NodePort"),
						}),
					},
					"exposeType" => obj! {
						"type" => enum_type!("ClusterIP", "NodePort", "LoadBalancer"),
						"default" => "ClusterIP",
						"hidden" => true,
						"description" => "Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\"",
					},
					"args" => obj! {
						"type" => list_type(string_type()),
						"description" => "Arguments to the entrypoint",
					},
				},
				Let("portList") => arr![
					only_if(p("ports").is_set(), list_for(p("ports"), |port| obj! {
							Let("target") => or_else(port.get("containerPort"), port.get("port")),
							Let("auto") => add("port-", strconv::format_int(target.clone(), 10)),
							"port" => port.get("port"),
							"expose" => port.get("expose"),
							"targetPort" => target.clone(),
							"protocol" => port.get("protocol"),
							"name" => first_of!(only_if(port.get("name").is_set(), port.get("name")), only_if(ne(port.get("protocol"), "TCP"), add(add(auto.clone(), "-"), strings::to_lower(port.get("protocol")))), auto.clone()),
							If(port.get("nodePort").is_set()) => obj! {
								If(eq(p("exposeType"), "NodePort")) => obj! {
									"nodePort" => port.get("nodePort"),
								},
							},
						})),
				],
				pod_ => obj! {
					"spec" => obj! {
						"containers" => arr![
							obj! {
								If(p("ports").is_set()) => obj! {
									"ports" => list_for(portList.clone(), |portList2| obj! {
											"containerPort" => portList2.get("targetPort"),
											"protocol" => portList2.get("protocol"),
											"name" => portList2.get("name"),
										}),
								},
								If(p("args").is_set()) => obj! {
									"args" => p("args"),
								},
							},
						],
					},
				},
				exposed => list_for(portList.clone(), |portList2| only_if(portList2.get("expose"), obj! {
						"port" => portList2.get("port"),
						"targetPort" => portList2.get("targetPort"),
						"name" => portList2.get("name"),
						"protocol" => portList2.get("protocol"),
						If(portList2.get("nodePort").is_set()) => obj! {
							"nodePort" => portList2.get("nodePort"),
						},
					})),
			}),
			probeBase => obj! {
				optional("exec") => marked(obj! {
					"command" => marked(list_type(string_type())).usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
				}).usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
				optional("tcpSocket") => marked(obj! {
					"port" => marked(int_type()).usage("The TCP socket within the container that should be probed to assess container health."),
				}).usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
				"initialDelaySeconds" => marked(int_type().default(0)).usage("Number of seconds after the container is started before the first probe is initiated."),
				"periodSeconds" => marked(int_type().default(10)).usage("How often, in seconds, to execute the probe."),
				"timeoutSeconds" => marked(int_type().default(1)).usage("Number of seconds after which the probe times out."),
				"successThreshold" => marked(int_type().default(1)).usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
				"failureThreshold" => marked(int_type().default(3)).usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
			},
			httpGet => obj! {
				"path" => marked(string_type()).usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
				"port" => marked(int_type()).usage("The TCP socket within the container to which the HTTP GET request should be directed."),
				optional("httpHeaders") => list_type(obj! {
					"name" => string_type(),
					"value" => string_type(),
				}),
			},
			// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
			serviceProbe => obj! {
				..probeBase.clone(),
				optional("httpGet") => marked(obj! {
					..httpGet.clone(),
					optional("host") => string_type(),
					optional("scheme") => string_type().default("HTTP"),
				}).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			},
			env => list_type(obj! {
				"name" => marked(string_type()).usage("Environment variable name"),
				optional("value") => marked(string_type()).usage("The value of the environment variable"),
				optional("valueFrom") => marked(obj! {
					optional("secretKeyRef") => marked(obj! {
						"name" => marked(string_type()).usage("The name of the secret in the pod's namespace to select from"),
						"key" => marked(string_type()).usage("The key of the secret to select from. Must be a valid secret key"),
					}).usage("Selects a key of a secret in the pod's namespace"),
					optional("configMapKeyRef") => marked(obj! {
						"name" => marked(string_type()).usage("The name of the config map in the pod's namespace to select from"),
						"key" => marked(string_type()).usage("The key of the config map to select from. Must be a valid secret key"),
					}).usage("Selects a key of a config map in the pod's namespace"),
				}).usage("Specifies a source the value of this var should come from"),
			}),
			items => list_type(obj! {
				"key" => string_type(),
				"path" => string_type(),
				"mode" => int_type().default(511),
			}),
			volumeMounts => obj! {
				optional("pvc") => marked(list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => marked(string_type()).comment("+ui:advanced"),
					"claimName" => marked(string_type()).usage("The name of the PVC"),
				})).usage("Mount PVC type volume"),
				optional("configMap") => marked(list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => marked(string_type()).comment("+ui:advanced"),
					"defaultMode" => marked(int_type().default(420)).comment("+ui:advanced"),
					"cmName" => string_type(),
					optional("items") => marked(items.clone()).comment("+ui:advanced"),
				})).usage("Mount ConfigMap type volume"),
				optional("secret") => marked(list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => marked(string_type()).comment("+ui:advanced"),
					"defaultMode" => marked(int_type().default(420)).comment("+ui:advanced"),
					"secretName" => string_type(),
					optional("items") => marked(items.clone()).comment("+ui:advanced"),
				})).usage("Mount Secret type volume"),
				optional("emptyDir") => marked(list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => marked(string_type()).comment("+ui:advanced"),
					"medium" => one_of!("Memory").default(""),
				})).usage("Mount EmptyDir type volume"),
				optional("hostPath") => marked(list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => marked(string_type()).comment("+ui:advanced"),
					"path" => string_type(),
				})).usage("Mount HostPath type volume"),
			},
			legacyVolumes => list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"type" => marked(one_of!("pvc", "configMap", "secret").default("emptyDir")).usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
				If(eq(type_.clone(), "pvc")) => obj! {
					"claimName" => string_type(),
				},
				If(eq(type_.clone(), "configMap")) => obj! {
					"defaultMode" => int_type().default(420),
					"cmName" => string_type(),
					optional("items") => items.clone(),
				},
				If(eq(type_.clone(), "secret")) => obj! {
					"defaultMode" => int_type().default(420),
					"secretName" => string_type(),
					optional("items") => items.clone(),
				},
				If(eq(type_.clone(), "emptyDir")) => obj! {
					"medium" => one_of!("Memory").default(""),
				},
			}),
			hostAliases => list_type(obj! {
				"ip" => string_type(),
				"hostnames" => list_type(string_type()),
			}),
			// #PodParams are the parameters every workload component shares; the probe and
			// volumeMounts types differ, so each mixin sets them.
			podParams => params_schema().with(obj! {
				"labels" => obj! {
					"type" => map_type(string_type()),
					"description" => "Specify the labels in the workload",
				},
				"annotations" => obj! {
					"type" => map_type(string_type()),
					"description" => "Specify the annotations in the workload",
				},
				"image" => obj! {
					"type" => string_type(),
					"required" => true,
					"short" => "i",
					"description" => "Which image would you like to use for your service",
				},
				"imagePullPolicy" => obj! {
					"type" => enum_type!("Always", "Never", "IfNotPresent"),
					"description" => "Specify image pull policy for your service",
				},
				"imagePullSecrets" => obj! {
					"type" => list_type(string_type()),
					"description" => "Specify image pull secrets for your service",
				},
				"cmd" => obj! {
					"type" => list_type(string_type()),
					"description" => "Commands to run in the container",
				},
				"env" => obj! {
					"type" => env.clone(),
					"description" => "Define arguments by using environment variables",
				},
				"cpu" => obj! {
					"type" => string_type(),
					"description" => "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)",
				},
				"memory" => obj! {
					"type" => string_type(),
					"description" => "Specifies the attributes of the memory resource required for the container.",
				},
				"volumes" => obj! {
					"type" => legacyVolumes.clone(),
					"description" => "Deprecated field, use volumeMounts instead.",
				},
				"livenessProbe" => obj! {
					"description" => "Instructions for assessing whether the container is alive.",
				},
				"readinessProbe" => obj! {
					"description" => "Instructions for assessing whether the container is in a suitable state to serve traffic.",
				},
			}),
			// #ServiceParams are what the long-running workloads add.
			serviceParams => params_schema().with(obj! {
				"port" => obj! {
					"type" => int_type(),
					"hidden" => true,
					"short" => "p",
					"description" => "Deprecated field, please use ports instead",
				},
				"ports" => obj! {
					"description" => "Which ports do you want customer traffic sent to, defaults to 80",
				},
				"addRevisionLabel" => obj! {
					"type" => bool_type(),
					"default" => false,
					"hidden" => true,
					"description" => "If addRevisionLabel is true, the revision label will be added to the underlying pods",
				},
				"hostAliases" => obj! {
					"type" => hostAliases.clone(),
					"description" => "Specify the hostAliases to add",
				},
				"livenessProbe" => obj! {
					"type" => serviceProbe.clone(),
				},
				"readinessProbe" => obj! {
					"type" => serviceProbe.clone(),
				},
			}),
			// #ReplicaHealth is the health of a Deployment or StatefulSet.
			replicaHealth => status_schema().with(obj! {
				Let("out") => ctx().get("output"),
				Let("ready") => or_else(out.get(["status", "readyReplicas"]), 0),
				Let("updated") => or_else(out.get(["status", "updatedReplicas"]), 0),
				Let("replicas") => or_else(out.get(["status", "replicas"]), 0),
				Let("observed") => or_else(out.get(["status", "observedGeneration"]), 0),
				Let("disabled") => at(out.get(["metadata", "annotations"]), "app.oam.dev/disable-health-check").is_set(),
				If(disabled.clone()) => obj! {
					"healthy" => true,
				},
				If(not(disabled.clone())) => obj! {
					"healthy" => and(and(and(eq(out.get(["spec", "replicas"]), ready.clone()), eq(out.get(["spec", "replicas"]), updated.clone())), eq(out.get(["spec", "replicas"]), replicas.clone())), ge(observed.clone(), out.get(["metadata", "generation"]))),
				},
				"message" => fmt!("Ready:{}/{}", ready.clone(), out.get(["spec", "replicas"])),
			}),
		}.into_value()),
		with: vec![routed.clone().into_value()],
		more: obj! {
			kind => "Deployment",
			expose => "webserviceExpose",
		},
		description: "Describes long-running, scalable, containerized services that have a stable network endpoint to receive external network traffic from customers.".into(),
		params: decl(obj! {
			"volumeMounts" => param_of(volumeMounts.clone()).optional(),
			"limit" => param_of(obj! {
			optional("cpu") => string_type(),
			optional("memory") => string_type(),
		}).optional(),
		}).into(),
		status: replicaHealth.clone().into(),
		// The resource is a Deployment, checked field by field.
		workload: obj! {
			"resource" => K8S_DEPLOYMENT,
			"type" => "deployments.apps",
		}.into(),
		..Default::default()
	}
	.publish()
}
