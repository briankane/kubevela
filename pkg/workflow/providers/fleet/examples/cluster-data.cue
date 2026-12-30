// Name the volume claims of one namespace that would go with a cluster.
import "vela/fleet"

stored: fleet.#ClusterData & {
	$params: {
		name: "eu-1"
		namespaces: ["shop"]
	}
}

safe: !stored.$returns.data
claims: [for c in stored.$returns.claims {"\(c.namespace)/\(c.name)"}]
