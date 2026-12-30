// Move the clusters of a region to a revision of a blueprint, and wait until that is over.
import "vela/fleet"

rollout: fleet.#RunRollout & {
	$params: {
		blueprint: "standard"
		revision:  "standard-v2.0.0"
		matchLabels: region: "eu"
	}
}

moved: rollout.$returns.names
