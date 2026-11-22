// cron-task, generated from its CUE by structured.GenerateSDK.
import { all, and, at, call, Clause, clauses, componentSchema, context, cue, decl, def, Doc, each, embed, enumType, eq, For, ge, hidden, If, intType, labelAppComponent, labelAppName, len, Let, listType, local, lt, mapType, ne, not, oneOf, optional, or, orElse, paramOf, paramRefs, paramsSchema, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";
import { k8s } from "../../ts/workload";

const p = paramRefs();
const ctx = context();
const env = def("Env");
const httpGet = def("HTTPGet");
const healthProbe = def("HealthProbe");
const hostAliases = def("HostAliases");
const items = def("Items");
const legacyVolumes = def("LegacyVolumes");
const podParams = def("PodParams");
const probeBase = def("ProbeBase");
const volumeMounts = def("VolumeMounts");
const pod = hidden("Pod");
const pod_ = hidden("pod");
const i = local("i");
const j = local("j");
const kind = local("kind");
const legacy = local("legacy");
const mounts = local("mounts");
const podVolumes = local("podVolumes");
const type = local("type");
const v = local("v");
const vi = local("vi");
const vj = local("vj");
const vm = local("vm");
const volumesList = local("volumesList");

console.log(defineComponent({
	name: "cron-task",
	imports: ["vela/k8s"],
	helpers: {
		// _Pod is a workload whose resource carries _pod, the pod template.
		[pod]: all(componentSchema, {
			params: podParams,
			[Let("vm")]: p.volumeMounts,
			[Let("mounts")]: [
				each(clauses(For("kind", [
					"pvc",
					"configMap",
					"secret",
					"emptyDir",
					"hostPath",
				]), If(vm.isSet()), If(at(vm, kind).isSet()), For("v", at(vm, kind))), {
					mountPath: v.mountPath,
					[If(v.subPath.isSet())]: {
						subPath: v.subPath,
					},
					[If(v.readOnly.isSet())]: {
						readOnly: v.readOnly,
					},
					[If(v.mountPropagation.isSet())]: {
						mountPropagation: v.mountPropagation,
					},
					name: v.name,
				}),
			],
			[Let("volumesList")]: [
				each(clauses(If(vm.isSet()), If(vm.pvc.isSet()), For("v", vm.pvc)), {
					name: v.name,
					persistentVolumeClaim: {
						claimName: v.claimName,
					},
				}),
				each(clauses(If(vm.isSet()), If(vm.configMap.isSet()), For("v", vm.configMap)), {
					name: v.name,
					configMap: {
						defaultMode: v.defaultMode,
						name: v.cmName,
						[If(v.items.isSet())]: {
							items: v.items,
						},
					},
				}),
				each(clauses(If(vm.isSet()), If(vm.secret.isSet()), For("v", vm.secret)), {
					name: v.name,
					secret: {
						defaultMode: v.defaultMode,
						secretName: v.secretName,
						[If(v.items.isSet())]: {
							items: v.items,
						},
					},
				}),
				each(clauses(If(vm.isSet()), If(vm.emptyDir.isSet()), For("v", vm.emptyDir)), {
					name: v.name,
					emptyDir: {
						medium: v.medium,
					},
				}),
				each(clauses(If(vm.isSet()), If(vm.hostPath.isSet()), For("v", vm.hostPath)), {
					name: v.name,
					hostPath: {
						path: v.path,
					},
				}),
			],
			// The first volume of each name wins.
			[Let("podVolumes")]: [
				each(clauses(For("i, vi", volumesList), If(eq(len([
					each(clauses(For("j, vj", volumesList), If(and(lt(j, i), eq(vj.name, vi.name)))), vj),
				]), 0))), vi),
			],
			[Let("legacy")]: and(p.volumes.isSet(), not(p.volumeMounts.isSet())),
			[pod_]: {
				metadata: {
					labels: {
						[If(p.labels.isSet())]: {
							[embed()]: p.labels,
						},
						[labelAppName]: ctx.appName,
						[labelAppComponent]: ctx.name,
					},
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
										cpu: orElse(p.limit.cpu, p.cpu),
									},
								},
							},
							[If(p.memory.isSet())]: {
								resources: {
									requests: {
										memory: p.memory,
									},
									limits: {
										memory: orElse(p.limit.memory, p.memory),
									},
								},
							},
							[If(legacy)]: {
								volumeMounts: [
									each(For("v", p.volumes), {
										mountPath: v.mountPath,
										name: v.name,
									}),
								],
							},
							[If(p.volumeMounts.isSet())]: {
								volumeMounts: mounts,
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
								name: v,
							}),
						],
					},
					[If(legacy)]: {
						volumes: [
							each(For("v", p.volumes), {
								name: v.name,
								[If(eq(v.type, "pvc"))]: {
									persistentVolumeClaim: {
										claimName: v.claimName,
									},
								},
								[If(eq(v.type, "configMap"))]: {
									configMap: {
										defaultMode: v.defaultMode,
										name: v.cmName,
										[If(v.items.isSet())]: {
											items: v.items,
										},
									},
								},
								[If(eq(v.type, "secret"))]: {
									secret: {
										defaultMode: v.defaultMode,
										secretName: v.secretName,
										[If(v.items.isSet())]: {
											items: v.items,
										},
									},
								},
								[If(eq(v.type, "emptyDir"))]: {
									emptyDir: {
										medium: v.medium,
									},
								},
							}),
						],
					},
					[If(p.volumeMounts.isSet())]: {
						volumes: podVolumes,
					},
				},
			},
		}),
		[probeBase]: {
			[Doc(optional("exec"))]: usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			[optional("exec")]: {
				[Doc("command")]: usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
				command: listType(stringType),
			},
			[Doc(optional("tcpSocket"))]: usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			[optional("tcpSocket")]: {
				[Doc("port")]: usage("The TCP socket within the container that should be probed to assess container health."),
				port: intType,
			},
			[Doc("initialDelaySeconds")]: usage("Number of seconds after the container is started before the first probe is initiated."),
			initialDelaySeconds: intType.default(0),
			[Doc("periodSeconds")]: usage("How often, in seconds, to execute the probe."),
			periodSeconds: intType.default(10),
			[Doc("timeoutSeconds")]: usage("Number of seconds after which the probe times out."),
			timeoutSeconds: intType.default(1),
			[Doc("successThreshold")]: usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			successThreshold: intType.default(1),
			[Doc("failureThreshold")]: usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
			failureThreshold: intType.default(3),
		},
		[httpGet]: {
			[Doc("path")]: usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
			path: stringType,
			[Doc("port")]: usage("The TCP socket within the container to which the HTTP GET request should be directed."),
			port: intType,
			[optional("httpHeaders")]: listType({
				name: stringType,
				value: stringType,
			}),
		},
		// #HealthProbe is the probe of a job's container.
		[healthProbe]: {
			[embed()]: probeBase,
			[Doc(optional("httpGet"))]: usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			[optional("httpGet")]: httpGet,
		},
		[env]: listType({
			[Doc("name")]: usage("Environment variable name"),
			name: stringType,
			[Doc(optional("value"))]: usage("The value of the environment variable"),
			[optional("value")]: stringType,
			[Doc(optional("valueFrom"))]: usage("Specifies a source the value of this var should come from"),
			[optional("valueFrom")]: {
				[Doc(optional("secretKeyRef"))]: usage("Selects a key of a secret in the pod's namespace"),
				[optional("secretKeyRef")]: {
					[Doc("name")]: usage("The name of the secret in the pod's namespace to select from"),
					name: stringType,
					[Doc("key")]: usage("The key of the secret to select from. Must be a valid secret key"),
					key: stringType,
				},
				[Doc(optional("configMapKeyRef"))]: usage("Selects a key of a config map in the pod's namespace"),
				[optional("configMapKeyRef")]: {
					[Doc("name")]: usage("The name of the config map in the pod's namespace to select from"),
					name: stringType,
					[Doc("key")]: usage("The key of the config map to select from. Must be a valid secret key"),
					key: stringType,
				},
			},
		}),
		[items]: listType({
			key: stringType,
			path: stringType,
			mode: intType.default(511),
		}),
		[volumeMounts]: {
			[Doc(optional("pvc"))]: usage("Mount PVC type volume"),
			[optional("pvc")]: listType({
				name: stringType,
				mountPath: stringType,
				[optional("subPath")]: stringType,
				[Doc("claimName")]: usage("The name of the PVC"),
				claimName: stringType,
			}),
			[Doc(optional("configMap"))]: usage("Mount ConfigMap type volume"),
			[optional("configMap")]: listType({
				name: stringType,
				mountPath: stringType,
				[optional("subPath")]: stringType,
				defaultMode: intType.default(420),
				cmName: stringType,
				[optional("items")]: items,
			}),
			[Doc(optional("secret"))]: usage("Mount Secret type volume"),
			[optional("secret")]: listType({
				name: stringType,
				mountPath: stringType,
				[optional("subPath")]: stringType,
				defaultMode: intType.default(420),
				secretName: stringType,
				[optional("items")]: items,
			}),
			[Doc(optional("emptyDir"))]: usage("Mount EmptyDir type volume"),
			[optional("emptyDir")]: listType({
				name: stringType,
				mountPath: stringType,
				[optional("subPath")]: stringType,
				medium: oneOf("Memory").default(""),
			}),
			[Doc(optional("hostPath"))]: usage("Mount HostPath type volume"),
			[optional("hostPath")]: listType({
				name: stringType,
				mountPath: stringType,
				[optional("subPath")]: stringType,
				path: stringType,
			}),
		},
		[legacyVolumes]: listType({
			name: stringType,
			mountPath: stringType,
			[Doc("type")]: usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
			type: oneOf("pvc", "configMap", "secret").default("emptyDir"),
			[If(eq(type, "pvc"))]: {
				claimName: stringType,
			},
			[If(eq(type, "configMap"))]: {
				defaultMode: intType.default(420),
				cmName: stringType,
				[optional("items")]: items,
			},
			[If(eq(type, "secret"))]: {
				defaultMode: intType.default(420),
				secretName: stringType,
				[optional("items")]: items,
			},
			[If(eq(type, "emptyDir"))]: {
				medium: oneOf("Memory").default(""),
			},
		}),
		[hostAliases]: listType({
			ip: stringType,
			hostnames: listType(stringType),
		}),
		// #PodParams are the parameters every workload component shares; the probe and
		// volumeMounts types differ, so each mixin sets them.
		[podParams]: all(paramsSchema, {
			labels: {
				type: mapType(stringType),
				description: "Specify the labels in the workload",
			},
			annotations: {
				type: mapType(stringType),
				description: "Specify the annotations in the workload",
			},
			image: {
				type: stringType,
				required: true,
				short: "i",
				description: "Which image would you like to use for your service",
			},
			imagePullPolicy: {
				type: enumType("Always", "Never", "IfNotPresent"),
				description: "Specify image pull policy for your service",
			},
			imagePullSecrets: {
				type: listType(stringType),
				description: "Specify image pull secrets for your service",
			},
			cmd: {
				type: listType(stringType),
				description: "Commands to run in the container",
			},
			env: {
				type: env,
				description: "Define arguments by using environment variables",
			},
			cpu: {
				type: stringType,
				description: "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)",
			},
			memory: {
				type: stringType,
				description: "Specifies the attributes of the memory resource required for the container.",
			},
			volumes: {
				type: legacyVolumes,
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
	with: [pod],
	more: {
		[pod_]: {
			spec: {
				restartPolicy: p.restart,
				[If(p.hostAliases.isSet())]: {
					hostAliases: [
						each(For("v", p.hostAliases), {
							ip: v.ip,
							hostnames: v.hostnames,
						}),
					],
				},
			},
		},
	},
	// The resource is a CronJob, checked field by field.
	workload: {
		resource: all(k8s.CronJob, {
			[If(lt(ctx.clusterVersion.minor, 25))]: {
				apiVersion: "batch/v1beta1",
			},
			[If(ge(ctx.clusterVersion.minor, 25))]: {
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
					metadata: pod_.metadata,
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
						template: pod_,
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
		"volumeMounts": paramOf(volumeMounts).optional(),
		"hostAliases": paramOf(hostAliases).describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
		"ttlSecondsAfterFinished": t.int().describe("Limits the lifetime of a Job that has finished").optional(),
		"activeDeadlineSeconds": t.int().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
		"backoffLimit": t.int().describe("The number of retries before marking this job failed").default(6),
		"livenessProbe": paramOf(healthProbe).optional(),
		"readinessProbe": paramOf(healthProbe).optional(),
	}),
}));
