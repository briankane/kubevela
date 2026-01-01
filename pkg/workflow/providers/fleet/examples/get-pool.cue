// Read how many members of a pool are ready.
import "vela/fleet"

pool: fleet.#GetPool & {
	$params: name: "web"
}

ready: "\(pool.$returns.ready) of \(pool.$returns.replicas)"
