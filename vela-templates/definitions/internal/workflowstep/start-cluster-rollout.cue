import (
	"vela/fleet"
)

"start-cluster-rollout": {
	type: "workflow-step"
	attributes: idempotent: false
	annotations: {
		"category": "Cluster Management"
	}
	labels: {
		"scope.oam.dev/operation": "true"
	}
	description: "Create a ClusterRollout in the Operation's namespace, and wait until it is over. It fails when the rollout does."
}
template: {
	rollout: fleet.#RunRollout & {
		$params: {
			blueprint: parameter.blueprint
			if parameter.revision != "" {
				revision: parameter.revision
			}
			if parameter.strategy != "" {
				strategy: parameter.strategy
			}
			if parameter.matchLabels != _|_ {
				matchLabels: parameter.matchLabels
			}
		}
	}

	parameter: {
		// +usage=The ClusterBlueprint, in the Operation's namespace
		blueprint: string
		// +usage=Its ClusterBlueprintRevision. The newest published, if left empty
		revision: *"" | string
		// +usage=The ClusterRolloutStrategy to go by. If left empty, every cluster is moved at once, and put back if one is not healthy in time
		strategy: *"" | string
		// +usage=Labels of the clusters to move. All that follow the blueprint, if left out
		matchLabels?: [string]: string
	}
}
