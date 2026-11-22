// cron-task, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "component",
	name: "cron-task",
	imports: ["vela/k8s"],
	helpers: {
		// _Pod is a workload whose resource carries _pod, the pod template.
		_Pod: all(cue("definition.#Component"), {
			params: cue("#PodParams"),
			[Let("vm")]: p.volumeMounts,
			[Let("mounts")]: [
				each(Clause("for kind in [\"pvc\", \"configMap\", \"secret\", \"emptyDir\", \"hostPath\"] if vm != _|_ if vm[kind] != _|_ for v in vm[kind]"), {
					mountPath: cue("v.mountPath"),
					[If(cue("v.subPath").isSet())]: {
						subPath: cue("v.subPath"),
					},
					[If(cue("v.readOnly").isSet())]: {
						readOnly: cue("v.readOnly"),
					},
					[If(cue("v.mountPropagation").isSet())]: {
						mountPropagation: cue("v.mountPropagation"),
					},
					name: cue("v.name"),
				}),
			],
			[Let("volumesList")]: [
				each(Clause("if vm != _|_ if vm.pvc != _|_ for v in vm.pvc"), {
					name: cue("v.name"),
					persistentVolumeClaim: {
						claimName: cue("v.claimName"),
					},
				}),
				each(Clause("if vm != _|_ if vm.configMap != _|_ for v in vm.configMap"), {
					name: cue("v.name"),
					configMap: {
						defaultMode: cue("v.defaultMode"),
						name: cue("v.cmName"),
						[If(cue("v.items").isSet())]: {
							items: cue("v.items"),
						},
					},
				}),
				each(Clause("if vm != _|_ if vm.secret != _|_ for v in vm.secret"), {
					name: cue("v.name"),
					secret: {
						defaultMode: cue("v.defaultMode"),
						secretName: cue("v.secretName"),
						[If(cue("v.items").isSet())]: {
							items: cue("v.items"),
						},
					},
				}),
				each(Clause("if vm != _|_ if vm.emptyDir != _|_ for v in vm.emptyDir"), {
					name: cue("v.name"),
					emptyDir: {
						medium: cue("v.medium"),
					},
				}),
				each(Clause("if vm != _|_ if vm.hostPath != _|_ for v in vm.hostPath"), {
					name: cue("v.name"),
					hostPath: {
						path: cue("v.path"),
					},
				}),
			],
			// The first volume of each name wins.
			[Let("podVolumes")]: cue(String.raw`[
	for i, vi in volumesList if len([for j, vj in volumesList if j < i && vj.name == vi.name {vj}]) == 0 {vi},
]`),
			[Let("legacy")]: and(p.volumes.isSet(), not(p.volumeMounts.isSet())),
			_pod: {
				metadata: {
					labels: cue(String.raw`{
	if params.labels.value != _|_ {
		params.labels.value
	}
	"app.oam.dev/name":      context.appName
	"app.oam.dev/component": context.name
}`),
					[If(p.annotations.isSet())]: {
						annotations: p.annotations,
					},
				},
				spec: {
					containers: [
						{
							name: ctx.name,
							image: p.image,
							[If(p.imagePullPolicy.isSet())]: {
								imagePullPolicy: p.imagePullPolicy,
							},
							[If(p.cmd.isSet())]: {
								command: p.cmd,
							},
							[If(p.env.isSet())]: {
								env: p.env,
							},
							[If(p.cpu.isSet())]: {
								resources: {
									requests: {
										cpu: p.cpu,
									},
									limits: {
										cpu: cue("[if params.limit.value.cpu != _|_ {params.limit.value.cpu}, params.cpu.value][0]"),
									},
								},
							},
							[If(p.memory.isSet())]: {
								resources: {
									requests: {
										memory: p.memory,
									},
									limits: {
										memory: cue("[if params.limit.value.memory != _|_ {params.limit.value.memory}, params.memory.value][0]"),
									},
								},
							},
							[If(cue("legacy"))]: {
								volumeMounts: [
									each(For("v", p.volumes), {
										mountPath: cue("v.mountPath"),
										name: cue("v.name"),
									}),
								],
							},
							[If(p.volumeMounts.isSet())]: {
								volumeMounts: cue("mounts"),
							},
							[If(p.livenessProbe.isSet())]: {
								livenessProbe: p.livenessProbe,
							},
							[If(p.readinessProbe.isSet())]: {
								readinessProbe: p.readinessProbe,
							},
						},
					],
					[If(p.imagePullSecrets.isSet())]: {
						imagePullSecrets: [
							each(For("v", p.imagePullSecrets), {
								name: cue("v"),
							}),
						],
					},
					[If(cue("legacy"))]: {
						volumes: [
							each(For("v", p.volumes), {
								name: cue("v.name"),
								[If(eq(cue("v.type"), "pvc"))]: {
									persistentVolumeClaim: {
										claimName: cue("v.claimName"),
									},
								},
								[If(eq(cue("v.type"), "configMap"))]: {
									configMap: {
										defaultMode: cue("v.defaultMode"),
										name: cue("v.cmName"),
										[If(cue("v.items").isSet())]: {
											items: cue("v.items"),
										},
									},
								},
								[If(eq(cue("v.type"), "secret"))]: {
									secret: {
										defaultMode: cue("v.defaultMode"),
										secretName: cue("v.secretName"),
										[If(cue("v.items").isSet())]: {
											items: cue("v.items"),
										},
									},
								},
								[If(eq(cue("v.type"), "emptyDir"))]: {
									emptyDir: {
										medium: cue("v.medium"),
									},
								},
							}),
						],
					},
					[If(p.volumeMounts.isSet())]: {
						volumes: cue("podVolumes"),
					},
				},
			},
		}),
		"#ProbeBase": {
			[Doc("exec?")]: "+usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.",
			"exec?": {
				[Doc("command")]: "+usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.",
				command: cue("[...string]"),
			},
			[Doc("tcpSocket?")]: "+usage=Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute.",
			"tcpSocket?": {
				[Doc("port")]: "+usage=The TCP socket within the container that should be probed to assess container health.",
				port: cue("int"),
			},
			[Doc("initialDelaySeconds")]: "+usage=Number of seconds after the container is started before the first probe is initiated.",
			initialDelaySeconds: cue("*0 | int"),
			[Doc("periodSeconds")]: "+usage=How often, in seconds, to execute the probe.",
			periodSeconds: cue("*10 | int"),
			[Doc("timeoutSeconds")]: "+usage=Number of seconds after which the probe times out.",
			timeoutSeconds: cue("*1 | int"),
			[Doc("successThreshold")]: "+usage=Minimum consecutive successes for the probe to be considered successful after having failed.",
			successThreshold: cue("*1 | int"),
			[Doc("failureThreshold")]: "+usage=Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe).",
			failureThreshold: cue("*3 | int"),
		},
		"#HTTPGet": {
			[Doc("path")]: "+usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.",
			path: cue("string"),
			[Doc("port")]: "+usage=The TCP socket within the container to which the HTTP GET request should be directed.",
			port: cue("int"),
			"httpHeaders?": cue(String.raw`[...{
	name:  string
	value: string
}]`),
		},
		// #HealthProbe is the probe of a job's container.
		"#HealthProbe": cue(String.raw`{
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: #HTTPGet
}`),
		"#Env": cue(String.raw`[...{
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
}]`),
		"#Items": cue(String.raw`[...{
	key:  string
	path: string
	mode: *511 | int
}]`),
		"#VolumeMounts": {
			[Doc("pvc?")]: "+usage=Mount PVC type volume",
			"pvc?": cue(String.raw`[...{
	name:      string
	mountPath: string
	subPath?:  string
	// +usage=The name of the PVC
	claimName: string
}]`),
			[Doc("configMap?")]: "+usage=Mount ConfigMap type volume",
			"configMap?": cue(String.raw`[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	cmName:      string
	items?:      #Items
}]`),
			[Doc("secret?")]: "+usage=Mount Secret type volume",
			"secret?": cue(String.raw`[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	secretName:  string
	items?:      #Items
}]`),
			[Doc("emptyDir?")]: "+usage=Mount EmptyDir type volume",
			"emptyDir?": cue(String.raw`[...{
	name:      string
	mountPath: string
	subPath?:  string
	medium:    *"" | "Memory"
}]`),
			[Doc("hostPath?")]: "+usage=Mount HostPath type volume",
			"hostPath?": cue(String.raw`[...{
	name:      string
	mountPath: string
	subPath?:  string
	path:      string
}]`),
		},
		"#LegacyVolumes": cue(String.raw`[...{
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
}]`),
		"#HostAliases": cue(String.raw`[...{
	ip: string
	hostnames: [...string]
}]`),
		// #PodParams are the parameters every workload component shares; the probe and
		// volumeMounts types differ, so each mixin sets them.
		"#PodParams": all(cue("definition.#Params"), {
			labels: {
				type: cue(String.raw`{
	[string]: string
}`),
				description: "Specify the labels in the workload",
			},
			annotations: {
				type: cue(String.raw`{
	[string]: string
}`),
				description: "Specify the annotations in the workload",
			},
			image: {
				type: cue("string"),
				required: true,
				short: "i",
				description: "Which image would you like to use for your service",
			},
			imagePullPolicy: {
				type: cue("\"Always\" | \"Never\" | \"IfNotPresent\""),
				description: "Specify image pull policy for your service",
			},
			imagePullSecrets: {
				type: cue("[...string]"),
				description: "Specify image pull secrets for your service",
			},
			cmd: {
				type: cue("[...string]"),
				description: "Commands to run in the container",
			},
			env: {
				type: cue("#Env"),
				description: "Define arguments by using environment variables",
			},
			cpu: {
				type: cue("string"),
				description: "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)",
			},
			memory: {
				type: cue("string"),
				description: "Specifies the attributes of the memory resource required for the container.",
			},
			volumes: {
				type: cue("#LegacyVolumes"),
				description: "Deprecated field, use volumeMounts instead.",
			},
			livenessProbe: {
				description: "Instructions for assessing whether the container is alive.",
			},
			readinessProbe: {
				description: "Instructions for assessing whether the container is in a suitable state to serve traffic.",
			},
		}),
	},
	spec: all(cue("_Pod"), {
		// The resource is a CronJob, checked field by field.
		workload: {
			resource: all(cue("k8s.#CronJob"), {
				[If(cue("context.clusterVersion.minor \u003c 25"))]: {
					apiVersion: "batch/v1beta1",
				},
				[If(cue("context.clusterVersion.minor \u003e= 25"))]: {
					apiVersion: "batch/v1",
				},
				kind: "CronJob",
				spec: {
					schedule: p.schedule,
					concurrencyPolicy: p.concurrencyPolicy,
					suspend: p.suspend,
					successfulJobsHistoryLimit: p.successfulJobsHistoryLimit,
					failedJobsHistoryLimit: p.failedJobsHistoryLimit,
					[If(p.startingDeadlineSeconds.isSet())]: {
						startingDeadlineSeconds: p.startingDeadlineSeconds,
					},
					jobTemplate: {
						metadata: cue("_pod.metadata"),
						spec: {
							parallelism: p.count,
							completions: p.count,
							[If(p.ttlSecondsAfterFinished.isSet())]: {
								ttlSecondsAfterFinished: p.ttlSecondsAfterFinished,
							},
							[If(p.activeDeadlineSeconds.isSet())]: {
								activeDeadlineSeconds: p.activeDeadlineSeconds,
							},
							backoffLimit: p.backoffLimit,
							template: cue("_pod"),
						},
					},
				},
			}),
			type: "autodetects.core.oam.dev",
		},
		description: "Describes cron jobs that run code or a script to completion.",
		params: decl({
			"schedule": t.string().describe("Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"),
			"startingDeadlineSeconds": t.int().describe("Specify deadline in seconds for starting the job if it misses scheduled").optional(),
			"suspend": t.bool().describe("suspend subsequent executions").default(false),
			"concurrencyPolicy": t.enum("Allow", "Forbid", "Replace").describe("Specifies how to treat concurrent executions of a Job").default("Allow"),
			"successfulJobsHistoryLimit": t.int().describe("The number of successful finished jobs to retain").default(3),
			"failedJobsHistoryLimit": t.int().describe("The number of failed finished jobs to retain").default(1),
			"count": t.int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
			"restart": t.string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
			"volumeMounts": t.cue("#VolumeMounts").optional(),
			"hostAliases": t.cue("#HostAliases").describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
			"ttlSecondsAfterFinished": t.int().describe("Limits the lifetime of a Job that has finished").optional(),
			"activeDeadlineSeconds": t.int().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
			"backoffLimit": t.int().describe("The number of retries before marking this job failed").default(6),
			"livenessProbe": t.cue("#HealthProbe").optional(),
			"readinessProbe": t.cue("#HealthProbe").optional(),
		}),
		_pod: {
			spec: {
				restartPolicy: p.restart,
				[If(p.hostAliases.isSet())]: {
					hostAliases: [
						each(For("v", p.hostAliases), {
							ip: cue("v.ip"),
							hostnames: cue("v.hostnames"),
						}),
					],
				},
			},
		},
	}),
}));
