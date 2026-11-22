// hpa, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val scaleParams = def("ScaleParams")
private val scaleSpec = def("ScaleSpec")
private val target = def("Target")
private val params = def("params")
private val type = def("type")
private val value = def("value")
private val autoscaler = local("Autoscaler")
private val m = local("m")
private val params_ = local("params")

/** hpa publishes hpa. */
fun hpa(): String = defineTrait(
	name = "hpa",
	helpers = obj(
		// The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
		scaleParams to all(paramsSchema, obj(
			"min" to obj(
				"type" to intType,
				"default" to 1,
				"description" to "Specify the minimal number of replicas to which the autoscaler can scale down",
			),
			"max" to obj(
				"type" to intType,
				"default" to 10,
				"description" to "Specify the maximum number of of replicas to which the autoscaler can scale up",
			),
			"targetAPIVersion" to obj(
				"type" to stringType,
				"default" to "apps/v1",
				"description" to "Specify the apiVersion of scale target",
			),
			"targetKind" to obj(
				"type" to stringType,
				"default" to "Deployment",
				"description" to "Specify the kind of scale target",
			),
		)),
		// The spec fields of a HorizontalPodAutoscaler set from #ScaleParams.
		scaleSpec to open(obj(
			params to anyType,
			"scaleTargetRef" to obj(
				"apiVersion" to params["targetAPIVersion"]["value"],
				"kind" to params["targetKind"]["value"],
				"name" to ctx["name"],
			),
			"minReplicas" to params["min"]["value"],
			"maxReplicas" to params["max"]["value"],
		)),
		// A metric target: a percentage of the request, or a direct value.
		target to obj(
			type to enumType("Utilization", "AverageValue"),
			value to anyType,
			"type" to type,
			If(eq(type, "Utilization")) to obj(
				"averageUtilization" to value,
			),
			If(eq(type, "AverageValue")) to obj(
				"averageValue" to value,
			),
		),
		Let("Autoscaler") to all(traitSchema, obj(
			"appliesTo" to arr(
				"deployments.apps",
				"statefulsets.apps",
			),
			"params" to scaleParams,
		)),
	),
	with = listOf(autoscaler),
	description = "Configure k8s HPA for Deployment or Statefulsets",
	podDisruptive = false,
	params = decl(obj(
		"cpu" to paramOf(obj(
			Doc("type") to usage("Specify resource metrics in terms of percentage(\"Utilization\") or direct value(\"AverageValue\")"),
			"type" to oneOf("AverageValue").default("Utilization"),
			Doc("value") to usage("Specify the value of CPU utilization or averageValue"),
			"value" to intType.default(50),
		)),
		"mem" to paramOf(obj(
			Doc("type") to usage("Specify resource metrics in terms of percentage(\"Utilization\") or direct value(\"AverageValue\")"),
			"type" to oneOf("AverageValue").default("Utilization"),
			Doc("value") to usage("Specify  the value of MEM utilization or averageValue"),
			"value" to intType.default(50),
		)).optional(),
		"podCustomMetrics" to paramOf(listType(obj(
			Doc("name") to usage("Specify name of custom metrics"),
			"name" to stringType,
			Doc("value") to usage("Specify target value of custom metrics"),
			"value" to stringType,
		))).describe("Specify custom metrics of pod type").optional(),
	)),
	outputs = obj(
		"hpa" to obj(
			"resource" to obj(
				"apiVersion" to firstOf(each(If(lt(ctx["clusterVersion"]["minor"], 23)), "autoscaling/v2beta2"), "autoscaling/v2"),
				"kind" to "HorizontalPodAutoscaler",
				"metadata" to obj(
					"name" to ctx["name"],
				),
				"spec" to all(all(scaleSpec, obj(
					params to params_,
				)), obj(
					"metrics" to arr(
						obj(
							"type" to "Resource",
							"resource" to obj(
								"name" to "cpu",
								"target" to all(target, obj(
									type to p("cpu")["type"],
									value to p("cpu")["value"],
								)),
							),
						),
						each(If(p("mem").isSet()), obj(
							"type" to "Resource",
							"resource" to obj(
								"name" to "memory",
								"target" to all(target, obj(
									type to p("mem")["type"],
									value to p("mem")["value"],
								)),
							),
						)),
						each(clauses(If(p("podCustomMetrics").isSet()), For("m", p("podCustomMetrics"))), obj(
							"type" to "Pods",
							"pods" to obj(
								"metric" to obj(
									"name" to m["name"],
								),
								"target" to obj(
									"type" to "AverageValue",
									"averageValue" to m["value"],
								),
							),
						)),
					),
				)),
			),
		),
	),
)
