// webservice, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** webservice publishes webservice. */
fun webservice(): String = define(
	kind = "component",
	name = "webservice",
	imports = listOf("strconv", "strings", "vela/k8s"),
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
		// _Service is a long-running apps/v1 workload of kind #kind, its exposed ports
		// published as the Service #expose.
		"_Service" to all(cue("_Pod"), obj(
			"#kind" to cue("string"),
			"#expose" to cue("string"),
			"params" to cue("#ServiceParams"),
			"workload" to obj(
				"resource" to obj(
					"apiVersion" to "apps/v1",
					"kind" to cue("#kind"),
					"spec" to obj(
						"selector" to obj(
							"matchLabels" to obj(
								"app.oam.dev/component" to ctx["name"],
							),
						),
						"template" to cue("_pod"),
					),
				),
			),
			"_pod" to obj(
				"metadata" to obj(
					"labels" to obj(
						If(p("addRevisionLabel")) to obj(
							"app.oam.dev/revision" to ctx["revision"],
						),
					),
				),
				"spec" to obj(
					"containers" to arr(
						obj(
							Clause("if params.port.value != _|_ if params.ports.value == _|_") to obj(
								"ports" to arr(
									obj(
										"containerPort" to p("port"),
									),
								),
							),
						),
					),
					If(p("hostAliases").isSet()) to obj(
						Doc("hostAliases") to "+patchKey=ip",
						"hostAliases" to p("hostAliases"),
					),
				),
			),
			"_exposed" to cue("[...]"),
			"outputs" to cue("""{
	(#expose): {
		when: len(_exposed) != 0
		resource: k8s.#Service & {
			apiVersion: "v1"
			kind:       "Service"
			metadata: name: context.name
			spec: {
				selector: "app.oam.dev/component": context.name
				ports: _exposed
				type:  params.exposeType.value
			}
		}
	}
}"""),
		)),
		// _Routed is a _Service whose ports may target another container port and pin a node port.
		"_Routed" to all(cue("_Service"), obj(
			"params" to obj(
				"ports" to obj(
					"type" to cue("""[...{
	// +usage=Number of port to expose on the pod's IP address
	port: int
	// +usage=Number of container port to connect to, defaults to port
	containerPort?: int
	// +usage=Name of the port
	name?: string
	// +usage=Protocol for port. Must be UDP, TCP, or SCTP
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=Specify if the port should be exposed
	expose: *false | bool
	// +usage=exposed node port. Only Valid when exposeType is NodePort
	nodePort?: int
}]"""),
				),
				"exposeType" to obj(
					"type" to cue("\"ClusterIP\" | \"NodePort\" | \"LoadBalancer\""),
					"default" to "ClusterIP",
					"hidden" to true,
					"description" to cue("#\"Specify what kind of Service you want. options: \"ClusterIP\", \"NodePort\", \"LoadBalancer\"\"#"),
				),
				"args" to obj(
					"type" to cue("[...string]"),
					"description" to "Arguments to the entrypoint",
				),
			),
			Let("portList") to arr(
				each(Clause("if params.ports.value != _|_ for v in params.ports.value"), obj(
					Let("target") to cue("[if v.containerPort != _|_ {v.containerPort}, v.port][0]"),
					Let("auto") to cue("\"port-\" + strconv.FormatInt(target, 10)"),
					"port" to cue("v.port"),
					"expose" to cue("v.expose"),
					"targetPort" to cue("target"),
					"protocol" to cue("v.protocol"),
					"name" to cue("""[
	if v.name != _|_ {v.name},
	if v.protocol != "TCP" {auto + "-" + strings.ToLower(v.protocol)},
	auto,
][0]"""),
					Clause("if v.nodePort != _|_ if params.exposeType.value == \"NodePort\"") to obj(
						"nodePort" to cue("v.nodePort"),
					),
				)),
			),
			"_pod" to obj(
				"spec" to obj(
					"containers" to arr(
						obj(
							If(p("ports").isSet()) to obj(
								"ports" to arr(
									each(For("p", cue("portList")), obj(
										"containerPort" to cue("p.targetPort"),
										"protocol" to cue("p.protocol"),
										"name" to cue("p.name"),
									)),
								),
							),
							If(p("args").isSet()) to obj(
								"args" to p("args"),
							),
						),
					),
				),
			),
			"_exposed" to arr(
				each(Clause("for p in portList if p.expose"), obj(
					"port" to cue("p.port"),
					"targetPort" to cue("p.targetPort"),
					"name" to cue("p.name"),
					"protocol" to cue("p.protocol"),
					If(cue("p.nodePort").isSet()) to obj(
						"nodePort" to cue("p.nodePort"),
					),
				)),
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
		// #ServiceProbe is the probe of a long-running container, which may name the host and scheme.
		"#ServiceProbe" to cue("""{
	#ProbeBase

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: {
		#HTTPGet
		host?:   string
		scheme?: *"HTTP" | string
	}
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
		// #ServiceParams are what the long-running workloads add.
		"#ServiceParams" to all(cue("definition.#Params"), obj(
			"port" to obj(
				"type" to cue("int"),
				"hidden" to true,
				"short" to "p",
				"description" to "Deprecated field, please use ports instead",
			),
			"ports" to obj(
				"description" to "Which ports do you want customer traffic sent to, defaults to 80",
			),
			"addRevisionLabel" to obj(
				"type" to cue("bool"),
				"default" to false,
				"hidden" to true,
				"description" to "If addRevisionLabel is true, the revision label will be added to the underlying pods",
			),
			"hostAliases" to obj(
				"type" to cue("#HostAliases"),
				"description" to "Specify the hostAliases to add",
			),
			"livenessProbe" to obj(
				"type" to cue("#ServiceProbe"),
			),
			"readinessProbe" to obj(
				"type" to cue("#ServiceProbe"),
			),
		)),
		// #ReplicaHealth is the health of a Deployment or StatefulSet.
		"#ReplicaHealth" to all(cue("definition.#Status"), obj(
			Let("out") to ctx["output"],
			Let("ready") to cue("[if out.status.readyReplicas != _|_ {out.status.readyReplicas}, 0][0]"),
			Let("updated") to cue("[if out.status.updatedReplicas != _|_ {out.status.updatedReplicas}, 0][0]"),
			Let("replicas") to cue("[if out.status.replicas != _|_ {out.status.replicas}, 0][0]"),
			Let("observed") to cue("[if out.status.observedGeneration != _|_ {out.status.observedGeneration}, 0][0]"),
			Let("disabled") to cue("out.metadata.annotations[\"app.oam.dev/disable-health-check\"]").isSet(),
			If(cue("disabled")) to obj(
				"healthy" to true,
			),
			If(not(cue("disabled"))) to obj(
				"healthy" to and(and(and(eq(cue("out.spec.replicas"), cue("ready")), eq(cue("out.spec.replicas"), cue("updated"))), eq(cue("out.spec.replicas"), cue("replicas"))), cue("(observed >= out.metadata.generation)")),
			),
			"message" to cue("\"Ready:\\(ready)/\\(out.spec.replicas)\""),
		)),
	),
	spec = all(cue("_Routed"), obj(
		// The resource is a Deployment, checked field by field.
		"workload" to obj(
			"resource" to cue("k8s.#Deployment"),
			"type" to "deployments.apps",
		),
		"description" to "Describes long-running, scalable, containerized services that have a stable network endpoint to receive external network traffic from customers.",
		"#kind" to "Deployment",
		"#expose" to "webserviceExpose",
		"params" to decl(obj(
			"volumeMounts" to t.cue("#VolumeMounts").optional(),
			"limit" to t.cue("""{
	cpu?:    string
	memory?: string
}""").optional(),
		)),
		"status" to cue("#ReplicaHealth"),
	)),
)
