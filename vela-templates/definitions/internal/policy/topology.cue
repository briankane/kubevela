"topology": {
	annotations: {}
	description: "Describe the destination where components should be deployed to."
	labels: {}
	attributes: {}
	type: "policy"
}

template: {
	parameter: {
		// +usage=Deploy to an environment of the project, on all its clusters or the ones selected below
		environment?: string
		// +usage=Deploy to targets set up on the project or its Tenant. Use on their own
		targets?: [...string]
		// +usage=Specify the names of the clusters to select.
		clusters?: [...string]
		// +usage=Specify the label selector for clusters
		clusterLabelSelector?: [string]: string
		// +usage=Ignore empty cluster error
		allowEmpty?: bool
		// +usage=Deprecated: Use clusterLabelSelector instead.
		clusterSelector?: [string]: string
		// +usage=The namespace by its raw name, where no environment is given; the Application's own by default
		namespace?: string
	}
}
