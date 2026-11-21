import "vela/definition"

topology: definition.#Policy & {
	description: "Describe the destination where components should be deployed to."
	params: {
		clusters: {type: [...string], description: "Specify the names of the clusters to select."}
		clusterLabelSelector: {type: [string]: string, description: "Specify the label selector for clusters"}
		allowEmpty: {type: bool, description: "Ignore empty cluster error"}
		clusterSelector: {type: [string]: string, description: "Deprecated: Use clusterLabelSelector instead."}
		namespace: {type: string, description: "Specify the target namespace to deploy in the selected clusters, default inherit the original namespace."}
	}
}

replication: definition.#Policy & {
	description: "Describe the configuration to replicate components when deploying resources, it only works with specified `deploy` step in workflow."
	params: {
		keys: {type: [...string], required: true, description: "Spicify the keys of replication. Every key coresponds to a replication components"}
		selector: {type: [...string], description: "Specify the components which will be replicated."}
	}
}
