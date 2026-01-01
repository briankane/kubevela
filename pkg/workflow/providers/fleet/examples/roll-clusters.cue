// In a step of a ClusterRollout, move the production clusters two at a time.
import "vela/fleet"

production: fleet.#RollClusters & {
	$params: {
		matchLabels: tier: "production"
		batchSize: 2
		timeout:   "10m"
	}
}
