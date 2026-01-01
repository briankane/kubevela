// Deploy one component where its topology puts it, moving it off a cluster first.
import (
	"vela/multicluster"
	"vela/oam"
)

app: oam.#LoadComponets

places: multicluster.#PlaceComponents & {
	$params: {
		policies: ["eu-clusters"]
		components: ["frontend"]
		moveOff: [{component: "frontend", cluster: "eu-1"}]
	}
}

apply: {
	for c in places.$returns.components for p in c.placements {
		"\(c.name)-\(p.cluster)-\(p.namespace)": oam.#ApplyComponent & {
			$params: {
				value:     app.$returns.value[c.name]
				cluster:   p.cluster
				namespace: p.namespace
			}
		}
	}
}
