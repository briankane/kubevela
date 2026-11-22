// webservice, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// webservice publishes webservice.
pub fn webservice() -> String {
	ComponentDefinition {
		name: "webservice",
		imports: vec!["strconv", "strings", "vela/k8s"],
		helpers: Some(obj! {
			// _Pod is a workload whose resource carries _pod, the pod template.
			"_Pod" => all!(cue("definition.#Component"), obj! {
				"params" => cue("#PodParams"),
				Let("vm") => p("volumeMounts"),
				Let("mounts") => arr![
					each(Clause("for kind in [\"pvc\", \"configMap\", \"secret\", \"emptyDir\", \"hostPath\"] if vm != _|_ if vm[kind] != _|_ for v in vm[kind]"), obj! {
						"mountPath" => cue("v.mountPath"),
						If(cue("v.subPath").is_set()) => obj! {
							"subPath" => cue("v.subPath"),
						},
						If(cue("v.readOnly").is_set()) => obj! {
							"readOnly" => cue("v.readOnly"),
						},
						If(cue("v.mountPropagation").is_set()) => obj! {
							"mountPropagation" => cue("v.mountPropagation"),
						},
						"name" => cue("v.name"),
					}),
				],
				Let("volumesList") => arr![
					each(Clause("if vm != _|_ if vm.pvc != _|_ for v in vm.pvc"), obj! {
						"name" => cue("v.name"),
						"persistentVolumeClaim" => obj! {
							"claimName" => cue("v.claimName"),
						},
					}),
					each(Clause("if vm != _|_ if vm.configMap != _|_ for v in vm.configMap"), obj! {
						"name" => cue("v.name"),
						"configMap" => obj! {
							"defaultMode" => cue("v.defaultMode"),
							"name" => cue("v.cmName"),
							If(cue("v.items").is_set()) => obj! {
								"items" => cue("v.items"),
							},
						},
					}),
					each(Clause("if vm != _|_ if vm.secret != _|_ for v in vm.secret"), obj! {
						"name" => cue("v.name"),
						"secret" => obj! {
							"defaultMode" => cue("v.defaultMode"),
							"secretName" => cue("v.secretName"),
							If(cue("v.items").is_set()) => obj! {
								"items" => cue("v.items"),
							},
						},
					}),
					each(Clause("if vm != _|_ if vm.emptyDir != _|_ for v in vm.emptyDir"), obj! {
						"name" => cue("v.name"),
						"emptyDir" => obj! {
							"medium" => cue("v.medium"),
						},
					}),
					each(Clause("if vm != _|_ if vm.hostPath != _|_ for v in vm.hostPath"), obj! {
						"name" => cue("v.name"),
						"hostPath" => obj! {
							"path" => cue("v.path"),
						},
					}),
				],
				// The first volume of each name wins.
				Let("podVolumes") => cue(r#"[
	for i, vi in volumesList if len([for j, vj in volumesList if j < i && vj.name == vi.name {vj}]) == 0 {vi},
]"#),
				Let("legacy") => and(p("volumes").is_set(), not(p("volumeMounts").is_set())),
				"_pod" => obj! {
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
											"cpu" => cue("[if params.limit.value.cpu != _|_ {params.limit.value.cpu}, params.cpu.value][0]"),
										},
									},
								},
								If(p("memory").is_set()) => obj! {
									"resources" => obj! {
										"requests" => obj! {
											"memory" => p("memory"),
										},
										"limits" => obj! {
											"memory" => cue("[if params.limit.value.memory != _|_ {params.limit.value.memory}, params.memory.value][0]"),
										},
									},
								},
								If(cue("legacy")) => obj! {
									"volumeMounts" => arr![
										each(For("v", p("volumes")), obj! {
											"mountPath" => cue("v.mountPath"),
											"name" => cue("v.name"),
										}),
									],
								},
								If(p("volumeMounts").is_set()) => obj! {
									"volumeMounts" => cue("mounts"),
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
									"name" => cue("v"),
								}),
							],
						},
						If(cue("legacy")) => obj! {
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
						If(p("volumeMounts").is_set()) => obj! {
							"volumes" => cue("podVolumes"),
						},
					},
				},
			}),
			// _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
			// published as the Service #expose.
			"_Service" => all!(cue("_Pod"), obj! {
				"#kind" => cue("string"),
				"#expose" => cue("string"),
				"params" => cue("#ServiceParams"),
				"workload" => obj! {
					"resource" => obj! {
						"apiVersion" => "apps/v1",
						"kind" => cue("#kind"),
						"spec" => obj! {
							"selector" => obj! {
								"matchLabels" => obj! {
									"app.oam.dev/component" => ctx().get("name"),
								},
							},
							"template" => cue("_pod"),
						},
					},
				},
				"_pod" => obj! {
					"metadata" => obj! {
						"labels" => obj! {
							If(p("addRevisionLabel")) => obj! {
								"app.oam.dev/revision" => ctx().get("revision"),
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
							Doc("hostAliases") => "+patchKey=ip",
							"hostAliases" => p("hostAliases"),
						},
					},
				},
				"_exposed" => cue("[...]"),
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
			"_Routed" => all!(cue("_Service"), obj! {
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
						"type" => cue("\"ClusterIP\" | \"NodePort\" | \"LoadBalancer\""),
						"default" => "ClusterIP",
						"hidden" => true,
						"description" => cue("#\"Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\"\"#"),
					},
					"args" => obj! {
						"type" => cue("[...string]"),
						"description" => "Arguments to the entrypoint",
					},
				},
				Let("portList") => arr![
					each(Clause("if params.ports.value != _|_ for v in params.ports.value"), obj! {
						Let("target") => cue("[if v.containerPort != _|_ {v.containerPort}, v.port][0]"),
						Let("auto") => cue("\"port-\" + strconv.FormatInt(target, 10)"),
						"port" => cue("v.port"),
						"expose" => cue("v.expose"),
						"targetPort" => cue("target"),
						"protocol" => cue("v.protocol"),
						"name" => cue(r#"[
	if v.name != _|_ {v.name},
	if v.protocol != "TCP" {auto + "-" + strings.ToLower(v.protocol)},
	auto,
][0]"#),
						Clause("if v.nodePort != _|_ if params.exposeType.value == \"NodePort\"") => obj! {
							"nodePort" => cue("v.nodePort"),
						},
					}),
				],
				"_pod" => obj! {
					"spec" => obj! {
						"containers" => arr![
							obj! {
								If(p("ports").is_set()) => obj! {
									"ports" => arr![
										each(For("p", cue("portList")), obj! {
											"containerPort" => cue("p.targetPort"),
											"protocol" => cue("p.protocol"),
											"name" => cue("p.name"),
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
				"_exposed" => arr![
					each(Clause("for p in portList if p.expose"), obj! {
						"port" => cue("p.port"),
						"targetPort" => cue("p.targetPort"),
						"name" => cue("p.name"),
						"protocol" => cue("p.protocol"),
						If(cue("p.nodePort").is_set()) => obj! {
							"nodePort" => cue("p.nodePort"),
						},
					}),
				],
			}),
			"#ProbeBase" => obj! {
				Doc("exec?") => "+usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.",
				"exec?" => obj! {
					Doc("command") => "+usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.",
					"command" => cue("[...string]"),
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
			"#HTTPGet" => obj! {
				Doc("path") => "+usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.",
				"path" => cue("string"),
				Doc("port") => "+usage=The TCP socket within the container to which the HTTP GET request should be directed.",
				"port" => cue("int"),
				"httpHeaders?" => cue(r#"[...{
	name:  string
	value: string
}]"#),
			},
			// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
			"#ServiceProbe" => cue(r#"{
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: {
		#HTTPGet
		host?:   string
		scheme?: *"HTTP" | string
	}
}"#),
			"#Env" => cue(r#"[...{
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
			"#Items" => cue(r#"[...{
	key:  string
	path: string
	mode: *511 | int
}]"#),
			"#VolumeMounts" => obj! {
				Doc("pvc?") => "+usage=Mount PVC type volume",
				"pvc?" => cue(r#"[...{
	name:      string
	mountPath: string
	subPath?:  string
	// +usage=The name of the PVC
	claimName: string
}]"#),
				Doc("configMap?") => "+usage=Mount ConfigMap type volume",
				"configMap?" => cue(r#"[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	cmName:      string
	items?:      #Items
}]"#),
				Doc("secret?") => "+usage=Mount Secret type volume",
				"secret?" => cue(r#"[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	secretName:  string
	items?:      #Items
}]"#),
				Doc("emptyDir?") => "+usage=Mount EmptyDir type volume",
				"emptyDir?" => cue(r#"[...{
	name:      string
	mountPath: string
	subPath?:  string
	medium:    *"" | "Memory"
}]"#),
				Doc("hostPath?") => "+usage=Mount HostPath type volume",
				"hostPath?" => cue(r#"[...{
	name:      string
	mountPath: string
	subPath?:  string
	path:      string
}]"#),
			},
			"#LegacyVolumes" => cue(r#"[...{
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
			"#HostAliases" => cue(r#"[...{
	ip: string
	hostnames: [...string]
}]"#),
			// #PodParams are the parameters every workload component shares; the probe and
			// volumeMounts types differ, so each mixin sets them.
			"#PodParams" => all!(cue("definition.#Params"), obj! {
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
					"type" => cue("string"),
					"required" => true,
					"short" => "i",
					"description" => "Which image would you like to use for your service",
				},
				"imagePullPolicy" => obj! {
					"type" => cue("\"Always\" | \"Never\" | \"IfNotPresent\""),
					"description" => "Specify image pull policy for your service",
				},
				"imagePullSecrets" => obj! {
					"type" => cue("[...string]"),
					"description" => "Specify image pull secrets for your service",
				},
				"cmd" => obj! {
					"type" => cue("[...string]"),
					"description" => "Commands to run in the container",
				},
				"env" => obj! {
					"type" => cue("#Env"),
					"description" => "Define arguments by using environment variables",
				},
				"cpu" => obj! {
					"type" => cue("string"),
					"description" => "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)",
				},
				"memory" => obj! {
					"type" => cue("string"),
					"description" => "Specifies the attributes of the memory resource required for the container.",
				},
				"volumes" => obj! {
					"type" => cue("#LegacyVolumes"),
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
			"#ServiceParams" => all!(cue("definition.#Params"), obj! {
				"port" => obj! {
					"type" => cue("int"),
					"hidden" => true,
					"short" => "p",
					"description" => "Deprecated field, please use ports instead",
				},
				"ports" => obj! {
					"description" => "Which ports do you want customer traffic sent to, defaults to 80",
				},
				"addRevisionLabel" => obj! {
					"type" => cue("bool"),
					"default" => false,
					"hidden" => true,
					"description" => "If addRevisionLabel is true, the revision label will be added to the underlying pods",
				},
				"hostAliases" => obj! {
					"type" => cue("#HostAliases"),
					"description" => "Specify the hostAliases to add",
				},
				"livenessProbe" => obj! {
					"type" => cue("#ServiceProbe"),
				},
				"readinessProbe" => obj! {
					"type" => cue("#ServiceProbe"),
				},
			}),
			// #ReplicaHealth is the health of a Deployment or StatefulSet.
			"#ReplicaHealth" => all!(cue("definition.#Status"), obj! {
				Let("out") => ctx().get("output"),
				Let("ready") => cue("[if out.status.readyReplicas != _|_ {out.status.readyReplicas}, 0][0]"),
				Let("updated") => cue("[if out.status.updatedReplicas != _|_ {out.status.updatedReplicas}, 0][0]"),
				Let("replicas") => cue("[if out.status.replicas != _|_ {out.status.replicas}, 0][0]"),
				Let("observed") => cue("[if out.status.observedGeneration != _|_ {out.status.observedGeneration}, 0][0]"),
				Let("disabled") => cue("out.metadata.annotations[\"app.oam.dev/disable-health-check\"]").is_set(),
				If(cue("disabled")) => obj! {
					"healthy" => true,
				},
				If(not(cue("disabled"))) => obj! {
					"healthy" => and(and(and(eq(cue("out.spec.replicas"), cue("ready")), eq(cue("out.spec.replicas"), cue("updated"))), eq(cue("out.spec.replicas"), cue("replicas"))), cue("(observed >= out.metadata.generation)")),
				},
				"message" => cue("\"Ready:\\(ready)/\\(out.spec.replicas)\""),
			}),
		}.into_value()),
		with: vec![cue("_Routed").into_value()],
		more: obj! {
			"#kind" => "Deployment",
			"#expose" => "webserviceExpose",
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
		status: cue("#ReplicaHealth").into(),
		..Default::default()
	}
	.publish()
}
