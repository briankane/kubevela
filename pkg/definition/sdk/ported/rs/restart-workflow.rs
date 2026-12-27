// restart-workflow, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{Job, JobRef};

/// restart_workflow publishes restart-workflow.
pub fn restart_workflow() -> String {
	let succeeded = def("Succeeded");
	let job_ = def("job");
	let paramCount = hidden("paramCount");
	let script = hidden("script");
	let job__ = KUBE_APPLY.of(JobRef).result("job");
	let params = local("params");
	WorkflowStepDefinition {
		name: "restart-workflow",
		imports: vec!["vela/builtin", "vela/kube"],
		helpers: Some(obj! {
			// #Succeeded waits until the Job applied as job has a succeeded pod.
			succeeded => obj! {
				job_ => any_type(),
				..BUILTIN_CONDITIONAL_WAIT.with(obj! {
					If(job_.get(["$returns", "value", "status"]).is_set()) => obj! {
						If(job_.get(["$returns", "value", "status", "succeeded"]).is_set()) => obj! {
							"$params" => obj! {
								"continue" => gt(job_.get(["$returns", "value", "status", "succeeded"]), 0),
							},
						},
					},
				}),
			},
		}.into_value()),
		description: "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals".into(),
		params: decl(obj! {
			"at" => param_of(string_type().matches("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$")).describe("Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")").optional(),
			"after" => param_of(string_type().matches("^[0-9]+(s|m|h|d)$")).describe("Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")").optional(),
			"every" => param_of(string_type().matches("^[0-9]+(s|m|h|d)$")).describe("Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")").optional(),
		}).into(),
		category: "Workflow Control".into(),
		scope: "Application".into(),
		idempotent: false.into(),
		run: obj! {
			paramCount => len(list_for(arr![
				"at",
				"after",
				"every",
			], |item| only_if(field!(at(params.clone(), item.clone()), "value").is_set(), 1))),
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
				script => fmt!("VALUE=\"{}\"\nkubectl annotate application {} -n {} app.oam.dev/restart-workflow=\"$VALUE\" --overwrite", p("at"), ctx().get("name"), ctx().get("namespace")),
			},
			If(p("after").is_set()) => obj! {
				// A duration from now, as a timestamp.
				script => fmt!("DURATION=\"{}\"\n\n# Convert duration to seconds\nSECONDS=0\nif [[ \"$DURATION\" =~ ^([0-9]+)s$ ]]; then\n\tSECONDS=${{BASH_REMATCH[1]}}\nelif [[ \"$DURATION\" =~ ^([0-9]+)m$ ]]; then\n\tSECONDS=$((${{BASH_REMATCH[1]}} * 60))\nelif [[ \"$DURATION\" =~ ^([0-9]+)h$ ]]; then\n\tSECONDS=$((${{BASH_REMATCH[1]}} * 3600))\nelif [[ \"$DURATION\" =~ ^([0-9]+)d$ ]]; then\n\tSECONDS=$((${{BASH_REMATCH[1]}} * 86400))\nelse\n\techo \"ERROR: Invalid duration format: $DURATION (expected format: 30s, 5m, 1h, or 2d)\"\n\texit 1\nfi\n\n# Calculate future timestamp using seconds offset\nVALUE=$(date -u -d \"@$(($(date +%s) + SECONDS))\" +%Y-%m-%dT%H:%M:%SZ)\necho \"Calculated timestamp for after '$DURATION' ($SECONDS seconds): $VALUE\"\nkubectl annotate application {} -n {} app.oam.dev/restart-workflow=\"$VALUE\" --overwrite", p("after"), ctx().get("name"), ctx().get("namespace")),
			},
			If(p("every").is_set()) => obj! {
				// A recurring interval, passed as the duration.
				script => fmt!("VALUE=\"{}\"\nkubectl annotate application {} -n {} app.oam.dev/restart-workflow=\"$VALUE\" --overwrite", p("every"), ctx().get("name"), ctx().get("namespace")),
			},
			"job" => call(KUBE_APPLY.of(JobRef), KubeApplyParamsOf::<Job> {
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
			"wait" => succeeded.clone().with(obj! {
				job_ => job__.clone(),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
