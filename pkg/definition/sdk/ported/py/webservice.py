"""webservice, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (Doc, If, LABEL_APP_COMPONENT, LABEL_APP_COMPONENT_REVISION, LABEL_APP_NAME, Let,
                                     add, all_of, and_, any_type, at, bool_type, component_schema, context, decl, def_,
                                     embed, enum_type, eq, first_of, ge, hidden, int_type, key, len_, list_for,
                                     list_for_kv, list_type, local, lt, map_type, ne, not_, one_of, only_if, optional,
                                     or_else, param_of, param_refs, params_schema, patch_key, status_schema,
                                     string_type, then_for, usage)
from vela_definitions.roles import define_component
from vela_definitions.kinds import service
from vela_definitions.stdlib import strconv, strings
from vela_definitions.workload import K8sDeployment, K8sService

p = param_refs()
ctx = context()
env = def_("Env")
httpGet = def_("HTTPGet")
hostAliases = def_("HostAliases")
items = def_("Items")
legacyVolumes = def_("LegacyVolumes")
podParams = def_("PodParams")
probeBase = def_("ProbeBase")
replicaHealth = def_("ReplicaHealth")
serviceParams = def_("ServiceParams")
serviceProbe = def_("ServiceProbe")
volumeMounts = def_("VolumeMounts")
expose = def_("expose")
kind = def_("kind")
pod = hidden("Pod")
routed = hidden("Routed")
service_ = hidden("Service")
exposed = hidden("exposed")
pod_ = hidden("pod")
auto = local("auto")
disabled = local("disabled")
legacy = local("legacy")
mounts = local("mounts")
observed = local("observed")
out = local("out")
podVolumes = local("podVolumes")
portList = local("portList")
ready = local("ready")
replicas = local("replicas")
target = local("target")
type = local("type")
updated = local("updated")
vm = local("vm")
volumesList = local("volumesList")

print(define_component(
	"webservice",
	imports=["vela/k8s"],
	helpers={
		# _Pod is a workload whose resource carries _pod, the pod template.
		pod: all_of(component_schema, {
			"params": podParams,
			Let("vm"): p.volumeMounts,
			Let("mounts"): [
				list_for([
					"pvc",
					"configMap",
					"secret",
					"emptyDir",
					"hostPath",
				], lambda kind_: only_if(vm.is_set(), only_if(at(vm, kind_).is_set(), then_for(at(vm, kind_), lambda v: {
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
						})))),
			],
			Let("volumesList"): [
				only_if(vm.is_set(), only_if(vm.pvc.is_set(), list_for(vm.pvc, lambda v: {
						"name": v.name,
						"persistentVolumeClaim": {
							"claimName": v.claimName,
						},
					}))),
				only_if(vm.is_set(), only_if(vm.configMap.is_set(), list_for(vm.configMap, lambda v: {
						"name": v.name,
						"configMap": {
							"defaultMode": v.defaultMode,
							"name": v.cmName,
							If(v.items.is_set()): {
								"items": v.items,
							},
						},
					}))),
				only_if(vm.is_set(), only_if(vm.secret.is_set(), list_for(vm.secret, lambda v: {
						"name": v.name,
						"secret": {
							"defaultMode": v.defaultMode,
							"secretName": v.secretName,
							If(v.items.is_set()): {
								"items": v.items,
							},
						},
					}))),
				only_if(vm.is_set(), only_if(vm.emptyDir.is_set(), list_for(vm.emptyDir, lambda v: {
						"name": v.name,
						"emptyDir": {
							"medium": v.medium,
						},
					}))),
				only_if(vm.is_set(), only_if(vm.hostPath.is_set(), list_for(vm.hostPath, lambda v: {
						"name": v.name,
						"hostPath": {
							"path": v.path,
						},
					}))),
			],
			# The first volume of each name wins.
			Let("podVolumes"): [
				list_for_kv(volumesList, lambda i, vi: only_if(eq(len_([
						list_for_kv(volumesList, lambda j, vj: only_if(and_(lt(j, i), eq(vj.name, vi.name)), vj)),
					]), 0), vi)),
			],
			Let("legacy"): and_(p.volumes.is_set(), not_(p.volumeMounts.is_set())),
			pod_: {
				"metadata": {
					"labels": {
						If(p.labels.is_set()): {
							embed(): p.labels,
						},
						LABEL_APP_NAME: ctx.appName,
						LABEL_APP_COMPONENT: ctx.name,
					},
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
									list_for(p.volumes, lambda v: {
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
							list_for(p.imagePullSecrets, lambda v: {
									"name": v,
								}),
						],
					},
					If(legacy): {
						"volumes": [
							list_for(p.volumes, lambda v: {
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
		service_: all_of(pod, {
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
							If(p.port.is_set()): {
								If(not_(p.ports.is_set())): {
									"ports": [
										{
											"containerPort": p.port,
										},
									],
								},
							},
						},
					],
					If(p.hostAliases.is_set()): {
						Doc("hostAliases"): patch_key("ip"),
						"hostAliases": p.hostAliases,
					},
				},
			},
			exposed: list_type(any_type),
			"outputs": {
				key(expose): {
					"when": ne(len_(exposed), 0),
					"resource": all_of(K8sService, service({
						"metadata": {
							"name": ctx.name,
						},
						"spec": {
							"selector": {
								LABEL_APP_COMPONENT: ctx.name,
							},
							"ports": exposed,
							"type": p.exposeType,
						},
					})),
				},
			},
		}),
		# _Routed is a _Service whose ports may target another container port and pin a node port.
		routed: all_of(service_, {
			"params": {
				"ports": {
					"type": list_type({
						Doc("port"): usage("Number of port to expose on the pod's IP address"),
						"port": int_type,
						Doc(optional("containerPort")): usage("Number of container port to connect to, defaults to port"),
						optional("containerPort"): int_type,
						Doc(optional("name")): usage("Name of the port"),
						optional("name"): string_type,
						Doc("protocol"): usage("Protocol for port. Must be UDP, TCP, or SCTP"),
						"protocol": one_of("UDP", "SCTP").default("TCP"),
						Doc("expose"): usage("Specify if the port should be exposed"),
						"expose": bool_type.default(False),
						Doc(optional("nodePort")): usage("exposed node port. Only Valid when exposeType is NodePort"),
						optional("nodePort"): int_type,
					}),
				},
				"exposeType": {
					"type": enum_type("ClusterIP", "NodePort", "LoadBalancer"),
					"default": "ClusterIP",
					"hidden": True,
					"description": "Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\"",
				},
				"args": {
					"type": list_type(string_type),
					"description": "Arguments to the entrypoint",
				},
			},
			Let("portList"): [
				only_if(p.ports.is_set(), list_for(p.ports, lambda v: {
						Let("target"): or_else(v.containerPort, v.port),
						Let("auto"): add("port-", strconv.format_int(target, 10)),
						"port": v.port,
						"expose": v.expose,
						"targetPort": target,
						"protocol": v.protocol,
						"name": first_of(only_if(v.name.is_set(), v.name), only_if(ne(v.protocol, "TCP"), add(add(auto, "-"), strings.to_lower(v.protocol))), auto),
						If(v.nodePort.is_set()): {
							If(eq(p.exposeType, "NodePort")): {
								"nodePort": v.nodePort,
							},
						},
					})),
			],
			pod_: {
				"spec": {
					"containers": [
						{
							If(p.ports.is_set()): {
								"ports": [
									list_for(portList, lambda p_: {
											"containerPort": p_.targetPort,
											"protocol": p_.protocol,
											"name": p_.name,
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
			exposed: [
				list_for(portList, lambda p_: only_if(p_.expose, {
						"port": p_.port,
						"targetPort": p_.targetPort,
						"name": p_.name,
						"protocol": p_.protocol,
						If(p_.nodePort.is_set()): {
							"nodePort": p_.nodePort,
						},
					})),
			],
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
			optional("httpHeaders"): list_type({
				"name": string_type,
				"value": string_type,
			}),
		},
		# #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
		serviceProbe: {
			embed(): probeBase,
			Doc(optional("httpGet")): usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			optional("httpGet"): {
				embed(): httpGet,
				optional("host"): string_type,
				optional("scheme"): string_type.default("HTTP"),
			},
		},
		env: list_type({
			Doc("name"): usage("Environment variable name"),
			"name": string_type,
			Doc(optional("value")): usage("The value of the environment variable"),
			optional("value"): string_type,
			Doc(optional("valueFrom")): usage("Specifies a source the value of this var should come from"),
			optional("valueFrom"): {
				Doc(optional("secretKeyRef")): usage("Selects a key of a secret in the pod's namespace"),
				optional("secretKeyRef"): {
					Doc("name"): usage("The name of the secret in the pod's namespace to select from"),
					"name": string_type,
					Doc("key"): usage("The key of the secret to select from. Must be a valid secret key"),
					"key": string_type,
				},
				Doc(optional("configMapKeyRef")): usage("Selects a key of a config map in the pod's namespace"),
				optional("configMapKeyRef"): {
					Doc("name"): usage("The name of the config map in the pod's namespace to select from"),
					"name": string_type,
					Doc("key"): usage("The key of the config map to select from. Must be a valid secret key"),
					"key": string_type,
				},
			},
		}),
		items: list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
		volumeMounts: {
			Doc(optional("pvc")): usage("Mount PVC type volume"),
			optional("pvc"): list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): string_type,
				Doc("claimName"): usage("The name of the PVC"),
				"claimName": string_type,
			}),
			Doc(optional("configMap")): usage("Mount ConfigMap type volume"),
			optional("configMap"): list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): string_type,
				"defaultMode": int_type.default(420),
				"cmName": string_type,
				optional("items"): items,
			}),
			Doc(optional("secret")): usage("Mount Secret type volume"),
			optional("secret"): list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): string_type,
				"defaultMode": int_type.default(420),
				"secretName": string_type,
				optional("items"): items,
			}),
			Doc(optional("emptyDir")): usage("Mount EmptyDir type volume"),
			optional("emptyDir"): list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): string_type,
				"medium": one_of("Memory").default(""),
			}),
			Doc(optional("hostPath")): usage("Mount HostPath type volume"),
			optional("hostPath"): list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): string_type,
				"path": string_type,
			}),
		},
		legacyVolumes: list_type({
			"name": string_type,
			"mountPath": string_type,
			Doc("type"): usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
			"type": one_of("pvc", "configMap", "secret").default("emptyDir"),
			If(eq(type, "pvc")): {
				"claimName": string_type,
			},
			If(eq(type, "configMap")): {
				"defaultMode": int_type.default(420),
				"cmName": string_type,
				optional("items"): items,
			},
			If(eq(type, "secret")): {
				"defaultMode": int_type.default(420),
				"secretName": string_type,
				optional("items"): items,
			},
			If(eq(type, "emptyDir")): {
				"medium": one_of("Memory").default(""),
			},
		}),
		hostAliases: list_type({
			"ip": string_type,
			"hostnames": list_type(string_type),
		}),
		# #PodParams are the parameters every workload component shares; the probe and
		# volumeMounts types differ, so each mixin sets them.
		podParams: all_of(params_schema, {
			"labels": {
				"type": map_type(string_type),
				"description": "Specify the labels in the workload",
			},
			"annotations": {
				"type": map_type(string_type),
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
		# #ReplicaHealth is the health of a Deployment or StatefulSet.
		replicaHealth: all_of(status_schema, {
			Let("out"): ctx.output,
			Let("ready"): or_else(out.status.readyReplicas, 0),
			Let("updated"): or_else(out.status.updatedReplicas, 0),
			Let("replicas"): or_else(out.status.replicas, 0),
			Let("observed"): or_else(out.status.observedGeneration, 0),
			Let("disabled"): at(out.metadata.annotations, "app.oam.dev/disable-health-check").is_set(),
			If(disabled): {
				"healthy": True,
			},
			If(not_(disabled)): {
				"healthy": and_(and_(and_(eq(out.spec.replicas, ready), eq(out.spec.replicas, updated)), eq(out.spec.replicas, replicas)), ge(observed, out.metadata.generation)),
			},
			"message": fmt("Ready:{}/{}", ready, out.spec.replicas),
		}),
	},
	with_=[routed],
	more={
		kind: "Deployment",
		expose: "webserviceExpose",
	},
	# The resource is a Deployment, checked field by field.
	workload={
		"resource": K8sDeployment,
		"type": "deployments.apps",
	},
	description="Describes long-running, scalable, containerized services that have a stable network endpoint to receive external network traffic from customers.",
	params=decl({
		"volumeMounts": param_of(volumeMounts).optional(),
		"limit": param_of({
	optional("cpu"): string_type,
	optional("memory"): string_type,
}).optional(),
	}),
	status=replicaHealth,
))
