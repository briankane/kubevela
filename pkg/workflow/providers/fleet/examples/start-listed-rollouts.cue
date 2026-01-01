// In a step of a ClusterRollout, start one for each of its targetBlueprints, and wait until all are over.
import "vela/fleet"

rollout: fleet.#CurrentRollout & {
	$params: {}
}

started: {
	for b in rollout.$returns.blueprints {
		(b.name): fleet.#StartRollout & {
			$params: blueprint: b.name
		}
	}
}

done: {
	for name, s in started {
		(name): fleet.#WaitRollout & {
			$params: name: s.$returns.name
		}
	}
}
