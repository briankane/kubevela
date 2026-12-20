// sidecar, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// sidecar publishes sidecar.
pub fn sidecar() -> String {
	let configMapKeyRef = def("ConfigMapKeyRef");
	let healthProbe = def("HealthProbe");
	let secretKeyRef = def("SecretKeyRef");
	let container = def("container");
	let kind = def("kind");
	let addsContainer = local("AddsContainer");
	let envVar = local("EnvVar");
	let podTrait = local("PodTrait");
	TraitDefinition {
		name: "sidecar",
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
			secretKeyRef => obj! {
				"name" => marked(string_type()).usage("The name of the secret in the pod's namespace to select from"),
				"key" => marked(string_type()).usage("The key of the secret to select from. Must be a valid secret key"),
			},
			configMapKeyRef => obj! {
				"name" => marked(string_type()).usage("The name of the config map in the pod's namespace to select from"),
				"key" => marked(string_type()).usage("The key of the config map to select from. Must be a valid secret key"),
			},
			// One environment variable; open, so a trait can add sources of its own.
			Let("EnvVar") => obj! {
				"name" => marked(string_type()).usage("Environment variable name"),
				optional("value") => marked(string_type()).usage("The value of the environment variable"),
				optional("valueFrom") => marked(obj! {
					optional("secretKeyRef") => marked(secretKeyRef.clone()).usage("Selects a key of a secret in the pod's namespace"),
					optional("configMapKeyRef") => marked(configMapKeyRef.clone()).usage("Selects a key of a config map in the pod's namespace"),
				}).usage("Specifies a source the value of this var should come from"),
			},
			// A trait adding a container of its own to the pod, called a #kind container.
			Let("AddsContainer") => podTrait.clone().with(obj! {
				kind => string_type(),
				"params" => obj! {
					"name" => obj! {
						"type" => string_type(),
						"required" => true,
						"description" => fmt!("Specify the name of {} container", kind.clone()),
					},
					"image" => obj! {
						"type" => string_type(),
						"required" => true,
						"description" => fmt!("Specify the image of {} container", kind.clone()),
					},
					"cmd" => obj! {
						"type" => list_type(string_type()),
					},
					"args" => obj! {
						"type" => list_type(string_type()),
					},
					"env" => obj! {
						"type" => list_type(envVar.clone()),
					},
				},
				// #container is the fields of the added container the parameters above set.
				container => obj! {
					"name" => p("name"),
					"image" => p("image"),
					If(p("cmd").is_set()) => obj! {
						"command" => p("cmd"),
					},
					If(p("args").is_set()) => obj! {
						"args" => p("args"),
					},
					If(p("env").is_set()) => obj! {
						"env" => p("env"),
					},
				},
			}),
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
		with: vec![addsContainer.clone().into_value()],
		more: obj! {
			kind => "sidecar",
			container => obj! {
				If(p("volumes").is_set()) => obj! {
					"volumeMounts" => list_for(p("volumes"), |volume| obj! {
							"mountPath" => volume.get("path"),
							"name" => volume.get("name"),
						}),
				},
				If(p("livenessProbe").is_set()) => obj! {
					"livenessProbe" => p("livenessProbe"),
				},
				If(p("readinessProbe").is_set()) => obj! {
					"readinessProbe" => p("readinessProbe"),
				},
				If(p("ports").is_set()) => obj! {
					"ports" => p("ports"),
				},
			},
		},
		description: "Inject a sidecar container to K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"cmd" => obj! {
				"description" => "Specify the commands run in the sidecar",
			},
			"args" => obj! {
				"description" => "Specify the args in the sidecar",
			},
			"env" => param_of(list_type(obj! {
			optional("valueFrom") => obj! {
				optional("fieldRef") => marked(obj! {
					"fieldPath" => marked(string_type()).usage("Specify the field path for env"),
				}).usage("Specify the field reference for env"),
			},
		})).describe("Specify the env in the sidecar").optional(),
			"volumes" => param_of(list_type(obj! {
			"name" => string_type(),
			"path" => string_type(),
		})).describe("Specify the shared volume path").optional(),
			"livenessProbe" => param_of(healthProbe.clone()).describe("Instructions for assessing whether the container is alive.").optional(),
			"readinessProbe" => param_of(healthProbe.clone()).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
			"ports" => param_of(list_type(obj! {
			"containerPort" => marked(int_type().above(0).max(65535)).usage("The port that the container exposes"),
			"protocol" => marked(one_of!("UDP", "SCTP").default("TCP")).usage("The protocol for the port"),
			optional("name") => marked(string_type()).usage("The name for the port"),
			optional("hostPort") => marked(int_type().above(0).max(65535)).usage("The host port to map to the container port"),
		})).describe("Specify the ports of the sidecar container").optional(),
		}).into(),
		patch: obj! {
			"spec" => marked(obj! {
				"template" => obj! {
					"spec" => obj! {
						"containers" => arr![
							container.clone(),
						],
					},
				},
			}).patch_key("name"),
		}.into(),
		..Default::default()
	}
	.publish()
}
