// apply-object, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// apply_object publishes apply-object.
pub fn apply_object() -> String {
	let place = hidden("place");
	let at_ = local("at");
	WorkflowStepDefinition {
		name: "apply-object",
		imports: vec!["vela/kube"],
		description: "Apply raw kubernetes objects for your workflow steps".into(),
		params: decl(obj! {
			"value" => param_of(object_type()).describe("Specify Kubernetes native resource object to be applied"),
			"environment" => t::string().describe("The project's environment to use, in place of a namespace").optional(),
			"cluster" => t::string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
		}).into(),
		category: "Resource Management".into(),
		idempotent: true.into(),
		run: obj! {
			// The environment's namespace and cluster, or those given.
			place => obj! {
				If(p("environment").is_unset()) => obj! {
					"cluster" => p("cluster"),
				},
				If(p("environment").is_set()) => obj! {
					Let("at") => or_else(at(ctx().get(["project", "environments"]), p("environment")), fail(fmt!("the project has no environment {}", p("environment")))),
					"namespace" => at_.get("namespace"),
					"cluster" => first_of!(only_if(and(eq(p("cluster"), ""), eq(len(at_.get("clusters")), 1)), at(at_.get("clusters"), 0)), only_if(eq(p("cluster"), ""), fail(fmt!("environment {} is on several clusters: set cluster", p("environment")))), only_if(list::contains(at_.get("clusters"), p("cluster")), p("cluster")), fail(fmt!("environment {} is not on cluster {}", p("environment"), p("cluster")))),
				},
			},
			"apply" => KUBE_APPLY.call_with(obj! {
				"value" => p("value"),
				"cluster" => place.get("cluster"),
				If(p("environment").is_set()) => obj! {
					"value" => obj! {
						"metadata" => obj! {
							"namespace" => place.get("namespace"),
						},
					},
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
