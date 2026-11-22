// daemon, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.workload.*

private val daemonVolumeMounts = def("DaemonVolumeMounts")
private val env = def("Env")
private val httpGet = def("HTTPGet")
private val hostAliases = def("HostAliases")
private val items = def("Items")
private val legacyVolumes = def("LegacyVolumes")
private val podParams = def("PodParams")
private val probeBase = def("ProbeBase")
private val serviceParams = def("ServiceParams")
private val serviceProbe = def("ServiceProbe")
private val expose = def("expose")
private val kind = def("kind")
private val pod = hidden("Pod")
private val service_ = hidden("Service")
private val exposed = hidden("exposed")
private val pod_ = hidden("pod")
private val current = local("current")
private val desired = local("desired")
private val i = local("i")
private val j = local("j")
private val kind_ = local("kind")
private val legacy = local("legacy")
private val mounts = local("mounts")
private val observed = local("observed")
private val out = local("out")
private val p_ = local("p")
private val podVolumes = local("podVolumes")
private val portList = local("portList")
private val ready = local("ready")
private val type = local("type")
private val updated = local("updated")
private val v_ = local("v")
private val vi = local("vi")
private val vj = local("vj")
private val vm = local("vm")
private val volumesList = local("volumesList")

/** daemon publishes daemon. */
fun daemon(): String = defineComponent(
	name = "daemon",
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
				)), If(vm.isSet()), If(at(vm, kind_).isSet()), For("v", at(vm, kind_))), obj(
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
		// _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
		// published as the Service #expose.
		service_ to all(pod, obj(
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
							clauses(If(p("port").isSet()), If(not(p("ports").isSet()))) to obj(
								"ports" to arr(
									obj(
										"containerPort" to p("port"),
									),
								),
							),
						),
					),
					If(p("hostAliases").isSet()) to obj(
						Doc("hostAliases") to patchKey("ip"),
						"hostAliases" to p("hostAliases"),
					),
				),
			),
			exposed to listType(anyType),
			"outputs" to obj(
				key(expose) to obj(
					"when" to ne(len(exposed), 0),
					"resource" to all(K8sService, service(obj(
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
		// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
		serviceProbe to obj(
			embed() to probeBase,
			Doc(optional("httpGet")) to usage("Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute."),
			optional("httpGet") to obj(
				embed() to httpGet,
				optional("host") to stringType,
				optional("scheme") to stringType.default("HTTP"),
			),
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
		// #DaemonVolumeMounts has no subPath, and a hostPath mount may be read-only or propagate.
		daemonVolumeMounts to obj(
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
				optional("items") to items,
			)),
			Doc(optional("secret")) to usage("Mount Secret type volume"),
			optional("secret") to listType(obj(
				"name" to stringType,
				"mountPath" to stringType,
				"defaultMode" to intType.default(420),
				"secretName" to stringType,
				optional("items") to items,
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
				optional("mountPropagation") to enumType("None", "HostToContainer", "Bidirectional"),
				"path" to stringType,
				optional("readOnly") to boolType,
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
		// #ServiceParams are what the long-running workloads add.
		serviceParams to all(paramsSchema, obj(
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
	),
	with = listOf(service_),
	more = obj(
		kind to "DaemonSet",
		expose to "webserviceExpose",
		Let("portList") to arr(
			each(clauses(If(p("ports").isSet()), For("v", p("ports"))), obj(
				"port" to v_["port"],
				"expose" to v_["expose"],
				"protocol" to v_["protocol"],
				"name" to orElse(v_["name"], add("port-", strconv.formatInt(v_["port"], 10))),
			)),
		),
		pod_ to obj(
			"spec" to obj(
				"containers" to arr(
					obj(
						If(p("ports").isSet()) to obj(
							"ports" to arr(
								each(For("p", portList), obj(
									"containerPort" to p_["port"],
									"protocol" to p_["protocol"],
									"name" to p_["name"],
								)),
							),
						),
					),
				),
			),
		),
		exposed to arr(
			each(clauses(For("p", portList), If(p_["expose"])), obj(
				"port" to p_["port"],
				"targetPort" to p_["port"],
				"protocol" to p_["protocol"],
				"name" to p_["name"],
			)),
		),
	),
	// The resource is a DaemonSet, checked field by field.
	workload = obj(
		"resource" to K8sDaemonSet,
		"type" to "daemonsets.apps",
	),
	description = "Describes daemonset services in Kubernetes.",
	params = decl(obj(
		"volumeMounts" to paramOf(daemonVolumeMounts).optional(),
		"ports" to paramOf(listType(obj(
			Doc("port") to usage("Number of port to expose on the pod's IP address"),
			"port" to intType,
			Doc(optional("name")) to usage("Name of the port"),
			optional("name") to stringType,
			Doc("protocol") to usage("Protocol for port. Must be UDP, TCP, or SCTP"),
			"protocol" to oneOf("UDP", "SCTP").default("TCP"),
			Doc("expose") to usage("Specify if the port should be exposed"),
			"expose" to boolType.default(false),
		))).optional(),
		"exposeType" to t.enum("ClusterIP", "NodePort", "LoadBalancer", "ExternalName").describe("Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\", \"ExternalName\"").default("ClusterIP").hidden(),
	)),
	status = obj(
		Let("out") to ctx["output"],
		Let("ready") to orElse(out["status"]["numberReady"], 0),
		Let("desired") to orElse(out["status"]["desiredNumberScheduled"], 0),
		Let("current") to orElse(out["status"]["currentNumberScheduled"], 0),
		Let("updated") to orElse(out["status"]["updatedNumberScheduled"], 0),
		Let("observed") to orElse(out["status"]["observedGeneration"], 0),
		"healthy" to and(and(and(eq(desired, ready), eq(desired, updated)), eq(desired, current)), ge(observed, out["metadata"]["generation"])),
		"message" to fmt("Ready:{}/{}", ready, desired),
	),
)
