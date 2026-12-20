"""webservice, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (If, LABEL_APP_COMPONENT, LABEL_APP_COMPONENT_REVISION, LABEL_APP_NAME, Let, add,
                                     and_, any_type, at, bool_type, component_schema, context, decl, def_, enum_type,
                                     eq, first_of, ge, hidden, int_type, key, len_, list_for, list_for_kv, list_type,
                                     local, lt, map_type, marked, ne, not_, one_of, only_if, optional, or_else,
                                     param_of, param_refs, params_schema, spread, status_schema, string_type, then_for)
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
		pod: component_schema.with_({
			"params": podParams,
			Let("vm"): p.volumeMounts,
			Let("mounts"): list_for([
				"pvc",
				"configMap",
				"secret",
				"emptyDir",
				"hostPath",
			], lambda item: only_if(vm.is_set(), only_if(at(vm, item).is_set(), then_for(at(vm, item), lambda item2: {
						"mountPath": item2.mountPath,
						If(item2.subPath.is_set()): {
							"subPath": item2.subPath,
						},
						If(item2.readOnly.is_set()): {
							"readOnly": item2.readOnly,
						},
						If(item2.mountPropagation.is_set()): {
							"mountPropagation": item2.mountPropagation,
						},
						"name": item2.name,
					})))),
			Let("volumesList"): [
				only_if(vm.is_set(), only_if(vm.pvc.is_set(), list_for(vm.pvc, lambda pvc: {
						"name": pvc.name,
						"persistentVolumeClaim": {
							"claimName": pvc.claimName,
						},
					}))),
				only_if(vm.is_set(), only_if(vm.configMap.is_set(), list_for(vm.configMap, lambda configMap: {
						"name": configMap.name,
						"configMap": {
							"defaultMode": configMap.defaultMode,
							"name": configMap.cmName,
							If(configMap.items.is_set()): {
								"items": configMap.items,
							},
						},
					}))),
				only_if(vm.is_set(), only_if(vm.secret.is_set(), list_for(vm.secret, lambda secret: {
						"name": secret.name,
						"secret": {
							"defaultMode": secret.defaultMode,
							"secretName": secret.secretName,
							If(secret.items.is_set()): {
								"items": secret.items,
							},
						},
					}))),
				only_if(vm.is_set(), only_if(vm.emptyDir.is_set(), list_for(vm.emptyDir, lambda emptyDir: {
						"name": emptyDir.name,
						"emptyDir": {
							"medium": emptyDir.medium,
						},
					}))),
				only_if(vm.is_set(), only_if(vm.hostPath.is_set(), list_for(vm.hostPath, lambda hostPath: {
						"name": hostPath.name,
						"hostPath": {
							"path": hostPath.path,
						},
					}))),
			],
			# The first volume of each name wins.
			Let("podVolumes"): list_for_kv(volumesList, lambda key_, volumesList2: only_if(eq(len_(list_for_kv(volumesList, lambda key2, volumesList3: only_if(and_(lt(key2, key_), eq(volumesList3.name, volumesList2.name)), volumesList3))), 0), volumesList2)),
			Let("legacy"): and_(p.volumes.is_set(), p.volumeMounts.is_unset()),
			pod_: {
				"metadata": {
					"labels": {
						If(p.labels.is_set()): {
							**spread(p.labels),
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
								"volumeMounts": list_for(p.volumes, lambda volume: {
										"mountPath": volume.mountPath,
										"name": volume.name,
									}),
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
						"imagePullSecrets": list_for(p.imagePullSecrets, lambda imagePullSecret: {
								"name": imagePullSecret,
							}),
					},
					If(legacy): {
						"volumes": list_for(p.volumes, lambda volume: {
								"name": volume.name,
								If(eq(volume.type, "pvc")): {
									"persistentVolumeClaim": {
										"claimName": volume.claimName,
									},
								},
								If(eq(volume.type, "configMap")): {
									"configMap": {
										"defaultMode": volume.defaultMode,
										"name": volume.cmName,
										If(volume.items.is_set()): {
											"items": volume.items,
										},
									},
								},
								If(eq(volume.type, "secret")): {
									"secret": {
										"defaultMode": volume.defaultMode,
										"secretName": volume.secretName,
										If(volume.items.is_set()): {
											"items": volume.items,
										},
									},
								},
								If(eq(volume.type, "emptyDir")): {
									"emptyDir": {
										"medium": volume.medium,
									},
								},
							}),
					},
					If(p.volumeMounts.is_set()): {
						"volumes": podVolumes,
					},
				},
			},
		}),
		# _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
		# published as the Service #expose.
		service_: pod.with_({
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
								If(p.ports.is_unset()): {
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
						"hostAliases": marked(p.hostAliases).patch_key("ip"),
					},
				},
			},
			exposed: list_type(any_type),
			"outputs": {
				key(expose): {
					"when": ne(len_(exposed), 0),
					"resource": K8sService.with_(service({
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
		routed: service_.with_({
			"params": {
				"ports": {
					"type": list_type({
						"port": marked(int_type).usage("Number of port to expose on the pod's IP address"),
						optional("containerPort"): marked(int_type).usage("Number of container port to connect to, defaults to port"),
						optional("name"): marked(string_type).usage("Name of the port"),
						"protocol": marked(one_of("UDP", "SCTP").default("TCP")).usage("Protocol for port. Must be UDP, TCP, or SCTP"),
						"expose": marked(bool_type.default(False)).usage("Specify if the port should be exposed"),
						optional("nodePort"): marked(int_type).usage("exposed node port. Only Valid when exposeType is NodePort"),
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
				only_if(p.ports.is_set(), list_for(p.ports, lambda port: {
						Let("target"): or_else(port.containerPort, port.port),
						Let("auto"): add("port-", strconv.format_int(target, 10)),
						"port": port.port,
						"expose": port.expose,
						"targetPort": target,
						"protocol": port.protocol,
						"name": first_of(only_if(port.name.is_set(), port.name), only_if(ne(port.protocol, "TCP"), add(add(auto, "-"), strings.to_lower(port.protocol))), auto),
						If(port.nodePort.is_set()): {
							If(eq(p.exposeType, "NodePort")): {
								"nodePort": port.nodePort,
							},
						},
					})),
			],
			pod_: {
				"spec": {
					"containers": [
						{
							If(p.ports.is_set()): {
								"ports": list_for(portList, lambda portList2: {
										"containerPort": portList2.targetPort,
										"protocol": portList2.protocol,
										"name": portList2.name,
									}),
							},
							If(p.args.is_set()): {
								"args": p.args,
							},
						},
					],
				},
			},
			exposed: list_for(portList, lambda portList2: only_if(portList2.expose, {
					"port": portList2.port,
					"targetPort": portList2.targetPort,
					"name": portList2.name,
					"protocol": portList2.protocol,
					If(portList2.nodePort.is_set()): {
						"nodePort": portList2.nodePort,
					},
				})),
		}),
		probeBase: {
			optional("exec"): marked({
				"command": marked(list_type(string_type)).usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
			}).usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			optional("tcpSocket"): marked({
				"port": marked(int_type).usage("The TCP socket within the container that should be probed to assess container health."),
			}).usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			"initialDelaySeconds": marked(int_type.default(0)).usage("Number of seconds after the container is started before the first probe is initiated."),
			"periodSeconds": marked(int_type.default(10)).usage("How often, in seconds, to execute the probe."),
			"timeoutSeconds": marked(int_type.default(1)).usage("Number of seconds after which the probe times out."),
			"successThreshold": marked(int_type.default(1)).usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			"failureThreshold": marked(int_type.default(3)).usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
		},
		httpGet: {
			"path": marked(string_type).usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
			"port": marked(int_type).usage("The TCP socket within the container to which the HTTP GET request should be directed."),
			optional("httpHeaders"): list_type({
				"name": string_type,
				"value": string_type,
			}),
		},
		# #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
		serviceProbe: {
			**spread(probeBase),
			optional("httpGet"): marked({
				**spread(httpGet),
				optional("host"): string_type,
				optional("scheme"): string_type.default("HTTP"),
			}).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
		},
		env: list_type({
			"name": marked(string_type).usage("Environment variable name"),
			optional("value"): marked(string_type).usage("The value of the environment variable"),
			optional("valueFrom"): marked({
				optional("secretKeyRef"): marked({
					"name": marked(string_type).usage("The name of the secret in the pod's namespace to select from"),
					"key": marked(string_type).usage("The key of the secret to select from. Must be a valid secret key"),
				}).usage("Selects a key of a secret in the pod's namespace"),
				optional("configMapKeyRef"): marked({
					"name": marked(string_type).usage("The name of the config map in the pod's namespace to select from"),
					"key": marked(string_type).usage("The key of the config map to select from. Must be a valid secret key"),
				}).usage("Selects a key of a config map in the pod's namespace"),
			}).usage("Specifies a source the value of this var should come from"),
		}),
		items: list_type({
			"key": string_type,
			"path": string_type,
			"mode": int_type.default(511),
		}),
		volumeMounts: {
			optional("pvc"): marked(list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): marked(string_type).comment("+ui:advanced"),
				"claimName": marked(string_type).usage("The name of the PVC"),
			})).usage("Mount PVC type volume"),
			optional("configMap"): marked(list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): marked(string_type).comment("+ui:advanced"),
				"defaultMode": marked(int_type.default(420)).comment("+ui:advanced"),
				"cmName": string_type,
				optional("items"): marked(items).comment("+ui:advanced"),
			})).usage("Mount ConfigMap type volume"),
			optional("secret"): marked(list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): marked(string_type).comment("+ui:advanced"),
				"defaultMode": marked(int_type.default(420)).comment("+ui:advanced"),
				"secretName": string_type,
				optional("items"): marked(items).comment("+ui:advanced"),
			})).usage("Mount Secret type volume"),
			optional("emptyDir"): marked(list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): marked(string_type).comment("+ui:advanced"),
				"medium": one_of("Memory").default(""),
			})).usage("Mount EmptyDir type volume"),
			optional("hostPath"): marked(list_type({
				"name": string_type,
				"mountPath": string_type,
				optional("subPath"): marked(string_type).comment("+ui:advanced"),
				"path": string_type,
			})).usage("Mount HostPath type volume"),
		},
		legacyVolumes: list_type({
			"name": string_type,
			"mountPath": string_type,
			"type": marked(one_of("pvc", "configMap", "secret").default("emptyDir")).usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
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
		podParams: params_schema.with_({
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
		serviceParams: params_schema.with_({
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
		replicaHealth: status_schema.with_({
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
	description="Describes long-running, scalable, containerized services that have a stable network endpoint to receive external network traffic from customers.",
	params=decl({
		"volumeMounts": param_of(volumeMounts).optional(),
		"limit": param_of({
	optional("cpu"): string_type,
	optional("memory"): string_type,
}).optional(),
	}),
	status=replicaHealth,
	# The resource is a Deployment, checked field by field.
	workload={
		"resource": K8sDeployment,
		"type": "deployments.apps",
	},
))
