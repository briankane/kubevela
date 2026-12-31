// In a step of a ClusterRollout, wait until every cluster it moved has been healthy for five minutes.
import "vela/fleet"

healthy: fleet.#WaitClusters & {
	$params: {
		timeout:    "10m"
		healthyFor: "5m"
	}
}
