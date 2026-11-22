// export-service, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** exportService publishes export-service. */
fun exportService(): String = define(
	kind = "workflow-step",
	name = "export-service",
	imports = listOf("vela/kube", "vela/op"),
	spec = obj(
		"description" to "Export service to clusters specified by topology.",
		"category" to "Application Delivery",
		"scope" to "Application",
		"params" to decl(obj(
			"name" to t.string().describe("Specify the name of the export destination").optional(),
			"namespace" to t.string().describe("Specify the namespace of the export destination").optional(),
			"ip" to t.string().describe("Specify the ip to be export"),
			"port" to t.int().describe("Specify the port to be used in service"),
			"targetPort" to t.int().describe("Specify the port to be export"),
			"topology" to t.string().describe("Specify the topology to export").optional(),
		)),
		"run" to obj(
			"meta" to obj(
				"name" to cue("*context.name | string"),
				"namespace" to cue("*context.namespace | string"),
				If(p("name").isSet()) to obj(
					"name" to p("name"),
				),
				If(p("namespace").isSet()) to obj(
					"namespace" to p("namespace"),
				),
			),
			"objects" to arr(
				obj(
					"apiVersion" to "v1",
					"kind" to "Service",
					"metadata" to cue("meta"),
					"spec" to obj(
						"type" to "ClusterIP",
						"ports" to arr(
							obj(
								"protocol" to "TCP",
								"port" to p("port"),
								"targetPort" to p("targetPort"),
							),
						),
					),
				),
				obj(
					"apiVersion" to "v1",
					"kind" to "Endpoints",
					"metadata" to cue("meta"),
					"subsets" to arr(
						obj(
							"addresses" to arr(
								obj(
									"ip" to p("ip"),
								),
							),
							"ports" to arr(
								obj(
									"port" to p("targetPort"),
								),
							),
						),
					),
				),
			),
			"getPlacements" to all(cue("op.#GetPlacementsFromTopologyPolicies"), obj(
				"policies" to cue("*[] | [...string]"),
				If(p("topology").isSet()) to obj(
					"policies" to arr(
						p("topology"),
					),
				),
			)),
			"apply" to cue("{\n\tfor p in getPlacements.placements {\n\t\tfor o in objects {\n\t\t\t\"\\(p.cluster)-\\(o.kind)\": kube.#Apply & {\n\t\t\t\t\$params: {\n\t\t\t\t\tvalue:   o\n\t\t\t\t\tcluster: p.cluster\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n}"),
		),
	),
)
