// nocalhost, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val devImages = def("DevImages")
private val devImage = local("devImage")
private val servicePort = local("servicePort")
private val v_ = local("v")

/** nocalhost publishes nocalhost. */
fun nocalhost(): String = defineTrait(
	name = "nocalhost",
	helpers = obj(
		// The dev image for each language nocalhost ships one for.
		devImages to obj(
			"go" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/golang:latest",
			"java" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/java:latest",
			"python" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/python:latest",
			"node" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/node:latest",
			"ruby" to "nocalhost-docker.pkg.coding.net/nocalhost/dev-images/ruby:latest",
		),
	),
	more = obj(
		Let("servicePort") to p("port"),
		Let("devImage") to p("image"),
	),
	description = "nocalhost develop configuration.",
	labels = obj(
		"ui-hidden" to "true",
	),
	podDisruptive = true,
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	),
	params = decl(obj(
		"port" to t.int(),
		"serviceType" to t.string().default("deployment"),
		"gitUrl" to t.string().optional(),
		"image" to paramOf(oneOf("go", "java", "python", "node", "ruby", stringType)),
		"shell" to t.string().default("bash"),
		"workDir" to t.string().default("/home/nocalhost-dev"),
		"storageClass" to t.string().optional(),
		"command" to paramOf(obj(
			"run" to listType(stringType).default(arr(
				"sh",
				"run.sh",
			)),
			"debug" to listType(stringType).default(arr(
				"sh",
				"debug.sh",
			)),
		)),
		"debug" to paramOf(obj(
			optional("remoteDebugPort") to intType,
		)).optional(),
		"hotReload" to t.bool().default(true),
		"sync" to paramOf(obj(
			"type" to stringType.default("send"),
			"filePattern" to listType(stringType).default(arr(
				"./",
			)),
			"ignoreFilePattern" to listType(stringType).default(arr(
				".git",
				".vscode",
				".idea",
				".gradle",
				"build",
			)),
		)),
		"env" to paramOf(listType(obj(
			"name" to stringType,
			"value" to stringType,
		))).optional(),
		"portForward" to t.list(t.string()).optional(),
		"persistentVolumeDirs" to paramOf(listType(obj(
			"path" to stringType,
			"capacity" to stringType,
		))).optional(),
		"resources" to paramOf(obj(
			"limits" to obj(
				"memory" to stringType.default("2Gi"),
				"cpu" to stringType.default("2"),
			),
			"requests" to obj(
				"memory" to stringType.default("512Mi"),
				"cpu" to stringType.default("0.5"),
			),
		)),
	)),
	outputs = obj(
		"nocalhostService" to obj(
			"resource" to service(obj(
				"metadata" to obj(
					"name" to ctx["name"],
				),
				"spec" to obj(
					"selector" to obj(
						labelAppComponent to ctx["name"],
					),
					"ports" to arr(
						obj(
							"port" to servicePort,
							"targetPort" to servicePort,
						),
					),
					"type" to "ClusterIP",
				),
			)),
		),
	),
	// json.Marshal keeps field order, and a parameter's value arrives in its own order, so each object is spelled out.
	patch = obj(
		"metadata" to obj(
			"annotations" to obj(
				"dev.nocalhost/application-name" to ctx["appName"],
				"dev.nocalhost/application-namespace" to ctx["namespace"],
				"dev.nocalhost" to json.marshal(obj(
					"name" to ctx["name"],
					"serviceType" to p("serviceType"),
					"containers" to arr(
						obj(
							"name" to ctx["name"],
							"dev" to obj(
								If(p("gitUrl").isSet()) to obj(
									"gitUrl" to p("gitUrl"),
								),
								"image" to oneOf(devImage).default(at(devImages, devImage)),
								"shell" to p("shell"),
								"workDir" to p("workDir"),
								If(p("storageClass").isSet()) to obj(
									"storageClass" to p("storageClass"),
								),
								"resources" to obj(
									"limits" to obj(
										"memory" to p("resources")["limits"]["memory"],
										"cpu" to p("resources")["limits"]["cpu"],
									),
									"requests" to obj(
										"memory" to p("resources")["requests"]["memory"],
										"cpu" to p("resources")["requests"]["cpu"],
									),
								),
								If(p("persistentVolumeDirs").isSet()) to obj(
									"persistentVolumeDirs" to arr(
										each(For("v", p("persistentVolumeDirs")), obj(
											"path" to v_["path"],
											"capacity" to v_["capacity"],
										)),
									),
								),
								"command" to obj(
									"run" to p("command")["run"],
									"debug" to p("command")["debug"],
								),
								If(p("debug").isSet()) to obj(
									"debug" to p("debug"),
								),
								"hotReload" to p("hotReload"),
								"sync" to obj(
									"type" to p("sync")["type"],
									"filePattern" to p("sync")["filePattern"],
									"ignoreFilePattern" to p("sync")["ignoreFilePattern"],
								),
								If(p("env").isSet()) to obj(
									"env" to arr(
										each(For("v", p("env")), obj(
											"name" to v_["name"],
											"value" to v_["value"],
										)),
									),
								),
								"portForward" to oneOf(arr(
									fmt("{}:{}", servicePort, servicePort),
								)).default(p("portForward")),
							),
						),
					),
				)),
			),
		),
	),
)
