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
private val i = local("i")
private val j = local("j")
private val kind = local("kind")
private val legacy = local("legacy")
private val mounts = local("mounts")
private val podVolumes = local("podVolumes")
private val type = local("type")
private val v_ = local("v")
private val vi = local("vi")
private val vj = local("vj")
private val vm = local("vm")
private val volumesList = local("volumesList")

/** cronTask publishes cron-task. */
fun cronTask(): String = defineComponent(
	name = "cron-task",
	imports = listOf("vela/k8s"),
	helpers = obj(
		// _Pod is a workload whose resource carries _pod, the pod template.
		pod to all(componentSchema, obj(
			"params" to podParams,
			Let("vm") to p("volumeMounts"),
			Let("mounts") to arr(
				each(clauses(For("kind", arr(
					"pvc",
					"configMap",
					"secret",
					"emptyDir",
					"hostPath",
				)), If(vm.isSet()), If(at(vm, kind).isSet()), For("v", at(vm, kind))), obj(
					"mountPath" to v_["mountPath"],
					If(v_["subPath"].isSet()) to obj(
						"subPath" to v_["subPath"],
					),
					If(v_["readOnly"].isSet()) to obj(
						"readOnly" to v_["readOnly"],
					),
					If(v_["mountPropagation"].isSet()) to obj(
						"mountPropagation" to v_["mountPropagation"],
					),
					"name" to v_["name"],
				)),
			),
			Let("volumesList") to arr(
				each(clauses(If(vm.isSet()), If(vm["pvc"].isSet()), For("v", vm["pvc"])), obj(
					"name" to v_["name"],
					"persistentVolumeClaim" to obj(
						"claimName" to v_["claimName"],
					),
				)),
				each(clauses(If(vm.isSet()), If(vm["configMap"].isSet()), For("v", vm["configMap"])), obj(
					"name" to v_["name"],
					"configMap" to obj(
						"defaultMode" to v_["defaultMode"],
						"name" to v_["cmName"],
						If(v_["items"].isSet()) to obj(
							"items" to v_["items"],
						),
					),
				)),
				each(clauses(If(vm.isSet()), If(vm["secret"].isSet()), For("v", vm["secret"])), obj(
					"name" to v_["name"],
					"secret" to obj(
						"defaultMode" to v_["defaultMode"],
						"secretName" to v_["secretName"],
						If(v_["items"].isSet()) to obj(
							"items" to v_["items"],
						),
					),
				)),
				each(clauses(If(vm.isSet()), If(vm["emptyDir"].isSet()), For("v", vm["emptyDir"])), obj(
					"name" to v_["name"],
					"emptyDir" to obj(
						"medium" to v_["medium"],
					),
				)),
				each(clauses(If(vm.isSet()), If(vm["hostPath"].isSet()), For("v", vm["hostPath"])), obj(
					"name" to v_["name"],
					"hostPath" to obj(
						"path" to v_["path"],
					),
				)),
			),
			// The first volume of each name wins.
			Let("podVolumes") to arr(
				each(clauses(For("i, vi", volumesList), If(eq(len(arr(
					each(clauses(For("j, vj", volumesList), If(and(lt(j, i), eq(vj["name"], vi["name"])))), vj),
				)), 0))), vi),
			),
			Let("legacy") to and(p("volumes").isSet(), not(p("volumeMounts").isSet())),
			pod_ to obj(
				"metadata" to obj(
					"labels" to obj(
						If(p("labels").isSet()) to obj(
							embed() to p("labels"),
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
								"volumeMounts" to arr(
									each(For("v", p("volumes")), obj(
										"mountPath" to v_["mountPath"],
										"name" to v_["name"],
									)),
								),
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
						"imagePullSecrets" to arr(
							each(For("v", p("imagePullSecrets")), obj(
								"name" to v_,
							)),
						),
					),
					If(legacy) to obj(
						"volumes" to arr(
							each(For("v", p("volumes")), obj(
								"name" to v_["name"],
								If(eq(v_["type"], "pvc")) to obj(
									"persistentVolumeClaim" to obj(
										"claimName" to v_["claimName"],
									),
								),
								If(eq(v_["type"], "configMap")) to obj(
									"configMap" to obj(
										"defaultMode" to v_["defaultMode"],
										"name" to v_["cmName"],
										If(v_["items"].isSet()) to obj(
											"items" to v_["items"],
										),
									),
								),
								If(eq(v_["type"], "secret")) to obj(
									"secret" to obj(
										"defaultMode" to v_["defaultMode"],
										"secretName" to v_["secretName"],
										If(v_["items"].isSet()) to obj(
											"items" to v_["items"],
										),
									),
								),
								If(eq(v_["type"], "emptyDir")) to obj(
									"emptyDir" to obj(
										"medium" to v_["medium"],
									),
								),
							)),
						),
					),
					If(p("volumeMounts").isSet()) to obj(
						"volumes" to podVolumes,
					),
				),
			),
		)),
		probeBase to obj(
			Doc(optional("exec")) to usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			optional("exec") to obj(
				Doc("command") to usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
				"command" to listType(stringType),
			),
			Doc(optional("tcpSocket")) to usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			optional("tcpSocket") to obj(
				Doc("port") to usage("The TCP socket within the container that should be probed to assess container health."),
				"port" to intType,
			),
			Doc("initialDelaySeconds") to usage("Number of seconds after the container is started before the first probe is initiated."),
			"initialDelaySeconds" to intType.default(0),
			Doc("periodSeconds") to usage("How often, in seconds, to execute the probe."),
			"periodSeconds" to intType.default(10),
			Doc("timeoutSeconds") to usage("Number of seconds after which the probe times out."),
			"timeoutSeconds" to intType.default(1),
			Doc("successThreshold") to usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			"successThreshold" to intType.default(1),
			Doc("failureThreshold") to usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
			"failureThreshold" to intType.default(3),
		),
		httpGet to obj(
			Doc("path") to usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
			"path" to stringType,
			Doc("port") to usage("The TCP socket within the container to which the HTTP GET request should be directed."),
			"port" to intType,
			optional("httpHeaders") to listType(obj(
				"name" to stringType,
				"value" to stringType,
			)),
		),
		// #HealthProbe is the probe of a job's container.
		healthProbe to obj(
			embed() to probeBase,
			Doc(optional("httpGet")) to usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			optional("httpGet") to httpGet,
		),
		env to listType(obj(
			Doc("name") to usage("Environment variable name"),
			"name" to stringType,
			Doc(optional("value")) to usage("The value of the environment variable"),
			optional("value") to stringType,
			Doc(optional("valueFrom")) to usage("Specifies a source the value of this var should come from"),
			optional("valueFrom") to obj(
				Doc(optional("secretKeyRef")) to usage("Selects a key of a secret in the pod's namespace"),
				optional("secretKeyRef") to obj(
					Doc("name") to usage("The name of the secret in the pod's namespace to select from"),
					"name" to stringType,
					Doc("key") to usage("The key of the secret to select from. Must be a valid secret key"),
					"key" to stringType,
				),
				Doc(optional("configMapKeyRef")) to usage("Selects a key of a config map in the pod's namespace"),
				optional("configMapKeyRef") to obj(
					Doc("name") to usage("The name of the config map in the pod's namespace to select from"),
					"name" to stringType,
					Doc("key") to usage("The key of the config map to select from. Must be a valid secret key"),
					"key" to stringType,
				),
			),
		)),
		items to listType(obj(
			"key" to stringType,
			"path" to stringType,
			"mode" to intType.default(511),
		)),
		volumeMounts to obj(
			Doc(optional("pvc")) to usage("Mount PVC type volume"),
			optional("pvc") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to stringType,
				Doc("claimName") to usage("The name of the PVC"),
				"claimName" to stringType,
			)),
			Doc(optional("configMap")) to usage("Mount ConfigMap type volume"),
			optional("configMap") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to stringType,
				"defaultMode" to intType.default(420),
				"cmName" to stringType,
				optional("items") to items,
			)),
			Doc(optional("secret")) to usage("Mount Secret type volume"),
			optional("secret") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to stringType,
				"defaultMode" to intType.default(420),
				"secretName" to stringType,
				optional("items") to items,
			)),
			Doc(optional("emptyDir")) to usage("Mount EmptyDir type volume"),
			optional("emptyDir") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to stringType,
				"medium" to oneOf("Memory").default(""),
			)),
			Doc(optional("hostPath")) to usage("Mount HostPath type volume"),
			optional("hostPath") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				optional("subPath") to stringType,
				"path" to stringType,
			)),
		),
		legacyVolumes to listType(obj(
			"name" to stringType,
			"mountPath" to stringType,
			Doc("type") to usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
			"type" to oneOf("pvc", "configMap", "secret").default("emptyDir"),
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
		podParams to all(paramsSchema, obj(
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
					"hostAliases" to arr(
						each(For("v", p("hostAliases")), obj(
							"ip" to v_["ip"],
							"hostnames" to v_["hostnames"],
						)),
					),
				),
			),
		),
	),
	// The resource is a CronJob, checked field by field.
	workload = obj(
		"resource" to all(K8sCronJob, obj(
			If(lt(ctx["clusterVersion"]["minor"], 25)) to obj(
				"apiVersion" to "batch/v1beta1",
			),
			If(ge(ctx["clusterVersion"]["minor"], 25)) to obj(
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
)
