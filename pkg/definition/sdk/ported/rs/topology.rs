// topology, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// topology publishes topology.
pub fn topology() -> String {
	Def {
		kind: "policy",
		name: "topology",
		spec: obj! {
			"description" => "Describe the destination where components should be deployed to.",
			"params" => decl(obj! {
				"clusters" => t::list(t::string()).describe("Specify the names of the clusters to select.").optional(),
				"clusterLabelSelector" => t::cue(r#"{
	[string]: string
}"#).describe("Specify the label selector for clusters").optional(),
				"allowEmpty" => t::bool().describe("Ignore empty cluster error").optional(),
				"clusterSelector" => t::cue(r#"{
	[string]: string
}"#).describe("Deprecated: Use clusterLabelSelector instead.").optional(),
				"namespace" => t::string().describe("Specify the target namespace to deploy in the selected clusters, default inherit the original namespace.").optional(),
			}),
		},
		..Default::default()
	}
	.publish()
}
