// In a step of a ClusterRollout, move the clusters that the step took, without waiting for them.
import "vela/fleet"

canary: fleet.#SelectClusters & {
	$params: maxClusters: 1
}

move: fleet.#MoveClusters & {
	$params: clusters: canary.$returns.names
}
