// export-data, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val getPlacements = OpGetPlacementsFromTopologyPolicies.result("getPlacements")
private val object_ = local("object")

/** exportData publishes export-data. */
fun exportData(): String = defineWorkflowStep(
	name = "export-data",
	imports = listOf("vela/kube", "vela/op"),
	description = "Export data to clusters specified by topology.",
	params = decl(obj(
		"name" to t.string().describe("Specify the name of the export destination").optional(),
		"namespace" to t.string().describe("Specify the namespace of the export destination").optional(),
		"kind" to t.enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
		"data" to paramOf(obj()).describe("Specify the data to export"),
		"topology" to t.string().describe("Specify the topology to export").optional(),
	)),
	category = "Application Delivery",
	scope = "Application",
	run = obj(
		"object" to obj(
			"apiVersion" to "v1",
			"kind" to p("kind"),
			"metadata" to obj(
				"namespace" to stringType.default(ctx["namespace"]),
				"name" to stringType.default(ctx["name"]),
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
		"getPlacements" to OpGetPlacementsFromTopologyPolicies.with(obj(
			"policies" to listType(stringType).default(arr()),
			If(p("topology").isSet()) to obj(
				"policies" to arr(
					p("topology"),
				),
			),
		)),
		"apply" to obj(
			spread(objFor(getPlacements["placements"], { placement -> obj(
					key(placement["cluster"]) to call(KubeApply, KubeApplyParams(
						cluster = placement["cluster"],
						value = object_,
					)),
				) })),
		),
	),
)
