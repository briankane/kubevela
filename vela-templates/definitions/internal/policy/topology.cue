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
		// +ui:label=Cluster Labels
		clusterLabelSelector?: [string]: string
		// +usage=How many clusters each component needs. With fewer it runs where it can, and the status says so
		// +ui:label=Minimum Clusters
		// +ui:section=Placement
		minClusters?: int & >=0
		// +usage=How many clusters each component may be on. KubeVela chooses which, and keeps to them
		// +ui:label=Maximum Clusters
		// +ui:section=Placement
		maxClusters?: int & >=1
		// +usage=How long a cluster may not answer before a component with a maximum and no data there starts on another, such as 10m, or never. 5m by default
		// +ui:label=Start Elsewhere After
		// +ui:placeholder=5m
		// +ui:section=Placement
		startElsewhereAfter?: string
		// +usage=Components whose clusters differ from the others'
		// +ui:itemLabel=name
		// +ui:section=Placement
		components?: [...{
			// +usage=The component
			// +ui:label=Component
			// +ui:optionsFrom=components
			name: string
			// +usage=Go to the same clusters as this component. Use on its own
			// +ui:label=Same Clusters As
			// +ui:optionsFrom=components
			with?: string
			// +usage=Labels a cluster needs for it, besides those of the topology
			// +ui:label=Cluster Labels
			clusterLabelSelector?: [string]: string
			// +usage=How many clusters it needs, in place of the topology's minimum
			// +ui:label=Minimum Clusters
			minClusters?: int & >=0
			// +usage=How many clusters it may be on, in place of the topology's maximum
			// +ui:label=Maximum Clusters
			maxClusters?: int & >=1
			// +usage=How long its cluster may not answer, in place of the topology's time
			// +ui:label=Start Elsewhere After
			// +ui:placeholder=5m
			startElsewhereAfter?: string
		}]
		// +usage=Ignore empty cluster error
		// +ui:label=Allow Empty
		// +ui:advanced
		allowEmpty?: bool
		// +usage=Deprecated: Use clusterLabelSelector instead.
		// +ui:label=Cluster Selector
		// +ui:advanced
		clusterSelector?: [string]: string
		// +usage=The namespace by its raw name, where no environment is given; the Application's own by default
		namespace?: string
	}
}
