// cron-task, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.workload.*

private val env = def("Env")
private val httpGet = def("HTTPGet")
private val healthProbe = def("HealthProbe")
private val hostAliases = def("HostAliases")
private val items = def("Items")
private val legacyVolumes = def("LegacyVolumes")
private val podParams = def("PodParams")
private val probeBase = def("ProbeBase")
private val volumeMounts = def("VolumeMounts")
private val pod = hidden("Pod")
private val pod_ = hidden("pod")
private val legacy = local("legacy")
private val mounts = local("mounts")
private val podVolumes = local("podVolumes")
private val type = local("type")
private val vm = local("vm")
private val volumesList = local("volumesList")

/** cronTask publishes cron-task. */
fun cronTask(): String = defineComponent(
	name = "cron-task",
	imports = listOf("vela/k8s"),
	helpers = obj(
		// _Pod is a workload whose resource carries _pod, the pod template.
		pod to componentSchema.with(obj(
			"params" to podParams,
			Let("vm") to p("volumeMounts"),
			Let("mounts") to listFor(arr(
				"pvc",
				"configMap",
				"secret",
				"emptyDir",
				"hostPath",
			), { item -> onlyIf(vm.isSet(), onlyIf(at(vm, item).isSet(), thenFor(at(vm, item), { item2 -> obj(
						"mountPath" to item2["mountPath"],
						If(item2["subPath"].isSet()) to obj(
							"subPath" to item2["subPath"],
						),
						If(item2["readOnly"].isSet()) to obj(
							"readOnly" to item2["readOnly"],
						),
						If(item2["mountPropagation"].isSet()) to obj(
							"mountPropagation" to item2["mountPropagation"],
						),
						"name" to item2["name"],
					) }))) }),
			Let("volumesList") to arr(
				onlyIf(vm.isSet(), onlyIf(vm["pvc"].isSet(), listFor(vm["pvc"], { pvc -> obj(
						"name" to pvc["name"],
						"persistentVolumeClaim" to obj(
							"claimName" to pvc["claimName"],
						),
					) }))),
				onlyIf(vm.isSet(), onlyIf(vm["configMap"].isSet(), listFor(vm["configMap"], { configMap -> obj(
						"name" to configMap["name"],
						"configMap" to obj(
							"defaultMode" to configMap["defaultMode"],
							"name" to configMap["cmName"],
							If(configMap["items"].isSet()) to obj(
								"items" to configMap["items"],
							),
						),
					) }))),
				onlyIf(vm.isSet(), onlyIf(vm["secret"].isSet(), listFor(vm["secret"], { secret -> obj(
						"name" to secret["name"],
						"secret" to obj(
							"defaultMode" to secret["defaultMode"],
							"secretName" to secret["secretName"],
							If(secret["items"].isSet()) to obj(
								"items" to secret["items"],
							),
						),
					) }))),
				onlyIf(vm.isSet(), onlyIf(vm["emptyDir"].isSet(), listFor(vm["emptyDir"], { emptyDir -> obj(
						"name" to emptyDir["name"],
						"emptyDir" to obj(
							"medium" to emptyDir["medium"],
						),
					) }))),
				onlyIf(vm.isSet(), onlyIf(vm["hostPath"].isSet(), listFor(vm["hostPath"], { hostPath -> obj(
						"name" to hostPath["name"],
						"hostPath" to obj(
							"path" to hostPath["path"],
						),
					) }))),
			),
			// The first volume of each name wins.
			Let("podVolumes") to listForKV(volumesList, { key_, volumesList2 -> onlyIf(eq(len(listForKV(volumesList, { key2, volumesList3 -> onlyIf(and(lt(key2, key_), eq(volumesList3["name"], volumesList2["name"])), volumesList3) })), 0), volumesList2) }),
			Let("legacy") to and(p("volumes").isSet(), p("volumeMounts").isUnset()),
			pod_ to obj(
				"metadata" to obj(
					"labels" to obj(
						If(p("labels").isSet()) to obj(
							spread(p("labels")),
						),
						labelAppName to ctx["appName"],
						labelAppComponent to ctx["name"],
					),
					If(p("annotations").isSet()) to obj(
						"annotations" to p("annotations"),
					),
				),
				"spec" to obj(
					"containers" to arr(
						obj(
							"name" to ctx["name"],
							"image" to p("image"),
							If(p("imagePullPolicy").isSet()) to obj(
								"imagePullPolicy" to p("imagePullPolicy"),
							),
							If(p("cmd").isSet()) to obj(
								"command" to p("cmd"),
							),
							If(p("env").isSet()) to obj(
								"env" to p("env"),
							),
							If(p("cpu").isSet()) to obj(
								"resources" to obj(
									"requests" to obj(
										"cpu" to p("cpu"),
									),
									"limits" to obj(
										"cpu" to orElse(p("limit")["cpu"], p("cpu")),
									),
								),
							),
							If(p("memory").isSet()) to obj(
								"resources" to obj(
									"requests" to obj(
										"memory" to p("memory"),
									),
									"limits" to obj(
										"memory" to orElse(p("limit")["memory"], p("memory")),
									),
								),
							),
							If(legacy) to obj(
								"volumeMounts" to listFor(p("volumes"), { volume -> obj(
										"mountPath" to volume["mountPath"],
										"name" to volume["name"],
									) }),
							),
							If(p("volumeMounts").isSet()) to obj(
								"volumeMounts" to mounts,
							),
							If(p("livenessProbe").isSet()) to obj(
								"livenessProbe" to p("livenessProbe"),
							),
							If(p("readinessProbe").isSet()) to obj(
								"readinessProbe" to p("readinessProbe"),
							),
						),
					),
					If(p("imagePullSecrets").isSet()) to obj(
						"imagePullSecrets" to listFor(p("imagePullSecrets"), { imagePullSecret -> obj(
								"name" to imagePullSecret,
							) }),
					),
					If(legacy) to obj(
						"volumes" to listFor(p("volumes"), { volume -> obj(
								"name" to volume["name"],
								If(eq(volume["type"], "pvc")) to obj(
									"persistentVolumeClaim" to obj(
										"claimName" to volume["claimName"],
									),
								),
								If(eq(volume["type"], "configMap")) to obj(
									"configMap" to obj(
										"defaultMode" to volume["defaultMode"],
										"name" to volume["cmName"],
										If(volume["items"].isSet()) to obj(
											"items" to volume["items"],
										),
									),
								),
								If(eq(volume["type"], "secret")) to obj(
									"secret" to obj(
										"defaultMode" to volume["defaultMode"],
										"secretName" to volume["secretName"],
										If(volume["items"].isSet()) to obj(
											"items" to volume["items"],
										),
									),
								),
								If(eq(volume["type"], "emptyDir")) to obj(
									"emptyDir" to obj(
										"medium" to volume["medium"],
									),
								),
							) }),
					),
					If(p("volumeMounts").isSet()) to obj(
						"volumes" to podVolumes,
					),
				),
			),
		)),
		probeBase to obj(
			optional("exec") to marked(obj(
				"command" to marked(listType(stringType)).usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
			)).usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			optional("tcpSocket") to marked(obj(
				"port" to marked(intType).usage("The TCP socket within the container that should be probed to assess container health."),
			)).usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			"initialDelaySeconds" to marked(intType.default(0)).usage("Number of seconds after the container is started before the first probe is initiated."),
			"periodSeconds" to marked(intType.default(10)).usage("How often, in seconds, to execute the probe."),
			"timeoutSeconds" to marked(intType.default(1)).usage("Number of seconds after which the probe times out."),
			"successThreshold" to marked(intType.default(1)).usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			"failureThreshold" to marked(intType.default(3)).usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
		),
		httpGet to obj(
			"path" to marked(stringType).usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
			"port" to marked(intType).usage("The TCP socket within the container to which the HTTP GET request should be directed."),
			optional("httpHeaders") to listType(obj(
				"name" to stringType,
				"value" to stringType,
			)),
		),
		// #HealthProbe is the probe of a job's container.
		healthProbe to obj(
			spread(probeBase),
			optional("httpGet") to marked(httpGet).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
		),
		env to listType(obj(
			"name" to marked(stringType).usage("Environment variable name"),
			optional("value") to marked(stringType).usage("The value of the environment variable"),
			optional("valueFrom") to marked(obj(
				optional("secretKeyRef") to marked(obj(
					"name" to marked(stringType).usage("The name of the secret in the pod's namespace to select from"),
					"key" to marked(stringType).usage("The key of the secret to select from. Must be a valid secret key"),
				)).usage("Selects a key of a secret in the pod's namespace"),
				optional("configMapKeyRef") to marked(obj(
					"name" to marked(stringType).usage("The name of the config map in the pod's namespace to select from"),
					"key" to marked(stringType).usage("The key of the config map to select from. Must be a valid secret key"),
				)).usage("Selects a key of a config map in the pod's namespace"),
			)).usage("Specifies a source the value of this var should come from"),
		)),
		items to listType(obj(
			"key" to stringType,
			"path" to stringType,
			"mode" to intType.default(511),
		)),
		volumeMounts to obj(
			optional("pvc") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to marked(stringType).comment("+ui:advanced"),
				"claimName" to marked(stringType).usage("The name of the PVC"),
			))).usage("Mount PVC type volume"),
			optional("configMap") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to marked(stringType).comment("+ui:advanced"),
				"defaultMode" to marked(intType.default(420)).comment("+ui:advanced"),
				"cmName" to stringType,
				optional("items") to marked(items).comment("+ui:advanced"),
			))).usage("Mount ConfigMap type volume"),
			optional("secret") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to marked(stringType).comment("+ui:advanced"),
				"defaultMode" to marked(intType.default(420)).comment("+ui:advanced"),
				"secretName" to stringType,
				optional("items") to marked(items).comment("+ui:advanced"),
			))).usage("Mount Secret type volume"),
			optional("emptyDir") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to marked(stringType).comment("+ui:advanced"),
				"medium" to oneOf("Memory").default(""),
			))).usage("Mount EmptyDir type volume"),
			optional("hostPath") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to marked(stringType).comment("+ui:advanced"),
				"path" to stringType,
			))).usage("Mount HostPath type volume"),
		),
		legacyVolumes to listType(obj(
			"name" to stringType,
			"mountPath" to stringType,
			"type" to marked(oneOf("pvc", "configMap", "secret").default("emptyDir")).usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
			If(eq(type, "pvc")) to obj(
				"claimName" to stringType,
			),
			If(eq(type, "configMap")) to obj(
				"defaultMode" to intType.default(420),
				"cmName" to stringType,
				optional("items") to items,
			),
			If(eq(type, "secret")) to obj(
				"defaultMode" to intType.default(420),
				"secretName" to stringType,
				optional("items") to items,
			),
			If(eq(type, "emptyDir")) to obj(
				"medium" to oneOf("Memory").default(""),
			),
		)),
		hostAliases to listType(obj(
			"ip" to stringType,
			"hostnames" to listType(stringType),
		)),
		// #PodParams are the parameters every workload component shares; the probe and
		// volumeMounts types differ, so each mixin sets them.
		podParams to paramsSchema.with(obj(
			"labels" to obj(
				"type" to mapType(stringType),
				"description" to "Specify the labels in the workload",
			),
			"annotations" to obj(
				"type" to mapType(stringType),
				"description" to "Specify the annotations in the workload",
			),
			"image" to obj(
				"type" to stringType,
				"required" to true,
				"short" to "i",
				"description" to "Which image would you like to use for your service",
			),
			"imagePullPolicy" to obj(
				"type" to enumType("Always", "Never", "IfNotPresent"),
				"description" to "Specify image pull policy for your service",
			),
			"imagePullSecrets" to obj(
				"type" to listType(stringType),
				"description" to "Specify image pull secrets for your service",
			),
			"cmd" to obj(
				"type" to listType(stringType),
				"description" to "Commands to run in the container",
			),
			"env" to obj(
				"type" to env,
				"description" to "Define arguments by using environment variables",
			),
			"cpu" to obj(
				"type" to stringType,
				"description" to "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)",
			),
			"memory" to obj(
				"type" to stringType,
				"description" to "Specifies the attributes of the memory resource required for the container.",
			),
			"volumes" to obj(
				"type" to legacyVolumes,
				"description" to "Deprecated field, use volumeMounts instead.",
			),
			"livenessProbe" to obj(
				"description" to "Instructions for assessing whether the container is alive.",
			),
			"readinessProbe" to obj(
				"description" to "Instructions for assessing whether the container is in a suitable state to serve traffic.",
			),
		)),
	),
	with = listOf(pod),
	more = obj(
		pod_ to obj(
			"spec" to obj(
				"restartPolicy" to p("restart"),
				If(p("hostAliases").isSet()) to obj(
					"hostAliases" to listFor(p("hostAliases"), { hostAliase -> obj(
							"ip" to hostAliase["ip"],
							"hostnames" to hostAliase["hostnames"],
						) }),
				),
			),
		),
	),
	description = "Describes cron jobs that run code or a script to completion.",
	params = decl(obj(
		"schedule" to t.string().describe("Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"),
		"startingDeadlineSeconds" to t.int().describe("Specify deadline in seconds for starting the job if it misses scheduled").optional(),
		"suspend" to t.bool().describe("suspend subsequent executions").default(false),
		"concurrencyPolicy" to t.enum("Allow", "Forbid", "Replace").describe("Specifies how to treat concurrent executions of a Job").default("Allow"),
		"successfulJobsHistoryLimit" to t.int().describe("The number of successful finished jobs to retain").default(3),
		"failedJobsHistoryLimit" to t.int().describe("The number of failed finished jobs to retain").default(1),
		"count" to t.int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
		"restart" to t.string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
		"volumeMounts" to paramOf(volumeMounts).optional(),
		"hostAliases" to paramOf(hostAliases).describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
		"ttlSecondsAfterFinished" to t.int().describe("Limits the lifetime of a Job that has finished").optional(),
		"activeDeadlineSeconds" to t.int().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
		"backoffLimit" to t.int().describe("The number of retries before marking this job failed").default(6),
		"livenessProbe" to paramOf(healthProbe).optional(),
		"readinessProbe" to paramOf(healthProbe).optional(),
	)),
	// The resource is a CronJob, checked field by field.
	workload = obj(
		"resource" to K8sCronJob.with(obj(
			If(lt(ctx["clusterVersion", "minor"], 25)) to obj(
				"apiVersion" to "batch/v1beta1",
			),
			If(ge(ctx["clusterVersion", "minor"], 25)) to obj(
				"apiVersion" to "batch/v1",
			),
			"kind" to "CronJob",
			"spec" to obj(
				"schedule" to p("schedule"),
				"concurrencyPolicy" to p("concurrencyPolicy"),
				"suspend" to p("suspend"),
				"successfulJobsHistoryLimit" to p("successfulJobsHistoryLimit"),
				"failedJobsHistoryLimit" to p("failedJobsHistoryLimit"),
				If(p("startingDeadlineSeconds").isSet()) to obj(
					"startingDeadlineSeconds" to p("startingDeadlineSeconds"),
				),
				"jobTemplate" to obj(
					"metadata" to pod_["metadata"],
					"spec" to obj(
						"parallelism" to p("count"),
						"completions" to p("count"),
						If(p("ttlSecondsAfterFinished").isSet()) to obj(
							"ttlSecondsAfterFinished" to p("ttlSecondsAfterFinished"),
						),
						If(p("activeDeadlineSeconds").isSet()) to obj(
							"activeDeadlineSeconds" to p("activeDeadlineSeconds"),
						),
						"backoffLimit" to p("backoffLimit"),
						"template" to pod_,
					),
				),
			),
		)),
		"type" to "autodetects.core.oam.dev",
	),
)
