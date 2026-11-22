// cpuscaler, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** cpuscaler publishes cpuscaler. */
fun cpuscaler(): String = define(
	kind = "trait",
	name = "cpuscaler",
	helpers = obj(
		// The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
		"#ScaleParams" to all(cue("definition.#Params"), obj(
			"min" to obj(
				"type" to cue("int"),
				"default" to 1,
				"description" to "Specify the minimal number of replicas to which the autoscaler can scale down",
			),
			"max" to obj(
				"type" to cue("int"),
				"default" to 10,
				"description" to "Specify the maximum number of of replicas to which the autoscaler can scale up",
			),
			"targetAPIVersion" to obj(
				"type" to cue("string"),
				"default" to "apps/v1",
				"description" to "Specify the apiVersion of scale target",
			),
			"targetKind" to obj(
				"type" to cue("string"),
				"default" to "Deployment",
				"description" to "Specify the kind of scale target",
			),
		)),
		// The spec fields of a HorizontalPodAutoscaler set from #ScaleParams.
		"#ScaleSpec" to cue("""{
	#params: _
	scaleTargetRef: {
		apiVersion: #params.targetAPIVersion.value
		kind:       #params.targetKind.value
		name:       context.name
	}
	minReplicas: #params.min.value
	maxReplicas: #params.max.value
	...
}"""),
		Let("Autoscaler") to all(cue("definition.#Trait"), obj(
			"appliesTo" to arr(
				"deployments.apps",
				"statefulsets.apps",
			),
			"params" to cue("#ScaleParams"),
		)),
	),
	spec = all(cue("Autoscaler"), obj(
		"description" to "Automatically scale the component based on CPU usage.",
		"params" to decl(obj(
			"cpuUtil" to t.int().describe("Specify the average CPU utilization, for example, 50 means the CPU usage is 50%").default(50),
		)),
		"outputs" to obj(
			"cpuscaler" to obj(
				"resource" to obj(
					"apiVersion" to "autoscaling/v1",
					"kind" to "HorizontalPodAutoscaler",
					"metadata" to obj(
						"name" to ctx["name"],
					),
					"spec" to all(all(cue("#ScaleSpec"), obj(
						"#params" to cue("params"),
					)), obj(
						"targetCPUUtilizationPercentage" to p("cpuUtil"),
					)),
				),
			),
		),
	)),
)
