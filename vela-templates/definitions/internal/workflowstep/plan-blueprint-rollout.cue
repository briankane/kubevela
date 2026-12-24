import (
	"vela/operation"
)

"plan-blueprint-rollout": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Operations"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Put the clusters that follow a ClusterBlueprint in waves, to be moved to one of its revisions, and keep other rollouts off them. In an OperationTemplate in vela-system only."
}
template: {
	plan: operation.#PlanRollout & {
		$params: {
			blueprint: parameter.blueprint
			if parameter.revision != _|_ {
				revision: parameter.revision
			}
			waves: parameter.waves
		}
	}

	parameter: {
		// +usage=The ClusterBlueprint, in the Operation's namespace
		blueprint: string
		// +usage=Its ClusterBlueprintRevision. The newest published, if left out
		revision?: string
		// +usage=The waves, in order. A cluster is in the first that picks it
		waves: [...{
			// +usage=What the wave is called
			name: string
			// +usage=Labels of the clusters in it. Every cluster left, if left out
			matchLabels?: [string]: string
			// +usage=How many clusters at most. The rest are left to the waves after it
			maxClusters?: int
		}]
	}
}
