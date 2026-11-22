// sidecar, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val configMapKeyRef = def("ConfigMapKeyRef")
private val healthProbe = def("HealthProbe")
private val secretKeyRef = def("SecretKeyRef")
private val container = def("container")
private val kind = def("kind")
private val addsContainer = local("AddsContainer")
private val envVar = local("EnvVar")
private val podTrait = local("PodTrait")
private val v_ = local("v")

/** sidecar publishes sidecar. */
fun sidecar(): String = defineTrait(
	name = "sidecar",
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to all(traitSchema, obj(
			"podDisruptive" to true,
			"appliesTo" to listType(stringType).default(arr(
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			)),
		)),
		secretKeyRef to obj(
			Doc("name") to usage("The name of the secret in the pod's namespace to select from"),
			"name" to stringType,
			Doc("key") to usage("The key of the secret to select from. Must be a valid secret key"),
			"key" to stringType,
		),
		configMapKeyRef to obj(
			Doc("name") to usage("The name of the config map in the pod's namespace to select from"),
			"name" to stringType,
			Doc("key") to usage("The key of the config map to select from. Must be a valid secret key"),
			"key" to stringType,
		),
		// One environment variable; open, so a trait can add sources of its own.
		Let("EnvVar") to obj(
			Doc("name") to usage("Environment variable name"),
			"name" to stringType,
			Doc(optional("value")) to usage("The value of the environment variable"),
			optional("value") to stringType,
			Doc(optional("valueFrom")) to usage("Specifies a source the value of this var should come from"),
			optional("valueFrom") to obj(
				Doc(optional("secretKeyRef")) to usage("Selects a key of a secret in the pod's namespace"),
				optional("secretKeyRef") to secretKeyRef,
				Doc(optional("configMapKeyRef")) to usage("Selects a key of a config map in the pod's namespace"),
				optional("configMapKeyRef") to configMapKeyRef,
			),
		),
		// A trait adding a container of its own to the pod, called a #kind container.
		Let("AddsContainer") to all(podTrait, obj(
			kind to stringType,
			"params" to obj(
				"name" to obj(
					"type" to stringType,
					"required" to true,
					"description" to cue("\"Specify the name of \\(#kind) container\""),
				),
				"image" to obj(
					"type" to stringType,
					"required" to true,
					"description" to cue("\"Specify the image of \\(#kind) container\""),
				),
				"cmd" to obj(
					"type" to listType(stringType),
				),
				"args" to obj(
					"type" to listType(stringType),
				),
				"env" to obj(
					"type" to listType(envVar),
				),
			),
			// #container is the fields of the added container the parameters above set.
			container to obj(
				"name" to p("name"),
				"image" to p("image"),
				If(p("cmd").isSet()) to obj(
					"command" to p("cmd"),
				),
				If(p("args").isSet()) to obj(
					"args" to p("args"),
				),
				If(p("env").isSet()) to obj(
					"env" to p("env"),
				),
			),
		)),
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
	with = listOf(addsContainer),
	more = obj(
		kind to "sidecar",
		container to obj(
			If(p("volumes").isSet()) to obj(
				"volumeMounts" to arr(
					each(For("v", p("volumes")), obj(
						"mountPath" to v_["path"],
						"name" to v_["name"],
					)),
				),
			),
			If(p("livenessProbe").isSet()) to obj(
				"livenessProbe" to p("livenessProbe"),
			),
			If(p("readinessProbe").isSet()) to obj(
				"readinessProbe" to p("readinessProbe"),
			),
			If(p("ports").isSet()) to obj(
				"ports" to p("ports"),
			),
		),
	),
	description = "Inject a sidecar container to K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params = decl(obj(
		"cmd" to obj(
			"description" to "Specify the commands run in the sidecar",
		),
		"args" to obj(
			"description" to "Specify the args in the sidecar",
		),
		"env" to paramOf(listType(obj(
			optional("valueFrom") to obj(
				Doc(optional("fieldRef")) to usage("Specify the field reference for env"),
				optional("fieldRef") to obj(
					Doc("fieldPath") to usage("Specify the field path for env"),
					"fieldPath" to stringType,
				),
			),
		))).describe("Specify the env in the sidecar").optional(),
		"volumes" to paramOf(listType(obj(
			"name" to stringType,
			"path" to stringType,
		))).describe("Specify the shared volume path").optional(),
		"livenessProbe" to paramOf(healthProbe).describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe" to paramOf(healthProbe).describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
		"ports" to paramOf(listType(obj(
			Doc("containerPort") to usage("The port that the container exposes"),
			"containerPort" to intType.above(0).max(65535),
			Doc("protocol") to usage("The protocol for the port"),
			"protocol" to oneOf("UDP", "SCTP").default("TCP"),
			Doc(optional("name")) to usage("The name for the port"),
			optional("name") to stringType,
			Doc(optional("hostPort")) to usage("The host port to map to the container port"),
			optional("hostPort") to intType.above(0).max(65535),
		))).describe("Specify the ports of the sidecar container").optional(),
	)),
	patch = obj(
		Doc("spec") to patchKey("name"),
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"containers" to arr(
						container,
					),
				),
			),
		),
	),
)
