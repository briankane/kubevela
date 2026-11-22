// restart-workflow, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val succeeded = def("Succeeded")
private val job_ = def("job")
private val paramCount = hidden("paramCount")
private val script = hidden("script")
private val job__ = local("job")
private val k = local("k")
private val params = local("params")

/** restartWorkflow publishes restart-workflow. */
fun restartWorkflow(): String = defineWorkflowStep(
	name = "restart-workflow",
	imports = listOf("vela/builtin", "vela/kube"),
	helpers = obj(
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		succeeded to obj(
			job_ to anyType,
			embed() to all(BuiltinConditionalWait, obj(
				clauses(If(job_["\$returns"]["value"]["status"].isSet()), If(job_["\$returns"]["value"]["status"]["succeeded"].isSet())) to obj(
					"\$params" to obj(
						"continue" to gt(job_["\$returns"]["value"]["status"]["succeeded"], 0),
					),
				),
			)),
		),
	),
	description = "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals",
	category = "Workflow Control",
	scope = "Application",
	params = decl(obj(
		"at" to paramOf(stringType.matches("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})\$")).describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
		"after" to paramOf(stringType.matches("^[0-9]+(s|m|h|d)\$")).describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
		"every" to paramOf(stringType.matches("^[0-9]+(s|m|h|d)\$")).describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
	)),
	run = obj(
		paramCount to len(arr(
			each(clauses(For("k", arr(
				"at",
				"after",
				"every",
			)), If(field(at(params, k), "value").isSet())), 1),
		)),
		If(ne(paramCount, 1)) to obj(
			"validateParams" to call(BuiltinFail, BuiltinFailParams(
				message = As<String>(fmt("Exactly one of 'at', 'after', or 'every' parameters must be specified (found {})", paramCount)),
			)),
		),
		// The annotation value the script sets, in VALUE.
		script to stringType,
		If(p("at").isSet()) to obj(
			// A fixed timestamp, as given.
			script to cue("\"\"\"\n\t\t\t\tVALUE=\"\\(params.at.value)\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"\$VALUE\" --overwrite\n\t\t\t\t\"\"\""),
		),
		If(p("after").isSet()) to obj(
			// A duration from now, as a timestamp.
			script to cue("\"\"\"\n\t\t\t\tDURATION=\"\\(params.after.value)\"\n\n\t\t\t\t# Convert duration to seconds\n\t\t\t\tSECONDS=0\n\t\t\t\tif [[ \"\$DURATION\" =~ ^([0-9]+)s\$ ]]; then\n\t\t\t\t\tSECONDS=\${BASH_REMATCH[1]}\n\t\t\t\telif [[ \"\$DURATION\" =~ ^([0-9]+)m\$ ]]; then\n\t\t\t\t\tSECONDS=\$((\${BASH_REMATCH[1]} * 60))\n\t\t\t\telif [[ \"\$DURATION\" =~ ^([0-9]+)h\$ ]]; then\n\t\t\t\t\tSECONDS=\$((\${BASH_REMATCH[1]} * 3600))\n\t\t\t\telif [[ \"\$DURATION\" =~ ^([0-9]+)d\$ ]]; then\n\t\t\t\t\tSECONDS=\$((\${BASH_REMATCH[1]} * 86400))\n\t\t\t\telse\n\t\t\t\t\techo \"ERROR: Invalid duration format: \$DURATION (expected format: 30s, 5m, 1h, or 2d)\"\n\t\t\t\t\texit 1\n\t\t\t\tfi\n\n\t\t\t\t# Calculate future timestamp using seconds offset\n\t\t\t\tVALUE=\$(date -u -d \"@\$((\$(date +%s) + SECONDS))\" +%Y-%m-%dT%H:%M:%SZ)\n\t\t\t\techo \"Calculated timestamp for after '\$DURATION' (\$SECONDS seconds): \$VALUE\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"\$VALUE\" --overwrite\n\t\t\t\t\"\"\""),
		),
		If(p("every").isSet()) to obj(
			// A recurring interval, passed as the duration.
			script to cue("\"\"\"\n\t\t\t\tVALUE=\"\\(params.every.value)\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"\$VALUE\" --overwrite\n\t\t\t\t\"\"\""),
		),
		"job" to call(KubeApply, KubeApplyParams(
			value = As<Map<String, Val<Any?>>>(job(obj(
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
		"wait" to all(succeeded, obj(
			job_ to job__,
		)),
	),
)
