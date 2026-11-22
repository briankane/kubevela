// worker, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val healthProbe = def("HealthProbe")
private val ignore = hidden("ignore")
private val deDupVolumesArray = local("deDupVolumesArray")
private val i = local("i")
private val j = local("j")
private val mountsArray = local("mountsArray")
private val observed = local("observed")
private val out = local("out")
private val ready = local("ready")
private val replicas = local("replicas")
private val type = local("type")
private val updated = local("updated")
private val v_ = local("v")
private val val_ = local("val")
private val vi = local("vi")
private val vj = local("vj")
private val volumesList = local("volumesList")

/** worker publishes worker. */
fun worker(): String = defineComponent(
	name = "worker",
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
	more = obj(
		Let("mountsArray") to arr(
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["pvc"].isSet())), For("v", p("volumeMounts")["pvc"])), obj(
				"mountPath" to v_["mountPath"],
				If(v_["subPath"].isSet()) to obj(
					"subPath" to v_["subPath"],
				),
				"name" to v_["name"],
			)),
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["configMap"].isSet())), For("v", p("volumeMounts")["configMap"])), obj(
				"mountPath" to v_["mountPath"],
				If(v_["subPath"].isSet()) to obj(
					"subPath" to v_["subPath"],
				),
				"name" to v_["name"],
			)),
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["secret"].isSet())), For("v", p("volumeMounts")["secret"])), obj(
				"mountPath" to v_["mountPath"],
				If(v_["subPath"].isSet()) to obj(
					"subPath" to v_["subPath"],
				),
				"name" to v_["name"],
			)),
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["emptyDir"].isSet())), For("v", p("volumeMounts")["emptyDir"])), obj(
				"mountPath" to v_["mountPath"],
				If(v_["subPath"].isSet()) to obj(
					"subPath" to v_["subPath"],
				),
				"name" to v_["name"],
			)),
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["hostPath"].isSet())), For("v", p("volumeMounts")["hostPath"])), obj(
				"mountPath" to v_["mountPath"],
				If(v_["subPath"].isSet()) to obj(
					"subPath" to v_["subPath"],
				),
				"name" to v_["name"],
			)),
		),
		Let("volumesList") to arr(
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["pvc"].isSet())), For("v", p("volumeMounts")["pvc"])), obj(
				"name" to v_["name"],
				"persistentVolumeClaim" to obj(
					"claimName" to v_["claimName"],
				),
			)),
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["configMap"].isSet())), For("v", p("volumeMounts")["configMap"])), obj(
				"name" to v_["name"],
				"configMap" to obj(
					"defaultMode" to v_["defaultMode"],
					"name" to v_["cmName"],
					If(v_["items"].isSet()) to obj(
						"items" to v_["items"],
					),
				),
			)),
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["secret"].isSet())), For("v", p("volumeMounts")["secret"])), obj(
				"name" to v_["name"],
				"secret" to obj(
					"defaultMode" to v_["defaultMode"],
					"secretName" to v_["secretName"],
					If(v_["items"].isSet()) to obj(
						"items" to v_["items"],
					),
				),
			)),
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["emptyDir"].isSet())), For("v", p("volumeMounts")["emptyDir"])), obj(
				"name" to v_["name"],
				"emptyDir" to obj(
					"medium" to v_["medium"],
				),
			)),
			each(clauses(If(and(p("volumeMounts").isSet(), p("volumeMounts")["hostPath"].isSet())), For("v", p("volumeMounts")["hostPath"])), obj(
				"name" to v_["name"],
				"hostPath" to obj(
					"path" to v_["path"],
				),
			)),
		),
		Let("deDupVolumesArray") to arr(
			each(clauses(For("val", arr(
				each(For("i, vi", volumesList), obj(
					clauses(For("j, vj", volumesList), If(and(lt(j, i), eq(vi["name"], vj["name"])))) to obj(
						ignore to true,
					),
					embed() to vi,
				)),
			)), If(not(val_["_ignore"].isSet()))), val_),
		),
	),
	description = "Describes long-running, scalable, containerized services that running at backend. They do NOT have network endpoint to receive external network traffic.",
	labels = obj(
		"ui-hidden" to "true",
	),
	params = decl(obj(
		"image" to t.string().describe("Which image would you like to use for your service").short("i"),
		"imagePullPolicy" to t.string().describe("Specify image pull policy for your service").optional(),
		"imagePullSecrets" to t.list(t.string()).describe("Specify image pull secrets for your service").optional(),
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
		"volumeMounts" to paramOf(obj(
			Doc(optional("pvc")) to usage("Mount PVC type volume"),
			optional("pvc") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				Doc("claimName") to usage("The name of the PVC"),
				"claimName" to stringType,
			)),
			Doc(optional("configMap")) to usage("Mount ConfigMap type volume"),
			optional("configMap") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"defaultMode" to intType.default(420),
				"cmName" to stringType,
				optional("items") to listType(obj(
					"key" to stringType,
					"path" to stringType,
					"mode" to intType.default(511),
				)),
			)),
			Doc(optional("secret")) to usage("Mount Secret type volume"),
			optional("secret") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"defaultMode" to intType.default(420),
				"secretName" to stringType,
				optional("items") to listType(obj(
					"key" to stringType,
					"path" to stringType,
					"mode" to intType.default(511),
				)),
			)),
			Doc(optional("emptyDir")) to usage("Mount EmptyDir type volume"),
			optional("emptyDir") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"medium" to oneOf("Memory").default(""),
			)),
			Doc(optional("hostPath")) to usage("Mount HostPath type volume"),
			optional("hostPath") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"path" to stringType,
			)),
		)).optional(),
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
		))).describe("Deprecated field, use volumeMounts instead.").optional(),
		"livenessProbe" to paramOf(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe" to paramOf(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
	)),
	status = obj(
		Let("out") to ctx["output"],
		Let("ready") to orElse(out["status"]["readyReplicas"], 0),
		Let("updated") to orElse(out["status"]["updatedReplicas"], 0),
		Let("replicas") to orElse(out["status"]["replicas"], 0),
		Let("observed") to orElse(out["status"]["observedGeneration"], 0),
		"healthy" to and(and(and(eq(out["spec"]["replicas"], ready), eq(out["spec"]["replicas"], updated)), eq(out["spec"]["replicas"], replicas)), ge(observed, out["metadata"]["generation"])),
		"message" to fmt("Ready:{}/{}", ready, out["spec"]["replicas"]),
	),
	workload = obj(
		"type" to "deployments.apps",
		"resource" to deployment(obj(
			"spec" to obj(
				"selector" to obj(
					"matchLabels" to obj(
						labelAppComponent to ctx["name"],
					),
				),
				"template" to obj(
					"metadata" to obj(
						"labels" to obj(
							labelAppName to ctx["appName"],
							labelAppComponent to ctx["name"],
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
								If(and(p("volumes").isSet(), not(p("volumeMounts").isSet()))) to obj(
									"volumeMounts" to arr(
										each(For("v", p("volumes")), obj(
											"mountPath" to v_["mountPath"],
											"name" to v_["name"],
										)),
									),
								),
								If(p("volumeMounts").isSet()) to obj(
									"volumeMounts" to mountsArray,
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
						If(and(p("volumes").isSet(), not(p("volumeMounts").isSet()))) to obj(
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
							"volumes" to deDupVolumesArray,
						),
					),
				),
			),
		)),
	),
)
