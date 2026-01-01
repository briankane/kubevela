// Replace one member of a pool by its name, and wait until the pool has its size again.
import "vela/fleet"

replace: fleet.#ReplaceMemberAndWait & {
	$params: {
		name:   "web"
		member: "web-x7k2p"
	}
}
