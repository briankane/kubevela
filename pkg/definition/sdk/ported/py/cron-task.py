"""cron-task, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, enum, integer, string
from vela_definitions.define import (If, LABEL_APP_COMPONENT, LABEL_APP_NAME, Let, and_, at, component_schema, context,
                                     decl, def_, enum_type, eq, ge, hidden, int_type, len_, list_for, list_for_kv,
                                     list_type, local, lt, map_type, marked, one_of, only_if, optional, or_else,
                                     param_of, param_refs, params_schema, spread, string_type, then_for)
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
		# #HealthProbe is the probe of a job's container.
		healthProbe: {
			**spread(probeBase),
			optional("httpGet"): marked(httpGet).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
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
	},
	with_=[pod],
	more={
		pod_: {
			"spec": {
				"restartPolicy": p.restart,
				If(p.hostAliases.is_set()): {
					"hostAliases": list_for(p.hostAliases, lambda hostAliase: {
							"ip": hostAliase.ip,
							"hostnames": hostAliase.hostnames,
						}),
				},
			},
		},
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
	# The resource is a CronJob, checked field by field.
	workload={
		"resource": K8sCronJob.with_({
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
))
