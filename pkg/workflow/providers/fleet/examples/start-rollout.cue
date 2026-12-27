// Start a rollout of a blueprint's newest revision, and go on without waiting for it.
import "vela/fleet"

rollout: fleet.#StartRollout & {
	$params: {
		blueprint: "standard"
		strategy:  "canary-first"
	}
}
