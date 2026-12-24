// Wait until every member of a pool is ready.
import "vela/fleet"

pool: fleet.#WaitPool & {
	$params: name: "web"
}
