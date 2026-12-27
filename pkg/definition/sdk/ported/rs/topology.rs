// topology, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// topology publishes topology.
pub fn topology() -> String {
	PolicyDefinition {
		name: "topology",
		description: "Describe the destination where components should be deployed to.".into(),
		params: decl(obj! {
			"environment" => t::string().describe("Deploy to an environment of the project, on all its clusters or the ones selected below").optional(),
			"targets" => t::list(t::string()).describe("Deploy to targets set up on the project or its Tenant. Use on their own").optional(),
			"clusters" => t::list(t::string()).describe("Specify the names of the clusters to select.").optional(),
			"clusterLabelSelector" => param_of(map_type(string_type())).describe("Specify the label selector for clusters").optional(),
			"allowEmpty" => t::bool().describe("Ignore empty cluster error").optional(),
			"clusterSelector" => param_of(map_type(string_type())).describe("Deprecated: Use clusterLabelSelector instead.").optional(),
			"namespace" => t::string().describe("The namespace by its raw name, where no environment is given; the Application's own by default").optional(),
		}).into(),
		..Default::default()
	}
	.publish()
}
