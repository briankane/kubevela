// export-data, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** exportData publishes export-data. */
fun exportData(): String = define(
	kind = "workflow-step",
	name = "export-data",
	imports = listOf("vela/kube", "vela/op"),
	spec = obj(
		"description" to "Export data to clusters specified by topology.",
		"category" to "Application Delivery",
		"scope" to "Application",
		"params" to decl(obj(
			"name" to t.string().describe("Specify the name of the export destination").optional(),
			"namespace" to t.string().describe("Specify the namespace of the export destination").optional(),
			"kind" to t.enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
			"data" to t.cue("{}").describe("Specify the data to export"),
			"topology" to t.string().describe("Specify the topology to export").optional(),
		)),
		"run" to obj(
			"object" to obj(
				"apiVersion" to "v1",
				"kind" to p("kind"),
				"metadata" to obj(
					"namespace" to cue("*context.namespace | string"),
					"name" to cue("*context.name | string"),
					If(p("name").isSet()) to obj(
						"name" to p("name"),
					),
					If(p("namespace").isSet()) to obj(
						"namespace" to p("namespace"),
					),
				),
				If(eq(p("kind"), "ConfigMap")) to obj(
					"data" to p("data"),
				),
				If(eq(p("kind"), "Secret")) to obj(
					"stringData" to p("data"),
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
			"apply" to cue("{\n\tfor p in getPlacements.placements {\n\t\t(p.cluster): kube.#Apply & {\n\t\t\t\$params: {\n\t\t\t\tvalue:   object\n\t\t\t\tcluster: p.cluster\n\t\t\t}\n\t\t}\n\t}\n}"),
		),
	),
)
