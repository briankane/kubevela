// clean-jobs, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// clean_jobs publishes clean-jobs.
pub fn clean_jobs() -> String {
	let place = hidden("place");
	let at_ = local("at");
	let filter = local("filter");
	let targetNamespace = local("targetNamespace");
	WorkflowStepDefinition {
		name: "clean-jobs",
		imports: vec!["vela/kube"],
		description: "clean applied jobs in the cluster".into(),
		params: decl(obj! {
			"labelselector" => param_of(object_type()).optional(),
			"namespace" => t::string().default_from(ctx().get("namespace")),
			"cluster" => t::string().describe("The cluster to clean, default is the current control plane cluster").default(""),
			"environment" => t::string().describe("The project's environment to use, in place of a namespace").optional(),
		}).into(),
		category: "Resource Management".into(),
		idempotent: true.into(),
		run: obj! {
			// The environment's namespace and cluster, or those given.
			place => obj! {
				If(p("environment").is_unset()) => obj! {
					"namespace" => p("namespace"),
					"cluster" => p("cluster"),
				},
				If(p("environment").is_set()) => obj! {
					Let("at") => or_else(at(ctx().get(["project", "environments"]), p("environment")), fail(fmt!("the project has no environment {}", p("environment")))),
					"namespace" => at_.get("namespace"),
					"cluster" => first_of!(only_if(and(eq(p("cluster"), ""), eq(len(at_.get("clusters")), 1)), at(at_.get("clusters"), 0)), only_if(eq(p("cluster"), ""), fail(fmt!("environment {} is on several clusters: set cluster", p("environment")))), only_if(list::contains(at_.get("clusters"), p("cluster")), p("cluster")), fail(fmt!("environment {} is not on cluster {}", p("environment"), p("cluster")))),
				},
			},
			// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
			Let("targetNamespace") => fmt!("{}", place.get("namespace")),
			Let("filter") => obj! {
				"namespace" => targetNamespace.clone(),
				If(p("labelselector").is_set()) => obj! {
					"matchingLabels" => p("labelselector"),
				},
				If(p("labelselector").is_unset()) => obj! {
					"matchingLabels" => obj! {
						"workflow.oam.dev/name" => ctx().get("name"),
					},
				},
			},
			"cleanJobs" => call(KUBE_DELETE, KubeDeleteParams {
				cluster: place.get("cluster").into(),
				value: as_val(job(obj! {
					"metadata" => obj! {
						"name" => ctx().get("name"),
						"namespace" => targetNamespace.clone(),
					},
				})),
				filter: filter.clone().into(),
				..Default::default()
			}),
			"cleanPods" => call(KUBE_DELETE, KubeDeleteParams {
				cluster: place.get("cluster").into(),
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
