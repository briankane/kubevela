// topologyspreadconstraints, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val labelSelector = def("LabelSelector")
private val podTrait = local("PodTrait")
private val k = local("k")
private val v_ = local("v")

/** topologyspreadconstraints publishes topologyspreadconstraints. */
fun topologyspreadconstraints(): String = defineTrait(
	name = "topologyspreadconstraints",
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to all(traitSchema, obj(
			"podDisruptive" to true,
			"appliesTo" to listType(stringType).default(arr(
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			)),
		)),
		labelSelector to obj(
			optional("matchLabels") to mapType(stringType),
			optional("matchExpressions") to listType(obj(
				"key" to stringType,
				"operator" to oneOf("NotIn", "Exists", "DoesNotExist").default("In"),
				optional("values") to listType(stringType),
			)),
		),
	),
	with = listOf(podTrait),
	description = "Add topology spread constraints hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params = decl(obj(
		"constraints" to paramOf(listType(obj(
			Doc("maxSkew") to usage("Describe the degree to which Pods may be unevenly distributed"),
			"maxSkew" to intType,
			Doc("topologyKey") to usage("Specify the key of node labels"),
			"topologyKey" to stringType,
			Doc("whenUnsatisfiable") to usage("Indicate how to deal with a Pod if it doesn't satisfy the spread constraint"),
			"whenUnsatisfiable" to oneOf("ScheduleAnyway").default("DoNotSchedule"),
			Doc("labelSelector") to usage("labelSelector to find matching Pods"),
			"labelSelector" to labelSelector,
			Doc(optional("minDomains")) to usage("Indicate a minimum number of eligible domains"),
			optional("minDomains") to intType,
			Doc(optional("matchLabelKeys")) to usage("A list of pod label keys to select the pods over which spreading will be calculated"),
			optional("matchLabelKeys") to listType(stringType),
			Doc(optional("nodeAffinityPolicy")) to usage("Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew"),
			optional("nodeAffinityPolicy") to oneOf("Ignore").default("Honor"),
			Doc(optional("nodeTaintsPolicy")) to usage("Indicate how we will treat node taints when calculating pod topology spread skew"),
			optional("nodeTaintsPolicy") to oneOf("Ignore").default("Honor"),
		))),
	)),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"topologySpreadConstraints" to arr(
						each(For("v", p("constraints")), obj(
							"maxSkew" to v_["maxSkew"],
							"topologyKey" to v_["topologyKey"],
							"whenUnsatisfiable" to v_["whenUnsatisfiable"],
							"labelSelector" to v_["labelSelector"],
							clauses(For("k", arr(
								"nodeAffinityPolicy",
								"nodeTaintsPolicy",
								"minDomains",
								"matchLabelKeys",
							)), If(at(v_, k).isSet())) to obj(
								key(k) to at(v_, k),
							),
						)),
					),
				),
			),
		),
	),
)
