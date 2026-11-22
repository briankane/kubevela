// read-object, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// read_object publishes read-object.
pub fn read_object() -> String {
	Def {
		kind: "workflow-step",
		name: "read-object",
		imports: vec!["vela/kube"],
		spec: obj! {
			"description" => "Read Kubernetes objects from cluster for your workflow steps",
			"category" => "Resource Management",
			"params" => decl(obj! {
				"apiVersion" => t::string().describe("Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'").default("core.oam.dev/v1beta1"),
				"kind" => t::string().describe("Specify the kind of the object, defaults to Application").default("Application"),
				"name" => t::string().describe("Specify the name of the object"),
				"namespace" => t::string().describe("The namespace of the resource you want to read").default("default"),
				"cluster" => t::string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
			}),
			"run" => obj! {
				"output" => call(KUBE_READ, KubeReadParams {
					cluster: p("cluster").into(),
					value: as_val(obj! {
						"apiVersion" => p("apiVersion"),
						"kind" => p("kind"),
						"metadata" => obj! {
							"name" => p("name"),
							"namespace" => p("namespace"),
						},
					}),
					..Default::default()
				}),
			},
		},
		..Default::default()
	}
	.publish()
}
