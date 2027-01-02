// Read which clusters the database is on, and which others could take it.
import (
	"list"
	"vela/multicluster"
)

where: multicluster.#ComponentPlacements & {
	$params: component: "db"
}

db: where.$returns.components[0]

others: [for t in db.topologies for c in t.suitable if !list.Contains(db.on, c) {c}]
