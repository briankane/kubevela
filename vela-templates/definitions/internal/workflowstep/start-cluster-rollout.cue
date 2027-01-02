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
		"scope.oam.dev/operation":       "true"
		"scope.oam.dev/cluster-rollout": "true"
	}
	description: "Create a ClusterRollout in the namespace of the Operation, or of the ClusterRollout that the step is of, and wait until it is over. It fails when the rollout does. A ClusterRollout can start others only where it has no targetBlueprint, and none started it. Where it has targetBlueprints, it starts those of them only."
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
			if parameter.breakRequirements {
				breakRequirements: true
			}
		}
	}

	parameter: {
		// +usage=The ClusterBlueprint, in the same namespace
		blueprint: string
		// +usage=Its ClusterBlueprintRevision. If left empty, the one that the ClusterRollout settled for it in targetBlueprints, or else the newest published
		revision: *"" | string
		// +usage=The ClusterRolloutStrategy to go by. If left empty, every cluster is moved at once, and put back if one is not healthy in time
		strategy: *"" | string
		// +usage=Labels of the clusters to move. All that follow the blueprint, if left out
		matchLabels?: [string]: string
		// +usage=Move a cluster even where others require it to stay on the version it is on
		breakRequirements: *false | bool
	}
}
