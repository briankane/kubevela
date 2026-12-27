// export-service, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val clusters = hidden("clusters")
private val environment = hidden("environment")
private val getPlacements = OpGetPlacementsFromTopologyPolicies.result("getPlacements")
private val meta = local("meta")
private val objects = local("objects")

/** exportService publishes export-service. */
fun exportService(): String = defineWorkflowStep(
	name = "export-service",
	imports = listOf("vela/kube", "vela/op"),
	description = "Export service to clusters specified by topology.",
	params = decl(obj(
		"name" to t.string().describe("Specify the name of the export destination").optional(),
		"environment" to t.string().describe("The project's environment to export to, on all its clusters, in place of a namespace and topology").optional(),
		"namespace" to t.string().describe("Specify the namespace of the export destination").optional(),
		"ip" to t.string().describe("Specify the ip to be export"),
		"port" to t.int().describe("Specify the port to be used in service"),
		"targetPort" to t.int().describe("Specify the port to be export"),
		"topology" to t.string().describe("Specify the topology to export").optional(),
	)),
	category = "Application Delivery",
	scope = "Application",
	idempotent = true,
	run = obj(
		"meta" to obj(
			"name" to stringType.default(ctx["name"]),
			"namespace" to stringType.default(ctx["namespace"]),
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
		"objects" to arr(
			service(obj(
				"metadata" to meta,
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
			)),
			endpoints(obj(
				"metadata" to meta,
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
			)),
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
					spread(objFor(objects, { object_ -> obj(
							key(fmt("{}-{}", cluster, object_["kind"])) to call(KubeApply, KubeApplyParams(
								cluster = cluster,
								value = object_,
							)),
						) })),
				) })),
		),
	),
)
