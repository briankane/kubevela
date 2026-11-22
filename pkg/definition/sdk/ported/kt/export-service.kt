// export-service, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val getPlacements = local("getPlacements")
private val meta = local("meta")
private val o = local("o")
private val objects = local("objects")
private val p_ = local("p")

/** exportService publishes export-service. */
fun exportService(): String = defineWorkflowStep(
	name = "export-service",
	imports = listOf("vela/kube", "vela/op"),
	description = "Export service to clusters specified by topology.",
	category = "Application Delivery",
	scope = "Application",
	params = decl(obj(
		"name" to t.string().describe("Specify the name of the export destination").optional(),
		"namespace" to t.string().describe("Specify the namespace of the export destination").optional(),
		"ip" to t.string().describe("Specify the ip to be export"),
		"port" to t.int().describe("Specify the port to be used in service"),
		"targetPort" to t.int().describe("Specify the port to be export"),
		"topology" to t.string().describe("Specify the topology to export").optional(),
	)),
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
		"getPlacements" to all(OpGetPlacementsFromTopologyPolicies, obj(
			"policies" to listType(stringType).default(arr()),
			If(p("topology").isSet()) to obj(
				"policies" to arr(
					p("topology"),
				),
			),
		)),
		"apply" to obj(
			For("p", getPlacements["placements"]) to obj(
				For("o", objects) to obj(
					key(fmt("{}-{}", p_["cluster"], o["kind"])) to call(KubeApply, KubeApplyParams(
						value = o,
						cluster = p_["cluster"],
					)),
				),
			),
		),
	),
)
