// replication, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// replication publishes replication.
pub fn replication() -> String {
	Def {
		kind: "policy",
		name: "replication",
		spec: obj! {
			"description" => "Describe the configuration to replicate components when deploying resources, it only works with specified `deploy` step in workflow.",
			"params" => decl(obj! {
				"keys" => t::list(t::string()).describe("Spicify the keys of replication. Every key coresponds to a replication components"),
				"selector" => t::list(t::string()).describe("Specify the components which will be replicated.").optional(),
			}),
		},
		..Default::default()
	}
	.publish()
}
