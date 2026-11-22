"""cron-task, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, enum, integer, string
from vela_definitions.define import (Doc, If, LABEL_APP_COMPONENT, LABEL_APP_NAME, Let, all_of, and_, at,
                                     component_schema, context, decl, def_, embed, enum_type, eq, ge, hidden, int_type,
                                     len_, list_for, list_for_kv, list_type, local, lt, map_type, not_, one_of, only_if,
                                     optional, or_else, param_of, param_refs, params_schema, string_type, then_for,
                                     usage)
from vela_definitions.roles import define_component
from vela_definitions.workload import K8sCronJob

p = param_refs()
ctx = context()
env = def_("Env")
httpGet = def_("HTTPGet")
healthProbe = def_("HealthProbe")
hostAliases = def_("HostAliases")
items = def_("Items")
legacyVolumes = def_("LegacyVolumes")
podParams = def_("PodParams")
probeBase = def_("ProbeBase")
volumeMounts = def_("VolumeMounts")
pod = hidden("Pod")
pod_ = hidden("pod")
legacy = local("legacy")
mounts = local("mounts")
podVolumes = local("podVolumes")
type = local("type")
vm = local("vm")
volumesList = local("volumesList")

print(define_component(
	"cron-task",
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
				], lambda kind: only_if(vm.is_set(), only_if(at(vm, kind).is_set(), then_for(at(vm, kind), lambda v: {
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
		# #HealthProbe is the probe of a job's container.
		healthProbe: {
			embed(): probeBase,
			Doc(optional("httpGet")): usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			optional("httpGet"): httpGet,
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
	},
	with_=[pod],
	more={
		pod_: {
			"spec": {
				"restartPolicy": p.restart,
				If(p.hostAliases.is_set()): {
					"hostAliases": [
						list_for(p.hostAliases, lambda v: {
								"ip": v.ip,
								"hostnames": v.hostnames,
							}),
					],
				},
			},
		},
	},
	# The resource is a CronJob, checked field by field.
	workload={
		"resource": all_of(K8sCronJob, {
			If(lt(ctx.clusterVersion.minor, 25)): {
				"apiVersion": "batch/v1beta1",
			},
			If(ge(ctx.clusterVersion.minor, 25)): {
				"apiVersion": "batch/v1",
			},
			"kind": "CronJob",
			"spec": {
				"schedule": p.schedule,
				"concurrencyPolicy": p.concurrencyPolicy,
				"suspend": p.suspend,
				"successfulJobsHistoryLimit": p.successfulJobsHistoryLimit,
				"failedJobsHistoryLimit": p.failedJobsHistoryLimit,
				If(p.startingDeadlineSeconds.is_set()): {
					"startingDeadlineSeconds": p.startingDeadlineSeconds,
				},
				"jobTemplate": {
					"metadata": pod_.metadata,
					"spec": {
						"parallelism": p.count,
						"completions": p.count,
						If(p.ttlSecondsAfterFinished.is_set()): {
							"ttlSecondsAfterFinished": p.ttlSecondsAfterFinished,
						},
						If(p.activeDeadlineSeconds.is_set()): {
							"activeDeadlineSeconds": p.activeDeadlineSeconds,
						},
						"backoffLimit": p.backoffLimit,
						"template": pod_,
					},
				},
			},
		}),
		"type": "autodetects.core.oam.dev",
	},
	description="Describes cron jobs that run code or a script to completion.",
	params=decl({
		"schedule": string().describe("Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"),
		"startingDeadlineSeconds": integer().describe("Specify deadline in seconds for starting the job if it misses scheduled").optional(),
		"suspend": boolean().describe("suspend subsequent executions").default(False),
		"concurrencyPolicy": enum("Allow", "Forbid", "Replace").describe("Specifies how to treat concurrent executions of a Job").default("Allow"),
		"successfulJobsHistoryLimit": integer().describe("The number of successful finished jobs to retain").default(3),
		"failedJobsHistoryLimit": integer().describe("The number of failed finished jobs to retain").default(1),
		"count": integer().describe("Specify number of tasks to run in parallel").default(1).short("c"),
		"restart": string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
		"volumeMounts": param_of(volumeMounts).optional(),
		"hostAliases": param_of(hostAliases).describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
		"ttlSecondsAfterFinished": integer().describe("Limits the lifetime of a Job that has finished").optional(),
		"activeDeadlineSeconds": integer().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
		"backoffLimit": integer().describe("The number of retries before marking this job failed").default(6),
		"livenessProbe": param_of(healthProbe).optional(),
		"readinessProbe": param_of(healthProbe).optional(),
	}),
))
