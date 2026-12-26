import (
	"vela/fleet"
)

"roll-clusters": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Cluster Management"
	}
	labels: {
		"scope.oam.dev/cluster-rollout": "true"
	}
	description: "Move clusters of a ClusterRollout to its blueprint revision, and wait until each is healthy. It fails when one is not in time. In a ClusterRollout or a ClusterRolloutStrategy only."
}
template: {
	roll: fleet.#RollClusters & {
		$params: {
			if parameter.matchLabels != _|_ {
				matchLabels: parameter.matchLabels
			}
			if parameter.maxClusters != _|_ {
				maxClusters: parameter.maxClusters
			}
			if parameter.batchSize != _|_ {
				batchSize: parameter.batchSize
			}
			timeout: parameter.timeout
			if parameter.healthyFor != _|_ {
				healthyFor: parameter.healthyFor
			}
		}
	}

	parameter: {
		// +usage=Labels of the clusters to move. Every cluster that no step before this one moved, if left out
		matchLabels?: [string]: string
		// +usage=How many clusters to move at most. The rest are left to the steps after this one
		maxClusters?: int & >0
		// +usage=How many clusters are on their way at a time. The next is moved once one of them is healthy. All at once, if left out
		batchSize?: int & >0
		// +usage=How long each cluster has to be healthy after it is moved
		timeout: *"10m" | string
		// +usage=How long each cluster has to stay healthy, such as 5m, before it counts
		healthyFor?: string
	}
}
