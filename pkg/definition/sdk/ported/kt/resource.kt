// resource, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val quantity = def("Quantity")
private val podTrait = local("PodTrait")
private val both = local("both")
private val c = local("c")
private val content = local("content")
private val lim = local("lim")
private val m = local("m")
private val one = local("one")
private val onlyOne = local("onlyOne")
private val req = local("req")

/** resource publishes resource. */
fun resource(): String = defineTrait(
	name = "resource",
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
		quantity to anyType.matches("^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)\$"),
	),
	with = listOf(podTrait),
	more = obj(
		Let("c") to p("cpu"),
		Let("m") to p("memory"),
		Let("req") to p("requests"),
		Let("lim") to p("limits"),
		Let("both") to obj(
			"resources" to obj(
				If(and(and(and(c.isSet(), m.isSet()), not(req.isSet())), not(lim.isSet()))) to obj(
					Doc("requests") to patchStrategy("retainKeys"),
					"requests" to obj(
						"cpu" to c,
						"memory" to m,
					),
					Doc("limits") to patchStrategy("retainKeys"),
					"limits" to obj(
						"cpu" to c,
						"memory" to m,
					),
				),
				If(req.isSet()) to obj(
					Doc("requests") to patchStrategy("retainKeys"),
					"requests" to obj(
						"cpu" to req["cpu"],
						"memory" to req["memory"],
					),
				),
				If(lim.isSet()) to obj(
					Doc("limits") to patchStrategy("retainKeys"),
					"limits" to obj(
						"cpu" to lim["cpu"],
						"memory" to lim["memory"],
					),
				),
			),
		),
		// cpu or memory alone sets only itself, leaving whatever the workload asks of
		// the other. It is a patch of its own because CUE carries a field's
		// patch-strategy comment from every branch that declares it, taken or not,
		// and retainKeys would drop the other.
		Let("onlyOne") to and(and(ne(c.isSet(), m.isSet()), not(req.isSet())), not(lim.isSet())),
		// retainKeys on a scalar replaces it in place, where a plain patch would conflict.
		Let("one") to obj(
			If(c.isSet()) to obj(
				Doc("cpu") to patchStrategy("retainKeys"),
				"cpu" to c,
			),
			If(m.isSet()) to obj(
				Doc("memory") to patchStrategy("retainKeys"),
				"memory" to m,
			),
		),
		Let("content") to firstOf(each(If(onlyOne), obj(
			"resources" to obj(
				"requests" to one,
				"limits" to one,
			),
		)), each(If(not(onlyOne)), both)),
	),
	description = "Add resource requests and limits on K8s pod for your workload which follows the pod spec in path 'spec.template.'",
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
		"cronjobs.batch",
	),
	// cpu and memory are optional, so their defaults sit in their types: a default
	// would set them, and either one set alone patches only itself.
	params = decl(obj(
		"cpu" to paramOf(oneOf(numberType, stringType).default(1)).describe("Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it").optional(),
		"memory" to paramOf(oneOf(quantity).default("2048Mi")).describe("Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it").optional(),
		"requests" to paramOf(obj(
			Doc("cpu") to usage("Specify the amount of cpu for requests"),
			"cpu" to oneOf(numberType, stringType).default(1),
			Doc("memory") to usage("Specify the amount of memory for requests"),
			"memory" to oneOf(quantity).default("2048Mi"),
		)).describe("Specify the resources in requests").optional(),
		"limits" to paramOf(obj(
			Doc("cpu") to usage("Specify the amount of cpu for limits"),
			"cpu" to oneOf(numberType, stringType).default(1),
			Doc("memory") to usage("Specify the amount of memory for limits"),
			"memory" to oneOf(quantity).default("2048Mi"),
		)).describe("Specify the resources in limits").optional(),
	)),
	patch = obj(
		clauses(If(ctx["output"]["spec"].isSet()), If(ctx["output"]["spec"]["template"].isSet())) to obj(
			"spec" to obj(
				"template" to obj(
					"spec" to obj(
						Doc("containers") to patchKey("name"),
						"containers" to arr(
							content,
						),
					),
				),
			),
		),
		clauses(If(ctx["output"]["spec"].isSet()), If(ctx["output"]["spec"]["jobTemplate"].isSet())) to obj(
			"spec" to obj(
				"jobTemplate" to obj(
					"spec" to obj(
						"template" to obj(
							"spec" to obj(
								Doc("containers") to patchKey("name"),
								"containers" to arr(
									content,
								),
							),
						),
					),
				),
			),
		),
	),
)
