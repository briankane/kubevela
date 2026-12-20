// cron-task, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::workload::*;

/// cron_task publishes cron-task.
pub fn cron_task() -> String {
	let env = def("Env");
	let httpGet = def("HTTPGet");
	let healthProbe = def("HealthProbe");
	let hostAliases = def("HostAliases");
	let items = def("Items");
	let legacyVolumes = def("LegacyVolumes");
	let podParams = def("PodParams");
	let probeBase = def("ProbeBase");
	let volumeMounts = def("VolumeMounts");
	let pod = hidden("Pod");
	let pod_ = hidden("pod");
	let legacy = local("legacy");
	let mounts = local("mounts");
	let podVolumes = local("podVolumes");
	let type_ = local("type");
	let vm = local("vm");
	let volumesList = local("volumesList");
	ComponentDefinition {
		name: "cron-task",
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
			// #HealthProbe is the probe of a job's container.
			healthProbe => obj! {
				..probeBase.clone(),
				optional("httpGet") => marked(httpGet.clone()).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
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
		}.into_value()),
		with: vec![pod.clone().into_value()],
		more: obj! {
			pod_ => obj! {
				"spec" => obj! {
					"restartPolicy" => p("restart"),
					If(p("hostAliases").is_set()) => obj! {
						"hostAliases" => list_for(p("hostAliases"), |hostAliase| obj! {
								"ip" => hostAliase.get("ip"),
								"hostnames" => hostAliase.get("hostnames"),
							}),
					},
				},
			},
		},
		description: "Describes cron jobs that run code or a script to completion.".into(),
		params: decl(obj! {
			"schedule" => t::string().describe("Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"),
			"startingDeadlineSeconds" => t::int().describe("Specify deadline in seconds for starting the job if it misses scheduled").optional(),
			"suspend" => t::bool().describe("suspend subsequent executions").default(false),
			"concurrencyPolicy" => t::one_of(&["Allow", "Forbid", "Replace"]).describe("Specifies how to treat concurrent executions of a Job").default("Allow"),
			"successfulJobsHistoryLimit" => t::int().describe("The number of successful finished jobs to retain").default(3),
			"failedJobsHistoryLimit" => t::int().describe("The number of failed finished jobs to retain").default(1),
			"count" => t::int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
			"restart" => t::string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
			"volumeMounts" => param_of(volumeMounts.clone()).optional(),
			"hostAliases" => param_of(hostAliases.clone()).describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
			"ttlSecondsAfterFinished" => t::int().describe("Limits the lifetime of a Job that has finished").optional(),
			"activeDeadlineSeconds" => t::int().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
			"backoffLimit" => t::int().describe("The number of retries before marking this job failed").default(6),
			"livenessProbe" => param_of(healthProbe.clone()).optional(),
			"readinessProbe" => param_of(healthProbe.clone()).optional(),
		}).into(),
		// The resource is a CronJob, checked field by field.
		workload: obj! {
			"resource" => K8S_CRON_JOB.with(obj! {
				If(lt(ctx().get(["clusterVersion", "minor"]), 25)) => obj! {
					"apiVersion" => "batch/v1beta1",
				},
				If(ge(ctx().get(["clusterVersion", "minor"]), 25)) => obj! {
					"apiVersion" => "batch/v1",
				},
				"kind" => "CronJob",
				"spec" => obj! {
					"schedule" => p("schedule"),
					"concurrencyPolicy" => p("concurrencyPolicy"),
					"suspend" => p("suspend"),
					"successfulJobsHistoryLimit" => p("successfulJobsHistoryLimit"),
					"failedJobsHistoryLimit" => p("failedJobsHistoryLimit"),
					If(p("startingDeadlineSeconds").is_set()) => obj! {
						"startingDeadlineSeconds" => p("startingDeadlineSeconds"),
					},
					"jobTemplate" => obj! {
						"metadata" => pod_.get("metadata"),
						"spec" => obj! {
							"parallelism" => p("count"),
							"completions" => p("count"),
							If(p("ttlSecondsAfterFinished").is_set()) => obj! {
								"ttlSecondsAfterFinished" => p("ttlSecondsAfterFinished"),
							},
							If(p("activeDeadlineSeconds").is_set()) => obj! {
								"activeDeadlineSeconds" => p("activeDeadlineSeconds"),
							},
							"backoffLimit" => p("backoffLimit"),
							"template" => pod_.clone(),
						},
					},
				},
			}),
			"type" => "autodetects.core.oam.dev",
		}.into(),
		..Default::default()
	}
	.publish()
}
