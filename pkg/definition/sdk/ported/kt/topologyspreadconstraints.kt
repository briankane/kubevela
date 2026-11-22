// topologyspreadconstraints, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** topologyspreadconstraints publishes topologyspreadconstraints. */
fun topologyspreadconstraints(): String = define(
	kind = "trait",
	name = "topologyspreadconstraints",
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to all(cue("definition.#Trait"), obj(
			"podDisruptive" to true,
			"appliesTo" to cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		)),
		"#LabelSelector" to obj(
			"matchLabels?" to cue("""{
	[string]: string
}"""),
			"matchExpressions?" to cue("""[...{
	key:      string
	operator: *"In" | "NotIn" | "Exists" | "DoesNotExist"
	values?: [...string]
}]"""),
		),
	),
	spec = all(cue("PodTrait"), obj(
		"description" to "Add topology spread constraints hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
		"params" to decl(obj(
			"constraints" to t.cue("""[...{
	// +usage=Describe the degree to which Pods may be unevenly distributed
	maxSkew: int
	// +usage=Specify the key of node labels
	topologyKey: string
	// +usage=Indicate how to deal with a Pod if it doesn't satisfy the spread constraint
	whenUnsatisfiable: *"DoNotSchedule" | "ScheduleAnyway"
	// +usage=labelSelector to find matching Pods
	labelSelector: #LabelSelector
	// +usage=Indicate a minimum number of eligible domains
	minDomains?: int
	// +usage=A list of pod label keys to select the pods over which spreading will be calculated
	matchLabelKeys?: [...string]
	// +usage=Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew
	nodeAffinityPolicy?: *"Honor" | "Ignore"
	// +usage=Indicate how we will treat node taints when calculating pod topology spread skew
	nodeTaintsPolicy?: *"Honor" | "Ignore"
}]"""),
		)),
		"patch" to obj(
			"spec" to obj(
				"template" to obj(
					"spec" to obj(
						"topologySpreadConstraints" to cue("""[for v in params.constraints.value {
	maxSkew:           v.maxSkew
	topologyKey:       v.topologyKey
	whenUnsatisfiable: v.whenUnsatisfiable
	labelSelector:     v.labelSelector
	for k in ["nodeAffinityPolicy", "nodeTaintsPolicy", "minDomains", "matchLabelKeys"] if v[k] != _|_ {(k): v[k]}
}]"""),
					),
				),
			),
		),
	)),
)
