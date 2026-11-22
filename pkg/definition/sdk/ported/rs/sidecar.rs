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
	let v = local("v");
	TraitDefinition {
		name: "sidecar",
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
			secretKeyRef => obj! {
				Doc("name") => usage("The name of the secret in the pod's namespace to select from"),
				"name" => string_type(),
				Doc("key") => usage("The key of the secret to select from. Must be a valid secret key"),
				"key" => string_type(),
			},
			configMapKeyRef => obj! {
				Doc("name") => usage("The name of the config map in the pod's namespace to select from"),
				"name" => string_type(),
				Doc("key") => usage("The key of the config map to select from. Must be a valid secret key"),
				"key" => string_type(),
			},
			// One environment variable; open, so a trait can add sources of its own.
			Let("EnvVar") => obj! {
				Doc("name") => usage("Environment variable name"),
				"name" => string_type(),
				Doc(optional("value")) => usage("The value of the environment variable"),
				optional("value") => string_type(),
				Doc(optional("valueFrom")) => usage("Specifies a source the value of this var should come from"),
				optional("valueFrom") => obj! {
					Doc(optional("secretKeyRef")) => usage("Selects a key of a secret in the pod's namespace"),
					optional("secretKeyRef") => secretKeyRef.clone(),
					Doc(optional("configMapKeyRef")) => usage("Selects a key of a config map in the pod's namespace"),
					optional("configMapKeyRef") => configMapKeyRef.clone(),
				},
			},
			// A trait adding a container of its own to the pod, called a #kind container.
			Let("AddsContainer") => all!(podTrait.clone(), obj! {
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
		with: vec![addsContainer.clone().into_value()],
		more: obj! {
			kind => "sidecar",
			container => obj! {
				If(p("volumes").is_set()) => obj! {
					"volumeMounts" => arr![
						each(For("v", p("volumes")), obj! {
							"mountPath" => v.get("path"),
							"name" => v.get("name"),
						}),
					],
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
				Doc(optional("fieldRef")) => usage("Specify the field reference for env"),
				optional("fieldRef") => obj! {
					Doc("fieldPath") => usage("Specify the field path for env"),
					"fieldPath" => string_type(),
				},
			},
		})).describe("Specify the env in the sidecar").optional(),
			"volumes" => param_of(list_type(obj! {
			"name" => string_type(),
			"path" => string_type(),
		})).describe("Specify the shared volume path").optional(),
			"livenessProbe" => param_of(healthProbe.clone()).describe("Instructions for assessing whether the container is alive.").optional(),
			"readinessProbe" => param_of(healthProbe.clone()).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
			"ports" => param_of(list_type(obj! {
			Doc("containerPort") => usage("The port that the container exposes"),
			"containerPort" => int_type().above(0).max(65535),
			Doc("protocol") => usage("The protocol for the port"),
			"protocol" => one_of!("UDP", "SCTP").default("TCP"),
			Doc(optional("name")) => usage("The name for the port"),
			optional("name") => string_type(),
			Doc(optional("hostPort")) => usage("The host port to map to the container port"),
			optional("hostPort") => int_type().above(0).max(65535),
		})).describe("Specify the ports of the sidecar container").optional(),
		}).into(),
		patch: obj! {
			Doc("spec") => patch_key("name"),
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"containers" => arr![
							container.clone(),
						],
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
