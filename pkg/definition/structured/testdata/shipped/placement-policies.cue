import "vela/definition"

topology: definition.#Policy & {
	description: "Describe the destination where components should be deployed to."
	params: {
		environment: {type: string, description: "Deploy to an environment of the project, on all its clusters or the ones selected below"}
		targets: {type: [...string], description: "Deploy to targets set up on the project or its Tenant. Use on their own"}
		clusters: {type: [...string], description: "Specify the names of the clusters to select."}
		clusterLabelSelector: {type: [string]: string, description: "Specify the label selector for clusters"}
		allowEmpty: {type: bool, description: "Ignore empty cluster error"}
		clusterSelector: {type: [string]: string, description: "Deprecated: Use clusterLabelSelector instead."}
		namespace: {type: string, description: "The namespace by its raw name, where no environment is given; the Application's own by default"}
	}
}

replication: definition.#Policy & {
	description: "Describe the configuration to replicate components when deploying resources, it only works with specified `deploy` step in workflow."
	params: {
		keys: {type: [...string], required: true, description: "Spicify the keys of replication. Every key coresponds to a replication components"}
		selector: {type: [...string], description: "Specify the components which will be replicated."}
	}
}
