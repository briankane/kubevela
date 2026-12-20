// The readiness-gate crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratereadinessgate

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("readiness-gate", "1.0.0")
	c.line("v1")
		.definition(v1Gated())
		.resource(mapOf(
			"apiVersion" to "apps/v1",
			"kind" to "Deployment",
			"metadata" to mapOf(
				"name" to "readiness-gate-v1-stuck",
			),
			"spec" to mapOf(
				"progressDeadlineSeconds" to 30,
				"replicas" to 1,
				"selector" to mapOf(
					"matchLabels" to mapOf(
						"app" to "readiness-gate-v1-stuck",
					),
				),
				"template" to mapOf(
					"metadata" to mapOf(
						"labels" to mapOf(
							"app" to "readiness-gate-v1-stuck",
						),
					),
					"spec" to mapOf(
						"containers" to listOf(
							mapOf(
								"image" to "registry.invalid/readiness-gate/never:0",
								"name" to "stuck",
							),
						),
					),
				),
			),
		))
	c.line("v2")
		.definition(v2Gated())
		.resource(mapOf(
			"apiVersion" to "apps/v1",
			"kind" to "Deployment",
			"metadata" to mapOf(
				"name" to "readiness-gate-v2-stuck",
			),
			"spec" to mapOf(
				"progressDeadlineSeconds" to 30,
				"replicas" to 1,
				"selector" to mapOf(
					"matchLabels" to mapOf(
						"app" to "readiness-gate-v2-stuck",
					),
				),
				"template" to mapOf(
					"metadata" to mapOf(
						"labels" to mapOf(
							"app" to "readiness-gate-v2-stuck",
						),
					),
					"spec" to mapOf(
						"containers" to listOf(
							mapOf(
								"image" to "registry.invalid/readiness-gate/never:0",
								"name" to "stuck",
							),
						),
					),
				),
			),
		))
	println(c.publish())
}
