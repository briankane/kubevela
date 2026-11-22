// restart-workflow, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** restartWorkflow publishes restart-workflow. */
fun restartWorkflow(): String = define(
	kind = "workflow-step",
	name = "restart-workflow",
	imports = listOf("vela/builtin", "vela/kube"),
	helpers = obj(
		// #Succeeded waits until the Job applied as job has a succeeded pod.
		"#Succeeded" to cue("{\n\t#job: _\n\tbuiltin.#ConditionalWait & {\n\t\tif #job.\$returns.value.status != _|_ if #job.\$returns.value.status.succeeded != _|_ {\n\t\t\t\$params: continue: #job.\$returns.value.status.succeeded > 0\n\t\t}\n\t}\n}"),
	),
	spec = obj(
		"description" to "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals",
		"category" to "Workflow Control",
		"scope" to "Application",
		"params" to decl(obj(
			"at" to t.cue("string & =~\"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})\$\"").describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
			"after" to t.cue("string & =~\"^[0-9]+(s|m|h|d)\$\"").describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
			"every" to t.cue("string & =~\"^[0-9]+(s|m|h|d)\$\"").describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
		)),
		"run" to obj(
			"_paramCount" to cue("len([for k in [\"at\", \"after\", \"every\"] if params[k].value != _|_ {1}])"),
			If(ne(cue("_paramCount"), 1)) to obj(
				"validateParams" to call(BuiltinFail, BuiltinFailParams(
					message = cue("\"Exactly one of 'at', 'after', or 'every' parameters must be specified (found \\(_paramCount))\""),
				)),
			),
			// The annotation value the script sets, in VALUE.
			"_script" to cue("string"),
			If(p("at").isSet()) to obj(
				// A fixed timestamp, as given.
				"_script" to cue("\"\"\"\n\t\t\t\tVALUE=\"\\(params.at.value)\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"\$VALUE\" --overwrite\n\t\t\t\t\"\"\""),
			),
			If(p("after").isSet()) to obj(
				// A duration from now, as a timestamp.
				"_script" to cue("\"\"\"\n\t\t\t\tDURATION=\"\\(params.after.value)\"\n\n\t\t\t\t# Convert duration to seconds\n\t\t\t\tSECONDS=0\n\t\t\t\tif [[ \"\$DURATION\" =~ ^([0-9]+)s\$ ]]; then\n\t\t\t\t\tSECONDS=\${BASH_REMATCH[1]}\n\t\t\t\telif [[ \"\$DURATION\" =~ ^([0-9]+)m\$ ]]; then\n\t\t\t\t\tSECONDS=\$((\${BASH_REMATCH[1]} * 60))\n\t\t\t\telif [[ \"\$DURATION\" =~ ^([0-9]+)h\$ ]]; then\n\t\t\t\t\tSECONDS=\$((\${BASH_REMATCH[1]} * 3600))\n\t\t\t\telif [[ \"\$DURATION\" =~ ^([0-9]+)d\$ ]]; then\n\t\t\t\t\tSECONDS=\$((\${BASH_REMATCH[1]} * 86400))\n\t\t\t\telse\n\t\t\t\t\techo \"ERROR: Invalid duration format: \$DURATION (expected format: 30s, 5m, 1h, or 2d)\"\n\t\t\t\t\texit 1\n\t\t\t\tfi\n\n\t\t\t\t# Calculate future timestamp using seconds offset\n\t\t\t\tVALUE=\$(date -u -d \"@\$((\$(date +%s) + SECONDS))\" +%Y-%m-%dT%H:%M:%SZ)\n\t\t\t\techo \"Calculated timestamp for after '\$DURATION' (\$SECONDS seconds): \$VALUE\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"\$VALUE\" --overwrite\n\t\t\t\t\"\"\""),
			),
			If(p("every").isSet()) to obj(
				// A recurring interval, passed as the duration.
				"_script" to cue("\"\"\"\n\t\t\t\tVALUE=\"\\(params.every.value)\"\n\t\t\t\tkubectl annotate application \\(context.name) -n \\(context.namespace) app.oam.dev/restart-workflow=\"\$VALUE\" --overwrite\n\t\t\t\t\"\"\""),
			),
			"job" to call(KubeApply, KubeApplyParams(
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "batch/v1",
					"kind" to "Job",
					"metadata" to obj(
						"name" to cue("\"\\(context.name)-restart-workflow-\\(context.stepSessionID)\""),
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
											cue("_script"),
										),
									),
								),
								"restartPolicy" to "Never",
								"serviceAccountName" to "kubevela-vela-core",
							),
						),
					),
				)),
			)),
			"wait" to all(cue("#Succeeded"), obj(
				"#job" to cue("job"),
			)),
		),
	),
)
