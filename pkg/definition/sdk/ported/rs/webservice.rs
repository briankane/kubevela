// webservice, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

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
	let service = hidden("Service");
	let exposed = hidden("exposed");
	let pod_ = hidden("pod");
	let disabled = local("disabled");
	let legacy = local("legacy");
	let mounts = local("mounts");
	let out = local("out");
	let p_ = local("p");
	let podVolumes = local("podVolumes");
	let portList = local("portList");
	let ready = local("ready");
	let replicas = local("replicas");
	let target = local("target");
	let updated = local("updated");
	let v = local("v");
	ComponentDefinition {
		name: "webservice",
		imports: vec!["strconv", "strings", "vela/k8s"],
		helpers: Some(obj! {
			// _Pod is a workload whose resource carries _pod, the pod template.
			pod => all!(component_schema(), obj! {
				"params" => podParams.clone(),
				Let("vm") => p("volumeMounts"),
				Let("mounts") => arr![
					each(Clause("for kind in [\"pvc\", \"configMap\", \"secret\", \"emptyDir\", \"hostPath\"] if vm != _|_ if vm[kind] != _|_ for v in vm[kind]"), obj! {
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
					each(Clause("if vm != _|_ if vm.pvc != _|_ for v in vm.pvc"), obj! {
						"name" => v.get("name"),
						"persistentVolumeClaim" => obj! {
							"claimName" => v.get("claimName"),
						},
					}),
					each(Clause("if vm != _|_ if vm.configMap != _|_ for v in vm.configMap"), obj! {
						"name" => v.get("name"),
						"configMap" => obj! {
							"defaultMode" => v.get("defaultMode"),
							"name" => v.get("cmName"),
							If(v.get("items").is_set()) => obj! {
								"items" => v.get("items"),
							},
						},
					}),
					each(Clause("if vm != _|_ if vm.secret != _|_ for v in vm.secret"), obj! {
						"name" => v.get("name"),
						"secret" => obj! {
							"defaultMode" => v.get("defaultMode"),
							"secretName" => v.get("secretName"),
							If(v.get("items").is_set()) => obj! {
								"items" => v.get("items"),
							},
						},
					}),
					each(Clause("if vm != _|_ if vm.emptyDir != _|_ for v in vm.emptyDir"), obj! {
						"name" => v.get("name"),
						"emptyDir" => obj! {
							"medium" => v.get("medium"),
						},
					}),
					each(Clause("if vm != _|_ if vm.hostPath != _|_ for v in vm.hostPath"), obj! {
						"name" => v.get("name"),
						"hostPath" => obj! {
							"path" => v.get("path"),
						},
					}),
				],
				// The first volume of each name wins.
				Let("podVolumes") => cue(r#"[
	for i, vi in volumesList if len([for j, vj in volumesList if j < i && vj.name == vi.name {vj}]) == 0 {vi},
]"#),
				Let("legacy") => and(p("volumes").is_set(), not(p("volumeMounts").is_set())),
				pod_ => obj! {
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
			service => all!(pod.clone(), obj! {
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
								Clause("if params.port.value != _|_ if params.ports.value == _|_") => obj! {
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
				exposed => cue("[...]"),
				"outputs" => cue(r#"{
	(#expose): {
		when: len(_exposed) != 0
		resource: k8s.#Service & {
			apiVersion: "v1"
			kind:       "Service"
			metadata: name: context.name
			spec: {
				selector: "app.oam.dev/component": context.name
				ports: _exposed
				type:  params.exposeType.value
			}
		}
	}
}"#),
			}),
			// _Routed is a _Service whose ports may target another container port and pin a node port.
			routed => all!(service.clone(), obj! {
				"params" => obj! {
					"ports" => obj! {
						"type" => cue(r#"[...{
	// +usage=Number of port to expose on the pod's IP address
	port: int
	// +usage=Number of container port to connect to, defaults to port
	containerPort?: int
	// +usage=Name of the port
	name?: string
	// +usage=Protocol for port. Must be UDP, TCP, or SCTP
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=Specify if the port should be exposed
	expose: *false | bool
	// +usage=exposed node port. Only Valid when exposeType is NodePort
	nodePort?: int
}]"#),
					},
					"exposeType" => obj! {
						"type" => enum_type!("ClusterIP", "NodePort", "LoadBalancer"),
						"default" => "ClusterIP",
						"hidden" => true,
						"description" => cue("#\"Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\"\"#"),
					},
					"args" => obj! {
						"type" => list_type(string_type()),
						"description" => "Arguments to the entrypoint",
					},
				},
				Let("portList") => arr![
					each(Clause("if params.ports.value != _|_ for v in params.ports.value"), obj! {
						Let("target") => or_else(v.get("containerPort"), v.get("port")),
						Let("auto") => cue("\"port-\" + strconv.FormatInt(target, 10)"),
						"port" => v.get("port"),
						"expose" => v.get("expose"),
						"targetPort" => target.clone(),
						"protocol" => v.get("protocol"),
						"name" => cue(r#"[
	if v.name != _|_ {v.name},
	if v.protocol != "TCP" {auto + "-" + strings.ToLower(v.protocol)},
	auto,
][0]"#),
						Clause("if v.nodePort != _|_ if params.exposeType.value == \"NodePort\"") => obj! {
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
					each(Clause("for p in portList if p.expose"), obj! {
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
				optional("httpHeaders") => cue(r#"[...{
	name:  string
	value: string
}]"#),
			},
			// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
			serviceProbe => cue(r#"{
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: {
		#HTTPGet
		host?:   string
		scheme?: *"HTTP" | string
	}
}"#),
			env => cue(r#"[...{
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
}]"#),
			items => cue(r#"[...{
	key:  string
	path: string
	mode: *511 | int
}]"#),
			volumeMounts => obj! {
				Doc(optional("pvc")) => usage("Mount PVC type volume"),
				optional("pvc") => cue(r#"[...{
	name:      string
	mountPath: string
	subPath?:  string
	// +usage=The name of the PVC
	claimName: string
}]"#),
				Doc(optional("configMap")) => usage("Mount ConfigMap type volume"),
				optional("configMap") => cue(r#"[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	cmName:      string
	items?:      #Items
}]"#),
				Doc(optional("secret")) => usage("Mount Secret type volume"),
				optional("secret") => cue(r#"[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	secretName:  string
	items?:      #Items
}]"#),
				Doc(optional("emptyDir")) => usage("Mount EmptyDir type volume"),
				optional("emptyDir") => cue(r#"[...{
	name:      string
	mountPath: string
	subPath?:  string
	medium:    *"" | "Memory"
}]"#),
				Doc(optional("hostPath")) => usage("Mount HostPath type volume"),
				optional("hostPath") => cue(r#"[...{
	name:      string
	mountPath: string
	subPath?:  string
	path:      string
}]"#),
			},
			legacyVolumes => cue(r#"[...{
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
		items?:      #Items
	}
	if type == "secret" {
		defaultMode: *420 | int
		secretName:  string
		items?:      #Items
	}
	if type == "emptyDir" {
		medium: *"" | "Memory"
	}
}]"#),
			hostAliases => cue(r#"[...{
	ip: string
	hostnames: [...string]
}]"#),
			// #PodParams are the parameters every workload component shares; the probe and
			// volumeMounts types differ, so each mixin sets them.
			podParams => all!(params_schema(), obj! {
				"labels" => obj! {
					"type" => cue(r#"{
	[string]: string
}"#),
					"description" => "Specify the labels in the workload",
				},
				"annotations" => obj! {
					"type" => cue(r#"{
	[string]: string
}"#),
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
				Let("disabled") => out.get("metadata").get("annotations").get("app.oam.dev/disable-health-check").is_set(),
				If(disabled.clone()) => obj! {
					"healthy" => true,
				},
				If(not(disabled.clone())) => obj! {
					"healthy" => and(and(and(eq(out.get("spec").get("replicas"), ready.clone()), eq(out.get("spec").get("replicas"), updated.clone())), eq(out.get("spec").get("replicas"), replicas.clone())), cue("(observed >= out.metadata.generation)")),
				},
				"message" => cue("\"Ready:\\(ready)/\\(out.spec.replicas)\""),
			}),
		}.into_value()),
		with: vec![routed.clone().into_value()],
		more: obj! {
			kind => "Deployment",
			expose => "webserviceExpose",
		},
		// The resource is a Deployment, checked field by field.
		workload: obj! {
			"resource" => cue("k8s.#Deployment"),
			"type" => "deployments.apps",
		}.into(),
		description: "Describes long-running, scalable, containerized services that have a stable network endpoint to receive external network traffic from customers.".into(),
		params: decl(obj! {
			"volumeMounts" => t::cue("#VolumeMounts").optional(),
			"limit" => t::cue(r#"{
	cpu?:    string
	memory?: string
}"#).optional(),
		}).into(),
		status: replicaHealth.clone().into(),
		..Default::default()
	}
	.publish()
}
