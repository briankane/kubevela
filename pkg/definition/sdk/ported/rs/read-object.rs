// read-object, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// read_object publishes read-object.
pub fn read_object() -> String {
	let place = hidden("place");
	let at_ = local("at");
	WorkflowStepDefinition {
		name: "read-object",
		imports: vec!["vela/kube"],
		description: "Read Kubernetes objects from cluster for your workflow steps".into(),
		params: decl(obj! {
			"apiVersion" => t::string().describe("Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'").default("core.oam.dev/v1beta1"),
			"kind" => t::string().describe("Specify the kind of the object, defaults to Application").default("Application"),
			"name" => t::string().describe("Specify the name of the object"),
			"environment" => t::string().describe("The project's environment to use, in place of a namespace").optional(),
			"namespace" => t::string().describe("The namespace of the resource you want to read").default("default"),
			"cluster" => t::string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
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
			"output" => call(KUBE_READ, KubeReadParams {
				cluster: place.get("cluster").into(),
				value: as_val(obj! {
					"apiVersion" => p("apiVersion"),
					"kind" => p("kind"),
					"metadata" => obj! {
						"name" => p("name"),
						"namespace" => place.get("namespace"),
					},
				}),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
