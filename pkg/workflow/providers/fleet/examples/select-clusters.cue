// In a step of a ClusterRollout, take one canary cluster for the step.
import "vela/fleet"

canary: fleet.#SelectClusters & {
	$params: {
		matchLabels: tier: "canary"
		maxClusters: 1
	}
}
