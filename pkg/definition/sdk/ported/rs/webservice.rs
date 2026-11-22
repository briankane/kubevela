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
	let i = local("i");
	let j = local("j");
	let kind_ = local("kind");
	let legacy = local("legacy");
	let mounts = local("mounts");
	let observed = local("observed");
	let out = local("out");
	let p_ = local("p");
	let podVolumes = local("podVolumes");
	let portList = local("portList");
	let ready = local("ready");
	let replicas = local("replicas");
	let target = local("target");
	let type_ = local("type");
	let updated = local("updated");
	let v = local("v");
	let vi = local("vi");
	let vj = local("vj");
	let vm = local("vm");
	let volumesList = local("volumesList");
	ComponentDefinition {
		name: "webservice",
		imports: vec!["vela/k8s"],
		helpers: Some(obj! {
			// _Pod is a workload whose resource carries _pod, the pod template.
			pod => all!(component_schema(), obj! {
				"params" => podParams.clone(),
				Let("vm") => p("volumeMounts"),
				Let("mounts") => arr![
					each(clauses!(For("kind", arr![
						"pvc",
						"configMap",
						"secret",
						"emptyDir",
						"hostPath",
					]), If(vm.clone().is_set()), If(at(vm.clone(), kind_.clone()).is_set()), For("v", at(vm.clone(), kind_.clone()))), obj! {
						"mountPath" => v.get("mountPath"),
						If(v.get("subPath").is_set()) => obj! {
							"subPath" => v.get("subPath"),
						},
						If(v.get("readOnly").is_set()) => obj! {
							"readOnly" => v.get("readOnly"),
						},
						If(v.get("mountPropagation").is_set()) => obj! {
							"mountPropagation" => v.get("mountPropagation"),
						},
						"name" => v.get("name"),
					}),
				],
				Let("volumesList") => arr![
					each(clauses!(If(vm.clone().is_set()), If(vm.get("pvc").is_set()), For("v", vm.get("pvc"))), obj! {
						"name" => v.get("name"),
						"persistentVolumeClaim" => obj! {
							"claimName" => v.get("claimName"),
						},
					}),
					each(clauses!(If(vm.clone().is_set()), If(vm.get("configMap").is_set()), For("v", vm.get("configMap"))), obj! {
						"name" => v.get("name"),
						"configMap" => obj! {
							"defaultMode" => v.get("defaultMode"),
							"name" => v.get("cmName"),
							If(v.get("items").is_set()) => obj! {
								"items" => v.get("items"),
							},
						},
					}),
					each(clauses!(If(vm.clone().is_set()), If(vm.get("secret").is_set()), For("v", vm.get("secret"))), obj! {
						"name" => v.get("name"),
						"secret" => obj! {
							"defaultMode" => v.get("defaultMode"),
							"secretName" => v.get("secretName"),
							If(v.get("items").is_set()) => obj! {
								"items" => v.get("items"),
							},
						},
					}),
					each(clauses!(If(vm.clone().is_set()), If(vm.get("emptyDir").is_set()), For("v", vm.get("emptyDir"))), obj! {
						"name" => v.get("name"),
						"emptyDir" => obj! {
							"medium" => v.get("medium"),
						},
					}),
					each(clauses!(If(vm.clone().is_set()), If(vm.get("hostPath").is_set()), For("v", vm.get("hostPath"))), obj! {
						"name" => v.get("name"),
						"hostPath" => obj! {
							"path" => v.get("path"),
						},
					}),
				],
				// The first volume of each name wins.
				Let("podVolumes") => arr![
					each(clauses!(For("i, vi", volumesList.clone()), If(eq(len(arr![
						each(clauses!(For("j, vj", volumesList.clone()), If(and(lt(j.clone(), i.clone()), eq(vj.get("name"), vi.get("name"))))), vj.clone()),
					]), 0))), vi.clone()),
				],
				Let("legacy") => and(p("volumes").is_set(), not(p("volumeMounts").is_set())),
				pod_ => obj! {
					"metadata" => obj! {
						"labels" => obj! {
							If(p("labels").is_set()) => obj! {
								embed() => p("labels"),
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
									"volumeMounts" => arr![
										each(For("v", p("volumes")), obj! {
											"mountPath" => v.get("mountPath"),
											"name" => v.get("name"),
										}),
									],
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
							"imagePullSecrets" => arr![
								each(For("v", p("imagePullSecrets")), obj! {
									"name" => v.clone(),
								}),
							],
						},
						If(legacy.clone()) => obj! {
							"volumes" => arr![
								each(For("v", p("volumes")), obj! {
									"name" => v.get("name"),
									If(eq(v.get("type"), "pvc")) => obj! {
										"persistentVolumeClaim" => obj! {
											"claimName" => v.get("claimName"),
										},
									},
									If(eq(v.get("type"), "configMap")) => obj! {
										"configMap" => obj! {
											"defaultMode" => v.get("defaultMode"),
											"name" => v.get("cmName"),
											If(v.get("items").is_set()) => obj! {
												"items" => v.get("items"),
											},
										},
									},
									If(eq(v.get("type"), "secret")) => obj! {
										"secret" => obj! {
											"defaultMode" => v.get("defaultMode"),
											"secretName" => v.get("secretName"),
											If(v.get("items").is_set()) => obj! {
												"items" => v.get("items"),
											},
										},
									},
									If(eq(v.get("type"), "emptyDir")) => obj! {
										"emptyDir" => obj! {
											"medium" => v.get("medium"),
										},
									},
								}),
							],
						},
						If(p("volumeMounts").is_set()) => obj! {
							"volumes" => podVolumes.clone(),
						},
					},
				},
			}),
			// _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
			// published as the Service #expose.
			service_ => all!(pod.clone(), obj! {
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
								clauses!(If(p("port").is_set()), If(not(p("ports").is_set()))) => obj! {
									"ports" => arr![
										obj! {
											"containerPort" => p("port"),
										},
									],
								},
							},
						],
						If(p("hostAliases").is_set()) => obj! {
							Doc("hostAliases") => patch_key("ip"),
							"hostAliases" => p("hostAliases"),
						},
					},
				},
				exposed => list_type(any_type()),
				"outputs" => obj! {
					key(expose.clone()) => obj! {
						"when" => ne(len(exposed.clone()), 0),
						"resource" => all!(K8S_SERVICE, service(obj! {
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
			routed => all!(service_.clone(), obj! {
				"params" => obj! {
					"ports" => obj! {
						"type" => list_type(obj! {
							Doc("port") => usage("Number of port to expose on the pod's IP address"),
							"port" => int_type(),
							Doc(optional("containerPort")) => usage("Number of container port to connect to, defaults to port"),
							optional("containerPort") => int_type(),
							Doc(optional("name")) => usage("Name of the port"),
							optional("name") => string_type(),
							Doc("protocol") => usage("Protocol for port. Must be UDP, TCP, or SCTP"),
							"protocol" => one_of!("UDP", "SCTP").default("TCP"),
							Doc("expose") => usage("Specify if the port should be exposed"),
							"expose" => bool_type().default(false),
							Doc(optional("nodePort")) => usage("exposed node port. Only Valid when exposeType is NodePort"),
							optional("nodePort") => int_type(),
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
					each(clauses!(If(p("ports").is_set()), For("v", p("ports"))), obj! {
						Let("target") => or_else(v.get("containerPort"), v.get("port")),
						Let("auto") => add("port-", strconv::format_int(target.clone(), 10)),
						"port" => v.get("port"),
						"expose" => v.get("expose"),
						"targetPort" => target.clone(),
						"protocol" => v.get("protocol"),
						"name" => first_of!(each(If(v.get("name").is_set()), v.get("name")), each(If(ne(v.get("protocol"), "TCP")), add(add(auto.clone(), "-"), strings::to_lower(v.get("protocol")))), auto.clone()),
						clauses!(If(v.get("nodePort").is_set()), If(eq(p("exposeType"), "NodePort"))) => obj! {
							"nodePort" => v.get("nodePort"),
						},
					}),
				],
				pod_ => obj! {
					"spec" => obj! {
						"containers" => arr![
							obj! {
								If(p("ports").is_set()) => obj! {
									"ports" => arr![
										each(For("p", portList.clone()), obj! {
											"containerPort" => p_.get("targetPort"),
											"protocol" => p_.get("protocol"),
											"name" => p_.get("name"),
										}),
									],
								},
								If(p("args").is_set()) => obj! {
									"args" => p("args"),
								},
							},
						],
					},
				},
				exposed => arr![
					each(clauses!(For("p", portList.clone()), If(p_.get("expose"))), obj! {
						"port" => p_.get("port"),
						"targetPort" => p_.get("targetPort"),
						"name" => p_.get("name"),
						"protocol" => p_.get("protocol"),
						If(p_.get("nodePort").is_set()) => obj! {
							"nodePort" => p_.get("nodePort"),
						},
					}),
				],
			}),
			probeBase => obj! {
				Doc(optional("exec")) => usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
				optional("exec") => obj! {
					Doc("command") => usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
					"command" => list_type(string_type()),
				},
				Doc(optional("tcpSocket")) => usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
				optional("tcpSocket") => obj! {
					Doc("port") => usage("The TCP socket within the container that should be probed to assess container health."),
					"port" => int_type(),
				},
				Doc("initialDelaySeconds") => usage("Number of seconds after the container is started before the first probe is initiated."),
				"initialDelaySeconds" => int_type().default(0),
				Doc("periodSeconds") => usage("How often, in seconds, to execute the probe."),
				"periodSeconds" => int_type().default(10),
				Doc("timeoutSeconds") => usage("Number of seconds after which the probe times out."),
				"timeoutSeconds" => int_type().default(1),
				Doc("successThreshold") => usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
				"successThreshold" => int_type().default(1),
				Doc("failureThreshold") => usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
				"failureThreshold" => int_type().default(3),
			},
			httpGet => obj! {
				Doc("path") => usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
				"path" => string_type(),
				Doc("port") => usage("The TCP socket within the container to which the HTTP GET request should be directed."),
				"port" => int_type(),
				optional("httpHeaders") => list_type(obj! {
					"name" => string_type(),
					"value" => string_type(),
				}),
			},
			// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
			serviceProbe => obj! {
				embed() => probeBase.clone(),
				Doc(optional("httpGet")) => usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
				optional("httpGet") => obj! {
					embed() => httpGet.clone(),
					optional("host") => string_type(),
					optional("scheme") => string_type().default("HTTP"),
				},
			},
			env => list_type(obj! {
				Doc("name") => usage("Environment variable name"),
				"name" => string_type(),
				Doc(optional("value")) => usage("The value of the environment variable"),
				optional("value") => string_type(),
				Doc(optional("valueFrom")) => usage("Specifies a source the value of this var should come from"),
				optional("valueFrom") => obj! {
					Doc(optional("secretKeyRef")) => usage("Selects a key of a secret in the pod's namespace"),
					optional("secretKeyRef") => obj! {
						Doc("name") => usage("The name of the secret in the pod's namespace to select from"),
						"name" => string_type(),
						Doc("key") => usage("The key of the secret to select from. Must be a valid secret key"),
						"key" => string_type(),
					},
					Doc(optional("configMapKeyRef")) => usage("Selects a key of a config map in the pod's namespace"),
					optional("configMapKeyRef") => obj! {
						Doc("name") => usage("The name of the config map in the pod's namespace to select from"),
						"name" => string_type(),
						Doc("key") => usage("The key of the config map to select from. Must be a valid secret key"),
						"key" => string_type(),
					},
				},
			}),
			items => list_type(obj! {
				"key" => string_type(),
				"path" => string_type(),
				"mode" => int_type().default(511),
			}),
			volumeMounts => obj! {
				Doc(optional("pvc")) => usage("Mount PVC type volume"),
				optional("pvc") => list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => string_type(),
					Doc("claimName") => usage("The name of the PVC"),
					"claimName" => string_type(),
				}),
				Doc(optional("configMap")) => usage("Mount ConfigMap type volume"),
				optional("configMap") => list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => string_type(),
					"defaultMode" => int_type().default(420),
					"cmName" => string_type(),
					optional("items") => items.clone(),
				}),
				Doc(optional("secret")) => usage("Mount Secret type volume"),
				optional("secret") => list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => string_type(),
					"defaultMode" => int_type().default(420),
					"secretName" => string_type(),
					optional("items") => items.clone(),
				}),
				Doc(optional("emptyDir")) => usage("Mount EmptyDir type volume"),
				optional("emptyDir") => list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => string_type(),
					"medium" => one_of!("Memory").default(""),
				}),
				Doc(optional("hostPath")) => usage("Mount HostPath type volume"),
				optional("hostPath") => list_type(obj! {
					"name" => string_type(),
					"mountPath" => string_type(),
					optional("subPath") => string_type(),
					"path" => string_type(),
				}),
			},
			legacyVolumes => list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				Doc("type") => usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
				"type" => one_of!("pvc", "configMap", "secret").default("emptyDir"),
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
			podParams => all!(params_schema(), obj! {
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
			serviceParams => all!(params_schema(), obj! {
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
			replicaHealth => all!(status_schema(), obj! {
				Let("out") => ctx().get("output"),
				Let("ready") => or_else(out.get("status").get("readyReplicas"), 0),
				Let("updated") => or_else(out.get("status").get("updatedReplicas"), 0),
				Let("replicas") => or_else(out.get("status").get("replicas"), 0),
				Let("observed") => or_else(out.get("status").get("observedGeneration"), 0),
				Let("disabled") => at(out.get("metadata").get("annotations"), "app.oam.dev/disable-health-check").is_set(),
				If(disabled.clone()) => obj! {
					"healthy" => true,
				},
				If(not(disabled.clone())) => obj! {
					"healthy" => and(and(and(eq(out.get("spec").get("replicas"), ready.clone()), eq(out.get("spec").get("replicas"), updated.clone())), eq(out.get("spec").get("replicas"), replicas.clone())), ge(observed.clone(), out.get("metadata").get("generation"))),
				},
				"message" => fmt!("Ready:{}/{}", ready.clone(), out.get("spec").get("replicas")),
			}),
		}.into_value()),
		with: vec![routed.clone().into_value()],
		more: obj! {
			kind => "Deployment",
			expose => "webserviceExpose",
		},
		// The resource is a Deployment, checked field by field.
		workload: obj! {
			"resource" => K8S_DEPLOYMENT,
			"type" => "deployments.apps",
		}.into(),
		description: "Describes long-running, scalable, containerized services that have a stable network endpoint to receive external network traffic from customers.".into(),
		params: decl(obj! {
			"volumeMounts" => param_of(volumeMounts.clone()).optional(),
			"limit" => param_of(obj! {
			optional("cpu") => string_type(),
			optional("memory") => string_type(),
		}).optional(),
		}).into(),
		status: replicaHealth.clone().into(),
		..Default::default()
	}
	.publish()
}
