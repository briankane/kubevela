// export-data, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val clusters = hidden("clusters")
private val environment = hidden("environment")
private val getPlacements = OpGetPlacementsFromTopologyPolicies.result("getPlacements")
private val object_ = local("object")

/** exportData publishes export-data. */
fun exportData(): String = defineWorkflowStep(
	name = "export-data",
	imports = listOf("vela/kube", "vela/op"),
	description = "Export data to clusters specified by topology.",
	params = decl(obj(
		"name" to t.string().describe("Specify the name of the export destination").optional(),
		"environment" to t.string().describe("The project's environment to export to, on all its clusters, in place of a namespace and topology").optional(),
		"namespace" to t.string().describe("Specify the namespace of the export destination").optional(),
		"kind" to t.enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
		"data" to paramOf(obj()).describe("Specify the data to export"),
		"topology" to t.string().describe("Specify the topology to export").optional(),
	)),
	category = "Application Delivery",
	scope = "Application",
	idempotent = true,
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
				If(p("environment").isSet()) to obj(
					"namespace" to environment["namespace"],
				),
			),
			If(eq(p("kind"), "ConfigMap")) to obj(
				"data" to p("data"),
			),
			If(eq(p("kind"), "Secret")) to obj(
				"stringData" to p("data"),
			),
		),
		environment to firstOf(onlyIf(p("environment").isUnset(), obj(
			"namespace" to "",
			"clusters" to arr(),
		)), onlyIf(at(ctx["project", "environments"], p("environment")).isSet(), at(ctx["project", "environments"], p("environment"))), fail(fmt("the project has no environment {}", p("environment")))),
		"getPlacements" to OpGetPlacementsFromTopologyPolicies.with(obj(
			"policies" to listType(stringType).default(arr()),
			If(p("topology").isSet()) to obj(
				"policies" to arr(
					p("topology"),
				),
			),
		)),
		// Every cluster of the environment, or those of the topology.
		clusters to firstOf(onlyIf(p("environment").isSet(), environment["clusters"]), arr(
			listFor(getPlacements["placements"], { placement -> placement["cluster"] }),
		)),
		"apply" to obj(
			spread(objFor(clusters, { cluster -> obj(
					key(cluster) to call(KubeApply, KubeApplyParams(
						cluster = cluster,
						value = object_,
					)),
				) })),
		),
	),
)
