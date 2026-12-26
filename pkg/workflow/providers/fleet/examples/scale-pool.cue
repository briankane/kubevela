// Have a pool be of three members. A step may run again, so say how many rather than how many more.
import "vela/fleet"

pool: fleet.#ScalePool & {
	$params: {
		name:     "web"
		replicas: 3
	}
}
