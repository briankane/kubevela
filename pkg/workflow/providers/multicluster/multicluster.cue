// multicluster.cue

#ListClusters: {
	#provider: "multicluster"
	#do:       "list-clusters"

	$returns?: {
		outputs: {
			clusters: [...string]
		}
	}
}

// Every placement that topology policies come to, whichever component it is for. To deploy, use #PlaceComponents, which goes by
// what the topologies say of each component.
#GetPlacementsFromTopologyPolicies: {
	#provider: "multicluster"
	#do:       "get-placements-from-topology-policies"

	$params: {
		policies: [...string]
	}
	$returns?: {
		placements: [...{
			cluster:   string
			namespace: string
		}]
	}
}

#Deploy: {
	#provider: "multicluster"
	#do:       "deploy"

	$params: {
		policies: [...string]
		parallelism:              int
		ignoreTerraformComponent: bool
		inlinePolicies: *[] | [...{...}]
		// Clusters that components leave, or don't go to, in this deploy.
		moveOff?: [...#MoveOff]
	}
	$returns?: {...}
}

// Has a component leave a cluster, or not go there. One that goes to a chosen number of clusters gets another in its place, and is
// removed from the one it left once it is up there. One that goes to every cluster is back at the next deploy without this.
#MoveOff: {
	component: string
	cluster:   string
	// Leave even where there is data beside the component, or where the cluster can't say. Otherwise that fails the step.
	withData?: bool
}

// Decides where components go, as the deploy step does: by the counts and labels of their topologies, what they read, the planes
// they need, and where they already are. The choice is recorded, so later deploys keep to it and what a component left is removed.
// It applies nothing: do that with oam.#ApplyComponent.
#PlaceComponents: {
	#provider: "multicluster"
	#do:       "place-components"

	$params: {
		// Names of the Application's policies. The hub, if there is no topology among them.
		policies: [...string]
		inlinePolicies?: [...{...}]
		// All of the Application's, if left out.
		components?: [...string]
		moveOff?: [...#MoveOff]
	}
	$returns?: {
		// In the Application's order.
		components: [...{
			name: string
			placements: [...{
				cluster:   string
				namespace: string
			}]
		}]
	}
}

// Reads where components are, and where their topologies last had them go.
#ComponentPlacements: {
	#provider: "multicluster"
	#do:       "component-placements"

	$params: {
		// All of the Application's, if left out.
		component?: string
	}
	$returns?: {
		components: [...{
			name: string
			// The clusters that have something of it.
			on: [...string]
			// Only those that say something of the component, or that it doesn't go everywhere by.
			topologies: [...{
				name: string
				clusters: [...string]
				minClusters: int
				// All the clusters it could go to.
				suitable: [...string]
				// Those of clusters that lost a label it asks for.
				staying: [...string]
				// Those it left that still have something of it.
				leaving: [...string]
				// Those of clusters that had no data beside it when last looked at.
				withoutData: [...string]
			}]
		}]
	}
}
