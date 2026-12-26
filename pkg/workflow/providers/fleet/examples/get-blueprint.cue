// Read the newest version of a blueprint that was published.
import "vela/fleet"

blueprint: fleet.#GetBlueprint & {
	$params: name: "standard"
}

newest: [for r in blueprint.$returns.revisions {r.version}, "none"][0]
