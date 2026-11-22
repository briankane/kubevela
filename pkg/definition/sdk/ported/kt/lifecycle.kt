// lifecycle, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** lifecycle publishes lifecycle. */
fun lifecycle(): String = define(
	kind = "trait",
	name = "lifecycle",
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to all(cue("definition.#Trait"), obj(
			"podDisruptive" to true,
			"appliesTo" to cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		)),
		"#Port" to cue("int & >=1 & <=65535"),
		"#LifeCycleHandler" to obj(
			"exec?" to obj(
				"command" to cue("[...string]"),
			),
			"httpGet?" to obj(
				"path?" to cue("string"),
				"port" to cue("#Port"),
				"host?" to cue("string"),
				"scheme" to cue("*\"HTTP\" | \"HTTPS\""),
				"httpHeaders?" to cue("""[...{
	name:  string
	value: string
}]"""),
			),
			"tcpSocket?" to obj(
				"port" to cue("#Port"),
				"host?" to cue("string"),
			),
		),
	),
	spec = all(cue("PodTrait"), obj(
		"description" to "Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
		"params" to decl(obj(
			"postStart" to t.cue("#LifeCycleHandler").optional(),
			"preStop" to t.cue("#LifeCycleHandler").optional(),
		)),
		"patch" to obj(
			"spec" to obj(
				"template" to obj(
					"spec" to obj(
						"containers" to cue("""[...{
	lifecycle: {
		if params.postStart.value != _|_ {
			postStart: params.postStart.value
		}
		if params.preStop.value != _|_ {
			preStop: params.preStop.value
		}
	}
}]"""),
					),
				),
			),
		),
	)),
)
