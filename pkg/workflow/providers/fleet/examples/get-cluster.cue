// Read what a cluster runs, and use an output of one of its planes.
import "vela/fleet"

cluster: fleet.#GetCluster & {
	$params: name: "eu-1"
}

domain: [for p in cluster.$returns.planes if p.name == "ingress" {p.outputs.domain}, ""][0]
