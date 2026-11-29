// topologyspreadconstraints, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val labelSelector = def("LabelSelector")
private val podTrait = local("PodTrait")

/** topologyspreadconstraints publishes topologyspreadconstraints. */
fun topologyspreadconstraints(): String = defineTrait(
	name = "topologyspreadconstraints",
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to traitSchema.with(obj(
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
			"maxSkew" to marked(intType).usage("Describe the degree to which Pods may be unevenly distributed"),
			"topologyKey" to marked(stringType).usage("Specify the key of node labels"),
			"whenUnsatisfiable" to marked(oneOf("ScheduleAnyway").default("DoNotSchedule")).usage("Indicate how to deal with a Pod if it doesn't satisfy the spread constraint"),
			"labelSelector" to marked(labelSelector).usage("labelSelector to find matching Pods"),
			optional("minDomains") to marked(intType).usage("Indicate a minimum number of eligible domains"),
			optional("matchLabelKeys") to marked(listType(stringType)).usage("A list of pod label keys to select the pods over which spreading will be calculated"),
			optional("nodeAffinityPolicy") to marked(oneOf("Ignore").default("Honor")).usage("Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew"),
			optional("nodeTaintsPolicy") to marked(oneOf("Ignore").default("Honor")).usage("Indicate how we will treat node taints when calculating pod topology spread skew"),
		))),
	)),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"topologySpreadConstraints" to listFor(p("constraints"), { constraint -> obj(
							"maxSkew" to constraint["maxSkew"],
							"topologyKey" to constraint["topologyKey"],
							"whenUnsatisfiable" to constraint["whenUnsatisfiable"],
							"labelSelector" to constraint["labelSelector"],
							spread(objFor(arr(
								"nodeAffinityPolicy",
								"nodeTaintsPolicy",
								"minDomains",
								"matchLabelKeys",
							), { item -> onlyIf(at(constraint, item).isSet(), obj(
									key(item) to at(constraint, item),
								)) })),
						) }),
				),
			),
		),
	),
)
