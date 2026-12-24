import (
	"vela/clusterrollout"
)

"undo-rollout": {
	type: "workflow-step"
	attributes: idempotent: true
	annotations: {
		"category": "Cluster Management"
	}
	labels: {
		"scope.oam.dev/cluster-rollout": "true"
	}
	description: "Put every cluster that a ClusterRollout moved back on the blueprint revision it was on, and wait until each that is connected is healthy again. In a ClusterRollout or a ClusterRolloutStrategy only."
}
template: {
	undo: clusterrollout.#UndoRollout & {
		$params: timeout: parameter.timeout
	}

	parameter: {
		// +usage=How long each cluster has to be healthy again
		timeout: *"10m" | string
	}
}
