// Find the pools that do not have every member they should.
import "vela/fleet"

pools: fleet.#ListPools & {
	$params: {}
}

short: [for p in pools.$returns.pools if !p.settled {p.name}]
