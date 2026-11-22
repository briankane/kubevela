"""cron-task, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, component_schema, context,
                                     cue, decl, def_, each, enum_type, eq, hidden, int_type, list_type, local, ne, not_,
                                     optional, or_, or_else, param_refs, params_schema, raw_param, string_type, usage)
from vela_definitions.roles import define_component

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
v = local("v")

print(define_component(
	"cron-task",
	imports=["vela/k8s"],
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
		# #HealthProbe is the probe of a job's container.
		healthProbe: cue(r'''{
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: #HTTPGet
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
		volumeMounts: {
			Doc(optional("pvc")): usage("Mount PVC type volume"),
			optional("pvc"): cue(r'''[...{
	name:      string
	mountPath: string
	subPath?:  string
	// +usage=The name of the PVC
	claimName: string
}]'''),
			Doc(optional("configMap")): usage("Mount ConfigMap type volume"),
			optional("configMap"): cue(r'''[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	cmName:      string
	items?:      #Items
}]'''),
			Doc(optional("secret")): usage("Mount Secret type volume"),
			optional("secret"): cue(r'''[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	secretName:  string
	items?:      #Items
}]'''),
			Doc(optional("emptyDir")): usage("Mount EmptyDir type volume"),
			optional("emptyDir"): cue(r'''[...{
	name:      string
	mountPath: string
	subPath?:  string
	medium:    *"" | "Memory"
}]'''),
			Doc(optional("hostPath")): usage("Mount HostPath type volume"),
			optional("hostPath"): cue(r'''[...{
	name:      string
	mountPath: string
	subPath?:  string
	path:      string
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
	},
	with_=[pod],
	more={
		pod_: {
			"spec": {
				"restartPolicy": p.restart,
				If(p.hostAliases.is_set()): {
					"hostAliases": [
						each(For("v", p.hostAliases), {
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
		"volumeMounts": cue_type("#VolumeMounts").optional(),
		"hostAliases": cue_type("#HostAliases").describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
		"ttlSecondsAfterFinished": integer().describe("Limits the lifetime of a Job that has finished").optional(),
		"activeDeadlineSeconds": integer().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
		"backoffLimit": integer().describe("The number of retries before marking this job failed").default(6),
		"livenessProbe": cue_type("#HealthProbe").optional(),
		"readinessProbe": cue_type("#HealthProbe").optional(),
	}),
))
