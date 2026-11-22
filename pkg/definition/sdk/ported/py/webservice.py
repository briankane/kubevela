"""webservice, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_component

p = param_refs()
ctx = context()

print(define_component(
	"webservice",
	imports=["strconv", "strings", "vela/k8s"],
	helpers={
		# _Pod is a workload whose resource carries _pod, the pod template.
		"_Pod": all_of(cue("definition.#Component"), {
			"params": cue("#PodParams"),
			Let("vm"): p.volumeMounts,
			Let("mounts"): [
				each(Clause("for kind in [\"pvc\", \"configMap\", \"secret\", \"emptyDir\", \"hostPath\"] if vm != _|_ if vm[kind] != _|_ for v in vm[kind]"), {
					"mountPath": cue("v.mountPath"),
					If(cue("v.subPath").is_set()): {
						"subPath": cue("v.subPath"),
					},
					If(cue("v.readOnly").is_set()): {
						"readOnly": cue("v.readOnly"),
					},
					If(cue("v.mountPropagation").is_set()): {
						"mountPropagation": cue("v.mountPropagation"),
					},
					"name": cue("v.name"),
				}),
			],
			Let("volumesList"): [
				each(Clause("if vm != _|_ if vm.pvc != _|_ for v in vm.pvc"), {
					"name": cue("v.name"),
					"persistentVolumeClaim": {
						"claimName": cue("v.claimName"),
					},
				}),
				each(Clause("if vm != _|_ if vm.configMap != _|_ for v in vm.configMap"), {
					"name": cue("v.name"),
					"configMap": {
						"defaultMode": cue("v.defaultMode"),
						"name": cue("v.cmName"),
						If(cue("v.items").is_set()): {
							"items": cue("v.items"),
						},
					},
				}),
				each(Clause("if vm != _|_ if vm.secret != _|_ for v in vm.secret"), {
					"name": cue("v.name"),
					"secret": {
						"defaultMode": cue("v.defaultMode"),
						"secretName": cue("v.secretName"),
						If(cue("v.items").is_set()): {
							"items": cue("v.items"),
						},
					},
				}),
				each(Clause("if vm != _|_ if vm.emptyDir != _|_ for v in vm.emptyDir"), {
					"name": cue("v.name"),
					"emptyDir": {
						"medium": cue("v.medium"),
					},
				}),
				each(Clause("if vm != _|_ if vm.hostPath != _|_ for v in vm.hostPath"), {
					"name": cue("v.name"),
					"hostPath": {
						"path": cue("v.path"),
					},
				}),
			],
			# The first volume of each name wins.
			Let("podVolumes"): cue(r'''[
	for i, vi in volumesList if len([for j, vj in volumesList if j < i && vj.name == vi.name {vj}]) == 0 {vi},
]'''),
			Let("legacy"): and_(p.volumes.is_set(), not_(p.volumeMounts.is_set())),
			"_pod": {
				"metadata": {
					"labels": cue(r'''{
	if params.labels.value != _|_ {
		params.labels.value
	}
	"app.oam.dev/name":      context.appName
	"app.oam.dev/component": context.name
}'''),
					If(p.annotations.is_set()): {
						"annotations": p.annotations,
					},
				},
				"spec": {
					"containers": [
						{
							"name": ctx.name,
							"image": p.image,
							If(p.imagePullPolicy.is_set()): {
								"imagePullPolicy": p.imagePullPolicy,
							},
							If(p.cmd.is_set()): {
								"command": p.cmd,
							},
							If(p.env.is_set()): {
								"env": p.env,
							},
							If(p.cpu.is_set()): {
								"resources": {
									"requests": {
										"cpu": p.cpu,
									},
									"limits": {
										"cpu": cue("[if params.limit.value.cpu != _|_ {params.limit.value.cpu}, params.cpu.value][0]"),
									},
								},
							},
							If(p.memory.is_set()): {
								"resources": {
									"requests": {
										"memory": p.memory,
									},
									"limits": {
										"memory": cue("[if params.limit.value.memory != _|_ {params.limit.value.memory}, params.memory.value][0]"),
									},
								},
							},
							If(cue("legacy")): {
								"volumeMounts": [
									each(For("v", p.volumes), {
										"mountPath": cue("v.mountPath"),
										"name": cue("v.name"),
									}),
								],
							},
							If(p.volumeMounts.is_set()): {
								"volumeMounts": cue("mounts"),
							},
							If(p.livenessProbe.is_set()): {
								"livenessProbe": p.livenessProbe,
							},
							If(p.readinessProbe.is_set()): {
								"readinessProbe": p.readinessProbe,
							},
						},
					],
					If(p.imagePullSecrets.is_set()): {
						"imagePullSecrets": [
							each(For("v", p.imagePullSecrets), {
								"name": cue("v"),
							}),
						],
					},
					If(cue("legacy")): {
						"volumes": [
							each(For("v", p.volumes), {
								"name": cue("v.name"),
								If(eq(cue("v.type"), "pvc")): {
									"persistentVolumeClaim": {
										"claimName": cue("v.claimName"),
									},
								},
								If(eq(cue("v.type"), "configMap")): {
									"configMap": {
										"defaultMode": cue("v.defaultMode"),
										"name": cue("v.cmName"),
										If(cue("v.items").is_set()): {
											"items": cue("v.items"),
										},
									},
								},
								If(eq(cue("v.type"), "secret")): {
									"secret": {
										"defaultMode": cue("v.defaultMode"),
										"secretName": cue("v.secretName"),
										If(cue("v.items").is_set()): {
											"items": cue("v.items"),
										},
									},
								},
								If(eq(cue("v.type"), "emptyDir")): {
									"emptyDir": {
										"medium": cue("v.medium"),
									},
								},
							}),
						],
					},
					If(p.volumeMounts.is_set()): {
						"volumes": cue("podVolumes"),
					},
				},
			},
		}),
		# _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
		# published as the Service #expose.
		"_Service": all_of(cue("_Pod"), {
			"#kind": cue("string"),
			"#expose": cue("string"),
			"params": cue("#ServiceParams"),
			"workload": {
				"resource": {
					"apiVersion": "apps/v1",
					"kind": cue("#kind"),
					"spec": {
						"selector": {
							"matchLabels": {
								"app.oam.dev/component": ctx.name,
							},
						},
						"template": cue("_pod"),
					},
				},
			},
			"_pod": {
				"metadata": {
					"labels": {
						If(p.addRevisionLabel): {
							"app.oam.dev/revision": ctx.revision,
						},
					},
				},
				"spec": {
					"containers": [
						{
							Clause("if params.port.value != _|_ if params.ports.value == _|_"): {
								"ports": [
									{
										"containerPort": p.port,
									},
								],
							},
						},
					],
					If(p.hostAliases.is_set()): {
						Doc("hostAliases"): "+patchKey=ip",
						"hostAliases": p.hostAliases,
					},
				},
			},
			"_exposed": cue("[...]"),
			"outputs": cue(r'''{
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
}'''),
		}),
		# _Routed is a _Service whose ports may target another container port and pin a node port.
		"_Routed": all_of(cue("_Service"), {
			"params": {
				"ports": {
					"type": cue(r'''[...{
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
}]'''),
				},
				"exposeType": {
					"type": cue("\"ClusterIP\" | \"NodePort\" | \"LoadBalancer\""),
					"default": "ClusterIP",
					"hidden": True,
					"description": cue("#\"Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\"\"#"),
				},
				"args": {
					"type": cue("[...string]"),
					"description": "Arguments to the entrypoint",
				},
			},
			Let("portList"): [
				each(Clause("if params.ports.value != _|_ for v in params.ports.value"), {
					Let("target"): cue("[if v.containerPort != _|_ {v.containerPort}, v.port][0]"),
					Let("auto"): cue("\"port-\" + strconv.FormatInt(target, 10)"),
					"port": cue("v.port"),
					"expose": cue("v.expose"),
					"targetPort": cue("target"),
					"protocol": cue("v.protocol"),
					"name": cue(r'''[
	if v.name != _|_ {v.name},
	if v.protocol != "TCP" {auto + "-" + strings.ToLower(v.protocol)},
	auto,
][0]'''),
					Clause("if v.nodePort != _|_ if params.exposeType.value == \"NodePort\""): {
						"nodePort": cue("v.nodePort"),
					},
				}),
			],
			"_pod": {
				"spec": {
					"containers": [
						{
							If(p.ports.is_set()): {
								"ports": [
									each(For("p", cue("portList")), {
										"containerPort": cue("p.targetPort"),
										"protocol": cue("p.protocol"),
										"name": cue("p.name"),
									}),
								],
							},
							If(p.args.is_set()): {
								"args": p.args,
							},
						},
					],
				},
			},
			"_exposed": [
				each(Clause("for p in portList if p.expose"), {
					"port": cue("p.port"),
					"targetPort": cue("p.targetPort"),
					"name": cue("p.name"),
					"protocol": cue("p.protocol"),
					If(cue("p.nodePort").is_set()): {
						"nodePort": cue("p.nodePort"),
					},
				}),
			],
		}),
		"#ProbeBase": {
			Doc("exec?"): "+usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.",
			"exec?": {
				Doc("command"): "+usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.",
				"command": cue("[...string]"),
			},
			Doc("tcpSocket?"): "+usage=Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute.",
			"tcpSocket?": {
				Doc("port"): "+usage=The TCP socket within the container that should be probed to assess container health.",
				"port": cue("int"),
			},
			Doc("initialDelaySeconds"): "+usage=Number of seconds after the container is started before the first probe is initiated.",
			"initialDelaySeconds": cue("*0 | int"),
			Doc("periodSeconds"): "+usage=How often, in seconds, to execute the probe.",
			"periodSeconds": cue("*10 | int"),
			Doc("timeoutSeconds"): "+usage=Number of seconds after which the probe times out.",
			"timeoutSeconds": cue("*1 | int"),
			Doc("successThreshold"): "+usage=Minimum consecutive successes for the probe to be considered successful after having failed.",
			"successThreshold": cue("*1 | int"),
			Doc("failureThreshold"): "+usage=Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe).",
			"failureThreshold": cue("*3 | int"),
		},
		"#HTTPGet": {
			Doc("path"): "+usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.",
			"path": cue("string"),
			Doc("port"): "+usage=The TCP socket within the container to which the HTTP GET request should be directed.",
			"port": cue("int"),
			"httpHeaders?": cue(r'''[...{
	name:  string
	value: string
}]'''),
		},
		# #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
		"#ServiceProbe": cue(r'''{
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: {
		#HTTPGet
		host?:   string
		scheme?: *"HTTP" | string
	}
}'''),
		"#Env": cue(r'''[...{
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
}]'''),
		"#Items": cue(r'''[...{
	key:  string
	path: string
	mode: *511 | int
}]'''),
		"#VolumeMounts": {
			Doc("pvc?"): "+usage=Mount PVC type volume",
			"pvc?": cue(r'''[...{
	name:      string
	mountPath: string
	subPath?:  string
	// +usage=The name of the PVC
	claimName: string
}]'''),
			Doc("configMap?"): "+usage=Mount ConfigMap type volume",
			"configMap?": cue(r'''[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	cmName:      string
	items?:      #Items
}]'''),
			Doc("secret?"): "+usage=Mount Secret type volume",
			"secret?": cue(r'''[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	secretName:  string
	items?:      #Items
}]'''),
			Doc("emptyDir?"): "+usage=Mount EmptyDir type volume",
			"emptyDir?": cue(r'''[...{
	name:      string
	mountPath: string
	subPath?:  string
	medium:    *"" | "Memory"
}]'''),
			Doc("hostPath?"): "+usage=Mount HostPath type volume",
			"hostPath?": cue(r'''[...{
	name:      string
	mountPath: string
	subPath?:  string
	path:      string
}]'''),
		},
		"#LegacyVolumes": cue(r'''[...{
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
}]'''),
		"#HostAliases": cue(r'''[...{
	ip: string
	hostnames: [...string]
}]'''),
		# #PodParams are the parameters every workload component shares; the probe and
		# volumeMounts types differ, so each mixin sets them.
		"#PodParams": all_of(cue("definition.#Params"), {
			"labels": {
				"type": cue(r'''{
	[string]: string
}'''),
				"description": "Specify the labels in the workload",
			},
			"annotations": {
				"type": cue(r'''{
	[string]: string
}'''),
				"description": "Specify the annotations in the workload",
			},
			"image": {
				"type": cue("string"),
				"required": True,
				"short": "i",
				"description": "Which image would you like to use for your service",
			},
			"imagePullPolicy": {
				"type": cue("\"Always\" | \"Never\" | \"IfNotPresent\""),
				"description": "Specify image pull policy for your service",
			},
			"imagePullSecrets": {
				"type": cue("[...string]"),
				"description": "Specify image pull secrets for your service",
			},
			"cmd": {
				"type": cue("[...string]"),
				"description": "Commands to run in the container",
			},
			"env": {
				"type": cue("#Env"),
				"description": "Define arguments by using environment variables",
			},
			"cpu": {
				"type": cue("string"),
				"description": "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)",
			},
			"memory": {
				"type": cue("string"),
				"description": "Specifies the attributes of the memory resource required for the container.",
			},
			"volumes": {
				"type": cue("#LegacyVolumes"),
				"description": "Deprecated field, use volumeMounts instead.",
			},
			"livenessProbe": {
				"description": "Instructions for assessing whether the container is alive.",
			},
			"readinessProbe": {
				"description": "Instructions for assessing whether the container is in a suitable state to serve traffic.",
			},
		}),
		# #ServiceParams are what the long-running workloads add.
		"#ServiceParams": all_of(cue("definition.#Params"), {
			"port": {
				"type": cue("int"),
				"hidden": True,
				"short": "p",
				"description": "Deprecated field, please use ports instead",
			},
			"ports": {
				"description": "Which ports do you want customer traffic sent to, defaults to 80",
			},
			"addRevisionLabel": {
				"type": cue("bool"),
				"default": False,
				"hidden": True,
				"description": "If addRevisionLabel is true, the revision label will be added to the underlying pods",
			},
			"hostAliases": {
				"type": cue("#HostAliases"),
				"description": "Specify the hostAliases to add",
			},
			"livenessProbe": {
				"type": cue("#ServiceProbe"),
			},
			"readinessProbe": {
				"type": cue("#ServiceProbe"),
			},
		}),
		# #ReplicaHealth is the health of a Deployment or StatefulSet.
		"#ReplicaHealth": all_of(cue("definition.#Status"), {
			Let("out"): ctx.output,
			Let("ready"): cue("[if out.status.readyReplicas != _|_ {out.status.readyReplicas}, 0][0]"),
			Let("updated"): cue("[if out.status.updatedReplicas != _|_ {out.status.updatedReplicas}, 0][0]"),
			Let("replicas"): cue("[if out.status.replicas != _|_ {out.status.replicas}, 0][0]"),
			Let("observed"): cue("[if out.status.observedGeneration != _|_ {out.status.observedGeneration}, 0][0]"),
			Let("disabled"): cue("out.metadata.annotations[\"app.oam.dev/disable-health-check\"]").is_set(),
			If(cue("disabled")): {
				"healthy": True,
			},
			If(not_(cue("disabled"))): {
				"healthy": and_(and_(and_(eq(cue("out.spec.replicas"), cue("ready")), eq(cue("out.spec.replicas"), cue("updated"))), eq(cue("out.spec.replicas"), cue("replicas"))), cue("(observed \u003e= out.metadata.generation)")),
			},
			"message": cue("\"Ready:\\(ready)/\\(out.spec.replicas)\""),
		}),
	},
	with_=[cue("_Routed")],
	more={
		"#kind": "Deployment",
		"#expose": "webserviceExpose",
	},
	# The resource is a Deployment, checked field by field.
	workload={
		"resource": cue("k8s.#Deployment"),
		"type": "deployments.apps",
	},
	description="Describes long-running, scalable, containerized services that have a stable network endpoint to receive external network traffic from customers.",
	params=decl({
		"volumeMounts": cue_type("#VolumeMounts").optional(),
		"limit": cue_type(r'''{
	cpu?:    string
	memory?: string
}''').optional(),
	}),
	status=cue("#ReplicaHealth"),
))
