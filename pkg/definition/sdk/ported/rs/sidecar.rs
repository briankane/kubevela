// sidecar, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// sidecar publishes sidecar.
pub fn sidecar() -> String {
	TraitDefinition {
		name: "sidecar",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => all!(cue("definition.#Trait"), obj! {
				"podDisruptive" => true,
				"appliesTo" => cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
			}),
			"#SecretKeyRef" => obj! {
				Doc("name") => "+usage=The name of the secret in the pod's namespace to select from",
				"name" => cue("string"),
				Doc("key") => "+usage=The key of the secret to select from. Must be a valid secret key",
				"key" => cue("string"),
			},
			"#ConfigMapKeyRef" => obj! {
				Doc("name") => "+usage=The name of the config map in the pod's namespace to select from",
				"name" => cue("string"),
				Doc("key") => "+usage=The key of the config map to select from. Must be a valid secret key",
				"key" => cue("string"),
			},
			// One environment variable; open, so a trait can add sources of its own.
			Let("EnvVar") => obj! {
				Doc("name") => "+usage=Environment variable name",
				"name" => cue("string"),
				Doc("value?") => "+usage=The value of the environment variable",
				"value?" => cue("string"),
				Doc("valueFrom?") => "+usage=Specifies a source the value of this var should come from",
				"valueFrom?" => obj! {
					Doc("secretKeyRef?") => "+usage=Selects a key of a secret in the pod's namespace",
					"secretKeyRef?" => cue("#SecretKeyRef"),
					Doc("configMapKeyRef?") => "+usage=Selects a key of a config map in the pod's namespace",
					"configMapKeyRef?" => cue("#ConfigMapKeyRef"),
				},
			},
			// A trait adding a container of its own to the pod, called a #kind container.
			Let("AddsContainer") => all!(cue("PodTrait"), obj! {
				"#kind" => cue("string"),
				"params" => obj! {
					"name" => obj! {
						"type" => cue("string"),
						"required" => true,
						"description" => cue("\"Specify the name of \\(#kind) container\""),
					},
					"image" => obj! {
						"type" => cue("string"),
						"required" => true,
						"description" => cue("\"Specify the image of \\(#kind) container\""),
					},
					"cmd" => obj! {
						"type" => cue("[...string]"),
					},
					"args" => obj! {
						"type" => cue("[...string]"),
					},
					"env" => obj! {
						"type" => cue("[...EnvVar]"),
					},
				},
				// #container is the fields of the added container the parameters above set.
				"#container" => obj! {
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
		}.into_value()),
		with: vec![cue("AddsContainer").into_value()],
		more: obj! {
			"#kind" => "sidecar",
			"#container" => obj! {
				If(p("volumes").is_set()) => obj! {
					"volumeMounts" => arr![
						each(For("v", p("volumes")), obj! {
							"mountPath" => cue("v.path"),
							"name" => cue("v.name"),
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
			"cmd" => raw_param(r#"{
	description: "Specify the commands run in the sidecar"
}"#),
			"args" => raw_param(r#"{
	description: "Specify the args in the sidecar"
}"#),
			"env" => t::cue(r#"[...{
	valueFrom?: {
		// +usage=Specify the field reference for env
		fieldRef?: {
			// +usage=Specify the field path for env
			fieldPath: string
		}
	}
}]"#).describe("Specify the env in the sidecar").optional(),
			"volumes" => t::cue(r#"[...{
	name: string
	path: string
}]"#).describe("Specify the shared volume path").optional(),
			"livenessProbe" => t::cue("#HealthProbe").describe("Instructions for assessing whether the container is alive.").optional(),
			"readinessProbe" => t::cue("#HealthProbe").describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
			"ports" => t::cue(r#"[...{
	// +usage=The port that the container exposes
	containerPort: int & >0 & <=65535
	// +usage=The protocol for the port
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=The name for the port
	name?: string
	// +usage=The host port to map to the container port
	hostPort?: int & >0 & <=65535
}]"#).describe("Specify the ports of the sidecar container").optional(),
		}).into(),
		patch: obj! {
			Doc("spec") => "+patchKey=name",
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"containers" => arr![
							cue("#container"),
						],
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
