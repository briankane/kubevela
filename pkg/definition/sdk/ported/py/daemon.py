"""daemon, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, LABEL_APP_COMPONENT, LABEL_APP_COMPONENT_REVISION, Let, NULL,
                                     all_of, and_, bool_type, call, component_schema, context, cue, decl, def_, each,
                                     enum_type, eq, hidden, int_type, list_type, local, ne, not_, optional, or_,
                                     or_else, param_refs, params_schema, patch_key, raw_param, string_type, usage)
from vela_definitions.roles import define_component

p = param_refs()
ctx = context()
daemonVolumeMounts = def_("DaemonVolumeMounts")
env = def_("Env")
httpGet = def_("HTTPGet")
hostAliases = def_("HostAliases")
items = def_("Items")
legacyVolumes = def_("LegacyVolumes")
podParams = def_("PodParams")
probeBase = def_("ProbeBase")
serviceParams = def_("ServiceParams")
serviceProbe = def_("ServiceProbe")
expose = def_("expose")
kind = def_("kind")
pod = hidden("Pod")
service = hidden("Service")
exposed = hidden("exposed")
pod_ = hidden("pod")
current = local("current")
desired = local("desired")
legacy = local("legacy")
mounts = local("mounts")
out = local("out")
p_ = local("p")
podVolumes = local("podVolumes")
portList = local("portList")
ready = local("ready")
updated = local("updated")
v = local("v")

print(define_component(
	"daemon",
	imports=["strconv", "vela/k8s"],
	helpers={
		# _Pod is a workload whose resource carries _pod, the pod template.
		pod: all_of(component_schema, {
			"params": podParams,
			Let("vm"): p.volumeMounts,
			Let("mounts"): [
				each(Clause("for kind in [\"pvc\", \"configMap\", \"secret\", \"emptyDir\", \"hostPath\"] if vm != _|_ if vm[kind] != _|_ for v in vm[kind]"), {
					"mountPath": v.mountPath,
					If(v.subPath.is_set()): {
						"subPath": v.subPath,
					},
					If(v.readOnly.is_set()): {
						"readOnly": v.readOnly,
					},
					If(v.mountPropagation.is_set()): {
						"mountPropagation": v.mountPropagation,
					},
					"name": v.name,
				}),
			],
			Let("volumesList"): [
				each(Clause("if vm != _|_ if vm.pvc != _|_ for v in vm.pvc"), {
					"name": v.name,
					"persistentVolumeClaim": {
						"claimName": v.claimName,
					},
				}),
				each(Clause("if vm != _|_ if vm.configMap != _|_ for v in vm.configMap"), {
					"name": v.name,
					"configMap": {
						"defaultMode": v.defaultMode,
						"name": v.cmName,
						If(v.items.is_set()): {
							"items": v.items,
						},
					},
				}),
				each(Clause("if vm != _|_ if vm.secret != _|_ for v in vm.secret"), {
					"name": v.name,
					"secret": {
						"defaultMode": v.defaultMode,
						"secretName": v.secretName,
						If(v.items.is_set()): {
							"items": v.items,
						},
					},
				}),
				each(Clause("if vm != _|_ if vm.emptyDir != _|_ for v in vm.emptyDir"), {
					"name": v.name,
					"emptyDir": {
						"medium": v.medium,
					},
				}),
				each(Clause("if vm != _|_ if vm.hostPath != _|_ for v in vm.hostPath"), {
					"name": v.name,
					"hostPath": {
						"path": v.path,
					},
				}),
			],
			# The first volume of each name wins.
			Let("podVolumes"): cue(r'''[
	for i, vi in volumesList if len([for j, vj in volumesList if j < i && vj.name == vi.name {vj}]) == 0 {vi},
]'''),
			Let("legacy"): and_(p.volumes.is_set(), not_(p.volumeMounts.is_set())),
			pod_: {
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
										"cpu": or_else(p.limit.cpu, p.cpu),
									},
								},
							},
							If(p.memory.is_set()): {
								"resources": {
									"requests": {
										"memory": p.memory,
									},
									"limits": {
										"memory": or_else(p.limit.memory, p.memory),
									},
								},
							},
							If(legacy): {
								"volumeMounts": [
									each(For("v", p.volumes), {
										"mountPath": v.mountPath,
										"name": v.name,
									}),
								],
							},
							If(p.volumeMounts.is_set()): {
								"volumeMounts": mounts,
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
								"name": v,
							}),
						],
					},
					If(legacy): {
						"volumes": [
							each(For("v", p.volumes), {
								"name": v.name,
								If(eq(v.type, "pvc")): {
									"persistentVolumeClaim": {
										"claimName": v.claimName,
									},
								},
								If(eq(v.type, "configMap")): {
									"configMap": {
										"defaultMode": v.defaultMode,
										"name": v.cmName,
										If(v.items.is_set()): {
											"items": v.items,
										},
									},
								},
								If(eq(v.type, "secret")): {
									"secret": {
										"defaultMode": v.defaultMode,
										"secretName": v.secretName,
										If(v.items.is_set()): {
											"items": v.items,
										},
									},
								},
								If(eq(v.type, "emptyDir")): {
									"emptyDir": {
										"medium": v.medium,
									},
								},
							}),
						],
					},
					If(p.volumeMounts.is_set()): {
						"volumes": podVolumes,
					},
				},
			},
		}),
		# _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
		# published as the Service #expose.
		service: all_of(pod, {
			kind: string_type,
			expose: string_type,
			"params": serviceParams,
			"workload": {
				"resource": {
					"apiVersion": "apps/v1",
					"kind": kind,
					"spec": {
						"selector": {
							"matchLabels": {
								LABEL_APP_COMPONENT: ctx.name,
							},
						},
						"template": pod_,
					},
				},
			},
			pod_: {
				"metadata": {
					"labels": {
						If(p.addRevisionLabel): {
							LABEL_APP_COMPONENT_REVISION: ctx.revision,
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
						Doc("hostAliases"): patch_key("ip"),
						"hostAliases": p.hostAliases,
					},
				},
			},
			exposed: cue("[...]"),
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
		probeBase: {
			Doc(optional("exec")): usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			optional("exec"): {
				Doc("command"): usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
				"command": list_type(string_type),
			},
			Doc(optional("tcpSocket")): usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			optional("tcpSocket"): {
				Doc("port"): usage("The TCP socket within the container that should be probed to assess container health."),
				"port": int_type,
			},
			Doc("initialDelaySeconds"): usage("Number of seconds after the container is started before the first probe is initiated."),
			"initialDelaySeconds": int_type.default(0),
			Doc("periodSeconds"): usage("How often, in seconds, to execute the probe."),
			"periodSeconds": int_type.default(10),
			Doc("timeoutSeconds"): usage("Number of seconds after which the probe times out."),
			"timeoutSeconds": int_type.default(1),
			Doc("successThreshold"): usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			"successThreshold": int_type.default(1),
			Doc("failureThreshold"): usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
			"failureThreshold": int_type.default(3),
		},
		httpGet: {
			Doc("path"): usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
			"path": string_type,
			Doc("port"): usage("The TCP socket within the container to which the HTTP GET request should be directed."),
			"port": int_type,
			optional("httpHeaders"): cue(r'''[...{
	name:  string
	value: string
}]'''),
		},
		# #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
		serviceProbe: cue(r'''{
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: {
		#HTTPGet
		host?:   string
		scheme?: *"HTTP" | string
	}
}'''),
		env: cue(r'''[...{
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
		items: cue(r'''[...{
	key:  string
	path: string
	mode: *511 | int
}]'''),
		# #DaemonVolumeMounts has no subPath, and a hostPath mount may be read-only or propagate.
		daemonVolumeMounts: {
			Doc(optional("pvc")): usage("Mount PVC type volume"),
			optional("pvc"): cue(r'''[...{
	name:      string
	mountPath: string
	// +usage=The name of the PVC
	claimName: string
}]'''),
			Doc(optional("configMap")): usage("Mount ConfigMap type volume"),
			optional("configMap"): cue(r'''[...{
	name:        string
	mountPath:   string
	defaultMode: *420 | int
	cmName:      string
	items?:      #Items
}]'''),
			Doc(optional("secret")): usage("Mount Secret type volume"),
			optional("secret"): cue(r'''[...{
	name:        string
	mountPath:   string
	defaultMode: *420 | int
	secretName:  string
	items?:      #Items
}]'''),
			Doc(optional("emptyDir")): usage("Mount EmptyDir type volume"),
			optional("emptyDir"): cue(r'''[...{
	name:      string
	mountPath: string
	medium:    *"" | "Memory"
}]'''),
			Doc(optional("hostPath")): usage("Mount HostPath type volume"),
			optional("hostPath"): cue(r'''[...{
	name:              string
	mountPath:         string
	mountPropagation?: "None" | "HostToContainer" | "Bidirectional"
	path:              string
	readOnly?:         bool
}]'''),
		},
		legacyVolumes: cue(r'''[...{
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
		hostAliases: cue(r'''[...{
	ip: string
	hostnames: [...string]
}]'''),
		# #PodParams are the parameters every workload component shares; the probe and
		# volumeMounts types differ, so each mixin sets them.
		podParams: all_of(params_schema, {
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
				"type": string_type,
				"required": True,
				"short": "i",
				"description": "Which image would you like to use for your service",
			},
			"imagePullPolicy": {
				"type": enum_type("Always", "Never", "IfNotPresent"),
				"description": "Specify image pull policy for your service",
			},
			"imagePullSecrets": {
				"type": list_type(string_type),
				"description": "Specify image pull secrets for your service",
			},
			"cmd": {
				"type": list_type(string_type),
				"description": "Commands to run in the container",
			},
			"env": {
				"type": env,
				"description": "Define arguments by using environment variables",
			},
			"cpu": {
				"type": string_type,
				"description": "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)",
			},
			"memory": {
				"type": string_type,
				"description": "Specifies the attributes of the memory resource required for the container.",
			},
			"volumes": {
				"type": legacyVolumes,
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
		serviceParams: all_of(params_schema, {
			"port": {
				"type": int_type,
				"hidden": True,
				"short": "p",
				"description": "Deprecated field, please use ports instead",
			},
			"ports": {
				"description": "Which ports do you want customer traffic sent to, defaults to 80",
			},
			"addRevisionLabel": {
				"type": bool_type,
				"default": False,
				"hidden": True,
				"description": "If addRevisionLabel is true, the revision label will be added to the underlying pods",
			},
			"hostAliases": {
				"type": hostAliases,
				"description": "Specify the hostAliases to add",
			},
			"livenessProbe": {
				"type": serviceProbe,
			},
			"readinessProbe": {
				"type": serviceProbe,
			},
		}),
	},
	with_=[service],
	more={
		kind: "DaemonSet",
		expose: "webserviceExpose",
		Let("portList"): [
			each(Clause("if params.ports.value != _|_ for v in params.ports.value"), {
				"port": v.port,
				"expose": v.expose,
				"protocol": v.protocol,
				"name": or_else(v.name, cue("\"port-\" + strconv.FormatInt(v.port, 10)")),
			}),
		],
		pod_: {
			"spec": {
				"containers": [
					{
						If(p.ports.is_set()): {
							"ports": [
								each(For("p", portList), {
									"containerPort": p_.port,
									"protocol": p_.protocol,
									"name": p_.name,
								}),
							],
						},
					},
				],
			},
		},
		exposed: [
			each(Clause("for p in portList if p.expose"), {
				"port": p_.port,
				"targetPort": p_.port,
				"protocol": p_.protocol,
				"name": p_.name,
			}),
		],
	},
	# The resource is a DaemonSet, checked field by field.
	workload={
		"resource": cue("k8s.#DaemonSet"),
		"type": "daemonsets.apps",
	},
	description="Describes daemonset services in Kubernetes.",
	params=decl({
		"volumeMounts": cue_type("#DaemonVolumeMounts").optional(),
		"ports": cue_type(r'''[...{
	// +usage=Number of port to expose on the pod's IP address
	port: int
	// +usage=Name of the port
	name?: string
	// +usage=Protocol for port. Must be UDP, TCP, or SCTP
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=Specify if the port should be exposed
	expose: *false | bool
}]''').optional(),
		"exposeType": enum("ClusterIP", "NodePort", "LoadBalancer", "ExternalName").describe("Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\", \"ExternalName\"").default("ClusterIP").hidden(),
	}),
	status={
		Let("out"): ctx.output,
		Let("ready"): or_else(out.status.numberReady, 0),
		Let("desired"): or_else(out.status.desiredNumberScheduled, 0),
		Let("current"): or_else(out.status.currentNumberScheduled, 0),
		Let("updated"): or_else(out.status.updatedNumberScheduled, 0),
		Let("observed"): or_else(out.status.observedGeneration, 0),
		"healthy": and_(and_(and_(eq(desired, ready), eq(desired, updated)), eq(desired, current)), cue("(observed \u003e= out.metadata.generation)")),
		"message": cue("\"Ready:\\(ready)/\\(desired)\""),
	},
))
