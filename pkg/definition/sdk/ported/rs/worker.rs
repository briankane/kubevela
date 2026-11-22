// worker, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// worker publishes worker.
pub fn worker() -> String {
	let healthProbe = def("HealthProbe");
	let ignore = hidden("ignore");
	let deDupVolumesArray = local("deDupVolumesArray");
	let i = local("i");
	let j = local("j");
	let mountsArray = local("mountsArray");
	let observed = local("observed");
	let out = local("out");
	let ready = local("ready");
	let replicas = local("replicas");
	let type_ = local("type");
	let updated = local("updated");
	let v = local("v");
	let val = local("val");
	let vi = local("vi");
	let vj = local("vj");
	let volumesList = local("volumesList");
	ComponentDefinition {
		name: "worker",
		helpers: Some(obj! {
			healthProbe => obj! {
				Doc(optional("exec")) => usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
				optional("exec") => obj! {
					Doc("command") => usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
					"command" => list_type(string_type()),
				},
				Doc(optional("httpGet")) => usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
				optional("httpGet") => obj! {
					Doc("path") => usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
					"path" => string_type(),
					Doc("port") => usage("The TCP socket within the container to which the HTTP GET request should be directed."),
					"port" => int_type(),
					optional("httpHeaders") => list_type(obj! {
						"name" => string_type(),
						"value" => string_type(),
					}),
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
		}.into_value()),
		more: obj! {
			Let("mountsArray") => arr![
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("pvc").is_set())), For("v", p("volumeMounts").get("pvc"))), obj! {
					"mountPath" => v.get("mountPath"),
					If(v.get("subPath").is_set()) => obj! {
						"subPath" => v.get("subPath"),
					},
					"name" => v.get("name"),
				}),
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("configMap").is_set())), For("v", p("volumeMounts").get("configMap"))), obj! {
					"mountPath" => v.get("mountPath"),
					If(v.get("subPath").is_set()) => obj! {
						"subPath" => v.get("subPath"),
					},
					"name" => v.get("name"),
				}),
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("secret").is_set())), For("v", p("volumeMounts").get("secret"))), obj! {
					"mountPath" => v.get("mountPath"),
					If(v.get("subPath").is_set()) => obj! {
						"subPath" => v.get("subPath"),
					},
					"name" => v.get("name"),
				}),
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("emptyDir").is_set())), For("v", p("volumeMounts").get("emptyDir"))), obj! {
					"mountPath" => v.get("mountPath"),
					If(v.get("subPath").is_set()) => obj! {
						"subPath" => v.get("subPath"),
					},
					"name" => v.get("name"),
				}),
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("hostPath").is_set())), For("v", p("volumeMounts").get("hostPath"))), obj! {
					"mountPath" => v.get("mountPath"),
					If(v.get("subPath").is_set()) => obj! {
						"subPath" => v.get("subPath"),
					},
					"name" => v.get("name"),
				}),
			],
			Let("volumesList") => arr![
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("pvc").is_set())), For("v", p("volumeMounts").get("pvc"))), obj! {
					"name" => v.get("name"),
					"persistentVolumeClaim" => obj! {
						"claimName" => v.get("claimName"),
					},
				}),
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("configMap").is_set())), For("v", p("volumeMounts").get("configMap"))), obj! {
					"name" => v.get("name"),
					"configMap" => obj! {
						"defaultMode" => v.get("defaultMode"),
						"name" => v.get("cmName"),
						If(v.get("items").is_set()) => obj! {
							"items" => v.get("items"),
						},
					},
				}),
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("secret").is_set())), For("v", p("volumeMounts").get("secret"))), obj! {
					"name" => v.get("name"),
					"secret" => obj! {
						"defaultMode" => v.get("defaultMode"),
						"secretName" => v.get("secretName"),
						If(v.get("items").is_set()) => obj! {
							"items" => v.get("items"),
						},
					},
				}),
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("emptyDir").is_set())), For("v", p("volumeMounts").get("emptyDir"))), obj! {
					"name" => v.get("name"),
					"emptyDir" => obj! {
						"medium" => v.get("medium"),
					},
				}),
				each(clauses!(If(and(p("volumeMounts").is_set(), p("volumeMounts").get("hostPath").is_set())), For("v", p("volumeMounts").get("hostPath"))), obj! {
					"name" => v.get("name"),
					"hostPath" => obj! {
						"path" => v.get("path"),
					},
				}),
			],
			Let("deDupVolumesArray") => arr![
				each(clauses!(For("val", arr![
					each(For("i, vi", volumesList.clone()), obj! {
						clauses!(For("j, vj", volumesList.clone()), If(and(lt(j.clone(), i.clone()), eq(vi.get("name"), vj.get("name"))))) => obj! {
							ignore => true,
						},
						embed() => vi.clone(),
					}),
				]), If(not(val.get("_ignore").is_set()))), val.clone()),
			],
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
		})).describe("Define arguments by using environment variables").optional(),
			"cpu" => t::string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
			"memory" => t::string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
			"volumeMounts" => param_of(obj! {
			Doc(optional("pvc")) => usage("Mount PVC type volume"),
			optional("pvc") => list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				Doc("claimName") => usage("The name of the PVC"),
				"claimName" => string_type(),
			}),
			Doc(optional("configMap")) => usage("Mount ConfigMap type volume"),
			optional("configMap") => list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"defaultMode" => int_type().default(420),
				"cmName" => string_type(),
				optional("items") => list_type(obj! {
					"key" => string_type(),
					"path" => string_type(),
					"mode" => int_type().default(511),
				}),
			}),
			Doc(optional("secret")) => usage("Mount Secret type volume"),
			optional("secret") => list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"defaultMode" => int_type().default(420),
				"secretName" => string_type(),
				optional("items") => list_type(obj! {
					"key" => string_type(),
					"path" => string_type(),
					"mode" => int_type().default(511),
				}),
			}),
			Doc(optional("emptyDir")) => usage("Mount EmptyDir type volume"),
			optional("emptyDir") => list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"medium" => one_of!("Memory").default(""),
			}),
			Doc(optional("hostPath")) => usage("Mount HostPath type volume"),
			optional("hostPath") => list_type(obj! {
				"name" => string_type(),
				"mountPath" => string_type(),
				"path" => string_type(),
			}),
		}).optional(),
			"volumes" => param_of(list_type(obj! {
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
			Let("ready") => or_else(out.get("status").get("readyReplicas"), 0),
			Let("updated") => or_else(out.get("status").get("updatedReplicas"), 0),
			Let("replicas") => or_else(out.get("status").get("replicas"), 0),
			Let("observed") => or_else(out.get("status").get("observedGeneration"), 0),
			"healthy" => and(and(and(eq(out.get("spec").get("replicas"), ready.clone()), eq(out.get("spec").get("replicas"), updated.clone())), eq(out.get("spec").get("replicas"), replicas.clone())), ge(observed.clone(), out.get("metadata").get("generation"))),
			"message" => fmt!("Ready:{}/{}", ready.clone(), out.get("spec").get("replicas")),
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
									If(and(p("volumes").is_set(), not(p("volumeMounts").is_set()))) => obj! {
										"volumeMounts" => arr![
											each(For("v", p("volumes")), obj! {
												"mountPath" => v.get("mountPath"),
												"name" => v.get("name"),
											}),
										],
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
								"imagePullSecrets" => arr![
									each(For("v", p("imagePullSecrets")), obj! {
										"name" => v.clone(),
									}),
								],
							},
							If(and(p("volumes").is_set(), not(p("volumeMounts").is_set()))) => obj! {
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
