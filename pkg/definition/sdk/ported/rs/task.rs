// task, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// task publishes task.
pub fn task() -> String {
	Def {
		kind: "component",
		name: "task",
		helpers: Some(obj! {
			"#HealthProbe" => obj! {
				Doc("exec?") => "+usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.",
				"exec?" => obj! {
					Doc("command") => "+usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.",
					"command" => cue("[...string]"),
				},
				Doc("httpGet?") => "+usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.",
				"httpGet?" => obj! {
					Doc("path") => "+usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.",
					"path" => cue("string"),
					Doc("port") => "+usage=The TCP socket within the container to which the HTTP GET request should be directed.",
					"port" => cue("int"),
					"httpHeaders?" => cue(r#"[...{
	name:  string
	value: string
}]"#),
				},
				Doc("tcpSocket?") => "+usage=Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute.",
				"tcpSocket?" => obj! {
					Doc("port") => "+usage=The TCP socket within the container that should be probed to assess container health.",
					"port" => cue("int"),
				},
				Doc("initialDelaySeconds") => "+usage=Number of seconds after the container is started before the first probe is initiated.",
				"initialDelaySeconds" => cue("*0 | int"),
				Doc("periodSeconds") => "+usage=How often, in seconds, to execute the probe.",
				"periodSeconds" => cue("*10 | int"),
				Doc("timeoutSeconds") => "+usage=Number of seconds after which the probe times out.",
				"timeoutSeconds" => cue("*1 | int"),
				Doc("successThreshold") => "+usage=Minimum consecutive successes for the probe to be considered successful after having failed.",
				"successThreshold" => cue("*1 | int"),
				Doc("failureThreshold") => "+usage=Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe).",
				"failureThreshold" => cue("*3 | int"),
			},
		}),
		spec: obj! {
			"description" => "Describes jobs that run code or a script to completion.",
			"params" => decl(obj! {
				"labels" => t::cue(r#"{
	[string]: string
}"#).describe("Specify the labels in the workload").optional(),
				"annotations" => t::cue(r#"{
	[string]: string
}"#).describe("Specify the annotations in the workload").optional(),
				"count" => t::int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
				"image" => t::string().describe("Which image would you like to use for your service").short("i"),
				"imagePullPolicy" => t::one_of(&["Always", "Never", "IfNotPresent"]).describe("Specify image pull policy for your service").optional(),
				"imagePullSecrets" => t::list(t::string()).describe("Specify image pull secrets for your service").optional(),
				"restart" => t::string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
				"cmd" => t::list(t::string()).describe("Commands to run in the container").optional(),
				"env" => t::cue(r#"[...{
	// +usage=Environment variable name
	name: string
	// +usage=The value of the environment variable
	value?: string
	// +usage=Specifies a source the value of this var should come from
	valueFrom?: {
		// +usage=Selects a key of a secret in the pod's namespace
		secretKeyRef?: {
			// +usage=The name of the secret in the pod's namespace to select from
			name: string
			// +usage=The key of the secret to select from. Must be a valid secret key
			key: string
		}
		// +usage=Selects a key of a config map in the pod's namespace
		configMapKeyRef?: {
			// +usage=The name of the config map in the pod's namespace to select from
			name: string
			// +usage=The key of the config map to select from. Must be a valid secret key
			key: string
		}
	}
}]"#).describe("Define arguments by using environment variables").optional(),
				"cpu" => t::string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
				"memory" => t::string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
				"volumes" => t::cue(r#"[...{
	name:      string
	mountPath: string
	// +usage=Specify volume type, options: "pvc","configMap","secret","emptyDir", default to emptyDir
	type: *"emptyDir" | "pvc" | "configMap" | "secret"
	if type == "pvc" {
		claimName: string
	}
	if type == "configMap" {
		defaultMode: *420 | int
		cmName:      string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}
	if type == "secret" {
		defaultMode: *420 | int
		secretName:  string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}
	if type == "emptyDir" {
		medium: *"" | "Memory"
	}
}]"#).describe("Declare volumes and volumeMounts").optional(),
				"livenessProbe" => t::cue("#HealthProbe").describe("Instructions for assessing whether the container is alive.").optional(),
				"readinessProbe" => t::cue("#HealthProbe").describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
			}),
			// Healthy once every parallel pod has succeeded.
			"status" => obj! {
				Let("st") => ctx().get("output").get("status"),
				Let("active") => cue("[if st.active != _|_ {st.active}, 0][0]"),
				Let("failed") => cue("[if st.failed != _|_ {st.failed}, 0][0]"),
				Let("succeeded") => cue("[if st.succeeded != _|_ {st.succeeded}, 0][0]"),
				"healthy" => eq(cue("succeeded"), ctx().get("output").get("spec").get("parallelism")),
				"message" => cue("\"Active/Failed/Succeeded:\\(active)/\\(failed)/\\(succeeded)\""),
			},
			"workload" => obj! {
				"definition" => obj! {
					"apiVersion" => "batch/v1",
					"kind" => "Job",
				},
				"type" => "jobs.batch",
				"resource" => obj! {
					"apiVersion" => "batch/v1",
					"kind" => "Job",
					"metadata" => obj! {
						"name" => cue("\"\\(context.appName)-\\(context.name)\""),
					},
					"spec" => obj! {
						"parallelism" => p("count"),
						"completions" => p("count"),
						"template" => obj! {
							"metadata" => obj! {
								"labels" => cue(r#"{
	if params.labels.value != _|_ {
		params.labels.value
	}
	"app.oam.dev/name":      context.appName
	"app.oam.dev/component": context.name
}"#),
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
												each(For("v", p("volumes")), obj! {
													"mountPath" => cue("v.mountPath"),
													"name" => cue("v.name"),
												}),
											],
										},
									},
								],
								If(p("volumes").is_set()) => obj! {
									"volumes" => arr![
										each(For("v", p("volumes")), obj! {
											"name" => cue("v.name"),
											If(eq(cue("v.type"), "pvc")) => obj! {
												"persistentVolumeClaim" => obj! {
													"claimName" => cue("v.claimName"),
												},
											},
											If(eq(cue("v.type"), "configMap")) => obj! {
												"configMap" => obj! {
													"defaultMode" => cue("v.defaultMode"),
													"name" => cue("v.cmName"),
													If(cue("v.items").is_set()) => obj! {
														"items" => cue("v.items"),
													},
												},
											},
											If(eq(cue("v.type"), "secret")) => obj! {
												"secret" => obj! {
													"defaultMode" => cue("v.defaultMode"),
													"secretName" => cue("v.secretName"),
													If(cue("v.items").is_set()) => obj! {
														"items" => cue("v.items"),
													},
												},
											},
											If(eq(cue("v.type"), "emptyDir")) => obj! {
												"emptyDir" => obj! {
													"medium" => cue("v.medium"),
												},
											},
										}),
									],
								},
								If(p("imagePullSecrets").is_set()) => obj! {
									"imagePullSecrets" => arr![
										each(For("v", p("imagePullSecrets")), obj! {
											"name" => cue("v"),
										}),
									],
								},
							},
						},
					},
				},
			},
		},
		..Default::default()
	}
	.publish()
}
