// Start a rollout, and wait until it is over.
import "vela/fleet"

rollout: fleet.#StartRollout & {
	$params: {
		name:      "standard-v2"
		blueprint: "standard"
	}
}

done: fleet.#WaitRollout & {
	$params: name: rollout.$returns.name
}
