// worker, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val healthProbe = def("HealthProbe")
private val deDupVolumesArray = local("deDupVolumesArray")
private val mountsArray = local("mountsArray")
private val out = local("out")
private val ready = local("ready")
private val replicas = local("replicas")
private val updated = local("updated")
private val v_ = local("v")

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
				optional("httpHeaders") to cue("""[...{
	name:  string
	value: string
}]"""),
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
		Let("mountsArray") to cue("""[
	if params.volumeMounts.value != _|_ && params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath {
		{
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			name: v.name
		}
	},
]"""),
		Let("volumesList") to cue("""[
	if params.volumeMounts.value != _|_ && params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc {
		{
			name: v.name
			persistentVolumeClaim: claimName: v.claimName
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap {
		{
			name: v.name
			configMap: {
				defaultMode: v.defaultMode
				name:        v.cmName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret {
		{
			name: v.name
			secret: {
				defaultMode: v.defaultMode
				secretName:  v.secretName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir {
		{
			name: v.name
			emptyDir: medium: v.medium
		}
	},

	if params.volumeMounts.value != _|_ && params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath {
		{
			name: v.name
			hostPath: {
				path: v.path
			}
		}
	},
]"""),
		Let("deDupVolumesArray") to cue("""[
	for val in [
		for i, vi in volumesList {
			for j, vj in volumesList if j < i && vi.name == vj.name {
				_ignore: true
			}
			vi
		},
	] if val._ignore == _|_ {
		val
	},
]"""),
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
		"volumeMounts" to t.cue("""{
	// +usage=Mount PVC type volume
	pvc?: [...{
		name:      string
		mountPath: string
		// +usage=The name of the PVC
		claimName: string
	}]
	// +usage=Mount ConfigMap type volume
	configMap?: [...{
		name:        string
		mountPath:   string
		defaultMode: *420 | int
		cmName:      string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}]
	// +usage=Mount Secret type volume
	secret?: [...{
		name:        string
		mountPath:   string
		defaultMode: *420 | int
		secretName:  string
		items?: [...{
			key:  string
			path: string
			mode: *511 | int
		}]
	}]
	// +usage=Mount EmptyDir type volume
	emptyDir?: [...{
		name:      string
		mountPath: string
		medium:    *"" | "Memory"
	}]
	// +usage=Mount HostPath type volume
	hostPath?: [...{
		name:      string
		mountPath: string
		path:      string
	}]
}""").optional(),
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
}]""").describe("Deprecated field, use volumeMounts instead.").optional(),
		"livenessProbe" to t.cue("#HealthProbe").describe("Instructions for assessing whether the container is alive.").optional(),
		"readinessProbe" to t.cue("#HealthProbe").describe("Instructions for assessing whether the container is in a suitable state to serve traffic.").optional(),
	)),
	status = obj(
		Let("out") to ctx["output"],
		Let("ready") to orElse(out["status"]["readyReplicas"], 0),
		Let("updated") to orElse(out["status"]["updatedReplicas"], 0),
		Let("replicas") to orElse(out["status"]["replicas"], 0),
		Let("observed") to orElse(out["status"]["observedGeneration"], 0),
		"healthy" to and(and(and(eq(out["spec"]["replicas"], ready), eq(out["spec"]["replicas"], updated)), eq(out["spec"]["replicas"], replicas)), cue("(observed >= out.metadata.generation)")),
		"message" to cue("\"Ready:\\(ready)/\\(out.spec.replicas)\""),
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
									"volumeMounts" to cue("""[for v in params.volumes.value {
	{
		mountPath: v.mountPath
		name:      v.name
	}}]"""),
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
							"volumes" to cue("""[for v in params.volumes.value {
	{
		name: v.name
		if v.type == "pvc" {
			persistentVolumeClaim: claimName: v.claimName
		}
		if v.type == "configMap" {
			configMap: {
				defaultMode: v.defaultMode
				name:        v.cmName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
		if v.type == "secret" {
			secret: {
				defaultMode: v.defaultMode
				secretName:  v.secretName
				if v.items != _|_ {
					items: v.items
				}
			}
		}
		if v.type == "emptyDir" {
			emptyDir: medium: v.medium
		}
	}
}]"""),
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
