// restart-workflow, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// restart_workflow publishes restart-workflow.
pub fn restart_workflow() -> String {
	Def {
		kind: "workflow-step",
		name: "restart-workflow",
		imports: vec!["vela/builtin", "vela/kube"],
		helpers: Some(obj! {
			// #Succeeded waits until the Job applied as job has a succeeded pod.
			"#Succeeded" => cue(r#"{
	#job: _
	builtin.#ConditionalWait & {
		if #job.$returns.value.status != _|_ if #job.$returns.value.status.succeeded != _|_ {
			$params: continue: #job.$returns.value.status.succeeded > 0
		}
	}
}"#),
		}),
		spec: obj! {
			"description" => "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals",
			"category" => "Workflow Control",
			"scope" => "Application",
			"params" => decl(obj! {
				"at" => t::cue("string & =~\"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$\"").describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
				"after" => t::cue("string & =~\"^[0-9]+(s|m|h|d)$\"").describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
				"every" => t::cue("string & =~\"^[0-9]+(s|m|h|d)$\"").describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
			}),
			"run" => obj! {
				"_paramCount" => cue("len([for k in [\"at\", \"after\", \"every\"] if params[k].value != _|_ {1}])"),
				If(ne(cue("_paramCount"), 1)) => obj! {
					"validateParams" => call(BUILTIN_FAIL, BuiltinFailParams {
						message: cue("\"Exactly one of 'at', 'after', or 'every' parameters must be specified (found \\(_paramCount))\"").into(),
						..Default::default()
					}),
				},
				// The annotation value the script sets, in VALUE.
				"_script" => cue("string"),
				If(p("at").is_set()) => obj! {
					// A fixed timestamp, as given.
					"_script" => cue(r#""""
				VALUE="\(params.at.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				""""#),
				},
				If(p("after").is_set()) => obj! {
					// A duration from now, as a timestamp.
					"_script" => cue(r#""""
				DURATION="\(params.after.value)"

				# Convert duration to seconds
				SECONDS=0
				if [[ "$DURATION" =~ ^([0-9]+)s$ ]]; then
					SECONDS=${BASH_REMATCH[1]}
				elif [[ "$DURATION" =~ ^([0-9]+)m$ ]]; then
					SECONDS=$((${BASH_REMATCH[1]} * 60))
				elif [[ "$DURATION" =~ ^([0-9]+)h$ ]]; then
					SECONDS=$((${BASH_REMATCH[1]} * 3600))
				elif [[ "$DURATION" =~ ^([0-9]+)d$ ]]; then
					SECONDS=$((${BASH_REMATCH[1]} * 86400))
				else
					echo "ERROR: Invalid duration format: $DURATION (expected format: 30s, 5m, 1h, or 2d)"
					exit 1
				fi

				# Calculate future timestamp using seconds offset
				VALUE=$(date -u -d "@$(($(date +%s) + SECONDS))" +%Y-%m-%dT%H:%M:%SZ)
				echo "Calculated timestamp for after '$DURATION' ($SECONDS seconds): $VALUE"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				""""#),
				},
				If(p("every").is_set()) => obj! {
					// A recurring interval, passed as the duration.
					"_script" => cue(r#""""
				VALUE="\(params.every.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				""""#),
				},
				"job" => call(KUBE_APPLY, KubeApplyParams {
					value: as_val(obj! {
						"apiVersion" => "batch/v1",
						"kind" => "Job",
						"metadata" => obj! {
							"name" => cue("\"\\(context.name)-restart-workflow-\\(context.stepSessionID)\""),
							"namespace" => "vela-system",
						},
						"spec" => obj! {
							"backoffLimit" => 3,
							"template" => obj! {
								"spec" => obj! {
									"containers" => arr![
										obj! {
											"name" => "kubectl-annotate",
											"image" => "bitnami/kubectl:latest",
											"command" => arr![
												"/bin/sh",
												"-c",
											],
											"args" => arr![
												cue("_script"),
											],
										},
									],
									"restartPolicy" => "Never",
									"serviceAccountName" => "kubevela-vela-core",
								},
							},
						},
					}),
					..Default::default()
				}),
				"wait" => all!(cue("#Succeeded"), obj! {
					"#job" => cue("job"),
				}),
			},
		},
		..Default::default()
	}
	.publish()
}
