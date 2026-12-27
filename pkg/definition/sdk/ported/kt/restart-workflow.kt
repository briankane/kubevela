// restart-workflow, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

private val succeeded = def("Succeeded")
private val job_ = def("job")
private val paramCount = hidden("paramCount")
private val script = hidden("script")
private val job__ = KubeApply.of(::JobRef).result("job")
private val params = local("params")

/** restartWorkflow publishes restart-workflow. */
fun restartWorkflow(): String = defineWorkflowStep(
	name = "restart-workflow",
	imports = listOf("vela/builtin", "vela/kube"),
	helpers = obj(
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		succeeded to obj(
			job_ to anyType,
			spread(BuiltinConditionalWait.with(obj(
				If(job_["\$returns", "value", "status"].isSet()) to obj(
					If(job_["\$returns", "value", "status", "succeeded"].isSet()) to obj(
						"\$params" to obj(
							"continue" to gt(job_["\$returns", "value", "status", "succeeded"], 0),
						),
					),
				),
			))),
		),
	),
	description = "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals",
	params = decl(obj(
		"at" to paramOf(stringType.matches("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})\$")).describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
		"after" to paramOf(stringType.matches("^[0-9]+(s|m|h|d)\$")).describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
		"every" to paramOf(stringType.matches("^[0-9]+(s|m|h|d)\$")).describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
	)),
	category = "Workflow Control",
	scope = "Application",
	idempotent = false,
	run = obj(
		paramCount to len(listFor(arr(
			"at",
			"after",
			"every",
		), { item -> onlyIf(field(at(params, item), "value").isSet(), 1) })),
		If(ne(paramCount, 1)) to obj(
			"validateParams" to call(BuiltinFail, BuiltinFailParams(
				message = As<String>(fmt("Exactly one of 'at', 'after', or 'every' parameters must be specified (found {})", paramCount)),
			)),
		),
		// The annotation value the script sets, in VALUE.
		script to stringType,
		If(p("at").isSet()) to obj(
			// A fixed timestamp, as given.
			script to fmt("VALUE=\"{}\"\nkubectl annotate application {} -n {} app.oam.dev/restart-workflow=\"\$VALUE\" --overwrite", p("at"), ctx["name"], ctx["namespace"]),
		),
		If(p("after").isSet()) to obj(
			// A duration from now, as a timestamp.
			script to fmt("DURATION=\"{}\"\n\n# Convert duration to seconds\nSECONDS=0\nif [[ \"\$DURATION\" =~ ^([0-9]+)s\$ ]]; then\n\tSECONDS=\${{BASH_REMATCH[1]}}\nelif [[ \"\$DURATION\" =~ ^([0-9]+)m\$ ]]; then\n\tSECONDS=\$((\${{BASH_REMATCH[1]}} * 60))\nelif [[ \"\$DURATION\" =~ ^([0-9]+)h\$ ]]; then\n\tSECONDS=\$((\${{BASH_REMATCH[1]}} * 3600))\nelif [[ \"\$DURATION\" =~ ^([0-9]+)d\$ ]]; then\n\tSECONDS=\$((\${{BASH_REMATCH[1]}} * 86400))\nelse\n\techo \"ERROR: Invalid duration format: \$DURATION (expected format: 30s, 5m, 1h, or 2d)\"\n\texit 1\nfi\n\n# Calculate future timestamp using seconds offset\nVALUE=\$(date -u -d \"@\$((\$(date +%s) + SECONDS))\" +%Y-%m-%dT%H:%M:%SZ)\necho \"Calculated timestamp for after '\$DURATION' (\$SECONDS seconds): \$VALUE\"\nkubectl annotate application {} -n {} app.oam.dev/restart-workflow=\"\$VALUE\" --overwrite", p("after"), ctx["name"], ctx["namespace"]),
		),
		If(p("every").isSet()) to obj(
			// A recurring interval, passed as the duration.
			script to fmt("VALUE=\"{}\"\nkubectl annotate application {} -n {} app.oam.dev/restart-workflow=\"\$VALUE\" --overwrite", p("every"), ctx["name"], ctx["namespace"]),
		),
		"job" to call(KubeApply.of(::JobRef), KubeApplyParamsOf<Job>(
			value = As<Job>(job(obj(
				"metadata" to obj(
					"name" to fmt("{}-restart-workflow-{}", ctx["name"], ctx["stepSessionID"]),
					"namespace" to "vela-system",
				),
				"spec" to obj(
					"backoffLimit" to 3,
					"template" to obj(
						"spec" to obj(
							"containers" to arr(
								obj(
									"name" to "kubectl-annotate",
									"image" to "bitnami/kubectl:latest",
									"command" to arr(
										"/bin/sh",
										"-c",
									),
									"args" to arr(
										script,
									),
								),
							),
							"restartPolicy" to "Never",
							"serviceAccountName" to "kubevela-vela-core",
						),
					),
				),
			))),
		)),
		"wait" to succeeded.with(obj(
			job_ to job__,
		)),
	),
)
