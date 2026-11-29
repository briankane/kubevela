// worker, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val healthProbe = def("HealthProbe")
private val ignore = hidden("ignore")
private val deDupVolumesArray = local("deDupVolumesArray")
private val mountsArray = local("mountsArray")
private val observed = local("observed")
private val out = local("out")
private val ready = local("ready")
private val replicas = local("replicas")
private val type = local("type")
private val updated = local("updated")
private val volumesList = local("volumesList")

/** worker publishes worker. */
fun worker(): String = defineComponent(
	name = "worker",
	helpers = obj(
		healthProbe to obj(
			optional("exec") to marked(obj(
				"command" to marked(listType(stringType)).usage("A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures."),
			)).usage("Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute."),
			optional("httpGet") to marked(obj(
				"path" to marked(stringType).usage("The endpoint, relative to the port, to which the HTTP GET request should be directed."),
				"port" to marked(intType).usage("The TCP socket within the container to which the HTTP GET request should be directed."),
				optional("httpHeaders") to listType(obj(
					"name" to stringType,
					"value" to stringType,
				)),
			)).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			optional("tcpSocket") to marked(obj(
				"port" to marked(intType).usage("The TCP socket within the container that should be probed to assess container health."),
			)).usage("Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute."),
			"initialDelaySeconds" to marked(intType.default(0)).usage("Number of seconds after the container is started before the first probe is initiated."),
			"periodSeconds" to marked(intType.default(10)).usage("How often, in seconds, to execute the probe."),
			"timeoutSeconds" to marked(intType.default(1)).usage("Number of seconds after which the probe times out."),
			"successThreshold" to marked(intType.default(1)).usage("Minimum consecutive successes for the probe to be considered successful after having failed."),
			"failureThreshold" to marked(intType.default(3)).usage("Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe)."),
		),
	),
	more = obj(
		Let("mountsArray") to arr(
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["pvc"].isSet()), listFor(p("volumeMounts")["pvc"], { pvc2 -> obj(
					"mountPath" to pvc2["mountPath"],
					If(pvc2["subPath"].isSet()) to obj(
						"subPath" to pvc2["subPath"],
					),
					"name" to pvc2["name"],
				) })),
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["configMap"].isSet()), listFor(p("volumeMounts")["configMap"], { configMap2 -> obj(
					"mountPath" to configMap2["mountPath"],
					If(configMap2["subPath"].isSet()) to obj(
						"subPath" to configMap2["subPath"],
					),
					"name" to configMap2["name"],
				) })),
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["secret"].isSet()), listFor(p("volumeMounts")["secret"], { secret2 -> obj(
					"mountPath" to secret2["mountPath"],
					If(secret2["subPath"].isSet()) to obj(
						"subPath" to secret2["subPath"],
					),
					"name" to secret2["name"],
				) })),
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["emptyDir"].isSet()), listFor(p("volumeMounts")["emptyDir"], { emptyDir2 -> obj(
					"mountPath" to emptyDir2["mountPath"],
					If(emptyDir2["subPath"].isSet()) to obj(
						"subPath" to emptyDir2["subPath"],
					),
					"name" to emptyDir2["name"],
				) })),
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["hostPath"].isSet()), listFor(p("volumeMounts")["hostPath"], { hostPath2 -> obj(
					"mountPath" to hostPath2["mountPath"],
					If(hostPath2["subPath"].isSet()) to obj(
						"subPath" to hostPath2["subPath"],
					),
					"name" to hostPath2["name"],
				) })),
		),
		Let("volumesList") to arr(
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["pvc"].isSet()), listFor(p("volumeMounts")["pvc"], { pvc2 -> obj(
					"name" to pvc2["name"],
					"persistentVolumeClaim" to obj(
						"claimName" to pvc2["claimName"],
					),
				) })),
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["configMap"].isSet()), listFor(p("volumeMounts")["configMap"], { configMap2 -> obj(
					"name" to configMap2["name"],
					"configMap" to obj(
						"defaultMode" to configMap2["defaultMode"],
						"name" to configMap2["cmName"],
						If(configMap2["items"].isSet()) to obj(
							"items" to configMap2["items"],
						),
					),
				) })),
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["secret"].isSet()), listFor(p("volumeMounts")["secret"], { secret2 -> obj(
					"name" to secret2["name"],
					"secret" to obj(
						"defaultMode" to secret2["defaultMode"],
						"secretName" to secret2["secretName"],
						If(secret2["items"].isSet()) to obj(
							"items" to secret2["items"],
						),
					),
				) })),
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["emptyDir"].isSet()), listFor(p("volumeMounts")["emptyDir"], { emptyDir2 -> obj(
					"name" to emptyDir2["name"],
					"emptyDir" to obj(
						"medium" to emptyDir2["medium"],
					),
				) })),
			onlyIf(and(p("volumeMounts").isSet(), p("volumeMounts")["hostPath"].isSet()), listFor(p("volumeMounts")["hostPath"], { hostPath2 -> obj(
					"name" to hostPath2["name"],
					"hostPath" to obj(
						"path" to hostPath2["path"],
					),
				) })),
		),
		Let("deDupVolumesArray") to listFor(listForKV(volumesList, { key_, volumesList2 -> obj(
				spread(objForKV(volumesList, { key2, volumesList3 -> onlyIf(and(lt(key2, key_), eq(volumesList2["name"], volumesList3["name"])), obj(
						ignore to true,
					)) })),
				spread(volumesList2),
			) }), { item -> onlyIf(item["_ignore"].isUnset(), item) }),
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
			"name" to marked(stringType).usage("Environment variable name"),
			optional("value") to marked(stringType).usage("The value of the environment variable"),
			optional("valueFrom") to marked(obj(
				optional("fieldRef") to marked(obj(
					"fieldPath" to marked(stringType).usage("Path of the field to select, such as metadata.namespace"),
					optional("apiVersion") to marked(stringType).usage("Version of the schema the fieldPath is written in, v1 by default"),
				)).usage("Selects a field of the pod, such as metadata.name or status.podIP"),
				optional("resourceFieldRef") to marked(obj(
					"resource" to marked(stringType).usage("The resource to select, such as limits.cpu or requests.memory"),
					optional("containerName") to marked(stringType).usage("Container to read the resource from, this container by default"),
					optional("divisor") to marked(oneOf(stringType, intType)).usage("Unit the value is expressed in, such as 1Mi, 1 by default"),
				)).usage("Selects a resource limit or request of a container, such as limits.memory"),
				optional("secretKeyRef") to marked(obj(
					"name" to marked(stringType).usage("The name of the secret in the pod's namespace to select from"),
					"key" to marked(stringType).usage("The key of the secret to select from. Must be a valid secret key"),
				)).usage("Selects a key of a secret in the pod's namespace"),
				optional("configMapKeyRef") to marked(obj(
					"name" to marked(stringType).usage("The name of the config map in the pod's namespace to select from"),
					"key" to marked(stringType).usage("The key of the config map to select from. Must be a valid secret key"),
				)).usage("Selects a key of a config map in the pod's namespace"),
			)).usage("Specifies a source the value of this var should come from"),
		))).describe("Define arguments by using environment variables").optional(),
		"cpu" to t.string().describe("Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)").optional(),
		"memory" to t.string().describe("Specifies the attributes of the memory resource required for the container.").optional(),
		"volumeMounts" to paramOf(obj(
			optional("pvc") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"claimName" to marked(stringType).usage("The name of the PVC"),
			))).usage("Mount PVC type volume"),
			optional("configMap") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"defaultMode" to intType.default(420),
				"cmName" to stringType,
				optional("items") to listType(obj(
					"key" to stringType,
					"path" to stringType,
					"mode" to intType.default(511),
				)),
			))).usage("Mount ConfigMap type volume"),
			optional("secret") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"defaultMode" to intType.default(420),
				"secretName" to stringType,
				optional("items") to listType(obj(
					"key" to stringType,
					"path" to stringType,
					"mode" to intType.default(511),
				)),
			))).usage("Mount Secret type volume"),
			optional("emptyDir") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"medium" to oneOf("Memory").default(""),
			))).usage("Mount EmptyDir type volume"),
			optional("hostPath") to marked(listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"path" to stringType,
			))).usage("Mount HostPath type volume"),
		)).optional(),
		"volumes" to paramOf(listType(obj(
			"name" to stringType,
			"mountPath" to stringType,
			"type" to marked(oneOf("pvc", "configMap", "secret").default("emptyDir")).usage("Specify volume type, options: \"pvc\",\"configMap\",\"secret\",\"emptyDir\", default to emptyDir"),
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
		Let("ready") to orElse(out["status", "readyReplicas"], 0),
		Let("updated") to orElse(out["status", "updatedReplicas"], 0),
		Let("replicas") to orElse(out["status", "replicas"], 0),
		Let("observed") to orElse(out["status", "observedGeneration"], 0),
		"healthy" to and(and(and(eq(out["spec", "replicas"], ready), eq(out["spec", "replicas"], updated)), eq(out["spec", "replicas"], replicas)), ge(observed, out["metadata", "generation"])),
		"message" to fmt("Ready:{}/{}", ready, out["spec", "replicas"]),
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
								If(and(p("volumes").isSet(), p("volumeMounts").isUnset())) to obj(
									"volumeMounts" to listFor(p("volumes"), { volume -> obj(
											"mountPath" to volume["mountPath"],
											"name" to volume["name"],
										) }),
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
							"imagePullSecrets" to listFor(p("imagePullSecrets"), { imagePullSecret -> obj(
									"name" to imagePullSecret,
								) }),
						),
						If(and(p("volumes").isSet(), p("volumeMounts").isUnset())) to obj(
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
							"volumes" to deDupVolumesArray,
						),
					),
				),
			),
		)),
	),
)
