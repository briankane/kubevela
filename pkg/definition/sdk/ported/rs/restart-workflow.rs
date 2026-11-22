// restart-workflow, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// restart_workflow publishes restart-workflow.
pub fn restart_workflow() -> String {
	let succeeded = def("Succeeded");
	let job_ = def("job");
	let paramCount = hidden("paramCount");
	let script = hidden("script");
	let job__ = local("job");
	let k = local("k");
	let params = local("params");
	WorkflowStepDefinition {
		name: "restart-workflow",
		imports: vec!["vela/builtin", "vela/kube"],
		helpers: Some(obj! {
			// #Succeeded waits until the Job applied as job has a succeeded pod.
			succeeded => obj! {
				job_ => any_type(),
				embed() => all!(BUILTIN_CONDITIONAL_WAIT, obj! {
					clauses!(If(job_.get("$returns").get("value").get("status").is_set()), If(job_.get("$returns").get("value").get("status").get("succeeded").is_set())) => obj! {
						"$params" => obj! {
							"continue" => gt(job_.get("$returns").get("value").get("status").get("succeeded"), 0),
						},
					},
				}),
			},
		}.into_value()),
		description: "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals".into(),
		category: "Workflow Control".into(),
		scope: "Application".into(),
		params: decl(obj! {
			"at" => param_of(string_type().matches("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$")).describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
			"after" => param_of(string_type().matches("^[0-9]+(s|m|h|d)$")).describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
			"every" => param_of(string_type().matches("^[0-9]+(s|m|h|d)$")).describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
		}).into(),
		run: obj! {
			paramCount => len(arr![
				each(clauses!(For("k", arr![
					"at",
					"after",
					"every",
				]), If(field!(at(params.clone(), k.clone()), "value").is_set())), 1),
			]),
			If(ne(paramCount.clone(), 1)) => obj! {
				"validateParams" => call(BUILTIN_FAIL, BuiltinFailParams {
					message: as_val(fmt!("Exactly one of 'at', 'after', or 'every' parameters must be specified (found {})", paramCount.clone())),
					..Default::default()
				}),
			},
			// The annotation value the script sets, in VALUE.
			script => string_type(),
			If(p("at").is_set()) => obj! {
				// A fixed timestamp, as given.
				script => cue(r#""""
				VALUE="\(params.at.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				""""#),
			},
			If(p("after").is_set()) => obj! {
				// A duration from now, as a timestamp.
				script => cue(r#""""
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
				script => cue(r#""""
				VALUE="\(params.every.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				""""#),
			},
			"job" => call(KUBE_APPLY, KubeApplyParams {
				value: as_val(job(obj! {
					"metadata" => obj! {
						"name" => fmt!("{}-restart-workflow-{}", ctx().get("name"), ctx().get("stepSessionID")),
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
											script.clone(),
										],
									},
								],
								"restartPolicy" => "Never",
								"serviceAccountName" => "kubevela-vela-core",
							},
						},
					},
				})),
				..Default::default()
			}),
			"wait" => all!(succeeded.clone(), obj! {
				job_ => job__.clone(),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
