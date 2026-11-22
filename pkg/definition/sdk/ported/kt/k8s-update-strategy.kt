// k8s-update-strategy, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** k8sUpdateStrategy publishes k8s-update-strategy. */
fun k8sUpdateStrategy(): String = define(
	kind = "trait",
	name = "k8s-update-strategy",
	helpers = obj(
		// The rolling update bounds, each defaulted when left out.
		"#Rolling" to obj(
			"maxSurge" to cue("*\"25%\" | string"),
			"maxUnavailable" to cue("*\"25%\" | string"),
			"partition" to cue("*0 | int"),
		),
	),
	spec = obj(
		"description" to "Set k8s update strategy for Deployment/DaemonSet/StatefulSet",
		"alias" to "",
		"podDisruptive" to false,
		"appliesTo" to arr(
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
		),
		"conflictsWith" to arr(),
		"workloadRefPath" to "",
		"params" to decl(obj(
			"targetAPIVersion" to t.string().describe("Specify the apiVersion of target").default("apps/v1"),
			"targetKind" to t.enum("Deployment", "StatefulSet", "DaemonSet").describe("Specify the kind of target").default("Deployment"),
			"strategy" to t.cue("""{
	// +usage=Specify the strategy type
	type: *"RollingUpdate" | "Recreate" | "OnDelete"
	// +usage=Specify the parameters of rollong update strategy
	rollingStrategy?: #Rolling
}""").describe("Specify the strategy of update"),
		)),
		Let("s") to p("strategy"),
		Let("target") to p("targetKind"),
		Let("rolling") to cue("#Rolling & {if s.rollingStrategy != _|_ {s.rollingStrategy}}"),
		"patch" to obj(
			"spec" to obj(
				If(and(eq(cue("target"), "Deployment"), ne(cue("s.type"), "OnDelete"))) to obj(
					Doc("strategy") to "+patchStrategy=retainKeys",
					"strategy" to obj(
						"type" to cue("s.type"),
						If(eq(cue("s.type"), "RollingUpdate")) to obj(
							"rollingUpdate" to obj(
								"maxSurge" to cue("rolling.maxSurge"),
								"maxUnavailable" to cue("rolling.maxUnavailable"),
							),
						),
					),
				),
				If(and(eq(cue("target"), "StatefulSet"), ne(cue("s.type"), "Recreate"))) to obj(
					Doc("updateStrategy") to "+patchStrategy=retainKeys",
					"updateStrategy" to obj(
						"type" to cue("s.type"),
						If(eq(cue("s.type"), "RollingUpdate")) to obj(
							"rollingUpdate" to obj(
								"partition" to cue("rolling.partition"),
							),
						),
					),
				),
				If(and(eq(cue("target"), "DaemonSet"), ne(cue("s.type"), "Recreate"))) to obj(
					Doc("updateStrategy") to "+patchStrategy=retainKeys",
					"updateStrategy" to obj(
						"type" to cue("s.type"),
						If(eq(cue("s.type"), "RollingUpdate")) to obj(
							"rollingUpdate" to obj(
								"maxSurge" to cue("rolling.maxSurge"),
								"maxUnavailable" to cue("rolling.maxUnavailable"),
							),
						),
					),
				),
			),
		),
	),
)
