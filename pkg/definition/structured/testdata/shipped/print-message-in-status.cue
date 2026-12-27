import (
	"vela/definition"
	"vela/builtin"
)

"print-message-in-status": definition.#WorkflowStep & {
	idempotent: true
	description: "print message in workflow step status"
	category:    "Process Control"
	params: message: {type: string, required: true}
	run: msg: builtin.#Message & {
		$params: message: params.message.value
	}
}
