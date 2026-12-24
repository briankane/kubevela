// Read how far a rollout is.
import "vela/fleet"

rollout: fleet.#GetRollout & {
	$params: name: "standard-v2"
}

failed: [for c in rollout.$returns.clusters if c.status == "Failed" {"\(c.name): \(c.message)"}]
