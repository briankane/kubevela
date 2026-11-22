// task, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val healthProbe = def("HealthProbe")
private val active = local("active")
private val failed = local("failed")
private val st = local("st")
private val succeeded = local("succeeded")
private val type = local("type")

/** task publishes task. */
fun task(): String = defineComponent(
	name = "task",
	helpers = obj(
		healthProbe to obj(
			Doc(optional("exec")) to usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			optional("exec") to obj(
				Doc("command") to usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
				"command" to listType(stringType),
			),
			Doc(optional("httpGet")) to usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			optional("httpGet") to obj(
				Doc("path") to usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
				"path" to stringType,
				Doc("port") to usage("The TCP socket within the container to which the HTTP GET request should be directed."),
				"port" to intType,
				optional("httpHeaders") to listType(obj(
					"name" to stringType,
					"value" to stringType,
				)),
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
	),
	description = "Describes jobs that run code or a script to completion.",
	params = decl(obj(
		"labels" to paramOf(mapType(stringType)).describe("Specify the labels in the workload").optional(),
		"annotations" to paramOf(mapType(stringType)).describe("Specify the annotations in the workload").optional(),
		"count" to t.int().describe("Specify number of tasks to run in parallel").default(1).short("c"),
		"image" to t.string().describe("Which image would you like to use for your service").short("i"),
		"imagePullPolicy" to t.enum("Always", "Never", "IfNotPresent").describe("Specify image pull policy for your service").optional(),
		"imagePullSecrets" to t.list(t.string()).describe("Specify image pull secrets for your service").optional(),
		"restart" to t.string().describe("Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never.").default("Never"),
		"cmd" to t.list(t.string()).describe("Commands to run in the container").optional(),
		"env" to paramOf(listType(obj(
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
		))).describe("Define arguments by using environment variables").optional(),
		"cpu" to t.string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
		"memory" to t.string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
		"volumes" to paramOf(listType(obj(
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
				optional("items") to listType(obj(
					"key" to stringType,
					"path" to stringType,
					"mode" to intType.default(511),
				)),
			),
			If(eq(type, "secret")) to obj(
				"defaultMode" to intType.default(420),
				"secretName" to stringType,
				optional("items") to listType(obj(
					"key" to stringType,
					"path" to stringType,
					"mode" to intType.default(511),
				)),
			),
			If(eq(type, "emptyDir")) to obj(
				"medium" to oneOf("Memory").default(""),
			),
		))).describe("Declare volumes and volumeMounts").optional(),
		"livenessProbe" to paramOf(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe" to paramOf(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
	)),
	// Healthy once every parallel pod has succeeded.
	status = obj(
		Let("st") to ctx["output"]["status"],
		Let("active") to orElse(st["active"], 0),
		Let("failed") to orElse(st["failed"], 0),
		Let("succeeded") to orElse(st["succeeded"], 0),
		"healthy" to eq(succeeded, ctx["output"]["spec"]["parallelism"]),
		"message" to fmt("Active/Failed/Succeeded:{}/{}/{}", active, failed, succeeded),
	),
	workload = obj(
		"definition" to job(obj()),
		"type" to "jobs.batch",
		"resource" to job(obj(
			"metadata" to obj(
				"name" to fmt("{}-{}", ctx["appName"], ctx["name"]),
			),
			"spec" to obj(
				"parallelism" to p("count"),
				"completions" to p("count"),
				"template" to obj(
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
										listFor(p("volumes"), { v_ -> obj(
												"mountPath" to v_["mountPath"],
												"name" to v_["name"],
											) }),
									),
								),
							),
						),
						If(p("volumes").isSet()) to obj(
							"volumes" to arr(
								listFor(p("volumes"), { v_ -> obj(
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
									) }),
							),
						),
						If(p("imagePullSecrets").isSet()) to obj(
							"imagePullSecrets" to arr(
								listFor(p("imagePullSecrets"), { v_ -> obj(
										"name" to v_,
									) }),
							),
						),
					),
				),
			),
		)),
	),
)
