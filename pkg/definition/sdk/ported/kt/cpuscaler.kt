// cpuscaler, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val scaleParams = def("ScaleParams")
private val scaleSpec = def("ScaleSpec")
private val params = def("params")
private val autoscaler = local("Autoscaler")
private val params_ = local("params")

/** cpuscaler publishes cpuscaler. */
fun cpuscaler(): String = defineTrait(
	name = "cpuscaler",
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
				"apiVersion" to params["targetAPIVersion", "value"],
				"kind" to params["targetKind", "value"],
				"name" to ctx["name"],
			),
			"minReplicas" to params["min", "value"],
			"maxReplicas" to params["max", "value"],
		)),
		Let("Autoscaler") to all(traitSchema, obj(
			"appliesTo" to arr(
				"deployments.apps",
				"statefulsets.apps",
			),
			"params" to scaleParams,
		)),
	),
	with = listOf(autoscaler),
	description = "Automatically scale the component based on CPU usage.",
	params = decl(obj(
		"cpuUtil" to t.int().describe("Specify the average CPU utilization, for example, 50 means the CPU usage is 50%").default(50),
	)),
	outputs = obj(
		"cpuscaler" to obj(
			"resource" to obj(
				"apiVersion" to "autoscaling/v1",
				"kind" to "HorizontalPodAutoscaler",
				"metadata" to obj(
					"name" to ctx["name"],
				),
				"spec" to all(all(scaleSpec, obj(
					params to params_,
				)), obj(
					"targetCPUUtilizationPercentage" to p("cpuUtil"),
				)),
			),
		),
	),
)
