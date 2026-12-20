// webservice, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.workload.*

private val env = def("Env")
private val httpGet = def("HTTPGet")
private val hostAliases = def("HostAliases")
private val items = def("Items")
private val legacyVolumes = def("LegacyVolumes")
private val podParams = def("PodParams")
private val probeBase = def("ProbeBase")
private val replicaHealth = def("ReplicaHealth")
private val serviceParams = def("ServiceParams")
private val serviceProbe = def("ServiceProbe")
private val volumeMounts = def("VolumeMounts")
private val expose = def("expose")
private val kind = def("kind")
private val pod = hidden("Pod")
private val routed = hidden("Routed")
private val service_ = hidden("Service")
private val exposed = hidden("exposed")
private val pod_ = hidden("pod")
private val auto = local("auto")
private val disabled = local("disabled")
private val legacy = local("legacy")
private val mounts = local("mounts")
private val observed = local("observed")
private val out = local("out")
private val podVolumes = local("podVolumes")
private val portList = local("portList")
private val ready = local("ready")
private val replicas = local("replicas")
private val target = local("target")
private val type = local("type")
private val updated = local("updated")
private val vm = local("vm")
private val volumesList = local("volumesList")

/** webservice publishes webservice. */
fun webservice(): String = defineComponent(
	name = "webservice",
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
		// _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
		// published as the Service #expose.
		service_ to pod.with(obj(
			kind to stringType,
			expose to stringType,
			"params" to serviceParams,
			"workload" to obj(
				"resource" to obj(
					"apiVersion" to "apps/v1",
					"kind" to kind,
					"spec" to obj(
						"selector" to obj(
							"matchLabels" to obj(
								labelAppComponent to ctx["name"],
							),
						),
						"template" to pod_,
					),
				),
			),
			pod_ to obj(
				"metadata" to obj(
					"labels" to obj(
						If(p("addRevisionLabel")) to obj(
							labelAppComponentRevision to ctx["revision"],
						),
					),
				),
				"spec" to obj(
					"containers" to arr(
						obj(
							If(p("port").isSet()) to obj(
								If(p("ports").isUnset()) to obj(
									"ports" to arr(
										obj(
											"containerPort" to p("port"),
										),
									),
								),
							),
						),
					),
					If(p("hostAliases").isSet()) to obj(
						"hostAliases" to marked(p("hostAliases")).patchKey("ip"),
					),
				),
			),
			exposed to listType(anyType),
			"outputs" to obj(
				key(expose) to obj(
					"when" to ne(len(exposed), 0),
					"resource" to K8sService.with(service(obj(
						"metadata" to obj(
							"name" to ctx["name"],
						),
						"spec" to obj(
							"selector" to obj(
								labelAppComponent to ctx["name"],
							),
							"ports" to exposed,
							"type" to p("exposeType"),
						),
					))),
				),
			),
		)),
		// _Routed is a _Service whose ports may target another container port and pin a node port.
		routed to service_.with(obj(
			"params" to obj(
				"ports" to obj(
					"type" to listType(obj(
						"port" to marked(intType).usage("Number of port to expose on the pod's IP address"),
						optional("containerPort") to marked(intType).usage("Number of container port to connect to, defaults to port"),
						optional("name") to marked(stringType).usage("Name of the port"),
						"protocol" to marked(oneOf("UDP", "SCTP").default("TCP")).usage("Protocol for port. Must be UDP, TCP, or SCTP"),
						"expose" to marked(boolType.default(false)).usage("Specify if the port should be exposed"),
						optional("nodePort") to marked(intType).usage("exposed node port. Only Valid when exposeType is NodePort"),
					)),
				),
				"exposeType" to obj(
					"type" to enumType("ClusterIP", "NodePort", "LoadBalancer"),
					"default" to "ClusterIP",
					"hidden" to true,
					"description" to "Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\"",
				),
				"args" to obj(
					"type" to listType(stringType),
					"description" to "Arguments to the entrypoint",
				),
			),
			Let("portList") to arr(
				onlyIf(p("ports").isSet(), listFor(p("ports"), { port -> obj(
						Let("target") to orElse(port["containerPort"], port["port"]),
						Let("auto") to add("port-", strconv.formatInt(target, 10)),
						"port" to port["port"],
						"expose" to port["expose"],
						"targetPort" to target,
						"protocol" to port["protocol"],
						"name" to firstOf(onlyIf(port["name"].isSet(), port["name"]), onlyIf(ne(port["protocol"], "TCP"), add(add(auto, "-"), strings.toLower(port["protocol"]))), auto),
						If(port["nodePort"].isSet()) to obj(
							If(eq(p("exposeType"), "NodePort")) to obj(
								"nodePort" to port["nodePort"],
							),
						),
					) })),
			),
			pod_ to obj(
				"spec" to obj(
					"containers" to arr(
						obj(
							If(p("ports").isSet()) to obj(
								"ports" to listFor(portList, { portList2 -> obj(
										"containerPort" to portList2["targetPort"],
										"protocol" to portList2["protocol"],
										"name" to portList2["name"],
									) }),
							),
							If(p("args").isSet()) to obj(
								"args" to p("args"),
							),
						),
					),
				),
			),
			exposed to listFor(portList, { portList2 -> onlyIf(portList2["expose"], obj(
					"port" to portList2["port"],
					"targetPort" to portList2["targetPort"],
					"name" to portList2["name"],
					"protocol" to portList2["protocol"],
					If(portList2["nodePort"].isSet()) to obj(
						"nodePort" to portList2["nodePort"],
					),
				)) }),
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
		// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
		serviceProbe to obj(
			spread(probeBase),
			optional("httpGet") to marked(obj(
				spread(httpGet),
				optional("host") to stringType,
				optional("scheme") to stringType.default("HTTP"),
			)).usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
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
		// #ServiceParams are what the long-running workloads add.
		serviceParams to paramsSchema.with(obj(
			"port" to obj(
				"type" to intType,
				"hidden" to true,
				"short" to "p",
				"description" to "Deprecated field, please use ports instead",
			),
			"ports" to obj(
				"description" to "Which ports do you want customer traffic sent to, defaults to 80",
			),
			"addRevisionLabel" to obj(
				"type" to boolType,
				"default" to false,
				"hidden" to true,
				"description" to "If addRevisionLabel is true, the revision label will be added to the underlying pods",
			),
			"hostAliases" to obj(
				"type" to hostAliases,
				"description" to "Specify the hostAliases to add",
			),
			"livenessProbe" to obj(
				"type" to serviceProbe,
			),
			"readinessProbe" to obj(
				"type" to serviceProbe,
			),
		)),
		// #ReplicaHealth is the health of a Deployment or StatefulSet.
		replicaHealth to statusSchema.with(obj(
			Let("out") to ctx["output"],
			Let("ready") to orElse(out["status", "readyReplicas"], 0),
			Let("updated") to orElse(out["status", "updatedReplicas"], 0),
			Let("replicas") to orElse(out["status", "replicas"], 0),
			Let("observed") to orElse(out["status", "observedGeneration"], 0),
			Let("disabled") to at(out["metadata", "annotations"], "app.oam.dev/disable-health-check").isSet(),
			If(disabled) to obj(
				"healthy" to true,
			),
			If(not(disabled)) to obj(
				"healthy" to and(and(and(eq(out["spec", "replicas"], ready), eq(out["spec", "replicas"], updated)), eq(out["spec", "replicas"], replicas)), ge(observed, out["metadata", "generation"])),
			),
			"message" to fmt("Ready:{}/{}", ready, out["spec", "replicas"]),
		)),
	),
	with = listOf(routed),
	more = obj(
		kind to "Deployment",
		expose to "webserviceExpose",
	),
	description = "Describes long-running, scalable, containerized services that have a stable network endpoint to receive external network traffic from customers.",
	params = decl(obj(
		"volumeMounts" to paramOf(volumeMounts).optional(),
		"limit" to paramOf(obj(
			optional("cpu") to stringType,
			optional("memory") to stringType,
		)).optional(),
	)),
	status = replicaHealth,
	// The resource is a Deployment, checked field by field.
	workload = obj(
		"resource" to K8sDeployment,
		"type" to "deployments.apps",
	),
)
