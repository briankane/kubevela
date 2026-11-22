// cron-task, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** cronTask publishes cron-task. */
fun cronTask(): String = define(
	kind = "component",
	name = "cron-task",
	imports = listOf("vela/k8s"),
	helpers = obj(
		// _Pod is a workload whose resource carries _pod, the pod template.
		"_Pod" to all(cue("definition.#Component"), obj(
			"params" to cue("#PodParams"),
			Let("vm") to p("volumeMounts"),
			Let("mounts") to arr(
				each(Clause("for kind in [\"pvc\", \"configMap\", \"secret\", \"emptyDir\", \"hostPath\"] if vm != _|_ if vm[kind] != _|_ for v in vm[kind]"), obj(
					"mountPath" to cue("v.mountPath"),
					If(cue("v.subPath").isSet()) to obj(
						"subPath" to cue("v.subPath"),
					),
					If(cue("v.readOnly").isSet()) to obj(
						"readOnly" to cue("v.readOnly"),
					),
					If(cue("v.mountPropagation").isSet()) to obj(
						"mountPropagation" to cue("v.mountPropagation"),
					),
					"name" to cue("v.name"),
				)),
			),
			Let("volumesList") to arr(
				each(Clause("if vm != _|_ if vm.pvc != _|_ for v in vm.pvc"), obj(
					"name" to cue("v.name"),
					"persistentVolumeClaim" to obj(
						"claimName" to cue("v.claimName"),
					),
				)),
				each(Clause("if vm != _|_ if vm.configMap != _|_ for v in vm.configMap"), obj(
					"name" to cue("v.name"),
					"configMap" to obj(
						"defaultMode" to cue("v.defaultMode"),
						"name" to cue("v.cmName"),
						If(cue("v.items").isSet()) to obj(
							"items" to cue("v.items"),
						),
					),
				)),
				each(Clause("if vm != _|_ if vm.secret != _|_ for v in vm.secret"), obj(
					"name" to cue("v.name"),
					"secret" to obj(
						"defaultMode" to cue("v.defaultMode"),
						"secretName" to cue("v.secretName"),
						If(cue("v.items").isSet()) to obj(
							"items" to cue("v.items"),
						),
					),
				)),
				each(Clause("if vm != _|_ if vm.emptyDir != _|_ for v in vm.emptyDir"), obj(
					"name" to cue("v.name"),
					"emptyDir" to obj(
						"medium" to cue("v.medium"),
					),
				)),
				each(Clause("if vm != _|_ if vm.hostPath != _|_ for v in vm.hostPath"), obj(
					"name" to cue("v.name"),
					"hostPath" to obj(
						"path" to cue("v.path"),
					),
				)),
			),
			// The first volume of each name wins.
			Let("podVolumes") to cue("""[
	for i, vi in volumesList if len([for j, vj in volumesList if j < i && vj.name == vi.name {vj}]) == 0 {vi},
]"""),
			Let("legacy") to and(p("volumes").isSet(), not(p("volumeMounts").isSet())),
			"_pod" to obj(
				"metadata" to obj(
					"labels" to cue("""{
	if params.labels.value != _|_ {
		params.labels.value
	}
	"app.oam.dev/name":      context.appName
	"app.oam.dev/component": context.name
}"""),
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
										"cpu" to cue("[if params.limit.value.cpu != _|_ {params.limit.value.cpu}, params.cpu.value][0]"),
									),
								),
							),
							If(p("memory").isSet()) to obj(
								"resources" to obj(
									"requests" to obj(
										"memory" to p("memory"),
									),
									"limits" to obj(
										"memory" to cue("[if params.limit.value.memory != _|_ {params.limit.value.memory}, params.memory.value][0]"),
									),
								),
							),
							If(cue("legacy")) to obj(
								"volumeMounts" to arr(
									each(For("v", p("volumes")), obj(
										"mountPath" to cue("v.mountPath"),
										"name" to cue("v.name"),
									)),
								),
							),
							If(p("volumeMounts").isSet()) to obj(
								"volumeMounts" to cue("mounts"),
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
								"name" to cue("v"),
							)),
						),
					),
					If(cue("legacy")) to obj(
						"volumes" to arr(
							each(For("v", p("volumes")), obj(
								"name" to cue("v.name"),
								If(eq(cue("v.type"), "pvc")) to obj(
									"persistentVolumeClaim" to obj(
										"claimName" to cue("v.claimName"),
									),
								),
								If(eq(cue("v.type"), "configMap")) to obj(
									"configMap" to obj(
										"defaultMode" to cue("v.defaultMode"),
										"name" to cue("v.cmName"),
										If(cue("v.items").isSet()) to obj(
											"items" to cue("v.items"),
										),
									),
								),
								If(eq(cue("v.type"), "secret")) to obj(
									"secret" to obj(
										"defaultMode" to cue("v.defaultMode"),
										"secretName" to cue("v.secretName"),
										If(cue("v.items").isSet()) to obj(
											"items" to cue("v.items"),
										),
									),
								),
								If(eq(cue("v.type"), "emptyDir")) to obj(
									"emptyDir" to obj(
										"medium" to cue("v.medium"),
									),
								),
							)),
						),
					),
					If(p("volumeMounts").isSet()) to obj(
						"volumes" to cue("podVolumes"),
					),
				),
			),
		)),
		"#ProbeBase" to obj(
			Doc("exec?") to "+usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.",
			"exec?" to obj(
				Doc("command") to "+usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.",
				"command" to cue("[...string]"),
			),
			Doc("tcpSocket?") to "+usage=Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute.",
			"tcpSocket?" to obj(
				Doc("port") to "+usage=The TCP socket within the container that should be probed to assess container health.",
				"port" to cue("int"),
			),
			Doc("initialDelaySeconds") to "+usage=Number of seconds after the container is started before the first probe is initiated.",
			"initialDelaySeconds" to cue("*0 | int"),
			Doc("periodSeconds") to "+usage=How often, in seconds, to execute the probe.",
			"periodSeconds" to cue("*10 | int"),
			Doc("timeoutSeconds") to "+usage=Number of seconds after which the probe times out.",
			"timeoutSeconds" to cue("*1 | int"),
			Doc("successThreshold") to "+usage=Minimum consecutive successes for the probe to be considered successful after having failed.",
			"successThreshold" to cue("*1 | int"),
			Doc("failureThreshold") to "+usage=Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe).",
			"failureThreshold" to cue("*3 | int"),
		),
		"#HTTPGet" to obj(
			Doc("path") to "+usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.",
			"path" to cue("string"),
			Doc("port") to "+usage=The TCP socket within the container to which the HTTP GET request should be directed.",
			"port" to cue("int"),
			"httpHeaders?" to cue("""[...{
	name:  string
	value: string
}]"""),
		),
		// #HealthProbe is the probe of a job's container.
		"#HealthProbe" to cue("""{
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: #HTTPGet
}"""),
		"#Env" to cue("""[...{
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
}]"""),
		"#Items" to cue("""[...{
	key:  string
	path: string
	mode: *511 | int
}]"""),
		"#VolumeMounts" to obj(
			Doc("pvc?") to "+usage=Mount PVC type volume",
			"pvc?" to cue("""[...{
	name:      string
	mountPath: string
	subPath?:  string
	// +usage=The name of the PVC
	claimName: string
}]"""),
			Doc("configMap?") to "+usage=Mount ConfigMap type volume",
			"configMap?" to cue("""[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	cmName:      string
	items?:      #Items
}]"""),
			Doc("secret?") to "+usage=Mount Secret type volume",
			"secret?" to cue("""[...{
	name:        string
	mountPath:   string
	subPath?:    string
	defaultMode: *420 | int
	secretName:  string
	items?:      #Items
}]"""),
			Doc("emptyDir?") to "+usage=Mount EmptyDir type volume",
			"emptyDir?" to cue("""[...{
	name:      string
	mountPath: string
	subPath?:  string
	medium:    *"" | "Memory"
}]"""),
			Doc("hostPath?") to "+usage=Mount HostPath type volume",
			"hostPath?" to cue("""[...{
	name:      string
	mountPath: string
	subPath?:  string
	path:      string
}]"""),
		),
		"#LegacyVolumes" to cue("""[...{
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
}]"""),
		"#HostAliases" to cue("""[...{
	ip: string
	hostnames: [...string]
}]"""),
		// #PodParams are the parameters every workload component shares; the probe and
		// volumeMounts types differ, so each mixin sets them.
		"#PodParams" to all(cue("definition.#Params"), obj(
			"labels" to obj(
				"type" to cue("""{
	[string]: string
}"""),
				"description" to "Specify the labels in the workload",
			),
			"annotations" to obj(
				"type" to cue("""{
	[string]: string
}"""),
				"description" to "Specify the annotations in the workload",
			),
			"image" to obj(
				"type" to cue("string"),
				"required" to true,
				"short" to "i",
				"description" to "Which image would you like to use for your service",
			),
			"imagePullPolicy" to obj(
				"type" to cue("\"Always\" | \"Never\" | \"IfNotPresent\""),
				"description" to "Specify image pull policy for your service",
			),
			"imagePullSecrets" to obj(
				"type" to cue("[...string]"),
				"description" to "Specify image pull secrets for your service",
			),
			"cmd" to obj(
				"type" to cue("[...string]"),
				"description" to "Commands to run in the container",
			),
			"env" to obj(
				"type" to cue("#Env"),
				"description" to "Define arguments by using environment variables",
			),
			"cpu" to obj(
				"type" to cue("string"),
				"description" to "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)",
			),
			"memory" to obj(
				"type" to cue("string"),
				"description" to "Specifies the attributes of the memory resource required for the container.",
			),
			"volumes" to obj(
				"type" to cue("#LegacyVolumes"),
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
	spec = all(cue("_Pod"), obj(
		// The resource is a CronJob, checked field by field.
		"workload" to obj(
			"resource" to all(cue("k8s.#CronJob"), obj(
				If(cue("context.clusterVersion.minor < 25")) to obj(
					"apiVersion" to "batch/v1beta1",
				),
				If(cue("context.clusterVersion.minor >= 25")) to obj(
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
						"metadata" to cue("_pod.metadata"),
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
							"template" to cue("_pod"),
						),
					),
				),
			)),
			"type" to "autodetects.core.oam.dev",
		),
		"description" to "Describes cron jobs that run code or a script to completion.",
		"params" to decl(obj(
			"schedule" to t.string().describe("Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"),
			"startingDeadlineSeconds" to t.int().describe("Specify deadline in seconds for starting the job if it misses scheduled").optional(),
			"suspend" to t.bool().describe("suspend subsequent executions").default(false),
			"concurrencyPolicy" to t.enum("Allow", "Forbid", "Replace").describe("Specifies how to treat concurrent executions of a Job").default("Allow"),
			"successfulJobsHistoryLimit" to t.int().describe("The number of successful finished jobs to retain").default(3),
			"failedJobsHistoryLimit" to t.int().describe("The number of failed finished jobs to retain").default(1),
			"count" to t.int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
			"restart" to t.string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
			"volumeMounts" to t.cue("#VolumeMounts").optional(),
			"hostAliases" to t.cue("#HostAliases").describe("An optional list of hosts and IPs that will be injected into the pod's hosts file").optional(),
			"ttlSecondsAfterFinished" to t.int().describe("Limits the lifetime of a Job that has finished").optional(),
			"activeDeadlineSeconds" to t.int().describe("The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it").optional(),
			"backoffLimit" to t.int().describe("The number of retries before marking this job failed").default(6),
			"livenessProbe" to t.cue("#HealthProbe").optional(),
			"readinessProbe" to t.cue("#HealthProbe").optional(),
		)),
		"_pod" to obj(
			"spec" to obj(
				"restartPolicy" to p("restart"),
				If(p("hostAliases").isSet()) to obj(
					"hostAliases" to arr(
						each(For("v", p("hostAliases")), obj(
							"ip" to cue("v.ip"),
							"hostnames" to cue("v.hostnames"),
						)),
					),
				),
			),
		),
	)),
)
