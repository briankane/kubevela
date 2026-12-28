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
		// +usage=How many clusters each component needs. With fewer it runs where it can, and the status says so
		minClusters?: int & >=0
		// +usage=How many clusters each component may be on. KubeVela chooses which, and keeps to them
		maxClusters?: int & >=1
		// +usage=How long a cluster may not answer before a component with a number above and no data there starts on another, such as 10m, or never. 5m by default
		startElsewhereAfter?: string
		// +usage=Components whose clusters differ from the others'
		components?: [...{
			// +usage=The component
			name: string
			// +usage=How many clusters it needs, in place of the number above
			minClusters?: int & >=0
			// +usage=How many clusters it may be on, in place of the number above
			maxClusters?: int & >=1
			// +usage=How long its cluster may not answer, in place of the time above
			startElsewhereAfter?: string
			// +usage=Labels a cluster needs for it, besides the ones above
			clusterLabelSelector?: [string]: string
			// +usage=Go to the same clusters as this component. Use on its own
			with?: string
		}]
		// +usage=Ignore empty cluster error
		allowEmpty?: bool
		// +usage=Deprecated: Use clusterLabelSelector instead.
		clusterSelector?: [string]: string
		// +usage=The namespace by its raw name, where no environment is given; the Application's own by default
		namespace?: string
	}
}
