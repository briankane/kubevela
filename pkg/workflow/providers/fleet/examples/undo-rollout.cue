// In a step of a ClusterRollout, put back every cluster that it moved.
import "vela/fleet"

undo: fleet.#UndoRollout & {
	$params: timeout: "10m"
}
