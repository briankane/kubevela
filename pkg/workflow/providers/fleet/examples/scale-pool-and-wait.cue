// Scale a pool, and wait until its members are ready.
import "vela/fleet"

pool: fleet.#ScalePoolAndWait & {
	$params: {
		name:     "web"
		replicas: 3
	}
}
