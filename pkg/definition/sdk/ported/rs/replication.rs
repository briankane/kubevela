// replication, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// replication publishes replication.
pub fn replication() -> String {
	PolicyDefinition {
		name: "replication",
		description: "Describe the configuration to replicate components when deploying resources, it only works with specified `deploy` step in workflow.".into(),
		params: decl(obj! {
			"keys" => t::list(t::string()).describe("Spicify the keys of replication. Every key coresponds to a replication components"),
			"selector" => t::list(t::string()).describe("Specify the components which will be replicated.").optional(),
		}).into(),
		..Default::default()
	}
	.publish()
}
