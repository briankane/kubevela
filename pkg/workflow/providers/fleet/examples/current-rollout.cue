// In a step of a ClusterRollout, count the clusters that it has not moved yet.
import "vela/fleet"

rollout: fleet.#CurrentRollout & {
	$params: {}
}

left: len([for c in rollout.$returns.clusters if c.movedAt == "" {c.name}])
