// k8s-update-strategy, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val rolling = def("Rolling")
private val rolling_ = local("rolling")
private val s = local("s")
private val target = local("target")

/** k8sUpdateStrategy publishes k8s-update-strategy. */
fun k8sUpdateStrategy(): String = defineTrait(
	name = "k8s-update-strategy",
	helpers = obj(
		// The rolling update bounds, each defaulted when left out.
		rolling to obj(
			"maxSurge" to stringType.default("25%"),
			"maxUnavailable" to stringType.default("25%"),
			"partition" to intType.default(0),
		),
	),
	more = obj(
		Let("s") to p("strategy"),
		Let("target") to p("targetKind"),
		Let("rolling") to all(rolling, obj(
			If(s["rollingStrategy"].isSet()) to obj(
				embed() to s["rollingStrategy"],
			),
		)),
	),
	description = "Set k8s update strategy for Deployment/DaemonSet/StatefulSet",
	alias = "",
	podDisruptive = false,
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
	),
	conflictsWith = arr(),
	workloadRefPath = "",
	params = decl(obj(
		"targetAPIVersion" to t.string().describe("Specify the apiVersion of target").default("apps/v1"),
		"targetKind" to t.enum("Deployment", "StatefulSet", "DaemonSet").describe("Specify the kind of target").default("Deployment"),
		"strategy" to paramOf(obj(
			Doc("type") to usage("Specify the strategy type"),
			"type" to oneOf("Recreate", "OnDelete").default("RollingUpdate"),
			Doc(optional("rollingStrategy")) to usage("Specify the parameters of rollong update strategy"),
			optional("rollingStrategy") to rolling,
		)).describe("Specify the strategy of update"),
	)),
	patch = obj(
		"spec" to obj(
			If(and(eq(target, "Deployment"), ne(s["type"], "OnDelete"))) to obj(
				Doc("strategy") to patchStrategy("retainKeys"),
				"strategy" to obj(
					"type" to s["type"],
					If(eq(s["type"], "RollingUpdate")) to obj(
						"rollingUpdate" to obj(
							"maxSurge" to rolling_["maxSurge"],
							"maxUnavailable" to rolling_["maxUnavailable"],
						),
					),
				),
			),
			If(and(eq(target, "StatefulSet"), ne(s["type"], "Recreate"))) to obj(
				Doc("updateStrategy") to patchStrategy("retainKeys"),
				"updateStrategy" to obj(
					"type" to s["type"],
					If(eq(s["type"], "RollingUpdate")) to obj(
						"rollingUpdate" to obj(
							"partition" to rolling_["partition"],
						),
					),
				),
			),
			If(and(eq(target, "DaemonSet"), ne(s["type"], "Recreate"))) to obj(
				Doc("updateStrategy") to patchStrategy("retainKeys"),
				"updateStrategy" to obj(
					"type" to s["type"],
					If(eq(s["type"], "RollingUpdate")) to obj(
						"rollingUpdate" to obj(
							"maxSurge" to rolling_["maxSurge"],
							"maxUnavailable" to rolling_["maxUnavailable"],
						),
					),
				),
			),
		),
	),
)
