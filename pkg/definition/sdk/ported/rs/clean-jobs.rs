// clean-jobs, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// clean_jobs publishes clean-jobs.
pub fn clean_jobs() -> String {
	let filter = local("filter");
	let targetNamespace = local("targetNamespace");
	WorkflowStepDefinition {
		name: "clean-jobs",
		imports: vec!["vela/kube"],
		description: "clean applied jobs in the cluster".into(),
		category: "Resource Management".into(),
		params: decl(obj! {
			"labelselector" => t::cue("{...}").optional(),
			"namespace" => t::string().default_cue("context.namespace"),
		}).into(),
		run: obj! {
			// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
			Let("targetNamespace") => cue("\"\\(params.namespace.value)\""),
			Let("filter") => obj! {
				"namespace" => targetNamespace.clone(),
				If(p("labelselector").is_set()) => obj! {
					"matchingLabels" => p("labelselector"),
				},
				If(not(p("labelselector").is_set())) => obj! {
					"matchingLabels" => obj! {
						"workflow.oam.dev/name" => ctx().get("name"),
					},
				},
			},
			"cleanJobs" => call(KUBE_DELETE, KubeDeleteParams {
				value: KubeDeleteParamsValue {
					api_version: "batch/v1".into(),
					kind: "Job".into(),
					metadata: KubeDeleteParamsValueMetadata {
						name: ctx().get("name").into(),
						namespace: targetNamespace.clone().into(),
						..Default::default()
					}.into(),
					..Default::default()
				}.into(),
				filter: filter.clone().into(),
				..Default::default()
			}),
			"cleanPods" => call(KUBE_DELETE, KubeDeleteParams {
				value: KubeDeleteParamsValue {
					api_version: "v1".into(),
					kind: "pod".into(),
					metadata: KubeDeleteParamsValueMetadata {
						name: ctx().get("name").into(),
						namespace: targetNamespace.clone().into(),
						..Default::default()
					}.into(),
					..Default::default()
				}.into(),
				filter: filter.clone().into(),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
