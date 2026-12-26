// Find the clusters of a region that are not healthy.
import "vela/fleet"

clusters: fleet.#ListClusters & {
	$params: labels: region: "eu"
}

unhealthy: [for c in clusters.$returns.clusters if c.health.status != "Healthy" {c.name}]
