// task, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// task publishes task.
pub fn task() -> String {
	let healthProbe = def("HealthProbe");
	let active = local("active");
	let failed = local("failed");
	let st = local("st");
	let succeeded = local("succeeded");
	let type_ = local("type");
	ComponentDefinition {
		name: "task",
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
		description: "Describes jobs that run code or a script to completion.".into(),
		params: decl(obj! {
			"labels" => param_of(map_type(string_type())).describe("Specify the labels in the workload").optional(),
			"annotations" => param_of(map_type(string_type())).describe("Specify the annotations in the workload").optional(),
			"count" => t::int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
			"image" => t::string().describe("Which image would you like to use for your service").short("i"),
			"imagePullPolicy" => t::one_of(&["Always", "Never", "IfNotPresent"]).describe("Specify image pull policy for your service").optional(),
			"imagePullSecrets" => t::list(t::string()).describe("Specify image pull secrets for your service").optional(),
			"restart" => t::string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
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
		})).describe("Declare volumes and volumeMounts").optional(),
			"livenessProbe" => param_of(healthProbe.clone()).describe("Instructions for assessing whether the container is alive.").optional(),
			"readinessProbe" => param_of(healthProbe.clone()).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		}).into(),
		// Healthy once every parallel pod has succeeded.
		status: obj! {
			Let("st") => ctx().get("output").get("status"),
			Let("active") => or_else(st.get("active"), 0),
			Let("failed") => or_else(st.get("failed"), 0),
			Let("succeeded") => or_else(st.get("succeeded"), 0),
			"healthy" => eq(succeeded.clone(), ctx().get("output").get("spec").get("parallelism")),
			"message" => fmt!("Active/Failed/Succeeded:{}/{}/{}", active.clone(), failed.clone(), succeeded.clone()),
		}.into(),
		workload: obj! {
			"definition" => job(obj! {}),
			"type" => "jobs.batch",
			"resource" => job(obj! {
				"metadata" => obj! {
					"name" => fmt!("{}-{}", ctx().get("appName"), ctx().get("name")),
				},
				"spec" => obj! {
					"parallelism" => p("count"),
					"completions" => p("count"),
					"template" => obj! {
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
							"restartPolicy" => p("restart"),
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
									If(p("livenessProbe").is_set()) => obj! {
										"livenessProbe" => p("livenessProbe"),
									},
									If(p("readinessProbe").is_set()) => obj! {
										"readinessProbe" => p("readinessProbe"),
									},
									If(p("volumes").is_set()) => obj! {
										"volumeMounts" => arr![
											list_for(p("volumes"), |v| obj! {
													"mountPath" => v.get("mountPath"),
													"name" => v.get("name"),
												}),
										],
									},
								},
							],
							If(p("volumes").is_set()) => obj! {
								"volumes" => arr![
									list_for(p("volumes"), |v| obj! {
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
							If(p("imagePullSecrets").is_set()) => obj! {
								"imagePullSecrets" => arr![
									list_for(p("imagePullSecrets"), |v| obj! {
											"name" => v.clone(),
										}),
								],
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
