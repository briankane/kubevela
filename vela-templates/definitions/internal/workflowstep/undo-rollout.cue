import (
	"vela/fleet"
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
	description: "Put every cluster that a ClusterRollout moved back on the blueprint revision it was on, and wait until each that is connected is healthy again. Where the ClusterRollout started others, each of those is undone, the last first. In a ClusterRollout or a ClusterRolloutStrategy only."
}
template: {
	undo: fleet.#UndoRollout & {
		$params: timeout: parameter.timeout
	}

	parameter: {
		// +usage=How long each cluster has to be healthy again
		timeout: *"10m" | string
	}
}
