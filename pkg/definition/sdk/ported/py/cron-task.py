"""cron-task, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"component",
	"cron-task",
	all_of(cue("_Pod"), {
		# The resource is a CronJob, checked field by field.
		"workload": {
			"resource": all_of(cue("k8s.#CronJob"), {
				If(cue("context.clusterVersion.minor \u003c 25")): {
					"apiVersion": "batch/v1beta1",
				},
				If(cue("context.clusterVersion.minor \u003e= 25")): {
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
						"metadata": cue("_pod.metadata"),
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
							"template": cue("_pod"),
						},
					},
				},
			}),
			"type": "autodetects.core.oam.dev",
		},
		"description": "Describes cron jobs that run code or a script to completion.",
		"params": decl({
			"schedule": string().describe("Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"),
			"startingDeadlineSeconds": integer().describe("Specify deadline in seconds for starting the job if it misses scheduled").optional(),
			"suspend": boolean().describe("suspend subsequent executions").default(False),
			"concurrencyPolicy": enum("Allow", "Forbid", "Replace").describe("Specifies how to treat concurrent executions of a Job").default("Allow"),
			"successfulJobsHistoryLimit": integer().describe("The number of successful finished jobs to retain").default(3),
			"failedJobsHistoryLimit": integer().describe("The number of failed finished jobs to retain").default(1),
			"count": integer().describe("Specify number of tasks to run in parallel").default(1).short("c"),
			"restart": string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
			"volumeMounts": cue_type("#VolumeMounts").optional(),
			"hostAliases": cue_type("#HostAliases").describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
			"ttlSecondsAfterFinished": integer().describe("Limits the lifetime of a Job that has finished").optional(),
			"activeDeadlineSeconds": integer().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
			"backoffLimit": integer().describe("The number of retries before marking this job failed").default(6),
			"livenessProbe": cue_type("#HealthProbe").optional(),
			"readinessProbe": cue_type("#HealthProbe").optional(),
		}),
		"_pod": {
			"spec": {
				"restartPolicy": p.restart,
				If(p.hostAliases.is_set()): {
					"hostAliases": [
						each(For("v", p.hostAliases), {
							"ip": cue("v.ip"),
							"hostnames": cue("v.hostnames"),
						}),
					],
				},
			},
		},
	}),
	imports=["vela/k8s"],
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
		# #HealthProbe is the probe of a job's container.
		"#HealthProbe": cue(r'''{
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: #HTTPGet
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
	},
))
