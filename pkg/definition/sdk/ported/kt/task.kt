// task, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** task publishes task. */
fun task(): String = define(
	kind = "component",
	name = "task",
	helpers = obj(
		"#HealthProbe" to obj(
			Doc("exec?") to "+usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.",
			"exec?" to obj(
				Doc("command") to "+usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.",
				"command" to cue("[...string]"),
			),
			Doc("httpGet?") to "+usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.",
			"httpGet?" to obj(
				Doc("path") to "+usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.",
				"path" to cue("string"),
				Doc("port") to "+usage=The TCP socket within the container to which the HTTP GET request should be directed.",
				"port" to cue("int"),
				"httpHeaders?" to cue("""[...{
	name:  string
	value: string
}]"""),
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
	),
	spec = obj(
		"description" to "Describes jobs that run code or a script to completion.",
		"params" to decl(obj(
			"labels" to t.cue("""{
	[string]: string
}""").describe("Specify the labels in the workload").optional(),
			"annotations" to t.cue("""{
	[string]: string
}""").describe("Specify the annotations in the workload").optional(),
			"count" to t.int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
			"image" to t.string().describe("Which image would you like to use for your service").short("i"),
			"imagePullPolicy" to t.enum("Always", "Never", "IfNotPresent").describe("Specify image pull policy for your service").optional(),
			"imagePullSecrets" to t.list(t.string()).describe("Specify image pull secrets for your service").optional(),
			"restart" to t.string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
			"cmd" to t.list(t.string()).describe("Commands to run in the container").optional(),
			"env" to t.cue("""[...{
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
}]""").describe("Define arguments by using environment variables").optional(),
			"cpu" to t.string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
			"memory" to t.string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
			"volumes" to t.cue("""[...{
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
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}
	if type == "secret" {
		defaultMode: *420 | int
		secretName:  string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}
	if type == "emptyDir" {
		medium: *"" | "Memory"
	}
}]""").describe("Declare volumes and volumeMounts").optional(),
			"livenessProbe" to t.cue("#HealthProbe").describe("Instructions for assessing whether the container is alive.").optional(),
			"readinessProbe" to t.cue("#HealthProbe").describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		)),
		// Healthy once every parallel pod has succeeded.
		"status" to obj(
			Let("st") to ctx["output"]["status"],
			Let("active") to cue("[if st.active != _|_ {st.active}, 0][0]"),
			Let("failed") to cue("[if st.failed != _|_ {st.failed}, 0][0]"),
			Let("succeeded") to cue("[if st.succeeded != _|_ {st.succeeded}, 0][0]"),
			"healthy" to eq(cue("succeeded"), ctx["output"]["spec"]["parallelism"]),
			"message" to cue("\"Active/Failed/Succeeded:\\(active)/\\(failed)/\\(succeeded)\""),
		),
		"workload" to obj(
			"definition" to obj(
				"apiVersion" to "batch/v1",
				"kind" to "Job",
			),
			"type" to "jobs.batch",
			"resource" to obj(
				"apiVersion" to "batch/v1",
				"kind" to "Job",
				"metadata" to obj(
					"name" to cue("\"\\(context.appName)-\\(context.name)\""),
				),
				"spec" to obj(
					"parallelism" to p("count"),
					"completions" to p("count"),
					"template" to obj(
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
							"restartPolicy" to p("restart"),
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
											"limits" to obj(
												"cpu" to p("cpu"),
											),
											"requests" to obj(
												"cpu" to p("cpu"),
											),
										),
									),
									If(p("memory").isSet()) to obj(
										"resources" to obj(
											"limits" to obj(
												"memory" to p("memory"),
											),
											"requests" to obj(
												"memory" to p("memory"),
											),
										),
									),
									If(p("livenessProbe").isSet()) to obj(
										"livenessProbe" to p("livenessProbe"),
									),
									If(p("readinessProbe").isSet()) to obj(
										"readinessProbe" to p("readinessProbe"),
									),
									If(p("volumes").isSet()) to obj(
										"volumeMounts" to arr(
											each(For("v", p("volumes")), obj(
												"mountPath" to cue("v.mountPath"),
												"name" to cue("v.name"),
											)),
										),
									),
								),
							),
							If(p("volumes").isSet()) to obj(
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
							If(p("imagePullSecrets").isSet()) to obj(
								"imagePullSecrets" to arr(
									each(For("v", p("imagePullSecrets")), obj(
										"name" to cue("v"),
									)),
								),
							),
						),
					),
				),
			),
		),
	),
)
