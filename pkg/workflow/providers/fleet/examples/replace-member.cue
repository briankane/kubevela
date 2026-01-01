// Replace the first member of a pool, and go on without waiting for it.
import "vela/fleet"

replace: fleet.#ReplaceMember & {
	$params: {
		name:  "web"
		index: 0
	}
}
